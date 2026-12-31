English | [简体中文](README.zh-CN.md)

# example

`example` is a template plugin with no external dependencies. It demonstrates the plugin contract (Descriptor/Collect/Analyze/Judge) by running `uname -s` on the target node and reporting its exit code; its default criteria turns a non-zero exit code into `FAIL`.

## Checks and verdicts

The plugin runs `uname -s` without sudo and reports one metric, `exit_code`, plus the evidence string `uname -s`. It emits no plugin-reported findings (`Data.Findings`); the verdict is evaluated by the criteria engine from the plugin's default rules:

| Metric | Default rule | Rule source | When the rule is unmet |
| --- | --- | --- | --- |
| `exit_code` | `== 0` | plugin default criteria | `FAIL` |

| Verdict | Condition |
| --- | --- |
| `PASS` | `exit_code == 0` (the default rule is matched) |
| `FAIL` | `exit_code != 0` (the default rule is unmet) |
| `WARN` | Not produced by the default rules; possible only if a criteria override adds a `WARN` rule |
| `SKIP` | Not produced by this plugin |
| `ERROR` | A required metric is missing (`missing: error`) or collection fails (for example the `uname -s` command cannot be run) |

Criteria merge precedence is plugin built-in default rules < scenario `criteria-default.yaml` < user `--criteria` files (repeatable, later files win). With no overrides, the verdict is `PASS` for exit code 0 and `FAIL` otherwise.

## Dependencies

This plugin has **no external tool dependencies**: `catalog.yaml` declares no requirements, so `snc deps check` / `snc deps install` add no probe or install steps for it. The plugin binary itself is delivered through the plugin repository (`snc plugins update --yes` / `snc plugins install` flow). It runs `uname -s` without sudo; the runner's normal connectivity preflight still applies to every snc run.

## Options

This plugin reads no options. It does not use `--duration` either (`Describe` always renders `uname -s`).

General override mechanism (handled by snc, not read by this plugin): scenario checks can set `options:` and the CLI can override non-duration parameters with `--check-param <check>.<key>=<value>` (repeatable; values are typed as int, float, bool, otherwise string; list-of-string options also accept comma-separated values; map options can only be set in scenario YAML). `<check>.duration` is rejected (use `--duration`), and `<check>.enabled=true|false` toggles a scenario check item before filtering.

## Usage examples

`example` is **not** referenced by the bundled `example` scenario or any other bundled scenario, so define a custom scenario directory `<dir>/<scenario>/scenario.yaml`:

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
# Preview the plan without connecting to any node
snc check --scenario example-demo --scenario-dir ./scenarios --dry-run

# Run the example check on the local control node
snc check --scenario example-demo --scenario-dir ./scenarios --yes

# Run the check on inventory nodes, or use the scenario file path directly
snc check --scenario example-demo --scenario-dir ./scenarios --config nodes.yaml --yes
```

Scenario name resolution places `--scenario-dir <dir>` first (`<dir>/<name>/scenario.yaml` or `<dir>/<name>.yaml`). The file path form also works: `snc check --scenario ./scenarios/example-demo/scenario.yaml --yes`.

## Notes

- `example` is a template plugin (order 900) for demonstrating the plugin contract; it is not part of the bundled `example` scenario, which only contains `connectivity`, `cpu`, `memory`, and a disabled `iperf2` check.
- It performs one read-only `uname -s` command, needs no external tools, no sudo, and ignores duration.
- Verdicts come from criteria rules, not plugin-reported findings. A non-zero exit code is `FAIL`; a missing metric is `ERROR`.
