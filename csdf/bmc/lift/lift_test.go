package lift_test

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/bmcir"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/lift"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/shrink"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

const cone = "../explore/testdata/cone/cone.json"

// errUnasked is the answer of what no chosen reduction may ask.
var errUnasked = errors.New("asked what no chosen reduction needs")

func unasked() (glue.Checks, error) { return glue.Checks{}, errUnasked }

func noProperty() (glue.Checks, error) { return glue.Checks{}, nil }

func TestLift(t *testing.T) {
	tests := map[string]struct {
		checks     string
		reductions shrink.Reductions
		properties shrink.Properties
		want       []string
		notWant    []string
		wantErr    string
	}{
		"no reduction, the diagram as it is": {
			checks: `{"csdf-checks": 2, "types": {}}`, properties: shrink.Properties{Reads: unasked, Symmetric: unasked},
			want: []string{`"csdf-bmcir":1`, `"name":"k"`, `"checks":{"csdf-checks":2,"types":{}}`}, notWant: []string{`"removed"`},
		},
		"the cone": {
			checks: `{"csdf-checks": 2, "types": {}}`, reductions: shrink.Reductions{Cone: true}, properties: shrink.Properties{Reads: noProperty, Symmetric: unasked},
			want: []string{`"csdf-bmcir":1`, `"removed":["k"]`}, notWant: []string{`"name":"k"`},
		},
		"checks of another signature": {
			checks:     `{"csdf-checks": 2, "types": {}, "ghosts": [{"name": "g", "initial": "Z", "updates": {"nowhere": "F"}}]}`,
			properties: shrink.Properties{Reads: unasked, Symmetric: unasked}, wantErr: "no channel nowhere",
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			raw, err := os.ReadFile(cone)
			if err != nil {
				t.Fatal(err)
			}
			data, err := checks.ReadData(strings.NewReader(tc.checks))
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			out, err := lift.Lift(raw, data, tc.reductions, tc.properties)

			// Assert
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("Lift = %v, want an error naming %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err := bmcir.Read(bytes.NewReader(out)); err != nil {
				t.Errorf("bmcir.Read(Lift(...)): %v", err)
			}
			for _, w := range tc.want {
				if !strings.Contains(string(out), w) {
					t.Errorf("Lift = %s, want %s in it", out, w)
				}
			}
			for _, w := range tc.notWant {
				if strings.Contains(string(out), w) {
					t.Errorf("Lift = %s, want no %s in it", out, w)
				}
			}
		})
	}
}
