package bmcir

import (
	"os"
	"strings"
	"testing"
)

const lampsPath = "testdata/lamps.json"

const someChecks = `{"csdf-checks": 2, "types": {}}`

func TestReadRefusesMalformedIR(t *testing.T) {
	raw, err := os.ReadFile(lampsPath)
	if err != nil {
		t.Fatal(err)
	}
	d := string(raw)
	cases := []struct {
		name, ir, want string
	}{
		{"no JSON", `{`, "JSON"},
		{"no object", `[]`, "object"},
		{"after a byte order mark", "\xef\xbb\xbf{\"csdf-bmcir\": 1, \"diagram\": " + d + ", \"checks\": " + someChecks + "}", "JSON"},
		{"no version", `{"diagram": ` + d + `, "checks": ` + someChecks + `}`, "csdf-bmcir"},
		{"another version", `{"csdf-bmcir": 2, "diagram": ` + d + `, "checks": ` + someChecks + `}`, "csdf-bmcir 2"},
		{"no diagram", `{"csdf-bmcir": 1, "checks": ` + someChecks + `}`, `"diagram"`},
		{"no checks", `{"csdf-bmcir": 1, "diagram": ` + d + `}`, `"checks"`},
		{"an unknown key", `{"csdf-bmcir": 1, "diagram": ` + d + `, "checks": ` + someChecks + `, "x": 1}`, `"x"`},
		{"a key twice", `{"csdf-bmcir": 1, "diagram": ` + d + `, "diagram": ` + d + `, "checks": ` + someChecks + `}`, `"diagram" twice`},
		{"malformed checks", `{"csdf-bmcir": 1, "diagram": ` + d + `, "checks": {"csdf-checks": 1}}`, "csdf-checks 1"},
		{"malformed diagram", `{"csdf-bmcir": 1, "diagram": {}, "checks": ` + someChecks + `}`, "diagram"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Read(strings.NewReader(c.ir))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Read(%s) = %v, want an error naming %s", c.name, err, c.want)
			}
		})
	}
}

func TestReadReadsTheDiagramAndTheChecks(t *testing.T) {
	raw, err := os.ReadFile(lampsPath)
	if err != nil {
		t.Fatal(err)
	}
	ir, err := Read(strings.NewReader(`{"csdf-bmcir": 1, "diagram": ` + string(raw) + `, "checks": {"csdf-checks": 2, "types": {}, "invariants": [{"name": "i", "holds": "f"}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if ir.Diagram == nil || len(ir.Diagram.States) == 0 {
		t.Errorf("Diagram = %+v, want the lamps", ir.Diagram)
	}
	if len(ir.Checks.Invariants) != 1 || ir.Checks.Invariants[0].Name != "i" {
		t.Errorf("Checks.Invariants = %+v, want the invariant i", ir.Checks.Invariants)
	}
}

func TestMarshalWritesWhatReadReads(t *testing.T) {
	// Setup
	diagram, err := os.ReadFile(lampsPath)
	if err != nil {
		t.Fatal(err)
	}
	checks := []byte(`{"csdf-checks": 2, "types": {}, "invariants": [{"name": "i", "holds": "f"}]}`)

	// Execute
	raw, err := Marshal(diagram, checks)
	if err != nil {
		t.Fatal(err)
	}

	// Assert
	ir, err := Read(strings.NewReader(string(raw)))
	if err != nil {
		t.Fatalf("Read(Marshal(...)): %v", err)
	}
	if len(ir.Checks.Invariants) != 1 || len(ir.Diagram.States) == 0 {
		t.Errorf("Read(Marshal(...)) = %+v, want the lamps and the invariant i", ir)
	}
}

func TestMarshalRefusesPartsNotJSON(t *testing.T) {
	// Execute
	_, err := Marshal([]byte(`{`), []byte(`{}`))

	// Assert
	if err == nil {
		t.Error("Marshal of a diagram not JSON succeeded, want an error")
	}
}
