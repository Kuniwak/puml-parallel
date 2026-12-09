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
		`"ID": checks.Listed(value.String("a"))`,
		`Symmetric: []string{"ID"}`,
		`{Name: "total", Initial: value.Int(0), Updates: map[string]checks.Update{"add": {Reads: []string{"total", "n"}, Fn: func(b glue.Binding) *value.Value { return defs.added(b["total"], b["n"]) }}}}`,
		`{Name: "small", Reads: []string{"total"}, Holds: func(b glue.Binding) bool { return defs.is_small(b["total"]) }}`,
		`"$_0 fits": checks.Decide(func(args ...*value.Value) bool { return defs.fits(args[0]) })`,
		`"$_0 is fine": checks.Leave()`,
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

func TestWriteModuleOfNoFunctionUsesOnlyWhatItWrites(t *testing.T) {
	cases := map[string]struct {
		data   string
		values bool
	}{
		"no values":      {`{"csdf-checks": 1, "types": {"E": {"values": []}}}`, false},
		"a value listed": {`{"csdf-checks": 1, "types": {"R": {"record": [{"name": "n", "domain": {"values": [1]}}]}}}`, true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			d, err := ReadData(strings.NewReader(c.data))
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			m, err := d.WriteModule(Functions{}, defsCall)

			// Verify
			if err != nil {
				t.Fatal(err)
			}
			if m.UsesDefs || m.Glue || m.Values != c.values {
				t.Errorf("uses defs %t, glue %t, value %t; want value %t alone", m.UsesDefs, m.Glue, m.Values, c.values)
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
