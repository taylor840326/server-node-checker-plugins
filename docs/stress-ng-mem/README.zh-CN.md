[English](README.md) | 简体中文

# stress-ng-mem

`stress-ng-mem` 使用 `stress-ng --vm` 在目标节点上执行指定时长的内存饱和与数据反复读写压力测试，从 `/proc/meminfo` 采样内存使用率、从 `/proc/vmstat` 统计 OOM kill 次数，并上报由 criteria 规则判定的指标。

## 检查项与判定

本插件只有一个检查项 `memory`，不直接上报 findings。判定由判定引擎根据采集到的指标按 criteria 规则计算：

| 指标 | 默认规则 | 规则不满足时 | 规则来源 |
| --- | --- | --- | --- |
| `compute_errors` | `== 0` | `FAIL` | 插件默认 criteria |
| `oom_events` | `== 0` | `FAIL` | 插件默认 criteria |
| `exit_code` | `== 0` | `FAIL` | 插件默认 criteria |
| `peak_mem_percent` | `>= 80` | `FAIL` | 插件默认 criteria |

缺失指标策略：`missing: error` —— 规则所需的指标未上报时判 `ERROR`。

| 判定 | 默认规则下的条件 |
| --- | --- |
| `PASS` | `compute_errors == 0`、`oom_events == 0`、`exit_code == 0` 且 `peak_mem_percent >= 80` |
| `FAIL` | 四条规则中任意一条不满足（例如 `peak_mem_percent` 始终低于 80、统计到 OOM kill，或退出码非零） |
| `WARN` | 默认规则不会产生 |
| `ERROR` | 必需指标缺失，或采集失败（例如 `MemTotal` 读取失败、`stress-ng` 无法启动） |
| `SKIP` | 不会产生 |

注意 `peak_mem_percent` 规则要求内存使用率确实达到目标区间：在默认规则下，从未达到 80% 的运行结果是 `FAIL`，而不是 `WARN`。规则优先级：插件内置默认规则 < 场景 `criteria-default.yaml` < 用户 `--criteria` 文件（可重复，后者优先）。内置 `example` 场景的 `criteria-default.yaml` 重复了相同的四条 `memory` 规则。检查整体判定取最差 finding（`ERROR > FAIL > WARN > PASS`）。

插件执行过程：

1. 从 `/proc/meminfo` 读取 `MemTotal`（kB），计算要分配的总字节数：整机 `MemTotal` 的 `targetPercent%`，最小 1024 字节。
2. 读取标签：`stress-ng --version` 首行、`/proc/cpuinfo` 的 CPU 型号，以及 kB 单位的 `MemTotal`。
3. 使用 sudo 启动 `stress-ng --vm <workers> --vm-bytes <bytes>B --vm-keep --vm-method <method> --metrics-brief --timeout <seconds>s`，最多捕获 400 行输出。命令把整机目标作为单个字节值传入，因为 `stress-ng` 0.18.x 会在内部把 `--vm-bytes` 除以 VM worker 数量，每个 worker 各自反复读写自己的份额。
4. 在开始时、运行中每 2 秒以及结束时采样内存使用率 `(MemTotal - MemAvailable) / MemTotal * 100`；记录限制在 0–100 的峰值，并在运行期间上报中间采样值。
5. 在运行前后分别从 `/proc/vmstat` 读取 `oom_kill`（按 `oom_kill` 前缀行汇总）；`oom_events` 为正差值，若计数不可读或回退则为 0。
6. 将匹配 `(?i)(stress-ng:\s*(error|fail)|cannot |unable to |insufficient |killed|oom)` 的输出行计入 `compute_errors`；如果进程退出码非零且没有任何行匹配，则把 `compute_errors` 置为 1。

其他上报指标：`memory_used_percent`（与 `peak_mem_percent` 相同的峰值，保留 1 位小数）、`workers`、`target_percent`（回退后的实际目标百分比）与 `duration_sec`（stress-ng 运行时长，保留 1 位小数）。标签：`stress_ng_version`、`cpu_model`、`command`、`mem_total_kb`。证据：命令、`exit_code`、`compute_errors`、`peak_mem_percent`、`oom_events` 以及最后 20 行捕获输出。

## 依赖

| 工具 | 最低版本 | 平台 | apt | dnf |
| --- | --- | --- | --- | --- |
| `stress-ng` | 0.18.0 | `linux/amd64`、`linux/arm64` | `stress-ng` | `stress-ng` |

插件仓库 `manifest.json` 为工具流程钉扎了 `stress-ng`：仓库 `taylor840326/server-node-checker-plugins`，Release 标签 `tools-stress-ng-0.18.07`，静态资产 `stress-ng-linux-amd64` 与 `stress-ng-linux-arm64`（带 SHA-256 校验和）；apt/dnf 包名 `stress-ng`（`epel: false`）。

安装方式：

- 检查时自动安装：`snc check --scenario example --only-check memory --install-deps --yes` 会在预检阶段对目标节点安装缺失或版本不满足的工具并重新探测。`--install-deps` 必须与 `--yes` 同时使用。
- 提前安装：`snc deps check --scenario example --config nodes.yaml`（只读探测）与 `snc deps install --scenario example --config nodes.yaml --yes`（支持 `--dry-run`、`--force`、`--install-dir`、`--deps-source auto|github|apt|dnf`）。
- 默认 `auto` 安装源顺序：GitHub Release 静态资产 -> apt -> dnf；下载的静态资产默认安装到 `/usr/local/bin`（可用 `--install-dir` 修改）。
- 插件二进制本身来自官方插件仓库（`snc plugins update --yes`）。

权限：`stress-ng` 使用 sudo 启动，预检要求每个节点具有 root 或 sudo 权限（免密 `sudo -n`，或在 TTY 上交互输入 sudo 密码）。

## 参数

| 参数 | 类型 | 默认值 | 允许值 / 范围 | 说明 |
| --- | --- | --- | --- | --- |
| `targetPercent` | 浮点数 | `80` | `(0, 100]`；`<= 0` 或 `> 100` 回退为 `80` | 所有 VM worker 合计分配的整机 `MemTotal` 百分比。名称区分大小写（插件不读取 `target_percent`） |
| `workers` | 整数 | `16` | 任意整数；`< 1` 时变为 `1` | 传给 `stress-ng --vm <workers>`（VM worker 进程数） |
| `method` | 字符串 | `all` | 任意 `stress-ng --vm-method` 名称，如 `all`、`walk-1`、`flip` | 传给 `stress-ng --vm-method <method>`。空值或未设置时使用 `all` |

参数解析较宽松：`targetPercent` 非数字、`workers` 非整数，或 `method` 不是非空字符串时，回退到默认值。`targetPercent` 类型为 float、`workers` 类型为 int，因此 CLI 值的类型推断（`--check-param memory.targetPercent=50` 解析为 float，`memory.workers=4` 解析为 int）与插件一致。

时长不是插件参数。它来自场景检查项/profile 或 `--duration`（允许范围 `1m`–`168h`）；插件 profile 默认值为 `fast: 1h`、`durable: 24h`。插件内部遇到非正时长会回退为 1h，并以四舍五入后的整秒数加 `s` 后缀传给 stress-ng。

参数机制：场景检查项在 `options:` 下设置参数；CLI 用 `--check-param <check>.<key>=<value>` 覆盖非时长参数（可重复）。值按 int、float、bool、否则 string 解析；字符串列表参数也接受逗号分隔值；map 参数只能在场景 YAML 中设置。`<check>.duration` 会被拒绝并提示改用 `--duration`；`<check>.enabled=true|false` 在过滤前开关场景检查项（例如 `--check-param memory.enabled=false`）。

## 使用示例

内置 `example` 场景（`memory` 检查项：`fast` 1h，`durable` 24h）：

```yaml
    - name: memory
      plugin: stress-ng-mem
      enabled: true
      profiles:
        fast:    { duration: 1h }
        durable: { duration: 24h }
      options:
        targetPercent: 80
        workers: 16
```

```bash
# 在本地控制节点运行 fast profile 默认（1h）的内存压力测试
snc check --scenario example --only-check memory --yes

# 1 分钟短测：目标为 MemTotal 的 50%，4 个 worker，walk-1 方法
snc check --scenario example --only-check memory --duration 1m \
  --check-param memory.targetPercent=50 --check-param memory.workers=4 \
  --check-param memory.method=walk-1 --yes

# 远端清单节点，durable profile 缩短为 2h，缺失 stress-ng 时自动安装
snc check --scenario example --config nodes.yaml --profile durable \
  --only-check memory --duration 2h --install-deps --yes

# 只校验并预览计划，不启动压力测试
snc check --scenario example --only-check memory --dry-run
```

```bash
# example 场景的依赖流程（cpu 与 memory 都需要 stress-ng）
snc deps check --scenario example --config nodes.yaml
snc deps install --scenario example --config nodes.yaml --yes
```

## 注意事项

- 插件在 `plugins-v0.1.11` 中由 `memory` 更名为 `stress-ng-mem`（版本 2.0.0）。检查项 ID 仍为 `memory`，因此 `--only-check memory`、`--check-param memory.*` 与 criteria 的键无需调整。
- 这是压力测试而非基准测试：它会分配并持续反复读写整机内存约 `targetPercent` 百分比（`--vm-keep --vm-method`），可能把主机推入内存压力、swap 抖动或 OOM kill。请在维护窗口执行并用 `--yes` 确认；`--dry-run` 只预览计划不触碰节点。
- 压力测试运行必须显式给出 `--yes`；`--duration` 允许范围 `1m`–`168h`；不提供按检查项覆盖时长的参数。
- 默认规则没有 `WARN`：检查只会给出 `PASS`、`FAIL` 或 `ERROR`（指标缺失/采集失败）。在默认规则 `peak_mem_percent >= 80` 下，`peak_mem_percent < 80` 判为 `FAIL`。
- 判定来自 criteria 规则而非插件上报 findings；规则可被场景 `criteria-default.yaml` 或用户 `--criteria` 文件覆盖。
- `peak_mem_percent` 与 `memory_used_percent` 都携带采样到的内存使用率峰值；运行期间的中间采样也以 `memory_used_percent` 上报，但最终指标采用峰值。
- `oom_events` 是运行前后 `/proc/vmstat` 中 `oom_kill` 计数汇总的差值；若计数不可用或回退则报告为 0。
- 退出码非零但没有匹配到错误行时，`compute_errors` 仍会被置为 1。
- `stress-ng` 使用 sudo 运行；预检阶段需要免密 sudo 或交互式 TTY 输入密码。
