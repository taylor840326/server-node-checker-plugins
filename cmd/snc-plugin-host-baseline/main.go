package main

import (
	"github.com/taylor840326/server-node-checker-plugins/plugins/host-baseline"
	"github.com/taylor840326/server-node-checker/pkg/plugin/pluginmain"
)

func main() { pluginmain.Main(hostbaseline.New) }
