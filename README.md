English | [简体中文](README.zh-CN.md)

# server-node-checker-plugins

Official plugin repository for [snc (server-node-checker)](https://github.com/taylor840326/server-node-checker).

Release binaries: [plugins-v0.1.9](https://github.com/taylor840326/server-node-checker-plugins/releases/tag/plugins-v0.1.9)
(`snc-plugin-<name>-linux-{amd64,arm64}` for all 15 plugins + `SHA256SUMS`).
`snc` ships with the `official` repository pre-registered; run `snc plugins update --yes` once to download and verify these binaries.

Plugins are standalone executables implementing snc's stdio plugin protocol
(see `pkg/plugin/protocol.go` in the main repository). `snc` downloads the
platform-specific binaries from this repository's GitHub Releases, verifies
their SHA-256 against `catalog.yaml`, and dispatches them to each node.

## Layout

```
catalog.yaml                 plugin catalog (protocol v1)
manifest.json                external tool manifest (GitHub Release assets for stress-ng, iperf2/iperf and ethtool + apt/dnf fallback specs)
plugins/<name>/              plugin implementation (package <name>)
docs/<name>/                 plugin README.md / README.zh-CN.md (English / 简体中文)
skills/<name>/SKILL.md       bilingual Agent Skill for the plugin (English + 中文)
cmd/snc-plugin-<name>/       executable entry (pluginmain.Main)
scripts/build.sh             static linux/amd64 + linux/arm64 plugin build
scripts/build-stress-ng.sh   static Linux stress-ng build (tools release)
scripts/build-iperf2.sh      Linux static iperf2 build script (tool release)
scripts/build-ethtool.sh      Linux static ethtool build script (tool release)
```

## Plugins

| name | version | description |
|------|---------|-------------|
| connectivity | 1.0.0 | connection / kernel probe |
| stress-ng-cpu | 2.0.0 | CPU saturation stress check (stress-ng); check id `cpu` |
| stress-ng-mem | 2.0.0 | memory saturation stress check (stress-ng); check id `memory` |
| iperf2 | 1.1.0 | Ethernet throughput check (iperf2 + ethtool, runner-orchestrated pairwise; `same-device` full-mesh or `cross-device` different-NIC/different-subnet pairs; bond/VLAN/veth NIC names) |
| example | 1.0.0 | demo plugin (not referenced by the example scenario) |
| amd-cpu | 1.0.0 | AMD EPYC CPU platform, x2APIC, SMT and cpufreq governor |
| amd-memory | 1.0.0 | AMD EPYC DIMM count per socket (dmidecode) |
| amd-numa | 1.0.0 | AMD EPYC NPS, L3 as NUMA, HCA affinity and PCIe NUMA scan |
| amd-iommu | 1.0.0 | AMD EPYC IOMMU state and iommu=pt |
| sysdisk | 1.0.0 | system disk identity/capacity/usage/SMART |
| datadisk | 1.1.0 | data disk discovery (literal/regex/glob), cross-node count consistency, capacity/mount/usage/SMART |
| host-baseline | 1.0.0 | OS/kernel, time sync, hugepages, swap, optional sysctls |
| dmi | 1.0.0 | server manufacturer, model, production date/age |
| nic-link | 1.1.0 | NIC enumeration, link, speed/duplex, MTU, counters; explicit bond/VLAN/veth names |
| ipmi | 1.0.0 | local IPMI BMC access, sensors, SEL, FRU, chassis |

The four `amd-*` plugins are used by the `amd-epyc` scenario in the
[scenario repository](https://github.com/taylor840326/server-node-scenarios)
(`v1.1.0`). `sysdisk`, `datadisk`, `host-baseline`, `dmi`, `nic-link` and
`ipmi` are standalone plugins and are not part of any bundled scenario yet.

## Documentation & Agent Skills

Every plugin is documented in two languages under `docs/<name>/` and has a
matching Agent Skill:

- `docs/<name>/README.md` (English) and `docs/<name>/README.zh-CN.md` (简体中文):
  purpose, checks and verdict rules, external dependencies, every option
  (type, default, allowed values, description) and copy-paste usage examples.
- `skills/<name>/SKILL.md`: bilingual Agent Skill with `name` / `description`
  YAML frontmatter and `## English` + `## 中文` sections, linking back to both
  READMEs.

The repository quality gate `TestPluginDocsComplete` (in `docs_test.go`) runs
in CI and in the release workflow. It fails if a catalog plugin is missing
either README or its SKILL.md, if required sections or frontmatter are absent,
or if an option read from plugin source is not documented. See
[CONTRIBUTING.md](CONTRIBUTING.md) before adding or changing a plugin.

## Release

Push a tag `plugins-vX.Y.Z` (or run the "Release plugin binaries" workflow).
The workflow builds every `cmd/snc-plugin-*` plugin as static
`snc-plugin-<name>-linux-{amd64,arm64}` binaries, publishes them as release assets, and writes the pinned
SHA-256 checksums back into `catalog.yaml`. Every release must include a
changelog at `.github/release-notes/<tag>.md` (for example
`.github/release-notes/plugins-v0.1.3.md`); the workflow fails if that file is
missing. Tool releases use `.github/release-notes/tools-stress-ng-<version>.md`,
`tools-iperf2-<version>.md` or `tools-ethtool-<version>.md`.

## External tools

`manifest.json` pins the GitHub Release assets that `snc deps check|install`
and `snc check --install-deps` use for external tools declared by plugins
(`stress-ng >= 0.18.0` for `stress-ng-cpu` / `stress-ng-mem`; `iperf >= 2.1.0` and `ethtool >= 1.0` for `iperf2`; `ethtool >= 5.0` for `nic-link`; `smartmontools >= 7.0` for `sysdisk` / `datadisk`; `dmidecode >= 3.0` for `amd-memory` / `dmi`; `ipmitool >= 1.8.18` for `ipmi`). Static Linux assets (`linux/amd64`, `linux/arm64`) are preferred for `stress-ng`, `iperf2` (installed as `/usr/local/bin/iperf`) and `ethtool`; when an asset or release is unavailable, installation falls back to apt, then dnf. When a plugin repository is
added or updated with `snc plugins add|update --yes`, `snc` also caches its
`manifest.json` under the local plugin data directory, and resolves each
tool definition from the repository that supplied the requiring plugin.

Publish or refresh the tool assets with the manual workflows:
`"Tools Release"` (`.github/workflows/tools-release.yml`) builds static
`stress-ng` binaries for linux/amd64 and linux/arm64, creates or updates the
`tools-stress-ng-<ver>` release, and pins `releaseTag` / `sha256` in
`manifest.json` on main. `"Tools Release (iperf2 / ethtool)"`
(`.github/workflows/tools-release-iperf2-ethtool.yml`) builds the pinned
latest stable iperf2 and ethtool statically, publishes separate
`tools-iperf2-<ver>` and `tools-ethtool-<ver>` releases (each with
`iperf2-linux-{amd64,arm64}` or `ethtool-linux-{amd64,arm64}` and
`SHA256SUMS`), runs static/version/loopback smoke tests, and pins both tools
in `manifest.json`. `scripts/build-iperf2.sh` / `scripts/build-ethtool.sh`
can also be run locally inside a Linux container.

## Adding a plugin

1. Implement `plugin.Plugin` under `plugins/<name>/` in this repository (the
   SDK comes from `github.com/taylor840326/server-node-checker/pkg/plugin`).
2. Add `cmd/snc-plugin-<name>/main.go` calling `pluginmain.Main(<name>.New)`.
3. Add the plugin entry with `assets` for `linux/amd64` and `linux/arm64` to
   `catalog.yaml`, plus `docs/<name>/README.md`,
   `docs/<name>/README.zh-CN.md` and `skills/<name>/SKILL.md` (see
   [CONTRIBUTING.md](CONTRIBUTING.md)).
4. Run `go test -count=1 ./...` locally (requires the main snc SDK checkout)
   and release a new `plugins-v*` tag; the CI docs gate must pass first.
