Next-state functions
====================

Status: decided. This is a design record; nothing here is implemented.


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
- **next-state-func mode**: every post is a next-state function (below).

Guards are predicates in both modes.

The mode is chosen by a command-line option of every tool that reads or
writes clauses (csdfparallel, csdfpromote, csdfhide, csdfbmc, the Go
walk, the obligation input functions), `-post-mode predicate|next-state-func`, and
recorded in the CSDF a tool produces as a directive line,
`' CSDF-POST-MODE next-state-func`. A tool reading a CSDF whose recorded mode
differs from its option, or two operands of a composition recording
different modes, refuses with exit 2, naming both, for example:

```
csdfparallel: left.csdf records post mode next-state-func, -post-mode is predicate
```

A CSDF recording no mode is in predicate mode, so every existing diagram
stays as it is. Recording the mode makes it part of the representation
(P12): a composing tool and the checker cannot read one post in two ways.

An edge names its next-state function function; the parser elaborates the name to
`@apply` (Next-state terms), and every tool writes that expanded
`@apply(…)` form in the CSDF it outputs, so a reader of the CSDF needs no
declaration order to read it. The declarations `unchanged` and `copies`
are directive lines in the style of the existing `CSDF-…` directives
(docs/SYNTAX.md).

### Next-state functions

A **next-state function** is a post that is a function from the state before the
step to the list of complete states after it:

    T : (x, f) ↦ [x′₁, x′₂, …]

- x is the valuation of every state variable of the process whose post it
  is: the diagram, or the local diagram for a promoted family (below);
  f is the valuation of the event's received fields.
- Each x′ᵢ is a valuation of every state variable of that process, and of
  the sent fields the next-state function gives (Fields, below). Nothing is left
  out: a variable the step leaves alone is copied by the next-state function, and
  a variable meant to take any value of its type is enumerated by the
  next-state function over that type.
- The list is finite. The empty list allows no successor: the step is not
  taken. A duplicate is one successor. A next-state function has no symbolic
  "any value of T": it enumerates, and an input function or a smaller sample of
  TYPES is the remedy for a large list.

Its meaning is exactly the set it returns:

    ⟦T⟧ = { ((x, f), x′) | x′ ∈ T(x, f) }

There is no frame rule: no tool adds a value the next-state function did not
return, and no variable ranges unless the next-state function enumerates it.

To enumerate a type, a glue offers a helper returning the values of a type
of TYPES, as the checker enumerates them today (its samples, where TYPES
gives a sample): `TypeValues("T")` in csdf/bmc/spec for the Go glue, and
`type_values("T")` in the Python glue. It is a function of the glue's
language, usable inside next-state functions and input functions, not a builtin of
CSDF. TYPES stays the one source of the values of a type: the range of a
received field no input function gives, the range `TypeValues` returns, and the
samples of the invariant, lift, definition and symmetry tests. A
next-state function that leaves `z` free over `T` returns one state per value of
`TypeValues("T")`.

An author writes a next-state function as one glue function per edge, for example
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

### Next-state terms

A post in next-state-func mode is a **next-state function term**. The author writes
only the first form, by naming a glue function on the edge; the others are
builtins the tools generate when they compose, as the builtins of
promotion are today, and an author never writes them. Each has one
meaning, a set of results, so a composed post has one reading (P12).

A result is a pair (x′, s): a valuation x′ of the state variables after
the step and a valuation s of the sent fields the term gives.

| Term | Written by | Inputs | Results |
|---|---|---|---|
| `@apply(F; a₁, …, aₙ; o₁, …, oₖ)` | the parser, from an edge naming F | the values of the names aᵢ before the step: the process's state variables in declaration order, then its received fields | the lists F returns, the i-th component bound to oᵢ: the primed state variables in declaration order, then the sent fields F gives |
| `@join(T₁, T₂)` | csdfparallel, csdfpromote for a sync | the inputs of both, but a received field the other term gives | the pairs of a result of T₁ and a result of T₂ that agree, by the equality below, on every sent field both give; a field one gives and the other receives is the other's input, so T₂ is applied per result of T₁ that gives it; terms each receiving a field the other gives are refused |
| `@hide(T; f)` | csdfhide | T's inputs but f | f given by T: T's results with f removed; f received by T: the union of T's results over every value of f's type; f neither given nor received by T, a sent field naming a state variable: T unchanged, the field leaving only the event, as the ∃ of hiding binds nothing the clauses read in predicate mode |
| `@promote(T; m, k)` | csdfpromote | the local state variables of instance k, read from m[k], by T's names, and T's other inputs | per result (x′, s) of T, the map m′ that is m with m′[k] := 〈target, x′〉, and s; the empty list when k ∉ dom m or m[k] is not at the edge's source |
| `@create(T; m, k)` | csdfpromote, for a creation edge | T's inputs, none of them local state | per result, m′ = m ∪ {k ↦ 〈target, x′〉}; the empty list when k ∈ dom m |
| `@remove(m, k)` | csdfpromote, for a deletion edge | none | the one result m′ = m ⩤ {k}; the empty list when k ∉ dom m or m[k] is not at the edge's source |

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
`@apply` binds are renamed by the tools like any free name (O2, P3), so a
renaming apart and a field renaming of a sync are substitutions into these
lists, and the glue function F is never read. Every map other than the one
a `@promote`, `@create` or `@remove` writes, and every entry of it but k,
is a result as it was before the step: that is the meaning of the tracker
writing only m[k] (docs/CLAUSE_DESIGN.md, Semantic ground, What each kind
of operator must satisfy), not a frame rule applied to F.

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
- **Hiding.** A hidden field that a side sends is projected out of the
  join's result; one that is received ranges over its type, as the ∃ of
  hiding does in predicate mode.

Conjunction of two next-state functions on one edge of one process does not
arise: an edge has one post. Within one process the only conjunction is
guard and next-state function, a filter.

### Promotion

csdfpromote stays language-neutral: it never parses glue code. With a
next-state function each of its tasks is a change of the inputs and outputs the
tools handle:

- **Local view in, local state out.** A local next-state function is a function of
  the local diagram's variables and the event's fields, and returns
  complete local states. Promoted, the tools call it on instance id's
  entry m[id], pass the instance's ID when the next-state function asks for it,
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

- A **received** field (`c?x`) is an input only. A next-state function returning a
  value for it is refused.
- A **sent** field (`c!y`) whose y is a state variable sends the value y
  has before the step, the state the guard reads, as in predicate mode,
  where csdfbmc sends a state variable's value before the step
  (csdfbmc/explore.py: `c!y` sends a state variable before the step or a
  field the step binds). A next-state function may
  instead give a sent field's value as an output, beside the state; that
  field is then determined by the next-state function (Q5). A sent field is given
  one way or the other, never both: a next-state function giving a field that
  names a state variable is refused.

### What the optimisations need

The optimisations must never change a result. Their information comes
from one of three sources:

1. **The guards**, which stay predicates: their free names are what they
   read (P2), as today.
2. **A pass of the glue's compiler** over the next-state function's code, as an
   optimising compiler's analyses: the Go glue derives which variables a
   next-state function reads, which it returns unchanged on every path, and which
   it returns as a copy of another. The result is part of the compiled
   code and joins the key of the compile cache, as a lift does
   (docs/GLUE_CAPABILITIES.md, The Go glue).
3. **Declarations of the author**, `unchanged` and `copies`, checked by
   the checker on every call it makes: an output differing from what was
   declared stops the check with the violation.

A next-state function **writes** a variable when some returned state holds a value
of it different from the one before the step; W is the set of variables it
may write. W is never read off the next-state function's interface, since it
returns every variable: it is the complement of the variables found or
declared unchanged. Without a pass or a declaration, W is every variable,
which is sound and only reduces less. A global term reading a whole map
takes the whole map as read, so its step depends on every instance; a
finer signature is added only if a measured model needs it.

| Information | Used by | Source | Soundness |
|---|---|---|---|
| Q1 reads of a step | POR, cone of influence | the guard's free names, and the next-state function's reads from the pass; without a pass every variable | the pass is a proof over the code; the fallback is conservative |
| Q1 writes W | POR, cone of influence | the pass, or `unchanged` declared | a declaration is checked on every call |
| Q1 at entry granularity | POR, an instance moving alone | promotion: a local next-state function is given m[id] only and its result is written to m′[id] | by construction |
| Q1 copies (`x′` is `y`) | cone of influence (the copy exception) | the pass, or `copies` declared | a declaration is checked on every call; without one y stays in the cone |
| Q2 invariance under permutation of IDs | symmetry | the `symmetric` request of protocol 3 for the next-state function; for Go, a compile pass refusing ID literals, orderings of IDs, sorting and min/max over them, as csdfbmc.formal does for Python | see below |
| Q3 the maps a step depends on | restriction | as Q1 reads | as Q1 |
| Q4 the types of values | bounded checking | the declared types of the variables and fields | see below |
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
by a glue whose hello supports it:

```
{"op": "transform", "edge": NAME, "values": [[VALUE, ...], ...]}
-> {"results": [[[VALUE, ...], ...], ...]}
```

`values` gives, per call, the state variables of the process in the order
of its declaration, then the received fields of the event in order. A
result is, per call, the list of complete states after the step, each
the state variables in that order, then the sent fields the next-state function
gives in order. The Go glue compiles next-state functions in process and makes no
request (docs/GO_GLUE.md, Compilation). An optional request
`{"op": "analysis", "edge": NAME}` → `{"reads": [INDEX, ...],
"unchanged": [INDEX, ...], "copies": [[INDEX, INDEX], ...]}` gives the
result of the glue's pass; the Go glue answers it at compile time.

### Proofs

The meaning stays a set of pairs of valuations. For proofs a next-state function is
declared as a function to sets of states, and the post as membership:

| Target | Declaration | The post |
|---|---|---|
| Isabelle | `consts T :: "val ⇒ … ⇒ (val list × val list) set"` | `([x₁′, …, xₙ′], [s₁, …, sⱼ]) ∈ T x₁ … xₙ f₁ … fₖ` |
| Lean | `opaque T : Val → … → Set (List Val × List Val)` | `([x₁′, …, xₙ′], [s₁, …, sⱼ]) ∈ T x₁ … xₙ f₁ … fₖ` |

The first component is the state after the step, the second the sent
fields T gives, in the order of the `@apply` that names T.

`define` gives T's body; the set may be infinite, which provers handle,
while the checker sees the finite list the glue returns. The agreement
test of definitions compares, per sample before the step, the list the
glue returns with the set the definition allows, cut to the samples of
TYPES (docs/GLUE_CAPABILITIES.md, Agreement with evaluation). The other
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
  sends: an input from the environment. The condition is checked on the
  composed model, the one the checker walks, since whether another process
  sends a field is known only after composition. A field another process
  sends takes the sender's value, and the receiver's guard filters it;
  restricting it would block a sync and report a deadlock that does not
  exist.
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
  `{"op": "inputs", "edge": NAME, "values": [[VALUE, ...], ...]}` →
  `{"results": [[[VALUE, ...], ...], ...]}`: per state before the step,
  given as for `transform`, the valuations of the fields it gives, in the
  order of the event. The Go glue compiles it in process.


Consequences
------------

- **Existing diagrams.** Unchanged: predicate mode is the default and a
  CSDF recording no mode is in it. Predicate posts keep their meaning
  exactly.
- **No mixing.** A model is all predicate posts or all next-state function posts;
  a tool refuses a mismatch between its option and a recorded mode, or
  between operands.
- **Version.** The option, the directive and the requests are additions
  with a default that keeps every existing result: a minor release. An
  older tool ignores the directive as a comment and would read a
  next-state-func-mode CSDF wrongly, a break of forward compatibility, which is
  minor too. `@eq` and `@in` are deprecated as an author's spelling
  first, since next-state functions replace them; the builtins the tools generate
  (`@at`, `@update`, `@frame`, `@empty`, the next-state terms) remain.
  Deprecating is a warning, a minor release; removing is a major one.
- **Join cycles.** `@join` refuses two terms each receiving a field the
  other gives. Predicate mode has no such restriction, since a conjunction
  of predicates has no direction; it is a restriction of next-state-func mode
  only.
- **Order of implementation.** Input functions first, since they carry
  nearly all of the measured gain in speed; next-state functions after.
- **Lift.** Lifting atoms to builtins is paused. A next-state function needs no
  lift to be determined.
- **Tools.** Each tool gains the mode; csdfbmc and the Go walk call
  next-state functions and join; POR, cone and symmetry read the guards' free names
  and the pass or the declarations. csdfpromote passes and writes back
  entries and reads no glue code.
- **Proof skeletons.** Next-state functions become function constants to sets; the
  rest of the skeleton is unchanged.
- **Cost for authors.** A next-state function copies every variable it leaves
  alone, and enumerates every variable it leaves free; the glue's helpers
  are to make both short.


Open questions
--------------

1. **Grammar.** The exact grammar of an edge naming its next-state
   function, of an edge naming its input function and the fields it
   gives, and of the `unchanged` and `copies` directive lines
   (docs/SYNTAX.md).
