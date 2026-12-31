English | [简体中文](README.zh-CN.md)

# host-baseline

The `host-baseline` plugin (category `system`, version `1.0.0`) performs basic host baseline checks with read-only local commands: OS/kernel/architecture support (via `/etc/os-release`, `uname -r`, `uname -m`), time synchronization state (via `timedatectl`, `chronyc` or `systemctl is-active`), hugepages (`/proc/meminfo`), swap state (`/proc/swaps`), and an optional sysctl comparison configured through the `sysctls` map. It records host labels (`os`, `kernel`, `arch`, `hostname`). It uses no external tools, no sudo and no network access, and is a standalone plugin not enabled in any bundled scenario.

## Checks and verdicts

The check is `host-baseline` (plugin `host-baseline`). Findings are reported under these metric names.

| Sub-check (metric) | PASS | WARN | FAIL | SKIP | ERROR |
| --- | --- | --- | --- | --- | --- |
| `os_kernel` | `/etc/os-release` readable, matches `supportedOs` (or the list is empty), and kernel `>= minKernelVersion` (or no minimum set). | `/etc/os-release` unreadable; OS does not match `supportedOs`; `uname -r` failed/empty while `minKernelVersion` is set; or kernel version is below `minKernelVersion`. | — | — | — |
| `time_sync` | Synchronization state detected as synced. | Unsynced (time service enabled but clock not synchronized); or synchronization not detected/undetectable and `requireTimeSync=true` (default). | — | Synchronization not detected/undetectable and `requireTimeSync=false`. | — |
| `hugepages` | `/proc/meminfo` readable and (`minHugePages=0`, or `HugePages_Total >= minHugePages`). | `minHugePages > 0` and `HugePages_Total < minHugePages`. | — | `/proc/meminfo` cannot be read. | — |
| `swap` | `expectedSwap=any`: always PASS when `/proc/swaps` is readable (state recorded). `expectedSwap=disabled` and swap disabled. `expectedSwap=enabled` and swap enabled. | `expectedSwap=disabled` but swap enabled; or `expectedSwap=enabled` but swap disabled. | — | `/proc/swaps` cannot be read. | — |
| `sysctls` | `sysctls` map empty (single PASS, nothing forced); or every configured key matches its expected value. | Any configured key is unreadable or its value differs from the expected value. One `sysctls` WARN finding is emitted per mismatch. | — | — | — |

Details on the detection logic:

- **`supportedOs` matching** is case-insensitive substring matching against candidates built from `/etc/os-release`: `ID`, `NAME`, `ID VERSION_ID`, `ID=VERSION_ID`, `PRETTY_NAME`, and each whitespace-separated token of `ID_LIKE`. An empty `supportedOs` list matches any OS.
- **Kernel comparison**: `uname -r` and `minKernelVersion` are split on `.`, `-`, `_`, `+` and compared as numeric components (leading digits of each component, stopping at the first non-numeric component); missing components are treated as `0` (e.g. `6.8.0-45-generic` ≥ `6.8`).
- **Time sync detection order** (each step is skipped when the tool is absent or fails): (1) `timedatectl show -p NTPSynchronized --value` → `yes`/`true` = synced; `no`/`false` then queries `timedatectl show -p NTP --value`: `yes`/`true`/`active`/`enabled` = unsynced, otherwise missing (if that second query fails, unsynced with unknown service state); (2) `timedatectl status` → `System clock synchronized: yes` = synced; `no` with `NTP service: active|enabled` = unsynced; `no` with other service state = missing; (3) `chronyc tracking` → contains `leap status` and `normal` = synced; contains `not synchronised`/`not synchronized` = unsynced; otherwise missing; (4) if any of `chronyd`, `chrony`, `systemd-timesyncd`, `ntpd`, `ntp` is `active` according to `systemctl is-active` → missing (service active, state undetectable); (5) otherwise missing (no tool/service detected).
- **Swap detection**: `/proc/swaps` is parsed into non-empty lines; header lines beginning with `filename` are ignored; a line with at least 4 whitespace-separated fields indicates swap is enabled.
- **Sysctl key path**: a key beginning with `/` is read as an absolute path; otherwise dots in the key are replaced by `/` and prefixed with `/proc/sys/` (e.g. `vm.swappiness` → `/proc/sys/vm/swappiness`). Expected values are trimmed; `cat` output is trimmed and compared as an exact string. Unreadable keys count as mismatches.
- Metrics emitted: `time_sync` (`1` synced, `0` otherwise), `os_supported` (`1`/`0`), `hugepages_total`, `hugepage_size_kb`, `swap_enabled` (`1`/`0`), `sysctl_mismatches`. Labels: `os`, `kernel`, `arch`, `hostname`.

## Dependencies

**No external tools.** The catalog entry for `host-baseline` declares no requirements, and `manifest.json` has no tool entry for it. No apt/dnf package is needed and no dependency is installed by `--install-deps` / `snc deps install` for this plugin.

- Always used read-only without sudo: `cat` (on `/etc/os-release`, `/proc/meminfo`, `/proc/swaps`, sysctl paths), `uname -r`, `uname -m`, `hostname`.
- Optional time-sync detection commands, invoked without sudo and skipped if absent/failing: `timedatectl` (systemd), `chronyc` (chrony), `systemctl is-active` (systemd). They are part of the base OS (not declared as dependencies).
- No plugin binary download is needed beyond refreshing plugins: `snc plugins update --yes`. If a scenario contains only host-baseline, `snc deps check` finds nothing to install; `--install-deps --yes` is harmless but unnecessary.
- All checks run on the node locally without writing anything; root/sudo is not required by this plugin.

## Options

| Option | Type | Default | Allowed values / range | Description |
| --- | --- | --- | --- | --- |
| `supportedOs` | list of strings | `[]` (empty → any OS) | YAML list, or comma-separated string via `--check-param`. Values are matched case-insensitively as substrings against `ID`, `NAME`, `ID VERSION_ID`, `ID=VERSION_ID`, `PRETTY_NAME` and `ID_LIKE` tokens. | Whitelist of supported OS names/IDs. If `/etc/os-release` is unreadable or nothing matches → `os_kernel` WARN. |
| `minKernelVersion` | string | `""` (no minimum) | Kernel version string, e.g. `6.8`, `5.15.0`. | Minimum kernel version compared numerically against `uname -r`. Kernel below or unreadable → `os_kernel` WARN. |
| `minHugePages` | int | `0` | `>= 0` | Minimum `HugePages_Total` from `/proc/meminfo`. `0` = record only. Below the value → `hugepages` WARN. |
| `expectedSwap` | string | `any` | `any`, `disabled`, `enabled` (case-insensitive, lowercased). | Expected swap state. `any` only records the state (`swap` always PASS); `disabled`/`enabled` warn on the opposite state. An invalid value is an option error. |
| `requireTimeSync` | bool | `true` | `true` or `false` | When `true`, undetected/undetectable time synchronization → `time_sync` WARN. When `false` → `time_sync` SKIP. Unsynced state is always WARN. |
| `sysctls` | map of string → string | `{}` (empty) | YAML map **only**; cannot be set via `--check-param`. | Expected sysctl values, e.g. `vm.swappiness: "10"`. Keys are read from `/proc/sys/<key with . → />` (or directly if key starts with `/`), compared to trimmed `cat` output. Mismatch or unreadable → `sysctls` WARN; counts in `sysctl_mismatches`. |

- Scalar options are set under scenario YAML `spec.checks[].options:` and can be overridden with `--check-param <check>.<key>=<value>`, where `<check>` is the check entry's `name` in the scenario (use `host-baseline` if `name: host-baseline`). `supportedOs` also accepts a comma-separated string on the CLI (e.g. `--check-param host-baseline.supportedOs=ubuntu,debian`). `sysctls` is a map option and is only read from scenario YAML.
- CLI `--check-param` values are parsed as int, then float, then bool, otherwise string. `--check-param <check>.enabled=true|false` toggles the scenario check for the run (handled by `snc`, not a plugin option).
- Validation: `minHugePages < 0`, `expectedSwap` not one of `any`/`disabled`/`enabled`, invalid numeric/bool values → plugin option error.

## Usage examples

The plugin is standalone and not part of any bundled scenario, so add a `host-baseline` entry to a custom scenario directory `<dir>/<scenario>/scenario.yaml`.

```yaml
# ~/snc-scenarios/storage-baseline/scenario.yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: storage-baseline
  version: 1.0.0
  description: Custom storage node inspection
  minSncVersion: v0.6.0
spec:
  defaultProfile: fast
  profiles:
    fast:    { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: host-baseline
      plugin: host-baseline
      enabled: true
      options:
        supportedOs: [ubuntu, debian, rocky, "red hat"]
        minKernelVersion: "5.15"
        minHugePages: 1024
        expectedSwap: disabled
        requireTimeSync: true
        sysctls:
          vm.swappiness: "10"
          net.core.somaxconn: "4096"
```

```bash
# 1. Run the baseline check locally from the custom scenario directory
snc plugins update --yes
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --yes --only-check host-baseline

# 2. Override scalar options on the CLI (sysctls stays in YAML)
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --config nodes.yaml --yes \
  --only-check host-baseline \
  --check-param host-baseline.supportedOs=ubuntu,debian \
  --check-param host-baseline.minKernelVersion=6.8 \
  --check-param host-baseline.minHugePages=2048 \
  --check-param host-baseline.expectedSwap=enabled \
  --check-param host-baseline.requireTimeSync=false
```

## Notes

- Completely read-only: reads `/etc/os-release`, `/proc/meminfo`, `/proc/swaps`, `/proc/sys/**` and queries `uname`, `hostname`, `timedatectl`, `chronyc`, `systemctl is-active`. It does not change sysctls, swap, hugepages or time services, and uses no sudo.
- `supportedOs` uses permissive case-insensitive substring matching (e.g. `ubuntu` matches `Ubuntu 24.04.1 LTS`; `debian` matches `ID=debian`); an empty list matches any OS.
- Kernel comparison only considers the numeric prefix components; distribution suffixes such as `-generic` are ignored.
- In containers, minimal images or systems without `timedatectl`/`chronyc`/`systemctl`, detection may end as "missing": WARN with `requireTimeSync=true` (the default) or SKIP with `requireTimeSync=false`.
- Swap is only checked for presence (enabled/disabled); no size or utilization analysis is performed.
- `sysctls` compares strings exactly after trimming (e.g. `"1"` vs `"1"`; no numeric equivalence); an unreadable key is a WARN, not SKIP. `sysctls` cannot be set with `--check-param`.
- `host-baseline` is a one-shot snapshot; the descriptor declares default durations `fast=1m` / `durable=5m`, but the check does no duration-based sampling.
