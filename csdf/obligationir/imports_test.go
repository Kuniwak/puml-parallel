package obligationir_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/isabelle"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/lean"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
)

// TestTheBackEndsShouldImportTheBaseTheoryThenTheSuppliedOnes holds an
// obligation to importing the base theory, then the theories of DEFS in
// the order supplied (docs/GLUE_COMMANDS.md, Proof definitions).
func TestTheBackEndsShouldImportTheBaseTheoryThenTheSuppliedOnes(t *testing.T) {
	type testCase struct {
		Write   func(w *strings.Builder, d *core.Diagram, s obligationir.Supplied) error
		Imports string
	}
	livelockOf := func(write func(w *strings.Builder, ir obligationir.LivelockFree, s obligationir.Supplied) error) func(*strings.Builder, *core.Diagram, obligationir.Supplied) error {
		return func(w *strings.Builder, d *core.Diagram, s obligationir.Supplied) error {
			ir, err := obligationir.BuildLivelockFree(d)
			if err != nil {
				return err
			}
			return write(w, ir, s)
		}
	}
	refinementOf := func(write func(w *strings.Builder, r obligationir.Refinement, s obligationir.Supplied) error) func(*strings.Builder, *core.Diagram, obligationir.Supplied) error {
		return func(w *strings.Builder, d *core.Diagram, s obligationir.Supplied) error {
			r, err := obligationir.BuildRefinement(obligationir.IRRefinementModeTrace, d, d)
			if err != nil {
				return err
			}
			return write(w, r, s)
		}
	}
	testCases := map[string]testCase{
		"isabelle livelock freedom": {
			Write: livelockOf(func(w *strings.Builder, ir obligationir.LivelockFree, s obligationir.Supplied) error {
				return isabelle.WriteLivelockFreeDefined(w, ir, s)
			}),
			Imports: "theory Livelock_Obligation\n  imports Csdf_Value CsdfDefs More_Defs\nbegin\n",
		},
		"isabelle refinement": {
			Write: refinementOf(func(w *strings.Builder, r obligationir.Refinement, s obligationir.Supplied) error {
				return isabelle.WriteRefinementEdited(w, r, isabelle.Edits{Supplied: s})
			}),
			Imports: "theory Refinement_Obligation\n  imports CSP_T.CSP_T Csdf_Value CsdfDefs More_Defs\nbegin\n",
		},
		"lean livelock freedom": {
			Write: livelockOf(func(w *strings.Builder, ir obligationir.LivelockFree, s obligationir.Supplied) error {
				return lean.WriteLivelockFreeDefined(w, ir, s)
			}),
			Imports: "import CsdfValue\nimport CsdfDefs\nimport More_Defs\n\n",
		},
		"lean refinement": {
			Write: refinementOf(func(w *strings.Builder, r obligationir.Refinement, s obligationir.Supplied) error {
				return lean.WriteRefinementEdited(w, r, lean.Edits{Supplied: s})
			}),
			Imports: "import LeanCspProver.CSP_T.CSP_T_Main\nimport CsdfValue\nimport CsdfDefs\nimport More_Defs\n\n",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			d, err := step2test.Read("test.puml", strings.NewReader("@startuml\nstate \"s\" as s\n[*] --> s\ns --> s : tau\n' CSDF-POST-MODE predicate\n@enduml\n"))
			if err != nil {
				t.Fatal(err)
			}
			var sb strings.Builder

			// Execute
			err = tc.Write(&sb, d, obligationir.Supplied{Imports: []string{"CsdfDefs", "More_Defs"}})

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if out := sb.String(); !strings.HasPrefix(out, tc.Imports) {
				t.Errorf("want the obligation to begin %q, got\n%s", tc.Imports, out)
			}
		})
	}
}
