---
name: datadisk
description: "Read-only data disk inspection: discovery/count, capacity, mount usage and SMART health · 数据盘只读检查：发现/数量、容量、挂载使用率与 SMART 健康"
---

# datadisk

## English

### When to use

Use this skill when a node's **data disks** need inspection: verifying that expected data disks/mount points exist, minimum disk count or capacity, data filesystem usage or read-only mounts, SMART health of data disks, or diagnosing why a data disk is (not) discovered. The plugin is standalone (not part of any bundled scenario) and never runs write or performance tests.

### Prerequisites and dependencies

- `smartmontools >= 7.0` (`smartctl`, apt/dnf `smartmontools`; `linux/amd64`, `linux/arm64`) — declared in `catalog.yaml` / `manifest.json`; `data_smart` runs `sudo smartctl -H <disk>`.
- Standard node utilities `lsblk`, `df`, `findmnt` (not declared, no sudo).
- Sudo/root access on the node for `smartctl` (passwordless sudo/NOPASSWD for non-interactive runs). Fetch plugin binaries with `snc plugins update --yes`.
- Install missing dependencies with `snc check ... --install-deps --yes` or `snc deps install --scenario <scenario> --scenario-dir <dir> --yes`.

### Options

| Option | Type | Default | Range / allowed values |
| --- | --- | --- | --- |
| `devices` | list of strings | `[]` (auto-discover) | Literal names or anchored regex/glob patterns (e.g. `/dev/sd[a-z]`, `/dev/nvme[0-23]n1`, `/dev/nvme*n1`); YAML list or comma-separated string via `--check-param` |
| `mountPoints` | list of strings | `[]` (auto-discover) | Mount points (e.g. `/data`); YAML list or comma-separated string via `--check-param` |
| `minCount` | int | `0` | `>= 0`; fewer discovered disks → `data_discovery` FAIL |
| `minSizeGiB` | number | `0` | `>= 0`; per-disk capacity floor (`0` = record only) |
| `warnUsagePercent` | number | `90` | `> 0`, `<= failUsagePercent` |
| `failUsagePercent` | number | `95` | `> 0`, `<= 100`, `>= warnUsagePercent` |

Set options under `spec.checks[].options:` in scenario YAML or override with `--check-param <check>.<key>=<value>`, where `<check>` is the check entry's `name`. Lists accept comma-separated strings (`datadisk.devices=/dev/sdb,/dev/sdc`); `--check-param <check>.enabled=true|false` toggles the check for the run.

### Usage

```yaml
# ~/snc-scenarios/storage-baseline/scenario.yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: storage-baseline
  version: 1.0.0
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
        devices: ["/dev/sd[a-z]", "/dev/nvme*n1"]
        minCount: 2
        minSizeGiB: 500
```

```bash
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --yes --only-check datadisk \
  --install-deps --check-param datadisk.mountPoints=/data,/var/lib/data \
  --check-param datadisk.warnUsagePercent=80 --check-param datadisk.failUsagePercent=90
```

### Reading verdicts

- `data_discovery`: PASS when targets resolved and count `>= minCount`; FAIL when any explicit `devices` entry matches nothing or count `< minCount`; ERROR when `lsblk` fails (other data checks then SKIP) or a `devices` regex is invalid; SKIP when auto-discovery finds no non-system disk.
- `devices`: exact literal matches keep prior semantics; otherwise entries are anchored regex **and** shell glob matched against full/kernel/bare aliases of non-root swap-only/virtual-filtered physical data-disk candidates (`/dev/nvme*n1` works as a glob).
- Cross-node consistency (snc v0.6.2): declares `data_disks`; `data_disks_consistency` PASS when equal, majority mismatch adds WARN findings/verdict only to outlier node(s), tie => all reporting nodes WARN, fewer than two reporting nodes => SKIP.
- `data_size`: per-disk FAIL when capacity `< minSizeGiB` (with `minSizeGiB > 0`); otherwise PASS.
- `data_usage`: FAIL on read-only mount (`ro` from `findmnt`) or usage `>= failUsagePercent`, or when explicit `mountPoints` are missing; WARN on usage `>= warnUsagePercent`; SKIP for raw disks with no mounted filesystem; ERROR if `df` fails.
- `data_smart`: PASS / FAIL / SKIP only; unsupported or unreadable SMART results are SKIP (never ERROR). `data_smart_failed` counts FAILs.
- Auto-discovery checks only top-level `lsblk` `disk` entries, excluding root/swap-only disks and `loop`/`ram`/`zram`/`nbd`/`sr`/`fd`/`md` names.

Detailed docs: [README.md](../../docs/datadisk/README.md) · [README.zh-CN.md](../../docs/datadisk/README.zh-CN.md)

## 中文

### 何时使用

需要检查节点的**数据盘**时使用：确认预期的数据盘/挂载点是否存在、数据盘数量或容量下限、数据文件系统使用率或只读挂载、数据盘 SMART 健康，或排查某块数据盘为何未被发现。该插件是独立插件（不属于任何内置场景），从不执行写入或性能测试。

### 前置条件与依赖

- `smartmontools >= 7.0`（`smartctl`，apt/dnf 包名 `smartmontools`；`linux/amd64`、`linux/arm64`）——声明于 `catalog.yaml` / `manifest.json`；`data_smart` 通过 `sudo smartctl -H <disk>` 执行。
- 节点标准工具 `lsblk`、`df`、`findmnt`（未声明为依赖，不需要 sudo）。
- 节点需为 `smartctl` 提供 sudo/root 权限（非交互运行需免密 sudo/NOPASSWD）。先用 `snc plugins update --yes` 拉取插件二进制。
- 安装缺失依赖：`snc check ... --install-deps --yes`，或 `snc deps install --scenario <scenario> --scenario-dir <dir> --yes`。

### 参数

| 参数 | 类型 | 默认值 | 范围 / 允许值 |
| --- | --- | --- | --- |
| `devices` | 字符串列表 | `[]`（自动发现） | 字面设备名或锚定正则/通配符模式（如 `/dev/sd[a-z]`、`/dev/nvme[0-23]n1`、`/dev/nvme*n1`）；YAML 列表或 `--check-param` 逗号分隔字符串 |
| `mountPoints` | 字符串列表 | `[]`（自动发现） | 挂载点（如 `/data`）；YAML 列表或 `--check-param` 逗号分隔字符串 |
| `minCount` | int | `0` | `>= 0`；发现数量少于该值 → `data_discovery` FAIL |
| `minSizeGiB` | number | `0` | `>= 0`；每盘容量下限（`0` = 仅记录） |
| `warnUsagePercent` | number | `90` | `> 0`，`<= failUsagePercent` |
| `failUsagePercent` | number | `95` | `> 0`，`<= 100`，`>= warnUsagePercent` |

可在场景 YAML 的 `spec.checks[].options:` 中设置，或用 `--check-param <check>.<key>=<value>` 覆盖，`<check>` 为检查条目的 `name`。列表参数接受逗号分隔字符串（`datadisk.devices=/dev/sdb,/dev/sdc`）；`--check-param <check>.enabled=true|false` 可在本轮运行中启用/禁用该检查。

### 使用示例

```yaml
# ~/snc-scenarios/storage-baseline/scenario.yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: storage-baseline
  version: 1.0.0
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
        devices: ["/dev/sd[a-z]", "/dev/nvme*n1"]
        minCount: 2
        minSizeGiB: 500
```

```bash
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --yes --only-check datadisk \
  --install-deps --check-param datadisk.mountPoints=/data,/var/lib/data \
  --check-param datadisk.warnUsagePercent=80 --check-param datadisk.failUsagePercent=90
```

### 如何解读判定

- `data_discovery`：目标解析成功且数量 `>= minCount` 为 PASS；显式 `devices` 匹配不到任何设备、或数量不足为 FAIL；`devices` 正则非法或 `lsblk` 失败为 ERROR（`lsblk` 失败时其余数据检查随之 SKIP）；自动发现不到非系统盘为 SKIP。
- `devices`：字面精确匹配（全路径/内核路径/裸名）沿用旧语义；未精确命中的条目按锚定正则与 shell 通配符匹配非根、非纯 swap、非虚拟的顶层物理数据盘候选的所有别名（`/dev/nvme*n1` 中 `*` 按通配符生效）。模式匹配为空 → `data_discovery` FAIL；正则非法 → ERROR。
- 跨节点一致性（snc v0.6.2）：声明 `data_disks`；`data_disks_consistency` 在所有节点相同时为 PASS；存在多数值时仅偏离多数的节点收到带 `[节点]` 前缀的 WARN finding 且该节点判定变为 WARN；平票或全不同时所有上报节点 WARN；上报节点少于两个为 SKIP。
- `data_size`：每盘容量 `< minSizeGiB`（且 `minSizeGiB > 0`）为 FAIL；否则 PASS。
- `data_usage`：只读挂载（`findmnt` 含 `ro`）、使用率 `>= failUsagePercent`，或显式 `mountPoints` 缺失为 FAIL；使用率 `>= warnUsagePercent` 为 WARN；裸盘无挂载文件系统为 SKIP；`df` 失败为 ERROR。
- `data_smart`：只会产生 PASS / FAIL / SKIP；不支持或不可读的 SMART 结果一律 SKIP（从不是 ERROR）。指标 `data_smart_failed` 统计 FAIL 次数。
- 自动发现只检查 `lsblk` 顶层 `disk` 条目，排除根盘、仅 swap 盘以及 `loop`/`ram`/`zram`/`nbd`/`sr`/`fd`/`md` 名称开头的设备。

详细文档：[README.md](../../docs/datadisk/README.md) · [README.zh-CN.md](../../docs/datadisk/README.zh-CN.md)
