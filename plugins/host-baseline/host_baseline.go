// Package hostbaseline implements basic host checks: OS/kernel/arch, time
// synchronization, hugepages, swap, optional sysctl baseline and host info.
package hostbaseline

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/taylor840326/server-node-checker-plugins/plugins/internal/check"
	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

// Descriptor is the static metadata of the host-baseline plugin.
var Descriptor = plugin.Descriptor{
	Name:        "host-baseline",
	Category:    "system",
	Version:     "1.0.0",
	Description: "Host baseline checks: OS/kernel, time sync, hugepages, swap and optional sysctls",
	Checks:      []string{"host-baseline"},
	Defaults: map[plugin.Profile]plugin.ProfileSpec{
		plugin.ProfileFast:    {DefaultDuration: "1m"},
		plugin.ProfileDurable: {DefaultDuration: "5m"},
	},
	Order: 110,
}

// Plugin is the host-baseline plugin.
type Plugin struct {
	plugin.Base
}

// New returns a new host-baseline plugin instance.
func New() plugin.Plugin { return &Plugin{Base: plugin.Base{Desc: Descriptor}} }

func init() { plugin.Register(New) }

// Describe renders the planned inspection.
func (p *Plugin) Describe(_ map[string]any, _ time.Duration) string {
	return "os-release · kernel · time sync · hugepages · swap · optional sysctls"
}

type osRelease struct {
	ID         string
	Name       string
	VersionID  string
	IDLike     []string
	PrettyName string
}

func parseOSRelease(out string) osRelease {
	o := osRelease{}
	for _, l := range check.Lines(out) {
		if strings.HasPrefix(l, "#") {
			continue
		}
		kv := strings.SplitN(l, "=", 2)
		if len(kv) != 2 {
			continue
		}
		k := strings.TrimSpace(kv[0])
		v := strings.Trim(strings.TrimSpace(kv[1]), `"'`)
		switch k {
		case "ID":
			o.ID = v
		case "NAME":
			o.Name = v
		case "VERSION_ID":
			o.VersionID = v
		case "ID_LIKE":
			o.IDLike = strings.Fields(v)
		case "PRETTY_NAME":
			o.PrettyName = v
		}
	}
	return o
}

func (o osRelease) display() string {
	if o.PrettyName != "" {
		return o.PrettyName
	}
	if o.Name != "" {
		return o.Name
	}
	return o.ID
}

func (o osRelease) matches(supported []string) bool {
	if len(supported) == 0 {
		return true
	}
	candidates := []string{o.ID, o.Name, o.ID + " " + o.VersionID, o.ID + "=" + o.VersionID, o.PrettyName}
	candidates = append(candidates, o.IDLike...)
	for _, want := range supported {
		want = strings.TrimSpace(want)
		if want == "" {
			continue
		}
		wl := strings.ToLower(want)
		for _, c := range candidates {
			c = strings.ToLower(strings.TrimSpace(c))
			if c == "" {
				continue
			}
			if c == wl || strings.Contains(c, wl) {
				return true
			}
		}
	}
	return false
}

func parseVersionParts(s string) []int {
	// Keep the leading numeric components, e.g. "5.15.0-91-generic" -> 5,15,0.
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return r == '.' || r == '-' || r == '_' || r == '+'
	})
	parts := make([]int, 0, len(fields))
	for _, f := range fields {
		digits := ""
		for _, r := range f {
			if r >= '0' && r <= '9' {
				digits += string(r)
			} else {
				break
			}
		}
		if digits == "" {
			break
		}
		n, err := strconv.Atoi(digits)
		if err != nil {
			break
		}
		parts = append(parts, n)
	}
	return parts
}

func compareVersions(a, b []int) int {
	n := len(a)
	if len(b) > n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		av, bv := 0, 0
		if i < len(a) {
			av = a[i]
		}
		if i < len(b) {
			bv = b[i]
		}
		if av < bv {
			return -1
		}
		if av > bv {
			return 1
		}
	}
	return 0
}

func parseMeminfo(out string) map[string]int64 {
	m := map[string]int64{}
	for _, l := range check.Lines(out) {
		parts := strings.SplitN(l, ":", 2)
		if len(parts) != 2 {
			continue
		}
		fields := strings.Fields(parts[1])
		if len(fields) == 0 {
			continue
		}
		n, err := strconv.ParseInt(fields[0], 10, 64)
		if err != nil {
			continue
		}
		m[strings.TrimSpace(parts[0])] = n
	}
	return m
}

func parseSwapEnabled(out string) bool {
	for _, l := range check.Lines(out) {
		low := strings.ToLower(l)
		if strings.HasPrefix(low, "filename") || strings.HasPrefix(low, "filename\t") {
			continue
		}
		if strings.HasPrefix(low, "filename ") {
			continue
		}
		fields := strings.Fields(l)
		if len(fields) >= 4 {
			return true
		}
	}
	return false
}

// timeSyncState returns one of synced/unsynced/missing plus detail.
func timeSyncState(ctx context.Context, env *plugin.Env) (string, string) {
	// systemd timedatectl (new and old output forms).
	if res, err := check.Run(ctx, env, []string{"timedatectl", "show", "-p", "NTPSynchronized", "--value"}, false); err == nil && res.ExitCode == 0 {
		v := strings.ToLower(strings.TrimSpace(res.Stdout))
		if v == "yes" || v == "true" {
			return "synced", "timedatectl NTPSynchronized=" + v
		}
		if v == "no" || v == "false" {
			svc, se := check.Run(ctx, env, []string{"timedatectl", "show", "-p", "NTP", "--value"}, false)
			if se == nil && svc.ExitCode == 0 {
				ntp := strings.ToLower(strings.TrimSpace(svc.Stdout))
				if ntp == "yes" || ntp == "true" || ntp == "active" || ntp == "enabled" {
					return "unsynced", "timedatectl NTPSynchronized=no, NTP service enabled"
				}
				return "missing", "timedatectl NTPSynchronized=no, NTP service not enabled"
			}
			return "unsynced", "timedatectl NTPSynchronized=no (service state unknown)"
		}
	}
	if res, err := check.Run(ctx, env, []string{"timedatectl", "status"}, false); err == nil && res.ExitCode == 0 {
		synced, service := "", ""
		for _, l := range check.Lines(res.Stdout) {
			kv := strings.SplitN(l, ":", 2)
			if len(kv) != 2 {
				continue
			}
			k := strings.ToLower(strings.TrimSpace(kv[0]))
			v := strings.ToLower(strings.TrimSpace(kv[1]))
			if k == "system clock synchronized" {
				synced = v
			}
			if k == "ntp service" {
				service = v
			}
		}
		if synced == "yes" {
			return "synced", "timedatectl status: System clock synchronized: yes"
		}
		if synced == "no" && (service == "active" || service == "enabled") {
			return "unsynced", "timedatectl status: System clock synchronized: no, NTP service " + service
		}
		if synced == "no" {
			return "missing", "timedatectl status: System clock synchronized: no, NTP service " + service
		}
	}
	// chronyc tracking.
	if res, err := check.Run(ctx, env, []string{"chronyc", "tracking"}, false); err == nil && res.ExitCode == 0 {
		low := strings.ToLower(res.Stdout)
		if strings.Contains(low, "leap status") && strings.Contains(low, "normal") {
			return "synced", "chronyc tracking: Leap status Normal"
		}
		if strings.Contains(low, "not synchronised") || strings.Contains(low, "not synchronized") {
			return "unsynced", "chronyc tracking: Leap status Not synchronised"
		}
		return "missing", "chronyc tracking returned an undetectable synchronization state"
	}
	// A time service may be running even if status tools are absent.
	for _, svc := range []string{"chronyd", "chrony", "systemd-timesyncd", "ntpd", "ntp"} {
		res, err := check.Run(ctx, env, []string{"systemctl", "is-active", svc}, false)
		if err == nil && res.ExitCode == 0 && strings.TrimSpace(res.Stdout) == "active" {
			return "missing", fmt.Sprintf("time service %s is active but synchronization state cannot be detected", svc)
		}
	}
	return "missing", "no time synchronization service or status tool detected"
}

// Collect performs the host baseline checks.
func (p *Plugin) Collect(ctx context.Context, env *plugin.Env) (plugin.Data, error) {
	supportedOs, err := check.StringsOption(env.Options, "supportedOs", nil)
	if err != nil {
		return plugin.Data{}, fmt.Errorf("host-baseline: %w", err)
	}
	minKernel := check.StringOption(env.Options, "minKernelVersion", "")
	minHuge, err := check.IntOption(env.Options, "minHugePages", 0)
	if err != nil {
		return plugin.Data{}, fmt.Errorf("host-baseline: %w", err)
	}
	if minHuge < 0 {
		return plugin.Data{}, fmt.Errorf("host-baseline: minHugePages must be >= 0")
	}
	expectedSwap := strings.ToLower(check.StringOption(env.Options, "expectedSwap", "any"))
	switch expectedSwap {
	case "any", "disabled", "enabled":
	default:
		return plugin.Data{}, fmt.Errorf("host-baseline: expectedSwap must be any, disabled or enabled (got %q)", expectedSwap)
	}
	requireTimeSync, err := check.BoolOption(env.Options, "requireTimeSync", true)
	if err != nil {
		return plugin.Data{}, fmt.Errorf("host-baseline: %w", err)
	}
	sysctls := check.MapOption(env.Options, "sysctls")
	metrics := map[string]float64{"hugepages_total": 0, "swap_enabled": 0, "sysctl_mismatches": 0, "time_sync": 0}
	evidence := []string{}
	findings := []plugin.Finding{}

	// HB-1 OS / kernel / architecture; HB-6 host info.
	osRes, osErr := check.Run(ctx, env, []string{"cat", "/etc/os-release"}, false)
	osInfo := osRelease{}
	osOK := osErr == nil && osRes.ExitCode == 0
	if osOK {
		osInfo = parseOSRelease(osRes.Stdout)
	}
	kernel := ""
	if res, err := check.Run(ctx, env, []string{"uname", "-r"}, false); err == nil && res.ExitCode == 0 {
		kernel = strings.TrimSpace(res.Stdout)
	}
	arch := ""
	if res, err := check.Run(ctx, env, []string{"uname", "-m"}, false); err == nil && res.ExitCode == 0 {
		arch = strings.TrimSpace(res.Stdout)
	}
	hostname := ""
	if res, err := check.Run(ctx, env, []string{"hostname"}, false); err == nil && res.ExitCode == 0 {
		hostname = strings.TrimSpace(res.Stdout)
	}
	evidence = append(evidence, fmt.Sprintf("host: hostname=%s os=%s id=%s version=%s kernel=%s arch=%s",
		nonEmpty(hostname), nonEmpty(osInfo.display()), nonEmpty(osInfo.ID), nonEmpty(osInfo.VersionID), nonEmpty(kernel), nonEmpty(arch)))

	osProblems := []string{}
	if !osOK {
		osProblems = append(osProblems, "unable to read /etc/os-release")
	} else if !osInfo.matches(supportedOs) {
		osProblems = append(osProblems, fmt.Sprintf("OS %q does not match supportedOs=%v", osInfo.display(), supportedOs))
	}
	if minKernel != "" {
		if kernel == "" {
			osProblems = append(osProblems, "unable to read kernel version (minKernelVersion="+minKernel+")")
		} else if compareVersions(parseVersionParts(kernel), parseVersionParts(minKernel)) < 0 {
			osProblems = append(osProblems, fmt.Sprintf("kernel %s is below minKernelVersion %s", kernel, minKernel))
		}
	}
	if len(osProblems) > 0 {
		metrics["os_supported"] = 0
		findings = append(findings, check.Warn("os_kernel", "OS/kernel supported", strings.Join(osProblems, "; ")))
	} else {
		metrics["os_supported"] = 1
		findings = append(findings, check.Pass("os_kernel", "OS/kernel supported", fmt.Sprintf("os=%s kernel=%s arch=%s", nonEmpty(osInfo.display()), nonEmpty(kernel), nonEmpty(arch))))
	}

	// HB-2 time synchronization (requireTimeSync=true: missing/undetectable => WARN; false => SKIP).
	tState, tDetail := timeSyncState(ctx, env)
	switch tState {
	case "synced":
		metrics["time_sync"] = 1
		findings = append(findings, check.Pass("time_sync", "synchronized", tDetail))
	case "unsynced":
		metrics["time_sync"] = 0
		findings = append(findings, check.Warn("time_sync", "synchronized", "time service enabled but not synchronized: "+tDetail))
	default:
		metrics["time_sync"] = 0
		if requireTimeSync {
			findings = append(findings, check.Warn("time_sync", "synchronized", "time synchronization required but not detected: "+tDetail))
		} else {
			findings = append(findings, check.Skip("time_sync", "synchronized", "time synchronization not detected: "+tDetail))
		}
	}
	evidence = append(evidence, "time_sync: "+tDetail)

	// HB-3 hugepages.
	memRes, memErr := check.Run(ctx, env, []string{"cat", "/proc/meminfo"}, false)
	if memErr != nil || memRes.ExitCode != 0 {
		findings = append(findings, check.Skip("hugepages", fmt.Sprintf(">= %d", minHuge), "unable to read /proc/meminfo"))
	} else {
		mem := parseMeminfo(memRes.Stdout)
		total := mem["HugePages_Total"]
		sizeKB := mem["Hugepagesize"]
		metrics["hugepages_total"] = float64(total)
		metrics["hugepage_size_kb"] = float64(sizeKB)
		msg := fmt.Sprintf("HugePages_Total=%d Hugepagesize=%d kB", total, sizeKB)
		if minHuge > 0 && int(total) < minHuge {
			findings = append(findings, check.NumWarn("hugepages", float64(total), fmt.Sprintf(">= %d", minHuge), msg+" (below minHugePages)"))
		} else {
			findings = append(findings, check.NumPass("hugepages", float64(total), fmt.Sprintf(">= %d", minHuge), msg))
		}
		evidence = append(evidence, "hugepages: "+msg)
	}

	// HB-4 swap.
	swapRes, swapErr := check.Run(ctx, env, []string{"cat", "/proc/swaps"}, false)
	if swapErr != nil || swapRes.ExitCode != 0 {
		metrics["swap_enabled"] = 0
		if expectedSwap == "any" {
			findings = append(findings, check.Skip("swap", "swap state recorded", "unable to read /proc/swaps"))
		} else {
			findings = append(findings, check.Skip("swap", "swap "+expectedSwap, "unable to read /proc/swaps"))
		}
	} else {
		swapped := parseSwapEnabled(swapRes.Stdout)
		if swapped {
			metrics["swap_enabled"] = 1
		}
		msg := "swap disabled"
		if swapped {
			msg = "swap enabled"
		}
		switch expectedSwap {
		case "disabled":
			if swapped {
				findings = append(findings, check.Warn("swap", "swap disabled", msg+" but expectedSwap=disabled"))
			} else {
				findings = append(findings, check.Pass("swap", "swap disabled", msg))
			}
		case "enabled":
			if swapped {
				findings = append(findings, check.Pass("swap", "swap enabled", msg))
			} else {
				findings = append(findings, check.Warn("swap", "swap enabled", msg+" but expectedSwap=enabled"))
			}
		default:
			findings = append(findings, check.Pass("swap", "swap state recorded", msg+" (expectedSwap=any)"))
		}
		evidence = append(evidence, "swap: "+msg)
	}

	// HB-5 optional sysctl baseline.
	if len(sysctls) == 0 {
		findings = append(findings, check.Pass("sysctls", "no sysctls configured", "no sysctls configured; no forced check"))
	} else {
		keys := make([]string, 0, len(sysctls))
		for k := range sysctls {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		mismatches := 0
		for _, k := range keys {
			want := strings.TrimSpace(sysctls[k])
			path := k
			if !strings.HasPrefix(path, "/") {
				path = "/proc/sys/" + strings.ReplaceAll(k, ".", "/")
			}
			res, err := check.Run(ctx, env, []string{"cat", path}, false)
			got := ""
			if err == nil && res.ExitCode == 0 {
				got = strings.TrimSpace(res.Stdout)
			}
			if err != nil || res.ExitCode != 0 {
				mismatches++
				findings = append(findings, check.Warn("sysctls", k+"="+want, fmt.Sprintf("sysctl %s: unable to read %s", k, path)))
				evidence = append(evidence, fmt.Sprintf("sysctl %s: missing/unreadable (%s)", k, path))
				continue
			}
			if got != want {
				mismatches++
				findings = append(findings, check.Warn("sysctls", k+"="+want, fmt.Sprintf("sysctl %s is %q, expected %q", k, got, want)))
			} else {
				findings = append(findings, check.Pass("sysctls", k+"="+want, fmt.Sprintf("sysctl %s=%s", k, got)))
			}
			evidence = append(evidence, fmt.Sprintf("sysctl %s=%s", k, got))
		}
		metrics["sysctl_mismatches"] = float64(mismatches)
	}

	return plugin.Data{Metrics: metrics, Labels: map[string]string{
		"os": nonEmpty(osInfo.display()), "kernel": nonEmpty(kernel), "arch": nonEmpty(arch), "hostname": nonEmpty(hostname),
	}, Findings: findings, Evidence: strings.Join(evidence, "\n")}, nil
}

func nonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return "unknown"
}
