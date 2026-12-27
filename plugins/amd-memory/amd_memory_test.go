package amdmemory

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/taylor840326/server-node-checker-plugins/plugins/internal/checktest"
	"github.com/taylor840326/server-node-checker/pkg/node"
	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

func dmidecodeOutput(perSocket map[int]int) string {
	var b strings.Builder
	for socket := 0; socket < 2; socket++ {
		n := perSocket[socket]
		for i := 0; i < 8; i++ {
			size := "32 GB"
			if i >= n {
				size = "No Module Installed"
			}
			fmt.Fprintf(&b, "Memory Device\n\tSize: %s\n\tLocator: DIMM %d\n\tBank Locator: NODE %d CHANNEL 0 DIMM %d\n\n", size, i, socket, i)
		}
	}
	return b.String()
}

func TestDIMMPerSocketPass(t *testing.T) {
	exec := &checktest.FakeExec{RunFn: func(argv []string, opts node.RunOptions) (node.Result, error) {
		cmd := strings.Join(argv, " ")
		switch {
		case strings.Contains(cmd, "cat /proc/cpuinfo"):
			return node.Result{Stdout: "vendor_id: AuthenticAMD\nmodel name: AMD EPYC 7B13\n"}, nil
		case strings.Contains(cmd, "dmidecode -t memory"):
			if !opts.Sudo {
				t.Error("dmidecode should run with sudo")
			}
			return node.Result{Stdout: dmidecodeOutput(map[int]int{0: 8, 1: 8})}, nil
		}
		return node.Result{}, nil
	}}
	d, err := New().Collect(context.Background(), checktest.Env(exec, nil))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range d.Findings {
		if f.Verdict != plugin.Pass {
			t.Errorf("finding %+v, want PASS", f)
		}
	}
	if len(d.Findings) != 2 || d.Metrics["dimm_total"] != 16 || d.Metrics["dimm_per_socket_min"] != 8 {
		t.Fatalf("findings=%+v metrics=%v", d.Findings, d.Metrics)
	}
}

func TestDIMMPerSocketWarn(t *testing.T) {
	exec := &checktest.FakeExec{RunFn: func(argv []string, opts node.RunOptions) (node.Result, error) {
		cmd := strings.Join(argv, " ")
		switch {
		case strings.Contains(cmd, "cat /proc/cpuinfo"):
			return node.Result{Stdout: "vendor_id: AuthenticAMD\nmodel name: AMD EPYC 7B13\n"}, nil
		case strings.Contains(cmd, "dmidecode -t memory"):
			return node.Result{Stdout: dmidecodeOutput(map[int]int{0: 8, 1: 4})}, nil
		}
		return node.Result{}, nil
	}}
	d, err := New().Collect(context.Background(), checktest.Env(exec, nil))
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Findings) != 2 || d.Findings[0].Verdict != plugin.Pass || d.Findings[1].Verdict != plugin.Warn {
		t.Fatalf("findings = %+v", d.Findings)
	}
}

func TestDMIDecodeError(t *testing.T) {
	exec := &checktest.FakeExec{RunFn: func(argv []string, opts node.RunOptions) (node.Result, error) {
		cmd := strings.Join(argv, " ")
		switch {
		case strings.Contains(cmd, "cat /proc/cpuinfo"):
			return node.Result{Stdout: "vendor_id: AuthenticAMD\nmodel name: AMD EPYC 7B13\n"}, nil
		case strings.Contains(cmd, "dmidecode"):
			return node.Result{ExitCode: 1, Stderr: "No SMBIOS nor DMI entry point found"}, nil
		}
		return node.Result{}, nil
	}}
	d, err := New().Collect(context.Background(), checktest.Env(exec, nil))
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Findings) != 1 || d.Findings[0].Verdict != plugin.Error {
		t.Fatalf("findings = %+v", d.Findings)
	}
}

func TestNonAMDSkip(t *testing.T) {
	exec := &checktest.FakeExec{RunFn: func(argv []string, opts node.RunOptions) (node.Result, error) {
		return node.Result{Stdout: "vendor_id: GenuineIntel\nmodel name: Intel Xeon\n"}, nil
	}}
	d, err := New().Collect(context.Background(), checktest.Env(exec, nil))
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Findings) != 1 || d.Findings[0].Verdict != plugin.Skip {
		t.Fatalf("findings = %+v", d.Findings)
	}
}
