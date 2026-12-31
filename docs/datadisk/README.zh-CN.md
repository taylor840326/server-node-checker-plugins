[English](README.md) | 简体中文

# datadisk

`datadisk` 插件（类别 `storage`，版本 `1.1.0`）用于发现数据盘（可通过 `lsblk -J` 自动发现，也可显式指定 `devices` / `mountPoints`；`devices` 条目可为字面设备名、锚定正则或 shell 风格通配符模式），检查磁盘数量与每块盘的容量，使用 `df -P -B1` 和 `findmnt` 检查每个已挂载数据文件系统的读写状态与使用率，并通过 `sudo smartctl -H` 查询 SMART 总体健康状态。代码包不执行任何性能测试或写入测试。多节点运行时它声明 `data_disks` 跨节点一致性规则（需要 snc `v0.6.2`）：若节点间数据盘数量不一致，只有数量偏离多数的节点会收到 WARN finding 且其节点判定变为 WARN。它是独立插件，不包含在任何内置场景中，也未在任何内置场景中启用。

## 检查项与判定

检查名为 `datadisk`（插件 `datadisk`）。结果按以下指标名报告；部分指标可能产生多条结果（每块盘或每个已挂载文件系统一条）。

| 子检查（指标） | PASS | WARN | FAIL | SKIP | ERROR |
| --- | --- | --- | --- | --- | --- |
| `data_discovery` | 目标解析成功且数量 `>= minCount` 时的默认判定（期望文本显示 `>= <minCount> data disks`）。 | — | 任一显式 `devices` 字面名或模式匹配不到任何设备（字面名消息 `explicit devices not found`，模式消息 `explicit device patterns matched nothing`）；`devices` 正则非法则检查为 ERROR；或 `minCount > 0` 且发现的数据盘数量 `< minCount`。 | 自动模式且未发现任何非系统物理数据盘。 | `lsblk` 失败；此时 `data_size`、`data_usage`、`data_smart` 均为 SKIP，指标清零。 |
| `data_size` | 每块盘：容量 `>= minSizeGiB`，或 `minSizeGiB=0`（仅记录）。实际值为 GiB 容量，保留 2 位小数。 | — | 每块盘：`minSizeGiB > 0` 且容量 `< minSizeGiB`。 | 未发现任何数据盘。 | — |
| `data_usage` | 每个已挂载文件系统：读写挂载且使用率 `< warnUsagePercent`。 | 每个已挂载文件系统：使用率 `>= warnUsagePercent` 且 `< failUsagePercent`。 | 任一显式 `mountPoints` 条目在 `lsblk` 中未找到；或数据文件系统只读挂载（`findmnt` 选项含 `ro`）；或使用率 `>= failUsagePercent`。 | 未发现任何数据盘；或没有任何已挂载数据文件系统被检查（裸盘——容量与 SMART 仍会检查）；或某块盘没有挂载点。 | `df -P -B1 <mountPoint>` 失败或输出无法解析。 |
| `data_smart` | 每块盘：`smartctl -H` 报告健康自评估 `PASSED`。 | — | 每块盘：输出报告健康 `FAILED`、`disk is failing`，或包含 `failed!`。每次 FAIL 使指标 `data_smart_failed` 加 1。 | 每块盘：不支持/虚拟/RAID/待机/权限等模式（模式列表与 `sysdisk` 相同）、退出码 0 但输出无法识别，**或任何其他不可读/不可解析的 `smartctl` 结果**（消息为 `unreadable`）。 | 不会——该插件把不可读的 SMART 结果记为 SKIP。未发现数据盘时同样 SKIP。 |

影响判定的细节：

- **自动发现（`devices` 与 `mountPoints` 都为空）**：只把 `lsblk` 顶层条目中类型为 `disk`、且名称不以 `loop`、`ram`、`zram`、`nbd`、`sr`、`fd`、`md` 开头的设备作为候选；仅用于 swap 的盘（盘或其子设备 fstype 为 `swap`，且没有非根数据挂载点）和 `/` 的父磁盘会被排除。其余候选均计为数据盘。
- **显式模式（`devices` 和/或 `mountPoints` 非空）**：不再依赖自动发现。`devices` 条目若能按全路径、内核路径或裸名称精确匹配到现有设备，则按字面设备生效并归并到其父磁盘；否则该条目同时按锚定 Go 正则和 shell 通配符（`path.Match`）匹配**数据盘候选**的全部别名（全路径、内核路径、裸名称）。数据盘候选为：顶层 `lsblk` `disk` 条目中，非根盘、非纯 swap 且名称不以 `loop`/`ram`/`zram`/`nbd`/`sr`/`fd`/`md` 开头的设备。因此模式不会选中系统根盘、分区、虚拟设备或纯 swap 盘；若确实要检查这些设备，请使用字面设备名显式指定。示例：`/dev/sd[a-z]`、`/dev/nvme[0-23]n1`、`/dev/nvme*n1`（`*` 同时按 shell 通配符生效，而不仅是正则量词）。字面名或模式匹配不到任何设备时 `data_discovery` FAIL；正则非法时插件返回参数错误（检查 ERROR）。`mountPoints` 按挂载点匹配对应设备，挂载点缺失使 `data_usage` FAIL。若最终未解析出任何磁盘，`data_size`、`data_usage`、`data_smart` 也会 SKIP。
- **数据挂载点**：挂载点 `/`、`[SWAP]`、`swap` 会被忽略。对显式 `devices`，优先使用设备自身的挂载点；整块盘没有自身挂载点时，使用其子设备上的所有挂载点。
- **只读判定**：`data_usage` 不参考 `lsblk` 的 `ro` 标志，只使用 `findmnt -n -o OPTIONS --target <mountPoint>`；若 `findmnt` 失败，则按读写处理。
- 没有挂载文件系统的裸盘：除每盘检查外，`data_usage` 会给出 SKIP 消息（`no mounted data filesystem (raw disk only; capacity and SMART checked)`）。
- 输出的指标：`data_disks`、`data_smart_failed`、`data_usage_max_percent`（`df` 成功读取到的最高使用率，没有则为 `0`）。
- **跨节点一致性**：插件上报 `Data.Consistency = [{metric: data_disks, label: "data disk count"}]`。runner 追加 `data_disks_consistency` finding：所有节点数量相同为 PASS；存在唯一多数值时，仅数量不同的节点额外收到 WARN finding（`[<节点>] data disk count mismatch: this node reports <n>, majority reports <m> (<汇总>)`），其节点判定变为 WARN（已有 FAIL/ERROR 不降级）；平票或全不相同时所有上报节点 WARN；单节点运行或上报节点不足两个时一致性 finding 为 SKIP。

## 依赖

| 工具 | 最低版本 | apt 包名 | dnf 包名 | 平台 | 用途 |
| --- | --- | --- | --- | --- | --- |
| `smartctl`（smartmontools） | `7.0` | `smartmontools` | `smartmontools` | `linux/amd64`、`linux/arm64` | `data_smart`（`smartctl -H <disk>`，通过 `sudo` 执行） |

- `catalog.yaml` 与 `manifest.json` 只声明了 `smartmontools >= 7.0`（使用 `--version` 探测版本）。
- 插件还使用标准系统工具 `lsblk`、`df`、`findmnt`，它们未声明为依赖，且不使用 sudo。`smartctl` 是唯一以 sudo 执行的命令，因此目标节点需要可用的 sudo/root 权限（非交互运行需免密 sudo/NOPASSWD 或 root）。
- 拉取/更新插件二进制：`snc plugins update --yes`。
- 检查依赖：`snc deps check --scenario <scenario> --scenario-dir <dir> [--config nodes.yaml]`。
- 自动安装：`snc deps install --scenario <scenario> --scenario-dir <dir> --yes`，或在 `snc check` 中加 `--install-deps --yes`（必须与 `--yes` 同时给出）。
- 手动安装：`sudo apt-get install -y smartmontools`（Debian/Ubuntu）或 `sudo dnf install -y smartmontools`（RHEL/Fedora/Rocky 系；按 manifest 不需要 EPEL）。

## 参数

| 参数 | 类型 | 默认值 | 允许值 / 范围 | 说明 |
| --- | --- | --- | --- | --- |
| `devices` | 字符串列表 | `[]`（空 → 自动发现） | YAML 列表，或通过 `--check-param` 传逗号分隔字符串（如 `/dev/sdb,/dev/sdc`）。每项先按全路径、内核路径或裸名称精确匹配；无字面匹配时按锚定 Go 正则以 shell 通配符匹配非根、非 swap、非虚拟的数据盘候选（如 `/dev/sd[a-z]`、`/dev/nvme[0-23]n1`、`/dev/nvme*n1`）。 | 显式指定数据盘设备/模式。任一条目匹配不到任何设备 → `data_discovery` FAIL；正则非法 → 检查 ERROR。非空列表关闭自动发现。 |
| `mountPoints` | 字符串列表 | `[]`（空 → 自动发现） | YAML 列表，或 `--check-param` 逗号分隔字符串。 | 显式指定数据文件系统挂载点（如 `/data`）。任一条目在 `lsblk` 中找不到 → `data_usage` FAIL。非空列表会关闭自动发现过滤。 |
| `minCount` | int | `0` | `>= 0` | 数据盘数量下限；少于该值 → `data_discovery` FAIL。`0` 表示不要求数量。 |
| `minSizeGiB` | number | `0` | `>= 0` | 每块数据盘的容量下限（GiB）。`0` 表示不做失败判定，仅记录容量。 |
| `warnUsagePercent` | number | `90` | `> 0`；必须满足 `warnUsagePercent <= failUsagePercent <= 100` | 数据文件系统使用率达到或超过 → `data_usage` WARN（未触发 FAIL 时）。 |
| `failUsagePercent` | number | `95` | `> 0` 且 `<= 100`；必须满足 `>= warnUsagePercent` | 数据文件系统使用率达到或超过 → `data_usage` FAIL。 |

- 所有参数都可在场景 YAML 的 `spec.checks[].options:` 中设置，并可用 `--check-param <check>.<key>=<value>` 覆盖；`<check>` 是场景中该检查条目的 `name`（若写成 `name: datadisk`，则用 `datadisk`）。列表参数（`devices`、`mountPoints`）在 CLI 上接受逗号分隔字符串。
- `--check-param` 的值依次按 int、float、bool 解析，否则按 string 处理。`--check-param <check>.enabled=true|false` 在本轮运行中启用/禁用该场景检查（由 `snc` 处理，不是插件参数）。
- 校验：`minCount < 0`、`minSizeGiB < 0`、数值无法解析、`devices` 中存在非法正则，或阈值不满足 `0 < warnUsagePercent <= failUsagePercent <= 100` 时，插件返回参数错误。

## 使用示例

该插件是独立插件，不属于任何内置场景，需要在自定义场景目录的 `<dir>/<scenario>/scenario.yaml` 中加入 `datadisk` 条目。

```yaml
# ~/snc-scenarios/storage-baseline/scenario.yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: storage-baseline
  version: 1.0.0
  description: Custom storage node inspection
  minSncVersion: v0.6.2
spec:
  defaultProfile: fast
  profiles:
    fast:    { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: datadisk
      plugin: datadisk
      enabled: true
      options:
        devices:
          - /dev/sdb
          - /dev/sdc
        minCount: 2
        minSizeGiB: 500
        warnUsagePercent: 85
        failUsagePercent: 92
    - name: datadisk-nvme
      plugin: datadisk
      enabled: false
      options:
        devices:
          - "/dev/nvme[0-23]n1"
          - "/dev/nvme*n1"
        minCount: 2
```

```bash
# 1. 本地自动发现数据盘，先检查依赖
snc plugins update --yes
snc deps check --scenario storage-baseline --scenario-dir ~/snc-scenarios
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --yes --only-check datadisk

# 2. 通过 CLI 覆盖阈值；列表参数接受逗号分隔值
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --config nodes.yaml --yes \
  --only-check datadisk --install-deps \
  --check-param datadisk.devices=/dev/sdb,/dev/sdc \
  --check-param datadisk.mountPoints=/data,/var/lib/data \
  --check-param datadisk.minCount=2 \
  --check-param datadisk.minSizeGiB=1000 \
  --check-param datadisk.warnUsagePercent=80 \
  --check-param datadisk.failUsagePercent=90
```

## 注意事项

- 只读：仅执行 `lsblk`、`df`、`findmnt` 与 `sudo smartctl -H`；不分区、不格式化、不挂载、不写入，也不执行性能/fio 类测试。
- 自动发现刻意保守：只考虑 `lsblk` 顶层、类型为 `disk` 且名称不以 `loop`/`ram`/`zram`/`nbd`/`sr`/`fd`/`md` 开头的条目。若没有匹配（例如单盘节点），`data_discovery` 为 SKIP，其余数据检查也为 SKIP——可改用显式 `devices`/`mountPoints` 检查其他块设备。
- 自动模式下，根盘由 `lsblk` 中挂载 `/` 的设备识别；仅用于 swap 的盘会被排除。
- 未挂载的裸数据盘会给出 `data_size`、`data_smart` 结果，但 `data_usage` 为 SKIP（不是 FAIL）。显式 `mountPoints` 缺失才是 `data_usage` FAIL。
- 在本插件中，SMART 不可读结果（权限、不支持、虚拟/RAID、意外命令失败）一律 SKIP 而非 ERROR；`data_smart` 只会产生 PASS/FAIL/SKIP。
- `data_usage` 的只读检测依赖 `findmnt`；若 `findmnt` 失败，只读文件系统不会被该插件标记为只读。
- `datadisk` 是一次性快照；目录/描述符声明的默认时长为 `fast=1m` / `durable=5m`，但不做按时长采样。
- 节点需提供 `lsblk`、`df`、`findmnt`；缺少 `lsblk` 会表现为 `data_discovery` ERROR，其余检查 SKIP。
- 跨节点数量一致性需要 snc `v0.6.2` 及以上；旧宿主仍会执行数据检查，但会忽略一致性规则。
- 正则/通配符模式按完整设备别名锚定，且只匹配非根物理数据盘候选；匹配过程确定，不引入额外工具或权限。
