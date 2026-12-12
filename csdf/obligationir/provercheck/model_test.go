package provercheck

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/proofmodel"
)

// The theory, and module, reading the base library of the proof glues
// (docs/PROOF_MODEL.md, The model): a state reached by a step from an
// initial state is reached, proved of csdf_reach alone, and a model of an
// initial state has the empty trace.
const (
	modelCheckTheory   = "Csdf_Model_Check"
	modelCheckIsabelle = `theory Csdf_Model_Check
  imports Csdf_Model
begin

lemma csdf_reach_by_one_step:
  "s \<in> Init \<Longrightarrow> (s, e, s') \<in> T \<Longrightarrow> csdf_reach Init T s'"
  by (meson csdf_reach.intros)

lemma csdf_traces_start: "s \<in> Init \<Longrightarrow> [] \<in> csdf_traces Init T Ends"
  by (auto simp: csdf_traces_def intro: csdf_path_nil)

end
`
	modelCheckLean = `import CsdfModel

theorem csdf_reach_by_one_step {Init : Set csdf_state} {T : Set (csdf_state × csdf_event × csdf_state)}
    {s s' : csdf_state} {e : csdf_event} (h : s ∈ Init) (t : (s, e, s') ∈ T) : csdf_reach Init T s' :=
  .csdf_reach_step (.csdf_reach_init h) t

theorem csdf_traces_start {Init : Set csdf_state} {T : Set (csdf_state × csdf_event × csdf_state)}
    {Ends : Set csdf_state} {s : csdf_state} (h : s ∈ Init) : [] ∈ csdf_traces Init T Ends :=
  Or.inl ⟨s, h, s, .csdf_path_nil⟩

#print axioms csdf_reach_by_one_step
#print axioms csdf_traces_start
`
	// falseOfTheModel is a claim the library refutes: a state reached is
	// an initial one, false of any step to a state not initial.
	falseOfTheModelIsabelle = "lemma csdf_reach_is_init: \"csdf_reach Init T s \\<Longrightarrow> s \\<in> Init\"\n  by simp\n\nend\n"
	falseOfTheModelLean     = "theorem csdf_reach_is_init {Init : Set csdf_state} {T : Set (csdf_state × csdf_event × csdf_state)}\n    {s : csdf_state} (h : csdf_reach Init T s) : s ∈ Init := by\n  simp_all\n"
)

// modelLibrary is the check of the base library of prover.
func modelLibrary(t *testing.T) obligation {
	t.Helper()
	o := obligation{name: "model_library", theory: modelCheckTheory, parent: "HOL", isaSrc: modelCheckIsabelle, leanSrc: modelCheckLean}
	var err error
	if o.isaFiles, err = proofmodel.Library(proofmodel.ProverIsabelle); err != nil {
		t.Fatalf("proofmodel.Library(isabelle) error = %v", err)
	}
	if o.leanFiles, err = proofmodel.Library(proofmodel.ProverLean); err != nil {
		t.Fatalf("proofmodel.Library(lean) error = %v", err)
	}
	return o
}

// prover is one of the provers a check runs in: the text of an obligation
// in it, and how it runs the obligation of a text, an error when the
// prover refuses it, or, of Lean, reports a diagnostic or an axiom
// foreign to the model.
type prover struct {
	name string
	src  func(o obligation) string
	run  func(t *testing.T, o obligation, src string) (string, error)
}

var (
	isabelleProver = prover{
		name: "isabelle",
		src:  func(o obligation) string { return o.isaSrc },
		run: func(t *testing.T, o obligation, src string) (string, error) {
			return runIsabelle(t, requireEnv(t, proverIsabelle, envCSP), o, src)
		},
	}
	leanProver = prover{
		name: "lean",
		src:  func(o obligation) string { return o.leanSrc },
		run: func(t *testing.T, o obligation, src string) (string, error) {
			out, err := runLean(t, requireEnv(t, proverLean, envLean), o.leanFiles, o.theory, src)
			if err != nil {
				return out, err
			}
			if diags := unexpectedLeanDiagnostics(out); len(diags) > 0 {
				return out, fmt.Errorf("lean reported %v", diags)
			}
			if bad := foreignAxioms(out); len(bad) > 0 {
				return out, fmt.Errorf("the proofs rest on %v", bad)
			}
			return out, nil
		},
	}
)

func TestTheProversAcceptTheModelLibrary(t *testing.T) {
	for _, p := range []prover{isabelleProver, leanProver} {
		t.Run(p.name, func(t *testing.T) {
			// Setup
			o := modelLibrary(t)

			// Execute
			out, err := p.run(t, o, p.src(o))

			// Assert
			if err != nil {
				t.Fatalf("%s rejected the model library: %v\n%s", p.name, err, out)
			}
		})
	}
}

// TestTheProversRefuseAFalseClaimOfTheModelLibrary is the negative control
// of TestTheProversAcceptTheModelLibrary.
func TestTheProversRefuseAFalseClaimOfTheModelLibrary(t *testing.T) {
	tests := []struct {
		prover  prover
		falsify func(src string) string
	}{
		{isabelleProver, func(src string) string { return strings.Replace(src, "\nend\n", "\n"+falseOfTheModelIsabelle, 1) }},
		{leanProver, func(src string) string { return src + falseOfTheModelLean }},
	}
	for _, tt := range tests {
		t.Run(tt.prover.name, func(t *testing.T) {
			// Setup
			o := modelLibrary(t)
			src := tt.falsify(tt.prover.src(o))

			// Execute
			out, err := tt.prover.run(t, o, src)

			// Assert
			if err == nil {
				t.Errorf("%s proved a false claim of the model library\n%s", tt.prover.name, out)
			}
		})
	}
}
