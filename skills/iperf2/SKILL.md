---
name: iperf2
description: "Ethernet full-mesh TCP throughput check using iperf2 and ethtool · 使用 iperf2 与 ethtool 的以太网全网状 TCP 吞吐量检查"
---

# iperf2

## English

### When to use

Use this plugin when the task is to validate real Ethernet throughput between a set of Linux nodes: full-mesh acceptance (`same-device`, default), or point-to-point pairs across differently named NICs in different subnets (`cross-device`, e.g. bond0 ↔ eth1.3100). Do not use it for NIC link-state counters (`nic-link`) or RDMA bandwidth (`perftest`).

### Prerequisites and dependencies

- Every participating node (≥ 2 nodes, control node included) must be Linux, reachable via SSH, and listed in `nodes.yaml` with a reachable address and explicit `role: control` on one node (the local `127.0.0.1` auto-control node is rejected).
- NIC addresses live only in the scenario check option `options.nics.<node>.<nic>: <IP or IP/CIDR>` (a node → NIC → address map matching `nodes.yaml` node names; plain IPv4 defaults to `/24`, IPv6 to `/64`). `nodes.yaml` must not contain `nics` (rejected with a migration hint); legacy `options.nic` and list/string `options.nics` are rejected. Used keys: `eth0`/`eth1`, `bond0`, VLAN-like `eth1.3100`, veth-like names.
- Tools on all nodes: `iperf` (iperf2) >= 2.1.0 (`-R` support) and `ethtool` >= 1.0. Install with `snc check ... --install-deps --yes`, `snc deps install --scenario <name> --config nodes.yaml --yes`, or `snc deps check ...`. `snc` prefers the static Linux assets from the plugin repository (`tools-iperf2-2.2.2` / `tools-ethtool-7.2` releases, installed as `/usr/local/bin/iperf` and `/usr/local/bin/ethtool` with sha256 verification) and falls back to apt/dnf when an asset or release is unavailable; manual package install is `apt-get/dnf install -y iperf ethtool`.
- Sudo: `ethtool` baseline probing runs with sudo; `iperf` server/client run without sudo. The check writes no files but generates full-rate TCP traffic and needs `--yes`.

### Options

| Option | Default | Allowed values |
| --- | --- | --- |
| `nics` | **required** | Node → NIC → address map; node names must exist in `nodes.yaml`; non-empty NIC names and valid IP/CIDR; legacy `nic` and list/string forms rejected |
| `pairMode` | `same-device` | `same-device` (same NIC name + same subnet), `cross-device` (different NIC names + different subnets) |
| `mode` | `full-mesh-serial` | `full-mesh-serial` only |
| `port` | `5001` | `1`–`65535` |
| `streams` | `32` | `>= 1` (iperf `-P`) |
| `thresholdPercent` | `90` | `0 < x <= 100`; equality passes |
| `threshold` | fallback to `90` | Legacy alias read by the client when `thresholdPercent` is unset/invalid |
| `baselineMbps` | unset (use initiator `ethtool` Speed) | Positive number (all NICs), or NIC-name → positive number map (YAML `options:` only) |

Set options in scenario YAML `options:`. CLI `--check-param iperf2.<key>=<value>` accepts JSON for object/array values (invalid JSON exits 2), e.g. `--check-param 'iperf2.nics={"snc-01":{"eth0":"10.24.8.11"},"snc-02":{"eth0":"10.24.8.12"}}'`; `baselineMbps` accepts a scalar or JSON object. `iperf2.duration` is rejected — set duration via `--duration` / profiles. `--check-param iperf2.enabled=true|false` toggles the check.

### Usage

Custom scenario (`<dir>/iperf2-lab/scenario.yaml`):

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: iperf2-lab
  version: 1.0.0
  minSncVersion: v0.7.0
spec:
  defaultProfile: fast
  profiles:
    fast: { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: iperf2
      plugin: iperf2
      enabled: true
      options:
        nics:
          snc-01: { eth0: 10.24.8.11, eth1: 10.25.8.11 }
          snc-02: { eth0: 10.24.8.12, eth1: 10.25.8.12 }
        pairMode: same-device
        port: 5001
        streams: 32
        thresholdPercent: 90
        mode: full-mesh-serial
```

`nodes.yaml` has no `nics` (it is rejected since v0.7.0):

```yaml
apiVersion: snc/v1
kind: NodeConfig
nodes:
  - { name: snc-01, address: 10.24.8.11, role: control }
  - { name: snc-02, address: 10.24.8.12 }
```

```bash
snc check --scenario iperf2-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check iperf2
```

Bundled `example` 1.0.3 scenario (iperf2 disabled by default; its `options.nics` map is an example with `snc-01`/`snc-02`/`snc-03` and `eth0`/`eth1` — replace addresses before enabling):

```bash
snc check --scenario example --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --only-check iperf2 \
  --check-param iperf2.enabled=true --duration 1m --yes
```

Cross-device (all configured NICs are candidates; different NIC names + different subnets are paired) and per-NIC baseline:

```yaml
options:
  pairMode: cross-device
  nics:
    snc-01:
      bond0: 10.24.8.11/24
      eth1: 10.25.8.11/24
    snc-02:
      bond0: 10.26.8.12/24
      eth1: 10.25.8.12/24
  baselineMbps:
    bond0: 25000
    eth1: 10000
```

### Reading verdicts

- Per direction PASS when `sum_mbps / baseline_mbps × 100 >= thresholdPercent`; FAIL (`below N% target`) when under, with metric `iperf2_pair` expected `>= N% of negotiated link speed`. Remaining directions still run.
- SKIP means no valid baseline (`ethtool` missing/`Unknown!`, or invalid override); note contains `retest required`, no traffic was started for that direction. It is not a pass and not a failure — investigate the NIC/link before retesting.
- ERROR means configuration or runtime failure: < 2 nodes, missing explicit control node, missing/invalid `options.nics` node/NIC/address, `nodes.yaml` `nics`, legacy `nic`/list `nics`, loopback NIC address, subnet mismatch, no cross-device pair, bad option, busy port, server/client start/timeout/parse failure.
- Check verdict = ERROR > FAIL > SKIP > PASS. An all-SKIP check does not itself force exit 1; any FAIL does. Details: [README.md](../../docs/iperf2/README.md) · [README.zh-CN.md](../../docs/iperf2/README.zh-CN.md)

## 中文

### 何时使用

当任务需要验证一组 Linux 节点之间的真实以太网吞吐量时使用本插件：全网状验收（`same-device`，默认），或不同子网、不同网卡名之间（`cross-device`，如 bond0 ↔ eth1.3100）。网卡链路状态统计请用 `nic-link`，RDMA 带宽请用 `perftest`。

### 前置条件与依赖

- 所有参与节点（≥ 2 个，含控制节点）必须是 Linux、可 SSH 访问，并在 `nodes.yaml` 中配置可达地址；其中一个节点必须显式写 `role: control`（自动添加的本地 `127.0.0.1` 控制节点会被拒绝）。
- 网卡地址只配置在场景检查项参数 `options.nics.<node>.<nic>: <IP 或 IP/CIDR>`（节点名必须与 `nodes.yaml` 一致；纯 IPv4 默认 `/24`，IPv6 默认 `/64`）。`nodes.yaml` 中禁止写 `nics`（会被拒绝并提示迁移）；旧参数 `options.nic` 与列表/字符串形式 `options.nics` 均被拒绝。常用键：`eth0`/`eth1`、`bond0`、VLAN 形式 `eth1.3100`、veth 形式名称。
- 所有节点需要工具：`iperf`（iperf2）>= 2.1.0（`-R` 支持）与 `ethtool` >= 1.0。安装方式：`snc check ... --install-deps --yes`、`snc deps install --scenario <name> --config nodes.yaml --yes` 或 `snc deps check ...`。`snc` 优先下载插件仓库的静态 Linux 资产（`tools-iperf2-2.2.2` / `tools-ethtool-7.2` Release，校验 sha256 后安装为 `/usr/local/bin/iperf` 与 `/usr/local/bin/ethtool`）；资产或 Release 不可用时回退到 apt/dnf。手动包管理器安装为 `apt-get/dnf install -y iperf ethtool`。
- 权限：`ethtool` 基线探测以 sudo 运行；`iperf` 服务端/客户端不需要 sudo。检查不写任何文件，但会产生全速 TCP 流量，且需要 `--yes`。

### 参数

| 参数 | 默认值 | 允许值 |
| --- | --- | --- |
| `nics` | **必填** | 节点 → 网卡 → 地址 映射；节点名必须存在于 `nodes.yaml`；非空网卡名与合法 IP/CIDR；旧 `nic` 与列表/字符串形式被拒绝 |
| `pairMode` | `same-device` | `same-device`（同网卡名+同子网）、`cross-device`（不同网卡名+不同子网） |
| `mode` | `full-mesh-serial` | 仅 `full-mesh-serial` |
| `port` | `5001` | `1`–`65535` |
| `streams` | `32` | `>= 1`（iperf `-P`） |
| `thresholdPercent` | `90` | `0 < x <= 100`；相等算通过 |
| `threshold` | 回退到 `90` | 旧别名，`thresholdPercent` 未设置或非法时由客户端读取 |
| `baselineMbps` | 未设置（用发起方 `ethtool` Speed） | 正数（对所有网卡生效），或 网卡名 → 正数 映射（仅 YAML `options:`） |

在场景 YAML 的 `options:` 中设置参数。CLI `--check-param iperf2.<key>=<value>` 的对象/数组值按 JSON 解析（非法 JSON 退出码 2），例如 `--check-param 'iperf2.nics={"snc-01":{"eth0":"10.24.8.11"},"snc-02":{"eth0":"10.24.8.12"}}'`；`baselineMbps` 支持标量或 JSON 对象。`iperf2.duration` 会被拒绝——请用 `--duration` / profile 设置时长。`--check-param iperf2.enabled=true|false` 可开关该检查项。

### 用法

自定义场景（`<dir>/iperf2-lab/scenario.yaml`）：

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: iperf2-lab
  version: 1.0.0
  minSncVersion: v0.7.0
spec:
  defaultProfile: fast
  profiles:
    fast: { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: iperf2
      plugin: iperf2
      enabled: true
      options:
        nics:
          snc-01: { eth0: 10.24.8.11, eth1: 10.25.8.11 }
          snc-02: { eth0: 10.24.8.12, eth1: 10.25.8.12 }
        pairMode: same-device
        port: 5001
        streams: 32
        thresholdPercent: 90
        mode: full-mesh-serial
```

`nodes.yaml` 不再包含 `nics`（v0.7.0 起会被拒绝）：

```yaml
apiVersion: snc/v1
kind: NodeConfig
nodes:
  - { name: snc-01, address: 10.24.8.11, role: control }
  - { name: snc-02, address: 10.24.8.12 }
```

```bash
snc check --scenario iperf2-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check iperf2
```

内置 `example` 1.0.3 场景（iperf2 默认禁用；`options.nics` 示例映射含 `snc-01`/`snc-02`/`snc-03` 与 `eth0`/`eth1`，启用前请替换地址）：

```bash
snc check --scenario example --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --only-check iperf2 \
  --check-param iperf2.enabled=true --duration 1m --yes
```

跨网卡（全部已配置网卡均为候选；不同网卡名 + 不同子网才配对）与按网卡基线：

```yaml
options:
  pairMode: cross-device
  nics:
    snc-01:
      bond0: 10.24.8.11/24
      eth1: 10.25.8.11/24
    snc-02:
      bond0: 10.26.8.12/24
      eth1: 10.25.8.12/24
  baselineMbps:
    bond0: 25000
    eth1: 10000
```

### 判定解读

- 单个方向当 `sum_mbps / baseline_mbps × 100 >= thresholdPercent` 时 PASS；低于阈值则 FAIL（`below N% target`），指标 `iperf2_pair`，期望值 `>= N% of negotiated link speed`。其余方向仍会继续执行。
- SKIP 表示没有有效基线（`ethtool` 缺失/`Unknown!`，或覆盖值非法）；备注含 `retest required`，该方向未产生流量。它既不是通过也不是失败——重测前先排查网卡/链路。
- ERROR 表示配置或运行失败：节点不足 2 个、缺少显式控制节点、`options.nics` 节点/网卡/地址缺失或非法、`nodes.yaml` 中的 `nics`、旧 `nic`/列表 `nics`、网卡地址为回环、子网不一致、无 cross-device 配对、非法参数、端口被占用、服务端/客户端启动/超时/解析失败。
- 检查项判定 = ERROR > FAIL > SKIP > PASS。全 SKIP 的检查项本身不会导致退出码 1；任一 FAIL 会。详见：[README.md](../../docs/iperf2/README.md) · [README.zh-CN.md](../../docs/iperf2/README.zh-CN.md)
