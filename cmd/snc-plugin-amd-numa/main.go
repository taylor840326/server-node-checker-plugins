package main

import (
	"github.com/taylor840326/server-node-checker-plugins/plugins/amd-numa"
	"github.com/taylor840326/server-node-checker/pkg/plugin/pluginmain"
)

func main() { pluginmain.Main(amdnuma.New) }
