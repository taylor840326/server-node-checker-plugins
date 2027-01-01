English | [简体中文](README.zh-CN.md)

# stress-ng-mem

`stress-ng-mem` runs a memory saturation and data-churn stress test with `stress-ng --vm` on the target node for the configured duration, samples memory usage from `/proc/meminfo`, counts OOM kills from `/proc/vmstat`, and reports metrics that are judged by criteria rules.

## Checks and verdicts

The plugin has one check, `memory`, and does not emit plugin-reported findings. Verdicts come from criteria rules evaluated over the collected metrics:

| Metric | Default rule | When the rule is unmet | Rule source |
| --- | --- | --- | --- |
| `compute_errors` | `== 0` | `FAIL` | plugin default criteria |
| `oom_events` | `== 0` | `FAIL` | plugin default criteria |
| `exit_code` | `== 0` | `FAIL` | plugin default criteria |
| `peak_mem_percent` | `>= 80` | `FAIL` | plugin default criteria |

Missing-metric policy: `missing: error` — a rule whose metric was not reported yields `ERROR`.

| Verdict | Condition with the default rules |
| --- | --- |
| `PASS` | `compute_errors == 0`, `oom_events == 0`, `exit_code == 0`, and `peak_mem_percent >= 80` |
| `FAIL` | Any of the four rules is unmet (for example `peak_mem_percent` stayed below 80, an OOM kill was counted, or the exit code is non-zero) |
| `WARN` | Not produced by the default rules |
| `ERROR` | A required metric is missing, or collection fails (for example `MemTotal` is unreadable or `stress-ng` cannot start) |
| `SKIP` | Not produced |

Note that the `peak_mem_percent` rule requires memory usage to actually reach the target band: with the default rule, a run that never reaches 80% is a `FAIL`, not a `WARN`. Rule precedence: plugin built-in default rules < scenario `criteria-default.yaml` < user `--criteria` files (repeatable, later files win). The bundled `example` scenario's `criteria-default.yaml` repeats the same four `memory` rules. The overall check verdict is the worst finding (`ERROR > FAIL > WARN > PASS`).

What the plugin does:

1. Reads `MemTotal` from `/proc/meminfo` (in kB) and computes the total bytes to allocate: `targetPercent%` of the whole machine's `MemTotal`, with a minimum of 1024 bytes.
2. Reads labels: `stress-ng --version` first line, CPU model from `/proc/cpuinfo`, and `MemTotal` in kB.
3. Starts `stress-ng --vm <workers> --vm-bytes <bytes>B --vm-keep --vm-method <method> --metrics-brief --timeout <seconds>s` with sudo and captures up to 400 output lines. The command passes the whole-machine target as one byte value because `stress-ng` 0.18.x divides `--vm-bytes` by the number of VM workers internally, so each worker churns its share.
4. Samples the memory used percentage `(MemTotal - MemAvailable) / MemTotal * 100` from `/proc/meminfo` at start, every 2 s during the run, and at the end; keeps the peak clamped to 0–100 and reports intermediate samples during the run.
5. Reads `oom_kill` from `/proc/vmstat` before and after the run (using the `oom_kill` prefix lines); `oom_events` is the positive difference, or 0 if the counters are not readable or went backwards.
6. Counts error lines matching `(?i)(stress-ng:\s*(error|fail)|cannot |unable to |insufficient |killed|oom)` into `compute_errors`; if the process exit code is non-zero and no line matched, `compute_errors` is set to 1.

Other reported metrics: `memory_used_percent` (same peak value as `peak_mem_percent`, rounded to 0.1), `workers`, `target_percent` (the effective target after fallback), and `duration_sec` (stress-ng run duration, rounded to 0.1). Labels: `stress_ng_version`, `cpu_model`, `command`, `mem_total_kb`. Evidence: command, `exit_code`, `compute_errors`, `peak_mem_percent`, `oom_events`, and the last 20 captured output lines.

## Dependencies

| Tool | Minimum version | Platforms | apt | dnf |
| --- | --- | --- | --- | --- |
| `stress-ng` | 0.18.0 | `linux/amd64`, `linux/arm64` | `stress-ng` | `stress-ng` |

The plugin repository `manifest.json` pins `stress-ng` for the tools flow: repository `taylor840326/server-node-checker-plugins`, release tag `tools-stress-ng-0.18.07`, static assets `stress-ng-linux-amd64` and `stress-ng-linux-arm64` with SHA-256 checksums; apt/dnf package `stress-ng` (`epel: false`).

Installation:

- During a check: `snc check --scenario example --only-check memory --install-deps --yes` installs missing or version-unsatisfied tools on target nodes during preflight, then re-probes. `--install-deps` requires `--yes`.
- Ahead of time: `snc deps check --scenario example --config nodes.yaml` (read-only probe) and `snc deps install --scenario example --config nodes.yaml --yes` (supports `--dry-run`, `--force`, `--install-dir`, `--deps-source auto|github|apt|dnf`).
- The default `auto` source order is GitHub Release static asset -> apt -> dnf; downloaded static assets go to `/usr/local/bin` unless `--install-dir` is set.
- The plugin binary itself is delivered from the official plugin repository (`snc plugins update --yes`).

Privileges: `stress-ng` is launched with sudo, and preflight requires root or sudo on every node (passwordless `sudo -n`, or an interactive sudo password prompt on a TTY).

## Options

| Option | Type | Default | Allowed values / range | Description |
| --- | --- | --- | --- | --- |
| `targetPercent` | float | `80` | `(0, 100]`; values `<= 0` or `> 100` fall back to `80` | Percentage of the whole machine's `MemTotal` to allocate across all VM workers. Case-sensitive name (`target_percent` is not read) |
| `workers` | integer | `16` | Any integer; values `< 1` become `1` | Value passed to `stress-ng --vm <workers>` (VM worker processes) |
| `method` | string | `all` | Any `stress-ng --vm-method` name, e.g. `all`, `walk-1`, `flip` | Value passed to `stress-ng --vm-method <method>`. Empty or unset uses `all` |

Option parsing is lenient: a non-numeric `targetPercent`, a non-integer `workers`, or a `method` that is not a non-empty string falls back to the default. `targetPercent` is of type float and `workers` of type int, so the CLI value typing (`--check-param memory.targetPercent=50` parses as float, `memory.workers=4` as int) matches the plugin.

Duration is not a plugin option. It comes from the scenario check/profile or from `--duration` (allowed range `1m`–`168h`); the plugin's profile defaults are `fast: 1h` and `durable: 24h`. A non-positive duration falls back to 1h inside the plugin, and the timeout is passed to stress-ng as rounded whole seconds with an `s` suffix.

Option mechanics: scenario check entries set options under `options:`; the CLI overrides non-duration parameters with `--check-param <check>.<key>=<value>` (repeatable). Values are typed as int, float, bool, otherwise string; list-of-string options also accept comma-separated values; map options can only be set in scenario YAML. `<check>.duration` is rejected with a hint to use `--duration`; `<check>.enabled=true|false` toggles a scenario check item before filtering (for example `--check-param memory.enabled=false`).

## Usage examples

Bundled `example` scenario (`memory` check: `fast` 1h, `durable` 24h):

```yaml
    - name: memory
      plugin: stress-ng-mem
      enabled: true
      profiles:
        fast:    { duration: 1h }
        durable: { duration: 24h }
      options:
        targetPercent: 80
        workers: 16
```

```bash
# Fast profile default (1h) memory stress on the local control node
snc check --scenario example --only-check memory --yes

# Short 1-minute run: target 50% of MemTotal with 4 workers and the walk-1 method
snc check --scenario example --only-check memory --duration 1m \
  --check-param memory.targetPercent=50 --check-param memory.workers=4 \
  --check-param memory.method=walk-1 --yes

# Remote inventory nodes, durable profile shortened to 2h, installing stress-ng if missing
snc check --scenario example --config nodes.yaml --profile durable \
  --only-check memory --duration 2h --install-deps --yes

# Validate and preview the plan without running stress
snc check --scenario example --only-check memory --dry-run
```

```bash
# Dependency workflow for the example scenario (cpu + memory need stress-ng)
snc deps check --scenario example --config nodes.yaml
snc deps install --scenario example --config nodes.yaml --yes
```

## Notes

- Plugin renamed from `memory` to `stress-ng-mem` in `plugins-v0.1.11` (version 2.0.0). The check ID remains `memory`, so `--only-check memory`, `--check-param memory.*` and criteria keys do not change.
- This is a stress test, not a benchmark: it allocates and continuously churns roughly `targetPercent` percent of the whole machine's memory (`--vm-keep --vm-method`), which can push the host into memory pressure, swapping, or OOM kills. Run it in a maintenance window and approve it with `--yes`; `--dry-run` previews the plan without touching nodes.
- `--yes` is required for stress-test runs; the allowed `--duration` range is `1m`–`168h`; there are no per-check duration flags.
- The default rules have no `WARN`: the check yields `PASS`, `FAIL`, or `ERROR` (missing metric/collection failure). `peak_mem_percent < 80` is a `FAIL` under the default rule `peak_mem_percent >= 80`.
- Verdicts come from criteria rules, not plugin-reported findings. The rules can be overridden by a scenario `criteria-default.yaml` or user `--criteria` files.
- `peak_mem_percent` and `memory_used_percent` both carry the peak sampled memory-used percentage; intermediate samples from `/proc/meminfo` are reported as `memory_used_percent` during the run, and the final metrics use the peak.
- `oom_events` is the difference of the `oom_kill` counter summarized from `/proc/vmstat` before and after the run; if the counters are unavailable or went backwards it is reported as 0.
- A non-zero exit code with no matching error line still sets `compute_errors` to 1.
- `stress-ng` runs with sudo; passwordless sudo or an interactive TTY prompt is needed during preflight.
