package amdnuma

import (
	"context"
	"strings"
	"testing"

	"github.com/taylor840326/server-node-checker-plugins/plugins/internal/checktest"
	"github.com/taylor840326/server-node-checker/pkg/node"
	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

func collectNUMA(t *testing.T, cpuinfo, sysfs string, opts map[string]any) plugin.Data {
	t.Helper()
	exec := &checktest.FakeExec{RunFn: func(argv []string, opts node.RunOptions) (node.Result, error) {
		cmd := strings.Join(argv, " ")
		switch {
		case strings.Contains(cmd, "cat /proc/cpuinfo"):
			return node.Result{Stdout: cpuinfo}, nil
		case strings.Contains(cmd, "SOCKETS|") && strings.Contains(cmd, "PCI|"):
			return node.Result{Stdout: sysfs}, nil
		}
		return node.Result{}, nil
	}}
	d, err := New().Collect(context.Background(), checktest.Env(exec, opts))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

const amdCPU = "vendor_id: AuthenticAMD\nmodel name: AMD EPYC 7B13 64-Core Processor\n"

const goodSysfs = `SOCKETS|2
NODE|node0|0-31
NODE|node1|32-63
IBDEV|mlx5_0|0
IBPORT|mlx5_0|1|200 Gb/sec (4X HDR)
PCI|0000:00:01.1|0x1022|0x1480|0x060400|pcieport|-1|root complex|-1|
PCI|0000:02:00.0|0x15b3|0x101b|0x020700|mlx5_core|0|0000:00:01.1|0|0-31
`

func verdicts(d plugin.Data) map[string]plugin.Verdict {
	m := map[string]plugin.Verdict{}
	for _, f := range d.Findings {
		m[f.Metric] = f.Verdict
	}
	return m
}

func TestNUMAGoodTopologyPass(t *testing.T) {
	d := collectNUMA(t, amdCPU, goodSysfs, nil)
	v := verdicts(d)
	for _, m := range []string{"nps_inference", "hca_numa_affinity", "pcie_numa", "l3_as_numa"} {
		if v[m] != plugin.Pass {
			t.Errorf("%s verdict = %v, want PASS; findings=%+v", m, v[m], d.Findings)
		}
	}
	if d.Metrics["nps"] != 1 || d.Metrics["pcie_devices"] != 2 || d.Metrics["pcie_anomalies"] != 0 || d.Metrics["hca_affinity_ok"] != 1 {
		t.Errorf("metrics = %v", d.Metrics)
	}
}

func TestNPS4HDR200Warn(t *testing.T) {
	sysfs := `SOCKETS|1
NODE|node0|0-15
NODE|node1|16-31
NODE|node2|32-47
NODE|node3|48-63
IBDEV|mlx5_0|0
IBPORT|mlx5_0|1|200 Gb/sec (4X HDR)
PCI|0000:02:00.0|0x15b3|0x101b|0x020700|mlx5_core|0|||
`
	d := collectNUMA(t, amdCPU, sysfs, nil)
	v := verdicts(d)
	if v["nps_inference"] != plugin.Warn {
		t.Fatalf("NPS4 + 200G should WARN, findings=%+v", d.Findings)
	}
}

func TestNPS4LowSpeedPass(t *testing.T) {
	sysfs := `SOCKETS|1
NODE|node0|0-15
NODE|node1|16-31
NODE|node2|32-47
NODE|node3|48-63
IBDEV|mlx5_0|0
IBPORT|mlx5_0|1|100 Gb/sec (4X EDR)
PCI|0000:02:00.0|0x15b3|0x101b|0x020700|mlx5_core|0|||
`
	d := collectNUMA(t, amdCPU, sysfs, nil)
	if verdicts(d)["nps_inference"] != plugin.Pass {
		t.Fatalf("NPS4 + 100G should PASS, findings=%+v", d.Findings)
	}
}

func TestPCIeEndpointAnomaliesWarn(t *testing.T) {
	sysfs := `SOCKETS|1
NODE|node0|0-31
NODE|node1|32-63
IBDEV|mlx5_0|0
IBPORT|mlx5_0|1|100 Gb/sec (4X EDR)
PCI|0000:3a:00.0|0x1022|0x1480|0x060400|pcieport|-1|||
PCI|0000:3b:00.0|0x15b3|0x101b|0x020700|mlx5_core|-1|0000:3a:00.0|-1|
PCI|0000:5e:00.0|0x10de|0x2330|0x030200|nvidia|1|0000:5d:00.0|0|32-63
`
	d := collectNUMA(t, amdCPU, sysfs, nil)
	v := verdicts(d)
	if v["pcie_numa"] != plugin.Warn {
		t.Fatalf("PCIe anomalies should WARN, findings=%+v", d.Findings)
	}
	if d.Metrics["pcie_anomalies"] != 2 {
		t.Fatalf("pcie_anomalies = %v, findings=%+v", d.Metrics["pcie_anomalies"], d.Findings)
	}
	if !strings.Contains(d.Evidence, "0000:3b:00.0") || !strings.Contains(d.Evidence, "0000:5e:00.0") {
		t.Fatalf("evidence missing devices: %s", d.Evidence)
	}
}

func TestPCIeBridgeMinusOneNotWarn(t *testing.T) {
	sysfs := `SOCKETS|1
NODE|node0|0-31
PCI|0000:3a:00.0|0x1022|0x1480|0x060400|pcieport|-1|||
`
	d := collectNUMA(t, amdCPU, sysfs, nil)
	for _, f := range d.Findings {
		if f.Metric == "pcie_numa" && f.Verdict == plugin.Warn {
			t.Fatalf("bridge numa_node=-1 must not WARN: %+v", f)
		}
	}
	if verdicts(d)["pcie_numa"] != plugin.Pass {
		t.Fatalf("only bridge -1 should PASS PCIe scan, findings=%+v", d.Findings)
	}
}

func TestNUMANonAMDSkip(t *testing.T) {
	d := collectNUMA(t, "vendor_id: GenuineIntel\nmodel name: Intel Xeon\n", goodSysfs, nil)
	for _, f := range d.Findings {
		if f.Verdict != plugin.Skip {
			t.Errorf("non-AMD finding = %+v", f)
		}
	}
}

func TestSysfsFailureError(t *testing.T) {
	exec := &checktest.FakeExec{RunFn: func(argv []string, opts node.RunOptions) (node.Result, error) {
		cmd := strings.Join(argv, " ")
		switch {
		case strings.Contains(cmd, "cat /proc/cpuinfo"):
			return node.Result{Stdout: amdCPU}, nil
		case strings.Contains(cmd, "SOCKETS|"):
			return node.Result{ExitCode: 1, Stderr: "read failed"}, nil
		}
		return node.Result{}, nil
	}}
	d, err := New().Collect(context.Background(), checktest.Env(exec, nil))
	if err != nil {
		t.Fatal(err)
	}
	if d.Findings[0].Verdict != plugin.Error {
		t.Fatalf("expected sysfs ERROR, findings=%+v", d.Findings)
	}
}
