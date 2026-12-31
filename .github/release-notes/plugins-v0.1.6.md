# Plugin release `plugins-v0.1.6`

## English

### Changes

- Compare: `plugins-v0.1.5` → `plugins-v0.1.6`
- Compare link: https://github.com/taylor840326/server-node-checker-plugins/compare/plugins-v0.1.5...plugins-v0.1.6
- Documentation release: every plugin now ships two READMEs and a bilingual Agent Skill:
  - `plugins/<name>/README.md` (English) and `plugins/<name>/README.zh-CN.md` (简体中文) cover purpose, checks and verdicts, external dependencies (required vs optional), every option with type/default/allowed values, usage examples and operational notes.
  - `skills/<name>/SKILL.md` is a bilingual Agent Skill (`name` / `description` frontmatter, `## English` and `## 中文` sections) that helps agents invoke the plugin and interpret its verdicts.
- New repository gate `TestPluginDocsComplete` (`docs_test.go`), run by CI and the release workflow: checks catalog ↔ plugin directory ↔ skill directory coverage, required README sections in both languages, SKILL frontmatter and sections, README back-links, and that every option read from plugin source is documented in both READMEs and the skill.
- New [CONTRIBUTING.md](https://github.com/taylor840326/server-node-checker-plugins/blob/main/CONTRIBUTING.md) (English + 中文) explains plugin implementation, catalog/manifest registration, documentation and skill requirements, the CI gate, PR checklist and release steps.
- Root `README.md` / `README.zh-CN.md` add a "Documentation & Agent Skills" section and updated layout/adding-a-plugin instructions.
- Release workflow now checks out the `v0.6.1` main snc SDK (no plugin API change is required; `minSncVersion` remains `v0.6.0`).
- All 15 plugins are rebuilt unchanged (connectivity 1.0.0, cpu 1.0.0, memory 1.0.2, iperf2 1.1.0, example 1.0.0, amd-cpu 1.0.0, amd-memory 1.0.0, amd-numa 1.0.0, amd-iommu 1.0.0, sysdisk 1.0.0, datadisk 1.0.0, host-baseline 1.0.0, dmi 1.0.0, nic-link 1.0.0, ipmi 1.0.0).
- Release workflow pins the new catalog SHA-256 checksums and `releaseTag: plugins-v0.1.6`.

### Breaking changes

- None. No check logic, option name/default, or plugin binary interface changed.

### Upgrade notes

- Requires snc `v0.6.0` or newer. Run `snc plugins update --yes` to refresh the catalog and binaries; documentation and skills are distributed with this repository.
- Companion main release: `v0.6.1` (`snc version --check` / `--upgrade` and automatic update notices).

---

## 中文

### 变更内容

- 对比上一版本：`plugins-v0.1.5` → `plugins-v0.1.6`
- 对比链接：https://github.com/taylor840326/server-node-checker-plugins/compare/plugins-v0.1.5...plugins-v0.1.6
- 文档发布：每个插件新增两份 README 与一份双语 Agent Skill：
  - `plugins/<name>/README.md`（英文）与 `plugins/<name>/README.zh-CN.md`（简体中文）覆盖用途、检查项与判定、外部依赖（必装/可选）、全部参数及类型/默认值/允许取值、使用示例与注意事项。
  - `skills/<name>/SKILL.md` 为双语 Agent Skill（`name` / `description` frontmatter，含 `## English` 与 `## 中文` 章节），帮助 Agent 正确调用插件并解读判定。
- 新增仓库门禁 `TestPluginDocsComplete`（`docs_test.go`），由 CI 与发布工作流执行：校验 catalog ↔ 插件目录 ↔ skill 目录一一对应、两份 README 的必需章节、SKILL frontmatter 与章节、README 回链，以及插件源码读取的每个参数均在两份 README 与 Skill 中有说明。
- 新增 [CONTRIBUTING.md](https://github.com/taylor840326/server-node-checker-plugins/blob/main/CONTRIBUTING.md)（中英双语）：说明插件实现、catalog/manifest 注册、文档与 Skill 规范、CI 门禁、PR 检查清单与发布流程。
- 根目录 `README.md` / `README.zh-CN.md` 新增“文档与 Agent Skill”章节，并更新目录结构与“添加插件”步骤。
- 发布工作流使用主程序 `v0.6.1` SDK（无需新的插件 API；`minSncVersion` 仍为 `v0.6.0`）。
- 全部 15 个插件仅重新构建、内容不变（connectivity 1.0.0、cpu 1.0.0、memory 1.0.2、iperf2 1.1.0、example 1.0.0、amd-cpu 1.0.0、amd-memory 1.0.0、amd-numa 1.0.0、amd-iommu 1.0.0、sysdisk 1.0.0、datadisk 1.0.0、host-baseline 1.0.0、dmi 1.0.0、nic-link 1.0.0、ipmi 1.0.0）。
- 发布工作流回钉本次 catalog SHA-256 校验和与 `releaseTag: plugins-v0.1.6`。

### 破坏性变更

- 无。检查逻辑、参数名/默认值与插件二进制接口均未变化。

### 升级注意事项

- 需要 snc `v0.6.0` 及以上版本。执行 `snc plugins update --yes` 刷新目录与二进制；文档与 Skill 随本仓库分发。
- 配套主程序 Release：`v0.6.1`（`snc version --check` / `--upgrade` 与自动更新提示）。
