Glue protocol
=============

A glue gives the meaning of the atoms of one clause language
(docs/CLAUSE_DESIGN.md, P8). The tools fix the meaning of the structure
of a clause, its constructs and conjunction among them; a glue spells
and recognises the constructs (docs/NO_BUILTIN_SYNTAX.md), and no tool
parses an atom's text. This document specifies the requests and answers
between the tools and a glue, how a glue is named and started, and what
its `emit` writes. A glue, the model it emits (docs/MODEL.md) and the
drivers reading it (docs/DRIVERS.md) are coupled only by these
specifications.

The protocol is the evaluator protocol 3 (csdfbmc/protocol.py): a glue
reads one JSON request per line on its standard input and writes one
JSON answer per line on its standard output, in order. Any request may be
answered `{"error": MESSAGE}`. An ATOM is `{"text", "holes", "primed"}`:
the text without its holes, the argument each hole reads, and, per
argument, whether it is a value after the step. A glue never sees a name
of the diagram; values come by argument index, each a VALUE as the
protocol writes it.


Services
--------

A glue provides one or more services, and the tools ask it only what it
provides:

| Service | Requests |
|---|---|
| `evaluation` | `guard`, `post`, and the optional requests of evaluation (csdfbmc/protocol.py) |
| `rendering` | `render`, and `lift` of every marker |
| `proof` | `defs`, `define` |
| `emit` | `emit` |

A glue says what it provides and supports in its answer to hello:

```
{"op": "hello", "protocol": 3}
-> {"language": LANG, "protocol": 3,
    "provides": [SERVICE, ...], "supports": [OP, ...],
    "markers": VERSION, "reads": [VERSION, ...]}
```

- `language` is the clause language whose atoms the glue reads (Naming a
  glue).
- `provides` lists the services; absent, it means `["evaluation"]`.
- `supports` lists the optional requests the glue answers.
- `markers` is the version of the marker spellings a glue providing
  `rendering` renders, and `reads` the versions it lifts, `markers` among
  them. Both are required with `rendering` and absent otherwise.

A tool needing a service the glue does not provide refuses to start,
naming the service. A tool sends an optional request only to a glue
whose `supports` lists it.


Naming a glue
-------------

A tool names a glue in exactly two ways:

- `-evaluator LANG=CMD`: the glue of the language LANG that a tool
  renders, lifts and evaluates atoms through and asks the checks of;
  csdfirbmc spells it `--evaluator LANG=CMD`;
- `-prover LANG=CMD`: the proof glue of LANG that an obligation tool asks
  for `defs` and `define`.

LANG is a language and CMD a command line, split into words as a shell
splits them but without a shell. A language, wherever it is read (a
`CSDF-LANGUAGE` directive, a glue's hello, `-prose LANG`, `-target`, the
LANG of these options), is a word matching `[a-z0-9][a-z0-9-]*`; any
other is refused with exit 2.

- A word without `=` is refused with exit 2.
- Each option may be given once per language; one LANG given twice to
  one option is refused with exit 2, naming it.
- A tool uses, for a diagram, the glue given for the language the
  diagram records, and for a prose version, the glue given for the
  language that version records.
- A tool starts a glue when the run first needs its language, keeps it
  to the end of the run, and starts none for a language the run does not
  need.
- A glue whose hello reports a language other than its LANG is refused
  with exit 2, naming both; so is one that fails before it answers
  hello, naming its command line.
- `-prover` chooses by the language of the target. A `-prover` given only
  for a language the run does not use is refused with exit 2. `-prover`
  has no default glue: with none given for the target, the tool writes
  the obligation with its declarations undefined.

No tool knows a language by name; it knows the protocol.

Rationale. A glue's language is the user's to say: written beside the
glue, a mismatch is refused, and a tool starts only the glues the run
needs instead of starting every glue to learn its language.


Default glues
-------------

The default glue of a language LANG is the command `csdfglue-LANG` found
on the PATH, started with no argument. A tool starts it for a language
the run needs that no glue given to `-evaluator` serves. A default glue
whose command is not found, that fails before it answers hello, or whose
hello reports another language is refused with exit 2, naming the
language and the command.

A diagram that records no language has no default glue: a tool needing a
glue to read it refuses it with exit 2, saying to record the language by
`csdflint -rewrite`. For such a diagram `-rewrite` needs exactly one glue
given by `-evaluator`, and records its LANG.

The rule names no language: a glue of a third party installed as
`csdfglue-LANG` is a default glue as the bundled ones are. A default
glue is always a separate process.

**Security.** The command name is made of the language a diagram
records, which the grammar above keeps free of path separators and of a
leading `-`. The command is looked up on the PATH only, skipping every
entry that is not absolute, such as `.` or an empty one. A glue looks up
the commands it runs by the same rule, and loads no file of the current
directory but the DEFS it is given, so a checkout from elsewhere runs
none of its code by starting a default glue.

Rationale. A run's glues follow from its command line, the languages its
diagrams record and the `csdfglue-*` commands on the PATH. A wrapper
giving every bundled glue by a repeated `-evaluator` would start every
glue on every run and fail where one is not installed; the default starts
the glue of a language only when a diagram records it.


Bundled glues
-------------

Each bundled glue is a command `csdfglue-NAME`, NAME the `language` of
its hello, but for the two that need no prover:

| Command | Language | `provides` | `supports` |
|---|---|---|---|
| `csdfglue-python` | `python` | evaluation, rendering | symmetric, lint, lint_function, boundaries, inputs, lift, checks, decide, apply, ghosts, invariants, module_symmetric |
| `csdfglue-go` | `go` | evaluation, rendering, emit | lift, lint, lint_function, boundaries, inputs, transform, checks, decide, apply, ghosts, invariants, symmetric, module_symmetric |
| `csdfglue-isabelle` | `isabelle` | proof, rendering, emit | lift |
| `csdfglue-lean` | `lean` | proof, rendering, emit | lift, lint, lint_function |
| `csdfglue-isabelle-noprover` | `isabelle` | proof, rendering, emit | lift |
| `csdfglue-lean-noprover` | `lean` | proof, rendering, emit | lift |
| `csdfglue-ja` | `ja` | rendering | lift, lint, lint_function |
| `csdfglue-en` | `en` | rendering | lift, lint, lint_function |

`csdfglue-isabelle-noprover` and `csdfglue-lean-noprover` answer `defs`
and `define` as the glue of their prover does and render and lift the
markers by their spelling alone, reading nothing with the prover. Their
names are not `csdfglue-LANG`, so neither is a default glue; they are
named by `-prover`.


Glue settings
-------------

A glue's settings are its own options, given in the CMD that
`-evaluator` or `-prover` names. They are never options of a tool and
never environment variables: a variable would seem to act on a glue
given otherwise, which does not read it. What the PATH chooses, such as
the interpreter or compiler a glue runs, takes no setting.

The only environment variables read are these:

| Variable | Read by | Meaning |
|---|---|---|
| `CSDF_CACHE` | every command keeping a cache | the root of the caches, each command's under a directory named after it; by default the user's cache directory |
| `LEAN_SYSROOT` | the Lean glue | the Lean toolchain it reads atoms under; by default the one it was built with |


Definitions
-----------

Every glue is run as

```
csdfglue-NAME [DEFS...]
```

DEFS being files in the glue's language, written by the user, that the
glue puts before what it evaluates, as a header. No glue parses DEFS and
no tool reads or generates it. A glue loads DEFS when it starts and fails
then, with exit 2 before answering hello, on any error in them. Without
DEFS a glue still renders and lifts; an atom calling a name no DEFS
defines is an error of evaluation, naming it and the DEFS the glue read,
or saying it read none. A glue providing no service that reads
definitions refuses any DEFS.

A glue reading definitions has a file of its convention, named in its
help, such as `csdf-defs.py` or `CsdfDefs.thy`. A glue never reads that
file by itself: its DEFS are the files given as its arguments, and a
glue started with no argument has none.

Every `csdfglue-NAME` takes `--convention`, printing the name of the
file of its convention, or nothing when it has none, and exiting 0,
serving nothing and loading no file. `csdfiremit`, and only when the
command line it is given is a command's name with no argument, asks it
and names the file of that name in the current directory to the glue as
DEFS, saying so on standard error. A glue refusing `--convention` as an
option it does not know has, to csdfiremit, no file of the convention.

Rationale. A glue runs no definitions the user did not name to it, so
no tool starting a glue can run a checkout's code unseen, and no consent
is asked. The names of the conventions are the tools' own (`csdf-defs.*`,
and `CsdfDefs.*` for a prover, whose theory or module is named after its
file), so a file written for another purpose is not taken by chance.


Proof definitions
-----------------

A glue providing `proof` answers two requests:

```
{"op": "defs"} -> {"files": {BASENAME: TEXT, ...}}
{"op": "define", "target": LANGUAGE,
 "atom": ATOM | "function": FUNCTION | "type": TYPE,
 "name": NAME, "params": [NAME, ...]}
-> {"definition": TEXT} | {"definition": null}
```

- `defs` answers each DEFS file verbatim under its base name, `{}`
  without DEFS. DEFS of a proof glue is a theory or module of its own,
  imports included. The glue refuses at start, with exit 2, a DEFS whose
  base name is not the name of a theory or module.
- `define` holds exactly one of `atom`, `function` and `type`. `target`
  is optional and, when present, equals the glue's language; a request
  of another target is answered with an error. `name` is the constant
  the obligation declares and `params` the names of its parameters.
  TEXT is the entity's own text with each hole replaced by the name in
  `params` of the argument the hole reads: of an atom a truth over its
  arguments, of a function a value, of a type a truth over one value
  holding exactly of its members. `null` leaves the constant
  undefined.

One atom text is one constant however many clauses read it; atoms of one
text read with two arities, or disagreeing on which arguments are after
the step, are refused by a tool given a proof glue, naming the atom.

A name a DEFS defines is the user's; a name the obligation introduces is
the tool's, under the prefix `csdf_`, and DEFS defines no name beginning
`csdf_`.

`defs` is required of every glue providing `proof` and is not listed in
`supports`; a tool given a proof glue asks it once before writing
anything and refuses, with exit 2, a glue answering it with an error.

Rationale. DEFS of every glue is a file of its language as the user would
write it alone, imports included; as a theory of its own it imports as
any theory does, and no glue or tool parses it to move its imports.


Proofs
------

Writing a proof obligation is a driver (docs/DRIVERS.md) over a proof
glue's emitted model, the model's binding in the prover's language
(docs/MODEL.md, One model). The glue gives the model and the
definitions; the obligation's theorem and its build files are the
driver's.


Checks data and checks code
---------------------------

The **checks data** is one JSON file, of no language:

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

- `csdf-checks` is the version of this schema; a tool refuses another
  with exit 2.
- FUNCTION is the name of a function of the glue's DEFS. The data holds
  no value: a type's values, a ghost's initial value and a function of
  the environment are defined in DEFS.
- A type of `types` is named by the function of no parameter giving its
  DOMAIN (Types in DEFS); a ghost's `initial` by the function of no
  parameter giving its initial value.
- `symmetric` names types of `types`; another is refused.
- `ghosts` and `invariants` keep their order. The names an update or an
  invariant reads are the names of its function's parameters.
- `environment` is keyed by the function of an atom, its text with each
  hole written `$_N`. `true` and `false` give it that value; `decide` or
  `apply` names the function of DEFS deciding it as an atom or applying
  it as a term. A function of the environment is given here or defined in
  DEFS; `null` is refused.
- Every key is optional but `csdf-checks` and `types`; an unknown key is
  refused.

### Types in DEFS

A DOMAIN is what a type's function gives, built by the helpers of the
glue's language:

| DOMAIN | Means |
|---|---|
| the values listed | those values |
| a sample and values beyond it | a sample of the type, and the values beyond it |
| a record of fields | the records of the fields' domains, fields in order |
| an on-demand record | records never listed |
| a partial map of at most n keys | the partial maps from one domain to another |

A type built of another calls that type's function, so it has the
other's values. A sample bounds exploration only; a proof glue's DEFS
gives a type its values and no sample.

### The checks request

The **checks code**, the functions FUNCTION names, is in the glue's DEFS
and answered over the protocol:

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

- `types` gives each type the DOMAIN its function gives. `{"type": TYPE}`
  is the domain of another type of `types`; a TYPE not given and a cycle
  of types are refused. `size` null is every size.
- `ghosts` gives each ghost's initial value.
- READS is what each update and invariant reads; `environment` the
  functions of the environment the DEFS give.

The tools read the types and the ghosts' initial values from this
answer, never from the data. The glue refuses a FUNCTION its DEFS does
not define, and a function that does not give a DOMAIN or a value. A
tool sends `checks` before any request of evaluation to every glue whose
hello supports it. The atoms and DEFS reach the values of a type `T` by
a name the glue puts in their scope, `type_values("T")` in Python and
`TypeValues("T")` in Go, which no definition defines.

Rationale. Every value a diagram takes from outside is defined in DEFS,
in the language that reads it, so one checks data serves glues of
several languages, each with its own DEFS.


Lint
----

`lint` says, without values, whether an atom is of the glue's language
in its role:

```
{"op": "lint", "atom": ATOM, "role": "guard" | "post"}
-> {"ok": true} | {"ok": false, "why": MESSAGE}
```

csdflint asks it of every atom through the glue of the language a file
records, and says the atoms are not checked (`atom-language-unchecked`)
of a glue not supporting it. `lint_function` is `lint` of a next-state
function (docs/NEXT_STATE_FUNCTIONS.md, Delegated to the glue), asked of
every post of a diagram in the post mode next-state-func; a glue
supporting `lint` but not `lint_function` leaves the posts unchecked
(`function-language-unchecked`).


Rendering constructs
--------------------

A glue providing `rendering` spells the constructs as markers and lifts
them back (docs/NO_BUILTIN_SYNTAX.md):

```
{"op": "render", "form": FORM, "role": "guard" | "post", "primed": [BOOL, ...]}
-> {"atom": ATOM}
```

`primed` says, per argument of the form, whether it is a value after the
step; the glue copies it into the ATOM it answers. A glue providing
`rendering` answers `lift` of every atom whose text is a marker, or a
conjunction of markers and other atoms, and lists `lift` in `supports`.


Lifting atoms
-------------

A glue may lift an atom: tell the tools a form built of constructs,
smaller atoms and terms that is equivalent to it. An atom not lifted
stays opaque, an uninterpreted function of its arguments.

### Requests

```
{"op": "lift", "atom": ATOM, "role": "guard" | "post"}
-> {"lifted": FORM, "conjuncts": [ATOM, ...]} | {"lifted": null}

{"op": "term", "atom": ATOM, "values": [[VALUE, ...], ...]}
-> {"results": [VALUE, ...]}
```

`null` keeps the atom opaque. `conjuncts` are the top-level conjuncts of
FORM, nested `and` flattened, in order, each an ATOM over the lifted
atom's arguments; a FORM that is no `and` has one. Each, lifted again,
must be FORM's conjunct in its place; a tool checks it by a round trip
and stops with exit 2 when it fails.

| FORM | Means |
|---|---|
| `{"and": [FORM, ...]}` | the conjunction of the forms |
| `{"eq": [TERM, TERM]}` | `@eq` of the two terms |
| `{"in": [TERM, TERM]}` | `@in`: membership in a set, or a key of a map |
| `{"ne": [TERM, TERM]}` | `@ne`, only as a condition |
| `{"notin": [TERM, TERM]}` | `@notin`, only as a condition |
| `{"atom": ATOM}` | a smaller atom of the same language |

| TERM | Means |
|---|---|
| `{"arg": INDEX}` | the lifted atom's argument INDEX |
| `{"value": VALUE}` | a literal, its kind kept |
| `{"term": ATOM}` | a term of the glue's language over the lifted atom's arguments, valued by `term` |

The constructs compare values with their kinds: `1`, `true` and `1.0`
are three values. An inner ATOM ranges over the lifted atom's arguments:
its `holes` are their indices and its `primed` equals the lifted atom's.
`term` gives, per list of values of the lifted atom's arguments, the
value of the term. A glue answering `lift` with any `{"term": ...}`
supports `term`.

### Soundness

A lift is sound when, for every list of values of the kinds of the
atom's arguments:

- of a guard atom, the form holds exactly when the atom holds;
- of a post atom, the values after the step the form allows equal those
  the atom allows, for every list of values before the step.

The form of a post atom states every primed argument the atom
constrains. `ne` and `notin` determine no argument, so a primed argument
they mention is also stated by an `eq` or `in`. A `{"term": ATOM}` is
pure, deterministic and total on those values.

### Checking a lift

A tool uses a lift only after comparing it, on the samples of the types,
with the original atom: of a guard, the truth of both; of a post, per
list of values before the step, the sets of values after it, drawn from
the samples too. A lift that disagrees on any sample is disregarded, the
atom stays opaque, and the tool reports the atom and the sample.
Agreement on samples is a test, not a proof.


Boundaries
----------

A glue may answer the optional request `boundaries`, for selecting tests
of a guard (MC/DC and the on-off point method):

```
{"op": "boundaries", "role": "guard", "atom": ATOM}
-> {"tree": TREE} | {"tree": null}

TREE = {"or": [TREE, ...]} | {"and": [TREE, ...]} | {"not": TREE}
     | {"leaf": {"atom": ATOM, "points": [{"on": [VALUE, ...], "off": [VALUE, ...]}, ...] | null}}
```

The glue answers the atom's truth structure as a tree whose leaves are
its conditions. A leaf gives valuations of the atom's holes, in order, on
its boundary (`on`) and just off it (`off`): for `x == c`, `c` and one
value other than `c`; for `x < c`, the values on either side of `c`; for
a truth, the other truth; for an enumeration, only the literals the
diagram writes; `null` when the glue cannot tell, as for a call of a
function of DEFS, a quantifier or a comparison of two holes. A hole the
leaf does not read is `null` in its valuations, for the tool to fill. A
chained comparison `a < x < b` is the `and` of its pairs, and a
membership in a literal collection the `or` of the equalities, `not in`
its `not`.

A leaf's `atom` is its condition in the glue's language, over the
original atom's holes, so `guard` evaluates it with the original atom's
values; tools never read its text. A glue reads no DEFS and draws no
value from a type for this request. It answers `{"tree": null}` for an
atom it does not read, which the tool takes as one leaf without points,
and for the role `post`. A conjunct of a guard that is not an atom is one
leaf, not asked.

The tree selects tests; no tool checks or proves with it, and which
leaves to make false is the tool's choice.


Atoms in value position
-----------------------

A term of a construct may be an atom of the glue's language: a lifted
`{"term": ATOM}` stands where a value stands, as an `{"atom": ATOM}`
stands where a truth stands. A tool sees it as an opaque term over the
atom's arguments, passes it through a composition, a hiding, a promotion
and a lift as it passes an atom; the glue evaluates it by `term`; an
obligation declares it as a constant of its arguments, which the proof
glue gives by `define`. No form tells a call of a function of DEFS from
any other expression of the language.

A glue of natural language renders no term of another language.

Rationale. No new form is added, and an atom in value position is
handled as one in predicate position, by every tool and glue alike.


Emitted models
--------------

A glue providing `emit` writes the diagram's model (docs/MODEL.md) as
source of its language, plus the separate outputs the request lists:

```
{"op": "emit", "diagram": IR, "checks": CHECKS, "with": [OUTPUT, ...]}
-> {"files": {PATH: TEXT, ...}}
```

- The model is the binding of docs/MODEL.md in the glue's language: the
  diagram's transitions, its input functions and the values of its types,
  written as code calling the atoms and DEFS directly. Nothing of the
  diagram or of the checks data is read or interpreted when the model
  runs.
- `with` names the outputs to write beside the model. The outputs that
  exist are those the driver records define (docs/DRIVERS.md); `checks`
  is the checks data the outputs reading it need. A glue refuses, naming
  it, an output it does not provide.
- emit never writes a main or a driver. The glue writes source only; the
  user builds it with the language's own tools.
- The environment is fixed when the model is emitted: every function of
  it is defined in DEFS or given in the checks data.

`emit` handles every shape of the diagram's IR: edges with no event, a
channel, a literal, a received value or a sent value (docs/MODEL.md, Edge
event patterns); guards of atoms, of the constructs and of `@inputs`;
posts in predicate mode, of atoms and the constructs fixing or bounding
the values after the step, promotion's frames among them, and in
next-state-function mode, of functions of the glue's language; an
omitted post, the identity on the target's variables; and end edges. A
glue that cannot write a shape refuses the request, naming the shape; it
never interprets one.

csdfiremit sends `emit` to the glue of the diagram's language and writes
the files under a directory.

Rationale. A compiled model runs without interpreting the diagram, so a
driver in a compiled language with no eval explores it at native speed,
and every glue's `emit` writes the same shape. What a single driver needs
is that driver's output, so the model does not grow with each driver.


Versioning
----------

Every request here but `defs` is optional, and every hello field added
has a default: a glue answering none of them answers protocol 3
unchanged, and a tool not sending them works with any glue. `defs` is
required of every glue providing `proof`.
