// Package amdcpu implements AMD EPYC CPU tuning checks (platform, x2APIC,
// SMT and cpufreq governor).
package amdcpu

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/taylor840326/server-node-checker-plugins/plugins/internal/check"
	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

// Descriptor is the static metadata of the amd-cpu plugin.
var Descriptor = plugin.Descriptor{
	Name:        "amd-cpu",
	Category:    "platform",
	Version:     "1.0.0",
	Description: "AMD EPYC CPU platform, x2APIC, SMT and cpufreq governor check",
	Checks:      []string{"amd-cpu"},
	Defaults: map[plugin.Profile]plugin.ProfileSpec{
		plugin.ProfileFast:    {DefaultDuration: "1m"},
		plugin.ProfileDurable: {DefaultDuration: "5m"},
	},
	Order: 50,
}

// Plugin is the amd-cpu plugin.
type Plugin struct {
	plugin.Base
}

// New returns a new amd-cpu plugin instance.
func New() plugin.Plugin { return &Plugin{Base: plugin.Base{Desc: Descriptor}} }

func init() { plugin.Register(New) }

// Describe renders the planned inspection.
func (p *Plugin) Describe(_ map[string]any, _ time.Duration) string {
	return "/proc/cpuinfo · cpufreq · x2APIC · SMT"
}

func skipFindings(msg string, metrics map[string]float64) []plugin.Finding {
	metrics["cpu_platform_rome"] = 0
	metrics["x2apic"] = 0
	metrics["smt_enabled"] = 0
	metrics["governor_performance"] = 0
	return []plugin.Finding{
		check.Skip("cpu_platform", "EPYC Rome", msg),
		check.Skip("x2apic", "x2apic flag enabled", msg),
		check.Skip("smt", "SMT disabled", msg),
		check.Skip("governor", "performance", msg),
	}
}

// Collect checks the CPU platform, x2APIC flag, SMT state and cpufreq governor.
func (p *Plugin) Collect(ctx context.Context, env *plugin.Env) (plugin.Data, error) {
	metrics := map[string]float64{}
	labels := map[string]string{}

	cpuProfile := check.StringOption(env.Options, "cpuProfile", "epyc-rome")
	if cpuProfile != "epyc-rome" {
		return plugin.Data{}, fmt.Errorf("amd-cpu: unsupported cpuProfile %q (supported: epyc-rome)", cpuProfile)
	}
	expectedSmt := strings.ToLower(check.StringOption(env.Options, "expectedSmt", "disabled"))
	switch expectedSmt {
	case "disabled", "enabled", "any":
	default:
		return plugin.Data{}, fmt.Errorf("amd-cpu: expectedSmt must be disabled, enabled or any (got %q)", expectedSmt)
	}
	expectedGovernor := check.StringOption(env.Options, "expectedGovernor", "performance")
	skipControl, err := check.BoolOption(env.Options, "skipControl", false)
	if err != nil {
		return plugin.Data{}, fmt.Errorf("amd-cpu: %w", err)
	}
	if skipControl && env.IsControl {
		fs := skipFindings("control node skipped (skipControl=true)", metrics)
		return plugin.Data{Metrics: metrics, Findings: fs, Evidence: "skipControl=true: control node skipped"}, nil
	}

	cpu, res, err := check.ReadCPUInfoCmd(ctx, env)
	if err != nil {
		msg := "read /proc/cpuinfo failed: " + err.Error()
		metrics["cpu_platform_rome"] = 0
		metrics["x2apic"] = 0
		metrics["smt_enabled"] = 0
		metrics["governor_performance"] = 0
		return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{
			check.Error("cpu_platform", "EPYC Rome", msg),
			check.Skip("x2apic", "x2apic flag enabled", "cpu info unavailable"),
			check.Skip("smt", "SMT disabled", "cpu info unavailable"),
			check.Skip("governor", "performance", "cpu info unavailable"),
		}, Evidence: msg}, nil
	}
	if res.ExitCode != 0 {
		msg := fmt.Sprintf("read /proc/cpuinfo exited %d: %s", res.ExitCode, check.FirstNonEmpty(res.Stderr))
		return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{
			check.Error("cpu_platform", "EPYC Rome", msg),
			check.Skip("x2apic", "x2apic flag enabled", "cpu info unavailable"),
			check.Skip("smt", "SMT disabled", "cpu info unavailable"),
			check.Skip("governor", "performance", "cpu info unavailable"),
		}, Evidence: msg}, nil
	}

	labels["cpu_model"] = cpu.ModelName
	labels["cpu_vendor"] = cpu.VendorID
	evidence := []string{
		fmt.Sprintf("vendor: %s", cpu.VendorID),
		fmt.Sprintf("model: %s", cpu.ModelName),
		fmt.Sprintf("cpu family: %d model: %d", cpu.Family, cpu.Model),
	}

	if !cpu.IsAMD() {
		msg := fmt.Sprintf("non-AMD CPU (%s); AMD EPYC checks skipped", nonEmpty(cpu.ModelName, cpu.VendorID, "unknown"))
		fs := skipFindings(msg, metrics)
		evidence = append(evidence, msg)
		return plugin.Data{Metrics: metrics, Labels: labels, Findings: fs, Evidence: strings.Join(evidence, "\n")}, nil
	}

	findings := make([]plugin.Finding, 0, 4)
	if cpu.IsRome() {
		metrics["cpu_platform_rome"] = 1
		findings = append(findings, check.Pass("cpu_platform", "EPYC Rome",
			fmt.Sprintf("CPU platform recognized: %s (AMD EPYC Rome)", cpu.ModelName)))
		evidence = append(evidence, "platform: EPYC Rome")
	} else {
		metrics["cpu_platform_rome"] = 0
		findings = append(findings, check.Warn("cpu_platform", "EPYC Rome",
			fmt.Sprintf("AMD CPU %s is not EPYC Rome (cpuProfile=epyc-rome)", nonEmpty(cpu.ModelName, "unknown"))))
		evidence = append(evidence, "platform: other AMD CPU")
	}

	if cpu.Flags["x2apic"] {
		metrics["x2apic"] = 1
		findings = append(findings, check.Pass("x2apic", "x2apic flag enabled", "x2APIC enabled (cpu flag x2apic present)"))
		evidence = append(evidence, "x2apic: enabled")
	} else {
		metrics["x2apic"] = 0
		findings = append(findings, check.Warn("x2apic", "x2apic flag enabled", "x2APIC not enabled (cpu flag x2apic missing); enable x2APIC in BIOS"))
		evidence = append(evidence, "x2apic: disabled")
	}

	// SMT state: prefer the kernel sysfs interface, fall back to topology.
	smtRes, smtErr := check.RunShell(ctx, env, `cat /sys/devices/system/cpu/smt/active 2>/dev/null || cat /sys/devices/system/cpu/smt/control 2>/dev/null`, false)
	smtState := "unknown"
	smtEnabled := 0
	if smtErr == nil && smtRes.ExitCode == 0 {
		raw := strings.ToLower(strings.TrimSpace(smtRes.Stdout))
		switch raw {
		case "0", "off", "forceoff":
			smtState, smtEnabled = "disabled", 0
		case "1", "on":
			smtState, smtEnabled = "enabled", 1
		case "notsupported":
			smtState, smtEnabled = "disabled", 0
		}
	}
	if smtState == "unknown" {
		// Fallback: a cpu0 thread siblings list with more than one cpu means SMT
		// is enabled; a single-cpu list or missing topology is inconclusive.
		topo, topoErr := check.RunShell(ctx, env, `cat /sys/devices/system/cpu/cpu0/topology/thread_siblings_list 2>/dev/null`, false)
		if topoErr == nil && topo.ExitCode == 0 {
			list := strings.TrimSpace(topo.Stdout)
			if list != "" {
				if strings.ContainsAny(list, ",-") {
					smtState, smtEnabled = "enabled", 1
				} else {
					smtState, smtEnabled = "disabled", 0
				}
			}
		}
	}
	metrics["smt_enabled"] = float64(smtEnabled)
	if smtState == "unknown" {
		findings = append(findings, check.Skip("smt", "SMT "+expectedSmt, "SMT state unavailable from /sys/devices/system/cpu/smt or CPU topology"))
		evidence = append(evidence, "smt: unknown")
	} else {
		evidence = append(evidence, "smt: "+smtState)
		switch expectedSmt {
		case "any":
			findings = append(findings, check.Pass("smt", "any", fmt.Sprintf("SMT is %s (expected any)", smtState)))
		case "disabled":
			if smtState == "disabled" {
				findings = append(findings, check.Pass("smt", "SMT disabled", "SMT disabled"))
			} else {
				findings = append(findings, check.Warn("smt", "SMT disabled", "SMT enabled; disable SMT for HPC/InfiniBand tuning"))
			}
		case "enabled":
			if smtState == "enabled" {
				findings = append(findings, check.Pass("smt", "SMT enabled", "SMT enabled"))
			} else {
				findings = append(findings, check.Warn("smt", "SMT enabled", "SMT disabled; expected enabled"))
			}
		}
	}

	govRes, govErr := check.RunShell(ctx, env, `for f in /sys/devices/system/cpu/cpu*/cpufreq/scaling_governor; do [ -r "$f" ] && cat "$f"; done`, false)
	governors := []string{}
	if govErr == nil && govRes.ExitCode == 0 {
		set := map[string]bool{}
		for _, l := range check.Lines(govRes.Stdout) {
			if !set[strings.ToLower(l)] {
				set[strings.ToLower(l)] = true
				governors = append(governors, strings.ToLower(l))
			}
		}
		sort.Strings(governors)
	}
	if len(governors) == 0 {
		metrics["governor_performance"] = 0
		findings = append(findings, check.Skip("governor", expectedGovernor, "cpufreq interface unavailable; cannot read scaling_governor"))
		evidence = append(evidence, "governor: unavailable")
	} else {
		evidence = append(evidence, "governor: "+strings.Join(governors, ","))
		allExpected := true
		for _, g := range governors {
			if !strings.EqualFold(g, expectedGovernor) {
				allExpected = false
			}
		}
		if allExpected {
			metrics["governor_performance"] = 1
			findings = append(findings, check.Pass("governor", expectedGovernor, fmt.Sprintf("CPU freq governor: %s", strings.Join(governors, ","))))
		} else {
			metrics["governor_performance"] = 0
			findings = append(findings, check.Warn("governor", expectedGovernor,
				fmt.Sprintf("CPU freq governor is %s; expected %s", strings.Join(governors, ","), expectedGovernor)))
		}
	}

	return plugin.Data{Metrics: metrics, Labels: labels, Findings: findings, Evidence: strings.Join(evidence, "\n")}, nil
}

func nonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return "unknown"
}
