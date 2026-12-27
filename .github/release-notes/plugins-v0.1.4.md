## English
### Changes
- New AMD EPYC plugins (`1.0.0`): `amd-cpu` (CPU profile, x2APIC, SMT, cpufreq governor), `amd-memory` (DIMMs per socket via dmidecode), `amd-numa` (NPS inference, L3 as NUMA record, HCA NUMA affinity, full PCIe NUMA scan), `amd-iommu` (IOMMU state and `iommu=pt`). They are used by the `amd-epyc` scenario in `server-node-scenarios` `v1.1.0`.
- New standalone plugins (`1.0.0`): `sysdisk` (system disk identity/capacity/usage/SMART), `datadisk` (data disk discovery/count/capacity/mount/usage/SMART), `host-baseline` (OS/kernel, time sync, hugepages, swap, optional sysctls), `dmi` (manufacturer, model, production date/age), `nic-link` (NIC enumeration, link, speed/duplex, MTU, counters), `ipmi` (local IPMI BMC access, sensors, SEL, FRU, chassis). These are not part of any bundled scenario yet.
- Plugins report their own findings (including SKIP) through the `Data.Findings` protocol extension; requires snc `v0.5.1`.
- `manifest.json` adds `smartmontools >= 7.0`, `dmidecode >= 3.0`, `ipmitool >= 1.8.18`, and bumps `ethtool` to `>= 5.0` (apt/dnf).
- CI/release workflows and `scripts/build.sh` now build every `cmd/snc-plugin-*` dynamically; the release workflow uses the main `v0.5.1` SDK.
- Pinned catalog checksums and `releaseTag` for this release.

## 中文
### 变更内容
- 新增 AMD EPYC 插件（`1.0.0`）：`amd-cpu`（CPU 平台、x2APIC、SMT、cpufreq governor）、`amd-memory`（通过 dmidecode 统计每插槽 DIMM）、`amd-numa`（NPS 推断、L3 作为 NUMA 记录、HCA NUMA 亲和性、完整 PCIe NUMA 扫描）、`amd-iommu`（IOMMU 状态与 `iommu=pt`）；由 `server-node-scenarios` `v1.1.0` 的 `amd-epyc` 场景使用。
- 新增独立插件（`1.0.0`）：`sysdisk`（系统盘身份/容量/使用率/SMART）、`datadisk`（数据盘发现/数量/容量/挂载/使用率/SMART）、`host-baseline`（OS/内核、时间同步、大页、swap、可选 sysctl）、`dmi`（厂商、型号、生产日期/年限）、`nic-link`（网卡枚举、链路、速率/双工、MTU、计数器）、`ipmi`（本地 IPMI BMC 访问、传感器、SEL、FRU、机箱状态）；这些插件暂未纳入任何内置场景。
- 插件通过 `Data.Findings` 协议扩展上报自身 findings（含 SKIP）；需要 snc `v0.5.1`。
- `manifest.json` 新增 `smartmontools >= 7.0`、`dmidecode >= 3.0`、`ipmitool >= 1.8.18`，并将 `ethtool` 提升为 `>= 5.0`（apt/dnf）。
- CI/发布工作流与 `scripts/build.sh` 改为动态构建全部 `cmd/snc-plugin-*`；发布工作流使用主仓库 `v0.5.1` SDK。
- 回钉本次 Release 的 catalog 校验和与 `releaseTag`。
