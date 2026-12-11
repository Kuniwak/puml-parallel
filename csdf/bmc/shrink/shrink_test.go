package shrink_test

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/shrink"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

// lampsSymmetric is what the glue gives of checks data declaring the
// lamps of the type L symmetric.
func lampsSymmetric() (protocol.Checks, error) {
	data, err := checks.ReadData(strings.NewReader(`{"csdf-checks": 2, "types": {"L": "Lamps"}, "symmetric": ["L"]}`))
	if err != nil {
		return protocol.Checks{}, err
	}
	types, err := checks.ReadDomains([]byte(`{"L": {"values": ["l0", "l1", "l2"]}}`))
	if err != nil {
		return protocol.Checks{}, err
	}
	return data.Glue(types)
}

// noProperty reads nothing.
func noProperty() (protocol.Checks, error) { return protocol.Checks{}, nil }

// errUnasked is the answer of what no chosen reduction may ask.
var errUnasked = errors.New("asked what no chosen reduction needs")

// unasked answers errUnasked.
func unasked() (protocol.Checks, error) { return protocol.Checks{}, errUnasked }

func TestShrink(t *testing.T) {
	const cone, tickets, lamps = "../explore/testdata/cone/cone.json", "../explore/testdata/TICKETS.json", "testdata/lamps.json"
	tests := map[string]struct {
		diagram    string
		reductions shrink.Reductions
		properties shrink.Properties
		want       []string
		notWant    []string
		wantErr    error
	}{
		"the cone": {diagram: cone, reductions: shrink.Reductions{Cone: true}, properties: shrink.Properties{Reads: noProperty, Symmetric: unasked},
			want: []string{`"csdfirbmcshrink":{"removed":["k"]}`}, notWant: []string{`"name":"k"`, `"independent"`}},
		"the independence": {diagram: tickets, reductions: shrink.Reductions{POR: true}, properties: shrink.Properties{Reads: noProperty, Symmetric: unasked},
			want: []string{`"csdfirbmcshrink":{"independent":{"open":{"tickets":{"0":"id","1":"id","3":"id"}}}}`}, notWant: []string{`"removed"`}},
		"the symmetry": {diagram: lamps, reductions: shrink.Reductions{Symmetry: true}, properties: shrink.Properties{Reads: unasked, Symmetric: lampsSymmetric},
			want: []string{`"csdfirbmcshrink":{"symmetry":{"groups":[["l0","l1","l2"]],"names":["l","lamps"],"fields":[],"maps":["lamps"]}}`}},
		"every reduction, each under its key": {diagram: lamps, reductions: shrink.Reductions{Cone: true, POR: true, Symmetry: true}, properties: shrink.Properties{Reads: noProperty, Symmetric: lampsSymmetric},
			want: []string{`"independent":`, `"removed":`, `"symmetry":`}},
		"no reduction": {diagram: tickets, properties: shrink.Properties{Reads: unasked, Symmetric: unasked}, wantErr: shrink.ErrNoReduction},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			raw, err := os.ReadFile(tc.diagram)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got, err := shrink.Shrink(raw, tc.reductions, tc.properties)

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

// lampsGlue is a glue giving the lamps of the type L, its properties
// reading nothing.
type lampsGlue struct{}

func (lampsGlue) Reads() (protocol.Checks, error) { return protocol.Checks{}, nil }
func (lampsGlue) Types() (json.RawMessage, error) {
	return json.RawMessage(`{"L": {"values": ["l0", "l1", "l2"]}}`), nil
}

func TestPropertiesOfAreWhatTheGlueTellsOfTheData(t *testing.T) {
	// Setup
	data, err := checks.ReadData(strings.NewReader(`{"csdf-checks": 2, "types": {"L": "Lamps"}, "symmetric": ["L"]}`))
	if err != nil {
		t.Fatal(err)
	}
	want, err := lampsSymmetric()
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := shrink.PropertiesOf(data, lampsGlue{}).Symmetric()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got, cmp.Comparer(value.Equal)); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}
