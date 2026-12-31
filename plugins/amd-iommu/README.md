English | [简体中文](README.zh-CN.md)

# amd-iommu

`amd-iommu` is the AMD EPYC IOMMU state check (plugin version 1.0.0, category `iommu`, order 80). It reports whether the IOMMU is active on the node and whether the kernel command line passes `iommu=pt` (pass-through), which bare-metal HPC deployments use to avoid IOMMU translation overhead. It reads `/proc/cpuinfo`, `/proc/cmdline`, `/sys/kernel/iommu_groups` and `/sys/class/iommu` only; nothing is modified and no sudo is required.

## Checks and verdicts

The plugin emits a single finding with metric `iommu_state` and 0/1 data metrics `iommu_enabled` and `iommu_pt`. The check item is `amd-iommu`.

| Verdict | Condition | Message / expected |
| --- | --- | --- |
| PASS (disabled) | Kernel cmdline contains `iommu=off` or `amd_iommu=off`, **or** no active IOMMU is present (`/sys/kernel/iommu_groups` has 0 entries and `/sys/class/iommu` has 0 entries) and the cmdline contains no enabling flag (`iommu=on|force|pt` or `amd_iommu=on`) | Expected `IOMMU disabled`; message `IOMMU is disabled (kernel command line: iommu=off/amd_iommu=off)` or `IOMMU is not enabled (no active IOMMU groups)`. `iommu_enabled=0`, `iommu_pt=0`. |
| PASS (enabled with pt) | IOMMU is active (groups > 0 or class > 0) and cmdline sets `iommu=pt` | Expected `IOMMU enabled with iommu=pt`; message `IOMMU is enabled with iommu=pt`. `iommu_enabled=1`, `iommu_pt=1`. |
| WARN | IOMMU is active but cmdline has no `iommu=pt` | Expected `IOMMU enabled with iommu=pt`; message `IOMMU is enabled but kernel command line has no iommu=pt; add iommu=pt or disable IOMMU for bare-metal HPC performance`. `iommu_enabled=1`, `iommu_pt=0`. |
| SKIP | Non-AMD CPU (`non-AMD CPU (<model>); AMD IOMMU check skipped`); `/proc/cpuinfo` read failure; `/proc/cmdline` read failure (`cannot read /proc/cmdline`); IOMMU sysfs read failure (`cannot read IOMMU sysfs`); **or** cmdline has an enabling flag (`iommu=on|force|pt` or `amd_iommu=on`) while sysfs shows no active IOMMU (`IOMMU command line flags present (<cmdline>) but no active IOMMU groups/class entries were found`) | Expected `IOMMU state`; message explains the reason. |
| ERROR | Not produced by this plugin — all read failures and inconsistencies are reported as SKIP | — |

Rule details and precedence:

- `/proc/cmdline` is tokenized on whitespace; `key=value` tokens are stored lowercased (duplicate keys: last value wins) and bare tokens are stored as `1`. `iommu=pt` → `iommu_pt=1`; `iommu=off` or `amd_iommu=off` → disabled; enabling flag = `iommu` in {`on`, `force`, `pt`} or `amd_iommu=on`.
- Decision order: (1) cmdline has `iommu=off`/`amd_iommu=off` → PASS disabled regardless of sysfs; (2) IOMMU not active but enabling flag present → SKIP; (3) IOMMU not active → PASS disabled; (4) IOMMU active and `iommu=pt` → PASS; (5) IOMMU active without `iommu=pt` → WARN.
- IOMMU "active" is determined by counting `/sys/kernel/iommu_groups/*` and `/sys/class/iommu/*` entries (missing directories count as 0).
- Check-level verdict for this single sub-check is simply its finding verdict. No FAIL is produced.

## Dependencies

No external tools or packages are required. The plugin reads `/proc/cpuinfo` and `/proc/cmdline` and runs a POSIX `sh -c` script using `ls -1` over `/sys/kernel/iommu_groups` and `/sys/class/iommu`. It needs no root/sudo and writes nothing. `snc deps check` / `snc deps install --install-deps` report nothing to install for this plugin; no `Requirements` are declared in the descriptor or `catalog.yaml`.

- Platforms: `linux/amd64`, `linux/arm64` (binaries `snc-plugin-amd-iommu-linux-{amd64,arm64}`).
- Install/use: nothing extra to install; update the plugin binary with `snc plugins update --yes`.

## Options

This plugin reads **no options**. The table below is intentionally empty apart from the note:

| Option | Type | Default | Allowed values / range | Description |
| --- | --- | --- | --- | --- |
| — | — | — | — | No plugin options are read. |

- Scenario YAML: an `options:` map may be omitted for the `amd-iommu` check item; scenario `options:` keys are not consumed by this plugin.
- CLI: `--check-param amd-iommu.enabled=true|false` toggles the check item before filtering (this key is consumed by `snc`, is not passed to the plugin, and is the only useful `--check-param` for `amd-iommu`).

## Usage examples

### 1. Bundled `amd-epyc` scenario

All four AMD plugins are bundled in the `amd-epyc` scenario (scenario repository `server-node-scenarios`, scenario version 1.0.0, `minSncVersion: v0.5.1`; checks `connectivity`, `amd-cpu`, `amd-memory`, `amd-numa`, `amd-iommu`):

```bash
snc check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --yes --only-check amd-iommu
```

### 2. Minimal custom scenario

The AMD plugins are not part of any other bundled scenario. Put this in `<dir>/amd-iommu-lab/scenario.yaml`:

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: amd-iommu-lab
  version: 1.0.0
  description: AMD EPYC IOMMU state check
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
    - name: amd-iommu
      plugin: amd-iommu
      enabled: true
```

```bash
snc check --scenario amd-iommu-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check amd-iommu
```

### 3. Toggling the check with `--check-param`

```bash
# Run amd-iommu on its own (enabled=true is the default when the check is enabled in the scenario)
snc check --scenario amd-iommu-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check amd-iommu \
  --check-param amd-iommu.enabled=true

# Skip amd-iommu while running the other checks of a scenario that enables it
snc check --scenario amd-iommu-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --check-param amd-iommu.enabled=false
```

## Notes

- Read-only: reads `/proc/cpuinfo`, `/proc/cmdline` and sysfs only; no sudo, no writes, no traffic.
- The check never emits FAIL or ERROR: read failures, non-AMD CPUs and cmdline/sysfs inconsistencies are all reported as SKIP with an explanatory message. Treat SKIP as "state not determined" and inspect the message; do not read it as healthy.
- An enabled IOMMU without `iommu=pt` is a WARN (performance recommendation to add `iommu=pt` or disable IOMMU on bare-metal HPC nodes), not a failure.
- `iommu=off`/`amd_iommu=off` on the cmdline reports PASS (disabled) even if sysfs exposes IOMMU groups/class entries; precedence is given to the explicit off flag.
- If the cmdline carries `iommu=on|force|pt` or `amd_iommu=on` but sysfs shows no active groups/class entries, the check is SKIP rather than guessing whether the IOMMU is truly enabled.
- Non-AMD CPUs are SKIP without reading cmdline/sysfs.
- `--check-param amd-iommu.enabled=true|false` only toggles the check item; the plugin itself takes no options.
