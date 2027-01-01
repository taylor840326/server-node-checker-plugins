// Command snc-plugin-stress-ng-cpu runs the stress-ng-cpu plugin via the stdio plugin protocol.
package main

import (
	stressngcpu "github.com/taylor840326/server-node-checker-plugins/plugins/stress-ng-cpu"
	"github.com/taylor840326/server-node-checker/pkg/plugin/pluginmain"
)

func main() { pluginmain.Main(stressngcpu.New) }
