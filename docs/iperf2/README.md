English | [简体中文](README.zh-CN.md)

# iperf2

`iperf2` is the Ethernet full-mesh throughput check (plugin version 2.0.0, category `network`, order 40). The `snc` runner orchestrates a pairwise test across all nodes in `nodes.yaml`: it starts an `iperf -i1 -s` server on every node in parallel, runs serial directed TCP tests one at a time, and compares the aggregate throughput (SUM) against the initiator NIC's negotiated link speed from `ethtool` (or an explicit `baselineMbps` override). It supports `same-device` full-mesh pairs (default) and `cross-device` pairs between differently named NICs in different subnets, including bond, VLAN and veth-style NIC names.

## Checks and verdicts

The plugin reports pairwise results, which are converted into findings with metric `iperf2_pair` and expected `>= <threshold>% of negotiated link speed`. Each directed test (forward, then reverse `-R`, for every node pair/NIC combination) receives its own verdict:

| Verdict | Condition | Details |
| --- | --- | --- |
| PASS | `utilization_percent >= thresholdPercent` | `utilization_percent = sum_mbps / baseline_mbps × 100`; exact equality passes. PASS rows are not emitted as findings. |
| FAIL | `utilization_percent < thresholdPercent` | Finding note `below <threshold>% target`; the remaining directed tests still run. |
| SKIP | Baseline speed cannot be determined | `ethtool` failed or returned no valid `Speed:` line (e.g. `Unknown!`), a reverse direction has no baseline, or the `baselineMbps` override is invalid. No `iperf` traffic is started for that direction; the note contains `retest required`. |
| ERROR | Configuration or runtime failure | Fewer than 2 nodes; missing explicit `role: control` node or loopback control address; missing/invalid `options.nics.<node>.<nic>` (node name, NIC name or address); `nics` in `nodes.yaml`; legacy `options.nic` or list/string `options.nics`; loopback/unreachable NIC address; invalid IP/CIDR; subnet mismatch in `same-device`; no different-NIC/different-subnet pair in `cross-device`; invalid option value; busy port / server startup failure; client non-zero exit, timeout or unparseable SUM. |

Check-level aggregation: `ERROR > FAIL > SKIP > PASS` (any ERROR → ERROR; else any FAIL → FAIL; else any SKIP → SKIP; else PASS). An all-SKIP check does not by itself make `snc` exit non-zero because it has no FAIL/ERROR. WARN is not produced by this plugin.

Metrics and report fields: per-direction plugin data `sum_mbps`, `baseline_mbps`, `utilization_percent`; runner-level counters `pairs_total`, `pairs_passed`, `pairs_failed`, `pairs_skipped`, `pairs_error`; pair rows carry `index`, `nic`, `clientNIC`, `serverNIC`, `from`, `to`, `reverse`, `client`, `server`, `state`, `sumMbps`, `baselineMbps`, `utilizationPercent`, `verdict`, `note`, `command`.

### How pairs are formed and measured

- All nodes in `nodes.yaml` (including the control node) participate, in file order. Tests run serially, one direction at a time; each node pair is tested forward and then reverse.
- `same-device` (default): `options.nics` is a node → NIC → address map. Every node must configure the same NIC name(s) with addresses in the same subnet; the tested NIC set is the union of configured NIC names. Every node pair `i < j` is tested forward (traffic from node `i` to node `j`) and reverse (`-R`, traffic from `j` to `i`; the baseline is the initiator node `j`'s NIC speed). A node missing a configured NIC name or having a subnet mismatch is a configuration ERROR.
- `cross-device`: candidates are pairs of different nodes (`i < j`), different NIC names and different subnets, drawn from all NICs configured per node in `options.nics` (there is no separate NIC filter option). If no valid pair exists, planning fails with a configuration ERROR.
- Addresses: `options.nics.<node>.<nic>` accepts a plain IP or `IP/prefix` (IPv4 or IPv6). Without a prefix, IPv4 defaults to `/24` and IPv6 to `/64`. Subnet comparison is CIDR-aware. Node names must exist in `nodes.yaml`; empty node maps, empty NIC names and empty/invalid addresses are rejected. `nodes.yaml` `nics` is rejected with a migration hint.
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
- Static binaries are preferred: `snc` downloads `iperf2-linux-<arch>` from the `tools-iperf2-2.2.2` GitHub Release and installs it as `/usr/local/bin/iperf`; `ethtool` uses the pinned static asset from `tools-ethtool-7.2` (shared with `nic-link`). Both are verified against the sha256 in `manifest.json` and re-probed after installation. If the GitHub asset or release is unavailable, installation falls back to apt, then dnf.
- Install with snc (dependencies are resolved from the plugin repository manifest, GitHub static assets first, then apt/dnf):

```bash
snc deps check --scenario example --config nodes.yaml
snc deps install --scenario example --config nodes.yaml --yes
# or install missing dependencies right before a check:
snc check --scenario example --config nodes.yaml --install-deps --yes
```

`--install-deps` must be combined with `--yes`. Manual static installation on `linux/amd64` (use the `arm64` asset names on ARM):

```bash
curl -fLO https://github.com/taylor840326/server-node-checker-plugins/releases/download/tools-iperf2-2.2.2/iperf2-linux-amd64
curl -fLO https://github.com/taylor840326/server-node-checker-plugins/releases/download/tools-ethtool-7.2/ethtool-linux-amd64
sudo install -m 0755 iperf2-linux-amd64 /usr/local/bin/iperf
sudo install -m 0755 ethtool-linux-amd64 /usr/local/bin/ethtool
iperf --version && ethtool --version
```

Manual package fallback: `apt-get install -y iperf ethtool` or `dnf install -y iperf ethtool` (root/sudo on the target nodes).

- The baseline probe runs `ethtool` with sudo; `iperf` server/client commands run without sudo. Nothing is written to the nodes, but the check generates TCP traffic.

## Options

| Option | Type | Default | Allowed values / range | Description |
| --- | --- | --- | --- | --- |
| `nics` | map: node name → (NIC name → address) | **required** | Non-empty map of nodes from `nodes.yaml` to non-empty maps of NIC names to plain IP or IP/CIDR | NIC addresses for every tested node/NIC. `same-device` tests the union of NIC names (each node must configure each name); `cross-device` uses every configured NIC and pairs different names in different subnets. Strictly typed: list, string, empty map, unknown node, empty NIC name or invalid address is rejected. Legacy `nic` is rejected. |
| `pairMode` | string | `same-device` | `same-device`, `cross-device` | Pairing strategy: same NIC name + same subnet, or different NIC names + different subnets. |
| `mode` | string | `full-mesh-serial` | empty or `full-mesh-serial` | Execution mode; `full-mesh-serial` is the only supported mode. |
| `port` | int | `5001` | `1`–`65535` | TCP port used by the iperf server and client. |
| `streams` | int | `32` | `>= 1` | iperf `-P` parallel streams. |
| `thresholdPercent` | float | `90` | `0 < x <= 100` | Minimum SUM/baseline utilization in percent for PASS; exact equality passes. |
| `threshold` | float | unset (falls back to `90`) | `0 < x <= 100` | Undocumented alias read by the client operation as a fallback when `thresholdPercent` is unset/invalid; it is not validated at plan time, so prefer `thresholdPercent`. |
| `baselineMbps` | number, or map of NIC name → number | unset (use initiator `ethtool` Speed) | Positive number(s) | Optional baseline override in Mbps. A scalar applies to all NICs; a per-NIC map lets each NIC have its own value (exact NIC key first, then normalized name). |

**How to set them**

- Scenario YAML: put keys under the check item's `options:` map (exact, case-sensitive names as above).
- CLI override: `snc check ... --check-param iperf2.<key>=<value>` (repeatable, non-duration options only). Values are parsed as int, then float, then bool, otherwise string; a value starting with `{` or `[` is parsed as JSON, so `nics` (and other object/array options) can be passed on the CLI. Invalid JSON exits 2.
  - `nics` example: `--check-param 'iperf2.nics={"snc-01":{"eth0":"10.24.8.11"},"snc-02":{"eth0":"10.24.8.12"}}'`.
  - `baselineMbps` accepts a scalar or a JSON object via CLI; the map form can also be set in scenario YAML `options:`.
  - `--check-param iperf2.enabled=true|false` toggles the check before filtering (this key is consumed by `snc`, not passed to the plugin).
- Per-direction duration is the check duration (scenario profile default or `--duration`), not an option; `iperf2.duration` is rejected by `--check-param` (use `--duration`).
- `options.nics` is required; for `cross-device` simply include all differently named NICs of each node in `options.nics`.

## Usage examples

### 1. Minimal custom scenario

`iperf2` is bundled only in the `example` scenario (disabled by default). Put a custom scenario at `<dir>/iperf2-lab/scenario.yaml`:

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: iperf2-lab
  version: 1.0.0
  description: Ethernet full-mesh throughput check
  minSncVersion: v0.7.0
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
        nics:
          snc-01: { eth0: 10.24.8.11, eth1: 10.25.8.11 }
          snc-02: { eth0: 10.24.8.12, eth1: 10.25.8.12 }
          snc-03: { eth0: 10.24.8.13, eth1: 10.25.8.13 }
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

### 2. `nodes.yaml` with explicit control node (NIC addresses live in the scenario)

At least 2 nodes are required; one node must have `role: control` with a reachable address. Do **not** put `nics` in `nodes.yaml` — since v0.7.0 it is rejected with a migration hint:

```yaml
apiVersion: snc/v1
kind: NodeConfig
nodes:
  - name: snc-01
    address: 10.24.8.11
    role: control
  - name: snc-02
    address: 10.24.8.12
  - name: snc-03
    address: 10.24.8.13
```

The matching `options.nics` map (same node names as `nodes.yaml`) is shown in example 1.

### 3. Bundled `example` scenario

`example` 1.0.3 (`minSncVersion: v0.7.0`) ships `iperf2` disabled with an `options.nics` example map (`snc-01`, `snc-02`, `snc-03` with `eth0`/`eth1`); replace the addresses with your nodes before enabling it:

```bash
# same-device on the configured NICs, 1m per direction
snc check --scenario example --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --only-check iperf2 \
  --check-param iperf2.enabled=true --duration 1m --yes
```

### 4. CLI overrides

```bash
# Override the whole nested nics map with JSON (node names must match nodes.yaml)
snc check --scenario iperf2-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check iperf2 \
  --check-param 'iperf2.nics={"snc-01":{"eth0":"10.24.8.11","eth1":"10.25.8.11"},"snc-02":{"eth0":"10.24.8.12","eth1":"10.25.8.12"}}' \
  --check-param iperf2.port=5201 \
  --check-param iperf2.streams=16 \
  --check-param iperf2.thresholdPercent=85 \
  --check-param iperf2.baselineMbps=25000
```

### 5. `cross-device` with different NIC names and subnets

`<dir>/iperf2-xdev/scenario.yaml`:

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: iperf2-xdev
  version: 1.0.0
  description: Cross-device Ethernet throughput check
  minSncVersion: v0.7.0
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
        nics:
          snc-01:
            bond0: 10.24.8.11/24
            eth1: 10.25.8.11/24
          snc-02:
            bond0: 10.26.8.12/24
            eth1: 10.25.8.12/24
        port: 5001
        streams: 32
        thresholdPercent: 90
        baselineMbps:
          bond0: 25000
          eth1: 10000
```

```yaml
# nodes.yaml: no nics field
apiVersion: snc/v1
kind: NodeConfig
nodes:
  - name: snc-01
    address: 10.24.8.11
    role: control
  - name: snc-02
    address: 10.24.8.12
```

```bash
snc check --scenario iperf2-xdev --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check iperf2
```

Valid cross-device pairs above: `snc-01 bond0 (10.24.8.0/24) ↔ snc-02 eth1 (10.25.8.0/24)` and `snc-01 eth1 ↔ snc-02 bond0 (10.26.8.0/24)`; same-name NICs and same-subnet combinations are skipped by the planner.

## Notes

- This check **generates TCP traffic** at full rate between nodes; it is not read-only in terms of network load. It does not modify files or configuration on the nodes.
- TCP only; there is no UDP option, and per-direction duration comes from `--duration` / scenario profiles (not from options).
- The default baseline is the negotiated `ethtool` speed of the initiator NIC. On bonds, VLANs and virtual functions the reported speed can be the parent/lower device speed; use `baselineMbps` (scalar or per-NIC map) when the negotiated speed is not the right reference. For VLAN/veth names the ethtool probe automatically tries the normalized/parent interface.
- `same-device` requires matching subnets for every tested NIC across all nodes; use explicit `/prefix` values (IPv4 default `/24`, IPv6 default `/64`) to control subnet comparison.
- In `cross-device`, every NIC configured under `options.nics` is a candidate; a node with an empty NIC map causes a configuration ERROR. Same-name or same-subnet combinations are not paired.
- An invalid or missing `ethtool` speed yields SKIP (`retest required`), not FAIL; check evidence/notes to distinguish unmeasurable links from slow links.
- A busy port or server startup failure aborts with ERROR before/at traffic start; a below-threshold direction only fails that direction while remaining tests continue.
- The runner requires an explicit `role: control` node; the auto-added local control node (`127.0.0.1`) is rejected for iperf2 because remote nodes cannot reach loopback.
- Bash/quoted NIC names with `@` (veth peers such as `veth0@if5`) are normalized for the ethtool probe by stripping `@...`; plain names, bonds and VLAN names are kept as entered.
