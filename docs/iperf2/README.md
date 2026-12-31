English | [简体中文](README.zh-CN.md)

# iperf2

`iperf2` is the Ethernet full-mesh throughput check (plugin version 1.1.0, category `network`, order 40). The `snc` runner orchestrates a pairwise test across all nodes in `nodes.yaml`: it starts an `iperf -i1 -s` server on every node in parallel, runs serial directed TCP tests one at a time, and compares the aggregate throughput (SUM) against the initiator NIC's negotiated link speed from `ethtool` (or an explicit `baselineMbps` override). It supports `same-device` full-mesh pairs (default) and `cross-device` pairs between differently named NICs in different subnets, including bond, VLAN and veth-style NIC names.

## Checks and verdicts

The plugin reports pairwise results, which are converted into findings with metric `iperf2_pair` and expected `>= <threshold>% of negotiated link speed`. Each directed test (forward, then reverse `-R`, for every node pair/NIC combination) receives its own verdict:

| Verdict | Condition | Details |
| --- | --- | --- |
| PASS | `utilization_percent >= thresholdPercent` | `utilization_percent = sum_mbps / baseline_mbps × 100`; exact equality passes. PASS rows are not emitted as findings. |
| FAIL | `utilization_percent < thresholdPercent` | Finding note `below <threshold>% target`; the remaining directed tests still run. |
| SKIP | Baseline speed cannot be determined | `ethtool` failed or returned no valid `Speed:` line (e.g. `Unknown!`), a reverse direction has no baseline, or the `baselineMbps` override is invalid. No `iperf` traffic is started for that direction; the note contains `retest required`. |
| ERROR | Configuration or runtime failure | Fewer than 2 nodes; missing explicit `role: control` node or loopback control address; missing `nics.<nic>`; loopback/unreachable NIC address; invalid IP/CIDR; duplicate NICs; `nic` and `nics` both set; subnet mismatch in `same-device`; no different-NIC/different-subnet pair in `cross-device`; invalid option value; busy port / server startup failure; client non-zero exit, timeout or unparseable SUM. |

Check-level aggregation: `ERROR > FAIL > SKIP > PASS` (any ERROR → ERROR; else any FAIL → FAIL; else any SKIP → SKIP; else PASS). An all-SKIP check does not by itself make `snc` exit non-zero because it has no FAIL/ERROR. WARN is not produced by this plugin.

Metrics and report fields: per-direction plugin data `sum_mbps`, `baseline_mbps`, `utilization_percent`; runner-level counters `pairs_total`, `pairs_passed`, `pairs_failed`, `pairs_skipped`, `pairs_error`; pair rows carry `index`, `nic`, `clientNIC`, `serverNIC`, `from`, `to`, `reverse`, `client`, `server`, `state`, `sumMbps`, `baselineMbps`, `utilizationPercent`, `verdict`, `note`, `command`.

### How pairs are formed and measured

- All nodes in `nodes.yaml` (including the control node) participate, in file order. Tests run serially, one direction at a time; each node pair is tested forward and then reverse.
- `same-device` (default): for each tested NIC key (`nic`, or every name in `nics`), every node must configure `nics.<name>` with an address in the same subnet. Every node pair `i < j` is tested forward (traffic from node `i` to node `j`) and reverse (`-R`, traffic from `j` to `i`; the baseline is the initiator node `j`'s NIC speed).
- `cross-device`: candidates are pairs of different nodes (`i < j`), different NIC names and different subnets. If `nic`/`nics` are given, only those NIC names are considered (a node without any of them is an error); otherwise all `nics` keys configured for each node are used. If no valid pair exists, planning fails with a configuration ERROR.
- Addresses: `nodes[].nics.<name>` accepts a plain IP or `IP/prefix` (IPv4 or IPv6). Without a prefix, IPv4 defaults to `/24` and IPv6 to `/64`. Subnet comparison is CIDR-aware.
- Server: `iperf -i1 -s -p <port>` on every node, kept alive for the whole check; it is ready when its output contains `listening`. Client: `iperf -c <serverAddress> -B <clientAddress> -i 1 -t <durationSec> -P <streams> -p <port> -f m`, plus `-R` for reverse. The protocol is TCP only (there is no UDP option).
- Baseline lookup (initiator = source node of the direction): explicit `baselineMbps` override first, otherwise `ethtool <nic>` `Speed:` (Mb/s; Gb/s converted) on the initiator node. For veth-style names an `@...` suffix is stripped; for VLAN-style `.` names the probe falls back to the parent interface (e.g. `eth1.3100` → `eth1`). If no valid speed is found, the direction is SKIP with `retest required`.
- Bandwidth parsing: the last `<number> [K|M|G]bits/sec` value in the iperf client output (the final `SUM` line; for a single stream without `SUM`, the last rate). K/G units are converted to Mbps.
- Timeouts: check timeout = number of directed tests × per-direction duration + 3 minutes per NIC; each client test runs with timeout duration + 30 s.

## Dependencies

| Tool | Minimum version | apt | dnf | Where needed |
| --- | --- | --- | --- | --- |
| `iperf` (iperf2) | `2.1.0` | `iperf` | `iperf` | All participating nodes (`-R` requires iperf2 >= 2.1.0) |
| `ethtool` | `1.0` | `ethtool` | `ethtool` | All participating nodes (initiator baseline probe) |

- Platforms: `linux/amd64`, `linux/arm64` (plugin binaries `snc-plugin-iperf2-linux-{amd64,arm64}`).
- `catalog.yaml` and the plugin descriptor declare `iperf >= 2.1.0` and `ethtool >= 1.0` with apt/dnf packages `iperf` and `ethtool`. `manifest.json` also holds a shared `ethtool` specification with `minVersion: 5.0` (used by `nic-link`); the iperf2 requirement itself is `ethtool >= 1.0`.
- Install with snc (dependencies are resolved from the plugin repository manifest and apt/dnf):

```bash
snc deps check --scenario example --config nodes.yaml
snc deps install --scenario example --config nodes.yaml --yes
# or install missing dependencies right before a check:
snc check --scenario example --config nodes.yaml --install-deps --yes
```

`--install-deps` must be combined with `--yes`. Manual installation: `apt-get install -y iperf ethtool` or `dnf install -y iperf ethtool` (root/sudo on the target nodes).

- The baseline probe runs `ethtool` with sudo; `iperf` server/client commands run without sudo. Nothing is written to the nodes, but the check generates TCP traffic.

## Options

| Option | Type | Default | Allowed values / range | Description |
| --- | --- | --- | --- | --- |
| `nic` | string | `eth0` in `same-device`; omitted = all configured NICs in `cross-device` | Non-empty NIC name, e.g. `eth0`, `eth1`, `bond0`, `eth1.3100`, veth-style names | Single tested NIC key. Mutually exclusive with `nics`. |
| `nics` | list of strings | unset | Non-empty list of NIC names; duplicates rejected; empty entries ignored; mutually exclusive with `nic` | Multiple tested NIC keys. In `same-device`, each NIC is tested full-mesh serially; in `cross-device`, it restricts candidates to these names (each node must have at least one). CLI accepts a comma-separated string. |
| `pairMode` | string | `same-device` | `same-device`, `cross-device` | Pairing strategy: same NIC name + same subnet, or different NIC names + different subnets. |
| `mode` | string | `full-mesh-serial` | empty or `full-mesh-serial` | Execution mode; `full-mesh-serial` is the only supported mode. |
| `port` | int | `5001` | `1`–`65535` | TCP port used by the iperf server and client. |
| `streams` | int | `32` | `>= 1` | iperf `-P` parallel streams. |
| `thresholdPercent` | float | `90` | `0 < x <= 100` | Minimum SUM/baseline utilization in percent for PASS; exact equality passes. |
| `threshold` | float | unset (falls back to `90`) | `0 < x <= 100` | Undocumented alias read by the client operation as a fallback when `thresholdPercent` is unset/invalid; it is not validated at plan time, so prefer `thresholdPercent`. |
| `baselineMbps` | number, or map of NIC name → number | unset (use initiator `ethtool` Speed) | Positive number(s) | Optional baseline override in Mbps. A scalar applies to all NICs; a per-NIC map lets each NIC have its own value (exact NIC key first, then normalized name). |

**How to set them**

- Scenario YAML: put keys under the check item's `options:` map (exact, case-sensitive names as above).
- CLI override: `snc check ... --check-param iperf2.<key>=<value>` (repeatable, non-duration options only). Values are parsed as int, then float, then bool, otherwise string.
  - `nics` accepts a comma-separated string: `--check-param iperf2.nics=eth0,eth1`.
  - `baselineMbps` accepts a scalar via CLI (`--check-param iperf2.baselineMbps=25000`); the per-NIC map form can only be set in scenario YAML `options:`.
  - `--check-param iperf2.enabled=true|false` toggles the check before filtering (this key is consumed by `snc`, not passed to the plugin).
- Per-direction duration is the check duration (scenario profile default or `--duration`), not an option; `iperf2.duration` is rejected by `--check-param` (use `--duration`).
- For `cross-device`, note that the bundled `example` scenario presets `options.nic: eth0`; since `nic` and `nics` are mutually exclusive and cross-device needs at least two differently named NICs across nodes, use a custom scenario without `nic` (or remove `nic` from the scenario) for cross-device runs.

## Usage examples

### 1. Minimal custom scenario

`iperf2` is not available in any standalone bundled scenario other than the `example` scenario (where it is disabled by default). Put a custom scenario at `<dir>/iperf2-lab/scenario.yaml`:

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: iperf2-lab
  version: 1.0.0
  description: Ethernet full-mesh throughput check
  minSncVersion: v0.5.0
spec:
  defaultProfile: fast
  profiles:
    fast: { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: connectivity
      plugin: connectivity
      enabled: true
    - name: iperf2
      plugin: iperf2
      enabled: true
      options:
        nic: eth0
        pairMode: same-device
        port: 5001
        streams: 32
        thresholdPercent: 90
        mode: full-mesh-serial
```

```bash
snc check --scenario iperf2-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check iperf2
```

### 2. `nodes.yaml` with explicit control node and NIC addresses (required)

At least 2 nodes are required; one node must have `role: control` with a reachable address, and every participating node needs a `nics` entry for every tested NIC:

```yaml
apiVersion: snc/v1
kind: NodeConfig
nodes:
  - name: snc-01
    address: 10.24.8.11
    role: control
    nics: { eth0: 10.24.8.11, eth1: 10.25.8.11 }
  - name: snc-02
    address: 10.24.8.12
    nics: { eth0: 10.24.8.12, eth1: 10.25.8.12 }
  - name: snc-03
    address: 10.24.8.13
    nics: { eth0: 10.24.8.13, eth1: 10.25.8.13 }
```

### 3. Bundled `example` scenario

The `example` scenario (`minSncVersion: v0.5.0`) ships `iperf2` disabled with `options.nic: eth0`:

```bash
# same-device on eth0, 1m per direction
snc check --scenario example --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --only-check iperf2 \
  --check-param iperf2.enabled=true --duration 1m --yes
```

### 4. CLI overrides

```bash
# Two NICs (same-device), custom threshold/streams/port and scalar baseline
snc check --scenario iperf2-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check iperf2 \
  --check-param iperf2.nics=eth0,eth1 \
  --check-param iperf2.port=5201 \
  --check-param iperf2.streams=16 \
  --check-param iperf2.thresholdPercent=85 \
  --check-param iperf2.baselineMbps=25000
```

### 5. `cross-device` with different NIC names and subnets

`<dir>/iperf2-xdev/scenario.yaml` (no `nic`/`nics` preset):

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: iperf2-xdev
  version: 1.0.0
  description: Cross-device Ethernet throughput check
  minSncVersion: v0.5.0
spec:
  defaultProfile: fast
  profiles:
    fast: { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: iperf2
      plugin: iperf2
      enabled: true
      options:
        pairMode: cross-device
        port: 5001
        streams: 32
        thresholdPercent: 90
```

```yaml
# nodes.yaml for cross-device: differently named NICs in different subnets,
# plus a per-NIC baselineMbps map (valid only in scenario YAML options:)
apiVersion: snc/v1
kind: NodeConfig
nodes:
  - name: snc-01
    address: 10.24.8.11
    role: control
    nics:
      bond0: 10.24.8.11/24
      eth1.3100: 10.25.8.11/24
  - name: snc-02
    address: 10.24.8.12
    nics:
      bond0: 10.26.8.12/24
      eth1.3100: 10.25.8.12/24
```

```yaml
# per-NIC baselineMbps inside the custom scenario's iperf2 options:
options:
  pairMode: cross-device
  baselineMbps:
    bond0: 25000
    eth1.3100: 10000
```

```bash
snc check --scenario iperf2-xdev --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check iperf2 \
  --check-param iperf2.nics=bond0,eth1.3100
```

Valid cross-device pairs above: `snc-01 bond0 (10.24.8.0/24) ↔ snc-02 eth1.3100 (10.25.8.0/24)` and `snc-01 eth1.3100 ↔ snc-02 bond0 (10.26.8.0/24)`; same-name NICs and same-subnet combinations are skipped by the planner.

## Notes

- This check **generates TCP traffic** at full rate between nodes; it is not read-only in terms of network load. It does not modify files or configuration on the nodes.
- TCP only; there is no UDP option, and per-direction duration comes from `--duration` / scenario profiles (not from options).
- The default baseline is the negotiated `ethtool` speed of the initiator NIC. On bonds, VLANs and virtual functions the reported speed can be the parent/lower device speed; use `baselineMbps` (scalar or per-NIC map) when the negotiated speed is not the right reference. For VLAN/veth names the ethtool probe automatically tries the normalized/parent interface.
- `same-device` requires matching subnets for every tested NIC across all nodes; use explicit `/prefix` values (IPv4 default `/24`, IPv6 default `/64`) to control subnet comparison.
- In `cross-device`, an explicitly selected NIC list restricts each node to those names; a node that has none of them causes a configuration ERROR. With no `nic`/`nics`, all `nics` keys configured on each node are candidates, and a node with an empty `nics` map is an error.
- An invalid or missing `ethtool` speed yields SKIP (`retest required`), not FAIL; check evidence/notes to distinguish unmeasurable links from slow links.
- A busy port or server startup failure aborts with ERROR before/at traffic start; a below-threshold direction only fails that direction while remaining tests continue.
- The runner requires an explicit `role: control` node; the auto-added local control node (`127.0.0.1`) is rejected for iperf2 because remote nodes cannot reach loopback.
- Bash/quoted NIC names with `@` (veth peers such as `veth0@if5`) are normalized for the ethtool probe by stripping `@...`; plain names, bonds and VLAN names are kept as entered.
