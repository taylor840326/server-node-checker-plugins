// Command snc-plugin-iperf2 runs the iperf2 full-mesh plugin via the stdio plugin protocol.
package main

import (
	"github.com/taylor840326/server-node-checker-plugins/plugins/iperf2"
	"github.com/taylor840326/server-node-checker/pkg/plugin/pluginmain"
)

func main() { pluginmain.Main(iperf2.New) }
