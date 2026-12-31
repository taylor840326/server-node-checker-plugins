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

func TestNICNameNormalizationAndCandidates(t *testing.T) {
	normalize := map[string]string{
		"veth1a2b@if14": "veth1a2b",
		"eth0.100@if3":  "eth0.100",
		" bond0 ":       "bond0",
		"eth0.100":      "eth0.100",
	}
	for in, want := range normalize {
		if got := normalizeNICName(in); got != want {
			t.Errorf("normalizeNICName(%q) = %q, want %q", in, got, want)
		}
	}
	candidates := map[string][]string{
		"bond0":         {"bond0"},
		"veth1a2b@if14": {"veth1a2b"},
		"eth0.100":      {"eth0.100", "eth0"},
		"eth0.100.200":  {"eth0.100.200", "eth0.100", "eth0"},
		"eno1.100@if2":  {"eno1.100", "eno1"},
		"eth0.":         {"eth0."},
	}
	for in, want := range candidates {
		got := ethtoolCandidates(in)
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("ethtoolCandidates(%q) = %v, want %v", in, got, want)
		}
	}
}

// explicitDeviceRun fakes discovery and sysfs state for explicit bond/veth/VLAN
// names, and ethtool output per interface. ethtool for a name not in outputs
// fails like a real command on a non-existent or unsupported interface.
func explicitDeviceRun(t *testing.T, nics []string, found string, outputs map[string]string, states map[string]string, failEthtool map[string]bool) func(string, node.RunOptions) node.Result {
	t.Helper()
	return func(cmd string, opts node.RunOptions) node.Result {
		switch {
		case strings.Contains(cmd, `for n in "$@"`):
			wantSuffix := " " + strings.Join(append([]string{"sh"}, nics...), " ")
			if !strings.HasSuffix(cmd, wantSuffix) {
				t.Errorf("explicit discovery args = %q, want suffix %q", cmd, wantSuffix)
			}
			return node.Result{Stdout: found}
		case strings.Contains(cmd, "op=$(cat"):
			for nic, state := range states {
				if strings.HasSuffix(cmd, " "+nic) {
					return node.Result{Stdout: state}
				}
			}
			t.Errorf("unexpected sysfs state args: %s", cmd)
			return node.Result{ExitCode: 1}
		case strings.HasPrefix(cmd, "ethtool -S "):
			name := strings.TrimSpace(strings.TrimPrefix(cmd, "ethtool -S "))
			if failEthtool[name] {
				return node.Result{ExitCode: 1, Stderr: "no such device"}
			}
			return node.Result{Stdout: "rx_errors: 0\ntx_errors: 0\nrx_bytes: 12345\n"}
		case strings.HasPrefix(cmd, "ethtool "):
			name := strings.TrimSpace(strings.TrimPrefix(cmd, "ethtool "))
			if failEthtool[name] {
				return node.Result{ExitCode: 1, Stderr: "netlink error"}
			}
			out, ok := outputs[name]
			if !ok {
				return node.Result{ExitCode: 1, Stderr: "no such device"}
			}
			return node.Result{Stdout: out}
		}
		return node.Result{}
	}
}

func TestNICExplicitBondVethVLAN(t *testing.T) {
	options := map[string]any{
		"nics":         []string{"bond0", "veth1a2b@if14", "eth0.100"},
		"minSpeedGbps": 10,
		"expectedMtu":  1500,
	}
	run := explicitDeviceRun(t,
		[]string{"bond0", "veth1a2b", "eth0.100"},
		"NIC|bond0\nNIC|veth1a2b\nNIC|eth0.100\n",
		map[string]string{
			"bond0":    "Speed: 100000Mb/s\nDuplex: Full\nLink detected: yes\n",
			"veth1a2b": "Speed: 10000Mb/s\nDuplex: Full\nLink detected: yes\n",
			"eth0.100": "Speed: Unknown!\nDuplex: Unknown\nLink detected: yes\n",
			"eth0":     "Speed: 25000Mb/s\nDuplex: Full\nLink detected: yes\n",
		},
		map[string]string{
			"bond0":    "STATE|up|1|1500\n",
			"veth1a2b": "STATE|up|1|1500\n",
			"eth0.100": "STATE|up|0|1500\n", // VLAN carrier sysfs may read 0; ethtool link yes and operstate up.
		},
		map[string]bool{"veth1a2b@if14": true},
	)
	d := collectNIC(t, options, run)
	v := verdicts(d.Findings)
	for _, key := range []string{"nic_enumeration", "nic_link", "nic_speed", "nic_mtu"} {
		if v[key] != plugin.Pass {
			t.Errorf("%s = %v, want PASS; findings=%+v", key, v[key], d.Findings)
		}
	}
	if d.Metrics["nic_count"] != 3 || d.Metrics["nic_up_count"] != 3 {
		t.Errorf("metrics = %v", d.Metrics)
	}
	if !strings.Contains(d.Evidence, "NIC eth0.100:") ||
		!strings.Contains(d.Evidence, "speed_source=eth0") ||
		!strings.Contains(d.Evidence, "speed_gbps=25.00") {
		t.Errorf("evidence should record VLAN speed fallback through parent eth0:\n%s", d.Evidence)
	}
	// bond0 and veth1a2b speeds come from their own ethtool calls, not a parent.
	if !strings.Contains(d.Evidence, "NIC veth1a2b:") || !strings.Contains(d.Evidence, "speed_gbps=10.00") {
		t.Errorf("veth evidence missing normalized name or own speed:\n%s", d.Evidence)
	}
	foundVLANNote := false
	for _, f := range d.Findings {
		if f.Metric == "nic_speed" && strings.Contains(f.Message, "eth0.100") && strings.Contains(f.Message, "via eth0") {
			foundVLANNote = true
		}
	}
	if !foundVLANNote {
		t.Errorf("nic_speed finding for VLAN should note fallback source; findings=%+v", d.Findings)
	}
}

func TestNICExplicitVLANFallbackWhenTargetEthtoolFails(t *testing.T) {
	options := map[string]any{"nics": []string{"eth0.100"}, "minSpeedGbps": 10}
	run := explicitDeviceRun(t,
		[]string{"eth0.100"},
		"NIC|eth0.100\n",
		map[string]string{
			"eth0": "Speed: 25000Mb/s\nDuplex: Full\nLink detected: yes\n",
		},
		map[string]string{"eth0.100": "STATE|up|1|1500\n"},
		map[string]bool{"eth0.100": true},
	)
	d := collectNIC(t, options, run)
	v := verdicts(d.Findings)
	if v["nic_enumeration"] != plugin.Pass || v["nic_link"] != plugin.Pass || v["nic_speed"] != plugin.Pass {
		t.Fatalf("findings = %+v", d.Findings)
	}
	if !strings.Contains(d.Evidence, "speed_source=eth0") || !strings.Contains(d.Evidence, "counters: unavailable") {
		t.Errorf("evidence should show parent speed fallback and unavailable target counters:\n%s", d.Evidence)
	}
}

func TestNICExplicitVLANUnknownEverywhereWarn(t *testing.T) {
	options := map[string]any{"nics": []string{"bond0.100"}, "minSpeedGbps": 10}
	run := explicitDeviceRun(t,
		[]string{"bond0.100"},
		"NIC|bond0.100\n",
		map[string]string{
			"bond0.100": "Speed: Unknown!\nDuplex: Unknown\nLink detected: yes\n",
			"bond0":     "Speed: Unknown!\nDuplex: Unknown\nLink detected: yes\n",
		},
		map[string]string{"bond0.100": "STATE|up|1|1500\n"},
		nil,
	)
	d := collectNIC(t, options, run)
	v := verdicts(d.Findings)
	if v["nic_link"] != plugin.Pass || v["nic_speed"] != plugin.Warn {
		t.Fatalf("unknown speed everywhere should WARN; findings=%+v", d.Findings)
	}
}

func TestNICExplicitPartialMissingFailButChecksFound(t *testing.T) {
	options := map[string]any{"nics": []string{"bond0", "veth9@if3"}, "minSpeedGbps": 10}
	run := explicitDeviceRun(t,
		[]string{"bond0", "veth9"},
		"NIC|bond0\nMISSING|veth9\n",
		map[string]string{"bond0": "Speed: 100000Mb/s\nDuplex: Full\nLink detected: yes\n"},
		map[string]string{"bond0": "STATE|up|1|1500\n"},
		nil,
	)
	d := collectNIC(t, options, run)
	v := verdicts(d.Findings)
	if v["nic_enumeration"] != plugin.Fail || v["nic_link"] != plugin.Pass || v["nic_speed"] != plugin.Pass {
		t.Fatalf("findings = %+v", d.Findings)
	}
	if d.Metrics["nic_count"] != 1 || d.Metrics["nic_up_count"] != 1 {
		t.Errorf("metrics = %v", d.Metrics)
	}
	msg := ""
	for _, f := range d.Findings {
		if f.Metric == "nic_enumeration" {
			msg = f.Message
		}
	}
	if !strings.Contains(msg, "veth9") || !strings.Contains(msg, "bond0") {
		t.Errorf("enumeration failure should name both missing and checked NICs: %q", msg)
	}
}

func TestNICExplicitDisplayNameOnlyAtSignMissingFail(t *testing.T) {
	called := false
	d := collectNIC(t, map[string]any{"nics": []string{"@if14"}}, func(cmd string, opts node.RunOptions) node.Result {
		called = true
		return node.Result{}
	})
	v := verdicts(d.Findings)
	if v["nic_enumeration"] != plugin.Fail || v["nic_link"] != plugin.Skip {
		t.Fatalf("findings = %+v", d.Findings)
	}
	if called {
		t.Errorf("no valid kernel name after normalization: discovery shell should not run")
	}
}
