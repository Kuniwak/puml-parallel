No builtin syntax
=================

Status: decided (2026-12-02, revised 2026-12-04: Clause structure, Holes,
Posts, Controller posts, Display; revised 2026-12-06: default glues, from
docs/GLUE_COMMANDS.md; the kept row of Display). This is a design record. Step 3 is
implemented: the parser refuses the `@` constructs, naming `csdflint
-rewrite`, which alone reads the grammar of step 2 (csdf.ParseStep2) and
writes them as markers, every `\@` as `@`; the composing tools, csdfcompplantuml
among them, require a glue; and every tool that reads a construct lifts
markers as Tools says. The 2026-12-04 revision applies from the major
release of Migration step 5; of its Implementation order, items 1, 2, 3,
4, 5, 6, 9, 11 and 12 are implemented. Step 1 is
partly implemented: the `rendering` service, `render` and `lift` in protocol 3,
the `CSDF-LANGUAGE` directive, the Python glue's markers (version 2,
csdfbmc/python_markers.py) and its marker package, and csdfirbmc reading
markers into the tree the builtins give; the Go glue's markers (version 2,
csdf/glue/golang/markers) and its marker package (csdf/csdfbuiltin), and
csdfirbmc go next and the compiled checker reading markers into the
same tree; csdfparallel, csdfhide and csdfpromote taking a glue
(csdf/rendering); the Japanese and English natural-language glues (marker
version 2, reading version 1, csdf/glue/nl and csdfbmc/nl_glue.py), their templates in the construct table
(csdfbmc/constructs/constructs.json); the reference proof glue's markers
(marker version 2, csdf/glue/provermarkers), answered by
csdfglue-PROVER-noprover; the `and` of a conjunction holding a marker in the
Python, Go and proof glues' render and lift; and csdflivelockfree and
csdfrefinement lifting them through the glue -prover names. Not yet:

- the web page's engine reading the Go glue's markers by its table, the
  package csdf/glue/golang/markers, in-process (docs/GLUE_COMMANDS.md, step 8),
  where every tool asks csdfglue-go;
- the sample test of a glue's evaluation of a marker (Soundness);
- csdfirbmc and the emitted models reading the constructs that have no
  builtin (`promote_inputs`, `join`, `promote`, `create`, `remove`), which
  csdfirbmc refuses with exit 2 and an emit refuses by its shape
  (`compile.ShapeError`);
- the 2026-12-04 revision from item 4 of the Implementation order, below;
- the glue commands of docs/GLUE_COMMANDS.md, from the major release.

Directives that stay the tools' syntax:

- `CSDF-POST-MODE`, saying a post is a function returning the list of
  states after the step (`CSDF-INPUTS` is removed by #651: a channel's
  input function is found by name, docs/NEXT_STATE_FUNCTIONS.md, Input
  functions);
- `CSDF-HINT-UNCHANGED`, `CSDF-HINT-COPIES` and `CSDF-HINT-READS`, hints
  for optimisation that are data of the edge and that the checker checks
  on every call (docs/NEXT_STATE_FUNCTIONS.md).

Open, outside this record:

- the escapes other than `\$` and the bracket escapes (`\(`, `\)`)
  are still CSDF structure;
- csdflint's suggestions are still written with `@eq` and `@exists`; item 13
  of the Increments removes `post-leaves-variable-free` and rewrites
  `self-transition-repeatable`'s.

The composing tools take a glue as csdflint does, by `-evaluator LANG=CMD`,
the Go glue being the command csdfglue-go and the Python glue
csdfglue-python. Given one, a tool lifts every clause of its operands before
it checks the names they read, so an author-written `exists` marker binds
its name; it refuses with exit 2 an operand recording another language, a
glue providing no `rendering`, and a marker it cannot lift; and it writes
every construct of its result as a marker, the operands' `@` constructs
among them, recording the glue's language, and the post mode when it
spells an input function. The bound hole of an `exists` it writes is named
after the ∃'s name, made fresh against the names its clause reads and
every word of its text, and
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

`-evaluator-go`, which named the Go glue's table in-process, is removed
(docs/GLUE_COMMANDS.md, step 9). From the major release, a tool names a glue only by `-evaluator LANG=CMD` and
`-prover LANG=CMD`, and lifts no language in-process (docs/GLUE_COMMANDS.md).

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
take one always. Until the major release (Migration steps 1 to 4) it is
given explicitly, and there is no implicit default. From the major
release it is the glue given, or else the default glue of the language
the operands record, `csdfglue-LANG` on the PATH (docs/GLUE_COMMANDS.md,
Default glues). Whether a step needs a glue does not depend on the
diagram; which glue serves it depends on the command line, the language
the diagram records and the commands on the PATH
(docs/GLUE_COMMANDS.md, Default glues).

### What stays CSDF structure

- states, edges, notes, the event grammar (`c?x!y`), the `;` separating
  event, guard and post;
- the holes of an atom (`$x`, `$x'`, a bound `?x` in its scope, `\$`;
  Holes, below), by which the tools substitute and rename without parsing
  an atom (P2, P3);
- directives (`' CSDF-OBSERVE`, `' CSDF-POST-MODE`,
  `' CSDF-HINT-UNCHANGED`, `' CSDF-HINT-COPIES`, …) and the new `' CSDF-LANGUAGE`
  (below).

Everything that is a clause's content is an atom of a glue's language,
the conjunction of a clause and the access to an entry of a map included:
CSDF has no clause syntax of the tools' own beyond the holes. A hole is
the one thing a tool finds without asking a glue, to rename; everything
else is read through a glue, and every tool that reads a clause's
structure requires one (Tools).

### Clause structure

A clause is a form of constructs and atoms. Conjunction is the construct
`and`, rendered by each glue in its language (Go `&&`, Python `and`, a
prover's `∧`, the natural-language glues' conjunction). A tool that joins
clauses renders `and`; a tool splits a clause only through `lift`, and
only to display it, to diagnose it, or to optimise: no result depends on
a split, so a clause a tool cannot split stays one conjunct. A composing
tool writes each clause it writes as the one atom the glue renders of the
clause's `and`. A clause the glue does not read back as that `and`, one
conjoining an atom of another language, is refused with exit 2, naming
its edge and the clause: a diagram is composed through the glue of its
atoms' language, and a diagram carrying a representation per language is
narrowed to one by csdfswitch before the composing tool.

No tool reads a clause's structure without a glue: every glue in use is
one of en, ja, Isabelle, Lean, Go, Python or a user-defined one, so there
is no glueless mode, and a tool that reads clause structure refuses to
start without a glue (Tools).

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
| `exists` | TYPE, bound hole, FORM | `@exists`, the ∃ of hiding and promotion (planned: neither writes it, a hidden field and a promoted `tau`'s instance being bound by the step, docs/NEXT_STATE_FUNCTIONS.md, Hidden events keep their origin) |
| `inputs` | ATOM (the input function, its holes the reads), NAMES fields | `@inputs`; removed with S7′ (#651) |
| `promote_inputs` | FORM, TERM map, TERM key | `@promote_inputs`; replaced with S7′ by `promote_input` and `join_inputs` (docs/NEXT_STATE_FUNCTIONS.md, Input functions) |
| `join` | FORM, FORM | `@join` |
| `hide` | FORM, NAME | `@hide`; removed (#651): csdfhide adds nothing to the post |
| `promote` | TERM map, TERM key, STATE source, STATE target, FORM (optional) | `@promote` |
| `create` | TERM map, TERM key, STATE target, FORM (optional) | `@create` |
| `remove` | TERM map, TERM key, STATE source | `@remove` |
| `and` | FORM, … | ` ∧ ` |
| `index` | TERM map, TERM key | `${m[k]}`, `${m[r.k]}` |
| `field` | TERM of, NAME | `${m[k].f}`, `${r.k}` |
| `let` | FORM, PAIRS (hole, TERM) | promotion's substitution into an atom |
| `any_value` | hole (primed), TYPE | a post leaving a variable free |

What the parser gets from an edge's post, the author's atom, and from
its directive lines (`CSDF-HINT-UNCHANGED`, `CSDF-HINT-COPIES`,
`CSDF-HINT-READS`) is never spelled as a marker, in any glue's language:
it has a surface form already, and a second spelling would give an
author two. Markers exist only for the constructs the tools generate that
have no surface form (`at`, `exists`, `let`, `promote`, `join`, …). The
internal `apply`, which `@apply` was, is removed (#651): in
next-state-func mode an edge's post is its atom, called as a transition
function because `CSDF-POST-MODE` says so, and the hints are data of the
edge, in `core.Edge` and on the edge in the diagram JSON, not in the
post (docs/NEXT_STATE_FUNCTIONS.md, Grammar). A composing tool keeps
the hints of the edges it composes on the edge it writes, renamed, and a
tool writing a CSDF writes them as directive lines before the edge; a
FORM argument of a generated term such as `promote` or `join` is the
plain atom. Two composed edges' `reads` cannot name one key, their keys
being state variables kept apart by renaming. Names are kept apart
inside a combinator by `let` (below); no `rename` construct exists and
nothing is renamed by position. `inputs` loses its marker and its
`CSDF-INPUTS` line in step S7′.

`index` is a TERM, the entry at a key of a map; its key is any TERM, a
`field` or another `index` included. `field` is a TERM, the field NAME of
a TERM (a record, or an entry an `index` gives), so promotion's `m[r.k]`
is `index(m, field(r, k))` and `m[k].f` is `field(index(m, k), f)`.
`index` and `field` are TERM constructs: a glue spells them where a TERM
stands, never as a conjunct. Their spellings are

| Glue | `index` | `field` |
|---|---|---|
| Go | `csdfbuiltin.Index(TERM, TERM)` | `csdfbuiltin.Field(TERM, "NAME")` |
| Python | `csdfbuiltin.index(TERM, TERM)` | `csdfbuiltin.field(TERM, "NAME")` |
| Isabelle, Lean | `csdf_index TERM TERM` | `csdf_field TERM NAME` |
| ja | `{0} の {1} 番目` | `{0}の<\|{1}\|>` |
| en | `entry {1} of {0}` | `<\|{1}\|> of {0}` |

where `{0}` is the map or the TERM of, and `{1}` the key or the NAME. A
TERM argument may itself be an `index` or a `field`, read by recursion
into the template, so `m[k].f` is `$m の $k 番目の<|f|>` and
`<|f|> of entry $k of $m`. A proof glue writes a nested TERM in
parentheses, as it writes any argument that is an application. A
natural-language glue reads an access only as it renders one, spaced
exactly as the template and the space ending a hole make it: `番目` ends an
index and `<| |>` names a field, never the spaces around `の`; a text it
reads in more than one way is an error, and the tool stops with exit 2.

`let` is a syntactic abbreviation and adds no meaning:
`let(F, [(h₁, t₁), …])` is F with every hole hᵢ replaced by tᵢ
simultaneously; every other free hole of F stays free. F is a FORM, or,
until S7′, the atom of a `CSDF-INPUTS` line, an input function, which
promotion substitutes into as into a post (Implementation order, item 14). A hole there is the hole's index together with its prime
flag, so `$n` and `$n'` are two holes, each bound to a TERM of its own:
promotion binds both in one `let`, `$n` to the local variable's value
before the step and `$n'` to its value after it. A `let` binds each hole
once; one binding a hole twice is refused by every glue's lift, and the
tool stops with exit 2. The binding is capture-avoiding: an `exists` of F whose bound name
`?x` would capture a free hole of some tᵢ has its binder and every `?x`
of its body renamed by the tools (Binders); a `?` outside that scope is
text and is never renamed. `any_value` is a post conjunct saying that
the variable takes any value of its type (Posts, below).

Its spellings are

| Glue | `let` |
|---|---|
| Go | `csdfbuiltin.Let(FORM, $x, TERM, $x', TERM, …)` |
| Python | `csdfbuiltin.let(FORM, $x, TERM, $x', TERM, …)` |
| Isabelle, Lean | `csdf_let FORM [($x, TERM), ($x', TERM), …]` |
| ja | `{\|[\|FORM\|]、ただし $x は TERM、$x' は TERM\|}` |
| en | `{\|[\|FORM\|], where $x is TERM, $x' is TERM\|}` |

a binding each hole and its TERM, the hole's prime flag its spelling `$x`
or `$x'`. Each glue spells it with its own prefix, so no language's own
`let` is touched.

The tree the analyses read has no `let` node: a hole of an atom holds its
TERM, as it does for `${term}`, together with a hint, the name of the hole
it replaces, which carries no meaning, as the hint of an `exists` carries
none. The tools write an atom whose holes hold hints as a `let` of the
atom with those holes spelled by their hints, a hole's prime flag that of
the root of its TERM, and lift a `let` by substituting into its body,
keeping each hint; a hint that would capture another free hole of the atom
is renamed.

A STATE is the name of a state or a view of a local diagram, a FUNCTION
the name of a glue function, a TYPE a type form of TYPES; none of them is
a hole, since none is a variable (docs/CLAUSE_DESIGN.md, Control state).

### Markers

A glue spells each construct as a call of a fixed, namespaced function,
its marker. For example, in the Go glue

```go
csdfbuiltin.At(csdfbuiltin.Index($m, $k), "Busy", "Done")
csdfbuiltin.Eq($n', 0) && $n' < $limit
csdfbuiltin.Exists("Job", ?j, csdfbuiltin.In(?j, $queue))
```

and in the Python glue

```python
csdfbuiltin.at(csdfbuiltin.index($m, $k), "Busy", "Done")
csdfbuiltin.eq($n', 0) and $n' < $limit
csdfbuiltin.exists("Job", ?j, csdfbuiltin.in_(?j, $queue))
```

The `and` of a programming language's glue is the language's own
conjunction operator, not a call: the glue renders it with the
parentheses its precedence needs, and lifts an atom's top-level
conjunction into `and` of its conjuncts.

Each glue's documentation fixes its spellings. A marker is a call, never
an annotation comment: a call survives a glue's formatting and is parsed
by the glue's own parser. Its text holds the construct's arguments as
holes (a TERM that is a name, a bound name), as markers (an `index`, a
nested construct), as atoms of the glue's language (a nested FORM), or as
string literals (STATE, FUNCTION, TYPE, NAME).

The namespace (`csdfbuiltin`) is reserved: a glue refuses a definition, an
import or an alias that binds it to anything but its own marker package,
so a marker's text means the construct wherever it appears. Bare names
such as `at` are not markers, so an author's own function named `at`
stays an opaque atom.

A glue of a programming language ships the marker package as a library,
so that a rendered atom is valid code of its language.

### Holes

- `$x` reads the free variable x before the step, `$x'` its value after
  the step. Renaming is substitution into these holes.
- `?x` is a bound variable, spelled as CSP's `c?x` binds x, only in the
  scope of an `exists` marker: at the marker's binder position, which the
  glue's template grammar fixes, and inside that marker's body for exactly
  the name the binder declares. It is no free variable, so the read and
  write analyses (Q1) do not count it. A display tool may mark it as
  bound; it has no before or after.
- every other `?` is text: `正しい?はい` anywhere, a `?はい` inside an
  `exists` body that declares another name, an Isabelle schematic `?x` in
  a proof atom. A `?` needs no escape.
- `\$` is a literal dollar sign.

A glue replaces every hole of an atom, `$x`, `$x'` and a bound `?x` in
its scope alike,
by a placeholder identifier of its language before parsing the atom with
its own parser (as the Go glue reads argument N as `_N`,
docs/GO_GLUE.md), so `?j` in the examples of Markers is a well-formed
argument of the marker.

### Binders

`exists` declares its bound name as a hole: `csdfbuiltin.Exists("T", ?x,
body)` binds the hole `?x` in `body`. The tools read the binder from the
form the glue gives (Requests), keep it locally nameless inside
(docs/CLAUSE_DESIGN.md, Binding), and rename it, like every hole, by
substitution; the glue never renames. A bound hole follows the rules of
an author's ∃ (docs/CLAUSE_DESIGN.md, Control state): it is named apart
from every name its clause could otherwise read. csdfhide picks the bound
name of an `exists` it writes fresh against every word of the body's
text, so no `?` already in the body becomes bound; an author writing an
`exists` marker chooses a name not otherwise written as `?name` in its
body. Planned (docs/NEXT_STATE_FUNCTIONS.md, Hidden events keep their
origin): csdfhide writes no `exists`, a hidden field being bound by the
step through the edge's origin. The body is an atom of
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

A natural-language atom may be wrapped and appended to, and stays opaque;
where the tools must read natural-language text, they read it only by a
grammar that reads as the language but that an author almost never writes
by accident. If not reading an atom costs only an optimisation, the atom
is not read.

Reference natural-language glues for Japanese and English ship with the
tools, as the commands `csdfglue-ja` and `csdfglue-en`, written in Go
(csdf/glue/nl), which the composing tools take by `-evaluator`; the
Python module `csdfbmc.nl_glue ja` and `csdfbmc.nl_glue en`, run by
csdfirbmc, answers alike, byte for byte. Their templates are
the construct table's `templates` (csdfbmc/constructs/constructs.json), and
their punctuation csdfbmc/constructs/languages.json.

The brackets are ASCII and shared by every natural-language glue:

| Brackets | Encloses |
|---|---|
| `[\| … \|]` | an author's atom, opaque but for its holes |
| `{\| … \|}` | a marker, the phrase of a construct |
| `(\| … \|)` | a group, a conjunction nested in a marker |
| `<\| … \|>` | a name: a state name or a type name |

A list of holes (the fields of `inputs`) is enclosed in the
language's own list brackets, full-width `［ … ］` in Japanese, which
rarely occur in Japanese prose, and `[ … ]` in English.

Brackets nest when balanced, and by kind:

- inside `[| |]` the tools read only the holes `$x` and `$x'` and, within
  an `exists` body, the bound `?name` the binder declares; every other
  character is the atom's text, brackets included;
- `{| |}` holds `[| |]`, `(| |)` and `<| |>` where its template places
  them, and text elsewhere;
- `(| |)` holds conjuncts, joined by the conjunction, as a clause does;
- `<| |>` holds a name and no bracket.

A literal bracket token in prose is escaped by a backslash, as `\$` is:
`\[|`, `\{|`, `\(|` and `\<|` open nothing, and `\|]`, `\|}`, `\|)` and `\|>`
close nothing; each is read as its text without the backslash. The
escapes are needed only where the token would otherwise be read as a
bracket. The escapes are part of an atom's natural-language spelling: the
text of an atom lifted from `[| |]` holds them as written.

PlantUML prints the brackets, and `?x`, verbatim in
an edge label, a `\n`-separated label and a one-line or block note
(pinned by a rendering test, internal/rendercheck). PlantUML's creole (`--`, `**`, `//`, `__`)
applies to a label independently of these brackets.

A clause is its conjuncts joined by the language's conjunction (` かつ `,
` and `), written with exactly one ASCII space (U+0020) on each side, as
the ` ∧ ` it replaces; a `\n` separator never counts as that space. A
conjunct is `[| … |]` or `{| … |}`. A clause holding no
bracket is one opaque atom, as if wrapped whole in `[| |]`. A clause that
holds a bracket and is not of that shape is an error, and the tool stops
with exit 2: a near miss of a `{| |}` marker names the nearest construct,
and every other such clause is said not to be of the clause's shape. A structure that is no
conjunction of conjuncts is written inside one `[| |]`, where it is
opaque.

```
{|$n' は0に等しい|} かつ [|$n' は $上限 未満|]
{|$m の $k 番目は<|Busy|>か<|Done|>のいずれかの状態にある|}
{|<|Coin|>型の?c が存在して[|$金庫 に ?c がある|]|}
{|[|$在庫 が $数量 以上ある かつ $在庫' は満杯|]、ただし $在庫 は $m の $k 番目の<|在庫|>、$在庫' は $m' の $k 番目の<|在庫|>|}
{|$x' は<|T|>型の任意の値|}
```

The fourth line is `let`, which promotion writes: it wraps the local
atom and appends the substitution, one binding per hole, the plain `$在庫`
and the primed `$在庫'` each its own, and never rewrites the atom's text.

A natural-language glue renders a TERM only when it is a hole, a literal,
an `index` or a `field` (`{"arg": INDEX}`, `{"value": VALUE}`,
`{"index": …}`, `{"field": …}`);
asked to render a `{"term": ATOM}`, an expression of some language, it
answers an error naming the construct, and the composing tool stops with
exit 2. A natural-language glue has no expressions: a function call or a
computed value is written inside an atom. The terms the composing tools
generate are holes, `index`es and `field`s: promotion's accesses (`m[k]`, `m'[k]`,
`m[k].f`, and a key that is itself an access or a field, as in `m[r.k]`),
the after, before and key arguments of `update` and `frame`, and the map
of `empty`. Every construct promotion, hiding and parallel composition
write is thus renderable by a natural-language glue.

A literal is written only as a number, a string, a truth value or null;
rendering a tuple, a set or a map is an error naming the construct.

The brackets are the namespace of a natural-language glue's markers, as
`csdfbuiltin` is in a programming language. A text holding `{|` is a
marker only when it is exactly the rendering of a form; one that is not
(a phrase spaced otherwise, a literal written otherwise, an unclosed
bracket) is an error naming the nearest construct, as a `csdfbuiltin` call
of the wrong shape is, and the tool stops with exit 2. The brackets mark
the author's intent to write a construct, so a near miss is a defect to
name, not a sentence to leave uninterpreted.

### Display

A display tool splits a clause only at the top-level `and` that `lift`
returns, one conjunct per line; a clause that lifts to no `and` is one
line. Each conjunct is shown as the `conjuncts` of the lift give it
(Requests), written by the glue that lifted it; an atom the glue keeps
opaque (`{"lifted": null}`) is shown as it is. No display tool writes a
conjunct itself or asks the glue to write a conjunct it lifted again. A
conjunct the tools made, which no lift gave, as composition and promotion
make one (`at`, a frame, `notin`, a component's clause with its variables
substituted), is written by the glue's `render` (core.ShowingLifted). The natural-language
brackets are not shown as glyphs: only some languages' glues write them,
so a tool drawing them would know languages by name; if they are ever
shown, the glue gives them. A clause the glue cannot lift, its `lift`
answered with an error or failing a round trip (Soundness), stops the
tool with exit 2, naming its line: it is never shown as a guess.

Values a tool refuses because a conjunct of the guard or post is false of
them are refused naming that conjunct by its place, the guard or the post
and its index among the conjuncts, and quoting it as the lift wrote it; a
conjunct shown on the kept row is named by the variable it keeps.

Of a post, a display tool lists apart, on a row of its own, only the
variables it keeps (a conjunct `eq` of `$x'` and `$x`, either way round),
those an omitted post keeps in next-state-func mode
(core.Diagram.Identity, docs/NEXT_STATE_FUNCTIONS.md, An omitted post),
and, with the implicit frame (Posts), those it keeps implicitly. Of
these, csdfdecorate alone lists those an omitted post keeps today: the
other display tools refuse a next-state-func diagram, and list them when
they read one (animation.DisplayOf). Every
other conjunct, an `empty` among them, is a change and shown as one, in
the glue's spelling: a row of the maps a post empties would save a line
only where one edge empties several, and would set one construct apart
from the rest. A post's rows are its changes, then its kept variables;
the changes are left out when there are none and kept variables follow.
Every display tool, csdfdecorate, csdfrepl, csdfrepld and csdfreplweb's
page, reads the kept variables from one split of the post's conjuncts,
and lays the rows out by one rule (animation.Frame.Rows): csdfrepld
writes a post's frame with its rows, and the page shows the rows and the
lines its engine gives, deciding neither the layout nor where a conjunct
ends. The page records its clauses lifted, their conjuncts with them, when
it is built, and the conjuncts the tools made as `render` writes them
(`Request.Spelled`), and its engine, in the browser, shows those conjuncts.

### One language per CSDF

Until the major release, the user passes a glue to every tool that needs
one, on each invocation, by an explicit option, and no tool chooses a
glue. From the major release, a tool uses the glue given for a language,
else that language's default glue, `csdfglue-LANG` on the PATH
(docs/GLUE_COMMANDS.md, Default glues). A CSDF records the language
of the glue that rendered its markers (The language of a CSDF, below), and
a later tool given a glue of another language refuses it with exit 2.

Every tool resolves the language of a CSDF's clauses by one rule, by
name: the language the CSDF records when no glue is given, the given
glue's when the CSDF records none, and the language both name when they
agree; a CSDF recording a language other than the given glue's is refused,
naming both: `the diagram records the language go, but the glue given
reads python`. From the major release, a CSDF
recording no language is refused by a tool that needs a glue (The
language of a CSDF), and no language is read in-process.

The atoms of a diagram that the given glue cannot interpret are opaque,
uninterpreted atoms (P15), whichever glue it is: natural-language atoms
under a programming language's glue, and every `[| |]` atom and every
clause holding no bracket under a natural-language glue.

### Proof glues

A proof glue (Isabelle, Lean; docs/GLUE_CAPABILITIES.md, Proving with
atoms) provides `rendering` like any glue, for a CSDF whose atoms are
written in the prover's language. Its markers are applications of fixed
constants of the prover named after the skeleton's own, `csdf_eq`,
`csdf_in`, `csdf_at`, `csdf_update`, `csdf_frame`, `csdf_empty`, …, with
their arguments in the order of the construct; for example in Isabelle

```
csdf_at (csdf_index $m $k) [''Busy'', ''Done'']
csdf_eq $n' (csdf_index $m $k)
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
`and` is the prover's conjunction (`\<and>`, `∧`) between parenthesised
conjuncts, at the top of a clause and within a FORM argument alike. Every
application of a `csdf_` constant, under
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

Revised by docs/COMPILED_MODEL.md (Differential test): the models of two
representations are compared, not obligations, and nothing is paired by atom. The record
below is kept as written.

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

{"op": "lift", "atom": ATOM, "role": "guard" | "post", "markers": VERSION}
-> {"lifted": FORM, "conjuncts": [ATOM, ...]} | {"lifted": null}
```

`conjuncts` are the top-level conjuncts of FORM, nested `and` flattened,
in FORM's order, each written in the glue's language as an ATOM over the
lifted atom's arguments, as an inner ATOM is (docs/GLUE_CAPABILITIES.md);
a FORM that is no `and` has one. Each, lifted again, is the conjunct of
FORM in its place: the glue's obligation, checked by a round trip
(Soundness). A display tool shows them
(Display), so no tool asks `render` to show a clause it read: `render`
writes only the clauses a tool makes (Tools).

`markers` is optional: the version, one of the glue's `reads`, whose
markers `lift` reads, the version the glue renders when absent. The tools
give the version the glue renders, and the rewrite mode of csdflint the
version a diagram records (The language of a CSDF).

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
{"inputs": {"atom": ATOM, "fields": [INDEX, ...]}}
{"promote_inputs": {"body": FORM, "map": TERM, "key": TERM}}
{"promote": {"map": TERM, "key": TERM, "source": STATE, "target": STATE, "body": FORM}}
{"create": {"map": TERM, "key": TERM, "target": STATE, "body": FORM}}
{"remove": {"map": TERM, "key": TERM, "source": STATE}}
{"join": [FORM, FORM]}
{"hide": {"body": FORM, "field": INDEX}}
{"let": {"body": FORM, "bindings": [{"hole": INDEX, "primed": BOOL, "term": TERM}, ...]}}
{"any_value": {"var": INDEX, "type": TYPE}}
{"atom": ATOM}
```

TERM is that of lifting, `{"arg": INDEX}`, `{"value": VALUE}` or
`{"term": ATOM}`, and `{"index": {"map": TERM, "key": TERM}}` and
`{"field": {"of": TERM, "name": NAME}}`. An INDEX is an argument of the atom, a hole, so every
name a construct reads or binds is a hole and the tools rename it by
substitution, never reading the text. The `{"atom": ...}` left in a form
are opaque atoms of the glue's language.

The `body` of a `promote` or a `create` may be left out, the identity on
the target's variables (an omitted local post): the marker then leaves
out its last argument, and the natural-language glues read the phrase of
`omitted_templates` (csdfbmc/constructs/constructs.json, `optional`). A
signature shows an optional argument as `FORM?`.

The body of a `promote`, `create` or `join` is the plain atom of the
edge's post: no FORM holds an internal `apply`, which is removed
(Constructs).

A `{"term": ATOM}` argument of a construct, an expression of the glue's
language such as `$n + 1`, is refused by the tools with exit 2, naming the
atom: the `@` syntax has no such term either, and the tree the analyses
read has no node for it. An author states it by an opaque atom instead
(`$n' == $n + 1`).

`csdfpromote -format json` writes these forms as they are, for a model
checker to read:

- a clause is the list of its conjuncts, the top-level `and` that `lift`
  returns, one entry per conjunct, so csdfirbmc prunes per conjunct at the
  same resolution; a natural-language clause holding no bracket is one
  entry;
- every construct (`index`, `field`, `and`, and `any_value` as a kind of its
  own) is structured data, never rendered text. Rendered text appears only
  in PlantUML output;
- a `let` is written lifted: its body with each bound hole replaced by its
  term, the hole's name kept in the atom's `hints`, which carry no meaning.
  A reader of the JSON reads it without a glue.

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
  glue, and does not fall back to reading the atom as opaque. The tool
  checks the `conjuncts` of a lift (Requests) alike: each lifted back
  must be the conjunct of F in its place, holes and primed included, or
  the tool stops with exit 2, naming the atom and the glue, and shows no
  conjunct it writes itself. An atom
  holding no marker is opaque, an uninterpreted function of its holes
  (P15), as today.
- The tools evaluate a lifted construct themselves, with the meaning of
  docs/CLAUSE_DESIGN.md, as they evaluate a builtin today; the glue's
  library function is not called for it. Where an evaluation glue can
  evaluate a marker (`eq`, `in`, `at`, …), the checker tests at start, on
  the samples of TYPES, that the glue's `guard` and `post` of the marker
  agree with the construct's meaning (docs/GLUE_CAPABILITIES.md, Checking
  a lift). The constructs only the tools can evaluate (`inputs` and
  `promote_inputs` until S7′, `join`, `promote`, `create`, `remove`) raise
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
| Q1 reads and writes, Q3 maps | the free holes (`$x`, `$x'`, never `?x`) of each construct and opaque atom; a post writes exactly the variables whose `$x'` it holds (Posts); `update`, `frame` and `empty` name the maps written; `apply` and the next-state terms as docs/NEXT_STATE_FUNCTIONS.md, What the optimisations need |
| Q2 symmetry | lifted constructs as the builtins today; opaque atoms by the `symmetric` request |
| Q4 types | the declared types, unchanged |
| Q5 determined fields | a lifted `eq` or `in` of a primed name or a field, as `@eq` and `@in` today |
| Q6 reads per conjunct | the conjuncts of a lifted `and`; a clause no glue lifts is one conjunct |
| Control state | a lifted `at`: its STATEs are names, never holes, never permuted |
| POR, cone of influence, restriction | Q1 and Q3 above |

An atom holding no marker gives what an opaque atom gives today: its free
holes as its reads, nothing determined.

### Tools

- **csdfparallel, csdfhide, csdfpromote, csdfcompplantuml** require a glue providing
  `rendering`, given on the command line, and refuse to start without one
  with exit 2, naming the service. They render what they generate (the
  join of next-state terms, the ∃ of hiding (planned: none, Hidden events
  keep their origin in docs/NEXT_STATE_FUNCTIONS.md), the map constructs and the
  `at` of promotion) and lift the operands' atoms where they must rewrite
  a construct. A renaming is a substitution into holes and asks nothing.
  A glue carries a construct only around atoms of its own language: a
  construct the glue does not read back as written, such as an ∃ of hiding
  (until S5a of docs/NEXT_STATE_FUNCTIONS.md) around an atom of another language, is refused with exit 2, as the
  rewrite mode refuses it, saying to give the glue of the atoms' language.
- **csdfirbmc and a glue's `emit`** lift every atom when they read a model,
  csdfirbmc evaluating the tree and `emit` compiling it.
- **csdflint** reads the structure and the names without a glue. The
  checks that read a construct (a literal compared by `eq` with a type
  excluding it, a view named by `at`, …) need a glue providing
  `rendering`, of a programming or a natural language; without one they
  are skipped and csdflint says so.
- **csdfparse, pumllayoutsvg, pumllayout, csdfsort, csdfslice, csdfcstinclude,
  csdfevents, csdfswitch** read and print atoms as text, never a
  construct, and take no glue.
- **csdfdecorate** prints the clauses as written, and lifts the markers
  only to read which variables an edge keeps.
- **Every other tool that reads a construct** lifts the markers of the
  diagrams it reads before it reads them: csdfcompplantuml, csdfimpl, csdflint,
  csdflivelockfree, csdfrefinement, csdfrepl, csdfreplcmd and csdfrepld,
  csdfreplweb, csdftracechk, csdftracesamp, csdfrefusals and csdftranstable. A diagram is lifted by
  the glue of its language `-evaluator` names (csdfreplweb's checker also
  `-evaluator-module`, until step 8),
  else by `csdfglue-LANG` on the PATH, such as `csdfglue-go`, started only when such a diagram is met and
  asked for `rendering` then; without one the tool exits 2, naming the
  language. csdfreplweb lifts the diagram when it builds the page, through
  the glue its checker names for its language, and the page
  carries the clauses lifted, their conjuncts with them, in the order the
  reading asks for them, with which the browser reads and shows the
  diagram, so the browser needs no glue. A prose version given by `-prose LANG=FILE` is
  lifted through the glue of the language it records, as every diagram is
  (csdftutor), or by csdfreplweb, until step 8, through the glue
  `-prose-evaluator` or `-prose-evaluator-module` names for LANG, such as
  `csdfglue-LANG`, so that its constructs
  are shown as such. Until the major release, no tool chooses a glue of
  its own, and a diagram recording no language holds no
  marker: a tool given a glue reads it through that glue, which may split
  its conjunctions, and reads nothing in it as a marker; a tool given none
  reads it as written. csdflivelockfree and csdfrefinement lift
  a prover's language through `-prover` as well.
- **From the major release (Migration step 5)**, every tool that reads a
  clause's structure (csdflint and its rules, csdfdecorate, csdfrepl,
  csdfreplweb, csdftutor, csdftranstable, csdftracechk, csdfimpl,
  csdfcompplantuml, csdfslice), the provers' front ends (csdflivelockfree,
  csdfrefinement, obligationirc) and csdfirbmc require a glue by the same
  options as the composing tools, given or the default glue of the
  language (docs/GLUE_COMMANDS.md, Default glues), and refuse with exit 2
  a diagram whose language has neither, and a diagram recording no
  language. A marker is lifted only when it is exactly a template's
  rendering. csdfparse, csdfcstinclude, csdfsort, pumllayoutsvg, pumllayout,
  csdfswitch, csdfevents and csdfhelp read and print atoms as text, or no
  clause at all, never a construct, and take no glue: csdfparse writes the
  concrete syntax tree, csdfcstinclude and csdfsort move whole clauses,
  pumllayoutsvg and pumllayout draw them as text, csdfswitch picks a
  representation's clauses by position, csdfevents reads events only, and
  csdfhelp reads no diagram.
- **csdfpromote `-template`** glosses the constructs of the tree it builds
  from the glue's lifts, by the construct names of the table above, as it
  glosses the builtins today; where a natural-language glue renders the
  clauses themselves, a gloss adds nothing.
- **From the major release**, the glue of every tool above is named by
  `-evaluator LANG=CMD` and a proof glue by `-prover LANG=CMD`, each repeatable and
  chosen by the LANG it is given for, its hello checked against it (a
  prose version's glue among them), the default glue `csdfglue-LANG`
  serving a language no `-evaluator` given serves (docs/GLUE_COMMANDS.md, Default glues), and nothing
  else: `-prose-evaluator`,
  `-prose-evaluator-module`, `-evaluator-go`, `-evaluator-module`,
  `-prover-module`, `-python` and the in-process lift
  of a diagram recording `go` are removed, a diagram recording `go` being
  lifted through `-evaluator go=csdfglue-go` (docs/GLUE_COMMANDS.md).
- **Proof skeletons** (csdf/obligationir) are built from the lifted tree,
  so `csdf_at`, the map lemmas and the next-state sets are what they are
  today.

**The Go glue's `render` and marker lifts** are answered by a static
table in the Go glue's tool, a function of the construct and its
arguments only, not by the compiled model: composition runs before the
model is compiled, and needs no compilation. The same table is compiled
into the checker, which lifts markers at compile time as it answers
`lift` today (docs/GLUE_CAPABILITIES.md, The Go glue).

### Posts

A post leaves unchanged every variable whose `$x'` it does not hold: the
frame is implicit, as in Event-B. Exactly: a variable with no `$x'` hole
anywhere in the post is unchanged; a bound `?x` and a name (STATE, TYPE,
FUNCTION, NAME) do not count. A post makes a variable unconstrained
only by the construct `any_value` (`{|$x' は<|T|>型の任意の値|}`, `{|$x' is
any value of type <|T|>|}`). A post is thus not read as a plain formula
of its holes, and the tools say so wherever a post is read or shown:

- csdfdecorate, csdfrepl and csdfreplweb show, per edge, the variables a
  post keeps implicitly, as "維持（暗黙）" / "kept (implicit)";
- csdflint's rule `implicit-keep` warns (`WARN`), per edge, of every
  variable the post keeps implicitly; an author who has read an edge
  under the implicit frame silences it with `' CSDF-LINT-DISABLE
  implicit-keep REASON` on the line before the edge (Lint suppression,
  below), which also records that review;
- docs/SYNTAX.md, the README and the release notes state the rule where a
  post is defined.

Its spellings are

| Glue | `any_value` |
|---|---|
| Go | `csdfbuiltin.AnyValue($x', "T")` |
| Python | `csdfbuiltin.any_value($x', "T")` |
| Isabelle, Lean | `csdf_any_value $x' ''T''`, `csdf_any_value $x' "T"` |
| ja | `{\|$x' は<\|T\|>型の任意の値\|}` |
| en | `{\|$x' is any value of type <\|T\|>\|}` |

The tree holds it as a node of its own, a variable after the step and its
type; an `any_value` of a hole before the step is refused by the tools with exit
2. csdfirbmc and the emitted models read it as the ∃ over T whose body says `$x'`
is its variable. An `any_value` over a type csdfirbmc or an emitted model cannot enumerate (`int`, an
`on_demand_record`, …) is refused by them with exit 2, naming the edge;
they never approximate it by a sample: a type TYPES gives a sample of is
refused too.

So no tool writes a conjunct keeping a variable: composition and
promotion conjoin posts as they are, and a variable none of them names is
kept. A `frame` stays where a post writes some entries of a map and keeps
the others. A prover or
a checker that reads a post as a formula adds `x' = x` for each variable
the post does not hold, when it translates. Every variable a post names
is constrained only by what the post says of it.

Decision: a post states what a step changes, so the tools add no conjunct
to a clause (maintainability) and an author writes no clause that says
nothing new; `any_value` keeps a nondeterministic choice expressible.

### Lint suppression

csdflint trades precision for speed, so a rule may report what is no
fault. An author stops a rule on one edge by the directive

```
' CSDF-LINT-DISABLE RULE REASON
```

a PlantUML comment line as the other `CSDF-*` directives, on the line
immediately before the edge. It names one rule of `csdflint -list-rules`
and disables that rule for that edge alone, the start edge as any other;
there is no file-wide form.
The rest of the line after the rule is the reason, which the directive
requires and no tool interprets: it records why the finding is no fault.
Several rules are disabled on one edge by a run of consecutive directive
lines, one rule each, all of which apply to the edge right after the run,
which may hold the edge's hint lines too (docs/NEXT_STATE_FUNCTIONS.md,
`unchanged` and `copies`):

```
' CSDF-LINT-DISABLE RULE1 REASON1
' CSDF-LINT-DISABLE RULE2 REASON2
```

csdflint refuses with exit 2, naming the line, a directive naming no rule
it has, a directive with no reason, a run of directives not followed by
an edge, and a directive repeating the rule of an earlier one in its run.
csdflint's rule `unused-lint-disable` warns (`WARN`) of each directive
whose rule does not fire on its edge; that rule cannot itself be
disabled. A CI job that must fail on a rule selects the rule from
csdflint's TSV output.

csdflint's rule `self-transition-repeatable` hints (`HINT`) at every
self-transition on an event other than `tau`: the step can occur again
and again while its guard holds, which the author either intends or not.
It evaluates no atom, so it reports every such edge, and an author who
intends the repetition disables it on that edge with its reason.

### Controller posts

A promotion's controller writes no instance, and every map starts empty
(docs/CLAUSE_DESIGN.md, Semantic ground). So the post of a hand-written global
edge and the post of the global start edge hold no primed map: with the
implicit frame every map is kept, and the start is empty by promotion.
From the major release (Migration step 5), such a post that holds a
primed map is refused, naming the map.

### The language of a CSDF

A CSDF holding a marker records the glue that spelled it, as a directive
line:

```
' CSDF-LANGUAGE NAME VERSION
```

with NAME the `language` of the glue's hello, a word matching
`[a-z0-9][a-z0-9-]*` from the major release (docs/GLUE_COMMANDS.md,
Default glues), and VERSION the version of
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
lifts its markers in that version, asking `lift` for it by `markers`, and
writes them rendered in the glue's `markers` version. Every other lift
reads the version the glue renders only, so a marker of an older version
in a CSDF recording the current one is an opaque atom.

A CSDF holding no marker records no language and is read with any glue:
the glue a tool is given reads it, which may split its conjunctions, and
nothing in it is read as a marker. From the major release, the
directive is required in every CSDF a glue reads, holding a marker or
not: a tool that needs a glue refuses with exit 2 a CSDF recording no
language, which has no default glue (docs/GLUE_COMMANDS.md, Default
glues), saying to record it by `csdflint -rewrite` with the glue given
by `-evaluator`, which writes the directive whether or not it writes a
marker.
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
   The next-state terms not yet implemented (`@promote_inputs`,
   `@join`, `@promote`, `@create`, `@remove`) are implemented as
   markers only and never get an `@` spelling; `@apply` and `@hide` are
   removed (#651, Constructs). csdflint gains a mode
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

The 2026-12-04 revision is reached in two further steps; "the major
release" in these documents is step 5:

4. **Minor.** `csdflint -rewrite` also writes ` ∧ ` as `and`, a `${term}`
   hole as `index` and `field`, and an `any_value` for every variable a post leaves free, so
   the rewritten diagram means under step 5 what the original means now.
   Results do not change. A `${term}` hole inside an atom is written as it
   is until item 14 of the Implementation order, which writes it as the
   glue's `let` (item 12).
5. **Major.** The parser reads ` ∧ ` as text of an atom, as any
   character a glue reads (so a natural-language atom may hold it), and
   refuses `${term}`, naming the csdflint mode (decided by the maintainer,
   2026-12-11); every tool that reads clause structure (Tools) requires a glue,
   given or the default glue of the language (docs/GLUE_COMMANDS.md),
   and refuses with exit 2 without one, and a diagram recording no
   language; a post keeps every variable it
   does not hold (Posts), and csdflint's `implicit-keep` warns of each one
   so kept, unless the line before the edge disables the rule by
   `' CSDF-LINT-DISABLE implicit-keep REASON`.

A change of a glue's marker spellings raises its marker version. A CSDF
recording an older version is refused, as any mismatch is, and is
rewritten to the glue's `markers` version by the same csdflint mode,
provided its version is among the glue's `reads`.

Within step 1 the author-written builtins and promotion's constructs come
first, since every promoted diagram writes them; `@inputs`, the one
internal form implemented, with them.

### Implementation order

The 2026-12-04 parts land in these increments, each a failing test first,
then the least code to pass it, and one commit; a structural increment
changes no behaviour, runs every test before and after, and lands before
the behaviour it prepares:

1. Done: the clause tree's top-level conjunct list is filled alike by
   the ` ∧ ` split and by a lifted top-level `and` (csdf/rendering
   `conjuncts.of`, csdfbmc/lifting.py `_Conjuncts.of`), and the Q1 and Q6
   analyses, csdfirbmc's per-conjunct pruning, the compiled checker, the proof skeletons (csdf/obligationir), csdflint's rules,
   csdfdecorate and csdfrepl read that list. Remaining: csdfreplweb's page
   splits the printed clause on ` ∧ ` (csdf/animation/web/assets/clauses.ts),
   and moves to the lifted conjunct list with item 10.
2. Done: the natural-language glues: the ASCII brackets `[| |]`, `{| |}`,
   `(| |)`, `<| |>` as marker version 2, reading version 1 for
   `csdflint -rewrite`; the clause shape (conjuncts of `[| |]` and `{| |}`
   joined by the conjunction with one space each side, a bracketless
   clause one atom, any other shape an error); the nesting by kind and the
   escaped bracket tokens; and a
   PlantUML rendering test pinning that the brackets and `?x` are printed
   verbatim in an edge label, a `\n`-separated label and a one-line and a
   block note (internal/rendercheck, in the Render job).
3. Done: the `and` construct lifted by every glue (Python, Go, the proof
   glues and the natural-language glues) also for a top-level conjunction
   holding no marker, read as its conjuncts in a diagram recording a
   language; a composing tool writing each clause as the
   one atom its glue renders of the clause's `and`, as `csdflint -rewrite`
   writes a clause it rewrites, and refusing a clause
   the glue does not read back so, one holding an atom of another
   language; a natural-language atom
   holding a bracket token rendered in `[| |]`.
4. Done: the bound hole `?x`: the parser reading `?name` as bound only at an
   `exists` binder and, for the declared name, in its body, and every
   other `?` as text; Q1 leaving it out; csdfhide writing `?v` in the
   `exists` it wraps, fresh against every word of the body's text. The
   Go, Python and proof glues' markers are version 2 from it, version 1,
   whose binder is a hole `$v`, read by `csdflint -rewrite` only.
5. Done: `index` and `field`:
   - 5a. Behavioural: the `index` and `field` nodes in the tree and in every
     glue's render and lift (the TERM constructs of the construct table,
     and `Index`, `Field`, `index`, `field` in the marker packages),
     written by no tool yet;
   - 5b. Behavioural: promotion rendering its accesses as `index` and
     `field`: every tool writing a clause through a glue, `csdflint
     -rewrite` included, spells an access in a construct's argument so.
     An access read by an atom's hole stays `${term}` until item 6.
6. Done: `let`:
   - 6a. Behavioural: the hint of a hole in the tree, and `let` in every
     glue's render and lift, with its simultaneous, capture-avoiding
     binding, written by no tool yet;
   - 6b. Behavioural: csdfpromote wrapping a local atom by it instead of
     writing `${term}` into it.
7. Done: one option set taking a glue (tools/toolglue/glueoptions.go,
   `DeclareGlueOptions`, `ValidateGlueOptions`, `WithComposing`), shared by
   the composing tools: csdfparallel, csdfhide, csdfpromote,
   csdfcompplantuml and csdfircover universe.
8. Each tool of Tools that reads clause structure taking the glue by that
   option set, one tool per increment: csdflint's rules, csdfdecorate,
   csdfrepl, csdfreplweb, csdftutor, csdftranstable, csdftracechk,
   csdfimpl, csdfslice. Each increment aligns the tool's glue options with
   the set: whether `-evaluator-go` is declared, the help, and refusing two
   glues with the set's message. It absorbs the option sets these tools
   declare today:
   - the lift options (tools/toolglue/liftopts.go, `DeclareLiftOptions` and
     `DeclarePythonOption`), with no `-evaluator-go`, taking `-evaluator`
     when two glues are given;
   - the checker options (tools/toolglue/checkeropts.go, `DeclareCheckerOptions`)
     of csdfrepl, csdfrepld and csdfreplweb, with no `-evaluator-go` and
     no `-python`;
   - csdflint's own, whose `-evaluator-go` was taken with `-rewrite` only.
     Done: csdflint takes its glue by the set, `-evaluator-go` in every
     mode; the Go glue's table answers no `lint`, so
     `atom-language-unchecked` is reported, as of a prover glue;
   - Done: csdfdecorate takes its glue by the set, the Go glue's table
     lifting the markers of a diagram recording `go` as without
     `-evaluator-go`;
   - Done: csdfrepl takes its glue by the set, `-evaluator-go` lifting as
     without it, `-checks` with `-evaluator-go` refused (the Go glue's
     checker needs its definitions, which csdfreplweb `-go-defs` and
     `-go-module` take), and `-python` reaching `csdfirbmc next`;
     csdfrepld and csdfreplweb keep the checker options;
     transitional: `-python` goes with the major release, and the REPL
     starts the built model's `-model CMD` instead of `csdfirbmc next`
     (docs/COMPILED_MODEL.md, Drivers);
   - Done: csdfrepld takes its glue by the set, as csdfrepl does, for
     every session; csdfreplweb keeps the checker options;
   - Done: the `-python` of csdfrefinement and csdflivelockfree is
     declared with the lift options, for `-evaluator-module`, both since
     removed (docs/GLUE_COMMANDS.md, step 9); the prover
     options' `-prover-module` went with csdfbmc.prover_glue.
9. Done: the directive `' CSDF-LINT-DISABLE RULE REASON`: the parser and syntax
   tree reading it, then csdflint skipping a disabled rule on the next
   edge, then refusing an unknown rule name, a missing reason and a
   directive before no edge, then `unused-lint-disable`, then
   `self-transition-repeatable`.
10. Display: one line per top-level conjunct, each written in the
    spelling of the glue that lifted it (the conjunct rendered back by
    that glue, a `let` among them, an atom as it is), one tool per increment: csdfdecorate,
    which printed a clause lifted from a glue's `and` on one line;
    csdfrepl, which printed it in the tools' syntax (` ∧ `, `@eq`); and
    csdfreplweb, whose page reads the lifted conjunct list instead of
    splitting the printed clause on ` ∧ ` (csdf/animation/web/assets/clauses.ts),
    so that a clause lifted to two conjuncts, an `exists` whose body is an
    `and` and an atom, shows as two rows. A diagram recording no language
    is shown as written. Then the conjuncts of the lift, one increment
    each:
    - 10a. Behavioural: every glue (Go, Python, the natural-language and
      the proof glues) answering `lift` with its `conjuncts`, checked by
      their round trip (Soundness);
    - 10b. Behavioural: the display tools showing the `conjuncts`, and
      the page recording them with its lifted clauses, its clauses written
      back by `render` (`Request.Spelled`) only the conjuncts the tools
      made. Done: core.Lift carrying the `conjuncts`; csdfdecorate,
      csdfrepl, csdfrepld and the page showing them. Then a conjunct of
      a component's clause substituted by promotion shown as its glue
      wrote it, its variables substituted;
    - 10c. Behavioural: values refused by a false conjunct naming it by
      its place and quoting it (Display). Done for a builtin conjunct,
      which the tools decide without a glue (animation.Display.Placed),
      in csdfrepl, csdfrepld and the page; values a checker refuses are
      refused as not among those it admits, which names no conjunct.
11. Done: the `any_value` construct in every glue and in the tree; csdfirbmc (and the Go
    walk, until its removal in #515 step 1.8) refusing it over a type it cannot enumerate.
12. Done: `csdflint -rewrite` writing `and` and `any_value` (`index` and
    `field` in a construct's argument it writes since item 5)
    (Migration step 4): every clause conjoined with ` ∧ ` written as the
    glue's `and`; every post conjoined with the `any_value` of each
    variable of its edge's target it does not name after the step, in the
    order declared, an edge written with no post given one; a global
    diagram's maps, which promotion keeps, and every variable in the post
    mode next-state-func given none; a free variable of no type refused
    with exit 2, naming it. A `${term}` hole of an atom is still written
    as it is until item 14, which writes it as a `let`.
13. The implicit frame and the controller posts, together in the major
    release (Migration step 5), so no earlier release refuses a post valid
    in it: composition and promotion writing no frame conjunct, the
    provers and checkers adding `x' = x` when they translate,
    `post-leaves-variable-free` removed, `self-transition-repeatable`
    suggesting to keep what the guard reads by not writing it primed,
    csdflint's `implicit-keep`
    warning per edge of each variable kept implicitly, the display tools
    showing them, and a primed map in a
    hand-written global edge's post or the global start post refused.
14. The parser reading ` ∧ ` as text and refusing `${term}` (Migration
    step 5), after
    every tool stops writing `${term}`:
    - `csdflint -rewrite` writes an atom holding a `${term}` hole as the
      glue's `let` of the atom, the hole named by the last name of its
      TERM's access, the field's, else the map's (`${attempts[j.src].prio}`
      is `$prio`), its prime flag that of the root of the TERM, as for
      every `let` (`${attempts'[j.src].prio}` is `$prio'`); a name that
      the access itself reads (`${m[k]}` is `$m2`, not `$m`), or that
      another hole of the atom has, with either prime flag, or one of its
      other holes takes, renamed apart as every hint is, followed by the
      least number from 2 that makes it free (`$prio2`; clause.Fresh)
      (decided by the maintainer, 2026-12-11); a hole applying a function
      of the environment, `${next(n)}`, is written as the language's call
      of it in the atom's text, `next($n)`, each argument a hole, and the
      tools read it as they read any atom, opaque, and a construct
      applying one in an argument, which no construct holds, is refused,
      to be written by hand as an atom of the glue's language calling it,
      as `$n' == next($n)` (decided by the maintainer, 2026-12-11); a
      hole holding a literal, `${3}`, which no construct writes, is
      refused alike, to be written by hand in the glue's language
      (decided by the maintainer, 2026-12-11);
    - csdfpromote writes the input function of a `CSDF-INPUTS` line whose
      holes it substitutes, each local variable `$n` by the entry of the
      instance the received field names, as the glue's `let` of the local
      function, its TERMs spelled by `index` and `field`, as in
      `' CSDF-INPUTS start = csdfbuiltin.Let(Jobs($n), $n,
      csdfbuiltin.Field(csdfbuiltin.Index($m, $k), "n")); 1` for the map
      `$m` and the received field `$k`, which the tools lift through the
      glue as they lift a post, adding no syntax of their own to the
      directive (decided by the maintainer, 2026-12-11), until S7′
      removes `CSDF-INPUTS` and the input function is found by name and
      promoted by `promote_input` (docs/NEXT_STATE_FUNCTIONS.md, Input
      functions). Until `inputs` loses its marker (step S7′), the tools read a `CSDF-INPUTS` line as
      the `inputs` marker conjoined to the guard of each edge on its
      channel. That marker is the one the tools hold until then, not the
      `inputs` construct of the table above: besides the function and
      the NAMES of its fields it lists the TERMs the function is given,
      the state variables of the edge's source. Promotion wraps the
      marker in the `let` alike: each of those given TERMs that is an
      access becomes a hole the `let` binds, and the fields stay names.
15. A glue required (Migration step 5), one tool per increment, each a
    failing test that the tool started without a glue exits 2: each tool
    of item 8, then csdfirbmc and the provers' front ends; the split of a
    conjunction of no marker in a diagram recording no language, brought
    to every tool at once, csdfirbmc and the emitted models included, each lifting
    every clause through the given glue, with
    TestRunFindsWhatCsdfbmcFindsWithTheReductions keeping the two in
    agreement, and the check that a glue reads a written clause back
    comparing it with the clause as the tool read it alone, no longer
    with the clause read again through the glue; then the code reading a clause as one opaque atom for lack
    of a glue removed, as a structural increment.
    A diagram holding no guard and no post records no language and is
    read by every tool: it gives a glue nothing to read (decided
    2026-12-11). Done: csdflint -rewrite records the glue's language in a
    diagram holding a clause, a marker written or not; the examples
    record theirs; every tool lifting a diagram through the lift options
    (tools/toolglue) refuses, with exit 2, a clause of a diagram recording
    no language: csdflint, csdfdecorate, csdfimpl, csdflivelockfree,
    csdfrefinement, csdfrepl, csdfrepld, csdfreplweb, csdftranstable,
    csdftutor and the trace checkers; rendering.LiftRecorded, which every
    lift and the composing tools go through, refuses it alike, as
    core.ErrClauseWithoutLanguage, and csdfiremit, csdfirbmcshrink and
    csdfirbmclift refuse a diagram JSON holding one
    (core.Diagram.RequireLanguage); the provers' front ends read a
    diagram of another language than their prover's through the lift
    options, so they refuse it too. The parser reads ` ∧ ` as the text of
    an atom (item 14). The messages naming a construct by its `@`
    spelling (csdf/bmc/explore, csdfbmc/formula.py, csdf/core, and the
    help of csdfrepl, csdfrepld and csdfreplcmd) name it by its name.
    Left: csdflint -rewrite still reads a diagram recording no language
    as written, which is what it records the language of; the explore
    tests' diagram JSON keep the @ grammar's builtins, recording python.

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
- Every tool that reads clause structure names a glue, natural-language
  diagrams included.
- Every glue provides `rendering`: from the major release a diagram
  holding a clause records its language and is read through its glue's
  `lift`, so a glue without `rendering` reads no such diagram. Every glue
  of the repository provides it (Go, Python, the natural-language and the
  proof glues).
- The tools still never parse an atom's text; the glue does.
- A post no longer reads as a plain formula: a variable it does not name
  is kept, not free. Every tool that shows a post shows what it keeps.
