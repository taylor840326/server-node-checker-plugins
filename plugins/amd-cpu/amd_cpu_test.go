package amdcpu

import (
	"context"
	"strings"
	"testing"

	"github.com/taylor840326/server-node-checker-plugins/plugins/internal/checktest"
	"github.com/taylor840326/server-node-checker/pkg/node"
	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

const romeCPUInfo = `processor	: 0
vendor_id	: AuthenticAMD
cpu family	: 23
model		: 49
model name	: AMD EPYC 7B13 64-Core Processor
flags		: fpu vme x2apic

processor	: 1
vendor_id	: AuthenticAMD
cpu family	: 23
model		: 49
model name	: AMD EPYC 7B13 64-Core Processor
flags		: fpu vme x2apic
`

func runCPU(t *testing.T, cpuinfo, smt, governor string) plugin.Data {
	t.Helper()
	exec := &checktest.FakeExec{RunFn: func(argv []string, opts node.RunOptions) (node.Result, error) {
		cmd := strings.Join(argv, " ")
		switch {
		case strings.Contains(cmd, "cat /proc/cpuinfo"):
			return node.Result{Stdout: cpuinfo}, nil
		case strings.Contains(cmd, "smt/active") || strings.Contains(cmd, "smt/control"):
			return node.Result{Stdout: smt + "\n"}, nil
		case strings.Contains(cmd, "scaling_governor"):
			return node.Result{Stdout: governor}, nil
		}
		return node.Result{}, nil
	}}
	d, err := New().Collect(context.Background(), checktest.Env(exec, nil))
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	return d
}

func TestAMDRomePass(t *testing.T) {
	d := runCPU(t, romeCPUInfo, "0", "performance\nperformance\n")
	want := map[string]plugin.Verdict{
		"cpu_platform": plugin.Pass, "x2apic": plugin.Pass, "smt": plugin.Pass, "governor": plugin.Pass,
	}
	got := map[string]plugin.Verdict{}
	for _, f := range d.Findings {
		got[f.Metric] = f.Verdict
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s verdict = %v, want %v", k, got[k], v)
		}
	}
	if d.Metrics["cpu_platform_rome"] != 1 || d.Metrics["x2apic"] != 1 || d.Metrics["smt_enabled"] != 0 || d.Metrics["governor_performance"] != 1 {
		t.Errorf("metrics = %v", d.Metrics)
	}
}

func TestAMDOtherWarnings(t *testing.T) {
	cpu := strings.ReplaceAll(romeCPUInfo, "cpu family\t: 23", "cpu family\t: 25")
	cpu = strings.ReplaceAll(cpu, "model\t\t: 49", "model\t\t: 1")
	cpu = strings.ReplaceAll(cpu, "model name\t: AMD EPYC 7B13 64-Core Processor", "model name\t: AMD EPYC 9R14 96-Core Processor")
	cpu = strings.ReplaceAll(cpu, "x2apic", "avx2")
	d := runCPU(t, cpu, "1", "powersave\n")
	got := map[string]plugin.Verdict{}
	for _, f := range d.Findings {
		got[f.Metric] = f.Verdict
	}
	for _, m := range []string{"cpu_platform", "x2apic", "smt", "governor"} {
		if got[m] != plugin.Warn {
			t.Errorf("%s verdict = %v, want WARN", m, got[m])
		}
	}
}

func TestNonAMDAllSkip(t *testing.T) {
	cpu := strings.ReplaceAll(romeCPUInfo, "AuthenticAMD", "GenuineIntel")
	cpu = strings.ReplaceAll(cpu, "AMD EPYC 7B13 64-Core Processor", "Intel Xeon")
	d := runCPU(t, cpu, "0", "performance\n")
	for _, f := range d.Findings {
		if f.Verdict != plugin.Skip {
			t.Errorf("%s verdict = %v, want SKIP", f.Metric, f.Verdict)
		}
	}
}

func TestGovernorUnavailableSkip(t *testing.T) {
	exec := &checktest.FakeExec{RunFn: func(argv []string, opts node.RunOptions) (node.Result, error) {
		cmd := strings.Join(argv, " ")
		switch {
		case strings.Contains(cmd, "cat /proc/cpuinfo"):
			return node.Result{Stdout: romeCPUInfo}, nil
		case strings.Contains(cmd, "smt/active"):
			return node.Result{Stdout: "0\n"}, nil
		case strings.Contains(cmd, "scaling_governor"):
			return node.Result{Stdout: ""}, nil
		}
		return node.Result{}, nil
	}}
	d, err := New().Collect(context.Background(), checktest.Env(exec, nil))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range d.Findings {
		if f.Metric == "governor" && f.Verdict == plugin.Skip {
			found = true
		}
	}
	if !found {
		t.Fatalf("governor should be SKIP: %+v", d.Findings)
	}
}

func TestSkipControl(t *testing.T) {
	exec := &checktest.FakeExec{RunFn: func(argv []string, opts node.RunOptions) (node.Result, error) {
		return node.Result{Stdout: romeCPUInfo}, nil
	}}
	env := checktest.Env(exec, map[string]any{"skipControl": true})
	env.IsControl = true
	d, err := New().Collect(context.Background(), env)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range d.Findings {
		if f.Verdict != plugin.Skip {
			t.Errorf("expected SKIP on control node, got %+v", f)
		}
	}
}
