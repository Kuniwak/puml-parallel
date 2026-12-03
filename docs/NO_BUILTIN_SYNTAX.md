No builtin syntax
=================

Status: decided (2026-12-02). This is a design record. Step 3 is
implemented: the parser refuses the `@` constructs, naming `csdflint
-rewrite`, which alone reads the grammar of step 2 (csdf.ParseStep2) and
writes them as markers, every `\@` as `@`; the composing tools, csdfcomp
among them, require a glue; and every tool that reads a construct lifts
markers as Tools says. Step 1 is
partly implemented: the `rendering` service, `render` and `lift` in protocol 3,
the `CSDF-LANGUAGE` directive, the Python glue's markers (version 1,
csdfbmc/python_markers.py) and its marker package, and csdfbmc reading
markers into the tree the builtins give; the Go glue's markers (version 1,
csdf/bmc/gomarkers) and its marker package (csdf/bmc/csdfbuiltin), and
the Go walk, csdfbmc go and the compiled checker reading markers into the
same tree; csdfparallel, csdfhide and csdfpromote taking a glue
(csdf/rendering); the Japanese and English natural-language glues (marker
version 1, csdfbmc/nl_glue.py), their templates in the construct table
(csdfbmc/constructs/constructs.json); the reference proof glue's markers
(marker version 1, csdfbmc/prover_markers.py), answered by
csdfbmc.prover_glue, and csdflivelockfree and csdfrefinement lifting them
through the glue -prover or -prover-module names. Not yet:

- the Go glue answering `render` and `lift` as requests of the protocol:
  a composing tool asks its table, the package csdf/bmc/gomarkers,
  in-process;
- the sample test of a glue's evaluation of a marker (Soundness);
- csdfbmc and the Go walk reading the constructs that have no builtin (`apply`,
  `promote_inputs`, `join`, `hide`, `promote`, `create`, `remove`), which
  it refuses with exit 2.

The composing tools take a glue as csdflint does, by `-evaluator CMD` or
`-evaluator-module MODULE` (with `-python`), and the Go glue's table by
`-evaluator-go`. Given one, a tool lifts every clause of its operands before
it checks the names they read, so an author-written `exists` marker binds
its name; it refuses with exit 2 an operand recording another language, a
glue providing no `rendering`, and a marker it cannot lift; and it writes
every construct of its result as a marker, the operands' `@` constructs
among them, recording the glue's language, and the post mode when it
spells an input function. The bound hole of an `exists` it writes is named
after the ∃'s name, made fresh against the names its clause reads, and
`csdf_bound` only for an ∃ that has none. In step 1 a tool started without
a glue composes as before: it writes the `@` constructs, reads a marker as
an opaque atom, carries the language its operands record through, and
refuses with exit 2 two operands recording different languages.

One pipeline is written in one language: every CSDF it reads and writes
records the same glue's language, and every composing step is given that
glue, since a marker is read only by the glue that spelled it and an atom
of another language is opaque to it. A global diagram records its
`CSDF-LANGUAGE` too, not only its local diagrams: it is a CSDF of its own,
whose clauses (hand-written edges, sync and constrain guards) may hold
markers, and a clause is read in the language of the file it is written
in, so the global diagram's clauses are of the language the global diagram
records.

`-evaluator-go` names the Go glue's rendering only: the composing tools take
it, since they need the static table alone. csdflint and csdfbmc take no
`-evaluator-go`: csdflint's rule asks `lint` of a glue of the protocol, and
csdfbmc walks atoms of Go through `csdfbmc go`, which compiles them.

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

docs/GLUE_CAPABILITIES.md said a glue handles atoms only. That was the
scope of the needs so far, not a principle: a glue is the point where the
tools are extended to a language (P8), and it can as well spell the
constructs the tools need.


Decision
--------

A CSDF contains no `@` construct: neither one an author writes nor one a
tool writes. Every construct the tools need is **rendered** by a glue, in
the glue's language, as an atom carrying a **marker**, and the glue
recognises a marker later and tells the tools which construct it is and
where its parts are.

The meaning of every construct is unchanged: it is the one
docs/CLAUSE_DESIGN.md and docs/NEXT_STATE_FUNCTIONS.md give the builtin
of the same name. The tools fix it; only its spelling moves from the
tools' syntax to the glue's language. P7 is revised accordingly
(docs/CLAUSE_DESIGN.md, Properties): the tools fix the meaning of the
facts they state, and write them through a glue's rendering.

Every composition needs a glue. csdfparallel, csdfhide and csdfpromote
take one always, given explicitly; there is no implicit default. A
pipeline of the tools is thus predictable from its command line alone:
every composing step names its glue, and whether a step needs one does
not depend on the diagram.

### What stays CSDF structure

- states, edges, notes, the event grammar (`c?x!y`), the `;` separating
  event, guard and post;
- the holes of an atom (`$x`, `$x'`, `${term}`, `\$`), by which the tools
  substitute and rename without parsing an atom (P2–P4);
- ` ∧ ` between the conjuncts of a clause;
- directives (`' CSDF-OBSERVE`, `' CSDF-INPUTS`, `' CSDF-POST-MODE`,
  `' CSDF-UNCHANGED`, `' CSDF-COPIES`, …) and the new `' CSDF-LANGUAGE`
  (below).

Everything that is a clause's content is an atom of a glue's language.
` ∧ ` and `$` do not collide with the host languages the glues serve, and
both are what lets the tools split and rename a clause without a glue, so
they stay.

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
| `exists` | TYPE, bound hole, FORM | `@exists`, the ∃ of hiding and promotion |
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

A glue spells each construct as a call of a fixed, namespaced function,
its marker. For example, in the Go glue

```go
csdfbuiltin.At(${m[k]}, "Busy", "Done")
csdfbuiltin.Eq($n', $n + 1)
csdfbuiltin.Exists("Job", $j, csdfbuiltin.In($j, $queue))
```

and in the Python glue

```python
csdfbuiltin.at(${m[k]}, "Busy", "Done")
csdfbuiltin.eq($n', $n + 1)
csdfbuiltin.exists("Job", $j, csdfbuiltin.in_($j, $queue))
```

Each glue's documentation fixes its spellings. A marker is a call, never
an annotation comment: a call survives a glue's formatting and is parsed
by the glue's own parser. Its text holds the construct's arguments as
holes (a TERM that is a name, a bound name), as atoms of the glue's
language (a TERM that is an expression, a nested FORM), or as string
literals (STATE, FUNCTION, TYPE, NAME).

The namespace (`csdfbuiltin`) is reserved: a glue refuses a definition, an
import or an alias that binds it to anything but its own marker package,
so a marker's text means the construct wherever it appears. Bare names
such as `at` are not markers, so an author's own function named `at`
stays an opaque atom.

A glue of a programming language ships the marker package as a library,
so that a rendered atom is valid code of its language.

### Binders

`exists` declares its bound name as a hole: `csdfbuiltin.Exists("T", $x,
body)` binds the hole `$x` in `body`. The tools read the binder from the
form the glue gives (Requests), keep it locally nameless inside
(docs/CLAUSE_DESIGN.md, Binding), and rename it, like every hole, by
substitution; the glue never renames. A bound hole follows the rules of
an author's ∃ (docs/CLAUSE_DESIGN.md, Control state): it is named apart
from every name its clause could otherwise read. The body is an atom of
the glue's language whose holes include the bound one, so a glue never
introduces a binder of its own language (a lambda) that the tools would
have to rename.

### Natural-language glues

A diagram written in a natural language is composed with a glue too. A
**natural-language glue** serves one natural language (`ja`, `en`, …) as
its `language`, and provides `rendering` only:

- `render` spells each construct as a fixed template phrase of its
  language, with its arguments in fixed positions;
- `lift` recognises exactly those phrases back, by matching the exact
  template, so recognition is deterministic;
- it provides no evaluation: every atom that is not a template phrase is
  uninterpreted (P15), as an atom of a natural language is today.

For example a Japanese glue may render `at` as `${m[k]} は Busy にある`
and `eq` as `$n' は ${m[k]} に等しい`; its documentation fixes the
templates. The phrases use the glue's own markers so that an author's
sentence is not read as a construct by accident: each template carries a
fixed marker form chosen by the glue, documented with it, and reserved in
its language as `csdfbuiltin` is in a programming language. No marker form is
shared across natural languages.

A natural-language glue renders a TERM only when it is a hole or a
literal (`{"arg": INDEX}`, `{"value": VALUE}`); asked to render a
`{"term": ATOM}`, an expression of some language such as arithmetic, it
answers an error naming the construct, and the composing tool stops with
exit 2. The terms the composing tools generate are all holes: promotion's
accesses (`m[k]`, `m'[k]`, `m[k].f`, and a key that is itself an access or
a field, as in `m[r.k]`) are terms of the tools' own term syntax
(docs/CLAUSE_DESIGN.md, Sketch of the syntax), which a `${term}` hole
holds; so are the after, before and key arguments of `update` and `frame`,
and the map of `empty`. Every construct promotion, hiding and parallel
composition write is thus renderable by a natural-language glue.

Reference natural-language glues for Japanese and English ship with the
tools, as the Python module `csdfbmc.nl_glue ja` and `csdfbmc.nl_glue en`,
which the composing tools take by `-evaluator-module`. Their templates are
the construct table's `templates` (csdfbmc/constructs/constructs.json), and
their punctuation, the marker brackets `〔…〕` and `⟦…⟧` among it,
csdfbmc/constructs/languages.json:

```
〔$n' は0に等しい〕
⟦${m[k]} is in the state ‘Busy’ or ‘Done’⟧
```

Marker version 1 writes a literal only as a number, a string, a truth value
or null; rendering a tuple, a set or a map is an error naming the
construct.

The marker brackets are the namespace of a natural-language glue's
markers, as `csdfbuiltin` is in a programming language. A text holding
them is a marker only when it is exactly the rendering of a form; one
that is not (a phrase spaced otherwise, a literal written otherwise, an
unclosed bracket) is an error naming the nearest construct, as a
`csdfbuiltin` call of the wrong shape is, and the tool stops with exit 2.
Only text holding no marker bracket is an opaque atom. The brackets mark
the author's intent to write a construct, so a near miss is a defect to
name, not a sentence to leave uninterpreted.

A natural-language glue and a display glue (docs/GLUE_CAPABILITIES.md,
Displaying atoms) differ in role: the first spells constructs into a CSDF,
in which they then stand; the second only shows a CSDF's atoms and lifted
constructs to a reader, in a locale, and writes nothing. A lifted construct
is shown by the display glue as the tools show a builtin today: the tool
renders the construct and its connectives in the locale, and asks the
display glue for the opaque atoms in it.

### One language per CSDF

The user passes a glue to every tool that needs one, on each invocation,
by an explicit option; no tool chooses a glue. A CSDF records the language
of the glue that rendered its markers (The language of a CSDF, below), and
a later tool given a glue of another language refuses it with exit 2.

The atoms of a diagram that the given glue cannot interpret are opaque,
uninterpreted atoms (P15), whichever glue it is: natural-language atoms
under a programming language's glue, and every atom holding no marker
bracket under a natural-language glue.

### Proof glues

A proof glue (Isabelle, Lean; docs/GLUE_CAPABILITIES.md, Proving with
atoms) provides `rendering` like any glue, for a CSDF whose atoms are
written in the prover's language. Its markers are applications of fixed
constants of the prover named after the skeleton's own, `csdf_eq`,
`csdf_in`, `csdf_at`, `csdf_update`, `csdf_frame`, `csdf_empty`, …, with
their arguments in the order of the construct; for example in Isabelle

```
csdf_at ${m[k]} [''Busy'', ''Done'']
csdf_eq $n' ${m[k]}
```

The constants are the construct table's spellings of the prover
(csdfbmc/constructs/constructs.json). A name (STATE, TYPE, FUNCTION) is a
string of the prover, the rest of a construct's arguments one list (`[$k]`
for `frame`), holes and pairs of holes lists, a FORM in parentheses, and a
literal the skeleton's val constructor (`(ValInt 0)`, `(Val.ValInt 0)`);
each with one spelling: a string of Isabelle is `''TEXT''` only for
printable ASCII holding no quote or backslash and otherwise only the list
of its UTF-8 bytes (`[CHR 0xE9, …]`), a string of Lean escapes only `\"`,
`\\` and a control character (`\xhh`), and lift refuses any other spelling.
A conjunction of markers is the CSDF's ` ∧ ` between atoms, each marker an
atom of its own; the prover's conjunction (`\<and>`, `∧`) joins only
within a FORM argument, its atoms in parentheses, and at the top of an
atom holding a marker it is an error. The CSDF escapes a Lean `∧` within an
atom (`\∧`) as in any atom. Every application of a `csdf_` constant, under
another connective or as an argument too, is checked for the shape of its
construct; where it stands decides only whether it is lifted.

It renders every construct so, and lifts exactly these applications back,
under the round trip of Soundness. The prefix `csdf_` is reserved in the
prover's language as `csdfbuiltin` is in a programming language.

The meaning of a marker is the skeleton's definition of the constant it
applies: the skeleton (csdf/obligationir/isabelle, csdf/obligationir/lean)
defines each `csdf_*` constant as it defines the builtins today, and a
marker in a prover-language CSDF is an application of that definition, so
the obligations read it with no translation of their own. The constructs
that the skeleton defines as sets (the next-state terms) are rendered as
applications of those sets' constants alike.

The differential test of the proof skeletons keeps pairing diagrams that
are equal but for the texts of their atoms: one with atoms of an
evaluation glue's language, one with the same constructs rendered by the
proof glue; the two must give the same obligations up to the atoms.

### Requests

A new service, `rendering`, extends the evaluator protocol 3
(csdfbmc/protocol.py) in the manner of docs/GLUE_CAPABILITIES.md:

```
{"op": "render", "form": FORM, "role": "guard" | "post", "primed": [BOOL, ...]}
-> {"atom": ATOM}

{"op": "lift", "atom": ATOM, "role": "guard" | "post"}
-> {"lifted": FORM} | {"lifted": null}
```

`primed` says, per argument of the form, whether it is a value after the
step, which the form alone does not say; the glue copies it into the ATOM
it answers.

`render` is new. Recognition is `lift`, not a request of its own: a glue
providing `rendering` takes on the obligation to answer `lift` of every
atom whose text is a marker, or a conjunction of markers and other atoms,
with the form it spells. It may still lift other atoms, under the checks
of docs/GLUE_CAPABILITIES.md (Checking a lift); lifting other atoms stays
paused (docs/NEXT_STATE_FUNCTIONS.md, Consequences).

ATOM is that of protocol 3, `{"text", "holes", "primed"}`. FORM extends
the FORM of lifting with one object per construct, keyed by its name:

```
{"and": [FORM, ...]}
{"eq": [TERM, TERM]}  {"ne": ...}  {"in": ...}  {"notin": ...}
{"at": [TERM, STATE, ...]}
{"update": [TERM, TERM, TERM, TERM]}  {"frame": [TERM, TERM, TERM, ...]}
{"empty": [TERM]}
{"exists": {"type": TYPE, "bound": INDEX, "body": FORM}}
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
substitution, never reading the text. The `{"atom": ...}` left in a form
are opaque atoms of the glue's language.

A `{"term": ATOM}` argument of a construct, an expression of the glue's
language such as `$n + 1`, is refused by the tools with exit 2, naming the
atom: the `@` syntax has no such term either, and the tree the analyses
read has no node for it. An author states it by an opaque atom instead
(`$n' == $n + 1`).

The tools send `render` whenever they write a construct: when a composing
tool generates one, and when csdflint converts an author's diagram
(Migration).

### Soundness

- A glue lifts a marker only when its text, parsed by the glue's own
  parser (or, for a natural-language glue, matched against the exact
  template), is a marker with arguments of the construct's shape. It
  never recognises by a loose pattern. A call of the marker package
  anywhere in an atom whose arguments are not of the shape of what it
  calls, or of a function the package does not have, is an error, not an
  opaque atom: the glue answers `lift` with an error naming the atom and
  the shape it wants, and the tool stops with exit 2.
- The tool checks every lift of a marker by a round trip: with F the form
  lifted of the atom, it renders F and requires the glue to lift the
  rendering back to F, holes and primed included. The texts are not
  compared, so a marker spaced or quoted otherwise than the glue renders
  it is read alike. A marker whose round trip fails is a
  defect of the glue: the tool stops with exit 2, naming the atom and the
  glue, and does not fall back to reading the atom as opaque. An atom
  holding no marker is opaque, an uninterpreted function of its holes
  (P15), as today.
- The tools evaluate a lifted construct themselves, with the meaning of
  docs/CLAUSE_DESIGN.md, as they evaluate a builtin today; the glue's
  library function is not called for it. Where an evaluation glue can
  evaluate a marker (`eq`, `in`, `at`, …), the checker tests at start, on
  the samples of TYPES, that the glue's `guard` and `post` of the marker
  agree with the construct's meaning (docs/GLUE_CAPABILITIES.md, Checking
  a lift). The constructs only the tools can evaluate (`apply`, `inputs`,
  `promote_inputs`, `join`, `hide`, `promote`, `create`, `remove`) raise
  in the glue's library.
- The round trip and the sample test are tests of the glue's
  self-consistency, not proofs: a glue whose `render`, `lift` and
  evaluation agree with each other on every test can still be wrong, and
  that is the glue's defect, as a lift unsound outside its samples is.

### Analyses

The parser today builds a tree of conjuncts, builtins and atoms from the
`@` syntax. After this decision the tools build the same tree from the
forms `lift` gives. Every analysis reads that tree, so none of them
changes:

| Information | Read from |
|---|---|
| Q1 reads and writes, Q3 maps | the holes of each construct and opaque atom; `update`, `frame` and `empty` name the maps written; `apply` and the next-state terms as docs/NEXT_STATE_FUNCTIONS.md, What the optimisations need |
| Q2 symmetry | lifted constructs as the builtins today; opaque atoms by the `symmetric` request |
| Q4 types | the declared types, unchanged |
| Q5 determined fields | a lifted `eq` or `in` of a primed name or a field, as `@eq` and `@in` today |
| Q6 reads per conjunct | the conjuncts of ` ∧ ` and of a lifted `and` |
| Control state | a lifted `at`: its STATEs are names, never holes, never permuted |
| POR, cone of influence, restriction | Q1 and Q3 above |

An atom holding no marker gives what an opaque atom gives today: its holes
as its reads, nothing determined.

### Tools

- **csdfparallel, csdfhide, csdfpromote, csdfcomp** require a glue providing
  `rendering`, given on the command line, and refuse to start without one
  with exit 2, naming the service. They render what they generate (the
  join of next-state terms, the ∃ of hiding, the map constructs and the
  `at` of promotion) and lift the operands' atoms where they must rewrite
  a construct. A renaming is a substitution into holes and asks nothing.
  A glue carries a construct only around atoms of its own language: a
  construct the glue does not read back as written, such as an ∃ of hiding
  around an atom of another language, is refused with exit 2, as the
  rewrite mode refuses it, saying to give the glue of the atoms' language.
- **csdfbmc and the Go walk** lift every atom when they read a model and
  evaluate the tree as today.
- **csdflint** reads the structure and the names without a glue. The
  checks that read a construct (a literal compared by `eq` with a type
  excluding it, a view named by `at`, …) need a glue providing
  `rendering`, of a programming or a natural language; without one they
  are skipped and csdflint says so.
- **csdfparse, csdfsvg, csdflayout, csdfsort, csdfslice, csdfinclude,
  csdfevents, csdfswitch** read and print atoms as text, never a
  construct, and take no glue.
- **csdfdecorate** prints the clauses as written, and lifts the markers
  only to read which variables an edge keeps.
- **Every other tool that reads a construct** lifts the markers of the
  diagrams it reads before it reads them: csdfcomp, csdfimpl, csdflint,
  csdflivelockfree, csdfrefinement, csdfrepl, csdfreplcmd and csdfrepld,
  csdfreplweb, csdftracechk and csdftranstable. A diagram recording the language `go`
  is lifted by the Go glue's table in-process (csdf/bmc/gomarkers); one
  recording another language by the glue `-evaluator` or
  `-evaluator-module` names, started only when such a diagram is met and
  asked for `rendering` then; without one the tool exits 2, naming the
  language. csdfreplweb lifts the diagram when it builds the page, through
  the glue its checker names for a language other than go, and the page
  carries the clauses lifted, in the order the reading asks for them, with
  which the browser reads the diagram, so the browser needs no glue to
  lift. A prose version given by `-prose LANG=FILE` is
  lifted through the glue `-prose-evaluator` or `-prose-evaluator-module`
  names for LANG, such as `csdfbmc.nl_glue LANG`, so that its constructs
  are shown as such. No tool chooses a glue of its own. A diagram recording no language holds no
  marker and is read as written. csdflivelockfree and csdfrefinement lift
  a prover's language through `-prover` or `-prover-module` as well.
- **csdfpromote `-template`** glosses the constructs of the tree it builds
  from the glue's lifts, by the construct names of the table above, as it
  glosses the builtins today; where a natural-language glue renders the
  clauses themselves, a gloss adds nothing.
- **Proof skeletons** (csdf/obligationir) are built from the lifted tree,
  so `csdf_at`, the map lemmas and the next-state sets are what they are
  today.

**The Go glue's `render` and marker lifts** are answered by a static
table in the Go glue's tool, a function of the construct and its
arguments only, not by the compiled model: composition runs before the
model is compiled, and needs no compilation. The same table is compiled
into the checker, which lifts markers at compile time as it answers
`lift` today (docs/GLUE_CAPABILITIES.md, The Go glue).

### The language of a CSDF

A CSDF holding a marker records the glue that spelled it, as a directive
line:

```
' CSDF-LANGUAGE NAME VERSION
```

with NAME the `language` of the glue's hello and VERSION the version of
its marker spellings. The glue's hello gives `"markers": VERSION`, the
version it renders, and `"reads": [VERSION, ...]`, the versions it can
still lift, `markers` among them. The
directive is required whenever a CSDF holds a marker, and every tool
writing such a CSDF writes it. A tool refuses with exit 2, naming both:

- a CSDF holding a marker without the directive;
- a glue whose language differs from the directive, or whose `markers`
  differs from the directive's version;
- two operands recording different languages or versions.

The one exception is the rewrite mode of csdflint (Migration and
versioning): it accepts a CSDF whose version is in the glue's `reads`,
lifts its markers in that version, and writes them rendered in the
glue's `markers` version.

A CSDF holding no marker records no language and is read with any glue.
An atom shaped as a marker, its text holding `csdfbuiltin.`, in a CSDF
recording no language is refused by a tool that lifts, naming the
directive: its language is not recorded.
Recording the spelling keeps the representation self-contained (P12): a
marker is read with the spelling it was written in.

### Migration and versioning

Removing the `@` syntax breaks reading every existing diagram that uses
it: a major release. It is reached in three steps, each a release:

1. **Minor.** `render`, the service `rendering`, the obligation of `lift`
   on markers, the directive `CSDF-LANGUAGE`, the marker packages of the
   Python and Go glues, and the Japanese and English natural-language
   glues are added. A composing tool given a glue providing `rendering`
   writes markers instead of `@` constructs, and reads both. A CSDF
   holding markers is read wrongly by an older tool, which takes a marker
   for an opaque atom: a break of forward compatibility, which is minor.
   The next-state terms not yet implemented (`@apply`, `@promote_inputs`,
   `@join`, `@hide`, `@promote`, `@create`, `@remove`) are implemented as
   markers only and never get an `@` spelling. csdflint gains a mode
   rewriting a diagram's `@` constructs into markers through `render`.
2. **Minor.** Reading any `@` construct, author-written or tool-written,
   warns on standard error once per construct and run, naming the file,
   the line, the construct and the csdflint mode (`csdflint -rewrite`); so
   does a `\@` escape, which the next step makes plain text, except one
   starting a conjunct, which the grammar of this step still requires and
   so cannot be rewritten yet. Composing tools warn when started without a
   glue. Results do not change.
3. **Major.** Before the parser changes, every tool that reads a
   construct lifts markers as Tools says. The parser refuses `@` constructs, naming the csdflint mode;
   `\@` is no longer an escape; composing tools require a glue. A
   construct the parser refuses is a known tool word (`@eq`, `@exists`,
   …) followed by `(` at the head of a conjunct; any other `@` is text.
   The csdflint mode of this step alone still reads the grammar of step 2,
   and in one run writes the `@` constructs as markers and every escape
   `\@` as `@`, those starting a conjunct included, which step 2 keeps,
   since `@` is then no longer special.

A change of a glue's marker spellings raises its marker version. A CSDF
recording an older version is refused, as any mismatch is, and is
rewritten to the glue's `markers` version by the same csdflint mode,
provided its version is among the glue's `reads`.

Within step 1 the author-written builtins and promotion's constructs come
first, since every promoted diagram writes them; `@inputs`, the one
internal form implemented, with them.

docs/CLAUSE_DESIGN.md (Sketch of the syntax, Control state), docs/SYNTAX.md
(the builtin grammar), docs/NEXT_STATE_FUNCTIONS.md (Grammar, Next-state
terms) and docs/PROMOTION.md give the meanings of the constructs; their
`@` spellings are superseded by this record as the steps land.


Consequences
------------

- An author writes one language, a glue's, in every clause.
- csdfparallel, csdfhide and csdfpromote are no longer pure text
  transformers: every composition starts a glue. This is a cost accepted
  for removing the tools' own syntax.
- A CSDF holding a construct is tied to one glue language and marker
  version, which the directive records.
- Every composition names a glue, natural-language diagrams included;
  today the composing tools run without one.
- A glue that wants the tools' analyses provides `rendering`. A glue
  without it still evaluates, with every atom opaque, and cannot be used
  to compose.
- The tools still never parse an atom's text; the glue does.
