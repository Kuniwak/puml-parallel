Go model
========


Emit
----

`emit` writes source only: a module whose model package is named
`csdfmodel`, apart from csdf/bmc/model, which it implements, and a main
per driver:

```
csdfmodel/          the model: New
csdfmodel/checks    the checks data as code
csdfmodel/defs      the DEFS
csdfmodel/types     the values of each type, importing nothing of the definitions
cmd/bmc             the bounded model checker
cmd/anim            the animation over the standard streams
cmd/wasm            the animation in a Web Worker
cmd/difftest        the differential test (Differential test)
```

The user builds what they run with the language's own tools, with the
toolchain and flags they choose (an optimisation, a smaller WebAssembly
module, `cmd/wasm` built with `GOOS=js GOARCH=wasm`, a Python model run in
Pyodide):

```console
$ csdfiremit -evaluator 'csdfglue-go defs.go' -o model printer.json checks.json
$ (cd model && go build -o bmc ./cmd/bmc) && ./model/bmc
$ csdfiremit -evaluator csdfglue-ja --aot go -o model printer.json checks.json
```

The Go `emit` writes the transitions as code, edge shape by edge shape:
the package `csdfmodel` holds each edge's guard and post, and the start
post, as a Go function of the values of a step, calling the atoms and
the definitions directly and asking the environment of the functions the
checks data declares, and csdf/bmc/emitted assembles the parts of the
model of them and of the checks module. The checks data and the values
of each type are code too: the checks module's `Module` builds its
domains, ghosts, invariants and environment of Go literals and calls of
the definitions, and `TypeValues` returns tuples built by Go calls,
neither decoding JSON nor holding a variable of the package
(docs/GO_GLUE.md, Checks data as code). The shapes written are an edge
of received fields, each of the values the inputter gives, those an
input function gives (`@inputs`, `CSDF-INPUTS`) of its valuations and
the rest of their types; a sent field, the variable of its source of its
name; a guard of atoms, of functions of the environment, of `@inputs`,
testing the fields against the valuations again, of `@eq` and `@ne` and
of the builtins of maps over names, literals and entries `m[k]`; a post
of atoms, `@eq` and `@empty` giving variables after the step, of
promotion's `@frame` with each key it opens put by `@at` at a state, the
instance the record of the fields its state holds, each given by `@eq`
or a post's atom of `m'[k].f` or left to the chooser, or removed by
`@notin`, the rest left to the chooser, and of further conjuncts testing
the values after it; and the end edges. An entry `m[k]` and a field
`t.f` are read by a test, a value of a post and the inputs of an input
function alike, as the walk reads them (`builtins.Field`, a field
another state of an instance's family observes missing): one missing
fails a test and gives a post no successor; one missing in the inputs
of an input function violates its precondition, the result unspecified
(an emitted model answers `emitted.ErrMissing` once the conjuncts of the
guard reading no field an input function gives held). The definitions
see an instance as the walk shows it (`value.Visible`). Every other
shape, `apply`, `∃`, `any_value`, an entry or a field read elsewhere,
as by `@frame`, and the term `f(t)`, is refused by a
`compile.ShapeError` naming it rather than interpreted; a next-state-func
post, which the IR of #531 gives (`post_mode`), is written by S4′ of
#512, the walk not evaluating it either, and the internal `apply` it is
today is removed by S0′ (#651). The adapter that presented the walk as a model
(`explore.AdaptOpen` over `inprocess.Model`) is removed (#515, step
1.6): every model a driver reads is emitted.

The planner of csdf/bmc/explore does not run when the model is emitted:
every value of a step not fixed by the state comes from the sources the
transitioner is given (docs/COMPILED_MODEL.md, The model), so a field a
guard's equality determines is drawn of the inputter as any other and
the guard decides.

The walk of csdfirbmc go (gocheck's walk and `inprocess.Walk`) is removed
(#515, step 1.8): `csdfirbmc go DIAGRAM DEFS-DIR MODULE` is refused, and a
diagram in Go is walked by its emitted model (Migration). `csdfirbmc go
next` and the WebAssembly of `gocheck.Host` stay until the animation
driver replaces them. The conformance suite takes its expected reports
from the emitted models alone.

In Go the model is one interface of every part, each further part a
method a model having nothing of it answers empty; a new driver reads
any model of the interface. The emitted package implements it, its
control states and edges written as code of Go, and is its only
implementation. The first driver takes `--max-states` and `--jobs` and prints csdfirbmc's
JSON report; it takes the other options of the exploration as step 7 of
Implementation order adds them, refusing each until then. The witness
search, a second driver (Drivers), takes `--witness DIR` and writes
traces in place of the report; csdfirbmc does not take `--witness`. csdfglue-go
provides `emit`, its files a Go package
importing the interface and the driver (csdf/bmc/model and
csdf/bmc/godriver). csdfglue-python will gain `emit` and a driver of
Python (planned), its files a Python package of the same shape:

```console
$ csdfiremit -evaluator 'go=csdfglue-go defs.go' -o model printer.json checks.json
$ (cd model && go build -o check .) && ./model/check
```

From docs/COMPILED_MODEL.md the module has a main per driver, which the
user builds; `csdfiremit` also asks for stubs ahead of time:

```console
$ (cd model && go build -o bmc ./cmd/bmc) && ./model/bmc
$ csdfiremit -evaluator csdfglue-ja --aot go -o model printer.json checks.json
```

The measurement of step 2 found a Go walk over requests 1.9 to 2.1 times
slower than in-process even with the requests batched and the ghosts and
invariants cached; an emitted model runs no walk over the diagram's JSON
and asks no request; its speed is measured when the compiled `emit` is
implemented.


Drivers
-------

```go
package bmc  // csdf/bmc/driver/bmc
type Options struct {
	MaxStates       int
	Jobs            int
	Env             map[string]bool
	Checkpoint      string
	CheckpointEvery time.Duration
	Resume          *dump.Dump                         // read by the main, nil for a fresh walk
	Annex           map[string]func() ([]byte, error) // further sections of each dump written, by name
}
func Run(ctx context.Context, m model.Model, o Options) (report.Report, error)

package anim // csdf/bmc/driver/anim
func Serve(ctx context.Context, m model.Model, t model.Transport) error

package difftest // csdf/bmc/driver/difftest
type Options struct {
	MaxStates int             // the states of the program model explored; required, > 0
	Jobs      int             // states expanded at once; required, > 0
	Env       map[string]bool // given to both models; nil gives none
}
func Run(ctx context.Context, program, proof model.Model, o Options) (report.Difference, error)
```

Each generated main parses its arguments with cliflag, which refuses an
option a driver does not take as Drivers says, and calls the driver:
`cmd/bmc` calls `bmc.Run` and prints the report; `cmd/anim` calls
`anim.Serve` over a transport of its standard streams, a message per
line; `cmd/wasm` calls it over a transport of a Web Worker's messages;
`cmd/difftest` calls `difftest.Run` with its own model as `program` and
`model.Remote` of the command `--proof CMD` names as `proof`.

Three Go drivers are provided: the breadth-first bounded model checker
(csdf/bmc/godriver), the witness search, and the guard judge, which
`csdfircover traces -model CMD` starts. A random walk, taking
`--random-walk`, `--walks`, `--max-depth`, `--seed` and `--weight-tsv`,
is a driver of its own, added only on a shown need; csdfirbmc keeps it,
`csdfirbmc go` walks no more, and the breadth-first driver refuses those
options with exit 2, naming each as the option of another driver.


Dumps
-----

```go
package dump // csdf/bmc/dump
type Dump struct {
	Format, Driver string
	Identity       string            // the model's
	Runtime        string            // runtime.Version() and GOOS/GOARCH; sys.version and the platform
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


How today's Go code meets the driver guideline
----------------------------------------------

How today's Go code meets this:

- csdf/bmc/model: `Model` has the three parts and every further part
  but two, each a method of it. The alphabet, a further
  part, is not yet one: the channels and fields are read only from the
  edge labels (`Model.Edges`); it becomes a part of its own, the
  channels it names those the inputter is asked of. The state space is
  the fixed `State` (control state, values, ghosts).
  Revised by docs/COMPILED_MODEL.md: `Schema` replaces `Ghosts` and the
  fixed `State` layout, and `Values` gives the values of a type.
- csdf/bmc/bfs is the breadth-first traversal (`bfs.Traverse`), shared
  by the two drivers and by the witness search's look for the visible
  event after a τ step: it records how it first reached each state
  (`Record.Path`), calls one visitor per expanded state, of `--jobs`
  states at once from as many goroutines, folds the answers one at a
  time in the order met, and expands every state it added, also when `--max-states`
  stops it.
- csdf/bmc/godriver: `Main` selects the guard judge when the arguments
  give `--guard-traces`, the witness search when they give `--witness`,
  the bounded model checker otherwise. Each
  driver has its own list of csdfirbmc's options it refuses, the message
  telling an option not supported yet from one not planned and from the
  option of another driver.
- csdf/bmc/check is the bounded model checker (`check.Explore`): its
  visitor answers the invariants a state breaks and whether it is
  stuck, and its folder turns those, with their shortest traces, into
  `report.Result` (csdf/bmc/report).
- The animation, planned, is the main `cmd/anim` of the emitted
  module over its standard streams and `cmd/wasm` over a Web Worker's
  messages (docs/COMPILED_MODEL.md, Drivers); neither exists yet.
- csdf/bmc/witness is the witness search: its visitor answers the edges
  a state takes and its folder the first trace to each edge and end.
- csdf/bmc/driver/guardjudge is the guard judge, explored by no
  traversal: it replays a trace by `guard.Replay` (csdf/bmc/guard),
  reads a field as the Go glue's literal by `value.ParseGoLiteral`, and
  compares values by `value.Equal`.


The Go glue
-----------

### The Go glue

The Go glue answers `lift` and `term` at compile time
(docs/GO_GLUE.md, Compilation): the compiler asks them of each atom, writes
the lifted form and a function per `{"term": ...}` into the generated
code, and the walk reads them from there, with no request at run time.
The answer depends only on the atom's text and role, so it is part of the
generated files and joins the key of the compile cache with them. The
compiled checker tests each lift when it starts (Checking a lift), with the
samples of the compiled checks module's TYPES. From the major release the
Go glue is the command csdfglue-go, which answers these requests over the
protocol, compiling and caching on its own (docs/GLUE_PROTOCOL.md).
