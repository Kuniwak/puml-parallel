package csdffailurechkcmd

import (
	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/tools/tracechkcli"
)

func NewMainFunc() cli.MainFunc[*Options] {
	return tracechkcli.NewMainFunc(tracechk.WithRefusals, "a failure needs one, and a trace alone is for csdftracechk")
}
