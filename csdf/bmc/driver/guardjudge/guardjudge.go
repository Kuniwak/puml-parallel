// Package guardjudge is the guard judge as a library function of a model
// (docs/COMPILED_MODEL.md, Drivers): it replays traces over the model and
// judges the guard items each covers (#552), which csdfircover traces
// -model reads. A main parses its options with csdf/bmc/cliflag and calls
// Run, and so does a test.
package guardjudge

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/guard"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
)

// Options are the guard judge's, with no default: the bound of the runs
// of each prefix of a trace, positive (guard.Replay).
type Options struct {
	MaxRuns int
}

// Judged is the line Run prints of a trace: its name, the number of the
// runs performing it (guard.Replay), those going on past its end by τ
// included, and the guard items every run covers (All) and some do
// (Some, guard.Judge).
type Judged struct {
	Trace string       `json:"trace"`
	Runs  int          `json:"runs"`
	All   []guard.Item `json:"all"`
	Some  []guard.Item `json:"some"`
}

// Run replays each of traces over m, within o.MaxRuns runs of each prefix, and
// prints a JSON line per trace in order (Judged). A trace of more runs is
// an error naming it, wrapping guard.ErrTooManyRuns, and so is one of an
// event the Go glue cannot read; it refuses a bound not positive.
func Run(ctx context.Context, m model.Model, o Options, traces []tracechk.Trace, stdout io.Writer) error {
	if o.MaxRuns <= 0 {
		return fmt.Errorf("guardjudge.Run: MaxRuns %d is not positive", o.MaxRuns)
	}
	enc := json.NewEncoder(stdout)
	for _, t := range traces {
		runs, err := guard.Replay(ctx, m, t.Events, o.MaxRuns)
		if err != nil {
			return fmt.Errorf("%s: %w", t.Name, err)
		}
		all, some, err := guard.Judge(m.Edges(), runs)
		if err != nil {
			return fmt.Errorf("%s: %w", t.Name, err)
		}
		if err := enc.Encode(Judged{Trace: t.Name, Runs: len(runs), All: nonNil(all), Some: nonNil(some)}); err != nil {
			return fmt.Errorf("guardjudge.Run: %w", err)
		}
	}
	return nil
}

// nonNil is items, [] of none, so a line writes no null.
func nonNil(items []guard.Item) []guard.Item {
	if items == nil {
		return []guard.Item{}
	}
	return items
}
