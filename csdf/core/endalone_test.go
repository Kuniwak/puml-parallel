package core

import "testing"

func TestEndAloneRefusesAnEndEdgeFromAStateWithAnotherEdgeOut(t *testing.T) {
	tests := map[string]struct {
		edges []OutEdge
		want  string
	}{
		"an event edge out": {
			edges: []OutEdge{{Src: "b", Name: "b --> a : back"}, {Src: "a", Name: "a --> b : go"}},
			want:  "the end edge from a leaves a state with another edge out, a --> b : go: a state that can terminate may refuse every other event, so that step to termination is a tau edge to a state of its own (docs/CLAUSE_DESIGN.md)",
		},
		"a tau edge out": {
			edges: []OutEdge{{Src: "a", Name: "a --> b : tau"}},
			want:  "the end edge from a leaves a state with another edge out, a --> b : tau: a state that can terminate may refuse every other event, so that step to termination is a tau edge to a state of its own (docs/CLAUSE_DESIGN.md)",
		},
		"a self-loop": {
			edges: []OutEdge{{Src: "a", Name: "a --> a : tick"}},
			want:  "the end edge from a leaves a state with another edge out, a --> a : tick: a state that can terminate may refuse every other event, so that step to termination is a tau edge to a state of its own (docs/CLAUSE_DESIGN.md)",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := EndAlone("the end edge from a", "a", tt.edges)

			// Assert
			if err == nil || err.Error() != tt.want {
				t.Errorf("EndAlone = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestEndAloneAcceptsAnEndEdgeFromAStateWithNoOtherEdgeOut(t *testing.T) {
	// Execute
	err := EndAlone("the end edge from b", "b", []OutEdge{{Src: "a", Name: "a --> b : go"}})

	// Assert
	if err != nil {
		t.Errorf("EndAlone = %v, want nil", err)
	}
}
