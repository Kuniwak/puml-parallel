package core

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

// brokenBy is a well-formed diagram, of states a and b and the edge from a
// to b on go, with that edge guarded by g, and then changed by change.
func brokenBy(g clause.Formula, change func(*Diagram)) *Diagram {
	d := &Diagram{
		States: []string{"a", "b"},
		Init:   "a",
		Edges:  []Edge{{Src: "a", Dst: "b", Event: Event{Channel: "go"}, Guard: clause.And{Conjuncts: []clause.Formula{g}}}},
	}
	change(d)
	return d
}

func TestEachRuleRefusesTheDiagramBreakingIt(t *testing.T) {
	yes := clause.Atom{Parts: []clause.Part{clause.Text("true")}}
	same := func(*Diagram) {}
	family := FamilyStates{Map: "m", Key: "k", Init: "i", States: []string{"i", "s"}}
	at := clause.Builtin{Op: clause.OpAt, Args: []clause.Term{clause.Index{Map: clause.Free{Name: "m"}, Key: clause.Free{Name: "k"}}}, States: []string{"z"}}
	tests := map[string]struct {
		rule func(*Diagram) error
		d    *Diagram
	}{
		"a state named but not declared": {
			rule: (*Diagram).StatesDeclared,
			d:    brokenBy(yes, func(d *Diagram) { d.Init = "c" }),
		},
		"two families of one map": {
			rule: (*Diagram).FamiliesWellFormed,
			d: brokenBy(yes, func(d *Diagram) {
				d.Vars = map[string][]string{"a": {"m"}}
				d.Families = []FamilyStates{family, family}
			}),
		},
		"a state named by no identifier": {
			rule: (*Diagram).NamesWellFormed,
			d:    brokenBy(yes, func(d *Diagram) { d.States, d.Init, d.Edges = []string{"1a"}, "1a", nil }),
		},
		"a clause with an empty atom": {
			rule: (*Diagram).ClausesWellFormed,
			d:    brokenBy(clause.Atom{}, same),
		},
		"an end edge beside another edge out": {
			rule: (*Diagram).EndsAlone,
			d:    brokenBy(yes, func(d *Diagram) { d.Ends = []End{{Src: "a"}} }),
		},
		"an @at at a state of no family's": {
			rule: (*Diagram).AtsWellFormed,
			d: brokenBy(at, func(d *Diagram) {
				d.Vars = map[string][]string{"a": {"m", "k"}}
				d.Families = []FamilyStates{family}
			}),
		},
		"a guard reading a name nothing binds": {
			rule: (*Diagram).NamesBound,
			d:    brokenBy(clause.Atom{Parts: []clause.Part{clause.Hole{Term: clause.Free{Name: "x"}}}}, same),
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := tt.rule(tt.d)
			whole := tt.d.WellFormed()

			// Assert
			if err == nil {
				t.Fatalf("the rule = nil, want an error")
			}
			if whole == nil || whole.Error() != err.Error() {
				t.Errorf("WellFormed() = %v, want %v, the rule's", whole, err)
			}
		})
	}
}
