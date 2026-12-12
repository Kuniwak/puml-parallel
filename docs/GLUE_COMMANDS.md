Glue commands
=============

Status: decided (2026-12-04, revised 2026-12-06: Naming a glue, Default
glues, Definitions, the bridge named csdfbridge-http).
Not implemented: every part applies from the major release
(docs/NO_BUILTIN_SYNTAX.md, Migration step 5) and lands in the increments
of Implementation order. This is a design record.


Context
-------

A tool names the glue it reads clauses through (docs/GLUE_CAPABILITIES.md)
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

csdflint asks `lint` of every atom (docs/GLUE_CAPABILITIES.md), through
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
`{"term": ATOM}` (docs/GLUE_CAPABILITIES.md, Lifting) stands where a value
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
of its glue. Every bounded model checker, the driver printing
csdfirbmc's report, passes the conformance suite: models and the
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

### csdfbmcir

Bounded model checking reads csdfbmcir: a diagram's csdfir with the
checks data checked of it, one JSON object (`csdf/bmc/bmcir`).

```json
{"csdf-bmcir": 1, "diagram": <csdfir>, "checks": <checks data>}
```

Each part is read as its own format is: `diagram` as csdfir, `checks` as
the checks data (docs/GLUE_COMMANDS.md, Checks data and checks code). The
checks data is no annotation of the csdfir, since a tool reading csdfir
works alike without annotations, and the checks data means something.

The checks read only the diagram's signature: its channels with the
types of their fields, and its states with their variables and the
variables' types, never its transitions. `bmcir.Signature` is the SHA-256
of it. csdfbmcir does not record it, as it follows from the diagram: a
model and checks emitted of diagrams of one signature fit together, and a
driver refuses a model and checks of two (#665). Tools reading csdfbmcir
are named `csdfbmcir<purpose>`.

`csdfirbmclift CHECKS < DIAGRAM.json` writes the csdfbmcir: the one place
the checks data enters. It refuses checks data whose ghosts update on an
event that is neither a channel of the diagram nor tau
(`bmcir.Fit`), and shrinks the diagram by the reductions `-cone`, `-por`
and `-symmetry` choose, as `csdfirbmcshrink` does; with none it writes
the diagram as it reads it. `csdfirbmcshrink` stays until the emit and
the drivers read csdfbmcir (#665).

### The generated package

**The IR read.** `emit` reads the diagram's IR with `post_mode`, a
required field, and chooses the mode of each post by it alone, never by
the shape of a clause. In next-state-function mode an edge's post is,
until S0′ of docs/NEXT_STATE_FUNCTIONS.md, the internal `apply` (its
atom, `out` keys and hints); from S0′ it is the edge's atom itself,
called as a transition function, and the hints are data of the edge
(#651). An omitted post is
the identity on the target's variables (`core.Diagram.Identity`), which
`emit` writes as code and for which no stub is generated. The composed
terms (`join`, `promote`, `create`, `remove`), functions of the glue's
language over posts returning lists of states, arrive with S2′ and S6′
of docs/NEXT_STATE_FUNCTIONS.md; until then, writing the transitions as
code refuses an edge holding one, by its shape, as it refuses every edge
of a shape not yet written (docs/GLUE_COMMANDS.md, Implementation order,
step 6).

**The file of the convention.** A glue never reads the file of its
convention by itself; started with no argument it has no DEFS
(docs/GLUE_COMMANDS.md, Definitions). `emit` does not run
DEFS: it carries DEFS and the data of the checks into the package, and
the user runs DEFS by their own `go build` and by the model built, as
one runs `make` in a checkout. Instead, when no DEFS is given for
`emit`, that is when the command line of `-evaluator` is a command's name
alone, with no argument (or no `-evaluator` is given and the default
glue is started), `csdfiremit`:

1. asks the glue's command, as it is named, with the option
   `--convention` alone: `csdfglue-NAME --convention` prints the name of
   the file of its convention (`csdf-defs.go`), or nothing when it has
   none, as a glue of natural language, and exits 0, serving nothing and
   loading no file;
2. looks for a file of that name in the current directory, by its name
   alone, neither reading nor parsing it; a name there that is not a
   regular file, or that cannot be looked at, stops csdfiremit with exit 2;
3. starts the glue once, with the file's path as its DEFS argument when
   there is one, and sends it `emit`.

When the command line of `-evaluator` holds any argument, DEFS or an
option of the glue, csdfiremit asks no `--convention` and starts it as
given. A glue refusing `--convention` as an option it does not know, exiting
2 with the message its language's parser of options gives of an unknown
option naming it (Go's `flag provided but not defined: -convention`,
Python's argparse `unrecognized arguments: --convention`), is taken as
having no file of the convention, and csdfiremit says so on standard
error:

```
csdfiremit: DEFS: none (csdfglue-x does not answer --convention; no file of the convention was included)
```

Any other failure of `--convention`, another status or no exit by a
signal, stops csdfiremit with exit 2, its message naming the command and
followed by the glue's standard error.

So that nothing goes in unseen, csdfiremit, which named the files,
prints each on standard error:

```
csdfiremit: DEFS: ./csdf-defs.go (the file of csdfglue-go's convention)
```

`emit --aot` of a glue of natural language carries no DEFS.

Rationale. The glue never reads its file by itself; the tool names it
as the user would. `--convention` is an option of the command,
not a request of the protocol, so hello and its versions are unchanged,
and its answer changes nothing. Starting the command twice, once to ask
and once to serve, costs one process start, which an emit or a build,
one explicit act each run, need not avoid; DEFS given skip the question.

### Stubs ahead of time

A model of natural language compiled ahead of time is stubs, which the
user's coding agent fills in. The tool never updates stubs: each
`emit --aot LANG` writes a complete set for the current diagram into a
new directory, and never writes into a directory that exists.

- **Where.** Under the directory `-o` names, `stubs/vN/`, N one more than
  the greatest there (`v1` first). It holds the stubs as a package of the
  DEFS of LANG (`package defs` of Go) in `csdf_stubs.go` (or
  `csdf_stubs.py`), and the stubbed diagram: the same diagram with each
  prose atom replaced by the call of its stub, a diagram of LANG.
- **The previous version.** The file starts with a header naming the
  version before it, when there is one, for the agent to read as
  reference:

  ```go
  // Code generated by csdfglue-ja emit --aot; fill in every function.
  // Diagram: printer.puml (sha256 3f2a...)
  // Previous version: ../v2/csdf_stubs.go
  ```

- **Filled files.** `emit` reads no stub file and writes none but those
  of the new version; a version once written is the user's.

There is no migration and no merge: the agent fills the new version,
using the previous one. When it is filled, LANG's `emit` compiles the
stubbed diagram with `stubs/vN` as its DEFS, as any other.

A stub is a function per prose atom, named by its role, the line of its
edge and the atom's place among the clause's prose atoms from 1, its text
and line in a comment, its parameters the atom's holes, its body a panic:

```go
// printer.puml:123, post, atom 1 (next-state-function mode)
// next(n) = {n + 1}
func PostL123_1(n *value.Value) []map[string]*value.Value {
	panic("unimplemented: printer.puml:123")
}

// printer.puml:130, post, atom 1 (predicate mode)
// n' > n
func PostL130_1(n, n_ *value.Value) bool { panic("unimplemented: printer.puml:130") }

// printer.puml:123, guard, atom 1
// n < 3
func GuardL123_1(n *value.Value) bool { panic("unimplemented: printer.puml:123") }
```

Names need be unique and readable within one version only. Two edges
from different files on one line (an `!include`) are told apart by the
included file's base name after the line (`PostL12_door_1`); a start
edge's line is its own. Parameters and results are `*value.Value`, as
every function of the DEFS is (docs/GO_GLUE.md). A guard's stub returns
`bool`; an input function's (`InputsL40_1`) returns
`[][]*value.Value`, the tuples of the fields. A post's stub has the
shape of its edge's `post_mode`:

- in next-state-function mode it returns the set of records after the
  step, `[]map[string]*value.Value` (Python: `list[dict]`), each record
  keyed by the variables of the edge's target, until S3′ of
  docs/NEXT_STATE_FUNCTIONS.md, from which it returns a slice of the
  state type generated for the edge's target, the Go glue's
  `type S0 struct { … }` (#651);
- in predicate mode it is a predicate of the values before and after the
  step, its parameters the atom's holes with the primed ones after
  (`n_` for `n'`), and returns `bool`.

An omitted post has no stub (The generated package, The IR read).

Rationale. Maintainability: the tool has no logic of merging, and a file
the user filled is never at risk. Functionality: the agent sees both the
diagram's current clauses and its own earlier answers.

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
| bounded model checker | main, standard streams | csdfirbmc's options of the exploration (`--max-states`, `--jobs`, ...) | csdfirbmc's JSON report on stdout | 0 nothing found, 1 a deadlock or a broken invariant, 2 could not explore | csdf/bmc/conformance: a report expected per case |
| witness search | main, standard streams and files | `--witness DIR`, `--max-states`, `--jobs` | trace JSONs under DIR, their paths as a TSV of the column `path` on stdout, warnings on stderr | 0 written, 2 the search failed | none language-neutral (#690); a Go test of the coverage only |
| animation (planned) | a main over its standard streams, or WebAssembly over a Web Worker's messages | none | the model protocol, a JSON message per line or per worker message (docs/COMPILED_MODEL.md, Drivers) | 2 an option it does not take (as every main); none otherwise: a failed request is answered by an error message | the order of the edges only |
| guard judge | main, standard streams: a child process over one batch | `--guard-traces LIST` (`-` for stdin), `--max-runs N` | a JSON line per trace on stdout, in order (The guard judge, below) | 0 judged and printed, 2 refused (among them a trace of too many runs) | none (#690) |

The guard judge reads the traces of the trace list `--guard-traces LIST`
(`-` for standard input). A field of a trace's event is read as a
literal of the model's glue language, and a name as any value. It
replays each trace over the model and prints a JSON line per trace, in
order, `{"trace", "runs", "all", "some"}`, each item `{"edge",
"conjunct", "leaf", "value"}`: `all` the items every run covers, `some`
those only some runs cover, a run going on by τ past the trace's last
event counting toward `some` alone. `--max-runs` (default 1000) bounds
the runs of every prefix of a trace and of the whole trace with the runs
going on past its end; a trace exceeding it is refused with exit 2,
naming the trace, never judged in part. It takes none of csdfirbmc's
options, `--max-states` and `--jobs` included: it explores no state
space.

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
bounded model checker, the driver printing csdfirbmc's report; the cases
of the other interfaces are those the table above names.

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
- The animation, planned, is the main `cmd/anim` of the emitted
  module over its standard streams and `cmd/wasm` over a Web Worker's
  messages (docs/COMPILED_MODEL.md, Drivers); neither exists yet.
- csdf/bmc/witness is the witness search: its visitor answers the edges
  a state takes and its folder the first trace to each edge and end.
- csdf/bmc/driver/guardjudge is the guard judge, explored by no
  traversal: it replays a trace by `guard.Replay` (csdf/bmc/guard),
  reads a field as the Go glue's literal by `value.ParseGoLiteral`, and
  compares values by `value.Equal`.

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
