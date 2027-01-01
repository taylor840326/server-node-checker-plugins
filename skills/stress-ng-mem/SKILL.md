---
name: stress-ng-mem
description: "Memory saturation and data-churn stress check with stress-ng and criteria-based verdicts · 基于 stress-ng 的内存饱和与数据反复读写压力检查及规则判定"
---

# stress-ng-mem

## English

### When to use

- Pre-deployment memory burn-in or stability validation on a single node or an inventory of nodes: run `stress-ng --vm` for the scenario duration and verify compute errors, OOM events and exit code are zero.
- Verify memory usage actually reaches at least 80% of the machine (`peak_mem_percent >= 80`); lower peaks are a `FAIL` under the default rules.
- Do not use it as a performance benchmark; it is a pass/fail saturation stress check.

### Prerequisites and dependencies

- External tool: `stress-ng >= 0.18.0` on `linux/amd64` or `linux/arm64` (apt/dnf package `stress-ng`; `manifest.json` pins release `tools-stress-ng-0.18.07` with `stress-ng-linux-amd64` / `stress-ng-linux-arm64` assets and SHA-256).
- Install with `snc check ... --install-deps --yes` or `snc deps install --scenario example --config nodes.yaml --yes`; probe with `snc deps check --scenario example --config nodes.yaml`. `auto` order: GitHub Release static asset -> apt -> dnf.
- Plugin binary: official plugin repository (`snc plugins update --yes`).
- `stress-ng` is started with sudo; preflight requires root or sudo on each node (NOPASSWD `sudo -n` or interactive TTY password prompt).
- `--yes` is required for the run; duration comes from the scenario (`fast` 1h / `durable` 24h in `example`) or `--duration` (`1m`–`168h`).

### Key options

| Option | Type | Default | Allowed values / notes |
| --- | --- | --- | --- |
| `targetPercent` | float | `80` | `(0, 100]`; `<= 0` or `> 100` falls back to `80`; case-sensitive (`target_percent` is not read); percent of whole-machine `MemTotal` |
| `workers` | int | `16` | Any integer; `< 1` becomes `1`; VM worker processes (`--vm`) |
| `method` | string | `all` | Any `stress-ng --vm-method` (e.g. `all`, `walk-1`, `flip`) |

Duration is not an option: use `--duration` or the scenario profile (`example`: `fast` 1h, `durable` 24h). Override options with `--check-param memory.<key>=<value>` (e.g. `memory.targetPercent=50`, `memory.workers=4`, `memory.method=walk-1`); `<check>.duration` is rejected and `--check-param memory.enabled=true|false` toggles the scenario item.

### Usage

```bash
# Fast profile default (1h) memory stress from the bundled example scenario
snc check --scenario example --only-check memory --yes

# Short 1-minute run: 50% of MemTotal, 4 workers, walk-1; install stress-ng if missing
snc check --scenario example --only-check memory --duration 1m \
  --check-param memory.targetPercent=50 --check-param memory.workers=4 \
  --check-param memory.method=walk-1 --install-deps --yes
```

### Reading verdicts

| Metric | Default rule | If unmet |
| --- | --- | --- |
| `compute_errors` | `== 0` | `FAIL` |
| `oom_events` | `== 0` | `FAIL` |
| `exit_code` | `== 0` | `FAIL` |
| `peak_mem_percent` | `>= 80` | `FAIL` |

- Missing metric policy is `missing: error` (yields `ERROR`); collection failure (e.g. unreadable `MemTotal`, `stress-ng` cannot start) is an error. `SKIP` and `WARN` are not produced by the default rules.
- Overall verdict = worst finding (`ERROR > FAIL > WARN > PASS`); rules come from plugin default criteria < scenario `criteria-default.yaml` < user `--criteria`.
- A rule that is met yields pass: `peak_mem_percent >= 80` passes, below 80 fails. `peak_mem_percent` and `memory_used_percent` both report the peak of `(MemTotal - MemAvailable) / MemTotal * 100` sampled at start, every 2 s, and at the end.
- `oom_events` is the delta of the summed `oom_kill` lines from `/proc/vmstat` before/after the run (0 if unreadable or backwards). `compute_errors` counts lines matching `(?i)(stress-ng:\s*(error|fail)|cannot |unable to |insufficient |killed|oom)`; a non-zero exit with no matching line still sets it to 1.

### Docs

- [README.md](../../docs/stress-ng-mem/README.md)
- [README.zh-CN.md](../../docs/stress-ng-mem/README.zh-CN.md)

## 中文

### 何时使用

- 单节点或节点清单部署前的内存老化/稳定性验证：按场景时长运行 `stress-ng --vm`，确认计算错误数、OOM 事件数与退出码均为 0。
- 验证内存使用率确实达到整机至少 80%（`peak_mem_percent >= 80`）；在默认规则下峰值低于 80 判为 `FAIL`。
- 不要把它当作性能基准测试；它是通过/失败型的饱和压力检查。

### 前提与依赖

- 外部工具：`stress-ng >= 0.18.0`，平台 `linux/amd64` 或 `linux/arm64`（apt/dnf 包名 `stress-ng`；`manifest.json` 钉扎 `tools-stress-ng-0.18.07`，提供 `stress-ng-linux-amd64` / `stress-ng-linux-arm64` 资产及 SHA-256）。
- 安装：`snc check ... --install-deps --yes`，或 `snc deps install --scenario example --config nodes.yaml --yes`；探测：`snc deps check --scenario example --config nodes.yaml`。`auto` 顺序：GitHub Release 静态资产 -> apt -> dnf。
- 插件二进制：官方插件仓库（`snc plugins update --yes`）。
- `stress-ng` 使用 sudo 启动；预检要求每个节点具有 root 或 sudo 权限（免密 `sudo -n` 或 TTY 交互输入密码）。
- 运行必须给 `--yes`；时长来自场景（`example` 的 `fast` 1h / `durable` 24h）或 `--duration`（`1m`–`168h`）。

### 关键参数

| 参数 | 类型 | 默认值 | 允许值 / 说明 |
| --- | --- | --- | --- |
| `targetPercent` | float | `80` | `(0, 100]`；`<= 0` 或 `> 100` 回退为 `80`；区分大小写（不读取 `target_percent`）；占整机 `MemTotal` 的百分比 |
| `workers` | int | `16` | 任意整数；`< 1` 变为 `1`；VM worker 进程数（`--vm`） |
| `method` | string | `all` | 任意 `stress-ng --vm-method`（如 `all`、`walk-1`、`flip`） |

时长不是插件参数：使用 `--duration` 或场景 profile（`example`：`fast` 1h、`durable` 24h）。用 `--check-param memory.<key>=<value>` 覆盖参数（如 `memory.targetPercent=50`、`memory.workers=4`、`memory.method=walk-1`）；`<check>.duration` 被拒绝，`--check-param memory.enabled=true|false` 开关场景检查项。

### 用法

```bash
# 内置 example 场景 fast profile 默认（1h）内存压力测试
snc check --scenario example --only-check memory --yes

# 1 分钟短测：MemTotal 的 50%、4 个 worker、walk-1；缺失 stress-ng 时自动安装
snc check --scenario example --only-check memory --duration 1m \
  --check-param memory.targetPercent=50 --check-param memory.workers=4 \
  --check-param memory.method=walk-1 --install-deps --yes
```

### 如何解读判定

| 指标 | 默认规则 | 不满足时 |
| --- | --- | --- |
| `compute_errors` | `== 0` | `FAIL` |
| `oom_events` | `== 0` | `FAIL` |
| `exit_code` | `== 0` | `FAIL` |
| `peak_mem_percent` | `>= 80` | `FAIL` |

- 缺失指标策略为 `missing: error`（产生 `ERROR`）；采集失败（如 `MemTotal` 不可读、`stress-ng` 无法启动）也记为错误。默认规则不会产生 `SKIP` 或 `WARN`。
- 整体判定取最差 finding（`ERROR > FAIL > WARN > PASS`）；规则优先级：插件默认 criteria < 场景 `criteria-default.yaml` < 用户 `--criteria`。
- 规则满足即通过：`peak_mem_percent >= 80` 通过，低于 80 失败。`peak_mem_percent` 与 `memory_used_percent` 都报告 `(MemTotal - MemAvailable) / MemTotal * 100` 在开始、每 2 秒及结束时的采样峰值。
- `oom_events` 为运行前后 `/proc/vmstat` 中 `oom_kill` 行汇总的差值（不可读或回退时为 0）。`compute_errors` 统计匹配 `(?i)(stress-ng:\s*(error|fail)|cannot |unable to |insufficient |killed|oom)` 的行数；退出码非零但没有匹配行时仍置为 1。

### 文档

- [README.md](../../docs/stress-ng-mem/README.md)
- [README.zh-CN.md](../../docs/stress-ng-mem/README.zh-CN.md)
