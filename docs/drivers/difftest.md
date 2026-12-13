Differential test
=================

Tests that two bindings of the model of one diagram are the same model
(docs/MODEL.md, One model), by soundness: every initial state,
transition, end and input value the **program binding** gives is one the
other binding allows. The program binding is the binding a bounded
model checker or an animation runs, whose posts are next-state
functions: functions returning the states after a step.


Outputs it reads
----------------

| Output | Definition |
|---|---|
| `sample` | `sample(T) ⊆ values(T)`, finite, per type `T`: the list the type's sample function of DEFS gives |
| `json` | per type, writing a value as JSON and reading it back |
| `judge` | a membership-only binding: given an initial state, a transition, an end or an input value, whether it belongs to the model, enumerating nothing; the model's posts given as predicates |

The program binding draws its values from `sample`, and values cross
between the bindings by `json`.

The other binding is either a second program binding, or a binding
emitted with `judge` in `with`.


Operations on values
--------------------

Equality and hashing, to tell states apart; writing a value as JSON and
reading one back.


Formats
-------

On a disagreement, one JSON object on standard output:

```
{"state": STATE, "trace": [EVENT, ...], "only": SIDE, "items": [ITEM, ...]}
```

`state` is the first state, breadth first, where the two disagree, as
`json` writes its values; `trace` the events reaching it; `only` names
the side, `program` or `other`, giving `items`, the initial states,
transitions, ends or input values the other lacks. Exit status 0 when
they agree, 1 when they disagree, 2 when the test could not run.


Errors
------

It exits 2 when either binding fails, naming which.


Modes
-----

- **subset**: the program binding against a judge: every initial state,
  transition, end and input value the program binding gives must be a
  member. This is soundness.
- **eq**: two program bindings, each a subset of the other: they give
  the same initial states, transitions, ends and input values at each
  state reached.

A judge is never tested against a program binding: a next-state function
may narrow a nondeterministic specification.


Rationale
---------

When the program binding and the specification are in one language,
soundness is proved as an obligation instead of tested.
