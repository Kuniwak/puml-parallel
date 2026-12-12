Drivers
=======


What a driver is
----------------

### Drivers

A driver is a library function taking a model; parsing its options is
csdf/bmc/cliflag's, so a driver is called alike from a main and from a
test:

The library function is the capability; the main or the transport
around it is the driver's interface, which each driver chooses as
docs/GLUE_COMMANDS.md (Drivers) says: a main over the standard streams,
a Unix domain socket, HTTP or WebAssembly. Not every driver is a main
printing csdfirbmc's report: the animation answers the model protocol
below, over its standard streams or a Web Worker's messages. The
interface, not the library function, is the contract a driver of
another language implements.

Rationale. Consistency: the REPL family, the page and a model of another
language are read through the same messages; the transport alone
differs. The sample is the checker's way of bounding a search, not a
part of the meaning, so an animation does not inherit it.
Maintainability: options are parsed in one place, and a driver is a
function of a model.

### Drivers

A driver is a component that adds a capability to an emitted model and
gives the model an interface to communicate through: bounded model
checking, the witness search, judging guards and animation are each a
driver. A model is driven by any driver of its language: the drivers
are many, and a user may write one. Every driver reads the model of
Emitted models, its three parts and those of its further parts it
chooses, each of which every model gives.

The interface is not the same for every driver: each driver chooses the
one that suits where it is used, among

- a main, taking arguments on the command line and communicating over
  its standard streams, the driver providing the main;
- a Unix domain socket to another process;
- HTTP to a remote process;
- a calling convention of WebAssembly.

A driver wanting speed above all, as the bounded model checker does, is
a main, run once per exploration. A driver asked of many inputs, as the
guard judge is of many traces, runs as a child or separate process over
its standard streams, and may run over a Unix domain socket; the socket would keep the
process, and so its caches, across requests, which one batch over the
standard streams does not. A driver in a page communicates by
WebAssembly: csdfreplweb runs the walk (csdf/bmc/gocheck) by WebAssembly
today, and the planned animation driver will too.

A driver's interface (its transport, its arguments, the formats of its
messages and its output, and its exit statuses) is part of the driver's
contract, documented here and in docs/COMPILED_MODEL.md without regard
to language, so that a driver of any language implements the same
interface. What depends on the model's language is stated as a rule of
the language, never as a function of an implementation: a field of a
trace is read as a literal of the model's glue language, not by naming
the Go function that reads it.

| Driver | Interface | Arguments | Output | Exit status | Conformance cases |
|---|---|---|---|---|---|
Rationale. Consistency: every driver reads one model, its parts the
same in every language, and refuses alike what it does not take, so a
model emitted once is explored by any driver, and an option means one
thing in every driver taking it. A driver's interface is documented
apart from any language, so the drivers of one capability are called
alike in every language, and a rule of the language rather than a
function's name keeps the contract from being Go's. Maintainability: no
transport is imposed on every driver, so a driver carries no server it
does not need and no main a browser cannot run, and a client and its
driver change together and no other. A driver is the
composition of a traversal, visitors and a folder, each small and
independent, so a new driver is mostly reuse, and no driver grows the
options of another; a driver is added on a shown need, not ahead of it.
Functionality: a user explores the same model in ways this repository
does not ship, without changing it, and a language added by a third
party joins by its own package rather than by changes to the tools.
Each driver communicates as its use is best served: a main for the
speed of one exploration, a socket for a cache across many requests,
WebAssembly in a page.


Recommendations
---------------

The libraries' options have no defaults: a `Jobs` or `MaxStates` of 0
(Python: `jobs` or `max_states` of 0) is refused by `Run` as an error,
in both languages alike. The defaults are cliflag's, the same for every
driver of every language and csdfirbmc's own: `--jobs` 1, and
`--max-states` csdfirbmc's.

A driver whose interface is a main takes options of its own, apart from
the model: `--max-states` of the breadth-first driver, `--witness DIR`
of the witness search, `--guard-traces LIST` and `--max-runs` of the
guard judge. It refuses with exit 2 an option it does not know, as its language's
parser of options does, and refuses each option of csdfirbmc it does
not take naming it, saying that it does not support it yet (one step 7
adds), that it does not plan to take it, or that it is the option of another driver. The Go drivers
do not plan to take `--avoid`, `--within`, `--first`, `--all`,
`--progress`, `--checkpoint`, `--checkpoint-every` and `--resume`; a driver writes nothing to stdout but its output, no
progress among it.

Revised by docs/COMPILED_MODEL.md (Dumps and resumption): the bounded
model checker takes `--checkpoint`, `--checkpoint-every` and `--resume`,
which leave the list above, and step 7 adds them.


Traversal, visitors and folders
-------------------------------

A driver is a traversal, visitors and a folder:

- the traversal decides which state is expanded next, asks the model for
  its transitions, and records how it first reached each state (the
  state before and the event), from which a finding's trace is read;
- a visitor is called once per expanded state with that state and the
  list of its transitions, and answers what it found there: the bounded
  model checker's visitor the invariants the state breaks and whether it
  is stuck, a lint's visitor the number of transitions. It is called
  from several goroutines at once, of the states expanded at once
  (`--jobs`), so it is safe for concurrent use, as every part of a model
  it asks is;
- the folder folds the visitors' answers, one at a time in the order of
  the traversal, with the traversal's record of how each state was
  reached, into the driver's output, so the output is the same with any
  `--jobs`.

A traversal, a visitor or a folder is reused by drivers that differ in
the others: the witness search reuses the breadth-first traversal of the
bounded model checker with its own folder.


Drivers per language
--------------------

A driver of another language is a package of that language and an `emit`
of its glue. Every bounded model checker, the driver printing
csdfirbmc's report, passes the conformance suite: models and the
reports expected of them, kept in the repository; a driver's report of
each must equal the expected one.

Drivers are per language. A language's native package provides the
model's interface and some drivers, not necessarily every driver of
another language; a driver it lacks is absent, not approximated. A glue
written outside this repository (say, one of F#) whose `emit` writes a
package of its language without a driver has its drivers written by its
author against that package, following the reference implementation,
the Go package of this repository; they are best published to the
language's package registry. The conformance suite holds of every
bounded model checker, the driver printing csdfirbmc's report; the cases
of the other interfaces are those the table above names.


Drivers of a prover's language
------------------------------

- **A driver of its own.** A driver written in Lean, OCaml, Haskell or
  SML is a driver as any other (Drivers in docs/GLUE_COMMANDS.md): the
  conformance suite holds of it. It provides:
  - the options of the bounded model checker, with the names, values and
    refusals csdf/bmc/cliflag gives them, exit 2 for one it does not take;
  - csdfirbmc's JSON report on standard output and its exit status;
  - the dump of csdf/bmc/dump, in its encoding, its `Identity` and
    `Runtime` warned of as here, and annexes written unread;
  - SIGINT and SIGTERM stopping it at the boundary of a batch with the
    report, and with `--checkpoint` the dump; where the language or its
    platform cannot catch a signal, `--checkpoint-every` alone, said in
    its usage.

What each language has of these libraries is in Appendix A.

For Isabelle the target is decided: code exported to SML, run by Poly/ML
or MLton and read through `model.Remote` (Differential test, An Isabelle
proof model). No driver of Isabelle is written now; one in SML, catching
signals by Poly/ML's `Signal.signal`, stays possible.

The encoding of a dump has a library in each of these languages
(MessagePack, Dumps and resumption).


Appendix A. Libraries of a prover's language
--------------------------------------------

What each language has of these, as far as checked on 2026-12-07;
"unverified" marks an entry not confirmed against the library's own
documentation:

| Need | Lean 4 | Isabelle/ML, SML | OCaml | Haskell |
|---|---|---|---|---|
| JSON | `Lean.Json` in core | Isabelle's `JSON` of Pure, inside Isabelle only (unverified); SML/NJ Library JSON (unverified) | Yojson | aeson |
| MessagePack | ln-messagepack, third party, decoding of floats unsupported, not on Reservoir | ML-MessagePack (tkob/mlmsgpack), tested on MLton, MLKit, Poly/ML, SML# | msgpck | msgpack (Hackage) |
| Protocol Buffers | none found | none found | ocaml-protoc (unverified) | proto-lens (unverified) |
| gzip, for compressed JSON | none found | none found | camlzip, decompress (unverified) | zlib (unverified) |
| Signals | `Std.Internal.IO.Async.Signal` (internal, may change) | Poly/ML `Signal.signal` (SIGINT, SIGTERM; untested under `isabelle ML_process`); none in the Basis | `Sys.signal` (standard library) | `System.Posix.Signals` of `unix` (not on Windows) |
| Standard streams, processes | `IO.getStdin`, `IO.Process` | Basis `TextIO`; Isabelle/ML runs in Isabelle's process | standard library | `base`, `process` |
