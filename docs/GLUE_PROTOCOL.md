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

This is protocol 3. A glue reads one JSON request per line on its
standard input and writes one JSON answer per line on its standard
output, in order. `hello` comes first and agrees on the protocol for the
rest of the session; a glue refuses a request before it and a protocol
it does not speak. Any request may be answered `{"error": MESSAGE}`.

An ATOM is `{"text": [TEXT, ...], "holes": [INDEX, ...], "primed":
[BOOL, ...]}`: the text without its holes, one piece more than the
holes; the argument each hole reads; and, per argument, whether it is a
value after the step. A glue never sees a name of the diagram; values
come by argument index. An atom is pure and deterministic, so a tool may
answer a request again from what it was told for the same atom and
values.

A VALUE is written in JSON as integers, finite floats, strings, booleans
and null are, and as `{"tuple": [VALUE, ...]}`, `{"set": [VALUE, ...]}`
and `{"map": [[VALUE, VALUE], ...]}` for the containers. A number with a
point or an exponent is a float and any other an integer, of any size: 1
and 1.0 are two values. NaN and the infinities are no values; negative
zero is read as zero. An instance of a family is `{"instance": {"fields":
[[VALUE, VALUE], ...], "at": [VIEW, ...], "views": [VIEW, ...]}}`: the
fields its family observes, the views it is at and every view of its
family (docs/PROMOTION.md, Observations); a glue reads it as the map of
its fields.


Services
--------

A glue provides one or more services, and the tools ask it only what it
provides:

| Service | Requests |
|---|---|
| `evaluation` | `guard`, `post` (Evaluation) |
| `rendering` | `render`; and `lift`, which it supports (Rendering constructs) |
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
- `provides` lists the services; absent, it means `["evaluation"]`. A
  proof glue provides `emit`, which writes a proof binding (Proof
  definitions).
- `supports` lists the optional requests the glue answers.
- `markers` is the version of the marker spellings a glue providing
  `rendering` renders, and `reads` the versions it lifts, `markers` among
  them. Both are required with `rendering` and absent otherwise.

A tool needing a service the glue does not provide refuses to start,
naming the service. A tool sends an optional request only to a glue
whose `supports` lists it.


Evaluation
----------

A glue providing `evaluation` answers:

```
{"op": "guard", "atom": ATOM, "values": [[VALUE, ...], ...]}
-> {"results": [BOOL, ...]}
{"op": "post", "atom": ATOM, "values": [[VALUE, ...], ...]}
-> {"results": [[[VALUE, ...], ...], ...]}
```

`values` lists, per evaluation, the values of the atom's arguments by
index. `guard` answers the atom's truth for each; `post`, given the
values before the step, answers for each the lists of values after it
the atom allows, one value per primed argument, in order.

It may support these, each listed in `supports`:

| Request | Answer |
|---|---|
| `{"op": "inputs", "function": NAME, "values": [[VALUE, ...], ...]}` | `{"results": [[VALUE, ...], ...]}`: per list of the values of the source's variables, in declaration order, the values the input function gives |
| `{"op": "transform", "post": ATOM, "values": [[VALUE, ...], ...]}` | `{"results": [[{NAME: VALUE, ...}, ...], ...]}`: per list of the values before the step, the records the next-state function returns |
| `{"op": "decide", "function": FUNCTION, "values": [[VALUE, ...], ...]}` | `{"results": [BOOL, ...]}`: the truth a function of the environment gives |
| `{"op": "apply", "function": FUNCTION, "values": [[VALUE, ...], ...]}` | `{"results": [VALUE, ...]}`: the value a function of the environment gives |
| `{"op": "ghosts", "event": EVENT, "envs": [BINDING, ...]}` | `{"results": [[VALUE, ...], ...]}`: per binding of a step of the event, every ghost's value after it, in order |
| `{"op": "invariants", "envs": [BINDING, ...]}` | `{"results": [[NAME, ...], ...]}`: per binding of a state, the invariants it breaks, in order |
| `{"op": "symmetric", "atom": ATOM, "params": [INDEX, ...], "maps": [INDEX, ...], "groups": [[ID, ...], ...]}` | `{"symmetric": true}` or `{"symmetric": false, "why": MESSAGE}`: whether the atom tells apart two IDs of a group, which the arguments `params` range over and the arguments `maps` are keyed by |
| `{"op": "module_symmetric", "names": [NAME, ...], "maps": [NAME, ...], "groups": [[ID, ...], ...]}` | as `symmetric`, of the checks code |
| `checks` | the checks code (The checks request) |
| `lint`, `lint_function` | whether an atom is of the glue's language (Lint) |
| `lift`, `term` | the form of an atom and the value of a term (Lifting atoms) |
| `boundaries` | the truth structure of a guard (Boundaries) |

FUNCTION is an atom's function, its text with each hole written `$_N`.
A BINDING is `{NAME: VALUE, ...}`: the ghosts and the state's
variables, and on a step the event's value under the name the edge
binds it to.


Naming a glue
-------------

A tool is given at most one glue per language, each a command line;
a language with none given is served by its default glue (Default
glues). A language, wherever it is read (a `CSDF-LANGUAGE` directive, a
glue's hello), is a word matching `[a-z0-9][a-z0-9-]*`; any other is
refused with exit 2.

- A tool uses, for a diagram, the glue of the language the diagram
  records, and for a prose version, the glue of the language that
  version records.
- A tool starts a glue when the run first needs its language, keeps it
  to the end of the run, and starts none for a language the run does not
  need.
- A glue whose hello reports a language other than the one it was given
  for is refused with exit 2, naming both; so is one that fails before
  it answers hello, naming its command line.

No tool knows a language by name; it knows the protocol.

Rationale. A glue's language is the user's to say: a glue reporting
another is refused, and a tool starts only the glues the run needs
instead of starting every glue to learn its language.


Default glues
-------------

The default glue of a language LANG is the command `csdfglue-LANG` found
on the PATH, started with no argument. A tool starts it for a language
the run needs that no glue given serves. A default glue
whose command is not found, that fails before it answers hello, or whose
hello reports another language is refused with exit 2, naming the
language and the command.

A diagram that records no language has no default glue: a tool needing a
glue to read it refuses it with exit 2.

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

Rationale. Giving every bundled glue explicitly would start every glue
on every run and fail where one is not installed; the default starts the
glue of a language only when a diagram records it.


Bundled glues
-------------

Each bundled glue is a command `csdfglue-NAME`, NAME the `language` of
its hello, but for the two that need no prover:

| Command | Language | Services |
|---|---|---|
| `csdfglue-python` | `python` | evaluation, rendering, emit |
| `csdfglue-go` | `go` | evaluation, rendering, emit |
| `csdfglue-isabelle` | `isabelle` | rendering, emit |
| `csdfglue-lean` | `lean` | rendering, emit |
| `csdfglue-isabelle-noprover` | `isabelle` | rendering, emit |
| `csdfglue-lean-noprover` | `lean` | rendering, emit |
| `csdfglue-ja` | `ja` | rendering, emit |
| `csdfglue-en` | `en` | rendering, emit |

`csdfglue-isabelle-noprover` and `csdfglue-lean-noprover` emit as the
glue of their prover does and render and lift the markers by their
spelling alone, reading nothing with the prover. Their names are not
`csdfglue-LANG`, so neither is a default glue.


Glue settings
-------------

A glue's settings are its own, given in its command line, never
environment variables: a variable would seem to act on a glue given
otherwise, which does not read it. The interpreter or compiler a glue
runs is such a setting, an option of the glue (`--python`, `--go`). The one
environment variable a tool or a glue reads is `CSDF_CACHE`: the root
under which every command keeping a cache keeps it, in a directory named
after the command, by default the user's cache directory.


Definitions
-----------

Every glue is run as

```
csdfglue-NAME [OPTION...] [DEFS...]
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
help, such as `csdf-defs.py` or `CsdfDefs.thy`, which a tool asks it by
`--convention`. A glue never reads that file by itself: its DEFS are the
files given as its arguments, and a glue started with no argument has
none.

Rationale. A glue runs no definitions the user did not name to it, so
no tool starting a glue can run a checkout's code unseen, and no consent
is asked. The names of the conventions are the tools' own (`csdf-defs.*`,
and `CsdfDefs.*` for a prover, whose theory or module is named after its
file), so a file written for another purpose is not taken by chance.


Proof definitions
-----------------

A proof glue's `emit` writes the model's binding in the prover's
language (docs/MODEL.md, One model): a theory or module holding the
initial states, the transitions, termination ↓ and the inputs as sets
and relations, and, with them, its definitions and DEFS. That theory is the binding; a driver
reading it asks the glue nothing more.

- DEFS of a proof glue is a theory or module of its own, imports
  included, carried verbatim under its base name. The glue refuses at
  start, with exit 2, a DEFS whose base name is not the name of a theory
  or module.
- Each atom, function of the environment and type is a constant of the
  binding, defined by its own text with each hole replaced by the name of
  the parameter it reads: of an atom a truth over its arguments, of a
  function a value, of a type a truth over one value holding exactly of
  its members.
- One atom text is one constant however many clauses read it; atoms of
  one text read with two arities, or disagreeing on which arguments are
  after the step, are refused, naming the atom.
- A name a DEFS defines is the user's; a name the binding introduces is
  under the prefix `csdf_`, and DEFS defines no name beginning `csdf_`.
- No value type is part of the glue contract: a uniform type a theorem
  needs is the obligation's own.

Rationale. DEFS of every glue is a file of its language as the user would
write it alone, imports included; as a theory of its own it imports as
any theory does, and no glue or tool parses it to move its imports.


Checks data and checks code
---------------------------

The **checks data** is one JSON file, of no language:

```
{
  "csdf-checks": 3,
  "symmetric": [TYPE, ...],
  "ghosts": [{"name": NAME, "initial": FUNCTION,
              "updates": {EVENT: FUNCTION, ...}}, ...],
  "invariants": [{"name": NAME, "holds": FUNCTION}, ...]
}
```

- `csdf-checks` is the version of this schema; a tool refuses another
  with exit 2.
- FUNCTION is the name of a function of the glue's DEFS. The data holds
  no value: a ghost's initial value is given by the function of no
  parameter `initial` names.
- `symmetric` names types the DEFS define (Types in DEFS).
- `ghosts` and `invariants` keep their order. The names an update or an
  invariant reads are the names of its function's parameters.
- Every key is optional but `csdf-checks`; an unknown key is refused.

### Types in DEFS

A type is its predicate: a function of the DEFS, named by the glue's
convention, saying whether a value belongs to the type, `values(T)` of
docs/MODEL.md. A received value is always given by an input function.

### The environment

The functions of the environment, the atoms a diagram leaves to the
world outside it, are functions of the DEFS only.

### The checks request

The **checks code**, the functions FUNCTION names, is in the glue's DEFS
and answered over the protocol:

```
{"op": "checks", "data": CHECKS-DATA}
-> {"ghosts": [{"name": NAME, "initial": VALUE,
                "updates": {EVENT: READS, ...}}, ...],
    "invariants": [{"name": NAME, "reads": READS}, ...]}
```

`ghosts` gives each ghost's initial value, and READS what each update and
invariant reads. The glue refuses a FUNCTION its DEFS does not define. A
tool sends `checks` before any request of evaluation to every glue whose
hello supports it.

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

`lint_function` is `lint` of a next-state function
(docs/NEXT_STATE_FUNCTIONS.md, Delegated to the glue), with the role
`post`.


Rendering constructs
--------------------

A glue providing `rendering` spells the constructs as markers and lifts
them back (docs/NO_BUILTIN_SYNTAX.md):

```
{"op": "render", "form": FORM, "role": "guard" | "post", "primed": [BOOL, ...]}
-> {"atom": ATOM}
```

FORM is a construct as Lifting atoms writes it; how a glue spells it as
a marker is the glue's own, which no tool reads. `primed` says, per
argument of the form, whether it is a value after the step; the glue
copies it into the ATOM it answers. A glue providing `rendering` lists
`lift` in `supports` and answers it of every atom whose text is a marker,
or a conjunction of markers and other atoms.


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

A tool uses a lift only after comparing it with the original atom on
values of its arguments: of a guard, the truth of both; of a post, the
values after the step each allows. A lift that disagrees is disregarded,
the atom stays opaque, and the tool reports the atom and the values.
Agreement on values tried is a test, not a proof.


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
obligation binding defines it as a constant of its arguments. No form
tells a call of a function of DEFS from any other expression of the
language.

Rationale. No new form is added, and an atom in value position is
handled as one in predicate position, by every tool and glue alike.


Emitted models
--------------

A glue providing `emit` writes the diagram's model (docs/MODEL.md),
plus the separate outputs the request lists. A glue of a programming
language or of a prover writes source of its language; a glue of natural
language writes source in the language of the driver that reads it
(Models of natural language):

```
{"op": "emit", "diagram": IR, "checks": CHECKS, "with": [OUTPUT, ...], "aot": LANG}
-> {"files": {PATH: TEXT, ...}}
```

- The model is a binding of docs/MODEL.md: the diagram's transitions,
  its input functions and its types, written as code calling the atoms
  and DEFS directly. Nothing of the
  diagram or of the checks data is read or interpreted when the model
  runs.
- `aot`, optional, asks a glue of natural language for stubs (Models of
  natural language).
- `with` names the outputs to write beside the model. The outputs that
  exist are those the driver records define (docs/DRIVERS.md); `checks`
  is the checks data the outputs reading it need. A glue refuses, naming
  it, an output it does not provide.
- emit never writes a main or a driver. The glue writes source only; a
  driver builds it with the language's own tools.
- The environment is fixed when the model is emitted: every function of
  it is defined in DEFS.

`emit` handles every shape of the diagram's IR: edges with no event, a
channel, a literal, a received value or a sent value (docs/MODEL.md, Edge
event patterns); guards of atoms, of the constructs and of `@inputs`;
posts in predicate mode, of atoms and the constructs fixing or bounding
the values after the step, promotion's frames among them, and in
next-state-function mode, of functions of the glue's language; an
omitted post, the identity on the target's variables; and end edges. A
glue that cannot write a shape refuses the request, naming the shape; it
never interprets one.

### Models of natural language

A glue of natural language providing `emit` writes a model in one of two
ways:

- **just in time**: a model in the language of the driver reading it,
  built of an oracle (docs/MODEL.md, The oracle), asking it each guard
  and post;
- **ahead of time**: with `"aot": LANG` in the request, stubs in the
  language LANG for the user's coding agent to fill, each a function per
  prose atom whose body fails until filled.

Ahead of time, `emit` never updates stubs: each request writes a
complete set for the current diagram into a new directory `stubs/vN/`, N
one more than the greatest there, and never writes into a directory that
exists. The set is a package of DEFS of LANG and the stubbed diagram, the
diagram with each prose atom replaced by the call of its stub. Its
header names the previous version, if any, for the agent to read. A
stub is named by its role, the line of its edge and the atom's place
among the clause's prose atoms, carries the atom's text and line in a
comment, takes the atom's holes as parameters, and has the shape of its
edge's post mode. Once filled, LANG's `emit` emits the stubbed diagram
with `stubs/vN` as its DEFS.

Rationale. A compiled model runs without interpreting the diagram, so a
driver in a compiled language with no eval explores it at native speed.
What a single driver needs is that driver's output, so the model does not
grow with each driver. Stubs are never merged, so a file the user filled
is never at risk.


HTTP bridge
-----------

`csdfbridge-http` relays the glue protocol over HTTP, one request to one
answer. It wraps a glue command and is a glue of the wrapped glue's
language, answering hello with that glue's language and services; it is
not named `csdfglue-NAME` and is never a default glue. It serves the
protocol of the glue it runs, or relays each request to a URL where a
backend is hosted.


Versioning
----------

`hello` and the requests of each service a glue provides are required of
it; every other request is optional, listed in `supports`. Every hello
field added has a default, so a tool not sending an optional request
works with any glue.
