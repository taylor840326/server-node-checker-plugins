English | [简体中文](README.zh-CN.md)

# server-node-checker-plugins

Official plugin repository for [snc (server-node-checker)](https://github.com/taylor840326/server-node-checker).

Release binaries: [plugins-v0.1.3](https://github.com/taylor840326/server-node-checker-plugins/releases/tag/plugins-v0.1.3)
(`snc-plugin-{connectivity,cpu,iperf2,memory,example}-linux-{amd64,arm64}` + `SHA256SUMS`).
`snc` ships with the `official` repository pre-registered; run `snc plugins update --yes` once to download and verify these binaries.

Plugins are standalone executables implementing snc's stdio plugin protocol
(see `pkg/plugin/protocol.go` in the main repository). `snc` downloads the
platform-specific binaries from this repository's GitHub Releases, verifies
their SHA-256 against `catalog.yaml`, and dispatches them to each node.

## Layout

```
catalog.yaml                 plugin catalog (protocol v1)
manifest.json                external tool manifest (stress-ng release assets + iperf/ethtool apt/dnf specs)
plugins/<name>/              plugin implementation (package <name>)
cmd/snc-plugin-<name>/       executable entry (pluginmain.Main)
scripts/build.sh             static linux/amd64 + linux/arm64 plugin build
scripts/build-stress-ng.sh   static Linux stress-ng build (tools release)
```

## Plugins

| name | version | description |
|------|---------|-------------|
| connectivity | 1.0.0 | connection / kernel probe |
| cpu | 1.0.0 | CPU saturation stress check (stress-ng) |
| memory | 1.0.2 | memory saturation stress check (stress-ng) |
| iperf2 | 1.0.0 | Ethernet full-mesh throughput check (iperf2 + ethtool, runner-orchestrated pairwise) |
| example | 1.0.0 | demo plugin (not referenced by the example scenario) |

## Release

Push a tag `plugins-vX.Y.Z` (or run the "Release plugin binaries" workflow).
The workflow builds `snc-plugin-{connectivity,cpu,iperf2,memory,example}-linux-{amd64,arm64}`
as static binaries, publishes them as release assets, and writes the pinned
SHA-256 checksums back into `catalog.yaml`. Every release must include a
changelog at `.github/release-notes/<tag>.md` (for example
`.github/release-notes/plugins-v0.1.3.md`); the workflow fails if that file is
missing. Tool releases use `.github/release-notes/tools-stress-ng-<version>.md`.

## External tools

`manifest.json` pins the GitHub Release assets that `snc deps check|install`
and `snc check --install-deps` use for external tools declared by plugins
(`stress-ng >= 0.18.0` for `cpu` / `memory`; `iperf >= 2.1.0` and `ethtool >= 1.0` for `iperf2`, installed via apt/dnf). When a plugin repository is
added or updated with `snc plugins add|update --yes`, `snc` also caches its
`manifest.json` under the local plugin data directory, and resolves each
tool definition from the repository that supplied the requiring plugin.

Publish or refresh the tool assets by running the "Tools Release" workflow
(`.github/workflows/tools-release.yml`). It builds static `stress-ng`
binaries for linux/amd64 and linux/arm64, creates or updates the
`tools-stress-ng-<ver>` release in this repository, and pins the resulting
`releaseTag` / `sha256` in `manifest.json` on main.

## Adding a plugin

1. Implement `plugin.Plugin` under `plugins/<name>/` in this repository (the
   SDK comes from `github.com/taylor840326/server-node-checker/pkg/plugin`).
2. Add `cmd/snc-plugin-<name>/main.go` calling `pluginmain.Main(<name>.New)`.
3. Add the plugin entry with `assets` for `linux/amd64` and `linux/arm64` to
   `catalog.yaml` and release a new `plugins-v*` tag.
