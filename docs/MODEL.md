Model
=====

The model specification: the labelled transition system of a diagram,
and its identity. A glue's `emit` writes a model (docs/GLUE_PROTOCOL.md,
Emitted models); a driver reads one (docs/DRIVERS.md). Neither depends on
the other's implementation, only on this specification, which is
language-neutral. Each language's binding writes it in that language,
with the operations on values the drivers require (Values); a model
emitted in a language conforms to its binding, and a driver of that
language depends on the binding alone. A proof glue's emitted theory
(`Csdf_Diagram`, `Init` and the relation `T` over States) is a binding
too: one model, represented once per consumer.

Whatever else a driver needs of a diagram, such as the invariants a state
breaks or a sample of a type, is a separate output of `emit`, specified
in the record of the drivers that read it (docs/drivers/).


Values, states and events
-------------------------

**Values.** `Value` is the set of values. A value is opaque to this
specification: a model represents it as it likes, as a type the DEFS
define, a type of its language, or a type built into CSDF. A binding
provides the operations on values the drivers require, which each
driver's record lists, such as equality, hashing, writing a value as a
literal of the glue's language, and reading one back.

**States.** `State` is the set of states. A state is the tuple of its
control state, its variables and its ghosts, laid out as the schema
says.

**Events.** `Event` is the set of events. An event is τ, ✓ of an end
edge, or a visible event of one of the forms

- `c`, a channel carrying no value;
- `c.v`, a value `v` written as a literal of the glue's language;
- `c?x`, a value received into the free variable `x`;
- `c!n`, a value sent of the bound name `n`: a constant of the DEFS, a
  variable before the step `$x` or after it `$x'`, or a parameter of the
  channel.

An event carries at most one value, and gives its value: none is
omitted. One event does not both send and receive. ✓ carries the index of
the end edge it is taken by.

**Edges.** An edge is named by its index, its place among the edges of
the diagram's IR; diagrams have no IDs of edges.


Core
----

| Part | Definition |
|---|---|
| schema | the control states; per control state its variables in declaration order, each with its type; the ghosts in the order of the checks data; the channels, each with whether its event carries a value |
| values | `values(T) ⊆ Value`, every value of the type `T` |
| initial | `initial ⊆ State`, the states the diagram starts in: the start edge's post holds and the ghosts are at their initial values |
| inputs | `inputs(s, c) ⊆ Value`, the values an event on the channel `c` receives at the state `s`, as its input function gives them; `values` of the channel's type where it has none |
| transitions | `→ ⊆ State × Event × State`, each step labelled with the index of its edge: `s −e→ s'` when an edge out of the control state of `s` with the event `e` has its guard hold of `s` and its post hold of `s` and `s'`, a received value drawn of `inputs` |

A step by ✓ leads to no state: after ✓ the diagram has terminated, and
no state stands for it. The environment, every function of it given in
DEFS or in the checks' `ENVIRONMENT`, is fixed when the model is emitted.

How a binding of an executable language enumerates these sets, in what
order and how concurrently, is the binding's.

**Purity.** Posts, guards and input functions, their declared hints
included, are pure and total by precondition. What a model does when one
is not is unspecified.


Semantics
---------

The model is read as a CSP process in the stable-failures model:

- a **trace** is a finite sequence of the visible events and ✓ of a path
  from an initial state, τ left out;
- a state is **stable** when no τ step leaves it, and a **refusal** is
  observed only at a stable state: a set of visible events none of which
  leaves it;
- a **divergence** is an infinite path of τ steps;
- a **deadlock** is a stable state with no step and no ✓.


Identity
--------

`identity` is text naming what the model is made of, so that what a
driver records of a model is taken up only by that model.

A model emitted by a glue of this repository is identified by the
SHA-256 that `emit` computes of the diagram's IR, the checks data, every
file of the DEFS, the glue's name and version and the version of `emit`.
It is a constant of the model, the runtime the model runs on no part of
it; since it names the glue, the model of one language never has the
identity of another's. A model not emitted by a glue of this repository
has an identity that need only be unique to it, since an identity is
compared only with one the same model wrote.


The oracle
----------

A model of natural language evaluated just in time is constructed of an
oracle, `oracle(prompt, schema) → answer`, through which its guards and
posts are asked. The prompt is the clause's text with the values of its
holes; the schema is `{"type": "boolean"}` of a guard, and of a post the
object of the variables it writes, by their types. An answer the schema
does not admit is an error of the call.

The key of a question is the canonical JSON of the array
`[prompt, schema]` in UTF-8 (RFC 8785): the keys of every object sorted
by code point, no white space, numbers in the shortest form reading back
to the same value; every binding writes the same bytes of it.


Rationale
---------

Consistency: every driver reads one model, so all agree on what a
diagram does, and its semantics is CSP's, which the refinement checks
already use. Maintainability: the model is the transition system and
nothing else; what a single driver needs is that driver's output, so the
model does not grow with each driver, and a driver depends only on what
it reads.
