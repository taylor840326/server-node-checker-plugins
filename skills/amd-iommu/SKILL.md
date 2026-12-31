---
name: amd-iommu
description: "AMD EPYC IOMMU state and iommu=pt kernel cmdline check · AMD EPYC IOMMU 状态与 iommu=pt 内核命令行检查"
---

# amd-iommu

## English

### When to use

Use this plugin to check AMD EPYC hosts for IOMMU state: whether the IOMMU is disabled, enabled with `iommu=pt` (pass-through, preferred for bare-metal HPC performance), or enabled without `iommu=pt` (WARN), and to catch cmdline/sysfs inconsistencies. It is part of the bundled `amd-epyc` scenario.

### Prerequisites and dependencies

- Linux node with `/proc/cpuinfo`, `/proc/cmdline`, `/sys/kernel/iommu_groups` and `/sys/class/iommu` readable.
- No external tools, no apt/dnf packages, no sudo, no writes, no traffic; `snc deps check` / `--install-deps` have nothing to install.
- Non-AMD hosts are SKIPped without reading cmdline/sysfs.

### Options

This plugin reads **no options**.

| Option | Type | Default | Allowed values | Description |
| --- | --- | --- | --- | --- |
| — | — | — | — | No plugin options are read. |

- `--check-param amd-iommu.enabled=true|false` toggles the check item (consumed by `snc`, not passed to the plugin) and is the only useful `--check-param` for this plugin.
- Scenario YAML `options:` may be omitted for the `amd-iommu` check item.

### Usage

Bundled `amd-epyc` scenario:

```bash
snc check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --yes --only-check amd-iommu
```

Custom minimal scenario at `<dir>/amd-iommu-lab/scenario.yaml`:

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: amd-iommu-lab
  version: 1.0.0
  minSncVersion: v0.5.1
spec:
  defaultProfile: fast
  profiles:
    fast: { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: amd-iommu
      plugin: amd-iommu
      enabled: true
```

```bash
snc check --scenario amd-iommu-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check amd-iommu \
  --check-param amd-iommu.enabled=true
```

### Reading verdicts

Single finding, metric `iommu_state`; data metrics `iommu_enabled` and `iommu_pt` (0/1).

- PASS (`IOMMU disabled`): cmdline has `iommu=off`/`amd_iommu=off` (checked first, regardless of sysfs), or no active IOMMU entries (0 groups and 0 `/sys/class/iommu` entries) and no enabling flag.
- PASS (`IOMMU enabled with iommu=pt`): IOMMU active (groups or class entries > 0) and cmdline contains `iommu=pt`. `iommu_enabled=1`, `iommu_pt=1`.
- WARN (`IOMMU enabled with iommu=pt`): IOMMU active without `iommu=pt`; the message recommends adding `iommu=pt` or disabling IOMMU for bare-metal HPC performance. `iommu_enabled=1`, `iommu_pt=0`.
- SKIP (`IOMMU state`): non-AMD CPU, `/proc/cpuinfo` or `/proc/cmdline` read failure, sysfs read failure, or cmdline has an enabling flag (`iommu=on|force|pt`, `amd_iommu=on`) while sysfs shows no active IOMMU entries. SKIP means "state not determined" — read the message, do not treat as healthy.
- The plugin never emits FAIL or ERROR. Details: [README.md](../../plugins/amd-iommu/README.md) · [README.zh-CN.md](../../plugins/amd-iommu/README.zh-CN.md)

## 中文

### 何时使用

用于检查 AMD EPYC 主机的 IOMMU 状态：IOMMU 是已关闭、已启用且带 `iommu=pt`（直通模式，裸金属 HPC 性能首选），还是已启用但缺少 `iommu=pt`（WARN），并发现命令行与 sysfs 不一致的情况。它是内置 `amd-epyc` 场景的一部分。

### 前置条件与依赖

- Linux 节点，可读取 `/proc/cpuinfo`、`/proc/cmdline`、`/sys/kernel/iommu_groups` 和 `/sys/class/iommu`。
- 无外部工具、无需 apt/dnf 包、不需要 sudo、不写入、不产生流量；`snc deps check` / `--install-deps` 没有需要安装的项。
- 非 AMD 主机直接 SKIP，不读取 cmdline/sysfs。

### 参数

本插件**不读取任何参数**。

| 参数 | 类型 | 默认值 | 允许值 | 说明 |
| --- | --- | --- | --- | --- |
| — | — | — | — | 不读取任何插件参数。 |

- `--check-param amd-iommu.enabled=true|false` 用于开关检查项（由 `snc` 消费，不会传给插件），也是本插件唯一有用的 `--check-param`。
- `amd-iommu` 检查项的 `options:` 在场景 YAML 中可以省略。

### 用法

内置 `amd-epyc` 场景：

```bash
snc check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --yes --only-check amd-iommu
```

自定义最小场景，位于 `<dir>/amd-iommu-lab/scenario.yaml`：

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: amd-iommu-lab
  version: 1.0.0
  minSncVersion: v0.5.1
spec:
  defaultProfile: fast
  profiles:
    fast: { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: amd-iommu
      plugin: amd-iommu
      enabled: true
```

```bash
snc check --scenario amd-iommu-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check amd-iommu \
  --check-param amd-iommu.enabled=true
```

### 判定解读

单条 finding，指标 `iommu_state`；数据指标 `iommu_enabled` 与 `iommu_pt`（0/1）。

- PASS（`IOMMU disabled`）：命令行包含 `iommu=off`/`amd_iommu=off`（最先判断，不看 sysfs），或没有活动 IOMMU 条目（groups 为 0 且 `/sys/class/iommu` 为 0 条）且没有启用标志。
- PASS（`IOMMU enabled with iommu=pt`）：IOMMU 活动（groups 或 class 条目 > 0）且命令行包含 `iommu=pt`。`iommu_enabled=1`、`iommu_pt=1`。
- WARN（`IOMMU enabled with iommu=pt`）：IOMMU 活动但缺少 `iommu=pt`；消息建议添加 `iommu=pt` 或在裸金属 HPC 性能场景下关闭 IOMMU。`iommu_enabled=1`、`iommu_pt=0`。
- SKIP（`IOMMU state`）：非 AMD CPU、读取 `/proc/cpuinfo` 或 `/proc/cmdline` 失败、sysfs 读取失败，或命令行带启用标志（`iommu=on|force|pt`、`amd_iommu=on`）但 sysfs 没有活动 IOMMU 条目。SKIP 表示“状态未确定”——请查看消息，不要当作健康。
- 本插件从不输出 FAIL 或 ERROR。详见：[README.md](../../plugins/amd-iommu/README.md) · [README.zh-CN.md](../../plugins/amd-iommu/README.zh-CN.md)
