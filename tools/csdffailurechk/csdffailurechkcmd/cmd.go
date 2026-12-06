package csdffailurechkcmd

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/tools/tracechkcli"
)

func NewMainFunc() cli.MainFunc[*Options] {
	return tracechkcli.NewMainFunc(tracechk.WithRefusals, "a failure needs one, and a trace alone is for csdftracechk", violation)
}

// violation is the message of a run whose failures go against mode.
func violation(mode tracechk.Mode) string {
	switch mode.Expect() {
	case tracechk.ExpectPresent:
		return "some trace is not a trace of the diagram even with every guard true, or states a refusal the diagram cannot make whatever its guards"
	case tracechk.ExpectAbsent:
		return "some trace, with its refusals, is present in the diagram whatever its clauses"
	default:
		panic(fmt.Sprintf("csdffailurechk: unknown expectation %d", mode.Expect()))
	}
}
