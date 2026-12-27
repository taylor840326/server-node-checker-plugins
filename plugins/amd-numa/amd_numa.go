// Package amdnuma implements AMD EPYC NUMA checks: NPS inference, L3 as NUMA
// recording, HCA NUMA affinity and a full PCIe NUMA locality scan.
package amdnuma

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

// Descriptor is the static metadata of the amd-numa plugin.
var Descriptor = plugin.Descriptor{
	Name:        "amd-numa",
	Category:    "numa",
	Version:     "1.0.0",
	Description: "AMD EPYC NUMA topology check: NPS, L3 as NUMA, HCA affinity and PCIe NUMA scan",
	Checks:      []string{"amd-numa"},
	Defaults: map[plugin.Profile]plugin.ProfileSpec{
		plugin.ProfileFast:    {DefaultDuration: "1m"},
		plugin.ProfileDurable: {DefaultDuration: "5m"},
	},
	Order: 70,
}

// Plugin is the amd-numa plugin.
type Plugin struct {
	plugin.Base
}

// New returns a new amd-numa plugin instance.
func New() plugin.Plugin { return &Plugin{Base: plugin.Base{Desc: Descriptor}} }

func init() { plugin.Register(New) }

// Describe renders the planned inspection.
func (p *Plugin) Describe(_ map[string]any, _ time.Duration) string {
	return "NPS inference · L3 as NUMA · HCA affinity · PCIe sysfs scan"
}

const sysfsScript = `
if [ ! -d /sys/bus/pci/devices ]; then
  echo "PCI_DIR_MISSING"
  exit 0
fi
sockets=$(for f in /sys/devices/system/cpu/cpu[0-9]*/topology/physical_package_id; do [ -r "$f" ] && cat "$f" 2>/dev/null; done | sort -u | wc -l | tr -d ' ')
echo "SOCKETS|$sockets"
for n in /sys/devices/system/node/node[0-9]*; do
  [ -d "$n" ] || continue
  echo "NODE|$(basename "$n")|$(cat "$n/cpulist" 2>/dev/null)"
done
for f in /sys/class/infiniband/*; do
  [ -e "$f" ] || continue
  name=$(basename "$f")
  node=$(cat "$f/device/numa_node" 2>/dev/null)
  echo "IBDEV|$name|$node"
  for p in "$f"/ports/*; do
    [ -d "$p" ] || continue
    rate=$(cat "$p/rate" 2>/dev/null)
    echo "IBPORT|$name|$(basename "$p")|$rate"
  done
done
for d in /sys/bus/pci/devices/*; do
  [ -d "$d" ] || continue
  bdf=$(basename "$d")
  vendor=$(cat "$d/vendor" 2>/dev/null)
  device=$(cat "$d/device" 2>/dev/null)
  class=$(cat "$d/class" 2>/dev/null)
  node=$(cat "$d/numa_node" 2>/dev/null)
  drv=$(basename "$(readlink -f "$d/driver" 2>/dev/null)" 2>/dev/null)
  parent=""
  p=$(dirname "$(readlink -f "$d")")
  while [ -n "$p" ] && [ "$p" != "/" ] && [ "$p" != "." ]; do
    b=$(basename "$p")
    case "$b" in
      [0-9a-fA-F][0-9a-fA-F][0-9a-fA-F][0-9a-fA-F]:[0-9a-fA-F][0-9a-fA-F]:[0-9a-fA-F][0-9a-fA-F].[0-7])
        parent="$b"; break;;
    esac
    p=$(dirname "$p")
  done
  pnode=""
  if [ -n "$parent" ] && [ -r "/sys/bus/pci/devices/$parent/numa_node" ]; then
    pnode=$(cat "/sys/bus/pci/devices/$parent/numa_node" 2>/dev/null)
  fi
  cpus=""
  case "$node" in
    ''|-*) ;;
    *[!0-9]*) ;;
    *) cpus=$(cat "/sys/devices/system/node/node$node/cpulist" 2>/dev/null);;
  esac
  echo "PCI|$bdf|$vendor|$device|$class|$drv|$node|$parent|$pnode|$cpus"
done
`

type nodeCPU struct {
	Index int
	CPUs  string
}

type pciDev struct {
	BDF          string
	Vendor       string
	Device       string
	Class        string
	Driver       string
	NodeRaw      string
	Parent       string
	ParentNode   string
	CPUs         string
	IsBridge     bool
	Verdict      string
	Reason       string
	Anomaly      bool
	BridgeNoWarn bool
}

type ibDevice struct {
	Name    string
	NodeRaw string
}

var ibRateRe = regexp.MustCompile(`^\s*([0-9]+(?:\.[0-9]+)?)\s*Gb/sec`)

func parseNumNode(raw string) (int, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "-1" {
		return -1, false
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return -1, false
	}
	return n, true
}

func parsePCI(raw []string) pciDev {
	// PCI|bdf|vendor|device|class|driver|node|parent|pnode|cpus
	for len(raw) < 10 {
		raw = append(raw, "")
	}
	d := pciDev{
		BDF: raw[1], Vendor: raw[2], Device: raw[3], Class: raw[4], Driver: raw[5],
		NodeRaw: raw[6], Parent: raw[7], ParentNode: raw[8], CPUs: raw[9],
	}
	class := strings.ToLower(strings.TrimSpace(d.Class))
	if strings.HasPrefix(class, "0x") {
		if v, err := strconv.ParseInt(class, 0, 64); err == nil {
			d.IsBridge = ((v >> 16) & 0xff) == 0x06
		}
	} else if strings.HasPrefix(class, "06") || strings.HasPrefix(class, "0x06") {
		d.IsBridge = true
	}
	return d
}

func validNode(n int, nodes map[int]nodeCPU, nodeKnown bool) (bool, string) {
	if n < 0 {
		return false, "invalid/negative NUMA node"
	}
	if !nodeKnown {
		return true, "NUMA node sysfs unavailable; node number not cross-checked"
	}
	nc, ok := nodes[n]
	if !ok {
		return false, fmt.Sprintf("NUMA node %d does not exist", n)
	}
	if strings.TrimSpace(nc.CPUs) == "" {
		return false, fmt.Sprintf("NUMA node %d has no CPUs", n)
	}
	return true, ""
}

func nodeRawReason(raw string) string {
	raw = strings.TrimSpace(raw)
	switch raw {
	case "":
		return "numa_node missing"
	case "-1":
		return "numa_node = -1; firmware did not expose PCIe NUMA locality (_PXM/SRAT); check BIOS NUMA configuration"
	default:
		return fmt.Sprintf("numa_node invalid (%q)", raw)
	}
}

// Collect gathers NUMA/NPS/PCIe data from sysfs and evaluates the checks.
func (p *Plugin) Collect(ctx context.Context, env *plugin.Env) (plugin.Data, error) {
	metrics := map[string]float64{
		"nps":                0,
		"l3_numa":            0,
		"hca_affinity_ok":    0,
		"hca_affinity_total": 0,
		"pcie_devices":       0,
		"pcie_anomalies":     0,
	}
	linkSpeedOpt := strings.TrimSpace(plugin.OptionString(env.Options, "linkSpeedGbps"))
	if linkSpeedOpt == "" {
		linkSpeedOpt = "auto"
	}
	var linkSpeed float64
	linkAuto := strings.EqualFold(linkSpeedOpt, "auto")
	if !linkAuto {
		f, err := strconv.ParseFloat(linkSpeedOpt, 64)
		if err != nil || f <= 0 {
			return plugin.Data{}, fmt.Errorf("amd-numa: linkSpeedGbps must be auto or a positive number (got %q)", linkSpeedOpt)
		}
		linkSpeed = f
	}

	cpu, res, err := check.ReadCPUInfoCmd(ctx, env)
	if err != nil || res.ExitCode != 0 {
		msg := "read /proc/cpuinfo failed"
		if err != nil {
			msg += ": " + err.Error()
		} else {
			msg += fmt.Sprintf(" (exit %d): %s", res.ExitCode, check.FirstNonEmpty(res.Stderr))
		}
		return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{
			check.Error("numa_platform", "AMD CPU", msg),
			check.Skip("nps_inference", "NPS", "CPU information unavailable"),
			check.Skip("l3_as_numa", "record only", "CPU information unavailable"),
			check.Skip("hca_numa_affinity", "valid local NUMA node", "CPU information unavailable"),
			check.Skip("pcie_numa", "valid PCIe NUMA topology", "CPU information unavailable"),
		}, Evidence: msg}, nil
	}
	if !cpu.IsAMD() {
		msg := fmt.Sprintf("non-AMD CPU (%s); AMD NUMA checks skipped", nonEmpty(cpu.ModelName, cpu.VendorID, "unknown"))
		return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{
			check.Skip("nps_inference", "NPS", msg),
			check.Skip("l3_as_numa", "record only", msg),
			check.Skip("hca_numa_affinity", "valid local NUMA node", msg),
			check.Skip("pcie_numa", "valid PCIe NUMA topology", msg),
		}, Evidence: msg}, nil
	}

	evidence := []string{fmt.Sprintf("cpu: %s", nonEmpty(cpu.ModelName, "unknown"))}
	findings := make([]plugin.Finding, 0, 8)

	// Run one read-only shell pass to collect PCIe, NUMA node, IB and socket info.
	sysRes, sysErr := check.RunShell(ctx, env, sysfsScript, false)
	if sysErr != nil || sysRes.ExitCode != 0 {
		msg := fmt.Sprintf("read PCIe/NUMA sysfs failed: %v %s", sysErr, check.FirstNonEmpty(sysRes.Stderr))
		evidence = append(evidence, msg)
		return plugin.Data{Metrics: metrics, Findings: []plugin.Finding{
			check.Error("pcie_numa", "valid PCIe NUMA topology", msg),
			check.Skip("nps_inference", "NPS", "sysfs unavailable"),
			check.Skip("l3_as_numa", "record only", "sysfs unavailable"),
			check.Skip("hca_numa_affinity", "valid local NUMA node", "sysfs unavailable"),
		}, Evidence: strings.Join(evidence, "\n")}, nil
	}
	if strings.Contains(sysRes.Stdout, "PCI_DIR_MISSING") {
		msg := "/sys/bus/pci/devices is not available (no PCIe sysfs information)"
		evidence = append(evidence, msg)
		// Still allow NPS/HCA checks? Without node/IB sysfs all are unavailable;
		// treat the PCIe sub-check as SKIP per requirement "no PCIe devices".
		findings = append(findings, check.Skip("pcie_numa", "valid PCIe NUMA topology", msg))
	}

	sockets := 0
	nodes := map[int]nodeCPU{}
	nodeKnown := false
	var ibDevs []ibDevice
	rates := []float64{}
	var pciDevs []pciDev
	pciDirMissing := strings.Contains(sysRes.Stdout, "PCI_DIR_MISSING")
	for _, line := range check.Lines(sysRes.Stdout) {
		parts := strings.Split(line, "|")
		switch parts[0] {
		case "SOCKETS":
			if len(parts) > 1 {
				sockets, _ = strconv.Atoi(strings.TrimSpace(parts[1]))
			}
		case "NODE":
			if len(parts) >= 3 {
				idx := strings.TrimPrefix(parts[1], "node")
				if n, err := strconv.Atoi(idx); err == nil {
					nodes[n] = nodeCPU{Index: n, CPUs: parts[2]}
					nodeKnown = true
				}
			}
		case "IBDEV":
			if len(parts) >= 3 {
				ibDevs = append(ibDevs, ibDevice{Name: parts[1], NodeRaw: parts[2]})
			}
		case "IBPORT":
			if len(parts) >= 4 {
				if m := ibRateRe.FindStringSubmatch(parts[3]); len(m) == 2 {
					if f, err := strconv.ParseFloat(m[1], 64); err == nil && f > 0 {
						rates = append(rates, f)
					}
				}
			}
		case "PCI":
			pciDevs = append(pciDevs, parsePCI(parts))
		}
	}
	evidence = append(evidence, fmt.Sprintf("sockets=%d nu_nodes=%d", sockets, len(nodes)))

	// L3 as NUMA (record only) and NPS inference.
	l3Value := 0
	l3Message := "L3 as NUMA: unknown (NUMA node topology unavailable)"
	npsRatio := 0
	ratioKnown := false
	if sockets > 0 && len(nodes) > 0 {
		if len(nodes)%sockets == 0 {
			npsRatio = len(nodes) / sockets
			ratioKnown = true
			if npsRatio > 4 {
				l3Value = 1
				l3Message = fmt.Sprintf("L3 as NUMA: enabled (nodes/socket=%d; recorded only, no verdict impact)", npsRatio)
			} else {
				l3Message = fmt.Sprintf("L3 as NUMA: disabled/heuristic (nodes/socket=%d; recorded only, no verdict impact)", npsRatio)
			}
		} else {
			l3Message = fmt.Sprintf("L3 as NUMA: unknown (numa nodes=%d not divisible by sockets=%d; recorded only)", len(nodes), sockets)
		}
	}
	metrics["l3_numa"] = float64(l3Value)
	findings = append(findings, check.Pass("l3_as_numa", "record only", l3Message))
	evidence = append(evidence, l3Message)

	// Auto link speed: highest active IB port rate.
	if linkAuto {
		for _, r := range rates {
			if r > linkSpeed {
				linkSpeed = r
			}
		}
	}
	evidence = append(evidence, fmt.Sprintf("link_speed_gbps=%.0f (auto=%v)", linkSpeed, linkAuto))

	if !ratioKnown || npsRatio < 1 {
		findings = append(findings, check.Skip("nps_inference", "HDR 200G requires NPS1/2", "unable to reliably infer NPS from NUMA nodes and CPU sockets"))
	} else if npsRatio > 4 {
		findings = append(findings, check.Skip("nps_inference", "HDR 200G requires NPS1/2", "L3 as NUMA appears enabled (nodes/socket > 4); NPS cannot be inferred reliably"))
	} else if npsRatio != 1 && npsRatio != 2 && npsRatio != 4 {
		findings = append(findings, check.Skip("nps_inference", "HDR 200G requires NPS1/2", fmt.Sprintf("inferred NPS=%d is not a supported NPS value (1/2/4)", npsRatio)))
	} else {
		metrics["nps"] = float64(npsRatio)
		if linkSpeed <= 0 {
			findings = append(findings, check.Skip("nps_inference", "HDR 200G requires NPS1/2", fmt.Sprintf("NPS=%d inferred, but IB link speed is unavailable (set linkSpeedGbps or install active IB ports)", npsRatio)))
		} else if linkSpeed <= 100 {
			findings = append(findings, check.NumPass("nps_inference", float64(npsRatio), "≤100G link: any NPS",
				fmt.Sprintf("NPS=%d; link speed %.0f Gb/s is ≤100G, any NPS is acceptable", npsRatio, linkSpeed)))
		} else if npsRatio == 4 {
			findings = append(findings, check.NumWarn("nps_inference", float64(npsRatio), "HDR 200G requires NPS1/2",
				fmt.Sprintf("NPS=4 with %.0f Gb/s link; HDR 200G recommends NPS1 or NPS2", linkSpeed)))
		} else {
			findings = append(findings, check.NumPass("nps_inference", float64(npsRatio), "HDR 200G requires NPS1/2",
				fmt.Sprintf("NPS=%d; link speed %.0f Gb/s; HDR 200G with NPS1/2 is acceptable", npsRatio, linkSpeed)))
		}
	}

	// HCA NUMA affinity.
	metrics["hca_affinity_total"] = float64(len(ibDevs))
	if len(ibDevs) == 0 {
		findings = append(findings, check.Skip("hca_numa_affinity", "valid local NUMA node", "no IB devices found"))
		evidence = append(evidence, "HCA: none")
	} else {
		sort.Slice(ibDevs, func(i, j int) bool { return ibDevs[i].Name < ibDevs[j].Name })
		okCount := 0
		for _, ib := range ibDevs {
			n, okNum := parseNumNode(ib.NodeRaw)
			valid := okNum
			reason := ""
			if okNum {
				valid, reason = validNode(n, nodes, nodeKnown)
			} else {
				reason = fmt.Sprintf("HCA %s %s", ib.Name, nodeRawReason(ib.NodeRaw))
			}
			if valid {
				okCount++
				evidence = append(evidence, fmt.Sprintf("HCA %s: numa_node=%d valid", ib.Name, n))
			} else {
				evidence = append(evidence, fmt.Sprintf("HCA %s: numa_node=%s invalid: %s", ib.Name, strings.TrimSpace(ib.NodeRaw), reason))
				findings = append(findings, check.Warn("hca_numa_affinity", "valid local NUMA node", fmt.Sprintf("HCA %s: %s", ib.Name, reason)))
			}
		}
		metrics["hca_affinity_ok"] = float64(okCount)
		if okCount == len(ibDevs) {
			findings = append(findings, check.NumPass("hca_numa_affinity", float64(okCount), "valid local NUMA node",
				fmt.Sprintf("%d/%d HCAs have a valid local NUMA node", okCount, len(ibDevs))))
		}
	}

	// Full PCIe NUMA scan.
	if !pciDirMissing {
		metrics["pcie_devices"] = float64(len(pciDevs))
		if len(pciDevs) == 0 {
			findings = append(findings, check.Skip("pcie_numa", "valid PCIe NUMA topology", "no PCIe devices found"))
			evidence = append(evidence, "PCIe: no devices")
		} else {
			anomalies := 0
			endpoints, bridges := 0, 0
			for i := range pciDevs {
				d := &pciDevs[i]
				if d.IsBridge {
					bridges++
				} else {
					endpoints++
				}
				reason := ""
				anomaly := false
				n, okNum := parseNumNode(d.NodeRaw)
				raw := strings.TrimSpace(d.NodeRaw)
				if d.IsBridge && (raw == "-1" || raw == "") {
					// Bridges/root ports without firmware NUMA locality are
					// recorded only; never warn for numa_node=-1.
					d.Verdict = "INFO"
					d.Reason = "bridge/root complex numa_node=" + raw + " recorded only"
					d.BridgeNoWarn = true
				} else if !okNum {
					anomaly = true
					reason = nodeRawReason(d.NodeRaw)
				} else {
					valid, vr := validNode(n, nodes, nodeKnown)
					if !valid {
						anomaly = true
						reason = vr
					} else {
						if pn, okPN := parseNumNode(d.ParentNode); okPN {
							if pn != n {
								anomaly = true
								reason = fmt.Sprintf("endpoint node %d != upstream bridge/root complex node %d; verify PCIe slot / NUMA topology association", n, pn)
							}
						}
					}
				}
				if anomaly {
					d.Anomaly = true
					d.Verdict = "WARN"
					d.Reason = reason
					anomalies++
					findings = append(findings, check.Warn("pcie_numa", "valid PCIe NUMA topology",
						fmt.Sprintf("PCIe device %s (%s:%s, class %s, driver %s): %s", d.BDF, d.Vendor, d.Device, d.Class, nonEmpty(d.Driver, "-"), reason)))
				} else if d.Verdict == "" {
					d.Verdict = "PASS"
					d.Reason = "locality OK"
				}
				parent := d.Parent
				if parent == "" {
					parent = "root complex"
				} else {
					parent += " node=" + nonEmpty(strings.TrimSpace(d.ParentNode), "-")
				}
				evidence = append(evidence, fmt.Sprintf("PCIe %s vendor=%s device=%s class=%s driver=%s numa_node=%s upstream=%s cpulist=%s verdict=%s reason=%s",
					d.BDF, nonEmpty(d.Vendor, "-"), nonEmpty(d.Device, "-"), nonEmpty(d.Class, "-"), nonEmpty(d.Driver, "-"),
					nonEmpty(raw, "-"), parent, nonEmpty(d.CPUs, "-"), d.Verdict, d.Reason))
			}
			metrics["pcie_anomalies"] = float64(anomalies)
			metrics["pcie_endpoints"] = float64(endpoints)
			metrics["pcie_bridges"] = float64(bridges)
			if anomalies == 0 {
				findings = append(findings, check.NumPass("pcie_numa", float64(len(pciDevs)), "valid PCIe NUMA topology",
					fmt.Sprintf("scanned %d PCIe devices (%d endpoints, %d bridges); no NUMA topology anomalies", len(pciDevs), endpoints, bridges)))
			}
			evidence = append(evidence, fmt.Sprintf("PCIe summary: devices=%d endpoints=%d bridges=%d anomalies=%d", len(pciDevs), endpoints, bridges, anomalies))
		}
	}

	return plugin.Data{Metrics: metrics, Labels: map[string]string{"cpu_model": cpu.ModelName}, Findings: findings, Evidence: strings.Join(evidence, "\n")}, nil
}

func nonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return "unknown"
}
