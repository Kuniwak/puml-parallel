package obligationir

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/irname"
	"strconv"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
)

// Side names one diagram inside an obligation theory. Everything derived from a
// source location has to be side-qualified once two diagrams share a theory,
// because state ids and line numbers collide between two input files; the empty
// side is the single-diagram case and keeps the unqualified spelling.
//
// Predicate names (pred_<id>) are deliberately *not* qualified: the id hashes the
// text and argument types, so a predicate occurring in both diagrams dedupes into
// one placeholder that is filled once (which holds as long as no two predicates
// collide under that hash; see PredicateSet). Every backend must agree on these
// spellings.
type Side struct {
	Suffix     string // appended to declaration names: "" | "_S" | "_I"
	CtorPrefix string // prepended to state constructors: "" | "S_" | "I_"
}

var (
	// The single-diagram case still prefixes its state constructors: a state id
	// is a CSDF name, and an unprefixed constructor can collide with a keyword or
	// with a constant the generator declares itself (a state called "init" would
	// be declared twice).
	SideSingle = Side{CtorPrefix: "St_"}
	SideSpec   = Side{Suffix: "_S", CtorPrefix: "S_"}
	SideImpl   = Side{Suffix: "_I", CtorPrefix: "I_"}

	// The transition-system layer of a refinement side. Its state datatype shares
	// a theory with the process-name datatype, and no two datatypes may declare
	// the same constructor, so its constructors carry the extra St_ prefix while
	// everything else (st_S, step_S, guard_S_L<n>, ...) keeps the side's spelling.
	SideSpecStates = Side{Suffix: "_S", CtorPrefix: "St_S_"}
	SideImplStates = Side{Suffix: "_I", CtorPrefix: "St_I_"}
)

// Ctor is the state datatype constructor standing for the state id.
func (s Side) Ctor(id csdf.StateID) string { return s.CtorPrefix + irname.Mangle(string(id)) }

// Qualify side-qualifies a declaration name shared by both sides (st, step,
// tau_step, reachable, init, ...).
func (s Side) Qualify(name string) string { return name + s.Suffix }

// AssumptionName is the proposition standing for an assume note, named after
// the note's id. The id is a CSDF name, so it is mangled, and the name is
// side-qualified: an assumption belongs to the diagram that states it.
func (s Side) AssumptionName(id string) string { return s.Qualify("assume_" + irname.Mangle(id)) }

// GuardName is the alias of an edge's guard predicate, named after its source line.
func (s Side) GuardName(line int) string { return s.alias("guard", line) }

// PostName is the alias of an edge's post predicate, named after its source line.
func (s Side) PostName(line int) string { return s.alias("post", line) }

func (s Side) alias(kind string, line int) string {
	return kind + s.Suffix + "_L" + strconv.Itoa(line)
}
