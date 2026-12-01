Post transformers
=================

Status: proposed. This is a design record; nothing here is implemented.
The section "Received-field generators" is a proposal pending the
maintainer's decision; the rest records decisions taken.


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

- **predicate mode**, the default: every post is a predicate, as today;
- **transformer mode**: every post is a transformer (below).

Guards are predicates in both modes.

The mode is chosen by a command-line option of every tool that reads or
writes clauses (csdfparallel, csdfpromote, csdfhide, csdfbmc, the Go
walk, the obligation generators), `-post-mode predicate|transformer`, and
recorded in the CSDF a tool produces as a directive line,
`' CSDF-POST-MODE transformer`. A tool reading a CSDF whose recorded mode
differs from its option, or two operands of a composition recording
different modes, refuses with exit 2, naming both. A CSDF recording no mode
is in predicate mode, so every existing diagram stays as it is. Recording
the mode makes it part of the representation (P12): a composing tool and
the checker cannot read one post in two ways.

### Transformers

A **transformer** is a post that is a function from the state before the
step to the list of complete states after it:

    T : (x, f) ↦ [x′₁, x′₂, …]

- x is the valuation of every state variable of the process whose post it
  is: the diagram, or the local diagram for a promoted family (below);
  f is the valuation of the event's received fields.
- Each x′ᵢ is a valuation of every state variable of that process, and of
  the sent fields the transformer gives (Fields, below). Nothing is left
  out: a variable the step leaves alone is copied by the transformer, and
  a variable meant to take any value of its type is enumerated by the
  transformer over that type.
- The list is finite. The empty list allows no successor: the step is not
  taken. A duplicate is one successor.

Its meaning is exactly the set it returns:

    ⟦T⟧ = { ((x, f), x′) | x′ ∈ T(x, f) }

There is no frame rule: no tool adds a value the transformer did not
return, and no variable ranges unless the transformer enumerates it.

To enumerate a type, a glue offers a helper returning the values of a type
of TYPES, as the checker enumerates them today (its samples, where TYPES
gives a sample): `TypeValues("T")` in csdf/bmc/spec for the Go glue, and
`type_values("T")` in the Python glue. A transformer that leaves `z` free
over `T` returns one state per value of `TypeValues("T")`.

An author writes a transformer as one glue function per edge, for example
in the Go glue

```go
func Step(s State, f Fields) []State {
	t := s.Copy()
	t.Set("count", Add(s.Get("count"), f.Get("delta")))
	return []State{t}
}
```

with the names of the Go glue's own helpers settled when it is
implemented. No builtin is needed to write one.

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

### Composition in transformer mode

- **Guard and transformer.** The guard filters: a step from (x, f) is
  taken to x′ when the guard holds of (x, f) and x′ ∈ T(x, f). The guard
  reads values before the step only.
- **Parallel composition.** The two sides' variables are named apart
  (docs/CLAUSE_DESIGN.md, P3), so a synchronised step pairs a state after
  the step of each side. Its successors are the natural join of the two
  lists on the fields both sides give, by the equality above: a pair is
  kept when they agree on every shared sent field. A field one side sends
  and the other receives is an input of the receiving side's transformer,
  given the sender's value; the receiver is then called per value the
  sender returns.
- **Hiding.** A hidden field that a side sends is projected out of the
  join's result; one that is received ranges over its type, as the ∃ of
  hiding does in predicate mode.

Conjunction of two transformers on one edge of one process does not
arise: an edge has one post. Within one process the only conjunction is
guard and transformer, a filter.

### Promotion

csdfpromote stays language-neutral: it never parses glue code. With a
transformer each of its tasks is a change of the inputs and outputs the
tools handle:

- **Local view in, local state out.** A local transformer is a function of
  the local diagram's variables and the event's fields, and returns
  complete local states. Promoted, the tools call it on instance id's
  entry m[id], pass the instance's ID when the transformer asks for it,
  and write each returned local state into m′[id]. The tracker writes only
  m[id] on that instance's step (docs/CLAUSE_DESIGN.md, the tracker), so
  every other entry is the tracker's, not the transformer's, and no frame
  rule is involved.
- **Creation.** A creation edge's transformer receives no local state (S₀
  holds none) and returns complete initial states; the tools insert
  m′[id].
- **Removal.** The post of a deletion is dropped, as today; the tools
  remove m′[id].
- **Control state.** `@at` is the tools' own: the position of the instance
  in P. A transformer never reads or writes it; a guard reads views with
  the glue's `at`, as now.
- **Observation.** A global guard reads what the tracker holds, the
  observation obs(s, v), computed by the tools from the local state.
- **Sync.** Each local transformer is called on its own instance; their
  results are joined on the fields they share, as in parallel composition.
- **Controller.** A hand-written global edge's transformer returns
  complete states of the controller's own variables; the maps are not the
  controller's to write (docs/CLAUSE_DESIGN.md), so it is not given them
  to return.
- **Nesting.** A promoted diagram promoted again is addressed by a path of
  IDs, `M[j].m[k]`; the tools pass and write back the entry at the path.

### Fields

- A **received** field (`c?x`) is an input only. A transformer returning a
  value for it is refused.
- A **sent** field (`c!y`) whose y is a state variable sends the value y
  has before the step, the state the guard reads. A transformer may
  instead give a sent field's value as an output, beside the state; that
  field is then determined by the transformer (Q5). A sent field is given
  one way or the other, never both: a transformer giving a field that
  names a state variable is refused.

### What the optimisations need

The optimisations must never change a result. Their information comes
from one of three sources:

1. **The guards**, which stay predicates: their free names are what they
   read (P2), as today.
2. **A pass of the glue's compiler** over the transformer's code, as an
   optimising compiler's analyses: the Go glue derives which variables a
   transformer reads, which it returns unchanged on every path, and which
   it returns as a copy of another. The result is part of the compiled
   code and joins the key of the compile cache, as a lift does
   (docs/GLUE_CAPABILITIES.md, The Go glue).
3. **Declarations of the author**, `unchanged` and `copies`, checked by
   the checker on every call it makes: an output differing from what was
   declared stops the check with the violation.

A transformer **writes** a variable when some returned state holds a value
of it different from the one before the step; W is the set of variables it
may write. W is never read off the transformer's interface, since it
returns every variable: it is the complement of the variables found or
declared unchanged. Without a pass or a declaration, W is every variable,
which is sound and only reduces less.

| Information | Used by | Source | Soundness |
|---|---|---|---|
| Q1 reads of a step | POR, cone of influence | the guard's free names, and the transformer's reads from the pass; without a pass every variable | the pass is a proof over the code; the fallback is conservative |
| Q1 writes W | POR, cone of influence | the pass, or `unchanged` declared | a declaration is checked on every call |
| Q1 at entry granularity | POR, an instance moving alone | promotion: a local transformer is given m[id] only and its result is written to m′[id] | by construction |
| Q1 copies (`x′` is `y`) | cone of influence (the copy exception) | the pass, or `copies` declared | a declaration is checked on every call; without one y stays in the cone |
| Q2 invariance under permutation of IDs | symmetry | the `symmetric` request of protocol 3 for the transformer; for Go, a compile pass refusing ID literals, orderings of IDs, sorting and min/max over them, as csdfbmc.formal does for Python | see below |
| Q3 the maps a step depends on | restriction | as Q1 reads | as Q1 |
| Q4 the types of values | bounded checking | the declared types of the variables and fields | see below |
| Q5 determined values | computing instead of enumerating | every value a transformer returns is determined | by definition |
| Q6 reads of each conjunct of a guard | pruning early | the guard's free names | as today |

Partial-order reduction needs the reads of the guards as well as the
transformer's, since a guard decides whether the step is enabled: an edge
moves an instance alone only when its guard and its transformer read and
write no more than that instance and the fields it receives.

**Types (Q4).** Every value a transformer returns must be of its
variable's or field's type. A value outside the type is a precondition
breach, and the checker stops with an error naming the edge, the
transformer and the value, rather than dropping the state: dropping would
hide a fault of the transformer as a step not taken.

**Symmetry (Q2).** Declaring a type SYMMETRIC while a transformer tells two
of its IDs apart breaches the precondition, and the result is then
implementation-defined. The checker refuses the declaration where the
`symmetric` answer or the compile pass shows a transformer telling IDs
apart, and otherwise tests it when it starts, by renaming sample inputs and
comparing the outputs renamed; that test catches what it can and is no
proof.

These follow the README precondition: a transformer is pure and raises
nothing; a breach has an implementation-defined result, and the checks
above catch what they can.

### Protocol

A transformer is asked with one optional request of protocol 3, answered
by a glue whose hello supports it:

```
{"op": "transform", "edge": NAME, "values": [[VALUE, ...], ...]}
-> {"results": [[[VALUE, ...], ...], ...]}
```

`values` gives, per call, the state variables of the process in the order
of its declaration, then the received fields of the event in order. A
result is, per call, the list of complete states after the step, each
the state variables in that order, then the sent fields the transformer
gives in order. The Go glue compiles transformers in process and makes no
request (docs/GO_GLUE.md, Compilation). An optional request
`{"op": "analysis", "edge": NAME}` → `{"reads": [INDEX, ...],
"unchanged": [INDEX, ...], "copies": [[INDEX, INDEX], ...]}` gives the
result of the glue's pass; the Go glue answers it at compile time.

### Proofs

The meaning stays a set of pairs of valuations. For proofs a transformer is
declared as a function to sets of states, and the post as membership:

| Target | Declaration | The post |
|---|---|---|
| Isabelle | `consts T :: "val ⇒ … ⇒ val list set"` | `[x₁′, …, xₙ′] ∈ T x₁ … xₙ f₁ … fₖ` |
| Lean | `opaque T : Val → … → Set (List Val)` | `[x₁′, …, xₙ′] ∈ T x₁ … xₙ f₁ … fₖ` |

`define` gives T's body; the set may be infinite, which provers handle,
while the checker sees the finite list the glue returns. The agreement
test of definitions compares, per sample before the step, the list the
glue returns with the set the definition allows, cut to the samples of
TYPES (docs/GLUE_CAPABILITIES.md, Agreement with evaluation). Joins of a
composition are equalities of fields the tools write in the skeleton's
builtins.


Received-field generators
-------------------------

**Pending the maintainer's decision.** This section is a proposal only.

Measured on a large model, almost all of the checker's work is
enumerating the values of received fields over their types and filtering
them by the guards; enumerating posts is under 1%. Transformers do not
touch that cost.

A **generator** is a glue function of an edge from the state before the
step to the list of valuations of some of the edge's received fields:

    G : x ↦ [f₁, f₂, …]

- The guard still filters: a step is taken for a valuation G returns for
  which the guard holds. A generator narrows nothing the guard would allow
  only if it returns every such valuation; returning fewer is a
  restriction of the model, which the author states by writing it.
- A received field no generator gives ranges over its type of TYPES, as
  today; the valuations of a generator and those ranges are combined by
  product.
- Two generators of one step, from two sides of a composition or two
  instances of a sync, are joined on the fields both give, with the
  equality above; a field one side sends and the other generates is
  joined the same way.
- Its meaning is a guard: the edge's guard conjoined with "f is among
  G(x)". A prover receives it as membership in a set, as a transformer.
- A value outside its field's type is a precondition breach, as for Q4.

Questions to decide with it: whether a generator is allowed in predicate
mode too, being a guard; whether the checker tests on samples that a
generator returns every valuation the guard allows, to catch an accidental
restriction; and whether it is a separate request or a part of
`transform`.


Consequences
------------

- **Existing diagrams.** Unchanged: predicate mode is the default and a
  CSDF recording no mode is in it. Predicate posts keep their meaning
  exactly.
- **No mixing.** A model is all predicate posts or all transformer posts;
  a tool refuses a mismatch between its option and a recorded mode, or
  between operands.
- **Version.** The option, the directive and the requests are additions
  with a default that keeps every existing result: a minor release. An
  older tool ignores the directive as a comment and would read a
  transformer-mode CSDF wrongly, a break of forward compatibility, which is
  minor too. Deprecating the builtins as an author's spelling is a
  warning, a minor release; removing them is a major one.
- **Lift.** Lifting atoms to builtins is paused. A transformer needs no
  lift to be determined.
- **Tools.** Each tool gains the mode; csdfbmc and the Go walk call
  transformers and join; POR, cone and symmetry read the guards' free names
  and the pass or the declarations. csdfpromote passes and writes back
  entries and reads no glue code.
- **Proof skeletons.** Transformers become function constants to sets; the
  rest of the skeleton is unchanged.
- **Cost for authors.** A transformer copies every variable it leaves
  alone, and enumerates every variable it leaves free; the glue's helpers
  are to make both short.


Open questions
--------------

1. **Spelling.** How an edge names its transformer in the diagram, and how
   the declarations `unchanged` and `copies` are written
   (docs/SYNTAX.md).
2. **Global transformers reading many instances.** A guard or controller
   transformer reading a whole map makes the step depend on every
   instance; whether a finer signature is needed for POR.
3. **Large outputs.** A transformer enumerating a large type returns a
   large list; whether it may return a symbolic "any of type T" that the
   tools enumerate or leave to a prover.
4. **Missing values.** Whether a transformer reading an entry that is not
   there returns the empty list, as such a read makes a clause false, or
   breaches the precondition.
5. **Sent fields after the step.** This record fixes a sent field naming a
   state variable to its value before the step; whether predicate mode
   means the same by "the value y has at the step" is to be confirmed, so
   the two modes agree.
6. **Order of deprecation.** Which builtins go first, and whether an
   author still needs any of them once promotion writes its own.
