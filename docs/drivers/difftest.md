Differential test (planned)
===========================

Tests a proof glue's definitions against a glue of a programming
language by comparing two models of the same diagram: the program model,
the `emit` of the evaluation glue, and the proof model, the `emit` of the
proof glue, its definitions made a program by the prover (Isabelle's code
export, Lean's compiler) behind a model server, read as a remote model
(docs/drivers/model-server.md, Further: Remote models).


Interface
---------

| Transport | Arguments | Output | Exit status | Conformance cases |
|---|---|---|---|---|
| main, standard streams | `--proof CMD`, the command line of the proof model; `--max-states`, `--jobs` | the first state where the models differ, with the transitions only one has and the trace to it | to be decided with its implementation (#515, 5.2) | none yet |


Parts of the model it reads
---------------------------

Of both models: core, and `broken`. Of the proof model, read as a
remote model: `inputs` and `values`, each of which may answer
`unbounded`. Of the binding's operations on values
(docs/models/README.md, Values, states and events) it needs equality and hashing,
to compare the models' states and deduplicate them, and writing a value
as a literal of the glue's language, for its report.


Options and refusals
--------------------

It takes `--proof CMD`, required, `--max-states` and `--jobs`, and
refuses every other option with exit 2. It refuses a diagram whose
states or events hold a value with no constructor of `val` (Formats),
naming the value's type: `val` is of the uniform state type the
obligation driver generates (#512), not a glue's.


Formats
-------

Values cross by the mapping of docs/glues/capabilities.md, Differential
test, one to one onto the constructors of `val`, of the uniform state type the
obligation driver generates (#512): an
integer to `ValInt`, a truth value to `ValBool`, a float to `ValFloat`
(its sign, odd significand and exponent canonical), a string to
`ValString`, a tuple to `ValArray`, a map of string keys to `ValDict`
(its keys sorted, each once). A set, an instance and a map of keys other
than strings have no constructor: the differential test refuses a
diagram whose states or events hold one, naming the value's type.

A precondition error is a failure of the model breaching it.

Its output is the first state where (a) or (b) fails (Further: The
comparison), with the transitions only one model has and the trace to
it.


Further: The comparison
-----------------------

The program model samples and the proof model does not. The driver
explores the states the program model reaches breadth first, with the
program model's own sources, and at each reached state s checks:

- **(a) agreement on the sample**: with the program model's sources given
  to both, the labelled transitions are equal, and so are the invariants
  broken at s; at the start, the initial states are equal.
- **(b) inclusion**: the program model's labelled transitions with its
  own sources are among the proof model's with its own unsampled sources.

A proof model's own sources are unsampled: its `inputs` answers every
tuple the input function's definition admits, and its `values` every
value of a type, so its own chooser chooses among all of them. They are
enumerated only of a finite type or of a set given as a list (`set xs`);
of anything else (a type with infinitely many values, a set given by a
predicate) the proof model answers `unbounded`. A Lean model follows the
same rule.

The differential test, not the model, degrades (b), one channel or one
edge at a time, never the whole state. At a state s it builds the
sources (b) gives the proof model:

- per channel receiving a value, it asks the proof model's `inputs`;
  where that answers `unbounded`, the inputter answers the program
  model's instead;
- per edge with chosen names, it asks the proof model's own chooser;
  where that answers `unbounded`, the chooser answers the program
  model's instead;

and gives those sources, every table filled, to the proof model's
transitioner. An edge whose channel or choice fell back is so checked
within the samples, which (a) already implies, the rest left to the
proof; every other edge is checked as written.


Further: An Isabelle proof model
--------------------------------

Isabelle's `export_code` exports `fun`, `primrec` and `datatype` over
executable types; it does not export, without further code equations or
a refinement, a constant with no definition, `SOME` and `THE`, a
quantifier over an infinite type, or a set comprehension other than a
list. CSP-Prover's types of processes are not expected to be executable,
so what is exported is the transition relation of the diagram over the obligation driver's
uniform state type (#512)
(its initial states, inputter, chooser and transitioner as functions),
not CSP-Prover's semantics of processes. It is exported to SML and run by
Poly/ML or MLton, not inside Isabelle: `isabelle ML_process` passes no
standard input through and starts its heap of HOL in seconds, too slow
for a model's process. A main of SML around the exported code is its
model server. Whether a skeleton and DEFS of today export so is to
be shown first on one small diagram (#515, 5.1).


Rationale
---------

Consistency: the two models are read through the one set of a model
server's messages,
so the proof model is a model as any other. A proof model need not
sample, so (b) checks the program model's steps against all the proof
model admits, falling back to the sample only one channel or edge at a
time. Maintainability: once the differential test compares models, no
tool asks a glue to evaluate one clause at a time over the protocol
(docs/glues/README.md, Emitted models).
