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

const nvmeLSBLK = `{"blockdevices":[
{"name":"/dev/nvme0n1","kname":"/dev/nvme0n1","size":214748364800,"type":"disk","mountpoint":null,"fstype":null,"model":"RootNVMe","serial":"R0","rota":false,"log_sec":512,"phy_sec":4096,"children":[{"name":"/dev/nvme0n1p1","kname":"/dev/nvme0n1p1","size":214700000000,"type":"part","mountpoint":"/","fstype":"xfs","pkname":"/dev/nvme0n1"}]},
{"name":"/dev/nvme1n1","kname":"/dev/nvme1n1","size":1073741824000,"type":"disk","mountpoint":null,"fstype":null,"model":"DataNVMe1","serial":"N1","rota":false,"log_sec":512,"phy_sec":4096,"children":[{"name":"/dev/nvme1n1p1","kname":"/dev/nvme1n1p1","size":1073000000000,"type":"part","mountpoint":"/data","fstype":"xfs","pkname":"/dev/nvme1n1"}]},
{"name":"/dev/nvme2n1","kname":"/dev/nvme2n1","size":1073741824000,"type":"disk","mountpoint":null,"fstype":null,"model":"DataNVMe2","serial":"N2","rota":false,"log_sec":512,"phy_sec":4096},
{"name":"/dev/nvme3n1","kname":"/dev/nvme3n1","size":1073741824000,"type":"disk","mountpoint":null,"fstype":null,"model":"DataNVMe3","serial":"N3","rota":false,"log_sec":512,"phy_sec":4096},
{"name":"/dev/loop0","kname":"/dev/loop0","size":1073741824,"type":"loop","mountpoint":null,"fstype":null,"model":"","serial":"","pkname":"","rota":false,"log_sec":512,"phy_sec":512}
]}`

func fakeDataDiskRun(lsblk string) func(cmd string, opts node.RunOptions) node.Result {
	return func(cmd string, opts node.RunOptions) node.Result {
		switch {
		case strings.Contains(cmd, "lsblk -J"):
			return node.Result{Stdout: lsblk}
		case strings.Contains(cmd, "df -P -B1 /data"):
			return node.Result{Stdout: "Filesystem 1B-blocks Used Available Capacity Mounted on\n/dev/nvme1n1p1 1073000000000 536500000000 536500000000 50% /data\n"}
		case strings.Contains(cmd, "findmnt") && strings.Contains(cmd, "OPTIONS"):
			return node.Result{Stdout: "rw,relatime\n"}
		case strings.Contains(cmd, "smartctl"):
			return node.Result{Stdout: "SMART overall-health self-assessment test result: PASSED\n"}
		}
		return node.Result{}
	}
}

func TestDataDiskRegexSelectsOnlyDataDisks(t *testing.T) {
	cases := []struct {
		name    string
		pattern string
		want    float64
	}{
		{"sd-range-excludes-root", "/dev/sd[a-z]", 1},
		{"nvme-wildcard-excludes-root", "/dev/nvme*n1", 3},
		{"nvme-class", "/dev/nvme[0-23]n1", 3},
		{"nvme-explicit-range", "/dev/nvme[1-3]n1", 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lsblk := dataLSBLK
			if strings.Contains(tc.pattern, "nvme") {
				lsblk = nvmeLSBLK
			}
			d := collectDataDisk(t, map[string]any{"devices": []string{tc.pattern}}, fakeDataDiskRun(lsblk))
			v := verdicts(d.Findings)
			if v["data_discovery"] != plugin.Pass {
				t.Fatalf("discovery verdict=%v findings=%+v", v["data_discovery"], d.Findings)
			}
			if d.Metrics["data_disks"] != tc.want {
				t.Fatalf("data_disks=%v want %v; findings=%+v", d.Metrics["data_disks"], tc.want, d.Findings)
			}
			if len(d.Consistency) != 1 || d.Consistency[0].Metric != "data_disks" || d.Consistency[0].Label != "data disk count" {
				t.Fatalf("consistency=%+v", d.Consistency)
			}
		})
	}
}

func TestDataDiskRegexUnmatchedFails(t *testing.T) {
	d := collectDataDisk(t, map[string]any{"devices": []string{"/dev/vd[a-z]"}}, fakeDataDiskRun(nvmeLSBLK))
	v := verdicts(d.Findings)
	if v["data_discovery"] != plugin.Fail {
		t.Fatalf("unmatched pattern should FAIL, findings=%+v", d.Findings)
	}
	var msg string
	for _, f := range d.Findings {
		if f.Metric == "data_discovery" {
			msg = f.Message
		}
	}
	if !strings.Contains(msg, "explicit device patterns matched nothing") || !strings.Contains(msg, "/dev/vd[a-z]") {
		t.Fatalf("message=%q", msg)
	}
	if len(d.Consistency) != 1 {
		t.Fatalf("consistency rule should still be reported after discovery, got %+v", d.Consistency)
	}
}

func TestDataDiskInvalidRegexErrors(t *testing.T) {
	exec := &checktest.FakeExec{RunFn: func(argv []string, opts node.RunOptions) (node.Result, error) {
		return node.Result{Stdout: dataLSBLK}, nil
	}}
	_, err := New().Collect(context.Background(), checktest.Env(exec, map[string]any{"devices": []string{"/dev/nvme[unterminated"}}))
	if err == nil || !strings.Contains(err.Error(), "invalid devices pattern") {
		t.Fatalf("invalid regex error=%v", err)
	}
}

func TestDataDiskLiteralStillMatchesBareName(t *testing.T) {
	d := collectDataDisk(t, map[string]any{"devices": []string{"sdb"}}, fakeDataDiskRun(dataLSBLK))
	if d.Metrics["data_disks"] != 1 || verdicts(d.Findings)["data_discovery"] != plugin.Pass {
		t.Fatalf("metrics=%v findings=%+v", d.Metrics, d.Findings)
	}
}

func TestDataDiskRegexAutoFakeDataRun(t *testing.T) {
	// Ensure the shared fake run handles all smartctl/df/findmnt calls made by
	// the suite without unexpected calls.
	d := collectDataDisk(t, map[string]any{"devices": []string{"/dev/nvme[1-3]n1"}}, fakeDataDiskRun(nvmeLSBLK))
	if verdicts(d.Findings)["data_smart"] != plugin.Pass {
		t.Fatalf("findings=%+v", d.Findings)
	}
}
