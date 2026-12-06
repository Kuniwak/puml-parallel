// Package cspm reads scripts of CSPm, the machine-readable CSP of FDR
// (docs/CSPM.md): the syntax tree of a script, nothing of its meaning read.
// It reads the fragment without data: channels that carry no value, and the
// process operators over them.
package cspm

// Pos is a position in the source: its 1-based line, and its 1-based column
// counted in Unicode code points.
type Pos struct {
	Line int `json:"line"`
	Col  int `json:"col"`
}

// Position is where the element starts.
func (p Pos) Position() Pos { return p }

// Script is a script as written: its declarations in order.
type Script struct {
	// Path is the path of the file the source was read from, "" when it is
	// not known, such as for standard input.
	Path  string
	Decls []Decl
}

// Ident is a name as written, where it is written.
type Ident struct {
	Pos
	Name string `json:"name"`
}

// Decl is a declaration of a script: *ChannelDecl, *Definition or *Assert.
// It is a sealed sum type: no function type could tell the cases apart, and
// no package outside this one adds a case.
type Decl interface{ Position() Pos }

// ChannelDecl is "channel a, b": channels that carry no value.
type ChannelDecl struct {
	Pos
	Names []Ident
}

// Definition is "N = e": the name N of a process or of a set of events.
type Definition struct {
	Pos
	Name Ident
	Body Expr
}

// Model is the semantic model of an assertion of refinement.
type Model string

// The models of refinement CSPm writes "[T=", "[F=" and "[FD=".
const (
	ModelTraces             Model = "T"
	ModelFailures           Model = "F"
	ModelFailuresDivergence Model = "FD"
)

// Assert is "assert Spec [M= Impl", a refinement in the model M.
type Assert struct {
	Pos
	Spec  Expr
	Model Model
	Impl  Expr
}

// Expr is an expression: a process or a set of events. Its cases are the
// types below. It is a sealed sum type, as Decl is.
type Expr interface{ Position() Pos }

// Stop is STOP, the process that does nothing.
type Stop struct{ Pos }

// Skip is SKIP, the process that terminates.
type Skip struct{ Pos }

// Name is a reference to a definition.
type Name struct {
	Pos
	Name string
}

// Paren is "(e)", kept as written.
type Paren struct {
	Pos
	Expr Expr
}

// Prefix is "a -> P".
type Prefix struct {
	Pos
	Event Ident
	Proc  Expr
}

// Op is a binary operator on processes that takes no argument but its
// operands.
type Op string

// The binary operators on processes that take no argument.
const (
	OpExternalChoice Op = "[]"
	OpInternalChoice Op = "|~|"
	OpSequential     Op = ";"
	OpInterleave     Op = "|||"
)

// Binary is "L op R" for an Op.
type Binary struct {
	Pos
	Op   Op
	L, R Expr
}

// GenParallel is "L [| Sync |] R".
type GenParallel struct {
	Pos
	L    Expr
	Sync Expr
	R    Expr
}

// AlphaParallel is "L [A || B] R".
type AlphaParallel struct {
	Pos
	L    Expr
	A, B Expr
	R    Expr
}

// Hide is "P \ Set".
type Hide struct {
	Pos
	Proc Expr
	Set  Expr
}

// RenamePair is "From <- To" of a renaming.
type RenamePair struct {
	From Ident `json:"from"`
	To   Ident `json:"to"`
}

// Rename is "P [[ a <- b, ... ]]".
type Rename struct {
	Pos
	Proc  Expr
	Pairs []RenamePair
}

// Set is "{a, b}", or "{| a, b |}" (Closure), the events of the channels
// a and b, which for channels that carry no value is the same set.
type Set struct {
	Pos
	Closure bool
	Events  []Ident
}
