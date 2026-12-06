package lint_test

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
)

func TestNewInputReadsADiagramInThePostModeNextStateFunc(t *testing.T) {
	// Setup
	source := strings.Join([]string{
		"@startuml",
		"' CSDF-POST-MODE next-state-func",
		`state "s0" as s0`,
		"s0 : n ; Nat",
		"[*] --> s0 : Init",
		`state "s1" as s1`,
		"s1 : n ; Nat",
		"s0 --> s1 : a ; ; Inc",
		"@enduml",
		"",
	}, "\n")

	// Execute
	findings := lint.Run(lint.DefaultRules(core.AsWritten), mustInput(t, "a.puml", []byte(source), coreio.NoLift))

	// Assert
	if len(findings) != 0 {
		t.Errorf("want no finding, got %+v", findings)
	}
}
