package csdf

import (
	"slices"
	"strings"
	"testing"
)

func TestIncludes(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   []string
	}{
		{"no includes", "@startuml\n[*] --> a\n@enduml\n", nil},
		{"top-level", "@startuml\n!include local/B.puml\n[*] --> a\n@enduml\n", []string{"local/B.puml"}},
		{"nested", "@startuml\nstate \"a\" as a <<promote>> {\n  !include local/A.puml\n}\n[*] --> a\n' CSDF-POST-MODE predicate\n@enduml\n", []string{"local/A.puml"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			tree, err := Parse("", strings.NewReader(c.source))
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			// Execute
			got := Includes(tree.Body)

			// Assert
			var args []string
			for _, p := range got {
				args = append(args, p.Arg)
			}
			if !slices.Equal(args, c.want) {
				t.Errorf("Includes() args = %q, want %q", args, c.want)
			}
		})
	}
}

func TestStartLine(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   int
	}{
		{"start edge", "@startuml\nstate \"a\" as a\n[*] --> a\n@enduml\n", 3},
		{"no start edge", "@startuml\nstate \"a\" as a\n@enduml\n", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			tree, err := Parse("", strings.NewReader(c.source))
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			// Execute
			got := StartLine(tree.Body)

			// Assert
			if got != c.want {
				t.Errorf("StartLine() = %d, want %d", got, c.want)
			}
		})
	}
}
