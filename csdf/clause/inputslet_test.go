package clause

import (
	"reflect"
	"testing"
)

func TestInputsLetBindsEachGivenAccessToAHoleNamedByItsLastName(t *testing.T) {
	cs, k, job := Free{Name: "cs"}, Free{Name: "k"}, Free{Name: "job"}
	n := Field{Of: Index{Map: cs, Key: k}, Name: "n"}
	tests := map[string]struct {
		in           []Term
		wantIn       []Term
		wantBindings []Binding
	}{
		"a field, by its name": {
			in:           []Term{n},
			wantIn:       []Term{Free{Name: "n"}},
			wantBindings: []Binding{{Hole: Free{Name: "n"}, Term: n}},
		},
		"the same access twice, one hole as a let of an atom gives it": {
			in:           []Term{n, n},
			wantIn:       []Term{Free{Name: "n"}, Free{Name: "n"}},
			wantBindings: []Binding{{Hole: Free{Name: "n"}, Term: n}},
		},
		"a variable, left as it is": {
			in:     []Term{cs},
			wantIn: []Term{cs},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			b := Builtin{Op: OpInputs, Function: "Jobs", Inputs: len(tt.in), Args: append(append([]Term{}, tt.in...), job)}

			// Execute
			got, bindings := InputsLet(b)

			// Assert
			want := Builtin{Op: OpInputs, Function: "Jobs", Inputs: len(tt.in), Args: append(append([]Term{}, tt.wantIn...), job)}
			if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(bindings, tt.wantBindings) {
				t.Errorf("InputsLet() = %+v, %+v; want %+v, %+v", got, bindings, want, tt.wantBindings)
			}
		})
	}
}
