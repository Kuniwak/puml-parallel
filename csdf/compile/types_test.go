package compile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEmitWritesTypeValuesCallingTheFunctionOfEachTypeInTheScopeOfTheDefinitions(t *testing.T) {
	// Setup
	b := builder(t, t.TempDir())
	defs := filepath.Join(t.TempDir(), "defs.go")
	if err := os.WriteFile(defs, []byte("package defs\n\nimport \"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks\"\n\nfunc Prios() checks.Domain { return checks.Listed() }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	checks := []byte(`{"csdf-checks": 2, "types": {"Prio": "Prios"}}`)

	// Execute
	files, err := b.Emit(t.Context(), EmitInputs{Diagram: inputs(t, exampleDiagram, "").Diagram, Defs: []string{defs}, Checks: checks})

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	typeValuesFile := Emitted.layout.defs.file(TypeValuesFile)
	if got, want := string(files[typeValuesFile]), "case \"Prio\":\n\t\treturn checks.TypeValuesOf(name, Prios())"; !strings.Contains(got, want) {
		t.Errorf("%s holds no %s:\n%s", typeValuesFile, want, got)
	}
}

func TestTypeValuesIsRefusedWhileAChecksModuleWrittenInGoGivesTheChecks(t *testing.T) {
	// Execute
	got := string(moduleTypeValuesSource("example.com/m", buildLayout().defs))

	// Verify
	if want := "a checks module written in Go gives the checks"; !strings.Contains(got, want) {
		t.Errorf("TypeValues:\n%s\nwant it refused, saying %q", got, want)
	}
}
