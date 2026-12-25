// Command snc-plugin-example runs the example plugin via the stdio plugin protocol.
package main

import (
	"github.com/taylor840326/server-node-checker-plugins/plugins/example"
	"github.com/taylor840326/server-node-checker/pkg/plugin/pluginmain"
)

func main() { pluginmain.Main(example.New) }
