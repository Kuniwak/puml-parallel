Go model
========

Implementation notes: how the Go code meets the model specification
(docs/models/README.md), the driver guideline (docs/drivers/README.md) and `emit`'s
obligations (docs/glues/README.md, Emitted models). The specifications
decide; this file describes the code.


The binding
-----------

csdf/bmc/model is the Go binding (docs/models/README.md, Language bindings, Go).
Not yet in it: the remote model (`Remote`, `Transport`) and
`PreconditionError` (#515, 3.1), the place an edge was drawn
(`core.Edge.Drawn`), and the alphabet as a part of its own, the channels
and fields read today from the edge labels (`Model.Edges`). csdf/bmc/oracle
is planned with the model just in time (#515, 4.2).


Emit
----

csdfglue-go answers `emit` by a module, csdfgo, whose package
`csdfmodel` is the model, implementing csdf/bmc/model:

```
csdfmodel/          the model: New
csdfmodel/checks    the checks data as code
csdfmodel/defs      the DEFS
csdfmodel/types     the values of each type, importing nothing of the definitions
```

```console
$ csdfiremit -evaluator 'go=csdfglue-go defs.go' -o model printer.json checks.json
$ (cd model && go build -o check .) && ./model/check
```

Today's emit also writes a root `main.go` calling `godriver.Main` of
csdf/bmc/godriver, so the module builds the Go drivers' program; the
specification has `emit` write the model alone and each driver its own
entry point and build step (#694).

The Go `emit` writes the transitions as code, edge shape by edge shape:
the package `csdfmodel` holds each edge's guard and post, and the start
post, as a Go function of the values of a step (`emitted.Step`), calling
the atoms and the definitions directly and asking the environment of the
functions the checks data declares, and the runtime csdf/bmc/emitted
assembles the parts of the model of them and of the checks module. The
checks data and the values of each type are code too: the checks
module's `Module` builds its domains, ghosts, invariants and environment
of Go literals and calls of the definitions, and `TypeValues` returns
tuples built by Go calls, neither decoding JSON nor holding a variable of
the package (docs/glues/go.md, Checks data as code). The identity is in
`csdfmodel/identity.go`.

The shapes written are an edge of received fields, each of the values
the inputter gives, those an input function gives (`@inputs`,
`CSDF-INPUTS`) of its valuations (`emitted.Given`) and the rest of their
types; a sent field, the variable of its source of its name; a guard of
atoms, of functions of the environment, of `@inputs`, testing the fields
against the valuations again (`Calls.Gives`), of `@eq` and `@ne` and of
the builtins of maps over names, literals and entries `m[k]`
(csdf/bmc/builtins); a post of atoms, `@eq` and `@empty` giving variables
after the step, of promotion's `@frame` with each key it opens put by
`@at` at a state (`builtins.Frame`), the instance the record of the
fields its state holds, each given by `@eq` or a post's atom of
`m'[k].f` or left to the chooser, or removed by `@notin`, the rest left
to the chooser, and of further conjuncts testing the values after it;
and the end edges. A post's atom gives the values after the step it
names, joined on those another conjunct gave before it, a tuple kept
only where they agree; a tuple of other than one value for each is
refused by the `spec.ValueError` of `inprocess.Allowed`. An entry `m[k]`
and a field `t.f` are read by a test, a value of a post and the inputs
of an input function alike (`builtins.Field`, of
`emitted.Diagram.Observed`, a field another state of an instance's
family observes missing): one missing fails a test and gives a post no
successor; one missing in the inputs of an input function violates its
precondition, the result unspecified (an emitted model answers
`emitted.ErrMissing` once the conjuncts of the guard reading no field an
input function gives held). The definitions see an instance as
`value.Visible` shows it (`Calls.Seen`). The independence a pass
annotated is written in the diagram (`emitted.Diagram.Independent`).
`Counting` counts in csdf/bmc/edgestats. Every other shape, `apply`,
`∃`, `any_value`, an entry or a field read elsewhere, as by `@frame`,
and the term `f(t)`, is refused by a `compile.ShapeError` naming it; a
next-state-function post, which the IR gives (`post_mode`), is written
by S4′ of #512, and the internal `apply` it is today is removed by S0′
(#651). An omitted post is `core.Diagram.Identity`.

A received field a guard fixes, as `@eq($v, 5)`, is drawn of the
inputter over its sample and the guard then filters it: the same
transitions as solving it, at the cost of the sample's size. Which
conjuncts give values is decided by the writer of the transitions
(`compile.writeTransitions`) and, while `csdfirbmc go next` stays, by
`explore.determines`, a duplicate the conformance case `overlap` pins;
so are the general join of frames and the assembly of an instance
(`framedChoices`), until the animation replaces `csdfirbmc go next`.

**TypeValues.** The name the generator puts in the scope of the
definitions and the atoms is `TypeValues("T")`. It is a function of the
package of the definitions, written by the compiler, backed by the
generated package of types. Every Go build reads its types so: the
emitted model, the evaluator over the protocol, compiled of the checks
data the `checks` request carries, and csdfirbmc's executable. Of a
checks module written in Go the compiler builds and runs a program that
writes its types (`checks.WriteTypeLists`), as the types of such a module
are built at run time. A Go checks module declaring `TYPES` in a
sub-package importing nothing of the definitions would need no program,
at the cost of a layout every Go checks module must follow; the program
takes every checks module as written, and the Go checks module is
replaced by the checks data, so a constraint on its layout would be one
on a form that goes.

`csdfirbmc go DIAGRAM DEFS-DIR MODULE` is refused (docs/glues/README.md,
Migration). `csdfirbmc go next` and the WebAssembly of `gocheck.Host`
stay until the animation replaces them (#515, 3.1 and 3.2). The
conformance suite takes its expected reports from the emitted models.

A Go walk over requests measured 1.9 to 2.1 times slower than in-process,
even with the requests batched and the ghosts and invariants cached; an
emitted model runs no walk over the diagram's JSON and asks no request.


Drivers
-------

Three Go drivers are provided, each a library function of a model:

- csdf/bmc/driver/bmc, the bounded model checker (docs/drivers/bmc.md):
  `bmc.Run(ctx, m, Options) (report.Report, error)`, its visitor and
  folder csdf/bmc/check (`check.Explore`), which turn the invariants a
  state breaks and whether it is stuck, with their shortest traces, into
  `report.Result` (csdf/bmc/report);
- csdf/bmc/driver/witness, the witness search (docs/drivers/witness.md),
  csdf/bmc/witness its visitor of the edges a state takes and its folder
  of the first trace to each edge and end;
- csdf/bmc/driver/guardjudge, the guard judge
  (docs/drivers/guard-judge.md), explored by no traversal: it replays a
  trace by `guard.Replay` (csdf/bmc/guard), reads a field as the Go
  glue's literal by `value.ParseGoLiteral`, and compares values by
  `value.Equal`.

Their options are parsed by csdf/bmc/cliflag, which gives csdfirbmc's
defaults (`--jobs` 1, `--max-states` csdfirbmc's); a library function's
`Options` have none, and a `Jobs` or `MaxStates` of 0 is refused as an
error. csdf/bmc/godriver's `Main` is today's single entry point: it
selects the guard judge when the arguments give `--guard-traces`, the
witness search when they give `--witness`, the bounded model checker
otherwise, each with its own list of csdfirbmc's options it refuses
(#694 gives each driver its own).

csdf/bmc/bfs is the breadth-first traversal (`bfs.Traverse`), shared by
the bounded model checker, the witness search and its look for the
visible event after a τ step: it records how it first reached each state
(`Record.Path`), calls one visitor per expanded state, of `--jobs` states
at once from as many goroutines, folds the answers one at a time in the
order met, and expands every state it added, also when `--max-states`
stops it.

Planned (#515): the dump and resumption, the animation and the
differential test.

```go
package bmc  // csdf/bmc/driver/bmc
type Options struct {
	MaxStates       int
	Jobs            int
	POR             bool                               // --por
	Symmetry        bool                               // --symmetry
	Stats           bool                               // --stats
	Checkpoint      string                             // planned
	CheckpointEvery time.Duration                      // planned
	Resume          *dump.Dump                         // planned; read by the entry point, nil for a fresh walk
	Annex           map[string]func() ([]byte, error) // planned; further sections of each dump written, by name
}
func Run(ctx context.Context, m model.Model, o Options) (report.Report, error)

package anim // csdf/bmc/driver/anim, planned
func Serve(ctx context.Context, m model.Model, t model.Transport) error

package difftest // csdf/bmc/driver/difftest, planned
type Options struct {
	MaxStates int // the states of the program model explored; required, > 0
	Jobs      int // states expanded at once; required, > 0
}
func Run(ctx context.Context, program, proof model.Model, o Options) (report.Difference, error)

package dump // csdf/bmc/dump, planned
type Dump struct {
	Format, Driver string
	Identity       string            // the model's
	Runtime        string            // runtime.Version() and GOOS/GOARCH
	Options        map[string]string // those that change the traversal
	States         []model.State
	Steps          []Step            // per state, its parent and event
	Frontier       []int
	Expanded       int
	Truncated      bool
	Folded         []byte            // the folder's Save
	Annex          map[string][]byte // further sections, by name, unread by the driver
}
func Read(r io.Reader) (*Dump, error)
func Write(w io.Writer, d *Dump) error
```

A folder saving and restoring its answer has `Save() ([]byte, error)` and
`Restore([]byte) error`. The signals stopping the bounded model checker
are those of `signal.NotifyContext` with `os.Interrupt` and
`syscall.SIGTERM`; on Windows only `os.Interrupt` arrives. The animation
for a Web Worker is built with `GOOS=js GOARCH=wasm`.


The Go glue
-----------

The Go glue answers `lift` and `term` at compile time
(docs/glues/go.md, Compilation): the compiler asks them of each atom, writes
the lifted form and a function per `{"term": ...}` into the generated
code, with no request at run time. The answer depends only on the atom's
text and role, so it is part of the generated files and joins the key of
the compile cache with them. The compiled checker tests each lift when it
starts (docs/glues/capabilities.md, Checking a lift), with the samples of
the compiled checks module's TYPES. The Go glue is the command
csdfglue-go, which answers these requests over the protocol, compiling
and caching on its own (docs/glues/README.md).


Paths
-----

- The conformance suite is csdf/bmc/conformance.
- csdfbmcir is read and written by csdf/bmc/bmcir (`bmcir.Signature`,
  `bmcir.Fit`).
- The default root of `CSDF_CACHE` is Go's `os.UserCacheDir`.
- csdfglue-go compiles as csdf/compile does.
- The base theory's definitions are csdf/obligationir's `ValPrelude`.


Types in DEFS
-------------

The helpers of package csdf/bmc/checks build a DOMAIN
(docs/glues/README.md, Types in DEFS; docs/glues/go.md, TYPES):

| DOMAIN | Go |
| --- | --- |
| the values listed | `checks.Listed(Str("a"), Str("b"))` |
| a sample of values and those beyond it | `checks.Sample(values, beyond)` |
| records of fields, in order | `checks.Record(checks.Field{...}, ...)` |
| records never listed | `checks.OnDemandRecord(...)` |
| partial maps of at most n keys | `checks.PartialMap(ks, vs, n)`, n `-1` for every size |

The name enumerating a type is `TypeValues("T")` (Emit, TypeValues).

What they refuse is in docs/glues/go.md, The checks module. The key of
`environment` is written by `clause.FunctionOf`.

Bundled glues
-------------

Where the glues of docs/glues/README.md, Bundled glues, live:

- csdfglue-python runs csdfbmc.python_glue; csdfglue-ja and csdfglue-en
  are csdf/glue/nl, written in Go, answering as csdfbmc.nl_glue does.
- The Isabelle glue is csdf/glue/isabelle; its supported releases are
  `isabelle.Releases`, and it reads atoms by `Syntax.tokenize` and
  `Syntax.parse_term`.
- The Lean glue is csdf/glue/lean, lexing by `Lean.Parser.tokenFn`; build
  it with `lake build` in csdf/glue/lean and put
  `.lake/build/bin/leanglue` on the PATH as `leanglue`.
- csdfglue-isabelle-noprover and csdfglue-lean-noprover are
  csdf/glue/noprover.
- The skeleton's names are spelt by csdf/obligationir (spell.go, after
  `Mangled`); the base theory holds its `ValPrelude`.
- The REPL's session protocol is csdf/animation/proto.

Stubs
-----

`emit --aot go` writes the stubs as `package defs` in
`stubs/vN/csdf_stubs.go`, its header:

```go
// Code generated by csdfglue-ja emit --aot; fill in every function.
// Diagram: printer.puml (sha256 3f2a...)
// Previous version: ../v2/csdf_stubs.go
```

Parameters and results are `*value.Value`, as every function of the DEFS
is (docs/glues/go.md); a guard returns `bool`, an input function
(`InputsL40_1`) `[][]*value.Value`; a post in next-state-function mode
`[]map[string]*value.Value`, from S3′ a slice of the generated state
type (`type S0 struct { … }`, #651); a primed hole is a parameter `n_`
for `n'`. The body panics:

```go
// printer.puml:123, post, atom 1 (next-state-function mode)
// next(n) = {n + 1}
func PostL123_1(n *value.Value) []map[string]*value.Value {
	panic("unimplemented: printer.puml:123")
}

// printer.puml:130, post, atom 1 (predicate mode)
// n' > n
func PostL130_1(n, n_ *value.Value) bool { panic("unimplemented: printer.puml:130") }

// printer.puml:123, guard, atom 1
// n < 3
func GuardL123_1(n *value.Value) bool { panic("unimplemented: printer.puml:123") }
```

Options
-------

A glue in Go refusing `--convention` exits 2 with `flag provided but not
defined: -convention`. A guard's truth structure is of `||`, `&&` and
`!`.
