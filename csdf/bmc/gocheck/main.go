// Package gocheck is csdfirbmc's CLI over a walk whose side is compiled in
// (docs/GO_GLUE.md, The executable): it reads csdfirbmc's arguments, walks
// with csdf/bmc/explore and reports what it found as csdfirbmc does, in
// text or in JSON (csdf/bmc/report).
package gocheck

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/inprocess"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
)

// options are the arguments of csdfirbmc the executable takes.
type options struct {
	diagram   string
	maxStates int
	env       map[string]bool
	json, all bool
	cone, por bool
	symmetry  bool
	stats     bool
}

// reductions are the reductions o asks for, by csdfirbmc's names in its
// order.
func (o *options) reductions() []string {
	var out []string
	if o.cone {
		out = append(out, "cone")
	}
	if o.por {
		out = append(out, "por")
	}
	if o.symmetry {
		out = append(out, "symmetry")
	}
	return out
}

// envFlag is --env NAME=true|false, repeatable.
type envFlag map[string]bool

func (e envFlag) String() string { return "" }

func (e envFlag) Set(s string) error {
	name, b, ok := strings.Cut(s, "=")
	if !ok || name == "" || (b != "true" && b != "false") {
		return fmt.Errorf("%q is not NAME=true|false", s)
	}
	e[name] = b == "true"
	return nil
}

func parse(args []string, stderr io.Writer) (*options, error) {
	o := &options{env: map[string]bool{}}
	fs := flag.NewFlagSet("csdfirbmc", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: csdfirbmc-go <diagram.json> [--max-states N] [--env NAME=true|false]... [--all] [--json] [--cone] [--por] [--symmetry] [--stats]")
	}
	fs.IntVar(&o.maxStates, "max-states", report.DefaultMaxStates, "stop after this many states")
	fs.Var(envFlag(o.env), "env", "give the declared function NAME the value true or false (repeatable)")
	fs.BoolVar(&o.json, "json", false, "print the result as JSON")
	fs.BoolVar(&o.all, "all", false, "list every finding instead of one per shape with a count")
	fs.BoolVar(&o.cone, "cone", false, "leave out the variables outside the cone of influence: fewer states, the same findings")
	fs.BoolVar(&o.por, "por", false, "take the transitions of an instance that moves independently alone: fewer states, the same findings")
	fs.BoolVar(&o.symmetry, "symmetry", false, "store a state by one renaming of the IDs of the types the checks module's SYMMETRIC lists: fewer states, the same findings")
	fs.BoolVar(&o.stats, "stats", false, "print what each edge took: the values tried, pruned and checked")
	positional, err := parseInterspersed(fs, args)
	if err != nil {
		return nil, err
	}
	switch len(positional) {
	case 0:
		return nil, fmt.Errorf("give the diagram, as csdfpromote -format json prints it")
	case 1:
		o.diagram = positional[0]
	default:
		return nil, fmt.Errorf("one diagram is walked, not also %s", strings.Join(positional[1:], " "))
	}
	return o, nil
}

// parseInterspersed parses args by fs, the flags before, between and
// after the positional arguments, which it gives in order.
func parseInterspersed(fs *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		if fs.NArg() == 0 {
			return positional, nil
		}
		positional = append(positional, fs.Arg(0))
		args = fs.Args()[1:]
	}
}

// Main is csdfirbmc on args with the side atoms and module answer by, its
// output written to stdout and stderr; the exit status: 0 when the walk
// found nothing, 1 when it found a deadlock or a broken invariant, 2 when
// it could not walk. With the first argument next, it is csdfirbmc next on
// the rest (mainNext).
func Main(args []string, stdout, stderr io.Writer, atoms inprocess.Atoms, module inprocess.Module) int {
	if len(args) > 0 && args[0] == "next" {
		return mainNext(args[1:], stdout, stderr, atoms, module.Checks, os.ReadFile)
	}
	o, err := parse(args, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "csdfirbmc: %v\n", err)
		return 2
	}
	data, err := os.ReadFile(o.diagram)
	if err != nil {
		fmt.Fprintf(stderr, "csdfirbmc: %v\n", err)
		return 2
	}
	opts := explore.Options{MaxStates: o.maxStates, Env: o.env, Cone: o.cone, POR: o.por, Stats: o.stats}
	if o.symmetry {
		p, err := module.Parse()
		if err != nil {
			fmt.Fprintf(stderr, "csdfirbmc: %v\n", err)
			return 2
		}
		opts.Symmetry = &explore.Symmetry{TellsApart: p.AtomTellsApart, ModuleTellsApart: p.TellsApart, EnvironmentTellsApart: p.EnvironmentTellsApart}
	}
	r, err := inprocess.Walk(data, atoms, module, opts)
	if err != nil {
		fmt.Fprintf(stderr, "csdfirbmc: %v\n", err)
		return 2
	}
	rep := report.Report{Ghosts: module.Checks.GhostNames(), Bound: o.maxStates, All: o.all, Reductions: o.reductions()}
	if o.json {
		report.WriteJSON(stdout, r, rep)
	} else {
		report.WriteText(stdout, r, rep)
	}
	if len(r.Deadlocks) > 0 || len(r.Violations) > 0 {
		return 1
	}
	return 0
}
