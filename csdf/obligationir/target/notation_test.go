package target_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/logic"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/isabelle"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/lean"
)

// TestSpellFormulaParenthesisesWhatAProverWouldReadOtherwise holds both
// provers to the operands that need parentheses: a negated equality, and a
// quantifier something follows.
func TestSpellFormulaParenthesisesWhatAProverWouldReadOtherwise(t *testing.T) {
	x, y := logic.Var("x"), logic.Var("y")
	p := logic.Pred("p", true, x)
	formulas := map[string]logic.Formula{
		"¬(=)":            logic.Not(logic.Eq(x, y)),
		"∃ as an operand": logic.And(logic.ExistsTyped([]logic.Var{y}, []string{"T"}, p), p),
		"→ inside ∧":      logic.And(logic.Implies(p, p), p),
	}
	want := map[string]map[string]string{
		"isabelle": {
			"¬(=)":            `\<not> (csdf_v_x = csdf_v_y)`,
			"∃ as an operand": `(\<exists>(csdf_v_y::val). csdf_type_T csdf_v_y \<and> csdf_wf csdf_v_y \<and> (csdf_atom_p csdf_v_x)) \<and> csdf_atom_p csdf_v_x`,
			"→ inside ∧":      `(csdf_atom_p csdf_v_x \<longrightarrow> csdf_atom_p csdf_v_x) \<and> csdf_atom_p csdf_v_x`,
		},
		"lean": {
			"¬(=)":            `¬(csdf_v_x = csdf_v_y)`,
			"∃ as an operand": `(∃ (csdf_v_y : Val), csdf_type_T csdf_v_y ∧ csdf_wf csdf_v_y ∧ (csdf_atom_p csdf_v_x)) ∧ csdf_atom_p csdf_v_x`,
			"→ inside ∧":      `(csdf_atom_p csdf_v_x → csdf_atom_p csdf_v_x) ∧ csdf_atom_p csdf_v_x`,
		},
	}
	notations := map[string]obligationir.Notation{"isabelle": isabelle.Notation, "lean": lean.Notation}

	for prover, n := range notations {
		for name, f := range formulas {
			t.Run(prover+"/"+name, func(t *testing.T) {
				// Execute
				got, err := n.SpellFormula(logic.TreeOf(f))

				// Assert
				if err != nil {
					t.Fatal(err)
				}
				if got != want[prover][name] {
					t.Errorf("got %s, want %s", got, want[prover][name])
				}
			})
		}
	}
}
