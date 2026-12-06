package csdftracechkcmd

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/tools/tracechkcli"
)

func NewMainFunc() cli.MainFunc[*Options] {
	return tracechkcli.NewMainFunc(tracechk.TraceOnly, "csdftracechk checks traces only, and a trace with refusals is a set of failures for csdffailurechk", violation)
}

// violation is the message of a run whose traces go against mode.
func violation(mode tracechk.Mode) string {
	switch {
	case mode.Expect() == tracechk.ExpectAbsent:
		return "some trace is a trace of the diagram whatever its clauses"
	case mode.Reading() == tracechk.ReadingMust:
		return "some trace is not a trace of the diagram even with every guard true, or the diagram may refuse its next event by internal choice whatever its clauses, so the requirement no-internal-refusal fails"
	case mode.Reading() == tracechk.ReadingMay:
		return "some trace is not a trace of the diagram even with every guard true"
	default:
		panic(fmt.Sprintf("csdftracechk: unknown mode %v", mode))
	}
}
