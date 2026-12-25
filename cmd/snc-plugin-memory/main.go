// Command snc-plugin-memory runs the memory plugin via the stdio plugin protocol.
package main

import (
	"github.com/taylor840326/server-node-checker-plugins/plugins/memory"
	"github.com/taylor840326/server-node-checker/pkg/plugin/pluginmain"
)

func main() { pluginmain.Main(memory.New) }
