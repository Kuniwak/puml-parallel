package clause

import (
	"reflect"
	"testing"
)

func TestHintedAccessesHintsAnAccessHoleByItsLastName(t *testing.T) {
	m, k := Free{Name: "m"}, Free{Name: "k"}
	tests := map[string]struct {
		hole Hole
		want Hole
	}{
		"a field, by the field's name":                      {Hole{Term: Field{Of: Index{Map: m, Key: k}, Name: "prio"}}, Hole{Term: Field{Of: Index{Map: m, Key: k}, Name: "prio"}, Hint: "prio"}},
		"an entry, by its map's name renamed apart from it": {Hole{Term: Index{Map: m, Key: k}}, Hole{Term: Index{Map: m, Key: k}, Hint: "m2"}},
		"a variable, left as it is":                         {Hole{Term: m}, Hole{Term: m}},
		"a hinted hole, left as it is":                      {Hole{Term: Index{Map: m, Key: k}, Hint: "x"}, Hole{Term: Index{Map: m, Key: k}, Hint: "x"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := HintedAccesses(AndOf(Atom{Parts: []Part{Text("g("), tt.hole, Text(")")}}))

			// Assert
			want := AndOf(Atom{Parts: []Part{Text("g("), tt.want, Text(")")}})
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}
