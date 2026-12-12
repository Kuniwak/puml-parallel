package proofmodel_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proofmodel"
)

// allowed is the checks data of the counter whose environment gives one
// function, read by no definition of the counter.
var allowed = &checks.Data{Types: counted.Types, Environment: map[string]checks.DataGiven{"Allowed $_0": {}},
	Invariants: []checks.DataInvariant{{Name: "bounded", Holds: "Bounded"}}}

func TestObligationStatesEachKindOverTheModel(t *testing.T) {
	tests := map[string]struct {
		prover     proofmodel.Prover
		kind       proofmodel.Kind
		file, want string
		build      string
		buildHas   string
	}{
		"isabelle deadlock-free": {proofmodel.ProverIsabelle, proofmodel.KindDeadlockFree, "Csdf_Obligation.thy",
			"theory Csdf_Obligation\n  imports Csdf_Diagram\nbegin\n\ncontext csdf_diagram\nbegin\n\ntheorem deadlock_free: \"csdf_deadlock_free csdf_init csdf_trans csdf_ends\"\n  oops\n\nend\n\nend\n",
			"ROOT", "theories\n    Csdf_Obligation\n"},
		"isabelle invariant": {proofmodel.ProverIsabelle, proofmodel.KindInvariant, "Csdf_Obligation.thy",
			"theorem invariant_0: \"csdf_invariant csdf_init csdf_trans Bounded\"\n  oops\n", "ROOT", "session Csdf_Obligation = HOL +"},
		"lean livelock-free": {proofmodel.ProverLean, proofmodel.KindLivelockFree, "Csdf_Obligation.lean",
			"import Csdf_Diagram\n\nset_option linter.style.nameCheck false\n\nnamespace Csdf_Obligation\n\nvariable (csdf_env_0 : Val → Prop)\n\ntheorem livelock_free : csdf_livelock_free Csdf_Diagram.csdf_init Csdf_Diagram.csdf_trans := by\n  sorry\n\nend Csdf_Obligation\n",
			"lakefile.toml", `roots = ["CsdfValue", "CsdfModel", "CsdfDefs", "Csdf_Diagram", "Csdf_Obligation"]`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			files, err := proofmodel.Obligation(tt.kind, []*core.Diagram{counter(tt.prover, dec)}, allowed, tt.prover, []string{"CsdfDefs" + strings.TrimPrefix(tt.file, "Csdf_Obligation")})

			// Assert
			if err != nil {
				t.Fatalf("Obligation error = %v", err)
			}
			if len(files) != 2 {
				t.Errorf("Obligation wrote %d files; want the theorem and the build file", len(files))
			}
			if !strings.Contains(files[tt.file], tt.want) {
				t.Errorf("%s lacks %q:\n%s", tt.file, tt.want, files[tt.file])
			}
			if !strings.Contains(files[tt.build], tt.buildHas) {
				t.Errorf("%s lacks %q:\n%s", tt.build, tt.buildHas, files[tt.build])
			}
		})
	}
}

func TestObligationAppliesADefinitionToTheFunctionsOfTheEnvironmentItReads(t *testing.T) {
	// Setup
	d := counter(proofmodel.ProverLean, allowedAtom)

	// Execute
	files, err := proofmodel.Obligation(proofmodel.KindDeadlockFree, []*core.Diagram{d}, allowed, proofmodel.ProverLean, nil)

	// Assert
	if err != nil {
		t.Fatalf("Obligation error = %v", err)
	}
	if want := "csdf_deadlock_free Csdf_Diagram.csdf_init (Csdf_Diagram.csdf_trans csdf_env_0) Csdf_Diagram.csdf_ends"; !strings.Contains(files["Csdf_Obligation.lean"], want) {
		t.Errorf("the obligation lacks %q:\n%s", want, files["Csdf_Obligation.lean"])
	}
}

func TestObligationRefusesWhatItCannotState(t *testing.T) {
	tests := map[string]struct {
		kind proofmodel.Kind
		ds   []*core.Diagram
		data *checks.Data
		want string
	}{
		"no invariant":    {proofmodel.KindInvariant, []*core.Diagram{counter(proofmodel.ProverIsabelle, dec)}, counted, "gives no invariant"},
		"two diagrams":    {proofmodel.KindDeadlockFree, []*core.Diagram{counter(proofmodel.ProverIsabelle, dec), counter(proofmodel.ProverIsabelle, dec)}, counted, "takes 1 diagram(s), not 2"},
		"another kind":    {"fairness", []*core.Diagram{counter(proofmodel.ProverIsabelle, dec)}, counted, `no kind of obligation "fairness"`},
		"a shape refused": {proofmodel.KindLivelockFree, []*core.Diagram{counter(proofmodel.ProverIsabelle, dec)}, &checks.Data{Types: counted.Types, Ghosts: []checks.DataGhost{{Name: "g"}}}, "a ghost"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := proofmodel.Obligation(tt.kind, tt.ds, tt.data, proofmodel.ProverIsabelle, nil)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Obligation error = %v; want one saying %q", err, tt.want)
			}
		})
	}
}
