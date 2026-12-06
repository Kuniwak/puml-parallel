// Package godriver is the Go driver of an emitted model
// (docs/GLUE_COMMANDS.md, Emitted models): it explores any model.Model
// breadth first and prints csdfirbmc's JSON report. It takes csdfirbmc's
// options of the exploration it supports, and refuses, with exit 2 before
// exploring, every other option of csdfirbmc and a model lacking a part
// the checks data needs.
package godriver

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
)

// cone is the refusal of --cone: no driver takes it, a pass over the
// diagram removing what the cone of influence leaves out.
var cone = refusal{name: "cone", isBool: true, why: "the driver takes no cone of influence; remove the variables outside it from the diagram first with csdfircone CHECKS < DIAGRAM.json"}

// unsupported are csdfirbmc's options the driver does not take.
var unsupported = []refusal{
	{name: "avoid", why: notYet}, {name: "within", why: notYet}, {name: "first", isBool: true, why: notYet}, {name: "all", isBool: true, why: notYet},
	cone,
	{name: "por", isBool: true, why: notYet}, {name: "symmetry", isBool: true, why: notYet},
	{name: "stats", isBool: true, why: notYet}, {name: "progress", why: notYet}, {name: "checkpoint", why: notYet}, {name: "checkpoint-every", why: notYet}, {name: "resume", why: notYet},
	{name: "random-walk", isBool: true, why: notYet}, {name: "walks", why: notYet}, {name: "max-depth", why: notYet}, {name: "seed", why: notYet}, {name: "weight-tsv", why: notYet},
}

// options are the driver's.
type options struct {
	common
	witness string
}

func parseOptions(args []string, stderr io.Writer) (*options, error) {
	o := &options{}
	json := true
	err := parse("driver", args, stderr, func(fs *flag.FlagSet) {
		o.common.declare(fs)
		fs.StringVar(&o.witness, "witness", "", "write under this directory, new or empty, a shortest trace covering each edge and each end, as csdftracechk reads a trace, in place of the report; needs the edge labels")
		fs.BoolVar(&json, "json", true, "print the report as JSON, the only form the driver prints")
	}, unsupported)
	if err != nil {
		return nil, err
	}
	if !json {
		return nil, errors.New("--json=false: the driver prints the JSON report only")
	}
	if err := o.common.check(); err != nil {
		return nil, err
	}
	return o, nil
}

// Main explores m by args, csdfirbmc's options of the exploration, needs
// saying the parts the checks data needs of m, and prints the report to
// stdout; the exit status: 0 when it found nothing, 1 when it found a
// deadlock or a broken invariant, 2 when it could not explore. With
// --witness it writes the witnesses of m in place of the report
// (writeWitnesses), with the exit status 0 unless it could not.
func Main(args []string, stdout, stderr io.Writer, m model.Model, needs model.Needs) int {
	o, err := parseOptions(args, stderr)
	if err == nil {
		m, err = needs.Prepare(m, o.env)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if o.witness != "" {
		return mainWitness(o, stdout, stderr, m)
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
