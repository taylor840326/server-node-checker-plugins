// Command snc-plugin-connectivity runs the connectivity plugin via the stdio plugin protocol.
package main

import (
	"github.com/taylor840326/server-node-checker-plugins/plugins/connectivity"
	"github.com/taylor840326/server-node-checker/pkg/plugin/pluginmain"
)

func main() { pluginmain.Main(connectivity.New) }
