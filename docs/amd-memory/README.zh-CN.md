[English](README.md) | 简体中文

# amd-memory

`amd-memory` 是 AMD EPYC 内存插槽装配检查（插件版本 1.0.0，分类 `memory`，顺序 60）。它先确认主机是 AMD CPU，然后运行 `dmidecode -t memory` 统计每个 CPU socket 上已安装的 DIMM 数量，并与 `minDimmPerSocket` 比较。不会修改任何内容；唯一的特权操作是读取 `dmidecode` 输出。

## 检查项与判定

插件输出的 finding 指标为 `dimm_per_socket`，期望值 `>= <minDimmPerSocket> DIMMs per socket`——每个 socket 一条 finding（socket 键按序排列；无法解析 socket 时归为 `unknown`）。数据指标：`dimm_per_socket_min`（各 socket 中最少的 DIMM 数）、`dimm_total`（发现的已安装 DIMM 总数）、`sockets`（报告的 socket 分组数）；指标标签 `cpu_model`。

| 判定 | 条件 |
| --- | --- |
| PASS | 该 socket 已安装的 DIMM 数 `>= minDimmPerSocket`：消息 `socket <s>: <n> DIMMs installed`。当 `minDimmPerSocket` 设为 `0` 时，0 条 DIMM 的 socket 也算通过。 |
| WARN | 该 socket 的数量 `< minDimmPerSocket`：消息 `socket <s>: <n> DIMMs installed; below minDimmPerSocket=<n>`。如果 `dmidecode` 列出了内存设备但没有任何已安装 DIMM，则报告 `unknown` socket、计数 `0`，证据为 `no populated DIMMs found`（`minDimmPerSocket > 0` 时为 WARN）。 |
| SKIP | CPU 不是 AMD（`non-AMD CPU (<model>); AMD memory check skipped`）；单条 SKIP finding，不运行 dmidecode。 |
| ERROR | 以下任一情况：`minDimmPerSocket` 为负数或不是整数（插件参数错误，在查询节点前）；读取 `/proc/cpuinfo` 失败；`dmidecode -t memory` 失败、非零退出，或其输出中没有 `Memory Device` 记录。输出单条 ERROR finding，指标 `dimm_per_socket`，期望 `>= <minDimmPerSocket>`。 |

数据获取与解析方式：

- AMD 判定沿用共享逻辑：`/proc/cpuinfo` 中 `vendor_id` = `AuthenticAMD`（忽略大小写）或型号名包含 `AMD`。
- `dmidecode -t memory` 以 sudo 执行；每个 `Memory Device` 块是一条 DIMM 记录。`Size` 非空，且不是 `No Module Installed` / `Not Installed`，也不以 `0 ` 开头时，视为已安装。
- socket 依次从 `Bank Locator`、`Locator`、`Device Locator` 中取第一个匹配 `node|socket|processor <N>`（忽略大小写、词边界）或 `P<N>` 的字段；都不匹配时 socket 键为 `unknown`。
- 证据中列出每条已安装 DIMM（`socket=<s>`、locator、bank、size）以及汇总（`dimm_total`、`dimm_per_socket_min`、`sockets`）。
- 检查项级汇总：取最严重 finding 判定，优先级 ERROR > FAIL > WARN > PASS，SKIP 最低（全 SKIP → SKIP；任一 WARN → WARN；任一 ERROR → ERROR）。本插件不产生 FAIL。

## 依赖

| 工具 | 最低版本 | apt | dnf | 所需节点 |
| --- | --- | --- | --- | --- |
| `dmidecode` | `3.0` | `dmidecode` | `dmidecode` | 每台被检查的 AMD 节点（在节点上以 root/sudo 执行） |

- 平台：`linux/amd64`、`linux/arm64`（二进制 `snc-plugin-amd-memory-linux-{amd64,arm64}`）。
- `catalog.yaml` 与插件描述符声明 `dmidecode >= 3.0`（apt/dnf 包名 `dmidecode`）；`manifest.json` 中有对应的 `dmidecode` 条目，版本参数 `--version`，匹配模式 `([0-9]+\.[0-9]+(\.[0-9]+)?)`。缺少或版本过旧的 `dmidecode` 会在依赖预检阶段失败（退出码 2），直到修复为止。
- 通过 snc 安装：

```bash
snc deps check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios --config nodes.yaml
snc deps install --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios --config nodes.yaml --yes
# 或在检查前顺便安装缺失依赖：
snc check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --install-deps --yes --only-check amd-memory
```

`--install-deps` 需要配合 `--yes`。手动安装：在目标节点上以 root/sudo 执行 `apt-get install -y dmidecode` 或 `dnf install -y dmidecode`。

- 运行权限：由于读取 SMBIOS 需要 root，`dmidecode` 在远端节点上以 sudo 执行。`/proc/cpuinfo` 以普通权限读取。

## 参数

| 参数 | 类型 | 默认值 | 允许值/范围 | 说明 |
| --- | --- | --- | --- | --- |
| `minDimmPerSocket` | 整数 | `8` | `>= 0` 的整数 | 每个 CPU socket 至少需要安装的 DIMM 数量。负数会导致插件错误（`minDimmPerSocket must be >= 0`）；非整数会导致参数解析失败。 |

**如何设置**

- 场景 YAML：写在检查项的 `options:` 下，例如 `minDimmPerSocket: 12`（参数名区分大小写）。
- CLI 覆盖：`snc check ... --check-param amd-memory.minDimmPerSocket=12`（值按 int 解析）。
- `--check-param amd-memory.enabled=true|false` 用于开关检查项（由 `snc` 消费，不是插件参数）。
- 本插件没有列表/映射类参数。

## 使用示例

### 1. 内置 `amd-epyc` 场景

四个 AMD 插件都打包在 `amd-epyc` 场景中（场景仓库 `server-node-scenarios`，场景版本 1.0.0，`minSncVersion: v0.5.1`）：

```bash
snc check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --yes --only-check amd-memory
```

### 2. 最小自定义场景

AMD 插件不属于其它任何内置场景。将以下内容放入 `<dir>/amd-mem-lab/scenario.yaml`：

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: amd-mem-lab
  version: 1.0.0
  description: AMD EPYC memory population check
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
    - name: amd-memory
      plugin: amd-memory
      enabled: true
      options:
        minDimmPerSocket: 12
```

```bash
snc check --scenario amd-mem-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check amd-memory
```

### 3. CLI 覆盖

```bash
# 将每 socket 所需 DIMM 数改为 12（默认 8）
snc check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --yes --only-check amd-memory \
  --check-param amd-memory.minDimmPerSocket=12
```

## 注意事项

- 对节点只读：运行 `dmidecode -t memory`（带 sudo）并读取 `/proc/cpuinfo`；不修改任何文件或设置。
- 每个 socket 分组输出一条 finding，各自独立判定：两个 socket 各 8 条 DIMM 且 `minDimmPerSocket: 8` 时得到两条 PASS；8+4 时得到一条 PASS 和一条 WARN。
- socket 归属依赖 SMBIOS 字符串（先 `Bank Locator`，再 `Locator`，再 `Device Locator`）；不包含 `node`/`socket`/`processor <N>` 或 `P<N>` 的布局会合并到 `unknown` socket 组。
- 在虚拟机、容器或 SMBIOS 内存记录被裁剪的固件上，`dmidecode` 可能失败或没有 `Memory Device` 记录；这会报告为 ERROR（不是 SKIP）。
- 没有任何已安装 DIMM 的主机（例如只有 `No Module Installed` 记录）仍会在 `unknown` socket 上报告 `dimm_per_socket: 0`，在默认 `minDimmPerSocket: 8` 下为 WARN。设置 `minDimmPerSocket: 0` 可让任意 socket 计数通过，但 `dmidecode` 失败仍为 ERROR。
- 非 AMD CPU 会完全跳过检查，不会运行 `dmidecode`。
