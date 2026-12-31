# Plugin release `plugins-v0.1.7`

## English

### Changes

- Compare: `plugins-v0.1.6` → `plugins-v0.1.7`
- Compare link: https://github.com/taylor840326/server-node-checker-plugins/compare/plugins-v0.1.6...plugins-v0.1.7
- Documentation layout correction: all 15 plugins' bilingual READMEs are moved from `plugins/<name>/` to the repository root docs directory, `docs/<name>/README.md` (English) and `docs/<name>/README.zh-CN.md` (简体中文). File contents are unchanged.
- `skills/<name>/SKILL.md` links now point to `../../docs/<name>/README.md` and `../../docs/<name>/README.zh-CN.md`.
- `TestPluginDocsComplete` (`docs_test.go`) now reads READMEs from `docs/<name>/` and requires `catalog.yaml` plugin names, `plugins/<name>`, `docs/<name>` and `skills/<name>` directories to match one-to-one.
- Root `README.md` / `README.zh-CN.md`, `CONTRIBUTING.md` (English + 中文) and the release notes document the new `docs/<name>/` location.
- All 15 plugin binaries are unchanged and rebuilt from the same sources; `catalog.yaml` SHA-256 checksums and `releaseTag: plugins-v0.1.7` are pinned by the release workflow.

### Breaking changes

- None for plugin users: plugin versions, check logic, option names/defaults and the plugin binary interface are unchanged.
- Repository contributors: new or changed READMEs must live under `docs/<name>/`; READMEs under `plugins/<name>/` are no longer accepted by the docs gate.

### Upgrade notes

- Requires snc `v0.6.0` or newer. Run `snc plugins update --yes` if you want the newly pinned catalog release tag.
- Documentation and Agent Skills are distributed with this repository. This release supersedes `plugins-v0.1.6`.

---

## 中文

### 变更内容

- 对比上一版本：`plugins-v0.1.6` → `plugins-v0.1.7`
- 对比链接：https://github.com/taylor840326/server-node-checker-plugins/compare/plugins-v0.1.6...plugins-v0.1.7
- 文档目录调整：全部 15 个插件的中英 README 从 `plugins/<name>/` 移到仓库根目录的 `docs/<name>/README.md`（英文）与 `docs/<name>/README.zh-CN.md`（简体中文），文件内容不变。
- `skills/<name>/SKILL.md` 中的文档链接同步改为 `../../docs/<name>/README.md` 与 `../../docs/<name>/README.zh-CN.md`。
- `TestPluginDocsComplete`（`docs_test.go`）改为从 `docs/<name>/` 读取 README，并校验 `catalog.yaml` 插件名、`plugins/<name>`、`docs/<name>`、`skills/<name>` 目录一一对应。
- 根目录 `README.md` / `README.zh-CN.md`、`CONTRIBUTING.md`（中英双语）与发布说明同步说明新的 `docs/<name>/` 文档位置。
- 全部 15 个插件二进制内容不变、以相同源码重新构建；发布工作流回钉 `catalog.yaml` 的 SHA-256 校验和与 `releaseTag: plugins-v0.1.7`。

### 破坏性变更

- 对插件使用者无破坏性变更：插件版本、检查逻辑、参数名/默认值与插件二进制接口均未变化。
- 对仓库贡献者：新增或修改的 README 必须放在 `docs/<name>/` 下，`plugins/<name>/` 下的 README 不再被文档门禁接受。

### 升级注意事项

- 需要 snc `v0.6.0` 及以上版本。如需刷新目录中固定的发布标签，可执行 `snc plugins update --yes`。
- 文档与 Agent Skill 随本仓库分发。本版本取代 `plugins-v0.1.6`。
