package csdf

import "testing"

const withIncludes = `@startuml
state "a" as a <<promote>> {
  !include local/A.puml
}
!include local/B.puml
[*] --> a
@enduml
`

func TestIncludesAndStartLine(t *testing.T) {
	// Setup
	tree, err := Parse("", withIncludes)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	// Execute
	includes := Includes(tree.Body)
	start := StartLine(tree.Body)

	// Assert
	var args []string
	for _, p := range includes {
		args = append(args, p.Arg)
	}
	if len(args) != 2 || args[0] != "local/A.puml" || args[1] != "local/B.puml" {
		t.Errorf("Includes() args = %q, want [local/A.puml local/B.puml]", args)
	}
	if start != 6 {
		t.Errorf("StartLine() = %d, want 6", start)
	}
}
