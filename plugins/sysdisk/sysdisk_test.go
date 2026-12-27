package sysdisk

import (
	"context"
	"strings"
	"testing"

	"github.com/taylor840326/server-node-checker-plugins/plugins/internal/checktest"
	"github.com/taylor840326/server-node-checker/pkg/node"
	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

const rootLSBLK = `{"blockdevices":[{"name":"/dev/sda","kname":"/dev/sda","size":214748364800,"type":"disk","mountpoint":null,"ro":false,"fstype":null,"model":"TestDisk","serial":"SN1","pkname":"","rota":true,"log_sec":512,"phy_sec":4096,"children":[{"name":"/dev/sda2","kname":"/dev/sda2","size":214700000000,"type":"part","mountpoint":"/","ro":false,"fstype":"ext4","pkname":"/dev/sda"}]}]}`

func collectSysdisk(t *testing.T, options map[string]any, run func(cmd string, opts node.RunOptions) node.Result) plugin.Data {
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

func byMetric(findings []plugin.Finding) map[string]plugin.Finding {
	m := map[string]plugin.Finding{}
	for _, f := range findings {
		m[f.Metric] = f
	}
	return m
}

func TestSysdiskPass(t *testing.T) {
	d := collectSysdisk(t, nil, func(cmd string, opts node.RunOptions) node.Result {
		switch {
		case strings.Contains(cmd, "lsblk -J"):
			return node.Result{Stdout: rootLSBLK}
		case strings.Contains(cmd, "df -P -B1 /"):
			return node.Result{Stdout: "Filesystem 1B-blocks Used Available Capacity Mounted on\n/dev/sda2 214700000000 20000000000 194700000000 10% /\n"}
		case strings.Contains(cmd, "findmnt") && strings.Contains(cmd, "OPTIONS"):
			return node.Result{Stdout: "rw,relatime\n"}
		case strings.Contains(cmd, "smartctl -H /dev/sda"):
			if !opts.Sudo {
				t.Error("smartctl should run with sudo")
			}
			return node.Result{Stdout: "SMART overall-health self-assessment test result: PASSED\n"}
		}
		return node.Result{}
	})
	m := byMetric(d.Findings)
	for _, key := range []string{"disk_identify", "disk_size", "root_usage", "disk_smart", "disk_info"} {
		if m[key].Verdict != plugin.Pass {
			t.Errorf("%s = %+v, want PASS", key, m[key])
		}
	}
	if d.Metrics["disk_size_gib"] != 200 || d.Metrics["root_usage_percent"] != 10 {
		t.Errorf("metrics = %v", d.Metrics)
	}
}

func TestSysdiskUsageAndSmartFail(t *testing.T) {
	d := collectSysdisk(t, nil, func(cmd string, opts node.RunOptions) node.Result {
		switch {
		case strings.Contains(cmd, "lsblk -J"):
			return node.Result{Stdout: rootLSBLK}
		case strings.Contains(cmd, "df -P -B1 /"):
			return node.Result{Stdout: "Filesystem 1B-blocks Used Available Capacity Mounted on\n/dev/sda2 214700000000 206000000000 8700000000 96% /\n"}
		case strings.Contains(cmd, "findmnt"):
			return node.Result{Stdout: "rw\n"}
		case strings.Contains(cmd, "smartctl"):
			return node.Result{Stdout: "SMART overall-health self-assessment test result: FAILED!\n"}
		}
		return node.Result{}
	})
	m := byMetric(d.Findings)
	if m["root_usage"].Verdict != plugin.Fail || m["disk_smart"].Verdict != plugin.Fail {
		t.Errorf("findings = %+v", d.Findings)
	}
}

func TestSysdiskReadOnlyFail(t *testing.T) {
	d := collectSysdisk(t, nil, func(cmd string, opts node.RunOptions) node.Result {
		switch {
		case strings.Contains(cmd, "lsblk -J"):
			return node.Result{Stdout: rootLSBLK}
		case strings.Contains(cmd, "df -P -B1 /"):
			return node.Result{Stdout: "Filesystem 1B-blocks Used Available Capacity Mounted on\n/dev/sda2 214700000000 20000000000 194700000000 10% /\n"}
		case strings.Contains(cmd, "findmnt") && strings.Contains(cmd, "OPTIONS"):
			return node.Result{Stdout: "ro,relatime\n"}
		case strings.Contains(cmd, "smartctl"):
			return node.Result{Stdout: "SMART overall-health self-assessment test result: PASSED\n"}
		}
		return node.Result{}
	})
	if m := byMetric(d.Findings); m["root_usage"].Verdict != plugin.Fail {
		t.Fatalf("read-only root should FAIL, findings=%+v", d.Findings)
	}
}

func TestSysdiskIdentifyFail(t *testing.T) {
	d := collectSysdisk(t, nil, func(cmd string, opts node.RunOptions) node.Result {
		switch {
		case strings.Contains(cmd, "lsblk -J"):
			return node.Result{Stdout: `{"blockdevices":[]}`}
		case strings.Contains(cmd, "findmnt"):
			return node.Result{ExitCode: 1, Stderr: "not found"}
		}
		return node.Result{}
	})
	m := byMetric(d.Findings)
	if m["disk_identify"].Verdict != plugin.Error || m["disk_size"].Verdict != plugin.Skip {
		t.Fatalf("findings = %+v", d.Findings)
	}
}

func TestSysdiskSMARTSkip(t *testing.T) {
	d := collectSysdisk(t, nil, func(cmd string, opts node.RunOptions) node.Result {
		switch {
		case strings.Contains(cmd, "lsblk -J"):
			return node.Result{Stdout: rootLSBLK}
		case strings.Contains(cmd, "df -P -B1 /"):
			return node.Result{Stdout: "Filesystem 1B-blocks Used Available Capacity Mounted on\n/dev/sda2 214700000000 20000000000 194700000000 10% /\n"}
		case strings.Contains(cmd, "findmnt") && strings.Contains(cmd, "OPTIONS"):
			return node.Result{Stdout: "rw\n"}
		case strings.Contains(cmd, "smartctl"):
			return node.Result{Stdout: "Smartctl open device: /dev/sda failed: INQUIRY failed\n", ExitCode: 1}
		}
		return node.Result{}
	})
	if m := byMetric(d.Findings); m["disk_smart"].Verdict != plugin.Skip {
		t.Fatalf("virtual/unsupported SMART should SKIP, findings=%+v", d.Findings)
	}
}
