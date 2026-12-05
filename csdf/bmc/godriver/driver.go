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

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gocheck"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// unsupported are csdfirbmc's options the driver does not support yet, by
// name, each true when it takes no value.
var unsupported = []struct {
	name   string
	isBool bool
}{
	{"env", false}, {"avoid", false}, {"first", true}, {"all", true}, {"cone", true}, {"por", true}, {"symmetry", true},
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
}

func parse(args []string, stderr io.Writer) (*options, error) {
	o := &options{}
	fs := flag.NewFlagSet("driver", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.IntVar(&o.maxStates, "max-states", explore.DefaultMaxStates, "stop after this many states")
	fs.IntVar(&o.jobs, "jobs", 1, "explore the states in this many goroutines; the report is the same")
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

// check refuses m lacking a part needs says the checks data needs.
func check(m model.Model, needs model.Needs) error {
	if _, ok := m.(model.Invariants); needs.Invariants && !ok {
		return errors.New("the checks data gives invariants, and the model has no part of the invariants")
	}
	if _, ok := m.(model.BeyondSample); needs.BeyondSample && !ok {
		return errors.New("the checks data gives a sample, and the model has no part beyond the sample")
	}
	return nil
}

// Main explores m by args, csdfirbmc's options of the exploration, needs
// saying the parts the checks data needs of m, and prints the report to
// stdout; the exit status: 0 when it found nothing, 1 when it found a
// deadlock or a broken invariant, 2 when it could not explore.
func Main(args []string, stdout, stderr io.Writer, m model.Model, needs model.Needs) int {
	o, err := parse(args, stderr)
	if err == nil {
		err = check(m, needs)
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
	gocheck.WriteJSON(stdout, r, gocheck.Report{Ghosts: m.Ghosts(), Bound: o.maxStates})
	if len(r.Deadlocks) > 0 || len(r.Violations) > 0 {
		return 1
	}
	return 0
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
	result  explore.Result
}

// Explore explores m breadth first, adding at most maxStates states, the
// pairs of jobs states asked at once; the result is the same with any
// jobs.
func Explore(m model.Model, maxStates, jobs int) (*explore.Result, error) {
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
		if _, ok := x.visited.Find(key(t.Next)); ok {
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
		x.result.BoundReached = append(x.result.BoundReached, explore.BoundReached{Witness: witness, Finding: x.finding(id)})
	}
	return nil
}

// key is what a state is stored by.
func key(s model.State) value.State {
	return slices.Concat(value.State{value.String(s.Control)}, s.Values, s.Ghosts)
}

// visit adds s, reached by p, unless met before, and checks the
// invariants of it.
func (x *exploration) visit(s model.State, p parent) error {
	id, added := x.visited.Add(key(s))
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
		x.result.Violations = append(x.result.Violations, explore.Violation{Invariant: name, Finding: x.finding(id)})
	}
	return nil
}

func (x *exploration) finding(id int) explore.Finding {
	var trace []string
	for p := x.parents[id]; p.prev >= 0; p = x.parents[p.prev] {
		trace = append(trace, p.event)
	}
	slices.Reverse(trace)
	s := x.states[id]
	return explore.Finding{State: s.Control, Values: s.Values, Ghosts: s.Ghosts, Trace: trace}
}
