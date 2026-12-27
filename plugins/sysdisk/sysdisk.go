// Package sysdisk implements system-disk checks: identification, capacity,
// root filesystem usage, SMART health and informational metadata.
package sysdisk

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/taylor840326/server-node-checker-plugins/plugins/internal/check"
	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

// Descriptor is the static metadata of the sysdisk plugin.
var Descriptor = plugin.Descriptor{
	Name:        "sysdisk",
	Category:    "storage",
	Version:     "1.0.0",
	Description: "System disk checks: identity, capacity, root filesystem usage and SMART health",
	Checks:      []string{"sysdisk"},
	Requirements: []plugin.Requirement{{
		Name: "smartmontools", MinVersion: "7.0",
		Platforms: []string{"linux/amd64", "linux/arm64"},
		Apt:       "smartmontools", Dnf: "smartmontools",
	}},
	Defaults: map[plugin.Profile]plugin.ProfileSpec{
		plugin.ProfileFast:    {DefaultDuration: "1m"},
		plugin.ProfileDurable: {DefaultDuration: "5m"},
	},
	Order: 90,
}

// Plugin is the sysdisk plugin.
type Plugin struct {
	plugin.Base
}

// New returns a new sysdisk plugin instance.
func New() plugin.Plugin { return &Plugin{Base: plugin.Base{Desc: Descriptor}} }

func init() { plugin.Register(New) }

// Describe renders the planned inspection.
func (p *Plugin) Describe(_ map[string]any, _ time.Duration) string {
	return "findmnt/lsblk · disk capacity · root usage · smartctl -H"
}

func nonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return "unknown"
}

func skipRest(metrics map[string]float64, msg string) plugin.Data {
	metrics["disk_size_gib"] = 0
	return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{
		check.Error("disk_identify", "system disk identified", msg),
		check.Skip("disk_size", "minSizeGiB", "system disk not identified"),
		check.Skip("root_usage", "read-write root filesystem", "system disk not identified"),
		check.Skip("disk_smart", "SMART PASSED", "system disk not identified"),
		check.Skip("disk_info", "record only", "system disk not identified"),
	}, Evidence: msg}
}

// Collect performs the system disk checks.
func (p *Plugin) Collect(ctx context.Context, env *plugin.Env) (plugin.Data, error) {
	deviceOpt := check.StringOption(env.Options, "device", "")
	mountPoint := check.StringOption(env.Options, "mountPoint", "/")
	minSize, err := check.FloatOption(env.Options, "minSizeGiB", 100)
	if err != nil {
		return plugin.Data{}, fmt.Errorf("sysdisk: %w", err)
	}
	warnUsage, err := check.FloatOption(env.Options, "warnUsagePercent", 90)
	if err != nil {
		return plugin.Data{}, fmt.Errorf("sysdisk: %w", err)
	}
	failUsage, err := check.FloatOption(env.Options, "failUsagePercent", 95)
	if err != nil {
		return plugin.Data{}, fmt.Errorf("sysdisk: %w", err)
	}
	if minSize < 0 {
		return plugin.Data{}, fmt.Errorf("sysdisk: minSizeGiB must be >= 0")
	}
	if warnUsage <= 0 || failUsage <= 0 || failUsage > 100 || warnUsage > failUsage {
		return plugin.Data{}, fmt.Errorf("sysdisk: usage thresholds must satisfy 0 < warnUsagePercent <= failUsagePercent <= 100")
	}
	metrics := map[string]float64{"disk_size_gib": 0, "root_usage_percent": 0}
	_, mountExplicit := env.Options["mountPoint"]

	devs, err := check.ListBlockDevices(ctx, env)
	if err != nil {
		return skipRest(metrics, "list block devices failed: "+err.Error()), nil
	}
	var rootDev check.BlockDevice
	if deviceOpt != "" {
		d, ok := check.FindByName(devs, deviceOpt)
		if !ok {
			return skipRest(metrics, fmt.Sprintf("system disk device %q not found", deviceOpt)), nil
		}
		rootDev = d
		if !mountExplicit {
			mountPoint = check.DeviceMountpoint(d)
		}
	} else {
		d, ok := check.FindByMountpoint(devs, mountPoint)
		if !ok {
			src, ferr := check.FindmntSource(ctx, env, mountPoint)
			if ferr == nil && src != "" {
				if d2, ok2 := check.FindByName(devs, src); ok2 {
					d, ok = d2, true
				}
			}
		}
		if !ok {
			return skipRest(metrics, fmt.Sprintf("cannot locate block device for filesystem at %q", mountPoint)), nil
		}
		rootDev = d
	}

	findings := make([]plugin.Finding, 0, 6)
	evidence := []string{}
	findings = append(findings, check.Pass("disk_identify", "system disk identified",
		fmt.Sprintf("root filesystem %s maps to %s (type=%s)", nonEmpty(mountPoint, "-"), nonEmpty(rootDev.Name, rootDev.KName), nonEmpty(rootDev.Type, "-"))))

	disk := rootDev
	if d, ok := check.ParentDisk(devs, rootDev); ok {
		disk = d
	}
	diskPath := nonEmpty(disk.Name, "/dev/"+disk.KName)
	if !strings.HasPrefix(diskPath, "/") {
		diskPath = "/dev/" + diskPath
	}
	sizeGiB := check.GiB(disk.Size)
	if disk.Size <= 0 {
		sizeGiB = check.GiB(rootDev.Size)
	}
	metrics["disk_size_gib"] = check.Round2(sizeGiB)
	if minSize > 0 && sizeGiB < minSize {
		findings = append(findings, check.NumFail("disk_size", check.Round2(sizeGiB), fmt.Sprintf(">= %.0f GiB", minSize),
			fmt.Sprintf("system disk %s capacity %.1f GiB is below minSizeGiB=%.0f", diskPath, sizeGiB, minSize)))
	} else {
		note := "only recorded"
		if minSize > 0 {
			note = fmt.Sprintf(">= %.0f GiB", minSize)
		}
		findings = append(findings, check.NumPass("disk_size", check.Round2(sizeGiB), fmt.Sprintf(">= %.0f GiB", minSize),
			fmt.Sprintf("system disk %s capacity %.1f GiB (%s)", diskPath, sizeGiB, note)))
	}

	if mountPoint == "" {
		findings = append(findings, check.Skip("root_usage", "read-write root filesystem", "no mountpoint for explicit device; usage not checked"))
	} else {
		usage, _, uerr := check.MountUsage(ctx, env, mountPoint)
		if uerr != nil {
			findings = append(findings, check.Error("root_usage", fmt.Sprintf("usage < %.0f%%", warnUsage), "df failed for "+mountPoint+": "+uerr.Error()))
		} else {
			metrics["root_usage_percent"] = float64(usage.UsePercent)
			metrics["root_free_gib"] = check.Round2(check.GiB(usage.AvailBytes))
			ro := rootDev.RO.Bool()
			if opts, oerr := check.MountOptions(ctx, env, mountPoint); oerr == nil {
				for _, o := range strings.Split(opts, ",") {
					if strings.TrimSpace(o) == "ro" {
						ro = true
					}
				}
			}
			switch {
			case ro:
				findings = append(findings, check.Fail("root_usage", fmt.Sprintf("rw and usage < %.0f%%", failUsage),
					fmt.Sprintf("root filesystem %s is mounted read-only (usage %d%%)", mountPoint, usage.UsePercent)))
			case float64(usage.UsePercent) >= failUsage:
				findings = append(findings, check.NumFail("root_usage", float64(usage.UsePercent), fmt.Sprintf("< %.0f%%", failUsage),
					fmt.Sprintf("root filesystem %s usage %d%% >= %.0f%%", mountPoint, usage.UsePercent, failUsage)))
			case float64(usage.UsePercent) >= warnUsage:
				findings = append(findings, check.NumWarn("root_usage", float64(usage.UsePercent), fmt.Sprintf("< %.0f%%", failUsage),
					fmt.Sprintf("root filesystem %s usage %d%% >= %.0f%%", mountPoint, usage.UsePercent, warnUsage)))
			default:
				findings = append(findings, check.NumPass("root_usage", float64(usage.UsePercent), fmt.Sprintf("< %.0f%%", warnUsage),
					fmt.Sprintf("root filesystem %s is rw and usage %d%%", mountPoint, usage.UsePercent)))
			}
			evidence = append(evidence, fmt.Sprintf("root: source=%s mount=%s size=%.1f GiB used=%d%% free=%.1f GiB ro=%v",
				nonEmpty(usage.Filesystem, rootDev.Name), mountPoint, check.GiB(usage.SizeBytes), usage.UsePercent, check.GiB(usage.AvailBytes), ro))
		}
	}

	smartStatus, smartMsg := check.SmartHealth(ctx, env, diskPath)
	switch smartStatus {
	case check.SmartPass:
		findings = append(findings, check.Pass("disk_smart", "SMART PASSED", fmt.Sprintf("smartctl -H %s PASSED: %s", diskPath, smartMsg)))
	case check.SmartFail:
		findings = append(findings, check.Fail("disk_smart", "SMART PASSED", fmt.Sprintf("smartctl -H %s FAILED: %s", diskPath, smartMsg)))
	case check.SmartSkip:
		findings = append(findings, check.Skip("disk_smart", "SMART PASSED", fmt.Sprintf("smartctl -H %s unsupported/skip: %s", diskPath, smartMsg)))
	default:
		findings = append(findings, check.Error("disk_smart", "SMART PASSED", fmt.Sprintf("smartctl -H %s failed: %s", diskPath, smartMsg)))
	}

	meta := fmt.Sprintf("model=%s serial=%s capacity=%.1f GiB type=%s fstype=%s rota=%v logical_sector=%d physical_sector=%d",
		nonEmpty(disk.Model, rootDev.Model), nonEmpty(disk.Serial, rootDev.Serial), sizeGiB,
		nonEmpty(rootDev.Type, "-"), nonEmpty(deref(rootDev.FSType), "-"), disk.ROTA.Bool(), disk.LogSec, disk.PhySec)
	evidence = append([]string{"disk: " + meta}, evidence...)
	findings = append(findings, check.Pass("disk_info", "record only", meta))

	return plugin.Data{Metrics: metrics, Findings: findings, Evidence: strings.Join(evidence, "\n")}, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
