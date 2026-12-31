# Contributing to server-node-checker-plugins

English | [简体中文](#中文)

## English

### Adding or changing a plugin

All plugins in `catalog.yaml` are part of one documented surface. A pull
request that adds a check / option / dependency must update code, docs and the
Agent Skill together; CI rejects incomplete changes.

1. **Implementation** — add the plugin under `plugins/<name>/` and
   `cmd/snc-plugin-<name>/main.go` (`pluginmain.Main(<name>.New)`). Keep it
   read-only unless the check is explicitly destructive and guarded.
2. **Catalog & manifest** — register the plugin in `catalog.yaml` with
   `linux/amd64` / `linux/arm64` assets and pinned checksums. Declare required
   external tools in `manifest.json` if the plugin needs tools that
   `snc --install-deps` should install. Optional tools must be documented as
   optional; missing optional tools should degrade to `SKIP` where specified.
3. **Plugins documentation (both languages)** —
   `docs/<name>/README.md` (English) and
   `docs/<name>/README.zh-CN.md` (Simplified Chinese) are mandatory. Each
   must start with the language switcher, then `# <name>`, and contain the
   following sections in this order:

   | English heading | 中文标题 |
   |-----------------|----------|
   | `## Checks and verdicts` | `## 检查项与判定` |
   | `## Dependencies` | `## 依赖` |
   | `## Options` | `## 参数` |
   | `## Usage examples` | `## 使用示例` |
   | `## Notes` | `## 注意事项` |

   Document every option read from code (`Options`, `OptionString`,
   `Literal*`, `env.Options[...]` and aliases) with its type, default, allowed
   values / range, and the exact check/rule it affects. Include at least one
   runnable scenario or CLI example (`snc check ... --check-param
   <plugin>.<option>=<value>`) and an output/verdict sample. State which tools
   are required versus optional and what happens when they are missing. If a
   plugin reads no options, say so explicitly in both languages.
4. **Agent Skill** — add `skills/<name>/SKILL.md` (directory name equals the
   plugin name). It must:
   - start with YAML frontmatter containing `name: <name>` and a quoted
     one-line `description:` (at least 10 characters);
   - have `# <name>` followed by `## English`, then `## 中文`, in that order;
   - include substantive content in both languages (at least 500 characters
     per language section): when to use the plugin, required dependencies /
     environment, the options checked, typical commands and how to read the
     verdict;
   - link to `../../docs/<name>/README.md` and
     `../../docs/<name>/README.zh-CN.md` (both links must appear).

   Keep the skill self-contained and truthful; it must not promise checks or
   behaviour that the implementation does not provide. Do not include
   credentials, private hostnames, or benchmark numbers presented as pass/fail
   thresholds unless they are explicit configurable defaults.
5. **Tests** — add unit tests for parsing/verdict branches and update the
   plugin conformance test. Mock command output where real hardware is not
   available; never run destructive operations in tests.

### Documentation & Skill gate

`go test -count=1 -run '^TestPluginDocsComplete$' .` (in `docs_test.go`) is run
by plugin CI and by the release workflow. It enforces:

1. `catalog.yaml` plugin names, `plugins/<name>` directories, `docs/<name>`
   directories and `skills/<name>` directories are identical (no undocumented
   or orphan plugins/docs/skills).
2. Each plugin has `docs/<name>/README.md`, `docs/<name>/README.zh-CN.md` and
   `skills/<name>/SKILL.md`.
3. READMEs have the exact title, language switcher, ordered required sections,
   at least 900 characters and at least one fenced code block.
4. `SKILL.md` has valid frontmatter, both language sections with the minimum
   length, and links to both READMEs.
5. Every option name extracted from plugin source appears in both READMEs and
   in the skill.

Do not weaken the gate to make a plugin pass; fix the documentation instead.

### Pull request checklist

- [ ] `gofmt -l cmd plugins` prints nothing; `go vet ./...` passes.
- [ ] `go test -race -count=1 ./...` passes.
- [ ] New/changed option or check is documented in `docs/<name>/README.md`,
      `docs/<name>/README.zh-CN.md` and `skills/<name>/SKILL.md`.
- [ ] `catalog.yaml` / `manifest.json` remain valid and no checksums are
      hand-edited (the release workflow pins them).
- [ ] No secrets, private environment names or live host output in docs/tests.

### Release

1. Update `.github/release-notes/<tag>.md` with a bilingual changelog
   (English and 中文 sections): highlights, breaking changes, upgrade notes,
   and catalog/SDK version requirements.
2. Merge to `main`; CI must pass including the docs gate.
3. Push or create tag `plugins-vX.Y.Z`. The release workflow builds Linux
   amd64/arm64 binaries, publishes them with checksums, and commits
   `catalog: pin <tag> checksums` on `main`.

---

## 中文

### 新增或修改插件

`catalog.yaml` 中的每个插件都是对外文档的一部分。新增检查项、参数或依赖的
PR 必须同时更新代码、文档与 Agent Skill；CI 会拒绝不完整的改动。

1. **实现** — 在 `plugins/<name>/` 与 `cmd/snc-plugin-<name>/main.go`
   （`pluginmain.Main(<name>.New)`）中添加插件。除非检查明确为破坏性且有保护，
   否则保持只读。
2. **目录与工具清单** — 在 `catalog.yaml` 注册插件及其 `linux/amd64` /
   `linux/arm64` 资产与校验和；若需要 `snc --install-deps` 安装外部依赖，
   在 `manifest.json` 中声明。可选工具必须写明为可选；缺少可选工具时按约定
   降级为 `SKIP`。
3. **插件文档（中英两份）** — 必须提供 `docs/<name>/README.md`（英文）与
   `docs/<name>/README.zh-CN.md`（简体中文）。两份文件均以语言切换链接开头，
   随后是 `# <name>`，并按顺序包含以下章节：

   | 英文标题 | 中文标题 |
   |----------|----------|
   | `## Checks and verdicts` | `## 检查项与判定` |
   | `## Dependencies` | `## 依赖` |
   | `## Options` | `## 参数` |
   | `## Usage examples` | `## 使用示例` |
   | `## Notes` | `## 注意事项` |

   文档必须覆盖源码读取的每一个参数（`Options`、`OptionString`、`Literal*`、
   `env.Options[...]` 及别名），写明类型、默认值、允许取值/范围，以及该参数影响
   的检查项或规则。至少提供一条可运行的场景或命令行示例
   （`snc check ... --check-param <plugin>.<option>=<value>`）与输出/判定示例；
   说明必装与可选工具，以及工具缺失时的行为。若插件不读取任何参数，必须在两种
   语言中明确写出。
4. **Agent Skill** — 新增 `skills/<name>/SKILL.md`（目录名与插件名一致），要求：
   - 以 YAML frontmatter 开头，包含 `name: <name>` 和带引号的单行
     `description:`（至少 10 个字符）；
   - 正文先 `# <name>`，再 `## English`，再 `## 中文`；
   - 两个语言章节都有实质内容（每节至少 500 字符）：适用场景、依赖与环境、
     检查的参数、常用命令以及如何阅读判定；
   - 同时链接 `../../docs/<name>/README.md` 与
     `../../docs/<name>/README.zh-CN.md`。

   Skill 必须自包含且与实现一致，不得承诺不存在的检查或行为；不要包含凭据、
   内网主机名，或把基准测试数值写成未经配置的默认通过/失败阈值。
5. **测试** — 为解析与判定分支补单元测试，并更新插件一致性测试。没有真实硬件
   时模拟命令输出；测试中绝不执行破坏性操作。

### 文档与 Skill 门禁

`go test -count=1 -run '^TestPluginDocsComplete$' .`（位于 `docs_test.go`）会在
插件 CI 与发布工作流中运行，强制校验：

1. `catalog.yaml` 插件名、`plugins/<name>`、`docs/<name>`、`skills/<name>` 目录四者完全一致
   （不允许未登记插件或孤立的文档目录/Skill）；
2. 每个插件均存在 `docs/<name>/README.md`、`docs/<name>/README.zh-CN.md` 与 `skills/<name>/SKILL.md`；
3. 两份 README 的标题、语言切换链接、规定章节顺序正确，长度至少 900 字符，
   且至少包含一个代码块；
4. `SKILL.md` frontmatter 合法，两个语言章节满足最小长度，并链接到两份 README；
5. 从插件源码提取的每个参数名都同时出现在两份 README 与 Skill 中。

不得为了让插件通过而削弱门禁，应修正文档。

### PR 检查清单

- [ ] `gofmt -l cmd plugins` 无输出；`go vet ./...` 通过。
- [ ] `go test -race -count=1 ./...` 通过。
- [ ] 新增/修改的检查项与参数已写入 `docs/<name>/README.md`、`docs/<name>/README.zh-CN.md` 与
      `skills/<name>/SKILL.md`。
- [ ] `catalog.yaml` / `manifest.json` 仍合法；校验和由发布工作流自动回钉，
      不手工修改。
- [ ] 文档与测试中不含密钥、内网环境名或真实主机输出。

### 发布

1. 在 `.github/release-notes/<tag>.md` 准备中英双语变更说明：重点变更、破坏性
   变更、升级注意事项以及 catalog/SDK 版本要求。
2. 合入 `main`，确保 CI（含文档门禁）通过。
3. 推送或创建 `plugins-vX.Y.Z` 标签；发布工作流会构建 Linux amd64/arm64 二进制、
   发布并生成校验和，然后自动在 `main` 提交 `catalog: pin <tag> checksums`。
