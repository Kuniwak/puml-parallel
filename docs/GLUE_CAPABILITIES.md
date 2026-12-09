Glue capabilities
=================

A glue gives the meaning of the atoms of one clause language
(docs/CLAUSE_DESIGN.md, P8). A glue is partial: it provides one or more
services and declares them, and the tools ask it only what it provides.
The tools fix the meaning of the structure of a clause (the constructs,
conjunction `and` among them) themselves; a glue spells and recognises the constructs
(docs/NO_BUILTIN_SYNTAX.md), and a tool never parses an atom's text.

The requests below extend the evaluator protocol 3 (csdfbmc/protocol.py):
one JSON request per line, one JSON answer per line, ATOM and VALUE as
there, any request answerable with {"error": MESSAGE}.


Services
--------

| Service | Requests | Example glues |
|---|---|---|
| `evaluation` | `guard`, `post`, optionally `lift`, `term` | Python (the reference), Go |
| `proof` | `define`, `defs` | Isabelle and Lean (`csdfglue-isabelle`, `csdfglue-lean`) |
| `rendering` | `render`, and `lift` of every marker | Python, Go; Japanese and English (natural language, no evaluation) |
| `emit` | `emit`, with `--aot LANG` of a glue of natural language (docs/COMPILED_MODEL.md) | Go, Python; Japanese and English |
| `build` | `build`, the default build of an emitted model (docs/COMPILED_MODEL.md) | Go, Python |

Transitional: `evaluation` is removed once Python's `emit` is compiled,
as then no tool asks a glue to evaluate (docs/COMPILED_MODEL.md,
Differential test). The glues of natural language evaluate no request,
but give a model through `emit`.

A glue declares the services it provides in the answer to hello:

```
{"op": "hello", "protocol": 3}
-> {"language": NAME, "protocol": 3,
    "provides": ["evaluation", ...],
    "markers": VERSION, "reads": [VERSION, ...],
    "supports": [OP, ...]}
```

`language` is the clause language whose atoms the glue reads, spelled in
lowercase: `"python"`, `"go"`, `"isabelle"`, `"lean"`; from the major
release a word matching `[a-z0-9][a-z0-9-]*`, which names the glue's
default command `csdfglue-LANG` (docs/GLUE_COMMANDS.md, Default glues).
`provides` absent means `["evaluation"]`. `markers` is the version of
the marker spellings a glue providing `rendering` renders, and `reads`
the versions it lifts, `markers` among them; both are required with
`rendering` and absent otherwise. `supports` lists the optional requests
the glue answers (csdfbmc/protocol.py). A tool needing a service the
glue does not provide refuses to start, naming the service.

Of the optional requests, `lint` (csdfbmc/protocol.py) says without
values whether an atom is of the glue's language in its role; csdflint
asks it of every atom when given a glue, and says the atoms are not
checked when the glue does not answer it:

| Glue | Answers `lint` | Checks | Not checked |
|---|---|---|---|
| csdfglue-python | yes | the pure subset, the shape of a post, and that every name is a hole, a builtin or a definition of its DEFS | |
| csdfglue-go | yes | a Go expression of the shapes its compiler reads, no primed hole in a guard | undefined names, since it does not compile |
| csdfglue-ja, csdfglue-en | yes | balanced atom brackets and no character standing for a hole | anything else: the text is natural language |
| csdfglue-lean | yes | that the atom parses as a term of Lean, its holes as identifiers, under the syntax its DEFS declares | names and types, since it does not elaborate the atom; syntax DEFS builds from a command lint skips, such as a parser defined by `def` |
| csdfglue-isabelle | no | | every atom (`atom-language-unchecked`) |

The field `role` of a request (`"guard"` or `"post"`) tells which kind of
atom the request is about, as in protocol 3.

`lint_function`, optional too, is `lint` of a next-state function
(docs/NEXT_STATE_FUNCTIONS.md, Delegated to the glue): csdflint asks it of
every post of a diagram in the post mode next-state-func, with the role
`"post"`, and every glue answering `lint` answers it, checking what it
checks of a guard and refusing an atom reading a value after the step,
in the order docs/NEXT_STATE_FUNCTIONS.md gives. Given a glue answering `lint` but not `lint_function`,
csdflint says the posts are not checked (`function-language-unchecked`).


Lifting atoms
-------------

Lifting is paused: no tool sends `lift`.

An evaluation glue may lift an atom: tell the tools a form built of
builtins, smaller atoms and glue terms that is equivalent to it. A lifted
atom is transparent to the tools as far as its form goes; an atom not
lifted stays opaque, as an uninterpreted function of its arguments (P15).

### Requests

```
{"op": "lift", "atom": ATOM, "role": "guard" | "post"}
-> {"lifted": FORM, "conjuncts": [ATOM, ...]} | {"lifted": null}
```

`null` means the glue keeps the atom opaque. `conjuncts` are the
top-level conjuncts of FORM, nested `and` flattened, in FORM's order,
each written in the glue's language as an ATOM over the lifted atom's
arguments; a FORM that is no `and` has one. They are what a display tool
shows (docs/NO_BUILTIN_SYNTAX.md, Display). Each, lifted again, must be
FORM's conjunct in its place; a tool checks it by a round trip and stops
with exit 2 when it fails (docs/NO_BUILTIN_SYNTAX.md, Soundness). A FORM is one of:

| FORM | Means |
|---|---|
| `{"and": [FORM, ...]}` | the conjunction of the forms |
| `{"eq": [TERM, TERM]}` | `@eq` of the two terms (docs/CLAUSE_DESIGN.md) |
| `{"in": [TERM, TERM]}` | `@in` of the two terms: membership in a set, or a key of a map |
| `{"ne": [TERM, TERM]}` | `@ne` of the two terms, only as a guard (below) |
| `{"notin": [TERM, TERM]}` | `@notin` of the two terms, only as a guard (below) |
| `{"atom": ATOM}` | a smaller atom of the same language, itself liftable |

`eq`, `in`, `ne` and `notin` mean exactly the builtins of their names and
compare values with their kinds (docs/CLAUSE_DESIGN.md, Literals). A FORM
has no ∃.

A TERM is one of:

| TERM | Means |
|---|---|
| `{"arg": INDEX}` | the lifted atom's argument INDEX |
| `{"value": VALUE}` | a literal, kinds kept |
| `{"term": ATOM}` | a term of the glue's language over the lifted atom's arguments |

An ATOM is that of protocol 3: `{"text", "holes", "primed"}`, `holes` the
argument each hole reads and `primed`, per argument, whether it is a value
after the step. `{"arg": INDEX}` is the lifted atom's argument INDEX,
primed exactly when the lifted atom's `primed[INDEX]` is true. An inner
ATOM, of a `{"atom": ...}` or of a `{"term": ...}`, ranges over the same
arguments: its `holes` are argument indices of the lifted atom, and its
`primed` equals the lifted atom's. The arguments an inner ATOM reads are
those its `holes` list; the tools never infer them from its text.

An inner ATOM that is a conjunct of an `{"and": ...}` means what it would
standing alone. Whether its text keeps the parentheses it is written in
differs per glue, its meaning the same: the Go and Python glues keep
those of a conjunct binding more loosely than their conjunction, as
`(a || b)`; the prover glues leave them out and put every atom of a
conjunction in parentheses when they render it.

The value of a `{"term": ATOM}` is asked with:

```
{"op": "term", "atom": ATOM, "values": [[VALUE, ...], ...]}
-> {"results": [VALUE, ...]}
```

`values` gives, per evaluation, the values of the lifted atom's
arguments by argument index, as `guard` does. A glue that answers `lift` with any `{"term": ...}`
supports `term`.

### Soundness

A lift is sound when, for every list of values of the kinds of the atom's
arguments:

- of a guard atom, the lifted form holds exactly when the atom holds;
- of a post atom, the set of values after the step, over all the atom's
  primed arguments, that the lifted form allows equals the set the atom
  allows, for every list of values before the step.

The lifted form of a post atom states every primed argument the atom
constrains; a primed argument that the form does not mention ranges over
its type, so it is left unconstrained only where the atom leaves it so.
`{"ne": ...}` and `{"notin": ...}` take part only as conditions: they
determine no argument, so a primed argument they mention is also stated by
an `eq` or `in` of the form. A `{"term": ATOM}` is pure, deterministic and
total on those values.

Values are compared with their kinds: `1`, `true` and `1.0` are three
values, so a lift of `x == 1` to `{"eq": [{"arg": 0}, {"value": 1}]}` is
sound only where the glue's `==` tells `1` from `1.0` and `true`.

### Checking a lift

A tool uses a lift only after testing it, when the checker starts, by the
comparison on the samples of TYPES the differential test makes (Proving
with atoms): for each lifted atom, it compares, per sample, the lifted form, evaluated by the tool with `term`
and `guard` for the atoms and terms left in it, with the original atom:

- of a guard atom, the truth of the form with `guard` of the atom;
- of a post atom, per list of values before the step, the set of values
  after the step the form allows with the set `post` of the atom gives.
  The values after the step are drawn from the samples of TYPES too, and
  the two sets are compared within that range: both are cut to the lists
  of sampled values of the primed arguments.

A lift that disagrees on any sample is disregarded, the atom stays opaque,
and the tool reports the atom and the sample. Agreement on samples is a
test, not a proof: a lift unsound outside the samples makes the checker's
answer wrong.

### Use by the checker

The checker reads a lifted form as the clause it spells:

- An `eq` of a primed argument and a TERM reading no primed argument
  determines that argument: the checker binds it to the term's value
  instead of enumerating its type.
- An `in` of a primed argument and such a TERM draws that argument from the
  term's value: the elements of a set or the keys of a map.
- Any other form, and every `{"atom": ...}` left in it, is evaluated as a
  guard after the determined arguments are bound.

A form without a determining `eq` or `in` changes no result and only lets
the tools read the atom's structure.

### The Go glue

The Go glue answers `lift` and `term` at compile time
(docs/GO_GLUE.md, Compilation): the compiler asks them of each atom, writes
the lifted form and a function per `{"term": ...}` into the generated
code, and the walk reads them from there, with no request at run time.
The answer depends only on the atom's text and role, so it is part of the
generated files and joins the key of the compile cache with them. The
compiled checker tests each lift when it starts (Checking a lift), with the
samples of the compiled checks module's TYPES. From the major release the
Go glue is the command csdfglue-go, which answers these requests over the
protocol, compiling and caching on its own (docs/GLUE_COMMANDS.md).


Rendering constructs
--------------------

A glue providing `rendering` spells the constructs as markers and lifts
them back (docs/NO_BUILTIN_SYNTAX.md, Requests):

```
{"op": "render", "form": FORM, "role": "guard" | "post", "primed": [BOOL, ...]}
-> {"atom": ATOM}
```

`primed` says, per argument of the form, whether it is a value after the
step; the glue copies it into the ATOM it answers, whose `text` and `holes`
it spells. A glue providing `rendering` answers `lift` of every atom whose
text is a marker, or a conjunction of markers and other atoms, and lists
`lift` in `supports`.


Proving with atoms
------------------

The tools are agnostic of how a CSDF was written: they accept any CSDF
whose atoms are valid in the language of the glue they are given. A proof
glue is a glue whose `language` is a prover's, Isabelle or Lean; it reads
atoms written in that language, as an evaluation glue reads atoms written
in its own.

The obligation skeletons (csdf/obligationir/isabelle, csdf/obligationir/lean)
declare each atom, function and type by its name and arity only, as an
uninterpreted constant under a `TODO(csdf)` marker, and define the type of
values (`val` in Isabelle, `Val` in Lean). A proof glue fills those
constants:

```
{"op": "define", "target": LANGUAGE,
 "atom": ATOM | "function": FUNCTION | "type": TYPE,
 "name": NAME, "params": [NAME, ...]}
-> {"definition": TEXT} | {"definition": null}
```

`target` is optional; when present it equals the glue's `language`. A
glue answers a request whose `target` differs with protocol 3's error
answer, `{"error": MESSAGE}`, never with `{"definition": null}`.

A request holds exactly one of `atom`, `function` and `type`, naming the
entity defined. FUNCTION is the function's text as written in the
diagram, the same FUNCTION as in `decide` and `apply`. `name` is the
constant the skeleton declares. `params` are names the tool gives to its
parameters, as many as its arity, each of the type of values. One atom
text is one constant however many clauses read it; when they disagree on
which of its arguments are after the step, no one ATOM says the atom, and
a tool given a proof glue refuses it, naming the atom, as it refuses one
read with two arities. TEXT is the
entity's own text with each hole replaced by the name in `params` of the
argument the hole reads; the glue checks the text is a term of its
language and returns it, and the tool writes the definition in place of
the declaration. For a constant `f` of arity n and result R:

| Language | Declaration | Definition |
|---|---|---|
| Isabelle | `consts f :: "val ⇒ … ⇒ R"` | `definition f :: "val ⇒ … ⇒ R" where "f p1 … pn ≡ TEXT"` |
| Lean | `opaque f : Val → … → R` | `def f (p1 … pn : Val) : R := TEXT` |

Per entity, R and TEXT are:

| Entity | R | TEXT |
|---|---|---|
| `atom` | `bool` (Isabelle), `Prop` (Lean) | a truth over the arguments, a post atom's primed ones included |
| `function` | `val` (Isabelle), `Val` (Lean) | a value over the arguments |
| `type` | `bool` (Isabelle), `Prop` (Lean) | a truth over one value, holding exactly of the type's members |

The skeleton defines a type from a body of TYPES when the tool gives it
one, which the tool does when an evaluation glue's checks module is given
alongside;
every other type constant is asked through `define`, which the bundled
proof glues answer with `null`.

A next-state function is declared as a function to sets of states, so its
TEXT is a set (docs/NEXT_STATE_FUNCTIONS.md, Proofs). `null` leaves the
constant uninterpreted. The skeleton defines no constant beyond these and
the builtins it already defines; it writes no lifted form of an atom
(Lifting atoms).

### The reference proof glue

`csdfglue-isabelle [DEFS]` and `csdfglue-lean [DEFS]` are the proof glues
of Isabelle and Lean (csdf/bmc/isabelleglue, a program of Isabelle/ML
reading atoms with Isabelle's own inner syntax, and csdf/bmc/leanglue, a
program of Lean reading atoms with Lean's own lexer), and
`csdfglue-isabelle-noprover [DEFS]` and `csdfglue-lean-noprover [DEFS]` the one that needs no prover
(csdf/bmc/proverglue, the reference both are tested against), each naming its prover as its
`language` in hello and providing `proof` and `rendering`. Each answers
`define` of an atom with the atom's text, each hole replaced by the name in
`params` of the argument it reads, so the atoms of the diagram are written
in the prover's language; of a function with its call, the function of
that name applied to `params`; and of a type with `null`. It answers
`defs` with DEFS verbatim, a theory or module of its own under its base
name, `{}` when it has none (none given,
docs/GLUE_COMMANDS.md, Definitions); the skeleton imports
it, and it imports the base theory of the value type and the builtins
(docs/GLUE_COMMANDS.md, Proof definitions). csdfglue-isabelle answers no `lint`,
though a marker it lifts has to parse as a term of Isabelle; csdfglue-lean answers `lint` by parsing an atom as a term of
Lean under the syntax DEFS declares, not of the modules it imports,
without elaborating it. To run none of the code of DEFS, it elaborates
only `syntax`, `notation`, `infix`, `infixl`, `infixr`, `prefix`,
`postfix`, `declare_syntax_cat`, `namespace`, `section`, `end` and
`open`, `open X in` one of them, and of `macro` and `elab` the syntax
their header declares, never their body; it skips every other command
and any carrying attributes, which may run code when added, and ignores
what elaborating a command says, such as a notation naming a definition
it skipped. An atom using syntax built from a command it skips, such as
a parser defined by `def`, does not parse. Neither checks
DEFS: the prover does when it reads the skeleton.

### Differential test

Transitional: docs/COMPILED_MODEL.md (Differential test) replaces the
comparison below, of a guard, a post, a function and a type by `guard`,
`post`, `apply` and TYPES of an evaluation glue against `value` and
`#eval`, by comparing two models: the program model a glue of a
programming language emits and the proof model the prover exports,
compared state by state. The mapping of values onto `val` below is kept;
a set, an instance and a map of keys other than strings, which have no
constructor of `val`, are refused. The test is `cmd/difftest` of the
program model's module, `--proof CMD` the command line of the proof
model answering the model protocol, with `--max-states`, `--jobs` and
`--env`.

A proof glue's definitions are tested against an evaluation glue on
sample values. The test takes two diagrams equal but for their clauses,
one with clauses in the evaluation glue's language and one in the proof
glue's, such as two representations csdfswitch prints, and pairs:

- guards and posts by edge, each clause whole, not conjunct by conjunct:
  representations need not have as many conjuncts
  (docs/REPRESENTATIONS.md, Clauses across representations);
- functions by name, each declared in both diagrams with the same arity,
  their texts free to differ;
- types by name;
- next-state posts by edge, as clauses are, each compared once per
  distinct atom however many edges hold it.

Equality is checked on the parsed diagram the checker reads (the JSON
model), ignoring the clauses only. Two diagrams are equal but for their
clauses when, after each guard and post is set aside:

- their structure is equal: the same states, transitions, events,
  variables and directives, in the same order;

The test refuses two diagrams that differ otherwise, naming the first
place where they differ, and refuses a function or type named in one
diagram and not the other, or a function whose arities differ, naming it.
Functions are equal when they have the same names and arities; their
order does not matter, since they are paired by name.

For each pair, the tool takes values of its arguments' kinds (the
samples of TYPES, docs/GO_GLUE.md), writes each as a term of `val` by a
fixed mapping of the tool from VALUE to the constructors the skeleton
defines, and compares, leaving natural-language representations out:

- of a guard, `guard` of the evaluation glue with `value` (Isabelle, by
  its code generator) or `#eval` (Lean) of the definition applied to the
  same values; a prover with no evaluator would need code extraction;
- of a post, per list of values before the step, the set `post` of
  the evaluation glue gives with the set of values after the step the
  definition allows;
- of a function, `apply` of the evaluation glue with `value` or `#eval`
  of the definition applied to the same values;
- of a type, membership by the evaluation glue's TYPES with the truth of
  the definition, on the type's own samples and on the samples of the
  other types as candidates for non-members;
- of a next-state function, per list of values before the step, the set
  of records the evaluation glue returns with the set of partial maps
  the definition gives (docs/NEXT_STATE_FUNCTIONS.md, Proofs).

The values after the step are drawn from the samples of TYPES too, and the
two sets are compared within that range. A sample the prover cannot
evaluate is skipped and reported, not an error. The two must agree on
every other sample. Agreement on samples is a test, not a proof.


Versioning
----------

Every request here but `defs` is optional and every hello field added
has a default: a glue answering none of them answers protocol 3
unchanged, and a tool not sending them works with any glue. The protocol
stays 3.

`defs` is required of every glue providing `proof`, and is not listed
in `supports`: an obligation tool given a proof glue asks it once before
writing anything, and refuses a glue that answers it with an error, exit
status 2. A proof glue answering `prelude` and not `defs` breaks, and a
DEFS with no header is not a theory, so `defs` lands in the major
release (docs/GLUE_COMMANDS.md, Proof definitions); the other requests
here land in minor releases.
