package checks

import (
	"slices"
	"sort"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// Summary is what a checks module reads and gives, as a glue answers
// checks carrying the checks data (docs/GLUE_PROTOCOL.md, The checks
// request): each type as a DOMAIN, each ghost's initial value and what
// each update of a ghost and each invariant reads, sorted, in order, and
// the functions of the environment given as functions.
type Summary struct {
	// Types are the values of each type, by name.
	Types map[string]Domain `json:"types"`
	// Environment says "function" of each function of the environment
	// decided or applied by a function.
	Environment map[string]string `json:"environment"`
	// Ghosts are the ghosts, in order.
	Ghosts []SummaryGhost `json:"ghosts"`
	// Invariants are the invariants, in order.
	Invariants []SummaryInvariant `json:"invariants"`
}

// SummaryGhost is a ghost of a Summary: its name, its initial value and,
// on each event that changes it, the names its update reads, sorted.
type SummaryGhost struct {
	Name    string              `json:"name"`
	Initial value.Wire          `json:"initial"`
	Updates map[string][]string `json:"updates"`
}

// SummaryInvariant is an invariant of a Summary: its name and the names it
// reads, sorted.
type SummaryInvariant struct {
	Name  string   `json:"name"`
	Reads []string `json:"reads"`
}

// Summary is the summary of m.
func (m Module) Summary() Summary {
	s := Summary{Types: m.Types, Environment: map[string]string{}, Ghosts: []SummaryGhost{}, Invariants: []SummaryInvariant{}}
	if s.Types == nil {
		s.Types = map[string]Domain{}
	}
	for _, g := range m.Ghosts {
		updates := map[string][]string{}
		for ev, u := range g.Updates {
			updates[ev] = sortedNames(u.Reads)
		}
		s.Ghosts = append(s.Ghosts, SummaryGhost{Name: g.Name, Initial: value.Wire{V: g.Initial}, Updates: updates})
	}
	for _, inv := range m.Invariants {
		s.Invariants = append(s.Invariants, SummaryInvariant{Name: inv.Name, Reads: sortedNames(inv.Reads)})
	}
	for name, given := range m.Environment {
		if given.decide != nil || given.apply != nil {
			s.Environment[name] = "function"
		}
	}
	return s
}

// sortedNames are names sorted, empty and not nil when there are none.
func sortedNames(names []string) []string {
	out := slices.Clone(names)
	if out == nil {
		out = []string{}
	}
	sort.Strings(out)
	return out
}
