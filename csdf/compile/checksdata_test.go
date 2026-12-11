package compile

import (
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

const checksDefs = `package defs

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	other "example.com/other"
)

func Ns() checks.Domain { return checks.Listed() }

func Zero() *value.Value { return nil }

func Added(total, n *value.Value) *value.Value { return n }

func Small(total *value.Value) bool { return true }

func lower(x *value.Value) bool { return true }

func Spread(xs ...*value.Value) bool { return true }

func Unnamed(*value.Value) bool { return true }

func Pair(x *value.Value) (bool, bool) { return true, true }

func Text(x *value.Value) string { return "" }

func Foreign(x *other.Value) bool { return true }

type T struct{}

func (T) Method(x *value.Value) bool { return true }
`

func defsFiles() []sourceFile {
	return []sourceFile{{path: "defs/defs.go", file: "/d/defs.go", text: []byte(checksDefs)}}
}

func TestChecksDataModuleCallsTheDefinitionsTheDataNames(t *testing.T) {
	// Setup
	raw := []byte(`{"csdf-checks": 2, "types": {"N": "Ns"},
	  "ghosts": [{"name": "total", "initial": "Zero", "updates": {"add": "Added"}}],
	  "invariants": [{"name": "small", "holds": "Small"}],
	  "environment": {"$_0 fits": {"decide": "Small"}, "$_0 is open": false}}`)

	// Execute
	m, err := checksDataModule("example.com/m", buildLayout(), "/c/checks.json", raw, defsFiles())

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if _, err := format.Source(m.files[0].content); err != nil {
		t.Errorf("the module is no Go: %v\n%s", err, m.files[0].content)
	}
	for _, want := range []string{
		`"N": defs.Ns()`,
		`{Name: "total", Initial: defs.Zero(), Updates: map[string]checks.Update{"add": {Reads: []string{"total", "n"}, Fn: func(b protocol.Binding) *value.Value { return defs.Added(b["total"], b["n"]) }}}}`,
		`{Name: "small", Reads: []string{"total"}, Holds: func(b protocol.Binding) bool { return defs.Small(b["total"]) }}`,
		`"$_0 fits": checks.Decide(func(args ...*value.Value) bool { return defs.Small(args[0]) })`,
		`"$_0 is open": checks.Truth(false)`,
		`"example.com/m/csdf/bmc/checks"`,
	} {
		if !strings.Contains(string(m.files[0].content), want) {
			t.Errorf("want %s in\n%s", want, m.files[0].content)
		}
	}
	if strings.Contains(string(m.files[0].content), "ReadData") {
		t.Errorf("the module reads the checks data at run time:\n%s\nwant it written as code", m.files[0].content)
	}
	if strings.Join(m.environment, ",") != "$_0 fits,$_0 is open" {
		t.Errorf("environment = %v", m.environment)
	}
}

func TestChecksDataModuleOfNoFunctionImportsNoDefinitions(t *testing.T) {
	// Execute
	m, err := checksDataModule("example.com/m", buildLayout(), "/c/checks.json", []byte(`{"csdf-checks": 2, "types": {}}`), defsFiles())

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(m.files[0].content), "csdfgo/defs") || strings.Contains(string(m.files[0].content), "bmc/value") {
		t.Errorf("a module of no function imports what it does not use:\n%s", m.files[0].content)
	}
}

func TestChecksDataModuleRefusesWhatItCannotCall(t *testing.T) {
	cases := map[string]struct{ data, want string }{
		"malformed data":          {`{"csdf-checks": 1, "types": {}}`, "csdf-checks 1"},
		"no such function":        {`{"csdf-checks": 2, "types": {}, "invariants": [{"name": "i", "holds": "Missing"}]}`, "Missing"},
		"an unexported one":       {`{"csdf-checks": 2, "types": {}, "invariants": [{"name": "i", "holds": "lower"}]}`, "lower"},
		"a variadic one":          {`{"csdf-checks": 2, "types": {}, "invariants": [{"name": "i", "holds": "Spread"}]}`, "Spread"},
		"unnamed parameters":      {`{"csdf-checks": 2, "types": {}, "invariants": [{"name": "i", "holds": "Unnamed"}]}`, "Unnamed"},
		"two results":             {`{"csdf-checks": 2, "types": {}, "invariants": [{"name": "i", "holds": "Pair"}]}`, "Pair"},
		"a result of no value":    {`{"csdf-checks": 2, "types": {}, "invariants": [{"name": "i", "holds": "Text"}]}`, "Text"},
		"a truth for a value":     {`{"csdf-checks": 2, "types": {}, "ghosts": [{"name": "g", "initial": "Zero", "updates": {"e": "Small"}}]}`, "Small"},
		"a value for a type":      {`{"csdf-checks": 2, "types": {"N": "Zero"}}`, "Zero"},
		"a type for a value":      {`{"csdf-checks": 2, "types": {}, "ghosts": [{"name": "g", "initial": "Ns", "updates": {}}]}`, "Ns"},
		"a value for a truth":     {`{"csdf-checks": 2, "types": {}, "invariants": [{"name": "i", "holds": "Added"}]}`, "Added"},
		"another package's Value": {`{"csdf-checks": 2, "types": {}, "invariants": [{"name": "i", "holds": "Foreign"}]}`, "Foreign"},
		"a method of the name":    {`{"csdf-checks": 2, "types": {}, "invariants": [{"name": "i", "holds": "Method"}]}`, "Method"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := checksDataModule("example.com/m", buildLayout(), "/c/checks.json", []byte(c.data), defsFiles())

			// Assert
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("err = %v, want one naming %q", err, c.want)
			}
		})
	}
}

func TestDefsFunctionsAreTheFunctionsTheChecksDataMayNameOfTheFiles(t *testing.T) {
	// Setup
	path := filepath.Join(t.TempDir(), "defs.go")
	if err := os.WriteFile(path, []byte(checksDefs), 0o600); err != nil {
		t.Fatal(err)
	}

	// Execute
	fs, err := DefsFunctions([]string{path})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]string{}
	for name, f := range fs {
		got[name] = f.Params
	}
	want := map[string][]string{"Added": {"total", "n"}, "Small": {"total"}, "Ns": nil, "Zero": nil}
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
	if fs["Added"].Value == nil || fs["Small"].Truth == nil || fs["Ns"].Domain == nil || fs["Zero"].Value == nil {
		t.Errorf("Added and Zero give a value, Small a truth value and Ns the values of a type: %+v", fs)
	}
}
