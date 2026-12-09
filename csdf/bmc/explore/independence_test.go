package explore

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/google/go-cmp/cmp"
)

func TestIndependenceAnnotatesTheMapsWhoseInstancesMoveAlone(t *testing.T) {
	tests := map[string]struct {
		checks         glue.Checks
		wantAnnotation string
	}{
		"nothing reads the tickets": {
			wantAnnotation: `{"independent":{"open":{"tickets":{"0":"id","1":"id","3":"id"}}}}`},
		"an invariant reads the tickets": {checks: glue.Checks{Invariants: []glue.Invariant{{Name: "i", Reads: reads("tickets")}}},
			wantAnnotation: `{"independent":{}}`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			raw, err := os.ReadFile(filepath.Join("testdata", "TICKETS.json"))
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			out, err := Independence(bytes.NewReader(raw), tc.checks)

			// Verify
			if err != nil {
				t.Fatal(err)
			}
			got := diagramOf(t, out)
			if diff := cmp.Diff(tc.wantAnnotation, string(got.Annotations[PORAnnotation])); diff != "" {
				t.Errorf("annotation (-want +got):\n%s", diff)
			}
		})
	}
}

func TestTheModelOfAnAnnotatedDiagramGivesItsIndependence(t *testing.T) {
	// Setup
	raw, err := os.ReadFile(filepath.Join("testdata", "TICKETS.json"))
	if err != nil {
		t.Fatal(err)
	}
	annotated, err := Independence(bytes.NewReader(raw), glue.Checks{})
	if err != nil {
		t.Fatal(err)
	}
	m, err := Load(bytes.NewReader(annotated))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	mo, err := AdaptOpen(m, glue.Checks{}, CachedSides(&fakeSide{}), "", NoSymmetry)
	if err != nil {
		t.Fatal(err)
	}

	// Verify
	want := core.Independence{"open": {"tickets": {0: "id", 1: "id", 3: "id"}}}
	if diff := cmp.Diff(want, mo.Independent()); diff != "" {
		t.Errorf("Independent (-want +got):\n%s", diff)
	}
}
