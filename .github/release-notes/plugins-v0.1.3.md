## English
### Changes
- New `iperf2` plugin (`1.0.0`): full-mesh Ethernet throughput test using iperf2 (`iperf -i1 -s`, `-P 32`, `-R`) with ethtool negotiated speed as the baseline and a 90% utilization threshold. Nodes are tested serially in `nodes.yaml` order; all pairs/directions are reported with failures first.
- Requires snc `v0.5.0` for runner-orchestrated pairwise checks.
- `.github/workflows/ci.yml` and `release.yml` now build `snc-plugin-iperf2-linux-{amd64,arm64}`; the release workflow uses the main `v0.5.0` SDK.
- `manifest.json` adds `iperf >= 2.1.0` and `ethtool >= 1.0` tool definitions (apt/dnf).
- Pinned catalog checksums and `releaseTag` for this release.

## 中文
### 变更内容
- 新增 `iperf2` 插件（`1.0.0`）：基于 iperf2（`iperf -i1 -s`、`-P 32`、`-R`）的全网状以太网打流测试，以 ethtool 协商速率为基准、90% 利用率为阈值；按 `nodes.yaml` 顺序串行执行，输出全部节点对/方向结果，失败项优先。
- 需要 snc `v0.5.0` 的 runner 集中式两两测试调度能力。
- `.github/workflows/ci.yml`、`release.yml` 增加构建 `snc-plugin-iperf2-linux-{amd64,arm64}`；发布工作流使用主仓库 `v0.5.0` SDK。
- `manifest.json` 新增 `iperf >= 2.1.0` 与 `ethtool >= 1.0` 工具定义（apt/dnf）。
- 回钉本次 Release 的 catalog 校验和与 `releaseTag`。
