English | [简体中文](README.zh-CN.md)

# sysdisk

The `sysdisk` plugin (category `storage`, version `1.0.0`) inspects the node's system disk with read-only commands. It maps the root filesystem (or an explicit device) to its backing block device through `lsblk -J`, checks the physical disk capacity against a minimum, reads the root filesystem read/write state and usage with `df -P -B1` and `findmnt`, queries SMART overall health with `sudo smartctl -H`, and records disk identity metadata. It never writes to disks, never starts SMART self-tests, and runs no performance tests. It is a standalone plugin and is not enabled in any bundled scenario.

## Checks and verdicts

The check is `sysdisk` (plugin `sysdisk`). Each finding is reported under one of the following metric names.

| Sub-check (metric) | PASS | WARN | FAIL | SKIP | ERROR |
| --- | --- | --- | --- | --- | --- |
| `disk_identify` | Root filesystem / explicit device resolved to a block device. | — | — | — | `lsblk` fails, the explicit `device` is not found in `lsblk`, or no block device maps to `mountPoint` (even after a `findmnt -n -o SOURCE -T <mountPoint>` lookup). On ERROR, `disk_size`, `root_usage`, `disk_smart` and `disk_info` are all SKIP. |
| `disk_size` | Capacity `>= minSizeGiB`, or `minSizeGiB=0` (record only). Actual value is capacity in GiB rounded to 2 decimals. | — | `minSizeGiB > 0` and capacity `< minSizeGiB`. | — | — |
| `root_usage` | Filesystem is mounted read-write and usage `< warnUsagePercent`. | Usage `>= warnUsagePercent` and `< failUsagePercent`. | Filesystem is mounted read-only (`ro` flag from `lsblk`, or `ro` in `findmnt -n -o OPTIONS --target <mountPoint>`), or usage `>= failUsagePercent`. | No mount point is known for the selected disk (`device` given without an explicit `mountPoint`, and the device has no mount point in `lsblk`). | `df -P -B1 <mountPoint>` fails or its output cannot be parsed. |
| `disk_smart` | `smartctl -H` reports health self-assessment `PASSED`. | — | Output reports health `FAILED`, `disk is failing`, or contains `failed!`. | Output matches an unsupported/limited condition: `unable to detect device type`, `unknown usb bridge`, `smart support is: unavailable`, `does not support smart`, `not support smart`, `drive is in standby`, `standby`, `unsupported`, `raid`, `virtual`, `nvme unsupported`, `cannot read smart`, `no such device`, `device not found`, `could not`, `permission denied`, `operation not permitted`, `failed: command not supported`, `inquiry failed`; also when the command exits 0 with unrecognized output. | `smartctl` cannot be executed, is not found (exit 126/127), or exits non-zero without matching a failure or skip pattern. |
| `disk_info` | Always PASS when the disk was identified (`record only`). Records model, serial, capacity, type, filesystem type, rotational flag, logical/physical sector sizes in evidence. | — | — | Disk not identified. | — |

Notes on the checks:

- The examined disk is the top-level physical disk that owns the root filesystem's block device (via the `lsblk` parent chain); `smartctl -H <diskPath>` runs against that disk, and capacity is taken from it (falling back to the root partition size if the disk size is `0`).
- When `device` is given and `mountPoint` is not explicitly present in options, the plugin uses the device's own mount point from `lsblk`; if the device has none, `root_usage` is SKIP. When `mountPoint` is explicitly set, that mount point is checked even with an explicit `device`.
- Read-only detection ORs the `lsblk` `ro` flag with a `ro` token in `findmnt` mount options (if `findmnt` fails, only the `lsblk` flag is used).
- Non-obvious SKIP: a missing mount point for an explicit device skips `root_usage`; virtual/RAID/USB-bridge disks or missing SMART permissions typically yield SKIP on `disk_smart` rather than FAIL.
- Metrics emitted: `disk_size_gib`, `root_usage_percent`, `root_free_gib` (only when `df` succeeded).

## Dependencies

| Tool | Minimum version | apt package | dnf package | Platforms | Used for |
| --- | --- | --- | --- | --- | --- |
| `smartctl` (smartmontools) | `7.0` | `smartmontools` | `smartmontools` | `linux/amd64`, `linux/arm64` | `disk_smart` (`smartctl -H <device>`, executed via `sudo`) |

- The catalog (`catalog.yaml`) and `manifest.json` declare only `smartmontools >= 7.0` (version probed with `--version`).
- The plugin also relies on the standard system utilities `lsblk`, `df` and `findmnt` (util-linux / coreutils); they are not declared as plugin requirements and are run without sudo. `smartctl` is the only command run with sudo, so running nodes need working sudo/root access (for non-interactive runs, passwordless sudo/NOPASSWD or root).
- Fetch/update plugin binaries: `snc plugins update --yes` (the official repository is pre-registered, see the repository root README).
- Check dependencies on target nodes: `snc deps check --scenario <scenario> --scenario-dir <dir> [--config nodes.yaml]`.
- Install automatically (GitHub Release static asset → apt → dnf by default): `snc deps install --scenario <scenario> --scenario-dir <dir> --yes`, or add `--install-deps --yes` to `snc check` (must be combined with `--yes`).
- Manual install: `sudo apt-get install -y smartmontools` (Debian/Ubuntu) or `sudo dnf install -y smartmontools` (RHEL/Fedora/Rocky family; EPEL is not required per the manifest).

## Options

| Option | Type | Default | Allowed values / range | Description |
| --- | --- | --- | --- | --- |
| `device` | string | `""` (auto) | Block device full path, kernel path or bare name (e.g. `/dev/sda`, `/dev/nvme0n1`, `sda`). | Explicit system disk. Matched against `lsblk` entries (`NAME`, `KNAME`, or basename). If not found → `disk_identify` ERROR. If `mountPoint` is not explicitly set, its mount point from `lsblk` is used for `root_usage`. |
| `mountPoint` | string | `"/"` | Any mount point path (e.g. `/`, `/var`). | Filesystem used to locate the system disk when `device` is empty (lookup in `lsblk`, then `findmnt` source lookup) and the filesystem whose `df` usage and read-only state are evaluated. An empty string falls back to the default `/`. |
| `minSizeGiB` | number | `100` | `>= 0` | Minimum system disk capacity in GiB. `0` disables the failure and only records the size. Capacity below the value → `disk_size` FAIL. |
| `warnUsagePercent` | number | `90` | `> 0`; must satisfy `warnUsagePercent <= failUsagePercent <= 100` | Root filesystem usage (integer percent from `df`) at or above this value → `root_usage` WARN (unless FAIL conditions apply). |
| `failUsagePercent` | number | `95` | `> 0` and `<= 100`; must satisfy `>= warnUsagePercent` | Root filesystem usage at or above this value → `root_usage` FAIL. |

- All five options are scalar values and can be set in scenario YAML `spec.checks[].options:` or overridden on the CLI with `--check-param <check>.<key>=<value>`, where `<check>` is the check entry's `name` in the scenario (use `sysdisk` if `name: sysdisk`).
- CLI `--check-param` values are parsed as int, then float, then bool, otherwise string. `--check-param <check>.enabled=true|false` toggles the scenario check for the run (consumed by `snc` before the check filter; it is not a plugin option).
- Validation: `minSizeGiB < 0`, non-numeric numbers, or usage thresholds not satisfying `0 < warnUsagePercent <= failUsagePercent <= 100` make the plugin return an option error (the check errors out).

## Usage examples

These standalone plugins are not part of any bundled scenario, so add a `sysdisk` check entry to a custom scenario directory: `<dir>/<scenario>/scenario.yaml`.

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
    - name: sysdisk
      plugin: sysdisk
      enabled: true
      options:
        minSizeGiB: 200
        warnUsagePercent: 85
        failUsagePercent: 95
```

```bash
# 1. Refresh plugin binaries, check the dependency, then run the check locally
snc plugins update --yes
snc deps check --scenario storage-baseline --scenario-dir ~/snc-scenarios
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --yes --only-check sysdisk

# 2. Override scalar options on the command line
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --yes --only-check sysdisk \
  --check-param sysdisk.minSizeGiB=500 \
  --check-param sysdisk.warnUsagePercent=80 \
  --check-param sysdisk.failUsagePercent=90

# 3. Remote inventory: install smartmontools where missing and inspect an explicit disk
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --config nodes.yaml --yes \
  --only-check sysdisk --install-deps \
  --check-param sysdisk.device=/dev/nvme0n1 --check-param sysdisk.mountPoint=/
```

## Notes

- Read-only: the only privileged command is `sudo smartctl -H <device>`, which reads health status only; no SMART tests are started and no disk data is modified.
- `smartctl -H` behavior is device/firmware dependent. Virtual disks, many RAID controllers, USB bridges and some NVMe/vendor setups do not expose SMART health; those produce SKIP, not FAIL.
- `disk_smart` ERROR means the command failed or was unavailable in a way that did not match any known skip or failure text; it is a data-collection failure, distinct from `FAIL` (disk reports unhealthy).
- `minSizeGiB=0` turns `disk_size` into a record-only PASS. A read-only root filesystem always FAILs `root_usage` regardless of usage percentage.
- `sysdisk` is a one-shot snapshot; the descriptor declares default durations `fast=1m` / `durable=5m`, but the check performs no duration-based sampling or stress.
- Nodes must provide `lsblk`, `df` and `findmnt`; missing core utilities surface as `disk_identify` ERROR (or `root_usage` ERROR for `df`).
