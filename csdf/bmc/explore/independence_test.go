package explore

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/google/go-cmp/cmp"
)

func TestIndependenceAnnotatesTheMapsWhoseInstancesMoveAlone(t *testing.T) {
	tests := map[string]struct {
		checks         protocol.Checks
		wantAnnotation string
	}{
		"nothing reads the tickets": {
			wantAnnotation: `{"independent":{"open":{"tickets":{"0":"id","1":"id","3":"id"}}}}`},
		"an invariant reads the tickets": {checks: protocol.Checks{Invariants: []protocol.Invariant{{Name: "i", Reads: reads("tickets")}}},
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
			if diff := cmp.Diff(tc.wantAnnotation, string(got.Annotations[Annotation])); diff != "" {
				t.Errorf("annotation (-want +got):\n%s", diff)
			}
		})
	}
}
