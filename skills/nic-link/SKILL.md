---
name: nic-link
description: "Read-only NIC enumeration, link, speed/duplex, MTU and counter checks · 只读网卡枚举、链路、速率/双工、MTU 与计数器检查"
---

# nic-link

## English

### When to use

- Verify physical NIC discovery, link-up/carrier, negotiated speed and duplex, MTU consistency, and collect `ethtool -S` counters as evidence before or after storage-node deployment.
- Safe read-only inspection: it generates no traffic and makes no configuration changes.
- Do not use it for throughput testing (that is `iperf2`) or bandwidth measurement.

### Prerequisites and dependencies

- Target platform: `linux/amd64` or `linux/arm64`.
- External tool: `ethtool >= 5.0` (apt/dnf package `ethtool`; pinned specs in `manifest.json`, no GitHub release asset).
- Install with `snc check ... --install-deps --yes`, or ahead of time with `snc deps install --scenario <scenario> --scenario-dir <dir> --config <nodes.yaml> --yes` (the scenario must include `plugin: nic-link`).
- Plugin binary: official plugin repository (`snc plugins update --yes`).
- Not in any bundled scenario; add a check with `plugin: nic-link` in a custom scenario and select it with `--scenario-dir`.
- Plugin commands run without sudo and are read-only; the normal runner connectivity preflight (SSH/sudo) still applies.

### Key options

| Option | Type | Default | Notes |
| --- | --- | --- | --- |
| `nics` | list of strings | empty (auto-discover physical non-loopback NICs) | Explicit NIC names must exist in `/sys/class/net`; CLI accepts `eth0,eth1` |
| `minSpeedGbps` | float | `0` | `>= 0`; `0` = record only; below threshold = `FAIL` |
| `expectedMtu` | int | `0` | `>= 0`; `0` = record only; mismatch/unreadable = `WARN` |

Set options in scenario YAML `options:` or override via `--check-param nic-link.<key>=<value>`; list options accept comma-separated strings. `--check-param nic-link.enabled=true|false` works when the scenario check name is `nic-link`. Duration is unused; `--duration` does not change this check.

### Usage

```bash
# Scenario defines nics: [eth0, eth1], minSpeedGbps: 25, expectedMtu: 1500
snc check --scenario nic-link --scenario-dir ./scenarios --only-check nic-link --yes

# Auto-discovery with a 10 Gbps minimum and MTU 9000 via CLI overrides
snc check --scenario nic-link --scenario-dir ./scenarios --only-check nic-link \
  --check-param nic-link.nics=eth0 --check-param nic-link.minSpeedGbps=10 \
  --check-param nic-link.expectedMtu=9000 --yes
```

### Reading verdicts

- Sub-checks: `nic_enumeration` (`PASS` found; `FAIL` explicit NIC missing; `SKIP` no NIC; `ERROR` discovery failed), `nic_link` (`PASS` operstate up + carrier/ethtool yes; `FAIL` otherwise; `SKIP` no NIC), `nic_speed` (`PASS` known speed >= floor and not half; `WARN` speed unknown or half duplex; `FAIL` below floor), `nic_mtu` (`PASS` match or record-only; `WARN` mismatch/unreadable when `expectedMtu > 0`).
- The plugin emits `Data.Findings`, so criteria rules are not evaluated; overall verdict = worst finding (`ERROR > FAIL > WARN > PASS`; SKIP lowest, all-SKIP => SKIP).
- Metrics `nic_count` and `nic_up_count`; `ethtool -S` counters appear in evidence only.

### Docs

- [README.md](../../plugins/nic-link/README.md)
- [README.zh-CN.md](../../plugins/nic-link/README.zh-CN.md)

## 中文

### 何时使用

- 在存储节点部署前后检查物理网卡发现、链路 up/carrier、协商速率与双工、MTU 一致性，并采集 `ethtool -S` 计数器作为证据。
- 安全的只读巡检：不产生流量、不做任何配置修改。
- 不要用于吞吐测试（应使用 `iperf2`）或带宽测量。

### 前提与依赖

- 目标平台：`linux/amd64` 或 `linux/arm64`。
- 外部工具：`ethtool >= 5.0`（apt/dnf 包名 `ethtool`；`manifest.json` 中有规格，无 GitHub Release 资产）。
- 安装方式：`snc check ... --install-deps --yes`，或提前执行 `snc deps install --scenario <scenario> --scenario-dir <dir> --config <nodes.yaml> --yes`。
- 插件二进制：官方插件仓库（`snc plugins update --yes`）。
- 不在任何内置场景中；需在自定义场景中添加 `plugin: nic-link` 的检查项，并用 `--scenario-dir` 选择。
- 插件命令不使用 sudo 且为只读；常规的 runner 连通性预检（SSH/sudo）仍然生效。

### 关键参数

| 参数 | 类型 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `nics` | 字符串列表 | 空（自动发现物理非回环网卡） | 显式网卡名必须存在于 `/sys/class/net`；CLI 可用 `eth0,eth1` |
| `minSpeedGbps` | float | `0` | `>= 0`；`0` = 只记录；低于阈值 = `FAIL` |
| `expectedMtu` | int | `0` | `>= 0`；`0` = 只记录；不匹配/不可读 = `WARN` |

在场景 YAML 的 `options:` 中设置，或用 `--check-param nic-link.<key>=<value>` 覆盖；列表参数接受逗号分隔字符串。当场景检查项名为 `nic-link` 时，`--check-param nic-link.enabled=true|false` 可用。不使用时长，`--duration` 不影响该检查。

### 用法

```bash
# 场景定义 nics: [eth0, eth1]、minSpeedGbps: 25、expectedMtu: 1500
snc check --scenario nic-link --scenario-dir ./scenarios --only-check nic-link --yes

# 通过 CLI 覆盖：仅 eth0、最低 10 Gbps、MTU 9000
snc check --scenario nic-link --scenario-dir ./scenarios --only-check nic-link \
  --check-param nic-link.nics=eth0 --check-param nic-link.minSpeedGbps=10 \
  --check-param nic-link.expectedMtu=9000 --yes
```

### 如何解读判定

- 子项：`nic_enumeration`（发现即 `PASS`；显式网卡缺失 `FAIL`；无网卡 `SKIP`；发现失败 `ERROR`）、`nic_link`（operstate 为 up 且有 carrier 或 ethtool 为 yes 则 `PASS`；否则 `FAIL`；无网卡 `SKIP`）、`nic_speed`（速率已知且不低于下限、非半双工为 `PASS`；速率未知或半双工 `WARN`；低于下限 `FAIL`）、`nic_mtu`（匹配或仅记录 `PASS`；`expectedMtu > 0` 时不匹配/不可读 `WARN`）。
- 插件上报 `Data.Findings`，不按 criteria 规则求值；整体判定取最差 finding（`ERROR > FAIL > WARN > PASS`；`SKIP` 最低，全部 `SKIP` => `SKIP`）。
- 指标为 `nic_count` 与 `nic_up_count`；`ethtool -S` 计数器只出现在证据中。

### 文档

- [README.md](../../plugins/nic-link/README.md)
- [README.zh-CN.md](../../plugins/nic-link/README.zh-CN.md)
