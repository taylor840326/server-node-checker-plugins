// Command snc-plugin-cpu runs the cpu plugin via the stdio plugin protocol.
package main

import (
	"github.com/taylor840326/server-node-checker-plugins/plugins/cpu"
	"github.com/taylor840326/server-node-checker/pkg/plugin/pluginmain"
)

func main() { pluginmain.Main(cpu.New) }
