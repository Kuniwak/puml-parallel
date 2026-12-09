package cst

import "testing"

func TestPostModeLineSpellsTheDirectiveOfTheDiagramOrOfARepresentation(t *testing.T) {
	tests := map[string]struct{ representation, mode, want string }{
		"the diagram's own (representative value)": {mode: "predicate", want: "' CSDF-POST-MODE predicate"},
		"a representation's (boundary value)":      {representation: "ja", mode: "next-state-func", want: "' CSDF-POST-MODE ja next-state-func"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := PostModeLine(tt.representation, tt.mode)

			// Assert
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
