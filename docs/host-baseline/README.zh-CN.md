[English](README.md) | 简体中文

# host-baseline

`host-baseline` 插件（类别 `system`，版本 `1.0.0`）使用只读本地命令执行主机基线检查：操作系统/内核/架构支持情况（`/etc/os-release`、`uname -r`、`uname -m`）、时间同步状态（`timedatectl`、`chronyc` 或 `systemctl is-active`）、大页内存（`/proc/meminfo`）、swap 状态（`/proc/swaps`），以及通过 `sysctls` 映射配置的可选 sysctl 比对。插件记录主机标签（`os`、`kernel`、`arch`、`hostname`）。它不需要外部工具、不使用 sudo、不访问网络，是独立插件，未在任何内置场景中启用。

## 检查项与判定

检查名为 `host-baseline`（插件 `host-baseline`）。结果按以下指标名报告。

| 子检查（指标） | PASS | WARN | FAIL | SKIP | ERROR |
| --- | --- | --- | --- | --- | --- |
| `os_kernel` | `/etc/os-release` 可读、匹配 `supportedOs`（或列表为空），且内核 `>= minKernelVersion`（或未设下限）。 | `/etc/os-release` 不可读；OS 不匹配 `supportedOs`；设置了 `minKernelVersion` 但 `uname -r` 失败/为空；或内核版本低于 `minKernelVersion`。 | — | — | — |
| `time_sync` | 检测到同步状态为已同步（synced）。 | 未同步（时间服务已启用但时钟未同步）；或未检测到/无法判定同步状态且 `requireTimeSync=true`（默认）。 | — | 未检测到/无法判定同步状态且 `requireTimeSync=false`。 | — |
| `hugepages` | `/proc/meminfo` 可读，且（`minHugePages=0` 或 `HugePages_Total >= minHugePages`）。 | `minHugePages > 0` 且 `HugePages_Total < minHugePages`。 | — | 无法读取 `/proc/meminfo`。 | — |
| `swap` | `expectedSwap=any`：`/proc/swaps` 可读时恒为 PASS（记录状态）。`expectedSwap=disabled` 且 swap 已禁用。`expectedSwap=enabled` 且 swap 已启用。 | `expectedSwap=disabled` 但 swap 已启用；或 `expectedSwap=enabled` 但 swap 已禁用。 | — | 无法读取 `/proc/swaps`。 | — |
| `sysctls` | `sysctls` 映射为空（单条 PASS，不做强制检查）；或所有配置的键均与期望值一致。 | 任一配置的键不可读或其值与期望值不同。每个不匹配项各产生一条 `sysctls` WARN。 | — | — | — |

检测逻辑细节：

- **`supportedOs` 匹配**：对 `/etc/os-release` 构造的候选值做大小写不敏感的子串匹配；候选值包括 `ID`、`NAME`、`ID VERSION_ID`、`ID=VERSION_ID`、`PRETTY_NAME` 以及 `ID_LIKE` 按空白拆分的每个词。`supportedOs` 为空列表时匹配任意 OS。
- **内核比较**：`uname -r` 与 `minKernelVersion` 按 `.`、`-`、`_`、`+` 拆分后按数字段比较（每段取前导数字，遇到第一个非数字开头的段即停止）；缺失段视为 `0`（例如 `6.8.0-45-generic` ≥ `6.8`）。
- **时间同步检测顺序**（工具缺失或失败时跳到下一步）：(1) `timedatectl show -p NTPSynchronized --value` → `yes`/`true` 为 synced；`no`/`false` 时再查 `timedatectl show -p NTP --value`：`yes`/`true`/`active`/`enabled` 为 unsynced，否则为 missing（若第二条命令失败，则为 unsynced，服务状态未知）；(2) `timedatectl status` → `System clock synchronized: yes` 为 synced；`no` 且 `NTP service: active|enabled` 为 unsynced；`no` 且服务为其他状态为 missing；(3) `chronyc tracking` → 同时包含 `leap status` 与 `normal` 为 synced；包含 `not synchronised`/`not synchronized` 为 unsynced；否则为 missing；(4) 若 `chronyd`、`chrony`、`systemd-timesyncd`、`ntpd`、`ntp` 中任一服务经 `systemctl is-active` 返回 `active` → missing（服务运行但无法判定同步状态）；(5) 否则 missing（未检测到时间同步工具或服务）。
- **Swap 检测**：解析 `/proc/swaps` 的非空行；以 `filename` 开头的表头行被忽略；某行有至少 4 个空白分隔字段即表示 swap 已启用。
- **Sysctl 键路径**：以 `/` 开头的键直接作为绝对路径读取；否则把键中的 `.` 替换为 `/` 并加上 `/proc/sys/` 前缀（如 `vm.swappiness` → `/proc/sys/vm/swappiness`）。期望值会去除首尾空白；`cat` 输出去除首尾空白后按字符串精确比较。不可读的键计为不匹配。
- 输出的指标：`time_sync`（`1` 已同步，否则 `0`）、`os_supported`（`1`/`0`）、`hugepages_total`、`hugepage_size_kb`、`swap_enabled`（`1`/`0`）、`sysctl_mismatches`。标签：`os`、`kernel`、`arch`、`hostname`。

## 依赖

**无外部工具依赖。** `catalog.yaml` 中 `host-baseline` 条目未声明任何 requirements，`manifest.json` 也没有它的工具条目。不需要 apt/dnf 软件包，`--install-deps` / `snc deps install` 对此插件不会安装任何依赖。

- 始终以只读、无 sudo 方式使用：`cat`（读取 `/etc/os-release`、`/proc/meminfo`、`/proc/swaps`、sysctl 路径）、`uname -r`、`uname -m`、`hostname`。
- 可选的时间同步检测命令，同样不使用 sudo，缺失或失败时自动跳过：`timedatectl`（systemd）、`chronyc`（chrony）、`systemctl is-active`（systemd）。它们属于基础系统工具，未声明为插件依赖。
- 除刷新插件二进制（`snc plugins update --yes`）外无需下载。若场景只包含 host-baseline，`snc deps check` 没有需要安装的依赖；`--install-deps --yes` 无害但非必需。
- 所有检查都在节点本地执行且不写入任何内容；本插件不需要 root/sudo。

## 参数

| 参数 | 类型 | 默认值 | 允许值 / 范围 | 说明 |
| --- | --- | --- | --- | --- |
| `supportedOs` | 字符串列表 | `[]`（空 → 任意 OS） | YAML 列表，或 `--check-param` 逗号分隔字符串。值以大小写不敏感子串方式匹配 `ID`、`NAME`、`ID VERSION_ID`、`ID=VERSION_ID`、`PRETTY_NAME` 及 `ID_LIKE` 词元。 | 支持的操作系统名称/ID 白名单。`/etc/os-release` 不可读或无任何匹配 → `os_kernel` WARN。 |
| `minKernelVersion` | string | `""`（无下限） | 内核版本字符串，如 `6.8`、`5.15.0`。 | 内核最低版本，与 `uname -r` 按数字段比较。低于下限或无法读取内核 → `os_kernel` WARN。 |
| `minHugePages` | int | `0` | `>= 0` | `/proc/meminfo` 中 `HugePages_Total` 的下限。`0` 表示仅记录。低于该值 → `hugepages` WARN。 |
| `expectedSwap` | string | `any` | `any`、`disabled`、`enabled`（大小写不敏感，内部转小写）。 | 期望的 swap 状态。`any` 仅记录状态（`swap` 恒为 PASS）；`disabled`/`enabled` 在与实际状态相反时报 WARN。非法值属于参数错误。 |
| `requireTimeSync` | bool | `true` | `true` 或 `false` | 为 `true` 时，未检测到/无法判定时间同步 → `time_sync` WARN；为 `false` 时 → `time_sync` SKIP。已检测到未同步（unsynced）始终为 WARN。 |
| `sysctls` | 字符串→字符串映射 | `{}`（空） | **仅**支持 YAML 映射；不能通过 `--check-param` 设置。 | 期望的 sysctl 值，如 `vm.swappiness: "10"`。键从 `/proc/sys/<键中的 . 替换为 />` 读取（若键以 `/` 开头则直接使用），与去除首尾空白的 `cat` 输出比较。不匹配或不可读 → `sysctls` WARN，并计入 `sysctl_mismatches`。 |

- 标量参数可在场景 YAML 的 `spec.checks[].options:` 中设置，并可用 `--check-param <check>.<key>=<value>` 覆盖；`<check>` 是场景中该检查条目的 `name`（若写成 `name: host-baseline`，则用 `host-baseline`）。`supportedOs` 在 CLI 上同样接受逗号分隔字符串（如 `--check-param host-baseline.supportedOs=ubuntu,debian`）。`sysctls` 是映射参数，只能从场景 YAML 读取。
- `--check-param` 的值依次按 int、float、bool 解析，否则按 string 处理。`--check-param <check>.enabled=true|false` 在本轮运行中启用/禁用该场景检查（由 `snc` 处理，不是插件参数）。
- 校验：`minHugePages < 0`、`expectedSwap` 不在 `any`/`disabled`/`enabled` 中、数值/布尔无法解析 → 插件返回参数错误。

## 使用示例

该插件是独立插件，不属于任何内置场景，需要在自定义场景目录的 `<dir>/<scenario>/scenario.yaml` 中加入 `host-baseline` 条目。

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
    - name: host-baseline
      plugin: host-baseline
      enabled: true
      options:
        supportedOs: [ubuntu, debian, rocky, "red hat"]
        minKernelVersion: "5.15"
        minHugePages: 1024
        expectedSwap: disabled
        requireTimeSync: true
        sysctls:
          vm.swappiness: "10"
          net.core.somaxconn: "4096"
```

```bash
# 1. 在自定义场景目录下本地运行基线检查
snc plugins update --yes
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --yes --only-check host-baseline

# 2. 在命令行覆盖标量参数（sysctls 保留在 YAML 中）
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --config nodes.yaml --yes \
  --only-check host-baseline \
  --check-param host-baseline.supportedOs=ubuntu,debian \
  --check-param host-baseline.minKernelVersion=6.8 \
  --check-param host-baseline.minHugePages=2048 \
  --check-param host-baseline.expectedSwap=enabled \
  --check-param host-baseline.requireTimeSync=false
```

## 注意事项

- 完全只读：读取 `/etc/os-release`、`/proc/meminfo`、`/proc/swaps`、`/proc/sys/**`，并查询 `uname`、`hostname`、`timedatectl`、`chronyc`、`systemctl is-active`。不修改 sysctl、swap、大页或时间服务，不使用 sudo。
- `supportedOs` 采用宽松的大小写不敏感子串匹配（例如 `ubuntu` 可匹配 `Ubuntu 24.04.1 LTS`，`debian` 可匹配 `ID=debian`）；空列表匹配任意 OS。
- 内核版本只比较数字前缀段，`-generic` 等发行版后缀会被忽略。
- 在容器、精简镜像或缺少 `timedatectl`/`chronyc`/`systemctl` 的系统中，检测可能落到 missing：`requireTimeSync=true`（默认）时为 WARN，`requireTimeSync=false` 时为 SKIP。
- Swap 只检查是否启用，不做容量或使用率分析。
- `sysctls` 在去除空白后按字符串精确比较（不做数值等价处理）；键不可读判 WARN 而不是 SKIP。`sysctls` 不能用 `--check-param` 设置。
- `host-baseline` 是一次性快照；描述符声明默认时长 `fast=1m` / `durable=5m`，但检查不按时长采样。
