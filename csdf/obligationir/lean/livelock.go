package lean

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
)

// Notation spells the formulas of an obligation in Lean 4, every value of
// the type Val.
var Notation = obligationir.Notation{
	And: ` ∧ `, Or: ` ∨ `, Not: `¬`, Implies: ` → `, True: `True`, False: `False`,
	Exists:     func(vars []string, body string) string { return `∃ ` + binders(vars) + `, ` + body },
	Forall:     func(vars []string, body string) string { return `∀ ` + binders(vars) + `, ` + body },
	Literal:    Literal,
	Wellformed: "csdf_wf",
}

// Literal spells a literal as a Val; an object as a ValDict of its keys,
// sorted.
var Literal = obligationir.LiteralSpeller{
	Int: func(d string) string { return "Val.ValInt " + signed(d) },
	Float: func(neg bool, sig uint64, exp int) string {
		return fmt.Sprintf("Val.ValFloat %t %d %s", neg, sig, signed(strconv.Itoa(exp)))
	},
	String: func(s string) string { return "Val.ValString " + quoted(s) },
	Bool:   func(b bool) string { return fmt.Sprintf("Val.ValBool %t", b) },
	Array:  func(items []string) string { return "Val.ValArray [" + strings.Join(items, ", ") + "]" },
	Object: func(keys, values []string) string {
		entries := make([]string, len(keys))
		for i := range keys {
			entries[i] = "(" + quoted(keys[i]) + ", " + values[i] + ")"
		}
		return "Val.ValDict [" + strings.Join(entries, ", ") + "]"
	},
}

func signed(d string) string {
	if strings.HasPrefix(d, "-") {
		return "(" + d + ")"
	}
	return d
}

// quoted is s as a string literal of Lean: a quote, a backslash and a
// control character escaped, any other character as it is.
func quoted(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, "\\x%02x", r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func binders(vars []string) string {
	bs := make([]string, len(vars))
	for i, v := range vars {
		bs[i] = `(` + v + ` : Val)`
	}
	return strings.Join(bs, ` `)
}

// WriteLivelockFree writes the livelock-freedom obligation of a
// diagram whose clauses are formulas, as the Isabelle back end does
// (isabelle.WriteLivelockFree).
func WriteLivelockFree(w io.Writer, ir obligationir.LivelockFree) error {
	return WriteLivelockFreeDefined(w, ir, "", obligationir.Definitions{})
}

// WriteLivelockFreeDefined writes the livelock-freedom obligation of ir as
// WriteLivelockFree does, with prelude after the value type
// (obligationir.Prelude) and the definitions defs in place of the
// declarations of the constants they define.
func WriteLivelockFreeDefined(w io.Writer, ir obligationir.LivelockFree, prelude string, defs obligationir.Definitions) error {
	text, err := livelockFree(ir, prelude, defs)
	if err != nil {
		return fmt.Errorf("lean.WriteLivelockFree: %w", err)
	}
	_, err = io.WriteString(w, text)
	return err
}

// livelockFree is the file WriteLivelockFree writes, made whole
// before any of it is written, so that an IR refused halfway writes nothing.
func livelockFree(ir obligationir.LivelockFree, prelude string, defs obligationir.Definitions) (string, error) {
	if err := ir.Validate(); err != nil {
		return "", err
	}
	var w strings.Builder
	if ir.Structurally {
		return "-- Livelock freedom holds structurally: no reachable tau-cycle. No proof obligation.\n", nil
	}
	side := obligationir.SideSingle
	io.WriteString(&w, LibraryImports+"\n\n"+nameCheckOff+"\n\n"+ValPrelude+"\n\n"+InhabitedVal+"\n\n"+obligationir.Prelude(prelude))
	ds, err := ir.Declarations(PredicateTODO)
	if err != nil {
		return "", err
	}
	writeStates(&w, side, ir.States)
	writeSymbols(&w, ds, defs)
	if err := WriteBuiltins(&w, obligationir.BuiltinsOf(ds)); err != nil {
		return "", err
	}
	if err := WriteLemmas(&w, ir.Lemmas); err != nil {
		return "", err
	}
	if err := WriteAssumptions(&w, side, ir.Assumptions); err != nil {
		return "", err
	}
	hypotheses := AssumptionNames(side, ir.Assumptions)
	if err := writeTransitionSystem(&w, side, ir); err != nil {
		return "", err
	}
	WriteLivelockTheorem(&w, side, "livelock_free", hypotheses)
	io.WriteString(&w, "\n")
	return w.String(), nil
}

// writeTransitionSystem writes the relations the livelock-freedom theorem of
// one side is stated over: init, step, Reachable and tauStep, each named for
// the side, over the states the inductive St of the side holds, which
// writeStates writes.
func writeTransitionSystem(w io.Writer, side obligationir.Side, ir obligationir.LivelockFree) error {
	st, init, reachable := side.Qualify("St"), side.Qualify("init"), side.Qualify("Reachable")
	states := ir.StateMap()
	initial, err := obligationir.InitDisjunct(Notation, side, states[ir.Init], ir.InitPost, dotted)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "def %s (s' : %s) : Prop :=\n  %s\n\n", init, st, initial)
	if err := writeRelation(w, side, "step", states, ir.Edges); err != nil {
		return err
	}
	fmt.Fprintf(w, `inductive %s : %s → Prop where
  | base (s : %s) : %s s → %s s
  | step (s s' : %s) : %s s → %s s s' → %s s'

`, reachable, st, st, init, reachable, st, reachable, side.Qualify("step"), reachable)
	return writeRelation(w, side, "tauStep", states, ir.TauEdges())
}

func dotted(ctor string) string { return "." + ctor }

func writeStates(w io.Writer, side obligationir.Side, ss []obligationir.State) {
	io.WriteString(w, "inductive "+side.Qualify("St")+" where\n")
	for _, s := range ss {
		io.WriteString(w, "  | "+side.Ctor(csdf.StateID(s.Name)))
		for _, v := range s.Names() {
			io.WriteString(w, " ("+obligationir.VarName(v)+" : Val)")
		}
		if obligationir.IsMangled(s.Name) || len(s.Vars) > 0 {
			io.WriteString(w, " -- "+SanitizeComment(s.Name+obligationir.VarsComment(s.Vars)))
		}
		io.WriteString(w, "\n")
	}
	io.WriteString(w, "\n")
}

func writeSymbols(w io.Writer, ds []obligationir.Declaration, defs obligationir.Definitions) {
	for _, d := range ds {
		if obligationir.Defined(d.Symbol) {
			continue
		}
		result := "Val"
		if d.Pred {
			result = "Prop"
		}
		if def, ok := defs[d.Name]; ok {
			for _, c := range d.Comments {
				if c != PredicateTODO {
					io.WriteString(w, "-- "+SanitizeComment(c)+"\n")
				}
			}
			binders := ""
			if len(def.Params) > 0 {
				binders = " (" + strings.Join(def.Params, " ") + " : Val)"
			}
			fmt.Fprintf(w, "def %s%s : %s := %s\n\n", d.Name, binders, result, def.Text)
			continue
		}
		for _, c := range d.Comments {
			io.WriteString(w, "-- "+SanitizeComment(c)+"\n")
		}
		io.WriteString(w, "opaque "+d.Name+" : "+strings.Repeat("Val → ", d.Arity)+result+"\n\n")
	}
}

func writeRelation(w io.Writer, side obligationir.Side, name string, states map[string]obligationir.State, edges []obligationir.Edge) error {
	d, err := obligationir.StepDisjuncts(Notation, side, states, edges, dotted)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "def %s (s s' : %s) : Prop :=\n  %s\n\n", side.Qualify(name), side.Qualify("St"), d)
	return nil
}
