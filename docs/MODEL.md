Model
=====

The model specification: what an emitted model is, its parts, what they
mean and which errors each gives, and its identity. A glue's `emit`
writes a model (docs/GLUE_PROTOCOL.md, Emitted models); a driver reads
one (docs/DRIVERS.md). Neither depends on the other's
implementation, only on this specification. A model has no wire
protocol of its own.

`emit` writes only the model, never a main or a driver; each driver
provides its own entry point (docs/DRIVERS.md, What a driver is).

This specification is language-neutral. Each language's binding writes
it as the types of that language: it provides the parts, and the
operations on values the drivers require (Values, states and events). A
model emitted in a language conforms to its binding, and a driver of
that language depends on the binding alone.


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

The signatures below are abstract; Values, states and events says what
their types are. Each part says the errors it gives. Every part asked of
a state may also be **cancelled** by its caller: it then stops and
answers no result. A failure no part names is an error described by its
message alone.

### Core

| Part | Signature | Meaning | Errors |
|---|---|---|---|
| schema | `schema() → Schema` | the layout of a state and of the steps (Schema) | none |
| values | `values(type) → [Value]` | the values of a type of `TYPES`, the sample where `TYPES` gives one | **unbounded**, of a type the model cannot enumerate, as a proof model's infinite type |
| initial | `initial() → [State]` | the initializer: the states the diagram starts in, the start edge's post applied and the ghosts at their initial values | **precondition**, of the start edge's post (Preconditions) |
| inputs | `inputs(state, channel) → [Value]` | the input function: the values an event on the channel receives at the state, each once; an event carries at most one value | **unbounded**, of a set the model cannot enumerate, as one a proof model gives by a predicate |
| labelled transitions | `labelled_transitions(state, sources) → [Labelled]` | the transitioner: the steps out of the state, τ and ✓ among them, each with the index of its edge | **precondition** (Preconditions); and what its sources give |

**Sources.** Every value of a step not fixed by the state comes from the
sources the transitioner is given:

- an **inputter**, `(state, channel) → [Value]`, gives the values of the
  received value;
- a **chooser**, `(state, edge) → [[Value]]`, gives the tuples of values
  of the names the edge leaves to choice: the value it sends when no
  clause fixes it and the variables its post leaves open, in the order of
  `Schema.chosen[edge]`.

The guard and the post decide whether a step is taken with the values
given; the model refuses no value for being outside a sample. Sources are
complete: no part takes a missing source to mean the model's own. An
error of a source is the transitioner's error.

Three things are derived of core, not parts, so a model cannot answer
them otherwise than its parts say:

- a model's **own chooser** answers, at an edge, the product of `values`
  of the types of the edge's chosen names, in their order, and gives
  `values`' errors;
- a model's **own sources** are its `inputs` and its own chooser;
- its **transitions** at a state are its labelled transitions with its
  own sources, without their edges.

An edge receiving a value contributes a step for each value the inputter
gives, the steps of all values flattened into one answer. After ✓ a
state has no step and is not a deadlock; a deadlock is a state with no τ
step, no ✓ step and no other step.

### Preconditions

The hints of a next-state function, `CSDF-HINT-UNCHANGED`,
`CSDF-HINT-COPIES` and `CSDF-HINT-READS`, are checked on every call, and
so is each record returned holding exactly the out keys k1 … kn. A breach stops the check: it is not a result dropped, nor a
transition not taken. The part answers it as a precondition error naming
the edge's index, the hint broken (`keys` when a record's keys differ),
the key concerned (empty when none) and the state before the step.

### Checked

| Part | Signature | Meaning | Errors |
|---|---|---|---|
| broken | `broken(state) → [name]` | the names of the invariants of the checks data broken at the state, in order; none of checks data giving none | none |
| witness | `witness(state) → text` | for a state with no step, the first step a value received outside the inputter's sample enables, as taken; empty when none does, as of a model with no sample. A driver tells a sample's bound from a deadlock by it | none |

The environment is fixed when the model is emitted, every function of it
given in DEFS or in the checks' `ENVIRONMENT`, so no part gives it and no
option of a driver changes what the model is.

### Labels

| Part | Signature | Meaning | Errors |
|---|---|---|---|
| edges | `edges() → [Edge]` | the edges of the diagram's IR, by index (Edges) | none |
| removed | `removed() → {pass: [variable]}` | the variables each pass over the diagram removed from it, by the pass's name (`csdfirbmcshrink -cone`), which a report says; none of a diagram no pass changed | none |
| independent | `independent() → Independence` | the maps whose instances move independently in each control state, each with the edges that move one and the received value naming the instance, as `csdfirbmcshrink -por` annotates the diagram; none of a diagram it did not annotate | none |
| symmetric | `symmetric() → (State → State) or none` | the representative of the renamings of a state by the IDs of the types `SYMMETRIC` declares, as `csdfirbmcshrink -symmetry` annotates the diagram; none of a diagram it did not annotate. The declaration is the user's assertion, which the pass annotates without judging; a wrong one makes a reduction by it unsound, and `csdflint -checks` judges it. The model carries only the annotation | refuses a declaration it cannot rename by, when asked |
| counting | `counting() → (Model, () → [edge statistics]) or none` | the model counting what each edge takes as it is asked (each value tried and offered to the guard, the conjuncts of the guard evaluated, the guard held, each valuation after the step checked, what ranged over its type), and what it counted; none of a model counting nothing | none |
| leaves | `leaves() → ((state, edge, received) → [Conjunct]) or none` | the evaluation of the guard of an edge out of a state, taken or not, of the given received value, none when the edge receives none (Leaves); none of a model giving none | an edge not out of the state |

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

Rationale. Consistency: every driver and lint reads one model, so they
agree on what a diagram does. Maintainability: one transitioner, the
sources of its values a parameter rather than a second transitioner, so
values entered freely or shared with another model need no other
mechanism; each user depends on the parts it reads. The values of a type are a part, not a table of the process.
Every model gives every part, so no driver refuses a model for lacking
one. Each part names its own errors, so a driver reads what a part may
answer beside the part.


Values, states and events
-------------------------

**Values.** A value is opaque to this specification. A model may
represent it as it likes: as a type the DEFS define, a type of its
language, or a type built into CSDF. A language binding provides the
operations on values a driver needs; each driver's record says which it
needs (docs/DRIVERS.md, Documenting a driver), among them
equality and hashing, writing a value as a literal of the glue's
language, and reading such a literal back.

**States.** A state is the sequence of its control state, its variables
and its ghosts, in the order of the schema.

**Events and labelled transitions.** An event is τ, ✓, or a channel with
at most one value. A labelled transition is the index of its
edge (none for ✓), its event, and the state after it.

**Schema.** The schema of a model is

- its control states;
- per control state, its variables in declaration order, each with the
  name of its type in `TYPES` (empty when none);
- its ghosts, in the order of the checks data;
- its channels, each with whether its event carries a value;
- `chosen`: per edge index, the names a step of the edge leaves to
  choice, with their types, in the order a chooser gives their values.
  An edge in next-state-function mode leaves no variable open, so its
  `chosen` holds only a received value no input function gives.

**Edges.** An edge is named by its **index**, its place among the edges
of the diagram's IR; diagrams have no IDs of edges. An edge gives the
control state it leaves; the truth structures of the conjuncts of its
guard, in order; its channel and whether its event sends, receives or
carries no value; whether it is a self-loop; the names its guard and
post read or write; the variables of its target its step may change; the
ghosts its event updates; and where it was drawn, a file and a line,
those of its local edge for an edge read from an `!include`.

**Leaves.** The evaluation of a guard is one conjunct per conjunct of
the guard, in order, each of a status:

- `not-evaluated`, as after a false one: its leaves are of no value;
- `failed`, as one reading what is missing fails the guard false: of no
  value of its leaves;
- `evaluated`: a truth value per leaf of its truth structure, as the
  `boundaries` request answers it (docs/GLUE_PROTOCOL.md, Boundaries),
  none of a leaf the guard does not evaluate, as `||` and `&&`
  short-circuit.

A reader refuses any other shape.


The oracle
----------

A model compiled ahead of time is constructed of nothing; a model of
natural language evaluated just in time is constructed of an oracle, the
function its guards and posts are asked through:
`oracle(prompt, schema) → answer`, cancellable as a part is. An
answer the schema does not admit is an error of the call.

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

There is one model of a diagram, which every consumer interprets, and a
representation of it per consumer. A proof glue's emitted theory
(`Csdf_Diagram`: `Init`, and the relation `T` over the state layout of
States) is not a separate model but the same model represented in the
prover's language: a binding of the one model.

A model in Lean (compiled to native code), in Isabelle/ML, or exported by
Isabelle's code generator to SML, OCaml, Haskell or Scala, gives every
part: an identity computed as `emit` computes it or unique to the model
(Identity), schema, `values` and `inputs` (or **unbounded**), and the
rest.

Proofs are over the same state layout: `Init` and `T` are over the
control state, the variables and the ghosts as States lays them out; the
uniform state type a proof needs is generated by the obligation driver,
which states its propositions over it.
