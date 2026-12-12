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
- the differential test of a proof glue's definitions was to ask an
  evaluation glue of one clause at a time.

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

### csdfbmcir

Bounded model checking reads csdfbmcir: a diagram's csdfir with the
checks data checked of it, one JSON object (`csdf/bmc/bmcir`).

```json
{"csdf-bmcir": 1, "diagram": <csdfir>, "checks": <checks data>}
```

Each part is read as its own format is: `diagram` as csdfir, `checks` as
the checks data (docs/GLUE_COMMANDS.md, Checks data and checks code). The
checks data is no annotation of the csdfir, since a tool reading csdfir
works alike without annotations, and the checks data means something.

The checks read only the diagram's signature: its channels with the
types of their fields, and its states with their variables and the
variables' types, never its transitions. `bmcir.Signature` is the SHA-256
of it. csdfbmcir does not record it, as it follows from the diagram: a
model and checks emitted of diagrams of one signature fit together, and a
driver refuses a model and checks of two (#665). Tools reading csdfbmcir
are named `csdfbmcir<purpose>`.

`csdfirbmclift CHECKS < DIAGRAM.json` writes the csdfbmcir: the one place
the checks data enters. It refuses checks data whose ghosts update on an
event that is neither a channel of the diagram nor tau
(`bmcir.Fit`), and shrinks the diagram by the reductions `-cone`, `-por`
and `-symmetry` choose, as `csdfirbmcshrink` does; with none it writes
the diagram as it reads it. `csdfirbmcshrink` stays until the emit and
the drivers read csdfbmcir (#665).

### The model

A model has three groups of parts, each an interface of its own; `Model`
is the three and the identity. Every emitted model implements `Model`,
so no driver asks whether a model has a part (Emitted models).

```go
package model // csdf/bmc/model

// Inputter gives the tuples of values of the fields an event on channel
// receives at s.
type Inputter func(ctx context.Context, s State, channel string) ([][]*value.Value, error)

// Chooser gives the tuples of values of the names a step of the edge
// leaves to choice at s: the fields it sends that no clause fixes and the
// variables its post leaves open (Schema.Chosen[edge]), in that order.
type Chooser func(ctx context.Context, s State, edge int) ([][]*value.Value, error)

// Sources are where a step's values not fixed by s come from.
type Sources struct {
	Inputs Inputter
	Choose Chooser
}

type Core interface {
	Schema() Schema
	Values(ctx context.Context, typ string) ([]*value.Value, error)
	Initial(ctx context.Context) ([]State, error)
	Inputs(ctx context.Context, s State, channel string) ([][]*value.Value, error)
	LabelledTransitions(ctx context.Context, s State, src Sources) ([]Labelled, error)
}
type Checked interface {
	Broken(ctx context.Context, s State) ([]string, error)
	Witness(ctx context.Context, s State) (string, error)
}
type Labels interface {
	Edges() []Edge
	Removed() map[string][]string
	Independent() core.Independence
	Counting() (Model, Counted)
	Symmetric() (Representative, error)
	Leaves() Leaves
}
type Model interface {
	Core
	Checked
	Labels
	Identity() string
}

// ChooserOf is m's own chooser: at an edge, the product of m.Values of
// the types of the edge's chosen names (Schema.Chosen), in their order.
func ChooserOf(m Core) Chooser

// Own are m's own sources: Sources{m.Inputs, ChooserOf(m)}.
func Own(m Core) Sources

// Transitions are the pairs of LabelledTransitions of m's own sources,
// without their edges.
func Transitions(ctx context.Context, m Core, s State) ([]Transition, error)
```

`LabelledTransitions` is the only transitioner. Every value of a step not
fixed by the state comes from the sources it is given: the values of a
received field from the inputter, those of a sent field no clause fixes
and of a variable the post leaves open from the chooser. A bounded model
checker gives the model's own (`Own(m)`): its inputter answers the input
functions' sample, its chooser (`ChooserOf`) the product of `Values` of
the names' types; the chooser is not a part, so a model cannot choose
otherwise than its values say. An animation gives sources of the values its user entered
(Drivers, The animation); the differential test gives one model's to
another (Differential test, eq). The guard and the post decide whether a
step is taken with the values given; the model refuses no value for
being outside a sample. `Transitions` is derived, so a model cannot give
two answers that disagree.

`Labelled`, `Transition`, `State` and `Field` are today's
structs. An edge is named by its **index**, its place among the edges of
the diagram's IR, which `Labelled.Edge` already gives; diagrams have no
IDs of edges. `Edge` gains where it was drawn (`core.Edge.Drawn`), each a file and a
line, those of its local edges for an edge read from an `!include`. `Schema` is the
control states, the variables in declaration order and the ghosts in the
order of the checks data, each with the name of its type in `TYPES` (""
when none), the channels with their fields, and `Chosen`, per edge index
the names a step of the edge leaves to choice with their types; it
replaces `Ghosts()`. Since `Chosen` is in the schema, `ChooserOf`, `Own`
and `Transitions` need `Core` alone, and a lint reading a model's own
transitions is written against `Core`. An edge in next-state-function
mode leaves no variable open, so its `Chosen` holds only the received
fields no input function gives.

Each part comes from a requirement:

| Part | Requirement |
|---|---|
| `Initial` | the initializer |
| `Inputs` | the inputter |
| `LabelledTransitions` | the transitioner, taking its sources so that an animation enters values freely and the differential test shares one model's with another |
| `Values` | the value-space function, per `TYPES` |
| `Schema` | the state and value type definitions |
| `Broken` | the checks data's invariants, which BMC reports (Emitted models); the environment is fixed when the model is emitted, so no part gives it (docs/GLUE_COMMANDS.md, step 7) |
| `Witness` | telling a sample's bound from a deadlock (Emitted models, beyond the sample) |
| `Edges` | the witness search and `--stats`, by index; the source line of a finding |
| `Removed` | the report of `csdfirbmcshrink -cone`'s pass (Emitted models, removed) |
| `Independent` | `--por`, of `csdfirbmcshrink -por`'s pass (Emitted models, independent) |
| `Identity` | resuming a dump only against its model |
| `Symmetric` | `--symmetry`, of `csdfirbmcshrink -symmetry`'s pass: the representative of the renamings of a state by the IDs of the types SYMMETRIC declares, which the driver stores a state by; nil of a diagram the pass did not annotate, whose `--symmetry` the driver refuses naming `csdfirbmcshrink -symmetry`. The declaration is the user's assertion, which the pass annotates without judging; a wrong one makes `--symmetry` unsound, and `csdflint -checks` judges it, to be run before relying on `--symmetry`; the model carries only the annotation (Emitted models, symmetric) |
| `Counting` | `--stats`: the model counting what each edge takes as it is asked, the conjuncts of a guard evaluated among them, and what it counted; nil of a model counting nothing, whose `--stats` the driver refuses |
| `Leaves` | the guard driver: the values of the leaves of the guard of an edge out of a state, taken or not, of the values its received fields are given: one `guardtree.Conjunct` per conjunct, of a status: `NotEvaluated` as after a false one, `Failed` with no value of its leaves as one reading what is missing fails the guard false, or `Evaluated` with a value per leaf of its truth structure as the Go glue answers `boundaries` (docs/GLUE_COMMANDS.md), nil of a leaf the guard does not evaluate as `\|\|` and `&&` short-circuit, any other shape refused; nil of a model giving none, which the guard driver refuses (#552) |

What a display shows of an edge, its label and its clauses, is not a
part: the animation reads it of the diagram.

Python's `csdfbmc.model` declares the same parts as `Protocol`s, in snake
case. Where Go takes a context, Python takes a stop token, a
`Callable[[], bool]` answering whether the caller has given up, as its
first argument, `initial` included; a part asked with a token that
answers true stops and raises `Stopped`. So `cancel` and a signal stop a
part alike in both languages.

A user of fewer parts takes the smaller interface: a lint of the state
space takes `Core`.

`Identity` is the SHA-256 `emit` computes of what the source is made of
alone: the diagram's IR, the checks data, every file of the DEFS, the
glue's name and version and the version of `emit`. It is a constant of
the package. The runtime a model runs on is not part of it; a dump
records it apart (Dumps and resumption). Since it names the glue, the
model of one language never has the identity of another's.

A model not emitted by a glue of this repository, of Lean or of an
Isabelle export, gives an identity that need only be unique to its model
(differ when its inputs differ), not one any other implementation can
compute: an identity is compared only with one the same model wrote, as
a dump is refused across languages anyway, so no canonical form of the
inputs is needed.

**A model of another language.** `model.Remote(t Transport) model.Model`
is a model whose parts are asked of a process or worker answering the
model protocol (Drivers, The animation) over t. `LabelledTransitions`
sends the sources it is given as tables, and decides nothing of them: the
inputter's of each channel of the schema with received fields, the
chooser's of each edge with chosen names, both asked at the state.
Asking and sending these tables at every state is slow beside a model in
process; it is accepted, as a remote model serves the differential test
and a model of another language, not the speed of a search. So a model
of a language this repository has no driver of is read by every driver
here. `hello` of a
remote model reports its runtime, which `Remote` gives a dump (Dumps and
resumption).

```go
type Receive func(ctx context.Context) ([]byte, error)
type Send func(ctx context.Context, msg []byte) error
type Transport struct { Receive Receive; Send Send } // csdf/bmc/model
func Remote(t Transport) Model
```

```python
# csdfbmc.model
Receive = Callable[[Callable[[], bool]], bytes]        # stop -> message
Send = Callable[[Callable[[], bool], bytes], None]     # stop, message
@dataclass(frozen=True)
class Transport:
    receive: Receive
    send: Send
def remote(t: Transport) -> Model: ...
def chooser_of(m: Model) -> Chooser: ...
def own(m: Model) -> Sources: ...
```

Rationale. Consistency: the bounded model checker, the animation, the
differential test and the lints read one model, so they agree on what a
diagram does. Maintainability: one transitioner, the sources of its
values a parameter rather than a second transitioner, one mechanism for
the animation and the differential test; each user depends on the parts
it reads. The values of a type are a part, not a table of the process.

### Values, states and events across languages

At the boundary between a model and a driver a value is `*value.Value`
in Go and `csdfbmc`'s value in Python; inside, a model may use typed code
of its own. Wherever a value leaves the process (a dump, the model
protocol, a report) it is encoded as csdf/bmc/value encodes it
(`value.ToWire`), which both languages read. A state is the sequence of
its control state, its variables and its ghosts, in the order of the
schema (`State.Key`). An event is written as csdfirbmc's report writes
it, `τ` and `✓` among them; a labelled transition is
`{"edge": INDEX, "event": EVENT, "values": [...], "next": STATE}`.

### The generated package

**The IR read.** `emit` reads the diagram's IR with `post_mode`, a
required field, and chooses the mode of each post by it alone, never by
the shape of a clause. In next-state-function mode an edge's post is,
until S0′ of docs/NEXT_STATE_FUNCTIONS.md, the internal `apply` (its
atom, `out` keys and hints); from S0′ it is the edge's atom itself,
called as a transition function, and the hints are data of the edge
(#651). An omitted post is
the identity on the target's variables (`core.Diagram.Identity`), which
`emit` writes as code and for which no stub is generated. The composed
terms (`join`, `promote`, `create`, `remove`), functions of the glue's
language over posts returning lists of states, arrive with S2′ and S6′
of docs/NEXT_STATE_FUNCTIONS.md; until then, writing the transitions as
code refuses an edge holding one, by its shape, as it refuses every edge
of a shape not yet written (docs/GLUE_COMMANDS.md, Implementation order,
step 6).

**Preconditions.** The hints of a next-state function,
`CSDF-HINT-UNCHANGED`, `CSDF-HINT-COPIES` and `CSDF-HINT-READS`, are
checked on every call, and so, until S3′, is each record returned
holding exactly the out keys k1 … kn; from S3′ a post returns states of
a type generated from the diagram, and a missing or extra variable is a
static type error where the glue's types state it
(docs/NEXT_STATE_FUNCTIONS.md, Next-state functions, Its types). A breach stops the check: it is not a result
dropped, nor a transition not taken. `LabelledTransitions` returns it as
the typed error

```go
type PreconditionError struct { // csdf/bmc/model
	Edge  int    // the edge's index
	Hint  string // the hint broken, or "keys" when a record's keys differ
	Key   string // the key concerned, "" when none
	State State  // the state before the step
}
```

```python
@dataclass(frozen=True)
class PreconditionError(Exception):  # csdfbmc.model
    edge: int
    hint: str
    key: str
    state: State
```

and every driver reports it as such, its edge's line, hint, key and
state named, apart from an error of its context or stop token: the
bounded model checker with exit 2 and the trace to the state, the
animation as an answer

```
{"id": N, "error": MESSAGE, "code": "precondition", "edge": INDEX, "hint": HINT, "key": KEY, "state": STATE}
```

which `model.Remote` gives back as a `PreconditionError`, and the
differential test as a
failure of the model breaching it.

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
cmd/judge           the judge (Differential test)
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

**The file of the convention.** A glue never reads the file of its
convention by itself; started with no argument it has no DEFS
(docs/GLUE_COMMANDS.md, Definitions). `emit` does not run
DEFS: it carries DEFS and the data of the checks into the package, and
the user runs DEFS by their own `go build` and by the model built, as
one runs `make` in a checkout. Instead, when no DEFS is given for
`emit`, that is when the command line of `-evaluator` is a command's name
alone, with no argument (or no `-evaluator` is given and the default
glue is started), `csdfiremit`:

1. asks the glue's command, as it is named, with the option
   `--convention` alone: `csdfglue-NAME --convention` prints the name of
   the file of its convention (`csdf-defs.go`), or nothing when it has
   none, as a glue of natural language, and exits 0, serving nothing and
   loading no file;
2. looks for a file of that name in the current directory, by its name
   alone, neither reading nor parsing it; a name there that is not a
   regular file, or that cannot be looked at, stops csdfiremit with exit 2;
3. starts the glue once, with the file's path as its DEFS argument when
   there is one, and sends it `emit`.

When the command line of `-evaluator` holds any argument, DEFS or an
option of the glue, csdfiremit asks no `--convention` and starts it as
given. A glue refusing `--convention` as an option it does not know, exiting
2 with the message its language's parser of options gives of an unknown
option naming it (Go's `flag provided but not defined: -convention`,
Python's argparse `unrecognized arguments: --convention`), is taken as
having no file of the convention, and csdfiremit says so on standard
error:

```
csdfiremit: DEFS: none (csdfglue-x does not answer --convention; no file of the convention was included)
```

Any other failure of `--convention`, another status or no exit by a
signal, stops csdfiremit with exit 2, its message naming the command and
followed by the glue's standard error.

So that nothing goes in unseen, csdfiremit, which named the files,
prints each on standard error:

```
csdfiremit: DEFS: ./csdf-defs.go (the file of csdfglue-go's convention)
```

`emit --aot` of a glue of natural language carries no DEFS.

Rationale. The glue never reads its file by itself; the tool names it
as the user would. `--convention` is an option of the command,
not a request of the protocol, so hello and its versions are unchanged,
and its answer changes nothing. Starting the command twice, once to ask
and once to serve, costs one process start, which an emit or a build,
one explicit act each run, need not avoid; DEFS given skip the question.

### Constructors and the oracle

A model compiled ahead of time takes nothing; a model of natural language
evaluated just in time takes an oracle, the function its guards and posts
are asked through:

```go
func New() (model.Model, error)                  // csdfmodel, ahead of time
func New(ask oracle.Oracle) (model.Model, error) // csdfmodel, just in time

package oracle // csdf/bmc/oracle, importing nothing of this repository
type Oracle func(ctx context.Context, prompt string, schema json.RawMessage) (json.RawMessage, error)
type Key string // the canonical JSON of [prompt, schema]

func KeyOf(prompt string, schema json.RawMessage) Key
func Validate(o Oracle) Oracle
func Memo(o Oracle, known map[Key]json.RawMessage, record func(Key, json.RawMessage)) Oracle
```

```python
# csdfbmc.oracle
Oracle = Callable[[Callable[[], bool], str, dict], Any]  # stop, prompt, schema -> answer
Key = str  # the canonical JSON of [prompt, schema]

def key_of(prompt: str, schema: dict) -> Key: ...
def validate(o: Oracle) -> Oracle: ...
def memo(o: Oracle, known: dict[Key, Any], record: Callable[[Key, Any], None]) -> Oracle: ...
```

The prompt is the clause's text with the values of its holes; the schema
is `{"type": "boolean"}` of a guard, and of a post the object of the
variables it writes, by their types. The canonical JSON of a key is the
array `[prompt, schema]` in UTF-8, the keys of every object sorted by
code point, no white space, numbers as the shortest form reading back to
the same value (RFC 8785); Go and Python write the same bytes of it.

The model asks the oracle and reads its answer; it keeps nothing and
checks nothing. Decorators do:

- `Validate` refuses an answer the schema does not admit, as an error of
  the call;
- `Memo` answers a key it has an answer of, from `known` or from an
  earlier call, without calling `o`, and gives each new answer to
  `record`.

Both are safe for concurrent use, as the parts of a model are when
`--jobs` asks them from several goroutines (Python: threads, behind a
lock): `Memo` asks `o` at most once for a key asked at once by several
callers, and calls `record` once per key.

The generated main assembles them, and only it knows the model is just in
time (Dumps and resumption, A model just in time): it builds the oracle
of `CSDF_LLM`, a command line answering one request per line, wraps it as
`Memo(Validate(cmd), known, record)` and gives it to `New`. A driver
knows the model alone. In a Web Worker the innermost oracle posts
`{"op": "llm", ...}` to the page and waits for its answer.

### Stubs ahead of time

A model of natural language compiled ahead of time is stubs, which the
user's coding agent fills in. The tool never updates stubs: each
`emit --aot LANG` writes a complete set for the current diagram into a
new directory, and never writes into a directory that exists.

- **Where.** Under the directory `-o` names, `stubs/vN/`, N one more than
  the greatest there (`v1` first). It holds the stubs as a package of the
  DEFS of LANG (`package defs` of Go) in `csdf_stubs.go` (or
  `csdf_stubs.py`), and the stubbed diagram: the same diagram with each
  prose atom replaced by the call of its stub, a diagram of LANG.
- **The previous version.** The file starts with a header naming the
  version before it, when there is one, for the agent to read as
  reference:

  ```go
  // Code generated by csdfglue-ja emit --aot; fill in every function.
  // Diagram: printer.puml (sha256 3f2a...)
  // Previous version: ../v2/csdf_stubs.go
  ```

- **Filled files.** `emit` reads no stub file and writes none but those
  of the new version; a version once written is the user's.

There is no migration and no merge: the agent fills the new version,
using the previous one. When it is filled, LANG's `emit` compiles the
stubbed diagram with `stubs/vN` as its DEFS, as any other.

A stub is a function per prose atom, named by its role, the line of its
edge and the atom's place among the clause's prose atoms from 1, its text
and line in a comment, its parameters the atom's holes, its body a panic:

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

Names need be unique and readable within one version only. Two edges
from different files on one line (an `!include`) are told apart by the
included file's base name after the line (`PostL12_door_1`); a start
edge's line is its own. Parameters and results are `*value.Value`, as
every function of the DEFS is (docs/GO_GLUE.md). A guard's stub returns
`bool`; an input function's (`InputsL40_1`) returns
`[][]*value.Value`, the tuples of the fields. A post's stub has the
shape of its edge's `post_mode`:

- in next-state-function mode it returns the set of records after the
  step, `[]map[string]*value.Value` (Python: `list[dict]`), each record
  keyed by the variables of the edge's target, until S3′ of
  docs/NEXT_STATE_FUNCTIONS.md, from which it returns a slice of the
  state type generated for the edge's target, the Go glue's
  `type S0 struct { … }` (#651);
- in predicate mode it is a predicate of the values before and after the
  step, its parameters the atom's holes with the primed ones after
  (`n_` for `n'`), and returns `bool`.

An omitted post has no stub (The generated package, The IR read).

Rationale. Maintainability: the tool has no logic of merging, and a file
the user filled is never at risk. Functionality: the agent sees both the
diagram's current clauses and its own earlier answers.

### Drivers

A driver is a library function taking a model; parsing its options is
csdf/bmc/cliflag's, so a driver is called alike from a main and from a
test:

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

package judge // csdf/bmc/driver/judge
func Serve(ctx context.Context, m model.Model, t model.Transport) error
```

```python
def run(stop: Callable[[], bool], m: Model, o: Options) -> Report: ...      # csdfbmc.driver.bmc
def serve(stop: Callable[[], bool], m: Model, t: Transport) -> None: ...    # csdfbmc.driver.anim
def serve(stop: Callable[[], bool], m: Model, t: Transport) -> None: ...    # csdfbmc.driver.judge
```

The libraries' options have no defaults: a `Jobs` or `MaxStates` of 0
(Python: `jobs` or `max_states` of 0) is refused by `Run` as an error,
in both languages alike. The defaults are cliflag's, the same for every
driver of every language and csdfirbmc's own: `--jobs` 1, and
`--max-states` csdfirbmc's.

Each generated main parses its arguments with cliflag, which refuses an
option a driver does not take as Drivers says, and calls the driver:
`cmd/bmc` calls `bmc.Run` and prints the report; `cmd/anim` calls
`anim.Serve` over a transport of its standard streams, a message per
line; `cmd/wasm` calls it over a transport of a Web Worker's messages;
`cmd/judge` calls `judge.Serve` over a transport of its standard
streams. The differential test is no main of a model's module: it is a
command of this repository, `csdfdifftest`, driving two of these mains
(Differential test).

The library function is the capability; the main or the transport
around it is the driver's interface, which each driver chooses as
docs/GLUE_COMMANDS.md (Drivers) says: a main over the standard streams,
a Unix domain socket, HTTP or WebAssembly. Not every driver is a main
printing csdfirbmc's report: the animation answers the model protocol
below, over its standard streams or a Web Worker's messages. The
interface, not the library function, is the contract a driver of
another language implements.

**The animation** answers the model protocol, alike over both
transports:

```
{"id": N, "op": "hello"}  -> {"id": N, "driver": "animation", "identity", "runtime", "schema", "edges", "removed"}
{"id": N, "op": "initial"}                     -> {"id": N, "states": [STATE, ...]}
{"id": N, "op": "transitions", "state": STATE} -> {"id": N, "transitions": [LABELLED, ...]}
{"id": N, "op": "transitions", "state": STATE,
          "inputs": {CHANNEL: [[VALUE, ...], ...]}, "choices": {EDGE: [[VALUE, ...], ...]}}
                                               -> {"id": N, "transitions": [LABELLED, ...]}
{"id": N, "op": "inputs", "state": STATE, "channel": C} -> {"id": N, "tuples": [[VALUE, ...], ...]}
{"id": N, "op": "choose", "state": STATE, "edge": E}    -> {"id": N, "tuples": [[VALUE, ...], ...]}   (ChooserOf)
{"id": N, "op": "values", "type": T}           -> {"id": N, "values": [VALUE, ...]}
{"id": N, "op": "broken", "state": STATE}      -> {"id": N, "invariants": [NAME, ...]}
{"id": N, "op": "witness", "state": STATE}     -> {"id": N, "witness": TEXT}
{"id": N, "op": "cancel", "of": M}             -> M answers {"id": M, "error": "cancelled"}
```

`transitions` with neither `inputs` nor `choices` is asked with the
model's own sources: what csdfreplweb's "select" shows, the transitions
of the sample. With them it is asked with sources answering, of each
channel and edge named, the tuples given, and the model's own of the
others: what "detail" does, the values the user entered for the received
fields and for the values the step leaves open, whatever the sample, of
any value of their types. A state the user enters is asked as any other.
A bounded model checker narrows values to the sample; an animation does
not. `anim.Serve` builds that `Sources` itself, complete: an inputter
answering the user's table of a channel named and `m.Inputs` of any
other, and a chooser answering the user's table of an edge named and
`ChooserOf(m)` of any other, so the model is given no source missing.

A request that fails is answered `{"id": N, "error": MESSAGE}`;
`model.Remote` gives it back as an error of its message.
Each request
runs with a context (Go) or stop token (Python) that `cancel` ends.

The animation reads the label and the clauses of an edge of the diagram
it displays, by the edge's index: its reading of the diagram and the
model's IR list the edges in one order, which a test of the conformance
suite holds. csdf/animation/proto, the protocol of the sessions, is
unchanged.

**Where the built artifact is.** csdfrepl, csdfrepld and csdfreplcmd take
`-model CMD`, the command line of a built `cmd/anim`, which they start;
csdfreplweb takes `-model-worker DIR`, the directory of a built
`cmd/wasm` the user builds (with `GOOS=js GOARCH=wasm` for Go), its files
bundled into the page unread, its entry `worker.js`:

```console
$ csdfreplweb -model-worker model/wasm -prose ja=a.ja.puml a.puml > a.html
```

**A lint** of the state space takes `Core` and does not explore: the
product of the sizes of the values of the variables' types bounds the
states. A lint that explores is a driver of a traversal, a visitor and a
folder, as Drivers describes.

Rationale. Consistency: the REPL family, the page and a model of another
language are read through the same messages; the transport alone
differs. The sample is the checker's way of bounding a search, not a
part of the meaning, so an animation does not inherit it.
Maintainability: options are parsed in one place, and a driver is a
function of a model.

### Differential test

Two models of one diagram are tested against each other by a driver
combinator, the differential test: a driver of no language, which runs
two drivers of models, each a process of its own, and compares their
answers. Neither model need be a prover's: a model whose posts are
next-state functions (an enumerator) and a model whose posts are
predicates (a judge) are tested alike, whatever their languages. A
representation of a diagram (docs/REPRESENTATIONS.md) is tested against
another by emitting the model of each, as `csdfswitch -representation`
prints it.

A model is driven in the test by one of two drivers:

- an **enumerator** is the animation (Drivers, The animation): it gives
  the initial states, the input tuples of a channel at a state, and the
  transitions of a state with the sources it is given;
- a **judge** answers whether a state, a transition or an input tuple is
  a member of the model: of its initial states, of its relation of
  transitions, of the states an end edge leaves, of the tuples its input
  function admits at a state. It enumerates nothing, so a model whose
  types are infinite, a prover's among them, is a judge as written.
  Every enumerator has a judge as well: a transition `(s, e, s')` is a
  member when the transitions of s, with the sources holding the values
  of e and those s' gives the names the step leaves open, hold it. The
  emitted module of every language provides one (`cmd/judge`); a proof
  glue's module provides a judge alone.

The test has two modes, named by `--mode`:

- **eq**, an enumerator against an enumerator, two models of next-state
  functions: the initial states are equal, and at each state the left
  model reaches, the input tuples of each channel are equal, and the
  transitions are equal with the left model's sources given to both,
  the end edges' `✓` among them;
- **subset**, an enumerator against a judge, a model of next-state
  functions against a model of predicates: every initial state, every
  transition, every state an end edge leaves and every input tuple the
  enumerator gives at a state it reaches is a member by the judge.

Neither mode compares `Broken`: the invariants are of the checks data,
not of the diagram's clauses, and the model of csdfir holds no checks
(#665). Two models whose diagram differs but in its clauses share the
checks data.

Subset is soundness: what the enumerator does, the predicate allows,
`(e, x') ∈ post-func x ⟹ post e x x'` of each edge. Its converse is not
tested: a next-state function may choose some of the values a predicate
allows, as an implementation narrows a specification, and a predicate's
set may be infinite where the enumerator gives a list. So a finding of
a bounded model checker or an animation over the enumerator is a run of
the judge's model too, while a property proved of the judge's model is
not shown by the enumerator to be reachable. Judges are not tested
against each other: a judge enumerates nothing to compare.

The test explores the states the left model, an enumerator, reaches
breadth first (`--max-states`, `--jobs`, as cliflag gives them), asking
the right model of each, and stops at the first state where the two
disagree, reporting the initial state, transition or tuple only one
model has, and the trace to it, the edge of each named by its index. It
first refuses two models whose diagrams differ but for their clauses:
the signature (`bmcir.Signature`) and the edges, each its index,
source, target and event, are equal, the first that differs named.

Values cross in the wire form, as every message of the model protocol
does (Values, states and events across languages): the types a model's
state holds encode their values to it and decode them from it, which
the animation and the judge require of every model, a prover's among
them, and two values are equal when their wire forms are.

**The judge** answers over its standard streams, a message per line, a
batch of the test's at a time:

```
{"id": N, "op": "hello"}                                -> {"id": N, "driver": "judge", "identity", "runtime", "schema", "edges"}
{"id": N, "op": "initial", "state": STATE}              -> {"id": N, "member": BOOL}
{"id": N, "op": "transition", "state": STATE, "transition": LABELLED}
                                                        -> {"id": N, "member": BOOL}
{"id": N, "op": "end", "state": STATE}                  -> {"id": N, "member": BOOL}
{"id": N, "op": "inputs", "state": STATE, "channel": C, "tuple": [VALUE, ...]}
                                                        -> {"id": N, "member": BOOL}
```

A failed request is answered as the animation answers one. The
animation's `hello` answers `"driver": "animation"`; `csdfdifftest`
asks `hello` of both drivers first and refuses, with exit 2, a driver
whose `driver` is not the one its mode takes at that side. A main
refuses with exit 2 an option it does not take, as every main; it takes
none.

**A prover's judge.** A proof glue's `emit` writes the membership of
`Init`, `T` and `Ends` and of the input functions' sets as functions to
truth values its prover runs: Isabelle's exported to SML by its code
generator and run by Poly/ML or MLton, Lean's compiled. So the DEFS of a
proof glue define a type, a guard and a post as functions deciding
membership, from which the sets of docs/PROOF_MODEL.md are built, and a
main around them answers the judge's protocol. What a prover cannot
decide (a quantifier over an infinite type, a choice) is refused by
`emit`, naming it, as an unhandled shape is.

When the enumerator and the judge are of one language, the language
of a prover, soundness is a theorem rather than a test: the proof glue's
`obligation` states it, over every value rather than a sample
(docs/PROOF_MODEL.md, Obligations).

Rationale. Consistency: the test is a driver as any other, composed of
the drivers a model has already (the animation and the judge) rather
than a second interface of the model, and any two models are tested
alike, whatever language each is of. A prover gives a judge, the
membership its definitions decide, and no enumeration it would have
for the test alone. Maintainability: one combinator, written once,
outside every language's package. Functionality: a Python model of
predicates tests a Go model as Isabelle's does.

This replaces asking an evaluation glue of one clause at a time. Once
csdfirbmc's Python walk is replaced by Python's compiled `emit`, no tool
asks a glue to evaluate over the protocol: `guard`, `post`, `inputs`,
`decide`, `apply`, `ghosts`, `invariants` and `transform` have no user and
are removed; the static requests (`render`, `lift`, `boundaries`,
`checks`, `lint`, `lint_function`, `term`, `define` and `defs`)
remain.

### Models and drivers of a prover's language

Isabelle and Lean may one day check a model themselves. Nothing above
excludes it, in either of two ways:

- **A model over the protocol.** A model in Lean (compiled to native
  code), in Isabelle/ML, or exported by Isabelle's code generator to SML,
  OCaml, Haskell or Scala, is a program with a main answering the model
  protocol on its standard streams. Every driver of this repository reads
  it through `model.Remote`. Such a model gives every part of `Model`:
  `Identity` computed as `emit` computes it or unique to the model (The
  model), `Schema`, `Values`, `Inputs` and the rest, each a finite list,
  so a model of a prover's infinite types is a judge only (Differential
  test).
- **A driver of its own.** A driver written in Lean, OCaml, Haskell or
  SML is a driver as any other (Drivers in docs/GLUE_COMMANDS.md): the
  conformance suite holds of it. It provides:
  - the options of the bounded model checker, with the names, values and
    refusals csdf/bmc/cliflag gives them, exit 2 for one it does not take;
  - csdfirbmc's JSON report on standard output and its exit status;
  - the dump of csdf/bmc/dump, in its encoding, its `Identity` and
    `Runtime` warned of as here, and annexes written unread;
  - SIGINT and SIGTERM stopping it at the boundary of a batch with the
    report, and with `--checkpoint` the dump; where the language or its
    platform cannot catch a signal, `--checkpoint-every` alone, said in
    its usage.

What each language has of these libraries is in Appendix A.

For Isabelle the target is decided: code exported to SML, run by Poly/ML
or MLton behind the judge's main (Differential test, A prover's judge).
No driver of Isabelle is written now; one in SML, catching
signals by Poly/ML's `Signal.signal`, stays possible.

The encoding of a dump has a library in each of these languages
(MessagePack, Dumps and resumption).

Proofs are planned over the same state layout: a proof glue's `emit`
writes `Init` and the relation `T` over one generic state of the control
state, the variables and the ghosts, as `State` lays it out, and the
obligation tools state their theorems over it (docs/PROOF_MODEL.md).

### Dumps and resumption

The bounded model checker takes csdfirbmc's `--checkpoint FILE`,
`--checkpoint-every SECONDS` (60 by default) and `--resume FILE`, meaning
what they mean to csdfirbmc. On SIGINT or SIGTERM it stops at the next
boundary of a batch, leaves out the states being expanded, prints the
report of what it found (`"stopped_by"`), and with `--checkpoint` writes
its last dump; without `--checkpoint` it prints the report alone. It
writes a dump to a file beside FILE, then puts it in its place.

A batch is the next states of the breadth-first order, as many as the
traversal expands before it folds; where a batch ends depends on that
order alone, not on `--jobs`, so a run of a compiled model stopped with
`--jobs N` and taken up with `--jobs M` reports what a run not stopped
reports.

A dump is read and written by the public package csdf/bmc/dump
(`csdfbmc.dump` in Python):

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

- `Options` are the options that change the traversal (Options on
  resumption).
- `States` and `Steps` are the record of the traversal (`bfs.Record`);
  the visited states are rebuilt of it. `Frontier` is the states not yet
  expanded.
- `Folded` is the folder's answer so far: a folder has two further
  methods, `Save() ([]byte, error)` and `Restore([]byte) error`, which the
  driver calls when it writes and reads a dump.
- `Annex` is what `bmc.Options.Annex` gives when the dump is written, each
  function called once per dump; the driver writes it and reads none of
  it.
- `Runtime` is recorded when the dump is written, of the driver's
  process and, of a model read through `model.Remote`, of the model's
  process as its `hello` reports it. A dump of another runtime is taken
  up, with a warning on standard error naming the two: a runtime changes
  no option of the traversal.

A dump is MessagePack, alike in every language, as every language a
driver may be written in has a library of it (Appendix A); it runs no
code when read. A dump holds no float: a value that is one is held as
the bits of its IEEE 754 binary64 in an integer, as Lean's library
decodes no float. When the dump is implemented, its size and the time of
writing and reading a large walk are measured in Go and in Python, to
confirm the choice. A dump written by one
language's driver is refused by another's: its `Identity` names the glue.

**Options on resumption.** An option changing the traversal, what states
are met or in what order, must be as the dump records it: `--por` and
`--symmetry` as step 7 of docs/GLUE_COMMANDS.md adds them.
So must `--stats`, which changes no state met, but whose counts of the
walk before the dump hold only what was asked then. A dump with another, or of another `Identity`, is refused with exit 2,
naming which. Any other option may change: `--max-states` raised takes a
truncated walk further, lowered below the states met stops it at once,
truncated, since the bound decides where the traversal stops and not
what it meets; `--jobs`, `--checkpoint` and `--checkpoint-every` change
nothing of the result. A dump written on another runtime is warned of,
not refused.

**A model just in time.** Its answers go round the dump through the
generated main, not the driver:

1. With `--resume FILE`, the main reads FILE with `dump.Read` before it
   builds the model. Its annex `oracle` is the answers recorded, the
   `known` of `Memo`; its annex `llm` is the SHA-256 of the `CSDF_LLM`
   they were given by. `CSDF_LLM` itself is never written, as it may
   hold a key.
2. When that hash is not the hash of this run's `CSDF_LLM`, the recorded
   answers still win, and the main warns on standard error, saying how
   to ask again:

   ```
   csdfmodel: the dump's answers were given by another CSDF_LLM; they are
   kept; resume with --forget-answers to ask CSDF_LLM again
   ```

3. `--forget-answers`, an option of the main of a model just in time
   alone, which cliflag declares for it, makes `known` empty; the rest of
   the dump is taken up as it is.
4. The main gives `Memo` a `record` keeping the answers, and gives
   `bmc.Run` the dump read as `Resume` and `Annex` of two entries,
   `oracle`, the answers kept so far, and `llm`, the hash of `CSDF_LLM`.

The driver knows neither the oracle nor `CSDF_LLM`. A model just in time
may answer one key differently on two runs, so the case of `--jobs N`
and `--jobs M` below does not apply to it.

In Go the signals are those of `signal.NotifyContext` with
`os.Interrupt` and `syscall.SIGTERM`; on Windows only `os.Interrupt`
arrives. In Python they set the stop token. A Web Worker has no signal:
the page stops it, and the animation, whose session is its history,
writes no dump; `cancel` stops a long request.

The conformance suite (csdf/bmc/conformance) gains, per language:

| Case | Expected |
|---|---|
| a compiled model stopped with `--jobs N` and taken up with `--jobs M` (not of a model just in time) | the report of a run not stopped |
| stopped, taken up with `--max-states` raised | the report of a run not stopped with the raised bound |
| a dump taken up with another `--stats` | exit 2, naming `--stats` |
| a dump taken up on another runtime | a warning naming the two runtimes, then the report of a run not stopped |
| a dump taken up by a model of another `Identity`, another language's among them | exit 2, naming the identity |
| a model just in time taken up with `--forget-answers` | the oracle asked again of every key |
| a model's edges and the animation's reading of the diagram | the same edges in the same order |

Rationale. Consistency: the options and their meaning are csdfirbmc's,
and the encoding is the same in every language. A dump names its model,
so it is never taken up by another. Maintainability: the
driver writes the annex unread, so a just-in-time model's answers need
nothing of the driver; the bound is not recorded as a property of the
walk, so a user extends a walk without starting again.


Open questions
--------------

1. A spike, before a prover's judge is built: export one small
   diagram's membership of `Init`, `T` and `Ends` to SML (Differential
   test, A prover's judge), run it with Poly/ML or MLton behind the
   judge's main, and find which definitions of the proof model and
   DEFS need code equations; and compile the same of Lean.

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
  evaluation glue against `value` and `#eval`, and its mapping of values
  onto `val`, are replaced by the driver combinator `csdfdifftest`
  (Differential test).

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
8. The differential test: the judge of every emitted module and
   `csdfdifftest` in both modes, Go against Go first; a prover's judge
   after the spike (Open question 1); then the evaluation requests
   removed.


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


Appendix A. Libraries of a prover's language
--------------------------------------------

What each language has of these, as far as checked on 2026-12-07;
"unverified" marks an entry not confirmed against the library's own
documentation:

| Need | Lean 4 | Isabelle/ML, SML | OCaml | Haskell |
|---|---|---|---|---|
| JSON | `Lean.Json` in core | Isabelle's `JSON` of Pure, inside Isabelle only (unverified); SML/NJ Library JSON (unverified) | Yojson | aeson |
| MessagePack | ln-messagepack, third party, decoding of floats unsupported, not on Reservoir | ML-MessagePack (tkob/mlmsgpack), tested on MLton, MLKit, Poly/ML, SML# | msgpck | msgpack (Hackage) |
| Protocol Buffers | none found | none found | ocaml-protoc (unverified) | proto-lens (unverified) |
| gzip, for compressed JSON | none found | none found | camlzip, decompress (unverified) | zlib (unverified) |
| Signals | `Std.Internal.IO.Async.Signal` (internal, may change) | Poly/ML `Signal.signal` (SIGINT, SIGTERM; untested under `isabelle ML_process`); none in the Basis | `Sys.signal` (standard library) | `System.Posix.Signals` of `unix` (not on Windows) |
| Standard streams, processes | `IO.getStdin`, `IO.Process` | Basis `TextIO`; Isabelle/ML runs in Isabelle's process | standard library | `base`, `process` |
