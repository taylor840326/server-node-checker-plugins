[English](README.md) | 简体中文

# nic-link

`nic-link` 执行只读网卡检查：物理网卡自动发现、显式接口枚举（包括 `bond`、`veth` 与 VLAN 接口）、链路状态、协商速率与双工、MTU 以及计数器证据。它不产生任何流量，也不会修改网卡配置。

## 检查项与判定

`nic-link` 为每个子项直接上报 findings（`Data.Findings`）：每张网卡每个子项一条，外加一条枚举 finding。插件上报 findings 时，宿主直接使用这些结果，不再按 criteria 规则求值；检查判定取最差 finding（`ERROR > FAIL > WARN > PASS`，`SKIP` 级别最低：全部 `SKIP` => `SKIP`，PASS+SKIP => `PASS`）。

子项：

| 子项（指标） | 检查内容 | PASS | WARN | FAIL | SKIP |
| --- | --- | --- | --- | --- | --- |
| `nic_enumeration` | 网卡发现：使用显式 `nics` 列表（普通网卡、`bond`、VLAN、`veth` 名称；`name@ifN` 显示后缀会规范化），或从 `/sys/class/net` 自动发现物理非回环网卡 | 至少发现一张网卡且没有显式网卡缺失 | — | 任一显式指定的网卡不存在于 `/sys/class/net` | 自动发现未找到物理非回环网卡（或显式列表未得到网卡且无缺失） |
| `nic_link` | 链路状态：`/sys/class/net/<nic>/operstate`、`carrier`，以及 `ethtool <nic>` 的 `Link detected` | `operstate=up` 且（`carrier=1` 或 ethtool `Link detected: yes`），并且 ethtool 未报告 `Link detected: no` | — | 任一网卡不满足 PASS 条件 | 没有可检查的网卡 |
| `nic_speed` | 来自 `ethtool <nic>` 的协商速率与双工；对 VLAN 风格名称，目标不可用/未知时可按父接口回退（`eth0.100.200` -> `eth0.100` -> `eth0`） | 速率已知（目标或回退）、非半双工，且（当 `minSpeedGbps > 0` 时）速率 >= `minSpeedGbps` | 目标及所有回退候选均无法得到速率，或双工为 half | 速率已知（目标或回退）、`minSpeedGbps > 0` 且速率 < `minSpeedGbps` | 没有可检查的网卡 |
| `nic_mtu` | 来自 `/sys/class/net/<nic>/mtu` 的 MTU | `expectedMtu > 0` 且 MTU 等于期望值；或 `expectedMtu = 0`（只记录，即使不可读） | `expectedMtu > 0` 且 MTU 不匹配或不可读 | — | 没有可检查的网卡 |

发现与错误处理：

- 自动发现（未设置 `nics`）扫描 `/sys/class/net/*`，跳过 `lo`，选择存在 `device` 链接且不在 `/sys/devices/virtual/net/<name>` 下的接口。
- 显式发现会去掉每个名称首尾空白，并截断第一个 `@` 及其后的 veth 显示后缀（`veth0@if14` -> `veth0`；`eth0.100@if3` -> `eth0.100`），然后检查 `/sys/class/net/<name>`。支持 `bond`（`bond0`）、VLAN（`eth0.100`、`bond0.100`）与内核 veth 名称（`veth0`）。规范化后重复的名称只检查一次；规范化后为空的名称直接记为缺失，不执行发现脚本。
- 显式网卡缺失会使 `nic_enumeration` 判为 `FAIL`（列出缺失名称；若其他请求的网卡存在，也一并列出并继续检查）。所有显式网卡均缺失时，其余三个子项为 `SKIP`。
- 链路状态与 MTU 始终检查命名接口本身（`/sys/class/net/<nic>` 与 `ethtool <nic>`）；只有速率/双工可以使用父接口回退。
- 速率/双工回退：当目标 `ethtool <nic>` 失败，或报告的速率/双工未知/不可用时，若接口名以一个或多个数字点后缀结尾，插件会逐个去掉末尾的 `.N` 得到父接口并依次尝试（最近的父接口优先）。只填充缺失/未知的速率或双工；绝不使用父接口的链路状态，父接口自身未知的字段也会被忽略。没有数字点后缀的名称（例如 `bond0` 或 veth 名称）没有回退候选。
- 发现脚本本身无法执行或退出码非零时，`nic_enumeration` 为 `ERROR`，其余三个子项为 `SKIP`（"NIC discovery failed"）。
- 没有可检查的网卡时，`nic_link`、`nic_speed`、`nic_mtu` 均为 `SKIP`。

证据与指标：

- 指标：`nic_count`（发现/有效网卡数）与 `nic_up_count`（链路检查通过的网卡数）。
- 证据：每张网卡的 `operstate`、`carrier`、`mtu`、速率/双工/链路字段，以及 `ethtool -S <nic>` 的计数器行（键与值）。当速率/双工来自父接口时，证据追加 `speed_source=<parent>`，对应 finding 消息注明 `(speed/duplex via <parent>)`。计数器始终从命名接口读取，只作为证据记录、不参与判定；`ethtool -S <nic>` 不可用时证据中写 `counters: unavailable`。
- 速率解析支持 `Speed: <n>Mb/s` 或 `<n>Gb/s`（统一换算为 Gbps）；速率不可用或为 `Unknown!` 时报告为速率未知。

## 依赖

| 工具 | 最低版本 | 平台 | apt | dnf | 说明 |
| --- | --- | --- | --- | --- | --- |
| `ethtool` | 5.0 | `linux/amd64`、`linux/arm64` | `ethtool` | `ethtool` | 在插件描述符与 `catalog.yaml` 中声明；`manifest.json` 定义了 apt/dnf 规格（无钉扎的 Release 资产） |

安装方式：

- `snc check ... --install-deps --yes` 会在预检阶段对目标节点自动安装缺失或版本不满足的依赖工具，然后重新探测。
- 也可以提前用包含 `nic-link` 的场景（例如下方自定义场景）检查/安装：`snc deps check --scenario nic-link --scenario-dir ./scenarios --config nodes.yaml` 与 `snc deps install --scenario nic-link --scenario-dir ./scenarios --config nodes.yaml --yes`。
- 默认安装源顺序为 `auto`：GitHub Release 静态资产 -> apt -> dnf；可用 `--deps-source github|apt|dnf` 强制指定。`nic-link` 在 `manifest.json` 中没有 GitHub 工具资产，因此走 apt/dnf。

权限与副作用：

- 插件执行的命令均为只读，且不使用 sudo 调用（`ethtool <nic>`、`ethtool -S <nic>`、读取 `/sys/class/net` 与 `/sys/devices` 的 shell 命令）。插件不产生流量，也不修改链路。
- 与所有 snc 运行一样，runner 的连通性预检仍会检查节点上的 SSH/sudo/依赖就绪情况。

## 参数

| 参数 | 类型 | 默认值 | 允许值 / 范围 | 说明 |
| --- | --- | --- | --- | --- |
| `nics` | 字符串列表 | 空（自动发现） | 显式接口名：普通（`eth0`）、`bond`（`bond0`）、VLAN（`eth0.100`、`bond0.100`）与 `veth`（`veth0` 或显示形式 `veth0@if14`）。CLI 字符串可用逗号分隔（`eth0,eth1`）；空项会被忽略 | 显式网卡列表。非空时只检查这些网卡，且每个规范化名称都必须在 `/sys/class/net` 中存在；未设置时自动发现所有物理非回环网卡（不会自动发现虚拟接口） |
| `minSpeedGbps` | 数字（float） | `0` | `>= 0`（负值会导致参数校验失败） | 最低协商链路速率（Gbps）。`0` 仅记录速率不做阈值判断；速率已知且低于阈值时判 `FAIL` |
| `expectedMtu` | 整数 | `0` | `>= 0`（负值会导致参数校验失败） | 期望 MTU。`0` 仅记录 MTU 不比较（仍为 `PASS`）；正数时，不匹配或不可读判 `WARN` |

参数机制：场景检查项在 `options:` 下设置参数；CLI 通过 `--check-param <check>.<key>=<value>` 覆盖（可重复）。`--check-param` 的值按 int、float、bool、否则 string 解析；字符串列表参数如 `nics` 也接受逗号分隔字符串（`--check-param nic-link.nics=bond0,veth0@if14,eth0.100`）。map 参数只能在场景 YAML 中设置。`<check>.duration` 会被拒绝（改用 `--duration`）；`<check>.enabled=true|false` 在过滤前开关场景检查项。`nic-link` 与时长无关：没有任何参数使用 `--duration`。

非法参数值（数字无法解析，或 `minSpeedGbps` / `expectedMtu` 为负）会使 `Collect` 返回错误。

## 使用示例

`nic-link` 不在任何内置场景中。创建 `<dir>/<scenario>/scenario.yaml`：

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: nic-link
  version: 1.0.0
  description: Read-only NIC link inspection
spec:
  defaultProfile: fast
  profiles:
    fast: { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: nic-link
      plugin: nic-link
      enabled: true
      options:
        nics: [bond0, "veth0@if14", eth0.100]
        minSpeedGbps: 25
        expectedMtu: 1500
```

```bash
# 使用场景中的参数：bond0、veth0（来自显示名 veth0@if14）、eth0.100；25 Gbps 下限，MTU 1500
snc check --scenario nic-link --scenario-dir ./scenarios --only-check nic-link --yes

# 在命令行覆盖参数：仅 eth0，10 Gbps 下限，MTU 9000
snc check --scenario nic-link --scenario-dir ./scenarios --only-check nic-link \
  --check-param nic-link.nics=eth0 --check-param nic-link.minSpeedGbps=10 \
  --check-param nic-link.expectedMtu=9000 --yes

# 检查 bond、veth 显示名与 VLAN 接口；必要时 VLAN 的 ethtool 速率回退到 eth0
snc check --scenario nic-link --scenario-dir ./scenarios --only-check nic-link \
  --check-param nic-link.nics=bond0,veth0@if14,eth0.100 --yes

# 检查远端清单节点，缺失 ethtool 时自动安装
snc check --scenario nic-link --scenario-dir ./scenarios --config nodes.yaml \
  --only-check nic-link --install-deps --yes
```

如需自动发现且仅记录（不设阈值），在场景 YAML 中省略 `options:` 块（或省略对应键）；默认值为空的 `nics` 列表、`minSpeedGbps: 0`、`expectedMtu: 0`。例如，不带 `options:` 的场景可直接运行 `snc check --scenario nic-link --scenario-dir ./scenarios --only-check nic-link --yes`。

## 注意事项

- 只读：不产生流量、不修改链路配置；插件执行命令时不使用 sudo（常规的 runner 预检仍然生效）。
- `nic-link` 是独立插件，不包含在任何内置场景（`example` 或 `amd-epyc`）中。
- 由于插件上报 `Data.Findings`，criteria 规则和 `--criteria` 文件不会影响其判定。
- 半双工链路为 `WARN`，除非速率同时低于已配置的 `minSpeedGbps`（此时阈值检查给出 `FAIL`）；即使 `minSpeedGbps=0`，速率未知也为 `WARN`。
- 显式 `nics` 只需存在于 `/sys/class/net`，因此可按名称检查 bond、VLAN 与 veth 接口；自动发现只选择物理非回环接口（排除 `lo`；没有 `device` 链接或位于 `/sys/devices/virtual/net` 下的接口会被排除）。若要自动检查虚拟接口，请在 `nics` 中显式列出。
- 链路状态与 MTU 始终在命名接口上判定。速率/双工回退仅适用于 VLAN 风格的数字点后缀名称，按最近父接口优先尝试，且只填充缺失/未知的速率或双工；父接口提供值时证据记录 `speed_source=<parent>`。`veth0@if14` 规范化为 `veth0`；`bond0.100` 按 VLAN 风格处理，可能回退到 `bond0`。
- MTU 不匹配为 `WARN` 而非 `FAIL`；`ethtool -S` 计数器仅作为证据。
- 参数名区分大小写：`minSpeedGbps`、`expectedMtu`、`nics`。
