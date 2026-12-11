package shrink_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/shrink"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// lampsSymmetric is what the glue gives of checks data declaring the
// lamps of the type L symmetric.
func lampsSymmetric() (glue.Checks, error) {
	data, err := checks.ReadData(strings.NewReader(`{"csdf-checks": 2, "types": {"L": "Lamps"}, "symmetric": ["L"]}`))
	if err != nil {
		return glue.Checks{}, err
	}
	types, err := checks.ReadDomains([]byte(`{"L": {"values": ["l0", "l1", "l2"]}}`))
	if err != nil {
		return glue.Checks{}, err
	}
	return data.Glue(types)
}

// noProperty reads nothing.
func noProperty() (glue.Checks, error) { return glue.Checks{}, nil }

// unasked fails the test when asked.
func unasked(t *testing.T) func() (glue.Checks, error) {
	return func() (glue.Checks, error) {
		t.Helper()
		t.Error("asked what no chosen reduction needs")
		return glue.Checks{}, nil
	}
}

func TestShrink(t *testing.T) {
	const cone, tickets, lamps = "../explore/testdata/cone/cone.json", "../explore/testdata/TICKETS.json", "../../../tools/csdfirbmcshrink/csdfirbmcshrinkcmd/testdata/lamps.json"
	tests := map[string]struct {
		diagram    string
		reductions shrink.Reductions
		symmetric  bool
		want       []string
		notWant    []string
		wantErr    error
	}{
		"the cone": {diagram: cone, reductions: shrink.Reductions{Cone: true},
			want: []string{`"csdfirbmcshrink":{"removed":["k"]}`}, notWant: []string{`"name":"k"`, `"independent"`}},
		"the independence": {diagram: tickets, reductions: shrink.Reductions{POR: true},
			want: []string{`"csdfirbmcshrink":{"independent":{"open":{"tickets":{"0":"id","1":"id","3":"id"}}}}`}, notWant: []string{`"removed"`}},
		"the symmetry": {diagram: lamps, reductions: shrink.Reductions{Symmetry: true}, symmetric: true,
			want: []string{`"csdfirbmcshrink":{"symmetry":{"groups":[["l0","l1","l2"]],"names":["l","lamps"],"fields":[],"maps":["lamps"]}}`}},
		"every reduction, each under its key": {diagram: lamps, reductions: shrink.Reductions{Cone: true, POR: true, Symmetry: true}, symmetric: true,
			want: []string{`"independent":`, `"removed":`, `"symmetry":`}},
		"no reduction": {diagram: tickets, wantErr: shrink.ErrNoReduction},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			raw, err := os.ReadFile(tc.diagram)
			if err != nil {
				t.Fatal(err)
			}
			props := shrink.Properties{Reads: unasked(t), Symmetric: unasked(t)}
			if tc.reductions.Cone || tc.reductions.POR {
				props.Reads = noProperty
			}
			if tc.symmetric {
				props.Symmetric = lampsSymmetric
			}

			// Execute
			got, err := shrink.Shrink(raw, tc.reductions, props)

			// Assert
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			for _, w := range tc.want {
				if !strings.Contains(string(got), w) {
					t.Errorf("the output lacks %s:\n%s", w, got)
				}
			}
			for _, w := range tc.notWant {
				if strings.Contains(string(got), w) {
					t.Errorf("the output has %s:\n%s", w, got)
				}
			}
		})
	}
}
