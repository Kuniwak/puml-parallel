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
	"strconv"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/cliflag"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
)

// unsupportedOption is an option of csdfirbmc the driver does not take:
// its name, true when it takes no value, and, for one a pass over the
// diagram gives instead, what to run.
type unsupportedOption struct {
	name    string
	isBool  bool
	instead string
}

// unsupported are csdfirbmc's options the driver does not take.
var unsupported = []unsupportedOption{
	{name: "avoid"}, {name: "within"}, {name: "first", isBool: true}, {name: "all", isBool: true},
	{name: "cone", isBool: true, instead: "the driver takes no cone of influence; remove the variables outside it from the diagram first with csdfircone CHECKS < DIAGRAM.json"},
	{name: "por", isBool: true}, {name: "symmetry", isBool: true},
	{name: "stats", isBool: true}, {name: "progress"}, {name: "checkpoint"}, {name: "checkpoint-every"}, {name: "resume"},
	{name: "random-walk", isBool: true}, {name: "walks"}, {name: "max-depth"}, {name: "seed"}, {name: "weight-tsv"},
}

// refused is an option the driver does not support: given says it was.
type refused struct {
	isBool bool
	given  *bool
}

func (r refused) String() string   { return "" }
func (r refused) IsBoolFlag() bool { return r.isBool }
func (r refused) Set(string) error { *r.given = true; return nil }
func (r refused) isSet() bool      { return *r.given }

// options are the driver's.
type options struct {
	maxStates int
	jobs      int
	env       map[string]bool
	witness   string
}

func parse(args []string, stderr io.Writer) (*options, error) {
	o := &options{env: map[string]bool{}}
	fs := flag.NewFlagSet("driver", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.IntVar(&o.maxStates, "max-states", report.DefaultMaxStates, "stop after this many states")
	fs.IntVar(&o.jobs, "jobs", 1, "explore the states in this many goroutines; the report is the same")
	fs.Var(cliflag.Env(o.env), "env", cliflag.EnvUsage)
	fs.StringVar(&o.witness, "witness", "", "write under this directory, new or empty, a shortest trace covering each edge and each end, as csdftracechk reads a trace, in place of the report; needs the edge labels")
	var json bool
	fs.BoolVar(&json, "json", true, "print the report as JSON, the only form the driver prints")
	given := make([]refused, len(unsupported))
	for i, u := range unsupported {
		given[i] = refused{isBool: u.isBool, given: new(bool)}
		fs.Var(given[i], u.name, "not supported yet; refused")
	}
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	for i, u := range unsupported {
		if !given[i].isSet() {
			continue
		}
		if u.instead != "" {
			return nil, fmt.Errorf("--%s: %s", u.name, u.instead)
		}
		return nil, fmt.Errorf("--%s: the driver does not support it yet", u.name)
	}
	if fs.NArg() > 0 {
		return nil, fmt.Errorf("the model carries its diagram; %s is not taken", strconv.Quote(fs.Arg(0)))
	}
	if !json {
		return nil, errors.New("--json=false: the driver prints the JSON report only")
	}
	if o.maxStates <= 0 {
		return nil, fmt.Errorf("--max-states %d is not positive", o.maxStates)
	}
	if o.jobs <= 0 {
		return nil, fmt.Errorf("--jobs %d is not positive", o.jobs)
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
	o, err := parse(args, stderr)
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
