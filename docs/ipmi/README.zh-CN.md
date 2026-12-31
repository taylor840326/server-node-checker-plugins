[English](README.md) | 简体中文

# ipmi

`ipmi` 插件（类别 `bmc`，版本 `1.0.0`）通过 `ipmitool`（以 `sudo` 执行）执行**本地、只读**的 IPMI 检查：BMC 可达性（`ipmitool mc info`）、传感器健康（`ipmitool sdr elist`）、系统事件日志状态（`ipmitool sel info` 与 `ipmitool sel list`），以及仅作记录的 FRU（`ipmitool fru print`）与机箱状态（`ipmitool chassis status`）。它不通过网络访问 BMC，不清空 SEL，也不修改传感器、电源状态或阈值。它是独立插件，未在任何内置场景中启用。

## 检查项与判定

检查名为 `ipmi`（插件 `ipmi`）。结果按以下指标名报告。

| 子检查（指标） | PASS | WARN | FAIL | SKIP | ERROR |
| --- | --- | --- | --- | --- | --- |
| `bmc_info` | `ipmitool mc info` 退出码为 0（BMC 可访问）；解析厂商与固件版本写入证据。 | — | — | 仅在 `mc info` 早期判定为无本地 IPMI 设备/不支持时：五项子检查全部 SKIP。 | `ipmitool` 无法执行/找不到（退出码 126/127）；权限或特权错误（`permission denied`、`operation not permitted`、`insufficient privilege`、`requested privilege`）；或其他非零退出（如 IPMI 会话/RMCP 失败）。出现 ERROR 时，`sensors`、`sel`、`fru`、`chassis` 为 SKIP（"BMC inaccessible"）。 |
| `sensors` | `ipmitool sdr elist` 退出码为 0，且传感器状态中没有 `nc`、`cr`、`nr`（全部 `ok`，或只有 `ns`/`unk`）。 | 存在任意 `nc`（非严重）状态的传感器。 | 存在任意 `cr`（严重）或 `nr`（不可恢复）状态的传感器。 | `sdr elist` 非零退出且匹配无设备/不支持，或输出包含 `no sensor`/`not found`；或没有任何可解析的传感器记录（`ok+nc+cr+nr == 0` 且无异常状态）。`mc info` 导致的全部 SKIP 也会跳过传感器。 | `sdr elist` 无法执行、找不到（退出码 126/127）、返回权限错误，或因其他原因非零退出。 |
| `sel` | `ipmitool sel info` 退出码为 0，无溢出，且 `sel list` 中没有严重/不可恢复事件（或为空/`no entries`）。 | SEL 溢出（`Overflow` 为 `true`/`yes`/`1`，或 `Percent Used >= 100`，或输出包含 `sel is full`/`sel full`），或 `sel list` 中存在关键事件（行包含 `critical` 但不含 `non-critical`，或包含 `non-recoverable`、`nonrecoverable`、`fatal`、`unrecoverable`）。 | — | `sel info` 非零退出且匹配无设备/`no entries`/`not supported`，或任何其他非零退出（消息中记录退出码）。`mc info` 导致的全部 SKIP 也会跳过 SEL。 | `sel info` 无法执行或 `ipmitool` 找不到（退出码 126/127），或权限错误。 |
| `fru` | `ipmitool fru print` 退出码为 0 且输出非空（仅记录；FRU 文本写入证据）。 | — | — | 命令失败、输出为空，或早期全 SKIP/ERROR 退出。 | — |
| `chassis` | `ipmitool chassis status` 退出码为 0 且输出非空（仅记录；前 20 行写入证据）。 | — | — | 命令失败、输出为空，或早期全 SKIP/ERROR 退出。 | — |

需要特别注意的行为：

- **`mc info` 的提前结束规则**：若 `mc info` 因 `ipmitool` 缺失或运行失败，则 `bmc_info` 为 ERROR，其余四项 SKIP。若 `mc info` 非零退出，则检查输出文本：权限/特权模式 → `bmc_info` ERROR，其余 SKIP；无设备/不支持模式（`could not open device`、`no such file or directory`、`no such device`、`no ipmi`、`not supported`、`iphmi`、`interface not supported`、`no ipmi device`、`device not found`）→ **五项子检查全部 SKIP**（`ipmi_available=0`）并带同一消息；其他错误（如 `Unable to establish IPMI v2 / RMCP+ session`）→ `bmc_info` ERROR，其余 SKIP。
- **传感器解析**：`sdr elist` 的每行按 `|` 拆分，至少需要 3 个字段；从左到右取第一个等于 `ok`、`nc`、`cr`、`nr`、`ns`、`unk`（大小写不敏感）的字段作为状态。以 `sensor` 开头的表头行被跳过。`ns`/`unk` 会出现在消息/证据中，但自身不会触发 WARN/FAIL（只有 `nc` → WARN，`cr`/`nr` → FAIL）。
- **SEL 细节**：`sel info` 成功时总会尝试 `sel list`。包含 `no entries` 或以 `sel ` 开头的行被忽略；最多 8 条关键事件行写入消息。若 `sel list` 失败，会在消息后追加说明（`sel list unavailable: ...` 或 `sel list failed to execute: ...`），但判定仍依据溢出/关键事件。输出为 `no entries` 属正常空 SEL。
- 指标：`ipmi_available`（`mc info` 成功为 `1`，否则 `0`）、`sensor_nc`、`sensor_cr`、`sensor_nr`、`sel_entries`（解析 `Entries : N`）、`sel_overflow`（`1`/`0`）、`sel_critical`。

## 依赖

| 工具 | 最低版本 | apt 包名 | dnf 包名 | 平台 | 用途 |
| --- | --- | --- | --- | --- | --- |
| `ipmitool` | `1.8.18` | `ipmitool` | `ipmitool` | `linux/amd64`、`linux/arm64` | 所有检查：`mc info`、`sdr elist`、`sel info`、`sel list`、`fru print`、`chassis status`——每次调用都使用 `sudo` |

- `catalog.yaml` 与 `manifest.json` 只声明了 `ipmitool >= 1.8.18`（使用 `-V` 探测版本）。
- 所有 `ipmitool` 命令都以 `sudo` 执行。目标节点需要 root/sudo 权限（非交互运行需免密 sudo/NOPASSWD 或 root）。
- BMC 必须能通过内核 IPMI 驱动（`/dev/ipmi*`）在本地访问；插件使用 `ipmitool` 的默认本地接口，不提供远程 LAN/BMC 连接参数。
- 拉取/更新插件二进制：`snc plugins update --yes`。
- 检查依赖：`snc deps check --scenario <scenario> --scenario-dir <dir> [--config nodes.yaml]`。
- 自动安装：`snc deps install --scenario <scenario> --scenario-dir <dir> --yes`，或在 `snc check` 中加 `--install-deps --yes`（必须与 `--yes` 同时给出）。
- 手动安装：`sudo apt-get install -y ipmitool`（Debian/Ubuntu）或 `sudo dnf install -y ipmitool`（RHEL/Fedora/Rocky 系；按 manifest 不需要 EPEL）。

## 参数

**`ipmi` 插件不读取任何插件参数。** 其 `Collect` 忽略参数映射；场景 `options:` 下的任何键都会被忽略。唯一相关的 CLI 控制是通用运行器开关 `--check-param <check>.enabled=true|false`（当检查条目名为 `ipmi` 时即 `--check-param ipmi.enabled=true`），它在过滤检查前为本轮运行启用/禁用该场景检查。该键由 `snc` 消费，不属于插件参数。

| 参数 | 类型 | 默认值 | 允许值 / 范围 | 说明 |
| --- | --- | --- | --- | --- |
| —（无） | — | — | — | 未定义也未读取任何插件参数。 |

## 使用示例

该插件是独立插件，不属于任何内置场景，需要在自定义场景目录的 `<dir>/<scenario>/scenario.yaml` 中加入 `ipmi` 条目。

```yaml
# ~/snc-scenarios/storage-baseline/scenario.yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: storage-baseline
  version: 1.0.0
  description: Custom storage node inspection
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
# 1. 检查 ipmitool 依赖并在本地运行 IPMI 检查
snc plugins update --yes
snc deps check --scenario storage-baseline --scenario-dir ~/snc-scenarios
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --yes --only-check ipmi

# 2. 远程节点清单：缺失时安装 ipmitool，并只运行 IPMI 检查
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --config nodes.yaml --yes \
  --only-check ipmi --install-deps

# 3. 场景中默认禁用该检查，本轮单独启用
#    （场景条目：name: ipmi, plugin: ipmi, enabled: false）
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --config nodes.yaml --yes \
  --only-check ipmi --check-param ipmi.enabled=true
```

## 注意事项

- **仅本地**：插件以 `sudo` 对节点本地 IPMI 设备（`/dev/ipmi*`）运行 `ipmitool`，使用默认接口；没有远程 BMC 地址、凭据或 LAN/LAN+ 接口的参数。
- **只读**：只执行 `mc info`、`sdr elist`、`sel info`、`sel list`、`fru print`、`chassis status`；不清空 SEL、不设置传感器阈值、不开关机或复位机箱。
- **无本地 IPMI 设备/平台不支持**（虚拟机和容器中常见）：五项子检查全部 SKIP 且 `ipmi_available=0`，不是 FAIL。`ipmitool` 缺失（126/127）或权限/通信错误则 `bmc_info` ERROR，其余检查 SKIP。
- `fru` 与 `chassis` 仅作记录（`record only`）：输出非空时 PASS，否则 SKIP，从不产生 WARN/FAIL/ERROR。
- 传感器/SEL 状态解析基于文本启发式（大小写不敏感的标记/正则）；若厂商输出格式没有匹配到任何标记，`sensors` 可能为 SKIP（"no sensor data returned"）。
- 当对应命令失败或被跳过时，`sel_entries`、`sensor_*` 指标保持 `0`；这是插件的默认值，不代表健康读数。
- `ipmi` 是一次性快照；描述符/目录声明的默认时长为 `fast=1m` / `durable=5m`。
