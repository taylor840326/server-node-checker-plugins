[English](README.md) | 简体中文

# iperf2

`iperf2` 是以太网全网状吞吐量检查（插件版本 2.0.0，分类 `network`，顺序 40）。`snc` 运行器对 `nodes.yaml` 中的所有节点编排两两测试：在所有节点上并行启动 `iperf -i1 -s` 服务端，逐个串行执行定向 TCP 测试，并将聚合吞吐量（SUM）与发起方网卡经 `ethtool` 协商出的链路速率（或显式 `baselineMbps` 覆盖值）进行比较。支持 `same-device` 全网状两两配对（默认）以及 `cross-device` 不同子网、不同网卡名之间的配对，兼容 bond、VLAN 和 veth 形式的网卡名。

## 检查项与判定

插件产出两两测试结果，并转换为指标名为 `iperf2_pair`、期望值为 `>= <threshold>% of negotiated link speed` 的 finding。每个定向测试（每一对节点/网卡组合先正向、再反向 `-R`）各自得到一个判定：

| 判定 | 条件 | 说明 |
| --- | --- | --- |
| PASS | `utilization_percent >= thresholdPercent` | `utilization_percent = sum_mbps / baseline_mbps × 100`；恰好等于阈值算通过。PASS 行不会作为 finding 输出。 |
| FAIL | `utilization_percent < thresholdPercent` | finding 备注为 `below <threshold>% target`；其余定向测试仍继续执行。 |
| SKIP | 无法确定基线速率 | `ethtool` 失败或没有有效的 `Speed:` 行（如 `Unknown!`）、反向方向缺少基线、或 `baselineMbps` 覆盖值非法。该方向不会启动 `iperf` 流量；备注包含 `retest required`。 |
| ERROR | 配置或运行失败 | 节点少于 2 个；缺少显式 `role: control` 节点或其地址为回环；缺少/非法 `options.nics.<node>.<nic>`（节点名、网卡名或地址）；`nodes.yaml` 中的 `nics`；废弃的 `options.nic` 或列表/字符串形式 `options.nics`；网卡地址为回环/未指定地址；IP/CIDR 非法；`same-device` 下子网不一致；`cross-device` 下不存在不同网卡名且不同子网的配对；选项值非法；端口被占用/服务端启动失败；客户端非零退出、超时或无法解析 SUM。 |

检查项级汇总规则：`ERROR > FAIL > SKIP > PASS`（任一 ERROR → ERROR；否则任一 FAIL → FAIL；否则任一 SKIP → SKIP；否则 PASS）。全部 SKIP 的检查项本身不会让 `snc` 以非零退出（没有 FAIL/ERROR）。本插件不产生 WARN。

指标与报告字段：每方向的插件数据为 `sum_mbps`、`baseline_mbps`、`utilization_percent`；运行器级计数为 `pairs_total`、`pairs_passed`、`pairs_failed`、`pairs_skipped`、`pairs_error`；配对行包含 `index`、`nic`、`clientNIC`、`serverNIC`、`from`、`to`、`reverse`、`client`、`server`、`state`、`sumMbps`、`baselineMbps`、`utilizationPercent`、`verdict`、`note`、`command`。

### 配对方式与测量方法

- `nodes.yaml` 中的所有节点（包括控制节点）按文件顺序参与。测试串行执行，一次只跑一个方向；每对节点先正向测试，再反向测试。
- `same-device`（默认）：`options.nics` 是 节点 → 网卡 → 地址 的映射。每个节点都必须以同一子网地址配置相同的网卡名，被测网卡集合为所有已配置网卡名的并集。每对节点 `i < j` 做正向（流量从节点 `i` 到节点 `j`）和反向（`-R`，流量从 `j` 到 `i`；基线取发起方节点 `j` 的网卡速率）。某节点缺少已配置网卡名或子网不一致属于配置 ERROR。
- `cross-device`：候选配对要求节点不同（`i < j`）、网卡名不同且子网不同，候选来自每个节点在 `options.nics` 中配置的全部网卡（不再有单独网卡过滤参数）。没有任何有效配对时，规划阶段以配置 ERROR 失败。
- 地址：`options.nics.<node>.<nic>` 接受纯 IP 或 `IP/prefix`（IPv4 或 IPv6）。不带前缀时，IPv4 默认 `/24`，IPv6 默认 `/64`。子网比较按 CIDR 进行。节点名必须存在于 `nodes.yaml`；空节点映射、空网卡名、空/非法地址均被拒绝。`nodes.yaml` 中的 `nics` 会被拒绝并提示迁移。
- 服务端：每个节点运行 `iperf -i1 -s -p <port>`，在整个检查期间保持存活；输出包含 `listening` 即视为就绪。客户端：`iperf -c <serverAddress> -B <clientAddress> -i 1 -t <durationSec> -P <streams> -p <port> -f m`，反向时追加 `-R`。协议仅支持 TCP（没有 UDP 选项）。
- 基线查找（发起方 = 该方向流量的源节点）：先看显式 `baselineMbps` 覆盖值，否则在发起方节点执行 `ethtool <nic>` 读取 `Speed:`（Mb/s；Gb/s 会换算）。对 veth 形式的名字会去掉 `@...` 后缀；对 VLAN 形式的 `.` 名字会回退到父接口（例如 `eth1.3100` → `eth1`）。找不到有效速率时该方向判定为 SKIP，备注含 `retest required`。
- 带宽解析：取 iperf 客户端输出中最后一个 `<数字> [K|M|G]bits/sec` 数值（即最终 `SUM` 行；单流无 `SUM` 时取最后一条速率）。K/G 单位会换算为 Mbps。
- 超时：检查超时 = 定向测试数量 × 每方向时长 + 每张网卡 3 分钟；每个客户端测试的超时为时长 + 30 秒。

## 依赖

| 工具 | 最低版本 | apt | dnf | 所需节点 |
| --- | --- | --- | --- | --- |
| `iperf`（iperf2） | `2.1.0` | `iperf` | `iperf` | 所有参与节点（`-R` 需要 iperf2 >= 2.1.0） |
| `ethtool` | `1.0` | `ethtool` | `ethtool` | 所有参与节点（发起方基线探测） |

- 平台：`linux/amd64`、`linux/arm64`（插件二进制 `snc-plugin-iperf2-linux-{amd64,arm64}`）。
- `catalog.yaml` 与插件描述符声明 `iperf >= 2.1.0`、`ethtool >= 1.0`，apt/dnf 包名分别为 `iperf` 和 `ethtool`。`manifest.json` 里还有一个共享的 `ethtool` 规格 `minVersion: 5.0`（供 `nic-link` 使用）；iperf2 自身的要求是 `ethtool >= 1.0`。
- 优先使用静态版本：`snc` 从 `tools-iperf2-2.2.2` GitHub Release 下载 `iperf2-linux-<arch>` 并安装为 `/usr/local/bin/iperf`；`ethtool` 使用 `tools-ethtool-7.2` 钉扎的静态资产（与 `nic-link` 共用）。两者都会按 `manifest.json` 中的 sha256 校验，安装后重新探测版本。GitHub 资产或 Release 不可用时，依次回退到 apt、dnf。
- 通过 snc 安装（依赖依据插件仓库 manifest 解析，优先下载 GitHub 静态资产，再回退 apt/dnf）：

```bash
snc deps check --scenario example --config nodes.yaml
snc deps install --scenario example --config nodes.yaml --yes
# 或在检查前顺便安装缺失依赖：
snc check --scenario example --config nodes.yaml --install-deps --yes
```

`--install-deps` 必须与 `--yes` 一起使用。在 `linux/amd64` 节点上手动安装静态版本（ARM 节点改用 `arm64` 资产名）：

```bash
curl -fLO https://github.com/taylor840326/server-node-checker-plugins/releases/download/tools-iperf2-2.2.2/iperf2-linux-amd64
curl -fLO https://github.com/taylor840326/server-node-checker-plugins/releases/download/tools-ethtool-7.2/ethtool-linux-amd64
sudo install -m 0755 iperf2-linux-amd64 /usr/local/bin/iperf
sudo install -m 0755 ethtool-linux-amd64 /usr/local/bin/ethtool
iperf --version && ethtool --version
```

包管理器备选安装：在目标节点上以 root/sudo 执行 `apt-get install -y iperf ethtool` 或 `dnf install -y iperf ethtool`。

- 基线探测以 sudo 执行 `ethtool`；`iperf` 服务端/客户端命令不需要 sudo。不会向节点写入任何文件，但检查会产生 TCP 流量。

## 参数

| 参数 | 类型 | 默认值 | 允许值/范围 | 说明 |
| --- | --- | --- | --- | --- |
| `nics` | 映射：节点名 →（网卡名 → 地址） | **必填** | 非空映射，键为 `nodes.yaml` 中的节点名，值为非空网卡名到纯 IP 或 IP/CIDR 的映射 | 每个被测节点/网卡的地址。`same-device` 测试网卡名并集（每个节点都必须配置每个名字）；`cross-device` 使用全部已配置网卡，对不同网卡名且不同子网进行配对。严格类型校验：列表、字符串、空映射、未知节点、空网卡名或非法地址都会被拒绝。旧参数 `nic` 被拒绝。 |
| `pairMode` | 字符串 | `same-device` | `same-device`、`cross-device` | 配对策略：相同网卡名+相同子网，或不同网卡名+不同子网。 |
| `mode` | 字符串 | `full-mesh-serial` | 空或 `full-mesh-serial` | 执行模式；仅支持 `full-mesh-serial`。 |
| `port` | 整数 | `5001` | `1`–`65535` | iperf 服务端和客户端使用的 TCP 端口。 |
| `streams` | 整数 | `32` | `>= 1` | iperf `-P` 并行流数量。 |
| `thresholdPercent` | 浮点数 | `90` | `0 < x <= 100` | 判定 PASS 所需的最低 SUM/基线利用率（百分比）；恰好等于阈值算通过。 |
| `threshold` | 浮点数 | 未设置（回退到 `90`） | `0 < x <= 100` | 客户端操作读取的未文档化别名：当 `thresholdPercent` 未设置或非法时作为回退；规划阶段不校验，建议使用 `thresholdPercent`。 |
| `baselineMbps` | 数值，或 网卡名 → 数值 的映射 | 未设置（使用发起方 `ethtool` Speed） | 一个或多个正数 | 可选的 Mbps 基线覆盖值。标量对所有网卡生效；按网卡映射可为每张网卡分别指定（先精确匹配网卡键，再匹配规范化名称）。 |

**如何设置**

- 场景 YAML：写在检查项的 `options:` 映射中（名称与上表完全一致，区分大小写）。
- CLI 覆盖：`snc check ... --check-param iperf2.<key>=<value>`（可重复，仅限非 duration 选项）。取值依次按 int、float、bool 解析，否则按字符串处理；以 `{` 或 `[` 开头的值按 JSON 解析，因此 `nics`（以及其它对象/数组参数）可在 CLI 传入，非法 JSON 退出码 2。
  - `nics` 示例：`--check-param 'iperf2.nics={"snc-01":{"eth0":"10.24.8.11"},"snc-02":{"eth0":"10.24.8.12"}}'`。
  - `baselineMbps` 在 CLI 上可传标量或 JSON 对象；映射形式也可在场景 YAML `options:` 中设置。
  - `--check-param iperf2.enabled=true|false` 在过滤前开关该检查项（该键由 `snc` 消费，不会传给插件）。
- 每方向时长是检查时长（场景 profile 默认值或 `--duration`），不是插件选项；`iperf2.duration` 会被 `--check-param` 拒绝（请使用 `--duration`）。
- `options.nics` 为必填；做 `cross-device` 时只需把每个节点不同网卡名的网卡全部写入 `options.nics`。

## 使用示例

### 1. 最小自定义场景

`iperf2` 只内置在 `example` 场景中（默认禁用）。将自定义场景放在 `<dir>/iperf2-lab/scenario.yaml`：

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: iperf2-lab
  version: 1.0.0
  description: Ethernet full-mesh throughput check
  minSncVersion: v0.7.0
spec:
  defaultProfile: fast
  profiles:
    fast: { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: connectivity
      plugin: connectivity
      enabled: true
    - name: iperf2
      plugin: iperf2
      enabled: true
      options:
        nics:
          snc-01: { eth0: 10.24.8.11, eth1: 10.25.8.11 }
          snc-02: { eth0: 10.24.8.12, eth1: 10.25.8.12 }
          snc-03: { eth0: 10.24.8.13, eth1: 10.25.8.13 }
        pairMode: same-device
        port: 5001
        streams: 32
        thresholdPercent: 90
        mode: full-mesh-serial
```

```bash
snc check --scenario iperf2-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check iperf2
```

### 2. 带显式控制节点的 `nodes.yaml`（网卡地址只写在场景里）

至少需要 2 个节点；其中一个节点必须具有 `role: control` 且地址可达。**不要**在 `nodes.yaml` 中写 `nics`——v0.7.0 起会被拒绝并提示迁移：

```yaml
apiVersion: snc/v1
kind: NodeConfig
nodes:
  - name: snc-01
    address: 10.24.8.11
    role: control
  - name: snc-02
    address: 10.24.8.12
  - name: snc-03
    address: 10.24.8.13
```

对应的 `options.nics` 映射（节点名与 `nodes.yaml` 一致）见示例 1。

### 3. 内置 `example` 场景

`example` 1.0.3（`minSncVersion: v0.7.0`）内置 `iperf2` 且默认禁用，带一份 `options.nics` 示例映射（`snc-01`、`snc-02`、`snc-03`，含 `eth0`/`eth1`）；启用前请先把地址替换为你的节点地址：

```bash
# 在已配置的网卡上做 same-device，每方向 1m
snc check --scenario example --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --only-check iperf2 \
  --check-param iperf2.enabled=true --duration 1m --yes
```

### 4. CLI 覆盖

```bash
# 用 JSON 覆盖整个嵌套 nics 映射（节点名必须与 nodes.yaml 一致）
snc check --scenario iperf2-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check iperf2 \
  --check-param 'iperf2.nics={"snc-01":{"eth0":"10.24.8.11","eth1":"10.25.8.11"},"snc-02":{"eth0":"10.24.8.12","eth1":"10.25.8.12"}}' \
  --check-param iperf2.port=5201 \
  --check-param iperf2.streams=16 \
  --check-param iperf2.thresholdPercent=85 \
  --check-param iperf2.baselineMbps=25000
```

### 5. 不同网卡名与子网的 `cross-device`

`<dir>/iperf2-xdev/scenario.yaml`：

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: iperf2-xdev
  version: 1.0.0
  description: Cross-device Ethernet throughput check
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
        pairMode: cross-device
        nics:
          snc-01:
            bond0: 10.24.8.11/24
            eth1: 10.25.8.11/24
          snc-02:
            bond0: 10.26.8.12/24
            eth1: 10.25.8.12/24
        port: 5001
        streams: 32
        thresholdPercent: 90
        baselineMbps:
          bond0: 25000
          eth1: 10000
```

```yaml
# nodes.yaml：不再包含 nics 字段
apiVersion: snc/v1
kind: NodeConfig
nodes:
  - name: snc-01
    address: 10.24.8.11
    role: control
  - name: snc-02
    address: 10.24.8.12
```

```bash
snc check --scenario iperf2-xdev --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check iperf2
```

上述有效 cross-device 配对为：`snc-01 bond0 (10.24.8.0/24) ↔ snc-02 eth1 (10.25.8.0/24)` 与 `snc-01 eth1 ↔ snc-02 bond0 (10.26.8.0/24)`；同名网卡和同子网的组合会被规划器跳过。

## 注意事项

- 本检查会在节点间以全速**产生 TCP 流量**；就网络负载而言不是只读的。不会修改节点上的文件或配置。
- 仅支持 TCP；没有 UDP 选项，每方向时长由 `--duration` / 场景 profile 决定（不是选项）。
- 默认基线是发起方网卡经 `ethtool` 协商出的速率。在 bond、VLAN 和虚拟功能上，报告的速率可能是父设备/下层设备的速率；当协商速率不是合适的参考时，请使用 `baselineMbps`（标量或按网卡映射）。对 VLAN/veth 名称，ethtool 探测会自动尝试规范化名称/父接口。
- `same-device` 要求所有节点上每张被测网卡的子网一致；可用显式 `/prefix` 控制子网比较（IPv4 默认 `/24`，IPv6 默认 `/64`）。
- `cross-device` 下，`options.nics` 中配置的每张网卡都是候选；某节点的网卡映射为空会导致配置 ERROR。同名或同子网的组合不会配对。
- `ethtool` 速率非法或缺失会得到 SKIP（`retest required`）而非 FAIL；请查看证据/备注以区分“无法测量”的链路与“慢”链路。
- 端口被占用或服务端启动失败会在开始/进行流量前以 ERROR 中止；低于阈值的方向只会让该方向 FAIL，其余测试继续。
- 运行器要求存在显式的 `role: control` 节点；iperf2 会拒绝自动添加的本地控制节点（`127.0.0.1`），因为远端节点无法访问回环地址。
- 带 `@` 的网卡名（如 veth 对端 `veth0@if5`）在 ethtool 探测时会去掉 `@...` 后缀；普通名称、bond 和 VLAN 名称按原样使用。
