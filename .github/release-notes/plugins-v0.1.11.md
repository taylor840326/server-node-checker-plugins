# Plugin release `plugins-v0.1.11`

## English

### Changes

- Compare: `plugins-v0.1.10` → `plugins-v0.1.11`
- Compare link: https://github.com/taylor840326/server-node-checker-plugins/compare/plugins-v0.1.10...plugins-v0.1.11
- Renamed plugins:
  - `cpu` → `stress-ng-cpu` (version `2.0.0`; category `cpu`; check ID stays `cpu`).
  - `memory` → `stress-ng-mem` (version `2.0.0`; category `memory`; check ID stays `memory`).
  - Source, command, binary, docs and Skill paths follow the new names: `plugins/stress-ng-*`, `cmd/snc-plugin-stress-ng-*`, `docs/stress-ng-*`, `skills/stress-ng-*`. Release assets are `snc-plugin-stress-ng-cpu-linux-{amd64,arm64}` and `snc-plugin-stress-ng-mem-linux-{amd64,arm64}`.
  - Check IDs, option names, criteria keys, stress-ng commands and verdict behavior are unchanged: `--only-check cpu|memory`, `--check-param cpu.*|memory.*`, and the `cpu` / `memory` keys in criteria files continue to work.
- `catalog.yaml`: catalog entries renamed with version `2.0.0` and new asset filenames; all 15 plugin binaries are rebuilt and their checksums + `releaseTag: plugins-v0.1.11` are pinned by the release workflow.
- Requires snc `v0.7.0` (unchanged); no snc upgrade is required for this release.

### Breaking changes

- Plugin selection by name changes: scenarios and commands that refer to the plugin names must use `stress-ng-cpu` and `stress-ng-mem`. The legacy plugin names and binary filenames are no longer published.
- The `example` scenario (`v1.3.0`, version `1.0.4`) references the new names; upgrade the scenario repository together with this plugin release.

### Upgrade notes

- Run `snc plugins update --yes`, then `snc scenarios update --yes` (or update your custom scenario's `plugin:` fields), and remove any pin or script that still references `cpu` / `memory` as plugin names. Check-run filters (`--only-check cpu`, `--only-check memory`) stay the same.
- This release supersedes `plugins-v0.1.10`.

---

## 中文

### 变更内容

- 对比：`plugins-v0.1.10` → `plugins-v0.1.11`
- 对比链接：https://github.com/taylor840326/server-node-checker-plugins/compare/plugins-v0.1.10...plugins-v0.1.11
- 插件更名：
  - `cpu` → `stress-ng-cpu`（版本 `2.0.0`；分类 `cpu`；检查项 ID 仍为 `cpu`）。
  - `memory` → `stress-ng-mem`（版本 `2.0.0`；分类 `memory`；检查项 ID 仍为 `memory`）。
  - 源码、命令、二进制、文档与 Skill 目录均采用新名称：`plugins/stress-ng-*`、`cmd/snc-plugin-stress-ng-*`、`docs/stress-ng-*`、`skills/stress-ng-*`。Release 资产为 `snc-plugin-stress-ng-cpu-linux-{amd64,arm64}` 与 `snc-plugin-stress-ng-mem-linux-{amd64,arm64}`。
  - 检查项 ID、参数名、criteria 键、stress-ng 命令与判定逻辑均不变：`--only-check cpu|memory`、`--check-param cpu.*|memory.*` 以及 criteria 文件中的 `cpu` / `memory` 键继续有效。
- `catalog.yaml`：目录项更名为新名称，版本更新为 `2.0.0`，资产文件名同步更新；发布工作流会重建全部 15 个插件二进制并回填校验和与 `releaseTag: plugins-v0.1.11`。
- 依赖 snc `v0.7.0`（不变）；本次发布不需要升级 snc。

### 破坏性变更

- 按插件名选择的方式改变：场景与命令中的插件名必须使用 `stress-ng-cpu` 与 `stress-ng-mem`。旧插件名与旧二进制文件名不再发布。
- `example` 场景（`v1.3.0`，版本 `1.0.4`）已引用新名称；请与本次插件发布一起升级场景仓库。

### 升级说明

- 执行 `snc plugins update --yes`，再执行 `snc scenarios update --yes`（或修改自定义场景的 `plugin:` 字段），并清理仍将 `cpu` / `memory` 当作插件名的固定项或脚本。检查项过滤参数（`--only-check cpu`、`--only-check memory`）保持不变。
- 本版本替代 `plugins-v0.1.10`。
