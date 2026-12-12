package lean

import (
	"fmt"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/irname"
	"io"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/logic"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proofmodel"
)

// nameCheckOff silences Mathlib's naming linter: every name is mangled
// behind a prefix of its kind, and a mangled name holds "__".
const nameCheckOff = "set_option linter.style.nameCheck false"

// BaseModule is the name of the base module (docs/GLUE_COMMANDS.md, Proof
// definitions): the value type, what a map is and the builtins every
// obligation defines, which DEFS and the obligation import.
const BaseModule = proofmodel.LeanValueModule

// Base is the text of the base module, the same for every diagram
// (proofmodel.LeanValue).
func Base() string { return proofmodel.LeanValue() }

// Imports are the imports of an obligation importing first, then the base
// module, then imports (Supplied.Imports).
func Imports(first []string, imports []string) string {
	all := append(append(append([]string{}, first...), BaseModule), imports...)
	var b strings.Builder
	for _, m := range all {
		b.WriteString("import " + m + "\n")
	}
	return b.String()
}

// atDef defines that an instance, a record, is at a state: its state is it.
// A value that is no record is at no state.
const atDef = `def csdf_at : Val → Val → Prop
  | .ValRecord st _, s => st = s
  | _, _ => False

`

// WriteBuiltins defines the builtins b reads beyond those of the base
// module, as the Isabelle back end does (isabelle.WriteBuiltins).
func WriteBuiltins(w io.Writer, b obligationir.Builtins) error {
	defs, err := obligationir.BuiltinDefs(Notation, b)
	if err != nil {
		return fmt.Errorf("lean.WriteBuiltins: %w", err)
	}
	for _, d := range defs {
		fmt.Fprintf(w, "def %s (%s : Val) : Prop :=\n  %s\n\n", d.Name, strings.Join(d.Params, " "), d.Body)
	}
	if b.At {
		io.WriteString(w, atDef)
	}
	for i, st := range b.States {
		fmt.Fprintf(w, "def %s : Val := .ValInt %d\n\n", st, i)
	}
	return nil
}

// WriteLemmas proves what the builtins mean from their definitions, by the
// projection of a definition the lemma's shape says, so that the prover
// checks it rather than an obligation assuming it.
func WriteLemmas(w io.Writer, lemmas []logic.Tree) error {
	for i, l := range lemmas {
		f, err := Notation.SpellFormula(l)
		if err != nil {
			return fmt.Errorf("lean.WriteLemmas: %w", err)
		}
		kind, n, states, err := obligationir.LemmaShape(l)
		if err != nil {
			return fmt.Errorf("lean.WriteLemmas: %w", err)
		}
		var proof string
		switch kind {
		case obligationir.LemmaEmpty:
			proof = "fun _ k h => And.right h k"
		case obligationir.LemmaMeaning:
			proof = "fun" + strings.Repeat(" _", n) + " h => And.right (And.right h)"
		case obligationir.LemmaApart:
			proof = fmt.Sprintf("by\n    intro t h\n    cases t <;> simp_all [csdf_at, %s, %s]\n    all_goals (obtain ⟨rfl, h2⟩ := h; simp at h2)", states[0], states[1])
		}
		fmt.Fprintf(w, "theorem %s : %s :=\n  %s\n\n", irname.LemmaName(i+1), f, proof)
	}
	return nil
}
