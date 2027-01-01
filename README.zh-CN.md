[English](README.md) | 简体中文

# server-node-checker-plugins

[snc（server-node-checker）](https://github.com/taylor840326/server-node-checker) 的官方插件仓库。

Release 二进制：[plugins-v0.1.9](https://github.com/taylor840326/server-node-checker-plugins/releases/tag/plugins-v0.1.9)
（全部 15 个插件的 `snc-plugin-<name>-linux-{amd64,arm64}` + `SHA256SUMS`）。
`snc` 默认预置 `official` 仓库；执行一次 `snc plugins update --yes` 即可下载并校验这些二进制。

插件是实现 snc stdio 插件协议的独立可执行文件（参见主仓库的 `pkg/plugin/protocol.go`）。`snc` 从本仓库的 GitHub Releases 下载对应平台的二进制，按 `catalog.yaml` 校验其 SHA-256，并分发到每个节点。

## 目录结构

```
catalog.yaml                 插件目录（协议 v1）
manifest.json                外部工具清单（stress-ng、iperf2/iperf、ethtool 的 GitHub Release 资产 + apt/dnf 回退定义）
plugins/<name>/              插件实现（包名 <name>）
docs/<name>/                 插件 README.md / README.zh-CN.md（英文 / 简体中文）
skills/<name>/SKILL.md       插件的双语 Agent Skill（English + 中文）
cmd/snc-plugin-<name>/       可执行入口（pluginmain.Main）
scripts/build.sh             linux/amd64 + linux/arm64 静态插件构建脚本
scripts/build-stress-ng.sh   Linux 静态 stress-ng 构建脚本（工具发布）
scripts/build-iperf2.sh      Linux 静态 iperf2 构建脚本（工具发布）
scripts/build-ethtool.sh      Linux 静态 ethtool 构建脚本（工具发布）
```

## 插件

| 名称 | 版本 | 说明 |
|------|---------|-------------|
| connectivity | 1.0.0 | 连通性 / 内核探测 |
| stress-ng-cpu | 2.0.0 | CPU 饱和压测（stress-ng）；检查项 id 为 `cpu` |
| stress-ng-mem | 2.0.0 | 内存饱和压测（stress-ng）；检查项 id 为 `memory` |
| iperf2 | 1.1.0 | 以太网打流测试（iperf2 + ethtool，runner 集中式两两调度；`same-device` 全网状或 `cross-device` 跨网卡跨网段配对；支持 bond/VLAN/veth 网卡名） |
| example | 1.0.0 | 示例插件（example 场景未引用） |
| amd-cpu | 1.0.0 | AMD EPYC CPU 平台、x2APIC、SMT 与 cpufreq governor |
| amd-memory | 1.0.0 | AMD EPYC 每插槽 DIMM 数量（dmidecode） |
| amd-numa | 1.0.0 | AMD EPYC NPS、L3 作为 NUMA、HCA 亲和性与 PCIe NUMA 扫描 |
| amd-iommu | 1.0.0 | AMD EPYC IOMMU 状态与 iommu=pt |
| sysdisk | 1.0.0 | 系统盘身份/容量/使用率/SMART |
| datadisk | 1.1.0 | 数据盘发现（字面/正则/通配符）、跨节点数量一致性、容量/挂载/使用率/SMART |
| host-baseline | 1.0.0 | OS/内核、时间同步、大页、swap、可选 sysctl |
| dmi | 1.0.0 | 服务器厂商、型号、生产日期/年限 |
| nic-link | 1.1.0 | 网卡枚举、链路、速率/双工、MTU、计数器；显式支持 bond/VLAN/veth 名称 |
| ipmi | 1.0.0 | 本地 IPMI BMC 访问、传感器、SEL、FRU、机箱状态 |

四个 `amd-*` 插件由[场景仓库](https://github.com/taylor840326/server-node-scenarios)的 `amd-epyc` 场景使用（`v1.1.0`）；`sysdisk`、`datadisk`、`host-baseline`、`dmi`、`nic-link`、`ipmi` 为独立插件，暂未纳入任何内置场景。

## 文档与 Agent Skill

每个插件都在根目录 `docs/<name>/` 下提供中英双语文档，并配有对应的 Agent Skill：

- `docs/<name>/README.md`（英文）与 `docs/<name>/README.zh-CN.md`（简体中文）：用途、检查项与判定规则、外部依赖、全部参数（类型、默认值、允许取值、说明）以及可直接复制的使用示例。
- `skills/<name>/SKILL.md`：带 `name` / `description` YAML frontmatter 与 `## English`、`## 中文` 章节的双语 Agent Skill，并链接回两份 README。

仓库门禁 `TestPluginDocsComplete`（位于 `docs_test.go`）会在 CI 与发布工作流中运行：只要 catalog 中的插件缺少任一 README 或 SKILL.md、缺少必需章节或 frontmatter，或者插件源码读取的某个参数未写入文档，门禁即失败。新增或修改插件前请先阅读 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 发布

推送 `plugins-vX.Y.Z` 标签（或运行 "Release plugin binaries" 工作流）。该工作流将所有 `cmd/snc-plugin-*` 插件构建为静态的 `snc-plugin-<name>-linux-{amd64,arm64}` 二进制，作为 release 资产发布，并把固定后的 SHA-256 校验和写回 `catalog.yaml`。每次发布必须在 `.github/release-notes/<tag>.md` 提供变更说明（例如 `.github/release-notes/plugins-v0.1.3.md`），缺少该文件时工作流直接失败；工具 Release 使用 `.github/release-notes/tools-stress-ng-<version>.md`、`tools-iperf2-<version>.md` 或 `tools-ethtool-<version>.md`。

## 外部工具

`manifest.json` 钉扎了 `snc deps check|install` 与 `snc check --install-deps` 为插件声明外部工具（`stress-ng-cpu` / `stress-ng-mem` 的 `stress-ng >= 0.18.0`；`iperf2` 的 `iperf >= 2.1.0` 与 `ethtool >= 1.0`；`nic-link` 的 `ethtool >= 5.0`；`sysdisk` / `datadisk` 的 `smartmontools >= 7.0`；`amd-memory` / `dmi` 的 `dmidecode >= 3.0`；`ipmi` 的 `ipmitool >= 1.8.18`）所使用的 GitHub Release 资产。`stress-ng`、`iperf2`（安装为 `/usr/local/bin/iperf`）与 `ethtool` 优先下载对应的静态 Linux 资产（`linux/amd64`、`linux/arm64`）；资产或 Release 不可用时回退到 apt，再回退到 dnf。执行 `snc plugins add|update --yes` 添加或更新插件仓库时，`snc` 还会将其 `manifest.json` 缓存到本地插件数据目录，并从提供对应插件的仓库解析每个工具定义。

通过手动工作流发布或刷新工具资产：`"Tools Release"`（`.github/workflows/tools-release.yml`）为 linux/amd64 和 linux/arm64 构建静态 `stress-ng`，创建或更新 `tools-stress-ng-<ver>` release，并把 `releaseTag` / `sha256` 钉扎到 main 的 `manifest.json`。`"Tools Release (iperf2 / ethtool)"`（`.github/workflows/tools-release-iperf2-ethtool.yml`）静态构建最新稳定版 iperf2 与 ethtool，分别发布 `tools-iperf2-<ver>`、`tools-ethtool-<ver>` release（各含 `iperf2-linux-{amd64,arm64}` 或 `ethtool-linux-{amd64,arm64}` 及 `SHA256SUMS`），执行静态链接/版本/回环冒烟测试，并把两个工具钉扎到 `manifest.json`。也可在 Linux 容器中本地运行 `scripts/build-iperf2.sh` / `scripts/build-ethtool.sh`。

## 添加插件

1. 在本仓库 `plugins/<name>/` 下实现 `plugin.Plugin`（SDK 来自 `github.com/taylor840326/server-node-checker/pkg/plugin`）。
2. 添加调用 `pluginmain.Main(<name>.New)` 的 `cmd/snc-plugin-<name>/main.go`。
3. 在 `catalog.yaml` 中添加插件条目及 `linux/amd64`、`linux/arm64` 的 `assets`，并补齐 `docs/<name>/README.md`、`docs/<name>/README.zh-CN.md` 与 `skills/<name>/SKILL.md`（规范见 [CONTRIBUTING.md](CONTRIBUTING.md)）。
4. 本地运行 `go test -count=1 ./...`（需要主仓库 snc SDK 检出），通过 CI 文档门禁后再发布新的 `plugins-v*` 标签。
