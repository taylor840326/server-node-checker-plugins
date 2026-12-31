---
name: connectivity
description: "Framework preflight for SSH, sudo, binary dispatch and dependencies · 框架级预检：SSH、sudo、二进制分发与依赖"
---

# connectivity

## English

### When to use

- Diagnose whether target nodes are ready for an snc stress run: key-based SSH login, root or sudo, per-run binary dispatch with SHA-256 verification, and dependency availability.
- Run preflight only (`--only-check connectivity`) or include it as the first check of a scenario.

### Prerequisites and dependencies

- No external tools: `connectivity` declares no requirements and adds nothing to `snc deps check`.
- The plugin binary comes from the official plugin repository (`snc plugins update --yes`); the runner always adds connectivity to the plan if the scenario does not define it.
- Worker nodes need key-based (passwordless) SSH; every node needs root or sudo. Passwordless sudo (`sudo -n true`) is required in non-interactive runs; on a TTY a sudo password can be prompted and cached in memory.
- No options are read and duration is fixed at `0`; `--duration` does not affect preflight.

### Key options

This plugin reads no options. General CLI overrides still apply to scenario entries: `--check-param <check>.enabled=true|false` toggles a scenario check, and `--check-param <check>.<key>=<value>` sets plugin options typed as int/float/bool/else string (list options also accept comma-separated values; map options are YAML-only). Preflight itself cannot be disabled this way.

### Usage

```bash
# Preflight only, using the bundled example scenario (local control node)
snc check --scenario example --only-check connectivity --yes

# Validate nodes.yaml and print the plan without connecting
snc check --scenario example --config nodes.yaml --dry-run
```

### Reading verdicts

- Per-node verdicts: `PASS` when SSH/control, sudo/root, binary dispatch + SHA-256 verification, and dependency probes/installs all succeed; `FAIL` on any failure (SSH dial, sudo auth, binary copy/verification, dependency missing without `--install-deps --yes`, failed install).
- Check verdict: `PASS` only if every node passed; otherwise `FAIL`. Preflight does not emit `WARN`, `SKIP`, or `ERROR` as its check verdict.
- A `FAIL` aborts the run before any stress check and exits `2`.
- The plugin's own `Collect` is only a `uname -s` liveness probe; the runner fills the real preflight result.

### Docs

- [README.md](../../plugins/connectivity/README.md)
- [README.zh-CN.md](../../plugins/connectivity/README.zh-CN.md)

## 中文

### 何时使用

- 诊断目标节点是否具备运行 snc 压力测试的条件：密钥 SSH 登录、root 或 sudo、带 SHA-256 校验的按次二进制分发，以及依赖可用性。
- 仅运行预检（`--only-check connectivity`），或将其作为场景的首个检查项。

### 前提与依赖

- 无外部工具：`connectivity` 不声明任何 requirement，不会出现在 `snc deps check` 的探测项中。
- 插件二进制来自官方插件仓库（`snc plugins update --yes`）；即使场景未定义，runner 也会自动把连通性加入计划。
- 工作节点需要密钥（免密）SSH；每个节点需要 root 或 sudo。非交互运行必须免密 sudo（`sudo -n true`）；在 TTY 上可提示输入 sudo 密码并缓存于内存。
- 不读取任何参数，时长固定为 `0`；`--duration` 不影响预检。

### 关键参数

本插件不读取参数。场景检查项仍可通过通用 CLI 覆盖：`--check-param <check>.enabled=true|false` 开关场景检查项，`--check-param <check>.<key>=<value>` 设置插件参数（值按 int/float/bool/否则 string 解析；列表参数也接受逗号分隔值；map 参数只能写在 YAML 中）。预检本身不能用这种方式关闭。

### 用法

```bash
# 仅运行预检（内置 example 场景，本地控制节点）
snc check --scenario example --only-check connectivity --yes

# 校验 nodes.yaml 并打印计划，不建立连接
snc check --scenario example --config nodes.yaml --dry-run
```

### 如何解读判定

- 节点判定：SSH/控制、sudo/root、二进制分发与 SHA-256 校验、依赖探测/安装全部成功为 `PASS`；任何失败为 `FAIL`（SSH 连接、sudo 认证、二进制复制/校验、未给 `--install-deps --yes` 时依赖缺失、安装失败）。
- 检查判定：所有节点通过才为 `PASS`，否则 `FAIL`；预检不会输出 `WARN`、`SKIP` 或 `ERROR`。
- `FAIL` 会在任何压力检查之前中止运行并以 `2` 退出。
- 插件自身的 `Collect` 只是 `uname -s` 存活探测；真实预检结果由 runner 填充。

### 文档

- [README.md](../../plugins/connectivity/README.md)
- [README.zh-CN.md](../../plugins/connectivity/README.zh-CN.md)
