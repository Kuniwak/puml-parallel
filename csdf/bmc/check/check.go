// Package check is the bounded model checker over any model.Model, which
// the Go driver of emitted models (csdf/bmc/godriver) runs: a
// breadth-first traversal (csdf/bmc/bfs) whose findings it folds into
// csdfirbmc's result (csdf/bmc/report).
package check

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/bfs"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
)

// Explore explores m breadth first, adding at most maxStates states, the
// pairs of jobs states asked at once; the result is the same with any
// jobs. It is the breadth-first traversal (bfs.Traverse), the bounded
// model checker's visitor (visitor.visit) and its folder (folder.fold).
func Explore(m model.Model, maxStates, jobs int) (*report.Result, error) {
	initial, err := m.Initial()
	if err != nil {
		return nil, err
	}
	f := &folder{}
	r, err := bfs.Traverse(initial, maxStates, jobs, m.Transitions, model.Transition.Follow, visitor{m}.visit, f.fold)
	if err != nil {
		return nil, err
	}
	f.result.Truncated = r.Truncated
	f.result.States = r.Len()
	if rm, ok := m.(model.Removed); ok {
		f.result.Removed = rm.Removed()
	}
	return &f.result, nil
}

// found is what the bounded model checker finds at a state: the
// invariants it breaks and, when it has no pair, that it is stuck, a
// deadlock unless witness says the step a value beyond a sample enables.
type found struct {
	broken  []string
	stuck   bool
	witness string
}

// visitor is the bounded model checker's visitor of the states of m,
// called from several goroutines at once: it keeps nothing, and asks m's
// parts, which are safe for concurrent use (model.Model).
type visitor struct{ m model.Model }

func (v visitor) visit(s model.State, ts []model.Transition) (found, error) {
	var f found
	if inv, ok := v.m.(model.Invariants); ok {
		broken, err := inv.Broken(s)
		if err != nil {
			return found{}, err
		}
		f.broken = broken
	}
	if len(ts) > 0 {
		return f, nil
	}
	f.stuck = true
	if b, ok := v.m.(model.BeyondSample); ok {
		witness, err := b.Witness(s)
		if err != nil {
			return found{}, err
		}
		f.witness = witness
	}
	return f, nil
}

// folder folds what the visitor finds into csdfirbmc's result, each
// finding with a shortest trace reaching it.
type folder struct{ result report.Result }

func (x *folder) fold(id int, f found, r *bfs.Record[model.Transition]) error {
	for _, name := range f.broken {
		x.result.Violations = append(x.result.Violations, report.Violation{Invariant: name, Finding: finding(id, r)})
	}
	switch {
	case !f.stuck:
	case f.witness == "":
		x.result.Deadlocks = append(x.result.Deadlocks, finding(id, r))
	default:
		x.result.BoundReached = append(x.result.BoundReached, report.BoundReached{Witness: f.witness, Finding: finding(id, r)})
	}
	return nil
}

// finding is the state id as a finding, with the trace reaching it.
func finding(id int, r *bfs.Record[model.Transition]) report.Finding {
	var trace []string
	for _, t := range r.Path(id) {
		trace = append(trace, t.Event)
	}
	s := r.State(id)
	return report.Finding{State: s.Control, Values: s.Values, Ghosts: s.Ghosts, Trace: trace}
}
