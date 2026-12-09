package compile

import (
	"strings"
	"testing"
)

func TestEmitWritesThePackageOfTypesAndTypeValuesInTheScopeOfTheDefinitions(t *testing.T) {
	// Setup
	b := builder(t, t.TempDir())
	checks := []byte(`{"csdf-checks": 1, "types": {"Prio": {"sample": {"values": [0, 1], "beyond": {"values": [2]}}}, "Job": {"on_demand_record": [{"name": "n", "domain": {"type": "Prio"}}]}}}`)

	// Execute
	files, err := b.Emit(t.Context(), EmitInputs{Diagram: inputs(t, exampleDiagram, "").Diagram, Checks: checks})

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	types := string(files[TypesFile])
	for _, want := range []string{"case \"Prio\":\n\t\treturn wire(\"{\\\"tuple\\\":[0,1]}\")", "case \"Job\":\n\t\tpanic(&spec.Error{Kind: spec.TypeError,"} {
		if !strings.Contains(types, want) {
			t.Errorf("%s holds no %s:\n%s", TypesFile, want, types)
		}
	}
	if !strings.Contains(string(files[TypeValuesFile]), "func TypeValues(name string) *value.Value { return types.TypeValues(name) }") {
		t.Errorf("%s:\n%s\nwant TypeValues of the package types", TypeValuesFile, files[TypeValuesFile])
	}
}
