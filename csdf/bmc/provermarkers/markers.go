// Package provermarkers is the markers of the proof glues, version 2
// (docs/NO_BUILTIN_SYNTAX.md, Proof glues), of Isabelle and Lean: each
// construct is spelled as an application of the skeleton's csdf_* constant
// the construct table names for the prover (csdfbmc/constructs, "spellings"),
// its arguments in the order of the construct, separated by spaces, and
// exactly those applications are lifted back. Render and Lift answer as the
// conformance answers of the proof glues say (csdf/bmc/proverglue), the
// words of their errors included, Python's, over the values of
// csdf/internal/pyvalue.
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
// A literal is written by the skeleton's val constructors as the
// obligations spell it (csdf/obligationir/isabelle, csdf/obligationir/lean):
// an integer, a float of its canonical parts, a string, a truth value, an
// array or an object of literals; NaN and the infinities have none.
//
// A string has one spelling. In Isabelle it is ”TEXT” when TEXT is
// printable ASCII holding no quote or backslash, and otherwise only the
// list of its UTF-8 bytes, [CHR 0xE9, ...] (two upper-case hexadecimal
// digits); ”鍵” and [CHR 0x41] are errors. In Lean it is "TEXT" escaping
// only \" , \\ and a control character as \xhh (two lower-case digits);
// any other escape is an error.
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
package provermarkers

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/isabelle"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/lean"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc/constructs"
)

// Provers are the provers of the proof glues, in order.
var Provers = []target.Name{target.NameIsabelle, target.NameLean}

// Version is the version of the spellings Render writes; Reads are those
// Lift reads.
const Version = "2"

var Reads = []string{"1", "2"}

// prefix is the prefix reserved for the skeleton's constants.
const prefix = "csdf_"

const (
	shapeTerm     = "term"
	shapeString   = "string"
	shapeHole     = "hole"
	shapeHoles    = "holes"
	shapePairs    = "pairs"
	shapeBindings = "bindings"
	shapeForm     = "form"
)

type syntax struct {
	conjunction string
	looser      []string
	val         string
	true, false string
}

var syntaxes = map[target.Name]syntax{
	target.NameIsabelle: {conjunction: `\<and>`, looser: []string{`\<or>`, `\<longrightarrow>`, `\<longleftrightarrow>`, `\<Longrightarrow>`,
		`\<forall>`, `\<exists>`, `\<lambda>`, `\<equiv>`, "|", "-->", "<->", "&", "if", "let", "case", "ALL", "EX"},
		val: "", true: "True", false: "False"},
	target.NameLean: {conjunction: "∧", looser: []string{"∨", "→", "↔", "∀", "∃", "λ", "fun", "||", "&&", "->", "<->", "if", "let", "match"},
		val: "Val.", true: "true", false: "false"},
}

// spellers are the literals' spellers of the provers: the obligations',
// Isabelle's writing a string ”s” when it can (isabelleString).
var spellers = map[target.Name]obligationir.LiteralSpeller{
	target.NameIsabelle: isabelleSpeller(),
	target.NameLean:     lean.Literal,
}

func isabelleSpeller() obligationir.LiteralSpeller {
	sp := isabelle.Literal
	sp.String = func(s string) string { return "ValString " + isabelleString(s) }
	sp.Object = func(keys, values []string) string {
		entries := make([]string, len(keys))
		for i := range keys {
			entries[i] = "(" + isabelleString(keys[i]) + ", " + values[i] + ")"
		}
		return "ValDict [" + strings.Join(entries, ", ") + "]"
	}
	return sp
}

// Markers is the markers of the proof glue of a prover.
type Markers struct {
	prover     target.Name
	syntax     syntax
	byName     map[string]constructs.Row
	bySpelling map[string]constructs.Row
	// speller spells the literals, as the obligations of the prover do
	// but for Isabelle's strings (isabelleString).
	speller obligationir.LiteralSpeller
	// names are the names of the constructs in the table's order, and
	// constants their spellings sorted, as errors list them.
	names, constants string
}

// New is the markers of prover, one of Provers.
func New(prover target.Name) (*Markers, error) {
	s, ok := syntaxes[prover]
	if !ok {
		return nil, fmt.Errorf("provermarkers.New: no proof glue of %q; the provers are %s", prover, ProverList())
	}
	m := &Markers{prover: prover, syntax: s, speller: spellers[prover], byName: map[string]constructs.Row{}, bySpelling: map[string]constructs.Row{}}
	var names, constants []string
	for _, r := range constructs.Rows() {
		spelling, ok := r.Spellings[string(prover)]
		if !ok {
			return nil, fmt.Errorf("provermarkers.New: the table of the constructs spells %s in no %s", r.Name, prover)
		}
		m.byName[r.Name] = r
		m.bySpelling[spelling] = r
		names = append(names, r.Name)
		constants = append(constants, spelling)
	}
	slices.Sort(constants)
	m.names, m.constants = strings.Join(names, ", "), strings.Join(constants, ", ")
	return m, nil
}

// Prover is the prover the markers are of.
func (m *Markers) Prover() target.Name { return m.prover }

// ProverList is Provers, joined by commas, as errors list them.
func ProverList() string {
	names := make([]string, len(Provers))
	for i, p := range Provers {
		names[i] = string(p)
	}
	return strings.Join(names, ", ")
}

// MarkerError is a csdf_ constant of no construct, or applied to arguments
// not of the shape of its construct.
type MarkerError struct{ Msg string }

func (e *MarkerError) Error() string { return e.Msg }

func markerError(format string, args ...any) error {
	return &MarkerError{Msg: fmt.Sprintf(format, args...)}
}
