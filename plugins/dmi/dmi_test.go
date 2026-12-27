package dmi

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/taylor840326/server-node-checker-plugins/plugins/internal/checktest"
	"github.com/taylor840326/server-node-checker/pkg/node"
	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

func collectDMI(t *testing.T, options map[string]any, run func(cmd string, opts node.RunOptions) node.Result) plugin.Data {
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

func dmiRun(date string) func(string, node.RunOptions) node.Result {
	return func(cmd string, opts node.RunOptions) node.Result {
		switch cmd {
		case "dmidecode -s system-manufacturer":
			return node.Result{Stdout: "Dell Inc.\n"}
		case "dmidecode -s system-product-name":
			return node.Result{Stdout: "PowerEdge R750\n"}
		case "dmidecode -t 1":
			return node.Result{Stdout: "System Information\n\tSKU Number: SKU1\n"}
		case "dmidecode -t 11":
			return node.Result{Stdout: "OEM Strings\n\tString 1: Mfg Date: " + date + "\n"}
		case "ipmitool fru print":
			return node.Result{ExitCode: 1}
		}
		return node.Result{ExitCode: 1}
	}
}

func verdicts(findings []plugin.Finding) map[string]plugin.Verdict {
	m := map[string]plugin.Verdict{}
	for _, f := range findings {
		m[f.Metric] = f.Verdict
	}
	return m
}

func TestDMIPass(t *testing.T) {
	date := time.Now().UTC().AddDate(-1, 0, 0).Format("2006-01-02")
	d := collectDMI(t, nil, dmiRun(date))
	v := verdicts(d.Findings)
	for _, key := range []string{"dmi_manufacturer", "dmi_model", "production_date"} {
		if v[key] != plugin.Pass {
			t.Errorf("%s = %v, want PASS; findings=%+v", key, v[key], d.Findings)
		}
	}
	if d.Labels["production_date"] != date {
		t.Errorf("labels = %v", d.Labels)
	}
}

func TestDMIPlaceholderAndAgeWarn(t *testing.T) {
	date := time.Now().UTC().AddDate(-4, 0, 0).Format("2006-01-02")
	run := func(cmd string, opts node.RunOptions) node.Result {
		switch cmd {
		case "dmidecode -s system-manufacturer":
			return node.Result{Stdout: "To be filled by O.E.M.\n"}
		case "dmidecode -s system-product-name":
			return node.Result{Stdout: "Default string\n"}
		}
		return dmiRun(date)(cmd, opts)
	}
	d := collectDMI(t, nil, run)
	v := verdicts(d.Findings)
	if v["dmi_manufacturer"] != plugin.Warn || v["dmi_model"] != plugin.Warn || v["production_date"] != plugin.Warn {
		t.Fatalf("expected WARNs, findings=%+v", d.Findings)
	}
}

func TestDMIDateFail(t *testing.T) {
	date := time.Now().UTC().AddDate(-6, 0, 0).Format("2006-01-02")
	d := collectDMI(t, nil, dmiRun(date))
	if v := verdicts(d.Findings); v["production_date"] != plugin.Fail {
		t.Fatalf("age > 5 years should FAIL, findings=%+v", d.Findings)
	}
}

func TestDMIReadError(t *testing.T) {
	run := func(cmd string, opts node.RunOptions) node.Result {
		return node.Result{ExitCode: 1, Stderr: "No SMBIOS nor DMI entry point found"}
	}
	d := collectDMI(t, nil, run)
	v := verdicts(d.Findings)
	if v["dmi_manufacturer"] != plugin.Error || v["dmi_model"] != plugin.Error || v["production_date"] != plugin.Warn {
		t.Fatalf("findings = %+v", d.Findings)
	}
}

func TestDMIMissingDateWarn(t *testing.T) {
	run := func(cmd string, opts node.RunOptions) node.Result {
		switch cmd {
		case "dmidecode -s system-manufacturer":
			return node.Result{Stdout: "Dell Inc.\n"}
		case "dmidecode -s system-product-name":
			return node.Result{Stdout: "PowerEdge R750\n"}
		case "dmidecode -t 1":
			return node.Result{Stdout: "System Information\n\tSKU Number: SKU1\n"}
		case "dmidecode -t 11", "ipmitool fru print":
			return node.Result{ExitCode: 1}
		}
		return node.Result{ExitCode: 1}
	}
	d := collectDMI(t, nil, run)
	if v := verdicts(d.Findings); v["production_date"] != plugin.Warn {
		t.Fatalf("missing date should WARN, findings=%+v", d.Findings)
	}
}

func TestDMIFRUDateFallback(t *testing.T) {
	date := time.Now().UTC().AddDate(-1, 0, 0).Format("2006-01-02")
	run := func(cmd string, opts node.RunOptions) node.Result {
		switch cmd {
		case "dmidecode -s system-manufacturer":
			return node.Result{Stdout: "Dell Inc.\n"}
		case "dmidecode -s system-product-name":
			return node.Result{Stdout: "PowerEdge R750\n"}
		case "dmidecode -t 1", "dmidecode -t 11":
			return node.Result{Stdout: "System Information\n\tSKU Number: SKU1\n"}
		case "ipmitool fru print":
			return node.Result{Stdout: "FRU Device Description : Builtin FRU Device\nBoard Mfg Date : " + date + "\n"}
		}
		return node.Result{ExitCode: 1}
	}
	d := collectDMI(t, nil, run)
	if v := verdicts(d.Findings); v["production_date"] != plugin.Pass {
		t.Fatalf("FRU fallback date 1y old should PASS, findings=%+v", d.Findings)
	}
	if !strings.Contains(d.Evidence, "ipmi fru") {
		t.Errorf("evidence = %s", d.Evidence)
	}
}
