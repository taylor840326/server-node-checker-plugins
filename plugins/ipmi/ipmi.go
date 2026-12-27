// Package ipmi implements local-only IPMI checks: BMC accessibility, sensors,
// SEL status, FRU and chassis status (read-only, sudo/local /dev/ipmi*).
package ipmi

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/taylor840326/server-node-checker-plugins/plugins/internal/check"
	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

// Descriptor is the static metadata of the ipmi plugin.
var Descriptor = plugin.Descriptor{
	Name:        "ipmi",
	Category:    "bmc",
	Version:     "1.0.0",
	Description: "Local IPMI checks: BMC access, sensors, SEL, FRU and chassis status",
	Checks:      []string{"ipmi"},
	Requirements: []plugin.Requirement{{
		Name: "ipmitool", MinVersion: "1.8.18",
		Platforms: []string{"linux/amd64", "linux/arm64"},
		Apt:       "ipmitool", Dnf: "ipmitool",
	}},
	Defaults: map[plugin.Profile]plugin.ProfileSpec{
		plugin.ProfileFast:    {DefaultDuration: "1m"},
		plugin.ProfileDurable: {DefaultDuration: "5m"},
	},
	Order: 140,
}

// Plugin is the ipmi plugin.
type Plugin struct {
	plugin.Base
}

// New returns a new ipmi plugin instance.
func New() plugin.Plugin { return &Plugin{Base: plugin.Base{Desc: Descriptor}} }

func init() { plugin.Register(New) }

// Describe renders the planned inspection.
func (p *Plugin) Describe(_ map[string]any, _ time.Duration) string {
	return "ipmitool mc info · sdr elist · sel info/list · fru print · chassis status"
}

var (
	entriesRe  = regexp.MustCompile(`(?i)\bEntries\s*:\s*(\d+)`)
	percentRe  = regexp.MustCompile(`(?i)\bPercent Used\s*:\s*(\d+)`)
	overflowRe = regexp.MustCompile(`(?i)\bOverflow\s*:\s*(\S+)`)
	firmwareRe = regexp.MustCompile(`(?im)^\s*Firmware Revision\s*:\s*(.+)$`)
	manufactRe = regexp.MustCompile(`(?im)^\s*Manufacturer Name\s*:\s*(.+)$`)
)

func looksNoDevice(out string) bool {
	low := strings.ToLower(out)
	for _, p := range []string{
		"could not open device", "no such file or directory", "no such device",
		"no ipmi", "not supported", "iphmi", "interface not supported",
		"no ipmi device", "device not found",
	} {
		if strings.Contains(low, p) {
			return true
		}
	}
	return false
}

func looksPermission(out string) bool {
	low := strings.ToLower(out)
	return strings.Contains(low, "permission denied") || strings.Contains(low, "operation not permitted") ||
		strings.Contains(low, "insufficient privilege") || strings.Contains(low, "requested privilege")
}

func allSkipped(metrics map[string]float64, msg string) plugin.Data {
	metrics["ipmi_available"] = 0
	return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{
		check.Skip("bmc_info", "BMC accessible", msg),
		check.Skip("sensors", "sensor status", msg),
		check.Skip("sel", "SEL status", msg),
		check.Skip("fru", "FRU readable", msg),
		check.Skip("chassis", "chassis status", msg),
	}, Evidence: msg}
}

func bmcError(metrics map[string]float64, msg string) plugin.Data {
	metrics["ipmi_available"] = 0
	return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{
		check.Error("bmc_info", "BMC accessible", msg),
		check.Skip("sensors", "sensor status", "BMC inaccessible"),
		check.Skip("sel", "SEL status", "BMC inaccessible"),
		check.Skip("fru", "FRU readable", "BMC inaccessible"),
		check.Skip("chassis", "chassis status", "BMC inaccessible"),
	}, Evidence: msg}
}

func outOf(resText, stderr string) string {
	out := strings.TrimSpace(resText)
	if out == "" {
		out = strings.TrimSpace(stderr)
	}
	return out
}

// Collect performs the local IPMI checks.
func (p *Plugin) Collect(ctx context.Context, env *plugin.Env) (plugin.Data, error) {
	metrics := map[string]float64{
		"ipmi_available": 0, "sensor_nc": 0, "sensor_cr": 0, "sensor_nr": 0,
		"sel_entries": 0, "sel_overflow": 0, "sel_critical": 0,
	}
	evidence := []string{}
	findings := []plugin.Finding{}

	// IPMI-1 BMC info / mc info.
	mcRes, mcErr := check.Run(ctx, env, []string{"ipmitool", "mc", "info"}, true)
	mcOut := outOf(mcRes.Stdout, mcRes.Stderr)
	if mcErr != nil {
		if check.IsNotFound(mcRes) {
			return bmcError(metrics, "ipmitool not found; cannot access BMC"), nil
		}
		return bmcError(metrics, "run ipmitool mc info failed: "+mcErr.Error()), nil
	}
	if mcRes.ExitCode != 0 {
		switch {
		case looksPermission(mcOut):
			return bmcError(metrics, "ipmitool mc info permission/privilege error: "+firstLine(mcOut)), nil
		case looksNoDevice(mcOut):
			return allSkipped(metrics, "no local IPMI device or platform unsupported: "+firstLine(mcOut)), nil
		default:
			return bmcError(metrics, fmt.Sprintf("ipmitool mc info exited %d: %s", mcRes.ExitCode, firstLine(mcOut))), nil
		}
	}
	metrics["ipmi_available"] = 1
	vendor, firmware := "", ""
	if m := manufactRe.FindStringSubmatch(mcOut); len(m) == 2 {
		vendor = strings.TrimSpace(m[1])
	}
	if m := firmwareRe.FindStringSubmatch(mcOut); len(m) == 2 {
		firmware = strings.TrimSpace(m[1])
	}
	findings = append(findings, check.Pass("bmc_info", "BMC accessible",
		fmt.Sprintf("IPMI BMC accessible: manufacturer=%s firmware=%s", nonEmpty(vendor), nonEmpty(firmware))))
	evidence = append(evidence, "mc info: "+summarizeLines(mcOut, 12))

	// IPMI-2 sensors: sdr elist.
	sdrRes, sdrErr := check.Run(ctx, env, []string{"ipmitool", "sdr", "elist"}, true)
	if sdrErr != nil || (sdrRes.ExitCode != 0 && check.IsNotFound(sdrRes)) {
		findings = append(findings, check.Error("sensors", "sensor status", "ipmitool sdr elist failed to execute"))
	} else if sdrRes.ExitCode != 0 {
		so := outOf(sdrRes.Stdout, sdrRes.Stderr)
		if looksPermission(so) {
			findings = append(findings, check.Error("sensors", "sensor status", "ipmitool sdr elist permission error: "+firstLine(so)))
		} else if looksNoDevice(so) || strings.Contains(strings.ToLower(so), "no sensor") || strings.Contains(strings.ToLower(so), "not found") {
			findings = append(findings, check.Skip("sensors", "sensor status", "no sensors/unsupported: "+firstLine(so)))
		} else {
			findings = append(findings, check.Error("sensors", "sensor status", fmt.Sprintf("ipmitool sdr elist exited %d: %s", sdrRes.ExitCode, firstLine(so))))
		}
	} else {
		okCount, nc, cr, nr := 0, 0, 0, 0
		var bad []string
		for _, l := range check.Lines(sdrRes.Stdout) {
			if strings.HasPrefix(strings.ToLower(l), "sensor") {
				continue
			}
			fields := strings.Split(l, "|")
			if len(fields) < 3 {
				continue
			}
			status := ""
			for _, f := range fields {
				f = strings.ToLower(strings.TrimSpace(f))
				switch f {
				case "ok", "nc", "cr", "nr", "ns", "unk":
					status = f
				}
				if status != "" {
					break
				}
			}
			if status == "" {
				continue
			}
			switch status {
			case "ok":
				okCount++
			case "nc":
				nc++
				bad = append(bad, strings.TrimSpace(fields[0])+"=nc")
			case "cr":
				cr++
				bad = append(bad, strings.TrimSpace(fields[0])+"=cr")
			case "nr":
				nr++
				bad = append(bad, strings.TrimSpace(fields[0])+"=nr")
			default:
				bad = append(bad, strings.TrimSpace(fields[0])+"="+status)
			}
		}
		metrics["sensor_nc"] = float64(nc)
		metrics["sensor_cr"] = float64(cr)
		metrics["sensor_nr"] = float64(nr)
		if okCount+nc+cr+nr == 0 && len(bad) == 0 {
			findings = append(findings, check.Skip("sensors", "sensor status", "no sensor data returned by ipmitool sdr elist"))
		} else {
			msg := fmt.Sprintf("sensors: ok=%d nc=%d cr=%d nr=%d", okCount, nc, cr, nr)
			if len(bad) > 0 {
				msg += "; " + strings.Join(bad, ", ")
			}
			switch {
			case cr > 0 || nr > 0:
				findings = append(findings, check.Fail("sensors", "all sensors ok", msg))
			case nc > 0:
				findings = append(findings, check.Warn("sensors", "all sensors ok", msg))
			default:
				findings = append(findings, check.Pass("sensors", "all sensors ok", msg))
			}
		}
		if bad != nil {
			evidence = append(evidence, "sdr elist: "+strings.Join(bad, "; "))
		}
	}

	// IPMI-3 SEL: sel info + optional sel list.
	selInfo, selInfoErr := check.Run(ctx, env, []string{"ipmitool", "sel", "info"}, true)
	if selInfoErr != nil || check.IsNotFound(selInfo) {
		if selInfoErr != nil {
			findings = append(findings, check.Error("sel", "SEL readable", "ipmitool sel info failed to execute: "+selInfoErr.Error()))
		} else {
			findings = append(findings, check.Error("sel", "SEL readable", "ipmitool not found"))
		}
	} else if selInfo.ExitCode != 0 {
		so := outOf(selInfo.Stdout, selInfo.Stderr)
		if looksPermission(so) {
			findings = append(findings, check.Error("sel", "SEL readable", "ipmitool sel info permission error: "+firstLine(so)))
		} else if looksNoDevice(so) || strings.Contains(strings.ToLower(so), "no entries") || strings.Contains(strings.ToLower(so), "not supported") {
			findings = append(findings, check.Skip("sel", "SEL readable", "SEL unavailable/empty: "+firstLine(so)))
		} else {
			findings = append(findings, check.Skip("sel", "SEL readable", fmt.Sprintf("ipmitool sel info failed (exit %d): %s", selInfo.ExitCode, firstLine(so))))
		}
	} else {
		info := selInfo.Stdout
		entries := 0
		if m := entriesRe.FindStringSubmatch(info); len(m) == 2 {
			entries, _ = strconv.Atoi(m[1])
		}
		percent := -1
		if m := percentRe.FindStringSubmatch(info); len(m) == 2 {
			percent, _ = strconv.Atoi(m[1])
		}
		overflow := false
		if m := overflowRe.FindStringSubmatch(info); len(m) == 2 {
			v := strings.ToLower(m[1])
			overflow = v == "true" || v == "yes" || v == "1"
		}
		lowInfo := strings.ToLower(info)
		if percent >= 100 || strings.Contains(lowInfo, "sel is full") || strings.Contains(lowInfo, "sel full") {
			overflow = true
		}
		metrics["sel_entries"] = float64(entries)
		if overflow {
			metrics["sel_overflow"] = 1
		}
		selListRes, selListErr := check.Run(ctx, env, []string{"ipmitool", "sel", "list"}, true)
		critical := 0
		var criticalEvents []string
		listNote := ""
		if selListErr != nil || selListRes.ExitCode != 0 {
			lo := outOf(selListRes.Stdout, selListRes.Stderr)
			if strings.Contains(strings.ToLower(lo), "no entries") {
				// empty SEL list is normal
			} else {
				listNote = "sel list unavailable: " + firstLine(lo)
				if selListErr != nil {
					listNote = "sel list failed to execute: " + selListErr.Error()
				}
			}
		} else {
			for _, l := range check.Lines(selListRes.Stdout) {
				low := strings.ToLower(l)
				if strings.Contains(low, "no entries") || strings.HasPrefix(low, "sel ") {
					continue
				}
				if (strings.Contains(low, "critical") && !strings.Contains(low, "non-critical")) ||
					strings.Contains(low, "non-recoverable") || strings.Contains(low, "nonrecoverable") ||
					strings.Contains(low, "fatal") || strings.Contains(low, "unrecoverable") {
					critical++
					if len(criticalEvents) < 8 {
						criticalEvents = append(criticalEvents, l)
					}
				}
			}
		}
		metrics["sel_critical"] = float64(critical)
		msg := fmt.Sprintf("SEL entries=%d overflow=%v critical/non-recoverable=%d", entries, overflow, critical)
		if listNote != "" {
			msg += "; " + listNote
		}
		if len(criticalEvents) > 0 {
			msg += "; " + strings.Join(criticalEvents, " | ")
		}
		switch {
		case overflow || critical > 0:
			findings = append(findings, check.Warn("sel", "SEL not full/overflow and no critical events", msg))
		default:
			findings = append(findings, check.Pass("sel", "SEL not full/overflow and no critical events", msg))
		}
		evidence = append(evidence, "sel info: "+summarizeLines(info, 8))
	}

	// IPMI-4 FRU (evidence only, never affects verdict).
	fruRes, fruErr := check.Run(ctx, env, []string{"ipmitool", "fru", "print"}, true)
	if fruErr == nil && fruRes.ExitCode == 0 && strings.TrimSpace(fruRes.Stdout) != "" {
		findings = append(findings, check.Pass("fru", "record only", "FRU printed; see evidence"))
		evidence = append(evidence, "fru: "+summarizeLines(fruRes.Stdout, 20))
	} else {
		findings = append(findings, check.Skip("fru", "record only", "FRU unavailable/empty (recorded only)"))
	}

	// IPMI-5 chassis status (evidence only).
	chRes, chErr := check.Run(ctx, env, []string{"ipmitool", "chassis", "status"}, true)
	if chErr == nil && chRes.ExitCode == 0 && strings.TrimSpace(chRes.Stdout) != "" {
		findings = append(findings, check.Pass("chassis", "record only", "chassis status printed; see evidence"))
		evidence = append(evidence, "chassis: "+summarizeLines(chRes.Stdout, 20))
	} else {
		findings = append(findings, check.Skip("chassis", "record only", "chassis status unavailable (recorded only)"))
	}

	return plugin.Data{Metrics: metrics, Findings: findings, Evidence: strings.Join(evidence, "\n")}, nil
}

func firstLine(s string) string {
	if l := check.FirstNonEmpty(s); l != "" {
		return l
	}
	return "no output"
}

func summarizeLines(s string, max int) string {
	lines := check.Lines(s)
	if len(lines) > max {
		lines = lines[:max]
	}
	return strings.Join(lines, "; ")
}

func nonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return "unknown"
}
