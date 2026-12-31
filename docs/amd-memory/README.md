English | [简体中文](README.zh-CN.md)

# amd-memory

`amd-memory` is the AMD EPYC memory population check (plugin version 1.0.0, category `memory`, order 60). It confirms the host is an AMD CPU, runs `dmidecode -t memory` and counts the populated DIMMs on each CPU socket, then compares each socket's DIMM count with `minDimmPerSocket`. Nothing is modified; the only privileged operation is reading `dmidecode` output.

## Checks and verdicts

The plugin emits findings with metric `dimm_per_socket` and expected `>= <minDimmPerSocket> DIMMs per socket` — one finding per socket (socket keys sorted, `unknown` when the socket cannot be parsed). Data metrics: `dimm_per_socket_min` (minimum DIMM count across sockets), `dimm_total` (populated DIMMs found), `sockets` (number of socket groups reported); metric label `cpu_model`.

| Verdict | Condition |
| --- | --- |
| PASS | The socket's populated DIMM count is `>= minDimmPerSocket`: message `socket <s>: <n> DIMMs installed`. With `minDimmPerSocket` set to `0`, a socket with 0 DIMMs also passes. |
| WARN | The socket's count is `< minDimmPerSocket`: message `socket <s>: <n> DIMMs installed; below minDimmPerSocket=<n>`. If `dmidecode` lists memory devices but none are populated, an `unknown` socket is reported with count `0` and evidence `no populated DIMMs found` (WARN when `minDimmPerSocket > 0`). |
| SKIP | The CPU is not AMD (`non-AMD CPU (<model>); AMD memory check skipped`); single SKIP finding, no dmidecode run. |
| ERROR | Any of: `minDimmPerSocket` is negative or not an integer (plugin option error, before node query); reading `/proc/cpuinfo` fails; `dmidecode -t memory` fails, exits non-zero, or its output has no `Memory Device` records. Single ERROR finding with metric `dimm_per_socket`, expected `>= <minDimmPerSocket>`. |

How the data is obtained and parsed:

- AMD detection is the shared helper: `/proc/cpuinfo` `vendor_id` = `AuthenticAMD` (case-insensitive) or the model name contains `AMD`.
- `dmidecode -t memory` is executed with sudo; each `Memory Device` block is a DIMM record. A block counts as populated when `Size` is non-empty and is neither `No Module Installed` / `Not Installed` nor prefixed with `0 `.
- The socket is taken from the first of `Bank Locator`, `Locator`, `Device Locator` that matches `node|socket|processor <N>` (case-insensitive, word boundary) or `P<N>`; if none match, the socket key is `unknown`.
- Evidence lists each populated DIMM (`socket=<s>`, locator, bank, size) and a summary (`dimm_total`, `dimm_per_socket_min`, `sockets`).
- Check-level verdict aggregation: worst finding verdict with rank ERROR > FAIL > WARN > PASS and SKIP lowest (all SKIP → SKIP; any WARN → WARN; any ERROR → ERROR). No FAIL is produced by this plugin.

## Dependencies

| Tool | Minimum version | apt | dnf | Where needed |
| --- | --- | --- | --- | --- |
| `dmidecode` | `3.0` | `dmidecode` | `dmidecode` | Every AMD node to inspect (run as root/sudo on the node) |

- Platforms: `linux/amd64`, `linux/arm64` (binaries `snc-plugin-amd-memory-linux-{amd64,arm64}`).
- `catalog.yaml` and the plugin descriptor declare `dmidecode >= 3.0` (apt/dnf package `dmidecode`); `manifest.json` has the matching `dmidecode` entry with version args `--version` and pattern `([0-9]+\.[0-9]+(\.[0-9]+)?)`. Missing or too-old `dmidecode` fails dependency preflight (exit 2) until fixed.
- Install with snc:

```bash
snc deps check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios --config nodes.yaml
snc deps install --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios --config nodes.yaml --yes
# or install missing dependencies right before a check:
snc check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --install-deps --yes --only-check amd-memory
```

`--install-deps` requires `--yes`. Manual installation: `apt-get install -y dmidecode` or `dnf install -y dmidecode` (root/sudo on target nodes).

- Run privileges: `dmidecode` is executed with sudo on the remote node because reading SMBIOS requires root. `/proc/cpuinfo` is read without sudo.

## Options

| Option | Type | Default | Allowed values / range | Description |
| --- | --- | --- | --- | --- |
| `minDimmPerSocket` | int | `8` | Integer `>= 0` | Minimum populated DIMMs required per CPU socket. Negative values are a plugin error (`minDimmPerSocket must be >= 0`); non-integer values fail option parsing. |

**How to set it**

- Scenario YAML: `options:` under the check item, e.g. `minDimmPerSocket: 12` (name is case-sensitive).
- CLI override: `snc check ... --check-param amd-memory.minDimmPerSocket=12` (value parsed as int).
- `--check-param amd-memory.enabled=true|false` toggles the check item (consumed by `snc`, not a plugin option).
- There are no list/map options for this plugin.

## Usage examples

### 1. Bundled `amd-epyc` scenario

All four AMD plugins are bundled in the `amd-epyc` scenario (scenario repository `server-node-scenarios`, scenario version 1.0.0, `minSncVersion: v0.5.1`):

```bash
snc check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --yes --only-check amd-memory
```

### 2. Minimal custom scenario

The AMD plugins are not part of any other bundled scenario. Put this in `<dir>/amd-mem-lab/scenario.yaml`:

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: amd-mem-lab
  version: 1.0.0
  description: AMD EPYC memory population check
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
    - name: amd-memory
      plugin: amd-memory
      enabled: true
      options:
        minDimmPerSocket: 12
```

```bash
snc check --scenario amd-mem-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check amd-memory
```

### 3. CLI override

```bash
# Require 12 DIMMs per socket instead of the default 8
snc check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --yes --only-check amd-memory \
  --check-param amd-memory.minDimmPerSocket=12
```

## Notes

- Read-only on the node: runs `dmidecode -t memory` (with sudo) and reads `/proc/cpuinfo`; no files or settings are changed.
- One finding is emitted per socket group; each socket is judged independently, so 8+8 DIMMs on two sockets with `minDimmPerSocket: 8` yields two PASS findings, while 8+4 yields one PASS and one WARN.
- Socket attribution relies on SMBIOS strings (`Bank Locator`, then `Locator`, then `Device Locator`); layouts that do not include `node`/`socket`/`processor <N>` or `P<N>` collapse into the `unknown` socket group.
- On VMs, containers or firmware with stripped SMBIOS memory records, `dmidecode` may fail or return no `Memory Device` records; that is reported as ERROR (not SKIP).
- A host with no populated DIMMs (e.g. only `No Module Installed` records) still reports `dimm_per_socket: 0` on the `unknown` socket, which is WARN under the default `minDimmPerSocket: 8`. Setting `minDimmPerSocket: 0` makes any socket count pass, but `dmidecode` failures remain ERROR.
- Non-AMD CPUs skip the check entirely without running `dmidecode`.
