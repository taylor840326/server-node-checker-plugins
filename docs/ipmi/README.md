English | [简体中文](README.zh-CN.md)

# ipmi

The `ipmi` plugin (category `bmc`, version `1.0.0`) performs **local-only**, read-only IPMI checks through `ipmitool` (executed with `sudo`): BMC accessibility (`ipmitool mc info`), sensor health (`ipmitool sdr elist`), System Event Log status (`ipmitool sel info` and `ipmitool sel list`), and informational FRU (`ipmitool fru print`) and chassis status (`ipmitool chassis status`). It never talks to a BMC over the network, never clears the SEL and never changes sensors, power state or thresholds. It is a standalone plugin not enabled in any bundled scenario.

## Checks and verdicts

The check is `ipmi` (plugin `ipmi`). Findings are reported under these metric names.

| Sub-check (metric) | PASS | WARN | FAIL | SKIP | ERROR |
| --- | --- | --- | --- | --- | --- |
| `bmc_info` | `ipmitool mc info` exits 0 (BMC accessible); manufacturer and firmware revision are parsed for evidence. | — | — | Only on early exit when no local IPMI device/unsupported is detected: all five sub-checks are SKIP. | `ipmitool` cannot be executed / not found (exit 126/127); a permission or privilege error (`permission denied`, `operation not permitted`, `insufficient privilege`, `requested privilege`); or another non-zero exit (e.g. IPMI session/RMCP failure). On ERROR, `sensors`, `sel`, `fru`, `chassis` are SKIP ("BMC inaccessible"). |
| `sensors` | `ipmitool sdr elist` exits 0 and sensor statuses contain no `nc`, `cr`, `nr` (all `ok`, or only `ns`/`unk`). | Any sensor status `nc` (non-critical). | Any sensor status `cr` (critical) or `nr` (non-recoverable). | `sdr elist` non-zero exit matching no-device/unsupported or containing `no sensor`/`not found`; or no parseable sensor records (`ok+nc+cr+nr == 0` and no bad statuses). SKIP-ALL early exit from `mc info` also skips sensors. | `sdr elist` fails to execute, is not found (exit 126/127), returns a permission error, or exits non-zero for another reason. |
| `sel` | `ipmitool sel info` exits 0, no overflow, and `sel list` shows no critical/non-recoverable events (or is empty/`no entries`). | SEL overflow (`Overflow` is `true`/`yes`/`1`, or `Percent Used >= 100`, or output contains `sel is full`/`sel full`), or any critical event in `sel list` (line contains `critical` but not `non-critical`, or contains `non-recoverable`, `nonrecoverable`, `fatal`, `unrecoverable`). | — | `sel info` non-zero exit matching no-device/`no entries`/`not supported`, or any other non-zero exit (message records exit code). SKIP-ALL early exit from `mc info` also skips SEL. | `sel info` fails to execute or `ipmitool` not found (exit 126/127), or a permission error. |
| `fru` | `ipmitool fru print` exits 0 with non-empty output (`record only`; FRU text is added to evidence). | — | — | Command fails, is empty, or SKIP-ALL/ERROR early exit. | — |
| `chassis` | `ipmitool chassis status` exits 0 with non-empty output (`record only`; first 20 lines added to evidence). | — | — | Command fails, is empty, or SKIP-ALL/ERROR early exit. | — |

Non-obvious behaviors:

- **Early-exit rules for `mc info`**: if `mc info` fails because `ipmitool` is missing or the run fails, `bmc_info` is ERROR and the other four are SKIP. If `mc info` exits non-zero, output text is inspected: permission/privilege patterns → `bmc_info` ERROR with the rest SKIP; no-device/unsupported patterns (`could not open device`, `no such file or directory`, `no such device`, `no ipmi`, `not supported`, `iphmi`, `interface not supported`, `no ipmi device`, `device not found`) → **all five sub-checks SKIP** (`ipmi_available=0`) with the same message; other errors (e.g. `Unable to establish IPMI v2 / RMCP+ session`) → `bmc_info` ERROR with the rest SKIP.
- **Sensor parsing**: each `sdr elist` line is split on `|`; at least 3 fields are required; the first field equal to `ok`, `nc`, `cr`, `nr`, `ns`, or `unk` (case-insensitive) is taken as the status. Header lines starting with `sensor` are skipped. `ns`/`unk` appear in the message/evidence but do not by themselves trigger WARN/FAIL (only `nc` → WARN, `cr`/`nr` → FAIL).
- **SEL details**: `sel list` is always attempted when `sel info` succeeds. Lines containing `no entries` or starting with `sel ` are ignored; up to 8 critical lines are included in the message. If `sel list` fails, a note is appended to the message (`sel list unavailable: ...` or `sel list failed to execute: ...`) but the verdict stays based on overflow/critical events. Empty `sel list` output with `no entries` is normal.
- Metrics: `ipmi_available` (`1` when `mc info` succeeded, else `0`), `sensor_nc`, `sensor_cr`, `sensor_nr`, `sel_entries` (parsed `Entries : N`), `sel_overflow` (`1`/`0`), `sel_critical`.

## Dependencies

| Tool | Minimum version | apt package | dnf package | Platforms | Used for |
| --- | --- | --- | --- | --- | --- |
| `ipmitool` | `1.8.18` | `ipmitool` | `ipmitool` | `linux/amd64`, `linux/arm64` | All checks: `mc info`, `sdr elist`, `sel info`, `sel list`, `fru print`, `chassis status` — every invocation uses `sudo` |

- `catalog.yaml` and `manifest.json` declare only `ipmitool >= 1.8.18` (version probed with `-V`).
- Every `ipmitool` command is executed with `sudo`. Target nodes need root/sudo (passwordless sudo/NOPASSWD or root for non-interactive runs).
- The BMC must be locally accessible via the kernel IPMI driver (`/dev/ipmi*`); the plugin uses `ipmitool`'s default local interface and offers no remote LAN/BMC connection options.
- Fetch/update plugin binaries: `snc plugins update --yes`.
- Check dependencies: `snc deps check --scenario <scenario> --scenario-dir <dir> [--config nodes.yaml]`.
- Automatic install: `snc deps install --scenario <scenario> --scenario-dir <dir> --yes`, or `snc check ... --install-deps --yes` (must be combined with `--yes`).
- Manual install: `sudo apt-get install -y ipmitool` (Debian/Ubuntu) or `sudo dnf install -y ipmitool` (RHEL/Fedora/Rocky family; EPEL not required per manifest).

## Options

**The `ipmi` plugin reads no plugin options.** Its `Collect` ignores the options map; any keys under `options:` in the scenario are ignored. The only related CLI control is the generic runner toggle `--check-param <check>.enabled=true|false` (for a check entry named `ipmi`, `--check-param ipmi.enabled=true`), which enables/disables the scenario check for that run before filtering. It is consumed by `snc`, not by the plugin.

| Option | Type | Default | Allowed values / range | Description |
| --- | --- | --- | --- | --- |
| — (none) | — | — | — | No plugin options are defined or read. |

## Usage examples

The plugin is standalone and not part of any bundled scenario, so add an `ipmi` entry to a custom scenario directory `<dir>/<scenario>/scenario.yaml`.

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
    - name: ipmi
      plugin: ipmi
      enabled: true
```

```bash
# 1. Check ipmitool dependency and run the IPMI check locally
snc plugins update --yes
snc deps check --scenario storage-baseline --scenario-dir ~/snc-scenarios
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --yes --only-check ipmi

# 2. Remote inventory: install ipmitool where missing and run only the IPMI check
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --config nodes.yaml --yes \
  --only-check ipmi --install-deps

# 3. Scenario with the check disabled by default; enable it for one run
#    (scenario entry: name: ipmi, plugin: ipmi, enabled: false)
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --config nodes.yaml --yes \
  --only-check ipmi --check-param ipmi.enabled=true
```

## Notes

- **Local-only**: the plugin runs `ipmitool` against the node's local IPMI device (`/dev/ipmi*`) using `sudo` with the default interface. It has no options for a remote BMC address, credentials, or LAN/LAN+ interface.
- **Read-only**: only `mc info`, `sdr elist`, `sel info`, `sel list`, `fru print` and `chassis status` are run; it does not clear the SEL, set sensor thresholds, power-cycle or reset the chassis.
- **No local IPMI device / unsupported platform** (common in VMs and containers): all five sub-checks are reported SKIP with `ipmi_available=0`, not FAIL. Missing `ipmitool` (126/127) or permission/communication errors produce `bmc_info` ERROR with the other checks SKIP.
- `fru` and `chassis` are informational (`record only`): they PASS when output is non-empty, otherwise SKIP, and never raise WARN/FAIL/ERROR.
- Sensor/SEL status parsing is text-heuristic (case-insensitive tokens/regexes); vendor-specific output formats may leave `sensors` SKIP ("no sensor data returned") if no token matches.
- `sel_entries`, `sensor_*` metrics stay `0` when their command fails or is skipped; this is the plugin's default metric value, not a healthy reading.
- `ipmi` is a one-shot snapshot; descriptor/catalog default durations are `fast=1m` / `durable=5m`.
