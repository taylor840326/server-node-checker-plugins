// Command snc-plugin-stress-ng-mem runs the stress-ng-mem plugin via the stdio plugin protocol.
package main

import (
	stressngmem "github.com/taylor840326/server-node-checker-plugins/plugins/stress-ng-mem"
	"github.com/taylor840326/server-node-checker/pkg/plugin/pluginmain"
)

func main() { pluginmain.Main(stressngmem.New) }
