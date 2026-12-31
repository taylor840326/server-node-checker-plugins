---
name: amd-cpu
description: "AMD EPYC CPU platform, x2APIC, SMT and cpufreq governor check · AMD EPYC 平台、x2APIC、SMT 与 cpufreq 调频策略检查"
---

# amd-cpu

## English

### When to use

Use this plugin to audit AMD EPYC hosts for CPU-side tuning prerequisites: whether the CPU is recognized as EPYC Rome, whether `x2apic` is enabled, whether SMT matches the expected state for HPC/InfiniBand latency tuning, and whether the cpufreq governor matches the expected performance policy. It is part of the bundled `amd-epyc` scenario.

### Prerequisites and dependencies

- Linux node with `/proc/cpuinfo` and `/sys/devices/system/cpu` readable. No external tools, no apt/dnf packages, no sudo, no writes, no traffic.
- `snc deps check` / `--install-deps` have nothing to install for this plugin.
- Non-AMD hosts are not failures: all four sub-checks become SKIP with the reason in the message.

### Options

| Option | Type | Default | Allowed values | Description |
| --- | --- | --- | --- | --- |
| `cpuProfile` | string | `epyc-rome` | `epyc-rome` only | Target platform profile; any other value is a plugin error |
| `expectedSmt` | string | `disabled` | `disabled`, `enabled`, `any` (case-insensitive) | Expected SMT state |
| `expectedGovernor` | string | `performance` | any non-empty string (case-insensitive compare) | Expected cpufreq governor for every CPU |
| `skipControl` | bool | `false` | `true`, `false` | Skip all four sub-checks on the control node (`role: control`) only |

Options go in scenario YAML `options:` or via `--check-param amd-cpu.<key>=<value>`. `--check-param amd-cpu.enabled=true|false` toggles the check.

### Usage

Bundled `amd-epyc` scenario:

```bash
snc check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --yes --only-check amd-cpu
```

Custom minimal scenario at `<dir>/amd-cpu-lab/scenario.yaml`:

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: amd-cpu-lab
  version: 1.0.0
  minSncVersion: v0.5.1
spec:
  defaultProfile: fast
  profiles:
    fast: { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: amd-cpu
      plugin: amd-cpu
      enabled: true
      options:
        cpuProfile: epyc-rome
        expectedSmt: disabled
        expectedGovernor: performance
        skipControl: false
```

```bash
snc check --scenario amd-cpu-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check amd-cpu \
  --check-param amd-cpu.expectedSmt=any \
  --check-param amd-cpu.skipControl=true
```

### Reading verdicts

- PASS: Rome recognized, `x2apic` flag present, SMT and governor match expectations. PASS findings carry the `cpu_platform_rome`/`x2apic`/`smt_enabled`/`governor_performance` metrics as `1`.
- WARN (`cpu_platform_rome`/`x2apic`/`smt_enabled`/`governor_performance` = 0): non-Rome AMD CPU (`cpu_platform`), missing `x2apic`, SMT mismatch, or governor mismatch. These are tuning issues, not unreadable data; check the finding message for the observed vs expected values.
- SKIP: non-AMD host, `skipControl=true` on the control node, SMT state unknown (no `smt/active`, `smt/control` or `topology/thread_siblings_list` state), or no readable `scaling_governor` files. SKIP is not a pass — verify the host exposes the expected sysfs interfaces.
- ERROR: `/proc/cpuinfo` read/command failure (first sub-check ERROR, the other three SKIP) or invalid option values (`cpuProfile`, `expectedSmt`).
- Check verdict = ERROR > WARN > PASS with SKIP lowest (e.g. any WARN → WARN; all SKIP → SKIP; PASS + SKIP → PASS). Details: [README.md](../../plugins/amd-cpu/README.md) · [README.zh-CN.md](../../plugins/amd-cpu/README.zh-CN.md)

## 中文

### 何时使用

用于核查 AMD EPYC 主机的 CPU 侧调优前提：CPU 是否识别为 EPYC Rome、是否启用 `x2apic`、SMT 状态是否符合 HPC/InfiniBand 调优预期、cpufreq governor 是否符合性能策略。它是内置 `amd-epyc` 场景的一部分。

### 前置条件与依赖

- Linux 节点，可读取 `/proc/cpuinfo` 与 `/sys/devices/system/cpu`。无外部工具依赖，无需 apt/dnf 包，不需要 sudo，不写入任何内容，不产生流量。
- `snc deps check` / `--install-deps` 对本插件没有需要安装的项。
- 非 AMD 主机不算失败：四项子检查都会 SKIP，并在消息中给出原因。

### 参数

| 参数 | 类型 | 默认值 | 允许值 | 说明 |
| --- | --- | --- | --- | --- |
| `cpuProfile` | 字符串 | `epyc-rome` | 仅 `epyc-rome` | 目标平台 profile；其它值会触发插件错误 |
| `expectedSmt` | 字符串 | `disabled` | `disabled`、`enabled`、`any`（忽略大小写） | 期望的 SMT 状态 |
| `expectedGovernor` | 字符串 | `performance` | 任意非空字符串（忽略大小写比较） | 期望所有 CPU 使用的 cpufreq governor |
| `skipControl` | 布尔 | `false` | `true`、`false` | 仅在控制节点（`role: control`）上跳过全部四项子检查 |

参数写在场景 YAML 的 `options:` 中，或用 `--check-param amd-cpu.<key>=<value>` 覆盖。`--check-param amd-cpu.enabled=true|false` 可开关该检查项。

### 用法

内置 `amd-epyc` 场景：

```bash
snc check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --yes --only-check amd-cpu
```

自定义最小场景，位于 `<dir>/amd-cpu-lab/scenario.yaml`：

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: amd-cpu-lab
  version: 1.0.0
  minSncVersion: v0.5.1
spec:
  defaultProfile: fast
  profiles:
    fast: { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: amd-cpu
      plugin: amd-cpu
      enabled: true
      options:
        cpuProfile: epyc-rome
        expectedSmt: disabled
        expectedGovernor: performance
        skipControl: false
```

```bash
snc check --scenario amd-cpu-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check amd-cpu \
  --check-param amd-cpu.expectedSmt=any \
  --check-param amd-cpu.skipControl=true
```

### 判定解读

- PASS：识别为 Rome、存在 `x2apic` 标志、SMT 与 governor 均符合预期。PASS finding 的 `cpu_platform_rome`/`x2apic`/`smt_enabled`/`governor_performance` 指标为 `1`。
- WARN（对应指标为 0）：非 Rome 的 AMD CPU（`cpu_platform`）、缺少 `x2apic`、SMT 不符或 governor 不符。这些属于调优问题而非数据不可读；请在 finding 消息中查看实际值与期望值。
- SKIP：非 AMD 主机、控制节点上 `skipControl=true`、SMT 状态未知（无 `smt/active`、`smt/control` 或 `topology/thread_siblings_list` 状态）、或没有可读的 `scaling_governor` 文件。SKIP 不是通过——需确认主机暴露了预期的 sysfs 接口。
- ERROR：`/proc/cpuinfo` 读取/命令失败（首项子检查 ERROR，其余三项 SKIP），或参数值非法（`cpuProfile`、`expectedSmt`）。
- 检查项判定 = ERROR > WARN > PASS，SKIP 最低（任一 WARN → WARN；全 SKIP → SKIP；PASS + SKIP → PASS）。详见：[README.md](../../plugins/amd-cpu/README.md) · [README.zh-CN.md](../../plugins/amd-cpu/README.zh-CN.md)
