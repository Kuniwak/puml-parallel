Differential test
=================

Tests that two bindings of the model of one diagram agree, by soundness
only: every behaviour the program binding gives is one the other allows.
There is one model (docs/MODEL.md, One model); the test checks that two
of its representations, written in different languages or modes, are
the same model.


Outputs it reads
----------------

Beyond the model, it reads two of its bindings:

- An **enumerating** binding lists, at a state, the initial states, the
  transitions, the ends and the input values: the model's posts given as
  next-state functions, each returning the states after a step.
- A **membership-only** binding, a judge, answers whether a given initial
  state, transition, end or input value belongs to the model, and
  enumerates nothing: the model's posts given as predicates.

| Output | Definition |
|---|---|
| `sample` | `sample(T) ⊆ values(T)`, finite, per type `T`: the values the enumerating binding draws |
| `json` | per type, writing a value as JSON and reading it back, so that values cross between the bindings |


Operations on values
--------------------

Equality and hashing, to tell states apart; writing a value as JSON and
reading one back.


Formats
-------

The first state where the two disagree, as a JSON object with the trace
reaching it and what only one side gives. Exit status 0 when they agree,
1 when they disagree, 2 when the test could not run.


Errors
------

It exits 2 when either binding fails, naming which.


Modes
-----

- **eq**: two enumerating bindings; it explores the first breadth first
  and checks, at each state reached, that both give the same initial
  states, transitions, ends and input values.
- **subset**: an enumerating binding against a judge; every initial
  state, transition, end and input value the enumerating binding gives
  must be a member.

The reverse inclusion is not tested: a next-state function may narrow a
nondeterministic specification.


Rationale
---------

When the two bindings are in one language, soundness is proved as an
obligation instead of tested.
