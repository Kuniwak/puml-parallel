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
// A string has one spelling. In Isabelle it is ”TEXT” when TEXT is
// printable ASCII holding no quote or backslash, and otherwise only the
// list of its UTF-8 bytes, [CHR 0xE9, ...] (two upper-case hexadecimal
// digits); ”鍵” and [CHR 0x41] are errors. In Lean it is "TEXT" escaping
// only \" , \\ and a control character as \xhh (two lower-case digits); any
// other escape is an error.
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
// FORMs, ATOMs and values are those of csdf/pyjson, and the errors are
// *pyjson.Error, as the Python twin of the markers held and raised them;
// an error of the markers' own is of the type MarkerError.
package provermarkers

import (
	"math/big"
	"sort"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/pyjson"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc/constructs"
)

// Markers is the version of the spellings render writes.
const Markers = "2"

// Reads are the versions of the spellings lift reads.
var Reads = []string{"1", "2"}

// Provers are the provers of the proof glues.
var Provers = []string{"isabelle", "lean"}

// Prefix is the prefix reserved for the skeleton's constants.
const Prefix = "csdf_"

// MarkerError is the type of the error of a csdf_ constant of no
// construct, or applied to arguments not of the shape of its construct.
const MarkerError = "MarkerError"

func markerError(msg string) *pyjson.Error { return &pyjson.Error{Type: MarkerError, Msg: msg} }

// IsMarkerError is whether err is a MarkerError.
func IsMarkerError(err error) bool {
	e, ok := err.(*pyjson.Error)
	return ok && e.Type == MarkerError
}

const (
	argTerm     = "term"
	argString   = "string"
	argHole     = "hole"
	argHoles    = "holes"
	argPairs    = "pairs"
	argForm     = "form"
	argBindings = "bindings"
)

type construct struct {
	name      string
	term      bool
	shapes    []string
	rest      string
	hasRest   bool
	least     int
	fields    []string
	spellings map[string]string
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

// Glue is the markers of the proof glue of a prover.
type Glue struct {
	prover     string
	s          syntax
	byName     map[string]*construct
	names      []string
	bySpelling map[string]*construct
}

// New is the markers of prover; a prover of no proof glue is a ValueError.
func New(prover string) (*Glue, error) {
	s, ok := syntaxes[prover]
	if !ok {
		return nil, pyjson.Errorf("ValueError", "no proof glue of %s; the provers are %s", pyjson.StrRepr(prover), strings.Join(Provers, ", "))
	}
	g := &Glue{prover: prover, s: s, byName: map[string]*construct{}, bySpelling: map[string]*construct{}}
	for _, r := range constructs.Rows() {
		c := &construct{name: r.Name, term: r.Term, shapes: r.Shapes, rest: r.Rest, hasRest: r.Rest != "", least: r.Least,
			fields: r.Fields, spellings: r.Spellings}
		g.byName[r.Name] = c
		g.names = append(g.names, r.Name)
		g.bySpelling[r.Spellings[prover]] = c
	}
	return g, nil
}

// item is a character of an atom's text, or a hole, the index of the
// argument it reads.
type item struct {
	ch   string
	hole *big.Int
}

func chars(s string) []item {
	out := []item{}
	for _, r := range s {
		out = append(out, item{ch: string(r)})
	}
	return out
}

func holeItem(n *big.Int) item { return item{hole: n} }

func (x item) isHole() bool { return x.hole != nil }

// is is whether x is the character s.
func (x item) is(s string) bool { return !x.isHole() && x.ch == s }

func at(seq []item, i int) (item, bool) {
	if i < len(seq) {
		return seq[i], true
	}
	return item{}, false
}

func isText(seq []item, i int, s string) bool {
	x, ok := at(seq, i)
	return ok && x.is(s)
}

func onlyKey(form pyjson.Value) (string, error) {
	o, ok := form.(*pyjson.Object)
	if !ok || o.Len() != 1 {
		return "", pyjson.Errorf("ValueError", "a form or a term is an object of one key, not %s", pyjson.Repr(form))
	}
	return o.Keys()[0], nil
}

func get(o pyjson.Value, k string) pyjson.Value {
	v, _ := o.(*pyjson.Object).Get(k)
	return v
}

func list(args pyjson.Value) (pyjson.List, error) {
	l, ok := args.(pyjson.List)
	if !ok {
		return nil, pyjson.Errorf("ValueError", "the arguments of a construct are a list, not %s", pyjson.Repr(args))
	}
	return l, nil
}

func index(i pyjson.Value) (*big.Int, error) {
	n, ok := i.(*big.Int)
	if !ok || n.Sign() < 0 {
		return nil, pyjson.Errorf("ValueError", "%s is not the index of an argument", pyjson.Repr(i))
	}
	return n, nil
}

// flatten is the text of atom as a list of its characters, each hole the
// index of the argument it reads.
func flatten(atom pyjson.Value) ([]item, error) {
	text, err := pyjson.GetItem(atom, "text")
	if err != nil {
		return nil, err
	}
	holes, err := pyjson.GetItem(atom, "holes")
	if err != nil {
		return nil, err
	}
	nt, err := pyjson.Len(text)
	if err != nil {
		return nil, err
	}
	nh, err := pyjson.Len(holes)
	if err != nil {
		return nil, err
	}
	if nt != nh+1 {
		return nil, pyjson.Errorf("ValueError", "an atom has one piece of text more than it has holes, not %d pieces for %d holes", nt, nh)
	}
	pieces, err := pyjson.Iter(text)
	if err != nil {
		return nil, err
	}
	out, err := piece(pieces[0])
	if err != nil {
		return nil, err
	}
	hs, err := pyjson.Iter(holes)
	if err != nil {
		return nil, err
	}
	for k, h := range hs {
		if k+1 >= len(pieces) {
			break
		}
		n, err := index(h)
		if err != nil {
			return nil, err
		}
		out = append(out, holeItem(n))
		p, err := piece(pieces[k+1])
		if err != nil {
			return nil, err
		}
		out = append(out, p...)
	}
	return out, nil
}

// piece is list(p) of a piece of text.
func piece(p pyjson.Value) ([]item, error) {
	if s, ok := p.(string); ok {
		return chars(s), nil
	}
	return nil, pyjson.Errorf("TypeError", "'%s' object is not iterable", pyjson.TypeName(p))
}

func unflatten(seq []item) (pyjson.List, pyjson.List) {
	text, holes := pyjson.List{}, pyjson.List{}
	var b strings.Builder
	for _, x := range seq {
		if x.isHole() {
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
	for a < b && !seq[a].isHole() && isSpaceStr(seq[a].ch) {
		a++
	}
	for b > a && !seq[b-1].isHole() && isSpaceStr(seq[b-1].ch) {
		b--
	}
	return seq[a:b]
}

func isSpaceStr(s string) bool {
	for _, r := range s {
		return pyjson.IsSpace(r)
	}
	return false
}

func shown(seq []item) string {
	var b strings.Builder
	for _, x := range seq {
		if x.isHole() {
			b.WriteString("$" + x.hole.String())
		} else {
			b.WriteString(x.ch)
		}
	}
	return b.String()
}

// isabelleQuotable is whether s is written as ”s” in Isabelle: printable
// ASCII but quotes and backslashes.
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

func sortedKeys(m map[string]*construct) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
