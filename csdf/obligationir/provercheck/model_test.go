package provercheck

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proofmodel"
)

// The theory, and module, reading the base library of the proof glues
// (docs/PROOF_MODEL.md, The model): a state reached by a step from an
// initial state is reached, proved of csdf_reach alone.
const (
	modelCheckTheory   = "Csdf_Model_Check"
	modelCheckIsabelle = `theory Csdf_Model_Check
  imports Csdf_Model
begin

lemma csdf_reach_by_one_step:
  "s \<in> Init \<Longrightarrow> (s, e, s') \<in> T \<Longrightarrow> csdf_reach Init T s'"
  by (meson csdf_reach.intros)

end
`
	modelCheckLean = `import CsdfModel

theorem csdf_reach_by_one_step {Init : Set csdf_state} {T : Set (csdf_state × csdf_event × csdf_state)}
    {s s' : csdf_state} {e : csdf_event} (h : s ∈ Init) (t : (s, e, s') ∈ T) : csdf_reach Init T s' :=
  .csdf_reach_step (.csdf_reach_init h) t

#print axioms csdf_reach_by_one_step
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
	if o.isaFiles, err = proofmodel.Library(target.NameIsabelle); err != nil {
		t.Fatalf("proofmodel.Library(isabelle) error = %v", err)
	}
	if o.leanFiles, err = proofmodel.Library(target.NameLean); err != nil {
		t.Fatalf("proofmodel.Library(lean) error = %v", err)
	}
	return o
}

func TestIsabelleAcceptsTheModelLibrary(t *testing.T) {
	// Setup
	cspDir := requireEnv(t, proverIsabelle, envCSP)
	o := modelLibrary(t)

	// Execute
	out, err := runIsabelle(t, cspDir, o, o.isaSrc)

	// Assert
	if err != nil {
		t.Fatalf("isabelle rejected the model library: %v\n%s", err, out)
	}
}

// TestIsabelleRefusesAFalseClaimOfTheModelLibrary is the negative control
// of TestIsabelleAcceptsTheModelLibrary.
func TestIsabelleRefusesAFalseClaimOfTheModelLibrary(t *testing.T) {
	// Setup
	cspDir := requireEnv(t, proverIsabelle, envCSP)
	o := modelLibrary(t)
	src := strings.Replace(o.isaSrc, "\nend\n", "\n"+falseOfTheModelIsabelle, 1)

	// Execute
	out, err := runIsabelle(t, cspDir, o, src)

	// Assert
	if err == nil {
		t.Errorf("isabelle proved a false claim of the model library\n%s", out)
	}
}

func TestLeanAcceptsTheModelLibrary(t *testing.T) {
	// Setup
	leanDir := requireEnv(t, proverLean, envLean)
	o := modelLibrary(t)

	// Execute
	out, err := runLean(t, leanDir, o.leanFiles, o.theory, o.leanSrc)

	// Assert
	if err != nil {
		t.Fatalf("lean rejected the model library: %v\n%s", err, out)
	}
	if diags := unexpectedLeanDiagnostics(out); len(diags) > 0 {
		t.Errorf("lean reported %v", diags)
	}
	if bad := foreignAxioms(out); len(bad) > 0 {
		t.Errorf("the model library rests on %v\n%s", bad, out)
	}
}

// TestLeanRefusesAFalseClaimOfTheModelLibrary is the negative control of
// TestLeanAcceptsTheModelLibrary.
func TestLeanRefusesAFalseClaimOfTheModelLibrary(t *testing.T) {
	// Setup
	leanDir := requireEnv(t, proverLean, envLean)
	o := modelLibrary(t)

	// Execute
	out, err := runLean(t, leanDir, o.leanFiles, o.theory, o.leanSrc+falseOfTheModelLean)

	// Assert
	if err == nil {
		t.Errorf("lean proved a false claim of the model library\n%s", out)
	}
}
