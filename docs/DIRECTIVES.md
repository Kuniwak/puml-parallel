Directives and their options
============================

Status: decided (2026-12-06). Being implemented by the shared resolver
of csdf/core, generalised from `core.ResolveLanguage`. This is a design
record.


Context
-------

Some directives of a CSDF have a command-line option saying the same
thing: `CSDF-LANGUAGE` and `-language`, `CSDF-POST-MODE` and
`-post-mode`. CONTRIBUTING.md puts Consistency first: every such pair
is resolved alike in every tool, by one function, not a rule per
directive or per tool.


Decision
--------

### The rule

| directive | option | the value |
|---|---|---|
| given | not given | the directive's |
| not given | given | the option's |
| not given | not given | the directive's default |
| given | given, equal | that value |
| given | given, different | refused, exit 2, naming both |

```
csdfparallel: left.csdf records post mode predicate, -post-mode is next-state-func
```

The defaults:

| directive | option | default |
|---|---|---|
| `CSDF-LANGUAGE` | `-language` | none: refused (#437) |
| `CSDF-POST-MODE` | `-post-mode predicate\|next-state-func` | `next-state-func` |

`CSDF-LANGUAGE` has no default: a diagram recording no language, read
with no glue given, is refused, naming `csdflint -rewrite`, which records
it. No language is implied (#437).

Two operands of a composition recording different values are refused
with exit 2, naming both. A tool writing a CSDF records the resolved
value as the directive, so its output carries the line.

A glue's language is not a third source: the language of the glue's
hello must equal the resolved language, or the tool refuses with exit 2,
naming both.

One diagram has one post mode. `-post-mode` applies to every
representation, and a representation's `CSDF-POST-MODE` differing from
another's is refused with exit 2, naming both.

A diagram with no `CSDF-POST-MODE` line and no `-post-mode` is read in
next-state-func mode; no tool guesses the mode from the posts
(docs/NEXT_STATE_FUNCTIONS.md, Consequences). A diagram in predicate
posts says so by `' CSDF-POST-MODE predicate`, which `csdflint -rewrite`
writes, or is given `-post-mode predicate`. In a diagram declaring
representations `csdflint -rewrite` writes `' CSDF-POST-MODE NAME MODE`
for each representation recording none (docs/REPRESENTATIONS.md, Other
tools).

### Diagrams of several representations

Each representation (docs/REPRESENTATIONS.md) records its own
directives, each resolved by the rule above; the post mode is one for
all (above). A tool acting on every
representation, csdflint, checks each with its own values, without
csdfswitch. A tool that can act on one only, csdfirbmc, csdfiremit, the
obligation tools and the Go driver, refuses a diagram of several
representations with exit 2, naming `csdfswitch -representation`, which
picks one first.


Consequences
------------

- A tool gains a directive's option by declaring it to the shared
  resolver; no tool resolves a directive by code of its own.
- The default post mode is `next-state-func`, so a diagram written in
  predicate posts says `' CSDF-POST-MODE predicate`. This is a change
  of the meaning of every existing diagram, in the current major
  release: `csdflint -rewrite` writes the directive into a diagram that
  has none, and the examples and testdata are migrated in the step that
  implements it (docs/NEXT_STATE_FUNCTIONS.md, Consequences).
