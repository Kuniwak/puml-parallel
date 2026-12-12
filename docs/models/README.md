Model
=====

The model specification: what an emitted model is, its parts and what
they mean, how its values, states and events are encoded, the model
protocol, and its identity. A glue's `emit` writes a model
(docs/glues/README.md, Emitted models); a driver reads one
(docs/drivers/README.md). Neither depends on the other's implementation, only
on this specification.

`emit` writes only the model, never a main or a driver; each driver
provides its own entry point (docs/drivers/README.md, What a driver is).

Everything but Language bindings is language-neutral. A language binding
is this specification written as the types of one language; a model
emitted in that language conforms to its binding, and a driver of that
language depends on the binding alone.


Files in this directory
-----------------------

| Language | File |
|---|---|
| Go | go.md |
| Python | python.md |


The parts
---------

A model is the labelled transition system of a diagram, given as parts.
It has three groups of parts and an identity:

- **core**: what the diagram does: the layout of a state, the values of a
  type, where the diagram starts, and the steps out of a state;
- **checked**: what its checks data says of a state: the invariants it
  breaks, and the bound of a sample;
- **labels**: material a driver reports or reduces by, not part of the
  meaning, which observes events only.

Every model gives every part. A model that has nothing of a part gives it
empty (or "none", where the part says so) rather than leaving it out, so
a driver reads every part of every model and never asks whether a model
has one. A user of fewer parts depends on the smaller group: a lint of
the state space depends on core alone.

The signatures below are abstract: `State`, `Value`, `Edge` and the other
types are those of Values, states and events. Every part asked of a
state may be cancelled, and may fail (Errors).

### Core

| Part | Signature | Meaning |
|---|---|---|
| schema | `schema() → Schema` | the layout of a state and of the steps (Schema) |
| values | `values(type) → [Value]` | the values of a type of `TYPES`, the sample where `TYPES` gives one; `unbounded` of a type the model cannot enumerate |
| initial | `initial() → [State]` | the states the diagram starts in: the start edge's post applied and the ghosts at their initial values |
| inputs | `inputs(state, channel) → [[Value]]` | the tuples of values of the fields an event on the channel receives at the state, in the order of the fields, each once, as the input functions answer them; `unbounded` of a set the model cannot enumerate |
| labelled transitions | `labelled_transitions(state, sources) → [Labelled]` | the transitioner: the steps out of the state, τ and ✓ among them, each with the index of its edge |

**Sources.** Every value of a step not fixed by the state comes from the
sources the transitioner is given:

- an **inputter**, `(state, channel) → [[Value]]`, gives the values of
  the received fields;
- a **chooser**, `(state, edge) → [[Value]]`, gives the values of the
  names the edge leaves to choice: the fields it sends that no clause
  fixes and the variables its post leaves open, in the order of
  `Schema.chosen[edge]`.

The guard and the post decide whether a step is taken with the values
given; the model refuses no value for being outside a sample. Sources are
complete: no part takes a missing source to mean the model's own.

Three things are derived of core, not parts, so a model cannot answer
them otherwise than its parts say:

- a model's **own chooser** answers, at an edge, the product of `values`
  of the types of the edge's chosen names, in their order;
- a model's **own sources** are its `inputs` and its own chooser;
- its **transitions** at a state are its labelled transitions with its
  own sources, without their edges.

An edge receiving fields contributes a step for each tuple of their
values the inputter gives, the steps of all tuples flattened into one
answer. After ✓ a state has no step and is not a deadlock; a deadlock is
a state with no τ step, no ✓ step and no other step.

### Checked

| Part | Signature | Meaning |
|---|---|---|
| broken | `broken(state) → [name]` | the names of the invariants of the checks data broken at the state, in order; none of checks data giving none |
| witness | `witness(state) → text` | for a state with no step, the first step a value of a received field outside the inputter's sample enables, as taken; empty when none does, as of a model with no sample. A driver tells a sample's bound from a deadlock by it |

The environment is fixed when the model is emitted, every function of it
given in DEFS or in the checks' `ENVIRONMENT`, so no part gives it and no
option of a driver changes what the model is.

### Labels

| Part | Signature | Meaning |
|---|---|---|
| edges | `edges() → [Edge]` | the edges of the diagram's IR, by index (Edges) |
| removed | `removed() → {pass: [variable]}` | the variables each pass over the diagram removed from it, by the pass's name (`csdfirbmcshrink -cone`), which a report says; none of a diagram no pass changed |
| independent | `independent() → Independence` | the maps whose instances move independently in each control state, each with the edges that move one and the received field naming the instance, as `csdfirbmcshrink -por` annotates the diagram; none of a diagram it did not annotate |
| symmetric | `symmetric() → (State → State) or none` | the representative of the renamings of a state by the IDs of the types `SYMMETRIC` declares, as `csdfirbmcshrink -symmetry` annotates the diagram; none of a diagram it did not annotate. The declaration is the user's assertion, which the pass annotates without judging; a wrong one makes a reduction by it unsound, and `csdflint -checks` judges it. The model carries only the annotation |
| counting | `counting() → (Model, () → [edge statistics]) or none` | the model counting what each edge takes as it is asked (each tuple of the fields tried and offered to the guard, the conjuncts of the guard evaluated, the guard held, each valuation after the step checked, what ranged over its type), and what it counted; none of a model counting nothing |
| leaves | `leaves() → ((state, edge, received) → [Conjunct]) or none` | the evaluation of the guard of an edge out of a state, taken or not, of the given values of its received fields (Leaves); none of a model giving none |

What a display shows of an edge, its label and its clauses, is not a
part: a driver showing it reads it of the diagram, by the edge's index.

### Identity

`identity() → text` names what the model is made of, so that what a
driver records of a model (a dump) is taken up only by that model.

A model emitted by a glue of this repository gives the SHA-256 that
`emit` computes of what the source is made of alone: the diagram's IR,
the checks data, every file of the DEFS, the glue's name and version and
the version of `emit`. It is a constant of the model. The runtime the
model runs on is not part of it. Since it names the glue, the model of
one language never has the identity of another's.

A model not emitted by a glue of this repository, of Lean or of an
Isabelle export, gives an identity that need only be unique to its model
(differ when its inputs differ), not one any other implementation can
compute: an identity is compared only with one the same model wrote, so
no canonical form of the inputs is needed.

### Concurrency and order

Each part answers a list in a language for bounded model checking, its
order the order of exploration, and a set in a language for proof, which
may be infinite. Every part answers alike when asked concurrently, as a
driver asks it of the states it expands at once.

Rationale. Consistency: the bounded model checker, the animation, the
differential test and the lints read one model, so they agree on what a
diagram does. Maintainability: one transitioner, the sources of its
values a parameter rather than a second transitioner, one mechanism for
an animation entering values freely and for the differential test
sharing one model's values with another; each user depends on the parts
it reads. The values of a type are a part, not a table of the process.
Every model gives every part, so no driver refuses a model for lacking
one.


Values, states and events
-------------------------

This is the normative encoding: wherever a value, a state or an event
leaves the process (the model protocol, a dump, a report), it is written
so, and every binding reads and writes it alike. Inside, a model may use
typed code of its own.

**Values.** A value is JSON:

| Value | Encoding |
|---|---|
| null | `null` |
| a truth value | `true`, `false` |
| an integer, of any size | a JSON number with no point and no exponent: `1`, `-123456789012345678901234567890` |
| a float | a JSON number with a point or an exponent, the shortest that reads back to the same binary64: `1.0`, `0.5`, `1e+16` |
| a string | a JSON string of UTF-8, escaped only where JSON must escape (not `<`, `>` and `&`) |
| a tuple | `{"tuple": [VALUE, ...]}` |
| a set | `{"set": [VALUE, ...]}`, its elements in the order the set was built |
| a map | `{"map": [[KEY, VALUE], ...]}`, its entries in the order the map was built |
| an instance of a promoted family | `{"instance": {"fields": [[NAME, VALUE], ...], "at": [VIEW, ...], "views": [VIEW, ...]}}`, its fields, the views it is at and every view of its family, `at` and `views` each sorted (docs/PROMOTION.md, Observations) |

A number with a point or an exponent is read as a float, any other as an
integer. A string that is not UTF-8 is no value and is refused.

**States.** A state is the sequence of its control state (a string), its
variables and its ghosts, in the order of the schema.

**Events.** An event is written as csdfirbmc's report writes it: the
channel alone of no field, and otherwise each field with its value,
`channel(f=v, ...)`; `τ` and `✓` are events. A labelled transition is

```
{"edge": INDEX, "event": EVENT, "values": [VALUE, ...], "next": STATE}
```

`values` the values of the fields of its event in the order of the
edge's fields, none for ✓, `edge` -1 for ✓.

**Schema.** The schema of a model is

- its control states;
- per control state, its variables in declaration order, each with the
  name of its type in `TYPES` (empty when none);
- its ghosts, in the order of the checks data;
- its channels with their fields;
- `chosen`: per edge index, the names a step of the edge leaves to
  choice, with their types, in the order a chooser gives their values.
  An edge in next-state-function mode leaves no variable open, so its
  `chosen` holds only the received fields no input function gives.

**Edges.** An edge is named by its **index**, its place among the edges
of the diagram's IR; diagrams have no IDs of edges. An edge gives the
control state it leaves; the truth structures of the conjuncts of its
guard, in order; its channel and the fields of its event, in order, each
sent or received; whether it is a self-loop; the names its guard and
post read or write; the variables of its target its step may change; the
ghosts its event updates; and where it was drawn, a file and a line,
those of its local edge for an edge read from an `!include`.

**Leaves.** The evaluation of a guard is one conjunct per conjunct of
the guard, in order, each of a status:

- `not-evaluated`, as after a false one: its leaves are of no value;
- `failed`, as one reading what is missing fails the guard false: of no
  value of its leaves;
- `evaluated`: a truth value per leaf of its truth structure, as the
  `boundaries` request answers it (docs/glues/README.md, Boundaries),
  none of a leaf the guard does not evaluate, as `||` and `&&`
  short-circuit.

A reader refuses any other shape. An edge not out of the state is an
error.


Errors
------

A part fails with an error of one of four kinds, told apart by every
binding and by the model protocol, which names the kind as the `code` of
its answer. This list is the one list of the codes:

- **cancelled**: the caller gave up the request (the protocol's
  `cancel`, a signal): the part stops and answers no result;
- **unbounded**: `values` or `inputs` of a set the model cannot
  enumerate, as a proof model's of an infinite type or of a set given by
  a predicate;
- **precondition**: a breach of a next-state function's precondition
  (Preconditions);
- **failed**: any other failure, described by its message alone.

### Preconditions

The hints of a next-state function, `CSDF-HINT-UNCHANGED`,
`CSDF-HINT-COPIES` and `CSDF-HINT-READS`, are checked on every call, and
so, until S3′, is each record returned holding exactly the out keys k1 …
kn; from S3′ a post returns states of a type generated from the diagram,
and a missing or extra variable is a static type error where the glue's
types state it (docs/NEXT_STATE_FUNCTIONS.md, Next-state functions, Its
types). A breach stops the check: it is not a result dropped, nor a
transition not taken. The transitioner answers it as a precondition
error naming the edge's index, the hint broken (`keys` when a record's
keys differ), the key concerned (empty when none) and the state before
the step. A driver reports it as such, its edge's line, hint, key and
state named, apart from a cancellation.


The model protocol
------------------

The model protocol is the model's own wire interface: a model of another
process, worker or language is asked its parts by it, and a driver reads
such a model as any other. It is JSON messages, one per line over a
stream or one per message of a worker, each request carrying an `id`
its answer repeats:

```
{"id": N, "op": "hello"}  -> {"id": N, "identity", "runtime", "schema", "edges", "removed"}
{"id": N, "op": "initial"}                     -> {"id": N, "states": [STATE, ...]}
{"id": N, "op": "transitions", "state": STATE} -> {"id": N, "transitions": [LABELLED, ...]}
{"id": N, "op": "transitions", "state": STATE,
          "inputs": {CHANNEL: [[VALUE, ...], ...]}, "choices": {EDGE: [[VALUE, ...], ...]}}
                                               -> {"id": N, "transitions": [LABELLED, ...]}
{"id": N, "op": "inputs", "state": STATE, "channel": C} -> {"id": N, "tuples": [[VALUE, ...], ...]}
{"id": N, "op": "choose", "state": STATE, "edge": E}    -> {"id": N, "tuples": [[VALUE, ...], ...]}
{"id": N, "op": "values", "type": T}           -> {"id": N, "values": [VALUE, ...]}
{"id": N, "op": "broken", "state": STATE}      -> {"id": N, "invariants": [NAME, ...]}
{"id": N, "op": "witness", "state": STATE}     -> {"id": N, "witness": TEXT}
{"id": N, "op": "cancel", "of": M}             -> M answers {"id": M, "error": "cancelled", "code": "cancelled"}
```

Values, states and labelled transitions are encoded as Values, states
and events says. `runtime` names what the model runs on, which a dump
records apart from the identity. `choose` answers the model's own
chooser.

`transitions` with neither `inputs` nor `choices` is asked with the
model's own sources. With them it is asked with sources answering, of
each channel and edge named, the tuples given, and the model's own of
the others, so the model is given no source missing.

A request that fails is answered

```
{"id": N, "error": MESSAGE, "code": "failed"}
{"id": N, "error": MESSAGE, "code": "unbounded"}
{"id": N, "error": "cancelled", "code": "cancelled"}
{"id": N, "error": MESSAGE, "code": "precondition", "edge": INDEX, "hint": HINT, "key": KEY, "state": STATE}
```

its `code` the kind of its error (Errors). Each request runs until it is
answered or `cancel` names it.

**A remote model.** Each binding provides a model whose parts are asked
of a process or worker answering the model protocol over a transport,
a pair of receiving and sending a message. Its transitioner sends the
sources it is given as tables, and decides nothing of them: the
inputter's of each channel of the schema with received fields, the
chooser's of each edge with chosen names, both asked at the state. It
gives each error back as the kind its `code` names. Asking and sending
these tables at every state is slow beside a model in process; it is
accepted, as a remote model serves the differential test and a model of
another language, not the speed of a search. So a model of a language
this repository has no driver of, a proof model exported by Isabelle
among them, is read by every driver here.

Rationale. Consistency: the REPL family, a page and a model of another
language are read through the same messages; the transport alone
differs.


The oracle
----------

A model compiled ahead of time is constructed of nothing; a model of
natural language evaluated just in time is constructed of an oracle, the
function its guards and posts are asked through:
`oracle(prompt, schema) → answer`, cancellable as a part is.

The prompt is the clause's text with the values of its holes; the schema
is `{"type": "boolean"}` of a guard, and of a post the object of the
variables it writes, by their types. The key of a question is the
canonical JSON of the array `[prompt, schema]` in UTF-8, the keys of
every object sorted by code point, no white space, numbers as the
shortest form reading back to the same value (RFC 8785); every binding
writes the same bytes of it.

The model asks the oracle and reads its answer; it keeps nothing and
checks nothing. Two decorators of an oracle do, each an oracle again:

- **validate** refuses an answer the schema does not admit, as an error
  of the call;
- **memo**, of known answers by key and a record function, answers a key
  it has an answer of, from the known or from an earlier call, without
  calling the oracle, and gives each new answer to the record function.

Both are safe for concurrent use, as the parts of a model are: memo asks
the oracle at most once for a key asked at once by several callers, and
records once per key.

Whoever constructs a model just in time, a driver's entry point, builds
the oracle of `CSDF_LLM`, a command line answering one request per line,
wraps it as memo(validate(oracle), known, record), and gives it to the
model's constructor; the drivers themselves know the model alone. In a
Web Worker the innermost oracle posts `{"op": "llm", ...}` to the page
and waits for its answer.


Models of a prover's language
-----------------------------

A model in Lean (compiled to native code), in Isabelle/ML, or exported by
Isabelle's code generator to SML, OCaml, Haskell or Scala, is a program
answering the model protocol on its standard streams. Every driver reads
it as a remote model. Such a model gives every part: an identity
computed as `emit` computes it or unique to the model (Identity),
schema, `values` and `inputs` (or `unbounded`), and the rest.

Proofs are over the same state layout: a proof glue's `emit` writes
`Init` and the relation `T` over one generic state of the control state,
the variables and the ghosts, as States lays it out, and the obligation
tools state their theorems over it (docs/PROOF_MODEL.md).


Language bindings
-----------------

A binding writes the parts as the language's types; a part asked
concurrently and cancelled is written as the language does each. An
emitted model of the language implements the binding's model and is
constructed by its package's constructor; the language notes say what
of a binding is implemented today (docs/models/go.md,
docs/models/python.md).

### Go

The package csdf/bmc/model. Every part takes a `context.Context`, which
cancels it; a value is `*value.Value` (csdf/bmc/value, which reads and
writes the encoding of Values by `value.FromWire` and `value.ToWire`); a
state is `model.State`, whose `Key` is its sequence. `unbounded` is
`model.ErrUnbounded` and a precondition error is
`*model.PreconditionError`.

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
// enumerate.
var ErrUnbounded = errors.New("unbounded")

// Transitions are the pairs of LabelledTransitions of m's own sources,
// without their edges.
func Transitions(ctx context.Context, m Core, s State) ([]Transition, error)

type PreconditionError struct {
	Edge  int    // the edge's index
	Hint  string // the hint broken, or "keys" when a record's keys differ
	Key   string // the key concerned, "" when none
	State State  // the state before the step
}

// A remote model, over a transport answering the model protocol.
type Receive func(ctx context.Context) ([]byte, error)
type Send func(ctx context.Context, msg []byte) error
type Transport struct { Receive Receive; Send Send }
func Remote(t Transport) Model
```

A leaf's evaluation is `guardtree.Conjunct` (csdf/guardtree), its status
`NotEvaluated`, `Failed` or `Evaluated`. An edge's place of drawing is
`core.Edge.Drawn`.

The package an emit writes is constructed by its `New`, and the oracle is
csdf/bmc/oracle, which imports nothing of this repository:

```go
func New() (model.Model, error)                  // ahead of time
func New(ask oracle.Oracle) (model.Model, error) // just in time

package oracle // csdf/bmc/oracle
type Oracle func(ctx context.Context, prompt string, schema json.RawMessage) (json.RawMessage, error)
type Key string // the canonical JSON of [prompt, schema]

func KeyOf(prompt string, schema json.RawMessage) Key
func Validate(o Oracle) Oracle
func Memo(o Oracle, known map[Key]json.RawMessage, record func(Key, json.RawMessage)) Oracle
```

### Python

The package `csdfbmc.model`. It declares the same parts as `Protocol`s,
in snake case. Where Go takes a context, Python takes a stop token, a
`Callable[[], bool]` answering whether the caller has given up, as its
first argument, `initial` included; a part asked with a token that
answers true stops and raises `Stopped`. `unbounded` is `Unbounded` and a
precondition error is `PreconditionError`.

```python
# csdfbmc.model
def chooser_of(m: Model) -> Chooser: ...
def own(m: Model) -> Sources: ...
class Unbounded(Exception): ...
class Stopped(Exception): ...

@dataclass(frozen=True)
class PreconditionError(Exception):
    edge: int
    hint: str
    key: str
    state: State

Receive = Callable[[Callable[[], bool]], bytes]        # stop -> message
Send = Callable[[Callable[[], bool], bytes], None]     # stop, message
@dataclass(frozen=True)
class Transport:
    receive: Receive
    send: Send
def remote(t: Transport) -> Model: ...
```

```python
# csdfbmc.oracle
Oracle = Callable[[Callable[[], bool], str, dict], Any]  # stop, prompt, schema -> answer
Key = str  # the canonical JSON of [prompt, schema]

def key_of(prompt: str, schema: dict) -> Key: ...
def validate(o: Oracle) -> Oracle: ...
def memo(o: Oracle, known: dict[Key, Any], record: Callable[[Key, Any], None]) -> Oracle: ...
```
