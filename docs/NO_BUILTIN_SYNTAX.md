No builtin syntax
=================

Status: decided (2026-12-02). This is a design record. Not implemented.


Context
-------

A clause in a CSDF is written today in two languages: the atoms of a glue,
and a syntax of the tools' own, the builtins. Authors write some of them
(`@eq`, `@in`, `@ne`, `@notin`, `@at`, `@update`, `@frame`, `@empty`,
`@exists`); the tools write others when they compose (`@apply`,
`@inputs`, `@promote_inputs`, `@promote`, `@create`, `@remove`, `@join`,
`@hide`, and promotion's `@at(m[k], s)`, `@update`, `@frame`, `@empty`,
`@exists`) (docs/SYNTAX.md, docs/CLAUSE_DESIGN.md,
docs/NEXT_STATE_FUNCTIONS.md, docs/PROMOTION.md).

That syntax costs:

- `@` collides with the syntax of host languages, such as a Python
  decorator, and needs the escape `\@` inside atoms;
- an author learns a second language beside the glue's;
- the internal forms the tools generate are exposed in every CSDF a
  composing tool writes, and readers meet them as if they were the
  author's.

docs/GLUE_CAPABILITIES.md says a glue handles atoms only. That was the
scope of the needs so far, not a principle: a glue is the point where the
tools are extended to a language (P8), and it can as well spell the
constructs the tools need.


Decision
--------

A CSDF contains no `@` construct: neither one an author writes nor one a
tool writes. Every construct the tools need is **rendered** by the glue,
in the glue's language, as an atom carrying a **marker**, and the glue
**recognises** a marker later and tells the tools which construct it is
and where its parts are.

The meaning of every construct is unchanged: it is the one
docs/CLAUSE_DESIGN.md and docs/NEXT_STATE_FUNCTIONS.md give the builtin
of the same name. Only its spelling moves from the tools' syntax to the
glue's language.

### What stays CSDF structure

- states, edges, notes, the event grammar (`c?x!y`), the `;` separating
  event, guard and post;
- the holes of an atom (`$x`, `$x'`, `${term}`, `\$`), by which the tools
  substitute and rename without parsing an atom (P2–P4);
- ` ∧ ` between the conjuncts of a clause (see Open questions);
- directives (`' CSDF-OBSERVE`, `' CSDF-INPUTS`, `' CSDF-POST-MODE`,
  `' CSDF-UNCHANGED`, `' CSDF-COPIES`, …) and the new `' CSDF-LANGUAGE`
  (below).

Everything that is a clause's content is an atom of the glue's language.

### Constructs

A **construct** is one of a fixed list the tools define, each with a
name and a shape of arguments. The list is that of the builtins and the
next-state terms:

| Construct | Arguments | Replaces |
|---|---|---|
| `eq`, `ne` | TERM, TERM | `@eq`, `@ne` |
| `in`, `notin` | TERM, TERM | `@in`, `@notin` |
| `at` | TERM, STATE, … | `@at`, promotion's `@at(m[k], s)` |
| `update` | TERM after, TERM before, TERM key, TERM value | `@update` |
| `frame` | TERM after, TERM before, TERM key, … | `@frame` |
| `empty` | TERM | `@empty` |
| `exists` | NAME, TYPE, FORM | `@exists`, the ∃ of hiding and promotion |
| `apply` | FUNCTION, NAMES in, NAMES out, NAMES unchanged, PAIRS copies | `@apply` |
| `inputs` | FUNCTION, NAMES in, NAMES fields | `@inputs` |
| `promote_inputs` | FORM, TERM map, TERM key | `@promote_inputs` |
| `join` | FORM, FORM | `@join` |
| `hide` | FORM, NAME | `@hide` |
| `promote`, `create` | FORM, TERM map, TERM key | `@promote`, `@create` |
| `remove` | TERM map, TERM key | `@remove` |

A STATE is the name of a state or a view of a local diagram, a FUNCTION
the name of a glue function, a TYPE a type form of TYPES; none of them is
a hole, since none is a variable (docs/CLAUSE_DESIGN.md, Control state).

### Markers

A glue spells each construct as a fixed, recognisable shape of its
language, its marker: a call of a function of a package the glue ships,
or an annotation comment where the language has no fitting call. For
example, in the Go glue

```go
builtin.At(${m[k]}, "Busy", "Done")
builtin.Eq($n', $n + 1)
builtin.Apply(Begin, builtin.In($s, $job), builtin.Out($s'))
```

and in the Python glue

```python
at(${m[k]}, "Busy", "Done")
eq($n', $n + 1)
```

The spellings above illustrate; each glue's documentation fixes its own.
A marker's text holds the construct's arguments as holes (a TERM that is a
name), as atoms of the glue's language (a TERM that is an expression, a
nested FORM), or as string literals (STATE, FUNCTION, TYPE, NAME). The
glue ships the marker functions as a library, so that a rendered atom is
valid code of its language: it compiles, and its evaluation by the glue
agrees with the construct's meaning wherever the glue can evaluate it
(Soundness).

The marker names are reserved in the glue's language: a glue refuses a
definition, an import alias or a local name that would shadow one, so
that a marker's text means the construct wherever it appears.

### Requests

Two requests extend the evaluator protocol 3 (csdfbmc/protocol.py) in the
manner of docs/GLUE_CAPABILITIES.md. A glue answering them provides a new
service, `rendering`, in its hello's `provides`, and lists `render` and
`recognise` in `supports`.

```
{"op": "render", "form": FORM, "role": "guard" | "post"}
-> {"atom": ATOM}

{"op": "recognise", "atom": ATOM, "role": "guard" | "post"}
-> {"form": FORM} | {"form": null}
```

ATOM is that of protocol 3, `{"text", "holes", "primed"}`. FORM extends
the FORM of lifting (docs/GLUE_CAPABILITIES.md, Lifting atoms) with one
object per construct of the table above, keyed by its name:

```
{"and": [FORM, ...]}
{"eq": [TERM, TERM]}  {"ne": ...}  {"in": ...}  {"notin": ...}
{"at": [TERM, STATE, ...]}
{"update": [TERM, TERM, TERM, TERM]}  {"frame": [TERM, TERM, TERM, ...]}
{"empty": [TERM]}
{"exists": {"name": NAME, "type": TYPE, "body": FORM}}
{"apply": {"function": FUNCTION, "in": [INDEX, ...], "out": [INDEX, ...],
           "unchanged": [INDEX, ...], "copies": [[INDEX, INDEX], ...]}}
{"inputs": {"function": FUNCTION, "in": [INDEX, ...], "fields": [INDEX, ...]}}
{"promote_inputs" | "promote" | "create": {"body": FORM, "map": TERM, "key": TERM}}
{"remove": {"map": TERM, "key": TERM}}
{"join": [FORM, FORM]}
{"hide": {"body": FORM, "field": INDEX}}
{"atom": ATOM}
```

TERM is that of lifting: `{"arg": INDEX}`, `{"value": VALUE}` or
`{"term": ATOM}`. An INDEX is an argument of the atom, a hole, so every
name a construct reads or binds is a hole and the tools rename it by
substitution, never reading the text.

- `render` gives one atom spelling the form. The tools send it whenever
  they write a construct: when an author's diagram is converted
  (Migration), and when a composing tool generates one.
- `recognise` gives the form an atom spells when the atom is a marker, or
  a conjunction of markers and other atoms, and `null` otherwise. The
  `{"atom": ...}` left in a form are opaque atoms of the glue's language.
  `recognise` is a scoped revival of `lift`: it is asked of every atom,
  but it answers only for the marker shapes, and so needs no test on
  samples (Soundness). `lift` of arbitrary atoms stays paused
  (docs/NEXT_STATE_FUNCTIONS.md, Consequences).

The Go glue answers both at compile time, as it does `lift`
(docs/GLUE_CAPABILITIES.md, The Go glue): the recognised forms are part of
the generated files and join the key of the compile cache.

### Soundness

Recognition is exact for the marker shapes and conservative elsewhere:

- The glue recognises an atom only when its text, parsed by the glue's
  own parser, is a marker call with arguments of the construct's shape,
  or a conjunction of such. It never recognises by a pattern on the text.
- The tool checks every recognition by a round trip: it renders the form
  recognised and requires the text rendered to equal the atom's, after
  the glue's canonical formatting. A form failing the round trip is
  disregarded and reported, and the atom stays opaque.
- Any other atom is opaque, an uninterpreted function of its holes
  (P15), as today. An opaque atom loses no meaning: the glue evaluates it.
  It loses only the information the construct would give (Analyses).
- The tools evaluate a recognised construct themselves, with the meaning
  of docs/CLAUSE_DESIGN.md, as they evaluate a builtin today; the glue's
  library function is not called for it. Where the glue can evaluate a
  marker (`eq`, `in`, `at`, …), the checker tests at start, on the samples
  of TYPES, that the glue's `guard` and `post` of the marker agree with
  the construct's meaning, as it tests a lift (docs/GLUE_CAPABILITIES.md,
  Checking a lift). The constructs only the tools can evaluate (`apply`,
  `inputs`, `promote_inputs`, `join`, `hide`, `promote`, `create`,
  `remove`) raise in the glue's library: an unrecognised one is evaluated
  by the glue, fails, and the checker stops with the error naming the
  atom, never giving an answer that reads it as something else.

### Analyses

The parser today builds a tree of conjuncts, builtins and atoms from the
`@` syntax. After this decision the tools build the same tree from the
forms `recognise` gives. Every analysis reads that tree, so none of them
changes:

| Information | Read from |
|---|---|
| Q1 reads and writes, Q3 maps | the holes of each construct and opaque atom; `update`, `frame` and `empty` name the maps written; `apply` and the next-state terms as docs/NEXT_STATE_FUNCTIONS.md, What the optimisations need |
| Q2 symmetry | recognised constructs as the builtins today; opaque atoms by the `symmetric` request |
| Q4 types | the declared types, unchanged |
| Q5 determined fields | a recognised `eq` or `in` of a primed name or a field, as `@eq` and `@in` today |
| Q6 reads per conjunct | the conjuncts of the recognised `and` |
| Control state | a recognised `at`: its STATEs are names, never holes, never permuted |
| POR, cone of influence, restriction | Q1 and Q3 above |

An atom not recognised gives what an opaque atom gives today: its holes as
its reads, nothing determined.

### Tools

Every tool that writes a construct needs a glue providing `rendering`;
every tool that needs a construct's structure needs one answering
`recognise`. A glue is given to a tool as csdfbmc and csdflint take one
today.

- **csdfparallel, csdfhide, csdfpromote** render what they generate: the
  join of next-state terms, the ∃ of hiding, the map constructs and the
  `at` of promotion, and they recognise the operands' atoms where they
  must rewrite one (a sync's renaming is a substitution and needs no
  glue). A tool started without a glue runs as today when its output
  needs no construct (no state variable, no hidden field a clause reads,
  no promotion clause), and otherwise refuses with exit 2, naming the
  construct and the service, for example

  ```
  csdfpromote: the promotion of worker needs construct at; give a glue providing rendering
  ```

- **csdfbmc and the Go walk** recognise every atom when they read a model
  and evaluate the tree as today.
- **csdflint** without a glue reads the structure and the names only;
  the checks that need a construct (a literal compared with `eq` whose
  type excludes it, a view named by `at`, …) run only with a glue and are
  skipped otherwise, as the glue-delegated lint is today.
- **csdfparse, csdfsvg, csdflayout, csdfsort, csdfslice, csdfinclude**
  read and print atoms as text, never a construct, and need no glue.
- **Display glues** render the tools' connectives and the constructs
  recognised as today; an atom that is a marker is shown as its construct
  when an evaluation glue recognised it, and as its text otherwise.
- **Proof skeletons** (csdf/obligationir) are built from the recognised
  tree, so `csdf_at`, the map lemmas and the next-state sets are what they
  are today. The skeleton is the prover's language, not a CSDF, so the
  tools may keep writing it; a proof glue providing `rendering` with a
  `"target"` field may spell a construct in the prover instead, and one
  without it leaves the skeleton's spelling.

A CSDF a tool writes is in one glue's language, recorded as a directive
line, `' CSDF-LANGUAGE NAME`, with NAME the `language` of the glue's
hello. A tool given a glue of another language, or two operands recording
different languages, refuses with exit 2, naming both, as for the post
mode. A CSDF recording no language holds no rendered construct, or is
read with whatever glue the tool is given. Recording it keeps the
representation self-contained (P12).

### Migration and versioning

Removing the `@` syntax breaks reading every existing diagram that uses
it: a major release. It is reached in three steps, each a release:

1. **Minor.** The requests `render` and `recognise`, the service
   `rendering`, the directive `CSDF-LANGUAGE` and the marker libraries of
   the Python and Go glues are added. Each tool given a glue that provides
   `rendering` writes markers instead of `@` constructs, and reads both.
   The next-state terms not yet implemented (`@apply`, `@promote_inputs`,
   `@join`, `@hide`, `@promote`, `@create`, `@remove`) are implemented as
   markers only and never get an `@` spelling. A conversion rewrites an
   existing diagram's `@` constructs into markers through `render`.
2. **Minor.** Reading any `@` construct, author-written or tool-written,
   warns on standard error once per file, naming the construct and the
   conversion. Results do not change.
3. **Major.** The parser refuses `@` constructs, naming the conversion;
   `\@` is no longer an escape; composing tools require a glue when their
   output needs a construct.

The order of constructs within step 1 follows use: the author-written
builtins and promotion's constructs first, since every promoted diagram
writes them; `@inputs`, the one internal form implemented, with them.

docs/CLAUSE_DESIGN.md (Sketch of the syntax, Control state), docs/SYNTAX.md
(the builtin grammar), docs/NEXT_STATE_FUNCTIONS.md (Grammar, Next-state
terms) and docs/PROMOTION.md give the meanings of the constructs; their
`@` spellings are superseded by this record as the steps land.


Consequences
------------

- An author writes one language, the glue's, in every clause.
- A CSDF is tied to one glue language once it holds a construct, which
  the directive records; a diagram without one stays language-neutral.
- csdfparallel, csdfhide and csdfpromote need a glue for diagrams with
  clauses, so composing such a diagram needs a working glue; today they
  run without one.
- Every glue that wants the tools' analyses implements `render`,
  `recognise` and a marker library. A glue without them still evaluates,
  with every atom opaque and every composition with clauses refused.
- P7 ("tools state facts without using any clause language") now reads:
  the tools fix the meaning of a construct, and the glue only spells it.
- The tools still never parse an atom's text; the glue does.


Open questions
--------------

- **Conjunction.** ` ∧ ` is syntax of the tools' own too, though it does
  not collide with host languages. Rendering it (`{"and": ...}` as one
  atom) would make a clause one atom and leave no tool syntax in a clause,
  at the cost of a round trip per conjunction a composing tool builds.
  Recommended: keep ` ∧ ` until a language needs otherwise.
- **Holes.** `$` collides with some languages (shells, PHP, Perl), and
  `${…}` with template strings. Holes are what lets the tools rename
  without a glue; replacing them would make renaming a glue request.
  Left as it is.
- **Binders.** How a glue spells `exists` with its bound name as a hole,
  so that the tools keep binding locally nameless (docs/CLAUSE_DESIGN.md,
  Binding), for example `exists("T", lambda x: …)` in Python, and how a
  closure's name interacts with renaming apart.
- **Annotation markers.** Whether any glue needs an annotation comment
  instead of a call, and how a comment survives a glue's canonical
  formatting.
- **Conversion command.** Whether the conversion of step 1 is a mode of
  an existing tool (csdflint, which already reports what to fix) or a
  combination of existing ones, per CONTRIBUTING.md.
- **csdflint without a glue.** Which of today's glue-free checks move
  behind a glue, and whether that loss is acceptable for diagrams checked
  without one.
- **Proof glue rendering.** Whether a proof glue spelling constructs in
  the prover earns its place, or the skeleton's own spelling suffices.
- **Language-neutral composition.** Whether a diagram that will be
  composed before a language is chosen is a need; this decision has no
  form for a construct without a glue.
