## v1.1.0 / 2026-12-14

* Added cgroup v2 pressure stall information (PSI) metrics for CPU, memory and
  IO: `cgroup_{cpu,memory,io}_pressure_percent` and
  `cgroup_{cpu,memory,io}_pressure_seconds_total`. Adapted from
  treydock/cgroup_exporter#54.
* Fixed the Slurm job uid being reported as `0` for jobs with an SSH session
  adopted by `pam_slurm_adopt`. The first non-root process is now preferred
  when determining the job's uid. Adapted from treydock/cgroup_exporter#55.
* Fixed `cgroup_cpu_user_seconds`, `cgroup_cpu_system_seconds` and
  `cgroup_cpu_total_seconds` being exposed as gauges; they are now counters. Adapted from treydock/cgroup_exporter#54.
* Updated to Go 1.26 and updated all Go module dependencies.
* Updated `actions/setup-go` to v7 in the GitHub Actions workflows.

## v1.0.0 / 2026-07-24

* Restructured the project into a standard Go layout (`cmd/jobstats_cgroup_exporter`
  and `internal/collector`).
* Renamed the Go module to `github.com/edingc/jobstats_cgroup_exporter`.
* Added TLS and HTTP basic authentication support via the Prometheus
  exporter-toolkit (`--web.config.file`).
* Added graceful shutdown on `SIGTERM`/`SIGINT`, a `/health` endpoint, and a
  landing page at `/`.
* Added `--web.telemetry-path`, `--web.max-requests`, and `--web.enable-pprof`
  flags. `--web.listen-address` is now provided by the exporter-toolkit and may
  be repeated.
* Added `cgroup_scrape_success` and `cgroup_scrape_duration_seconds` metrics.
* Added `cgroup_exporter_collect_error` to the collector's `Describe` output.
* Switched to CGO-free static builds and added `linux/arm64` release artifacts.
* Updated to Go 1.25.
* Added unit tests, a `golangci-lint` configuration, a `VERSION`
  file, systemd/Prometheus examples, and GitHub Actions workflows for testing and
  releases.

## v0.9.0-alpha / 2026-02-09

* Initial release based on [treydock/cgroup_exporter v1.0.1](https://github.com/treydock/cgroup_exporter/tree/v1.0.1).
* Updated to go v1.24.0.
* Replaced legacy `go-kit` logging with `log/slog`.
* Added support for tracking job step and task needed by Jobstats.
* Added UID metric needed for Jobstats.
* Removed support for gathering process information.
* Removed support for cgroupv1.
* Fixed calculation of memory RSS for cgroupv2.
* Disabled exporter metrics by default.