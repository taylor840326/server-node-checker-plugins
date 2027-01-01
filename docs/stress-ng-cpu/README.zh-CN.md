[English](README.md) | 简体中文

# stress-ng-cpu

`stress-ng-cpu` 使用 `stress-ng` 在目标节点上执行指定时长的 CPU 饱和压力测试，从 `/proc/stat` 采样 CPU 忙碌率，并上报由 criteria 规则判定的指标：计算错误数与退出码必须为 0，CPU 忙碌率应达到至少 95%。

## 检查项与判定

本插件只有一个检查项 `cpu`，不直接上报 findings。判定由判定引擎根据采集到的指标按 criteria 规则计算：

| 指标 | 默认规则 | 规则不满足时 | 规则来源 |
| --- | --- | --- | --- |
| `compute_errors` | `== 0` | `FAIL` | 插件默认 criteria |
| `exit_code` | `== 0` | `FAIL` | 插件默认 criteria |
| `cpu_busy_percent` | `>= 95` | `WARN` | 插件默认 criteria |

缺失指标策略：`missing: error` —— 规则所需的指标未上报时判 `ERROR`。

| 判定 | 默认规则下的条件 |
| --- | --- |
| `PASS` | `compute_errors == 0`、`exit_code == 0` 且 `cpu_busy_percent >= 95` |
| `WARN` | `compute_errors == 0`、`exit_code == 0`，但 `cpu_busy_percent < 95` |
| `FAIL` | `compute_errors != 0` 或 `exit_code != 0`（最差 finding 优先于 `WARN`） |
| `ERROR` | 必需指标缺失，或采集失败（例如 `stress-ng` 无法启动） |
| `SKIP` | 不会产生 |

规则优先级：插件内置默认规则 < 场景 `criteria-default.yaml` < 用户 `--criteria` 文件（可重复，后者优先）。内置 `example` 场景的 `criteria-default.yaml` 重复了相同的三条 `cpu` 规则。检查整体判定取最差 finding（`ERROR > FAIL > WARN > PASS`）。

插件执行过程：

1. 读取标签：`/proc/cpuinfo` 的 CPU 型号、`nproc` 的核心数（回退为 `/proc/cpuinfo` 中的 processor 数量）以及 `stress-ng --version`。
2. 使用 sudo 启动 `stress-ng --cpu <workers> --cpu-method <method> --metrics-brief --timeout <seconds>s`，持续场景时长，最多捕获 400 行输出。
3. 在开始时、运行中每 2 秒以及结束后各采样一次 `/proc/stat`。`cpu_busy_percent` 为 `(busy delta / total delta) * 100`，其中 `busy = total - idle - iowait`（取 `/proc/stat` 前 8 个字段），结果限制在 0–100 并四舍五入到 0.1。运行期间的中间采样也会上报。
4. 将匹配 `(?i)(stress-ng:\s*(error|fail)|cannot |unable to |insufficient |killed|oom)` 的输出行计入 `compute_errors`；如果进程退出码非零且没有任何行匹配，则把 `compute_errors` 置为 1。
5. 读取 `/proc/loadavg` 第一个字段作为 `load_average`。

其他上报指标：`duration_sec`（stress-ng 运行时长，保留 1 位小数）与 `workers`（`> 0` 时为参数值，否则在可解析时为核心数）。标签：`cpu_model`、`cpu_cores`、`stress_ng_version`、`command`。证据：命令、`exit_code`、`compute_errors`、`cpu_busy_percent` 以及最后 20 行捕获输出。

## 依赖

| 工具 | 最低版本 | 平台 | apt | dnf |
| --- | --- | --- | --- | --- |
| `stress-ng` | 0.18.0 | `linux/amd64`、`linux/arm64` | `stress-ng` | `stress-ng` |

插件仓库 `manifest.json` 为工具流程钉扎了 `stress-ng`：仓库 `taylor840326/server-node-checker-plugins`，Release 标签 `tools-stress-ng-0.18.07`，静态资产 `stress-ng-linux-amd64` 与 `stress-ng-linux-arm64`（带 SHA-256 校验和）；apt/dnf 包名 `stress-ng`（`epel: false`）。

安装方式：

- 检查时自动安装：`snc check --scenario example --only-check cpu --install-deps --yes` 会在预检阶段对目标节点安装缺失或版本不满足的工具并重新探测。`--install-deps` 必须与 `--yes` 同时使用。
- 提前安装：`snc deps check --scenario example --config nodes.yaml`（只读探测）与 `snc deps install --scenario example --config nodes.yaml --yes`（支持 `--dry-run`、`--force`、`--install-dir`、`--deps-source auto|github|apt|dnf`）。
- 默认 `auto` 安装源顺序：GitHub Release 静态资产 -> apt -> dnf；下载的静态资产默认安装到 `/usr/local/bin`（可用 `--install-dir` 修改）。
- 插件二进制本身来自官方插件仓库（`snc plugins update --yes`）。

权限：`stress-ng` 使用 sudo 启动，预检要求每个节点具有 root 或 sudo 权限（免密 `sudo -n`，或在 TTY 上交互输入 sudo 密码）。sudo 密码只保留在进程内存中。

## 参数

| 参数 | 类型 | 默认值 | 允许值 / 范围 | 说明 |
| --- | --- | --- | --- | --- |
| `workers` | 整数 | `0` | 任意整数；`0` 表示按可用 CPU 每个 CPU 一个 worker（全部 CPU） | 传给 `stress-ng --cpu <workers>`。正数覆盖 worker 数量。插件不做范围校验 |
| `method` | 字符串 | `all` | 任意 `stress-ng --cpu-method` 名称，如 `all`、`fft`、`matrix` | 传给 `stress-ng --cpu-method <method>`。空值或未设置时使用 `all` |

参数解析较宽松：`workers` 不是整数，或 `method` 不是非空字符串时，回退到默认值。

时长不是插件参数。它来自场景检查项/profile 或 `--duration`（允许范围 `1m`–`168h`）；插件 profile 默认值为 `fast: 1h`、`durable: 24h`。插件内部遇到非正时长会回退为 1h，并以四舍五入后的整秒数加 `s` 后缀传给 stress-ng（例如 `3600s`）。

参数机制：场景检查项在 `options:` 下设置参数；CLI 用 `--check-param <check>.<key>=<value>` 覆盖非时长参数（可重复）。值按 int、float、bool、否则 string 解析；字符串列表参数也接受逗号分隔值；map 参数只能在场景 YAML 中设置。`<check>.duration` 会被拒绝并提示改用 `--duration`；`<check>.enabled=true|false` 在过滤前开关场景检查项（例如 `--check-param cpu.enabled=false`）。

## 使用示例

内置 `example` 场景（`cpu` 检查项：`fast` 1h，`durable` 24h）：

```yaml
    - name: cpu
      plugin: stress-ng-cpu
      enabled: true
      profiles:
        fast:    { duration: 1h }
        durable: { duration: 24h }
      options:
        method: all
        workers: 0
```

```bash
# 在本地控制节点运行 fast profile 默认（1h）的 CPU 检查
snc check --scenario example --only-check cpu --yes

# 10 分钟短测：8 个 worker、fft 方法，缺失 stress-ng 时自动安装
snc check --scenario example --only-check cpu --duration 10m \
  --check-param cpu.workers=8 --check-param cpu.method=fft \
  --install-deps --yes

# 远端清单节点，durable profile 缩短为 2h
snc check --scenario example --config nodes.yaml --profile durable \
  --only-check cpu --duration 2h --yes

# 只校验并预览计划，不启动压力测试
snc check --scenario example --only-check cpu --dry-run
```

```bash
# example 场景的依赖流程（cpu 与 memory 都需要 stress-ng）
snc deps check --scenario example --config nodes.yaml
snc deps install --scenario example --config nodes.yaml --yes
```

## 注意事项

- 插件在 `plugins-v0.1.11` 中由 `cpu` 更名为 `stress-ng-cpu`（版本 2.0.0）。检查项 ID 仍为 `cpu`，因此 `--only-check cpu`、`--check-param cpu.*` 与 criteria 的键无需调整。
- 这是压力测试而非基准测试：默认 `workers: 0` 会在整个时长内压满所有 CPU，可能影响同机其他业务。请在维护窗口执行并用 `--yes` 确认；`--dry-run` 只预览计划不触碰节点。
- 压力测试运行必须显式给出 `--yes`；`--duration` 允许范围 `1m`–`168h`；不提供按检查项覆盖时长的参数。
- `cpu_busy_percent < 95` 只是 `WARN`；stress-ng 退出码非零或错误行计数非零为 `FAIL`。
- 判定来自 criteria 规则而非插件上报 findings；规则可被场景 `criteria-default.yaml` 或用户 `--criteria` 文件覆盖。
- 退出码非零但没有匹配到错误行时，`compute_errors` 仍会被置为 1，使 `FAIL` 在两个指标上都可见。
- `stress-ng` 使用 sudo 运行；预检阶段需要免密 sudo 或交互式 TTY 输入密码。
