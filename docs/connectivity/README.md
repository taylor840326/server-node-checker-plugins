English | [简体中文](README.zh-CN.md)

# connectivity

`connectivity` is the framework preflight plugin for snc. It reserves the `connectivity` check name (category `preflight`, order 10) and provides a minimal `uname -s` liveness probe; the real preflight is executed by the snc runner before any stress check, which performs SSH access, privilege escalation, binary dispatch with SHA-256 verification, and dependency checks, then fills the connectivity check result itself.

## Checks and verdicts

The plugin descriptor declares the check `connectivity`. When driven by `snc check`, the runner executes the preflight itself (the plugin's `Collect` is not used for the verdict) and aggregates one verdict per node:

| Area | What the runner verifies | Failure handling |
| --- | --- | --- |
| Local/SSH control | Control node runs locally; worker nodes are dialled over SSH with key-based (passwordless) authentication | Node FAIL |
| Sudo / root | Root login is accepted; otherwise `sudo -n true` (passwordless sudo) must succeed. On an interactive terminal a sudo password may be prompted once, verified with `sudo -S -p '' -v` and cached for later `sudo -n` commands | Node FAIL; non-interactive runs fail with a hint to configure NOPASSWD |
| Binary dispatch | The `snc` binary is copied to a per-run directory on each remote node and its SHA-256 is compared with the local binary; runtime-loaded plugin binaries are dispatched per platform | Node FAIL |
| Dependencies | Each enabled check plugin's declared tools are probed on every node. With `--install-deps --yes` missing/outdated tools are installed and re-probed | Node FAIL if still missing or install fails |

Verdict rules:

| Verdict | Condition |
| --- | --- |
| `PASS` | Every node passed all preflight steps |
| `FAIL` | At least one node failed any preflight step |
| `WARN` / `SKIP` / `ERROR` | Not produced as a connectivity check verdict by the preflight aggregator; a missing dependency, SSH failure, failed sudo, failed binary verification or failed install is folded into `FAIL` |

When the connectivity check is `FAIL`, the runner aborts immediately before any stress check and the process exits with code `2` (see the CLI reference for exit codes). No later checks run.

The plugin's own `Collect` (a `uname -s` probe returning `exit_code` and a `kernel` label) is only a minimal liveness probe; the runner drives the complete preflight and does not rely on this result.

## Dependencies

This plugin declares **no external tool dependencies** and has no requirements in `catalog.yaml`, so it contributes no probe items to `snc deps check` / `snc deps install`.

Operational prerequisites for the preflight itself:

- Key-based (passwordless) SSH login to every worker node; the control node executes locally.
- Root or passwordless sudo on every target node; when stdin is an interactive TTY, a sudo password can be entered at the preflight prompt, otherwise `NOPASSWD` must be configured.
- A readable `snc` binary (verified by SHA-256 locally and after dispatch to each remote node).

Nothing needs to be installed for `connectivity`.

## Options

This plugin reads no options. Its duration is fixed at `0` (the check is not duration-driven), and options given in a scenario or through `--check-param` are ignored by the plugin.

General override mechanism: scenario check entries can set `options:` and the CLI can override non-duration parameters with `--check-param <check>.<key>=<value>` (repeatable; values are typed as int, float, bool, otherwise string; list-of-string options also accept comma-separated values; map options can only be set in scenario YAML). `<check>.duration` is rejected (use `--duration`), and `<check>.enabled=true|false` toggles a scenario check before filtering. The connectivity preflight still runs unconditionally before the selected checks; it cannot be disabled with plugin options.

## Usage examples

Bundled `example` scenario (contains a `connectivity` check; the runner also adds preflight automatically when a scenario omits it):

```bash
# Run only the preflight check on the local control node
snc check --scenario example --only-check connectivity --yes

# Validate nodes.yaml and preview the preflight plan without connecting
snc check --scenario example --config nodes.yaml --dry-run

# Full bundled example run: preflight runs first and any failure aborts the run
snc check --scenario example --config nodes.yaml --yes
```

With a custom scenario directory `<dir>/<scenario>/scenario.yaml`:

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

## Notes

- Preflight is not a stress test and does not use `--duration`.
- Preflight runs before every selected-check run, even with `--only-check`; a `FAIL` aborts the run and exits `2`.
- SSH authentication is key-based; the only interactive credential prompt is for sudo on a TTY. Sudo passwords stay in process memory and are never written to argv, logs, reports, or shell history.
- Remote temporary directories and dispatched binaries are cleaned up at the end of the run.
- The plugin exists so the plugin registry, `snc plugins list`, and scenario validation recognize the name `connectivity`.
