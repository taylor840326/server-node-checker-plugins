---
name: ipmi
description: "Local read-only IPMI inspection: BMC access, sensors, SEL, FRU and chassis status via ipmitool · 本地只读 IPMI 检查：通过 ipmitool 检查 BMC、传感器、SEL、FRU 与机箱状态"
---

# ipmi

## English

### When to use

Use this skill to inspect a physical Linux node's **local BMC via IPMI**: is the BMC accessible, are any sensors in warning/critical state, is the System Event Log full or does it contain critical events, and to record FRU/chassis status. It works only against each node's local IPMI device (`/dev/ipmi*`) — not remote BMCs over LAN. The plugin is standalone and not part of any bundled scenario.

### Prerequisites and dependencies

- `ipmitool >= 1.8.18` (apt/dnf `ipmitool`; `linux/amd64`, `linux/arm64`) — declared in `catalog.yaml` / `manifest.json`; every `ipmitool` command runs with `sudo`.
- The node must have a locally accessible IPMI device; target nodes need root/sudo (passwordless sudo/NOPASSWD for non-interactive runs).
- Fetch plugins with `snc plugins update --yes`; check with `snc deps check --scenario <scenario> --scenario-dir <dir>`; install with `snc check ... --install-deps --yes` or `snc deps install --scenario <scenario> --scenario-dir <dir> --yes` (or manually `sudo apt-get install -y ipmitool` / `sudo dnf install -y ipmitool`).

### Options

| Option | Type | Default | Range / allowed values |
| --- | --- | --- | --- |
| — (none) | — | — | The plugin reads no options; `options:` keys are ignored |

The only related CLI switch is the generic `--check-param <check>.enabled=true|false` (e.g. `--check-param ipmi.enabled=true` for a check entry named `ipmi`), handled by `snc` to enable/disable the check for the run.

### Usage

```yaml
# ~/snc-scenarios/storage-baseline/scenario.yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: storage-baseline
  version: 1.0.0
  minSncVersion: v0.6.0
spec:
  defaultProfile: fast
  profiles:
    fast:    { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: ipmi
      plugin: ipmi
      enabled: true
```

```bash
snc deps check --scenario storage-baseline --scenario-dir ~/snc-scenarios
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --config nodes.yaml --yes \
  --only-check ipmi --install-deps
```

### Reading verdicts

- `bmc_info` PASS = `ipmitool mc info` succeeded; ERROR (with the other four SKIP) = `ipmitool` missing, permission/privilege error, or other non-zero exit; when output indicates no local IPMI device/unsupported platform, **all five sub-checks are SKIP** (`ipmi_available=0`).
- `sensors` FAIL = any `cr` or `nr` sensor; WARN = any `nc`; PASS = all `ok` (ns/unk are listed in the message but do not escalate); SKIP = no sensor records or unsupported/no sensors; ERROR = command/permission failure.
- `sel` WARN = overflow (Overflow true/yes/1, Percent Used ≥ 100, or `sel is full`) or any critical/non-recoverable/fatal event in `sel list`; PASS = neither; SKIP = `sel info` non-zero without permission error; ERROR = permission error or `ipmitool` missing/exec failure.
- `fru` and `chassis` are PASS when the command returns non-empty output, otherwise SKIP; they never affect the overall verdict. Metrics: `ipmi_available`, `sensor_nc`, `sensor_cr`, `sensor_nr`, `sel_entries`, `sel_overflow`, `sel_critical`.

Detailed docs: [README.md](../../plugins/ipmi/README.md) · [README.zh-CN.md](../../plugins/ipmi/README.zh-CN.md)

## 中文

### 何时使用

用于检查物理 Linux 节点的**本地 BMC（IPMI）**：BMC 是否可访问、是否有传感器处于警告/严重状态、系统事件日志（SEL）是否写满或含关键事件，并记录 FRU 与机箱状态。仅针对每个节点本机的 IPMI 设备（`/dev/ipmi*`），不通过 LAN 访问远程 BMC。该插件是独立插件，不属于任何内置场景。

### 前置条件与依赖

- `ipmitool >= 1.8.18`（apt/dnf 包名 `ipmitool`；`linux/amd64`、`linux/arm64`）——声明于 `catalog.yaml` / `manifest.json`；所有 `ipmitool` 命令都以 `sudo` 执行。
- 节点必须具备可本地访问的 IPMI 设备；目标节点需要 root/sudo 权限（非交互运行需免密 sudo/NOPASSWD）。
- 用 `snc plugins update --yes` 拉取插件；用 `snc deps check --scenario <scenario> --scenario-dir <dir>` 检查；用 `snc check ... --install-deps --yes` 或 `snc deps install --scenario <scenario> --scenario-dir <dir> --yes` 安装（或手动 `sudo apt-get install -y ipmitool` / `sudo dnf install -y ipmitool`）。

### 参数

| 参数 | 类型 | 默认值 | 范围 / 允许值 |
| --- | --- | --- | --- |
| —（无） | — | — | 插件不读取任何参数；`options:` 中的键会被忽略 |

唯一相关的 CLI 开关是通用的 `--check-param <check>.enabled=true|false`（检查条目名为 `ipmi` 时即 `--check-param ipmi.enabled=true`），由 `snc` 处理，用于在本轮运行中启用/禁用该检查。

### 使用示例

```yaml
# ~/snc-scenarios/storage-baseline/scenario.yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: storage-baseline
  version: 1.0.0
  minSncVersion: v0.6.0
spec:
  defaultProfile: fast
  profiles:
    fast:    { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: ipmi
      plugin: ipmi
      enabled: true
```

```bash
snc deps check --scenario storage-baseline --scenario-dir ~/snc-scenarios
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --config nodes.yaml --yes \
  --only-check ipmi --install-deps
```

### 如何解读判定

- `bmc_info` PASS = `ipmitool mc info` 成功；ERROR（其余四项 SKIP）= `ipmitool` 缺失、权限/特权错误或其他非零退出；若输出表示无本地 IPMI 设备/平台不支持，则**五项子检查全部 SKIP**（`ipmi_available=0`）。
- `sensors` FAIL = 存在 `cr` 或 `nr` 传感器；WARN = 存在 `nc`；PASS = 全部 `ok`（`ns`/`unk` 会列在消息中但不会升级判定）；SKIP = 无传感器记录或不支持/无传感器；ERROR = 命令或权限失败。
- `sel` WARN = 溢出（Overflow 为 true/yes/1、Percent Used ≥ 100，或 `sel is full`）或 `sel list` 中存在关键/不可恢复/fatal 事件；PASS = 均无；SKIP = `sel info` 非零退出且非权限错误；ERROR = 权限错误或 `ipmitool` 缺失/执行失败。
- `fru` 与 `chassis` 在命令返回非空输出时为 PASS，否则 SKIP，不影响总体判定。指标：`ipmi_available`、`sensor_nc`、`sensor_cr`、`sensor_nr`、`sel_entries`、`sel_overflow`、`sel_critical`。

详细文档：[README.md](../../plugins/ipmi/README.md) · [README.zh-CN.md](../../plugins/ipmi/README.zh-CN.md)
