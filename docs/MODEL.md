Model
=====

The model of a diagram is its labelled transition system. This document
specifies it as sets and relations, in no programming language. A
glue's `emit` writes one binding of it (docs/GLUE_PROTOCOL.md, Emitted
models), and a driver reads it (docs/DRIVERS.md); glue, model and driver
are coupled only by these specifications.


Domains
-------

- `State` is the set of states.
- `Value` is the set of values. A value is opaque to this specification.
- `Edge` is the set of the diagram's edges, each named by its index, its
  place among the edges of the diagram's IR. `EndEdge ⊆ Edge` is the set
  of its end edges.
- `Event` is the set of events:

  ```
  Event = {τ} ∪ {✓ᵢ | i ∈ EndEdge} ∪ {c | c a channel carrying no value}
                ∪ {c.v | c a channel carrying a value, v ∈ Value}
  ```

  `Σ = Event ∖ ({τ} ∪ {✓ᵢ | i ∈ EndEdge})` is the set of the visible
  events.


Parts
-----

| Part | Definition |
|---|---|
| initial | `initial ⊆ State`, the states the diagram starts in: those of the start edge's target whose variables satisfy the start edge's post |
| values | `values(T) ⊆ Value`, the full set of the values of the type `T`: those its predicate holds of. `Tup`, `SetOf` and `Dict` are built-in types: the tuples, the finite sets and the finite maps of the values of their argument types |
| inputs | `inputs(s, c) ⊆ Value`, the values an event on the channel `c` may receive at the state `s`, as the channel's input function gives them |
| transitions | `→ ⊆ State × Edge × (Event ∖ {✓ᵢ | i ∈ EndEdge}) × State`, written `s −e,a→ s'` |
| termination | `↓ ⊆ State × EndEdge`, written `s ↓ i` |

✓ᵢ carries the index `i` of its end edge and leads to no state: `↓` relates a
state to an end edge, and no state follows it.


Edge event patterns
-------------------

An edge's event is written in one of these patterns. They are syntax of
edges, not events; the rule below gives the events they denote.

| Pattern | Means |
|---|---|
| `c` | the channel `c`, carrying no value |
| `c.L` | `c` carrying the value of `L`, a literal of the glue's language |
| `c?x` | `c` receiving a value into `x`, a free name whose domain is `inputs(s, c)` |
| `c!n` | `c` sending the value of `n`, a bound name: a constant of the DEFS, `$x` (the variable `x` before the step), or `$x'` (the variable `x` after it) |

An event carries at most one value. An edge does not both send and
receive, and does not leave its value out.


The rule
--------

Let `e` be an edge out of the control state of `s`, `G` its guard and
`R` its post. Then:

- an edge with no event steps by τ: `s −e,τ→ s'` iff `G(s)` and `R(s, s')`;
- `c`: `s −e,c→ s'` iff `G(s)` and `R(s, s')`;
- `c.L`: `s −e,c.v→ s'` iff `v` is the value of `L`, `G(s)` and `R(s, s')`;
- `c?x`: `s −e,c.v→ s'` iff `v ∈ inputs(s, c)` and, with `x` bound to
  `v`, `G(s)` and `R(s, s')`;
- `c!n`: `s −e,c.v→ s'` iff `G(s)`, `R(s, s')` and `v` is the value of
  `n` in `s`, in `s'` or in DEFS, as `n` names.

A guard or a post reads the variables before the step (`$x`), those
after it (`$x'`, a post only), the constants of the DEFS, and, on an
edge `c?x`, the received value `x`.

For an end edge `i` out of the control state of `s` with guard `G`,
`s ↓ i` iff `G(s)`. τ steps come only from edges with no event; ✓ᵢ comes
only from end edges.

### Sending a value after the step

`c!$x'` denotes

```
{ s −c.v→ s' | G(s) ∧ R(s, s') ∧ v = s'.x }
```

The value is chosen together with the post-state. Among the values
offered, the choice is external: the environment picks the event.
Among the post-states sharing one value, it is internal. When no `s'`
satisfies the post, the edge is disabled. An author who wants an
internal choice of the value writes a τ edge fixing `x`, then `c!$x`.


Reading the semantics
---------------------

The model is read as a CSP process in the stable-failures model, as
Roscoe defines it and FDR checks it, so that it agrees with the
refinement checks. The readings forget the index of ✓: each ✓ᵢ is
observed as one event ✓.

- `s` is reached by `t` when a path from an initial state to `s` has the
  visible events `t`, τ left out.
- The traces are the sequences reaching some state, each also followed by
  ✓ when that state has a step by `↓`. A trace excludes τ.
- `s` is stable when no τ step leaves it, and
  `initials(s) = {a ∈ Σ | ∃ e, s'. s −e,a→ s'} ∪ {✓ | ∃ i. s ↓ i}`.
- The failures are the least set holding:
  - `(t, X)` for `s` reached by `t`, `s` stable, `X ⊆ Σ ∪ {✓}` and
    `X ∩ initials(s) = ∅`;
  - `(t, X)` for every `X ⊆ Σ` when `s` reached by `t` has `s ↓ i` for
    some `i`: a state offering ✓ may refuse every visible event, as
    `SKIP □ a → P` has `(⟨⟩, Σ)`;
  - `(t⌢⟨✓⟩, X)` for every `X ⊆ Σ ∪ {✓}` when `t⌢⟨✓⟩` is a trace.
- The model deadlocks after `t` when `(t, Σ ∪ {✓}) ∈ failures`.

The livelock check reads the model in the failures-divergences model: a
state reached by `t` diverges when an infinite path of τ steps starts at
it, and only states reachable from an initial state count.


Preconditions
-------------

Posts, guards and input functions are pure and total, declared hints
included, by precondition. What a model does when one is not is
unspecified.


Identity
--------

A model has an identity: text naming what the model is made of, which is
everything its writer read to write it (for an emitted model, the
diagram's IR, the DEFS, the rest of the request, and the glue with its
version). What a driver records of a model, such as a dump
of a walk, is taken up only by a model of the same identity.


The oracle
----------

A model whose atoms no compiler reads, such as one of natural language,
may be built of an oracle, the function its guards and posts are asked
through:

```
oracle(prompt, schema) → answer
```

The prompt is the clause's text with the values of its holes. The
schema is `{"type": "boolean"}` of a guard, and of a post the object of
the variables it writes, by their types. The key of a question is the
canonical JSON (RFC 8785) of the array `[prompt, schema]` in UTF-8, the
same bytes in every binding. Who builds the oracle and how it reaches a language
model is the business of the driver or entry point providing it.


One model
---------

There is one model, with one representation per consumer: a binding of
it in each language a driver or a prover reads it in. A proof glue's
theory is that model's binding in the prover's language.


Rationale
---------

Consistency: every driver and every prover reads one model, so all
agree on what a diagram does, and the semantics is that of CSP, which the
refinement checks already use. Maintainability: the model is the
transition system and nothing else; what one driver needs beyond it is
that driver's output (docs/DRIVERS.md), so the model does not grow with
each driver.
