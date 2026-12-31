English | [简体中文](README.zh-CN.md)

# dmi

The `dmi` plugin (category `hardware`, version `1.0.0`) inspects server identity and age from SMBIOS/DMI data with read-only commands: `dmidecode -s system-manufacturer` for the manufacturer, `dmidecode -s system-product-name` for the model, and a best-effort production date parsed from `dmidecode -t 1` (System Information), `dmidecode -t 11` (OEM Strings), and optionally `ipmitool fru print` as a fallback. It checks expected manufacturer/model values and derives the server age in years. The plugin is standalone and not enabled in any bundled scenario.

## Checks and verdicts

The check is `dmi` (plugin `dmi`). Findings are reported under these metric names.

| Sub-check (metric) | PASS | WARN | FAIL | SKIP | ERROR |
| --- | --- | --- | --- | --- | --- |
| `dmi_manufacturer` | `dmidecode -s system-manufacturer` succeeds, value is not empty/placeholder, and matches `expectedManufacturer` (when set). | Command succeeds but value is empty/placeholder (common on white-box/virtual hardware), or does not match `expectedManufacturer`. | — | — | `dmidecode` cannot be executed or exits non-zero for `system-manufacturer`. |
| `dmi_model` | `dmidecode -s system-product-name` succeeds, value is not empty/placeholder, and matches `expectedModel` (when set). | Command succeeds but value is empty/placeholder, or does not match `expectedModel`. | — | — | `dmidecode` cannot be executed or exits non-zero for `system-product-name`. |
| `production_date` | Parseable production date found and age `<= warnYears` (not in the future). | No parseable date found in DMI Type 1 / Type 11 OEM strings / IPMI FRU; or parsed date is in the future (`> now + 24h`); or age `> warnYears` (and `<= failYears`). | Parsed date age `> failYears`. | — | — |

Details:

- **Placeholder detection** (case-insensitive, after trimming): the value is empty, or equals/contains one of `to be filled by o.e.m.`, `to be filled by oem`, `default string`, `unknown`, `not specified`, `system manufacturer`, `system product name`, `none`, `n/a`, `not available`, `not present`, `empty`, `oem`.
- **Expected value matching**: `expectedManufacturer` / `expectedModel` are trimmed; when empty, any non-placeholder value matches. Matching is case-insensitive and true when the actual value equals or contains the expected string.
- **Production date sources**: candidates are collected in order from `dmidecode -t 1` and `dmidecode -t 11` (errors/empty output are ignored):
  - Any line (in Type 1) with a `:` whose label contains `mfg`, `manufactur`, `production`, `build date`, `produce date` or `date code` contributes the text after `:`; these labeled lines are tried first.
  - Type 1 lines with key `SKU Number`, `Version`, or a key starting with `String ` contribute their value.
  - Type 11 (OEM strings) contributes only labeled lines containing the keywords above.
  - If DMI yields no date, `ipmitool fru print` output lines containing `Mfg Date`, `Manufactur` or `Production Date` are tried (value after `:`, or the whole line if no colon). `ipmitool` is optional and not declared as a dependency; failures are ignored.
- **Date formats recognized**: `YYYY-MM-DD` / `YYYY/M/D` / `YYYY.M.D`; `M/D/YYYY` (1–2 digit month/day, 4-digit year); `YYYY年M月D日`; `YYYYMMDD` (8 digits starting with `20`); and textual month formats `Mon Jan 2 15:04:05 2006`, `Mon Jan _2 15:04:05 2006`, `Jan 2 2006`, `Jan _2 2006`. Invalid calendar dates are rejected.
- **Age calculation**: `age = now(UTC) - production_date(00:00 UTC)` in hours divided by `24 * 365.25`; metric `production_age_years` is rounded to 2 decimals. Verdict order: future (after `now + 24h`) → WARN; `age > failYears` → FAIL; `age > warnYears` → WARN; otherwise PASS. Equality with `warnYears`/`failYears` is not escalated to the next level.
- Metrics: `dmi_manufacturer_ok` (`1` PASS, `0` WARN; unset when ERROR), `dmi_model_ok` (same), `production_date_valid` (`1`/`0`), `production_age_years` (when date found). Labels: `manufacturer` and `model` (when read succeeds), `production_date` in `YYYY-MM-DD` (when found).

## Dependencies

| Tool | Minimum version | apt package | dnf package | Platforms | Used for |
| --- | --- | --- | --- | --- | --- |
| `dmidecode` | `3.0` | `dmidecode` | `dmidecode` | `linux/amd64`, `linux/arm64` | `dmi_manufacturer`, `dmi_model`, production date from Type 1 / Type 11 (run without sudo) |

- `catalog.yaml` and `manifest.json` declare only `dmidecode >= 3.0` (version probed with `--version`).
- `ipmitool` is an **optional** fallback for the production date only; it is not declared as a requirement and is invoked without sudo. If it is absent or fails, `production_date` simply relies on DMI/OEM data.
- Fetch/update plugin binaries: `snc plugins update --yes`.
- Check dependencies: `snc deps check --scenario <scenario> --scenario-dir <dir> [--config nodes.yaml]`.
- Automatic install: `snc deps install --scenario <scenario> --scenario-dir <dir> --yes`, or `snc check ... --install-deps --yes` (requires `--yes`).
- Manual install: `sudo apt-get install -y dmidecode` (Debian/Ubuntu) or `sudo dnf install -y dmidecode` (RHEL/Fedora/Rocky family; EPEL not required per manifest).
- No sudo is used by this plugin's commands; standard utility `dmidecode` is executed directly (non-interactive nodes still need the normal snc connectivity/sudo preflight).

## Options

| Option | Type | Default | Allowed values / range | Description |
| --- | --- | --- | --- | --- |
| `expectedManufacturer` | string | `""` (no expectation) | Any string. | If non-empty, `system-manufacturer` must equal or contain it (case-insensitive); otherwise `dmi_manufacturer` WARN. |
| `expectedModel` | string | `""` (no expectation) | Any string. | If non-empty, `system-product-name` must equal or contain it (case-insensitive); otherwise `dmi_model` WARN. |
| `warnYears` | int | `3` | `>= 0`, and `<= failYears` | Server age strictly greater than this (in years) → `production_date` WARN, when not already FAIL. |
| `failYears` | int | `5` | `>= warnYears` | Server age strictly greater than this (in years) → `production_date` FAIL. |

- All options are CLI-friendly scalars: set under scenario YAML `spec.checks[].options:` or override with `--check-param <check>.<key>=<value>`, where `<check>` is the check entry's `name` (use `dmi` if `name: dmi`).
- CLI `--check-param` values are parsed as int, then float, then bool, otherwise string. `--check-param <check>.enabled=true|false` toggles the scenario check for the run (handled by `snc`, not a plugin option).
- Validation: `warnYears < 0` or `failYears < warnYears` (or non-integer values) → plugin option error with `require 0 <= warnYears <= failYears`.

## Usage examples

The plugin is standalone and not part of any bundled scenario, so add a `dmi` entry to a custom scenario directory `<dir>/<scenario>/scenario.yaml`.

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
    - name: dmi
      plugin: dmi
      enabled: true
      options:
        expectedManufacturer: Dell Inc.
        expectedModel: PowerEdge
        warnYears: 3
        failYears: 5
```

```bash
# 1. Check dependencies and run the check locally
snc plugins update --yes
snc deps check --scenario storage-baseline --scenario-dir ~/snc-scenarios
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --yes --only-check dmi

# 2. Remote nodes: install dmidecode where missing and tighten the age thresholds
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --config nodes.yaml --yes \
  --only-check dmi --install-deps \
  --check-param dmi.expectedManufacturer="HPE" \
  --check-param dmi.expectedModel=ProLiant \
  --check-param dmi.warnYears=4 --check-param dmi.failYears=6
```

## Notes

- Read-only: only `dmidecode` queries (plus optional `ipmitool fru print`) are run; no BIOS/BMC/firmware settings are changed and nothing is written.
- Placeholder or generic DMI strings are common on white-box, OEM and virtual machines; the plugin reports them as WARN (not FAIL) on `dmi_manufacturer` / `dmi_model`.
- `dmidecode` requires a readable SMBIOS/DMI table; on systems without one (some VMs/containers or restricted environments) manufacturer/model are ERROR and `production_date` is WARN.
- Production date is best effort: many vendors do not expose it in Type 1/Type 11 OEM strings or IPMI FRU, so an absent date yields WARN (`production date readable`) rather than FAIL. The FRU fallback depends on `ipmitool` being installed and accessible, and runs without sudo.
- `warnYears` / `failYears` compare strictly (`>`); a date equal to the threshold is not escalated. Future dates (more than 24 hours ahead) are WARN.
- Server age uses the current UTC time and 365.25 days per year; the metric is rounded to two decimals.
- `dmi` is a one-shot snapshot; descriptor/catalog default durations are `fast=1m` / `durable=5m`.
- Because `dmidecode` runs directly without sudo, ensure the node's `dmidecode` can read SMBIOS (kernel exposes `/sys/firmware/dmi/tables` readable in typical setups); a failure produces ERROR on the manufacturer/model sub-checks.
