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

func TestTheBackEndsShouldWriteThePreludeAfterTheBuiltins(t *testing.T) {
	type testCase struct {
		Write      func(w *strings.Builder, d *core.Diagram, s obligationir.Supplied) error
		BuiltinDef string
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
			BuiltinDef: "definition csdf_in ::",
		},
		"isabelle refinement": {
			Write: refinementOf(func(w *strings.Builder, r obligationir.Refinement, s obligationir.Supplied) error {
				return isabelle.WriteRefinementEdited(w, r, isabelle.Edits{Supplied: s})
			}),
			BuiltinDef: "definition csdf_in ::",
		},
		"lean livelock freedom": {
			Write: livelockOf(func(w *strings.Builder, ir obligationir.LivelockFree, s obligationir.Supplied) error {
				return lean.WriteLivelockFreeDefined(w, ir, s)
			}),
			BuiltinDef: "def csdf_in ",
		},
		"lean refinement": {
			Write: refinementOf(func(w *strings.Builder, r obligationir.Refinement, s obligationir.Supplied) error {
				return lean.WriteRefinementEdited(w, r, lean.Edits{Supplied: s})
			}),
			BuiltinDef: "def csdf_in ",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			d, err := step2test.Read("@startuml\nstate \"s\" as s\n[*] --> s\ns --> s : tau\n@enduml\n")
			if err != nil {
				t.Fatal(err)
			}
			var sb strings.Builder

			// Execute
			err = tc.Write(&sb, d, obligationir.Supplied{Prelude: "PRELUDE-TEXT"})

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			out := sb.String()
			at, builtin := strings.Index(out, "PRELUDE-TEXT"), strings.Index(out, tc.BuiltinDef)
			if at < 0 || builtin < 0 || at < builtin {
				t.Errorf("want the prelude after the definition of csdf_in, got\n%s", out)
			}
		})
	}
}
