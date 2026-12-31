# Plugin release `plugins-v0.1.10`

## English

### Changes

- Compare: `plugins-v0.1.9` → `plugins-v0.1.10`
- Compare link: https://github.com/taylor840326/server-node-checker-plugins/compare/plugins-v0.1.9...plugins-v0.1.10
- `iperf2` 2.0.0:
  - NIC addresses now live only in the scenario check option `options.nics.<node>.<nic>: <IP or IP/CIDR>` (node → NIC → address map; node names must exist in `nodes.yaml`, non-empty NIC names, valid non-loopback addresses). This replaces the old single `nic` option, list `nics`, and `nodes.yaml` `nics`.
  - Legacy `options.nic` and list/string forms of `options.nics` are rejected with clear errors. `same-device` tests the union of configured NIC names (every node must configure each name with matching subnets); `cross-device` pairs all configured NICs with different names and subnets.
  - The plugin `Describe` text lists the configured NIC names sorted and deduplicated; no traffic behavior, threshold, or baseline calculation changed.
  - Requires snc `v0.7.0` (`--check-param` accepts JSON object/array values; `nodes.yaml` `nics` is rejected with a migration hint; TUI/Web pages are unchanged and hide node NIC rows; Markdown nodes show `-`).
- Docs: `docs/iperf2/README.md`, `docs/iperf2/README.zh-CN.md`, `skills/iperf2/SKILL.md` updated for the nested `options.nics` map and the new examples.
- `catalog.yaml`: `iperf2` version/description updated to 2.0.0; plugin `go.mod` and the release workflow SDK checkout reference snc `v0.7.0`; all 15 plugin binaries are rebuilt and their checksums + `releaseTag: plugins-v0.1.10` are pinned by the release workflow.

### Breaking changes

- `nodes.yaml` `nics` is no longer accepted; move addresses to `options.nics.<node>.<nic>`.
- `options.nic` and list/string `options.nics` are rejected; use the nested map.

### Upgrade notes

- Requires snc `v0.7.0`. Move NIC addresses from `nodes.yaml` into the scenario's `iperf2` `options.nics` map (or pass a JSON object via `--check-param iperf2.nics='{...}'`), then run `snc plugins update --yes` to download the pinned plugin binaries.
- This release supersedes `plugins-v0.1.9`.

---

## 中文

### 变更内容

- 对比：`plugins-v0.1.9` → `plugins-v0.1.10`
- 对比链接：https://github.com/taylor840326/server-node-checker-plugins/compare/plugins-v0.1.9...plugins-v0.1.10
- `iperf2` 2.0.0：
  - 网卡地址只配置在场景检查项参数 `options.nics.<node>.<nic>: <IP 或 IP/CIDR>`（节点 → 网卡 → 地址 映射；节点名必须存在于 `nodes.yaml`，网卡名非空，地址合法且非回环）。取代旧的单 `nic` 参数、列表形式 `nics` 以及 `nodes.yaml` 中的 `nics`。
  - 废弃的 `options.nic` 与列表/字符串形式 `options.nics` 会报错。`same-device` 测试所有已配置网卡名的并集（每个节点都必须配置每个名字且子网一致）；`cross-device` 对所有已配置网卡中不同网卡名且不同子网的组合配对。
  - 插件 `Describe` 文本按排序去重后的网卡名展示；流量、阈值和基线计算逻辑不变。
  - 依赖 snc `v0.7.0`（`--check-param` 支持 JSON 对象/数组值；`nodes.yaml` 中的 `nics` 会报错并提示迁移；TUI/Web 页面不变并隐藏节点网卡行；Markdown 节点显示 `-`）。
- 文档：`docs/iperf2/README.md`、`docs/iperf2/README.zh-CN.md`、`skills/iperf2/SKILL.md` 已更新为嵌套 `options.nics` 映射与新示例。
- `catalog.yaml`：`iperf2` 版本/描述更新为 2.0.0；插件 `go.mod` 与发布工作流的 SDK checkout 指向 snc `v0.7.0`；发布工作流会重建全部 15 个插件二进制并回填校验和与 `releaseTag: plugins-v0.1.10`。

### 破坏性变更

- `nodes.yaml` 中的 `nics` 不再被接受，请把地址迁移到 `options.nics.<node>.<nic>`。
- `options.nic` 与列表/字符串形式 `options.nics` 会被拒绝，请使用嵌套映射。

### 升级说明

- 需要 snc `v0.7.0`。将 `nodes.yaml` 中的网卡地址迁移到场景 `iperf2` 的 `options.nics` 映射（或通过 `--check-param iperf2.nics='{...}'` 传 JSON 对象），然后执行 `snc plugins update --yes` 下载锁定版本的插件二进制。
- 本版本替代 `plugins-v0.1.9`。
