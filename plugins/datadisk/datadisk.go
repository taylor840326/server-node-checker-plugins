// Package datadisk implements data-disk discovery, capacity, mount/usage and
// SMART health checks. It never runs performance or write tests.
package datadisk

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/taylor840326/server-node-checker-plugins/plugins/internal/check"
	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

// Descriptor is the static metadata of the datadisk plugin.
var Descriptor = plugin.Descriptor{
	Name:        "datadisk",
	Category:    "storage",
	Version:     "1.1.0",
	Description: "Data disk checks: literal/regex discovery, cross-node count consistency, capacity, mount and usage, SMART health",
	Checks:      []string{"datadisk"},
	Requirements: []plugin.Requirement{{
		Name: "smartmontools", MinVersion: "7.0",
		Platforms: []string{"linux/amd64", "linux/arm64"},
		Apt:       "smartmontools", Dnf: "smartmontools",
	}},
	Defaults: map[plugin.Profile]plugin.ProfileSpec{
		plugin.ProfileFast:    {DefaultDuration: "1m"},
		plugin.ProfileDurable: {DefaultDuration: "5m"},
	},
	Order: 100,
}

// Plugin is the datadisk plugin.
type Plugin struct {
	plugin.Base
}

// New returns a new datadisk plugin instance.
func New() plugin.Plugin { return &Plugin{Base: plugin.Base{Desc: Descriptor}} }

func init() { plugin.Register(New) }

// Describe renders the planned inspection.
func (p *Plugin) Describe(_ map[string]any, _ time.Duration) string {
	return "lsblk/data disks (names/regex) · count consistency · capacity · mount usage · smartctl -H"
}

type diskEntry struct {
	Disk   check.BlockDevice
	Path   string
	Mounts []string
}

func pathOf(d check.BlockDevice) string {
	name := d.Name
	if name == "" {
		name = d.KName
	}
	if name == "" {
		return ""
	}
	if !strings.HasPrefix(name, "/") {
		name = "/dev/" + name
	}
	return name
}

func isVirtualDisk(d check.BlockDevice) bool {
	base := strings.TrimPrefix(pathOf(d), "/dev/")
	for _, p := range []string{"loop", "ram", "zram", "nbd", "sr", "fd", "md"} {
		if strings.HasPrefix(base, p) {
			return true
		}
	}
	return d.Type != "disk"
}

func dataMounts(disk check.BlockDevice) []string {
	seen := map[string]bool{}
	var out []string
	for _, mp := range check.FindMountpointsUnder(disk) {
		mp = strings.TrimSpace(mp)
		if mp == "" || mp == "/" || mp == "[SWAP]" || mp == "swap" {
			continue
		}
		if !seen[mp] {
			seen[mp] = true
			out = append(out, mp)
		}
	}
	sort.Strings(out)
	return out
}

func swapOnly(disk check.BlockDevice) bool {
	foundSwap := false
	for _, d := range append([]check.BlockDevice{disk}, check.FlattenDevices(disk.Children)...) {
		if d.FSType != nil && strings.EqualFold(strings.TrimSpace(*d.FSType), "swap") {
			foundSwap = true
		}
	}
	if !foundSwap {
		return false
	}
	return len(dataMounts(disk)) == 0
}

// Collect discovers data disks and performs the DAT checks.
func (p *Plugin) Collect(ctx context.Context, env *plugin.Env) (plugin.Data, error) {
	devicesOpt, err := check.StringsOption(env.Options, "devices", nil)
	if err != nil {
		return plugin.Data{}, fmt.Errorf("datadisk: %w", err)
	}
	mountPointsOpt, err := check.StringsOption(env.Options, "mountPoints", nil)
	if err != nil {
		return plugin.Data{}, fmt.Errorf("datadisk: %w", err)
	}
	minCount, err := check.IntOption(env.Options, "minCount", 0)
	if err != nil {
		return plugin.Data{}, fmt.Errorf("datadisk: %w", err)
	}
	minSize, err := check.FloatOption(env.Options, "minSizeGiB", 0)
	if err != nil {
		return plugin.Data{}, fmt.Errorf("datadisk: %w", err)
	}
	warnUsage, err := check.FloatOption(env.Options, "warnUsagePercent", 90)
	if err != nil {
		return plugin.Data{}, fmt.Errorf("datadisk: %w", err)
	}
	failUsage, err := check.FloatOption(env.Options, "failUsagePercent", 95)
	if err != nil {
		return plugin.Data{}, fmt.Errorf("datadisk: %w", err)
	}
	if minCount < 0 || minSize < 0 {
		return plugin.Data{}, fmt.Errorf("datadisk: minCount and minSizeGiB must be >= 0")
	}
	if warnUsage <= 0 || failUsage <= 0 || failUsage > 100 || warnUsage > failUsage {
		return plugin.Data{}, fmt.Errorf("datadisk: usage thresholds must satisfy 0 < warnUsagePercent <= failUsagePercent <= 100")
	}
	devicePatterns, err := compileDevicePatterns(devicesOpt)
	if err != nil {
		return plugin.Data{}, fmt.Errorf("datadisk: invalid devices pattern: %w", err)
	}

	metrics := map[string]float64{"data_disks": 0, "data_smart_failed": 0, "data_usage_max_percent": 0}
	devs, err := check.ListBlockDevices(ctx, env)
	if err != nil {
		msg := "list block devices failed: " + err.Error()
		return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{
			check.Error("data_discovery", "data disks discovered", msg),
			check.Skip("data_size", "minSizeGiB", "data disks not discovered"),
			check.Skip("data_usage", "data filesystems healthy", "data disks not discovered"),
			check.Skip("data_smart", "SMART PASSED", "data disks not discovered"),
		}, Evidence: msg}, nil
	}

	rootDiskName := ""
	if d, ok := check.FindByMountpoint(devs, "/"); ok {
		if pd, ok2 := check.ParentDisk(devs, d); ok2 {
			rootDiskName = pathOf(pd)
		}
	}
	explicit := len(devicesOpt) > 0 || len(mountPointsOpt) > 0
	entries := map[string]*diskEntry{}
	missingDevices := []string{}
	missingPatterns := []string{}
	missingMounts := []string{}
	consistency := []plugin.ConsistencyRule{{Metric: "data_disks", Label: "data disk count"}}

	addEntry := func(d check.BlockDevice) *diskEntry {
		pd, ok := check.ParentDisk(devs, d)
		if !ok {
			pd = d
		}
		path := pathOf(pd)
		e, ok := entries[path]
		if !ok {
			e = &diskEntry{Disk: pd, Path: path}
			entries[path] = e
		}
		return e
	}
	addMount := func(e *diskEntry, mp string) {
		mp = strings.TrimSpace(mp)
		if mp == "" || mp == "/" || mp == "[SWAP]" || mp == "swap" {
			return
		}
		for _, m := range e.Mounts {
			if m == mp {
				return
			}
		}
		e.Mounts = append(e.Mounts, mp)
	}

	if explicit {
		regexCandidates := regexCandidateDisks(devs, rootDiskName)
		addMatchedDevice := func(d check.BlockDevice) {
			e := addEntry(d)
			if mp := check.DeviceMountpoint(d); mp != "" {
				addMount(e, mp)
			} else if d.Type == "disk" {
				for _, mp := range dataMounts(d) {
					addMount(e, mp)
				}
			}
		}
		for i, rawSpec := range devicesOpt {
			spec := strings.TrimSpace(rawSpec)
			// Preserve the existing literal semantics first (full path,
			// kernel name or bare name). A literal entry therefore never
			// expands as a regex. Only an entry with no literal match is
			// evaluated as an anchored regex pattern.
			matched := matchLiteralDevices(devs, spec)
			if len(matched) > 0 {
				for _, d := range matched {
					addMatchedDevice(d)
				}
				continue
			}
			matched = matchPatternDevices(regexCandidates, devicePatterns[i])
			if len(matched) > 0 {
				for _, d := range matched {
					addMatchedDevice(d)
				}
				continue
			}
			if isRegexSpec(spec) {
				missingPatterns = append(missingPatterns, spec)
			} else {
				missingDevices = append(missingDevices, spec)
			}
		}
		for _, mp := range mountPointsOpt {
			d, ok := check.FindByMountpoint(devs, mp)
			if !ok {
				missingMounts = append(missingMounts, mp)
				continue
			}
			e := addEntry(d)
			addMount(e, mp)
		}
	} else {
		for _, d := range devs {
			if isVirtualDisk(d) || swapOnly(d) {
				continue
			}
			if rootDiskName != "" && pathOf(d) == rootDiskName {
				continue
			}
			e := &diskEntry{Disk: d, Path: pathOf(d), Mounts: dataMounts(d)}
			entries[e.Path] = e
		}
	}

	paths := make([]string, 0, len(entries))
	for p := range entries {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		sort.Strings(entries[p].Mounts)
	}
	metrics["data_disks"] = float64(len(paths))
	findings := []plugin.Finding{}

	discoveryMsg := fmt.Sprintf("discovered %d data disk(s)", len(paths))
	if len(missingDevices) > 0 {
		discoveryMsg += "; explicit devices not found: " + strings.Join(missingDevices, ", ")
	}
	if len(missingPatterns) > 0 {
		discoveryMsg += "; explicit device patterns matched nothing: " + strings.Join(missingPatterns, ", ")
	}
	if len(missingMounts) > 0 {
		discoveryMsg += "; explicit mountpoints not found: " + strings.Join(missingMounts, ", ")
	}
	switch {
	case len(missingDevices) > 0 || len(missingPatterns) > 0:
		findings = append(findings, check.Fail("data_discovery", fmt.Sprintf(">= %d data disks, all explicit targets exist", minCount), discoveryMsg))
	case !explicit && len(paths) == 0:
		findings = append(findings, check.Skip("data_discovery", "non-system data disks discovered", "no non-system physical data disk discovered"))
	case minCount > 0 && len(paths) < minCount:
		findings = append(findings, check.Fail("data_discovery", fmt.Sprintf(">= %d data disks", minCount), discoveryMsg))
	case len(paths) == 0 && !explicit:
		findings = append(findings, check.Skip("data_discovery", "non-system data disks discovered", discoveryMsg))
	default:
		findings = append(findings, check.Pass("data_discovery", fmt.Sprintf(">= %d data disks", minCount), discoveryMsg))
	}
	if len(missingMounts) > 0 {
		findings = append(findings, check.Fail("data_usage", "expected mountpoints present", "explicit mountpoints not found: "+strings.Join(missingMounts, ", ")))
	}

	if len(paths) == 0 {
		for _, metric := range []string{"data_size", "data_usage", "data_smart"} {
			findings = append(findings, check.Skip(metric, "data disk check", "no data disks discovered"))
		}
		return plugin.Data{Metrics: metrics, Findings: findings, Evidence: discoveryMsg, Consistency: consistency}, nil
	}

	evidence := []string{discoveryMsg}
	smartFailed := 0
	maxUsage := 0
	mountChecked := 0
	for _, p := range paths {
		e := entries[p]
		d := e.Disk
		sizeGiB := check.GiB(d.Size)
		sizeMsg := fmt.Sprintf("%s: model=%s serial=%s capacity=%.1f GiB type=%s fstype=%s rota=%v logical_sector=%d physical_sector=%d mounts=%s",
			p, nonEmpty(d.Model), nonEmpty(d.Serial), sizeGiB, nonEmpty(d.Type), fstypeOf(d), d.ROTA.Bool(), d.LogSec, d.PhySec, nonEmpty(strings.Join(e.Mounts, ",")))
		evidence = append(evidence, sizeMsg)

		if minSize > 0 && sizeGiB < minSize {
			findings = append(findings, check.NumFail("data_size", check.Round2(sizeGiB), fmt.Sprintf(">= %.0f GiB", minSize),
				fmt.Sprintf("data disk %s capacity %.1f GiB is below minSizeGiB=%.0f", p, sizeGiB, minSize)))
		} else {
			note := "only recorded"
			if minSize > 0 {
				note = fmt.Sprintf(">= %.0f GiB", minSize)
			}
			findings = append(findings, check.NumPass("data_size", check.Round2(sizeGiB), fmt.Sprintf(">= %.0f GiB", minSize),
				fmt.Sprintf("data disk %s capacity %.1f GiB (%s)", p, sizeGiB, note)))
		}

		for _, mp := range e.Mounts {
			mountChecked++
			usage, _, uerr := check.MountUsage(ctx, env, mp)
			if uerr != nil {
				findings = append(findings, check.Error("data_usage", fmt.Sprintf("usage < %.0f%%", warnUsage),
					fmt.Sprintf("data filesystem %s on %s: df failed: %v", mp, p, uerr)))
				continue
			}
			if usage.UsePercent > maxUsage {
				maxUsage = usage.UsePercent
			}
			ro := false
			if opts, oerr := check.MountOptions(ctx, env, mp); oerr == nil {
				for _, o := range strings.Split(opts, ",") {
					if strings.TrimSpace(o) == "ro" {
						ro = true
					}
				}
			}
			ev := fmt.Sprintf("mount %s on %s: filesystem=%s usage=%d%% free=%.1f GiB ro=%v", mp, p, nonEmpty(usage.Filesystem), usage.UsePercent, check.GiB(usage.AvailBytes), ro)
			evidence = append(evidence, ev)
			switch {
			case ro:
				findings = append(findings, check.Fail("data_usage", "rw and usage below thresholds",
					fmt.Sprintf("data filesystem %s on %s is mounted read-only (usage %d%%)", mp, p, usage.UsePercent)))
			case float64(usage.UsePercent) >= failUsage:
				findings = append(findings, check.NumFail("data_usage", float64(usage.UsePercent), fmt.Sprintf("< %.0f%%", failUsage),
					fmt.Sprintf("data filesystem %s on %s usage %d%% >= %.0f%%", mp, p, usage.UsePercent, failUsage)))
			case float64(usage.UsePercent) >= warnUsage:
				findings = append(findings, check.NumWarn("data_usage", float64(usage.UsePercent), fmt.Sprintf("< %.0f%%", failUsage),
					fmt.Sprintf("data filesystem %s on %s usage %d%% >= %.0f%%", mp, p, usage.UsePercent, warnUsage)))
			default:
				findings = append(findings, check.NumPass("data_usage", float64(usage.UsePercent), fmt.Sprintf("< %.0f%%", warnUsage),
					fmt.Sprintf("data filesystem %s on %s usage %d%%", mp, p, usage.UsePercent)))
			}
		}

		smartStatus, smartMsg := check.SmartHealth(ctx, env, p)
		switch smartStatus {
		case check.SmartPass:
			findings = append(findings, check.Pass("data_smart", "SMART PASSED", fmt.Sprintf("smartctl -H %s PASSED: %s", p, smartMsg)))
		case check.SmartFail:
			smartFailed++
			findings = append(findings, check.Fail("data_smart", "SMART PASSED", fmt.Sprintf("smartctl -H %s FAILED: %s", p, smartMsg)))
		case check.SmartSkip:
			findings = append(findings, check.Skip("data_smart", "SMART PASSED", fmt.Sprintf("smartctl -H %s unsupported/skip: %s", p, smartMsg)))
		default:
			findings = append(findings, check.Skip("data_smart", "SMART PASSED", fmt.Sprintf("smartctl -H %s unreadable: %s", p, smartMsg)))
		}
	}
	if mountChecked == 0 {
		findings = append(findings, check.Skip("data_usage", "data filesystems mounted", "no mounted data filesystem (raw disk only; capacity and SMART checked)"))
	}
	metrics["data_smart_failed"] = float64(smartFailed)
	metrics["data_usage_max_percent"] = float64(maxUsage)
	return plugin.Data{Metrics: metrics, Findings: findings, Evidence: strings.Join(evidence, "\n"), Consistency: consistency}, nil
}

func nonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return "unknown"
}

func fstypeOf(d check.BlockDevice) string {
	if d.FSType == nil || strings.TrimSpace(*d.FSType) == "" {
		return "-"
	}
	return strings.TrimSpace(*d.FSType)
}
