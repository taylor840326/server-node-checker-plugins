---
name: amd-memory
description: "AMD EPYC per-socket DIMM population check via dmidecode · 通过 dmidecode 检查 AMD EPYC 每个 socket 的 DIMM 装配数量"
---

# amd-memory

## English

### When to use

Use this plugin to verify that each CPU socket on an AMD EPYC host is populated with enough DIMMs (default expectation: at least 8 per socket) and to see the total DIMM count. It is part of the bundled `amd-epyc` scenario.

### Prerequisites and dependencies

- `dmidecode` >= 3.0 on every AMD node (apt/dnf package `dmidecode`). It runs with sudo because SMBIOS access requires root.
- Install with `snc deps install --scenario ... --yes`, `snc check ... --install-deps --yes`, or manually `apt-get/dnf install -y dmidecode`.
- Non-AMD hosts are skipped without running `dmidecode`.
- Platforms: `linux/amd64`, `linux/arm64`.

### Options

| Option | Type | Default | Allowed values | Description |
| --- | --- | --- | --- | --- |
| `minDimmPerSocket` | int | `8` | integer `>= 0` | Minimum populated DIMMs per CPU socket; negative → plugin error |

Set it in scenario YAML `options:` or via `--check-param amd-memory.minDimmPerSocket=12`. `--check-param amd-memory.enabled=true|false` toggles the check. There are no other option keys.

### Usage

Bundled `amd-epyc` scenario:

```bash
snc check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --yes --only-check amd-memory
```

Custom minimal scenario at `<dir>/amd-mem-lab/scenario.yaml`:

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: amd-mem-lab
  version: 1.0.0
  minSncVersion: v0.5.1
spec:
  defaultProfile: fast
  profiles:
    fast: { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: amd-memory
      plugin: amd-memory
      enabled: true
      options:
        minDimmPerSocket: 12
```

```bash
snc check --scenario amd-mem-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check amd-memory \
  --check-param amd-memory.minDimmPerSocket=12
```

### Reading verdicts

- Findings use metric `dimm_per_socket` with expected `>= <minDimmPerSocket> DIMMs per socket`, one per socket group (sorted; unparseable sockets become `unknown`). Data metrics: `dimm_per_socket_min`, `dimm_total`, `sockets`.
- PASS: socket count `>= minDimmPerSocket` (`socket <s>: <n> DIMMs installed`).
- WARN: socket count below `minDimmPerSocket`, or no populated DIMMs found (`unknown` socket with count 0, evidence `no populated DIMMs found`).
- SKIP: non-AMD CPU (`non-AMD CPU (<model>); AMD memory check skipped`).
- ERROR: `/proc/cpuinfo` read failure, `dmidecode -t memory` failure/non-zero exit, output without `Memory Device` records, or invalid `minDimmPerSocket` (negative/non-integer).
- Check verdict = worst finding (ERROR > WARN > PASS; SKIP lowest). Details: [README.md](../../plugins/amd-memory/README.md) · [README.zh-CN.md](../../plugins/amd-memory/README.zh-CN.md)

## 中文

### 何时使用

用于核查 AMD EPYC 主机每个 CPU socket 是否安装了足够数量的 DIMM（默认期望每个 socket 至少 8 条），并查看 DIMM 总数。它是内置 `amd-epyc` 场景的一部分。

### 前置条件与依赖

- 每个 AMD 节点需要 `dmidecode` >= 3.0（apt/dnf 包名 `dmidecode`）。由于访问 SMBIOS 需要 root，它以 sudo 运行。
- 安装方式：`snc deps install --scenario ... --yes`、`snc check ... --install-deps --yes`，或手动 `apt-get/dnf install -y dmidecode`。
- 非 AMD 主机直接跳过，不运行 `dmidecode`。
- 平台：`linux/amd64`、`linux/arm64`。

### 参数

| 参数 | 类型 | 默认值 | 允许值 | 说明 |
| --- | --- | --- | --- | --- |
| `minDimmPerSocket` | 整数 | `8` | `>= 0` 的整数 | 每个 CPU socket 至少安装的 DIMM 数；负数会触发插件错误 |

在场景 YAML 的 `options:` 中设置，或用 `--check-param amd-memory.minDimmPerSocket=12` 覆盖。`--check-param amd-memory.enabled=true|false` 可开关检查项。没有其它参数键。

### 用法

内置 `amd-epyc` 场景：

```bash
snc check --scenario amd-epyc --scenario-dir <scenarios-repo>/scenarios \
  --config nodes.yaml --yes --only-check amd-memory
```

自定义最小场景，位于 `<dir>/amd-mem-lab/scenario.yaml`：

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: amd-mem-lab
  version: 1.0.0
  minSncVersion: v0.5.1
spec:
  defaultProfile: fast
  profiles:
    fast: { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: amd-memory
      plugin: amd-memory
      enabled: true
      options:
        minDimmPerSocket: 12
```

```bash
snc check --scenario amd-mem-lab --scenario-dir <dir> \
  --config nodes.yaml --yes --only-check amd-memory \
  --check-param amd-memory.minDimmPerSocket=12
```

### 判定解读

- finding 指标为 `dimm_per_socket`，期望 `>= <minDimmPerSocket> DIMMs per socket`，每个 socket 分组一条（按序；无法解析的归为 `unknown`）。数据指标：`dimm_per_socket_min`、`dimm_total`、`sockets`。
- PASS：该 socket 数量 `>= minDimmPerSocket`（`socket <s>: <n> DIMMs installed`）。
- WARN：该 socket 数量低于 `minDimmPerSocket`，或未发现已安装 DIMM（`unknown` socket 计数 0，证据 `no populated DIMMs found`）。
- SKIP：非 AMD CPU（`non-AMD CPU (<model>); AMD memory check skipped`）。
- ERROR：读取 `/proc/cpuinfo` 失败、`dmidecode -t memory` 失败/非零退出、输出中没有 `Memory Device` 记录，或 `minDimmPerSocket` 非法（负数/非整数）。
- 检查项判定 = 最严重 finding（ERROR > WARN > PASS；SKIP 最低）。详见：[README.md](../../plugins/amd-memory/README.md) · [README.zh-CN.md](../../plugins/amd-memory/README.zh-CN.md)
