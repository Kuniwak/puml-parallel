Differential test (planned)
===========================


### Differential test

A proof glue's definitions are tested against a glue of a programming
language by comparing two models of the same diagram: the program model,
the `emit` of the evaluation glue, and the proof model, the `emit` of the
proof glue, its definitions made a program by the prover (Isabelle's code
export, Lean's compiler) answering the model protocol, read through
`model.Remote`. `cmd/difftest` runs `difftest.Run` over the two.

The program model samples and the proof model does not. The driver
explores the states the program model reaches breadth first, with the
program model's own sources, and at each reached state s checks:

- **(a) agreement on the sample**: with the program model's sources given
  to both, the transitions are equal:
  `proof.LabelledTransitions(s, Own(program))` =
  `program.LabelledTransitions(s, Own(program))`; and
  `proof.Broken(s)` = `program.Broken(s)`; at the start, the initial
  states are equal.
- **(b) inclusion**: `program.LabelledTransitions(s, Own(program))` ⊆
  `proof.LabelledTransitions(s, Own(proof))`, the proof model with its own
  unsampled sources.

A proof model's own sources are unsampled: its `Inputs` answers every
tuple the input function's definition admits, and its `Values` every
value of a type, so `ChooserOf(proof)` chooses among all of them. They
are enumerated only of a finite type or of a set given as a list
(`set xs`); of anything else (a type with infinitely many values, a set
given by a predicate) the proof model answers `model.ErrUnbounded`. A
Lean model follows the same rule.

The differential test, not the model, degrades (b), one channel or one
edge at a time, never the whole state. At a state s it builds the
sources (b) gives the proof model:

- per channel with received fields, it asks `proof.Inputs(s, c)`; where
  that answers `ErrUnbounded`, the inputter answers the program model's
  `program.Inputs(s, c)` instead;
- per edge with chosen names, it asks `ChooserOf(proof)(s, e)`; where
  that answers `ErrUnbounded`, the chooser answers the program model's
  `ChooserOf(program)(s, e)` instead;

and gives those `Sources`, every table filled, to
`proof.LabelledTransitions`. An edge whose channel or choice fell back
is so checked within the samples, which (a) already implies, the rest
left to the proof; every other edge is checked as written. No part takes
a missing source to mean the model's own: a `Sources` is complete.

Values cross by the mapping of docs/GLUE_CAPABILITIES.md, Differential
test, one to one onto the constructors of the skeleton's `val`: an
integer to `ValInt`, a truth value to `ValBool`, a float to `ValFloat`
(its sign, odd significand and exponent canonical), a string to
`ValString`, a tuple to `ValArray`, a map of string keys to `ValDict`
(its keys sorted, each once). A set, an instance and a map of keys other
than strings have no constructor: the differential test refuses a
diagram whose states or events hold one, naming the value's type.

**An Isabelle proof model.** Isabelle's `export_code` exports `fun`,
`primrec` and `datatype` over executable types; it does not export,
without further code equations or a refinement, a constant with no
definition, `SOME` and `THE`, a quantifier over an infinite type, or a
set comprehension other than a list. CSP-Prover's types of processes are
not expected to be executable, so what is exported is the transition
relation of the diagram over `val` (its initial states, inputter,
chooser and transitioner as functions), not CSP-Prover's semantics of
processes. It is exported to SML and run by Poly/ML or MLton, not inside
Isabelle: `isabelle ML_process` passes no standard input through and
starts its heap of HOL in seconds, too slow for a model's process. A main
of SML around the exported code answers the model protocol, and every
driver reads it through `model.Remote`. Whether a skeleton and DEFS of
today export so is to be shown first on one small diagram (Open
questions).

The first state where (a) or (b) fails is reported with the transitions
only one model has, and the trace to it.

This replaces asking an evaluation glue of one clause at a time. Once
csdfirbmc's Python walk is replaced by Python's compiled `emit`, no tool
asks a glue to evaluate over the protocol: `guard`, `post`, `inputs`,
`decide`, `apply`, `ghosts`, `invariants` and `transform` have no user and
are removed; the static requests (`render`, `lift`, `boundaries`,
`checks`, `lint`, `lint_function`, `term`, `define` and `defs`)
remain.
