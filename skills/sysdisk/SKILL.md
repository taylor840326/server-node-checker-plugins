---
name: sysdisk
description: "Read-only system disk inspection: identity, capacity, root filesystem usage/mount state and SMART health · 系统盘只读检查：识别、容量、根分区使用率/挂载状态与 SMART 健康"
---

# sysdisk

## English

### When to use

Use this skill when a node's **system/root disk** health or sizing is in question: root filesystem usage or read-only remounts, system disk capacity, SMART health of the disk backing `/`, or the mapping from a mount point to its physical disk. The plugin is standalone (not part of any bundled scenario), so it must be added to a custom scenario entry.

### Prerequisites and dependencies

- `smartmontools >= 7.0` (`smartctl`, apt/dnf package `smartmontools`; `linux/amd64`, `linux/arm64`) — declared in `catalog.yaml` / `manifest.json`; used for `disk_smart` via `sudo smartctl -H <device>`.
- Standard node utilities `lsblk`, `df`, `findmnt` (not declared, run without sudo).
- Sudo/root access on the node (non-interactive runs need passwordless sudo). Fetch plugin binaries with `snc plugins update --yes`.
- Install missing dependencies with `snc check ... --install-deps --yes` or `snc deps install --scenario <scenario> --scenario-dir <dir> --yes`.

### Options

| Option | Type | Default | Range / allowed values |
| --- | --- | --- | --- |
| `device` | string | `""` (auto) | Block device path/kernel path/bare name; if set without explicit `mountPoint`, its own `lsblk` mount point is used |
| `mountPoint` | string | `"/"` | Mount point used to locate the system disk and to check usage/RO state |
| `minSizeGiB` | number | `100` | `>= 0` (`0` = record only) |
| `warnUsagePercent` | number | `90` | `> 0`, `<= failUsagePercent` |
| `failUsagePercent` | number | `95` | `> 0`, `<= 100`, `>= warnUsagePercent` |

All options are CLI-friendly scalars: set them under `spec.checks[].options:` in scenario YAML or override with `--check-param <check>.<key>=<value>`, where `<check>` is the check entry's `name`. `--check-param <check>.enabled=true|false` toggles the check for the run.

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
    - name: sysdisk
      plugin: sysdisk
      enabled: true
      options:
        minSizeGiB: 200
```

```bash
snc deps check --scenario storage-baseline --scenario-dir ~/snc-scenarios
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --yes --only-check sysdisk \
  --install-deps --check-param sysdisk.minSizeGiB=500 --check-param sysdisk.warnUsagePercent=85
```

### Reading verdicts

- `disk_identify` PASS means the mount point/device mapped to a block device; ERROR means `lsblk` failed, the explicit device was not found, or no block device maps to `mountPoint` (the other four sub-checks are then SKIP).
- `disk_size` FAIL = capacity below `minSizeGiB`; PASS with `minSizeGiB=0` is record-only.
- `root_usage` FAIL = mounted read-only (`ro`) or usage `>= failUsagePercent`; WARN = usage `>= warnUsagePercent`; SKIP = explicit device has no mount point; ERROR = `df` failed.
- `disk_smart` FAIL = SMART reports failing health; SKIP = unsupported/virtual/RAID/standby/permission patterns (not a disk failure); ERROR = `smartctl` missing/failed without a recognized pattern.
- `disk_info` is always PASS (record only) once the disk is identified.

Detailed docs: [README.md](../../plugins/sysdisk/README.md) · [README.zh-CN.md](../../plugins/sysdisk/README.zh-CN.md)

## 中文

### 何时使用

当需要排查节点**系统盘/根盘**的健康或容量问题时使用：根分区使用率过高或只读挂载、系统盘容量不足、承载 `/` 的磁盘 SMART 健康状态，或需要把挂载点映射到物理磁盘。该插件是独立插件（不属于任何内置场景），需在自定义场景中添加检查条目。

### 前置条件与依赖

- `smartmontools >= 7.0`（`smartctl`，apt/dnf 包名 `smartmontools`；支持 `linux/amd64`、`linux/arm64`）——声明于 `catalog.yaml` / `manifest.json`，`disk_smart` 通过 `sudo smartctl -H <device>` 使用。
- 节点标准工具 `lsblk`、`df`、`findmnt`（未声明为依赖，不需要 sudo）。
- 节点需具备 sudo/root 权限（非交互运行需免密 sudo）。先用 `snc plugins update --yes` 拉取插件二进制。
- 安装缺失依赖：`snc check ... --install-deps --yes`，或 `snc deps install --scenario <scenario> --scenario-dir <dir> --yes`。

### 参数

| 参数 | 类型 | 默认值 | 范围 / 允许值 |
| --- | --- | --- | --- |
| `device` | string | `""`（自动） | 块设备路径/内核路径/裸名称；若设置且未显式指定 `mountPoint`，使用该设备在 `lsblk` 中的挂载点 |
| `mountPoint` | string | `"/"` | 用于定位系统盘以及检查使用率/只读状态的挂载点 |
| `minSizeGiB` | number | `100` | `>= 0`（`0` 表示仅记录） |
| `warnUsagePercent` | number | `90` | `> 0`，`<= failUsagePercent` |
| `failUsagePercent` | number | `95` | `> 0`，`<= 100`，`>= warnUsagePercent` |

所有参数都是适合 CLI 覆盖的标量：可在场景 YAML 的 `spec.checks[].options:` 中设置，或用 `--check-param <check>.<key>=<value>` 覆盖，`<check>` 为检查条目的 `name`。`--check-param <check>.enabled=true|false` 可在本轮运行中启用/禁用该检查。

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
    - name: sysdisk
      plugin: sysdisk
      enabled: true
      options:
        minSizeGiB: 200
```

```bash
snc deps check --scenario storage-baseline --scenario-dir ~/snc-scenarios
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --yes --only-check sysdisk \
  --install-deps --check-param sysdisk.minSizeGiB=500 --check-param sysdisk.warnUsagePercent=85
```

### 如何解读判定

- `disk_identify` 为 PASS 表示挂载点/设备成功映射到块设备；ERROR 表示 `lsblk` 失败、显式设备未找到，或没有块设备对应 `mountPoint`（其余四个子检查随即为 SKIP）。
- `disk_size` FAIL = 容量低于 `minSizeGiB`；`minSizeGiB=0` 时的 PASS 仅为记录容量。
- `root_usage` FAIL = 只读挂载（`ro`）或使用率 `>= failUsagePercent`；WARN = 使用率 `>= warnUsagePercent`；SKIP = 显式设备没有挂载点；ERROR = `df` 失败。
- `disk_smart` FAIL = SMART 报告健康异常；SKIP = 不支持/虚拟盘/RAID/待机/权限等模式（不是磁盘故障）；ERROR = `smartctl` 缺失或失败且未匹配已知模式。
- 识别到磁盘后 `disk_info` 恒为 PASS（仅记录）。

详细文档：[README.md](../../plugins/sysdisk/README.md) · [README.zh-CN.md](../../plugins/sysdisk/README.zh-CN.md)
