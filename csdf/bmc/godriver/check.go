package godriver

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
)

// checkRefusals are csdfirbmc's options the bounded model checker does
// not take.
var checkRefusals = slices.Concat([]refusal{
	{name: "avoid", why: notYet}, {name: "within", why: notYet}, {name: "first", isBool: true, why: notYet}, {name: "all", isBool: true, why: notYet},
	cone,
	{name: "por", isBool: true, why: notYet}, {name: "symmetry", isBool: true, why: notYet},
	{name: "stats", isBool: true, why: notYet}, {name: "progress", why: notYet}, {name: "checkpoint", why: notYet}, {name: "checkpoint-every", why: notYet}, {name: "resume", why: notYet},
}, randomWalk)

// parseCheck reads the bounded model checker's options.
func parseCheck(args []string, stderr io.Writer) (*common, error) {
	o := &common{}
	json := true
	err := parse("driver", args, stderr, func(fs *flag.FlagSet) {
		o.declare(fs)
		fs.BoolVar(&json, "json", true, "print the report as JSON, the only form the driver prints")
	}, checkRefusals)
	if err != nil {
		return nil, err
	}
	if !json {
		return nil, errors.New("--json=false: the driver prints the JSON report only")
	}
	if err := o.check(); err != nil {
		return nil, err
	}
	return o, nil
}

// mainCheck is the bounded model checker: it explores m by args,
// csdfirbmc's options of the exploration, needs saying the parts the
// checks data needs of m, and prints the report to stdout; the exit
// status: 0 when it found nothing, 1 when it found a deadlock or a broken
// invariant, 2 when it could not explore.
func mainCheck(args []string, stdout, stderr io.Writer, m model.Model, needs model.Needs) int {
	o, err := parseCheck(args, stderr)
	if err == nil {
		m, err = needs.Prepare(m, o.env)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	r, err := Explore(m, o.maxStates, o.jobs)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	report.WriteJSON(stdout, r, report.Report{Ghosts: m.Ghosts(), Bound: o.maxStates})
	if len(r.Deadlocks) > 0 || len(r.Violations) > 0 {
		return 1
	}
	return 0
}
