// Command csdfglue-go is the Go glue. These notes say how it meets the
// glue protocol (docs/GLUE_PROTOCOL.md); the protocol decides, this
// comment describes the code.
//
// The Go glue reads an atom as a Go expression. The atoms of a diagram, the
// definitions they share and the checks module are compiled into one
// program: an atom is a Go function the model, or the executable answering
// `next`, calls, with no process beside it and no request on a pipe.
//
// It answers the same questions as any glue of the evaluator protocol
// (csdfbmc/protocol.py): a guard atom says whether it holds of its arguments,
// a post atom gives the values after the step it allows, and the checks
// module gives `TYPES`, `GHOSTS`, `INVARIANTS`, `ENVIRONMENT` and
// `SYMMETRIC`. csdfbmc.python_glue is the reference implementation of those
// answers; an atom written in either glue means the same.
//
// From the major release the Go glue is the command `csdfglue-go [DEFS.go...]`
// of the evaluator protocol, the checks module split into the checks data and
// functions of the definitions, and `csdfirbmc go` removed
// (docs/GLUE_PROTOCOL.md); the sections below describe the release before it.
// The walk of `csdfirbmc go` is already removed (#515, step 1.8): a diagram
// is walked by the model `csdfiremit` emits (docs/GLUE_PROTOCOL.md,
// Migration), and `csdfirbmc go` answers `next` only.
//
// The language is named `go`. It provides evaluation, and answers `lift` and `term`
// at compile time (Lifting at compile time). It spells the
// constructs as markers (Markers below).
//
// # Values
//
// Every value an atom reads or gives is a `*value.Value` of csdf/bmc/value,
// the checker's own value, and every operation on it is a function of the
// package csdf/bmc/spec. A value is null, a truth value, an integer of any
// size, a float, a string, a tuple, a set, a map, or an instance of a family.
//
// Values keep their kinds, as the language's literals do
// (docs/CLAUSE_DESIGN.md, Literals): `1`, `true` and `1.0` are three values,
// three keys of a map and three elements of a set. A Go `int`, `bool` and
// `float64` would lose that, a Go map could not be keyed by a tuple or a set,
// and a Go zero value could not be told from a key that is not there. With
// `*value.Value`, a value an atom computes is the value the walk keeps, with
// no conversion between them.
//
// A Go `bool` is what a guard, a predicate of `spec.Any` and the like, and a
// comparison give; a Go `int` is what `spec.Len` and `spec.Count` give, and
// what indexes a `spec.Slice`. Everything else is a `*value.Value`.
//
// An instance of a family reaches an atom as the instance
// (`value.Instance`) of the fields its family observes at its local state,
// with the views it is at and every view of its family (docs/PROMOTION.md,
// Observations); it is read as the map of its fields by every function that
// reads a map, and `at(r, VIEW, ...)` reads where it is. The walk makes that
// instance of the rec it holds, in the one place that also makes what
// csdfbmc.python_glue is sent (csdfbmc.values.visible); an atom's compiled
// function receives its values already in that form.
//
// # Atoms
//
// An atom is one Go expression. A hole is written in the diagram as in any
// glue (`$x`, `$x'`; an entry of a map is the construct `index` and a
// field the construct `field`, and a bound `?x` is a hole too); the Go glue reads the hole of argument N
// as the Go identifier `_N`, a parameter of the function the atom is
// compiled to. An atom's own text may not use the names `_N`.
//
// The arguments are numbered in the order their holes first appear in the
// atom, from 0; a hole written again reads the same argument:
//
//	| Atom | Go |
//	| --- | --- |
//	| `Gt($y, $x)` | `Gt(_0, _1)` |
//	| `Eq($n', Add($n, $n))` | `Eq(_0, Add(_1, _1))` |
//
// A key written with holes `$_N` (ENVIRONMENT below) numbers them the same
// way: `$_1 > $_0` is refused (`clause.AtomOf`: hole 0 reads argument 1
// before argument 0); write `$_0 > $_1`.
//
// A definition is called by its name: `Small($n)` calls the definition
// `Small` with the argument `$n`. `$Small($n)` is the hole `$Small`, an
// argument named `Small`, followed by the text `(`, the hole `$n` and the
// text `)`, as csdfparse reads it; it calls no definition.
//
// The expression is read with these names in scope, and no other:
//
//   - every exported name of csdf/bmc/spec, unqualified (`Field`, `In`,
//     `Any`, ...);
//   - `value`, the package csdf/bmc/value;
//   - every name of the definitions, unqualified;
//   - `at`, the function `func(r *value.Value, views ...string) bool` that
//     says whether the instance r is at one of views of its family (`At` of
//     csdf/bmc/spec);
//   - `csdfbuiltin`, the marker package csdf/csdfbuiltin (Markers).
//
// A name of the definitions that is also a name of csdf/bmc/spec, or is
// `at`, `csdfbuiltin`, `CsdfAtoms` or `csdfAtomN`, is a compile error,
// reported as such.
//
// # Markers
//
// The Go glue spells each construct of docs/NO_BUILTIN_SYNTAX.md as a call
// of the marker package, its marker version 2, `go 2` in a diagram's
// `' CSDF-LANGUAGE` line:
//
//	| Construct | Spelling |
//	| --- | --- |
//	| eq, ne, in, notin | `csdfbuiltin.Eq(T, T)`, `.Ne`, `.In`, `.Notin` |
//	| at | `csdfbuiltin.At(T, "STATE", ...)` |
//	| update | `csdfbuiltin.Update(T after, T before, T key, T value)` |
//	| frame | `csdfbuiltin.Frame(T after, T before, T key, ...)` |
//	| empty | `csdfbuiltin.Empty(T)` |
//	| exists | `csdfbuiltin.Exists("TYPE", ?bound, FORM)` |
//	| inputs | `csdfbuiltin.Inputs(ATOM, csdfbuiltin.Names($field, ...))`, removed with S7′ (docs/NEXT_STATE_FUNCTIONS.md, Input functions) |
//	| promote_inputs, promote, create | `csdfbuiltin.PromoteInputs(FORM, T map, T key)`, `.Promote`, `.Create` |
//	| remove | `csdfbuiltin.Remove(T map, T key)` |
//	| join | `csdfbuiltin.Join(FORM, FORM)` |
//	| hide | `csdfbuiltin.Hide(FORM, $field)`, removed (#651): csdfhide adds nothing to the post |
//	| let | `csdfbuiltin.Let(FORM, $x, T, $x', T, ...)` |
//	| any_value | `csdfbuiltin.AnyValue($x', "TYPE")` |
//
// A TERM T is a hole, a literal spelled through the marker package
// (`csdfbuiltin.Int(n)`, `.Float(f)`, `.Str("s")`, `.Bool(b)`, and `.Tup(...)`
// and `.Dict(k, v, ...)` of literals, the keys of a `Dict` strings), or
// another expression, such as `Int(n)` of csdf/bmc/spec; a FORM is a marker, a conjunction
// `&&` of markers and other atoms, or another expression, an atom. A name
// is a Go string literal. A marker is read by its shape as Go parses it, so
// spacing, parentheses and a raw string do not change what it spells; any
// call of `csdfbuiltin` anywhere in an atom whose arguments are not of the
// shape of what it calls (`Names` and `Pairs` only as a construct's
// argument, a literal function only of literals) is an error, exit 2,
// naming the atom and the shape it wants.
//
// The table is the package csdf/glue/golang/markers, a function of the construct
// and its arguments only. The walk reads every diagram through it
// (`markers.Lifted`) before compiling its atoms and again when it runs,
// so a marker is read as the builtin of its construct and evaluated by the
// walk. A diagram recording another language or version, a marker in a
// diagram recording none, a term other than a hole or a literal in a
// construct, and a construct no builtin reads yet are refused with exit 2.
// csdfparallel, csdfhide and csdfpromote read and write the markers through
// the same table, in the command csdfglue-go, the glue of a diagram recording
// go (docs/NO_BUILTIN_SYNTAX.md, Tools):
//
//	$ csdfpromote -format json printer_retry_go.puml
//
// The functions of csdfbuiltin mean their constructs where an atom calls
// them: `Eq`, `Ne`, `In`, `Notin`, `At`, `Update`, `Frame` and `Empty` as
// the builtins of their names; the constructs only the tools evaluate panic
// with a `ValueError`.
//
// # Guard atoms
//
// A guard atom is a Go expression of type `bool`. The atom
//
//	In($k, $pool) && Ge(Field(Index($pool, $k), "count"), $n)
//
// of the arguments `pool`, `k` and `n` is compiled to
//
//	func(_0, _1, _2 *value.Value) bool {
//		return In(_1, _0) && Ge(Field(Index(_0, _1), "count"), _2)
//	}
//
// # Post atoms
//
// A post atom has one of the shapes of csdfbmc.python_glue, written as a
// call:
//
//	| Python glue | Go glue | allows |
//	| --- | --- | --- |
//	| `$x' == e` | `Eq($x', e)` | the one value e |
//	| `$x' in e` | `In($x', e)` | each element of the collection e (`Iter`) |
//	| `($x', $y') == e` | `Eq(Tup($x', $y'), e)` | the values of the tuple e |
//	| `($x', $y') in e` | `In(Tup($x', $y'), e)` | the values of each tuple of e |
//
// The left names every value after the step of the atom, once each, and no
// value before it; e reads none of them. Any other shape is not a post atom
// of the glue. e is compiled to a function of the values before the step:
//
//	func(_1 *value.Value) *value.Value {
//		return Add(_1, Int(1)) // Eq($n', $n + 1)
//	}
//
// whose result is the one value (`Eq`) or the collection of values (`In`)
// the atom allows, a tuple of the values after the step in the order the
// left names them, reordered by the compiler into the order of the
// arguments.
//
// # Next-state functions
//
// A post of a diagram in the post mode next-state-func is a next-state
// function (docs/NEXT_STATE_FUNCTIONS.md, Next-state functions): a Go
// expression of type `*value.Value` reading no value after the step, the
// collection of its records, each a map from the names of the diagram,
// strings, to their values after the step, as the dicts of
// csdfbmc.python_glue. The post
//
//	Tup(Dict(Str("n"), Add($n, Int(1)), Str("limit"), $limit))
//
// of the arguments `n` and `limit` is compiled to
//
//	func(_0, _1 *value.Value) *value.Value {
//		return Tup(Dict(Str("n"), Add(_0, Int(1)), Str("limit"), _1))
//	}
//
// whose records are read by `Iter` (`inprocess.Records`), so a tuple, a set
// or any collection may hold them; an element that is no map, or a key
// that is no string, is a `TypeError`. A function of the definitions
// building the list with a loop is called as any other. csdfglue-go answers
// `transform` (docs/NEXT_STATE_FUNCTIONS.md, Protocol) by compiling the
// function when first asked of it, apart from a guard of the same text.
//
// Planned (S3′, #651): a post returns a slice of the type generated for
// the edge's target state, not a collection of maps keyed by strings. The
// Go glue generates into the generated code, not the DEFS, a named struct
// type per state of the diagram, with one typed field per state variable,
// and one per channel's event, with one typed field per field: for
// `state "hoge" as s0` holding `foo : Int` and `bar : Bool`,
// `type S0 struct { Foo int; Bar bool }`. A post missing a variable or
// holding another is then a compile error of the emitted model, the
// author's (docs/NEXT_STATE_FUNCTIONS.md, Next-state functions, Its
// types). Open: the rule naming the types and fields, a Go name being
// exported and starting with an ASCII upper-case letter while a CSDF name
// may start with any Unicode letter.
//
// # Errors
//
// A function of csdf/bmc/spec that cannot give a value panics with a
// `*spec.Error` of one of three kinds, as Python raises:
//
//	| kind | Python | raised by |
//	| --- | --- | --- |
//	| `KeyError` | `KeyError` | `Index` or `Field` of a key a map, or an instance, does not have |
//	| `TypeError` | `TypeError` | an operation on a value of a kind it does not read: `Add` of an int and a string, `Cmp` of two sets, `Index` of an int, `Truthy` of a value left out |
//	| `ValueError` | `ValueError`, `ZeroDivisionError`, `IndexError` | a division by zero, an index out of a tuple, `Min` of nothing, `at` of what is no instance or of a view the instance has not |
//
// The adapter of an atom's function recovers every panic of a call, an
// `*spec.Error` or a panic of Go itself (a nil map, an index out of a Go
// slice), and gives it back as an error naming the atom and its source
// position (`spec.CatchAll`), as csdfbmc.python_glue answers what an atom
// raised: the check stops with the error.
//
// A `KeyError` in an atom stops the check. It is not the Missing of a
// clause (docs/CLAUSE_DESIGN.md), where a term that reads an entry its map
// does not have makes its clause false. It is told apart from null: a key
// whose value is null is there (`Lookup` gives it and true). `Lookup`,
// `Get` and `In` read a key that may not be there without raising.
//
// An atom must be pure and deterministic, as in any glue: the checker may
// answer an atom again from what it answered before for the same values. It
// may not keep state between calls, read the clock or the outside world.
// So it is safe for concurrent use, which the Go drivers need: with
// `--jobs` they call the atoms, the input functions and the functions of
// the definitions the checks data names from several goroutines at once.
//
// # Definitions
//
// The definitions are the functions and constants every atom may use, as the
// modules given to csdfbmc.python_glue are. They are Go source files of one
// package, `defs`, that may import the standard library, csdf/bmc/spec and
// csdf/bmc/value, and nothing else:
//
//	package defs
//
//	import (
//		. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
//		"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
//	)
//
//	// Pending is the sum of the sizes of the open jobs of k.
//	func Pending(jobs, k *value.Value) *value.Value {
//		return Sum(Each(Where(Values(jobs), func(j *value.Value) bool {
//			return Eq(Field(j, "key"), k) && Eq(Field(j, "status"), Str("open"))
//		}), func(j *value.Value) *value.Value { return Field(j, "size") }))
//	}
//
// A definition may loop, branch and assign to its own variables; what it may
// not do is what an atom may not: keep state between calls (a package-level
// variable written after it is set), or read the clock or the outside world.
//
// # Input functions
//
// Planned (S7′, #651): `CSDF-INPUTS` is removed. Channel c's input
// function is the function of the definitions named `<C>Input`, `C` the
// channel's name as the open naming rule spells it (Next-state functions),
// taking the state before the step, of its generated type, and returning
// the valuations of every field c receives; `csdfbuiltin.PromoteInput(f,
// map)` and `csdfbuiltin.JoinInputs(f, g)` compose them
// (docs/NEXT_STATE_FUNCTIONS.md, Input functions). What follows is the
// form of today.
//
// An input function (docs/NEXT_STATE_FUNCTIONS.md, Input functions), named
// by a `CSDF-INPUTS` line, is a function of the definitions of that name,
// as in csdfbmc.python_glue. It takes the values of the inputs of its
// `@inputs`, each term evaluated: the state variables of the edge's
// source, in declaration order, or, promoted, the variables of the instance
// the received ID names (`m[k].n`); of a global diagram, the state
// variables of the promoted model, its maps, each instance in them only as
// its observation (`value.Instance`, docs/PROMOTION.md, Observations), so
// that `At(Index(boxes, b), "empty")` tells where it is. It returns the collection of its
// valuations, each a collection of the values of the fields it gives, in
// the order the line lists them:
//
//	// Jobs are the jobs a start may take after n, each with its lane.
//	func Jobs(n, load *value.Value) *value.Value {
//		if Ge(n, Int(4)) {
//			return Tup()
//		}
//		return Tup(Tup(Add(n, Int(1)), Str("a")), Tup(Add(n, Int(2)), Str("b")))
//	}
//
// for `' CSDF-INPUTS start = Jobs; 1, 3` on edges `start?job?prio?lane`
// from a state holding `n` and `load`. The valuations are read by `Iter`,
// each valuation too (`inprocess.Valuations`), so a tuple, a set or any
// collection may hold them. A function given its inputs on edges from
// states of two numbers of variables is a compile error
// (`compile.InputsOf`): a Go function takes one number of arguments. This
// constraint is the Go glue's own; csdfbmc.python_glue calls a Python
// function with any number of them. An
// input function is pure and deterministic, as an atom is.
//
// # TypeValues
//
// `TypeValues("T")` is the tuple of the values of the type T, as the walk
// enumerates them (its sample, where the type gives one), as
// `type_values("T")` of csdfbmc.python_glue is: of the DOMAIN the function
// of the definitions that the checks data names for T gives
// (docs/GLUE_PROTOCOL.md, Types in DEFS). A function of the definitions,
// an input function or an atom, calls it to enumerate a type:
//
//	func Jobs(n, load *value.Value) *value.Value {
//		return Each(TypeValues("Prio"), func(p *value.Value) *value.Value { return Tup(Add(n, Int(1)), p) })
//	}
//
// `TypeValues` is no function of spec and of no table of the process: the
// compiler writes it into the package of the definitions, where the
// definitions and the atoms call it, as a call of the definitions' function
// the checks data names for each type, so it calls DEFS directly. Every
// build has its own: the emitted model, the evaluator over the protocol, of
// the checks data the `checks` request carries, and csdfirbmc's
// executable. A type the checks data does not name is refused with a
// ValueError, and so is every call while the checks are a checks module
// written in Go, whose types the definitions cannot reach: the module
// imports the definitions, not the reverse (the checks module goes at the
// major release). The definitions define no `TypeValues` of their own: the
// package would not compile. So a function of the definitions calls
// `TypeValues("T")` with the name alone, as `type_values("T")` is called
// in Python, and takes no argument carrying the types: the call reads the
// same in both glues. The errors it raises are those of
// docs/NEXT_STATE_FUNCTIONS.md (Decision).
//
// # The checks module
//
// From the major release the checks module is split: its data (the names
// of the functions giving `Types` and the initial values, `Symmetric`, the
// truths of `Environment`) is the checks data, a JSON file, and its
// functions, the types and the initial values among them, are of the
// definitions, named by it (docs/GLUE_PROTOCOL.md, Checks data and checks
// code).
//
// The checks module is Go source files of one package, `module`, with the
// imports of the definitions, the packages csdf/bmc/checks and csdf/glue/protocol, and the
// definitions themselves, as `csdfgo/defs`. It defines
//
//	func Module() checks.Module
//
// which gives the tables of a checks module of csdfbmc.checks as one value
// of csdf/bmc/checks, built anew at each call. `checks.Module` has a field
// per table:
//
//	type Module struct {
//		Types       map[string]Domain
//		Ghosts      []Ghost
//		Invariants  []Invariant
//		Environment map[string]Given
//		Symmetric   []string
//	}
//
// `Module.Check` refuses what csdfbmc.checks refuses: a sample with no value
// beyond it or with a value of it beyond it (`ValueError`), a sample with an
// on_demand_record for its values or beyond it (`TypeError`: it is not
// iterable), a record or a partial map built of an on_demand_record
// (`UnlistableType`), the type `any` in `Types`, a symmetric type `Types`
// has not, an update, an invariant or a given function with nothing to give
// it, an update or an invariant that does not say what it reads. It also
// refuses a record with a field given twice, which keyword arguments cannot
// write.
//
// # TYPES
//
// A `checks.Domain` is the values of a type, built as csdfbmc.values builds
// them. A function of the definitions the checks data names for a type
// returns one, of no parameter (`func Prio() checks.Domain { return
// checks.Listed(Int(0), Int(1)) }`), and so does a ghost's initial value,
// a `*value.Value`:
//
//	| Python | Go |
//	| --- | --- |
//	| `("a", "b")` | `checks.Listed(Str("a"), Str("b"))` |
//	| `sample(values, beyond)` | `checks.Sample(values, beyond)`, beyond any domain but an on_demand_record, e.g. `checks.Listed(...)` or `checks.Record(...)` |
//	| `record(x=XS, y=YS)`, its fields in the order they are written | `checks.Record(checks.Field{Name: "x", Domain: xs}, checks.Field{Name: "y", Domain: ys})` |
//	| `on_demand_record(x=XS, y=YS)` | `checks.OnDemandRecord(checks.Field{Name: "x", Domain: xs}, checks.Field{Name: "y", Domain: ys})` |
//	| `partial_map(KS, VS, n)` | `checks.PartialMap(ks, vs, n)`, n `-1` for every size |
//
// # GHOSTS and INVARIANTS
//
// A Go function does not name its parameters to the caller, so what an
// update or an invariant reads is listed beside it, and it reads them from
// the binding, a `protocol.Binding`:
//
//	Ghosts: []checks.Ghost{{
//		Name:    "served",
//		Initial: Int(0),
//		Updates: map[string]checks.Update{
//			"serve": {Reads: []string{"served"}, Fn: func(b protocol.Binding) *value.Value {
//				return Add(b["served"], Int(1))
//			}},
//		},
//	}},
//	Invariants: []checks.Invariant{{
//		Name:  "bounded",
//		Reads: []string{"served", "limit"},
//		Holds: func(b protocol.Binding) bool { return Le(b["served"], b["limit"]) },
//	}},
//
// `Reads` is the READS of the protocol's `checks` answer. `ReadsAll: true`,
// with no `Reads`, reads every name, as a Python function taking any
// keyword does; one of the two is given. Ghosts and invariants are in the
// order of the slices. An invariant of `ReadsAll` is asked of every state;
// csdfirbmc asks a Python invariant taking any keyword only of a state that
// binds the name of that keyword parameter.
//
// # ENVIRONMENT
//
// A `checks.Given` gives a function of the environment
// (csdfbmc.environment) as one of
//
//	| Python | Go |
//	| --- | --- |
//	| `True`, `False` | `checks.Truth(true)`, `checks.Truth(false)` |
//	| `lambda a, b: ...`, an atom | `checks.Decide(func(args ...*value.Value) bool { ... })` |
//	| `lambda a, b: ...`, a term | `checks.Apply(func(args ...*value.Value) *value.Value { ... })` |
//
// keyed, as in Python, by the function's name (`clause.FunctionOf`: the
// atom's text with each hole written `$_N`).
//
// A function the checks do not give is defined in the definitions (DEFS),
// the key left out; `None` has no Go form, and a `Given` built by none of
// the three is refused by `Module.Check`. Changing a value means emitting
// the model again.
//
// The compiler reads these keys from the source of the checks module
// (`compile.EnvironmentOf`): `Module` is declared once, its last statement
// returns a `checks.Module` literal naming its fields, and its `Environment`
// field, when given, is a map
// literal whose keys are string literals. Any other form is a compile error
// at its position. An atom whose function is such a key is not compiled as
// Go; the module's environment answers it, so its text may be in any
// language.
//
// # SYMMETRIC
//
// `Symmetric` lists the types whose values symmetry reduction (`--symmetry`)
// may rename, as `SYMMETRIC` does for csdfbmc.symmetry. Judging the
// declaration, as csdflint does, refuses it as csdfirbmc does when anything
// could tell two IDs apart, and asks the Go glue what only the language can answer (the protocol's
// `symmetric` and `module_symmetric`): it reads the atom, and every file of
// the checks module, as Go, with the definitions, as csdfbmc.formal.tells_apart
// reads Python (`gosymmetry.TellsApart`; its tests judge the same expressions
// in both languages and check that the two readers agree). What may hold an
// ID is an argument that may, a name the module reads (`b["x"]`) that may, a
// map an ID indexes, an element of what may, a field (`Field(r, "x")`) the
// walk's table of fields says may (an ID itself, or a collection or a
// record holding one), a value of a map (`Index(m, k)`, `Values(m)`) whose
// values the table says may (IDs, or records holding them), and what csdf/bmc/spec
// builds of them (`Tup`, `Keys`, `Each`, ...). What may hold an ID admits
// `Eq`, `Ne`, `In`, use as a key, and being passed and built into a
// collection; anything else tells the IDs apart:
//
//   - a string constant naming an ID, a string literal or `Str` or `String`
//     of one, tells them apart, unless it is an argument of `Tup`, `SetOf` or
//     `Listed`, or an element of a composite literal, listing every ID of its
//     group, as a domain does (`checks.Listed(Str("a"), Str("b"))`);
//   - so does what may hold an ID ordered by `Lt`, `Le`, `Gt`, `Ge` or `Cmp`,
//     by `<`, `<=`, `>`, `>=`, or by `Sort`, `Sorted`, `Min` or `Max`;
//   - computed with: `Mul`, `Div`, `FloorDiv`, `Mod`, `Neg`, Go's operators,
//     and `Add` or `Sub` of an ID itself (of collections, they keep the IDs);
//   - read by what tells an ID by its spelling, code or hash: `Text`, a
//     `string` conversion, the methods `Str`, `String`, `Hash`, `Float64` or
//     `BigInt`, a function of `fmt`, `strconv` or `strings`; or `Len`, `In`,
//     indexing or iterating of an ID itself;
//   - or given to a function that is neither a definition nor one of
//     csdf/bmc/spec that keeps the IDs.
//
// A call of a definition of package defs, or of a function of the checks
// module, gives what may hold an ID when what it returns may, given which of
// its arguments may; its body is read by the same rules, a recursion to a
// fixed point, and tells the IDs apart when it does. So
// `Min(Tup(Field(r, "n"), Spare(m, k)))` orders a count `Spare` computes,
// not an ID. `Len`, `Sum`, `Abs`, `Count` and the like give no ID.
//
// A function `Environment` gives as `checks.Decide` or `checks.Apply` of a
// function literal, or of a function of the definitions or the module, is
// read by the same rules (`inprocess.Parsed.EnvironmentTellsApart`,
// `gosymmetry.FuncTellsApart`), its arguments `args[i]` holding what the
// terms the atom passes may; a function given otherwise is checked by
// trying it on every value of its arguments' types, as csdfirbmc tries a
// Python function it cannot read.
//
// For an emitted model, the declaration is the user's assertion: the pass
// `csdfirbmcshrink -symmetry` annotates it without judging it, and the emitted model
// renames by that annotation and reads no source. A wrong declaration
// makes `--symmetry` unsound, so judge it first with `csdflint -checks
// CHECKS` (docs/GLUE_PROTOCOL.md, Symmetry declarations), which asks the glue
// `-evaluator` gives over the protocol: an atom by `symmetric`, the checks
// code by `module_symmetric` when the checks data names a function, and a
// function of the environment by trying it, through `apply` and `decide`,
// on every value of its arguments' types, warning of what it cannot judge. csdfglue-go answers
// `symmetric` and `module_symmetric` by the readers above,
// without building an evaluator: an atom read as Go with the DEFS
// (`inprocess.Parsed.AtomTellsApart`), and the checks code as the Go source
// the compiler writes of the checks data, whose calls reach the bodies of
// the functions it names in the DEFS (`inprocess.Parsed.TellsApart`, of
// `compile.Builder.SymmetryModule`); checks data naming no function tells
// no IDs apart, as for the Python glue.
//
// # Checks data as code
//
// The compiler writes checks data as Go source, not as JSON read at run
// time. The checks module's `Module` returns a `checks.Module` literal,
// written by `checks.Data.WriteModule` of the plan `Data.Module` builds
// of, so the two cannot differ: each FUNCTION the data names as a call of
// the definitions of that name, a type's (`defs.Prio()`) and a ghost's
// initial value's of no argument, the others' arguments the names they
// read of the binding (`defs.Added(b["total"], b["n"])`) or, in the
// environment, their arguments in order. The generated `TypeValues` calls
// the type's function the same way. Neither decodes the data nor holds a
// variable of its package, so each call builds its values afresh and no
// state is shared between calls or goroutines.
//
// # Compilation
//
// The compiler (package csdf/compile) reads:
//
//   - every atom of the diagram (`compile.AtomsOf`), each a `clause.AtomWire`
//     with its source position: the file the diagram is written in and the
//     line of its clause's edge, unknown for an end edge. An atom is a post
//     atom when it has an argument after the step, a guard atom when it has
//     none. An atom ENVIRONMENT declares (ENVIRONMENT above) is not
//     compiled;
//   - every input function of the diagram (`compile.InputsOf`), once, with
//     how many inputs it is given and the source position of the first edge
//     it is on;
//   - the directory of the definitions and the directory of the checks module,
//     the Go files of each but its tests.
//
// The checker holds its own Go sources, csdf/bmc/gocheck, csdf/bmc/spec,
// csdf/bmc/checks, csdf/glue/protocol and every package of the module they import,
// embedded in it (`CheckerSources` of the module's root package). The
// compiler writes a directory of two parts:
//
//	<cache>/<key>/
//	  checker/            the embedded sources of the checker but their tests, with a go.mod requiring nothing
//	  gen/
//	    go.mod            module csdfgo; replaces github.com/Kuniwak/puml-parallel/v14 by ../checker
//	    defs/*.go         the definitions, each from a //line directive naming its file
//	    defs/csdf_atoms.go  one function per atom, and the table of them
//	    module/*.go       the checks module, each from a //line directive naming its file
//	    module/csdf_sources.go  CsdfSources and CsdfDefsSources, the files of the checks module and of the definitions, which symmetry reduction reads
//	    main.go           the entry of the executable
//
// so that the build reads no module proxy and no network: every package it
// needs is in the directory, or in Go's standard library. An import in the
// definitions or the checks module of any other package, of a third-party
// module or of a package of the checker's module not embedded, is refused
// before the build (`compile.ImportError`, at its position).
//
// `defs/csdf_atoms.go`, in the package of the definitions so that their
// names are in scope, holds `at` and, per atom, its function as above, the
// line it returns at preceded by a `//line` directive naming its source
// position, so that a compile error in an atom is reported where the atom is
// written. `CsdfAtoms` gives its table, an `inprocess.Atoms` of
// csdf/bmc/inprocess: per role, a map from an atom's key (`inprocess.Key`:
// its text with each hole written `$_N`, followed by `'` for an argument
// after the step) to an adapter of its function:
//
//	type Guard func(args []*value.Value) (bool, error)
//	type Post func(before []*value.Value) ([][]*value.Value, error)
//
// and, by the name of each input function, an adapter of a call of it,
// preceded by a `//line` directive naming the first edge it is on:
//
//	type Input func(ins []*value.Value) ([][]*value.Value, error)
//
// An adapter calls the atom's function with the slice of arguments, and,
// for a post, lists the values it allows in the order of the primed
// arguments (`inprocess.Allowed`), for an input function its valuations
// (`inprocess.Valuations`). It recovers every panic of the call
// (`spec.CatchAll`), an `*spec.Error` or a panic of Go itself, and gives it
// back as an error naming the atom, or the input function, and its source
// position.
//
// `main.go` calls `gocheck.Main` of csdf/bmc/gocheck with the table and
// an `inprocess.Module` of `module.Module()`, `module.CsdfSources()` and
// `module.CsdfDefsSources()`, which answers `next` (The executable) of the
// `inprocess.Side` of the table and the module:
//
//	| `Side` | answered by |
//	| --- | --- |
//	| `Guard(atom, values)` | the guard adapter of the atom's key, of each list of values |
//	| `Post(atom, values)` | the post adapter of the atom's key, of each list of values |
//	| `Decide(fn, values)` | `Module.Decide`: `Environment[fn]`'s truth, or its `Decide` of the values; a `Given` of nothing is an error |
//	| `Apply(fn, values)` | `Module.Apply`: `Environment[fn]`'s `Apply` of the values |
//	| `Ghosts(event, envs)` | `Module.GhostsAfter`: each ghost's update of the event, or its value in the binding when it has none |
//	| `Invariants(envs)` | `Module.Broken`: the names of the invariants whose reads a binding binds and that do not hold of it |
//	| `Inputs(function, values)` | the input adapter of the function's name, of each list of values |
//
// An atom with no entry in its table is an error
// (`inprocess.MissingAtomError`), as is an input function
// (`inprocess.MissingInputError`): the executable was compiled from other
// atoms. `explore.Cached` keeps what the side answered, as for any side.
//
// `go build` runs in `gen/` with the environment
//
//	GOFLAGS=  GOPROXY=off  GOTOOLCHAIN=local  CGO_ENABLED=0  GOEXPERIMENT=  GOFIPS140=off
//	GOAMD64=v1  GOARM=7  GOARM64=v8.0  GO386=sse2  GOMIPS=hardfloat  GOMIPS64=hardfloat
//	GOPPC64=power8  GORISCV64=rva20u64  GOWASM=
//
// set over the caller's, GOOS and GOARCH left out of it so that the
// executable is built for the machine it is built on, and writes the executable
// `<cache>/<key>/csdfbmc-go`. A compile error is a `compile.BuildError`
// holding what go build said.
//
// The key is the SHA-256 of, in order and each with its length:
//
//   - each embedded source of the checker but its tests, by its path, with
//     its content;
//   - `go env -json`'s GOVERSION, GOOS, GOARCH and GOROOT, and, for a
//     development version (GOVERSION holding `devel`), the SHA-256 of the
//     compiler and the linker in GOTOOLDIR;
//   - the build environment above;
//   - each generated file of `gen/` but go.mod, by its path, with its
//     content: the definitions and the checks module, each with the path of
//     the file it is from, the atoms with their keys and source positions,
//     and main.go.
//
// An executable already at `<cache>/<key>/` is used as it is; otherwise the
// directory is written to a temporary directory beside it, built, and
// renamed into place, so that a build stopped half-way leaves nothing that
// looks built. `compile.Builder.Build` gives the executable's path.
//
// # The executable
//
// Transitional: the executable and its `next` are removed by the major
// release with `csdfirbmc go` (docs/GLUE_PROTOCOL.md, Migration); what
// `next` answers, the animation driver of the emitted model answers
// (docs/drivers/animation.md).
//
// The executable walks no diagram: its walk is removed (#515, step 1.8),
// and any arguments but `next`'s are refused with the exit status 2 and the
// route of the emitted model (docs/GLUE_PROTOCOL.md, Migration).
//
// It answers what a REPL asks at a value prompt, as `csdfirbmc next`
// does:
//
//	csdfirbmc-go next <diagram.json> (--initial | --state JSON --edge N)
//
// With `--initial`, the values of the start state the start post admits;
// with `--state` and `--edge`, the values after the N-th outgoing edge (in
// the diagram's order) of the runtime state as csdfrepl prints it
// (`{"state_id": ..., "values": [{"name": ..., "value": ...}, ...]}`), per
// value of the fields of its event. A value of the state is read back as
// the value of its type `TYPES` lists with the same JSON, so that an array
// is read as the set it encodes. The ghosts are not read and their updates
// not evaluated, since the candidates do not show them. It prints
// `{"candidates": [{"params": {...}, "values": [...]}, ...]}`, each value as
// csdfirbmc encodes it, the order of the candidates and of the keys of an
// object unspecified, and exits 0; it exits 2 when the inputs
// cannot be read. The answer is the function `inprocess.Candidates`, of the
// diagram's bytes, the table, the module and an `inprocess.Query`, which
// reads no file and starts no process (`explore.Initial`, `explore.Next`);
// `inprocess.ParseRuntimeState` reads a runtime state and
// `inprocess.WriteCandidates` writes the answer.
//
// `csdfirbmc go`, experimental and removed from the major release
// (docs/GLUE_PROTOCOL.md), compiles (or finds) the executable and runs it:
//
//	csdfirbmc go [-go CMD] [-cache DIR] next <diagram.json> <defs-dir> (<checks.json> | <module-dir>) (--initial | --state JSON --edge N)
//
// with `next`, the diagram and the rest, its standard streams and its exit
// status passed through: it answers what `csdfirbmc next` answers. Without
// `next` it is refused before it builds, with the exit status 2: the walk
// `csdfirbmc go DIAGRAM DEFS-DIR MODULE` ran is removed (#515, step 1.8);
// `csdfiremit -evaluator 'go=csdfglue-go DEFS-DIR/*.go' -o DIR DIAGRAM
// checks.json`, then `go build` in DIR, builds the program that walks it
// (docs/GLUE_PROTOCOL.md, Migration). It builds with the go command `-go` names,
// else `$CSDFBMC_GO`, else the go on the PATH. The cache directory is `csdfirbmc-go` under
// `$CSDFBMC_CACHE`, else `os.UserCacheDir`, unless `-cache` names another.
// A compile error of an atom names where its edge was first drawn, as the
// diagram's `drawn` records it. In place of the directory of the checks module it takes
// the checks data, a file (docs/GLUE_PROTOCOL.md, Checks data and checks
// code): the compiler writes the package module of it, each function the data
// names an exported function of the definitions of parameters typed
// `*value.Value`, which are the names it reads, giving `bool` for an invariant
// and a decision and `*value.Value` for an update and an application.
// examples/csdfirbmc/printer_retry_go is examples/csdfirbmc/printer_retry_formal in the Go
// glue, its checks given by checks.json.
//
// # WebAssembly
//
// Transitional: this build is removed by the major release with
// `-go-defs`; the page runs the animation built for a Web Worker instead,
// the user's build (docs/drivers/animation.md).
//
// With the target `compile.WebAssembly` (`compile.Builder.Target`, `compile.Native` by
// csdfirbmc go next), the build is WebAssembly for a web page
// (`GOOS=js GOARCH=wasm`), `csdfirbmc-go.wasm` in its directory of the cache,
// in place of the executable. Its main sets the global `csdfbmcGo` to a
// `gocheck.Host` (`gocheck.Serve`), which keeps files in memory and answers
// `next` as the executable does, reading no file and starting no process:
//
//   - `writeFile(path, text)` keeps `text` at `path`, and `remove(path)`
//     forgets it;
//   - `run(args)`, `args` an array of strings, answers
//     `{"code": ..., "stdout": ..., "stderr": ...}` as JSON: what
//     `csdfirbmc-go next ...` exits with and prints when `args` is
//     `["next", ...]`, and exit 2 for any other command.
//
// It runs with the `wasm_exec.js` of the go command that built it
// (`compile.Builder.WasmExec`): `lib/wasm/wasm_exec.js` under its `GOROOT`,
// where Go keeps it since Go 1.24, older than the Go go.mod requires.
//
// From the major release csdfreplweb takes the glue by `-evaluator` alone
// and the page runs the animation driver the user builds with `GOOS=js
// GOARCH=wasm`, given by `-model-worker DIR` (docs/drivers/animation.md). Before it, `csdfreplweb -go-defs DIR -go-module DIR` builds it (`replweb.GoGlueOf`),
// kept where `-go-cache` says, else where `csdfirbmc go` keeps its executables
// (`gluelaunch.GoCache`). Its page runs it in the Web Worker that runs the
// engine, its `wasm_exec.js` in a global of its own, so that its `Go` and
// its shims leave the engine's as they are, and each glue once. The engine
// asks it as it asks `csdfirbmc next` in Python, with the arguments of the
// executable, by the checker whose `go_module` names its checks module
// (`bmc.Checker.GoModule`): a session naming a checker the page has not
// loaded fails, saying so, and a session naming none asks the page's own,
// the checker its config gives.
//
// # The command csdfglue-go
//
// `csdfglue-go [DEFS.go...]` (package csdf/glue/golang) is the Go glue as a
// command of the evaluator protocol (docs/GLUE_PROTOCOL.md). DEFS are Go
// files of the package `defs`, as the definitions above; a directory is
// refused. It answers:
//
//   - `hello` with the language `go`, the services `evaluation`,
//     `rendering` and `emit`, and the optional requests `lift`, `boundaries`, `inputs`,
//     `checks`, `decide`, `apply`, `ghosts` and `invariants`;
//   - `render` and `lift` by the markers of csdf/glue/golang/markers, in its own
//     process;
//   - `boundaries` of a guard, in its own process: `||`, `&&` and `!` are the
//     tree, `In(x, Tup(c, d))` of literals the `||` of `Eq(x, c)` and
//     `Eq(x, d)`, and a leaf comparing a hole with a literal by `Eq`, `Ne`,
//     `Lt`, `Le`, `Gt` or `Ge` has points: an integer and the one just off it,
//     a truth and the other, a string and each other string the atom compares
//     the hole with; any other leaf has none, and a post or an atom that is no
//     Go expression has no tree;
//   - `checks` carrying the checks data: what each update of a ghost and each
//     invariant reads, the names of the parameters of the function of DEFS the
//     data names, sorted, and the functions of the environment given by a
//     function, refusing a function DEFS do not define as
//     `compile.DefsFunctions` reads them;
//   - `guard`, `post`, `inputs`, and after `checks`, `decide`, `apply`,
//     `ghosts` and `invariants`, by an evaluator: a program compiled
//     (`compile.Builder.BuildEvaluator`, target `compile.Evaluator`) of every
//     atom and input function it has been asked of, DEFS and the checks data,
//     answering them on its standard streams (`inprocess.Serve`). An input
//     function takes as many inputs as the first list of values it is asked of
//     holds. Asked of an atom or an input function it was not compiled of, or
//     given other checks data, the glue builds the evaluator again of
//     everything asked before and that, and starts it in place of the one
//     running. A request of no values is answered with no results, building
//     nothing;
//   - `emit` of a diagram, its markers lifted as `csdfpromote -format json`
//     prints it, and the checks data (docs/GLUE_PROTOCOL.md, Emitted models),
//     by the files of a Go module (`compile.Builder.Emit`): the atoms and
//     input functions of the diagram compiled with DEFS and the checks data,
//     the diagram's transitions compiled into code implementing
//     csdf/bmc/model, calling the atoms and DEFS directly: the package
//     `csdfmodel`, whose `New` gives the model, with the definitions in
//     `csdfmodel/defs`, the checks data as code in `csdfmodel/checks` and the
//     types in `csdfmodel/types` (docs/models/go.md, Emit). Each edge's guard and post, and the start post, are a Go
//     function of the values of a step (`emitted.Step`), and the runtime
//     csdf/bmc/emitted assembles the parts of the model of them and of the
//     checks module; the module holds neither the diagram's JSON nor the
//     checks data's. A diagram of a shape not written as code yet is refused
//     by a `compile.ShapeError` (docs/GLUE_PROTOCOL.md, Emitted models).
//     A main program gives that model to the Go
//     drivers (csdf/bmc/godriver), each the breadth-first traversal
//     (csdf/bmc/bfs) with a visitor and a folder of its own. The module
//     requires the checker by a `replace` of its sources, which it carries
//     under `checker/`, so `go build` in its directory reads no module proxy.
//     Every driver exploring the state space takes `--max-states` and
//     `--jobs`, its result the same with any jobs; the environment is the one the model was emitted with,
//     no option giving it a value. The bounded
//     model checker prints csdfirbmc's JSON report, `--json` being its only
//     form; the witness search, selected by `--witness DIR`, writes a shortest
//     trace covering each edge and each end under DIR (README, Finding
//     witnesses); the guard judge, selected by `--guard-traces LIST`,
//     replays the traces listed and prints the guard items each covers, for
//     `csdfircover traces -model` (docs/drivers/guard-judge.md), taking
//     `--max-runs` and neither `--max-states` nor `--jobs`. Every
//     other option of csdfirbmc a driver refuses with exit 2, naming the
//     option and saying that the driver does not support it yet, that it
//     does not plan to take it (`--avoid`,
//     `--within`, `--first`, `--all`, `--progress`, `--checkpoint`,
//     `--checkpoint-every`, `--resume`), or that it is the option of another
//     driver; a driver writes no progress to stdout. Its reports are tested against the conformance suite
//     (csdf/bmc/conformance). `csdfiremit -evaluator 'go=csdfglue-go DEFS.go'
//     -o DIR DIAGRAM CHECKS` sends it and writes the files under DIR.
//     The bounded model checker is to take `--checkpoint`,
//     `--checkpoint-every` and `--resume` (docs/drivers/bmc.md, Further: Dumps and
//     resumption); csdfglue-go takes `--convention`, printing
//     `csdf-defs.go`.
//
// It builds with the go on the PATH, and keeps what it
// builds under `$CSDF_CACHE/csdfglue-go`, else under the user cache
// directory, by the key of Compilation above. Before it answers `hello` it
// builds the evaluator of no atom, so that DEFS that do not compile are
// refused with exit 2 first.
//
// # Python and Go
//
// Every form below is written as csdfbmc.python_glue reads it, and as the
// Go glue reads it. `m`, `r`, `s`, `t` and `k` stand for values.
//
// # Reading values
//
//	| Python | Go |
//	| --- | --- |
//	| `r["f"]`, `r.f` | `Field(r, "f")` |
//	| `m[k]`, a map or an instance | `Index(m, k)`, a `KeyError` when m has not k |
//	| `t[0]`, `t[-1]` | `Index(t, Int(0))`, `Index(t, Int(-1))` |
//	| `m[(a, b)]` | `Index(m, Tup(a, b))` |
//	| `m.get(k)` | `Get(m, k, None)` |
//	| `m.get(k, d)` | `Get(m, k, d)` |
//	| `m[k] if k in m else ...`, told from null | `v, ok := Lookup(m, k)`, in a definition |
//	| `m.keys()`, `list(m)` | `Keys(m)` |
//	| `m.values()` | `Values(m)` |
//	| `m.items()` | `Items(m)`, a tuple of pairs `(k, v)` |
//	| `at(r, VIEW)`, `at(r, A, B)` | `at(r, "VIEW")`, `at(r, "A", "B")` |
//
// # Literals and constructors
//
//	| Python | Go |
//	| --- | --- |
//	| `None`, `True`, `False` | `None`, `True`, `False` |
//	| `3`, `1.5`, `"s"` | `Int(3)`, `Float(1.5)`, `Str("s")` |
//	| `(a, b)` | `Tup(a, b)` |
//	| `{"k": v, "j": w}` | `Dict(Str("k"), v, Str("j"), w)` |
//	| `frozenset({a, b})`, `{a, b}` | `SetOf(a, b)` |
//	| `frozenset(t)`, `set(t)` | `SetOf(Iter(t)...)` |
//	| `tuple(s)` | `Tup(Iter(s)...)` |
//	| `range(a, b)` | `Range(a, b)`, a tuple; a and b are Go `int64`s |
//
// # Comparisons and logic
//
//	| Python | Go |
//	| --- | --- |
//	| `a == b`, `a != b` | `Eq(a, b)`, `Ne(a, b)`, by kind |
//	| `a < b`, `a <= b`, `a > b`, `a >= b` | `Lt(a, b)`, `Le(a, b)`, `Gt(a, b)`, `Ge(a, b)` |
//	| `(a, b) < (c, d)` | `Lt(Tup(a, b), Tup(c, d))` |
//	| `p and q`, `p or q`, `not p` | `p && q`, `p \|\| q`, `!p` |
//	| `x is None`, `x is not None` | `IsNone(x)`, `!IsNone(x)` |
//	| `if x` | `Truthy(x)`, a Go bool |
//	| `bool(x)`, as a value | `Bool(Truthy(x))` |
//	| `a if c else b` | `Cond(c, func() *value.Value { return a }, func() *value.Value { return b })` |
//
// `Eq` compares by kind, as the walk does, and so differs from Python:
// `Eq(Int(1), Float(1))` is false where Python's `1 == 1.0` is true. `Lt`
// and its kin order numbers by value, an int against a float too.
//
// # Membership
//
//	| Python | Go |
//	| --- | --- |
//	| `k in m`, a map's or an instance's keys | `In(k, m)` |
//	| `x in s`, a set or a tuple | `In(x, s)` |
//	| `"ab" in s`, a substring | `In(Str("ab"), s)` |
//	| `x not in s` | `!In(x, s)` |
//	| `a <= b`, sets | `Subset(a, b)` |
//	| `a < b`, sets | `Subset(a, b) && Ne(a, b)` |
//
// # Aggregations and comprehensions
//
//	| Python | Go |
//	| --- | --- |
//	| `any(p(x) for x in s)` | `Any(s, func(x *value.Value) bool { return p(x) })` |
//	| `all(p(x) for x in s)` | `All(s, func(x *value.Value) bool { return p(x) })` |
//	| `sum(f(x) for x in s)` | `Sum(Each(s, func(x *value.Value) *value.Value { return f(x) }))` |
//	| `sum(f(x) for x in s if p(x))` | `Sum(Each(Where(s, p), f))` |
//	| `sum(1 for x in s if p(x))` | `Count(s, p)`, a Go int |
//	| `min(s)`, `max(s)` | `Min(s)`, `Max(s)` |
//	| `min(a, b)` | `Min(Tup(a, b))` |
//	| `min(f(x) for x in s)` | `Min(Each(s, f))` |
//	| `len(s)` | `Len(s)`, a Go int; `Int(int64(Len(s)))` as a value |
//	| `[f(x) for x in s]`, `tuple(...)` | `Each(s, f)` |
//	| `[x for x in s if p(x)]` | `Where(s, p)` |
//	| `{f(x) for x in s}` | `SetOf(Iter(Each(s, f))...)` |
//	| `{k(x): v(x) for x in s}` | `DictOf(s, func(x *value.Value) (*value.Value, *value.Value) { return k(x), v(x) })` |
//	| `for k, v in m.items()` | `for _, kv := range Iter(Items(m))`, in a definition |
//	| `sorted(s)`, `sorted(s, reverse=True)` | `Sort(s, false)`, `Sort(s, true)` |
//	| `sorted(s, key=f, reverse=True)` | `Sorted(s, f, true)` |
//	| `sorted(s, key=lambda x: (a(x), b(x)))[:3]` | `Slice(Sorted(s, func(x *value.Value) *value.Value { return Tup(a(x), b(x)) }, false), 0, 3)` |
//
// A collection is iterated as Python iterates it: a map and an instance by
// their keys, in the order the map was built (as csdfirbmc's FrozenMap
// keeps it), a tuple by its elements in order, a set by its elements in
// the order it was built (as csdfirbmc's FrozenSet keeps it), a string by its
// characters. `Union` builds a's elements then b's, `Intersect` b's that a
// has, `Minus` a's that b has not, as Python does. What makes a sequence gives a tuple.
//
// # Sets
//
//	| Python | Go |
//	| --- | --- |
//	| `a \| b`, `a & b`, `a - b` | `Union(a, b)`, `Intersect(a, b)`, `Minus(a, b)` |
//
// # Kinds
//
//	| Python | Go |
//	| --- | --- |
//	| `isinstance(x, (set, frozenset))` | `IsSet(x)` |
//	| `isinstance(x, tuple)` | `IsTuple(x)` |
//	| `isinstance(x, str)` | `IsStr(x)` |
//	| `isinstance(x, dict)` | `IsMap(x)`, or `IsInstance(x)` for an instance |
//	| `isinstance(x, bool)`, `int`, `float` | `IsBool(x)`, `IsInt(x)`, `IsFloat(x)` |
//
// `IsInt(True)` is false, and so differs from Python, where
// `isinstance(True, int)` is true: a truth value and an int are two kinds.
//
// # Arithmetic and strings
//
//	| Python | Go |
//	| --- | --- |
//	| `a + b`, numbers, strings or tuples | `Add(a, b)` |
//	| `a - b`, `a * b` | `Sub(a, b)`, `Mul(a, b)` |
//	| `a / b` | `Div(a, b)`, a float |
//	| `a // b`, `a % b` | `FloorDiv(a, b)`, `Mod(a, b)`, rounding down |
//	| `-a`, `abs(a)` | `Neg(a)`, `Abs(a)` |
//	| `t[1:3]`, `t[:3]`, `t[-2:]`, `s[1:-1]` | `Slice(t, 1, 3)`, `Slice(t, 0, 3)`, `Slice(t, -2, End)`, `Slice(s, 1, -1)` |
//	| `str(x)`, `f"{x}"` | `Text(x)`, a Go string; `Str(fmt.Sprintf("%s-%s", Text(a), Text(b)))` |
//
// `End`, as the end of a `Slice`, is the end of what is sliced, as an
// omitted end is in Python. Integers are of any size; a truth value is read
// as 0 or 1 by arithmetic and by order, as in Python.
//
// The methods of a Python string have no function in csdf/bmc/spec. A
// definition writes them with Go's `strings` over `s.Str()`, and makes a
// value again by `Str`:
//
//	| Python | Go, in a definition |
//	| --- | --- |
//	| `s.startswith(p)`, `s.endswith(p)` | `Bool(strings.HasPrefix(s.Str(), p.Str()))`, `strings.HasSuffix` |
//	| `sep.join(xs)` | `Str(strings.Join(texts, sep.Str()))`, texts the `Text` of each element of `Iter(xs)` |
//	| `s.split(sep)` | `Tup(...)` of `Str` of each part of `strings.Split(s.Str(), sep.Str())` |
//	| `s.upper()`, `s.lower()`, `s.strip()` | `Str(strings.ToUpper(s.Str()))`, `strings.ToLower`, `strings.TrimSpace` |
//	| `s.replace(a, b)` | `Str(strings.ReplaceAll(s.Str(), a.Str(), b.Str()))` |
//
// # Records
//
//	| Python | Go |
//	| --- | --- |
//	| `{**r, "k": v}` | `With(r, Str("k"), v)` |
//	| `{**a, **b}` | `Merge(a, b)` |
//	| `{k: v for k, v in r.items() if k != "x"}` | `Without(r, Str("x"))` |
//
// # Lambdas and helpers
//
//	| Python | Go |
//	| --- | --- |
//	| `lambda x: e` | `func(x *value.Value) *value.Value { return e }` |
//	| `def f(a, b): ...` in a definitions module | `func F(a, b *value.Value) *value.Value { ... }` in package `defs` |
//
// # Examples
//
// A set computed by the kind of a value:
//
//	frozenset(v) if isinstance(v, (set, tuple)) else frozenset({v})
//
//	Cond(IsSet(v) || IsTuple(v),
//		func() *value.Value { return SetOf(Iter(v)...) },
//		func() *value.Value { return SetOf(v) })
//
// A sum over one map of a helper that scans another:
//
//	sum(pending(jobs, k) for k in pool if pool[k]["active"])
//
//	Sum(Each(Where(pool, func(k *value.Value) bool { return Truthy(Field(Index(pool, k), "active")) }),
//		func(k *value.Value) *value.Value { return Pending(jobs, k) }))
//
// The three first entries by a tuple key, greatest first:
//
//	sorted(m.items(), key=lambda kv: (kv[1]["rank"], kv[0]), reverse=True)[:3]
//
//	Slice(Sorted(Items(m), func(kv *value.Value) *value.Value {
//		return Tup(Field(Index(kv, Int(1)), "rank"), Index(kv, Int(0)))
//	}, true), 0, 3)
//
// A field that is a tuple or a string:
//
//	r["tag"][0] if isinstance(r["tag"], tuple) else r["tag"]
//
//	Cond(IsTuple(Field(r, "tag")),
//		func() *value.Value { return Index(Field(r, "tag"), Int(0)) },
//		func() *value.Value { return Field(r, "tag") })
//
// A record updated by spread, as a post:
//
//	$r' == {**$r, "count": $r["count"] + 1}
//
//	Eq($r', With($r, Str("count"), Add(Field($r, "count"), Int(1))))
//
// # Lifting at compile time
//
// The Go glue answers `lift` and `term` at compile time
// (docs/glues/go.md, Compilation): the compiler asks them of each atom, writes
// the lifted form and a function per `{"term": ...}` into the generated
// code, with no request at run time. The answer depends only on the atom's
// text and role, so it is part of the generated files and joins the key of
// the compile cache with them. The compiled checker tests each lift when it
// starts (docs/glues/capabilities.md, Checking a lift), with the samples of
// the compiled checks module's TYPES. The Go glue is the command
// csdfglue-go, which answers these requests over the protocol, compiling
// and caching on its own (docs/GLUE_PROTOCOL.md).
//
// # Options
//
// A glue in Go refusing `--convention` exits 2 with `flag provided but not
// defined: -convention`. A guard's truth structure is of `||`, `&&` and
// `!`.
package main
