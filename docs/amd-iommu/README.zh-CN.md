[English](README.md) | 简体中文

# amd-iommu

`amd-iommu` 是 AMD EPYC IOMMU 状态检查（插件版本 1.0.0，分类 `iommu`，顺序 80）。它报告节点上 IOMMU 是否处于活动状态，以及内核命令行是否传入 `iommu=pt`（直通模式）——裸金属 HPC 部署常用该模式避免 IOMMU 地址转换开销。仅读取 `/proc/cpuinfo`、`/proc/cmdline`、`/sys/kernel/iommu_groups` 和 `/sys/class/iommu`，不修改任何内容，不需要 sudo。

## 检查项与判定

插件输出单条 finding，指标为 `iommu_state`，并附带 0/1 数据指标 `iommu_enabled` 与 `iommu_pt`。检查项名为 `amd-iommu`。

| 判定 | 条件 | 消息/期望值 |
| --- | --- | --- |
| PASS（未启用） | 内核命令行包含 `iommu=off` 或 `amd_iommu=off`，**或** 没有活动 IOMMU（`/sys/kernel/iommu_groups` 为 0 条且 `/sys/class/iommu` 为 0 条）且命令行没有启用标志（`iommu=on|force|pt` 或 `amd_iommu=on`） | 期望 `IOMMU disabled`；消息 `IOMMU is disabled (kernel command line: iommu=off/amd_iommu=off)` 或 `IOMMU is not enabled (no active IOMMU groups)`。`iommu_enabled=0`、`iommu_pt=0`。 |
| PASS（启用且带 pt） | IOMMU 处于活动状态（groups > 0 或 class > 0）且命令行设置了 `iommu=pt` | 期望 `IOMMU enabled with iommu=pt`；消息 `IOMMU is enabled with iommu=pt`。`iommu_enabled=1`、`iommu_pt=1`。 |
| WARN | IOMMU 处于活动状态但命令行没有 `iommu=pt` | 期望 `IOMMU enabled with iommu=pt`；消息 `IOMMU is enabled but kernel command line has no iommu=pt; add iommu=pt or disable IOMMU for bare-metal HPC performance`。`iommu_enabled=1`、`iommu_pt=0`。 |
| SKIP | 非 AMD CPU（`non-AMD CPU (<model>); AMD IOMMU check skipped`）；读取 `/proc/cpuinfo` 失败；读取 `/proc/cmdline` 失败（`cannot read /proc/cmdline`）；读取 IOMMU sysfs 失败（`cannot read IOMMU sysfs`）；**或** 命令行带有启用标志（`iommu=on|force|pt` 或 `amd_iommu=on`）但 sysfs 显示没有活动 IOMMU（`IOMMU command line flags present (<cmdline>) but no active IOMMU groups/class entries were found`） | 期望 `IOMMU state`；消息说明原因。 |
| ERROR | 本插件不会产生 —— 所有读取失败与不一致情况都报告为 SKIP | — |

规则细节与优先级：

- `/proc/cmdline` 按空白分词；`key=value` 形式的键值都转为小写存储（重复键以最后一个值为准），裸 token 存为 `1`。`iommu=pt` → `iommu_pt=1`；`iommu=off` 或 `amd_iommu=off` → 关闭；启用标志 = `iommu` 为 {`on`、`force`、`pt`} 之一，或 `amd_iommu=on`。
- 判定顺序：(1) 命令行含 `iommu=off`/`amd_iommu=off` → 无论 sysfs 如何都 PASS（未启用）；(2) IOMMU 未活动但存在启用标志 → SKIP；(3) IOMMU 未活动 → PASS（未启用）；(4) IOMMU 活动且 `iommu=pt` → PASS；(5) IOMMU 活动但没有 `iommu=pt` → WARN。
- IOMMU 是否“活动”由 `/sys/kernel/iommu_groups/*` 与 `/sys/class/iommu/*` 的条目数决定（目录不存在计为 0）。
- 由于只有一项子检查，检查项判定就是该 finding 的判定。不产生 FAIL。

## 依赖

不需要任何外部工具或软件包。插件读取 `/proc/cpuinfo` 和 `/proc/cmdline`，并运行一个使用 `ls -1` 遍历 `/sys/kernel/iommu_groups` 和 `/sys/class/iommu` 的 POSIX `sh -c` 脚本。不需要 root/sudo，不写入任何内容。`snc deps check` / `snc deps install --install-deps` 对本插件没有需要安装的项；描述符与 `catalog.yaml` 均未声明 `Requirements`。

- 平台：`linux/amd64`、`linux/arm64`（二进制 `snc-plugin-amd-iommu-linux-{amd64,arm64}`）。
- 安装/使用：无需额外安装任何依赖；用 `snc plugins update --yes` 更新插件二进制即可。

## 参数

本插件**不读取任何参数**。下表除说明外为空：

| 参数 | 类型 | 默认值 | 允许值/范围 | 说明 |
| --- | --- | --- | --- | --- |
| — | — | — | — | 不读取任何插件参数。 |

- 场景 YAML：`amd-iommu` 检查项可以省略 `options:` 映射；场景 `options:` 中的键不会被本插件消费。
- CLI：`--check-param amd-iommu.enabled=true|false` 在过滤前开关检查项（该键由 `snc` 消费，不会传给插件，也是 `amd-iommu` 唯一有用的 `--check-param`）。

## 使用示例

### 1. 内置 `amd-epyc` 场景

四个 AMD 插件都打包在 `amd-epyc` 场景中（场景仓库 `server-node-scenarios`，场景版本 1.0.0，`minSncVersion: v0.5.1`；检查项 `connectivity`、`amd-cpu`、`amd-memory`、`amd-numa`、`amd-iommu`）：

```bash
snc check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --yes --only-check amd-iommu
```

### 2. 最小自定义场景

AMD 插件不属于其它任何内置场景。将以下内容放入 `<dir>/amd-iommu-lab/scenario.yaml`：

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: amd-iommu-lab
  version: 1.0.0
  description: AMD EPYC IOMMU state check
  minSncVersion: v0.5.1
spec:
  defaultProfile: fast
  profiles:
    fast: { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: connectivity
      plugin: connectivity
      enabled: true
    - name: amd-iommu
      plugin: amd-iommu
      enabled: true
```

```bash
snc check --scenario amd-iommu-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check amd-iommu
```

### 3. 用 `--check-param` 开关检查项

```bash
# 单独运行 amd-iommu（场景中已启用检查项时，enabled=true 即默认行为）
snc check --scenario amd-iommu-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check amd-iommu \
  --check-param amd-iommu.enabled=true

# 在启用了 amd-iommu 的场景中跳过它，执行其它检查
snc check --scenario amd-iommu-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --check-param amd-iommu.enabled=false
```

## 注意事项

- 只读：仅读取 `/proc/cpuinfo`、`/proc/cmdline` 和 sysfs；不需要 sudo，不写入，不产生流量。
- 检查从不输出 FAIL 或 ERROR：读取失败、非 AMD CPU 以及命令行/sysfs 不一致都报告为 SKIP 并附说明。SKIP 表示“状态未确定”，请查看消息，不要当作健康。
- IOMMU 已启用但缺少 `iommu=pt` 是 WARN（性能建议：添加 `iommu=pt` 或在裸金属 HPC 节点上关闭 IOMMU），不是失败。
- 命令行带 `iommu=off`/`amd_iommu=off` 时即使 sysfs 暴露了 IOMMU groups/class 条目也报告 PASS（未启用）；显式关闭标志优先。
- 命令行带 `iommu=on|force|pt` 或 `amd_iommu=on` 但 sysfs 没有活动 groups/class 条目时，检查为 SKIP，而不是猜测 IOMMU 是否真的启用。
- 非 AMD CPU 直接 SKIP，不读取 cmdline/sysfs。
- `--check-param amd-iommu.enabled=true|false` 只开关检查项；插件本身不接受任何参数。
