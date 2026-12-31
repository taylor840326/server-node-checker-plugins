English | [简体中文](README.zh-CN.md)

# datadisk

The `datadisk` plugin (category `storage`, version `1.1.0`) discovers data disks (either automatically from `lsblk -J` or from explicit `devices` / `mountPoints`; `devices` entries may be literal names, anchored regular expressions or shell-style glob patterns), checks disk count and per-disk capacity, checks each mounted data filesystem's read/write state and usage with `df -P -B1` and `findmnt`, and queries SMART overall health with `sudo smartctl -H`. The package never runs performance tests or write tests. On multi-node runs it declares a `data_disks` cross-node consistency rule (requires snc `v0.6.2`): if the data-disk count differs between nodes, only the node(s) whose count deviates from the majority receive a WARN finding/verdict. It is a standalone plugin and is not enabled in any bundled scenario.

## Checks and verdicts

The check is `datadisk` (plugin `datadisk`). Findings are reported under the following metric names; some metrics can produce multiple findings (one per disk or per mounted filesystem).

| Sub-check (metric) | PASS | WARN | FAIL | SKIP | ERROR |
| --- | --- | --- | --- | --- | --- |
| `data_discovery` | Default when targets resolved and count `>= minCount` (expected text shows `>= <minCount> data disks`). | — | Any explicit `devices` literal/pattern matches nothing (literal message `explicit devices not found`; pattern message `explicit device patterns matched nothing`); invalid `devices` regex makes the check ERROR; or `minCount > 0` and discovered disk count `< minCount`. | Automatic mode and no non-system physical data disk was discovered. | `lsblk` fails; then `data_size`, `data_usage`, `data_smart` are SKIP and metrics are zeroed. |
| `data_size` | Per disk: capacity `>= minSizeGiB`, or `minSizeGiB=0` (record only). Actual = capacity in GiB rounded to 2 decimals. | — | Per disk: `minSizeGiB > 0` and capacity `< minSizeGiB`. | No data disks discovered. | — |
| `data_usage` | Per mounted filesystem: read-write and usage `< warnUsagePercent`. | Per mounted filesystem: usage `>= warnUsagePercent` and `< failUsagePercent`. | Any explicit `mountPoints` entry is not found in `lsblk`; or a data filesystem is mounted read-only (`ro` in `findmnt` options); or usage `>= failUsagePercent`. | No data disks discovered; or no mounted data filesystem was checked (raw disk only — capacity and SMART still checked); or per-disk no mounts. | `df -P -B1 <mountPoint>` fails or its output cannot be parsed. |
| `data_smart` | Per disk: `smartctl -H` reports health self-assessment `PASSED`. | — | Per disk: output reports health `FAILED`, `disk is failing`, or contains `failed!`. Each FAIL increments metric `data_smart_failed`. | Per disk: unsupported/virtual/RAID/standby/permission patterns (same pattern list as `sysdisk`), exit 0 with unrecognized output, **or any other unreadable/unparseable `smartctl` result** (reported as `unreadable`). | Never — unreadable SMART results are SKIP for this plugin. Also SKIP when no data disks were discovered. |

Details that affect the verdicts:

- **Auto-discovery (no `devices` and no `mountPoints`)**: only top-level `lsblk` entries of type `disk` whose name does not start with `loop`, `ram`, `zram`, `nbd`, `sr`, `fd` or `md` are candidates; swap-only disks (fstype `swap` somewhere on the disk and no non-root data mounts) and the parent disk of `/` are excluded. All remaining candidates count as data disks.
- **Explicit mode (`devices` and/or `mountPoints` non-empty)**: disables the auto-discovery requirement. A `devices` entry that exactly matches an existing device by full path, kernel path or bare name is applied literally and mapped to its parent disk. Otherwise the entry is treated as an anchored Go regular expression **and** as a shell glob (`path.Match`), matched against every alias (full path, kernel path, bare name) of the **data-disk candidates**: top-level `lsblk` `disk` entries that are not the root disk, not swap-only and not `loop`/`ram`/`zram`/`nbd`/`sr`/`fd`/`md`. Thus patterns never select the OS root disk, partitions, virtual devices or swap-only disks; name the root disk or another non-candidate explicitly as a literal if you need it. Examples: `/dev/sd[a-z]`, `/dev/nvme[0-23]n1`, `/dev/nvme*n1` (glob `*` works as the shell wildcard, not only as a regex quantifier). A literal or pattern that matches nothing makes `data_discovery` FAIL; an invalid regular expression makes the plugin return an option error (check ERROR). `mountPoints` entries are matched to the device mounted there; a missing mount point makes `data_usage` FAIL. If no disk is resolved at all, `data_size`, `data_usage`, `data_smart` are also SKIP.
- **Data mounts**: mount points `/`, `[SWAP]` and `swap` are ignored. For explicit `devices`, a device's own mount point is used; a whole disk without its own mount point uses all mount points under its children.
- **Read-only**: `data_usage` ignores the `lsblk` `ro` flag and uses `findmnt -n -o OPTIONS --target <mountPoint>` only; if `findmnt` fails, the filesystem is treated as read-write.
- Raw disk with no mounted filesystem: `data_usage` produces a SKIP message (`no mounted data filesystem (raw disk only; capacity and SMART checked)`) in addition to any per-disk checks.
- Metrics emitted: `data_disks`, `data_smart_failed`, `data_usage_max_percent` (highest usage read successfully by `df`, `0` if none).
- **Cross-node consistency**: the plugin emits `Data.Consistency = [{metric: data_disks, label: "data disk count"}]`. The runner adds a `data_disks_consistency` finding: PASS when all nodes report the same count; if a unique majority exists, only node(s) with another count receive an extra WARN finding (`[<node>] data disk count mismatch: this node reports <n>, majority reports <m> (<summary>)`) and their node verdict becomes WARN (never downgrading FAIL/ERROR); a tie or all-different counts makes every reporting node WARN; single-node runs / fewer than two reporting nodes produce a SKIP consistency finding.

## Dependencies

| Tool | Minimum version | apt package | dnf package | Platforms | Used for |
| --- | --- | --- | --- | --- | --- |
| `smartctl` (smartmontools) | `7.0` | `smartmontools` | `smartmontools` | `linux/amd64`, `linux/arm64` | `data_smart` (`smartctl -H <disk>`, executed via `sudo`) |

- `catalog.yaml` and `manifest.json` declare only `smartmontools >= 7.0` (version probed with `--version`).
- The plugin also uses standard system utilities `lsblk`, `df` and `findmnt`, which are not declared requirements and run without sudo. `smartctl` is the only command executed with sudo, so target nodes need working sudo/root access (passwordless sudo/NOPASSWD or root for non-interactive runs).
- Fetch/update plugin binaries: `snc plugins update --yes`.
- Check dependencies: `snc deps check --scenario <scenario> --scenario-dir <dir> [--config nodes.yaml]`.
- Automatic install: `snc deps install --scenario <scenario> --scenario-dir <dir> --yes`, or `snc check ... --install-deps --yes` (must be combined with `--yes`).
- Manual install: `sudo apt-get install -y smartmontools` (Debian/Ubuntu) or `sudo dnf install -y smartmontools` (RHEL/Fedora/Rocky family; EPEL not required per manifest).

## Options

| Option | Type | Default | Allowed values / range | Description |
| --- | --- | --- | --- | --- |
| `devices` | list of strings | `[]` (empty → auto-discover) | YAML list of device names, or comma-separated string via `--check-param` (e.g. `/dev/sdb,/dev/sdc`). Each item is matched literally by full path, kernel path or bare name; if no literal match exists it is evaluated as an anchored Go regexp and as a shell glob against non-root/non-swap/non-virtual data-disk candidates (e.g. `/dev/sd[a-z]`, `/dev/nvme[0-23]n1`, `/dev/nvme*n1`). | Explicit data-disk devices/patterns. An item that matches nothing makes `data_discovery` FAIL; an invalid regexp makes the check ERROR. Non-empty list disables auto-discovery. |
| `mountPoints` | list of strings | `[]` (empty → auto-discover) | YAML list of mount points, or comma-separated string via `--check-param`. | Explicit data filesystem mount points (e.g. `/data`). Any item not found in `lsblk` makes `data_usage` FAIL. Non-empty list disables auto-discovery filtering. |
| `minCount` | int | `0` | `>= 0` | Minimum number of discovered data disks; fewer → `data_discovery` FAIL. `0` disables the count requirement. |
| `minSizeGiB` | number | `0` | `>= 0` | Minimum capacity per data disk in GiB. `0` disables the failure and only records capacity. |
| `warnUsagePercent` | number | `90` | `> 0`; must satisfy `warnUsagePercent <= failUsagePercent <= 100` | Data filesystem usage at or above → `data_usage` WARN (unless FAIL applies). |
| `failUsagePercent` | number | `95` | `> 0` and `<= 100`; must satisfy `>= warnUsagePercent` | Data filesystem usage at or above → `data_usage` FAIL. |

- Every option can be set in scenario YAML `spec.checks[].options:` and overridden with `--check-param <check>.<key>=<value>`, where `<check>` is the check entry's `name` in the scenario (use `datadisk` if `name: datadisk`). List-of-strings options (`devices`, `mountPoints`) accept comma-separated strings on the CLI.
- CLI `--check-param` values are parsed as int, then float, then bool, otherwise string. `--check-param <check>.enabled=true|false` toggles the scenario check for the run (handled by `snc`, not a plugin option).
- Validation: `minCount < 0`, `minSizeGiB < 0`, non-numeric numbers, invalid regular expressions in `devices`, or thresholds not satisfying `0 < warnUsagePercent <= failUsagePercent <= 100` make the plugin return an option error.

## Usage examples

The plugin is standalone and not part of any bundled scenario, so add a `datadisk` entry to a custom scenario directory `<dir>/<scenario>/scenario.yaml`.

```yaml
# ~/snc-scenarios/storage-baseline/scenario.yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: storage-baseline
  version: 1.0.0
  description: Custom storage node inspection
  minSncVersion: v0.6.2
spec:
  defaultProfile: fast
  profiles:
    fast:    { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: datadisk
      plugin: datadisk
      enabled: true
      options:
        devices:
          - /dev/sdb
          - /dev/sdc
        minCount: 2
        minSizeGiB: 500
        warnUsagePercent: 85
        failUsagePercent: 92
    - name: datadisk-nvme
      plugin: datadisk
      enabled: false
      options:
        devices:
          - "/dev/nvme[0-23]n1"
          - "/dev/nvme*n1"
        minCount: 2
```

```bash
# 1. Auto-discover data disks locally, checking dependency first
snc plugins update --yes
snc deps check --scenario storage-baseline --scenario-dir ~/snc-scenarios
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --yes --only-check datadisk

# 2. Override thresholds via CLI; list options accept comma-separated values
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --config nodes.yaml --yes \
  --only-check datadisk --install-deps \
  --check-param datadisk.devices=/dev/sdb,/dev/sdc \
  --check-param datadisk.mountPoints=/data,/var/lib/data \
  --check-param datadisk.minCount=2 \
  --check-param datadisk.minSizeGiB=1000 \
  --check-param datadisk.warnUsagePercent=80 \
  --check-param datadisk.failUsagePercent=90
```

## Notes

- Read-only: runs only `lsblk`, `df`, `findmnt` and `sudo smartctl -H`; never partitions, formats, mounts, writes, or runs performance/fio-style tests.
- Auto-discovery is intentionally conservative: only top-level `lsblk` entries with type `disk` and without the `loop`/`ram`/`zram`/`nbd`/`sr`/`fd`/`md` name prefixes are considered. If nothing matches (e.g. single-disk node), `data_discovery` is SKIP and the remaining data checks are SKIP — use explicit `devices`/`mountPoints` to inspect other block devices.
- In auto mode the root disk is identified from `lsblk`'s `/` mount point; swap-only disks are excluded.
- A raw/unmounted data disk yields `data_size` and `data_smart` results but `data_usage` SKIP (not FAIL). Explicit missing `mountPoints` is a `data_usage` FAIL.
- SMART unreadable results (permission, unsupported, virtual/RAID, unexpected command failure) are SKIP in this plugin, not ERROR; only PASS/FAIL/SKIP are emitted for `data_smart`.
- `data_usage` read-only detection relies on `findmnt`; if `findmnt` fails, a read-only filesystem will not be flagged as read-only by this plugin.
- `datadisk` is a one-shot snapshot; catalog/descriptor default durations are `fast=1m` / `durable=5m`, but no duration-based sampling occurs.
- Nodes must provide `lsblk`, `df`, `findmnt`; missing `lsblk` surfaces as `data_discovery` ERROR with the other checks skipped.
- Cross-node count consistency needs snc `v0.6.2` or newer; older hosts still run the data checks but ignore the consistency rule.
- Regex/glob patterns are anchored to a whole device alias and match only non-root physical data-disk candidates; list matching is deterministic and consumes no extra tools or permissions.
