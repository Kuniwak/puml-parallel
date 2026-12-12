Compiled models and their drivers
=================================

Status: decided (2026-12-07).
Not implemented. This is a design record; it revises the records listed
in Revisions.


Context
-------

docs/GLUE_COMMANDS.md, Emitted models, decides that a glue's `emit`
compiles the diagram's transitions, its input functions (`CSDF-INPUTS`
today, found by name from the channel after S7′ of
docs/NEXT_STATE_FUNCTIONS.md)
and the checks data into a native package of its language, which nothing
of the diagram or of the checks data is read by at run time, with no
table of types global to the process. The model it gives, csdf/bmc/model
`Model`, is read by the Go drivers of bounded model checking alone.

Other users of the same transitions evaluate clauses another way:

- the REPL family (csdfrepl, csdfrepld, csdfreplcmd) asks `csdfirbmc next`
  for the values a prompt admits (csdf/animation/bmc);
- csdfreplweb runs `csdfbmc next` in Pyodide, or the Go glue's
  `gocheck.Host` built to WebAssembly, in a Web Worker;
- csdftracechk and csdfe2e are decided to evaluate guards and posts
  through a glue of `evaluation` (docs/TRACECHK_EVALUATION.md,
  docs/E2E_ADAPTER.md);
- the differential test of a proof glue's definitions asks an evaluation
  glue of one clause at a time (docs/GLUE_CAPABILITIES.md, Differential
  test).

The model lacked two things every user needs: the values of a type,
which `spec.UseTypes` gave through a variable of the process until step
3, and the layout of a state, of which only the names of the ghosts and
the names left to choice (`Schema.Chosen`) are given.

An animation lets its user enter values freely, any value of a field's
type and not only those an input function samples, and the values a post
leaves open; a bounded model checker explores the sample alone. One model
must serve both.

A glue of natural language (csdfglue-ja, csdfglue-en) has atoms no
compiler reads, so its model cannot be compiled ahead of time as Go's
and Python's are.

csdfirbmc writes its walk to a file and takes it up again (`--checkpoint`,
`--resume`) and stops with its report on SIGINT or SIGTERM; the Go
drivers do neither, and their record plans not to.

CONTRIBUTING.md puts Consistency first: every user of the transitions
reads one model, and every language's driver takes the same options.


Decision
--------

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

```python
def run(stop: Callable[[], bool], m: Model, o: Options) -> Report: ...      # csdfbmc.driver.bmc
def serve(stop: Callable[[], bool], m: Model, t: Transport) -> None: ...    # csdfbmc.driver.anim

@dataclass(frozen=True)
class Options:                                                              # csdfbmc.driver.difftest
    max_states: int            # required, > 0
    jobs: int                  # required, > 0
    env: dict[str, bool]       # {} gives none
def run(stop: Callable[[], bool], program: Model, proof: Model, o: Options) -> Difference: ...
```

Each generated main parses its arguments with cliflag, which refuses an
option a driver does not take as Drivers says, and calls the driver:
`cmd/bmc` calls `bmc.Run` and prints the report; `cmd/anim` calls
`anim.Serve` over a transport of its standard streams, a message per
line; `cmd/wasm` calls it over a transport of a Web Worker's messages;
`cmd/difftest` calls `difftest.Run` with its own model as `program` and
`model.Remote` of the command `--proof CMD` names as `proof`.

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

Open questions
--------------

1. A spike, before the differential test is built: export one small
   diagram's transition relation over `val` to SML (Differential test,
   An Isabelle proof model), run it with Poly/ML or MLton behind a main
   answering the model protocol, and find which definitions of the
   skeleton and DEFS of today need code equations or a refinement.

Revisions
---------

docs/GLUE_COMMANDS.md:

- :13-27, Context, the options naming a glue: csdfrepl's family takes
  `-model CMD` and csdfreplweb `-model-worker DIR`, the built model, in
  place of the checker options.
- :74-77, the options no tool takes: `-model` and `-model-worker` are
  taken, apart from the glues; the list of those removed is unchanged.
- :83-91, the csdfreplweb example: `-model-worker DIR` added, the
  `-evaluator` of the language of the clauses kept for the lift.
- Security, "That glue never reads the file of its convention by
  itself": holds of the glue; `emit` through csdfiremit
  carries the file of the convention as named DEFS (The file of the
  convention), and running the model built runs it, as `go build` or
  `make` in a checkout does.
- :230-231, "the tools neither build nor cache anything of a glue":
  holds; the user builds the model emitted.
- :233-239, "Its model and command are its own options or environment
  (`csdfglue-ja --llm CMD`); the tools know none": the language model of
  a model just in time is `CSDF_LLM`, read by the generated main.
- :248-249, "No glue parses DEFS and no tool reads or generates it":
  `emit --aot` generates stubs that become DEFS of the target language;
  csdfiremit locates the file of the convention by the name
  `csdfglue-NAME --convention` prints and passes its path on, neither reading nor parsing it, so
  no tool reads DEFS still.
- :259, csdfglue-ja and csdfglue-en "none; a DEFS is refused": holds of
  their own DEFS; their stubs are DEFS of the target language.
- Definitions: csdfiremit, for `emit`, names the file
  of the convention as DEFS (The file of the convention), and every
  `csdfglue-NAME` takes `--convention`, printing the name of the file of
  its convention or nothing and exiting 0 without serving; a glue that
  does not take it has, to csdfiremit, no file of the convention.
- :529-531, "A glue of rendering only, such as csdfglue-ja and
  csdfglue-en, neither lifts nor evaluates": they provide `emit`, just in
  time and ahead of time.
- :552-553, "The glue writes source only; the user builds it": holds.
- :618-619 and :784-787, the state space "for a language that declares
  it", "the fixed `State`": the schema and `Values` are parts
  of every model.
- :658-662: the REPL family no longer asks `guard`, `post` and `inputs`;
  once Python's `emit` is compiled no tool asks them.
- :682-685, the console of `csdfiremit`: `go build ./cmd/bmc`, and
  `--aot LANG` shown (The generated package).
- :727-728, and docs/GO_GLUE.md:765-767: `--checkpoint`,
  `--checkpoint-every` and `--resume` leave the options the Go drivers do
  not plan to take.
- :842-855: csdfbridge-http relays the model protocol.
- Migration, "neither does `-evaluator go=csdfglue-go`": holds of every
  request but `emit` through csdfiremit, which names
  `csdf-defs.go` as DEFS (The file of the convention).
- :937-938, step 8: the model's worker and the animation driver, after
  the compiled `emit` of step 6; step 7 adds the dump's options.
- Consequences, "the glue never reads the file of its convention by
  itself": holds of the glue; csdfiremit names it to the glue for `emit`.
- :975-976 and :984-985, Consequences: evaluation no longer crosses a
  process boundary for a model; a model just in time is meant for the
  animation and small bounds.

docs/GLUE_CAPABILITIES.md:

- :17-22, the table of services: `evaluation` removed once Python's
  `emit` is compiled; `emit` (with `--aot LANG` of a glue of natural
  language) added.
- :23, "Japanese and English (natural language, no evaluation)": the
  glues of natural language provide `emit`.
- :310-361, Differential test: the comparison of a guard, a post, a
  function and a type by `guard`, `post`, `apply` and TYPES of an
  evaluation glue against `value` and `#eval` is replaced by comparing two
  models (Differential test); its mapping of values onto `val` is kept,
  and a set, an instance and a map of non-string keys are refused. The
  test is `cmd/difftest` of the program model's module, `--proof CMD`
  the command line of the proof model answering the model protocol,
  with `--max-states` and `--jobs` as cliflag gives them; its
  usage and README say so.

docs/GO_GLUE.md:

- :603-669, the executable `csdfirbmc-go` and its `next`: its walk is
  removed already (#515, step 1.8); `next` is removed by the major
  release (`csdfirbmc go`, Migration) and replaced by the animation
  driver.
- :671-698, WebAssembly by `gocheck.Host`: removed by the major release
  with `-go-defs`; replaced by `cmd/wasm`.
- :769, "`csdfiremit -evaluator 'csdfglue-go DEFS.go' -o DIR DIAGRAM
  CHECKS` sends it": holds.

docs/TRACECHK_EVALUATION.md:31-37 and docs/E2E_ADAPTER.md:40-41: the
diagram side is computed of the model's core, not through a glue of
`evaluation`.

README.md:

- :2195, `csdfirbmc next`: its Go form goes with `csdfirbmc go` in the
  major release; the REPL family asks `cmd/anim`.
- :2497-2498, the checkpoint a Python pickle: replaced by the dump when
  Python's `emit` is compiled.
- :2574-2626, csdfrepl's `-checks` passed to `csdfirbmc next`: the REPL
  starts `-model CMD`.
- :2708, the page runs `csdfirbmc next` in Pyodide: it runs `cmd/wasm`
  from `-model-worker`; `-pyodide` is removed by the major release
  (Migration).

docs/NO_BUILTIN_SYNTAX.md:1063, `-python` reaching `csdfirbmc next`:
removed by the major release with `-python`; the REPL starts `-model
CMD` instead.


Implementation order
--------------------

1. This record.
2. Structural: the ghosts' names into `Schema`,
   `Transitions` derived from `LabelledTransitions`, a context on every
   part, the drivers as `bmc.Run` with options parsed by cliflag.
3. `Sources` a parameter of `LabelledTransitions`, with `ChooserOf`,
   `Own` and `Schema.Chosen`; `Values` and `Identity` emitted, `spec.UseTypes`
   removed. Done: the definitions and the atoms call `TypeValues` /
   `type_values`, a name the generator puts in their scope, backed by the
   generated package of types (docs/GO_GLUE.md, TypeValues); the Python
   glue reads the types of its session. The adapter presenting the walk
   as a model (`explore.Adapted`) was never taught the sources: no
   emitted model read it from step 1.5 of #515 on, and step 1.6 removed
   it.

   The types of a checks module written in Go are built at run time, so
   the compiler builds and runs a program of the module that writes
   them (`checks.WriteTypeLists`). Considered instead: a Go checks
   module declares `TYPES` in a sub-package importing nothing of the
   definitions, which the generated package of types imports; no
   program and no extra build, at the cost of a layout every Go checks
   module must follow. The program was chosen as it takes every checks
   module of today as written, and the Go checks module is replaced by
   the checks data, whose types are compiled where they are read, so a
   constraint on its layout would be one on a form that goes.
   Step 1.4 of #515 writes the checks data as code: the checks module's
   `Module` of the emitted module (and of every build of the compiler)
   is a `checks.Module` literal of Go calls building its domains and
   values and calling the definitions directly, and `TypeValues` returns
   tuples built by Go calls; no JSON of the checks data or of a value is
   decoded at run time, and neither package holds a variable
   (docs/GO_GLUE.md, Checks data as code).
   Step 1.5 of #515 writes the transitions as code, in the layout
   `csdfmodel/` above (`csdfmodel/checks` the checks data as code, the
   identity in `csdfmodel/identity.go`), the main still the module's
   root until the mains per driver: each edge's guard and post, and the
   start post, a Go function of the values of a step (`emitted.Step`),
   the received fields of the inputter and the variables a post leaves
   open of the chooser (`Schema.Chosen`); the runtime csdf/bmc/emitted
   assembles the parts of `Model` of them and of the checks module, and
   gives the schema the control states, the variables and the channels
   with their types. A diagram of a shape not yet written is refused by
   `compile.ShapeError` (docs/GLUE_COMMANDS.md, Emitted models):
   promotion and the independence of instances `csdfirbmcshrink -por` annotates
   (both until step 1.5b), `∃`, `any_value`, the
   builtins of maps and the terms of maps, records and functions of the
   environment; an emitted model counted nothing of what its edges take
   until step 1.5b, so the driver's `--stats` refused it
   (`bmc.ErrNotCounting`);
   a next-state-func post, which the IR of #531 gives (`post_mode`), is
   written by S4′ of #512, the walk not evaluating it either.
   Step 1.5b writes `@inputs`: the inputter of an edge gives the fields
   an input function gives of its valuations (`emitted.Given`), the rest
   of their types, and the guard tests them against the valuations again
   (`Calls.Gives`, sharing `builtins.InputsHold` with the walk), as a
   source other than the model's own gives any value. It writes
   promotion: the builtins of maps are decided by csdf/bmc/builtins,
   which the walk shares; a post's `@frame` with each key it opens put
   at a state or removed is `builtins.Frame`, the walk's general join of
   frames a duplicate that `csdfirbmc go next` keeps until the animation
   driver replaces it, the walk of csdfirbmc go removed already (#515, step
   1.8); an instance put at a state holding variables is the
   record of its fields, each given by `@eq` or a post's atom of
   `m'[k].f` or left to the chooser, the walk's assembly of it
   (`framedChoices`) a duplicate `csdfirbmc go next` keeps likewise; an entry `m[k]` and a
   field `t.f` are read by a test, a value of a post and the inputs of
   an input function, as the walk reads them (`builtins.Field`, which
   the walk shares, of `emitted.Diagram.Observed`): one missing fails a
   test and gives a post no successor; one missing in the inputs of an
   input function violates its precondition, the result unspecified (an
   emitted model answers `emitted.ErrMissing` once the conjuncts reading
   no field the input functions give held); and the definitions see an
   instance as the walk shows it (`value.Visible`, `Calls.Seen`). The
   independence a pass annotated is written in the diagram
   (`emitted.Diagram.Independent`), which `--por` reads.
   `Counting` counts the work an emitted model does at each edge, in
   csdf/bmc/edgestats, which the walk shares: each tuple of the fields
   tried and offered to the guard, none pruned, the conjuncts of the
   guard evaluated, the guard held, each valuation after the step
   checked, and what ranged over its type. The conformance suite takes
   its expected reports, the stats among them, from the emitted models,
   the walk of csdfirbmc go, whose planner solved fields a guard fixes
   and pruned values, removed already (#515, step 1.8).
   A post's atom gives the values after the step it names, joined on
   those another conjunct gave before it, a tuple kept only where they
   agree, as the walk joins its options; a tuple of other than one value
   for each is refused by the `spec.ValueError` of `inprocess.Allowed`,
   which the atom's compiled post calls. Which conjuncts give values is
   decided twice while `csdfirbmc go next` stays, by the writer
   of the transitions (`compile.writeTransitions`) and by the walk
   (`explore.determines`, which next uses), a duplicate the conformance case
   `overlap` pins. A received
   field a guard fixes, as `@eq($v, 5)`, is drawn of the inputter over its
   sample and the guard then filters it, where the walk's planner solved
   it: the same transitions, at the cost of the sample's size.
4. The dump in MessagePack, its size and time measured to confirm it, csdf/bmc/dump, the
   folder's `Save` and `Restore`, `Annex`, `--checkpoint`,
   `--checkpoint-every`, `--resume` and the stop on a signal, against the
   conformance cases above.
5. The model protocol, `anim.Serve`, `model.Remote`, and the REPL
   family's `-model CMD`.
6. csdfreplweb's `-model-worker DIR`, taking the worker the user builds;
   its own builds removed.
7. The stubs ahead of time; then the oracle, `Validate`, `Memo`, the
   annex of answers and `--forget-answers`.
8. The differential test of two models, after the spike (Open
   question 1); then
   the evaluation requests removed.


Consequences
------------

- The bounded model checker, the animation, the differential test and
  the lints of a diagram agree, as they read one model.
- A user builds a model as they build any program of the language.
- A diagram's page and its REPL are built from its model: a change of the
  diagram rebuilds them.
- An animation takes any value the user enters, received or left open; a
  sample bounds only a search.
- A model of natural language runs only with an oracle or with its stubs
  filled; neither is checked to be faithful to the prose. Each version of
  stubs is filled again by the user's agent.
- A checkout from elsewhere runs its definitions only when the user
  builds and runs it: `csdfiremit` in it emits and builds the file of
  the convention, and running the model built runs its definitions, as
  `go build` or `make` in a checkout would. The DEFS csdfiremit prints
  are what the user is shown of it.
- A dump is taken up only by the model and the language it was written
  of; a dump never holds `CSDF_LLM`.
- No glue evaluates over the protocol once Python's `emit` is compiled.
