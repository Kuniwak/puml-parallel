Drivers
=======

A guideline for writing a driver, not a specification. A driver depends
only on the model specification (docs/models/README.md), through its language's
binding; nothing here prescribes what a driver does. Each driver of this
repository records its own interface under docs/drivers/.


Files in this directory
-----------------------

| Driver | File |
|---|---|
| bounded model checker | bmc.md |
| witness search | witness.md |
| guard judge | guard-judge.md |
| animation (planned) | animation.md |
| model server (planned) | model-server.md |
| obligation (planned) | obligation.md |
| differential test (planned) | difftest.md |


What a driver is
----------------

A driver adds a capability to a model and gives the model an interface
to communicate through: bounded model checking, the witness search,
judging guards and animation are each a driver. A model is driven by any
driver of its language: the drivers are many, and a user may write one.
A driver reads the parts of the model it chooses, each of which every
model gives.

The capability is a library function of a model, so that it is called
alike from an entry point and from a test. The interface around it is
chosen for the context the driver is used in, among

- a main, taking arguments on the command line and communicating over
  its standard streams;
- a Unix domain socket to another process;
- HTTP to a remote process;
- a calling convention of WebAssembly.

A driver wanting speed above all, as the bounded model checker does, is
a main, run once per exploration. A driver asked of many inputs, as the
guard judge is of many traces, runs as a child or separate process over
its standard streams, and may run over a Unix domain socket; the socket
would keep the process, and so its caches, across requests, which one
batch over the standard streams does not. A driver in a page
communicates by WebAssembly, as the animation does in a Web Worker.

**Entry points.** `emit` writes only the model (docs/glues/README.md,
Emitted models). Whether a driver needs a main, a WebAssembly export or
a server is the driver's own business: it provides its entry point and,
where its language needs one, its own build step taking the model, such
as `<driver> build model/` for a language that needs the model's import
path at build time (docs/models/go.md, Emit, says where Go stands).

**Drivers know their language.** A driver is a package of one language,
written against that language's binding of the model, so it may know
its language. The principle that no tool knows the language is about the
language-neutral tools, which never read a model.

Rationale. Consistency: every driver reads one model, its parts the
same in every language, so a model emitted once is explored by any
driver. A driver's interface is documented apart from any language, so
the drivers of one capability are called alike in every language.
Maintainability: no transport is imposed on every driver, so a driver
carries no server it does not need and no main a browser cannot run, and
a client and its driver change together and no other; `emit` writes no
driver, so a driver changes without a model emitted again. Functionality:
a user explores the same model in ways this repository does not ship,
without changing it, and a language added by a third party joins by its
own package rather than by changes to the tools. Each driver
communicates as its use is best served: a main for the speed of one
exploration, a socket for a cache across many requests, WebAssembly in a
page.


Documenting a driver
--------------------

Each driver documents its own interface: its transport, its arguments,
the formats of its messages and its output, its exit statuses, what it
refuses, and its conformance cases. The interface, not the library
function, is what a driver of another language implements to be called
alike. It is written without regard to language: what depends on the
model's language is stated as a rule of the language, never as a
function of an implementation (a field of a trace is read as a literal
of the model's glue language, not by naming the function that reads it).

A driver of this repository is recorded in docs/drivers/DRIVER.md:

```markdown
DRIVER NAME
===========

What it adds to a model, in a sentence or two.

Interface
---------

| Transport | Arguments | Output | Exit status | Conformance cases |
|---|---|---|---|---|
| ... | ... | ... | ... | ... |

Parts of the model it reads
---------------------------

Options and refusals
--------------------

Formats
-------

Further: TOPIC
--------------

Rationale
---------
```

Parts of the model it reads also names the operations on values the
driver needs of the binding (docs/models/README.md, Values, states and events).

Every section but Further is required; one that has nothing to say says
so ("None."). A Further section, as many as needed, each named by its
topic, holds what fits no other section, such as a dump's format and
resumption; it comes after Formats and before Rationale.



Recommendations
---------------

None of these binds a driver, except where a named interface makes one
an obligation of drivers claiming it.

- **An unknown option.** A main refuses with exit 2 an option it does not
  know, as its language's parser of options does, and never drops one
  silently.
- **Standard output.** A main writes nothing to standard output but its
  output, no progress among it; warnings go to standard error.
- **Options of another driver.** A main refuses an option another driver
  of the same family takes, naming it and saying which driver takes it,
  rather than an unknown option.
- **No defaults in the library.** The library function takes every
  option explicitly and refuses one out of range, such as a bound of 0;
  the defaults belong to the entry point, so a test and a main call the
  capability alike.
- **csdfirbmc's report interface.** A driver claiming csdfirbmc's
  interface, its options of the exploration and its JSON report, takes
  those options with csdfirbmc's names, values and defaults, and is
  bound by that interface: it passes the conformance suite, models and
  the reports expected of them kept in this repository, and refuses with exit 2, never exploring, each
  option of csdfirbmc it does not take, naming it and saying that it does
  not support it yet, that it does not plan to take it, or that it is
  the option of another driver.


Traversal, visitors and folders
-------------------------------

Advice, for a driver that explores: compose it of a traversal, visitors
and a folder.

- the traversal decides which state is expanded next, asks the model for
  its transitions, and records how it first reached each state (the
  state before and the event), from which a finding's trace is read;
- a visitor is called once per expanded state with that state and the
  list of its transitions, and answers what it found there: the bounded
  model checker's visitor the invariants the state breaks and whether it
  is stuck, a lint's visitor the number of transitions. It is called
  concurrently, of the states expanded at once, so it is safe for
  concurrent use, as every part of a model it asks is;
- the folder folds the visitors' answers, one at a time in the order of
  the traversal, with the traversal's record of how each state was
  reached, into the driver's output, so the output is the same however
  many states are expanded at once.

A traversal, a visitor or a folder is reused by drivers that differ in
the others: the witness search reuses the breadth-first traversal of the
bounded model checker with its own folder. Each is small and independent,
so a new driver is mostly reuse and grows the options of no other; a
driver is added on a shown need, not ahead of it.

Drivers per language
--------------------

Drivers are per language. A language's packages provide its binding of
the model and some drivers, not necessarily every driver another
language has; a driver it lacks is absent, not approximated. A glue
written outside this repository (say, one of F#) whose `emit` writes a
model of its language has its drivers written by its author against that
language's binding, each documenting its interface as Documenting a
driver says; they are best published to the language's package
registry. A model of a language with no driver of its own is read by
every driver here as a remote model, behind a model server
(docs/drivers/model-server.md).


Drivers of a prover's language
------------------------------

A driver written in Lean, OCaml, Haskell or SML is a driver as any
other. One claiming the bounded model checker's interface
(docs/drivers/bmc.md) provides:

- the options of the bounded model checker, with their names, values and
  refusals, exit 2 for one it does not take;
- csdfirbmc's JSON report on standard output and its exit status;
- the dump, in its encoding, its identity and runtime warned of as the
  record says, and annexes written unread;
- SIGINT and SIGTERM stopping it at the boundary of a batch with the
  report, and with `--checkpoint` the dump; where the language or its
  platform cannot catch a signal, `--checkpoint-every` alone, said in
  its usage.

What each language has of these libraries is in Appendix A. For
Isabelle, the model is exported to SML, run by Poly/ML or MLton and read
as a remote model (docs/drivers/difftest.md, Further: An Isabelle
proof model); a
driver in SML, catching signals by Poly/ML's `Signal.signal`, stays
possible.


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
