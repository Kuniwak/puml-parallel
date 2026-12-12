Model
=====


The parts
---------

### The model

A model has three groups of parts, each an interface of its own; `Model`
is the three and the identity. Every emitted model implements `Model`,
so no driver asks whether a model has a part (Emitted models).


`LabelledTransitions` is the only transitioner. Every value of a step not
fixed by the state comes from the sources it is given: the values of a
received field from the inputter, those of a sent field no clause fixes
and of a variable the post leaves open from the chooser. A bounded model
checker gives the model's own (`Own(m)`): its inputter answers the input
functions' sample, its chooser (`ChooserOf`) the product of `Values` of
the names' types; the chooser is not a part, so a model cannot choose
otherwise than its values say. An animation gives sources of the values its user entered
(Drivers, The animation); the differential test gives one model's to
another (Differential test). The guard and the post decide whether a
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

Rationale. Consistency: the bounded model checker, the animation, the
differential test and the lints read one model, so they agree on what a
diagram does. Maintainability: one transitioner, the sources of its
values a parameter rather than a second transitioner, one mechanism for
the animation and the differential test; each user depends on the parts
it reads. The values of a type are a part, not a table of the process.

The model is the labelled transition system of the diagram, given as
three parts:

- **initial states**: the states the diagram starts in, the start edge's
  post applied and the ghosts at their initial values;
- **the transitioner**: given a state, the pairs of an event and the
  state after it, τ and ✓ among the events; an edge receiving fields
  contributes a pair for each tuple of their values the inputter gives,
  the pairs of all tuples flattened into one answer, and an event
  carries the values of the fields the model chooses (`!x`);
- **the inputter**: given a state and a channel, the tuples of values of
  the fields it receives, as the input functions of today answer them.

A state shows its control state, its variables and its ghosts, which the
report prints. After ✓ a state has no pair and is not a deadlock; a
deadlock is a state with no τ pair, no ✓ pair and no other pair.

Each part answers a list in a language for bounded model checking, its
order the order of exploration, and a set in a language for proof, which
may be infinite. Every part, each further part included, answers alike
when asked from several threads at once, as a driver asks it of the
states it expands at once. Further parts follow; a model that has nothing of one
gives it empty rather than leaving it out, so a driver reads every part
of every model and never asks whether a model has one:

- **the state space**: the type of the states, for a language that
  declares it;
  From docs/COMPILED_MODEL.md the state space is a part of every model,
  whatever its language: the schema of the states and the values of
  each type (`Schema`, `Values`).
- **the alphabet**: the events the model may engage in, by channel and
  fields, the channels it names those the inputter is asked of;
- **edge labels**: the edge of the diagram's IR each pair of the
  transitioner comes from, by its index, with each edge's variables read
  and written, its ghost updates and
  whether it is a self-loop, and the symmetric types and their
  permutation of a state, the material from which the driver decides
  partial-order reduction, symmetry and the statistics of edges, and
  from which a witness search, selecting the transitions of an edge,
  tells the edges apart. The semantics observes events only, so this part
  is material for the driver, not a part of the meaning;
- **invariants**: predicates over a state, from the checks data and DEFS;
  none broken of checks data giving none;
- **beyond the sample**: for a stuck state, whether an edge or ✓ is
  enabled by a value of a received field outside the inputter's sample,
  from which the driver tells a sample's bound from a deadlock; none
  enabled of a model with no sample;
- **removed**: the variables each pass over the diagram removed from it,
  by the pass's name, which the report says; none of a diagram no pass
  changed.
- **independent**: the maps whose instances move independently in each
  control state, as the pass `csdfirbmcshrink -por` annotates the diagram, which a
  driver's `--por` reduces by; none of a diagram it did not annotate.
- **symmetric**: the representative of the renamings of a state, by the
  symmetry the pass `csdfirbmcshrink -symmetry` annotates the diagram with, which a
  driver's `--symmetry` stores a state by; none of a diagram it did not
  annotate. The annotation is the declaration of `SYMMETRIC` as written,
  unjudged: a wrong one makes `--symmetry` unsound, and `csdflint
  -checks` judges it (step 7).


Values, states and events
-------------------------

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


Preconditions
-------------

**Preconditions.** The hints of a next-state function,
`CSDF-HINT-UNCHANGED`, `CSDF-HINT-COPIES` and `CSDF-HINT-READS`, are
checked on every call, and so, until S3′, is each record returned
holding exactly the out keys k1 … kn; from S3′ a post returns states of
a type generated from the diagram, and a missing or extra variable is a
static type error where the glue's types state it
(docs/NEXT_STATE_FUNCTIONS.md, Next-state functions, Its types). A breach stops the check: it is not a result
dropped, nor a transition not taken. `LabelledTransitions` returns it as
the typed error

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


The model protocol
------------------

**A model of another language.** `model.Remote(t Transport) model.Model`
is a model whose parts are asked of a process or worker answering the
model protocol (Drivers, The animation) over t. `LabelledTransitions`
sends the sources it is given as tables, and decides nothing of them: the
inputter's of each channel of the schema with received fields, the
chooser's of each edge with chosen names, both asked at the state.
Asking and sending these tables at every state is slow beside a model in
process; it is accepted, as a remote model serves the differential test
and a model of another language, not the speed of a search. So a model
of a language this repository has no driver of, a proof model exported
by Isabelle among them, is read by every driver here. `hello` of a
remote model reports its runtime, which `Remote` gives a dump (Dumps and
resumption).

```
{"id": N, "op": "hello"}  -> {"id": N, "identity", "runtime", "schema", "edges", "removed"}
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

A request that fails is answered `{"id": N, "error": MESSAGE}`, with
`"code": "unbounded"` when the part answered `ErrUnbounded` (Python:
`Unbounded`); `model.Remote` gives that answer back as `ErrUnbounded`
(`Unbounded`), any other as an error of its message.
Each request
runs with a context (Go) or stop token (Python) that `cancel` ends.


The oracle
----------

### Constructors and the oracle

A model compiled ahead of time takes nothing; a model of natural language
evaluated just in time takes an oracle, the function its guards and posts
are asked through:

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


Models of a prover's language
-----------------------------

### Models and drivers of a prover's language

Isabelle and Lean may one day check a model themselves. Nothing above
excludes it, in either of two ways:

- **A model over the protocol.** A model in Lean (compiled to native
  code), in Isabelle/ML, or exported by Isabelle's code generator to SML,
  OCaml, Haskell or Scala, is a program with a main answering the model
  protocol on its standard streams. Every driver of this repository reads
  it through `model.Remote`; the differential test does so already. Such
  a model gives every part of `Model`: `Identity` computed as `emit`
  computes it or unique to the model (The model), `Schema`, `Values` and
  `Inputs` (or `ErrUnbounded`, Differential test), and the rest.
Proofs are planned over the same state layout: a proof glue's `emit`
writes `Init` and the relation `T` over one generic state of the control
state, the variables and the ghosts, as `State` lays it out, and the
obligation tools state their theorems over it (docs/PROOF_MODEL.md).


Language bindings
-----------------

### Go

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

// ErrUnbounded is what Inputs or Values answers of a set it cannot
// enumerate, a proof model's (Differential test).
var ErrUnbounded = errors.New("unbounded")

// Transitions are the pairs of LabelledTransitions of m's own sources,
// without their edges.
func Transitions(ctx context.Context, m Core, s State) ([]Transition, error)
```
```go
type Receive func(ctx context.Context) ([]byte, error)
type Send func(ctx context.Context, msg []byte) error
type Transport struct { Receive Receive; Send Send } // csdf/bmc/model
func Remote(t Transport) Model
```

```go
type PreconditionError struct { // csdf/bmc/model
	Edge  int    // the edge's index
	Hint  string // the hint broken, or "keys" when a record's keys differ
	Key   string // the key concerned, "" when none
	State State  // the state before the step
}
```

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


### Python

Python's `csdfbmc.model` declares the same parts as `Protocol`s, in snake
case. Where Go takes a context, Python takes a stop token, a
`Callable[[], bool]` answering whether the caller has given up, as its
first argument, `initial` included; a part asked with a token that
answers true stops and raises `Stopped`. So `cancel` and a signal stop a
part alike in both languages.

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
class Unbounded(Exception): ...                         # ErrUnbounded
```

```python
@dataclass(frozen=True)
class PreconditionError(Exception):  # csdfbmc.model
    edge: int
    hint: str
    key: str
    state: State
```

```python
# csdfbmc.oracle
Oracle = Callable[[Callable[[], bool], str, dict], Any]  # stop, prompt, schema -> answer
Key = str  # the canonical JSON of [prompt, schema]

def key_of(prompt: str, schema: dict) -> Key: ...
def validate(o: Oracle) -> Oracle: ...
def memo(o: Oracle, known: dict[Key, Any], record: Callable[[Key, Any], None]) -> Oracle: ...
```
