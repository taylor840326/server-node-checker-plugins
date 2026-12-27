package hostbaseline

import (
	"context"
	"strings"
	"testing"

	"github.com/taylor840326/server-node-checker-plugins/plugins/internal/checktest"
	"github.com/taylor840326/server-node-checker/pkg/node"
	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

func collectHost(t *testing.T, options map[string]any, run func(cmd string, opts node.RunOptions) node.Result) plugin.Data {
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

func hostRun(cmd string, opts node.RunOptions) node.Result {
	switch cmd {
	case "cat /etc/os-release":
		return node.Result{Stdout: "ID=ubuntu\nNAME=\"Ubuntu\"\nVERSION_ID=\"24.04\"\nPRETTY_NAME=\"Ubuntu 24.04.1 LTS\"\n"}
	case "uname -r":
		return node.Result{Stdout: "6.8.0-45-generic\n"}
	case "uname -m":
		return node.Result{Stdout: "x86_64\n"}
	case "hostname":
		return node.Result{Stdout: "h1\n"}
	case "timedatectl show -p NTPSynchronized --value":
		return node.Result{Stdout: "yes\n"}
	case "cat /proc/meminfo":
		return node.Result{Stdout: "MemTotal: 1024 kB\nHugePages_Total: 4\nHugepagesize: 2048 kB\n"}
	case "cat /proc/swaps":
		return node.Result{Stdout: "Filename Type Size Used Priority\n"}
	case "cat /proc/sys/vm/swappiness":
		return node.Result{Stdout: "60\n"}
	}
	return node.Result{ExitCode: 1}
}

func verdicts(findings []plugin.Finding) map[string]plugin.Verdict {
	m := map[string]plugin.Verdict{}
	for _, f := range findings {
		m[f.Metric] = f.Verdict
	}
	return m
}

func TestHostBaselinePass(t *testing.T) {
	d := collectHost(t, map[string]any{
		"supportedOs": []string{"ubuntu"}, "minKernelVersion": "6.8",
		"minHugePages": 2, "expectedSwap": "disabled", "requireTimeSync": true,
	}, hostRun)
	v := verdicts(d.Findings)
	for _, key := range []string{"os_kernel", "time_sync", "hugepages", "swap", "sysctls"} {
		if v[key] != plugin.Pass {
			t.Errorf("%s = %v, want PASS; findings=%+v", key, v[key], d.Findings)
		}
	}
	if d.Metrics["time_sync"] != 1 || d.Metrics["hugepages_total"] != 4 || d.Metrics["swap_enabled"] != 0 {
		t.Errorf("metrics = %v", d.Metrics)
	}
}

func TestHostBaselineMissingTimeSync(t *testing.T) {
	run := func(cmd string, opts node.RunOptions) node.Result {
		switch {
		case strings.HasPrefix(cmd, "timedatectl"), strings.HasPrefix(cmd, "chronyc"), strings.HasPrefix(cmd, "systemctl"):
			return node.Result{ExitCode: 1}
		}
		return hostRun(cmd, opts)
	}
	d := collectHost(t, map[string]any{"requireTimeSync": true}, run)
	if v := verdicts(d.Findings); v["time_sync"] != plugin.Warn {
		t.Fatalf("missing sync with requireTimeSync=true should WARN, findings=%+v", d.Findings)
	}
	d = collectHost(t, map[string]any{"requireTimeSync": false}, run)
	if v := verdicts(d.Findings); v["time_sync"] != plugin.Skip {
		t.Fatalf("missing sync with requireTimeSync=false should SKIP, findings=%+v", d.Findings)
	}
}

func TestHostBaselineWarnings(t *testing.T) {
	d := collectHost(t, map[string]any{
		"supportedOs": []string{"debian"}, "minKernelVersion": "6.12",
		"minHugePages": 10, "expectedSwap": "enabled",
		"sysctls": map[string]any{"vm.swappiness": "10"},
	}, hostRun)
	v := verdicts(d.Findings)
	if v["os_kernel"] != plugin.Warn || v["hugepages"] != plugin.Warn || v["swap"] != plugin.Warn || v["sysctls"] != plugin.Warn {
		t.Fatalf("expected WARNs, findings=%+v", d.Findings)
	}
	if d.Metrics["sysctl_mismatches"] != 1 {
		t.Fatalf("sysctl_mismatches = %v", d.Metrics["sysctl_mismatches"])
	}
}
