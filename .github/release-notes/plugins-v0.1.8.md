# Plugin release `plugins-v0.1.8`

## English

### Changes

- Compare: `plugins-v0.1.7` → `plugins-v0.1.8`
- Compare link: https://github.com/taylor840326/server-node-checker-plugins/compare/plugins-v0.1.7...plugins-v0.1.8
- `nic-link` 1.1.0: explicit `nics` now accepts bond, VLAN and veth interface names in addition to physical NIC names.
  - veth display names are normalized at the first `@` before existence checks (`veth0@if14` → `veth0`); bond (`bond0`) and VLAN names (`eth0.100`, `bond0.100`) are checked as entered. Duplicate normalized names are checked once.
  - Link state and MTU always use the named interface. For VLAN-style names with numeric dot suffixes (`eth0.100`, `eth0.100.200`), if `ethtool` speed or duplex is missing/unknown, the plugin tries parent interfaces nearest-first by stripping one `.N` suffix at a time. Only missing speed/duplex is filled; parent link state is never used.
  - Evidence appends `speed_source=<parent>` when a parent contributed, and speed findings note `(speed/duplex via <parent>)`. Counters are always read from the named interface.
  - Explicit missing NICs still produce FAIL for `nic_enumeration` while found NICs remain checked; auto-discovery remains physical-only. All option names and defaults are unchanged.
- Documentation: `docs/nic-link/README.md`, `docs/nic-link/README.zh-CN.md`, `skills/nic-link/SKILL.md` and both root READMEs document device-name formats, VLAN speed fallback, evidence fields and examples.
- `catalog.yaml`: `nic-link` version/description updated to 1.1.0; all 15 plugin binaries are rebuilt and their SHA-256 checksums and `releaseTag: plugins-v0.1.8` are pinned by the release workflow.

### Breaking changes

- None. `nic-link` 1.0.0 configurations remain valid; auto-discovery behavior is unchanged.

### Upgrade notes

- Requires snc `v0.6.0` or newer. Run `snc plugins update --yes` to download the pinned plugin binaries (including `nic-link` 1.1.0).
- This release supersedes `plugins-v0.1.7`.

---

## 中文

### 变更内容

- 对比上一版本：`plugins-v0.1.7` → `plugins-v0.1.8`
- 对比链接：https://github.com/taylor840326/server-node-checker-plugins/compare/plugins-v0.1.7...plugins-v0.1.8
- `nic-link` 1.1.0：显式 `nics` 除物理网卡名外，现支持 bond、VLAN 与 veth 接口名称。
  - veth 显示名在存在性检查前按第一个 `@` 规范化（`veth0@if14` → `veth0`）；bond（`bond0`）与 VLAN 名称（`eth0.100`、`bond0.100`）按输入检查。规范化后重复的名称只检查一次。
  - 链路状态与 MTU 始终使用命名接口。对带数字点后缀的 VLAN 风格名称（`eth0.100`、`eth0.100.200`），当 `ethtool` 速率或双工缺失/未知时，插件逐个去掉末尾 `.N` 后缀并按最近父接口优先尝试。只填充缺失的速率/双工，绝不使用父接口的链路状态。
  - 父接口提供值时证据追加 `speed_source=<parent>`，速率 finding 消息注明 `(speed/duplex via <parent>)`。计数器始终从命名接口读取。
  - 显式缺失的网卡仍使 `nic_enumeration` 为 FAIL，已找到的网卡继续检查；自动发现仍只覆盖物理网卡。所有参数名与默认值不变。
- 文档：`docs/nic-link/README.md`、`docs/nic-link/README.zh-CN.md`、`skills/nic-link/SKILL.md` 与根目录中英 README 同步说明设备名称格式、VLAN 速率回退、证据字段与示例。
- `catalog.yaml`：`nic-link` 版本与描述更新为 1.1.0；全部 15 个插件二进制重新构建，发布工作流回钉 SHA-256 校验和与 `releaseTag: plugins-v0.1.8`。

### 破坏性变更

- 无。`nic-link` 1.0.0 的配置继续有效，自动发现行为不变。

### 升级注意事项

- 需要 snc `v0.6.0` 及以上版本。执行 `snc plugins update --yes` 下载新钉扎的插件二进制（含 `nic-link` 1.1.0）。
- 本版本取代 `plugins-v0.1.7`。
