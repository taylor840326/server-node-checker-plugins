package main

import (
	"github.com/taylor840326/server-node-checker-plugins/plugins/dmi"
	"github.com/taylor840326/server-node-checker/pkg/plugin/pluginmain"
)

func main() { pluginmain.Main(dmi.New) }
