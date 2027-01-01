---
name: stress-ng-cpu
description: "CPU saturation stress check with stress-ng and criteria-based verdicts · 基于 stress-ng 的 CPU 饱和压力检查与规则判定"
---

# stress-ng-cpu

## English

### When to use

- Pre-deployment CPU burn-in or stability validation on a single node or an inventory of nodes: run `stress-ng --cpu` for the scenario duration and verify compute errors and exit code are zero.
- Verify all CPUs can be driven to at least 95% busy (`cpu_busy_percent >= 95`); lower busyness is reported as `WARN`.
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
| `workers` | int | `0` | Any integer; `0` = all CPUs (`stress-ng --cpu 0`); positive = worker count; not range-validated |
| `method` | string | `all` | Any `stress-ng --cpu-method` (e.g. `all`, `fft`, `matrix`) |

Duration is not an option: use `--duration` or the scenario profile. Override options with `--check-param cpu.<key>=<value>` (e.g. `cpu.workers=8`, `cpu.method=fft`); `<check>.duration` is rejected and `--check-param cpu.enabled=true|false` toggles the scenario item.

### Usage

```bash
# Fast profile default (1h) CPU check from the bundled example scenario
snc check --scenario example --only-check cpu --yes

# 10-minute run with 8 workers and the fft method; install stress-ng if missing
snc check --scenario example --only-check cpu --duration 10m \
  --check-param cpu.workers=8 --check-param cpu.method=fft \
  --install-deps --yes
```

### Reading verdicts

| Metric | Default rule | If unmet |
| --- | --- | --- |
| `compute_errors` | `== 0` | `FAIL` |
| `exit_code` | `== 0` | `FAIL` |
| `cpu_busy_percent` | `>= 95` | `WARN` |

- Missing metric policy is `missing: error` (yields `ERROR`); collection failure such as `stress-ng` failing to start is an error. `SKIP` is not produced.
- Overall verdict = worst finding (`ERROR > FAIL > WARN > PASS`); rules come from plugin default criteria < scenario `criteria-default.yaml` < user `--criteria`.
- `compute_errors` counts lines matching `(?i)(stress-ng:\s*(error|fail)|cannot |unable to |insufficient |killed|oom)` (up to 400 captured lines); a non-zero exit with no matching line still sets it to 1.
- `cpu_busy_percent` is the final `/proc/stat` delta (clamped 0–100, 1 decimal), also sampled every 2 s during the run.

### Docs

- [README.md](../../docs/stress-ng-cpu/README.md)
- [README.zh-CN.md](../../docs/stress-ng-cpu/README.zh-CN.md)

## 中文

### 何时使用

- 单节点或节点清单部署前的 CPU 老化/稳定性验证：按场景时长运行 `stress-ng --cpu`，确认计算错误数与退出码均为 0。
- 验证所有 CPU 能被压到至少 95% 忙碌率（`cpu_busy_percent >= 95`）；忙闲率更低时报告 `WARN`。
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
| `workers` | int | `0` | 任意整数；`0` = 全部 CPU（`stress-ng --cpu 0`）；正数 = worker 数量；插件不做范围校验 |
| `method` | string | `all` | 任意 `stress-ng --cpu-method`（如 `all`、`fft`、`matrix`） |

时长不是插件参数：使用 `--duration` 或场景 profile。用 `--check-param cpu.<key>=<value>` 覆盖参数（如 `cpu.workers=8`、`cpu.method=fft`）；`<check>.duration` 被拒绝，`--check-param cpu.enabled=true|false` 开关场景检查项。

### 用法

```bash
# 内置 example 场景 fast profile 默认（1h）CPU 检查
snc check --scenario example --only-check cpu --yes

# 10 分钟短测：8 个 worker、fft 方法，缺失 stress-ng 时自动安装
snc check --scenario example --only-check cpu --duration 10m \
  --check-param cpu.workers=8 --check-param cpu.method=fft \
  --install-deps --yes
```

### 如何解读判定

| 指标 | 默认规则 | 不满足时 |
| --- | --- | --- |
| `compute_errors` | `== 0` | `FAIL` |
| `exit_code` | `== 0` | `FAIL` |
| `cpu_busy_percent` | `>= 95` | `WARN` |

- 缺失指标策略为 `missing: error`（产生 `ERROR`）；采集失败（如 `stress-ng` 无法启动）也记为错误。不会产生 `SKIP`。
- 整体判定取最差 finding（`ERROR > FAIL > WARN > PASS`）；规则优先级：插件默认 criteria < 场景 `criteria-default.yaml` < 用户 `--criteria`。
- `compute_errors` 统计匹配 `(?i)(stress-ng:\s*(error|fail)|cannot |unable to |insufficient |killed|oom)` 的行数（最多 400 行捕获输出）；退出码非零但没有匹配行时仍会置为 1。
- `cpu_busy_percent` 取最终 `/proc/stat` 差值（限制在 0–100，保留 1 位小数），运行期间每 2 秒也会采样上报。

### 文档

- [README.md](../../docs/stress-ng-cpu/README.md)
- [README.zh-CN.md](../../docs/stress-ng-cpu/README.zh-CN.md)
