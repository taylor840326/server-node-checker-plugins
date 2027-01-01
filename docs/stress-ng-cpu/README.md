English | [简体中文](README.zh-CN.md)

# stress-ng-cpu

`stress-ng-cpu` runs a CPU saturation stress test with `stress-ng` on the target node for the configured duration, samples CPU busyness from `/proc/stat`, and reports metrics that are judged by criteria rules: compute errors and exit code must be zero, and CPU busyness should reach at least 95%.

## Checks and verdicts

The plugin has one check, `cpu`, and does not emit plugin-reported findings. Verdicts come from criteria rules evaluated over the collected metrics:

| Metric | Default rule | When the rule is unmet | Rule source |
| --- | --- | --- | --- |
| `compute_errors` | `== 0` | `FAIL` | plugin default criteria |
| `exit_code` | `== 0` | `FAIL` | plugin default criteria |
| `cpu_busy_percent` | `>= 95` | `WARN` | plugin default criteria |

Missing-metric policy: `missing: error` — a rule whose metric was not reported yields `ERROR`.

| Verdict | Condition with the default rules |
| --- | --- |
| `PASS` | `compute_errors == 0`, `exit_code == 0`, and `cpu_busy_percent >= 95` |
| `WARN` | `compute_errors == 0`, `exit_code == 0`, but `cpu_busy_percent < 95` |
| `FAIL` | `compute_errors != 0` or `exit_code != 0` (worst finding wins over `WARN`) |
| `ERROR` | A required metric is missing, or collection fails (for example `stress-ng` cannot start) |
| `SKIP` | Not produced |

Rule precedence: plugin built-in default rules < scenario `criteria-default.yaml` < user `--criteria` files (repeatable, later files win). The bundled `example` scenario's `criteria-default.yaml` repeats the same three `cpu` rules. The overall check verdict is the worst finding (`ERROR > FAIL > WARN > PASS`).

What the plugin does:

1. Reads labels: CPU model from `/proc/cpuinfo`, core count from `nproc` (fallback: processor count in `/proc/cpuinfo`), and `stress-ng --version`.
2. Starts `stress-ng --cpu <workers> --cpu-method <method> --metrics-brief --timeout <seconds>s` with sudo for the scenario duration and captures up to 400 output lines.
3. Samples `/proc/stat` initially, every 2 s during the run, and once after it ends. `cpu_busy_percent` is `(busy delta / total delta) * 100`, where `busy = total - idle - iowait` over the first 8 `/proc/stat` fields, clamped to 0–100 and rounded to 0.1. Intermediate samples are also reported during the run.
4. Counts error lines matching `(?i)(stress-ng:\s*(error|fail)|cannot |unable to |insufficient |killed|oom)` into `compute_errors`; if the process exit code is non-zero and no line matched, `compute_errors` is set to 1.
5. Reads the first field of `/proc/loadavg` into `load_average`.

Other reported metrics: `duration_sec` (stress-ng run duration, rounded to 0.1) and `workers` (the option value when `> 0`, otherwise the parsed core count when available). Labels: `cpu_model`, `cpu_cores`, `stress_ng_version`, `command`. Evidence: command, `exit_code`, `compute_errors`, `cpu_busy_percent`, and the last 20 captured output lines.

## Dependencies

| Tool | Minimum version | Platforms | apt | dnf |
| --- | --- | --- | --- | --- |
| `stress-ng` | 0.18.0 | `linux/amd64`, `linux/arm64` | `stress-ng` | `stress-ng` |

The plugin repository `manifest.json` pins `stress-ng` for the tools flow: repository `taylor840326/server-node-checker-plugins`, release tag `tools-stress-ng-0.18.07`, static assets `stress-ng-linux-amd64` and `stress-ng-linux-arm64` with SHA-256 checksums; apt/dnf package `stress-ng` (`epel: false`).

Installation:

- During a check: `snc check --scenario example --only-check cpu --install-deps --yes` installs missing or version-unsatisfied tools on target nodes during preflight, then re-probes. `--install-deps` requires `--yes`.
- Ahead of time: `snc deps check --scenario example --config nodes.yaml` (read-only probe) and `snc deps install --scenario example --config nodes.yaml --yes` (supports `--dry-run`, `--force`, `--install-dir`, `--deps-source auto|github|apt|dnf`).
- The default `auto` source order is GitHub Release static asset -> apt -> dnf; downloaded static assets go to `/usr/local/bin` unless `--install-dir` is set.
- The plugin binary itself is delivered from the official plugin repository (`snc plugins update --yes`).

Privileges: `stress-ng` is launched with sudo, and preflight requires root or sudo on every node (passwordless `sudo -n`, or an interactive sudo password prompt on a TTY). Sudo passwords are kept only in process memory.

## Options

| Option | Type | Default | Allowed values / range | Description |
| --- | --- | --- | --- | --- |
| `workers` | integer | `0` | Any integer; `0` means one CPU worker per available CPU (all CPUs) | Value passed to `stress-ng --cpu <workers>`. Positive values override the worker count. Not range-validated by the plugin |
| `method` | string | `all` | Any `stress-ng --cpu-method` name, e.g. `all`, `fft`, `matrix` | Value passed to `stress-ng --cpu-method <method>`. Empty or unset uses `all` |

Option parsing is lenient: a `workers` value that is not an integer, or a `method` value that is not a non-empty string, falls back to the default.

Duration is not a plugin option. It comes from the scenario check/profile or from `--duration` (allowed range `1m`–`168h`); the plugin's profile defaults are `fast: 1h` and `durable: 24h`. A non-positive duration falls back to 1h inside the plugin, and the timeout is passed to stress-ng as rounded whole seconds with an `s` suffix (for example `3600s`).

Option mechanics: scenario check entries set options under `options:`; the CLI overrides non-duration parameters with `--check-param <check>.<key>=<value>` (repeatable). Values are typed as int, float, bool, otherwise string; list-of-string options also accept comma-separated values; map options can only be set in scenario YAML. `<check>.duration` is rejected with a hint to use `--duration`; `<check>.enabled=true|false` toggles a scenario check item before filtering (for example `--check-param cpu.enabled=false`).

## Usage examples

Bundled `example` scenario (`cpu` check: `fast` 1h, `durable` 24h):

```yaml
    - name: cpu
      plugin: stress-ng-cpu
      enabled: true
      profiles:
        fast:    { duration: 1h }
        durable: { duration: 24h }
      options:
        method: all
        workers: 0
```

```bash
# Fast profile default (1h) CPU check on the local control node
snc check --scenario example --only-check cpu --yes

# Short 10-minute run with 8 workers and the fft method, installing stress-ng if missing
snc check --scenario example --only-check cpu --duration 10m \
  --check-param cpu.workers=8 --check-param cpu.method=fft \
  --install-deps --yes

# Remote inventory nodes, durable profile shortened to 2h
snc check --scenario example --config nodes.yaml --profile durable \
  --only-check cpu --duration 2h --yes

# Validate and preview the plan without running stress
snc check --scenario example --only-check cpu --dry-run
```

```bash
# Dependency workflow for the example scenario (cpu + memory need stress-ng)
snc deps check --scenario example --config nodes.yaml
snc deps install --scenario example --config nodes.yaml --yes
```

## Notes

- Plugin renamed from `cpu` to `stress-ng-cpu` in `plugins-v0.1.11` (version 2.0.0). The check ID remains `cpu`, so `--only-check cpu`, `--check-param cpu.*` and criteria keys do not change.
- This is a stress test, not a benchmark: with the default `workers: 0` it drives all CPUs for the whole duration and can degrade co-located workloads. Run it in a maintenance window and approve it with `--yes`; `--dry-run` previews the plan without touching nodes.
- `--yes` is required for stress-test runs; the allowed `--duration` range is `1m`–`168h`; there are no per-check duration flags.
- `cpu_busy_percent < 95` is only a `WARN`; non-zero stress-ng exit code or counted error lines are `FAIL`.
- Verdicts come from criteria rules, not plugin-reported findings. The rules can be overridden by a scenario `criteria-default.yaml` or user `--criteria` files.
- A non-zero exit code with no matching error line still sets `compute_errors` to 1, so the FAIL is visible on both metrics.
- `stress-ng` runs with sudo; passwordless sudo or an interactive TTY prompt is needed during preflight.
