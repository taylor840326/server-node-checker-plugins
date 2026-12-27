package main

import (
	"github.com/taylor840326/server-node-checker-plugins/plugins/nic-link"
	"github.com/taylor840326/server-node-checker/pkg/plugin/pluginmain"
)

func main() { pluginmain.Main(niclink.New) }
