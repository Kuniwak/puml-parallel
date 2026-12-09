package csdf_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
)

func TestEdgeSyntaxSaysWhichSeparatorsItWrites(t *testing.T) {
	tests := map[string]struct {
		label       string
		guard, post bool
	}{
		"an event alone (lower boundary value)": {label: "e"},
		"one separator":                         {label: "e ;", guard: true},
		"two separators":                        {label: "e ; ;", guard: true, post: true},
		"a guard (representative value)":        {label: "e ; $n > 0", guard: true},
		"a guard and a separator":               {label: "e ; $n > 0 ;", guard: true, post: true},
		"a guard and a post":                    {label: "e ; $n > 0 ; $n' == 0", guard: true, post: true},
		"one separator and trailing spaces":     {label: "e ;   ", guard: true},
		"two separators and trailing spaces":    {label: "e ; ;   ", guard: true, post: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			source := "@startuml\nstate \"A\" as a\n[*] --> a\na --> a : " + tt.label + "\n@enduml\n"

			// Execute
			tree, err := csdf.Parse("", strings.NewReader(source))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			var edge *cst.EdgeSyntax
			for _, e := range tree.Body {
				if x, ok := e.(*cst.EdgeSyntax); ok {
					edge = x
				}
			}
			if edge.WritesGuardSeparator() != tt.guard || edge.WritesPostSeparator() != tt.post {
				t.Errorf("want %v, %v, got %v, %v", tt.guard, tt.post, edge.WritesGuardSeparator(), edge.WritesPostSeparator())
			}
		})
	}
}

func TestStartEdgeSyntaxSaysWhetherItWritesItsSeparator(t *testing.T) {
	tests := map[string]struct {
		label string
		want  bool
	}{
		"no label (lower boundary value)": {label: "", want: false},
		"a separator alone":               {label: " :", want: true},
		"a post (representative value)":   {label: " : $n' == 0", want: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			source := "@startuml\nstate \"A\" as a\n[*] --> a" + tt.label + "\n@enduml\n"

			// Execute
			tree, err := csdf.Parse("", strings.NewReader(source))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			var start *cst.StartEdgeSyntax
			for _, e := range tree.Body {
				if x, ok := e.(*cst.StartEdgeSyntax); ok {
					start = x
				}
			}
			if start == nil {
				t.Fatal("want a start edge, got none")
			}
			if got := start.WritesPostSeparator(); got != tt.want {
				t.Errorf("want %v, got %v", tt.want, got)
			}
		})
	}
}
