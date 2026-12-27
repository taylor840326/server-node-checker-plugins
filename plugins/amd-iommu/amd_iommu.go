// Package amdiommu implements the AMD EPYC IOMMU state check.
package amdiommu

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/taylor840326/server-node-checker-plugins/plugins/internal/check"
	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

// Descriptor is the static metadata of the amd-iommu plugin.
var Descriptor = plugin.Descriptor{
	Name:        "amd-iommu",
	Category:    "iommu",
	Version:     "1.0.0",
	Description: "AMD EPYC IOMMU enabled state and iommu=pt check",
	Checks:      []string{"amd-iommu"},
	Defaults: map[plugin.Profile]plugin.ProfileSpec{
		plugin.ProfileFast:    {DefaultDuration: "1m"},
		plugin.ProfileDurable: {DefaultDuration: "5m"},
	},
	Order: 80,
}

// Plugin is the amd-iommu plugin.
type Plugin struct {
	plugin.Base
}

// New returns a new amd-iommu plugin instance.
func New() plugin.Plugin { return &Plugin{Base: plugin.Base{Desc: Descriptor}} }

func init() { plugin.Register(New) }

// Describe renders the planned inspection.
func (p *Plugin) Describe(_ map[string]any, _ time.Duration) string {
	return "/proc/cmdline · /sys/kernel/iommu_groups · /sys/class/iommu"
}

// Collect checks whether the IOMMU is disabled, enabled with iommu=pt, or
// enabled without iommu=pt.
func (p *Plugin) Collect(ctx context.Context, env *plugin.Env) (plugin.Data, error) {
	metrics := map[string]float64{
		"iommu_enabled": 0,
		"iommu_pt":      0,
	}

	cpu, res, err := check.ReadCPUInfoCmd(ctx, env)
	if err != nil {
		msg := "read /proc/cpuinfo failed: " + err.Error()
		return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{check.Skip("iommu_state", "IOMMU state", msg)}, Evidence: msg}, nil
	}
	if res.ExitCode != 0 {
		msg := fmt.Sprintf("read /proc/cpuinfo exited %d: %s", res.ExitCode, check.FirstNonEmpty(res.Stderr))
		return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{check.Skip("iommu_state", "IOMMU state", msg)}, Evidence: msg}, nil
	}
	if !cpu.IsAMD() {
		msg := fmt.Sprintf("non-AMD CPU (%s); AMD IOMMU check skipped", nonEmpty(cpu.ModelName, cpu.VendorID, "unknown"))
		return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{check.Skip("iommu_state", "IOMMU state", msg)}, Evidence: msg}, nil
	}

	cmdlineRes, cmdErr := check.Run(ctx, env, []string{"cat", "/proc/cmdline"}, false)
	cmdline := ""
	if cmdErr == nil && cmdlineRes.ExitCode == 0 {
		cmdline = strings.TrimSpace(cmdlineRes.Stdout)
	}
	tokens := strings.Fields(cmdline)
	flags := map[string]string{}
	for _, t := range tokens {
		if k, v, ok := strings.Cut(t, "="); ok {
			flags[strings.ToLower(k)] = strings.ToLower(v)
		} else {
			flags[strings.ToLower(t)] = "1"
		}
	}
	hasPt := flags["iommu"] == "pt"
	off := flags["iommu"] == "off" || flags["amd_iommu"] == "off"
	onFlag := flags["iommu"] == "on" || flags["iommu"] == "force" || flags["iommu"] == "pt" || flags["amd_iommu"] == "on"

	evidence := []string{
		fmt.Sprintf("cpu: %s", nonEmpty(cpu.ModelName, "unknown")),
		fmt.Sprintf("cmdline: %s", cmdline),
	}
	if cmdErr != nil || cmdlineRes.ExitCode != 0 {
		msg := fmt.Sprintf("cannot read /proc/cmdline: %v %s", cmdErr, check.FirstNonEmpty(cmdlineRes.Stderr))
		return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{check.Skip("iommu_state", "IOMMU state", msg)}, Evidence: strings.Join(append(evidence, msg), "\n")}, nil
	}

	// Probe kernel IOMMU groups/class via sysfs.
	sysRes, sysErr := check.RunShell(ctx, env, `
groups=0
if [ -d /sys/kernel/iommu_groups ]; then
  groups=$(ls -1 /sys/kernel/iommu_groups 2>/dev/null | wc -l | tr -d ' ')
fi
class=0
if [ -d /sys/class/iommu ]; then
  class=$(ls -1 /sys/class/iommu 2>/dev/null | wc -l | tr -d ' ')
fi
printf 'groups=%s\nclass=%s\n' "$groups" "$class"
`, false)
	if sysErr != nil || sysRes.ExitCode != 0 {
		msg := fmt.Sprintf("cannot read IOMMU sysfs: %v %s", sysErr, check.FirstNonEmpty(sysRes.Stderr))
		return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{check.Skip("iommu_state", "IOMMU state", msg)}, Evidence: strings.Join(append(evidence, msg), "\n")}, nil
	}
	groups, class := 0, 0
	for _, l := range check.Lines(sysRes.Stdout) {
		k, v, ok := strings.Cut(l, "=")
		if !ok {
			continue
		}
		n := 0
		fmt.Sscanf(strings.TrimSpace(v), "%d", &n)
		switch k {
		case "groups":
			groups = n
		case "class":
			class = n
		}
	}
	evidence = append(evidence, fmt.Sprintf("iommu_groups=%d iommu_class_entries=%d", groups, class))

	if off {
		metrics["iommu_enabled"] = 0
		metrics["iommu_pt"] = 0
		evidence = append(evidence, "IOMMU disabled by kernel command line (iommu=off/amd_iommu=off)")
		return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{
			check.Pass("iommu_state", "IOMMU disabled", "IOMMU is disabled (kernel command line: iommu=off/amd_iommu=off)"),
		}, Evidence: strings.Join(evidence, "\n")}, nil
	}

	enabled := groups > 0 || class > 0
	if !enabled && onFlag {
		msg := fmt.Sprintf("IOMMU command line flags present (%s) but no active IOMMU groups/class entries were found", cmdline)
		return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{check.Skip("iommu_state", "IOMMU state", msg)}, Evidence: strings.Join(append(evidence, msg), "\n")}, nil
	}
	if !enabled {
		metrics["iommu_enabled"] = 0
		metrics["iommu_pt"] = 0
		evidence = append(evidence, "no active IOMMU groups or class entries; IOMMU treated as disabled")
		return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{
			check.Pass("iommu_state", "IOMMU disabled", "IOMMU is not enabled (no active IOMMU groups)"),
		}, Evidence: strings.Join(evidence, "\n")}, nil
	}

	metrics["iommu_enabled"] = 1
	if hasPt {
		metrics["iommu_pt"] = 1
		return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{
			check.Pass("iommu_state", "IOMMU enabled with iommu=pt", "IOMMU is enabled with iommu=pt"),
		}, Evidence: strings.Join(evidence, "\n")}, nil
	}
	return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{
		check.Warn("iommu_state", "IOMMU enabled with iommu=pt", "IOMMU is enabled but kernel command line has no iommu=pt; add iommu=pt or disable IOMMU for bare-metal HPC performance"),
	}, Evidence: strings.Join(evidence, "\n")}, nil
}

func nonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return "unknown"
}
