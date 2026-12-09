package godriver

import (
	"context"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/cliflag"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/driver/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
)

// mainCheck is the bounded model checker: it explores m by args,
// csdfirbmc's options of the exploration (cliflag.ParseCheck), and prints
// the report to stdout; the exit status: 0 when it found nothing, 1 when
// it found a deadlock or a broken invariant, 2 when it could not explore.
func mainCheck(ctx context.Context, args []string, stdout, stderr io.Writer, m model.Model) int {
	o, err := cliflag.ParseCheck(args, stderr)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	r, err := bmc.Run(ctx, m, bmc.Options{MaxStates: o.MaxStates, Jobs: o.Jobs, Env: o.Env, POR: o.POR})
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	var reductions []string
	if o.POR {
		reductions = append(reductions, "por")
	}
	report.WriteJSON(stdout, r, report.Report{Ghosts: m.Schema().Ghosts, Bound: o.MaxStates, Reductions: reductions})
	if r.Found() {
		return 1
	}
	return 0
}
