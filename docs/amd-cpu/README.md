English | [简体中文](README.zh-CN.md)

# amd-cpu

`amd-cpu` is the AMD EPYC CPU platform check (plugin version 1.0.0, category `platform`, order 50). It runs four read-only sub-checks per node: the CPU platform matches EPYC Rome, the `x2apic` CPU flag is enabled, SMT matches the expected state, and the cpufreq scaling governor matches the expected value. It reads `/proc/cpuinfo` and Linux `/sys/devices/system/cpu` entries only; nothing is modified and no sudo is required.

## Checks and verdicts

The plugin emits one finding per sub-check (a finding is emitted for PASS, WARN and SKIP alike), plus 0/1 data metrics. Its check item is `amd-cpu`; the metric label `cpu_model` carries the CPU model name and the evidence lists vendor, model, family and model number.

| Sub-check | Finding metric | PASS | WARN | SKIP | ERROR |
| --- | --- | --- | --- | --- | --- |
| CPU platform | `cpu_platform` | AMD EPYC Rome detected (expected `EPYC Rome`) | AMD CPU detected but not recognized as Rome (e.g. EPYC 9R14); expected `EPYC Rome` | non-AMD CPU; or `skipControl=true` on the control node | `/proc/cpuinfo` read failed / command failed |
| x2APIC | `x2apic` | `x2apic` present in CPU flags (expected `x2apic flag enabled`) | AMD CPU without the `x2apic` flag (enable x2APIC in BIOS) | same SKIP cases as above | — |
| SMT | `smt` | matches `expectedSmt` (`disabled`/`enabled`), or any known state when `expectedSmt=any` (`SMT is <state> (expected any)`) | state differs from `expectedSmt` (`disabled` expected but enabled, or `enabled` expected but disabled) | SMT state unreadable/unknown; non-AMD; `skipControl` on control; CPU info unavailable | — |
| Governor | `governor` | every CPU's `scaling_governor` equals `expectedGovernor` (case-insensitive) | any CPU governor differs from `expectedGovernor` | no readable `/sys/devices/system/cpu/cpu*/cpufreq/scaling_governor` files (`cpufreq interface unavailable`); non-AMD; `skipControl` on control; CPU info unavailable | — |

Data metrics (labels `cpu_model`, `cpu_vendor`): `cpu_platform_rome`, `x2apic`, `smt_enabled`, `governor_performance` — all `1` on PASS and `0` on WARN/SKIP.

Details of the rules:

- **CPU platform**: AMD detection requires `vendor_id` = `AuthenticAMD` (case-insensitive) or a model name containing `AMD`. Rome recognition is a heuristic: `cpu family` 23 + `model` 49, or an `EPYC` model-name token matching `7Bxx`, `7H12`, or a 4-character `7xx2` (e.g. `7F52`, `7F72`; used for EPYC 7002-series and OEM Rome parts). Anything else from AMD is WARN, not FAIL.
- **SMT**: reads `/sys/devices/system/cpu/smt/active` (fallback `smt/control`): `0`/`off`/`forceoff` → disabled, `1`/`on` → enabled, `notsupported` → disabled. If unavailable, falls back to `/sys/devices/system/cpu/cpu0/topology/thread_siblings_list`: containing `,` or `-` → enabled, otherwise disabled. If neither yields a state, the sub-check is SKIP.
- **Governor**: concatenates all readable `cpu*/cpufreq/scaling_governor` values, deduplicates and lowercases them. Empty output (no cpufreq interface, e.g. VM or kernel without scaling) → SKIP, not FAIL. Multiple distinct governors → WARN listing them.
- **skipControl**: when `skipControl=true` and the node is the control node (`role: control`), all four sub-checks are SKIP with note `control node skipped (skipControl=true)` and no CPU/sysfs reads run. Other nodes are still checked.

Check verdict aggregation follows the plugin findings protocol: worst finding verdict with rank ERROR > FAIL > WARN > PASS and SKIP lowest (all SKIP → SKIP; PASS + SKIP → PASS; any WARN → WARN; any ERROR → ERROR). No FAIL is produced by this plugin, and sub-check WARNs such as a non-Rome AMD CPU do not fail the check but do drive the verdict to WARN.

## Dependencies

No external tools or packages are required. The plugin only uses standard shell builtins/commands on the node (`cat`, `tr`, `sort`, `for` loop over sysfs globs) to read `/proc/cpuinfo` and `/sys/devices/system/cpu/*`; it needs no root/sudo and writes nothing. `snc deps check` / `snc deps install --install-deps` report nothing to install for this plugin. No `Requirements` are declared in the descriptor or `catalog.yaml`.

- Platforms: `linux/amd64`, `linux/arm64` (binaries `snc-plugin-amd-cpu-linux-{amd64,arm64}`).
- Install/use: nothing extra to install; deploy/update the plugin binary with `snc plugins update --yes`.

## Options

| Option | Type | Default | Allowed values / range | Description |
| --- | --- | --- | --- | --- |
| `cpuProfile` | string | `epyc-rome` | `epyc-rome` only | Target CPU platform profile. Any other value is a plugin configuration error (`unsupported cpuProfile ...`). |
| `expectedSmt` | string | `disabled` | `disabled`, `enabled`, `any` (case-insensitive; empty string falls back to default) | Expected SMT state for the `smt` sub-check. |
| `expectedGovernor` | string | `performance` | Non-empty string; compared case-insensitively with `scaling_governor` values | Expected cpufreq governor for every CPU. |
| `skipControl` | bool | `false` | `true`, `false` | When `true` and the node is the control node (`role: control`), all four sub-checks are SKIP and no checks run on that node. |

**How to set them**

- Scenario YAML: put keys under the check item's `options:` map (names are case-sensitive).
- CLI override: `snc check ... --check-param amd-cpu.<key>=<value>` (repeatable, non-duration). Values are parsed as int, then float, then bool, otherwise string — so `amd-cpu.expectedSmt=disabled`, `amd-cpu.expectedGovernor=performance`, `amd-cpu.skipControl=true`, `amd-cpu.cpuProfile=epyc-rome` all work.
- `--check-param amd-cpu.enabled=true|false` toggles the check item (consumed by `snc`, not a plugin option).
- Invalid values (`amd-cpu.cpuProfile=epyc-genoa`, `amd-cpu.expectedSmt=maybe`) fail the check with an option error before any node query.

## Usage examples

### 1. Bundled `amd-epyc` scenario

All four AMD plugins are bundled in the `amd-epyc` scenario (scenario repository `server-node-scenarios`, scenario version 1.0.0, `minSncVersion: v0.5.1`, checks `connectivity`, `amd-cpu`, `amd-memory`, `amd-numa`, `amd-iommu`):

```bash
snc check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --yes --only-check amd-cpu
```

### 2. Minimal custom scenario

The AMD plugins are not part of any other bundled scenario. Put this in `<dir>/amd-cpu-lab/scenario.yaml`:

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: amd-cpu-lab
  version: 1.0.0
  description: AMD EPYC CPU tuning check
  minSncVersion: v0.5.1
spec:
  defaultProfile: fast
  profiles:
    fast: { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: connectivity
      plugin: connectivity
      enabled: true
    - name: amd-cpu
      plugin: amd-cpu
      enabled: true
      options:
        cpuProfile: epyc-rome
        expectedSmt: disabled
        expectedGovernor: performance
        skipControl: false
```

```bash
snc check --scenario amd-cpu-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check amd-cpu
```

### 3. CLI overrides

```bash
# Accept any SMT state, expect powersave governor, skip the control node
snc check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --yes --only-check amd-cpu \
  --check-param amd-cpu.expectedSmt=any \
  --check-param amd-cpu.expectedGovernor=powersave \
  --check-param amd-cpu.skipControl=true
```

## Notes

- Read-only: reads `/proc/cpuinfo` and sysfs via shell commands; no sudo, no writes, no traffic.
- `skipControl=true` only skips the node whose role is `control`; worker nodes (`role: worker`, including nodes with omitted role in `nodes.yaml`) are still fully checked.
- Non-AMD hosts produce SKIP for all four sub-checks (they are not reported as FAIL); inspect the finding message/evidence to confirm the host is indeed non-AMD rather than unreadable.
- `expectedGovernor` accepts any string; setting an unusual value (e.g. `powersave`) will PASS only when every readable CPU reports that governor. Empty strings fall back to the default `performance`.
- The Rome detection is heuristic (family/model and model-name tokens). Other AMD EPYC generations (Rome not recognized) are WARN on `cpu_platform` while x2APIC/SMT/governor are still evaluated.
- If the node has no readable `scaling_governor` files (no cpufreq interface exposed, e.g. some VMs), `governor` is SKIP, not WARN.
- `cpuProfile` currently supports only `epyc-rome`; other profiles are configuration errors.
