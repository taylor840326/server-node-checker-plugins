# Plugin release `plugins-v0.1.5`

## English

### Changes

- Compare: `plugins-v0.1.4` → `plugins-v0.1.5`
- Compare link: https://github.com/taylor840326/server-node-checker-plugins/compare/plugins-v0.1.4...plugins-v0.1.5
- `iperf2` plugin **1.1.0**:
  - Adds `pairMode`: `same-device` (default) or `cross-device`; `cross-device` pairs only NICs with different names **and** different subnets, and the `nic`/`nics` options are optional (omitted = all configured NICs).
  - Accepts bond/VLAN/veth style NIC names (`bond0`, `eth0.3100`, `eth0@if7`) in node `nics` mappings and in `nic`/`nics` options.
  - Uses the runner-supplied `baselineMbps` override (positive scalar or per-NIC map) and reports `clientNIC`/`serverNIC` on every pair result (including SKIP results).
  - Baseline probe falls back to the parent interface when `ethtool` does not recognise a VLAN/veth name.
  - Requires snc `v0.6.0` (new `plugin.BaselineOverride`, `PairTest.ClientNIC/ServerNIC`, `PairResult.ClientNIC/ServerNIC`).
- `catalog.yaml` `minSncVersion` is now `v0.6.0`; release workflow uses the main `v0.6.0` SDK.
- `README.md` / `README.zh-CN.md`: release link and `iperf2` row updated.
- All other plugins are rebuilt unchanged (connectivity 1.0.0, cpu 1.0.0, memory 1.0.2, example 1.0.0, amd-cpu/amd-memory/amd-numa/amd-iommu 1.0.0, sysdisk/datadisk/host-baseline/dmi/nic-link/ipmi 1.0.0).
- Release workflow pins catalog SHA-256 checksums and `releaseTag` for this release.

### Breaking changes

- None for existing scenarios: `same-device` is the default and existing single-NIC configs behave as before.
- Requires snc `v0.6.0` or newer to install this catalog/plugin release.

### Upgrade notes

- Upgrade snc to `v0.6.0` first, then run `snc plugins update --yes`.
- For cross-device/cross-subnet throughput tests pass `--check-param iperf2.pairMode=cross-device`.

---

## 中文

### 变更内容

- 对比上一版本：`plugins-v0.1.4` → `plugins-v0.1.5`
- 对比链接：https://github.com/taylor840326/server-node-checker-plugins/compare/plugins-v0.1.4...plugins-v0.1.5
- `iperf2` 插件 **1.1.0**：
  - 新增 `pairMode`：`same-device`（默认）或 `cross-device`；`cross-device` 只配对“网卡名不同且网段不同”的组合，`nic`/`nics` 选项可省略（省略表示全部已配置网卡）。
  - 节点 `nics` 映射及 `nic`/`nics` 选项支持 bond/VLAN/veth 风格网卡名（`bond0`、`eth0.3100`、`eth0@if7`）。
  - 使用 runner 传入的 `baselineMbps` 覆盖（正数或按 NIC 映射），并在每条配对结果（含 SKIP）上报 `clientNIC` 与 `serverNIC`。
  - 当 `ethtool` 不识别 VLAN/veth 名称时，基线探测回退到父接口。
  - 需要 snc `v0.6.0`（新增 `plugin.BaselineOverride`、`PairTest.ClientNIC/ServerNIC`、`PairResult.ClientNIC/ServerNIC`）。
- `catalog.yaml` 的 `minSncVersion` 提升为 `v0.6.0`；发布工作流使用主仓库 `v0.6.0` SDK。
- `README.md` / `README.zh-CN.md`：更新 Release 链接与 `iperf2` 行。
- 其余插件仅重新构建、内容不变（connectivity 1.0.0、cpu 1.0.0、memory 1.0.2、example 1.0.0、amd-cpu/amd-memory/amd-numa/amd-iommu 1.0.0、sysdisk/datadisk/host-baseline/dmi/nic-link/ipmi 1.0.0）。
- 发布工作流回钉本次 Release 的 catalog SHA-256 校验和与 `releaseTag`。

### 破坏性变更

- 既有场景无破坏性变更：默认仍为 `same-device`，原有单网卡配置行为不变。
- 安装本目录/插件 Release 需要 snc `v0.6.0` 及以上版本。

### 升级注意事项

- 先把 snc 升级到 `v0.6.0`，再执行 `snc plugins update --yes`。
- 跨设备跨网段打流请传 `--check-param iperf2.pairMode=cross-device`。
