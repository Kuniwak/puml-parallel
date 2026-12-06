// Package provermarkers is the markers of the proof glues, version 2
// (docs/NO_BUILTIN_SYNTAX.md, Proof glues): each construct is spelled as an
// application of the skeleton's constant the construct table names for the
// prover (csdfbmc/constructs, "spellings"), csdf_eq, csdf_at, ..., its
// arguments in the order of the construct, separated by spaces:
//
//	| Shape | Isabelle | Lean |
//	|---|---|---|
//	| TERM | $x, (ValInt 0), (csdf_index $m $k), (TEXT) | $x, (Val.ValInt 0), (csdf_index $m $k), (TEXT) |
//	| name (STATE, TYPE, FUNCTION) | ''Busy'' | "Busy" |
//	| hole | $x | $x |
//	| holes, pairs | [$a, $b], [($a, $b)] | [$a, $b], [($a, $b)] |
//	| bindings | [($x, TERM), ($x', TERM)] | [($x, TERM), ($x', TERM)] |
//	| FORM | (MARKER), (ATOM), (A \<and> B) | (MARKER), (ATOM), (A ∧ B) |
//	| the rest | a list, [''Busy'', ''Done''] | a list, ["Busy", "Done"] |
//
// The bound name of an exists is a bound hole ?name, which the tools cut
// and the glue reads as any hole; version 1, which only csdflint -rewrite
// lifts, spells it as a hole $name, and spells the rest alike.
//
// For example in Isabelle
//
//	csdf_at $m [''Busy'', ''Done'']
//	csdf_hide (csdf_eq $n' (ValInt 0) \<and> ($n > 0)) $n
//
// A literal is written by the skeleton's val constructors as the
// obligations spell it (csdf/obligationir/isabelle, csdf/obligationir/lean):
// an integer, a float of its canonical parts, a string, a truth value, an
// array or an object of literals; NaN and the infinities have none.
//
// A string has one spelling. In Isabelle it is the text in doubled single
// quotes when it is printable ASCII holding no quote or backslash, and
// otherwise only the list of its UTF-8 bytes, [CHR 0xE9, ...] (two
// upper-case hexadecimal digits); any other is an error:
//
//	''Busy''   [CHR 0xE9, CHR 0x8D, CHR 0xB5]
//
// In Lean it is "TEXT" escaping only \" , \\ and a control character as
// \xhh (two lower-case digits); any other escape is an error.
//
// A conjunction has one spelling too: the prover's conjunction (\<and>, ∧)
// between its conjuncts, each atom and conjunction of them in parentheses,
// at the top of an atom and within a FORM argument alike. A conjunction at
// the top of an atom lifts to its conjuncts whether or not it holds a
// marker, unless a looser connective or a binder stands at the top too.
//
// Every application of a csdf_ constant, wherever it stands (under another
// connective, as an argument), has to be of a construct and of its exact
// shape, or lift is an error. Where it stands decides only whether it is
// lifted: an atom is a marker when it is one application, and text holding
// none, or holding them only under another connective or as arguments, is
// an opaque atom.
//
// The constructs and the shapes of their arguments are those of
// csdf/markers; this package spells and reads them in the prover's
// language. A FORM is a rendering.Form, its literals values of the tagged
// encoding of the protocol (Glue.Render).
package provermarkers

import (
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/markers"
)

// Markers is the version of the spellings Render writes.
const Markers = "2"

// Reads are the versions of the spellings Lift reads.
var Reads = []string{"1", "2"}

// Provers are the provers of the proof glues.
var Provers = []string{"isabelle", "lean"}

// Prefix is the prefix reserved for the skeleton's constants.
const Prefix = "csdf_"

// MarkerError is a csdf_ constant of no construct, or applied to
// arguments not of the shape of its construct.
type MarkerError struct{ Msg string }

func (e *MarkerError) Error() string { return e.Msg }

func markerError(format string, args ...any) *MarkerError {
	return &MarkerError{Msg: fmt.Sprintf(format, args...)}
}

type syntax struct {
	conjunction string
	looser      map[string]bool
	val         string
	true_       string
	false_      string
}

func set(xs ...string) map[string]bool {
	m := map[string]bool{}
	for _, x := range xs {
		m[x] = true
	}
	return m
}

var syntaxes = map[string]syntax{
	"isabelle": {`\<and>`, set(`\<or>`, `\<longrightarrow>`, `\<longleftrightarrow>`, `\<Longrightarrow>`, `\<forall>`, `\<exists>`,
		`\<lambda>`, `\<equiv>`, "|", "-->", "<->", "&", "if", "let", "case", "ALL", "EX"), "", "True", "False"},
	"lean": {"∧", set("∨", "→", "↔", "∀", "∃", "λ", "fun", "||", "&&", "->", "<->", "if", "let", "match"), "Val.", "true", "false"},
}

const operatorChars = "-<>|&=~:+*/!^%"

// Glue is the markers of the proof glue of a prover (rendering.Glue).
type Glue struct {
	prover     string
	s          syntax
	constructs []markers.Construct
}

// New is the markers of prover; a prover of no proof glue is an error.
func New(prover string) (*Glue, error) {
	s, ok := syntaxes[prover]
	if !ok {
		return nil, fmt.Errorf("no proof glue of %q; the provers are %s", prover, strings.Join(Provers, ", "))
	}
	return &Glue{prover: prover, s: s, constructs: markers.Table(prover)}, nil
}

// Language is the prover's language and the version of the markers
// Render writes.
func (g *Glue) Language() core.Language { return core.Language{Name: g.prover, Version: Markers} }

// item is a character of an atom's text, or a hole, the index of the
// argument it reads.
type item struct {
	ch     string
	hole   int
	isHole bool
}

func chars(s string) []item {
	out := []item{}
	for _, r := range s {
		out = append(out, item{ch: string(r)})
	}
	return out
}

func holeItem(n int) item { return item{hole: n, isHole: true} }

// is is whether x is the character s.
func (x item) is(s string) bool { return !x.isHole && x.ch == s }

func isText(seq []item, i int, s string) bool { return i < len(seq) && seq[i].is(s) }

// flatten is the text of the atom of a FORM as a list of its characters,
// each hole the index of the argument it reads.
func flatten(a any) ([]item, error) {
	obj, ok := a.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("an atom is an object of text and holes, not %v", a)
	}
	ts, err := markers.List(obj["text"])
	if err != nil {
		return nil, err
	}
	hs, err := markers.List(obj["holes"])
	if err != nil {
		return nil, err
	}
	if len(ts) != len(hs)+1 {
		return nil, fmt.Errorf("an atom has one piece of text more than it has holes, not %d pieces for %d holes", len(ts), len(hs))
	}
	text := make([]string, len(ts))
	for i, t := range ts {
		s, ok := t.(string)
		if !ok {
			return nil, fmt.Errorf("the text of an atom is strings, not %v", ts)
		}
		text[i] = s
	}
	holes := make([]int, len(hs))
	for i, h := range hs {
		if holes[i], err = markers.Index(h); err != nil {
			return nil, err
		}
	}
	return items(text, holes), nil
}

// items are the characters of text, each hole between its pieces the
// index of the argument it reads.
func items(text []string, holes []int) []item {
	out := chars(text[0])
	for i, h := range holes {
		out = append(append(out, holeItem(h)), chars(text[i+1])...)
	}
	return out
}

func unflatten(seq []item) ([]string, []int) {
	text, holes := []string{}, []int{}
	var b strings.Builder
	for _, x := range seq {
		if x.isHole {
			text = append(text, b.String())
			holes = append(holes, x.hole)
			b.Reset()
		} else {
			b.WriteString(x.ch)
		}
	}
	return append(text, b.String()), holes
}

func strip(seq []item) []item {
	a, b := 0, len(seq)
	for a < b && !seq[a].isHole && isSpace(seq[a].ch) {
		a++
	}
	for b > a && !seq[b-1].isHole && isSpace(seq[b-1].ch) {
		b--
	}
	return seq[a:b]
}

func shown(seq []item) string {
	var b strings.Builder
	for _, x := range seq {
		if x.isHole {
			fmt.Fprintf(&b, "$%d", x.hole)
		} else {
			b.WriteString(x.ch)
		}
	}
	return b.String()
}

// isabelleQuotable is whether s is written in doubled single quotes in
// Isabelle: printable ASCII but quotes and backslashes.
func isabelleQuotable(s string) bool {
	for _, r := range s {
		if r < ' ' || r > '~' || r == '\'' || r == '\\' {
			return false
		}
	}
	return true
}

// escaped is whether a Lean string writes r as \xhh: a control character.
func escaped(r rune) bool { return r < 0x20 || r == 0x7f }
