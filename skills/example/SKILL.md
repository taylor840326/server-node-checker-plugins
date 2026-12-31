---
name: example
description: "Template plugin demonstrating the snc plugin contract via uname -s · 通过 uname -s 演示 snc 插件契约的模板插件"
---

# example

## English

### When to use

- As a minimal reference when authoring a new snc plugin (Descriptor/Collect/Analyze/Judge, metrics, and `DefaultCriteria`).
- As a harmless smoke test of plugin dispatch, scenario loading, criteria evaluation, and reporting on a node.
- Do not use it as a real hardware or storage check; it only reports the `uname -s` exit code.

### Prerequisites and dependencies

- No external tool dependencies (`catalog.yaml` declares no requirements; `snc deps check` adds nothing).
- The plugin binary comes from the plugin repository (`snc plugins update --yes`).
- `example` is not referenced by the bundled `example` scenario or any other bundled scenario; create a custom scenario directory and use `--scenario-dir` (or pass the scenario YAML file path directly).
- Runs `uname -s` without sudo; duration is unused.

### Key options

This plugin reads no options and does not use `--duration`.

| Option | Type | Default | Notes |
| --- | --- | --- | --- |
| _(none)_ | — | — | The plugin ignores scenario `options:` and `--check-param` values. |

General overrides handled by snc: `--check-param <check>.enabled=true|false` toggles a scenario check item (not needed for normal use); `--check-param <check>.<key>=<value>` exists for plugins that declare options.

### Usage

```yaml
# ./scenarios/example-demo/scenario.yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: example-demo
  version: 1.0.0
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
# Preview the plan, then run the example check on the local control node
snc check --scenario example-demo --scenario-dir ./scenarios --dry-run
snc check --scenario example-demo --scenario-dir ./scenarios --yes
```

### Reading verdicts

- Metric `exit_code` is evaluated by the plugin's default criteria rule `exit_code == 0` with severity `FAIL`.
- `PASS`: `exit_code == 0`. `FAIL`: non-zero exit code. `ERROR`: required metric missing (`missing: error`) or collection failed. No `WARN`/`SKIP` from defaults.
- Criteria precedence: plugin defaults < scenario `criteria-default.yaml` < user `--criteria`.
- Evidence is the literal string `uname -s`.

### Docs

- [README.md](../../plugins/example/README.md)
- [README.zh-CN.md](../../plugins/example/README.zh-CN.md)

## 中文

### 何时使用

- 编写新的 snc 插件时作为最小参考（Descriptor/Collect/Analyze/Judge、指标与 `DefaultCriteria`）。
- 作为无副作用的冒烟测试，验证节点上的插件分发、场景加载、判定求值与报告输出。
- 不要把它当作真实的硬件或存储检查；它只上报 `uname -s` 的退出码。

### 前提与依赖

- 无外部工具依赖（`catalog.yaml` 未声明 requirements；`snc deps check` 不会增加探测项）。
- 插件二进制来自插件仓库（`snc plugins update --yes`）。
- `example` 未被内置 `example` 场景或任何其他内置场景引用；需要自建场景目录并用 `--scenario-dir`（或直接传场景 YAML 文件路径）。
- 不使用 sudo 执行 `uname -s`；不使用时长。

### 关键参数

本插件不读取参数，也不使用 `--duration`。

| 参数 | 类型 | 默认值 | 说明 |
| --- | --- | --- | --- |
| （无） | — | — | 插件忽略场景 `options:` 与 `--check-param` 传入的值。 |

由 snc 处理的通用覆盖：`--check-param <check>.enabled=true|false` 开关场景检查项（正常使用无需设置）；`--check-param <check>.<key>=<value>` 用于声明了参数的插件。

### 用法

```yaml
# ./scenarios/example-demo/scenario.yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: example-demo
  version: 1.0.0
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
# 先预览计划，再在本地控制节点运行 example 检查
snc check --scenario example-demo --scenario-dir ./scenarios --dry-run
snc check --scenario example-demo --scenario-dir ./scenarios --yes
```

### 如何解读判定

- 指标 `exit_code` 由插件默认 criteria 规则 `exit_code == 0`（severity `FAIL`）求值。
- `PASS`：`exit_code == 0`；`FAIL`：非零退出码；`ERROR`：必需指标缺失（`missing: error`）或采集失败；默认规则不会产生 `WARN`/`SKIP`。
- 判定优先级：插件默认规则 < 场景 `criteria-default.yaml` < 用户 `--criteria`。
- 证据为字面字符串 `uname -s`。

### 文档

- [README.md](../../plugins/example/README.md)
- [README.zh-CN.md](../../plugins/example/README.zh-CN.md)
