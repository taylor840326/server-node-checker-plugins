## English
### Highlights
- Created the standalone plugin repository with plugin implementations `connectivity`, `cpu`, `memory` and `example`, plus `cmd/snc-plugin-*` entrypoints using `pluginmain`.
- Added `catalog.yaml` (schema `snc/v1`) listing plugin metadata, requirements and static assets for linux/amd64 and linux/arm64.
- Added a release workflow triggered by `plugins-v*` tags: builds static binaries, publishes assets + `SHA256SUMS`, and pins catalog checksums and `releaseTag` on main.
- Added plugin conformance tests and Apache-2.0 license.

## 中文
### 变更内容
- 新建独立插件仓库，包含 `connectivity`、`cpu`、`memory`、`example` 四个插件实现，以及基于 `pluginmain` 的 `cmd/snc-plugin-*` 入口。
- 新增 `catalog.yaml`（`snc/v1` schema），声明插件元数据、依赖与 linux/amd64、linux/arm64 静态二进制资产。
- 新增 `plugins-v*` 标签触发的 Release 工作流：构建静态二进制，发布资产与 `SHA256SUMS`，并在主分支回钉 catalog 校验和与 `releaseTag`。
- 补充插件一致性测试与 Apache-2.0 许可证。
