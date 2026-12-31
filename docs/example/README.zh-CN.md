[English](README.md) | 简体中文

# example

`example` 是一个没有外部依赖的模板插件。它通过在目标节点执行 `uname -s` 并上报其退出码来演示插件契约（Descriptor/Collect/Analyze/Judge）；默认判定规则会把非零退出码判为 `FAIL`。

## 检查项与判定

插件不使用 sudo 执行 `uname -s`，只上报一个指标 `exit_code`，以及证据字符串 `uname -s`。它不由插件直接上报判定结果（`Data.Findings`）；判定由判定引擎根据插件默认规则计算：

| 指标 | 默认规则 | 规则来源 | 规则不满足时 |
| --- | --- | --- | --- |
| `exit_code` | `== 0` | 插件默认 criteria | `FAIL` |

| 判定 | 条件 |
| --- | --- |
| `PASS` | `exit_code == 0`（默认规则匹配） |
| `FAIL` | `exit_code != 0`（默认规则不匹配） |
| `WARN` | 默认规则不会产生；只有 criteria 覆盖新增 `WARN` 规则时才可能出现 |
| `SKIP` | 本插件不会产生 |
| `ERROR` | 必需指标缺失（`missing: error`）或采集失败（例如无法执行 `uname -s` 命令） |

判定规则合并优先级：插件内置默认规则 < 场景 `criteria-default.yaml` < 用户 `--criteria` 文件（可重复，后者优先）。没有覆盖时，退出码为 0 判 `PASS`，否则判 `FAIL`。

## 依赖

本插件**没有外部工具依赖**：`catalog.yaml` 中未声明 requirements，因此 `snc deps check` / `snc deps install` 不会为它增加探测或安装步骤。插件二进制本身通过插件仓库分发（`snc plugins update --yes` 流程）。它执行 `uname -s` 时不使用 sudo；每次 snc 运行仍会执行 runner 的常规连通性预检。

## 参数

本插件不读取任何参数，也不使用 `--duration`（`Describe` 始终渲染为 `uname -s`）。

通用覆盖机制（由 snc 处理，本插件不读取）：场景检查项可设置 `options:`，CLI 可用 `--check-param <check>.<key>=<value>` 覆盖非时长参数（可重复；值按 int、float、bool、否则 string 解析；字符串列表参数也接受逗号分隔值；map 参数只能在场景 YAML 中设置）。`<check>.duration` 会被拒绝（改用 `--duration`），`<check>.enabled=true|false` 在过滤前开关场景检查项。

## 使用示例

`example` **没有**被内置 `example` 场景或任何其他内置场景引用，因此需要自定义场景目录 `<dir>/<scenario>/scenario.yaml`：

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: example-demo
  version: 1.0.0
  description: Demo scenario for the example template plugin
spec:
  defaultProfile: fast
  profiles:
    fast: { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: example
      plugin: example
      enabled: true
```

```bash
# 只预览计划，不连接任何节点
snc check --scenario example-demo --scenario-dir ./scenarios --dry-run

# 在本地控制节点上运行 example 检查
snc check --scenario example-demo --scenario-dir ./scenarios --yes

# 在清单节点上运行，或直接传入场景文件路径
snc check --scenario example-demo --scenario-dir ./scenarios --config nodes.yaml --yes
```

场景名解析优先使用 `--scenario-dir <dir>`（`<dir>/<name>/scenario.yaml` 或 `<dir>/<name>.yaml`）。也可以直接传文件路径：`snc check --scenario ./scenarios/example-demo/scenario.yaml --yes`。

## 注意事项

- `example` 是用于演示插件契约的模板插件（序号 900），不属于内置 `example` 场景；内置 `example` 场景只包含 `connectivity`、`cpu`、`memory` 以及默认禁用的 `iperf2`。
- 它只执行一条只读的 `uname -s` 命令，不需要外部工具，不使用 sudo，也不使用时长。
- 判定来自 criteria 规则而非插件上报的 findings；非零退出码为 `FAIL`，指标缺失为 `ERROR`。
