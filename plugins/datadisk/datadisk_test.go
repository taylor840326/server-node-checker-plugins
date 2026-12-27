package datadisk

import (
	"context"
	"strings"
	"testing"

	"github.com/taylor840326/server-node-checker-plugins/plugins/internal/checktest"
	"github.com/taylor840326/server-node-checker/pkg/node"
	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

const dataLSBLK = `{"blockdevices":[
{"name":"/dev/sda","kname":"/dev/sda","size":214748364800,"type":"disk","mountpoint":null,"ro":false,"fstype":null,"model":"RootDisk","serial":"SNR","rota":true,"log_sec":512,"phy_sec":4096,"children":[{"name":"/dev/sda2","kname":"/dev/sda2","size":214700000000,"type":"part","mountpoint":"/","ro":false,"fstype":"ext4","pkname":"/dev/sda"}]},
{"name":"/dev/sdb","kname":"/dev/sdb","size":536870912000,"type":"disk","mountpoint":null,"ro":false,"fstype":null,"model":"DataDisk","serial":"SND","rota":true,"log_sec":512,"phy_sec":4096,"children":[{"name":"/dev/sdb1","kname":"/dev/sdb1","size":536870000000,"type":"part","mountpoint":"/data","ro":false,"fstype":"xfs","pkname":"/dev/sdb"}]},
{"name":"/dev/loop0","kname":"/dev/loop0","size":1073741824,"type":"loop","mountpoint":null,"ro":false,"fstype":null,"model":"","serial":"","pkname":"","rota":false,"log_sec":512,"phy_sec":512}
]}`

func collectDataDisk(t *testing.T, options map[string]any, run func(cmd string, opts node.RunOptions) node.Result) plugin.Data {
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

func TestDataDiskAutoPass(t *testing.T) {
	d := collectDataDisk(t, map[string]any{"minSizeGiB": 100}, func(cmd string, opts node.RunOptions) node.Result {
		switch {
		case strings.Contains(cmd, "lsblk -J"):
			return node.Result{Stdout: dataLSBLK}
		case strings.Contains(cmd, "df -P -B1 /data"):
			return node.Result{Stdout: "Filesystem 1B-blocks Used Available Capacity Mounted on\n/dev/sdb1 536870000000 268435000000 268435000000 50% /data\n"}
		case strings.Contains(cmd, "findmnt") && strings.Contains(cmd, "OPTIONS"):
			return node.Result{Stdout: "rw,relatime\n"}
		case strings.Contains(cmd, "smartctl -H /dev/sdb"):
			if !opts.Sudo {
				t.Error("smartctl should run with sudo")
			}
			return node.Result{Stdout: "SMART overall-health self-assessment test result: PASSED\n"}
		case strings.Contains(cmd, "smartctl"):
			t.Errorf("unexpected smartctl call: %s", cmd)
			return node.Result{ExitCode: 1}
		}
		return node.Result{}
	})
	v := verdicts(d.Findings)
	for _, key := range []string{"data_discovery", "data_size", "data_usage", "data_smart"} {
		if v[key] != plugin.Pass {
			t.Errorf("%s = %v, want PASS; findings=%+v", key, v[key], d.Findings)
		}
	}
	if d.Metrics["data_disks"] != 1 || d.Metrics["data_usage_max_percent"] != 50 {
		t.Errorf("metrics = %v", d.Metrics)
	}
}

func TestDataDiskExplicitMissingFail(t *testing.T) {
	d := collectDataDisk(t, map[string]any{"devices": []string{"/dev/sdc"}}, func(cmd string, opts node.RunOptions) node.Result {
		if strings.Contains(cmd, "lsblk -J") {
			return node.Result{Stdout: dataLSBLK}
		}
		return node.Result{}
	})
	v := verdicts(d.Findings)
	if v["data_discovery"] != plugin.Fail {
		t.Fatalf("missing explicit device should FAIL, findings=%+v", d.Findings)
	}
}

func TestDataDiskNoDataDiskSkip(t *testing.T) {
	d := collectDataDisk(t, nil, func(cmd string, opts node.RunOptions) node.Result {
		if strings.Contains(cmd, "lsblk -J") {
			return node.Result{Stdout: `{"blockdevices":[{"name":"/dev/sda","kname":"/dev/sda","size":214748364800,"type":"disk","children":[{"name":"/dev/sda2","kname":"/dev/sda2","size":214700000000,"type":"part","mountpoint":"/","fstype":"ext4","pkname":"/dev/sda"}]}]}`}
		}
		return node.Result{}
	})
	v := verdicts(d.Findings)
	if v["data_discovery"] != plugin.Skip {
		t.Fatalf("auto no data disk should SKIP, findings=%+v", d.Findings)
	}
}

func TestDataDiskSMARTFail(t *testing.T) {
	d := collectDataDisk(t, nil, func(cmd string, opts node.RunOptions) node.Result {
		switch {
		case strings.Contains(cmd, "lsblk -J"):
			return node.Result{Stdout: dataLSBLK}
		case strings.Contains(cmd, "df -P -B1 /data"):
			return node.Result{Stdout: "Filesystem 1B-blocks Used Available Capacity Mounted on\n/dev/sdb1 536870000000 268435000000 268435000000 50% /data\n"}
		case strings.Contains(cmd, "findmnt"):
			return node.Result{Stdout: "rw\n"}
		case strings.Contains(cmd, "smartctl"):
			return node.Result{Stdout: "SMART overall-health self-assessment test result: FAILED!\n"}
		}
		return node.Result{}
	})
	v := verdicts(d.Findings)
	if v["data_smart"] != plugin.Fail || d.Metrics["data_smart_failed"] != 1 {
		t.Fatalf("findings=%+v metrics=%v", d.Findings, d.Metrics)
	}
}
