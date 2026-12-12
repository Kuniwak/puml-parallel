Bounded model checker
=====================

Explores the states a model reaches breadth first, within a bound, and
reports the deadlocks and the broken invariants it finds, each with its
shortest trace, as csdfirbmc does. It claims csdfirbmc's report
interface (docs/drivers/README.md, Recommendations).


Interface
---------

| Transport | Arguments | Output | Exit status | Conformance cases |
|---|---|---|---|---|
| main, standard streams | csdfirbmc's options of the exploration (`--max-states`, `--jobs`, ...) | csdfirbmc's JSON report on stdout | 0 nothing found, 1 a deadlock or a broken invariant, 2 could not explore | the conformance suite: a report expected per case |


Parts of the model it reads
---------------------------

It reads every part of core and checked (docs/models/README.md), `edges` for a
finding's source line and `--stats`, `removed` for the report,
`independent` for `--por`, `symmetric` for `--symmetry`, `counting` for
`--stats`, and `identity` for a dump. Of the binding's operations on
values (docs/models/README.md, Values, states and events) it needs equality and hashing, to
deduplicate states, and writing a value as a literal of the glue's
language, for its report, and writing and reading a value of a dump.


Options and refusals
--------------------

It takes `--max-states` and `--jobs`, with csdfirbmc's defaults
(`--jobs` 1, `--max-states` csdfirbmc's), and `--por`, `--symmetry`,
`--stats`, and, planned (#515, 2.1), `--checkpoint`,
`--checkpoint-every` and `--resume` (Further: Dumps and resumption).

It refuses with exit 2, never exploring, an option it does not take: one
it does not support yet, one it does not plan to take, or the option of
another driver; no option is dropped silently. The message names the
option and says which.

- `--cone` it never takes: the message names `csdfirbmcshrink -cone`, the
  pass over the diagram's JSON removing the variables outside the cone of
  influence before the model is emitted.
- `--por` it takes of a diagram `csdfirbmcshrink -por` annotated, and
  refuses of one it did not, naming `csdfirbmcshrink -por`;
  `--symmetry` likewise of a diagram `csdfirbmcshrink -symmetry`
  annotated, naming `csdfirbmcshrink -symmetry`. A wrong `SYMMETRIC`
  declaration makes `--symmetry` unsound; `csdflint -checks` judges it,
  to be run before relying on `--symmetry`.
- `--stats` it refuses of a model counting nothing: `--stats: the model
  counts nothing of what its edges take`.
- `--avoid`, `--within`, `--first`, `--all` and `--progress` it does not
  plan to take.
- `--random-walk`, `--walks`, `--max-depth`, `--seed` and
  `--weight-tsv` it refuses as the options of another driver, a random
  walk, which is added only on a shown need; csdfirbmc keeps it.
- `--witness DIR` is the witness search's (docs/drivers/witness.md), and
  `--guard-traces` the guard judge's (docs/drivers/guard-judge.md).

A precondition error of the model (docs/models/README.md, Preconditions) stops
the exploration with exit 2, naming the edge's line, the hint, the key
and the state, with the trace to the state.


Formats
-------

Its report is csdfirbmc's JSON report, on standard output, and its exit
status csdfirbmc's. A dump is MessagePack (Further: Dumps and
resumption).


Further: Dumps and resumption
-----------------------------

It takes csdfirbmc's `--checkpoint FILE`, `--checkpoint-every SECONDS`
(60 by default) and `--resume FILE`, meaning what they mean to csdfirbmc.
On SIGINT or SIGTERM it stops at the next boundary of a batch, leaves out
the states being expanded, prints the report of what it found
(`"stopped_by"`), and with `--checkpoint` writes its last dump; without
`--checkpoint` it prints the report alone. It writes a dump to a file
beside FILE, then puts it in its place. Where the platform has no signal
(a Web Worker), it is stopped by its host.

A batch is the next states of the breadth-first order, as many as the
traversal expands before it folds; where a batch ends depends on that
order alone, not on `--jobs`, so a run of a compiled model stopped with
`--jobs N` and taken up with `--jobs M` reports what a run not stopped
reports.

A dump holds

- the format and the driver;
- the model's identity;
- the runtime, recorded when the dump is written, of the driver's
  process and, of a remote model, of the model's process as its `hello`
  reports it;
- the options that change the traversal (Options on resumption);
- the record of the traversal, the states met and per state its parent
  and event, from which the visited states are rebuilt; the frontier, the
  states not yet expanded; the number expanded; and whether it was
  truncated;
- the folder's answer so far: a folder saves and restores it when the
  driver writes and reads a dump;
- the annex: further sections by name, given by the driver's caller each
  time a dump is written, written and never read by the driver.

A dump is MessagePack, alike in every language, as every language a
driver may be written in has a library of it (docs/drivers/README.md,
Appendix A. Libraries of a prover's language); it runs no code when
read. A dump holds no float: a value that is
one is held as the bits of its IEEE 754 binary64 in an integer, as
Lean's library decodes no float. Its size and the time of writing and
reading a large walk are to be measured in Go and in Python, to confirm
the choice (#515, 2.1). A dump written by one language's driver is
refused by another's: its identity names the glue.

**Options on resumption.** An option changing the traversal, what states
are met or in what order, must be as the dump records it: `--por` and
`--symmetry`. So must `--stats`, which changes no state met, but whose
counts of the walk before the dump hold only what was asked then. A dump
with another, or of another identity, is refused with exit 2, naming
which. Any other option may change: `--max-states` raised takes a
truncated walk further, lowered below the states met stops it at once,
truncated, since the bound decides where the traversal stops and not
what it meets; `--jobs`, `--checkpoint` and `--checkpoint-every` change
nothing of the result. A dump written on another runtime is taken up
with a warning on standard error naming the two runtimes: a runtime
changes no option of the traversal.

**A model just in time.** Its answers go round the dump through the
entry point that constructs the model (docs/models/README.md, The oracle), not
the driver:

1. With `--resume FILE`, the entry point reads FILE before it
   constructs the model. Its annex `oracle` is the answers recorded, the
   known answers of memo; its annex `llm` is the SHA-256 of the
   `CSDF_LLM` they were given by. `CSDF_LLM` itself is never written, as
   it may hold a key.
2. When that hash is not the hash of this run's `CSDF_LLM`, the recorded
   answers still win, and the entry point warns on standard error,
   saying how to ask again:

   ```
   csdfmodel: the dump's answers were given by another CSDF_LLM; they are
   kept; resume with --forget-answers to ask CSDF_LLM again
   ```

3. `--forget-answers`, an option of the entry point of a model just in
   time alone, makes the known answers empty; the rest of the dump is
   taken up as it is.
4. The entry point gives memo a record function keeping the answers, and
   gives the driver the dump read and an annex of two entries, `oracle`,
   the answers kept so far, and `llm`, the hash of `CSDF_LLM`.

The driver knows neither the oracle nor `CSDF_LLM`. A model just in time
may answer one key differently on two runs, so the case of `--jobs N`
and `--jobs M` below does not apply to it.

The conformance suite gains, per language:

| Case | Expected |
|---|---|
| a compiled model stopped with `--jobs N` and taken up with `--jobs M` (not of a model just in time) | the report of a run not stopped |
| stopped, taken up with `--max-states` raised | the report of a run not stopped with the raised bound |
| a dump taken up with another `--stats` | exit 2, naming `--stats` |
| a dump taken up on another runtime | a warning naming the two runtimes, then the report of a run not stopped |
| a dump taken up by a model of another identity, another language's among them | exit 2, naming the identity |
| a model just in time taken up with `--forget-answers` | the oracle asked again of every key |


Further: Lint
-------------

A lint of the state space reads core and does not explore: the product
of the sizes of the values of the variables' types bounds the states. A
lint that explores is a driver of a traversal, a visitor and a folder
(docs/drivers/README.md, Traversal, visitors and folders), as this one is.


Rationale
---------

Consistency: the options, their meaning and the report are csdfirbmc's,
so a user moves between csdfirbmc and a model's checker without
relearning, and a driver of any language claiming the interface is held
to it by the conformance suite. Consistency: the options and their meaning are csdfirbmc's,
and the encoding is the same in every language. A dump names its model,
so it is never taken up by another. Maintainability: the driver writes
the annex unread, so a just-in-time model's answers need nothing of the
driver; the bound is not recorded as a property of the walk, so a user
extends a walk without starting again.
