Glue commands
=============

Status: decided (2026-12-04), except the two questions of Open, below.
Not implemented: every part applies from the major release
(docs/NO_BUILTIN_SYNTAX.md, Migration step 5) and lands in the increments
of Implementation order. This is a design record.


Context
-------

A tool names the glue it reads clauses through (docs/GLUE_CAPABILITIES.md)
in one of several ways, and some ways are of one language only:

- `-evaluator CMD`, the command line of any glue of the evaluator protocol;
- `-evaluator-module MODULE` with `-python`, a glue written in Python, run
  from the sources the tool carries, or loaded in-process by csdfbmc;
- `-evaluator-go`, the Go glue's marker table in-process
  (csdf/bmc/gomarkers), and the in-process lift of every diagram recording
  `CSDF-LANGUAGE go` with no option at all;
- `-prover CMD` and `-prover-module MODULE` with `-python`, a proof glue;
- `csdfbmc go`, which compiles the atoms of a diagram with Go definitions
  and a Go checks module into an executable walking in-process
  (docs/GO_GLUE.md);
- csdfreplweb's `-go-defs`, `-go-module` and `-go-cache`, the Go glue built
  to WebAssembly, and its Python glue run in Pyodide.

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

- `-evaluator CMD`: the glue a tool renders and lifts the constructs
  through, evaluates atoms through, and asks the checks of; csdfbmc spells
  it `--evaluator CMD`;
- `-prover CMD`: the proof glue an obligation tool asks for definitions
  (`define`).

CMD is a command line, split into words as a shell splits them but
without a shell. A tool that reads a prose version of a diagram names the
glue of each of its languages by `-prose-evaluator LANG=CMD`, the
`-evaluator` of that version.

No tool takes `-evaluator-go`, `-evaluator-module`, `-prover-module`,
`-python`, `-go-defs`, `-go-module`, `-go-cache` or `-pyodide`, and no
tool lifts a diagram in-process by its recorded language: a diagram
recording `CSDF-LANGUAGE go` is lifted through `-evaluator` as one
recording any other language. csdfbmc has no subcommand `go`. A tool
knows no language by name; it knows the protocol.

A tool reading a diagram that records a language refuses with exit 2 a
glue whose hello names another, as docs/NO_BUILTIN_SYNTAX.md (The
language of a CSDF) says.

### Bundled glues

Each glue a release bundles is a command of its own, named
`csdfglue-NAME`, NAME the `language` of its hello, as `CSDF-LANGUAGE`
records it:

| Command | Language | Services |
|---|---|---|
| `csdfglue-python` | `python` | evaluation, rendering, checks |
| `csdfglue-go` | `go` | evaluation, rendering, checks |
| `csdfglue-isabelle` | `isabelle` | proof, rendering |
| `csdfglue-lean` | `lean` | proof, rendering |
| `csdfglue-ja` | `ja` | rendering |
| `csdfglue-en` | `en` | rendering |

csdfbmc.python_glue is csdfglue-python, csdfbmc.prover_glue is split into
csdfglue-isabelle and csdfglue-lean, and csdfbmc.nl_glue into csdfglue-ja
and csdfglue-en. A glue of a third party is a command speaking the
protocol, named by the same convention, and is given to the tools as
the bundled ones are:

```console
$ csdfparallel -evaluator 'csdfglue-python defs.py' a.puml b.puml
$ csdfbmc printer.json checks.json --evaluator 'csdfglue-go defs.go'
$ csdflivelockfree -target isabelle -prover 'csdfglue-isabelle Defs.thy' a.puml
$ csdfpromote -evaluator csdfglue-ja local.puml global.puml
```

A setting of a glue's own is an environment variable the glue reads,
never an option of a tool:

| Variable | Read by | Meaning |
|---|---|---|
| `CSDF_PYTHON` | the glues written in Python, and csdfbmc's launcher | the interpreter, a path or a name on the PATH; default `python3` |
| `CSDF_GO` | csdfglue-go | the go command; default the `go` on the PATH |
| `CSDF_CACHE` | every command keeping a cache | the root of the caches, each command's under a directory named after it; default the user cache directory |

csdfglue-go compiles the atoms it is asked of with its definitions, as
csdf/bmc/compile does (docs/GO_GLUE.md, Compilation), and keeps the
result under `$CSDF_CACHE/csdfglue-go`; the tools neither build nor cache
anything of a glue.

### Definitions

Every glue is run as

```
csdfglue-NAME [DEFS...]
```

DEFS being files of code in the glue's language, written by the user;
no tool generates them:

| Glue | DEFS |
|---|---|
| csdfglue-python | one or more `.py` files, such as `defs.py` |
| csdfglue-go | one or more `.go` files of package `defs` (files, not a directory) |
| csdfglue-isabelle | one theory, such as `Defs.thy` |
| csdfglue-lean | one module, such as `Defs.lean` |
| csdfglue-ja, csdfglue-en | none; a DEFS is refused |

DEFS is optional. A glue loads its DEFS when it starts and fails then,
with exit 2 and before answering hello, on any error in them. DEFS is
read only by the services that need it, evaluation, checks and proof;
rendering needs none. Without DEFS a glue still renders and lifts; an
atom calling a name no DEFS defines is an error of evaluation, naming it;
and a proof glue defines no function or type, which stays declared under
its `TODO(csdf)` marker. A glue providing no service that reads
definitions refuses any DEFS.

### Checks data and checks code

The checks module is split in two.

The **checks data** is one JSON file, of no language, that csdfbmc and
the obligation tools (csdflivelockfree, csdfrefinement, obligationirc)
take: csdfbmc as its second argument, where it takes the checks module
now, the others and the REPL family by `-checks FILE`:

```
{
  "csdf-checks": 1,
  "types": {TYPE: DOMAIN, ...},
  "symmetric": [TYPE, ...],
  "ghosts": [{"name": NAME, "initial": VALUE,
              "updates": {EVENT: FUNCTION, ...}}, ...],
  "invariants": [{"name": NAME, "holds": FUNCTION}, ...],
  "environment": {ATOM-FUNCTION: true | false | null
                  | {"decide": FUNCTION} | {"apply": FUNCTION}, ...}
}
```

with

```
DOMAIN = {"values": [VALUE, ...]}
       | {"sample": {"values": [VALUE, ...], "beyond": DOMAIN}}
       | {"record": [{"name": FIELD, "domain": DOMAIN}, ...]}
       | {"on_demand_record": [{"name": FIELD, "domain": DOMAIN}, ...]}
       | {"partial_map": {"keys": DOMAIN, "values": DOMAIN, "size": N | null}}
```

- `csdf-checks` is the version of this schema, 1; a tool refuses another
  with exit 2.
- VALUE is a value as the evaluator protocol writes it
  (csdfbmc/protocol.py).
- A record's fields are a list, in the order they are written, as
  `record(x=XS, y=YS)` keeps them. `size` null is every size.
- `types`, `symmetric` and the refusals of `checks.Module.Check` and
  csdfbmc.checks (docs/GO_GLUE.md, The checks module) are as today, read
  from the JSON.
- `ghosts` and `invariants` keep their order. An update, an invariant and
  a function of the environment given by code is named by FUNCTION, the
  name of a function of the glue's DEFS; the names it reads are the names
  of that function's parameters, as a Python function's are today.
- `environment` is keyed by the function of an atom (`clause.FunctionOf`:
  its text with each hole written `$_N`). `true` and `false` give it that
  value, `null` leaves it to `--env`, and `decide` or `apply` names the
  function of the DEFS that decides it as an atom or applies it as a term.
- Every key is optional but `csdf-checks` and `types`; an unknown key is
  refused.

The **checks code**, the functions FUNCTION names, is in the glue's DEFS
and answered over the protocol: the `checks` request carries the checks
data,

```
{"op": "checks", "data": CHECKS-DATA}
-> {"ghosts": [{"name": NAME, "updates": {EVENT: READS, ...}}, ...],
    "invariants": [{"name": NAME, "reads": READS}, ...],
    "environment": {ATOM-FUNCTION: "function", ...}}
```

so that the glue knows the types its DEFS enumerates (`type_values("T")`,
`spec.TypeValues("T")`) and the functions the data names, and refuses a
FUNCTION its DEFS does not define; `decide`, `apply`, `ghosts`,
`invariants` and `module_symmetric` are answered as today. A tool sends
`checks` before any request of evaluation. A run without code in its
checks data asks no glue for checks.

The obligation tools read `types` to define a type of the skeleton from
its values, and nothing else of the data.

### Proof definitions

The definitions of a proof glue are ordinary definitions of the prover,
written in the DEFS theory or module, in place of a Python dict of
strings. How they reach the skeleton is Open, below.

### The web REPL

csdfreplweb takes a glue as every tool does, by `-evaluator CMD`. How the
page runs it is Open, below; in either option the tool runs no language
of its own choosing in the page.

### Migration

Every option removed is a break of backward compatibility, in the major
release. csdflint `-rewrite` rewrites no command line, so the README,
the tutorial and the examples give each removed spelling its replacement:

| Removed | Written instead |
|---|---|
| `-evaluator-go` | `-evaluator csdfglue-go` |
| `-evaluator-module "csdfbmc.python_glue defs.py"` with `-python P` | `-evaluator 'csdfglue-python defs.py'` with `CSDF_PYTHON=P` |
| `-evaluator-module "csdfbmc.nl_glue ja"` | `-evaluator csdfglue-ja` |
| `-prover-module "csdfbmc.prover_glue isabelle defs.py"` | `-prover 'csdfglue-isabelle Defs.thy'`, the definitions moved into the theory |
| `csdfbmc go DIAGRAM DEFS-DIR MODULE-DIR` | `csdfbmc DIAGRAM checks.json --evaluator 'csdfglue-go DEFS-DIR/*.go'` |
| a checks module `checks.py` | `checks.json` and the functions it names in the DEFS |
| `CSDFBMC_PYTHON`, `CSDFBMC_GO`, `CSDFBMC_CACHE` | `CSDF_PYTHON`, `CSDF_GO`, `CSDF_CACHE` |
| csdfreplweb `-go-defs`, `-go-module`, `-go-cache`, `-pyodide` | `-evaluator CMD`, as Open settles |

`-python` of csdflivelockfree and csdfrefinement, which ran both of their
glues, goes with the rest.


Open
----

### Definitions of a proof glue

(a) **The skeleton imports the user's theory.** The obligation skeleton
is split into a base theory defining `val` (`Val`) and the `csdf_*`
constants, which DEFS imports, and the obligations, which import the base
and DEFS. A proof glue tells the tool, by a request, the theory or module
to import and the names DEFS defines; the tool writes the import and
omits the `TODO(csdf)` declaration of each name defined. `define` stays
for atoms only.

- The user writes every form of the prover (`fun` with its termination,
  lemmas, auxiliary definitions) and the prover checks DEFS where it is
  written, with its own error positions.
- The skeleton's output changes shape (two files, an import), a break of
  its readers, and a Lean DEFS must be on the module path of the build.
- The tool reads no prover text: the glue names what is defined.

(b) **The glue answers `define` from the parsed DEFS.** The skeleton is
as today; the glue parses DEFS and answers each function and type with
the text of its definition.

- The skeleton's output and the protocol are unchanged.
- The glue parses the prover's language: a `definition` is copied, but a
  `fun` of several equations, a definition depending on another, or a
  lemma has no TEXT of `define`'s shape, and is refused or lost.

Recommended: (a). (b) puts a parser of each prover in its glue and still
cannot carry what users write; (a) leaves the prover to read the
prover's language, at the cost of one break of the skeleton's shape in
the same major release.

### The web REPL

(a) **The glue gives the page a web build of itself.** A glue providing
a new service `web` answers `{"op": "web"}` with the files of a module
that runs in a Web Worker and answers the protocol's requests, one JSON
line in and one out, as the command does. csdfreplweb carries those
files, opaque to it, and the page's checker, its own and of no language
(the Go walk, csdf/bmc/explore, built to WebAssembly by the tool's
release), asks them. csdfglue-go answers with its atoms and DEFS
compiled to WebAssembly (docs/GO_GLUE.md, WebAssembly); csdfglue-python
with its sources and DEFS run in Pyodide, the Pyodide location being its
own setting.

- One path for every language; a third party's glue works in the page by
  providing `web`.
- The page's checker becomes the tool's own WebAssembly in place of
  `csdfbmc next` in Pyodide; the Go glue's build no longer carries a walk.
- A request crosses the boundary of two WebAssembly modules as JSON,
  which is to be measured with the rest (Implementation order, step 2).

(b) **The page suggests no values for a glue.** csdfreplweb lifts the
diagram through `-evaluator` when it builds the page, as it does now, and
the page explores by the constructs alone.

- Nothing new in the protocol; the page loses the suggestion of values.

Recommended: (a), as the one form keeping what the page does without a
special case.


Implementation order
--------------------

Each step is a stacked pull request into the major release, its
increments each a failing test first and one commit:

1. This record.
2. **Measurement, a gate.** Before the in-process paths are removed, the
   time of a composition and a lift (csdfparallel, csdfhide, csdfpromote,
   csdflint over the examples) is measured in-process (`-evaluator-go`)
   and through a separate glue process speaking the protocol, and so is
   csdfbmc's walk with `--evaluator-module` against `--evaluator`, and
   `csdfbmc go` against csdfbmc with a Go glue process. The numbers are
   recorded in the pull request; a slowdown the maintainer does not
   accept stops step 6 and step 7 until a remedy is decided.
3. csdfglue-python, csdfglue-ja and csdfglue-en as commands, with DEFS and
   the refusal of DEFS.
4. csdfglue-isabelle and csdfglue-lean, with the option of Open chosen.
5. The checks data: its reader in csdfbmc and in the Go tools, the
   `checks` request carrying it, and the checks modules of the examples
   split into data and DEFS.
6. csdfglue-go: rendering, evaluation and checks over the protocol, its
   compilation and cache under `CSDF_CACHE`.
7. The special cases removed from the tools: one option set declaring
   `-evaluator` (and `-prover`, `-prose-evaluator`) shared by every tool,
   csdflint's own declarations among them; `-evaluator-go`,
   `-evaluator-module`, `-prover-module`, `-python` and the in-process lift
   of `go` removed; `csdfbmc go` removed; the REPL family (csdfrepl,
   csdfreplcmd, csdfrepld) and csdfreplweb taking the glue as Open
   settles.
8. The examples, the tutorial and the README migrated, with the notes of
   Migration, and `csdflint -rewrite` run over the diagrams where their
   markers change.


Consequences
------------

- A tool's command line names a glue in one way for every language, and a
  language is added by shipping a command.
- A glue's settings are its environment's; a tool's usage lists none of
  them.
- Every composition and every evaluation crosses a process boundary,
  in-process Go and Python included, at the cost step 2 measures.
- The checks of a model are data any tool reads and code only its glue
  runs; the same checks data serves the checker and the provers.
- A Python checks module, a Python dict of prover definitions and a
  directory of Go definitions are no longer read.
