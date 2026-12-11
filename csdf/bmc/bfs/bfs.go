// Package bfs is the breadth-first traversal of a model the drivers share
// (Traverse): the states met, numbered in the order met, each once, at
// most a bound of them, how each was first reached, the pairs of several
// states asked at once.
package bfs

import (
	"errors"
	"slices"
	"sync"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// Frontier is the states met, by number.
type Frontier struct {
	max     int
	key     Key
	visited *value.Visited
	states  []model.State
	// Truncated says the bound left a state out.
	Truncated bool
}

// Key is what a traversal tells a state by: two states of one key are
// one state met, the first kept as it was met.
type Key func(model.State) (value.State, error)

// AsItIs tells each state by itself.
func AsItIs(s model.State) (value.State, error) { return s.Key(), nil }

// ByRepresentative tells each state by the representative of it r gives
// (model.Labels.Symmetric), refusing a state r refuses.
func ByRepresentative(r model.Representative) Key {
	return func(s model.State) (value.State, error) {
		rep, err := r(s)
		if err != nil {
			return nil, err
		}
		return rep.Key(), nil
	}
}

// newFrontier is a frontier of no state telling states by key, adding at
// most maxStates by add.
func newFrontier(maxStates int, key Key) *Frontier {
	return &Frontier{max: maxStates, key: key, visited: value.NewVisited(value.NewInterner())}
}

// seed adds s, whatever the bound, unless met before; added says it was,
// id its number either way.
func (f *Frontier) seed(s model.State) (id int, added bool, err error) {
	k, err := f.key(s)
	if err != nil {
		return -1, false, err
	}
	id, added = f.visited.Add(k)
	if added {
		f.states = append(f.states, s)
	}
	return id, added, nil
}

// add adds s unless met before or the bound is reached, which Truncated
// then says; added says it was added.
func (f *Frontier) add(s model.State) (id int, added bool, err error) {
	met, err := f.met(s)
	if err != nil || met {
		return -1, false, err
	}
	if len(f.states) >= f.max {
		f.Truncated = true
		return -1, false, nil
	}
	return f.seed(s)
}

// met says whether s was met so far.
func (f *Frontier) met(s model.State) (bool, error) {
	k, err := f.key(s)
	if err != nil {
		return false, err
	}
	_, ok := f.visited.Find(k)
	return ok, nil
}

// Reduce chooses, at the state s, the transitions to follow of ts, those
// asked of it, given whether a state was met so far.
type Reduce[T any] func(s model.State, ts []T, met func(model.State) (bool, error)) ([]T, error)

// Every is the Reduce following every transition asked.
func Every[T any](_ model.State, ts []T, _ func(model.State) (bool, error)) ([]T, error) {
	return ts, nil
}

// Len is the number of states met.
func (f *Frontier) Len() int { return len(f.states) }

// State is the state numbered id.
func (f *Frontier) State(id int) model.State { return f.states[id] }

// AskError is what asking of the state numbered ID failed with, Err: of
// several states asked at once, the first in the order met is first.
type AskError struct {
	ID  int
	Err error
}

func (e *AskError) Error() string { return e.Err.Error() }

func (e *AskError) Unwrap() error { return e.Err }

// run asks ask of each state of f in the order met, jobs states at once
// from as many goroutines, and gives each answer to visit, in that order,
// which may add states to f; it ends when every state met is visited.
func run[T any](f *Frontier, jobs int, ask func(model.State) (T, error), visit func(id int, answer T) error) error {
	for id := 0; id < len(f.states); {
		end := min(len(f.states), id+jobs)
		answers := make([]T, end-id)
		errs := make([]error, end-id)
		var wg sync.WaitGroup
		for i, s := range f.states[id:end] {
			wg.Go(func() {
				if answers[i], errs[i] = ask(s); errs[i] != nil {
					errs[i] = &AskError{ID: id + i, Err: errs[i]}
				}
			})
		}
		wg.Wait()
		if err := errors.Join(errs...); err != nil {
			return err
		}
		for i, a := range answers {
			if err := visit(id+i, a); err != nil {
				return err
			}
		}
		id = end
	}
	return nil
}

// Step is how a traversal first reached a state: the state before, -1 for
// an initial state, and the transition out of it taken.
type Step[T any] struct {
	Prev int
	By   T
}

// Record is the states a traversal met, by number, and how it first
// reached each, from which a shortest path to a state is read.
type Record[T any] struct {
	*Frontier
	steps []Step[T]
}

// Step is how the state id was first reached.
func (r *Record[T]) Step(id int) Step[T] { return r.steps[id] }

// Path is the transitions taken from an initial state to the state id, in
// order: a shortest path, ties broken by the order of the traversal.
func (r *Record[T]) Path(id int) []T {
	var out []T
	for s := r.steps[id]; s.Prev >= 0; s = r.steps[s.Prev] {
		out = append(out, s.By)
	}
	slices.Reverse(out)
	return out
}

// reach adds s unless met before or the bound is reached, recording step,
// how it was reached.
func (r *Record[T]) reach(s model.State, step Step[T]) error {
	_, added, err := r.Frontier.add(s)
	if added {
		r.steps = append(r.steps, step)
	}
	return err
}

// expanded is a state expanded: its transitions and the visitor's answer.
type expanded[T, A any] struct {
	ts     []T
	answer A
}

// Traverse explores breadth first from the states initial, adding at most
// maxStates states besides them, jobs states expanded at once, each in a
// goroutine of its own. Each state met is expanded once: ask answers its
// transitions and visit what it finds of the state and its transitions,
// both called from several goroutines at once, in no order, so each must
// be safe for concurrent use. Then, one state at a time in the order met,
// fold folds visit's answer with the record so far, reduce chooses the
// transitions to follow of those asked, given whether a state was met
// so far, and the states they lead to, by follow, are added; a
// transition follow answers false of, as ✓, leads to none. Every state added is expanded, also when
// the bound stops the traversal. The record, and what fold is given, are
// the same with any jobs.
func Traverse[T, A any](
	initial []model.State, maxStates, jobs int, key Key,
	ask func(model.State) ([]T, error),
	follow func(T) (model.State, bool),
	reduce Reduce[T],
	visit func(model.State, []T) (A, error),
	fold func(id int, answer A, r *Record[T]) error,
) (*Record[T], error) {
	r := &Record[T]{Frontier: newFrontier(maxStates, key)}
	for _, s := range initial {
		_, added, err := r.seed(s)
		if err != nil {
			return nil, err
		}
		if added {
			r.steps = append(r.steps, Step[T]{Prev: -1})
		}
	}
	expand := func(s model.State) (expanded[T, A], error) {
		ts, err := ask(s)
		if err != nil {
			return expanded[T, A]{}, err
		}
		a, err := visit(s, ts)
		return expanded[T, A]{ts: ts, answer: a}, err
	}
	err := run(r.Frontier, jobs, expand, func(id int, e expanded[T, A]) error {
		if err := fold(id, e.answer, r); err != nil {
			return err
		}
		ts, err := reduce(r.State(id), e.ts, r.met)
		if err != nil {
			return err
		}
		for _, t := range ts {
			if next, ok := follow(t); ok {
				if err := r.reach(next, Step[T]{Prev: id, By: t}); err != nil {
					return err
				}
			}
		}
		return nil
	})
	return r, err
}
