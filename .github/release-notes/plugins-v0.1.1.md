## English
### Fixes and changes
- `memory`: pass the total `vm-bytes` target across `stress-ng` workers instead of applying the target to every worker, so the configured percentage is the total memory allocation.
- Moved the external tool manifest (`manifest.json`) and stress-ng build/release workflow into this repository; tool releases are published here as `tools-stress-ng-*`.
- Fixed `scripts/build-stress-ng.sh` to resolve a relative output path before changing directories.
- Documentation updated for plugin release usage and `go.sum` pinned for main SDK v0.3.0.

## 中文
### 修复与变更
- `memory`：将 `stress-ng` 的总 `vm-bytes` 目标按 worker 分摊，而不是每个 worker 都使用总目标，确保配置的百分比代表整机总分配量。
- 外部工具清单（`manifest.json`）与 stress-ng 构建/发布工作流迁入本仓库，工具 Release 统一以 `tools-stress-ng-*` 发布。
- 修复 `scripts/build-stress-ng.sh`：切换目录前先解析相对输出路径。
- 补充插件发布使用文档，并为主仓库 SDK v0.3.0 钉扎 `go.sum`。
