package proofmodel_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proofmodel"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

// counter is a diagram of prover of one state a holding n of Count, from
// n' = 3, with a tau of the post p.
func counter(prover target.Name, post clause.Formula) *core.Diagram {
	n := func(primed bool) clause.Part { return clause.Hole{Term: clause.Free{Name: "n", Primed: primed}} }
	return &core.Diagram{
		States:   []string{"a"},
		Vars:     map[string][]string{"a": {"n"}},
		Types:    map[string]types.Type{"n": types.Named("Count")},
		Init:     "a",
		InitPost: clause.And{Conjuncts: []clause.Formula{clause.Atom{Parts: []clause.Part{n(true), clause.Text(" = three")}}}},
		Edges: []core.Edge{{Src: "a", Dst: "a", Event: core.Event{Channel: core.Tau},
			Post: clause.And{Conjuncts: []clause.Formula{post}}}},
		Language: &core.Language{Name: string(prover), Version: "2"},
		PostMode: core.PostModePredicate,
	}
}

var (
	dec     = clause.Atom{Parts: []clause.Part{clause.Text("Dec "), clause.Hole{Term: clause.Free{Name: "n"}}, clause.Text(" "), clause.Hole{Term: clause.Free{Name: "n", Primed: true}}}}
	counted = &checks.Data{Types: map[string]string{"Count": "CountValues"}}
)

func TestEmitWritesTheModelBesideTheBaseLibrary(t *testing.T) {
	tests := map[target.Name]struct {
		file, defs string
		want       []string
	}{
		target.NameIsabelle: {"Csdf_Diagram.thy", "CsdfDefs.thy", []string{
			"imports Csdf_Model CsdfDefs",
			"csdf_vars s ! 0 \\<in> CountValues \\<and> ((csdf_vars s ! 0) = three)",
			"e = Csdf_Tau \\<and> (Dec (csdf_vars s ! 0) (csdf_vars s' ! 0))",
			"\"csdf_ends = {s. False}\"",
		}},
		target.NameLean: {"Csdf_Diagram.lean", "CsdfDefs.lean", []string{
			"import CsdfModel\nimport CsdfDefs\n",
			"s.csdf_vars[0]! ∈ CountValues ∧ ((s.csdf_vars[0]!) = three)",
			"e = csdf_event.Csdf_Tau ∧ (Dec (s.csdf_vars[0]!) (s'.csdf_vars[0]!))",
			"def csdf_ends : Set csdf_state := fun s => False",
		}},
	}
	for prover, tt := range tests {
		t.Run(string(prover), func(t *testing.T) {
			// Execute
			files, err := proofmodel.Emit(counter(prover, dec), counted, prover, []string{tt.defs})

			// Assert
			if err != nil {
				t.Fatalf("Emit error = %v", err)
			}
			if len(files) != 3 {
				t.Errorf("Emit wrote %d files; want the base library's two and the model", len(files))
			}
			for _, w := range tt.want {
				if !strings.Contains(files[tt.file], w) {
					t.Errorf("%s lacks %q:\n%s", tt.file, w, files[tt.file])
				}
			}
		})
	}
}

func TestEmitRefusesWhatItDoesNotTranslateByName(t *testing.T) {
	tests := map[string]struct {
		d    *core.Diagram
		data *checks.Data
		want string
	}{
		"another language": {counter(target.NameLean, dec), counted, "not written in isabelle"},
		"a builtin":        {counter(target.NameIsabelle, clause.Builtin{Op: "empty"}), counted, "the builtin empty"},
		"an ∃":             {counter(target.NameIsabelle, clause.Exists{Type: "Count"}), counted, "an ∃"},
		"an any_value":     {counter(target.NameIsabelle, clause.AnyValue{}), counted, "the construct any_value"},
		"a literal":        {counter(target.NameIsabelle, clause.Atom{Parts: []clause.Part{clause.Text("Pos "), clause.Hole{Term: clause.Lit{Text: "3"}}}}), counted, "the term lit"},
		"a ghost":          {counter(target.NameIsabelle, dec), &checks.Data{Types: counted.Types, Ghosts: []checks.DataGhost{{Name: "g"}}}, "a ghost"},
		"a type not given": {counter(target.NameIsabelle, dec), &checks.Data{}, "gives no type Count"},
		"a promotion": {func() *core.Diagram {
			d := counter(target.NameIsabelle, dec)
			d.Families = []core.FamilyStates{{}}
			return d
		}(), counted, "a promoted diagram"},
		"next-state-func": {func() *core.Diagram {
			d := counter(target.NameIsabelle, dec)
			d.PostMode = core.PostModeNextStateFunc
			return d
		}(), counted, "the post mode next-state-func"},
		"a map type": {func() *core.Diagram {
			d := counter(target.NameIsabelle, dec)
			d.Types["n"] = types.MapOf(types.Named("K"), types.Named("V"))
			return d
		}(), counted, "the map type"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := proofmodel.Emit(tt.d, tt.data, target.NameIsabelle, nil)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Emit error = %v; want one saying %q", err, tt.want)
			}
		})
	}
}

func TestEmitRefusesAShapeItDoesNotTranslateByAnUntranslatedError(t *testing.T) {
	// Execute
	_, err := proofmodel.Emit(counter(target.NameIsabelle, clause.Exists{Type: "Count"}), counted, target.NameIsabelle, nil)

	// Assert
	var u *proofmodel.UntranslatedError
	if !errors.As(err, &u) || u.Shape != "an ∃" {
		t.Errorf("Emit error = %v; want an UntranslatedError of an ∃", err)
	}
}

func TestEmitWritesEachHoleOfAnAtomReadingOneVariableTwiceAsTheVariable(t *testing.T) {
	// Setup
	n := clause.Hole{Term: clause.Free{Name: "n"}}
	same := clause.Atom{Parts: []clause.Part{clause.Text("Same "), n, clause.Text(" "), n}}

	// Execute
	files, err := proofmodel.Emit(counter(target.NameIsabelle, same), counted, target.NameIsabelle, nil)

	// Assert
	if err != nil {
		t.Fatalf("Emit error = %v", err)
	}
	if want := "(Same (csdf_vars s ! 0) (csdf_vars s ! 0))"; !strings.Contains(files[proofmodel.ModelTheory+".thy"], want) {
		t.Errorf("the model lacks %q:\n%s", want, files[proofmodel.ModelTheory+".thy"])
	}
}
