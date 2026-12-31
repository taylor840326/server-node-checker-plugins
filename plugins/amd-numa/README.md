English | [简体中文](README.zh-CN.md)

# amd-numa

`amd-numa` is the AMD EPYC NUMA topology check (plugin version 1.0.0, category `numa`, order 70). It performs four read-only sub-checks per node: it infers the NPS configuration from NUMA node count vs. CPU socket count and evaluates it against the IB link speed, records whether L3-as-NUMA is likely, validates the NUMA locality of InfiniBand HCAs, and scans PCIe devices for NUMA topology anomalies. It reads `/proc/cpuinfo` and `/sys` only; nothing is modified and no sudo is required.

## Checks and verdicts

All four sub-checks emit findings; data metrics are labelled with `cpu_model`.

| Sub-check | Finding metric | PASS | WARN | SKIP |
| --- | --- | --- | --- | --- |
| L3 as NUMA (record only) | `l3_as_numa` | Always PASS once AMD CPU and sysfs data are available; expected `record only`. Message records `nodes/socket` and whether L3-as-NUMA looks `enabled` or `disabled/heuristic` (data metric `l3_numa` = 1/0). | — | non-AMD CPU, CPU info unavailable, or sysfs collection failed |
| NPS inference | `nps` | Inferred NPS is 1, 2 or 4 and acceptable for the IB link speed: link speed `<= 100` Gb/s (any NPS, expected `≤100G link: any NPS`), or link speed `> 100` Gb/s with NPS 1 or 2 (expected `HDR 200G requires NPS1/2`). Data metric `nps` = inferred ratio. | Link speed `> 100` Gb/s with inferred NPS=4: `NPS=4 with <n> Gb/s link; HDR 200G recommends NPS1 or NPS2` | Inference unreliable or inputs missing (see below) |
| HCA NUMA affinity | `hca_numa_affinity` | Every IB device has a valid local NUMA node; expected `valid local NUMA node`, actual = number of valid HCAs, message `<ok>/<total> HCAs have a valid local NUMA node`. Metrics `hca_affinity_total`, `hca_affinity_ok`. | One finding per invalid HCA: `HCA <name>: <reason>` | No IB devices found under `/sys/class/infiniband` |
| PCIe NUMA topology | `pcie_numa` | At least one PCI device scanned and zero anomalies; expected `valid PCIe NUMA topology`, message `scanned <n> PCIe devices (<E> endpoints, <B> bridges); no NUMA topology anomalies`. Metrics `pcie_devices`, `pcie_anomalies`, `pcie_endpoints`, `pcie_bridges`. | One finding per anomalous PCI device: `PCIe device <bdf> (<vendor>:<device>, class <class>, driver <driver or ->): <reason>` | `/sys/bus/pci/devices` is unavailable, or no PCI devices were found |

Additional rules and error cases:

- **NPS inference**: topology ratio = number of NUMA nodes (`/sys/devices/system/node/node*/cpulist` entries) / number of CPU sockets (unique `physical_package_id` from `/proc/cpuinfo`). Mapping: 1 → NPS1, 2 → NPS2, 4 → NPS4. The sub-check is SKIP when the ratio cannot be computed, is `< 1`, is `> 4` (`L3 as NUMA appears enabled (nodes/socket > 4); NPS cannot be inferred reliably`), is not one of 1/2/4, or when the IB link speed is unavailable (`NPS=<n> inferred, but IB link speed is unavailable (set linkSpeedGbps or install active IB ports)`). A ratio `> 4` is what makes `l3_as_numa` record `enabled`; at or below 4 it records `disabled/heuristic`.
- **Link speed**: with `linkSpeedGbps: auto` the plugin takes the highest active port rate from `/sys/class/infiniband/*/ports/*/rate` (`X Gb/sec`). An explicit positive number overrides this. Speeds above 100 Gb/s are treated as the HDR 200G class for the NPS recommendation.
- **HCA affinity**: for each `/sys/class/infiniband/<dev>`, reads `device/numa_node`. Invalid when missing, `-1` (`numa_node = -1; firmware did not expose PCIe NUMA locality (_PXM/SRAT); check BIOS NUMA configuration`), a negative or non-integer value, a NUMA node that does not exist in sysfs, or a NUMA node whose `cpulist` is empty. If no NUMA node entries are available from sysfs, any non-negative integer is accepted without cross-check (`node number not cross-checked`). The plugin does not check port state or link rate for an HCA's validity.
- **PCIe scan**: each `/sys/bus/pci/devices/<bdf>` is inspected for vendor, device, class, driver, its `numa_node` and the upstream bridge/root complex `numa_node`. Devices whose class base is `0x06` are classified as bridges (`pcie_bridges`), the rest as endpoints (`pcie_endpoints`). Bridges with `numa_node` of `-1` or missing are tolerated informational only (`BridgeNoWarn`, never WARN). A WARN anomaly is recorded for any other device when: `numa_node` is missing / `-1` / non-integer / negative; the referenced NUMA node does not exist or has no CPUs; or the device's node differs from a valid upstream bridge/root-complex node (`device node <a> != upstream bridge/root complex node <b>`). The `numa_node = -1` reason text is the same firmware-exposure hint as for HCAs.
- **ERROR**: reading `/proc/cpuinfo` fails → finding with metric `numa_platform`, expected `AMD CPU`, message about read failure, while all four sub-checks are SKIP with message `CPU information unavailable`. The sysfs collection script fails (non-zero exit or error) → ERROR finding on `pcie_numa` (`valid PCIe NUMA topology`) while `nps_inference`, `l3_as_numa` and `hca_numa_affinity` are SKIP with message `sysfs unavailable`.
- **Non-AMD**: all four sub-checks are SKIP with message `non-AMD CPU (<model>); AMD NUMA checks skipped`; no `numa_platform` finding is emitted.
- **Check verdict aggregation**: worst finding verdict with rank ERROR > FAIL > WARN > PASS, SKIP lowest (all SKIP → SKIP; any WARN → WARN; any ERROR → ERROR). No FAIL is produced by this plugin. Multiple per-device/per-HCA WARNs are all emitted.

Evidence includes `cpu: <model>`, `<sockets>/<nu_nodes>` counts (`sockets=<n> nu_nodes=<n>`), the L3-as-NUMA message, `link_speed_gbps=<n> (auto=<true|false>)`, one line per HCA (`HCA <name>: numa_node=<n> valid` or `... invalid: <reason>`), and one line per PCI device (`PCIe <bdf> vendor=... device=... class=... driver=... numa_node=... upstream=... cpulist=... verdict=... reason=...`) plus a `PCIe summary: devices=... endpoints=... bridges=... anomalies=...` line.

## Dependencies

No external tools or packages are required. The plugin reads `/proc/cpuinfo` and runs a POSIX `sh -c` script that only `cat`/`ls`/loops over `/sys/devices/system/node`, `/sys/devices/system/cpu`, `/sys/class/infiniband`, `/sys/bus/pci/devices` and `/sys/class/infiniband/*/ports/*/rate`. No sudo, no writes, no traffic. `snc deps check` / `snc deps install --install-deps` report nothing to install for this plugin; no `Requirements` are declared in the descriptor or `catalog.yaml`.

- Platforms: `linux/amd64`, `linux/arm64` (binaries `snc-plugin-amd-numa-linux-{amd64,arm64}`).
- Install/use: nothing extra to install; update the plugin binary with `snc plugins update --yes`.

## Options

| Option | Type | Default | Allowed values / range | Description |
| --- | --- | --- | --- | --- |
| `linkSpeedGbps` | string | `auto` | `auto` (case-insensitive) or a positive number (e.g. `200`, `25.5`, as a string or number) | IB link speed in Gb/s used by the NPS recommendation. `auto` takes the highest active IB port rate from `/sys/class/infiniband/*/ports/*/rate`; an explicit value overrides it. Zero, negative, or non-numeric values are a plugin configuration error (`linkSpeedGbps must be auto or a positive number`). |

**How to set it**

- Scenario YAML: `options:` under the check item, e.g. `linkSpeedGbps: 200` or `linkSpeedGbps: auto` (name is case-sensitive).
- CLI override: `snc check ... --check-param amd-numa.linkSpeedGbps=200` or `--check-param amd-numa.linkSpeedGbps=auto`.
- `--check-param amd-numa.enabled=true|false` toggles the check item (consumed by `snc`, not a plugin option).
- There are no list/map options for this plugin.

## Usage examples

### 1. Bundled `amd-epyc` scenario

All four AMD plugins are bundled in the `amd-epyc` scenario (scenario repository `server-node-scenarios`, scenario version 1.0.0, `minSncVersion: v0.5.1`):

```bash
snc check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --yes --only-check amd-numa
```

### 2. Minimal custom scenario

The AMD plugins are not part of any other bundled scenario. Put this in `<dir>/amd-numa-lab/scenario.yaml`:

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: amd-numa-lab
  version: 1.0.0
  description: AMD EPYC NUMA topology check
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
    - name: amd-numa
      plugin: amd-numa
      enabled: true
      options:
        linkSpeedGbps: 200
```

```bash
snc check --scenario amd-numa-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check amd-numa
```

### 3. CLI overrides

```bash
# Assume a 200G HDR IB link (so NPS=4 is reported as WARN), then switch back to auto
snc check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --yes --only-check amd-numa \
  --check-param amd-numa.linkSpeedGbps=200

snc check --scenario amd-numa-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check amd-numa \
  --check-param amd-numa.linkSpeedGbps=auto
```

## Notes

- Read-only: only reads `/proc/cpuinfo` and `/sys`; no sudo, no writes, no traffic.
- NPS is inferred heuristically as `NUMA nodes / CPU sockets`; it is not read from BIOS. A ratio above 4 is treated as L3-as-NUMA and makes `nps_inference` SKIP rather than guess.
- `l3_as_numa` is always PASS when evaluated and is informational only (`record only`); it never drives the verdict by itself.
- Set `linkSpeedGbps: 200` (or the correct positive value) when `/sys/class/infiniband/*/ports/*/rate` is missing or inactive; without either source the NPS sub-check is SKIP.
- HCA affinity applies only to InfiniBand devices under `/sys/class/infiniband`; hosts without IB skip that sub-check. `numa_node = -1` is the typical firmware warning for HCAs and PCIe devices.
- PCIe bridge/root-port `numa_node` of `-1` or missing is tolerated (common when firmware does not describe bridge locality), while endpoints and bridges with real values are checked for validity and node consistency with their upstream bridge.
- A missing `/sys/bus/pci/devices` (e.g. minimal VM/container) only skips `pcie_numa`; the other sub-checks still evaluate.
- When the sysfs collection fails, `pcie_numa` reports ERROR and the other three sub-checks are SKIP; when `/proc/cpuinfo` fails, the ERROR is reported on `numa_platform` and all four are SKIP.
