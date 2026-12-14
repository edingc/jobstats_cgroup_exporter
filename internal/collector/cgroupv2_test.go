// Copyright 2026 Cody Eding
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package collector

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestParseCpuSet(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"empty", "", nil},
		{"single", "3", []string{"3"}},
		{"range", "0-3", []string{"0", "1", "2", "3"}},
		{"list", "0,2,4", []string{"0", "2", "4"}},
		{"mixed", "0-2,5,7-8", []string{"0", "1", "2", "5", "7", "8"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseCpuSet(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseCpuSet(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestParseCpuSet_Invalid(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"non-numeric single", "abc"},
		{"non-numeric in list", "0,abc,2"},
		{"non-numeric range bound", "0-x"},
		{"too many boundaries", "1-2-3"},
		{"empty component", "0,,2"},
		{"descending range", "3-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseCpuSet(tt.input); err == nil {
				t.Errorf("parseCpuSet(%q) = nil error, want error", tt.input)
			}
		})
	}
}

func TestGetNamev2(t *testing.T) {
	logger := testLogger()
	tests := []struct {
		name    string
		pidPath string
		path    string
		want    []string
	}{
		{
			name:    "slurm task path yields full and job level",
			pidPath: "/job_123/step_0/user/task_0",
			path:    "/system.slice/slurmstepd.scope",
			want:    []string{"/job_123/step_0/user/task_0", "/job_123"},
		},
		{
			name:    "slurm path without job_ yields just the path",
			pidPath: "/system.slice/slurmstepd.scope",
			path:    "/system.slice/slurmstepd.scope",
			want:    []string{"/system.slice/slurmstepd.scope"},
		},
		{
			name:    "non-slurm path yields just the path",
			pidPath: "/foo/bar",
			path:    "/some/other/path",
			want:    []string{"/foo/bar"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getNamev2(tt.pidPath, tt.path, logger)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("getNamev2(%q, %q) = %v, want %v", tt.pidPath, tt.path, got, tt.want)
			}
		})
	}
}

func TestGetStatv2(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "memory.stat")
	if err := os.WriteFile(path, []byte("anon 4096\nfile 8192\n"), 0o644); err != nil {
		t.Fatalf("writing fixture: %v", err)
	}

	got, err := getStatv2("file", path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 8192 {
		t.Errorf("getStatv2(file) = %v, want 8192", got)
	}

	if _, err := getStatv2("missing", path); err == nil {
		t.Error("expected error for missing key, got nil")
	}

	if _, err := getStatv2("anon", filepath.Join(dir, "does-not-exist")); err == nil {
		t.Error("expected error for missing file, got nil")
	}
}

func TestGetCPUs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cpuset.cpus")
	if err := os.WriteFile(path, []byte("0-3\n"), 0o644); err != nil {
		t.Fatalf("writing fixture: %v", err)
	}

	got, err := getCPUs(path, testLogger())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"0", "1", "2", "3"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("getCPUs = %v, want %v", got, want)
	}

	// Missing file returns nil, nil (treated as not applicable).
	got, err = getCPUs(filepath.Join(dir, "nope"), testLogger())
	if err != nil || got != nil {
		t.Errorf("getCPUs(missing) = (%v, %v), want (nil, nil)", got, err)
	}
}

func TestFileExists(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "f")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatalf("writing fixture: %v", err)
	}

	if !fileExists(file) {
		t.Error("expected fileExists(file) = true")
	}
	if fileExists(dir) {
		t.Error("expected fileExists(dir) = false")
	}
	if fileExists(filepath.Join(dir, "missing")) {
		t.Error("expected fileExists(missing) = false")
	}
}

func TestSliceContains(t *testing.T) {
	strs := []string{"a", "b", "c"}
	if !sliceContains(strs, "b") {
		t.Error("expected sliceContains to find b")
	}
	if sliceContains(strs, "z") {
		t.Error("expected sliceContains not to find z")
	}

	ints := []int{1, 2, 3}
	if !sliceContains(ints, 3) {
		t.Error("expected sliceContains to find 3")
	}
}

func TestParsePressureData(t *testing.T) {
	got, err := parsePressureData("some avg10=1.50 avg60=2.00 avg300=3.25 total=2500000\nfull avg10=0.00 avg60=0.00 avg300=0.00 total=0\n")
	if err != nil {
		t.Fatal(err)
	}
	want := []PressureMetric{
		{Type: "some", Avg10: 1.5, Avg60: 2, Avg300: 3.25, Total: 2.5},
		{Type: "full"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if _, err := parsePressureData("some avg10=abc"); err == nil {
		t.Error("expected error for invalid value")
	}
}

// fakeProc creates a minimal /proc/<pid> entry with an exe symlink and, when
// uid >= 0, a status file.
func fakeProc(t *testing.T, root string, pid int, exe string, uid int) {
	t.Helper()
	dir := filepath.Join(root, strconv.Itoa(pid))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(exe, filepath.Join(dir, "exe")); err != nil {
		t.Fatal(err)
	}
	if uid < 0 {
		return
	}
	status := fmt.Sprintf("Name:\tproc\nPid:\t%d\nUid:\t%d\t%d\t%d\t%d\nGid:\t%d\t%d\t%d\t%d\n", pid, uid, uid, uid, uid, uid, uid, uid, uid)
	if err := os.WriteFile(filepath.Join(dir, "status"), []byte(status), 0o644); err != nil {
		t.Fatal(err)
	}
}

func getInfov2WithProcs(t *testing.T, setup func(root string), pids []int) CgroupMetric {
	t.Helper()
	root := t.TempDir()
	setup(root)
	old := *ProcRoot
	*ProcRoot = root
	t.Cleanup(func() { *ProcRoot = old })
	metric := CgroupMetric{}
	getInfov2("/system.slice/slurmstepd.scope/job_4", pids, &metric, testLogger())
	return metric
}

func TestGetInfov2SLURMAdoptedSSH(t *testing.T) {
	// slurmstepd, root owned sshd adopted by pam_slurm_adopt, then the user's shell
	metric := getInfov2WithProcs(t, func(root string) {
		fakeProc(t, root, 100, "/usr/sbin/slurmstepd", 0)
		fakeProc(t, root, 101, "/usr/sbin/sshd", 0)
		fakeProc(t, root, 102, "/bin/bash", 20821)
	}, []int{100, 101, 102})
	if metric.jobid != "4" {
		t.Errorf("jobid = %q, want 4", metric.jobid)
	}
	if metric.uid != "20821" {
		t.Errorf("uid = %q, want 20821", metric.uid)
	}
}

func TestGetInfov2SLURMRootOnly(t *testing.T) {
	// No user process, so the first non-slurm process (root) is used.
	metric := getInfov2WithProcs(t, func(root string) {
		fakeProc(t, root, 100, "/usr/sbin/slurmstepd", 0)
		fakeProc(t, root, 101, "/usr/sbin/sshd", 0)
	}, []int{100, 101})
	if metric.uid != "0" {
		t.Errorf("uid = %q, want 0", metric.uid)
	}
}

func TestGetInfov2SLURMNoStatus(t *testing.T) {
	metric := getInfov2WithProcs(t, func(root string) {
		fakeProc(t, root, 100, "/bin/bash", -1)
	}, []int{100})
	if metric.uid != "" {
		t.Errorf("uid = %q, want empty", metric.uid)
	}
}
