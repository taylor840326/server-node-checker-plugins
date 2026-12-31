---
name: host-baseline
description: "Read-only host baseline checks: OS/kernel, time sync, hugepages, swap and optional sysctls · 主机基线只读检查：OS/内核、时间同步、大页、swap 与可选 sysctls"
---

# host-baseline

## English

### When to use

Use this skill for pre-deployment or routine baseline validation of a Linux storage node host: supported OS and minimum kernel, clock synchronization, hugepage allocation, swap expectation, and an optional explicit sysctl checklist. No external tools are required. The plugin is standalone and not part of any bundled scenario.

### Prerequisites and dependencies

- **No external tools** declared in `catalog.yaml` or `manifest.json`; no apt/dnf packages and no sudo.
- Uses standard system utilities: `cat`, `uname`, `hostname`, and optional `timedatectl`, `chronyc`, `systemctl` for time-sync detection (missing tools simply skip that detection step).
- Read-only on the node (`/etc/os-release`, `/proc/meminfo`, `/proc/swaps`, `/proc/sys/**`). Fetch plugins with `snc plugins update --yes`; `--install-deps` has nothing to install for this plugin.

### Options

| Option | Type | Default | Range / allowed values |
| --- | --- | --- | --- |
| `supportedOs` | list of strings | `[]` (any OS) | YAML list or CLI comma-separated; case-insensitive substring match |
| `minKernelVersion` | string | `""` (no minimum) | e.g. `6.8`, `5.15.0`; numeric components compared with `uname -r` |
| `minHugePages` | int | `0` | `>= 0` (`0` = record only) |
| `expectedSwap` | string | `any` | `any`, `disabled`, `enabled` |
| `requireTimeSync` | bool | `true` | `true` / `false` |
| `sysctls` | map string→string | `{}` | **YAML `options:` only** (cannot be set via `--check-param`), e.g. `vm.swappiness: "10"` |

Set scalar options in scenario YAML `spec.checks[].options:` or override with `--check-param <check>.<key>=<value>`, where `<check>` is the check entry's `name`. `--check-param <check>.enabled=true|false` toggles the check for the run.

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
    - name: host-baseline
      plugin: host-baseline
      enabled: true
      options:
        supportedOs: [ubuntu, debian]
        minKernelVersion: "5.15"
        minHugePages: 1024
        expectedSwap: disabled
        sysctls:
          vm.swappiness: "10"
```

```bash
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --yes --only-check host-baseline \
  --check-param host-baseline.supportedOs=ubuntu,debian \
  --check-param host-baseline.requireTimeSync=false \
  --check-param host-baseline.expectedSwap=enabled
```

### Reading verdicts

- `os_kernel` WARN = `/etc/os-release` unreadable, OS not matching `supportedOs`, or kernel missing/below `minKernelVersion`.
- `time_sync` PASS = synchronized; WARN = time service enabled but unsynced, or undetectable with `requireTimeSync=true`; SKIP = undetectable with `requireTimeSync=false`.
- `hugepages` WARN = `HugePages_Total < minHugePages`; SKIP = `/proc/meminfo` unreadable (no FAIL/ERROR).
- `swap` WARN = actual state differs from `expectedSwap` (`disabled`/`enabled`); with `any` it always PASSes and records `swap_enabled`; SKIP = `/proc/swaps` unreadable.
- `sysctls` PASS = none configured or all keys match; WARN = any key mismatched or unreadable (counted in `sysctl_mismatches`). This plugin emits no FAIL or ERROR findings.

Detailed docs: [README.md](../../plugins/host-baseline/README.md) · [README.zh-CN.md](../../plugins/host-baseline/README.zh-CN.md)

## 中文

### 何时使用

用于 Linux 存储节点部署前或日常的主机基线校验：支持的操作系统与最低内核版本、时钟同步、大页内存配置、swap 预期状态，以及可选的显式 sysctl 清单比对。无需任何外部工具。该插件是独立插件，不属于任何内置场景。

### 前置条件与依赖

- `catalog.yaml` 与 `manifest.json` 中**未声明任何外部工具**；不需要 apt/dnf 软件包，不使用 sudo。
- 使用系统自带工具：`cat`、`uname`、`hostname`，以及可选的时间同步检测工具 `timedatectl`、`chronyc`、`systemctl`（缺失时跳过对应检测步骤）。
- 对节点只读（`/etc/os-release`、`/proc/meminfo`、`/proc/swaps`、`/proc/sys/**`）。用 `snc plugins update --yes` 拉取插件；`--install-deps` 对本插件没有可安装项。

### 参数

| 参数 | 类型 | 默认值 | 范围 / 允许值 |
| --- | --- | --- | --- |
| `supportedOs` | 字符串列表 | `[]`（任意 OS） | YAML 列表或 CLI 逗号分隔；大小写不敏感子串匹配 |
| `minKernelVersion` | string | `""`（无下限） | 如 `6.8`、`5.15.0`；与 `uname -r` 按数字段比较 |
| `minHugePages` | int | `0` | `>= 0`（`0` = 仅记录） |
| `expectedSwap` | string | `any` | `any`、`disabled`、`enabled` |
| `requireTimeSync` | bool | `true` | `true` / `false` |
| `sysctls` | 字符串→字符串映射 | `{}` | **仅限 YAML `options:`**（不能用 `--check-param` 设置），如 `vm.swappiness: "10"` |

标量参数在场景 YAML 的 `spec.checks[].options:` 中设置，或用 `--check-param <check>.<key>=<value>` 覆盖，`<check>` 为检查条目的 `name`。`--check-param <check>.enabled=true|false` 可在本轮运行中启用/禁用该检查。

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
    - name: host-baseline
      plugin: host-baseline
      enabled: true
      options:
        supportedOs: [ubuntu, debian]
        minKernelVersion: "5.15"
        minHugePages: 1024
        expectedSwap: disabled
        sysctls:
          vm.swappiness: "10"
```

```bash
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --yes --only-check host-baseline \
  --check-param host-baseline.supportedOs=ubuntu,debian \
  --check-param host-baseline.requireTimeSync=false \
  --check-param host-baseline.expectedSwap=enabled
```

### 如何解读判定

- `os_kernel` WARN = `/etc/os-release` 不可读、OS 不匹配 `supportedOs`，或内核缺失/低于 `minKernelVersion`。
- `time_sync` PASS = 已同步；WARN = 时间服务已启用但未同步，或 `requireTimeSync=true` 时无法判定；SKIP = `requireTimeSync=false` 时无法判定。
- `hugepages` WARN = `HugePages_Total < minHugePages`；SKIP = `/proc/meminfo` 不可读（无 FAIL/ERROR）。
- `swap` WARN = 实际状态与 `expectedSwap`（`disabled`/`enabled`）不符；为 `any` 时恒为 PASS 并记录 `swap_enabled`；SKIP = `/proc/swaps` 不可读。
- `sysctls` PASS = 未配置或所有键一致；WARN = 任一键不匹配或不可读（计入 `sysctl_mismatches`）。本插件不会产生 FAIL 或 ERROR。

详细文档：[README.md](../../plugins/host-baseline/README.md) · [README.zh-CN.md](../../plugins/host-baseline/README.zh-CN.md)
