package plugins_test

import (
	"testing"

	"github.com/taylor840326/server-node-checker-plugins/plugins/amd-cpu"
	"github.com/taylor840326/server-node-checker-plugins/plugins/amd-iommu"
	"github.com/taylor840326/server-node-checker-plugins/plugins/amd-memory"
	"github.com/taylor840326/server-node-checker-plugins/plugins/amd-numa"
	"github.com/taylor840326/server-node-checker-plugins/plugins/connectivity"
	"github.com/taylor840326/server-node-checker-plugins/plugins/datadisk"
	"github.com/taylor840326/server-node-checker-plugins/plugins/dmi"
	"github.com/taylor840326/server-node-checker-plugins/plugins/example"
	"github.com/taylor840326/server-node-checker-plugins/plugins/host-baseline"
	"github.com/taylor840326/server-node-checker-plugins/plugins/iperf2"
	"github.com/taylor840326/server-node-checker-plugins/plugins/ipmi"
	"github.com/taylor840326/server-node-checker-plugins/plugins/nic-link"
	stressngcpu "github.com/taylor840326/server-node-checker-plugins/plugins/stress-ng-cpu"
	stressngmem "github.com/taylor840326/server-node-checker-plugins/plugins/stress-ng-mem"
	"github.com/taylor840326/server-node-checker-plugins/plugins/sysdisk"
	"github.com/taylor840326/server-node-checker/pkg/plugin"
	"github.com/taylor840326/server-node-checker/pkg/plugin/plugintest"
)

func TestConformance(t *testing.T) {
	cases := []struct {
		name    string
		factory func() plugin.Plugin
	}{
		{"connectivity", connectivity.New},
		{"stress-ng-cpu", stressngcpu.New},
		{"stress-ng-mem", stressngmem.New},
		{"example", example.New},
		{"iperf2", iperf2.New},
		{"amd-cpu", amdcpu.New},
		{"amd-memory", amdmemory.New},
		{"amd-numa", amdnuma.New},
		{"amd-iommu", amdiommu.New},
		{"sysdisk", sysdisk.New},
		{"datadisk", datadisk.New},
		{"host-baseline", hostbaseline.New},
		{"dmi", dmi.New},
		{"nic-link", niclink.New},
		{"ipmi", ipmi.New},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			plugintest.Conformance(t, c.factory)
		})
	}
}

func TestRegistered(t *testing.T) {
	for _, name := range []string{"connectivity", "stress-ng-cpu", "stress-ng-mem", "example", "iperf2", "amd-cpu", "amd-memory", "amd-numa", "amd-iommu", "sysdisk", "datadisk", "host-baseline", "dmi", "nic-link", "ipmi"} {
		if _, ok := plugin.Get(name); !ok {
			t.Errorf("plugin %q is not registered", name)
		}
	}
	for _, d := range plugin.List() {
		if d.Name == "" || d.Version == "" || len(d.Checks) == 0 {
			t.Errorf("descriptor %+v has empty fields", d)
		}
	}
	// Catalogs must not register the demo example plugin.
	cfg := connectDescriptor(t, "stress-ng-cpu")
	if len(cfg.Requirements) == 0 {
		t.Error("stress-ng-cpu plugin should declare requirements")
	}
}

func connectDescriptor(t *testing.T, name string) plugin.Descriptor {
	t.Helper()
	p, ok := plugin.Get(name)
	if !ok {
		t.Fatalf("plugin %q missing", name)
	}
	return p.Descriptor()
}
