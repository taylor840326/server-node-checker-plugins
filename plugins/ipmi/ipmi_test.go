package ipmi

import (
	"context"
	"strings"
	"testing"

	"github.com/taylor840326/server-node-checker-plugins/plugins/internal/checktest"
	"github.com/taylor840326/server-node-checker/pkg/node"
	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

func collectIPMI(t *testing.T, run func(cmd string, opts node.RunOptions) node.Result) plugin.Data {
	t.Helper()
	exec := &checktest.FakeExec{RunFn: func(argv []string, opts node.RunOptions) (node.Result, error) {
		return run(strings.Join(argv, " "), opts), nil
	}}
	d, err := New().Collect(context.Background(), checktest.Env(exec, nil))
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

func ipmiRun(t *testing.T, sdr, selInfo, selList string) func(string, node.RunOptions) node.Result {
	return func(cmd string, opts node.RunOptions) node.Result {
		switch cmd {
		case "ipmitool mc info":
			if !opts.Sudo {
				t.Error("ipmitool should run with sudo")
			}
			return node.Result{Stdout: "IPMI version : 2.0\nManufacturer Name : Dell Inc.\nFirmware Revision : 3.45\n"}
		case "ipmitool sdr elist":
			return node.Result{Stdout: sdr}
		case "ipmitool sel info":
			return node.Result{Stdout: selInfo}
		case "ipmitool sel list":
			return node.Result{Stdout: selList}
		case "ipmitool fru print":
			return node.Result{Stdout: "Board Mfg : Dell\n"}
		case "ipmitool chassis status":
			return node.Result{Stdout: "System Power : on\n"}
		}
		return node.Result{ExitCode: 1}
	}
}

const (
	okSDR    = "CPU Temp | 40 degrees C | ok\nFan1 | 4000 RPM | ok\n"
	okSEL    = "SEL Information\n\tEntries : 3\n\tPercent Used : 10%\n\tOverflow : false\n"
	okSEList = "   1 | 01/01/2024 | Temperature #0x01 | Upper Non-critical going high\n"
)

func TestIPMIPass(t *testing.T) {
	d := collectIPMI(t, ipmiRun(t, okSDR, okSEL, okSEList))
	v := verdicts(d.Findings)
	for _, key := range []string{"bmc_info", "sensors", "sel", "fru", "chassis"} {
		if v[key] != plugin.Pass {
			t.Errorf("%s = %v, want PASS; findings=%+v", key, v[key], d.Findings)
		}
	}
	if d.Metrics["ipmi_available"] != 1 || d.Metrics["sensor_nc"] != 0 || d.Metrics["sel_entries"] != 3 {
		t.Errorf("metrics = %v", d.Metrics)
	}
}

func TestIPMISensorsWarnAndFail(t *testing.T) {
	d := collectIPMI(t, ipmiRun(t, "CPU Temp | 40 degrees C | nc\n", okSEL, okSEList))
	if v := verdicts(d.Findings); v["sensors"] != plugin.Warn || d.Metrics["sensor_nc"] != 1 {
		t.Fatalf("nc should WARN, findings=%+v metrics=%v", d.Findings, d.Metrics)
	}
	d = collectIPMI(t, ipmiRun(t, "CPU Temp | 40 degrees C | cr\n", okSEL, okSEList))
	if v := verdicts(d.Findings); v["sensors"] != plugin.Fail || d.Metrics["sensor_cr"] != 1 {
		t.Fatalf("cr should FAIL, findings=%+v metrics=%v", d.Findings, d.Metrics)
	}
}

func TestIPMISELOverflowAndCriticalWarn(t *testing.T) {
	sel := "SEL Information\n\tEntries : 100\n\tPercent Used : 100%\n\tOverflow : true\n"
	d := collectIPMI(t, ipmiRun(t, okSDR, sel, "   1 | 01/01/2024 | Fan | Critical - going high\n"))
	v := verdicts(d.Findings)
	if v["sel"] != plugin.Warn || d.Metrics["sel_overflow"] != 1 || d.Metrics["sel_critical"] != 1 {
		t.Fatalf("findings=%+v metrics=%v", d.Findings, d.Metrics)
	}
}

func TestIPMINoDeviceSkip(t *testing.T) {
	d := collectIPMI(t, func(cmd string, opts node.RunOptions) node.Result {
		return node.Result{ExitCode: 1, Stderr: "Could not open device at /dev/ipmi0: No such file or directory"}
	})
	for _, f := range d.Findings {
		if f.Verdict != plugin.Skip {
			t.Errorf("no IPMI device should SKIP all: %+v", f)
		}
	}
	if len(d.Findings) != 5 || d.Metrics["ipmi_available"] != 0 {
		t.Fatalf("findings=%+v metrics=%v", d.Findings, d.Metrics)
	}
}

func TestIPMIPermissionError(t *testing.T) {
	d := collectIPMI(t, func(cmd string, opts node.RunOptions) node.Result {
		return node.Result{ExitCode: 1, Stderr: "Could not open device at /dev/ipmi0: Permission denied"}
	})
	v := verdicts(d.Findings)
	if v["bmc_info"] != plugin.Error || v["sensors"] != plugin.Skip {
		t.Fatalf("permission error should ERROR bmc and skip rest, findings=%+v", d.Findings)
	}
}

func TestIPMICommandError(t *testing.T) {
	d := collectIPMI(t, func(cmd string, opts node.RunOptions) node.Result {
		return node.Result{ExitCode: 1, Stderr: "Error: Unable to establish IPMI v2 / RMCP+ session"}
	})
	v := verdicts(d.Findings)
	if v["bmc_info"] != plugin.Error {
		t.Fatalf("command/communication error should ERROR, findings=%+v", d.Findings)
	}
}
