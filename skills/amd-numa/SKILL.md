---
name: amd-numa
description: "AMD EPYC NUMA topology check: NPS inference, L3-as-NUMA, HCA affinity and PCIe NUMA scan · AMD EPYC NUMA 拓扑检查：NPS 推断、L3-as-NUMA、HCA 亲和与 PCIe NUMA 扫描"
---

# amd-numa

## English

### When to use

Use this plugin to review the NUMA topology of AMD EPYC hosts: infer the NPS setting from NUMA nodes vs. CPU sockets and flag NPS=4 on high-speed (HDR 200G) IB links, record whether L3-as-NUMA is likely, verify InfiniBand HCA NUMA locality, and detect PCIe devices whose `numa_node` is missing, invalid, or inconsistent with their upstream bridge. It is part of the bundled `amd-epyc` scenario.

### Prerequisites and dependencies

- Linux node with `/proc/cpuinfo`, `/sys/devices/system/node`, `/sys/devices/system/cpu`, `/sys/class/infiniband` (optional, for HCA/link-rate parts) and `/sys/bus/pci/devices` (for PCIe scan) readable.
- No external tools, no packages, no sudo, no writes, no traffic; `snc deps` has nothing to install.
- `linkSpeedGbps` only matters for the NPS recommendation; `auto` reads `/sys/class/infiniband/*/ports/*/rate` and takes the highest active port rate.

### Options

| Option | Type | Default | Allowed values | Description |
| --- | --- | --- | --- | --- |
| `linkSpeedGbps` | string | `auto` | `auto` or a positive number (e.g. `200`, `25.5`) | IB link speed in Gb/s for the HDR 200G NPS recommendation; `auto` = highest active IB port rate; 0/negative/non-numeric → plugin error |

Options go in scenario YAML `options:` or via `--check-param amd-numa.linkSpeedGbps=<value>`. `--check-param amd-numa.enabled=true|false` toggles the check. No other options exist.

### Usage

Bundled `amd-epyc` scenario:

```bash
snc check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --yes --only-check amd-numa
```

Custom minimal scenario at `<dir>/amd-numa-lab/scenario.yaml`:

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: amd-numa-lab
  version: 1.0.0
  minSncVersion: v0.5.1
spec:
  defaultProfile: fast
  profiles:
    fast: { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: amd-numa
      plugin: amd-numa
      enabled: true
      options:
        linkSpeedGbps: 200
```

```bash
snc check --scenario amd-numa-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check amd-numa \
  --check-param amd-numa.linkSpeedGbps=200
```

### Reading verdicts

- Sub-check findings: `l3_as_numa` (record only, always PASS when evaluated), `nps` (expected `HDR 200G requires NPS1/2` or `≤100G link: any NPS`), `hca_numa_affinity` (expected `valid local NUMA node`), `pcie_numa` (expected `valid PCIe NUMA topology`). Data metrics: `nps`, `l3_numa`, `hca_affinity_total`, `hca_affinity_ok`, `pcie_devices`, `pcie_anomalies`, `pcie_endpoints`, `pcie_bridges`.
- `nps` PASS: inferred 1/2/4 with link `<= 100` Gb/s (any NPS) or `> 100` Gb/s with NPS 1/2. WARN: link `> 100` Gb/s with NPS=4 (`HDR 200G recommends NPS1 or NPS2`). SKIP: topology unavailable, nodes/socket > 4 (L3 as NUMA), ratio not 1/2/4, or link speed unknown.
- `hca_numa_affinity`: SKIP when there are no IB devices; WARN per HCA whose `device/numa_node` is missing, `-1`, invalid, nonexistent, or has no CPUs; otherwise one numeric PASS with `ok/total`.
- `pcie_numa`: SKIP when `/sys/bus/pci/devices` is missing or empty; bridge `numa_node` of `-1`/missing is tolerated; WARN per anomalous device (missing/`-1`/invalid node, nonexistent/CPU-less node, or node differing from the upstream bridge); PASS with scan counts when zero anomalies.
- ERROR: `/proc/cpuinfo` read failure (metric `numa_platform`, all four sub-checks SKIP) or sysfs script failure (`pcie_numa` ERROR, other three SKIP). Non-AMD hosts → all four SKIP. Check verdict = worst finding (ERROR > WARN > PASS; SKIP lowest). Details: [README.md](../../plugins/amd-numa/README.md) · [README.zh-CN.md](../../plugins/amd-numa/README.zh-CN.md)

## 中文

### 何时使用

用于审查 AMD EPYC 主机的 NUMA 拓扑：根据 NUMA 节点数与 CPU socket 数推断 NPS 配置，并对高速（HDR 200G）IB 链路上的 NPS=4 给出警示；记录是否可能启用 L3-as-NUMA；校验 InfiniBand HCA 的 NUMA 归属；发现 `numa_node` 缺失、非法或与上游 bridge 不一致的 PCIe 设备。它是内置 `amd-epyc` 场景的一部分。

### 前置条件与依赖

- Linux 节点，可读取 `/proc/cpuinfo`、`/sys/devices/system/node`、`/sys/devices/system/cpu`、`/sys/class/infiniband`（可选，用于 HCA/链路速率部分）以及 `/sys/bus/pci/devices`（用于 PCIe 扫描）。
- 无外部工具、无需软件包、不需要 sudo、不写入、不产生流量；`snc deps` 没有需要安装的项。
- `linkSpeedGbps` 只影响 NPS 建议；`auto` 读取 `/sys/class/infiniband/*/ports/*/rate` 并取最高有效端口速率。

### 参数

| 参数 | 类型 | 默认值 | 允许值 | 说明 |
| --- | --- | --- | --- | --- |
| `linkSpeedGbps` | 字符串 | `auto` | `auto` 或正数（如 `200`、`25.5`） | 供 HDR 200G NPS 建议使用的 IB 链路速率（Gb/s）；`auto` = 最高有效 IB 端口速率；0/负数/非数字会触发插件错误 |

参数写在场景 YAML 的 `options:` 中，或用 `--check-param amd-numa.linkSpeedGbps=<value>` 覆盖。`--check-param amd-numa.enabled=true|false` 可开关该检查项。没有其它参数。

### 用法

内置 `amd-epyc` 场景：

```bash
snc check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --yes --only-check amd-numa
```

自定义最小场景，位于 `<dir>/amd-numa-lab/scenario.yaml`：

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: amd-numa-lab
  version: 1.0.0
  minSncVersion: v0.5.1
spec:
  defaultProfile: fast
  profiles:
    fast: { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: amd-numa
      plugin: amd-numa
      enabled: true
      options:
        linkSpeedGbps: 200
```

```bash
snc check --scenario amd-numa-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check amd-numa \
  --check-param amd-numa.linkSpeedGbps=200
```

### 判定解读

- 子检查 finding 指标：`l3_as_numa`（仅记录，可评估时总是 PASS）、`nps`（期望 `HDR 200G requires NPS1/2` 或 `≤100G link: any NPS`）、`hca_numa_affinity`（期望 `valid local NUMA node`）、`pcie_numa`（期望 `valid PCIe NUMA topology`）。数据指标：`nps`、`l3_numa`、`hca_affinity_total`、`hca_affinity_ok`、`pcie_devices`、`pcie_anomalies`、`pcie_endpoints`、`pcie_bridges`。
- `nps` PASS：推断为 1/2/4 且链路 `<= 100` Gb/s（任意 NPS），或 `> 100` Gb/s 且 NPS 为 1/2。WARN：链路 `> 100` Gb/s 且 NPS=4（`HDR 200G recommends NPS1 or NPS2`）。SKIP：拓扑不可用、nodes/socket > 4（L3 as NUMA）、比值不是 1/2/4，或链路速率未知。
- `hca_numa_affinity`：没有 IB 设备时 SKIP；某 HCA 的 `device/numa_node` 缺失、`-1`、非法、节点不存在或无 CPU 时各报一条 WARN；否则输出一条数值 PASS（`ok/total`）。
- `pcie_numa`：`/sys/bus/pci/devices` 缺失或为空时 SKIP；bridge 的 `numa_node` 为 `-1` 或缺失时容忍；每个异常设备报一条 WARN（节点缺失/`-1`/非法、节点不存在或无 CPU、或与上游 bridge 节点不一致）；无异常时输出带扫描计数的 PASS。
- ERROR：读取 `/proc/cpuinfo` 失败（指标 `numa_platform`，四项子检查 SKIP）或 sysfs 脚本失败（`pcie_numa` ERROR，其余三项 SKIP）。非 AMD 主机四项全部 SKIP。检查项判定 = 最严重 finding（ERROR > WARN > PASS；SKIP 最低）。详见：[README.md](../../plugins/amd-numa/README.md) · [README.zh-CN.md](../../plugins/amd-numa/README.zh-CN.md)
