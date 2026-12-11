package clause

import (
	"reflect"
	"testing"
)

func TestCalledApplicationsWritesAnApplicationAsTheLanguagesCall(t *testing.T) {
	n, m, k := Free{Name: "n"}, Free{Name: "m"}, Free{Name: "k"}
	tests := map[string]struct {
		parts []Part
		want  []Part
	}{
		"a variable argument, a hole": {
			parts: []Part{Text("x == "), Hole{Term: App{Fn: "next", Args: []Term{n}}}},
			want:  []Part{Text("x == next("), Hole{Term: n}, Text(")")},
		},
		"a literal and a call, their text": {
			parts: []Part{Hole{Term: App{Fn: "f", Args: []Term{Lit{Text: "1"}, App{Fn: "g", Args: []Term{n}}}}}},
			want:  []Part{Text("f(1, g("), Hole{Term: n}, Text("))")},
		},
		"an access argument, a hole of it": {
			parts: []Part{Hole{Term: App{Fn: "f", Args: []Term{Index{Map: m, Key: k}}}}},
			want:  []Part{Text("f("), Hole{Term: Index{Map: m, Key: k}}, Text(")")},
		},
		"no application, left as it is": {
			parts: []Part{Hole{Term: n}},
			want:  []Part{Hole{Term: n}},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := CalledApplications(AndOf(Atom{Parts: tt.parts}))

			// Assert
			if want := AndOf(Atom{Parts: tt.want}); !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}
