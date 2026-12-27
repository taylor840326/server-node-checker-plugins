// Package amdmemory implements the AMD EPYC DIMM-per-socket check.
package amdmemory

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/taylor840326/server-node-checker-plugins/plugins/internal/check"
	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

// Descriptor is the static metadata of the amd-memory plugin.
var Descriptor = plugin.Descriptor{
	Name:        "amd-memory",
	Category:    "memory",
	Version:     "1.0.0",
	Description: "AMD EPYC memory check: DIMM count per socket via dmidecode",
	Checks:      []string{"amd-memory"},
	Requirements: []plugin.Requirement{{
		Name: "dmidecode", MinVersion: "3.0",
		Platforms: []string{"linux/amd64", "linux/arm64"},
		Apt:       "dmidecode", Dnf: "dmidecode",
	}},
	Defaults: map[plugin.Profile]plugin.ProfileSpec{
		plugin.ProfileFast:    {DefaultDuration: "1m"},
		plugin.ProfileDurable: {DefaultDuration: "5m"},
	},
	Order: 60,
}

// Plugin is the amd-memory plugin.
type Plugin struct {
	plugin.Base
}

// New returns a new amd-memory plugin instance.
func New() plugin.Plugin { return &Plugin{Base: plugin.Base{Desc: Descriptor}} }

func init() { plugin.Register(New) }

// Describe renders the planned inspection.
func (p *Plugin) Describe(_ map[string]any, _ time.Duration) string {
	return "dmidecode -t memory · DIMM per socket"
}

type dimm struct {
	Socket      string
	Locator     string
	BankLocator string
	Size        string
	Installed   bool
}

var socketRe = regexp.MustCompile(`(?i)\b(?:node|socket|processor)\s*([0-9]+)\b`)
var socketPrefixRe = regexp.MustCompile(`(?i)\bP([0-9]+)\b`)

func parseDMIMemory(out string) []dimm {
	blocks := strings.Split(out, "\n\n")
	var dimms []dimm
	for _, block := range blocks {
		lines := check.Lines(block)
		if len(lines) == 0 || !strings.EqualFold(lines[0], "Memory Device") {
			continue
		}
		d := dimm{}
		fields := map[string]string{}
		for _, l := range lines[1:] {
			parts := strings.SplitN(l, ":", 2)
			if len(parts) != 2 {
				continue
			}
			k := strings.TrimSpace(parts[0])
			v := strings.TrimSpace(parts[1])
			fields[strings.ToLower(k)] = v
			switch strings.ToLower(k) {
			case "locator":
				d.Locator = v
			case "bank locator":
				d.BankLocator = v
			}
		}
		size := fields["size"]
		d.Size = size
		low := strings.ToLower(size)
		d.Installed = size != "" && !strings.Contains(low, "no module installed") &&
			!strings.Contains(low, "not installed") && !strings.HasPrefix(low, "0 ")
		if !d.Installed {
			continue
		}
		socket := ""
		for _, s := range []string{fields["bank locator"], fields["locator"], fields["device locator"]} {
			if m := socketRe.FindStringSubmatch(s); len(m) == 2 {
				socket = m[1]
				break
			}
			if m := socketPrefixRe.FindStringSubmatch(s); len(m) == 2 {
				socket = m[1]
				break
			}
		}
		if socket == "" {
			socket = "unknown"
		}
		d.Socket = socket
		dimms = append(dimms, d)
	}
	return dimms
}

// Collect reads dmidecode memory devices and checks DIMM count per socket.
func (p *Plugin) Collect(ctx context.Context, env *plugin.Env) (plugin.Data, error) {
	metrics := map[string]float64{}
	minDimm, err := check.IntOption(env.Options, "minDimmPerSocket", 8)
	if err != nil {
		return plugin.Data{}, fmt.Errorf("amd-memory: %w", err)
	}
	if minDimm < 0 {
		return plugin.Data{}, fmt.Errorf("amd-memory: minDimmPerSocket must be >= 0 (got %d)", minDimm)
	}

	cpu, res, err := check.ReadCPUInfoCmd(ctx, env)
	if err != nil {
		msg := "read /proc/cpuinfo failed: " + err.Error()
		return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{check.Error("dimm_per_socket", fmt.Sprintf(">= %d", minDimm), msg)}, Evidence: msg}, nil
	}
	if res.ExitCode != 0 {
		msg := fmt.Sprintf("read /proc/cpuinfo exited %d: %s", res.ExitCode, check.FirstNonEmpty(res.Stderr))
		return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{check.Error("dimm_per_socket", fmt.Sprintf(">= %d", minDimm), msg)}, Evidence: msg}, nil
	}
	if !cpu.IsAMD() {
		msg := fmt.Sprintf("non-AMD CPU (%s); AMD memory check skipped", nonEmpty(cpu.ModelName, cpu.VendorID, "unknown"))
		return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{check.Skip("dimm_per_socket", fmt.Sprintf(">= %d", minDimm), msg)}, Evidence: msg}, nil
	}

	dm, dmErr := check.Run(ctx, env, []string{"dmidecode", "-t", "memory"}, true)
	if dmErr != nil {
		msg := "run dmidecode failed: " + dmErr.Error()
		return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{check.Error("dimm_per_socket", fmt.Sprintf(">= %d", minDimm), msg)}, Evidence: msg}, nil
	}
	if dm.ExitCode != 0 {
		msg := fmt.Sprintf("dmidecode failed (exit %d): %s", dm.ExitCode, check.FirstNonEmpty(dm.Stderr))
		return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{check.Error("dimm_per_socket", fmt.Sprintf(">= %d", minDimm), msg)}, Evidence: msg}, nil
	}
	if !strings.Contains(dm.Stdout, "Memory Device") {
		msg := "dmidecode produced no Memory Device entries"
		return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{check.Error("dimm_per_socket", fmt.Sprintf(">= %d", minDimm), msg)}, Evidence: outTail(dm.Stdout, 12)}, nil
	}

	dimms := parseDMIMemory(dm.Stdout)
	counts := map[string]int{}
	var evidence []string
	for _, d := range dimms {
		counts[d.Socket]++
		label := d.Locator
		if d.BankLocator != "" {
			label += " / " + d.BankLocator
		}
		evidence = append(evidence, fmt.Sprintf("DIMM socket=%s %s size=%s", d.Socket, label, d.Size))
	}
	if len(counts) == 0 {
		counts["unknown"] = 0
		evidence = append(evidence, "no populated DIMMs found")
	}
	sockets := make([]string, 0, len(counts))
	for s := range counts {
		sockets = append(sockets, s)
	}
	sort.Strings(sockets)
	minCount := -1
	total := 0
	findings := make([]plugin.Finding, 0, len(sockets))
	for _, s := range sockets {
		n := counts[s]
		total += n
		if minCount < 0 || n < minCount {
			minCount = n
		}
		expected := fmt.Sprintf(">= %d DIMMs per socket", minDimm)
		msg := fmt.Sprintf("socket %s: %d DIMMs installed", s, n)
		if n < minDimm {
			findings = append(findings, check.NumWarn("dimm_per_socket", float64(n), expected,
				fmt.Sprintf("%s; below minDimmPerSocket=%d", msg, minDimm)))
		} else {
			findings = append(findings, check.NumPass("dimm_per_socket", float64(n), expected, msg))
		}
	}
	if minCount < 0 {
		minCount = 0
	}
	metrics["dimm_per_socket_min"] = float64(minCount)
	metrics["dimm_total"] = float64(total)
	metrics["sockets"] = float64(len(sockets))
	evidence = append([]string{fmt.Sprintf("nodes/sockets=%d dimm_total=%d dimm_per_socket_min=%d", len(sockets), total, minCount)}, evidence...)
	return plugin.Data{Metrics: metrics, Labels: map[string]string{"cpu_model": cpu.ModelName}, Findings: findings, Evidence: strings.Join(evidence, "\n")}, nil
}

func outTail(s string, n int) string {
	lines := check.Lines(s)
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

func nonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return "unknown"
}
