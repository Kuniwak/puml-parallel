Next-state functions
====================

Status: decided (2026-12-02; revised 2026-12-06: the form of a
next-state-func post, what it reads and what it returns, an omitted
post, hints bound to an edge, input functions over holes, the choice of
the post mode, the result type in proofs, field-level ordering in a
composition, and the order of implementation; revised 2026-12-10:
hidden events keep their origin). This is a design record.

Implemented: a channel's input function, read from a `CSDF-INPUTS` line
naming a function given every state variable in declaration order of a
plain diagram, carried by the tools that write a CSDF, walked by
csdfirbmc with csdfbmc.python_glue and by the Go walk with any glue, two
of one step joined on the fields both give; their promotion, by
substitution into their inputs; an input function of a global diagram,
conjoined by csdfpromote onto every promoted edge of its channel; the
refusals of Input functions; the `CSDF-POST-MODE` line in predicate
mode, which a tool writes only when its output holds `@inputs`; the
helper enumerating a type, `TypeValues("T")` of the Go glue and
`type_values("T")` of the Python glue; and the reading of a diagram in
next-state-func mode by csdflint (csdflint, the rules of today) and by
csdfdecorate, which prints a post as written and an omitted post as the
variables of its target kept; and csdfpromote (S2): one post mode per
promotion, its global diagram's, resolved with `-post-mode`, a local
diagram recording another refused; a local next-state function promoted
into `@promote`, `@create` or `@remove` (Next-state terms), written as the
glue's marker and read back (Promotion); the controller's next-state
functions over its own variables; a sync refused until S6; a plain
diagram of next-state functions, with no promotion, read by csdfpromote
and the composing readers as a promotion is (coreio.ExpandTree). The zero value
of a diagram's post mode names none, and a diagram naming none is refused
where it is written.

Not yet, in the order of Consequences (Order of implementation):
everything else here. The resolution of a directive against its option
and the refusals of a diagram of several representations
(docs/DIRECTIVES.md) are being implemented by the shared resolver of
csdf/core; the post mode uses it.

The `@` spellings of the internal forms and next-state terms below are
superseded by docs/NO_BUILTIN_SYNTAX.md: a glue renders and recognises
them as markers; their meanings are unchanged.


Context
-------

A clause is written today in two languages at once: the builtins of the
tools (`@eq`, `@in`, `@ne`, `@notin`, `@at`, `@update`, `@frame`, `@empty`,
∃) and the atoms of a glue (docs/CLAUSE_DESIGN.md, P7, P8). An author has to
learn the first, a restricted first-order language of the tools' own, to
write a post the tools can walk efficiently: `@eq(n', $n + 1)` determines
`n'`, an atom saying the same is opaque unless the glue lifts it
(docs/GLUE_CAPABILITIES.md, Lifting atoms).

The goal is that an author writes clauses in the glue's language only. The
builtins are to be deprecated later; removing them is a major release.
Predicate posts stay supported and keep their meaning exactly. Guards stay
predicates, written in the glue's language: they only filter.

A post is the place where the builtins earn their keep. They tell the tools
which values after the step a post allows without enumerating a type (Q5),
and their free names give the information the optimisations need
(Q1–Q4). This record proposes a second kind of post, written as a glue
function, and how it keeps both.


Decision
--------

### Two modes

A model is in one of two **post modes**, never both:

- **predicate mode**: every post is a predicate, as today;
- **next-state-func mode**, the default: every post is a next-state
  function (below).

Guards are predicates in both modes.

### Choosing the mode

`CSDF-POST-MODE` and `-post-mode predicate|next-state-func` are
resolved by the one rule of docs/DIRECTIVES.md, shared by every tool;
the default is `next-state-func`. A diagram has one mode, shared by all its
representations (docs/DIRECTIVES.md). A diagram
written in predicate posts says `' CSDF-POST-MODE predicate`. Recording
the mode makes it part of the representation (P12): a composing tool and
the checker cannot read one post in two ways.

The grammar of the posts and of the declarations is below
(Grammar).

### Grammar

The tools never parse glue code. Every addition below is an atom of the
glue's language in a slot the tools already have, or a directive line in
the style of `CSDF-OBSERVE` (docs/SYNTAX.md); the edge grammar (`edgeDecl`,
`startEdgeDecl`) is unchanged.

**An edge's next-state function.** In next-state-func mode the post slot
of an edge holds one atom of the glue's language, as a guard's slot does:

```
idle --> busy : start?job ; true ; Begin($n, $job)
counting --> counting : inc ; $n < $limit ; [{'n': $n + 1, 'limit': $limit}]
[*] --> counting : [{'n': 0, 'limit': 3}]
```

The tools treat it as an opaque atom: an atom `foo $x bar $y` is read as
λx y. (foo x bar y), the glue binding the holes and evaluating the rest.
The tools read its holes and nothing else of its text, and tell no
call from any other expression: calling a function of the DEFS, as
`Begin($n, $job)` does, is one way to write the atom. A post of a
programming language or a prover is written without `[| |]`, which only
fixes the reading of natural language (docs/NO_BUILTIN_SYNTAX.md,
Natural-language glues).

What a next-state function reads is exactly its holes: `$x` for a state
variable x of the edge's source before the step and `$f` for a received
field f of the event, as a guard reads them. No argument is passed by
position or declaration order. A post's holes are never primed: a primed hole `$x'`, and a bound `?x`,
are refused in a next-state-func post, naming the edge: what it writes is
said by the records it returns (Next-state functions), not by holes.
`post` stays `*textElement`; the mode, not the text, says it is a
next-state function. A start edge's post reads no hole, since there is no
state before the start and no event; one holding a hole is refused,
naming the edge. It returns the initial states.

**An omitted post.** An edge with no post in next-state-func mode is the
identity on the state variables of its target state, as if its post
were `[{v₁: $v₁, …, vₙ: $vₙ}]` over exactly the variables v₁ … vₙ the
target holds: a variable the source holds and the target does not is
dropped. A variable the target holds and the source does not has no value
the identity could give, so such an edge is refused, naming the edge and
the variable. An omitted post gives no sent field, so an edge whose event
has a sent field naming no state variable and no post is refused, naming
the edge. A start edge with no post is refused when its target holds a
state variable.

**Its internal form.** The parser elaborates the post A of an edge to
`apply`, a node of the clause tree, which the diagram JSON writes as a
conjunct (csdf/core/json.go, README): `{"kind": "apply", "post": ATOM,
"out": [{"var": TERM, "key": KEY}, ...], "unchanged": [TERM, ...],
"copies": [{"to": TERM, "from": TERM}, ...], "reads": [{"key": KEY,
"holes": [TERM, ...]}, ...]}`, whose keys are strings. It is no construct
of docs/NO_BUILTIN_SYNTAX.md: it is internal only, never sent to a glue,
and no glue spells it as a marker: what the
parser gets from an edge's post and its directive lines is never a marker
in any glue's language (docs/NO_BUILTIN_SYNTAX.md, Constructs). Its
arguments are

- the atom A, whose holes are the reads;
- one pair per key, `$o′ ← "k"`, binding the value a returned record
  holds at the key k to the name o after the step: the state variables of
  the edge's target in the order it declares them, then the sent fields
  of the event that name no state variable (Fields), in the order of the
  event; k is the name as the diagram writes it;
- the variables of the edge's `unchanged`, `copies` and `reads` hints
  (below), when it has any.

A composing tool renames the holes of A and the names of the pairs and
hints by substitution, never the keys, which are the glue's text: renamed
apart, `n` is still read from the key `"n"`. A tool writing a CSDF
writes an `@apply` back as its surface form: the atom A as the edge's
post and its hints as the edge's `CSDF-HINT-UNCHANGED`, `CSDF-HINT-COPIES`
and `CSDF-HINT-READS` lines, also when the `@apply` is nested in a
generated term, whose FORM argument is then the plain atom A. Every other
next-state term below is a construct, which a glue renders and recognises
as a marker (docs/NO_BUILTIN_SYNTAX.md, Markers); a programming-language
glue renders A inside the marker as an expression of its language, as it
renders the body of `exists`, and a natural-language glue encloses it in
`[| |]`. An author writes only the post. The constructs are accepted only in a CSDF carrying a
`' CSDF-POST-MODE` directive, which every tool writes in its output in
either mode; elsewhere they are refused. An author chooses the mode by
the option and writes neither the directive nor the constructs, so an
author has one spelling, and whether a file holds the constructs is told
by a directive (P12).

**A channel's input function.** An input function is declared per
channel by a directive line of the `CSDF-OBSERVE` family, an atom of the
glue's language reading holes, and the positions of the received fields
it gives:

```
' CSDF-INPUTS start = Jobs($n); 1, 2
idle --> busy : start?job?prio ; ${prio} > 0 ; Begin($n, $job, $prio)
```

```
inputs_line = inputs_marker channel *(HTAB / SP) "=" *(HTAB / SP) atom *(HTAB / SP) ";" *(HTAB / SP) position *(*(HTAB / SP) "," *(HTAB / SP) position) *(HTAB / SP) LF
position = %x31-39 *DIGIT
inputs_marker = *(HTAB / SP) "'" *(HTAB / SP) "CSDF-INPUTS" 1*(HTAB / SP)
```

with `atom` that of the clause grammar of docs/SYNTAX.md, holding no `;`
outside a hole. A channel declaration (`channel start : Job.Prio`) gives
its fields types but no names, and two edges of one channel may name a
field differently, so the directive points at fields by position in the
event, from 1. `CSDF-INPUTS c = G; p₁, …, pₖ` says that on every edge of
the diagram whose event is on channel c, the received fields at
positions p₁ … pₖ, in that order, are among the valuations the atom G
returns from the state before the step. G reads exactly its holes, each a
state variable of the source of every edge on c; it reads no field. An
edge that should allow fewer says so in its guard, which still filters.
The line is matched as `observe_line` is. Refused, naming the line: a
channel no edge of the diagram carries (planned, S5a: or hides, Hidden
events keep their origin); a position that is not a received field on
every edge of the channel (planned, S5a: of the edge's origin when the
edge hides c); a position listed twice;
two lines for one channel; a hole that is not a state variable of the
source of every edge on c, or is primed or bound. It is allowed in both
post modes.

The parser attaches the declaration to every edge of the diagram on c as
the guard conjunct `@inputs(G, f₁, …, fₖ)`, fᵢ the edge's name of the
field at position pᵢ, its meaning (Input functions). As with `@apply`, an
author writes the directive, never the construct, which is refused
outside a CSDF carrying `CSDF-POST-MODE` (above); a composing tool writes
the `@inputs` construct into the guards of the CSDF it outputs and reads
it back. The tools read the holes of G and the fields as free names (P2)
and rename them like any name (P3), as a renaming apart, a field
renaming of a sync, hiding and promotion do (Next-state terms); they
never read the rest of G. Composition conjoins the guards, so a
synchronised step may carry `@inputs` of both sides on one field; the two
are then joined on it (Input functions). A hidden field leaves its
`@inputs`: the field is then a value the `tau` chooses from G's
valuations (planned, S5a: a field the step binds through the edge's
origin, Hidden events keep their origin). `@inputs` and `apply` are the tools' own forms, not
predicates of a glue, and are not among the builtins to be deprecated,
as `@at` is not.

The lines `inputs_line`, `unchanged_line`, `copies_line` and `reads_line` join
`observe_line` in the `trivia` rule of docs/SYNTAX.md, which is the
grammar of record.

**`unchanged` and `copies`.** Hints are directive lines bound to the
edge right after them, as `CSDF-LINT-DISABLE` is
(docs/NO_BUILTIN_SYNTAX.md, Lint suppression):

```
' CSDF-HINT-UNCHANGED total, last
' CSDF-HINT-COPIES last ← count, prev ← current
busy --> idle : finish!result ; true ; Finish($total, $last, $count, $current, $result)
```

```
unchanged_line = unchanged_marker var *(*(HTAB / SP) "," *(HTAB / SP) var) *(HTAB / SP) LF
unchanged_marker = *(HTAB / SP) "'" *(HTAB / SP) "CSDF-HINT-UNCHANGED" 1*(HTAB / SP)
copies_line = copies_marker copy *(*(HTAB / SP) "," *(HTAB / SP) copy) *(HTAB / SP) LF
copies_marker = *(HTAB / SP) "'" *(HTAB / SP) "CSDF-HINT-COPIES" 1*(HTAB / SP)
copy = var *(HTAB / SP) ("←" / "<-") *(HTAB / SP) var
```

A third hint declares, per key of the records the post returns, the holes
its value depends on:

```
' CSDF-HINT-READS a: $x, b: $y $z
```

```
reads_line = reads_marker dep *(*(HTAB / SP) "," *(HTAB / SP) dep) *(HTAB / SP) LF
reads_marker = *(HTAB / SP) "'" *(HTAB / SP) "CSDF-HINT-READS" 1*(HTAB / SP)
dep = var *(HTAB / SP) ":" [*(HTAB / SP) hole *(1*(HTAB / SP) hole)]
hole = "$" var
```

Tabs and spaces are optional around `,` and `:`, and at least one
separates two holes of one key. `a: $x` says that the value at the key a
depends on the hole `$x` and on no other hole; `a:` that it depends on
none. A key it does not name
depends on every hole. A composition orders the evaluation of
next-state functions by these declarations, field by field (Composition
in next-state-func mode). In a directive a hole is spelled `$x`, as in a clause of CSDF, whatever
the glue's own spelling. `CSDF-HINT-READS` names holes because it says
what a key depends on, which is a hole of the post, a state variable or
a received field; `CSDF-HINT-UNCHANGED` and `CSDF-HINT-COPIES` name state
variables because they say what the state after the step holds. Refused,
naming the line: a key that is not a key of the edge's records, a key named twice, a name that is not a hole
of the post.

`CSDF-HINT-UNCHANGED x, y` says that every state the edge's post returns
holds x and y as they were before the step; `CSDF-HINT-COPIES x ← y`
that every state it returns holds as x the value y had before the step.
They name state variables. They and `CSDF-HINT-READS` are hints, for
optimisation (POR and the cone of influence, Q1 below) and for the order
of a composition, checked on every call, not assumptions: calls breaking one
stop the check with the violation (At run time).
`CSDF-UNCHANGED` and `CSDF-COPIES` are refused, the error naming the hint
directive to write. `<-` is `←`, as `->>` is `⇸`. The lines are matched
as `observe_line` is: a marker followed by a tab or a space, outside an
ignore region, and only tabs and spaces separate. A hint line sits, alone
or in a run of consecutive directive lines of these kinds and of
`CSDF-LINT-DISABLE`, immediately before an edge, and applies to that edge
alone. Refused, naming the line: a run not followed by an edge; a
variable named twice as unchanged or as a copy target of one edge, a
copy source naming a variable again being allowed (`x ← y, z ← y`, and a
swap `x ← y, y ← x`); a hole named twice for one key of
`CSDF-HINT-READS`; an unchanged variable or a copy target x that is not
a state variable of both the edge's source and its target; a copy source
y that is not a state variable of the edge's source; a hinted variable,
x or y, that the edge's post does not read as a hole `$x`; a variable
both unchanged and a copy target; a hint on an edge with no
post, which is the identity already; a hint line in a diagram whose posts
are predicates, which have no `@apply` to hold it. The parser moves the hints into the
`@apply` it elaborates, and a composing tool keeps them there, renamed
with the term's names, writing them out only as the directive lines of
the edge whose post holds the term (Its internal form). A hint is
thus a property of one term.

### Next-state functions

A **next-state function** is a post that is a function from the values
its holes read before the step to the list of complete states after it:

    T : h ↦ [r₁, r₂, …]

- h is the valuation of the post's holes: state variables of the process
  whose post it is (the diagram, or the local diagram for a promoted
  family, below) and received fields of the event. A variable or field
  the post holds no hole for is not given to it.
- Each rᵢ is a **record** keyed by name, such as the Python dict
  `{'n': 1, 'limit': 3}`: its keys are exactly every state variable of
  the edge's target state and every sent field of the event naming no
  state variable (Fields, below), each holding the value after the step.
  A key is the diagram's name written as a string literal of the glue's
  language, and keys are compared with the diagram's names after NFC
  normalisation. There
  are no positional outputs. A record lacking one of these keys, or
  holding another, is a precondition breach the checker stops at, naming
  the edge and the key, not a state dropped. Nothing is left
  out: a variable the step leaves alone is copied by the next-state function, and
  a variable meant to take any value of its type is enumerated by the
  next-state function over that type. A predicate post, from the major
  release of docs/NO_BUILTIN_SYNTAX.md, leaves a variable free only by the
  construct `any`.
- The list is finite. The empty list allows no successor: the step is not
  taken. A duplicate is one successor. A next-state function has no symbolic
  "any value of T": it enumerates, and an input function or a smaller sample of
  TYPES is the remedy for a large list.

Its meaning is exactly the set it returns:

    ⟦T⟧ = { ((x, f), (x′, s)) | the record of x′ and s ∈ T(h) }

with h the restriction of (x, f) to the post's holes, x′ the state after
the step and s the sent fields the record gives.

There is no frame rule: no tool adds a value the next-state function did not
return, and no variable ranges unless the next-state function enumerates it.

To enumerate a type, a glue offers a helper returning the values of a type
of TYPES, as the checker enumerates them today (its samples, where TYPES
gives a sample): `TypeValues("T")` for the Go glue and `type_values("T")` for the Python
glue. Today they live in csdf/bmc/spec and csdfbmc/values.py, reading a
table of the process; the target is a generated package (Go) or module
(Python) of types in an emitted model (docs/GLUE_COMMANDS.md, Emitted
models, where how the definitions reach it is an open question). It is a function of the glue's
language, usable inside next-state functions and input functions, not a builtin of
CSDF. TYPES stays the one source of the values of a type: the range of a
received field no input function gives, the range `TypeValues` returns, and the
samples of the invariant, lift, definition and symmetry tests. A
next-state function that leaves `z` free over `T` returns one state per value of
`TypeValues("T")`.

The helper reads the TYPES of the checks data the glue compiled, or, when
it evaluates over the protocol, today, as the `checks` request gives it
(open, docs/GLUE_COMMANDS.md, Emitted models). In
both glues it raises, as Python names the kinds:

| case | kind |
| --- | --- |
| a type TYPES has not | `KeyError` |
| an `on_demand_record`, whose values are not listed | `TypeError` |
| a call with no TYPES given, outside a walk | `ValueError` |

An author may move the body of a post into a function of the DEFS and
call it with the holes as arguments, for example in the Python glue, for
the post `Step($count, $limit, $delta)`,

```python
def Step(count, limit, delta):
    return [{'count': count + delta, 'limit': limit}]
```

and in the Go glue a function returning a list of records, with the
names of the Go glue's own helpers settled when it is implemented. No
builtin is needed to write one.

In a glue language with comprehensions, a post may build the list
directly as one. In the Python glue,

```
counting --> counting : inc ; $n < $limit ; [{'n': v, 'limit': $limit} for v in range($n, $limit)]
```

returns one state per value from n up to limit. In Go, or any
language without comprehensions, a post calls a function of the DEFS
that builds the list with a loop; the glues offer no helper for it
beyond the one enumerating a type.

### Next-state terms

A post in next-state-func mode is a **next-state function term**. The author writes
only the first, as the post of an edge; the others are
builtins the tools generate when they compose, as the builtins of
promotion are today, and an author never writes them. Each has one
meaning, a set of results, so a composed post has one reading (P12).

A result is a pair (x′, s): a valuation x′ of the state variables after
the step and a valuation s of the sent fields the term gives.

| Term | Written by | Inputs | Results |
|---|---|---|---|
| `@apply(A, $o₁′ ← "k₁", …, unchanged u₁, …, copies x₁ ← y₁, …, reads k₁: h₁ …, …)` | the parser, from an edge's post A, or the identity for an omitted post, with the edge's `CSDF-HINT-UNCHANGED`, `CSDF-HINT-COPIES` and `CSDF-HINT-READS`, left out when it has none | the values of A's holes before the step | per record A returns, oᵢ after the step bound to the value at the key kᵢ: the state variables, then the sent fields A gives; each result holds uᵢ′ = uᵢ and xᵢ′ = yᵢ, and a result breaking a declaration, or a record whose keys are not exactly k₁ … kₖ, is a precondition breach the checker stops at, not a result dropped |
| `@inputs(G, f₁, …, fₖ)` | the parser, from a `CSDF-INPUTS` line, as a guard conjunct; csdfpromote, from one of a global diagram | the values of G's holes before the step: state variables of the edge's source, or, promoted, m[k].v for each local variable v, reading the received field k, or, of a global diagram, the promoted diagram's state variables of the edge's source | true of a step when the valuation of f₁ … fₖ is among the lists G returns |
| `@join(T₁, T₂)` | csdfparallel, csdfpromote for a sync | the inputs of both, but a received field the other term gives | the pairs of a result of T₁ and a result of T₂ that agree, by the equality below, on every sent field both give; a field one gives and the other receives is the other's input, evaluated in the field-level order of Composition in next-state-func mode; a cycle of that order is refused; for input functions a composing tool writes no `@join`: it writes the conjunction of the `@inputs`, and csdfirbmc joins their valuations on the fields they share |
| `@hide(T | f)` | csdfhide (planned, S5a, S6: replaced by fields the step binds through the edge's origin, Hidden events keep their origin) | T's inputs but f | f given by T: T's results with f removed; f received by T: the union of T's results over every value of f's type; f neither given nor received by T, a sent field naming a state variable: T unchanged, the field leaving only the event, as the ∃ of hiding binds nothing the clauses read in predicate mode |
| `@promote(T | m, k, source, target)` | csdfpromote | the local state variables of instance k, read from m[k], by T's names, and T's other inputs | per result (x′, s) of T, the map m′ that is m with m′[k] := 〈target, x′〉, and s; the empty list when k ∉ dom m or m[k] is not at source |
| `@create(T | m, k, target)` | csdfpromote, for a creation edge | T's inputs, none of them local state | per result, m′ = m ∪ {k ↦ 〈target, x′〉}; the empty list when k ∈ dom m |
| `@remove(m, k, source)` | csdfpromote, for a deletion edge | none | the one result m′ = m ⩤ {k}; the empty list when k ∉ dom m or m[k] is not at source |

An `@inputs` on a field that `@hide` hides stays in the guard: the `tau`
takes a value of the field among the valuations G returns, and the guard
filters it as before.

Promotion writes no term of its own for an `@inputs` of a local edge: as
in every other term of a local guard, it substitutes m[k].v for each local
state variable v in the holes of G, so the function receives m[k]'s
local variables, and renames the fields f₁ … fₖ as the generated event
names them. That k ∉ dom m or m[k] is not at the edge's source makes the
step false is said by the `@at(m[k], s)` promotion conjoins to the guard.
An input whose term reads a received field, as m[k] reads k, is asked per
value of that field; an input function giving a field its own inputs
read is refused.

**A global input function.** The global diagram of a promotion may hold
`CSDF-INPUTS c = G; p₁, …, pₖ` lines too, with the grammar above. As a
constrain note conjoins its guard onto every generated edge of its event
(docs/PROMOTION.md), csdfpromote conjoins
`@inputs(G, f₁, …, fₖ)` onto every edge of the promoted
diagram on c, the edges generated from the local diagrams and the global
diagram's own hand-written edges alike. The holes of G are state
variables of the edge's source mode in the promoted diagram: the maps,
by name, and the mode's own variables; G receives each map whole, an
instance as its observation (below). The positions count the fields of
the promoted event, from 1: a generated event has the IDs of its targets
first, in the order the sync names them, or the ID of its instance for an
edge of a family alone, then the fields of the local events merged by
name, in order; a channel declaration gives them in the same order. A
position therefore names one field of the channel whichever local
diagram an edge comes from, though two local diagrams may name the field
differently, as the field of the promoted event is named. fᵢ is the
edge's name of the field at position pᵢ. The usual rules apply: refused,
naming the line, are two lines for one channel, a position listed twice,
a channel no edge of the promoted diagram carries, a position that is
not a received field of every edge on c, and, with exit 2, a field the
local edge of a target or of the instance sends, which is not an input
from the environment. A field a local input function gives too is given
by both, joined on it as two input functions of one step are; an input
function giving a field the inputs of another read, as a global one
giving k while a local one reads m[k], is refused by csdfirbmc as any such
pair is. G reads no field, so it is asked once per state before the step.

What a map holds and what reads it are those of predicate mode
(docs/PROMOTION.md, Expansion and Observations):

- In the flat expansion, the one the checker walks, m[k] is the instance
  record 〈s, x〉: its local state and the values of all its local
  variables, as `m' = m ⊕ {id ↦ 〈T〉}` writes it. `@promote` reads x from
  it and writes 〈target, x′〉 back, so a local next-state function sees every
  variable of its own instance and nothing of any other.
- A global term, a guard of a global edge, a sync clause, a constrain, or
  a controller's next-state function, reads an instance only through its
  observation obs(s, x) (docs/CLAUSE_DESIGN.md, Semantic ground, What each
  kind of operator must satisfy): the glue receives it as the instance of
  the fields its family observes, with its views (docs/GO_GLUE.md,
  Values), whether or not the post is a next-state function.
- k is the instance ID, a received field `?id` of the generated edge, as
  in predicate mode; a generated edge carries `id ∈ dom m` in its guard,
  and a creation `id ∉ dom m`. The terms repeat these conditions in their
  results, so `@create` has a result only for a fresh k, whatever the
  guard says.

`m` may be a path of maps, `M[j].m`, for a nested promotion. The names an
`@apply` or an `@inputs` binds, the holes of its atom, the names its
pairs bind after the step and the variables of its `unchanged` and
`copies` parts among them, are renamed by the tools like any free name
(O2, P3), so a renaming apart, a field renaming of a sync, hiding and the
local names promotion reads from m[k] are substitutions into these holes
and lists; the keys of the pairs and the text of the atom are never read. Every map other than the one
a `@promote`, `@create` or `@remove` writes, and every entry of it but k,
is a result as it was before the step: that is the meaning of the tracker
writing only m[k] (docs/CLAUSE_DESIGN.md, Semantic ground, What each kind
of operator must satisfy), not a frame rule applied to F. So is every
other state variable of the promoted diagram, the controller's own
variables among them: promotion is a constructor, ⟦promote(P, G)♯⟧ =SF
F_G(⟦P♯⟧) (docs/CLAUSE_DESIGN.md, What each kind of operator must
satisfy), and the controller synchronises on an instance's event without
a transition of its own there, so its state is unchanged; anything else
would add behaviour not in F_G. A generated edge's post is the one term,
never a conjunction with `@eq` of what it keeps: a conjunction is not a
next-state term.

The source and target are the local states of the edge promoted, which
the term carries as arguments since promotion makes a self-loop of the
mode: they are an output of composition, not something the parser gets
from a post, so the term is written as the glue's marker with them
(docs/NO_BUILTIN_SYNTAX.md, Constructs). T is written as its plain atom
A, its holes the local names (`$n`, not `${m[k].n}`), which the term binds
to the entry's variables; a local variable named like a state variable of
the global diagram is refused, naming both, since inside the term the one
name would read two things (a field received under a local variable's
name is refused already, and one sent under it is that variable). Read
back, the keys A returns are those of the `@apply` it was: the variables
of the target in the order the family's `<<family>>` block declares them,
then the sent fields of the event naming none of them; no marker records
them. An omitted local post is the identity on the target's variables,
written as the term with its last argument, the body, left out
(`Promote(m, k, s, t)`, `Create(m, k, t)`).

The global start edge's post, in next-state-func mode, is the
controller's next-state function only, returning the controller's own
variables (Promotion, Controller); that every map starts empty is the
meaning of F_G, every instance starting at S₀ (docs/CLAUSE_DESIGN.md),
and is not written. A start edge omitting its post is refused when the
start mode holds a controller variable, and allowed when it holds none.
A hand-written edge's next-state function likewise returns the
controller's variables alone, the maps as they were.

### Values and their equality

Values are those of protocol 3 and keep their kinds
(docs/CLAUSE_DESIGN.md, Literals). Two values are **equal** when they are
of one kind and equal in it: `1`, `true` and `1.0` are three values; two
tuples are equal when they are of one length and equal position by
position; two sets, or two maps, are equal when they hold equal elements,
or equal keys with equal entries, whatever their order; two instances are
equal when they are at one local state with equal observed fields. This
is the equality of csdf/bmc/value and of csdfbmc.values, the one `@eq`
already means. Every join below, and the dropping of duplicates, uses it.

### Composition in next-state-func mode

- **Guard and next-state function.** The guard filters: a step from (x, f) is
  taken to x′ when the guard holds of (x, f) and x′ ∈ T(x, f). The guard
  reads values before the step only.
- **Parallel composition.** The two sides' variables are named apart
  (docs/CLAUSE_DESIGN.md, P3), so a synchronised step pairs a state after
  the step of each side. Its successors are the natural join of the two
  lists on the fields both sides give, by the equality above: a pair is
  kept when they agree on every shared sent field. A field one side sends
  and the other receives is an input of the receiving side's next-state function,
  given the sender's value; the receiver is then called per value the
  sender returns.
- **Order of evaluation.** Each next-state function stays one function.
  The tool orders evaluation field by field: the value at a key depends
  on the holes its `CSDF-HINT-READS` declares, or on every hole when
  undeclared, and a received field's hole on the key giving it. In a
  swap, P sending a and receiving b, Q sending b and receiving a, with
  `a: x` on P's edge and `b: y` on Q's, neither a nor b depends on the
  other, so the swap is taken: the tool evaluates each function with the
  other's field taken from the other's result, in that order. A
  declaration is checked on the calls the checker makes: two calls whose
  declared holes agree but whose values at the key differ prove it wrong,
  and the check stops with the violation, naming the edge and the hint. A cycle of fields, a key of P
  depending on a key of Q that depends on it, is refused with exit 2,
  naming the chain of edges, keys and fields. Predicate posts are solved
  jointly and have no such restriction; it is inherent to evaluating
  functions in an order, not an inconsistency between the modes.
- **Hiding.** A hidden field that a side sends is projected out of the
  join's result; one that is received ranges over its type, as the ∃ of
  hiding does in predicate mode. Planned (S5a, S6): both are kept as
  fields the step binds through the edge's origin (Hidden events keep
  their origin).

Conjunction of two next-state functions on one edge of one process does not
arise: an edge has one post. Within one process the only conjunction is
guard and next-state function, a filter.

### Promotion

csdfpromote stays language-neutral: it never parses glue code. With a
next-state function each of its tasks is a change of the inputs and outputs the
tools handle:

- **Local view in, local state out.** A local next-state function is a function of
  its holes, the local diagram's variables and the event's fields, and returns
  complete local states. Promoted, the tools read the holes of a local
  variable from instance id's
  entry m[id], pass the instance's ID when the post holds its hole,
  and write each returned local state into m′[id]. The tracker writes only
  m[id] on that instance's step (docs/CLAUSE_DESIGN.md, the tracker), so
  every other entry is the tracker's, not the next-state function's, and no frame
  rule is involved.
- **Creation.** A creation edge's next-state function receives no local state (S₀
  holds none) and returns complete initial states; the tools insert
  m′[id].
- **Removal.** The post of a deletion is dropped, as today; the tools
  remove m′[id].
- **Control state.** `@at` is the tools' own: the position of the instance
  in P. A next-state function never reads or writes it; a guard reads views with
  the glue's `at`, as now.
- **Observation.** A global guard reads what the tracker holds, the
  observation obs(s, v), computed by the tools from the local state.
- **Internal events.** A local `tau` edge receives no ID, so no
  term says which entry its next-state function writes; csdfpromote
  refuses it in next-state-func mode, naming the edge, and promotes it in
  predicate mode. Planned (S5b): the promoted edge keeps the instance as
  the origin `Hidden {Channel: "tau", Map: m, Fields: [?k]}`, k bound by
  the step, and csdfpromote writes `@promote` for it as for a visible
  edge (Hidden events keep their origin).
- **Sync.** Each local next-state function is called on its own instance; their
  results are joined on the fields they share, as in parallel composition.
- **Controller.** A hand-written global edge's next-state function returns
  complete states of the controller's own variables; the maps are not the
  controller's to write (docs/CLAUSE_DESIGN.md, Semantic ground, What
  each kind of operator must satisfy: a controller cannot write an
  instance), so it is not given them to return.
- **Nesting.** A promoted diagram promoted again is addressed by a path of
  IDs, `M[j].m[k]`; the tools pass and write back the entry at the path.

### Fields

- A **received** field (`c?x`) is an input only, read by its hole `$x`. A
  record holding a key for it is a precondition breach (Next-state
  functions).
- A **sent** field (`c!y`) whose y is a state variable sends the value y
  has before the step, the state the guard reads, as in predicate mode,
  where csdfirbmc sends a state variable's value before the step
  (csdfbmc/explore.py: `c!y` sends a state variable before the step or a
  field the step binds). A next-state function may
  instead give a sent field's value as an output, beside the state; that
  field is then determined by the next-state function (Q5). A sent field is given
  one way or the other, never both: a sent field naming no state variable
  is a key of every record the function returns, and one naming a state
  variable is not, its key being that of the variable, the value after
  the step.

### Hidden events keep their origin

Status: decided (2026-12-10), not implemented (S5a–S5c of Order of
implementation). Today csdfhide, through `core.Hide`, writes a hidden
edge as a plain `tau`: the channel, the sent fields and the received
fields no clause reads are dropped, and a received field a clause reads
survives only as the bound name of an ∃, so a step has no field to bind
and a livelock report cannot say which channel a `tau` came from. A
promoted local `tau` loses its instance the same way.

- **The edge, not the event.** A hidden event stays `tau` with no fields,
  its label `tau`. The edge gains an origin, `Hidden {Channel, Map,
  Fields}`: the channel c it hid, the map m a promoted local `tau` moved
  an instance of (empty otherwise), and c's fields as the edge named
  them, direction kept, received and sent alike. In every semantics the
  edge is τ: it never synchronises, its source is unstable, and it is in
  no refusal and no trace. Every tool testing for `tau` reads the event,
  so none changes but those reading the origin: typing, hiding,
  promotion, input functions, the livelock reports, the reader, the
  writer and the diagram JSON.
- **Fields bound by the step.** A hidden received field is bound by the
  step, as a received field of the event is, not by ∃: the edge stands
  for the steps τ with values v of its fields such that the guard holds
  of v, each taken to a state the post allows of v. Labelled τ, that is
  the transition relation of the ∃ of hiding today, so the meaning is
  unchanged; the text csdfhide writes changes, the guard and the post
  keeping `$x` free, bound by the origin. A hidden field is typed by c's
  `channel` declaration, which the hidden diagram keeps. In
  next-state-func mode a hidden received field is an input of the edge's
  next-state function, as an unhidden one is, and a hidden sent field a
  next-state function gives is kept in the origin, not projected out
  (Composition in next-state-func mode, Hiding, and `@hide` in Next-state
  terms, change accordingly at S6).
- **Sent fields kept.** A sent field stays in the origin, so the origin
  is the whole event c?x!y that was hidden.
- **Edge identity.** Two `tau` edges that differ only in their origins
  are distinct edges: `Alike`, `Dedup` and the refusal of two edges alike
  (#535) compare the origin, so a `tau` hidden from c and one hidden from
  d, or a hidden one and a hand-written one, stay two edges.
- **Promotion.** A promoted local `tau` of the map m, its instance k,
  gets the origin `Hidden {Channel: "tau", Map: m, Fields: [?k]}`: τ.k.(o,o′)
  of docs/CLAUSE_DESIGN.md (Semantic ground), with k bound by the step,
  not by ∃. csdfpromote then writes `@promote(T | m, k, source, target)`
  as for a visible edge and no longer refuses a local `tau` in
  next-state-func mode (Promotion, Internal events). A local `tau` that
  creates an instance is promoted too: the step chooses k among the keys
  not in m, an internal choice ⊓ k ∉ dom m, as hiding a visible creation
  edge gives; a cycle of such edges diverges, which the livelock checks
  report with each edge's origin.
- **Nesting.** An origin keeps the origin of what it hid as a chain,
  outermost first: a local edge hiding c, promoted from m, has the origin
  τ from m, k, whose inner origin is c with its fields. Every field of a
  chain is bound by the step and named apart from the others and from
  the state variables.
- **Hand-written `tau`.** A `tau` with no origin carries no field, as
  today. An author may write an origin by hand: it is text, as every
  datum of a diagram is, and the edge stays τ.
- **Input functions.** `CSDF-INPUTS c = G; p…` applies also to an edge
  whose origin hides c, its positions indexing the origin's fields, so an
  input function survives hiding and needs no marker after S7 (Input
  functions). The refusal of a channel no edge carries becomes a channel
  no edge carries or hides.
- **Livelock.** csdflivelockfree and the livelock counterexample of
  obligationir name, on each τ edge of the cycle, its origin, e.g.
  `tau (hidden start?job?prio)`, with where the edge was drawn. The
  trace and refusal reports never name it.

**The CSDF line.** The origin is a directive line bound to the edge right
after it, as a hint line is, in the run of directive lines before an edge
(Hints bound to an edge):

```
' CSDF-HIDDEN start?job?prio
s1 --> s2 : tau ; ${prio} > 0 ; Run($job)

' CSDF-HIDDEN workers tau?id
' CSDF-HIDDEN finish!result
idle --> idle : tau
```

```
hidden_line = hidden_marker [map 1*(HTAB / SP)] event *(HTAB / SP) LF
hidden_marker = *(HTAB / SP) "'" *(HTAB / SP) "CSDF-HIDDEN" 1*(HTAB / SP)
map = name
```

`event` is the event rule of docs/SYNTAX.md. A map is written with the
event `tau?k`, k the instance's ID, the one place `tau` carries a field;
an event on another channel is written with no map. Two or more lines
before one edge are a chain, outermost first. The line is matched as
`observe_line` is. Refused, naming the line: a run holding the line not
followed by a `tau` edge; a map with a channel other than `tau`, or
`tau` without a map or with other than one received field; a map that
is not a state variable of the diagram; a channel with no `channel`
declaration of that arity, unless it carries no fields; a field named
twice in a chain, or named as a state variable. The PlantUML label stays
`tau`, and the line is a PlantUML comment, so the diagram is drawn as
before and stays a PlantUML subset. The diagram JSON writes the origin as
`"hidden": {"channel": "c", "map": "", "fields": [{"dir": "?", "name":
"x"}, …], "inner": {…}}` on the edge, left out when there is none, its
`label` and `channel` staying `"tau"`.

**Local edges and annotations.** The other edge data that a written CSDF
loses get directive lines of their own. Each local edge a promoted edge is
made of (`Edge.LocalEdges`, today `Edge.Moves`) is a line before the edge,
in their order:

```
' CSDF-LOCAL-EDGE workers#3 idle->busy
' CSDF-LOCAL-EDGE printers#0#1 ready->ready create
idle --> idle : JOB?id?pid
```

```
local_edge_line = local_edge_marker map "#" index ["#" index] 1*(HTAB / SP) stateID *(HTAB / SP) ("→" / "->") *(HTAB / SP) stateID [1*(HTAB / SP) ("create" / "remove")] *(HTAB / SP) LF
local_edge_marker = *(HTAB / SP) "'" *(HTAB / SP) "CSDF-LOCAL-EDGE" 1*(HTAB / SP)
index = "0" / %x31-39 *DIGIT
```

The first index is the local edge's index among the local diagram's
edges; the second, part of the edge's address and written when not 0,
how many local edges before it go between the same two states; `->` is
`→`, as `<-` is `←`; `create` and `remove` a creation and a
deletion, no word an instance that stays. A diagram's annotation for one
pass (`Diagram.Annotations`) is one line, its value compact JSON on that
line, a pass at most once:

```
' CSDF-ANNOTATION csdfirpor {"independent":{…}}
```

```
annotation_line = *(HTAB / SP) "'" *(HTAB / SP) "CSDF-ANNOTATION" 1*(HTAB / SP) name 1*(HTAB / SP) 1*unicode_char LF ; the JSON value, spaces in its strings included
```

The diagram JSON gains `local_edges` on the edge. Where an edge was drawn
(`Edge.Drawn`) gets no line: it is where the CSDF is written, and for a
composed diagram it follows from its local edges. That it is derivable in every
case is to be verified during implementation (S5c); a case where it is
not is brought back as a decision.

`hidden_line`, `local_edge_line` and `annotation_line` join the `trivia` rule
of docs/SYNTAX.md when implemented.

### What the optimisations need

The optimisations must never change a result. Their information comes
from one of three sources:

1. **The guards**, which stay predicates: their free names are what they
   read (P2), as today.
2. **A pass of the glue's compiler**, not yet given: deferred until a
   measured model needs it, with the `analysis` request. It runs over the next-state function's code, as an
   optimising compiler's analyses: the Go glue derives which of its holes a
   next-state function reads, which variables it returns unchanged on every path, and which
   it returns as a copy of another. The result is part of the compiled
   code and joins the key of the compile cache, as a lift does
   (docs/GLUE_CAPABILITIES.md, The Go glue).
3. **Hints of the author**, `unchanged`, `copies` and `reads` bound to an edge,
   checked by
   the checker on every call it makes: an output differing from what was
   declared stops the check with the violation.

A next-state function **writes** a variable when some returned state holds a value
of it different from the one before the step; W is the set of variables it
may write. W is never read off the next-state function's interface, since it
returns every variable: until the pass exists it is the complement of the variables found or
declared unchanged. Without a pass or a declaration, W is every variable,
which is sound and only reduces less. A global term reading a whole map
takes the whole map as read, so its step depends on every instance; a
finer signature is added only if a measured model needs it.

| Information | Used by | Source | Soundness |
|---|---|---|---|
| Q1 reads of a step | POR, cone of influence | the guard's free names, and the next-state function's holes, narrowed by the pass | the holes are all it is given; the pass is a proof over the code |
| Q1 writes W | POR, cone of influence | the pass, or `unchanged` hinted on the edge; otherwise every variable | a declaration is checked on every call; the fallback is conservative |
| Q1 at entry granularity | POR, an instance moving alone | promotion: a local next-state function is given m[id] only and its result is written to m′[id] | by construction |
| Q1 copies (`x′` is `y`) | cone of influence (the copy exception) | the pass, or `copies` declared | a declaration is checked on every call; without one y stays in the cone |
| Q2 invariance under permutation of IDs | symmetry | the `symmetric` request of protocol 3 for the next-state function; for Go, a compile pass refusing ID literals, orderings of IDs, sorting and min/max over them, as csdfbmc.formal does for Python | see below |
| Q3 the maps a step depends on | restriction | as Q1 reads: the maps the holes read | as Q1 |
| Q4 the types of values | bounded checking | the declared types of the variables and fields, a record's value by its key | see below |
| Q5 determined values | computing instead of enumerating | every value a next-state function returns is determined | by definition |
| Q6 reads of each conjunct of a guard | pruning early | the guard's free names | as today |

Partial-order reduction needs the reads of the guards as well as the
next-state function's, since a guard decides whether the step is enabled: an edge
moves an instance alone only when its guard and its next-state function read and
write no more than that instance and the fields it receives.

**Types (Q4).** Every value a next-state function returns must be of its
variable's or field's type. A value outside the type is a precondition
breach, and the checker stops with an error naming the edge, the
next-state function and the value, rather than dropping the state: dropping would
hide a fault of the next-state function as a step not taken.

**Symmetry (Q2).** Declaring a type SYMMETRIC while a next-state function tells two
of its IDs apart breaches the precondition, and the result is then
implementation-defined. The checker refuses the declaration where the
`symmetric` answer or the compile pass shows a next-state function telling IDs
apart, and otherwise tests it when it starts, by renaming sample inputs and
comparing the outputs renamed; that test catches what it can and is no
proof.

These follow the README precondition: a next-state function is pure and raises
nothing; a breach has an implementation-defined result, and the checks
above catch what they can. Reading an entry a map does not have, or a field
an instance does not observe at its state, is no error, as in a clause
(docs/CLAUSE_DESIGN.md, Missing): the next-state function returns the empty list
for that input, so the step is not taken, as a clause reading it is
false.

### Protocol

A next-state function is asked with one optional request of protocol 3, answered
by a glue whose hello supports it. `post` is the post's atom, as protocol
3 gives an atom (`{"text", "holes", "primed"}`), `Begin($n, $job)` in
`idle --> busy : start?job ; true ; Begin($n, $job)`, in either form alike:

```
{"op": "transform", "post": ATOM, "values": [[VALUE, ...], ...]}
-> {"results": [[{KEY: VALUE, ...}, ...], ...]}
```

`values` gives, per call, the values of the atom's holes in the order of
its `holes`. A result is, per call, the list of records the post returns,
each a JSON object from its keys to their values after the step (Next-state
functions). csdfglue-go answers it, compiling each next-state function
when first asked of it (docs/GO_GLUE.md, Next-state functions); the Go
walk compiles them in process and makes no request. A request for the result of a glue's pass (`analysis`) is deferred until
a measured model needs it; until then the hints and the guards' free
names are what the optimisations read.

### Proofs

The meaning stays a set of pairs of valuations. For proofs a next-state function is
declared as a function to sets of states, and the post as membership:

| Target | Declaration | The post |
|---|---|---|
| Isabelle | `consts T :: "val ⇒ … ⇒ (string ⇀ val) set"` | `[''k₁'' ↦ o₁′, …, ''kₖ'' ↦ oₖ′] ∈ T h₁ … hₘ` |
| Lean | `opaque T : Val → … → Set (String → Option Val)` | `(record [("k₁", o₁′), …, ("kₖ", oₖ′)]) ∈ T h₁ … hₘ` |

The result is a set of partial maps, `(string ⇀ val) set`: not a list,
whose order and duplicates mean nothing, and not a ValDict, whose list
form has no unique representation of one map.

h₁ … hₘ are the values the post's holes read, in the order of its holes,
and the record maps each key of the `@apply` to the value after the step
it binds. T is the function the post's atom denotes, named as an
environment function is (docs/CLAUSE_DESIGN.md: the atom's text with each
hole replaced by its position), so every post is a constant,
however it is written.

`define` gives T's body; the set may be infinite, which provers handle,
while the checker sees the finite list the glue returns. The differential
test (docs/GLUE_CAPABILITIES.md, Differential test) evaluates the post on
the same samples before the step through each evaluable
representation's glue, Isabelle by its code generator (`value`) and Lean
by `#eval`, and compares the results; a prover with no evaluator would
need code extraction. The other
next-state terms are defined in the skeleton as sets built from these:
`@join` as the pairs whose second components agree on the shared sent
fields, `sᵢ = tⱼ`, `@hide` by projection or by a union over the type,
`@promote`, `@create` and `@remove` by the map builtins already defined
there (@update, @frame).


Input functions
---------------

Measured on a large model, almost all of the checker's work is
enumerating the values of received fields over their types and filtering
them by the guards; enumerating posts is under 1%. Next-state functions do not
touch that cost; input functions do.

An **input function** is a glue function of an edge from the state before the
step to the list of valuations of some of the edge's received fields:

    G : x ↦ [f₁, f₂, …]

- An input function may be given only for a received field no other process
  sends: an input from the environment. A field another process sends
  takes the sender's value, and the receiver's guard filters it;
  restricting it would block a sync and report a deadlock that does not
  exist. Whether another process sends a field is known only after
  composition, so the rule is checked there: a composing tool, and the
  checker on the model it walks, refuse an `@inputs` on a field another
  side sends with exit 2, naming the channel, the field and the function.
- The guard still filters: a step is taken for a valuation G returns for
  which the guard holds. What G returns is part of the model's meaning,
  not an optimisation: returning fewer valuations than the guard allows is
  an abstraction the author chooses, as the samples of TYPES are.
- A received field no input function gives ranges over its type of TYPES, as
  today; the valuations of an input function and those ranges are combined by
  product.
- Two input functions of one step, from two sides of a composition or two
  instances of a sync, are joined on the fields both give, with the
  equality above.
- Its meaning is a guard: the edge's guard conjoined with "f is among
  G(x)". A prover receives it as membership in a set, as a next-state function.
- A value outside its field's type is a precondition breach, as for Q4.
- An input function is part of the guard side, so it is allowed in both
  post modes.
- The checker does not test that an input function returns every
  valuation the guard allows: returning fewer is the author's abstraction,
  not a fault.
- It is asked with an optional request of protocol 3 of its own,
  `{"op": "inputs", "atom": ATOM, "values": [[VALUE, ...], ...]}` →
  `{"results": [[[VALUE, ...], ...], ...]}`: per state before the step,
  the values of the atom's holes in the order of its `holes`, the
  valuations of the fields it gives, in the order the line lists their
  positions. The Go glue compiles it in process.


Consequences
------------

- **Existing diagrams.** Next-state-func mode is the default, so a
  diagram in predicate posts says `' CSDF-POST-MODE predicate`: a change
  of the default for every existing diagram, in the current major
  release. `csdflint -rewrite` writes the directive into a diagram that
  has none, and the examples and testdata are migrated in step S1.
  Predicate posts keep their meaning exactly. A diagram is read in the
  mode its directive, or the option of a tool having one, gives, and in
  next-state-func mode when neither gives one; no tool guesses the mode
  from the posts, and none reads a post in a mode it was not given. A
  diagram in predicate posts and with no directive is thus read as
  next-state functions; the remedy is to write
  `' CSDF-POST-MODE predicate`, which `csdflint -rewrite` does, or to give
  the option. Every tool writing a CSDF records the resolved mode, so its
  output carries the line.
- **Older tools.** An older tool skips the directive as a comment, so it
  reads a migrated predicate diagram as before, and reads a
  next-state-func diagram wrongly: a break of forward compatibility.
- **No mixing.** A diagram is all predicate posts or all next-state
  function posts, its mode resolved by the rule of docs/DIRECTIVES.md; two
  operands recording different modes are refused.
- **Version.** The default mode is a major change (Existing diagrams);
  the break of forward compatibility (Older tools) lands in the same
  major release. A `CSDF-INPUTS` line over holes, in place of a
  function given every state variable in declaration order, changes the
  meaning of every existing line: a major change, in the current major
  release. `@eq` and `@in` are deprecated as an author's spelling first;
  the builtins the tools generate remain. Deprecating is a warning, a
  minor release; removing is a major one.
- **Field cycles.** A composition refuses a cycle among the fields of
  next-state functions (Composition in next-state-func mode). Predicate
  mode has no such restriction.
- **Order of implementation.** Each step a stacked pull request, its
  increments each a failing test first:
  - S0. The `apply` term in the internal form; the `apply` marker
    removed from every glue, since `apply` has a surface form.
  - S1. Lowering and the IR accept the mode, its default `next-state-func`;
    an omitted post is the identity, whose variables csdfrepl, csdfrepld
    and csdfreplweb's page list on the Kept row of the edge as csdfdecorate
    does (animation.DisplayOf, docs/NO_BUILTIN_SYNTAX.md, Display);
    `csdflint -rewrite` writes
    `CSDF-POST-MODE predicate`, and the examples and testdata migrated;
    README.md (the premise that only csdflint reads a next-state-func
    diagram) and docs/SYNTAX.md (the `post_mode` node, written by a tool
    only) updated.
  - S2. csdfpromote.
  - S3. `transform` in csdfglue-go.
  - S4. The Go walk, driver and emit evaluate `apply`.
  - S5. Hints bound to an edge, `reads` among them.
  - S5a. Hidden events keep their origin (major; the diagram JSON
    version after 7, PR #622): `Edge.Hidden` in csdf/core, typed by the
    hidden channel's declaration and compared by `Alike`, `Dedup` and
    the refusal of two edges alike; the `CSDF-HIDDEN` line read by
    csdf/coreio and written by every tool writing a CSDF; `hidden` in the
    diagram JSON; csdfhide and the HIDE node of csdfcompplantuml binding
    hidden fields by the step, sent ones kept, in place of ∃ (a change
    of their output); csdfparallel and the INTERFACE_PARALLEL node
    keeping origins, renamed apart; `CSDF-INPUTS` matching an edge that
    hides its channel; csdflivelockfree and the obligationir livelock
    counterexample naming each τ edge's origin.
  - S5b. csdfpromote keeping a promoted local `tau`'s instance as its
    origin, a chain when the local edge has one, in both modes, and
    promoting a local `tau` in next-state-func mode; docs/PROMOTION.md's
    existential instance, the refusal of Internal events and the refusal
    of a local creation edge on `tau` replaced.
  - S5c. `CSDF-LOCAL-EDGE` per local edge and `CSDF-ANNOTATION` per
    pass read and written, `local_edges` in the diagram JSON in the same
    version as S5a, the Go types `Move` and `MoveKind` renamed
    `LocalEdge` and `LocalEdgeKind`, csdfpromote, csdftwin and the
    animator reading local edges from a written CSDF; `Edge.Drawn`'s derivability verified.
  - S6. csdfparallel, csdfhide and sync, with the field-level order.
    Open: writing the hints of two edges' `@apply` as the directive lines
    of one composed edge may give two `CSDF-HINT-READS` of one key.
  - S7. `CSDF-INPUTS` over holes (major); the `inputs` marker dropped
    without loss for a hidden channel, its line matching the edges that
    hide it (S5a).
  - S8. csdfirbmc in Python.
  - S9. The lint without a glue.
  - S10. Isabelle and Lean.
- **Lift.** Lifting atoms to builtins is paused: input functions take over
  its purpose for received fields, and a next-state function needs no lift
  to be determined.
- **Tools.** Each tool gains the mode; csdfirbmc and the Go walk call
  next-state functions and join; POR, cone and symmetry read the guards' free names
  and the declarations (the pass when it is given). csdfpromote passes and writes back
  entries and reads no glue code.
- **Proof skeletons.** Next-state functions become function constants to sets; the
  rest of the skeleton is unchanged.
- **Cost for authors.** A next-state function copies every variable it leaves
  alone, and enumerates every variable it leaves free, by functions of the
  DEFS and loops.


Precondition
------------

A next-state function and an input function are under the README
precondition as a clause and an atom are: pure, raising nothing, and
meaning only what they return for their inputs. Using them in a way that
breaks the semantics is a breach of that precondition, with an
implementation-defined result, and is the author's responsibility. Such
uses include:

- telling the IDs of a SYMMETRIC type apart, for example through an
  instance's ID passed to a local next-state function, by ordering,
  comparing with a literal or sorting; where no check catches it, the
  result is implementation-defined;
- reading or writing anything but the inputs given, so that a local
  next-state function depends on other instances or on the global state
  and breaks the separation of a local diagram from its promotion;
- an impure function: one reading time, randomness, I/O or global state,
  or writing anything;
- returning a value outside its variable's or field's type;
- an `unchanged`, `copies` or `reads` declaration the function does not keep.

The tools check only what they cheaply can (Lint) and never forbid a use
by design: a check that finds nothing is no proof that the precondition
holds.


Lint
----

A lint is in three layers, by who can see the fault.

### csdflint, without a glue

Language-neutral, reading the diagrams and the names only:

- an input function on a field another process sends in the composed
  model (the diagrams given together, or a CSDF a composing tool wrote),
  reported as the composing tool refuses it (Input functions);
- mixed modes: two diagrams, or a diagram and the option, recording
  different post modes; a post in next-state-func mode holding a primed
  or bound hole, or a start edge's post holding a hole; an internal form (`@inputs`, `@join`, …)
  in a file carrying no `' CSDF-POST-MODE` directive (Grammar);
- the names against the diagram: `CSDF-HINT-UNCHANGED` and `CSDF-HINT-COPIES`
  naming a variable, unchanged or a copy target, that is not a state
  variable of both ends of their edge, a copy source that is not one of
  its source, or a variable that the edge's post does not read as a hole,
  or not followed by an edge; an edge with no post whose target holds a variable its source
  does not;
  `CSDF-INPUTS` naming a channel no edge carries or a position that is
  not a received field on an edge of the channel.

### csdflint, the rules of today

csdflint reads a diagram recording next-state-func mode, and each of its
rules judges a post as a next-state function:

- `post-leaves-variable-free`: a function returns states, each a value
  of every variable, so it leaves none free; an edge, the start edge
  included, whose target has state variables and that has no post is an
  ERROR; with the identity of an omitted post (Grammar), only such an
  edge whose target holds a variable its source does not, and such a
  start edge, remain one;
- `atom-not-in-language`: the guards are asked by `lint`, and each
  post by `lint_function` (Delegated to the glue) of a glue answering it;
- `function-language-unchecked`: given a glue answering `lint` but not
  `lint_function`, a HINT once per file at its first next-state post,
  of no edge, saying the posts are not checked, as
  `atom-language-unchecked` says of every atom of a glue answering no
  `lint`;
- `symmetric-unjudged`: given `-checks`, the walk does not read a
  next-state post, so the declaration of `SYMMETRIC` is not judged, a
  WARN of the whole declaration, as it is when no glue gives the values
  of the types (`checks`);
- `syntax-error`, `self-transition-repeatable` and `unused-lint-disable`
  do not read posts.

### Delegated to the glue

A glue says whether it reads a next-state post by the optional request
`lint_function`, listed in hello's `supports`
(docs/GLUE_CAPABILITIES.md):

```
{"op": "lint_function", "atom": ATOM, "role": "post"}
-> {"ok": true} or {"ok": false, "why": MESSAGE}
```

It is `lint` for a function: the same fields, a role naming what the atom
is, and the same answer. A role of its own is not added to `lint`, since
a glue of today refuses a role it does not know, and csdflint then stops
asking it. The role `inputs`, for the atom of a `CSDF-INPUTS` line, joins
`post` with S7. A glue checks that the atom is an expression of its
language reading only holes, names of its language and names of its
DEFS, as `lint` does of a guard, and refuses an atom with a primed hole,
since a next-state function reads the values before the step and returns
those after it. It checks in this order, so that every glue gives one
answer of an atom failing more than one: the role, then the primed holes,
then the atom as `lint` checks it. One answer is its kind (`ok`, a
refusal with `why`, or an `error`), and the `why` refusing a primed hole,
which every glue spells alike; the `why` of an atom it does not read is
its language's, and the text of an `error`, of a malformed request such
as an atom without `primed`, the glue's own. Whether it returns states is
a check of types, left to the run-time checks below until the type a next-state
function returns is fixed in each language (S0, S4), and for Lean until
the glue elaborates. Every glue answering `lint` answers it.

### At run time

What only values show, the checker checks on the calls it makes and
stops with the violation:

- a value outside its type (Types);
- a returned record lacking a key or holding another (Next-state
  functions);
- a returned state breaking an `unchanged`, `copies` or `reads` declaration;
- a function telling IDs apart, tested by renaming sample inputs when
  the check starts (Symmetry); a sample is no proof.
