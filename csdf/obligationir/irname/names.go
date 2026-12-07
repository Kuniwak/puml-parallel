package irname

import (
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligation"
)

// The identifiers a formula's symbols become in a prover. Each category has a
// prefix of its own under csdf_, the prefix of every name of the skeleton, so
// that no name a user's definitions give meets one (docs/GLUE_COMMANDS.md,
// Proof definitions); no prefix begins another, and none meets the vocabulary
// a back end declares itself (step, init, reachable, St_, assume_); the name
// after it is Mangled, which is injective, so no two symbols meet.
//
//	csdf_atom_<text>   the predicate an atom is, named by its text with $_i marks
//	csdf_fn_<name>     a function of the environment
//	csdf_state_<name>  a state of a local diagram, as csdf_at names it
//	csdf_field_<name>  the field name of a record
//	csdf_type_<name>   that a value is of the type name
//	csdf_v_<name>      a variable, primed or not (Mangle spells the prime)
//
// IndexSymbol is the entry of a map under a key. The csdf_* predicates keep
// their names, but csdf_frame takes the number of its keys after it, since
// a prover's constant has one arity.
const (
	AtomPrefix  = "csdf_atom_"
	FnPrefix    = "csdf_fn_"
	StatePrefix = "csdf_state_"
	FieldPrefix = "csdf_field_"
	TypePrefix  = "csdf_type_"
	IndexSymbol = "csdf_index"
	LemmaPrefix = "csdf_lemma_"
)

// AtomName is the predicate the atom of text is.
func AtomName(text string) string { return AtomPrefix + Mangle(text) }

// TypeName is the predicate that a value is of the type typ.
func TypeName(typ string) string { return TypePrefix + Mangle(typ) }

// FieldName is the function the field name of a record is.
func FieldName(name string) string { return FieldPrefix + Mangle(name) }

// FunctionName is the constant a function of the logic is: a state of a
// local diagram when csdf/obligation named it so (IsState), and otherwise a
// function of the environment.
func FunctionName(fn string) string {
	if IsState(fn) {
		return StatePrefix + Mangle(strings.TrimPrefix(fn, obligation.StatePrefix))
	}
	return FnPrefix + Mangle(fn)
}

// IsState reports whether fn is a constant obligation.StateConstant names: it
// begins with obligation.StatePrefix and holds a dot, which no function of
// the environment does, since its name is an identifier.
func IsState(fn string) bool {
	return strings.HasPrefix(fn, obligation.StatePrefix) && strings.Contains(fn, ".")
}

// LemmaName is the lemma the i-th meaning of the builtins an obligation proves is, from 1.
func LemmaName(i int) string { return fmt.Sprintf("%s%d", LemmaPrefix, i) }

// PredName is the predicate a csdf_* predicate of n arguments is.
func PredName(name string, n int) string {
	if name == obligation.PredFrame {
		return fmt.Sprintf("%s%d", name, n-2)
	}
	return name
}

// TauCtor is the event a tau edge performs. Hiding it is what makes it internal:
// a hidden event produces instability and, on an infinite run of them, divergence,
// which is exactly what a tau edge means. The name is reserved and cannot clash
// with a user event, because "tau" itself never becomes a constructor.
const TauCtor = "HTau"

// EventCtor is the event datatype constructor standing for an event.
// It is not side-qualified: the two diagrams are compared over one alphabet.
func EventCtor(e csdf.Event) string {
	if e == csdf.Tau {
		return TauCtor
	}
	return "Ev_" + Mangle(string(e))
}
