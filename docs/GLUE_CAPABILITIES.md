Glue capabilities
=================

A glue gives the meaning of the atoms of one clause language
(docs/CLAUSE_DESIGN.md, P8). A glue is partial: it plays one or more roles
and declares them, and the tools ask it only what its roles answer. The
tools translate the structure of a clause (∧, ∃, the builtins) themselves;
a glue handles atoms only, and a tool never parses an atom's text.

The requests below extend the evaluator protocol 3 (csdfbmc/protocol.py):
one JSON request per line, one JSON answer per line, ATOM and VALUE as
there, any request answerable with {"error": MESSAGE}.


Roles
-----

| Role | Answers | Glues |
|---|---|---|
| `evaluation` | `guard`, `post`, optionally `lift`, `term` | Python (the reference), Go |
| `display` | `display` | English, Japanese |
| `proof` | `define` | Isabelle, Lean |

A glue declares its roles in the answer to hello:

```
{"op": "hello", "protocol": 3}
-> {"language": NAME, "protocol": 3,
    "roles": ["evaluation", ...],
    "supports": [OP, ...]}
```

`roles` absent means `["evaluation"]`. `supports` lists the optional
requests the glue answers, as before. A tool needing a role the glue does
not declare refuses to start, naming the role.


Lifting atoms
-------------

An evaluation glue may lift an atom: tell the tools a form built of
builtins, smaller atoms and glue terms that is equivalent to it. A lifted
atom is transparent to the tools as far as its form goes; an atom not
lifted stays opaque, as an uninterpreted function of its arguments (P15).

### Requests

```
{"op": "lift", "atom": ATOM, "role": "guard" | "post"}
-> {"lifted": FORM} | {"lifted": null}
```

`null` means the glue keeps the atom opaque. A FORM is one of:

| FORM | Means |
|---|---|
| `{"and": [FORM, ...]}` | the conjunction of the forms |
| `{"eq": [TERM, TERM]}` | `@eq` of the two terms |
| `{"in": [TERM, TERM]}` | `@in` of the two terms |
| `{"atom": ATOM}` | a smaller atom of the same language, itself liftable |

A TERM is one of:

| TERM | Means |
|---|---|
| `{"arg": INDEX}` | the lifted atom's argument INDEX, primed as the atom says |
| `{"value": VALUE}` | a literal, kinds kept |
| `{"term": ATOM}` | a term of the glue's language over the atom's arguments |

The holes of every ATOM inside a FORM index the lifted atom's arguments.
The value of a `{"term": ATOM}` is asked with:

```
{"op": "term", "atom": ATOM, "values": [[VALUE, ...], ...]}
-> {"results": [VALUE, ...]}
```

A glue that answers `lift` with any `{"term": ...}` supports `term`.

### Soundness

A lift is sound when, for every list of values of the kinds of the atom's
arguments, the lifted form holds exactly when the atom holds; for a post
atom, it allows exactly the values after the step the atom allows. Values
are compared with their kinds: `1`, `true` and `1.0` are three values
(docs/CLAUSE_DESIGN.md, Literals), so a lift of `x == 1` to
`{"eq": [{"arg": 0}, {"value": 1}]}` is sound only where the glue's `==`
tells `1` from `1.0` and `true`. A `{"term": ATOM}` is pure, deterministic
and total on those values. The tools trust a lift; an unsound lift makes
the checker's answer wrong.

### Use by the checker

The checker reads a lifted form as the clause it spells:

- An `eq` of a primed argument and a TERM reading no primed argument
  determines that argument: the checker binds it to the term's value
  instead of enumerating its type.
- An `in` of a primed argument and such a TERM draws that argument from the
  term's value, a set or the keys of a map.
- Any other form, and every `{"atom": ...}` left in it, is evaluated as a
  guard after the determined arguments are bound.

A form without a determining `eq` or `in` changes no result and only lets
the tools read the atom's structure.


Displaying atoms
----------------

```
{"op": "display", "atom": ATOM, "role": "guard" | "post",
 "args": [TEXT, ...], "locale": LOCALE}
-> {"text": TEXT, "kind": "clause" | "noun"}
```

`args` are the texts the tool renders for the atom's arguments, in order;
the glue places them. `kind` tells the tool how the text joins its own
rendering of ∧, ∃ and the builtins: `clause` for a sentence, `noun` for a
noun phrase. The tool owns the connectives, so a display glue for one
locale renders every clause language's structure alike.


Proving with atoms
------------------

The obligation skeletons (csdf/obligationir/isabelle, csdf/obligationir/lean)
leave each atom, function and type as an uninterpreted constant under a
`TODO(csdf)` marker. A proof glue fills them:

```
{"op": "define", "target": "isabelle" | "lean",
 "entity": "atom" | "function" | "type",
 "atom": ATOM, "name": NAME, "params": [NAME, ...]}
-> {"definition": TEXT} | {"definition": null}
```

`name` is the constant the skeleton declares and `params` its parameters.
TEXT is the body in the target's syntax over `params`, of the skeleton's
`val` type; the tool writes it in place of the constant. `null` leaves the
constant uninterpreted.

### Agreement with evaluation

A definition is checked against the evaluation glue on sample values: for
each atom, the tool takes values of its arguments' kinds (the samples of
TYPES, docs/GO_GLUE.md), asks `guard` of the evaluation glue, and writes
`value` (Isabelle) or `#eval` (Lean) of the definition applied to the same
values; the two must agree on every sample. Agreement on samples is a test,
not a proof.


Versioning
----------

Every request here is optional and every hello field added has a default:
a glue answering none of them behaves as before, and a tool not sending
them works with any glue. The protocol stays 3, and the release adding them
is minor.


Open questions
--------------

- How the Go glue, compiled with the walk, offers lifts: by answering
  `lift` and `term` at compile time, or by the compiled walk using them
  directly.
- How a VALUE is written as a term of Isabelle's and Lean's `val` for the
  agreement test, and how that test handles a post atom.
- Whether a lift may use `@ne`, `@notin` or ∃ in a FORM.
