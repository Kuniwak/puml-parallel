package clause

import (
	"reflect"
	"testing"
)

func TestAtomLetBindsEachHintedHoleToAHoleNamedByItsHint(t *testing.T) {
	m, k, prio := Free{Name: "m"}, Free{Name: "k"}, Free{Name: "prio"}
	acc := Field{Of: Index{Map: m, Key: k}, Name: "prio"}
	accAfter := Field{Of: Index{Map: Free{Name: "m", Primed: true}, Key: k}, Name: "prio"}
	tests := map[string]struct {
		parts        []Part
		wantParts    []Part
		wantBindings []Binding
	}{
		"a hinted hole, by its hint": {
			parts:        []Part{Text("g("), Hole{Term: acc, Hint: "prio"}, Text(")")},
			wantParts:    []Part{Text("g("), Hole{Term: Free{Name: "prio"}}, Text(")")},
			wantBindings: []Binding{{Hole: Free{Name: "prio"}, Term: acc}},
		},
		"a hint after the step, primed": {
			parts:        []Part{Hole{Term: accAfter, Hint: "prio"}},
			wantParts:    []Part{Hole{Term: Free{Name: "prio", Primed: true}}},
			wantBindings: []Binding{{Hole: Free{Name: "prio", Primed: true}, Term: accAfter}},
		},
		"a hint another hole has, renamed apart": {
			parts:        []Part{Hole{Term: prio}, Hole{Term: acc, Hint: "prio"}},
			wantParts:    []Part{Hole{Term: prio}, Hole{Term: Free{Name: "prio2"}}},
			wantBindings: []Binding{{Hole: Free{Name: "prio2"}, Term: acc}},
		},
		"terms alike, one hole": {
			parts:        []Part{Hole{Term: acc, Hint: "prio"}, Hole{Term: acc, Hint: "prio"}},
			wantParts:    []Part{Hole{Term: Free{Name: "prio"}}, Hole{Term: Free{Name: "prio"}}},
			wantBindings: []Binding{{Hole: Free{Name: "prio"}, Term: acc}},
		},
		"no hinted hole, left as it is": {
			parts:     []Part{Hole{Term: prio}},
			wantParts: []Part{Hole{Term: prio}},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, bindings := AtomLet(Atom{Parts: tt.parts})

			// Assert
			if !reflect.DeepEqual(got, Atom{Parts: tt.wantParts}) || !reflect.DeepEqual(bindings, tt.wantBindings) {
				t.Errorf("AtomLet() = %+v, %+v; want %+v, %+v", got, bindings, tt.wantParts, tt.wantBindings)
			}
		})
	}
}
