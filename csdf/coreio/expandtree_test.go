package coreio_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
)

func TestExpandTree(t *testing.T) {
	cases := map[string]struct {
		source     string
		unresolved bool // the tree is not given to ResolveIncludes
		wantStates []string
		wantErr    string
	}{
		"a plain diagram is lowered as it is": {
			source:     "@startuml\nstate \"S\" as s0\n[*] --> s0\ns0 --> [*]\n' CSDF-POST-MODE predicate\n@enduml\n",
			wantStates: []string{"s0"},
		},
		"a plain diagram of next-state functions is lowered as it is": {
			source:     "@startuml\nstate \"S\" as s0\n[*] --> s0\ns0 --> [*]\n' CSDF-POST-MODE next-state-func\n@enduml\n",
			wantStates: []string{"s0"},
		},
		"a global diagram is expanded": {
			source:     promoting("[*] --> running\n"),
			wantStates: []string{"running"},
		},
		"an unresolved !include is refused, naming csdfcstinclude": {
			source:     promoting("[*] --> running\n"),
			unresolved: true,
			wantErr:    "!include S.puml is unresolved in the syntax tree; resolve it first (coreio.ResolveIncludes)",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			parsed, err := csdf.ParseStep2("", strings.NewReader(c.source))
			if err != nil {
				t.Fatal(err)
			}
			tree := parsed
			if !c.unresolved {
				tree, err = step2test.ResolveIncludes(parsed, files(map[string]string{"S.puml": shipment}))
				if err != nil {
					t.Fatal(err)
				}
			}

			// Execute
			d, _, err := coreio.ExpandTree("test.puml", tree, coreio.NoLift, nil)

			// Assert
			if c.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), c.wantErr) {
					t.Fatalf("got %v, want an error containing %q", err, c.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(d.States, c.wantStates) {
				t.Errorf("states = %v, want %v", d.States, c.wantStates)
			}
		})
	}
}
