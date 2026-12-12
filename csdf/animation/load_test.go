package animation

import (
	"os"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/golang/markers"
	"github.com/google/go-cmp/cmp"
)

func TestReadDiagram(t *testing.T) {
	// Setup
	promotion, err := os.ReadFile("../../examples/csdfpromote/MEMBERS.puml")
	if err != nil {
		t.Fatalf("Setup: os.ReadFile() error = %v", err)
	}
	tests := map[string]struct {
		source       string
		wantStates   []string
		wantFamilies int
		wantErr      string
	}{
		"a diagram of the Go glue's markers": {
			source:     "@startuml\n' CSDF-LANGUAGE go 2\nstate \"S\" as s0\ns0 : m ; m\n[*] --> s0 : csdfbuiltin.Empty($m')\n' CSDF-POST-MODE predicate\n@enduml\n",
			wantStates: []string{"s0"},
		},
		"a promotion is read as its expansion, families included": {
			source:       string(promotion),
			wantStates:   []string{"running"},
			wantFamilies: 1,
		},
		"a construct of the tools' own syntax is refused as coreio refuses it": {
			source:  "@startuml\nstate \"S\" as s\n[*] --> s\ns --> s : a ; @eq(x, y)\n' CSDF-POST-MODE predicate\n@enduml\n",
			wantErr: "csdflint -rewrite",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			d, _, err := ReadDiagram("test.puml", strings.NewReader(tt.source), coreio.FileIncluder("../../examples/csdfpromote"), markers.LiftRecorded(coreio.NoLift))

			// Assert
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("ReadDiagram() error = %v, want one containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ReadDiagram() error = %v", err)
			}
			if diff := cmp.Diff(tt.wantStates, d.States); diff != "" {
				t.Errorf("states mismatch (-want +got):\n%s", diff)
			}
			if len(d.Families) != tt.wantFamilies {
				t.Errorf("families = %d, want %d", len(d.Families), tt.wantFamilies)
			}
		})
	}
}
