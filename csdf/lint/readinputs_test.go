package lint_test

import (
	"errors"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

func TestReadFiles(t *testing.T) {
	const guarded = "@startuml\nstate \"s0\" as s0\n[*] --> s0\ns0 --> s0 : a ; ok\n' CSDF-POST-MODE predicate\n@enduml\n"
	unlifting := core.LiftReading(func(clause.And, core.Role, *core.Language) (clause.And, error) {
		return clause.And{}, &rendering.Error{Err: errors.New("no glue")}
	})
	testCases := map[string]struct {
		Sources       []lint.Source
		Lift          coreio.Lift
		WantFiles     []string // nil when an error is wanted.
		WantRendering bool
		WantInput     bool
	}{
		"two files, one that does not read": {
			Sources:   []lint.Source{{File: "a.puml", Content: []byte(loopOnA)}, {File: "b.puml", Content: []byte("no diagram")}},
			Lift:      coreio.NoLift,
			WantFiles: []string{"a.puml", "b.puml"},
		},
		"a CSDF-LINT-DISABLE line naming no rule": {
			Sources:   []lint.Source{{File: "a.puml", Content: []byte("@startuml\nstate \"s0\" as s0\n[*] --> s0\n' CSDF-LINT-DISABLE no-such-rule why\ns0 --> s0 : a\n' CSDF-POST-MODE predicate\n@enduml\n")}},
			Lift:      coreio.NoLift,
			WantInput: true,
		},
		"markers the lift cannot read": {
			Sources:       []lint.Source{{File: "a.puml", Content: []byte(guarded)}},
			Lift:          unlifting,
			WantRendering: true,
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			files, err := lint.ReadFiles(tc.Sources, tc.Lift)

			// Assert
			var r *rendering.Error
			var in *lint.InputError
			if errors.As(err, &r) != tc.WantRendering || errors.As(err, &in) != tc.WantInput {
				t.Errorf("err = %v, want a *rendering.Error: %v, a *lint.InputError: %v", err, tc.WantRendering, tc.WantInput)
			}
			if (tc.WantFiles == nil) != (err != nil) {
				t.Fatalf("err = %v, want files %v", err, tc.WantFiles)
			}
			for i, f := range files {
				if f.Name != tc.WantFiles[i] || len(f.Inputs) != 1 || f.Inputs[0].File != f.Name {
					t.Errorf("files[%d] = %q of %d inputs, want %q of itself", i, f.Name, len(f.Inputs), tc.WantFiles[i])
				}
			}
		})
	}
}
