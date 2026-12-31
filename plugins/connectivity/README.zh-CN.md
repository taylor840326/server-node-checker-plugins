[English](README.md) | 简体中文

# connectivity

`connectivity` 是 snc 的框架级预检插件。它保留 `connectivity` 检查名（分类 `preflight`，序号 10），并提供极简的 `uname -s` 存活探测；真正的预检在任何压力检查开始之前由 snc runner 执行：SSH 访问、提权、带 SHA-256 校验的二进制分发以及依赖检查，并由 runner 自行填充连通性检查结果。

## 检查项与判定

插件描述符声明检查项 `connectivity`。由 `snc check` 驱动时，runner 自行执行预检（不使用插件自身的 `Collect` 判定结果），并按节点汇总：

| 检查面 | runner 验证内容 | 失败处理 |
| --- | --- | --- |
| 本地 / SSH 控制 | 控制节点本地执行；工作节点通过 SSH 密钥（免密）认证连接 | 节点 FAIL |
| sudo / root | root 直接通过；否则 `sudo -n true`（免密 sudo）必须成功。在交互式终端上可提示输入一次 sudo 密码，用 `sudo -S -p '' -v` 校验并缓存，供后续 `sudo -n` 命令使用 | 节点 FAIL；非交互运行直接失败并提示配置 NOPASSWD |
| 二进制分发 | 将 `snc` 二进制复制到每个远端节点的按次运行目录，并将其 SHA-256 与本地二进制比对；运行时加载的插件二进制按平台分发 | 节点 FAIL |
| 依赖 | 在每个节点探测所有已启用检查插件声明的工具。给定 `--install-deps --yes` 时会安装缺失/版本不满足的工具并重新探测 | 仍缺失或安装失败时节点 FAIL |

判定规则：

| 判定 | 条件 |
| --- | --- |
| `PASS` | 所有节点通过全部预检步骤 |
| `FAIL` | 至少一个节点在任一预检步骤失败 |
| `WARN` / `SKIP` / `ERROR` | 预检汇总不会把连通性检查判为这些值；依赖缺失、SSH 失败、sudo 失败、二进制校验失败或安装失败都归入 `FAIL` |

连通性检查为 `FAIL` 时，runner 在任何压力检查之前立即中止，进程退出码为 `2`（退出码详见 CLI 参考）。后续检查不会执行。

插件自身的 `Collect`（执行 `uname -s`，返回 `exit_code` 与 `kernel` 标签）只是极简存活探测；runner 驱动完整预检，不依赖该结果。

## 依赖

本插件**没有外部工具依赖**，在 `catalog.yaml` 中也没有 requirements，因此不会向 `snc deps check` / `snc deps install` 贡献探测项。

预检本身的操作前提：

- 对每个工作节点使用密钥（免密）SSH 登录；控制节点本地执行。
- 每个目标节点具有 root 或免密 sudo；当 stdin 是交互式 TTY 时可在预检提示处输入 sudo 密码，否则必须配置 `NOPASSWD`。
- 可读的 `snc` 二进制（本地校验 SHA-256，分发到每个远端节点后再次校验）。

`connectivity` 无需安装任何东西。

## 参数

本插件不读取任何参数。其时长固定为 `0`（检查不按时长驱动），场景中或通过 `--check-param` 传入的参数会被插件忽略。

通用覆盖机制：场景检查项可用 `options:` 设置参数，CLI 可用 `--check-param <check>.<key>=<value>` 覆盖非时长参数（可重复；值按 int、float、bool、否则 string 解析；字符串列表参数也接受逗号分隔值；map 参数只能在场景 YAML 中设置）。`<check>.duration` 会被拒绝（改用 `--duration`），`<check>.enabled=true|false` 在过滤前开关场景检查项。连通性预检仍在所选检查之前无条件运行，不能通过插件参数关闭。

## 使用示例

内置 `example` 场景（包含 `connectivity` 检查项；场景未包含时 runner 也会自动加入预检）：

```bash
# 仅在本地控制节点上运行预检
snc check --scenario example --only-check connectivity --yes

# 校验 nodes.yaml 并预览预检计划，不建立连接
snc check --scenario example --config nodes.yaml --dry-run

# 完整运行内置 example 场景：预检先执行，任何失败都会中止
snc check --scenario example --config nodes.yaml --yes
```

自定义场景目录 `<dir>/<scenario>/scenario.yaml`：

```yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: preflight-demo
  version: 1.0.0
spec:
  defaultProfile: fast
  profiles:
    fast: { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: connectivity
      plugin: connectivity
      enabled: true
```

```bash
snc check --scenario preflight-demo --scenario-dir <dir> --config nodes.yaml --yes
```

## 注意事项

- 预检不是压力测试，不使用 `--duration`。
- 每次运行所选检查前都会先执行预检，即使使用 `--only-check`；`FAIL` 会中止运行并以 `2` 退出。
- SSH 认证基于密钥；唯一可能的交互式凭据提示是 TTY 上的 sudo 密码。sudo 密码只保留在进程内存中，不会写入 argv、日志、报告或 shell 历史。
- 远端临时目录与分发的二进制会在运行结束时清理。
- 该插件的存在是为了让插件注册表、`snc plugins list` 和场景校验能够识别 `connectivity` 这个名称。
