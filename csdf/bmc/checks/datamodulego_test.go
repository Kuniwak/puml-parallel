package checks

import (
	"strings"
	"testing"
)

func defsCall(name string, args []string) string {
	return "defs." + name + "(" + strings.Join(args, ", ") + ")"
}

func TestWriteModuleWritesTheModuleOfTheDataAsGoCallingEachFunction(t *testing.T) {
	// Execute
	m, err := someData(t).WriteModule(someFunctions(), defsCall)

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"ID": defs.Ids()`,
		`Symmetric: []string{"ID"}`,
		`{Name: "total", Initial: defs.Zero(), Updates: map[string]checks.Update{"add": {Reads: []string{"total", "n"}, Fn: func(b protocol.Binding) *value.Value { return defs.added(b["total"], b["n"]) }}}}`,
		`{Name: "small", Reads: []string{"total"}, Holds: func(b protocol.Binding) bool { return defs.is_small(b["total"]) }}`,
		`"$_0 fits": checks.Decide(func(args ...*value.Value) bool { return defs.fits(args[0]) })`,
		`"$_0 is open": checks.Truth(true)`,
		`"f($_0)": checks.Apply(func(args ...*value.Value) *value.Value { return defs.f(args[0]) })`,
	} {
		if !strings.Contains(m.Source, want) {
			t.Errorf("want %s in\n%s", want, m.Source)
		}
	}
	if !m.UsesDefs || !m.Glue || !m.Values {
		t.Errorf("uses defs %t, glue %t, value %t; want all", m.UsesDefs, m.Glue, m.Values)
	}
}

func TestWriteModuleOfNoCodeUsesOnlyWhatItWrites(t *testing.T) {
	cases := map[string]struct {
		data string
		defs bool
	}{
		"no function": {`{"csdf-checks": 2, "types": {}}`, false},
		"a type":      {`{"csdf-checks": 2, "types": {"ID": "Ids"}}`, true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			d, err := ReadData(strings.NewReader(c.data))
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			m, err := d.WriteModule(someFunctions(), defsCall)

			// Verify
			if err != nil {
				t.Fatal(err)
			}
			if m.UsesDefs != c.defs || m.Glue || m.Values {
				t.Errorf("uses defs %t, glue %t, value %t; want defs %t alone", m.UsesDefs, m.Glue, m.Values, c.defs)
			}
		})
	}
}

func TestWriteModuleRefusesAFunctionAsModuleDoes(t *testing.T) {
	// Setup
	fs := someFunctions()
	delete(fs, "fits")

	// Execute
	_, writeErr := someData(t).WriteModule(fs, defsCall)
	_, moduleErr := someData(t).Module(fs)

	// Verify
	if writeErr == nil || moduleErr == nil || writeErr.Error() != moduleErr.Error() {
		t.Errorf("WriteModule() error = %v, Module() error = %v; want the same", writeErr, moduleErr)
	}
}
