// Package bfs is the breadth-first exploration of a model the drivers
// share: the states met, numbered in the order met, each once, at most a
// bound of them, the pairs of several states asked at once.
package bfs

import (
	"errors"
	"sync"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// Frontier is the states met, by number.
type Frontier struct {
	max     int
	visited *value.Visited
	states  []model.State
	// Truncated says the bound left a state out.
	Truncated bool
}

// New is a frontier of no state, adding at most maxStates by Add.
func New(maxStates int) *Frontier {
	return &Frontier{max: maxStates, visited: value.NewVisited(value.NewInterner())}
}

// Seed adds s, whatever the bound, unless met before; added says it was,
// id its number either way.
func (f *Frontier) Seed(s model.State) (id int, added bool) {
	id, added = f.visited.Add(s.Key())
	if added {
		f.states = append(f.states, s)
	}
	return id, added
}

// Add adds s unless met before or the bound is reached, which Truncated
// then says; added says it was added.
func (f *Frontier) Add(s model.State) (id int, added bool) {
	if id, ok := f.visited.Find(s.Key()); ok {
		return id, false
	}
	if len(f.states) >= f.max {
		f.Truncated = true
		return -1, false
	}
	return f.Seed(s)
}

// Len is the number of states met.
func (f *Frontier) Len() int { return len(f.states) }

// State is the state numbered id.
func (f *Frontier) State(id int) model.State { return f.states[id] }

// Run asks ask of each state of f in the order met, jobs states at once
// from as many goroutines, and gives each answer to visit, in that order,
// which may add states to f; it ends when every state met is visited.
func Run[T any](f *Frontier, jobs int, ask func(model.State) (T, error), visit func(id int, answer T) error) error {
	for id := 0; id < len(f.states); {
		end := min(len(f.states), id+jobs)
		answers := make([]T, end-id)
		errs := make([]error, end-id)
		var wg sync.WaitGroup
		for i, s := range f.states[id:end] {
			wg.Go(func() { answers[i], errs[i] = ask(s) })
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
