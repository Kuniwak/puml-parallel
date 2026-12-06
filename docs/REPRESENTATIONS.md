Representations
===============

Status: decided (2026-12-03; definitions of one representation,
2026-12-04); implemented: the syntax,
`csdf.ParseRepresentations`, the refusal by `csdf.Parse`, the syntax tree
of `csdfparse`, and `csdfswitch`. This is a design record.


Context
-------

Authors write a clause of an edge in more than one language: natural
language for the reader and the review, and the same clause in a formal
language a glue reads (Python, Go) or a prover reads (Isabelle, Lean).
Until now they did so in one of two ways:

- twin files: the same diagram written again but for its clauses, line for
  line, given to a tool by `-formal LANG=FILE` or `-prose LANG=FILE`. The
  files drift apart, and a reader sees one language at a time;
- PlantUML macros holding the clause in each language as an argument,
  expanded by a script of their own into a CSDF of one language. CSDF tools
  cannot read the macros, the script is outside these tools, and it found a
  clause's other languages by the clause's natural-language text, so that
  rewording a clause lost them.

Only guards and posts are written so. An event is a channel and the names
of its fields, the same in every language.


Decision
--------

### Declaring representations

A diagram declares the representations its clauses are written in, by
name and in order, with one directive:

```
' CSDF-REPRESENTATIONS ja python isabelle
```

The names are names (docs/SYNTAX.md), distinct, two at least; a
representation's name is the author's and has nothing to do with the
language a `CSDF-LANGUAGE` line records. The directive is matched as an
`observe_line` is, and may stand anywhere a directive may. A diagram
declaring none has one representation, as every diagram had before. A
second directive is refused as a second `CSDF-POST-MODE` is: `the
CSDF-REPRESENTATIONS at line M: … at line N already`.


### Segments

A label of an edge holds a segment for each representation, in the order
declared, separated by `\n`, the two characters `\` and `n`, which
PlantUML draws as a line break, so that the picture shows each
representation on a line of its own. The first segment is the label as
before; a later one leaves out the event, which every representation
shares, and starts with `;`:

```
' CSDF-REPRESENTATIONS ja python isabelle
s --> t : put?x ; x は上限未満 ; 在庫 は 1 増える \n ; x < limit ; [{'stock': stock + 1}] \n ; x < limit ; stock' = stock + 1
```

The start edge's label is its post alone and an end edge's its guard
alone, so their segments have nothing to tell apart and start with
nothing:

```
[*] --> s : 在庫 は 0 \n [{'stock': 0}] \n stock = 0
s --> [*] : 在庫 は 0 \n stock == 0 \n stock = 0
[*] --> s : \n [{'stock': 0}]
```

The last is a start edge with no post in its first representation.

In ABNF, with `separator = inlineTrivia "\n" inlineTrivia`:

```abnf
edgeDecl      = stateID inlineSeparator "-->" inlineSeparator stateID inlineTrivia ":" inlineTrivia event 0*1(inlineTrivia ";" inlineTrivia clauses) *(separator ";" inlineTrivia clauses) inlineTrivia LF
clauses       = guard 0*1(inlineTrivia ";" inlineTrivia post)
startEdgeDecl = "[*]" inlineSeparator "-->" inlineSeparator stateID 0*1(inlineTrivia ":" inlineSeparator post *(separator post)) inlineTrivia LF
endEdgeDecl   = stateID inlineSeparator "-->" inlineSeparator "[*]" 0*1(inlineTrivia ":" inlineSeparator guard *(separator guard)) inlineTrivia LF
```

An event, a guard and a post read up to `;`, `\n` or the end of the line,
so `textElement` holds no `\n`. `\\` is a backslash escaping nothing after
it, as before, so `\\n` is a backslash and an `n` and separates nothing: a
clause writes a Python string's line break so. A `\n` inside a block
comment is the comment's and separates nothing.

`\n` separates segments in every diagram. A label with a separator in a
diagram declaring no representations is refused, as is a label with more
segments than the diagram declares representations. A label may leave out
its last segments, not one before a segment it writes: the
representations it leaves out are missing on that edge. An edge with no
guard and no post in any representation writes no separator; an edge
*has clauses* when one of its segments holds a guard or a post. The first
segment of an edge may write its event alone, as `s --> t : e \n ; g`
does: the first representation has no clause on that edge, and the others
have theirs.


### Directives of notes

A `sync` and a `constrain` hold a segment per representation as an edge
does: a later one starts with `;` and holds a guard. An `assume` holds a
text per representation, as a start edge does its post:

```
note as c
  constrain RECEIVE?n ; n は正 \n ; n > 0
end note
note as a
  assume 止まる \n stops
end note
```

They are separated, refused and printed by `csdfswitch` as the labels
of edges are; a `sync` or a `constrain` with a guard missing `NAME`, and an
`assume` missing it, are refused, naming the directive.


### Conjuncts

A guard's conjuncts correspond, by position, to the conjuncts of the same
edge's, sync's or constrain's guard in another segment, and so do a post's: the guards of an
edge's segments have as many conjuncts each, or the diagram is refused,
naming the edge and the two representations. Posts are held to it among
the representations whose post mode is `predicate`; a post of a
representation whose post mode is `next-state-func` is one function, whose
conjuncts are not the clause's. The position, not the text, keys a
conjunct, so rewording one representation keeps the others its own. A
segment left out, or a clause written empty, is not counted. A clause an
author writes empty, as `e ; ;` or the start edge's `: \n post` does, is
written: it holds in that representation, and `csdfswitch` prints it, not
refuses it; a segment left out is missing.

A clause's conjuncts are those the glue of its representation's language
reads: the operands of the `and` at the top of the form the glue lifts of
the clause's text, whole, and one conjunct when it lifts no `and`. No tool
splits a clause's text. Each representation records its language by
`CSDF-LANGUAGE` (Directives of one representation); a representation
recording none, or whose language no glue given reads, is refused, naming
it. So a Go clause `$a > 0 && $b > 0` has two conjuncts and a Lean clause
`A ∧ B` two; a Japanese or English clause has two only when written
`[|…|] かつ [|…|]` or `[|…|] and [|…|]`, and an unbracketed `かつ` or
`and` is one conjunct.


### Directives of one representation

`CSDF-POST-MODE`, `CSDF-LANGUAGE`, `CSDF-INPUTS`, `CSDF-HINT-UNCHANGED` and
`CSDF-HINT-COPIES` say how one language reads the clauses, so in a diagram
declaring representations each names the representation it is of, after
its marker:

```
' CSDF-REPRESENTATIONS ja python
' CSDF-POST-MODE python next-state-func
' CSDF-LANGUAGE python python 2
' CSDF-HINT-UNCHANGED python stock
open --> open : restock ; ; …
```

A diagram declaring none writes them as before, naming none, and they are
its one representation's. In a diagram declaring representations, one of
these directives naming none, or naming a representation not declared, is
refused. A representation declares each at most once, as a diagram did,
but the hints, which it declares at most once per edge, on the lines
before the edge.


### csdfswitch

```
csdfswitch [-evaluator CMD]... -representation NAME FILE
```

prints the diagram in the representation `NAME` alone: a CSDF of one
representation, which declares none. It refuses a diagram whose segments'
conjuncts do not correspond (Conjuncts), counting them by the glue of each
representation's language: the Go glue's, read in-process, and the
`-evaluator` whose hello names the language, which may be repeated; two
glues of one language, go among them, are refused.

- Each label with clauses is printed as `event ; guard ; post` from the
  first segment's event and the segment of `NAME`, a start edge's as its
  post and an end edge's as its guard; the other segments are dropped,
  with the comments inside them.
- A directive of one representation naming `NAME` is printed without the
  name; one naming another representation, and the
  `CSDF-REPRESENTATIONS` line, are left blank.
- Every other line, comment and blank line is printed as written, so a
  line keeps its number; a label a block comment continues onto later
  lines is printed on as many lines, those it no longer needs left blank.

An edge with clauses missing `NAME` is refused, naming the edge: a clause
an author did not write is not taken to hold, and an author who means that
writes the clause that holds in that language. A `NAME` the diagram does
not declare is refused, and so is a diagram declaring none.


### Definitions of one representation

A diagram holds no definitions for the clauses of one representation: no
function its atoms call, and no meaning of a word its natural-language
clauses use. A definition a tool reads is given to the tool beside the
diagram, as it was before representations: a module given to a glue, as
the Python atoms of `examples/csdfirbmc/printer_retry_formal.puml` call
`waste`, which the module `examples/csdfirbmc/printer_retry_formal_checks.py`,
given to `csdfirbmc` by `--evaluator-module`, defines; or a theory a prover
reads. The representations of a diagram share all of it but their clauses
and their directives of one representation.


### The syntax tree

`csdfparse` prints the representations a diagram declares as a node
`representations` with its `names`, and each edge's clauses as
`segments`, a list of `{guard, post}` in the order written, in place of
its `guard` and `post`; a start edge's as a list of posts and an end
edge's as a list of guards. A directive of one representation, a node
`post_mode`, `language`, `inputs`, `unchanged` or `copies`, carries the
representation it names, `""` when it names none, and the column its body
starts at.
`csdfparse` reads the diagram alone and does not count conjuncts, which
only a glue reads.


### Other tools

`csdf.Parse` refuses a diagram declaring representations, its error naming
`csdfswitch -representation`; every tool reading a diagram reads it
through `csdf.Parse`, so every tool refuses it but `csdfparse` and
`csdfswitch`, which read it by a function of their own. A diagram the
tools read, compose and check has one representation; the meaning of a
diagram, `csdf.Diagram`, is unchanged.

So a pipeline of one language starts with `csdfswitch`, and twins are made
by it:

```
csdfswitch -evaluator csdfglue-ja -evaluator csdfglue-python -representation python diagram.puml > formal.puml
csdfswitch -evaluator csdfglue-ja -evaluator csdfglue-python -representation ja diagram.puml > prose.puml
csdfreplweb -prose ja=prose.puml -prose-evaluator ja=csdfglue-ja formal.puml
```


Consequences
------------

- `\n` in a label is a separator in every diagram, which a diagram of an
  earlier release may have written as text in a clause, and the syntax
  tree's edges change: a major release. A clause wraps in the picture by
  PlantUML's `skinparam wrapWidth`.
- Composing, hiding, promoting, sorting and laying out are done per
  representation, after `csdfswitch`; a diagram of several
  representations is not reformatted by the tools. No tool but
  `csdfparse` and `csdfswitch` knows of representations.
- That the representations of a clause mean the same is the author's to
  keep; no tool checks it.
- A pipeline of one language gives the definitions its clauses use to its
  tools beside the diagram `csdfswitch` prints.
