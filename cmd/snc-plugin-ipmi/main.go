package main

import (
	"github.com/taylor840326/server-node-checker-plugins/plugins/ipmi"
	"github.com/taylor840326/server-node-checker/pkg/plugin/pluginmain"
)

func main() { pluginmain.Main(ipmi.New) }
