[English](README.md) | 简体中文

# dmi

`dmi` 插件（类别 `hardware`，版本 `1.0.0`）通过只读命令从 SMBIOS/DMI 数据检查服务器身份与机龄：使用 `dmidecode -s system-manufacturer` 读取厂商，使用 `dmidecode -s system-product-name` 读取型号，并从 `dmidecode -t 1`（System Information）、`dmidecode -t 11`（OEM Strings）以及可选的 `ipmitool fru print` 回退中尽力解析生产日期。插件会校验期望的厂商/型号，并计算服务器机龄。它是独立插件，未在任何内置场景中启用。

## 检查项与判定

检查名为 `dmi`（插件 `dmi`）。结果按以下指标名报告。

| 子检查（指标） | PASS | WARN | FAIL | SKIP | ERROR |
| --- | --- | --- | --- | --- | --- |
| `dmi_manufacturer` | `dmidecode -s system-manufacturer` 成功，值非空且不是占位符，并匹配 `expectedManufacturer`（若已设置）。 | 命令成功，但值为空/占位符（白牌/虚拟硬件上常见），或不匹配 `expectedManufacturer`。 | — | — | `dmidecode` 无法执行，或查询 `system-manufacturer` 时非零退出。 |
| `dmi_model` | `dmidecode -s system-product-name` 成功，值非空且不是占位符，并匹配 `expectedModel`（若已设置）。 | 命令成功，但值为空/占位符，或不匹配 `expectedModel`。 | — | — | `dmidecode` 无法执行，或查询 `system-product-name` 时非零退出。 |
| `production_date` | 解析到生产日期，且机龄 `<= warnYears`（且不在未来）。 | 在 DMI Type 1 / Type 11 OEM 字符串 / IPMI FRU 中找不到可解析日期；或解析出的日期在未来（`> now + 24h`）；或机龄 `> warnYears`（且 `<= failYears`）。 | 解析出的日期机龄 `> failYears`。 | — | — |

细节：

- **占位符判定**（去除首尾空白后大小写不敏感）：值为空，或等于/包含以下任一字符串：`to be filled by o.e.m.`、`to be filled by oem`、`default string`、`unknown`、`not specified`、`system manufacturer`、`system product name`、`none`、`n/a`、`not available`、`not present`、`empty`、`oem`。
- **期望值匹配**：`expectedManufacturer` / `expectedModel` 会去除首尾空白；为空时任何非占位符值都匹配。匹配为大小写不敏感，实际值等于或包含期望字符串即匹配。
- **生产日期来源**：按顺序从 `dmidecode -t 1` 与 `dmidecode -t 11` 收集候选（命令出错或输出为空会被忽略）：
  - Type 1 中任何带 `:` 且标签包含 `mfg`、`manufactur`、`production`、`build date`、`produce date` 或 `date code` 的行贡献 `:` 后的文本；这些带标签的行优先尝试。
  - Type 1 中键为 `SKU Number`、`Version`，或以 `String ` 开头的行贡献其值。
  - Type 11（OEM 字符串）只贡献包含上述关键字的带标签行。
  - 若 DMI 未给出日期，则尝试 `ipmitool fru print` 输出中包含 `Mfg Date`、`Manufactur` 或 `Production Date` 的行（取 `:` 后的值；无冒号时取整行）。`ipmitool` 是可选项，未声明为依赖，失败会被忽略。
- **可识别的日期格式**：`YYYY-MM-DD` / `YYYY/M/D` / `YYYY.M.D`；`M/D/YYYY`（月/日为 1–2 位，年为 4 位）；`YYYY年M月D日`；`YYYYMMDD`（以 `20` 开头的 8 位数字）；以及文本月份格式 `Mon Jan 2 15:04:05 2006`、`Mon Jan _2 15:04:05 2006`、`Jan 2 2006`、`Jan _2 2006`。无效日历日期会被拒绝。
- **机龄计算**：`age = now(UTC) - production_date(00:00 UTC)` 的小时数除以 `24 * 365.25`；指标 `production_age_years` 保留 2 位小数。判定顺序：未来（晚于 `now + 24h`）→ WARN；`age > failYears` → FAIL；`age > warnYears` → WARN；否则 PASS。恰好等于 `warnYears`/`failYears` 不会升级到下一档。
- 指标：`dmi_manufacturer_ok`（PASS 为 `1`，WARN 为 `0`；ERROR 时不设置）、`dmi_model_ok`（同上）、`production_date_valid`（`1`/`0`）、`production_age_years`（找到日期时）。标签：`manufacturer`、`model`（读取成功时）、`production_date`（格式 `YYYY-MM-DD`，找到日期时）。

## 依赖

| 工具 | 最低版本 | apt 包名 | dnf 包名 | 平台 | 用途 |
| --- | --- | --- | --- | --- | --- |
| `dmidecode` | `3.0` | `dmidecode` | `dmidecode` | `linux/amd64`、`linux/arm64` | `dmi_manufacturer`、`dmi_model`，以及从 Type 1 / Type 11 解析生产日期（不使用 sudo） |

- `catalog.yaml` 与 `manifest.json` 只声明了 `dmidecode >= 3.0`（使用 `--version` 探测版本）。
- `ipmitool` 仅作为生产日期的**可选**回退，未声明为依赖，且不使用 sudo；缺失或失败时 `production_date` 只依赖 DMI/OEM 数据。
- 拉取/更新插件二进制：`snc plugins update --yes`。
- 检查依赖：`snc deps check --scenario <scenario> --scenario-dir <dir> [--config nodes.yaml]`。
- 自动安装：`snc deps install --scenario <scenario> --scenario-dir <dir> --yes`，或在 `snc check` 中加 `--install-deps --yes`（需要同时给 `--yes`）。
- 手动安装：`sudo apt-get install -y dmidecode`（Debian/Ubuntu）或 `sudo dnf install -y dmidecode`（RHEL/Fedora/Rocky 系；按 manifest 不需要 EPEL）。
- 本插件的命令不使用 sudo；`dmidecode` 直接以非特权方式执行（非交互节点仍需满足 snc 常规的 connectivity/sudo 预检）。

## 参数

| 参数 | 类型 | 默认值 | 允许值 / 范围 | 说明 |
| --- | --- | --- | --- | --- |
| `expectedManufacturer` | string | `""`（无期望值） | 任意字符串。 | 非空时，`system-manufacturer` 必须等于或包含它（大小写不敏感），否则 `dmi_manufacturer` WARN。 |
| `expectedModel` | string | `""`（无期望值） | 任意字符串。 | 非空时，`system-product-name` 必须等于或包含它（大小写不敏感），否则 `dmi_model` WARN。 |
| `warnYears` | int | `3` | `>= 0`，且 `<= failYears` | 服务器机龄（年）严格大于该值 → `production_date` WARN（未先触发 FAIL 时）。 |
| `failYears` | int | `5` | `>= warnYears` | 服务器机龄（年）严格大于该值 → `production_date` FAIL。 |

- 所有参数都是适合 CLI 覆盖的标量：可在场景 YAML 的 `spec.checks[].options:` 中设置，或用 `--check-param <check>.<key>=<value>` 覆盖；`<check>` 是场景中该检查条目的 `name`（若写成 `name: dmi`，则用 `dmi`）。
- `--check-param` 的值依次按 int、float、bool 解析，否则按 string 处理。`--check-param <check>.enabled=true|false` 在本轮运行中启用/禁用该场景检查（由 `snc` 处理，不是插件参数）。
- 校验：`warnYears < 0`、`failYears < warnYears`（或非整数值）→ 插件返回参数错误 `require 0 <= warnYears <= failYears`。

## 使用示例

该插件是独立插件，不属于任何内置场景，需要在自定义场景目录的 `<dir>/<scenario>/scenario.yaml` 中加入 `dmi` 条目。

```yaml
# ~/snc-scenarios/storage-baseline/scenario.yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: storage-baseline
  version: 1.0.0
  description: Custom storage node inspection
  minSncVersion: v0.6.0
spec:
  defaultProfile: fast
  profiles:
    fast:    { defaultDuration: 1m }
    durable: { defaultDuration: 5m }
  checks:
    - name: dmi
      plugin: dmi
      enabled: true
      options:
        expectedManufacturer: Dell Inc.
        expectedModel: PowerEdge
        warnYears: 3
        failYears: 5
```

```bash
# 1. 检查依赖并在本地运行
snc plugins update --yes
snc deps check --scenario storage-baseline --scenario-dir ~/snc-scenarios
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --yes --only-check dmi

# 2. 远程节点：缺失时安装 dmidecode，并收紧机龄阈值
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --config nodes.yaml --yes \
  --only-check dmi --install-deps \
  --check-param dmi.expectedManufacturer="HPE" \
  --check-param dmi.expectedModel=ProLiant \
  --check-param dmi.warnYears=4 --check-param dmi.failYears=6
```

## 注意事项

- 只读：仅执行 `dmidecode` 查询（及可选的 `ipmitool fru print`）；不修改 BIOS/BMC/固件设置，也不写入任何内容。
- 占位符或通用 DMI 字符串在白牌、OEM 和虚拟机上很常见；插件在 `dmi_manufacturer` / `dmi_model` 上将其判为 WARN（不是 FAIL）。
- `dmidecode` 需要可读的 SMBIOS/DMI 表；没有该表的系统（部分虚拟机/容器或受限环境）中厂商/型号为 ERROR，`production_date` 为 WARN。
- 生产日期属于尽力获取：许多厂商不在 Type 1/Type 11 OEM 字符串或 IPMI FRU 中暴露生产日期，因此缺失日期给出 WARN（`production date readable`）而非 FAIL。FRU 回退依赖已安装且可访问的 `ipmitool`，并且不使用 sudo。
- `warnYears` / `failYears` 是严格比较（`>`）；恰好等于阈值的日期不会升级。未来日期（超过当前时间 24 小时以上）判 WARN。
- 服务器机龄使用当前 UTC 时间、每年按 365.25 天计算；指标保留两位小数。
- `dmi` 是一次性快照；描述符/目录声明的默认时长为 `fast=1m` / `durable=5m`。
- 由于 `dmidecode` 直接以非 sudo 方式运行，请确保节点的 `dmidecode` 能读取 SMBIOS（典型环境下内核暴露的 `/sys/firmware/dmi/tables` 可读）；失败会在厂商/型号子检查上产生 ERROR。
