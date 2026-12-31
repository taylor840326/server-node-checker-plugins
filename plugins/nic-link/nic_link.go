// Package niclink implements NIC enumeration, link state, negotiated
// speed/duplex, MTU and counter evidence checks. Auto-discovery enumerates
// physical non-loopback NICs; an explicit nics list may also name bond, veth
// and VLAN interfaces. It generates no traffic.
package niclink

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/taylor840326/server-node-checker-plugins/plugins/internal/check"
	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

// Descriptor is the static metadata of the nic-link plugin.
var Descriptor = plugin.Descriptor{
	Name:        "nic-link",
	Category:    "network",
	Version:     "1.1.0",
	Description: "NIC link checks with bond/VLAN/veth explicit names: enumeration, link state, speed/duplex, MTU and counters (read-only)",
	Checks:      []string{"nic-link"},
	Requirements: []plugin.Requirement{{
		Name: "ethtool", MinVersion: "5.0",
		Platforms: []string{"linux/amd64", "linux/arm64"},
		Apt:       "ethtool", Dnf: "ethtool",
	}},
	Defaults: map[plugin.Profile]plugin.ProfileSpec{
		plugin.ProfileFast:    {DefaultDuration: "1m"},
		plugin.ProfileDurable: {DefaultDuration: "5m"},
	},
	Order: 130,
}

// Plugin is the nic-link plugin.
type Plugin struct {
	plugin.Base
}

// New returns a new nic-link plugin instance.
func New() plugin.Plugin { return &Plugin{Base: plugin.Base{Desc: Descriptor}} }

func init() { plugin.Register(New) }

// Describe renders the planned inspection.
func (p *Plugin) Describe(_ map[string]any, _ time.Duration) string {
	return "ethtool <nic> · ethtool -S <nic> · /sys/class/net"
}

var speedRe = regexp.MustCompile(`(?i)^\s*Speed:\s*([0-9.]+)\s*([MG])b/s`)
var duplexRe = regexp.MustCompile(`(?i)^\s*Duplex:\s*(\S+)`)
var linkRe = regexp.MustCompile(`(?i)^\s*Link detected:\s*(\S+)`)

type ethtoolInfo struct {
	SpeedGbps float64
	SpeedOK   bool
	Duplex    string
	Link      string
}

func parseEthtool(out string) ethtoolInfo {
	info := ethtoolInfo{Duplex: "unknown", Link: ""}
	for _, l := range check.Lines(out) {
		if m := speedRe.FindStringSubmatch(l); len(m) == 3 {
			if f, err := strconv.ParseFloat(m[1], 64); err == nil {
				if strings.EqualFold(m[2], "M") {
					f = f / 1000
				}
				info.SpeedGbps = f
				info.SpeedOK = true
			}
		}
		if m := duplexRe.FindStringSubmatch(l); len(m) == 2 {
			info.Duplex = strings.ToLower(m[1])
		}
		if m := linkRe.FindStringSubmatch(l); len(m) == 2 {
			info.Link = strings.ToLower(m[1])
		}
	}
	return info
}

func parseCounters(out string) (map[string]int64, []string) {
	counters := map[string]int64{}
	var lines []string
	for _, l := range check.Lines(out) {
		kv := strings.SplitN(l, ":", 2)
		if len(kv) != 2 {
			continue
		}
		k := strings.TrimSpace(kv[0])
		v := strings.TrimSpace(kv[1])
		lines = append(lines, k+": "+v)
		if n, err := strconv.ParseInt(strings.Fields(v)[0], 10, 64); err == nil {
			counters[k] = n
		}
	}
	return counters, lines
}

// normalizeNICName returns the kernel-facing interface name for a user-supplied
// name. Display names such as "veth0@if12" keep only the part before "@";
// bond, plain and VLAN names are returned trimmed as entered.
func normalizeNICName(nic string) string {
	nic = strings.TrimSpace(nic)
	if i := strings.Index(nic, "@"); i >= 0 {
		return nic[:i]
	}
	return nic
}

// ethtoolCandidates returns the interfaces to probe for speed/duplex, matching
// iperf2's behavior: the normalized interface first, then, for VLAN-style names
// with numeric suffixes (eth0.100.200), each parent by stripping one suffix.
func ethtoolCandidates(nic string) []string {
	base := normalizeNICName(nic)
	out := []string{base}
	seen := map[string]bool{base: true}
	cur := base
	for {
		idx := strings.LastIndex(cur, ".")
		if idx <= 0 || idx == len(cur)-1 {
			break
		}
		suffix := cur[idx+1:]
		allDigits := true
		for i := 0; i < len(suffix); i++ {
			if suffix[i] < '0' || suffix[i] > '9' {
				allDigits = false
				break
			}
		}
		if !allDigits {
			break
		}
		parent := cur[:idx]
		if !seen[parent] {
			out = append(out, parent)
			seen[parent] = true
		}
		cur = parent
	}
	return out
}

// probeLinkInfo reads link state from ethtool on the actual interface. Speed
// and duplex may fall back to VLAN parent candidates when the interface itself
// does not report them (for example Speed: Unknown! on a VLAN subinterface).
// The returned source is empty when no fallback candidate contributed.
func probeLinkInfo(ctx context.Context, env *plugin.Env, nic string) (ethtoolInfo, string) {
	info := ethtoolInfo{Duplex: "unknown"}
	res, err := check.Run(ctx, env, []string{"ethtool", nic}, false)
	if err == nil && res.ExitCode == 0 {
		info = parseEthtool(res.Stdout)
	}
	if info.SpeedOK && info.Duplex != "" && info.Duplex != "unknown" {
		return info, ""
	}
	source := ""
	for _, cand := range ethtoolCandidates(nic) {
		if cand == nic {
			continue
		}
		cres, cerr := check.Run(ctx, env, []string{"ethtool", cand}, false)
		if cerr != nil || cres.ExitCode != 0 {
			continue
		}
		ci := parseEthtool(cres.Stdout)
		changed := false
		if !info.SpeedOK && ci.SpeedOK {
			info.SpeedGbps, info.SpeedOK = ci.SpeedGbps, true
			changed = true
		}
		if (info.Duplex == "" || info.Duplex == "unknown") && ci.Duplex != "" && ci.Duplex != "unknown" {
			info.Duplex = ci.Duplex
			changed = true
		}
		if changed && source == "" {
			source = cand
		}
		if info.SpeedOK && info.Duplex != "" && info.Duplex != "unknown" {
			break
		}
	}
	return info, source
}

const autoDiscoverScript = `
if [ ! -d /sys/class/net ]; then
  echo "NET_DIR_MISSING"
  exit 0
fi
for d in /sys/class/net/*; do
  [ -e "$d" ] || continue
  n=$(basename "$d")
  [ "$n" = "lo" ] && continue
  if [ -e "$d/device" ] && [ ! -e "/sys/devices/virtual/net/$n" ]; then
    echo "NIC|$n"
  fi
done
`

const explicitScript = `
for n in "$@"; do
  if [ -e "/sys/class/net/$n" ]; then
    echo "NIC|$n"
  else
    echo "MISSING|$n"
  fi
done
`

const netStateScript = `
n="$1"
op=$(cat "/sys/class/net/$n/operstate" 2>/dev/null)
car=$(cat "/sys/class/net/$n/carrier" 2>/dev/null)
mtu=$(cat "/sys/class/net/$n/mtu" 2>/dev/null)
echo "STATE|$op|$car|$mtu"
`

// Collect performs the NIC checks.
func (p *Plugin) Collect(ctx context.Context, env *plugin.Env) (plugin.Data, error) {
	nicsRaw, err := check.StringsOption(env.Options, "nics", nil)
	if err != nil {
		return plugin.Data{}, fmt.Errorf("nic-link: %w", err)
	}
	minSpeed, err := check.FloatOption(env.Options, "minSpeedGbps", 0)
	if err != nil {
		return plugin.Data{}, fmt.Errorf("nic-link: %w", err)
	}
	expectedMtu, err := check.IntOption(env.Options, "expectedMtu", 0)
	if err != nil {
		return plugin.Data{}, fmt.Errorf("nic-link: %w", err)
	}
	if minSpeed < 0 || expectedMtu < 0 {
		return plugin.Data{}, fmt.Errorf("nic-link: minSpeedGbps and expectedMtu must be >= 0")
	}
	metrics := map[string]float64{"nic_count": 0, "nic_up_count": 0}
	findings := []plugin.Finding{}
	evidence := []string{}
	nics := []string{}
	missing := []string{}
	explicit := len(nicsRaw) > 0
	requested := make([]string, 0, len(nicsRaw))
	seenRequested := map[string]bool{}
	for _, raw := range nicsRaw {
		kernelName := normalizeNICName(raw)
		if kernelName == "" {
			missing = append(missing, strings.TrimSpace(raw))
			continue
		}
		if seenRequested[kernelName] {
			continue
		}
		seenRequested[kernelName] = true
		requested = append(requested, kernelName)
	}

	var res = struct {
		stdout, stderr string
		exitCode       int
	}{}
	if explicit && len(requested) > 0 {
		r, rerr := check.RunShell(ctx, env, explicitScript, false, requested...)
		if rerr != nil {
			msg := "NIC discovery failed: " + rerr.Error()
			return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{
				check.Error("nic_enumeration", "physical NICs discovered", msg),
				check.Skip("nic_link", "link up and carrier detected", "NIC discovery failed"),
				check.Skip("nic_speed", "speed/duplex", "NIC discovery failed"),
				check.Skip("nic_mtu", "MTU", "NIC discovery failed"),
			}, Evidence: msg}, nil
		}
		res.stdout, res.stderr, res.exitCode = r.Stdout, r.Stderr, r.ExitCode
	} else if !explicit {
		r, rerr := check.RunShell(ctx, env, autoDiscoverScript, false)
		if rerr != nil || r.ExitCode != 0 {
			msg := fmt.Sprintf("NIC discovery failed: %v %s", rerr, check.FirstNonEmpty(r.Stderr))
			return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{
				check.Error("nic_enumeration", "physical NICs discovered", msg),
				check.Skip("nic_link", "link up and carrier detected", "NIC discovery failed"),
				check.Skip("nic_speed", "speed/duplex", "NIC discovery failed"),
				check.Skip("nic_mtu", "MTU", "NIC discovery failed"),
			}, Evidence: msg}, nil
		}
		res.stdout, res.stderr, res.exitCode = r.Stdout, r.Stderr, r.ExitCode
	}
	if res.exitCode != 0 {
		msg := fmt.Sprintf("NIC discovery exited %d: %s", res.exitCode, check.FirstNonEmpty(res.stderr))
		return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{
			check.Error("nic_enumeration", "physical NICs discovered", msg),
			check.Skip("nic_link", "link up and carrier detected", "NIC discovery failed"),
			check.Skip("nic_speed", "speed/duplex", "NIC discovery failed"),
			check.Skip("nic_mtu", "MTU", "NIC discovery failed"),
		}, Evidence: msg}, nil
	}
	for _, l := range check.Lines(res.stdout) {
		parts := strings.Split(l, "|")
		switch parts[0] {
		case "NIC":
			if len(parts) > 1 {
				nics = append(nics, parts[1])
			}
		case "MISSING":
			if len(parts) > 1 {
				missing = append(missing, parts[1])
			}
		}
	}
	sort.Strings(nics)
	metrics["nic_count"] = float64(len(nics))

	sort.Strings(missing)
	if len(nics) == 0 {
		if len(missing) > 0 {
			findings = append(findings, check.Fail("nic_enumeration", "all explicit NICs exist",
				"explicit NIC(s) not found: "+strings.Join(missing, ", ")))
		} else if !explicit {
			findings = append(findings, check.Skip("nic_enumeration", "physical NICs discovered", "no physical non-loopback NIC found"))
		} else {
			findings = append(findings, check.Skip("nic_enumeration", "physical NICs discovered", "no NIC found"))
		}
		findings = append(findings,
			check.Skip("nic_link", "link up and carrier detected", "no NIC to check"),
			check.Skip("nic_speed", "speed/duplex", "no NIC to check"),
			check.Skip("nic_mtu", "MTU", "no NIC to check"),
		)
		return plugin.Data{Metrics: metrics, Findings: findings, Evidence: "no NIC found"}, nil
	}
	if len(missing) > 0 {
		findings = append(findings, check.Fail("nic_enumeration", "all explicit NICs exist",
			"explicit NIC(s) not found: "+strings.Join(missing, ", ")+"; found NIC(s): "+strings.Join(nics, ", ")))
	} else if explicit {
		findings = append(findings, check.Pass("nic_enumeration", "all explicit NICs exist", "NIC(s): "+strings.Join(nics, ", ")))
	} else {
		findings = append(findings, check.Pass("nic_enumeration", "physical NICs discovered", "NIC(s): "+strings.Join(nics, ", ")))
	}

	upCount := 0
	for _, nic := range nics {
		stateRes, stateErr := check.RunShell(ctx, env, netStateScript, false, nic)
		operstate, carrier, mtu := "", "", ""
		if stateErr == nil && stateRes.ExitCode == 0 {
			for _, l := range check.Lines(stateRes.Stdout) {
				parts := strings.SplitN(l, "|", 4)
				if len(parts) == 4 && parts[0] == "STATE" {
					operstate, carrier, mtu = parts[1], parts[2], parts[3]
				}
			}
		}
		info, speedSource := probeLinkInfo(ctx, env, nic)
		speedNote := ""
		if speedSource != "" {
			speedNote = fmt.Sprintf(" (speed/duplex via %s)", speedSource)
		}

		// NIC-2 link state.
		linkUp := strings.EqualFold(operstate, "up") && (carrier == "1" || info.Link == "yes")
		if info.Link == "no" {
			linkUp = false
		}
		if linkUp {
			upCount++
			findings = append(findings, check.Pass("nic_link", "link up and carrier detected",
				fmt.Sprintf("%s: operstate=%s carrier=%s ethtool_link=%s", nic, nonEmpty(operstate), nonEmpty(carrier), nonEmpty(info.Link))))
		} else {
			findings = append(findings, check.Fail("nic_link", "link up and carrier detected",
				fmt.Sprintf("%s: link down/no carrier (operstate=%s carrier=%s ethtool_link=%s)", nic, nonEmpty(operstate), nonEmpty(carrier), nonEmpty(info.Link))))
		}

		// NIC-3 speed/duplex.
		expectedSpeed := "record only"
		if minSpeed > 0 {
			expectedSpeed = fmt.Sprintf(">= %.2f Gbps", minSpeed)
		}
		switch {
		case info.SpeedOK && minSpeed > 0 && info.SpeedGbps < minSpeed:
			findings = append(findings, check.NumFail("nic_speed", info.SpeedGbps, expectedSpeed,
				fmt.Sprintf("%s: speed %.2f Gbps below minSpeedGbps=%.2f%s", nic, info.SpeedGbps, minSpeed, speedNote)))
		case !info.SpeedOK:
			findings = append(findings, check.Warn("nic_speed", expectedSpeed,
				fmt.Sprintf("%s: speed unknown (ethtool output unavailable or Unknown!)", nic)))
		case strings.EqualFold(info.Duplex, "half"):
			findings = append(findings, check.NumWarn("nic_speed", info.SpeedGbps, "full duplex",
				fmt.Sprintf("%s: speed %.2f Gbps but duplex is half%s", nic, info.SpeedGbps, speedNote)))
		default:
			findings = append(findings, check.NumPass("nic_speed", info.SpeedGbps, expectedSpeed,
				fmt.Sprintf("%s: speed %.2f Gbps duplex %s%s", nic, info.SpeedGbps, nonEmpty(info.Duplex), speedNote)))
		}

		// NIC-4 MTU (mismatch WARN; default expectedMtu=0 only records) and counters as evidence.
		mtuNum, mtuErr := strconv.Atoi(strings.TrimSpace(mtu))
		if expectedMtu > 0 {
			if mtuErr != nil {
				findings = append(findings, check.Warn("nic_mtu", fmt.Sprintf("== %d", expectedMtu), fmt.Sprintf("%s: MTU unreadable", nic)))
			} else if mtuNum != expectedMtu {
				findings = append(findings, check.NumWarn("nic_mtu", float64(mtuNum), fmt.Sprintf("== %d", expectedMtu),
					fmt.Sprintf("%s: MTU %d != expectedMtu=%d", nic, mtuNum, expectedMtu)))
			} else {
				findings = append(findings, check.NumPass("nic_mtu", float64(mtuNum), fmt.Sprintf("== %d", expectedMtu),
					fmt.Sprintf("%s: MTU %d matches expectedMtu", nic, mtuNum)))
			}
		} else {
			if mtuErr == nil {
				findings = append(findings, check.NumPass("nic_mtu", float64(mtuNum), "record only",
					fmt.Sprintf("%s: MTU %d (expectedMtu not configured; recorded only)", nic, mtuNum)))
			} else {
				findings = append(findings, check.Pass("nic_mtu", "record only", fmt.Sprintf("%s: MTU unavailable (recorded only)", nic)))
			}
		}
		ev := fmt.Sprintf("NIC %s: operstate=%s carrier=%s mtu=%s speed_ok=%v speed_gbps=%.2f duplex=%s link=%s",
			nic, nonEmpty(operstate), nonEmpty(carrier), nonEmpty(mtu), info.SpeedOK, info.SpeedGbps, nonEmpty(info.Duplex), nonEmpty(info.Link))
		if speedSource != "" {
			ev += " speed_source=" + speedSource
		}
		evidence = append(evidence, ev)

		countRes, countErr := check.Run(ctx, env, []string{"ethtool", "-S", nic}, false)
		if countErr == nil && countRes.ExitCode == 0 {
			_, lines := parseCounters(countRes.Stdout)
			if len(lines) > 0 {
				evidence = append(evidence, fmt.Sprintf("NIC %s counters: %s", nic, strings.Join(lines, "; ")))
			}
		} else {
			evidence = append(evidence, fmt.Sprintf("NIC %s counters: unavailable", nic))
		}
	}
	metrics["nic_up_count"] = float64(upCount)
	return plugin.Data{Metrics: metrics, Findings: findings, Evidence: strings.Join(evidence, "\n")}, nil
}

func nonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return "unknown"
}
