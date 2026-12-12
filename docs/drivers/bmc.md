Bounded model checker
=====================


Interface
---------

| Driver | Interface | Arguments | Output | Exit status | Conformance cases |
|---|---|---|---|---|---|
| bounded model checker | main, standard streams | csdfirbmc's options of the exploration (`--max-states`, `--jobs`, ...) | csdfirbmc's JSON report on stdout | 0 nothing found, 1 a deadlock or a broken invariant, 2 could not explore | csdf/bmc/conformance: a report expected per case |



Options
-------

A driver refuses with exit 2, never exploring, an option it does not
take: one it does not support yet, one it does not plan to take, or the
option of another driver (Drivers); no option is dropped silently. The
message names the option and says which. `--cone` the driver never
takes: the message names `csdfirbmcshrink -cone`, the pass over the diagram's JSON
removing the variables outside the cone of influence before the model is
emitted. `--por` the bounded model checker takes of a diagram
`csdfirbmcshrink -por` annotated, and refuses of one it did not, naming `csdfirbmcshrink -por`;
`--symmetry` likewise of a diagram `csdfirbmcshrink -symmetry` annotated, naming
`csdfirbmcshrink -symmetry`.


Dumps and resumption
--------------------

### Dumps and resumption

The bounded model checker takes csdfirbmc's `--checkpoint FILE`,
`--checkpoint-every SECONDS` (60 by default) and `--resume FILE`, meaning
what they mean to csdfirbmc. On SIGINT or SIGTERM it stops at the next
boundary of a batch, leaves out the states being expanded, prints the
report of what it found (`"stopped_by"`), and with `--checkpoint` writes
its last dump; without `--checkpoint` it prints the report alone. It
writes a dump to a file beside FILE, then puts it in its place.

A batch is the next states of the breadth-first order, as many as the
traversal expands before it folds; where a batch ends depends on that
order alone, not on `--jobs`, so a run of a compiled model stopped with
`--jobs N` and taken up with `--jobs M` reports what a run not stopped
reports.

A dump is read and written by the public package csdf/bmc/dump
(`csdfbmc.dump` in Python):

- `Options` are the options that change the traversal (Options on
  resumption).
- `States` and `Steps` are the record of the traversal (`bfs.Record`);
  the visited states are rebuilt of it. `Frontier` is the states not yet
  expanded.
- `Folded` is the folder's answer so far: a folder has two further
  methods, `Save() ([]byte, error)` and `Restore([]byte) error`, which the
  driver calls when it writes and reads a dump.
- `Annex` is what `bmc.Options.Annex` gives when the dump is written, each
  function called once per dump; the driver writes it and reads none of
  it.
- `Runtime` is recorded when the dump is written, of the driver's
  process and, of a model read through `model.Remote`, of the model's
  process as its `hello` reports it. A dump of another runtime is taken
  up, with a warning on standard error naming the two: a runtime changes
  no option of the traversal.

A dump is MessagePack, alike in every language, as every language a
driver may be written in has a library of it (Appendix A); it runs no
code when read. A dump holds no float: a value that is one is held as
the bits of its IEEE 754 binary64 in an integer, as Lean's library
decodes no float. When the dump is implemented, its size and the time of
writing and reading a large walk are measured in Go and in Python, to
confirm the choice. A dump written by one
language's driver is refused by another's: its `Identity` names the glue.

**Options on resumption.** An option changing the traversal, what states
are met or in what order, must be as the dump records it: `--por` and
`--symmetry` as step 7 of docs/GLUE_COMMANDS.md adds them.
So must `--stats`, which changes no state met, but whose counts of the
walk before the dump hold only what was asked then. A dump with another, or of another `Identity`, is refused with exit 2,
naming which. Any other option may change: `--max-states` raised takes a
truncated walk further, lowered below the states met stops it at once,
truncated, since the bound decides where the traversal stops and not
what it meets; `--jobs`, `--checkpoint` and `--checkpoint-every` change
nothing of the result. A dump written on another runtime is warned of,
not refused.

**A model just in time.** Its answers go round the dump through the
generated main, not the driver:

1. With `--resume FILE`, the main reads FILE with `dump.Read` before it
   builds the model. Its annex `oracle` is the answers recorded, the
   `known` of `Memo`; its annex `llm` is the SHA-256 of the `CSDF_LLM`
   they were given by. `CSDF_LLM` itself is never written, as it may
   hold a key.
2. When that hash is not the hash of this run's `CSDF_LLM`, the recorded
   answers still win, and the main warns on standard error, saying how
   to ask again:

   ```
   csdfmodel: the dump's answers were given by another CSDF_LLM; they are
   kept; resume with --forget-answers to ask CSDF_LLM again
   ```

3. `--forget-answers`, an option of the main of a model just in time
   alone, which cliflag declares for it, makes `known` empty; the rest of
   the dump is taken up as it is.
4. The main gives `Memo` a `record` keeping the answers, and gives
   `bmc.Run` the dump read as `Resume` and `Annex` of two entries,
   `oracle`, the answers kept so far, and `llm`, the hash of `CSDF_LLM`.

The driver knows neither the oracle nor `CSDF_LLM`. A model just in time
may answer one key differently on two runs, so the case of `--jobs N`
and `--jobs M` below does not apply to it.

In Go the signals are those of `signal.NotifyContext` with
`os.Interrupt` and `syscall.SIGTERM`; on Windows only `os.Interrupt`
arrives. In Python they set the stop token. A Web Worker has no signal:
the page stops it, and the animation, whose session is its history,
writes no dump; `cancel` stops a long request.

The conformance suite (csdf/bmc/conformance) gains, per language:

| Case | Expected |
|---|---|
| a compiled model stopped with `--jobs N` and taken up with `--jobs M` (not of a model just in time) | the report of a run not stopped |
| stopped, taken up with `--max-states` raised | the report of a run not stopped with the raised bound |
| a dump taken up with another `--stats` | exit 2, naming `--stats` |
| a dump taken up on another runtime | a warning naming the two runtimes, then the report of a run not stopped |
| a dump taken up by a model of another `Identity`, another language's among them | exit 2, naming the identity |
| a model just in time taken up with `--forget-answers` | the oracle asked again of every key |
| a model's edges and the animation's reading of the diagram | the same edges in the same order |

Rationale. Consistency: the options and their meaning are csdfirbmc's,
and the encoding is the same in every language. A dump names its model,
so it is never taken up by another. Maintainability: the
driver writes the annex unread, so a just-in-time model's answers need
nothing of the driver; the bound is not recorded as a property of the
walk, so a user extends a walk without starting again.



Lint
----

**A lint** of the state space takes `Core` and does not explore: the
product of the sizes of the values of the variables' types bounds the
states. A lint that explores is a driver of a traversal, a visitor and a
folder, as Drivers describes.
