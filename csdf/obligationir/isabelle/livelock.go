package isabelle

import (
	"fmt"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/irname"
	"io"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
)

// Notation spells the formulas of an obligation in Isabelle/HOL, every value
// of the type val.
var Notation = obligationir.Notation{
	And: ` \<and> `, Or: ` \<or> `, Not: `\<not> `, Implies: ` \<longrightarrow> `, True: `True`, False: `False`,
	Exists:     func(vars []string, body string) string { return `\<exists>` + binders(vars) + `. ` + body },
	Forall:     func(vars []string, body string) string { return `\<forall>` + binders(vars) + `. ` + body },
	Literal:    Literal,
	Wellformed: "csdf_wf",
}

// Literal spells a literal as a val: a string as the list of its UTF-8
// bytes, each a char, since a char of Isabelle/HOL is a byte; an object as
// a ValDict of its keys, sorted.
var Literal = obligationir.LiteralSpeller{
	Int: func(d string) string { return "ValInt " + signed(d) },
	Float: func(neg bool, sig uint64, exp int) string {
		return fmt.Sprintf("ValFloat %s %d %s", boolean(neg), sig, signed(strconv.Itoa(exp)))
	},
	String: func(s string) string { return "ValString " + chars(s) },
	Bool:   func(b bool) string { return "ValBool " + boolean(b) },
	Array:  func(items []string) string { return "ValArray [" + strings.Join(items, ", ") + "]" },
	Object: func(keys, values []string) string {
		entries := make([]string, len(keys))
		for i := range keys {
			entries[i] = "(" + chars(keys[i]) + ", " + values[i] + ")"
		}
		return "ValDict [" + strings.Join(entries, ", ") + "]"
	},
}

func signed(d string) string {
	if strings.HasPrefix(d, "-") {
		return "(" + d + ")"
	}
	return d
}

func boolean(b bool) string {
	if b {
		return "True"
	}
	return "False"
}

// String is s as a term of Isabelle/HOL: quoted between two pairs of
// single quotes when Quotable, else the list of its bytes (chars).
func String(s string) string {
	if Quotable(s) {
		return "''" + s + "''"
	}
	return chars(s)
}

// Quotable says whether Isabelle can quote s: printable ASCII but quotes
// and backslashes.
func Quotable(s string) bool {
	for _, r := range s {
		if r < ' ' || r > '~' || r == '\'' || r == '\\' {
			return false
		}
	}
	return true
}

// QuotedLiteral is Literal writing its strings, keys included, by String,
// as the markers of the proof glue do (csdf/glue/provermarkers).
var QuotedLiteral = quotedLiteral()

func quotedLiteral() obligationir.LiteralSpeller {
	sp := Literal
	sp.String = func(s string) string { return "ValString " + String(s) }
	sp.Object = func(keys, values []string) string {
		entries := make([]string, len(keys))
		for i := range keys {
			entries[i] = "(" + String(keys[i]) + ", " + values[i] + ")"
		}
		return "ValDict [" + strings.Join(entries, ", ") + "]"
	}
	return sp
}

// chars is s as a string of Isabelle/HOL, the list of its bytes.
func chars(s string) string {
	cs := make([]string, len(s))
	for i := 0; i < len(s); i++ {
		cs[i] = fmt.Sprintf("CHR 0x%02X", s[i])
	}
	return "[" + strings.Join(cs, ", ") + "]"
}

func binders(vars []string) string {
	bs := make([]string, len(vars))
	for i, v := range vars {
		bs[i] = `(` + v + `::val)`
	}
	return strings.Join(bs, ` `)
}

// WriteLivelockFree writes the livelock-freedom obligation of a
// diagram whose clauses are formulas. The clauses are spelled, not left
// opaque: what stays uninterpreted is the environment, each atom, function
// and type a constant under a TODO(csdf) marker beside the text it was named
// by; the builtins are defined, what they mean proved as lemmas, and the
// theorem is stated under the diagram's assumptions alone.
func WriteLivelockFree(w io.Writer, ir obligationir.LivelockFree) error {
	return WriteLivelockFreeDefined(w, ir, obligationir.Supplied{})
}

// WriteLivelockFreeDefined writes the livelock-freedom obligation of ir as
// WriteLivelockFree does, with what s supplies.
func WriteLivelockFreeDefined(w io.Writer, ir obligationir.LivelockFree, s obligationir.Supplied) error {
	text, err := livelockFree(ir, s)
	if err != nil {
		return fmt.Errorf("isabelle.WriteLivelockFree: %w", err)
	}
	_, err = io.WriteString(w, text)
	return err
}

// LivelockTheory is the name of the theory of the livelock-freedom
// obligation.
const LivelockTheory = "Livelock_Obligation"

// livelockFree is the theory WriteLivelockFree writes, made
// whole before any of it is written, so that an IR refused halfway writes
// nothing.
func livelockFree(ir obligationir.LivelockFree, s obligationir.Supplied) (string, error) {
	if err := ir.Validate(); err != nil {
		return "", err
	}
	var w strings.Builder
	io.WriteString(&w, Header(LivelockTheory, nil, s.Imports))
	if ir.Structurally {
		io.WriteString(&w, "(* Livelock freedom holds structurally: no reachable tau-cycle. No proof obligation. *)\n\nend\n")
		return w.String(), nil
	}
	side := obligationir.SideSingle
	ds, err := ir.Declarations(PredicateTODO)
	if err != nil {
		return "", err
	}
	declare := func(w io.Writer) {
		writeStates(w, side, ir.States)
		writeSymbols(w, ds, s.Definitions)
	}
	if err := WriteDeclarations(&w, ds, declare, ir.Lemmas); err != nil {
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
	io.WriteString(&w, "\n\nend\n")
	return w.String(), nil
}

// writeTransitionSystem writes the relations the livelock-freedom theorem of
// one side is stated over: init, step, reachable and tau_step, each named
// for the side, over the states the datatype st of the side holds, which
// writeStates writes.
func writeTransitionSystem(w io.Writer, side obligationir.Side, ir obligationir.LivelockFree) error {
	st, init, reachable := side.Qualify("st"), side.Qualify("init"), side.Qualify("reachable")
	states := ir.StateMap()
	initial, err := obligationir.InitDisjunct(Notation, side, states[ir.Init], ir.InitPost, constructor)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "definition %s :: \"%s \\<Rightarrow> bool\"\n  where \"%s s' \\<equiv> %s\"\n\n", init, st, init, initial)
	if err := writeRelation(w, side, "step", states, ir.Edges); err != nil {
		return err
	}
	fmt.Fprintf(w, `inductive %s :: "%s \<Rightarrow> bool"
  where base: "%s s \<Longrightarrow> %s s"
  | step: "%s s \<Longrightarrow> %s s s' \<Longrightarrow> %s s'"

`, reachable, st, init, reachable, reachable, side.Qualify("step"), reachable)
	return writeRelation(w, side, "tau_step", states, ir.TauEdges())
}

func constructor(ctor string) string { return ctor }

func writeStates(w io.Writer, side obligationir.Side, ss []obligationir.State) {
	io.WriteString(w, "datatype "+side.Qualify("st")+" =")
	for i, s := range ss {
		if i > 0 {
			io.WriteString(w, "\n  |")
		}
		io.WriteString(w, " "+side.Ctor(csdf.StateID(s.Name)))
		for range s.Vars {
			io.WriteString(w, " val")
		}
		if irname.IsMangled(s.Name) || len(s.Vars) > 0 {
			io.WriteString(w, " "+comment(s.Name+obligationir.VarsComment(s.Vars)))
		}
	}
	io.WriteString(w, "\n\n")
}

func writeSymbols(w io.Writer, ds []obligationir.Declaration, defs obligationir.Definitions) {
	for _, d := range ds {
		if obligationir.Defined(d.Symbol) {
			continue
		}
		result := "val"
		if d.Pred {
			result = "bool"
		}
		typ := strings.Repeat("val \\<Rightarrow> ", d.Arity) + result
		if def, ok := defs[d.Name]; ok {
			for _, c := range d.Comments {
				if c != PredicateTODO {
					io.WriteString(w, comment(c)+"\n")
				}
			}
			lhs := strings.Join(append([]string{d.Name}, def.Params...), " ")
			fmt.Fprintf(w, "definition %s :: \"%s\"\n  where \"%s \\<equiv> %s\"\n\n", d.Name, typ, lhs, def.Text)
			continue
		}
		for _, c := range d.Comments {
			io.WriteString(w, comment(c)+"\n")
		}
		io.WriteString(w, "consts "+d.Name+" :: \""+typ+"\"\n\n")
	}
}

func writeRelation(w io.Writer, side obligationir.Side, name string, states map[string]obligationir.State, edges []obligationir.Edge) error {
	d, err := obligationir.StepDisjuncts(Notation, side, states, edges, constructor)
	if err != nil {
		return err
	}
	st, name := side.Qualify("st"), side.Qualify(name)
	fmt.Fprintf(w, "definition %s :: \"%s \\<Rightarrow> %s \\<Rightarrow> bool\"\n  where \"%s s s' \\<equiv> %s\"\n\n", name, st, st, name, d)
	return nil
}

// comment is s as an Isabelle comment, on one line and never closed early.
func comment(s string) string {
	s = strings.Join(strings.FieldsFunc(s, func(r rune) bool { return r == '\n' || r == '\r' }), " ")
	return "(* " + strings.ReplaceAll(s, "*)", "* )") + " *)"
}
