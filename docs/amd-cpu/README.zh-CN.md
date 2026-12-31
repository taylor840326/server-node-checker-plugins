[English](README.md) | 简体中文

# amd-cpu

`amd-cpu` 是 AMD EPYC CPU 平台检查（插件版本 1.0.0，分类 `platform`，顺序 50）。它在每个节点执行四项只读子检查：CPU 平台是否为 EPYC Rome、是否启用 `x2apic` CPU 标志、SMT 状态是否符合预期、cpufreq 调频策略（governor）是否符合预期。仅读取 `/proc/cpuinfo` 和 Linux `/sys/devices/system/cpu` 下的条目，不修改任何东西，也不需要 sudo。

## 检查项与判定

插件为每项子检查输出一条 finding（PASS、WARN、SKIP 都会输出），并附带 0/1 数据指标。检查项名为 `amd-cpu`；指标标签 `cpu_model` 记录 CPU 型号名，证据中列出 vendor、model、family 和 model number。

| 子检查 | Finding 指标 | PASS | WARN | SKIP | ERROR |
| --- | --- | --- | --- | --- | --- |
| CPU 平台 | `cpu_platform` | 识别为 AMD EPYC Rome（期望 `EPYC Rome`） | 是 AMD CPU 但未识别为 Rome（如 EPYC 9R14）；期望 `EPYC Rome` | 非 AMD CPU；或控制节点上 `skipControl=true` | 读取 `/proc/cpuinfo` 失败 / 命令失败 |
| x2APIC | `x2apic` | CPU flags 中存在 `x2apic`（期望 `x2apic flag enabled`） | AMD CPU 但缺少 `x2apic` 标志（需在 BIOS 中启用 x2APIC） | 同上的 SKIP 情况 | — |
| SMT | `smt` | 符合 `expectedSmt`（`disabled`/`enabled`）；`expectedSmt=any` 时任意已知状态均 PASS（`SMT is <state> (expected any)`） | 状态与 `expectedSmt` 不符（期望 disabled 实际 enabled，或期望 enabled 实际 disabled） | SMT 状态无法读取/未知；非 AMD；控制节点上 `skipControl`；CPU 信息不可用 | — |
| Governor | `governor` | 所有 CPU 的 `scaling_governor` 都等于 `expectedGovernor`（忽略大小写） | 任一 CPU 的 governor 与 `expectedGovernor` 不同 | 没有可读的 `/sys/devices/system/cpu/cpu*/cpufreq/scaling_governor` 文件（`cpufreq interface unavailable`）；非 AMD；控制节点上 `skipControl`；CPU 信息不可用 | — |

数据指标（标签 `cpu_model`、`cpu_vendor`）：`cpu_platform_rome`、`x2apic`、`smt_enabled`、`governor_performance`——PASS 为 `1`，WARN/SKIP 为 `0`。

规则细节：

- **CPU 平台**：AMD 判定要求 `vendor_id` = `AuthenticAMD`（忽略大小写）或型号名包含 `AMD`。Rome 识别是启发式的：`cpu family` 23 + `model` 49，或 `EPYC` 型号名 token 匹配 `7Bxx`、`7H12`，或 4 个字符且形如 `7xx2`（如 `7F52`、`7F72`；用于 EPYC 7002 系列及 OEM Rome 型号）。其它 AMD 型号记为 WARN，不是 FAIL。
- **SMT**：读取 `/sys/devices/system/cpu/smt/active`（回退 `smt/control`）：`0`/`off`/`forceoff` → disabled，`1`/`on` → enabled，`notsupported` → disabled。若不可用，则回退读取 `/sys/devices/system/cpu/cpu0/topology/thread_siblings_list`：包含 `,` 或 `-` → enabled，否则 disabled。两者都无法得出状态时该子检查为 SKIP。
- **Governor**：拼接所有可读的 `cpu*/cpufreq/scaling_governor` 值，去重并转小写。输出为空（无 cpufreq 接口，例如某些虚拟机或内核未提供 scaling）→ SKIP，不是 FAIL。多个不同 governor → WARN 并列出它们。
- **skipControl**：当 `skipControl=true` 且节点为控制节点（`role: control`）时，四项子检查全部 SKIP，备注 `control node skipped (skipControl=true)`，且不读取 CPU/sysfs。其它节点仍正常检查。

检查项判定汇总遵循插件 findings 协议：取最严重 finding 判定，优先级 ERROR > FAIL > WARN > PASS，SKIP 最低（全 SKIP → SKIP；PASS + SKIP → PASS；任一 WARN → WARN；任一 ERROR → ERROR）。本插件不产生 FAIL；非 Rome 的 AMD CPU 等子检查 WARN 不会让检查 FAIL，但会使检查项判定为 WARN。

## 依赖

不需要任何外部工具或软件包。插件只使用节点上标准的 shell 内建/命令（`cat`、`tr`、`sort` 以及遍历 sysfs 通配符的 `for` 循环）读取 `/proc/cpuinfo` 和 `/sys/devices/system/cpu/*`；不需要 root/sudo，不写入任何内容。`snc deps check` / `snc deps install --install-deps` 对本插件没有需要安装的项；描述符与 `catalog.yaml` 均未声明 `Requirements`。

- 平台：`linux/amd64`、`linux/arm64`（二进制 `snc-plugin-amd-cpu-linux-{amd64,arm64}`）。
- 安装/使用：无需额外安装任何依赖；用 `snc plugins update --yes` 部署/更新插件二进制即可。

## 参数

| 参数 | 类型 | 默认值 | 允许值/范围 | 说明 |
| --- | --- | --- | --- | --- |
| `cpuProfile` | 字符串 | `epyc-rome` | 仅 `epyc-rome` | 目标 CPU 平台 profile。其它值会触发插件配置错误（`unsupported cpuProfile ...`）。 |
| `expectedSmt` | 字符串 | `disabled` | `disabled`、`enabled`、`any`（忽略大小写；空字符串回退默认值） | `smt` 子检查期望的 SMT 状态。 |
| `expectedGovernor` | 字符串 | `performance` | 非空字符串；与 `scaling_governor` 值忽略大小写比较 | 期望所有 CPU 使用的 cpufreq governor。 |
| `skipControl` | 布尔 | `false` | `true`、`false` | 为 `true` 且节点是控制节点（`role: control`）时，四项子检查全部 SKIP，该节点不执行检查。 |

**如何设置**

- 场景 YAML：写在检查项的 `options:` 映射里（参数名区分大小写）。
- CLI 覆盖：`snc check ... --check-param amd-cpu.<key>=<value>`（可重复，非 duration）。取值按 int、float、bool、字符串顺序解析，因此 `amd-cpu.expectedSmt=disabled`、`amd-cpu.expectedGovernor=performance`、`amd-cpu.skipControl=true`、`amd-cpu.cpuProfile=epyc-rome` 均可用。
- `--check-param amd-cpu.enabled=true|false` 用于开关检查项（由 `snc` 消费，不是插件参数）。
- 非法值（如 `amd-cpu.cpuProfile=epyc-genoa`、`amd-cpu.expectedSmt=maybe`）会在查询任何节点之前以参数错误使检查失败。

## 使用示例

### 1. 内置 `amd-epyc` 场景

四个 AMD 插件都打包在 `amd-epyc` 场景中（场景仓库 `server-node-scenarios`，场景版本 1.0.0，`minSncVersion: v0.5.1`，包含检查项 `connectivity`、`amd-cpu`、`amd-memory`、`amd-numa`、`amd-iommu`）：

```bash
snc check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --yes --only-check amd-cpu
```

### 2. 最小自定义场景

AMD 插件不属于其它任何内置场景。将以下内容放入 `<dir>/amd-cpu-lab/scenario.yaml`：

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: amd-cpu-lab
  version: 1.0.0
  description: AMD EPYC CPU tuning check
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
  --config nodes.yaml --yes --only-check amd-cpu
```

### 3. CLI 覆盖

```bash
# 接受任意 SMT 状态，期望 powersave governor，跳过控制节点
snc check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --yes --only-check amd-cpu \
  --check-param amd-cpu.expectedSmt=any \
  --check-param amd-cpu.expectedGovernor=powersave \
  --check-param amd-cpu.skipControl=true
```

## 注意事项

- 只读：通过 shell 命令读取 `/proc/cpuinfo` 与 sysfs；不需要 sudo，不写入文件，不产生流量。
- `skipControl=true` 只跳过角色为 `control` 的节点；工作节点（`role: worker`，以及 `nodes.yaml` 中省略 role 的节点）仍会完整检查。
- 非 AMD 主机四项子检查全部 SKIP（不会报 FAIL）；请结合 finding 消息/证据确认主机确实不是 AMD，而不是读取失败。
- `expectedGovernor` 接受任意字符串；设为不常见的值（如 `powersave`）时，只有所有可读 CPU 都报告该 governor 才会 PASS。空字符串会回退默认值 `performance`。
- Rome 判定是启发式的（family/model 与型号名 token）。其它 AMD EPYC 代际会令 `cpu_platform` 为 WARN，而 x2APIC/SMT/governor 仍会继续评估。
- 节点没有可读的 `scaling_governor` 文件（未暴露 cpufreq 接口，例如部分虚拟机）时，`governor` 为 SKIP，而不是 WARN。
- `cpuProfile` 目前仅支持 `epyc-rome`；其它取值属于配置错误。
