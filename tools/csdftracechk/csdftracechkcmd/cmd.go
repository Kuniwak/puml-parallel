package csdftracechkcmd

import (
	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/tools/tracechkcli"
)

func NewMainFunc() cli.MainFunc[*Options] {
	return tracechkcli.NewMainFunc(tracechk.TraceOnly, "csdftracechk checks traces only, and a trace with refusals is a set of failures for csdffailurechk")
}
