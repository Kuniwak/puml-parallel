package core

import "testing"

func TestEdgeOutOfFindsTheFirstEdgeOutOfAState(t *testing.T) {
	tests := map[string]struct {
		src    string
		srcs   []string
		want   int
		wantOK bool
	}{
		"another edge out":              {src: "a", srcs: []string{"b", "a", "a"}, want: 1, wantOK: true},
		"no other edge out":             {src: "c", srcs: []string{"b", "a"}, want: -1, wantOK: false},
		"no edge in the diagram at all": {src: "a", srcs: nil, want: -1, wantOK: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, ok := EdgeOutOf(tt.src, tt.srcs)

			// Assert
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("EdgeOutOf = %d, %v, want %d, %v", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestEndBesideErrorGivesTheReason(t *testing.T) {
	// Setup
	err := &EndBesideError{End: "the end edge from a", Edge: "a --> b : go"}

	// Execute
	got := err.Error()

	// Assert
	want := "the end edge from a leaves a state with another edge out, a --> b : go: a state that can terminate may refuse every other event, so that step to termination is a tau edge to a state of its own (docs/CLAUSE_DESIGN.md)"
	if got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}
