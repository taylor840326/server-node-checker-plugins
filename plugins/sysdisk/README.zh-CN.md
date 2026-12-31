[English](README.md) | 简体中文

# sysdisk

`sysdisk` 插件（类别 `storage`，版本 `1.0.0`）使用只读命令检查节点的系统盘：通过 `lsblk -J` 将根文件系统（或显式指定的设备）定位到其所属块设备，校验物理磁盘容量是否达到下限，使用 `df -P -B1` 和 `findmnt` 读取根分区的读写状态与使用率，通过 `sudo smartctl -H` 查询 SMART 总体健康状态，并记录磁盘身份元数据。插件不会写入磁盘、不会启动 SMART 自检，也不做任何性能测试。它是独立插件，不包含在任何内置场景中。

## 检查项与判定

检查名为 `sysdisk`（插件 `sysdisk`）。每项结果以下列指标名报告。

| 子检查（指标） | PASS | WARN | FAIL | SKIP | ERROR |
| --- | --- | --- | --- | --- | --- |
| `disk_identify` | 根文件系统或显式设备成功解析到块设备。 | — | — | — | `lsblk` 执行失败、显式 `device` 在 `lsblk` 中找不到，或没有任何块设备对应 `mountPoint`（即使再经 `findmnt -n -o SOURCE -T <mountPoint>` 查找）。出现 ERROR 时，`disk_size`、`root_usage`、`disk_smart`、`disk_info` 全部为 SKIP。 |
| `disk_size` | 容量 `>= minSizeGiB`，或 `minSizeGiB=0`（仅记录）。实际值为 GiB 容量，保留 2 位小数。 | — | `minSizeGiB > 0` 且容量 `< minSizeGiB`。 | — | — |
| `root_usage` | 文件系统以读写方式挂载，且使用率 `< warnUsagePercent`。 | 使用率 `>= warnUsagePercent` 且 `< failUsagePercent`。 | 文件系统以只读方式挂载（`lsblk` 的 `ro` 标志，或 `findmnt -n -o OPTIONS --target <mountPoint>` 中出现 `ro`），或使用率 `>= failUsagePercent`。 | 所选磁盘没有已知挂载点（指定了 `device` 但未显式提供 `mountPoint`，且该设备在 `lsblk` 中没有挂载点）。 | `df -P -B1 <mountPoint>` 执行失败或输出无法解析。 |
| `disk_smart` | `smartctl -H` 报告健康自评估 `PASSED`。 | — | 输出报告健康 `FAILED`、`disk is failing`，或包含 `failed!`。 | 输出匹配不支持/受限条件：`unable to detect device type`、`unknown usb bridge`、`smart support is: unavailable`、`does not support smart`、`not support smart`、`drive is in standby`、`standby`、`unsupported`、`raid`、`virtual`、`nvme unsupported`、`cannot read smart`、`no such device`、`device not found`、`could not`、`permission denied`、`operation not permitted`、`failed: command not supported`、`inquiry failed`；命令退出码为 0 但输出无法识别时也 SKIP。 | `smartctl` 无法执行、找不到命令（退出码 126/127），或非零退出且未匹配任何失败/跳过模式。 |
| `disk_info` | 识别到磁盘时恒为 PASS（`record only`）。在证据中记录型号、序列号、容量、类型、文件系统类型、是否机械盘、逻辑/物理扇区大小。 | — | — | 未识别到磁盘。 | — |

检查说明：

- 被检查的磁盘是根文件系统块设备所属的顶层物理磁盘（沿 `lsblk` 父链查找）；`smartctl -H <diskPath>` 针对该磁盘执行，容量也取自该磁盘（磁盘容量为 `0` 时回退使用根分区大小）。
- 指定 `device` 且选项中未显式出现 `mountPoint` 时，插件使用该设备在 `lsblk` 中的自身挂载点；若设备没有挂载点，则 `root_usage` 为 SKIP。若显式设置了 `mountPoint`，即使同时指定 `device`，也会检查该挂载点。
- 只读检测取 `lsblk` 的 `ro` 标志与 `findmnt` 挂载选项中的 `ro` 标记的逻辑或（若 `findmnt` 失败，则仅使用 `lsblk` 标志）。
- 容易忽略的 SKIP：显式设备没有挂载点会跳过 `root_usage`；虚拟盘/RAID/USB 桥接盘或缺少 SMART 权限时，`disk_smart` 通常为 SKIP 而非 FAIL。
- 输出的指标：`disk_size_gib`、`root_usage_percent`、`root_free_gib`（仅在 `df` 成功时输出）。

## 依赖

| 工具 | 最低版本 | apt 包名 | dnf 包名 | 平台 | 用途 |
| --- | --- | --- | --- | --- | --- |
| `smartctl`（smartmontools） | `7.0` | `smartmontools` | `smartmontools` | `linux/amd64`、`linux/arm64` | `disk_smart`（`smartctl -H <device>`，通过 `sudo` 执行） |

- `catalog.yaml` 与 `manifest.json` 只声明了 `smartmontools >= 7.0`（使用 `--version` 探测版本）。
- 插件还依赖标准系统工具 `lsblk`、`df`、`findmnt`（util-linux / coreutils）；它们未声明为插件依赖，且不使用 sudo。`smartctl` 是唯一以 sudo 执行的命令，因此被检查节点需要可用的 sudo/root 权限（非交互运行需免密 sudo/NOPASSWD 或 root）。
- 拉取/更新插件二进制：`snc plugins update --yes`（官方仓库已预注册，见仓库根 README）。
- 在目标节点检查依赖：`snc deps check --scenario <scenario> --scenario-dir <dir> [--config nodes.yaml]`。
- 自动安装（默认顺序：GitHub Release 静态资产 → apt → dnf）：`snc deps install --scenario <scenario> --scenario-dir <dir> --yes`，或在 `snc check` 中加 `--install-deps --yes`（必须与 `--yes` 同时给出）。
- 手动安装：`sudo apt-get install -y smartmontools`（Debian/Ubuntu）或 `sudo dnf install -y smartmontools`（RHEL/Fedora/Rocky 系；manifest 标注不需要 EPEL）。

## 参数

| 参数 | 类型 | 默认值 | 允许值 / 范围 | 说明 |
| --- | --- | --- | --- | --- |
| `device` | string | `""`（自动） | 块设备全路径、内核路径或裸名称（如 `/dev/sda`、`/dev/nvme0n1`、`sda`）。 | 显式指定系统盘。与 `lsblk` 条目的 `NAME`、`KNAME` 或 basename 匹配；找不到 → `disk_identify` ERROR。若未显式设置 `mountPoint`，则用该设备在 `lsblk` 中的挂载点做 `root_usage`。 |
| `mountPoint` | string | `"/"` | 任意挂载点路径（如 `/`、`/var`）。 | `device` 为空时用于定位系统盘的文件系统（先在 `lsblk` 查找，再用 `findmnt` 查源设备），也是用 `df` 评估使用率与只读状态的文件系统。空字符串回退为默认值 `/`。 |
| `minSizeGiB` | number | `100` | `>= 0` | 系统盘容量下限（GiB）。`0` 表示不做容量失败判定，仅记录容量。容量低于该值 → `disk_size` FAIL。 |
| `warnUsagePercent` | number | `90` | `> 0`；必须满足 `warnUsagePercent <= failUsagePercent <= 100` | 根文件系统使用率（`df` 给出的整数百分比）达到或超过该值 → `root_usage` WARN（未触发 FAIL 条件时）。 |
| `failUsagePercent` | number | `95` | `> 0` 且 `<= 100`；必须满足 `>= warnUsagePercent` | 根文件系统使用率达到或超过该值 → `root_usage` FAIL。 |

- 五个参数都是标量，可在场景 YAML 的 `spec.checks[].options:` 中设置，也可通过 `--check-param <check>.<key>=<value>` 在命令行覆盖；`<check>` 是场景中该检查条目的 `name`（若写成 `name: sysdisk`，则用 `sysdisk`）。
- `--check-param` 的值依次按 int、float、bool 解析，否则按 string 处理。`--check-param <check>.enabled=true|false` 在本轮运行中启用/禁用该场景检查（由 `snc` 在过滤检查前消费，不是插件参数）。
- 校验：`minSizeGiB < 0`、数值无法解析，或使用率阈值不满足 `0 < warnUsagePercent <= failUsagePercent <= 100` 时，插件返回参数错误（该检查报错）。

## 使用示例

这些独立插件不属于任何内置场景，因此需要在自定义场景目录的 `<dir>/<scenario>/scenario.yaml` 中加入 `sysdisk` 检查条目。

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
    - name: sysdisk
      plugin: sysdisk
      enabled: true
      options:
        minSizeGiB: 200
        warnUsagePercent: 85
        failUsagePercent: 95
```

```bash
# 1. 刷新插件二进制，检查依赖，然后在本地运行该检查
snc plugins update --yes
snc deps check --scenario storage-baseline --scenario-dir ~/snc-scenarios
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --yes --only-check sysdisk

# 2. 在命令行覆盖标量参数
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --yes --only-check sysdisk \
  --check-param sysdisk.minSizeGiB=500 \
  --check-param sysdisk.warnUsagePercent=80 \
  --check-param sysdisk.failUsagePercent=90

# 3. 远程节点清单：缺失时自动安装 smartmontools，并检查指定磁盘
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --config nodes.yaml --yes \
  --only-check sysdisk --install-deps \
  --check-param sysdisk.device=/dev/nvme0n1 --check-param sysdisk.mountPoint=/
```

## 注意事项

- 只读：唯一需要特权的命令是 `sudo smartctl -H <device>`，它只读取健康状态；不启动任何 SMART 测试，不修改磁盘数据。
- `smartctl -H` 的行为因设备和固件而异。虚拟磁盘、许多 RAID 控制器、USB 桥接设备以及部分 NVMe/厂商方案不暴露 SMART 健康状态，此时为 SKIP 而非 FAIL。
- `disk_smart` 的 ERROR 表示命令失败或不可用，且未匹配到任何已知的跳过/失败文本；它属于数据采集失败，与 `FAIL`（磁盘报告不健康）不同。
- `minSizeGiB=0` 会让 `disk_size` 变为仅记录的 PASS。只读的根文件系统无论使用率多少，`root_usage` 都判 FAIL。
- `sysdisk` 是一次性快照；描述符声明默认时长 `fast=1m` / `durable=5m`，但该检查不按持续时间采样，也不做压力测试。
- 节点需提供 `lsblk`、`df`、`findmnt`；缺少核心工具会表现为 `disk_identify` ERROR（`df` 缺失时表现为 `root_usage` ERROR）。
