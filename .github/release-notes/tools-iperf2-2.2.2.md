## English
Static Linux binaries of iperf2 2.2.2 (amd64 and arm64) built from the upstream SourceForge release and verified with an IPv4 loopback smoke test.

The snc dependency installer downloads the asset matching the target platform, verifies its sha256 against the plugin repository `manifest.json`, and installs it as `/usr/local/bin/iperf`. When the asset is unavailable, snc falls back to apt/dnf.

### Assets
- `iperf2-linux-amd64`, `iperf2-linux-arm64`, `SHA256SUMS`

## 中文
供 snc 使用的 iperf2 2.2.2 静态 Linux 二进制（amd64/arm64），基于上游 SourceForge 发布包编译，并通过 IPv4 回环冒烟测试。

snc 依赖安装器会按目标平台下载资产，用插件仓库 `manifest.json` 中的 sha256 校验后安装为 `/usr/local/bin/iperf`；资产不可用时回退到 apt/dnf。

### 资产
- `iperf2-linux-amd64`、`iperf2-linux-arm64`、`SHA256SUMS`
