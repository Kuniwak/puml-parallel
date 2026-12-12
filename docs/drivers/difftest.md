Differential test
=================

Tests that the models a prover, a bounded model checker and an animation
use agree, by soundness only: every behaviour of the program model is one
the specification allows. It is a combinator of two models of one
diagram; neither side is assumed to be a prover.


Modes
-----

- **eq**: two models both enumerating, as next-state functions; the
  test explores the first breadth first and checks, at each reached
  state, that both give the same initial states, the same transitions,
  the same ends and the same input values.
- **subset**: a model enumerating against a judge, a model of
  predicates answering membership only. Every initial state, transition,
  end and input value the enumerating model gives must be a member.

The reverse inclusion is not tested: a next-state function may narrow a
nondeterministic specification. A judge enumerates nothing.


Outputs it reads
----------------

| Output | Definition |
|---|---|
| `sample` | `sample(T) ⊆ values(T)`, finite, per type `T`: the values the enumerating model draws |
| `json` | per type, writing a value as JSON and reading it back, so that values cross between the two models |


Operations on values
--------------------

Equality and hashing, to tell states apart; writing a value as JSON and
reading one back.


Formats
-------

The first state where the two disagree, with the trace to it and what
only one side gives. Exit status 0 when they agree, 1 when they
disagree, 2 when the test could not run.


Errors
------

It exits 2 when either model fails, naming which.


Rationale
---------

When the program model and the specification are in one language,
soundness is proved as an obligation instead of tested.
