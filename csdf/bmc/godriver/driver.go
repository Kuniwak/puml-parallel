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
	"slices"
	"strconv"
	"sync"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// unsupported are csdfirbmc's options the driver does not support yet, by
// name, each true when it takes no value.
var unsupported = []struct {
	name   string
	isBool bool
}{
	{"avoid", false}, {"within", false}, {"first", true}, {"all", true}, {"cone", true}, {"por", true}, {"symmetry", true},
	{"stats", true}, {"progress", false}, {"checkpoint", false}, {"checkpoint-every", false}, {"resume", false},
	{"random-walk", true}, {"walks", false}, {"max-depth", false}, {"seed", false}, {"weight-tsv", false},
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
}

func parse(args []string, stderr io.Writer) (*options, error) {
	o := &options{env: map[string]bool{}}
	fs := flag.NewFlagSet("driver", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.IntVar(&o.maxStates, "max-states", report.DefaultMaxStates, "stop after this many states")
	fs.IntVar(&o.jobs, "jobs", 1, "explore the states in this many goroutines; the report is the same")
	fs.Var(model.EnvFlag(o.env), "env", "give the function NAME of the environment the value true or false (repeatable)")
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
		if given[i].isSet() {
			return nil, fmt.Errorf("--%s: the driver does not support it yet", u.name)
		}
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
// deadlock or a broken invariant, 2 when it could not explore.
func Main(args []string, stdout, stderr io.Writer, m model.Model, needs model.Needs) int {
	o, err := parse(args, stderr)
	if err == nil {
		m, err = prepare(m, needs, o)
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

// prepare refuses --env as csdfirbmc refuses it and m lacking a part
// needs says the checks data needs, and is the model to explore: m, or,
// when the checks data leaves a function of the environment to --env, the
// model of its part of the environment in which --env gives the values.
func prepare(m model.Model, needs model.Needs, o *options) (model.Model, error) {
	if err := model.CheckEnvironment(needs.Declared, needs.LeftToEnv, o.env); err != nil {
		return nil, err
	}
	if err := needs.Check(m); err != nil {
		return nil, err
	}
	if len(needs.LeftToEnv) == 0 {
		return m, nil
	}
	return m.(model.Environment).WithEnvironment(o.env)
}

// parent is how the exploration first reached a state: the state before,
// -1 for an initial state, and the event.
type parent struct {
	prev  int
	event string
}

// exploration is the states met, by number, and how each was reached.
type exploration struct {
	m       model.Model
	max     int
	visited *value.Visited
	states  []model.State
	parents []parent
	result  report.Result
}

// Explore explores m breadth first, adding at most maxStates states, the
// pairs of jobs states asked at once; the result is the same with any
// jobs.
func Explore(m model.Model, maxStates, jobs int) (*report.Result, error) {
	x := &exploration{m: m, max: maxStates, visited: value.NewVisited(value.NewInterner())}
	initial, err := m.Initial()
	if err != nil {
		return nil, err
	}
	for _, s := range initial {
		if err := x.visit(s, parent{prev: -1}); err != nil {
			return nil, err
		}
	}
	for id := 0; id < len(x.states); {
		end := min(len(x.states), id+jobs)
		pairs, err := transitionsOf(m, x.states[id:end])
		if err != nil {
			return nil, err
		}
		for i, ts := range pairs {
			if err := x.expand(id+i, ts); err != nil {
				return nil, err
			}
		}
		id = end
	}
	x.result.States = len(x.states)
	return &x.result, nil
}

// transitionsOf are the pairs out of each of states, asked at once.
func transitionsOf(m model.Model, states []model.State) ([][]model.Transition, error) {
	out := make([][]model.Transition, len(states))
	errs := make([]error, len(states))
	var wg sync.WaitGroup
	for i, s := range states {
		wg.Go(func() { out[i], errs[i] = m.Transitions(s) })
	}
	wg.Wait()
	return out, errors.Join(errs...)
}

// expand takes the pairs ts out of the state id.
func (x *exploration) expand(id int, ts []model.Transition) error {
	nexts := slices.DeleteFunc(slices.Clone(ts), func(t model.Transition) bool { return t.Event == model.Tick })
	if len(ts) == 0 {
		if err := x.stuck(id); err != nil {
			return err
		}
	}
	for _, t := range nexts {
		if _, ok := x.visited.Find(t.Next.Key()); ok {
			continue
		}
		if len(x.states) >= x.max {
			x.result.Truncated = true
			continue
		}
		if err := x.visit(t.Next, parent{prev: id, event: t.Event}); err != nil {
			return err
		}
	}
	return nil
}

// stuck records the state id, with no pair: a deadlock, or a state a
// value beyond a sample gives a way out.
func (x *exploration) stuck(id int) error {
	witness := ""
	if b, ok := x.m.(model.BeyondSample); ok {
		var err error
		if witness, err = b.Witness(x.states[id]); err != nil {
			return err
		}
	}
	if witness == "" {
		x.result.Deadlocks = append(x.result.Deadlocks, x.finding(id))
	} else {
		x.result.BoundReached = append(x.result.BoundReached, report.BoundReached{Witness: witness, Finding: x.finding(id)})
	}
	return nil
}

// visit adds s, reached by p, unless met before, and checks the
// invariants of it.
func (x *exploration) visit(s model.State, p parent) error {
	id, added := x.visited.Add(s.Key())
	if !added {
		return nil
	}
	x.states = append(x.states, s)
	x.parents = append(x.parents, p)
	inv, ok := x.m.(model.Invariants)
	if !ok {
		return nil
	}
	broken, err := inv.Broken(s)
	if err != nil {
		return err
	}
	for _, name := range broken {
		x.result.Violations = append(x.result.Violations, report.Violation{Invariant: name, Finding: x.finding(id)})
	}
	return nil
}

func (x *exploration) finding(id int) report.Finding {
	var trace []string
	for p := x.parents[id]; p.prev >= 0; p = x.parents[p.prev] {
		trace = append(trace, p.event)
	}
	slices.Reverse(trace)
	s := x.states[id]
	return report.Finding{State: s.Control, Values: s.Values, Ghosts: s.Ghosts, Trace: trace}
}
