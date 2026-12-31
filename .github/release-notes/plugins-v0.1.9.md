# Plugin release `plugins-v0.1.9`

## English

### Changes

- Compare: `plugins-v0.1.8` → `plugins-v0.1.9`
- Compare link: https://github.com/taylor840326/server-node-checker-plugins/compare/plugins-v0.1.8...plugins-v0.1.9
- `datadisk` 1.1.0:
  - `devices` accepts literal names (existing behaviour: full path, kernel path or bare name) and, for entries that do not exact-match a device, anchored Go regular expressions **and** shell-style glob patterns. Examples: `/dev/sd[a-z]`, `/dev/nvme[0-23]n1`, `/dev/nvme*n1` (`*` works as the shell wildcard, not only as a regex quantifier). Patterns match full path, kernel path and bare-name aliases of data-disk candidates (top-level physical disks excluding the OS root disk, swap-only disks and loop/ram/zram/nbd/sr/fd/md devices).
  - A `devices` entry that matches nothing makes `data_discovery` FAIL; an invalid regular expression makes the check ERROR. Literal explicit devices keep their previous semantics.
  - Cross-node consistency: the plugin declares `Data.Consistency` for `data_disks` ("data disk count"). With snc `v0.6.2` or newer, nodes whose data-disk count differs from the majority receive an extra WARN finding and WARN node verdict (majority value shown); a tie or all-different counts warn every reporting node; single-node runs yield a SKIP consistency finding. No new checks or options.
- Docs: `docs/datadisk/README.md`, `docs/datadisk/README.zh-CN.md`, `skills/datadisk/SKILL.md` and both root READMEs document regex/glob matching, cross-node consistency, examples and the `minSncVersion: v0.6.2` example.
- `catalog.yaml`: `datadisk` version/description updated to 1.1.0; plugin `go.mod` and the release workflow SDK checkout reference snc `v0.6.2`; all 15 plugin binaries are rebuilt and their checksums + `releaseTag: plugins-v0.1.9` are pinned by the release workflow.

### Breaking changes

- None. Literal `devices` lists and auto-discovery behave as before.

### Upgrade notes

- Requires snc `v0.6.2` for the cross-node data-disk count consistency rule. Run `snc plugins update --yes` to download the pinned plugin binaries.
- This release supersedes `plugins-v0.1.8`.

---

## 中文

### 变更内容

- 对比上一版本：`plugins-v0.1.8` → `plugins-v0.1.9`
- 对比链接：https://github.com/taylor840326/server-node-checker-plugins/compare/plugins-v0.1.8...plugins-v0.1.9
- `datadisk` 1.1.0：
  - `devices` 支持字面设备名（沿用旧行为：全路径、内核路径或裸名称）；对未精确命中现有设备的条目，支持锚定 Go 正则与 shell 风格通配符模式，示例：`/dev/sd[a-z]`、`/dev/nvme[0-23]n1`、`/dev/nvme*n1`（`*` 按 shell 通配符生效，而不仅是正则量词）。模式匹配完整路径、内核路径和裸名称别名，匹配范围是非系统根盘、非纯 swap 且非 loop/ram/zram/nbd/sr/fd/md 的顶层物理数据盘候选。
  - `devices` 条目匹配不到任何设备会使 `data_discovery` FAIL；正则非法会使检查 ERROR。字面显式设备保持原有语义。
  - 跨节点一致性：插件为 `data_disks` 声明 `Data.Consistency`（`data disk count`）。在 snc `v0.6.2` 及以上版本中，数据盘数量偏离多数的节点会额外收到一条 WARN finding，其节点判定变为 WARN（消息给出多数值）；平票或全不相同时所有上报节点 WARN；单节点运行产生一条 SKIP 一致性 finding。不新增检查项或参数。
- 文档：`docs/datadisk/README.md`、`docs/datadisk/README.zh-CN.md`、`skills/datadisk/SKILL.md` 与两份根目录 README 同步说明正则/通配符匹配、跨节点一致性、示例及 `minSncVersion: v0.6.2` 示例。
- `catalog.yaml`：`datadisk` 版本与描述更新为 1.1.0；插件 `go.mod` 与发布工作流的 SDK 检出指向 snc `v0.6.2`；全部 15 个插件二进制重新构建，发布工作流回钉校验和与 `releaseTag: plugins-v0.1.9`。

### 破坏性变更

- 无。字面 `devices` 列表与自动发现行为保持不变。

### 升级注意事项

- 跨节点数据盘数量一致性规则需要 snc `v0.6.2`。执行 `snc plugins update --yes` 下载新钉扎的插件二进制。
- 本版本取代 `plugins-v0.1.8`。
