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
	typesFile, typeValuesFile := Emitted.layout.types.file(TypesFile), Emitted.layout.defs.file(TypeValuesFile)
	types := string(files[typesFile])
	for _, want := range []string{"case \"Prio\":\n\t\treturn value.Tuple(value.Int(0), value.Int(1))", "case \"Job\":\n\t\tpanic(&spec.Error{Kind: spec.TypeError,"} {
		if !strings.Contains(types, want) {
			t.Errorf("%s holds no %s:\n%s", typesFile, want, types)
		}
	}
	if strings.Contains(types, "FromWire") {
		t.Errorf("%s decodes the wire form:\n%s\nwant the values written as code", typesFile, types)
	}
	if !strings.Contains(string(files[typeValuesFile]), "func TypeValues(name string) *value.Value { return types.TypeValues(name) }") {
		t.Errorf("%s:\n%s\nwant TypeValues of the package types", typeValuesFile, files[typeValuesFile])
	}
}

func TestDumpedTypesSaysWhyAChecksModuleGivesNoTypes(t *testing.T) {
	tests := map[string]struct {
		defs, module, want string
	}{
		"its TYPES calling TypeValues": {
			defs:   "package defs\n\nimport \"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value\"\n\nfunc Prios() *value.Value { return TypeValues(\"Prio\") }\n",
			module: "package module\n\nimport (\n\t\"csdfgo/defs\"\n\n\t\"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks\"\n)\n\nfunc Module() checks.Module {\n\tdefs.Prios()\n\treturn checks.Module{}\n}\n",
			want:   "TypeValues(Prio) is called while the checks module gives its TYPES",
		},
		"the program exiting otherwise than 0": {
			defs:   "package defs\n",
			module: "package module\n\nimport \"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks\"\n\nfunc Module() checks.Module { panic(\"no module\") }\n",
			want:   "no module",
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			b := builder(t, t.TempDir())
			defs := []sourceFile{{path: "defs/defs.go", file: "defs.go", text: []byte(tc.defs)}}
			module := []sourceFile{{path: "module/module.go", file: "module.go", text: []byte(tc.module)}}

			// Execute
			_, err := b.dumpedTypes(t.Context(), defs, module)

			// Verify
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("dumpedTypes() error = %v, want one saying %q", err, tc.want)
			}
		})
	}
}
