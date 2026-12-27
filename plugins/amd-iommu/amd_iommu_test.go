package amdiommu

import (
	"context"
	"strings"
	"testing"

	"github.com/taylor840326/server-node-checker-plugins/plugins/internal/checktest"
	"github.com/taylor840326/server-node-checker/pkg/node"
	"github.com/taylor840326/server-node-checker/pkg/plugin"
)

func collectIOMMU(t *testing.T, cpuinfo, cmdline, sysout string) plugin.Data {
	t.Helper()
	exec := &checktest.FakeExec{RunFn: func(argv []string, opts node.RunOptions) (node.Result, error) {
		cmd := strings.Join(argv, " ")
		switch {
		case strings.Contains(cmd, "cat /proc/cpuinfo"):
			return node.Result{Stdout: cpuinfo}, nil
		case strings.Contains(cmd, "cat /proc/cmdline"):
			return node.Result{Stdout: cmdline}, nil
		case strings.Contains(cmd, "iommu_groups"):
			return node.Result{Stdout: sysout}, nil
		}
		return node.Result{}, nil
	}}
	d, err := New().Collect(context.Background(), checktest.Env(exec, nil))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

const amdCPU = "vendor_id: AuthenticAMD\nmodel name: AMD EPYC 7B13\n"

func TestIOMMUOffPass(t *testing.T) {
	d := collectIOMMU(t, amdCPU, "BOOT_IMAGE=/vmlinuz iommu=off", "groups=0\nclass=0\n")
	if len(d.Findings) != 1 || d.Findings[0].Verdict != plugin.Pass || d.Findings[0].Message == "" {
		t.Fatalf("off findings = %+v", d.Findings)
	}
	if !strings.Contains(strings.ToLower(d.Findings[0].Message), "disabled") {
		t.Fatalf("message = %s", d.Findings[0].Message)
	}
}

func TestIOMMUEnabledNoPTPass(t *testing.T) {
	d := collectIOMMU(t, amdCPU, "quiet splash", "groups=8\nclass=1\n")
	if len(d.Findings) != 1 || d.Findings[0].Verdict != plugin.Warn {
		t.Fatalf("enabled-no-pt findings = %+v", d.Findings)
	}
}

func TestIOMMUEnabledWithPTPass(t *testing.T) {
	d := collectIOMMU(t, amdCPU, "quiet iommu=pt", "groups=8\nclass=1\n")
	if len(d.Findings) != 1 || d.Findings[0].Verdict != plugin.Pass {
		t.Fatalf("enabled-pt findings = %+v", d.Findings)
	}
}

func TestIOMMUOnFlagWithoutSysfsSkip(t *testing.T) {
	d := collectIOMMU(t, amdCPU, "quiet iommu=on", "groups=0\nclass=0\n")
	if len(d.Findings) != 1 || d.Findings[0].Verdict != plugin.Skip {
		t.Fatalf("unknown findings = %+v", d.Findings)
	}
}

func TestIOMMUNonAMDSkip(t *testing.T) {
	d := collectIOMMU(t, "vendor_id: GenuineIntel\nmodel name: Intel Xeon\n", "quiet", "groups=4\nclass=1\n")
	if len(d.Findings) != 1 || d.Findings[0].Verdict != plugin.Skip {
		t.Fatalf("non-AMD findings = %+v", d.Findings)
	}
}
