package csdffailurechkcmd

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/tools/tracechkcli"
)

func NewMainFunc() cli.MainFunc[*Options] {
	return tracechkcli.NewMainFunc(someRefusal)
}

// someRefusal takes a trace that states a refusal: a failure is a trace with
// a set of events refused after it, and a trace alone is csdftracechk's.
func someRefusal(t tracechk.Trace) error {
	if len(t.Refusals) == 0 {
		return fmt.Errorf("%s states no refusal in a refuse column; a failure needs one, and a trace alone is for csdftracechk", t.Name)
	}
	return nil
}
