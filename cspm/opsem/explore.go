package opsem

import (
	"cmp"
	"fmt"
	"slices"
)

// LTS is a process explored: its States, each the term it is written as,
// Init among them, and its transitions Trans, of each state in the order
// of the states, ordered by their labels and then by where they lead.
type LTS struct {
	States []string
	Init   int
	Trans  []Transition
}

// Transition is Src -Label-> Dst, between indices of States.
type Transition struct {
	Src, Dst int
	Label    Label
}

// Explore explores the process name defines, breadth first, refusing to
// reach more than maxStates states.
func (env *Env) Explore(name string, maxStates int) (*LTS, error) {
	if env.sets[name] {
		return nil, fmt.Errorf("opsem.Explore: %s is a set, not a process", name)
	}
	if _, ok := env.procs[name]; !ok {
		return nil, fmt.Errorf("opsem.Explore: %s is not a process defined", name)
	}
	l := &LTS{}
	index := map[string]int{}
	var queue []term
	add := func(t term) (int, error) {
		key := print(t)
		if i, ok := index[key]; ok {
			return i, nil
		}
		if len(l.States) >= maxStates {
			return 0, fmt.Errorf("opsem.Explore: %s reaches more than %d states", name, maxStates)
		}
		index[key] = len(l.States)
		l.States = append(l.States, key)
		queue = append(queue, t)
		return index[key], nil
	}
	if _, err := add(callTerm{name: name}); err != nil {
		return nil, err
	}
	for src := 0; src < len(queue); src++ {
		steps, err := env.steps(queue[src], map[string]bool{})
		if err != nil {
			return nil, fmt.Errorf("opsem.Explore: %w", err)
		}
		slices.SortFunc(steps, func(a, b step) int {
			return cmp.Or(cmp.Compare(a.label.Kind, b.label.Kind), cmp.Compare(a.label.Event, b.label.Event), cmp.Compare(print(a.to), print(b.to)))
		})
		for i, s := range steps {
			if i > 0 && s.label == steps[i-1].label && print(s.to) == print(steps[i-1].to) {
				continue
			}
			dst, err := add(s.to)
			if err != nil {
				return nil, err
			}
			l.Trans = append(l.Trans, Transition{Src: src, Dst: dst, Label: s.label})
		}
	}
	return l, nil
}
