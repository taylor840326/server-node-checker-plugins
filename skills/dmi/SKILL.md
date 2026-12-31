---
name: dmi
description: "Read-only DMI/SMBIOS check: server manufacturer, model, production date and age · DMI/SMBIOS 只读检查：服务器厂商、型号、生产日期与机龄"
---

# dmi

## English

### When to use

Use this skill to verify server **manufacturer and model** against expectations (e.g. confirming the right hardware model in a delivery check) or to estimate **server age** from DMI/OEM strings (with optional IPMI FRU fallback). The plugin is standalone and not part of any bundled scenario.

### Prerequisites and dependencies

- `dmidecode >= 3.0` (apt/dnf `dmidecode`; `linux/amd64`, `linux/arm64`) — declared in `catalog.yaml` / `manifest.json`; runs without sudo.
- Optional (not declared, no sudo): `ipmitool` — only consulted as a fallback for the production date via `ipmitool fru print`; absence/failure is ignored.
- Fetch with `snc plugins update --yes`; check with `snc deps check --scenario <scenario> --scenario-dir <dir>`; install with `--install-deps --yes` or `snc deps install --scenario <scenario> --scenario-dir <dir> --yes` (or manually `sudo apt-get install -y dmidecode` / `sudo dnf install -y dmidecode`).

### Options

| Option | Type | Default | Range / allowed values |
| --- | --- | --- | --- |
| `expectedManufacturer` | string | `""` (no expectation) | Any string; case-insensitive equals/contains match against `system-manufacturer` |
| `expectedModel` | string | `""` (no expectation) | Any string; case-insensitive equals/contains match against `system-product-name` |
| `warnYears` | int | `3` | `>= 0`, `<= failYears`; age `>` this → WARN |
| `failYears` | int | `5` | `>= warnYears`; age `>` this → FAIL |

All options are CLI-friendly scalars: set under scenario YAML `spec.checks[].options:` or override with `--check-param <check>.<key>=<value>`, where `<check>` is the check entry's `name`. `--check-param <check>.enabled=true|false` toggles the check for the run.

### Usage

```yaml
# ~/snc-scenarios/storage-baseline/scenario.yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: storage-baseline
  version: 1.0.0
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
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --yes --only-check dmi \
  --install-deps --check-param dmi.expectedManufacturer=HPE --check-param dmi.expectedModel=ProLiant \
  --check-param dmi.warnYears=4 --check-param dmi.failYears=6
```

### Reading verdicts

- `dmi_manufacturer` / `dmi_model`: PASS = readable non-placeholder value matching the expectation (if set); WARN = placeholder/empty value or mismatch with expectation; ERROR = `dmidecode` failed or exited non-zero.
- `production_date`: PASS = date found and age `<= warnYears`; WARN = date not found in DMI/OEM/FRU, date in the future (`> now + 24h`), or age `> warnYears`; FAIL = age `> failYears`. Placeholder detection (`To be filled by O.E.M.`, `Default string`, `None`, etc.) is case-insensitive.
- Date sources: `dmidecode -t 1`, `dmidecode -t 11`, optional `ipmitool fru print`; formats include `YYYY-MM-DD`, `M/D/YYYY`, `YYYY年M月D日`, `YYYYMMDD`, and textual month names. Metrics: `dmi_manufacturer_ok`, `dmi_model_ok`, `production_date_valid`, `production_age_years`.

Detailed docs: [README.md](../../plugins/dmi/README.md) · [README.zh-CN.md](../../plugins/dmi/README.zh-CN.md)

## 中文

### 何时使用

用于按期望校验服务器**厂商与型号**（例如交付验收时确认硬件型号是否正确），或依据 DMI/OEM 字符串估算**服务器机龄**（可选 IPMI FRU 回退）。该插件是独立插件，不属于任何内置场景。

### 前置条件与依赖

- `dmidecode >= 3.0`（apt/dnf 包名 `dmidecode`；`linux/amd64`、`linux/arm64`）——声明于 `catalog.yaml` / `manifest.json`；不使用 sudo。
- 可选（未声明、不使用 sudo）：`ipmitool`——仅在通过 `ipmitool fru print` 回退获取生产日期时使用；缺失或失败会被忽略。
- 用 `snc plugins update --yes` 拉取；用 `snc deps check --scenario <scenario> --scenario-dir <dir>` 检查；用 `--install-deps --yes` 或 `snc deps install --scenario <scenario> --scenario-dir <dir> --yes` 安装（或手动 `sudo apt-get install -y dmidecode` / `sudo dnf install -y dmidecode`）。

### 参数

| 参数 | 类型 | 默认值 | 范围 / 允许值 |
| --- | --- | --- | --- |
| `expectedManufacturer` | string | `""`（无期望值） | 任意字符串；与 `system-manufacturer` 做大小写不敏感的相等/包含匹配 |
| `expectedModel` | string | `""`（无期望值） | 任意字符串；与 `system-product-name` 做大小写不敏感的相等/包含匹配 |
| `warnYears` | int | `3` | `>= 0`，`<= failYears`；机龄 `>` 该值 → WARN |
| `failYears` | int | `5` | `>= warnYears`；机龄 `>` 该值 → FAIL |

所有参数都是适合 CLI 覆盖的标量：可在场景 YAML 的 `spec.checks[].options:` 中设置，或用 `--check-param <check>.<key>=<value>` 覆盖，`<check>` 为检查条目的 `name`。`--check-param <check>.enabled=true|false` 可在本轮运行中启用/禁用该检查。

### 使用示例

```yaml
# ~/snc-scenarios/storage-baseline/scenario.yaml
apiVersion: snc/v1
kind: Scenario
metadata:
  name: storage-baseline
  version: 1.0.0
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
snc check --scenario storage-baseline --scenario-dir ~/snc-scenarios --yes --only-check dmi \
  --install-deps --check-param dmi.expectedManufacturer=HPE --check-param dmi.expectedModel=ProLiant \
  --check-param dmi.warnYears=4 --check-param dmi.failYears=6
```

### 如何解读判定

- `dmi_manufacturer` / `dmi_model`：PASS = 可读且非占位符，并匹配期望值（若设置）；WARN = 占位符/空值，或不匹配期望值；ERROR = `dmidecode` 失败或非零退出。
- `production_date`：PASS = 找到日期且机龄 `<= warnYears`；WARN = 在 DMI/OEM/FRU 中未找到日期、日期在未来（`> now + 24h`），或机龄 `> warnYears`；FAIL = 机龄 `> failYears`。占位符判定（`To be filled by O.E.M.`、`Default string`、`None` 等）大小写不敏感。
- 日期来源：`dmidecode -t 1`、`dmidecode -t 11`、可选的 `ipmitool fru print`；格式包括 `YYYY-MM-DD`、`M/D/YYYY`、`YYYY年M月D日`、`YYYYMMDD` 以及文本月份。指标：`dmi_manufacturer_ok`、`dmi_model_ok`、`production_date_valid`、`production_age_years`。

详细文档：[README.md](../../plugins/dmi/README.md) · [README.zh-CN.md](../../plugins/dmi/README.zh-CN.md)
