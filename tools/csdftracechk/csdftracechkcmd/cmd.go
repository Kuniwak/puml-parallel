package csdftracechkcmd

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/tools/tracechkcli"
)

func NewMainFunc() cli.MainFunc[*Options] {
	return tracechkcli.NewMainFunc(traceOnly)
}

// traceOnly takes a trace that states no refusal: csdftracechk checks
// traces, and failures are csdffailurechk's.
func traceOnly(t tracechk.Trace) error {
	if len(t.Refusals) > 0 {
		return fmt.Errorf("%s states refusals in its refuse column; csdftracechk checks traces only, and a trace with refusals is a set of failures for csdffailurechk", t.Name)
	}
	return nil
}
