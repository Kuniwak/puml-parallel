Glue commands
=============

Status: decided (2026-12-04, revised 2026-12-06: Naming a glue, Default
glues, Definitions, the bridge named csdfbridge-http).
Not implemented: every part applies from the major release
(docs/NO_BUILTIN_SYNTAX.md, Migration step 5) and lands in the increments
of Implementation order. This is a design record.


Context
-------

A tool names the glue it reads clauses through (docs/GLUE_PROTOCOL.md)
in one of several ways, and some ways are of one language only:

- `-evaluator CMD`, the command line of any glue of the evaluator protocol;
- `-evaluator-module MODULE` with `-python`, a glue written in Python, run
  from the sources the tool carries, or loaded in-process by csdfirbmc
  (removed from the composing tools and the tools lifting a diagram, step
  9; csdfreplweb's and csdfirbmc's remain);
- `-evaluator-go`, the Go glue's marker table in-process
  (csdf/glue/golang/markers), and the in-process lift of every diagram recording
  `CSDF-LANGUAGE go` with no option at all;
- `-prover CMD`, a proof glue (`-prover-module MODULE` ran
  csdfbmc.prover_glue, and went with it, csdfglue-isabelle-noprover and
  csdfglue-lean-noprover taking its place);
- `csdfirbmc go`, which compiles the atoms of a diagram with Go definitions
  and a Go checks module into an executable answering `next` in-process
  (docs/GO_GLUE.md); its walk is removed already (#515, step 1.8);
- csdfreplweb's `-go-defs`, `-go-module` and `-go-cache`, the Go glue built
  to WebAssembly, and its Python glue run in Pyodide.

From docs/COMPILED_MODEL.md, the REPL family and csdfreplweb take the
model built of the diagram, `-model CMD` (csdfrepl, csdfrepld,
csdfreplcmd) and `-model-worker DIR` (csdfreplweb), in place of their
checker options; they name no glue by them.

The checks module mixes two things: data that no language is needed to
write (the types and their samples, the symmetric types, the initial
values of the ghosts, the truth values of the environment) and code of
one language (the updates of the ghosts, the invariants, the functions of
the environment). The proof glues take their definitions as a Python
dict of strings of the prover's language.

So every tool knows Python and Go by name, a glue's own settings
(an interpreter, a go command, a cache) are options of the tools, and a
language added by a third party is second to those two. CONTRIBUTING.md
puts Consistency first and Maintainability second: the tools work alike
whatever the language, and a language is added outside them.


Decision
--------

### Naming a glue

A tool names a glue in exactly two ways:

- `-evaluator LANG=CMD`: the glue of the language LANG a tool renders
  and lifts the constructs through, evaluates atoms through, and asks
  the checks of; csdfirbmc spells it `--evaluator LANG=CMD`;
- `-prover LANG=CMD`: the proof glue of the language LANG an obligation
  tool asks for its DEFS and definitions (`defs`, `define`).

LANG is a language (below) and CMD a command line, split into words as
a shell splits them but without a shell. A word without `=`, a glue
named with no language, is refused with exit 2. Each option may be given
more than once, once for each language: one LANG given twice to one
option is refused with exit 2, naming the language. A tool uses, for a
diagram, the glue given for the diagram's `CSDF-LANGUAGE`, and for a
prose version, the glue given for the language that version records
(its `CSDF-LANGUAGE`; `-prose LANG` names the language the page is shown
in, not a glue; whether LANG must equal the language the version
records is outside this record). It starts a glue given when the run
first needs its language, and starts none for a language the run does
not need. A glue whose hello reports a language other than the LANG it
was given for is refused with exit 2, naming both; so is one that fails
before it answers hello, naming its command line, its standard error,
which is the tool's, saying why. A language the run needs that no glue
is given for is served by its default glue (Default glues). `-prover` chooses by
the language of the target (`-target isabelle` uses the proof glue
given for `isabelle`); a `-prover` given for another language only is
refused with exit 2, since the run would not use it. `-prover` has no
default glue: with none given for the target, the tool writes the
skeleton with its declarations undefined, as it does today, since what
a proof glue is asked may change (#529).

No tool takes `-prose-evaluator`, `-prose-evaluator-module`,
`-evaluator-go`, `-evaluator-module`, `-prover-module`, `-python`,
`-go-defs`, `-go-module`, `-go-cache` or `-pyodide`, and no tool lifts a
diagram in-process by its recorded language: a diagram recording
`CSDF-LANGUAGE go` is lifted through the `-evaluator` of language `go`
as one recording any other language. csdfirbmc has no subcommand `go`. A
tool knows no language by name; it knows the protocol.

`-model` and `-model-worker` are taken (docs/COMPILED_MODEL.md,
Drivers): they name a built model, not a glue, so the list of the
options removed is unchanged.

```console
$ csdfreplweb -evaluator 'python=csdfglue-python csdf-defs.py' -evaluator ja=csdfglue-ja \
    -prose ja=a.ja.puml a.puml > a.html
$ csdfreplweb -prose ja=a.ja.puml a.puml > a.html
```

When `a.puml` records `python` and `a.ja.puml` records `ja`, the second
starts the default glues csdfglue-python and csdfglue-ja; csdfglue-python
started so has no DEFS, since a glue never reads the file of its
convention by itself (Definitions), so the first names `csdf-defs.py`.

The page answers the value prompts of the model the user built
(docs/COMPILED_MODEL.md, Drivers), given by `-model-worker`; the
`-evaluator` above still lifts the clauses:

```console
$ csdfreplweb -model-worker model/wasm -prose ja=a.ja.puml a.puml > a.html
```

### Default glues

The default glue of a language LANG is the command `csdfglue-LANG` found
on the PATH, started with no argument. A tool starts it for a language
the run needs, one that a diagram it reads records or a prose version
records (`-evaluator`), for which no glue is given to the option. It starts the default glue when it first
meets the language, and keeps it, for every diagram of that language, to
the end of the run, as it keeps a glue given; it starts none for a
language the run does not need.

A default glue whose command is not on the PATH, that fails before it
answers hello, or whose hello reports a language other than LANG is
refused with exit 2, naming the language and the command looked for. A
diagram that records no language has no default glue: a tool that needs
a glue to read it refuses it with exit 2, saying to record the language
by `csdflint -rewrite`. For such a diagram `-rewrite` needs one glue
given by `-evaluator`, and writes the `CSDF-LANGUAGE` of its LANG,
whether or not it writes a marker, refusing two or more glues given with
exit 2, which leave the language to write undecided; for a diagram
recording a language it takes the
default glue of that language as any tool does
(docs/NO_BUILTIN_SYNTAX.md, The language of a CSDF).

So a glue given to `-evaluator` for LANG takes the place of
the default glue of LANG, and of no other; the defaults of the other
languages stay. No option turns a default glue
off, and none is needed: a default glue is started only for a language
the run needs, which no glue given serves, and without it the run is
refused.

The rule names no language: a glue of a third party installed on the
PATH as `csdfglue-LANG` is a default glue as the bundled ones are, and
the bundled ones are not set apart from it (Consistency). A default
glue is always that command, started as a process; no tool starts a
glue in its own process, the bundled ones included.

Rationale. A run whose glues are those of the languages its diagrams
record names nothing a tool could not find: the language is recorded in
every diagram, and the glue of a language is named after it. The
combination of existing features, a wrapper or an alias giving every
bundled glue by a repeated `-evaluator`, serves any language a diagram
records, but starts every glue it names on every run, fails where one of
them is not installed, and has each load its definitions; the default
starts the glue of a language only when a diagram records it. A
pipeline is then predictable from its command line, the languages its
diagrams record and the `csdfglue-*` commands on the PATH, not from its
command line alone.

A language, wherever it is read (a `CSDF-LANGUAGE` directive, a glue's
hello, `-prose LANG`, `-target`), is a word matching
`[a-z0-9][a-z0-9-]*`; any other is refused with exit 2. The LANG of
`-evaluator` and `-prover` is such a word too.

Rationale for LANG=CMD. A glue's language is the user's to say, on the
command line, not the tool's to learn from the glue: a glue chosen by
the language its hello reports, given for one language but reporting
another, would leave that language to its default glue without a word,
the glue given unused. With the language written beside the glue, a
mismatch is refused, and a tool starts only the glues of the languages
the run needs, not every glue given to learn its language.
`-prose-evaluator LANG=CMD` named a glue so before this record.

**Security.** The command name is made of the language a CSDF records,
which is the file's text. The grammar above leaves it no path
separator and no leading `-`. The command is looked up on the PATH only:
a PATH entry that is not absolute, such as `.` or an empty entry, is
skipped and the lookup goes on with the next entry, so a diagram starts
only a `csdfglue-*` the user installed. That glue never reads the file
of its convention by itself (Definitions), so a checkout from elsewhere
runs none of its definitions by starting a default glue.
`csdfiremit`, for `emit`, names the file of the
convention to the glue as DEFS, which the glue carries into the package
without running it; the user's own `go build` and the model built run
it, as `make` in a checkout does (docs/COMPILED_MODEL.md, The generated
package).

Nothing else of the current directory runs: a glue looks up the commands
it runs (the interpreter, `go`, the Lean glue) by the same rule of the
PATH, skipping an entry that is not absolute; csdfglue-python runs its
interpreter isolated from the current directory (Python's `-I`, which
adds `-P`, leaving the current directory off `sys.path`, to the `-E -s`
the launcher gives today, csdfbmc/embed.go), so neither a module there
nor the user's site directory is imported, and a
DEFS imports no file of the directory (a definition of another file is
another DEFS, given as an argument); csdfglue-go builds in its cache
directory, outside any module or workspace of the current directory
(`GOWORK=off`) and with the toolchain it finds (`GOTOOLCHAIN=local`).

### Bundled glues

Each glue a release bundles is a command of its own, named
`csdfglue-NAME`, NAME the `language` of its hello, as `CSDF-LANGUAGE`
records it:

| Command | Language | Services | Answers `lint` |
|---|---|---|---|
| `csdfglue-python` | `python` | evaluation, rendering, checks | yes |
| `csdfglue-go` | `go` | evaluation, rendering, checks, emit | yes |
| `csdfglue-isabelle` | `isabelle` | proof, rendering, emit | no |
| `csdfglue-lean` | `lean` | proof, rendering, emit | yes |
| `csdfglue-ja` | `ja` | rendering | yes |
| `csdfglue-en` | `en` | rendering | yes |

csdflint asks `lint` of every atom (docs/GLUE_PROTOCOL.md), through
the glue of the language a file records, given or its default, with no
glue named; of a glue answering no, or of none found, it says the atoms
are not checked (`atom-language-unchecked`).

csdfbmc.python_glue is csdfglue-python, running the Python sources the
binary carries. csdfglue-isabelle runs the Isabelle glue, written in
Isabelle/ML (csdf/glue/isabelle), which the binary carries too and runs
on the heap of HOL, by `$CSDF_ISABELLE`, else `isabelle` on the PATH. It
asks that isabelle its release (`isabelle getenv -b ISABELLE_IDENTIFIER`)
and runs only on one of isabelle.Releases, by the tool the row names
(`ML_process` on Isabelle2025-2); another release is refused with exit 2
before hello, naming it. The CI tests the glue on every row. It reads an atom with Isabelle's own inner syntax
(Syntax.tokenize, Syntax.parse_term). It renders as csdfglue-isabelle-noprover
renders, byte for byte, and lifts every FORM back to itself, as
it does; an atom it refuses, it refuses too, though in words of its own.
csdfglue-lean runs the Lean glue, a program of Lean 4
(csdf/glue/lean) answering every request as csdfglue-lean-noprover
answers it, byte for byte, but for `lint`, which it alone answers and
lists in hello, and `lift`: it cuts an atom into tokens with Lean's own
lexer (Lean.Parser.tokenFn), in Init alone whatever DEFS holds, and lifts every
FORM back to itself as csdfglue-lean-noprover does; an atom it refuses,
it refuses too, in words of its own, but for a spelling Lean reads
otherwise, such as a string's escapes, which it reads as Lean does. A command of DEFS that does not parse makes `lint`
answer an error naming DEFS. The binary cannot carry it, so `go install`
and a release give only the command that runs it: build it with `lake
build` in csdf/glue/lean of a checkout, on the toolchain its
`lean-toolchain` pins, and put `.lake/build/bin/leanglue` on the PATH as
`leanglue`. csdfglue-ja and
csdfglue-en are written in Go (csdf/glue/nl) and need no Python; they
answer every request as csdfbmc.nl_glue answers it, byte for byte. A
glue of a third party is a command speaking the protocol, named by the
same convention, and is given to the tools as the bundled ones are:

`csdfglue-isabelle-noprover [DEFS]` and `csdfglue-lean-noprover [DEFS]` are
the proof glues that need no prover, one command for each prover as
csdfglue-ja and csdfglue-en are for their languages, both written in Go
(csdf/glue/noprover): each answers defs and define as the glue of its
prover does, and renders and lifts the markers by their spelling alone,
reading nothing with the prover; they are the reference those glues are
tested against, writing their conformance answers. Their names are not
`csdfglue-LANG`, so neither is a default glue: the default of `isabelle`
and `lean` stays the glue that reads with the prover, and one without the
prover is named by `-prover`.

```console
$ csdfparallel -evaluator 'python=csdfglue-python defs.py' a.puml b.puml
$ csdfirbmc printer.json checks.json --evaluator 'go=csdfglue-go defs.go'
$ csdflivelockfree -target isabelle -prover 'isabelle=csdfglue-isabelle CsdfDefs.thy' -o obligation a.puml
$ csdfpromote local.puml global.puml
```

A setting of a glue's own is its option, given in the command line
`-evaluator LANG=CMD` names, never an option of a tool nor an environment
variable: a variable would seem to act on a glue given otherwise, which
does not read it. What the PATH already chooses takes no setting at all:
a glue written in Python runs by the `python3` on the PATH, csdfglue-go
builds with the `go` on the PATH (until evaluation moves to the emitted
model, #515 6.1, after which it runs no go), and csdfglue-lean runs the
`leanglue` on the PATH. How an emitted model is built and where it runs,
natively, as WebAssembly or in Pyodide, is the user's to choose, not a
glue's setting. The variables read are only `CSDF_CACHE`, the root every
command keeps its cache under, and `LEAN_SYSROOT`, Lean's own:

| Variable | Read by | Meaning |
|---|---|---|
| `LEAN_SYSROOT` | the Lean glue | the toolchain whose Init it parses atoms under; default the one it was built with |
| `CSDF_CACHE` | every command keeping a cache | the root of the caches, each command's under a directory named after it; default the user cache directory (Go's `os.UserCacheDir`) |

csdfglue-go compiles the atoms it is asked of with its definitions, as
csdf/compile does (docs/GO_GLUE.md, Compilation), and keeps the
result under `$CSDF_CACHE/csdfglue-go`; the tools neither build nor cache
anything of a glue.

This holds: the user builds a model (docs/COMPILED_MODEL.md, The
generated package).

A glue may answer through a language model, such as a natural-language
glue backed by an `llm` command evaluating prose atoms to animate a
specification in the REPL, or a proof glue answering `define` by
translating a prose atom into a term of the prover. The protocol does not
tell such a glue from another; no hello field marks it. Its model and
command are its own options or environment (`csdfglue-ja --llm CMD`); the
tools know none.

A model of natural language evaluated just in time is the exception: its
language model is `CSDF_LLM`, read by the main the glue's `emit` writes,
which no tool knows either (docs/COMPILED_MODEL.md, Constructors and the
oracle).

### Definitions

Every glue is run as

```
csdfglue-NAME [DEFS...]
```

DEFS being text in the glue's language, written by the user, that the
glue puts before what it evaluates, as a header. No glue parses DEFS and
no tool reads or generates it:

| Glue | DEFS | How it is put first |
|---|---|---|
| csdfglue-python | one or more `.py` files, such as `csdf-defs.py` | executed, in order, into the namespace the atoms are evaluated in |
| csdfglue-go | one or more `.go` files of package `defs` (files, not a directory) | compiled with the functions generated of the atoms |
| csdfglue-isabelle | one theory file, header included, such as `CsdfDefs.thy` | returned by `defs`; the skeleton imports it (Proof definitions) |
| csdfglue-lean | one Lean module, `import`s included, such as `CsdfDefs.lean` | the same |
| csdfglue-ja, csdfglue-en | none; a DEFS is refused | |

No tool reads or generates DEFS, with one exception and one
clarification (docs/COMPILED_MODEL.md): `emit --aot` of csdfglue-ja and
csdfglue-en generates stubs that become DEFS of the target language,
filled in by the user, while those glues still refuse DEFS of their own;
and `csdfiremit` locates the file of a glue's convention by the name
`csdfglue-NAME --convention` prints and passes its path on, neither
reading nor parsing it.

A glue reading definitions has a file of its convention:
`csdf-defs.py` (csdfglue-python), `csdf-defs.go` (csdfglue-go),
`CsdfDefs.thy` (csdfglue-isabelle) and `CsdfDefs.lean` (csdfglue-lean),
named after the theory or module DEFS is.
The convention is the glue's, written in its help; no tool knows it. A
glue never reads the file of its convention by itself: its DEFS are the
files given as its arguments, and a glue started with no argument has
no DEFS. Below, "without DEFS" means a glue given no DEFS.

Every `csdfglue-NAME` takes `--convention`, printing the name of the
file of its convention, or nothing when it has none, and exiting 0,
serving nothing and loading no file. `csdfiremit`, for `emit`, and only
when the command line of `-evaluator` is a
command's name with no argument, asks it, and names the file found in
the current directory to the glue as DEFS; a glue refusing
`--convention` as unknown has, to csdfiremit, no file of the convention
(docs/COMPILED_MODEL.md, The generated package).

Until the evaluation services of the glues (`guard`, `evaluate`,
`checks`, used by csdfirbmc `-evaluator`, the REPLs and `-checks`) are
removed (#431, #515), a run that needs definitions there names them as
the glue's arguments, as
`-evaluator 'python=csdfglue-python csdf-defs.py'`; such a run is
explicit, as running a checker is.

Rationale. A glue runs no definitions the user did not name to it, and
once the evaluation services are removed it runs none at all: `emit`
carries DEFS and the data of the checks into the package it writes, and
they run only by the user's own `go build` and by the model built, as
`make` in a checkout. Since no glue loads the file of its convention
implicitly, no tool starting a glue (csdflint starts the default glues
on its own) can run it, and no consent is asked; a glue has no
`--allow` and keeps no record of files allowed. The file names of the
conventions are the tools' own, so that a file written for another
purpose is not taken by chance: `csdf-defs.*`, and for a prover
`CsdfDefs.*`, since a theory or module is named after its file.

The workflow is: the user writes DEFS, as the file of the glue's
convention or under a name of their own, passed as `csdfglue-NAME DEFS`,
the CMD of `-evaluator` or `-prover` (csdfiremit passes the file of the
convention itself); the glue loads DEFS when it starts,
and fails then, with exit 2 and before answering hello, on any error in
them; the tool sends atoms and the glue answers. A user starts from an
empty DEFS, or none, and adds the names the glue or the prover reports
undefined; no command writes a scaffold of DEFS.

DEFS is optional. It is used only by the services that need it,
evaluation, checks and proof, but a glue reading definitions loads it
when it starts (csdfglue-python executes it, csdfglue-go compiles it, a
proof glue reads its text), whatever it is asked: a DEFS that does not
load fails every run starting
that glue, one that only renders among them. Without DEFS a glue
still renders and lifts; an atom calling a name no DEFS defines is an
error of evaluation, naming it and the files of DEFS the glue read, or
saying it read none, so that DEFS not given is told from a definition
missing. A glue providing
no service that reads definitions refuses any DEFS.

### Proof definitions

A proof glue answers two requests of definitions:

```
{"op": "defs"} -> {"files": {BASENAME: TEXT, ...}}
{"op": "define", ...} -> {"definition": TEXT}
```

DEFS of a proof glue is a theory of its own, header included: an
Isabelle theory file (`CsdfDefs.thy`, `theory CsdfDefs imports Csdf_Value
"HOL-Library.FSet" begin … end`) or a Lean module (`CsdfDefs.lean`,
`import CsdfValue` among its `import`s). `defs` answers each DEFS file
verbatim under its base name, `{}` without DEFS; the glue reads no DEFS,
and refuses at start, with exit 2, a DEFS whose base name is not a name
of a theory (Isabelle) or a module (Lean), or is the base theory's.

A skeleton is three theories, or modules, written as files under one
directory:

- **the base theory**, `Csdf_Value.thy` (Lean `CsdfValue.lean`): the
  value type (`val`, `Val`), the definitions of csdf/obligationir's
  ValPrelude and the builtins of maps written into every obligation,
  `csdf_in` and `csdf_index` among them, with their lemmas. Its text
  depends on the target alone;
- **DEFS**, the files `defs` answers, unread, each importing the base
  theory when it uses the value type or those builtins;
- **the obligation**, importing the base theory and every DEFS theory,
  then declaring the rest: a builtin written only when the diagram uses
  it (`csdf_update`, `csdf_at`, …), the constants `define` defines and
  the theorem.

The prover reads DEFS as a theory of its own and reports its errors
there; the glue resolves no dependency between DEFS theories, which
import one another as the prover's imports say.

The obligation tools (csdflivelockfree, csdfrefinement, obligationirc)
writing `-target isabelle` or `lean` write the three under `-o DIR`, a
directory new or empty, as csdfiremit writes an emitted model;
`-target ir-json` stays one JSON on standard output. For Isabelle the
directory carries a `ROOT` of a session listing the obligation, and for
Lean a `lakefile.toml` of a package requiring Mathlib (and
lean-csp-prover for a refinement) whose library is the directory, so
each is built by the prover's own tool in DIR. A session or package DEFS
imports beyond those is the user's to add. Without `-o` a prover's
target is refused with exit 1, never written to standard output. Nothing
is built.

`define` is as today: for an atom, its text, and for a function of the
environment, the text of its call (`Waste($_0)`), each hole replaced by a
parameter. A constant of the skeleton is thus defined by calling the
user's definition: `atom_Waste_0 v = Waste v`. A name defined by DEFS is
the user's; a name of the skeleton is the tool's, under the prefix
`csdf_` (`csdf_atom_`, `csdf_fn_`, `csdf_type_`, `csdf_state_`,
`csdf_field_`, `csdf_v_`, and the `csdf_*` predicates), Mangled after it
(csdf/obligationir, spell.go), and DEFS defines no name beginning
`csdf_`. The value type and the builtins keep their names (`val`, `Val`,
and the others ValPrelude defines): they are reserved, DEFS uses them
and defines none of them; `Csdf_Value` and `CsdfValue` are reserved as
names of theories. So the two never meet. A function or type `define`
leaves undefined stays declared under its `TODO(csdf)` marker.

Rationale. Consistency: DEFS of every glue is a file of its language as
the user would write it alone, imports included. A Python or Go DEFS
imports what it needs; an Isabelle theory can import only in its header,
so DEFS written after the skeleton's header could import nothing
(`HOL-Library.FSet`, say). As a theory of its own it imports as any
theory does, and the base theory gives it the value type and the
builtins it read before. The answer of `defs` has the shape of the
answer of `emit`, files by path, and the directory the shape of
csdfiremit's output. Maintainability: no glue and no tool parses DEFS to
move its imports; the base theory is fixed text per target, so the split
moves no spelling out of csdf/obligationir.

Planned (docs/PROOF_MODEL.md, #529): a proof glue answers `emit`, as a
program glue does, with the model theory in its base library's
vocabulary, and a new request `obligation` with the theorem and the
build files; the skeleton is then the glue's, not csdf/obligationir's,
and `-target`, `ir-json` and obligationirc go at the major release.

### Checks data and checks code

The checks module is split in two.

The **checks data** is one JSON file, of no language, that csdfirbmc and
the REPL family take: csdfirbmc as its second argument, where it takes
the checks module now, the REPL family by `-checks FILE`:

```
{
  "csdf-checks": 2,
  "types": {TYPE: FUNCTION, ...},
  "symmetric": [TYPE, ...],
  "ghosts": [{"name": NAME, "initial": FUNCTION,
              "updates": {EVENT: FUNCTION, ...}}, ...],
  "invariants": [{"name": NAME, "holds": FUNCTION}, ...],
  "environment": {ATOM-FUNCTION: true | false
                  | {"decide": FUNCTION} | {"apply": FUNCTION}, ...}
}
```

- `csdf-checks` is the version of this schema, 2; a tool refuses another
  with exit 2.
- FUNCTION is the name of a function of the glue's DEFS. The data holds
  no value: what a diagram takes from outside, a type's values, a
  sample, a ghost's initial value, a function of the environment, is
  defined in DEFS, as #623 put the environment there (#606).
- A type of `types` is named by the function of no parameter giving its
  DOMAIN, built in DEFS by the helpers of the glue's language (Types in
  DEFS). A ghost's `initial` is named by the function of no parameter
  giving its initial value.
- `symmetric` names types of `types`; another is refused.
- `ghosts` and `invariants` keep their order. An update, an invariant and
  a function of the environment given by code is named by FUNCTION; the
  names it reads are the names of that function's parameters, as a
  Python function's are today.
- `environment` is keyed by the function of an atom (`clause.FunctionOf`:
  its text with each hole written `$_N`). `true` and `false` give it that
  value, and `decide` or `apply` names the
  function of the DEFS that decides it as an atom or applies it as a term.
  An `apply` gives the value of an atom in value position (Atoms in value
  position) that the environment declares, in place of the glue's `term`,
  as `decide` gives the truth of one in predicate position in place of
  `guard`.
  A function is given here or defined in the DEFS of the glue (the AOT
  stubs directory is DEFS too), the key left out; `null` is refused when
  the data is read, as `None` in a checks module is. Changing a value
  means emitting the model again.
- Every key is optional but `csdf-checks` and `types`; an unknown key is
  refused.

#### Types in DEFS

A DOMAIN is what a type's function gives, built by the helpers of the
glue's language: the values of csdfbmc.values in Python, of package
csdf/bmc/checks in Go (docs/GO_GLUE.md, TYPES):

| DOMAIN | Python | Go |
| --- | --- | --- |
| the values listed | `("a", "b")` | `checks.Listed(Str("a"), Str("b"))` |
| a sample of values and those beyond it | `sample(values, beyond)` | `checks.Sample(values, beyond)` |
| records of fields, in order | `record(x=XS, y=YS)` | `checks.Record(checks.Field{...}, ...)` |
| records never listed | `on_demand_record(x=XS, y=YS)` | `checks.OnDemandRecord(...)` |
| partial maps of at most n keys | `partial_map(KS, VS, n)` | `checks.PartialMap(ks, vs, n)`, n `-1` for every size |

A type built of another calls that type's function, so it has the
other's values. The glue answers each type as a DOMAIN of JSON (The
checks request), which the tools read as csdf-checks 1 read `types`:
the grammar is unchanged, moved from the data to the answer. The values
are written as the language writes them; a
glue answers them as the evaluator protocol writes a VALUE
(csdfbmc/protocol.py). A sample is a bound of exploration, which only
BMC and the animation walk; a prover glue's DEFS gives a type its values
and no sample (docs/PROOF_MODEL.md, Types). What the helpers refuse
(docs/GO_GLUE.md, The checks module: a sample with no value beyond it,
a record or partial map of an on_demand_record, the type `any`, ...) is
refused when the glue answers `checks`.

Rationale. Consistency: every value a diagram takes from outside is
defined in DEFS, in the language that reads it, as the functions of the
environment are; a glue maps no JSON to its own literals. Functionality:
a type may use the values of its language (an enumeration, a constant of
DEFS), and a proof's types never come from a sample.

#### The checks request

The **checks code**, the functions FUNCTION names, is in the glue's DEFS
and answered over the protocol: the `checks` request carries the checks
data, and the glue answers what its DEFS gives of it:

```
{"op": "checks", "data": CHECKS-DATA}
-> {"types": {TYPE: DOMAIN, ...},
    "ghosts": [{"name": NAME, "initial": VALUE,
                "updates": {EVENT: READS, ...}}, ...],
    "invariants": [{"name": NAME, "reads": READS}, ...],
    "environment": {ATOM-FUNCTION: "function", ...}}

DOMAIN = {"values": [VALUE, ...]}
       | {"sample": {"values": [VALUE, ...], "beyond": DOMAIN}}
       | {"record": [{"name": FIELD, "domain": DOMAIN}, ...]}
       | {"on_demand_record": [{"name": FIELD, "domain": DOMAIN}, ...]}
       | {"partial_map": {"keys": DOMAIN, "values": DOMAIN, "size": N | null}}
       | {"type": TYPE}
```

- `types` gives each type of the data the DOMAIN its function gives,
  written by the glue; VALUE is a value as the evaluator protocol writes
  it (csdfbmc/protocol.py). `{"type": TYPE}` is the domain of another
  type of `types`, the same values; a TYPE `types` does not give and
  types referring to themselves in a cycle are refused. A record's
  fields are a list, in the order they are written. `size` null is every
  size. What the helpers refuse is refused when the tool reads the
  answer, as when the glue builds it.
- `ghosts` gives each ghost's initial value, the value its function
  gives.
- READS and `environment` are as before: what each update and invariant
  reads, and the functions of the environment the DEFS give.

The tools read the types and the ghosts' initial values from this
answer, never from the data. The glue refuses a FUNCTION its DEFS does
not define, and a type's or a ghost's function that does not give a
DOMAIN or a value. `type_values("T")` in Python and `TypeValues("T")` in
Go enumerate the type the data's FUNCTION for T gives (docs/GO_GLUE.md,
TypeValues); `decide`, `apply`, `ghosts`, `invariants` and
`module_symmetric` are answered as today. Checks naming no function of
updates, invariants or the environment tell no IDs apart: no code of
them reads one, so `--symmetry` asks nothing of them. A tool sends
`checks` before any request of evaluation, to every glue whose hello
supports it: the atoms may read the types by `type_values`, and the
types and initial values come from no other place.

#### The obligation tools

Until docs/PROOF_MODEL.md step 2 (#529), the obligation tools
(csdflivelockfree, csdfrefinement, obligationirc) read checks data of
`csdf-checks` 1, whose `types` give each type a DOMAIN in JSON, to
define a type of the skeleton from its values, and nothing else of it:

```
{"csdf-checks": 1, "types": {TYPE: DOMAIN, ...}, ...}
```

DOMAIN as the `checks` answer writes it. csdfirbmc and the REPL family refuse `csdf-checks` 1, and the
obligation tools refuse 2. Planned (docs/PROOF_MODEL.md, Types): a
proof's types come from the proof glue's DEFS, the obligation tools ask
it by `obligation`, and `csdf-checks` 1 is no longer read.

### Boundaries

A glue may answer the optional request `boundaries`, declared in its
hello's `supports`, for test selection (MC/DC and the on-off point
method) of a guard:

```
{"op": "boundaries", "role": "guard", "atom": ATOM}
-> {"tree": TREE} | {"tree": null}

TREE = {"or": [TREE, ...]} | {"and": [TREE, ...]} | {"not": TREE}
     | {"leaf": {"atom": ATOM, "points": [{"on": [VALUE, ...], "off": [VALUE, ...]}, ...] | null}}
```

The glue reads the atom's text in its language, as it does to evaluate
it, and answers its truth structure (`||`, `&&`, `!` in Go) as a tree
whose leaves are its conditions. A leaf gives values of the atom's holes
on its boundary (`on`) and just off it (`off`), each a valuation of the
holes in order: for `x == c`, `c` and one value other than `c`; for
`x < c`, the values on either side of `c`; for a truth, the other truth;
for an enumeration, only the literals the diagram writes; `null` when the
glue cannot tell, such as for a call of a function of DEFS, a
quantifier or a comparison of two holes. A hole the leaf does not read
is `null` in its valuations, constrained by no leaf: the tool fills it,
as the tool owns the domain; `x == 3` over the holes x and y gives
`{"on": [3, null], "off": [4, null]}`. A chained comparison
`a < x < b` is the `and` of its pairs, and a membership of a literal
collection `x in (c, d)` the `or` of `x == c` and `x == d`, `not in` the
`not` of it. Every leaf has `atom`, its condition as a text in the
glue's language: the leaf's subexpression, or for a rewritten leaf the
pair of the chain or the `x == c` of the membership. Its holes are the
original atom's holes, spelled alike and reading the same arguments, so
the original atom's values apply: `{"op": "guard", "atom": ATOM,
"values": ...}` evaluates the leaf. Tools do not read the text; they only
send it back to the glue in `guard`. A glue draws no value from a type's domain and reads no DEFS.
It answers `{"tree": null}` for an atom it does not read, which the tool
takes as one leaf without points, and for a request whose `role` is
`post`: a post is no decision. A tool asks only of an atom: a conjunct of
a guard that is not an atom, such as an ∃, is one leaf, not asked.

The tree is an answer for selecting tests, not a lifted form: no tool
checks or proves with it, and it adds no construct. Which leaves to make
false (MC/DC) is the tool's choice, not the glue's: it does not depend
on the language.

### Atoms in value position

A term of a construct may be an atom of the glue's language: a lifted
`{"term": ATOM}` (docs/GLUE_PROTOCOL.md, Lifting) stands where a value
stands, as an `{"atom": ATOM}` stands where a truth stands. A glue of
evaluation whose `lift` answers such a term, and every tool reading what
it lifts, accept it in value position as they accept an atom in predicate
position:

- a tool sees an opaque term over the atom's arguments, reading neither
  its text nor what it calls, and passes it through a composition, a
  hiding, a promotion and a lift as it passes an atom;
- the glue evaluates it, by `term` (`{"op": "term", "atom": ATOM,
  "values": ...}`), as it evaluates an atom by `guard`;
- an obligation skeleton declares it, as it declares an atom in predicate
  position, a constant of its arguments, and the proof glue gives it by
  `define`.

No form tells a call of a function of DEFS apart from a call of a builtin
or any other expression of the language: `pair($a, $b)` in
`$id == pair($a, $b)` is one expression whatever `pair` is.

A glue of rendering only, such as csdfglue-ja and csdfglue-en, neither
lifts nor evaluates; it keeps refusing to render a term of another
language, which a natural language has no expression for.

Through `emit`, csdfglue-ja and csdfglue-en give a model just in time,
evaluated through a language model, and stubs ahead of time
(docs/COMPILED_MODEL.md, Constructors and the oracle, Stubs ahead of
time); they still evaluate no request of the protocol.

Rationale. Consistency: no new form is added, and an atom in value
position is handled as an atom in predicate position is, by every tool
and every glue of evaluation alike. Maintainability: DEFS stays a header that a glue
puts before what it evaluates, never parsed, so a lift does not depend on
DEFS and no glue keeps a list of names telling its definitions from its
builtins.

### Emitted models

A glue may provide the optional service `emit`, declared in its hello's
`provides`: it writes the diagram's state-transition model as source of
its language, with the atoms, DEFS and the checks data, and a main
program running it:

```
{"op": "emit", "diagram": IR, "checks": CHECKS}
-> {"files": {PATH: TEXT, ...}}
```

A proof glue provides `emit` too, answering the model theory or module
(docs/PROOF_MODEL.md, The model): csdfglue-isabelle-noprover,
csdfglue-lean-noprover, csdfglue-isabelle and csdfglue-lean do, for the
shapes of its step 2, and refuse the others by name, csdfglue-isabelle and
csdfglue-lean answering as their reference glue does, byte for byte.

The glue writes source only; the user builds it with the language's own
tools, outside puml-parallel, and runs it. The model is read by a driver,
a native package of the language that explores the model and prints
csdfirbmc's JSON report, taking csdfirbmc's options of the exploration. A
state costs no request, and no tool knows the language.

The glue writes source only, and the user builds it, with the toolchain
and flags they choose (docs/COMPILED_MODEL.md, The generated package).

The files are the model compiled into a native package of the language:
the diagram's transitions (its edges, guards, posts, start and end
edges), its input functions (`CSDF-INPUTS`, found by name from the
channel after S7′ of docs/NEXT_STATE_FUNCTIONS.md) and the checks data (the
types, the invariants, the ghosts, the environment and the needs) are
source of the language calling the atoms and DEFS directly, and the
driver is called from that package. Nothing of the diagram or of the
checks data is read or interpreted when the model runs: the files hold
neither the diagram's JSON nor the checks data's, and no table of types
is global to the process; the values of each type are a generated
package of types the definitions reach. This is what makes a fast
bounded model checker possible in a compiled language that has no eval,
and it is the direction of every glue's `emit`, Go's and Python's alike,
not an optimisation of one.

The Go `emit` writes the transitions as code, edge shape by edge shape:
the package `csdfmodel` holds each edge's guard and post, and the start
post, as a Go function of the values of a step, calling the atoms and
the definitions directly and asking the environment of the functions the
checks data declares, and csdf/bmc/emitted assembles the parts of the
model of them and of the checks module. The checks data and the values
of each type are code too: the checks module's `Module` builds its
domains, ghosts, invariants and environment of Go literals and calls of
the definitions, and `TypeValues` returns tuples built by Go calls,
neither decoding JSON nor holding a variable of the package
(docs/GO_GLUE.md, Checks data as code). The shapes written are an edge
of received fields, each of the values the inputter gives, those an
input function gives (`@inputs`, `CSDF-INPUTS`) of its valuations and
the rest of their types; a sent field, the variable of its source of its
name; a guard of atoms, of functions of the environment, of `@inputs`,
testing the fields against the valuations again, of `@eq` and `@ne` and
of the builtins of maps over names, literals and entries `m[k]`; a post
of atoms, `@eq` and `@empty` giving variables after the step, of
promotion's `@frame` with each key it opens put by `@at` at a state, the
instance the record of the fields its state holds, each given by `@eq`
or a post's atom of `m'[k].f` or left to the chooser, or removed by
`@notin`, the rest left to the chooser, and of further conjuncts testing
the values after it; and the end edges. An entry `m[k]` and a field
`t.f` are read by a test, a value of a post and the inputs of an input
function alike, as the walk reads them (`builtins.Field`, a field
another state of an instance's family observes missing): one missing
fails a test and gives a post no successor; one missing in the inputs
of an input function violates its precondition, the result unspecified
(an emitted model answers `emitted.ErrMissing` once the conjuncts of the
guard reading no field an input function gives held). The definitions
see an instance as the walk shows it (`value.Visible`). Every other
shape, `apply`, `∃`, `any_value`, an entry or a field read elsewhere,
as by `@frame`, and the term `f(t)`, is refused by a
`compile.ShapeError` naming it rather than interpreted; a next-state-func
post, which the IR of #531 gives (`post_mode`), is written by S4′ of
#512, the walk not evaluating it either, and the internal `apply` it is
today is removed by S0′ (#651). The adapter that presented the walk as a model
(`explore.AdaptOpen` over `inprocess.Model`) is removed (#515, step
1.6): every model a driver reads is emitted.

The definitions and the atoms reach the types by a name the generator
puts in their scope, `TypeValues("T")` in Go and `type_values("T")` in
Python, the same name in both, which no definition defines and which
takes no argument. In Go it is a function of the package of the
definitions, written by the compiler, backed by the generated package of
types, which imports nothing of the definitions: the definitions and the
atoms depend on the types, the model on both. Every Go build reads its
types so: the emitted model, the evaluator over the protocol, compiled
of the checks data the `checks` request carries, and csdfirbmc's
executable; of a checks module written in Go the compiler builds and
runs a program that writes its types (`checks.WriteTypeLists`). A
Python glue's `type_values` reads the types of its session, given by the
`checks` request; nothing holds types for the process.

The planner of csdf/bmc/explore does not run when the model is emitted:
every value of a step not fixed by the state comes from the sources the
transitioner is given (docs/COMPILED_MODEL.md, The model), so a field a
guard's equality determines is drawn of the inputter as any other and
the guard decides.

The walk of csdfirbmc go (gocheck's walk and `inprocess.Walk`) is removed
(#515, step 1.8): `csdfirbmc go DIAGRAM DEFS-DIR MODULE` is refused, and a
diagram in Go is walked by its emitted model (Migration). `csdfirbmc go
next` and the WebAssembly of `gocheck.Host` stay until the animation
driver replaces them. The conformance suite takes its expected reports
from the emitted models alone.

The model is the labelled transition system of the diagram, given as
three parts:

- **initial states**: the states the diagram starts in, the start edge's
  post applied and the ghosts at their initial values;
- **the transitioner**: given a state, the pairs of an event and the
  state after it, τ and ✓ among the events; an edge receiving fields
  contributes a pair for each tuple of their values the inputter gives,
  the pairs of all tuples flattened into one answer, and an event
  carries the values of the fields the model chooses (`!x`);
- **the inputter**: given a state and a channel, the tuples of values of
  the fields it receives, as the input functions of today answer them.

A state shows its control state, its variables and its ghosts, which the
report prints. After ✓ a state has no pair and is not a deadlock; a
deadlock is a state with no τ pair, no ✓ pair and no other pair.

Each part answers a list in a language for bounded model checking, its
order the order of exploration, and a set in a language for proof, which
may be infinite. Every part, each further part included, answers alike
when asked from several threads at once, as a driver asks it of the
states it expands at once. Further parts follow; a model that has nothing of one
gives it empty rather than leaving it out, so a driver reads every part
of every model and never asks whether a model has one:

- **the state space**: the type of the states, for a language that
  declares it;
  From docs/COMPILED_MODEL.md the state space is a part of every model,
  whatever its language: the schema of the states and the values of
  each type (`Schema`, `Values`).
- **the alphabet**: the events the model may engage in, by channel and
  fields, the channels it names those the inputter is asked of;
- **edge labels**: the edge of the diagram's IR each pair of the
  transitioner comes from, by its index, with each edge's variables read
  and written, its ghost updates and
  whether it is a self-loop, and the symmetric types and their
  permutation of a state, the material from which the driver decides
  partial-order reduction, symmetry and the statistics of edges, and
  from which a witness search, selecting the transitions of an edge,
  tells the edges apart. The semantics observes events only, so this part
  is material for the driver, not a part of the meaning;
- **invariants**: predicates over a state, from the checks data and DEFS;
  none broken of checks data giving none;
- **beyond the sample**: for a stuck state, whether an edge or ✓ is
  enabled by a value of a received field outside the inputter's sample,
  from which the driver tells a sample's bound from a deadlock; none
  enabled of a model with no sample;
- **removed**: the variables each pass over the diagram removed from it,
  by the pass's name, which the report says; none of a diagram no pass
  changed.
- **independent**: the maps whose instances move independently in each
  control state, as the pass `csdfirbmcshrink -por` annotates the diagram, which a
  driver's `--por` reduces by; none of a diagram it did not annotate.
- **symmetric**: the representative of the renamings of a state, by the
  symmetry the pass `csdfirbmcshrink -symmetry` annotates the diagram with, which a
  driver's `--symmetry` stores a state by; none of a diagram it did not
  annotate. The annotation is the declaration of `SYMMETRIC` as written,
  unjudged: a wrong one makes `--symmetry` unsound, and `csdflint
  -checks` judges it (step 7).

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

Its report is csdfirbmc's. An emitted model asks no `decide`, `apply`,
`ghosts` or `invariants` request; those stay requests for a tool walking
over the protocol, as do `guard`, `post` and `inputs` of a tool asking
of one clause at a time (csdfirbmc over the protocol, the REPL family),
which keeps evaluation by the glue.

Transitional: from docs/COMPILED_MODEL.md the REPL family reads the
built model and asks no `guard`, `post` or `inputs`, and once Python's
`emit` is compiled no tool asks a glue to evaluate.

csdfiremit sends the request to the glue of the diagram's language and
writes the files under a directory.

In Go the model is one interface of every part, each further part a
method a model having nothing of it answers empty; a new driver reads
any model of the interface. The emitted package implements it, its
control states and edges written as code of Go, and is its only
implementation. The first driver takes `--max-states` and `--jobs` and prints csdfirbmc's
JSON report; it takes the other options of the exploration as step 7 of
Implementation order adds them, refusing each until then. The witness
search, a second driver (Drivers), takes `--witness DIR` and writes
traces in place of the report; csdfirbmc does not take `--witness`. csdfglue-go
provides `emit`, its files a Go package
importing the interface and the driver (csdf/bmc/model and
csdf/bmc/godriver). csdfglue-python will gain `emit` and a driver of
Python (planned), its files a Python package of the same shape:

```console
$ csdfiremit -evaluator 'go=csdfglue-go defs.go' -o model printer.json checks.json
$ (cd model && go build -o check .) && ./model/check
```

From docs/COMPILED_MODEL.md the module has a main per driver, which the
user builds; `csdfiremit` also asks for stubs ahead of time:

```console
$ (cd model && go build -o bmc ./cmd/bmc) && ./model/bmc
$ csdfiremit -evaluator csdfglue-ja --aot go -o model printer.json checks.json
```

A driver of another language is a package of that language and an `emit`
of its glue. Every driver printing csdfirbmc's report passes the
conformance suite: models and the
reports expected of them, kept in the repository; a driver's report of
each must equal the expected one.

The measurement of step 2 found a Go walk over requests 1.9 to 2.1 times
slower than in-process even with the requests batched and the ghosts and
invariants cached; an emitted model runs no walk over the diagram's JSON
and asks no request; its speed is measured when the compiled `emit` is
implemented.

Rationale. Consistency: every language's driver reads the same three
parts, so the Go model is the interface of them rather than the walk's own
representation; every model gives every part, so no driver asks whether
a model has one, and no driver refuses a model for lacking one.
Direction: the model is compiled, not interpreted, so a driver can be
written in a compiled language with no eval and still explore a model as
fast as native code, and every language's glue emits the same shape: the
diagram, its inputs and its checks as a package of the language, explored
by a driver of the language. Maintainability: the driver grows option by
option against the conformance suite, which holds of an emitted model and
of a walk over the protocol alike; the edge labels stay outside the semantics,
which observes events only. The environment is fixed by `emit`, every
function of it given in DEFS or in the checks' `ENVIRONMENT`, so the same
checks data means the same with every tool, and no option of a driver
changes what the model is (#515, step 1.5b).

### Drivers

A driver is one way of exploring an emitted model, and a model is
explored by any driver of its language: the drivers are many, and a user
may write one. Every driver reads the model of Emitted models, its three
parts and those of its further parts it chooses, each of which every
model gives. A driver takes options of its own, apart from the model:
`--max-states` of the breadth-first driver, `--witness DIR` of the witness search,
`--guard-traces LIST` and `--max-runs` of the guard judge. A
driver refuses with exit 2 an option it does not know, as its language's
parser of options does, and refuses each option of csdfirbmc it does
not take naming it, saying that it does not support it yet (one step 7
adds), that it does not plan to take it, or that it is the option of another driver. The Go drivers
do not plan to take `--avoid`, `--within`, `--first`, `--all`,
`--progress`, `--checkpoint`, `--checkpoint-every` and `--resume`; a driver writes nothing to stdout but its output, no
progress among it.

Revised by docs/COMPILED_MODEL.md (Dumps and resumption): the bounded
model checker takes `--checkpoint`, `--checkpoint-every` and `--resume`,
which leave the list above, and step 7 adds them.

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

Drivers are per language. A language's native package provides the
model's interface and some drivers, not necessarily every driver of
another language; a driver it lacks is absent, not approximated. A glue
written outside this repository (say, one of F#) whose `emit` writes a
package of its language without a driver has its drivers written by its
author against that package, following the reference implementation,
the Go package of this repository; they are best published to the
language's package registry. The conformance suite holds of every
driver printing csdfirbmc's report.

Three Go drivers are provided: the breadth-first bounded model checker
(csdf/bmc/godriver), the witness search, and the guard judge, which
`csdfircover traces -model CMD` starts. A random walk, taking
`--random-walk`, `--walks`, `--max-depth`, `--seed` and `--weight-tsv`,
is a driver of its own, added only on a shown need; csdfirbmc keeps it,
`csdfirbmc go` walks no more, and the breadth-first driver refuses those
options with exit 2, naming each as the option of another driver.

Rationale. Consistency: every driver reads one model, its parts the
same in every language, and refuses alike what it does not take, so a
model emitted once is explored by any driver, and an option means one
thing in every driver taking it. Maintainability: a driver is the
composition of a traversal, visitors and a folder, each small and
independent, so a new driver is mostly reuse, and no driver grows the
options of another; a driver is added on a shown need, not ahead of it.
Functionality: a user explores the same model in ways this repository
does not ship, without changing it, and a language added by a third
party joins by its own package rather than by changes to the tools.

How today's Go code meets this:

- csdf/bmc/model: `Model` has the three parts and every further part
  but two, each a method of it. The alphabet, a further
  part, is not yet one: the channels and fields are read only from the
  edge labels (`Model.Edges`); it becomes a part of its own, the
  channels it names those the inputter is asked of. The state space is
  the fixed `State` (control state, values, ghosts).
  Revised by docs/COMPILED_MODEL.md: `Schema` replaces `Ghosts` and the
  fixed `State` layout, and `Values` gives the values of a type.
- csdf/bmc/bfs is the breadth-first traversal (`bfs.Traverse`), shared
  by the two drivers and by the witness search's look for the visible
  event after a τ step: it records how it first reached each state
  (`Record.Path`), calls one visitor per expanded state, of `--jobs`
  states at once from as many goroutines, folds the answers one at a
  time in the order met, and expands every state it added, also when `--max-states`
  stops it.
- csdf/bmc/godriver: `Main` selects the guard judge when the arguments
  give `--guard-traces`, the witness search when they give `--witness`,
  the bounded model checker otherwise. Each
  driver has its own list of csdfirbmc's options it refuses, the message
  telling an option not supported yet from one not planned and from the
  option of another driver.
- csdf/bmc/check is the bounded model checker (`check.Explore`): its
  visitor answers the invariants a state breaks and whether it is
  stuck, and its folder turns those, with their shortest traces, into
  `report.Result` (csdf/bmc/report).
- csdf/bmc/witness is the witness search: its visitor answers the edges
  a state takes and its folder the first trace to each edge and end.
- csdf/bmc/driver/guardjudge is the guard judge, explored by no
  traversal: it reads the traces of a trace list, `--guard-traces LIST`
  (`-` for standard input), replays each over the model (csdf/bmc/guard,
  `Replay`), and prints a JSON line per trace in order,
  `{"trace", "runs", "all", "some"}`, each item `{"edge", "conjunct",
  "leaf", "value"}`: those every run covers and those only some do, a run
  going on by τ past the trace's last event counting toward `some` alone.
  It reads an event's field as a literal of the Go glue
  (`value.ParseGoLiteral`), a name as any value, and compares values by
  `value.Equal`. `--max-runs` (default 1000) bounds the runs of every
  prefix of a trace: a trace more runs of whose first k events, for any
  k, or of the whole of which with those going on past its end, the
  model performs is refused with exit 2, naming the trace, never judged
  in part; the intermediate runs are what can grow. It
  takes none of csdfirbmc's options, `--max-states` and `--jobs`
  included: it explores no state space.

### Web pages

A page runs the model: the user builds the animation driver of the emitted
model (docs/COMPILED_MODEL.md, Drivers) for the browser, as they choose
(Go built with `GOOS=js GOARCH=wasm`, a Python model in Pyodide, or any
other way), and csdfreplweb takes the built worker by `-model-worker
DIR`; the page's worker answers the model protocol.
The page stays files a static host such as GitHub Pages serves, with no
server of the tool's.

**The HTTP bridge.** `csdfbridge-http` is a command of its own wrapping any
glue command. It is a glue when it wraps one, but of the wrapped glue's
language, not of a language of its own, so it is not named
`csdfglue-NAME` and is never a default glue:

```console
$ csdfbridge-http --listen ADDR -- csdfglue-python defs.py
$ csdfbridge-http --url https://glue.example.org/ -- csdfglue-python defs.py
```

With `--listen` it serves the protocol of the glue it runs over HTTP,
one request to one answer. As a glue it answers hello with the wrapped
glue's language and services, relaying each request to the URL `--url`
gives, so a backend is hosted where the user chooses. Authentication and CORS are options of the bridge; no
tool and no other glue knows of them.

From docs/COMPILED_MODEL.md, csdfbridge-http relays the model protocol
of a built model rather than a glue's protocol.

### Migration

Every option or format removed is a break of backward compatibility, in
the major release. csdflint `-rewrite` rewrites no command line, so the
README, the tutorial and the examples give each removed spelling its
replacement:

| Removed | Written instead |
|---|---|
| `-evaluator-go` | `-evaluator go=csdfglue-go` |
| `-evaluator-module "csdfbmc.python_glue defs.py"` with `-python P` | `-evaluator 'python=csdfglue-python defs.py'`, P first on the PATH |
| `-evaluator-module "csdfbmc.nl_glue ja"` | `-evaluator ja=csdfglue-ja` |
| `-prose-evaluator LANG=CMD`, `-prose-evaluator-module LANG=MODULE` | another `-evaluator LANG=CMD`, its glue's language LANG |
| `-prover-module "csdfbmc.prover_glue isabelle defs.py"` | `-prover 'isabelle=csdfglue-isabelle CsdfDefs.thy' -o DIR`, or `csdfglue-isabelle-noprover CsdfDefs.thy` without Isabelle, the definitions moved into a theory importing `Csdf_Value` |
| `csdfirbmc go DIAGRAM DEFS-DIR MODULE-DIR` (removed by #515, step 1.8) | `csdfiremit -evaluator 'go=csdfglue-go DEFS-DIR/*.go' -o DIR DIAGRAM checks.json`, then `go build` in DIR |
| a checks module `checks.py` | `checks.json` and the functions it names in the DEFS |
| `CSDFBMC_PYTHON`, `CSDFBMC_GO` of a glue | the `python3` and `go` on the PATH |
| csdfreplweb `-go-defs`, `-go-module`, `-go-cache` | `-evaluator 'go=csdfglue-go DEFS.go...'` |
| csdfreplweb `-pyodide URL` | `-model-worker DIR`, the model's worker built as the user chooses, Pyodide loaded from URL among the ways |
| a trace TSV, of version 2 (its first row `csdf-trace` `2`) or 1, read by csdftracechk, csdffailurechk, csdfrefusals and `csdfircover traces` and written by csdftracesamp, csdfrefusals and the witnesses (`t000001.tsv`, `start.tsv`) | a trace JSON of version 3, one trace per file (README, Trace checking), named `.json`; `csdftraceconv TRACE.tsv > TRACE.json` writes one from a TSV, which every reader refuses pointing to it; its guard column, if any, is dropped with a warning (#552). A trace list (`-traces`) and an event list (`-alphabet-tsv`) stay TSVs |

`-python` of csdflivelockfree and csdfrefinement, which ran both of their
glues, goes with the rest.

A replacement `-evaluator LANG=CMD` is left out when CMD is
`csdfglue-LANG` of the language the diagram records and it is given no
DEFS (Default glues, Definitions). A `csdfglue-NAME` started with no
argument has no DEFS, as the removed spelling: `-evaluator-go` read no
definitions, and neither does `-evaluator go=csdfglue-go`; definitions
are named, as `-evaluator 'go=csdfglue-go csdf-defs.go'`. `emit`
through `csdfiremit` names `csdf-defs.go` to the glue as
DEFS when it is in the current directory (docs/COMPILED_MODEL.md, The
generated package).


Implementation order
--------------------

Each step is a stacked pull request into the major release, its
increments each a failing test first and one commit:

1. This record.
2. **Measurement, a gate.** Before the in-process paths are removed, the
   time of a composition and a lift (csdfparallel, csdfhide, csdfpromote,
   csdflint over the examples) is measured in-process (`-evaluator-go`)
   and through a separate glue process speaking the protocol, and so is
   csdfirbmc's walk with `--evaluator-module` against `--evaluator`, and
   `csdfirbmc go` against csdfirbmc with a Go glue process. The numbers are
   recorded in the pull request; a slowdown the maintainer does not
   accept stops step 9 and step 10 until a remedy is decided.
   Measured on 2026-12-09 (median of five warm runs, on a loaded
   machine), and accepted by the maintainer:

   | Run | In-process | Glue process |
   |---|---|---|
   | csdfparallel, examples/csdfimpl/sort | 0.40 s | 1.11 s |
   | csdfparallel, examples/csdfimpl/sieve | 4.56 s | 14.28 s |
   | the same, then csdfhide | 56.96 s | 97.00 s |
   | csdfpromote, printer_retry_go | 0.03 s | 0.06 s |
   | csdflint, csdfswitch/vending_machine.go.puml | 0.03 s | 0.07 s |
   | csdfirbmc, printer_retry_formal (Python) | 7.10 s | 5.01 s |
   | `csdfirbmc go`, printer_retry_go, against `--evaluator go=csdfglue-go` | 0.16 s | 6.18 s |
   | `csdfirbmc go`, printer_retry_go, against its emitted model | 0.16 s | 0.23 s |

   The emitted model takes 2.8 s more once, to emit and build it; both
   paths meet the same 2830 states.
3. csdfglue-python, csdfglue-ja and csdfglue-en as commands, with DEFS
   executed into the namespace of the atoms and the refusal of DEFS.
4. csdfglue-isabelle and csdfglue-lean: `prelude`, `define` of the call
   of a function, and the skeleton's names moved under `csdf_`.
5. The checks data: its reader in csdfirbmc and in the Go tools, the
   `checks` request carrying it, and the checks modules of the examples
   split into data and DEFS.
6. csdfglue-go: rendering, evaluation and checks over the protocol, its
   compilation and cache under `CSDF_CACHE`, atoms in value position
   accepted by the glues of evaluation and the tools, and `emit` with the
   Go driver and the conformance suite, reading the diagram with its
   markers lifted (csdfpromote's JSON with a bound of ∃ is emitted as it
   is).
   Then `emit` compiled: the types, the checks data and the transitions
   of the diagram written as code of the language, edge shape by edge
   shape against the conformance suite, an edge of a shape not yet
   written refused rather than interpreted; then the transitional
   adapter (`explore.AdaptOpen`, `inprocess.Model`, the embedded
   `diagram.json`) removed (done, step 1.6 of #515). The checks data and the types are written
   as code (docs/COMPILED_MODEL.md, step 1.4 of #515). The process-wide
   types (`spec.UseTypes`) are removed (docs/COMPILED_MODEL.md, step 3).
   The same for csdfglue-python, with its `emit` and its driver.
7. The Go driver extended option by option: `--por`
   (the cone of influence being the pass `csdfirbmcshrink -cone`), then `--symmetry` and `--stats`, each against the conformance
   suite. `--stats` reports what csdfirbmc's does, the conjuncts of a
   guard evaluated among them, of a model that counts them as it is asked
   (`model.Labels.Counting`, which the emitted model answers); a model counting nothing
   is refused with `--stats: the model counts nothing of what its edges
   take`. `--symmetry` stores a state by the representative of its
   renamings the model gives (`model.Labels.Symmetric`). A declaration
   of `SYMMETRIC` is the user's assertion (#515): the pass `csdfirbmcshrink -symmetry`
   over the diagram's JSON does not judge it, asks the glue only the
   values of the types, which the DEFS give (checks), and annotates the
   diagram with what renaming a state reads, all of it from the declared
   types (`"annotations": {"csdfirbmcshrink": {"symmetry": {"groups", "names",
   "fields", "maps"}}}`); it refuses, with exit 2 and why, only a
   declaration that says no groups (a type TYPES does not declare, an
   on_demand_record, values not all strings, types overlapping). A wrong
   declaration, one under which anything tells two IDs apart, makes
   `--symmetry` unsound: it may miss a deadlock or a broken invariant.
   Whether it holds is judged by the lint, `csdflint -checks CHECKS`,
   which is to be run before relying on `--symmetry`: it asks the glue of
   the diagram's language, started at the first question with the checks
   data (`gluelaunch.Lazy`), what only the language tells (`symmetric` of
   an atom that may read an ID; `module_symmetric` of the checks code when
   the data names a function, nothing when it names none,
   `explore.NoCodeTellsApart`; `apply` and `decide` of a function of the
   environment, tried of every value of its arguments), and finds a
   literal naming an ID and a type not closed under renaming the IDs
   itself (`explore.JudgeSymmetry`, the judging the in-process walk
   refuses by). What tells IDs apart is an ERROR
   (`symmetric-tells-ids-apart`); what it cannot judge, such as a function
   of the environment of an argument of no type to try it of, a glue not
   answering `symmetric`, a glue not found or not answering `checks`
   with the values of the types (the whole declaration), or a diagram the walk does not read, a WARN
   (`symmetric-unjudged`). csdfglue-go answers both requests as the
   in-process walk judges them (the atom with the DEFS, the checks code as
   the source written of the data, reaching the functions it names in the
   DEFS; docs/GO_GLUE.md, SYMMETRIC). The emitted model carries
   that annotation alone, and its `Symmetric` renames by it
   (csdf/bmc/symmetry, the same code as the walk's). A model of a diagram
   not annotated is refused with `--symmetry: the model's diagram is not
   annotated with its symmetry; annotate it first with csdfirbmcshrink -symmetry CHECKS <
   DIAGRAM.json`, as `--por` is naming `csdfirbmcshrink -por`. The driver
   takes no option giving the environment (`--env` was removed, #515,
   step 1.5b): every function of it is defined in DEFS or given in the
   checks' `ENVIRONMENT`, so the model has no environment part
   (Consistency).
8. The web page runs the model: the animation driver, which the user
   builds for the browser as they choose, given to csdfreplweb by
   `-model-worker DIR` (docs/COMPILED_MODEL.md), after the compiled
   `emit` of step 6. Step 7 adds `--checkpoint`,
   `--checkpoint-every` and `--resume`.
9. The special cases removed from the tools: one option set declaring
   the repeatable `-evaluator` and `-prover` shared by every tool, the
   glue chosen by language, the default glues (Default glues),
   csdflint's own declarations among them;
   `-prose-evaluator`, `-prose-evaluator-module` (done but csdfreplweb's),
   `-evaluator-go` (done),
   `-evaluator-module` and `-python` (done but csdfreplweb's and
   csdfirbmc's), `-prover-module`, csdfreplweb's
   `-go-defs`, `-go-module`, `-go-cache` and `-pyodide`, and the
   in-process lift of `go` (done: the tools lift a diagram recording
   `go` through csdfglue-go; the web page's engine, step 8, still
   reads csdf/glue/golang/markers) removed; `csdfirbmc go` removed. Gate: the
   in-process paths are not removed until step 7 is done. Each glue's
   `--convention` (Definitions) changes no tool and may land before.
10. csdfbridge-http, the bridge.
11. The skeleton split into the base theory, DEFS and the obligation
    (Proof definitions): `defs` in place of `prelude`, `-o DIR` of the
    obligation tools for a prover's target, and the examples' DEFS made
    theories.
12. The examples, the tutorial and the README migrated, with the notes of
    Migration, and `csdflint -rewrite` run over the diagrams where their
    markers change.


Consequences
------------

- A tool's command line names a glue in one way for every language, and
  a language is added by shipping a command.
- A run whose glues are on the PATH and that needs no definitions names
  no glue; naming one is needed for a glue of another command or for
  definitions, which a glue reads only when named, `emit` through
  `csdfiremit` aside.
- A pipeline is predictable from its command line, the languages its
  diagrams record and the `csdfglue-*` commands on the PATH, not from
  its command line alone (Default glues).
- A diagram starts the default glue of the language it records, so a
  CSDF from elsewhere runs a `csdfglue-*` installed on the PATH; the
  tool starts no command of another name, and the glue never reads the
  file of its convention by itself. `csdfiremit` names the file of the
  convention to it for `emit`, which carries it into the
  package unrun (docs/COMPILED_MODEL.md, The generated package).
- A glue's settings are its own; a tool's usage lists none of them.
- Every composition and every evaluation crosses a process boundary,
  in-process Go and Python included, at the cost step 2 measures.
  A model evaluates in its own process, crossing none
  (docs/COMPILED_MODEL.md).
- The checks of a model are data any tool reads and code only its glue
  runs; the data names functions, and each glue's DEFS defines them, so
  one checks data serves glues of several languages, each with its own
  DEFS. Until docs/PROOF_MODEL.md step 2 the provers read checks data
  of their own version (The obligation tools).
- A Python checks module, a Python dict of prover definitions and a
  directory of Go definitions are no longer read.
- The definitions of a proof are the prover's own text, checked by the
  prover where the skeleton is read; a definition of any form the prover
  accepts is carried, as no glue parses it.
- A glue answering through a language model is too slow for model
  checking in practice. A prover checks that a term it defines is well
  formed, not that it is faithful to the prose; the obligation text
  written into the skeleton is what a person reviews.
  A model just in time is meant for the animation and small bounds
  (docs/COMPILED_MODEL.md, Constructors and the oracle).
- A web page runs the worker of the model the user built, which
  `-model-worker DIR` names.
- **Security**: a backend served by csdfbridge-http evaluates the
  requests of any page that reaches it, with the user's DEFS; whom it
  answers is the bridge's authentication and CORS settings.


A glue gives the meaning of the atoms of one clause language
(docs/CLAUSE_DESIGN.md, P8). A glue is partial: it provides one or more
services and declares them, and the tools ask it only what it provides.
The tools fix the meaning of the structure of a clause (the constructs,
conjunction `and` among them) themselves; a glue spells and recognises the constructs
(docs/NO_BUILTIN_SYNTAX.md), and a tool never parses an atom's text.

The requests below extend the evaluator protocol 3 (csdfbmc/protocol.py):
one JSON request per line, one JSON answer per line, ATOM and VALUE as
there, any request answerable with {"error": MESSAGE}.


Services
--------

| Service | Requests | Example glues |
|---|---|---|
| `evaluation` | `guard`, `post`, optionally `lift`, `term` | Python (the reference), Go |
| `proof` | `define`, `defs` | Isabelle and Lean (`csdfglue-isabelle`, `csdfglue-lean`) |
| `rendering` | `render`, and `lift` of every marker | Python, Go; Japanese and English (natural language, no evaluation) |
| `emit` | `emit`, with `--aot LANG` of a glue of natural language (docs/COMPILED_MODEL.md) | Go, Python; Japanese and English |

Transitional: `evaluation` is removed once Python's `emit` is compiled,
as then no tool asks a glue to evaluate (docs/COMPILED_MODEL.md,
Differential test). The glues of natural language evaluate no request,
but give a model through `emit`.

A glue declares the services it provides in the answer to hello:

```
{"op": "hello", "protocol": 3}
-> {"language": NAME, "protocol": 3,
    "provides": ["evaluation", ...],
    "markers": VERSION, "reads": [VERSION, ...],
    "supports": [OP, ...]}
```

`language` is the clause language whose atoms the glue reads, spelled in
lowercase: `"python"`, `"go"`, `"isabelle"`, `"lean"`; from the major
release a word matching `[a-z0-9][a-z0-9-]*`, which names the glue's
default command `csdfglue-LANG` (docs/GLUE_PROTOCOL.md, Default glues).
`provides` absent means `["evaluation"]`. `markers` is the version of
the marker spellings a glue providing `rendering` renders, and `reads`
the versions it lifts, `markers` among them; both are required with
`rendering` and absent otherwise. `supports` lists the optional requests
the glue answers (csdfbmc/protocol.py). A tool needing a service the
glue does not provide refuses to start, naming the service.

Of the optional requests, `lint` (csdfbmc/protocol.py) says without
values whether an atom is of the glue's language in its role; csdflint
asks it of every atom when given a glue, and says the atoms are not
checked when the glue does not answer it:

| Glue | Answers `lint` | Checks | Not checked |
|---|---|---|---|
| csdfglue-python | yes | the pure subset, the shape of a post, and that every name is a hole, a builtin or a definition of its DEFS | |
| csdfglue-go | yes | a Go expression of the shapes its compiler reads, no primed hole in a guard | undefined names, since it does not compile |
| csdfglue-ja, csdfglue-en | yes | balanced atom brackets and no character standing for a hole | anything else: the text is natural language |
| csdfglue-lean | yes | that the atom parses as a term of Lean, its holes as identifiers, under the syntax its DEFS declares | names and types, since it does not elaborate the atom; syntax DEFS builds from a command lint skips, such as a parser defined by `def` |
| csdfglue-isabelle | no | | every atom (`atom-language-unchecked`) |

The field `role` of a request (`"guard"` or `"post"`) tells which kind of
atom the request is about, as in protocol 3.

`lint_function`, optional too, is `lint` of a next-state function
(docs/NEXT_STATE_FUNCTIONS.md, Delegated to the glue): csdflint asks it of
every post of a diagram in the post mode next-state-func, with the role
`"post"`, and every glue answering `lint` answers it, checking what it
checks of a guard and refusing an atom reading a value after the step,
in the order docs/NEXT_STATE_FUNCTIONS.md gives. Given a glue answering `lint` but not `lint_function`,
csdflint says the posts are not checked (`function-language-unchecked`).


Lifting atoms
-------------

Lifting is paused: no tool sends `lift`.

An evaluation glue may lift an atom: tell the tools a form built of
builtins, smaller atoms and glue terms that is equivalent to it. A lifted
atom is transparent to the tools as far as its form goes; an atom not
lifted stays opaque, as an uninterpreted function of its arguments (P15).

### Requests

```
{"op": "lift", "atom": ATOM, "role": "guard" | "post"}
-> {"lifted": FORM, "conjuncts": [ATOM, ...]} | {"lifted": null}
```

`null` means the glue keeps the atom opaque. `conjuncts` are the
top-level conjuncts of FORM, nested `and` flattened, in FORM's order,
each written in the glue's language as an ATOM over the lifted atom's
arguments; a FORM that is no `and` has one. They are what a display tool
shows (docs/NO_BUILTIN_SYNTAX.md, Display). Each, lifted again, must be
FORM's conjunct in its place; a tool checks it by a round trip and stops
with exit 2 when it fails (docs/NO_BUILTIN_SYNTAX.md, Soundness). A FORM is one of:

| FORM | Means |
|---|---|
| `{"and": [FORM, ...]}` | the conjunction of the forms |
| `{"eq": [TERM, TERM]}` | `@eq` of the two terms (docs/CLAUSE_DESIGN.md) |
| `{"in": [TERM, TERM]}` | `@in` of the two terms: membership in a set, or a key of a map |
| `{"ne": [TERM, TERM]}` | `@ne` of the two terms, only as a guard (below) |
| `{"notin": [TERM, TERM]}` | `@notin` of the two terms, only as a guard (below) |
| `{"atom": ATOM}` | a smaller atom of the same language, itself liftable |

`eq`, `in`, `ne` and `notin` mean exactly the builtins of their names and
compare values with their kinds (docs/CLAUSE_DESIGN.md, Literals). A FORM
has no ∃.

A TERM is one of:

| TERM | Means |
|---|---|
| `{"arg": INDEX}` | the lifted atom's argument INDEX |
| `{"value": VALUE}` | a literal, kinds kept |
| `{"term": ATOM}` | a term of the glue's language over the lifted atom's arguments |

An ATOM is that of protocol 3: `{"text", "holes", "primed"}`, `holes` the
argument each hole reads and `primed`, per argument, whether it is a value
after the step. `{"arg": INDEX}` is the lifted atom's argument INDEX,
primed exactly when the lifted atom's `primed[INDEX]` is true. An inner
ATOM, of a `{"atom": ...}` or of a `{"term": ...}`, ranges over the same
arguments: its `holes` are argument indices of the lifted atom, and its
`primed` equals the lifted atom's. The arguments an inner ATOM reads are
those its `holes` list; the tools never infer them from its text.

An inner ATOM that is a conjunct of an `{"and": ...}` means what it would
standing alone. Whether its text keeps the parentheses it is written in
differs per glue, its meaning the same: the Go and Python glues keep
those of a conjunct binding more loosely than their conjunction, as
`(a || b)`; the prover glues leave them out and put every atom of a
conjunction in parentheses when they render it.

The value of a `{"term": ATOM}` is asked with:

```
{"op": "term", "atom": ATOM, "values": [[VALUE, ...], ...]}
-> {"results": [VALUE, ...]}
```

`values` gives, per evaluation, the values of the lifted atom's
arguments by argument index, as `guard` does. A glue that answers `lift` with any `{"term": ...}`
supports `term`.

### Soundness

A lift is sound when, for every list of values of the kinds of the atom's
arguments:

- of a guard atom, the lifted form holds exactly when the atom holds;
- of a post atom, the set of values after the step, over all the atom's
  primed arguments, that the lifted form allows equals the set the atom
  allows, for every list of values before the step.

The lifted form of a post atom states every primed argument the atom
constrains; a primed argument that the form does not mention ranges over
its type, so it is left unconstrained only where the atom leaves it so.
`{"ne": ...}` and `{"notin": ...}` take part only as conditions: they
determine no argument, so a primed argument they mention is also stated by
an `eq` or `in` of the form. A `{"term": ATOM}` is pure, deterministic and
total on those values.

Values are compared with their kinds: `1`, `true` and `1.0` are three
values, so a lift of `x == 1` to `{"eq": [{"arg": 0}, {"value": 1}]}` is
sound only where the glue's `==` tells `1` from `1.0` and `true`.

### Checking a lift

A tool uses a lift only after testing it, when the checker starts, by the
comparison on the samples of TYPES the differential test makes (Proving
with atoms): for each lifted atom, it compares, per sample, the lifted form, evaluated by the tool with `term`
and `guard` for the atoms and terms left in it, with the original atom:

- of a guard atom, the truth of the form with `guard` of the atom;
- of a post atom, per list of values before the step, the set of values
  after the step the form allows with the set `post` of the atom gives.
  The values after the step are drawn from the samples of TYPES too, and
  the two sets are compared within that range: both are cut to the lists
  of sampled values of the primed arguments.

A lift that disagrees on any sample is disregarded, the atom stays opaque,
and the tool reports the atom and the sample. Agreement on samples is a
test, not a proof: a lift unsound outside the samples makes the checker's
answer wrong.

### Use by the checker

The checker reads a lifted form as the clause it spells:

- An `eq` of a primed argument and a TERM reading no primed argument
  determines that argument: the checker binds it to the term's value
  instead of enumerating its type.
- An `in` of a primed argument and such a TERM draws that argument from the
  term's value: the elements of a set or the keys of a map.
- Any other form, and every `{"atom": ...}` left in it, is evaluated as a
  guard after the determined arguments are bound.

A form without a determining `eq` or `in` changes no result and only lets
the tools read the atom's structure.

### The Go glue

The Go glue answers `lift` and `term` at compile time
(docs/GO_GLUE.md, Compilation): the compiler asks them of each atom, writes
the lifted form and a function per `{"term": ...}` into the generated
code, and the walk reads them from there, with no request at run time.
The answer depends only on the atom's text and role, so it is part of the
generated files and joins the key of the compile cache with them. The
compiled checker tests each lift when it starts (Checking a lift), with the
samples of the compiled checks module's TYPES. From the major release the
Go glue is the command csdfglue-go, which answers these requests over the
protocol, compiling and caching on its own (docs/GLUE_PROTOCOL.md).


Rendering constructs
--------------------

A glue providing `rendering` spells the constructs as markers and lifts
them back (docs/NO_BUILTIN_SYNTAX.md, Requests):

```
{"op": "render", "form": FORM, "role": "guard" | "post", "primed": [BOOL, ...]}
-> {"atom": ATOM}
```

`primed` says, per argument of the form, whether it is a value after the
step; the glue copies it into the ATOM it answers, whose `text` and `holes`
it spells. A glue providing `rendering` answers `lift` of every atom whose
text is a marker, or a conjunction of markers and other atoms, and lists
`lift` in `supports`.


Proving with atoms
------------------

The tools are agnostic of how a CSDF was written: they accept any CSDF
whose atoms are valid in the language of the glue they are given. A proof
glue is a glue whose `language` is a prover's, Isabelle or Lean; it reads
atoms written in that language, as an evaluation glue reads atoms written
in its own.

The obligation skeletons (csdf/obligationir/isabelle, csdf/obligationir/lean)
declare each atom, function and type by its name and arity only, as an
uninterpreted constant under a `TODO(csdf)` marker, and define the type of
values (`val` in Isabelle, `Val` in Lean). A proof glue fills those
constants:

```
{"op": "define", "target": LANGUAGE,
 "atom": ATOM | "function": FUNCTION | "type": TYPE,
 "name": NAME, "params": [NAME, ...]}
-> {"definition": TEXT} | {"definition": null}
```

`target` is optional; when present it equals the glue's `language`. A
glue answers a request whose `target` differs with protocol 3's error
answer, `{"error": MESSAGE}`, never with `{"definition": null}`.

A request holds exactly one of `atom`, `function` and `type`, naming the
entity defined. FUNCTION is the function's text as written in the
diagram, the same FUNCTION as in `decide` and `apply`. `name` is the
constant the skeleton declares. `params` are names the tool gives to its
parameters, as many as its arity, each of the type of values. One atom
text is one constant however many clauses read it; when they disagree on
which of its arguments are after the step, no one ATOM says the atom, and
a tool given a proof glue refuses it, naming the atom, as it refuses one
read with two arities. TEXT is the
entity's own text with each hole replaced by the name in `params` of the
argument the hole reads; the glue checks the text is a term of its
language and returns it, and the tool writes the definition in place of
the declaration. For a constant `f` of arity n and result R:

| Language | Declaration | Definition |
|---|---|---|
| Isabelle | `consts f :: "val ⇒ … ⇒ R"` | `definition f :: "val ⇒ … ⇒ R" where "f p1 … pn ≡ TEXT"` |
| Lean | `opaque f : Val → … → R` | `def f (p1 … pn : Val) : R := TEXT` |

Per entity, R and TEXT are:

| Entity | R | TEXT |
|---|---|---|
| `atom` | `bool` (Isabelle), `Prop` (Lean) | a truth over the arguments, a post atom's primed ones included |
| `function` | `val` (Isabelle), `Val` (Lean) | a value over the arguments |
| `type` | `bool` (Isabelle), `Prop` (Lean) | a truth over one value, holding exactly of the type's members |

The skeleton defines a type from a body of TYPES when the tool gives it
one, which the tool does when an evaluation glue's checks module is given
alongside;
every other type constant is asked through `define`, which the bundled
proof glues answer with `null`.

A next-state function is declared as a function to sets of states, so its
TEXT is a set (docs/NEXT_STATE_FUNCTIONS.md, Proofs). `null` leaves the
constant uninterpreted. The skeleton defines no constant beyond these and
the builtins it already defines; it writes no lifted form of an atom
(Lifting atoms).

### The reference proof glue

`csdfglue-isabelle [DEFS]` and `csdfglue-lean [DEFS]` are the proof glues
of Isabelle and Lean (csdf/glue/isabelle, a program of Isabelle/ML
reading atoms with Isabelle's own inner syntax, and csdf/glue/lean, a
program of Lean reading atoms with Lean's own lexer), and
`csdfglue-isabelle-noprover [DEFS]` and `csdfglue-lean-noprover [DEFS]` the one that needs no prover
(csdf/glue/noprover, the reference both are tested against), each naming its prover as its
`language` in hello and providing `proof` and `rendering`. Each answers
`define` of an atom with the atom's text, each hole replaced by the name in
`params` of the argument it reads, so the atoms of the diagram are written
in the prover's language; of a function with its call, the function of
that name applied to `params`; and of a type with `null`. It answers
`defs` with DEFS verbatim, a theory or module of its own under its base
name, `{}` when it has none (none given,
docs/GLUE_PROTOCOL.md, Definitions); the skeleton imports
it, and it imports the base theory of the value type and the builtins
(docs/GLUE_PROTOCOL.md, Proof definitions). csdfglue-isabelle answers no `lint`,
though a marker it lifts has to parse as a term of Isabelle; csdfglue-lean answers `lint` by parsing an atom as a term of
Lean under the syntax DEFS declares, not of the modules it imports,
without elaborating it. To run none of the code of DEFS, it elaborates
only `syntax`, `notation`, `infix`, `infixl`, `infixr`, `prefix`,
`postfix`, `declare_syntax_cat`, `namespace`, `section`, `end` and
`open`, `open X in` one of them, and of `macro` and `elab` the syntax
their header declares, never their body; it skips every other command
and any carrying attributes, which may run code when added, and ignores
what elaborating a command says, such as a notation naming a definition
it skipped. An atom using syntax built from a command it skips, such as
a parser defined by `def`, does not parse. Neither checks
DEFS: the prover does when it reads the skeleton.

### Differential test

Transitional: docs/COMPILED_MODEL.md (Differential test) replaces the
comparison below, of a guard, a post, a function and a type by `guard`,
`post`, `apply` and TYPES of an evaluation glue against `value` and
`#eval`, by comparing two models: the program model a glue of a
programming language emits and the proof model the prover exports,
compared state by state. The mapping of values onto `val` below is kept;
a set, an instance and a map of keys other than strings, which have no
constructor of `val`, are refused. The test is `cmd/difftest` of the
program model's module, `--proof CMD` the command line of the proof
model answering the model protocol, with `--max-states` and `--jobs`.

A proof glue's definitions are tested against an evaluation glue on
sample values. The test takes two diagrams equal but for their clauses,
one with clauses in the evaluation glue's language and one in the proof
glue's, such as two representations csdfswitch prints, and pairs:

- guards and posts by edge, each clause whole, not conjunct by conjunct:
  representations need not have as many conjuncts
  (docs/REPRESENTATIONS.md, Clauses across representations);
- functions by name, each declared in both diagrams with the same arity,
  their texts free to differ;
- types by name;
- next-state posts by edge, as clauses are, each compared once per
  distinct atom however many edges hold it.

Equality is checked on the parsed diagram the checker reads (the JSON
model), ignoring the clauses only. Two diagrams are equal but for their
clauses when, after each guard and post is set aside:

- their structure is equal: the same states, transitions, events,
  variables and directives, in the same order;

The test refuses two diagrams that differ otherwise, naming the first
place where they differ, and refuses a function or type named in one
diagram and not the other, or a function whose arities differ, naming it.
Functions are equal when they have the same names and arities; their
order does not matter, since they are paired by name.

For each pair, the tool takes values of its arguments' kinds (the
samples of TYPES, docs/GO_GLUE.md), writes each as a term of `val` by a
fixed mapping of the tool from VALUE to the constructors the skeleton
defines, and compares, leaving natural-language representations out:

- of a guard, `guard` of the evaluation glue with `value` (Isabelle, by
  its code generator) or `#eval` (Lean) of the definition applied to the
  same values; a prover with no evaluator would need code extraction;
- of a post, per list of values before the step, the set `post` of
  the evaluation glue gives with the set of values after the step the
  definition allows;
- of a function, `apply` of the evaluation glue with `value` or `#eval`
  of the definition applied to the same values;
- of a type, membership by the evaluation glue's TYPES with the truth of
  the definition, on the type's own samples and on the samples of the
  other types as candidates for non-members;
- of a next-state function, per list of values before the step, the set
  of records the evaluation glue returns with the set of partial maps
  the definition gives (docs/NEXT_STATE_FUNCTIONS.md, Proofs).

The values after the step are drawn from the samples of TYPES too, and the
two sets are compared within that range. A sample the prover cannot
evaluate is skipped and reported, not an error. The two must agree on
every other sample. Agreement on samples is a test, not a proof.


Versioning
----------

Every request here but `defs` is optional and every hello field added
has a default: a glue answering none of them answers protocol 3
unchanged, and a tool not sending them works with any glue. The protocol
stays 3.

`defs` is required of every glue providing `proof`, and is not listed
in `supports`: an obligation tool given a proof glue asks it once before
writing anything, and refuses a glue that answers it with an error, exit
status 2. A proof glue answering `prelude` and not `defs` breaks, and a
DEFS with no header is not a theory, so `defs` lands in the major
release (docs/GLUE_PROTOCOL.md, Proof definitions); the other requests
here land in minor releases.
