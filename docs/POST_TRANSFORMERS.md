Post transformers
=================

Status: proposed. This is a design record; nothing here is implemented.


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
Predicate posts stay supported. Guards stay predicates, written in the glue's
language: they only filter.

A post is the place where the builtins earn their keep. They tell the tools
which values after the step a post allows without enumerating a type
(Q5), and their free names give the information the optimisations need
(Q1–Q4). This record proposes how a post written as a glue function keeps
both.

One observation shapes the proposal. A post atom of protocol 3 is already
a function: `post` sends the values of its arguments before the step and
receives, per list, the lists of values of its primed arguments the atom
allows (csdfbmc/protocol.py). The Go glue's post atom
`In(Tup($x', $y'), e)` is a function from the arguments `e` reads to a list
of pairs (docs/GO_GLUE.md, Post atoms). What is missing is not the
mechanism but a shape an author can write without the builtins, a rule for
the variables a post does not write, a definition of how such posts
compose, and a way to keep the optimisations precise.


Decision
--------

### Transformers

A **transformer** is a post atom whose meaning is a function from the
values it reads to the list of values it writes:

    T : (r₁, …, rₘ) ↦ [(w₁′, …, wₙ′), …]

- Its **reads** R = {r₁, …, rₘ} are its unprimed arguments: state variables
  before the step, received fields, and paths into them (`${m[k]}`,
  `${m[k].f}`), as holes are today.
- Its **writes** W = {w₁, …, wₙ} are its primed arguments: state
  variables after the step and sent fields.
- It returns a finite list. The empty list allows no successor: the step is
  not taken, as an empty post is today. A duplicate in the list is one
  successor.

The tools pass a transformer only its reads and keep only its writes. What
a transformer reads and writes is thus its signature, enforced by
construction: a transformer cannot read a variable it is not given, nor
change one it does not return.

Its meaning, as every post's, is a set of pairs of valuations:

    ⟦T⟧ = { (x, x′) | (x′|W) ∈ T(x|R) }

with x|R the restriction of x to R. A transformer says nothing of the
variables outside W; the frame rule below says what they are.

An author writes a transformer as one atom of the glue's language whose
primed holes are on the left and whose body is any expression of the glue:
`Tup($x', $y') = Step($x, $amount)` for a single successor,
`Tup($x', $y') in Steps($x, $amount)` for several, spelt in each glue as
that glue spells a post atom today. No builtin is needed to write one.

### The frame rule

A variable of the state that no conjunct of a post writes keeps its value
when the post holds at least one transformer: the tools add `x′ = x` for
it, a fact they state without a clause language (P7). A post of predicates
only keeps today's rule, under which such a variable ranges over its type,
so no existing diagram changes meaning.

The frame is added to the post as a whole, after composition (below), never
to a transformer alone: two transformers writing different variables would
otherwise each freeze what the other writes.

### Composition

Composition and promotion conjoin posts (O1). With transformers and
predicates in one post, conjunction is defined on their meanings, sets of
pairs, and computed as follows.

- **Transformer ∧ predicate.** The predicate filters the transformer's
  list: (x, x′) is kept when x′|W ∈ T(x|R) and the predicate holds of x
  and x′. A predicate that writes a variable outside W (`@eq(z', 0)`)
  contributes that variable as today; one that only reads W after the step
  is a filter.
- **Transformer ∧ transformer.** The natural join of their outputs on the
  variables both write: for T₁ writing W₁ and T₂ writing W₂, a successor
  assigns W₁ ∪ W₂ so that its restriction to W₁ is in T₁(x|R₁) and its
  restriction to W₂ is in T₂(x|R₂). With W₁ ∩ W₂ = ∅ the join is the
  product; with a shared variable it keeps only the pairs that agree on
  it, which is what conjunction of the two relations means. A transformer
  that reads a primed variable another writes is refused: R holds only
  values before the step, so the order of evaluation never matters.
- The result is a transformer on W₁ ∪ W₂ whose reads are R₁ ∪ R₂, so the
  frame rule and the composition commute: framing after conjoining equals
  conjoining with the frame as a predicate.

Conjunction stays associative and commutative, with `true` as its unit
(P1), because each case is the intersection of the relations.

A sync merges fields by name (docs/CLAUSE_DESIGN.md, promotion): a field
sent by two moves is written by two transformers, and the join keeps the
values on which they agree, as two moves that send a field must send equal
values.

### Annotations for the optimisations

The optimisations must never change a result. Each piece of information
they need is given by one of three sources, in this order of preference:

1. **By construction**: the signature, which the tools enforce by what they
   pass and keep.
2. **Derived by the glue's compiler**: a pass over the glue code, as an
   optimising compiler's analyses, emitted with the compiled atom.
3. **Declared by the author and checked at run time**: a declaration the
   checker tests on every call it makes, or on samples at start.

A declaration that is false is a breach of the README precondition, not a
new failure mode: the result is implementation-defined, and every check
below catches what it can and stops with the violation.

| Information | Needed by | Source | Soundness |
|---|---|---|---|
| Q1 reads and writes | POR, cone of influence | the signature | by construction |
| Q1 at entry granularity: the transformer reads and writes only `m[p]` | POR, an instance moving alone | the signature, holes `${m[p]}` and `${m'[p]}` | by construction: the tools pass the entry and write the entry back |
| Q1 unchanged: a written variable the transformer never changes | POR, cone of influence | derived (a Go pass finding the output is the input on every path) or declared `unchanged` | a declared one is checked on every call: an output differing from its input is a precondition breach |
| Q1 copies: `x′` is `y` | cone of influence (the copy exception) | derived or declared `copies` | checked on every call as `unchanged` is; without it y is kept in the cone, which is sound and only reduces less |
| Q2 invariance under permutation of IDs | symmetry | the `symmetric` request of protocol 3, answered by the glue; for Go, a compile pass refusing ID literals, comparisons ordering IDs, and sorting or min/max over them, as csdfbmc.formal does for Python | the derived answer is a proof over the code; a declared one is tested at start by renaming sample inputs and comparing outputs renamed |
| Q3 the maps it depends on | restriction | the signature | by construction |
| Q4 narrowed types | approximation, bounded checking | the declared types of W | a value outside the type of its variable is dropped from the list, as a bound value outside its type makes a guard false (Q5) |
| Q5 determined values | computing instead of enumerating | the transformer itself: every variable of W is determined | by definition of the transformer |
| Q6 reads of each conjunct | pruning early | the signature | by construction |

Two points follow.

- Q5 becomes stronger, not weaker: a transformer determines every variable
  it writes, where a predicate post determines only what its builtins
  bind. A post of transformers is never enumerated.
- The coarser a transformer's signature, the less the optimisations
  reduce, and never the less sound. A transformer that reads the whole map
  `m` to update `m[p]` is correct and makes the edge dependent on every
  instance; writing its signature on `${m[p]}` restores independence.

An analysis derived by a compiler pass is part of the compiled code, so it
joins the key of the compile cache, as a lift does
(docs/GLUE_CAPABILITIES.md, The Go glue). A glue without such a pass falls
back to declarations or to the signature alone.

### Promotion

csdfpromote stays language-neutral: it never parses glue code. It needs to
lift a local post to the global map (O3), create and remove instances, and
keep the control state. With a transformer each is a change of inputs and
outputs handled by the tools, not by the glue.

- **Local view in, local state out.** A local transformer reads local
  variables x and writes x′. Promoted, it is called on the instance's local
  view: the tools read m[id].x for each x in R and pass those values, with
  the event's fields and, when the transformer reads it, the instance's ID
  as one more input. It returns local values; the tools write m′[id].x
  from them and frame every other entry of m (`@frame(m′, m, id)`, which
  the tools state, P7). Today O3 rewrites the holes `x` to `${m[id].x}`;
  with a transformer the substitution is on the arguments the tools pass,
  so the atom's text is untouched in both cases.
- **Creation.** A creation edge's transformer reads no local state (S₀
  holds none) and returns the initial values of the state it leads to; the
  tools insert m′[id] with them. Its reads are the event's fields.
- **Removal.** The post of a deletion is dropped, as today; the tools
  remove m′[id].
- **Control state.** `@at` is the tools' own: the position of the instance
  in P. A transformer never reads or writes it; a global guard reads views
  through the glue's `at`, as now.
- **Observation.** A global clause reads what the tracker holds, the
  observation obs(s, v). The tools compute it from the local state the
  transformer returns; a global transformer is passed the observed map,
  never the instance's unobserved variables.
- **Nesting.** A promoted diagram promoted again lifts by a path of IDs,
  `M[j].m[k]`; the tools pass and write back the entry at the path, so one
  rule serves every depth.

A sync of moves of two instances calls each local transformer on its own
instance's view and joins their outputs on the fields they share, as
Composition says.

### Protocol

No request is added for evaluation: a transformer is called with `post`
of protocol 3, its ATOM's holes being its reads and its primed arguments
its writes, and the answer is the list of lists of values of W. The Go
glue compiles it in process, as it compiles post atoms now
(docs/GO_GLUE.md, Post atoms).

Values keep their kinds (docs/CLAUSE_DESIGN.md, Literals) in both
directions. An instance read whole reaches a transformer as
`value.Instance`, as now; a transformer that writes a local state returns
plain values of its variables, never an instance, since the control state
and the views are the tools'.

Fields:

- A **received** field (`c?x`) is an input only. A transformer whose W
  holds a received field is refused: the environment chooses the value,
  and a post may filter it only as a predicate does.
- A **sent** field (`c!y`) may be in W: the transformer gives the value
  sent, which is then determined (Q5), not enumerated. A sent field no
  conjunct writes is the value its variable has at the step, as today.

What is added to the protocol is optional, so the protocol stays 3:

- `"supports": ["analysis"]` in hello, and a request
  `{"op": "analysis", "atom": ATOM}` →
  `{"unchanged": [INDEX, ...], "copies": [[INDEX, INDEX], ...]}`, the
  primed arguments the glue's pass found unchanged and the copies it found.
  A glue not answering it gives the signature only. The Go glue answers it
  at compile time.
- The declarations `unchanged` and `copies`, written by the author beside
  the atom, in the diagram's syntax for directives (docs/SYNTAX.md), with
  the same meaning as the answer.

### Proofs

The meaning stays a set of pairs of valuations. For proofs a transformer is
declared as a function to sets, and the atom as membership:

| Target | Declaration | The atom |
|---|---|---|
| Isabelle | `consts T :: "val ⇒ … ⇒ val list set"` | `(w₁′, …, wₙ′) ∈ T r₁ … rₘ` |
| Lean | `opaque T : Val → … → Set (List Val)` | `[w₁′, …, wₙ′] ∈ T r₁ … rₘ` |

`define` with `"atom"` and role `post` gives T's body; the set may be
infinite, which provers handle, while the checker sees the finite list its
glue returns. The frame rule's equalities and the joins are conjuncts the
tools write, in the builtins of the skeleton (csdf/obligationir/isabelle,
csdf/obligationir/lean). The agreement test of definitions compares, per
sample before the step, the list `post` gives with the set the definition
allows, cut to the samples of TYPES, as for any post atom
(docs/GLUE_CAPABILITIES.md, Agreement with evaluation).


Consequences
------------

- **Existing diagrams.** Unchanged in meaning: the frame rule applies only
  to a post holding a transformer, and a post atom of today's shape already
  is a transformer on its primed arguments. A diagram that wrote
  `In(Tup($x', $y'), e)` and framed the rest by `@eq` keeps its meaning; the
  `@eq` frames become redundant.
- **Mixed diagrams.** Predicate posts and transformer posts may sit on
  different edges, and in one post, by Composition. Promotion's generated
  conjuncts stay builtins, stated by the tools.
- **Version.** Every request and declaration added is optional and has a
  default; the frame rule is new behaviour for a new shape. That is a
  minor release. Deprecating the builtins as an author's spelling is a
  warning, a minor release; removing them is a major one.
- **Lift.** Lifting atoms to builtins is paused. A transformer needs no
  lift to be determined; a lift stays useful only for a predicate post
  whose author wants its structure read.
- **Tools.** csdfbmc and the Go walk implement the frame rule and the join;
  POR, cone and symmetry read the signature and the analysis instead of
  the free names of builtins alone (O9 keeps its meaning: the free names
  of a transformer are its signature). csdfpromote passes and writes back
  entries; it reads no glue code.
- **Proof skeletons.** Transformers become function constants to sets; the
  rest of the skeleton is unchanged.


Open questions
--------------

1. **Spelling of the write set.** The proposal keeps primed holes on the
   left of the atom. Whether a glue may instead write `Step($x, $amount)`
   returning a record, with W declared by a directive, and how that
   directive is spelt in docs/SYNTAX.md, is not settled.
2. **The frame rule's scope.** Framing only in posts holding a transformer
   sets two rules side by side, against Consistency (CONTRIBUTING.md).
   Making it the rule of every post would change existing diagrams, a
   major release. Which, and when, is open.
3. **Partial writes of a map entry.** A transformer writing `${m'[p].f}`
   but not `${m'[p].g}`: whether the tools frame `g` (the frame rule at the
   level of record parts) or the transformer must write the whole entry.
4. **Removal written by a transformer.** Whether a local transformer may
   say "this instance ends" by an output, instead of by an edge into S₀.
   The proposal keeps removal an edge, which keeps the local-diagram
   contract; an output would need a sentinel value.
5. **Global posts reading many instances.** A global transformer reading
   the whole map is opaque to POR; whether a signature over a quantified
   set of entries (`${m[k]}` for every k the event names) is needed, or the
   coarse signature is accepted.
6. **Runtime-check cost.** Checking `unchanged` and `copies` on every call
   compares values the walk already holds, but checking a declared
   symmetry costs a renaming per sample. Whether it runs on every walk or
   only under a flag is open.
7. **Infinite or large outputs.** A transformer whose list is large, a
   received-like choice over a type, is enumerated by the glue. Whether it
   may return a symbolic "any of type T" for a written variable, which the
   tools enumerate or leave to a prover, is open.
8. **Exceptions.** A transformer that raises breaches the precondition.
   Whether a raise of the Missing kind (an entry not there) makes the list
   empty, as it makes a clause false, needs stating for transformers.
9. **Order of deprecation.** Which builtins go first: `@eq`, `@in` for
   determining values are replaced by transformers; `@at`, `@update`,
   `@frame` and `@empty` are mostly the tools' own. Whether an author still
   needs any of them once promotion writes them is open.
