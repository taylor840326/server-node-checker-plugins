package niclink

import (
	"context"
	"strings"
	"testing"

	"github.com/taylor840326/server-node-checker-plugins/plugins/internal/checktest"
	"github.com/taylor840326/server-node-checker/pkg/node"
	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

func collectNIC(t *testing.T, options map[string]any, run func(cmd string, opts node.RunOptions) node.Result) plugin.Data {
	t.Helper()
	exec := &checktest.FakeExec{RunFn: func(argv []string, opts node.RunOptions) (node.Result, error) {
		return run(strings.Join(argv, " "), opts), nil
	}}
	d, err := New().Collect(context.Background(), checktest.Env(exec, options))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func verdicts(findings []plugin.Finding) map[string]plugin.Verdict {
	m := map[string]plugin.Verdict{}
	for _, f := range findings {
		m[f.Metric] = f.Verdict
	}
	return m
}

func nicRun(state, ethtoolOut string) func(string, node.RunOptions) node.Result {
	return func(cmd string, opts node.RunOptions) node.Result {
		switch {
		case strings.Contains(cmd, "NET_DIR_MISSING"):
			return node.Result{Stdout: "NIC|eth0\n"}
		case strings.Contains(cmd, "STATE|"):
			return node.Result{Stdout: state}
		case strings.Contains(cmd, "ethtool -S"):
			return node.Result{Stdout: "rx_errors: 0\ntx_errors: 0\nrx_bytes: 12345\n"}
		case strings.Contains(cmd, "ethtool eth0"):
			return node.Result{Stdout: ethtoolOut}
		}
		return node.Result{}
	}
}

const goodEthtool = "Speed: 25000Mb/s\nDuplex: Full\nLink detected: yes\n"

func TestNICLinkPass(t *testing.T) {
	d := collectNIC(t, map[string]any{"minSpeedGbps": 10, "expectedMtu": 1500}, nicRun("STATE|up|1|1500\n", goodEthtool))
	v := verdicts(d.Findings)
	for _, key := range []string{"nic_enumeration", "nic_link", "nic_speed", "nic_mtu"} {
		if v[key] != plugin.Pass {
			t.Errorf("%s = %v, want PASS; findings=%+v", key, v[key], d.Findings)
		}
	}
	if d.Metrics["nic_count"] != 1 || d.Metrics["nic_up_count"] != 1 {
		t.Errorf("metrics = %v", d.Metrics)
	}
}

func TestNICLinkDownAndSpeedUnknown(t *testing.T) {
	d := collectNIC(t, map[string]any{"minSpeedGbps": 10, "expectedMtu": 9000},
		nicRun("STATE|down|0|1500\n", "Speed: Unknown!\nDuplex: Unknown\nLink detected: no\n"))
	v := verdicts(d.Findings)
	if v["nic_link"] != plugin.Fail || v["nic_speed"] != plugin.Warn || v["nic_mtu"] != plugin.Warn {
		t.Fatalf("findings = %+v", d.Findings)
	}
}

func TestNICHalfDuplexWarn(t *testing.T) {
	d := collectNIC(t, map[string]any{"minSpeedGbps": 0},
		nicRun("STATE|up|1|1500\n", "Speed: 1000Mb/s\nDuplex: Half\nLink detected: yes\n"))
	if v := verdicts(d.Findings); v["nic_speed"] != plugin.Warn {
		t.Fatalf("half duplex should WARN, findings=%+v", d.Findings)
	}
}

func TestNICExplicitMissingFail(t *testing.T) {
	d := collectNIC(t, map[string]any{"nics": []string{"eth9"}}, func(cmd string, opts node.RunOptions) node.Result {
		if strings.Contains(cmd, "MISSING|") {
			return node.Result{Stdout: "MISSING|eth9\n"}
		}
		return node.Result{}
	})
	v := verdicts(d.Findings)
	if v["nic_enumeration"] != plugin.Fail || v["nic_link"] != plugin.Skip {
		t.Fatalf("findings = %+v", d.Findings)
	}
}

func TestNICNoPhysicalSkip(t *testing.T) {
	d := collectNIC(t, nil, func(cmd string, opts node.RunOptions) node.Result {
		if strings.Contains(cmd, "NET_DIR_MISSING") {
			return node.Result{Stdout: ""}
		}
		return node.Result{}
	})
	v := verdicts(d.Findings)
	if v["nic_enumeration"] != plugin.Skip || v["nic_link"] != plugin.Skip {
		t.Fatalf("findings = %+v", d.Findings)
	}
}
