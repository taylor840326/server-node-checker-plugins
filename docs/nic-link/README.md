English | [简体中文](README.zh-CN.md)

# nic-link

`nic-link` performs read-only NIC checks: physical NIC auto-discovery, explicit interface enumeration (including `bond`, `veth`, and VLAN interfaces), link state, negotiated speed and duplex, MTU, and counter evidence. It generates no traffic and never changes NIC configuration.

## Checks and verdicts

`nic-link` reports its own findings (`Data.Findings`) for each sub-check: one finding per NIC per sub-check plus an enumeration finding. When a plugin reports findings, the host uses them directly and does not evaluate criteria rules; the check verdict is the worst finding verdict (`ERROR > FAIL > WARN > PASS`, with `SKIP` ranked lowest: all-SKIP => `SKIP`, PASS+SKIP => `PASS`).

Sub-checks:

| Sub-check (metric) | What is checked | PASS | WARN | FAIL | SKIP |
| --- | --- | --- | --- | --- | --- |
| `nic_enumeration` | NIC discovery: explicit `nics` list (plain, `bond`, VLAN, `veth` names; `name@ifN` display suffix normalized) or auto-discovery of physical non-loopback NICs from `/sys/class/net` | At least one NIC found and no explicit NIC missing | — | Any explicit NIC does not exist in `/sys/class/net` | Auto-discovery finds no physical non-loopback NIC (or explicit list yields no NIC and none missing) |
| `nic_link` | Link state from `/sys/class/net/<nic>/operstate`, `carrier`, and `ethtool <nic>` `Link detected` | `operstate=up` AND (`carrier=1` OR ethtool `Link detected: yes`), and ethtool does not report `Link detected: no` | — | Any NIC does not meet the PASS condition | No NIC to check |
| `nic_speed` | Negotiated speed and duplex from `ethtool <nic>`; for VLAN-style names, missing/unknown values may fall back to parent interfaces (`eth0.100.200` -> `eth0.100` -> `eth0`) | Speed known (target or fallback), not half duplex, and (if `minSpeedGbps > 0`) speed >= `minSpeedGbps` | Speed unknown/unavailable on target and all fallback candidates, OR duplex is half | Speed known (target or fallback), `minSpeedGbps > 0`, and speed < `minSpeedGbps` | No NIC to check |
| `nic_mtu` | MTU from `/sys/class/net/<nic>/mtu` | `expectedMtu > 0` and MTU equals expected; or `expectedMtu = 0` (record-only, even if unreadable) | `expectedMtu > 0` and MTU differs or is unreadable | — | No NIC to check |

Discovery and error handling:

- Auto-discovery (no `nics` option) scans `/sys/class/net/*`, skips `lo`, and selects interfaces that have a `device` link and are not under `/sys/devices/virtual/net/<name>`.
- Explicit discovery trims each name, strips a veth display suffix at the first `@` (`veth1a2b@if14` -> `veth1a2b`; `eth0.100@if3` -> `eth0.100`), and checks `/sys/class/net/<name>`. `bond` (`bond0`), VLAN (`eth0.100`, `bond0.100`) and kernel veth names (`veth1a2b`) are accepted. Duplicate normalized names are checked once; a name that is empty after normalization is reported missing without running discovery.
- A missing explicit NIC produces `FAIL` for `nic_enumeration` (listing the missing names; if other requested NICs exist, they are also listed and still checked). If all explicit NICs are missing, the other three sub-checks are `SKIP`.
- Link state and MTU are always checked on the named interface itself (`/sys/class/net/<nic>` and `ethtool <nic>`); only speed/duplex may use parent fallback.
- Speed/duplex fallback: when the target `ethtool <nic>` fails or reports speed/duplex as unknown/unavailable, and the NIC name ends in numeric dot suffix(es), the plugin tries parent names by repeatedly stripping one trailing `.N` suffix (nearest parent first). Only missing/unknown speed or duplex is filled from a parent; the parent's link state is never used, and a source parent's fields that are themselves unknown are ignored. Names without a numeric dot suffix (for example `bond0` or veth names) have no fallback candidates.
- If discovery itself cannot run or exits non-zero, `nic_enumeration` is `ERROR` and the other three sub-checks are `SKIP` ("NIC discovery failed").
- When there is no NIC to check, `nic_link`, `nic_speed`, and `nic_mtu` are `SKIP`.

Evidence and metrics:

- Metrics: `nic_count` (number of discovered/valid NICs) and `nic_up_count` (NICs whose link check passed).
- Evidence: per-NIC `operstate`, `carrier`, `mtu`, speed/duplex/link fields, and the `ethtool -S <nic>` counter lines (keys and values). When speed/duplex came from a parent interface, evidence appends `speed_source=<parent>` and the corresponding finding message notes `(speed/duplex via <parent>)`. Counters are always read from the named interface, are recorded as evidence only, and are never judged; if `ethtool -S <nic>` is unavailable, evidence notes `counters: unavailable`.
- Speed parsing accepts `Speed: <n>Mb/s` or `<n>Gb/s` (normalized to Gbps); an unavailable or `Unknown!` speed is reported as speed unknown.

## Dependencies

| Tool | Minimum version | Platforms | apt | dnf | Notes |
| --- | --- | --- | --- | --- | --- |
| `ethtool` | 5.0 | `linux/amd64`, `linux/arm64` | `ethtool` | `ethtool` | Declared in the plugin descriptor and `catalog.yaml`; `manifest.json` defines apt/dnf specs (no pinned release asset) |

Installation:

- `snc check ... --install-deps --yes` installs missing or version-unsatisfied dependency tools on target nodes during preflight, then re-probes them.
- Or check/install ahead of time with a scenario that includes `nic-link` (for example the custom scenario below): `snc deps check --scenario nic-link --scenario-dir ./scenarios --config nodes.yaml` and `snc deps install --scenario nic-link --scenario-dir ./scenarios --config nodes.yaml --yes`.
- Default source order is `auto`: GitHub Release static asset -> apt -> dnf; `--deps-source github|apt|dnf` can force a source. `nic-link` has no GitHub tool asset in `manifest.json`, so apt/dnf applies.

Privileges and side effects:

- The plugin's commands are read-only and are invoked without sudo (`ethtool <nic>`, `ethtool -S <nic>`, shell reads of `/sys/class/net` and `/sys/devices`). The plugin generates no traffic and does not modify links.
- As with every snc run, the runner's connectivity preflight still checks SSH/sudo/dependency readiness on the nodes.

## Options

| Option | Type | Default | Allowed values / range | Description |
| --- | --- | --- | --- | --- |
| `nics` | list of strings | empty (auto-discover) | Explicit interface names: plain (`eth0`), `bond` (`bond0`), VLAN (`eth0.100`, `bond0.100`) and `veth` (`veth1a2b` or display form `veth1a2b@if14`). As a CLI string, comma-separated (`eth0,eth1`); empty items are ignored | Explicit NIC list. When non-empty, only these NICs are checked and each normalized name must exist in `/sys/class/net`; when unset, all physical non-loopback NICs are auto-discovered (virtual interfaces are never auto-discovered) |
| `minSpeedGbps` | number (float) | `0` | `>= 0` (negative values fail option validation) | Minimum negotiated link speed in Gbps. `0` records the speed without a threshold; a known speed below the threshold is `FAIL` |
| `expectedMtu` | integer | `0` | `>= 0` (negative values fail option validation) | Expected MTU. `0` records the MTU without comparison (still `PASS`); with a positive value, a mismatch or unreadable MTU is `WARN` |

Option mechanics: scenario check entries set these under `options:`; the CLI overrides them with `--check-param <check>.<key>=<value>` (repeatable). Values from `--check-param` are typed as int, float, bool, otherwise string; list-of-string options such as `nics` also accept a comma-separated string (`--check-param nic-link.nics=bond0,veth1a2b@if14,eth0.100`). Map options can only be set in scenario YAML. `<check>.duration` is rejected (use `--duration`); `<check>.enabled=true|false` toggles a scenario check item before filtering. `nic-link` is duration-agnostic: it has no option that uses `--duration`.

Invalid option values (non-numeric numbers, or negative `minSpeedGbps` / `expectedMtu`) cause `Collect` to return an error.

## Usage examples

`nic-link` is not part of any bundled scenario. Create `<dir>/<scenario>/scenario.yaml`:

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: nic-link
  version: 1.0.0
  description: Read-only NIC link inspection
spec:
  defaultProfile: fast
  profiles:
    fast: { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: nic-link
      plugin: nic-link
      enabled: true
      options:
        nics: [bond0, "veth1a2b@if14", eth0.100]
        minSpeedGbps: 25
        expectedMtu: 1500
```

```bash
# Use the options from the scenario: bond0, veth1a2b (from display name veth1a2b@if14), eth0.100; 25 Gbps floor, MTU 1500
snc check --scenario nic-link --scenario-dir ./scenarios --only-check nic-link --yes

# Override options on the command line: only eth0, 10 Gbps floor, MTU 9000
snc check --scenario nic-link --scenario-dir ./scenarios --only-check nic-link \
  --check-param nic-link.nics=eth0 --check-param nic-link.minSpeedGbps=10 \
  --check-param nic-link.expectedMtu=9000 --yes

# Check a bond, a veth display name, and a VLAN interface; ethtool speed for the VLAN falls back to eth0 if needed
snc check --scenario nic-link --scenario-dir ./scenarios --only-check nic-link \
  --check-param nic-link.nics=bond0,veth1a2b@if14,eth0.100 --yes

# Check remote inventory nodes and install ethtool automatically if missing
snc check --scenario nic-link --scenario-dir ./scenarios --config nodes.yaml \
  --only-check nic-link --install-deps --yes
```

For auto-discovery and record-only thresholds, omit the `options:` block (or omit the individual keys) in the scenario YAML; the defaults are an empty `nics` list, `minSpeedGbps: 0`, and `expectedMtu: 0`. For example, a scenario without `options:` is run with `snc check --scenario nic-link --scenario-dir ./scenarios --only-check nic-link --yes`.

## Notes

- Read-only: no traffic is generated and no link configuration is changed; the plugin runs its commands without sudo (normal runner preflight still applies).
- `nic-link` is a standalone plugin and is not included in any bundled scenario (`example` or `amd-epyc`).
- Because the plugin emits `Data.Findings`, criteria rules and `--criteria` files do not affect its verdicts.
- A half-duplex link is `WARN` unless the speed is also below a configured `minSpeedGbps`, in which case the threshold check yields `FAIL`; an unknown speed is `WARN` even with `minSpeedGbps=0`.
- Explicit `nics` entries need only exist under `/sys/class/net`, so bond, VLAN and veth interfaces can be checked by name; auto-discovery selects only physical non-loopback interfaces (no `lo`; interfaces without a `device` link or under `/sys/devices/virtual/net` are excluded). To auto-discover virtual interfaces, list them explicitly in `nics`.
- Link state and MTU are always evaluated on the named interface. Speed/duplex fallback applies only to VLAN-style numeric dotted names, tries parent interfaces nearest-first, and only fills missing/unknown speed or duplex; evidence records `speed_source=<parent>` when a parent contributed. `veth1a2b@if14` is normalized to `veth1a2b`; `bond0.100` is treated as VLAN-style and may fall back to `bond0`.
- MTU mismatch is `WARN`, not `FAIL`. `ethtool -S` counters are evidence only.
- Option names are case-sensitive: `minSpeedGbps`, `expectedMtu`, `nics`.
