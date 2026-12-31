[English](README.md) | 简体中文

# amd-numa

`amd-numa` 是 AMD EPYC NUMA 拓扑检查（插件版本 1.0.0，分类 `numa`，顺序 70）。它在每个节点执行四项只读子检查：根据 NUMA 节点数与 CPU socket 数推断 NPS 配置并结合 IB 链路速率评估、记录是否可能启用了 L3-as-NUMA、校验 InfiniBand HCA 的 NUMA 归属，以及扫描 PCIe 设备的 NUMA 拓扑异常。仅读取 `/proc/cpuinfo` 与 `/sys`，不修改任何内容，不需要 sudo。

## 检查项与判定

四项子检查都会输出 finding；数据指标带 `cpu_model` 标签。

| 子检查 | Finding 指标 | PASS | WARN | SKIP |
| --- | --- | --- | --- | --- |
| L3 as NUMA（仅记录） | `l3_as_numa` | 只要 AMD CPU 与 sysfs 数据可用就总是 PASS，期望 `record only`。消息记录 `nodes/socket` 以及 L3-as-NUMA 看起来是 `enabled` 还是 `disabled/heuristic`（数据指标 `l3_numa` = 1/0）。 | — | 非 AMD CPU、CPU 信息不可用或 sysfs 采集失败 |
| NPS 推断 | `nps` | 推断出的 NPS 为 1、2 或 4，且与 IB 链路速率相容：链路速率 `<= 100` Gb/s（任意 NPS，期望 `≤100G link: any NPS`），或链路速率 `> 100` Gb/s 且 NPS 为 1 或 2（期望 `HDR 200G requires NPS1/2`）。数据指标 `nps` = 推断出的比值。 | 链路速率 `> 100` Gb/s 且推断 NPS=4：`NPS=4 with <n> Gb/s link; HDR 200G recommends NPS1 or NPS2` | 推断不可靠或输入缺失（见下文） |
| HCA NUMA 归属 | `hca_numa_affinity` | 每个 IB 设备都有有效的本地 NUMA 节点；期望 `valid local NUMA node`，actual 为有效 HCA 数量，消息 `<ok>/<total> HCAs have a valid local NUMA node`。指标 `hca_affinity_total`、`hca_affinity_ok`。 | 每个无效 HCA 一条 finding：`HCA <name>: <reason>` | `/sys/class/infiniband` 下没有任何 IB 设备 |
| PCIe NUMA 拓扑 | `pcie_numa` | 至少扫描到一个 PCI 设备且无异常；期望 `valid PCIe NUMA topology`，消息 `scanned <n> PCIe devices (<E> endpoints, <B> bridges); no NUMA topology anomalies`。指标 `pcie_devices`、`pcie_anomalies`、`pcie_endpoints`、`pcie_bridges`。 | 每个异常 PCI 设备一条 finding：`PCIe device <bdf> (<vendor>:<device>, class <class>, driver <driver or ->): <reason>` | `/sys/bus/pci/devices` 不可用，或没有扫描到任何 PCI 设备 |

补充规则与错误情况：

- **NPS 推断**：拓扑比值 = NUMA 节点数（`/sys/devices/system/node/node*/cpulist` 条目数）/ CPU socket 数（来自 `/proc/cpuinfo` 的唯一 `physical_package_id` 数）。映射：1 → NPS1，2 → NPS2，4 → NPS4。比值无法计算、`< 1`、`> 4`（`L3 as NUMA appears enabled (nodes/socket > 4); NPS cannot be inferred reliably`）、不是 1/2/4 之一，或 IB 链路速率不可用（`NPS=<n> inferred, but IB link speed is unavailable (set linkSpeedGbps or install active IB ports)`）时，该子检查为 SKIP。比值 `> 4` 会让 `l3_as_numa` 记录为 `enabled`；不大于 4 时记录为 `disabled/heuristic`。
- **链路速率**：`linkSpeedGbps: auto` 时插件取 `/sys/class/infiniband/*/ports/*/rate` 中的最高有效端口速率（`X Gb/sec`）。显式正数会覆盖该值。高于 100 Gb/s 的速率在做 NPS 建议时按 HDR 200G 级别处理。
- **HCA 归属**：对每个 `/sys/class/infiniband/<dev>` 读取 `device/numa_node`。以下情况视为无效：缺失、`-1`（`numa_node = -1; firmware did not expose PCIe NUMA locality (_PXM/SRAT); check BIOS NUMA configuration`）、负数或非整数、NUMA 节点在 sysfs 中不存在、或该 NUMA 节点的 `cpulist` 为空。若 sysfs 中没有任何 NUMA 节点条目，则任何非负整数都被接受而不交叉校验（`node number not cross-checked`）。插件不会检查 HCA 的端口状态或链路速率。
- **PCIe 扫描**：检查每个 `/sys/bus/pci/devices/<bdf>` 的 vendor、device、class、driver、自身 `numa_node` 以及上游 bridge/root complex 的 `numa_node`。class 基类为 `0x06` 的设备归为 bridge（`pcie_bridges`），其余归为 endpoint（`pcie_endpoints`）。`numa_node` 为 `-1` 或缺失的 bridge 被容忍，仅作信息记录（`BridgeNoWarn`，绝不 WARN）。其它设备在以下情况会产生 WARN 异常：`numa_node` 缺失 / `-1` / 非整数 / 为负；引用的 NUMA 节点不存在或没有 CPU；或设备节点与有效的上游 bridge/root-complex 节点不一致（`device node <a> != upstream bridge/root complex node <b>`）。`numa_node = -1` 的原因说明与 HCA 相同，提示固件未暴露局部性信息。
- **ERROR**：读取 `/proc/cpuinfo` 失败 → finding 指标 `numa_platform`，期望 `AMD CPU`，消息说明读取失败，同时四项子检查全部 SKIP，消息 `CPU information unavailable`。sysfs 采集脚本失败（非零退出或错误）→ `pcie_numa` 输出 ERROR finding（期望 `valid PCIe NUMA topology`），同时 `nps_inference`、`l3_as_numa`、`hca_numa_affinity` 为 SKIP，消息 `sysfs unavailable`。
- **非 AMD**：四项子检查全部 SKIP，消息 `non-AMD CPU (<model>); AMD NUMA checks skipped`；不会输出 `numa_platform` finding。
- **检查项判定汇总**：取最严重 finding 判定，优先级 ERROR > FAIL > WARN > PASS，SKIP 最低（全 SKIP → SKIP；任一 WARN → WARN；任一 ERROR → ERROR）。本插件不产生 FAIL。多个按设备/按 HCA 的 WARN 都会输出。

证据包括 `cpu: <model>`、`sockets=<n> nu_nodes=<n>` 计数、L3-as-NUMA 消息、`link_speed_gbps=<n> (auto=<true|false>)`、每个 HCA 一行（`HCA <name>: numa_node=<n> valid` 或 `... invalid: <reason>`）、每个 PCI 设备一行（`PCIe <bdf> vendor=... device=... class=... driver=... numa_node=... upstream=... cpulist=... verdict=... reason=...`），以及 `PCIe summary: devices=... endpoints=... bridges=... anomalies=...` 一行。

## 依赖

不需要任何外部工具或软件包。插件读取 `/proc/cpuinfo`，并运行一个 POSIX `sh -c` 脚本，其中只使用 `cat`/`ls`/循环遍历 `/sys/devices/system/node`、`/sys/devices/system/cpu`、`/sys/class/infiniband`、`/sys/bus/pci/devices` 以及 `/sys/class/infiniband/*/ports/*/rate`。不需要 sudo，不写入任何内容，不产生流量。`snc deps check` / `snc deps install --install-deps` 对本插件没有需要安装的项；描述符与 `catalog.yaml` 均未声明 `Requirements`。

- 平台：`linux/amd64`、`linux/arm64`（二进制 `snc-plugin-amd-numa-linux-{amd64,arm64}`）。
- 安装/使用：无需额外安装任何依赖；用 `snc plugins update --yes` 更新插件二进制即可。

## 参数

| 参数 | 类型 | 默认值 | 允许值/范围 | 说明 |
| --- | --- | --- | --- | --- |
| `linkSpeedGbps` | 字符串 | `auto` | `auto`（忽略大小写）或正数（如 `200`、`25.5`，可用字符串或数值） | 供 NPS 建议使用的 IB 链路速率（Gb/s）。`auto` 取 `/sys/class/infiniband/*/ports/*/rate` 中的最高有效 IB 端口速率；显式数值会覆盖它。0、负数或非数字属于插件配置错误（`linkSpeedGbps must be auto or a positive number`）。 |

**如何设置**

- 场景 YAML：写在检查项的 `options:` 下，例如 `linkSpeedGbps: 200` 或 `linkSpeedGbps: auto`（参数名区分大小写）。
- CLI 覆盖：`snc check ... --check-param amd-numa.linkSpeedGbps=200` 或 `--check-param amd-numa.linkSpeedGbps=auto`。
- `--check-param amd-numa.enabled=true|false` 用于开关检查项（由 `snc` 消费，不是插件参数）。
- 本插件没有列表/映射类参数。

## 使用示例

### 1. 内置 `amd-epyc` 场景

四个 AMD 插件都打包在 `amd-epyc` 场景中（场景仓库 `server-node-scenarios`，场景版本 1.0.0，`minSncVersion: v0.5.1`）：

```bash
snc check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --yes --only-check amd-numa
```

### 2. 最小自定义场景

AMD 插件不属于其它任何内置场景。将以下内容放入 `<dir>/amd-numa-lab/scenario.yaml`：

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: amd-numa-lab
  version: 1.0.0
  description: AMD EPYC NUMA topology check
  minSncVersion: v0.5.1
spec:
  defaultProfile: fast
  profiles:
    fast: { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: connectivity
      plugin: connectivity
      enabled: true
    - name: amd-numa
      plugin: amd-numa
      enabled: true
      options:
        linkSpeedGbps: 200
```

```bash
snc check --scenario amd-numa-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check amd-numa
```

### 3. CLI 覆盖

```bash
# 假定 200G HDR IB 链路（因此 NPS=4 会报 WARN），然后切回 auto
snc check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --yes --only-check amd-numa \
  --check-param amd-numa.linkSpeedGbps=200

snc check --scenario amd-numa-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check amd-numa \
  --check-param amd-numa.linkSpeedGbps=auto
```

## 注意事项

- 只读：仅读取 `/proc/cpuinfo` 与 `/sys`；不需要 sudo，不写入，不产生流量。
- NPS 是按 `NUMA 节点数 / CPU socket 数` 启发式推断的，并非从 BIOS 读取。比值大于 4 会被视为 L3-as-NUMA，使 `nps_inference` 变为 SKIP，而不是猜测。
- `l3_as_numa` 在可评估时总是 PASS，且仅供参考（`record only`），本身绝不驱动判定。
- 当 `/sys/class/infiniband/*/ports/*/rate` 缺失或端口未激活时，请设置 `linkSpeedGbps: 200`（或正确的正数）；两个来源都不可用时 NPS 子检查为 SKIP。
- HCA 归属只针对 `/sys/class/infiniband` 下的 InfiniBand 设备；没有 IB 的主机会跳过该子检查。`numa_node = -1` 是 HCA 与 PCIe 设备常见的固件告警。
- PCIe bridge/root-port 的 `numa_node` 为 `-1` 或缺失会被容忍（固件不描述 bridge 局部性很常见）；其余设备（包括取到真实值的 bridge）都会校验节点有效性以及与其上游 bridge 的节点一致性。
- 缺少 `/sys/bus/pci/devices`（例如精简虚拟机/容器）只会跳过 `pcie_numa`，其它子检查仍会评估。
- sysfs 采集失败时，`pcie_numa` 报 ERROR，其余三项 SKIP；`/proc/cpuinfo` 失败时，ERROR 报在 `numa_platform` 上，四项全部 SKIP。
