# Clause design principles

This document records what a clause (a guard or a postcondition of a
transition) has to be, and why. It is the reference for future decisions on
the clause language: a change to clauses should say which operators and
properties below it serves, and must not break any of them.

The operators are taken from the current tools and from what they are
expected to grow into; the properties are derived from the operators; the
syntax is derived from the properties and deliberately not from the current
syntax.

## Terms

- A **glue** is a program that gives the atoms of one clause language their
  meaning, through the evaluator protocol; `csdfbmc/python_glue.py` is the
  reference glue for Python.
- The **environment** is everything a diagram takes from outside: types
  (carrier sets, such as the IDs or the quantities) and typed constants, among
  them the pure functions that atoms without a glue denote (see P15, P16).
  An environment function is written `envfn` below. The environment
  replaced the separate `DOMAINS` csdfbmc read: its checks module declares
  `TYPES`, the values of the types the diagram declares, and `ENVIRONMENT`,
  and `--env` gives the rest (README, bounded model checking); `TYPEOF`,
  which typed a name by another name, is refused.
- A **type** is declared by the diagram, never taken from a name
  (docs/SYNTAX.md): each state variable has one type in a diagram, written
  on its state lines (`s : v ; T`); each field of an event has the type its
  channel declares at its position (`channel c : T.U`); a family's IDs have
  the type its promote title gives (`m : (ID : K) ⇸ V`), and its map the
  type `K ⇸ V`. A type is a name the environment gives the values of, a map
  type `K ⇸ V`, or `any`. Composition keeps the types of both sides and
  refuses a channel they declare apart; hiding binds a hidden field by its
  declared type.
- **`any`** constrains nothing. Its meaning is the set of all values: a
  prover quantifies over a variable of the type `any` without a type guard,
  which is sound, since a property of every value holds of the values of
  any type; a tool that expands a diagram (core.Expand, csdfbmc) refuses
  only when it must enumerate the values of an `any` slot (a variable a
  post leaves free, a received field, a value the environment chooses), and
  works where a clause determines the value (`@eq(n', 0)`). `any` is
  reserved, so no name is mistaken for it.

## Semantic ground

A diagram whose transitions carry guards and postconditions over state
variables denotes a labelled transition system: expanding the state
variables away gives a graph without them. The meaning ⟦D⟧ of a diagram D
is that graph in the stable failures model of CSP: two diagrams mean the
same when their graphs are stable-failures equivalent (=SF), and one refines
another by stable-failures refinement (⊑SF).

The stable failures model is used throughout, for every operator below:

- it is a congruence for the CSP operators, so the algebraic laws of CSP
  (for example a → (P ⊓ Q) = (a → P) ⊓ (a → Q)) hold, which strong
  bisimulation would not grant;
- equality and refinement must be taken in one model, or an abstraction
  proven under one would not compose with a construction proven under
  another.

Divergence is therefore not part of the meaning; it is discharged
separately. csdflivelockfree emits a livelock-freedom proof obligation for a
diagram, and for a divergence-free process stable-failures equivalence and
failures-divergences equivalence coincide. So the stable failures model is
enough wherever that obligation is proven. Hiding and composition can
create divergence that their operands did not have, so the obligation is
proven for each diagram whose meaning is relied on, after hiding, not only
for its parts.

An end edge whose guard holds is termination, ✓, after which nothing
happens, as `guard & SKIP` is in CSP. The model is Roscoe's stable failures
with ✓: ✓ happens without the environment, so a state that can terminate
can also refuse every other event (axiom F4). A parallel terminates, as
CSP's does, once all its operands have: an operand terminating alone is an
internal step, after which it takes no event, and the other operand may
then be blocked on an event they share.

Any representation of a clause, text or JSON, is acceptable as long as it
determines that meaning by itself.

### What each kind of operator must satisfy

Every operator below is given a denotation, and the obligation depends on
its kind:

| Kind | Operators | Obligation |
|---|---|---|
| Change of representation | splitting a conjunction, parsing and printing, α-renaming | ⟦op(D)⟧ =SF ⟦D⟧ |
| Constructor | composition, hiding, channel renaming, promotion, replicated composition | ⟦op(D₁, …)⟧ =SF op_sem(⟦D₁⟧, …), where op_sem is the CSP operator; for promotion, ⟦promote(P, G)♯⟧ =SF F_G(⟦P♯⟧), a CSP context applied to the local diagram with its observations (below) |
| Abstraction | restriction, data abstraction | ⟦op(D)⟧ ⊑SF ⟦D⟧: the original refines its abstraction (P ⊑ Q reads "Q refines P") |
| Analysis | evaluation, translation to logic, refinement checking | sound with respect to ⟦·⟧, and complete where stated |
| Optimisation | partial-order reduction, symmetry, cone of influence | the answer to the property checked is unchanged; the graph may differ |
| Livelock analysis | csdflivelockfree, the tau and `--avoid` cycles csdfbmc reports | sound with respect to failures-divergences; see below |

For composition, op_sem is the CSP parallel operator on the graphs:
⟦D₁ ‖A D₂⟧ =SF ⟦D₁⟧ ‖A ⟦D₂⟧; for hiding, ⟦D \ C⟧ =SF ⟦D⟧ \ C.
The two components of a parallel have separate state, so a state variable
both name is two variables: composition renames the right side's apart,
capture-free (P3), to a fresh name made from its own (`x` becomes `x2`),
before pairing the states. A renamed variable keeps the type of the one it
was named like (docs/SYNTAX.md declares it).

For promotion, op_sem is a CSP context applied to the meaning of the local
diagram with its observations, not to ⟦P⟧ alone.

- The local diagram P declares its **observation** obs(s, v): a function of
  its local state s and the values v of its state variables
  (docs/PROMOTION.md, Observations). An observation always tells whether
  s is S₀, that is whether the instance exists, so `@in` and `@notin` of
  its key are always readable. A local diagram that declares none declares
  a view of each state but S₀, named after it, and every variable, so
  obs(s, v) = (s, v).
- A **public event** is e.k.(o, o′): the event e of P, the key k of the
  instance, and the observation o before and o′ after the step. Every τ
  step of P is a public event τ.k.(o, o′) too, whether or not it changes
  the observation, so the tracker synchronises on it. For an event that only the global diagram has, a global
  edge that reads instance k without moving it, the instance offers a
  self-loop at every state carrying its current observation, e.k.(o, o).
- **P♯** is P with these public events, without the key: e.(o, o′),
  τ.(o, o′) and the self-loops. Its states are P's. The meaning of a local
  diagram as a part of a promotion is ⟦P♯⟧, and two local diagrams are
  interchangeable inside a promotion if ⟦P♯⟧ =SF ⟦P′♯⟧. The coarser the
  observation, the more local diagrams are interchangeable, and the less a
  global clause may read.
- The **tracker** M_G is the global diagram G as one process. Its state is
  the current mode and each family's map; m[k] holds the observation of
  instance k, and k is in the domain of m iff the instance is not at S₀. On
  a public event it evaluates G's guards on the maps it holds, writes m[k]
  from the post-observation o′, and refuses every public event of a family
  frozen in the current mode, τ.k.(o, o′) included, so a frozen instance
  keeps its local state and values.
- The context is

      F_G(X) = ( |||_{k ∈ ID} X⟦e.(o, o′) ↦ e.k.(o, o′)⟧ ) [| E_pub |] M_G

  with E_pub the public events. With several families, every family's
  instances are interleaved inside, and M_G holds every family's map.
- ⟦promote(P, G)♯⟧ = F_G(⟦P♯⟧): a promoted diagram is again a diagram with
  public events, so it can be the local diagram of another promotion
  (docs/PROMOTION.md, Promoting a promoted diagram), and
  ⟦promote(promote(Q, H), G)♯⟧ = F_G(F_H(⟦Q♯⟧)).
- The forgetful renaming ρ: e.k.(o, o′) ↦ e.k and the hiding of τ are
  applied once, at the outermost diagram only:

      ⟦outermost⟧ = ρ(⟦…♯⟧) \ {τ}

  ρ renames the public events of local edges and of global-only self-loops
  back to the events the author wrote; they are not hidden. Only the
  τ.k.(o, o′), all of them, are renamed to τ and hidden. ρ is many-to-one and introduces
  no τ, so it adds no divergence.

F_G uses only CSP operators, so promotion is congruent and monotone under
stable failures in ⟦P♯⟧: X =SF X′ implies F_G(X) =SF F_G(X′), and
X ⊑SF X′ implies F_G(X) ⊑SF F_G(X′). A nested promotion is a composition
of contexts, so it is too. The observations are part of this term, not of
⟦P⟧: P keeps its own meaning, and only P♯ carries them (P12). A sync renames
the local public events it takes to the global event and synchronises on
it (for `MOVE`, `DEPART.from` and `ARRIVE.to` become `MOVE`); what a clause
of G reads of an instance is what the tracker holds of it, written there by
communication, since one process depends on another's state only through
communication. In the promoted term a global-only self-loop is a τ
self-loop only if hidden, and ρ does not hide it.

Absence is P's own start state, not a state added beside it, for two
reasons. The term then interleaves P♯ itself over every ID, so absence
needs no process of its own. And it adds no state: bounded
checking walks one control state fewer per instance than a separate absent
state would. So S₀ holds no state variables, P has no self-loop at S₀
(P♯ has only the global-only self-loops there), and P has no
end edge; creation and deletion are ordinary edges of P, so a sync may take
them like any other. The post of P's start edge and of a deletion say
nothing, since there is no instance for them to be about, and are dropped
with a warning (docs/PROMOTION.md).

In a sync, the fields of the local events taken are merged by name: one
name is one field of the global event, so the moves that name it agree on
its value. A move that receives it reads that value; a move that sends it
fixes it, and two moves that send it must send equal values.

A constrain `e?q… ; c` (docs/PROMOTION.md) is a guard of the tracker: a
monitor, part of M_G, that synchronises on every event of the promotion,
follows every instance through the observations it carries, and offers an event matching
`e` in channel and field directions only with values for which `c` holds
of the maps as they are. Like every clause of G, `c` reads only what the
local diagrams observe. A monitor that only follows and refuses adds no
behaviour of its own, so the term stays CSP; conjoining `c` onto the guard
of every generated edge that matches `e` is its expansion, and it reads any
map, since the monitor holds them all. The monitor passes every other
event through unchanged.

A constrain matches by position: its i-th field stands for the i-th field
of each matching edge, whatever that edge calls it, so its guard is renamed
field by field to each edge's own names (substitution into holes, O2)
before it is conjoined. Every field of a generated global event is
received, so a constrain field written with `!` is refused. The monitor
reads the maps as they are, so a guard reading a primed name is refused,
and so is an empty guard. A constrain whose channel has generated edges of
another shape than its own is refused, since it would constrain some edges
of the channel and not others; one matching no generated edge is refused
too.

A global diagram of several states, its **modes**, is the tracker's
control: a controller, part of M_G, whose states are the modes. It
synchronises on every event of the promotion and on the hand-written global
edges. In a mode it offers an instance's event, or a sync, only if every
family taking part moves there, that is has a `<<promote>>` block there. A
family that holds its map in a mode but has no block there is **frozen**:
the controller refuses its events, which Promote reports at info level.
Every mode holds every family's map,
since the instances exist whatever the mode; a mode declaring some maps and
not others is refused. A hand-written global edge is the controller's own
step from one mode to another: its fields are received, its guard reads the
maps as they are and its own fields, like a constrain's monitor. A
controller cannot write an instance, so every map is unchanged across the
edge: its post is either omitted, and promotion writes that frame, or is
exactly that frame, every map `m' = m`; any other post is refused. An edge
on a channel that a generated global edge also carries is refused, since the
controller and the instances would then synchronise on it with no instance
to take it. A `!` field is refused because the controller holds no value to
send, and a primed read in its guard because the controller reads the maps
before its step, as a monitor does. The controller only follows,
refuses, and switches modes, so the term stays CSP and adds one control
state per mode, not per instance.

A global end edge, from a mode to `[*]`, is refused for now. In CSP the
promoted term terminates only when every process in it terminates, the
instances among them, and an instance's local diagram has no end edge; so
what the controller's termination means is not defined yet, and an
expansion that carried the edge would give it a meaning nobody chose.

A mode may also hold variables that are no family's map: the
controller's own variables. The controller is a process with state, so
they change no meaning: a hand-written edge may read those of its source
and write those of its target in its post, beside the frame of the maps;
a primed map in that post is allowed only as the frame `m' = m`, since the
controller writes no instance. A generated edge is a step of the instances,
not of the controller: it is a self-loop of one mode, and promotion frames
that mode's controller variables on it. A constrain or a sync clause on a
generated edge may read the controller variables of the mode that edge
loops in, the monitor and the controller being one process's view of the
global state; on an edge of a mode that lacks one it reads, it is refused.
A controller variable is named apart from every map, every instance ID and
every field of a promoted local event, all of which a clause on a
generated edge may read, and a mode declares it once.

Every map starts empty, the instances being at S₀. So the post of the
global start edge may only agree with that about the maps: a conjunct of it
that primes a map is accepted if it is `@empty(m')`, which says what
promotion says anyway, and refused otherwise, since it would either say
nothing or contradict the instances' own start. Its other conjuncts give
the controller variables of the start mode their values; they read nothing
but those.

An `assume` note of the global diagram states what the runs of the whole
system are assumed to satisfy. It is not part of ⟦·⟧, adds no edge and
narrows none: the expansion carries it, and the analyses that take
hypotheses read it. A local diagram has none, an assumption being about the
whole system.

No obligation rests on an axiom. A set of axioms can contradict itself, and
an obligation under a contradiction holds of every diagram (ex falso), so
the builtins are defined in a model instead and what they mean is proved
there, as lemmas a prover checks. The model tells a map from every other
value and makes equality of maps extensional. A map is a ValMap, a list of
its entries, and maps nest: a key or an entry may be a map. A value is well
formed (csdf_wf) when every map in it has distinct keys (the library's
distinct / Nodup), sorted (sorted / SortedLE) in a linear order of every
value the library gives: Isabelle orders val by its injection into the
naturals (HOL-Library.Countable), Lean by Mathlib's WellOrderingRel. The
sorted list of distinct keys is the one list of its entries, so every
quantifier over
a type is restricted to well-formed values, as to the type, so no axiom
says it. Two well-formed maps holding the same entries are then one, which
both provers prove (csdf_map_ext), so an equality, an event field or an
atom reading a map reads its entries and nothing else, and @update and
@frame admit exactly the maps the meaning describes. Which order it is
matters to no obligation: only that there is one. csdf_is_map holds of a value just when it is a map; csdf_in and
csdf_index read its entries. The entry csdf_index gives of a key a map
lacks is a value no obligation observes: a clause reading an entry that is
not there is false, so obligation.Formula conjoins csdf_in of every key a
clause reads, and the read stands only where the key is there. @empty,
@update and @frame are defined as their maps being maps and their meaning
holding (obligation.EmptyMeaning and the like), so each lemma follows from
its definition by projection. An instance is a record whose first component
is its state; @at is that it is the state constant, each a number of its
own, so an instance is at one state at a time, and a diagram starting at a
state can be shown to start. @at over several states is the disjunction of
@at over each. A value that is no record is at no state.

Which hypotheses an obligation takes is part of what it claims. A
refinement is stated under no hypothesis, never under an assumption of
either side: an assumption of the impl could make it hold
vacuously (an impl assumed never to run refines anything), and an
assumption of the spec is typically a liveness assumption, which no trace
and no stable failure can state, so it would license a claim the model does
not make. That a side can start is stated under no hypothesis too: of
the impl it is what keeps the refinement from holding vacuously, an impl
that cannot start being DIV, and it must not rest on what the impl assumes
of its runs; of the spec it is a sanity check, and may fail to prove when
the spec can start only under its assumptions, which is expected: the spec
then starts only where they hold. Each side's assumptions are
hypotheses only of that side's livelock-freedom, in failures-divergences, so
the FD conclusion is conditional on the impl's assumptions.

Restricting a promotion to some of its families (`-only`) is an
approximation, not an abstraction in the sense of the table above. The
families left out go, with their maps, the edges only they take, and every
clause that reads a left-out map, which is taken as true and reported. The
`CSDF-OBSERVE` declarations stay, but for a variable that is a left-out map. On a
sync that a kept family takes with a left-out one, the kept side stays and
the event keeps every field: the left-out side becomes the environment,
which offers any value. The restricted promotion offers events a left-out
family or a dropped clause would refuse, so ⟦restricted⟧ ⊑SF ⟦full⟧ \ H,
with H the events that only left-out families take, does not hold in
general. What it keeps is stated in the stable failures model for safety
specifications, a safety specification S being one that allows every
refusal after each of its traces:

    S ⊑SF ⟦restricted⟧  implies  S ⊑SF ⟦full⟧ \ H.

So a safety property proven of the restricted promotion, a broken invariant
over the kept families found absent, holds of the full one. Nothing else
carries over: a deadlock or any other result about refusals found of the
restricted promotion is no conclusion about the full one, and a
counterexample it gives may be spurious, a run the full promotion does not
have. A tool that checks a restricted promotion says so with its result,
and an analysis that relies on refusals, a deadlock check or a livelock
analysis, does not take a restriction as its input. Because the clauses are
formulas, whether one reads a left-out map is told by its free names (O9),
for a constrain too.

A template (docs/PROMOTION.md, Wording) rewords the clauses promotion
generates for a reader. In the formula promotion a generated clause is a
builtin whose spelling is its meaning (P12), so a template never replaces
it: it renders a gloss, written as a line comment above the edge, which no
reader of the diagram reads back. Printing with templates and reading the
result back gives the same diagram.

The map of a promoted diagram then holds each instance's observation,
domain membership is "not at S₀", and an instance's control state is its
position in P. Model checking works on the flat expansion, whose map holds
each instance's local state and values; the obligation is that the flat
expansion is stable-failures equivalent to the closed meaning,
ρ(⟦…♯⟧) \ {τ}.

## Operators on clauses

Present:

| # | Operator | Where it occurs today |
|---|---|---|
| O1 | Conjunction and its splitting | composition and promotion join guards and posts; `core.Conj` joins them |
| O2 | Substitution of a name by a name | renaming a field when two events synchronise |
| O3 | Substitution of a name by a term | promotion lifts a local state variable to an entry of a map, `x` to `m[id].x` |
| O4 | Existential quantification | hiding closes a field of a hidden event; `csdfpromote -only` drops maps |
| O5 | Relational composition | two updates of one map in one step; tau closure in obligations |
| O6 | Generation of atoms | equality, distinctness, domain membership, map update and frame, stated by a tool and written through a glue's rendering (docs/NO_BUILTIN_SYNTAX.md) |
| O7 | Evaluation | a valuation gives a truth value or a set of next valuations (csdfbmc) |
| O8 | Translation to logic | proof obligations (csdftracechk, csdftranstable, csdfrefinement, csdflivelockfree) |
| O9 | Free-name extraction | partial-order reduction, cone of influence, symmetry, restriction |
| O10 | Permutation of IDs | symmetry reduction |
| O11 | Refinement checking | relating a specification diagram to an implementation (csdfrefinement) |
| O12 | Parsing and printing | text to the internal form and back (`clause.Parse`, JSON, the PUML printer) |
| O13 | Well-formedness checking | reserved words, escapes and bound names (`clause.Parse`, csdflint) |

Foreseen; the design must leave room for them:

| # | Operator | Meaning |
|---|---|---|
| O14 | Nested promotion | promoting a diagram that is itself promoted |
| O15 | Channel renaming | CSP `P[[a <- b]]`, many-to-one included; promotion already uses one internally to forget the values a sync reads |
| O16 | Replicated composition | `|||` over a set of IDs, generalising families |
| O17 | Data abstraction | shrinking the state space through an abstraction map |

O11 exists today as proof obligations; checking it by bounded exploration is
foreseen.

## Properties

Each property names the operators that need it.

| # | Property | Needed by |
|---|---|---|
| P1 | Closed under ∧, with `true` as its unit | O1 |
| P2 | The free variables of a clause are visible to the tools | O2–O5, O8–O10, O17 |
| P3 | Substitution avoids capture; tools can make fresh names | O2–O5, O14–O16 |
| P4 | There is a syntax of terms, at least access to an entry of a map | O3, O6, O14 |
| P5 | A name, including a map-valued one, can be bound (∃) | O4, O5 |
| P6 | Values before and after a step are told apart, and intermediate states can be named | O5, O8 |
| P7 | Tools fix the meaning of the facts they state; the facts are written through a glue's rendering (docs/NO_BUILTIN_SYNTAX.md) | O6 |
| P8 | The meaning of an atom is given by a glue | O7 |
| P9 | An atom has an ordered list of arguments, its free variables | O8, O9 |
| P10 | IDs are told apart from constants | O10, O16 |
| P11 | Every operator has a denotation and meets the obligation of its kind (see "What each kind of operator must satisfy") | O1–O17 |
| P12 | A representation is self-contained: no meaning lives outside it | O12, and through it O7, O8 |
| P13 | Reserved words are told apart from the author's words, with escapes | O12, O13 |
| P14 | Identifiers may use Unicode | O12 |
| P15 | Every operator is defined on a diagram whose atoms are not all formalised; such an atom is an uninterpreted function of its arguments | O7, O8, O11 |
| P16 | The environment consists of types and typed constants, given from outside through one channel; a counterexample is reported with its environment so that it can be reproduced; a function not given is refused, never chosen (no seed) | O7 |

What a glue answers beyond the meaning of an atom (lifting an atom into
builtins, displaying it, defining it for a prover) is in
docs/GLUE_CAPABILITIES.md.

A post written as a glue function, a next-state function, and what it
gives the optimisations in place of the builtins, are proposed in
docs/NEXT_STATE_FUNCTIONS.md.

The builtins and every other `@` construct are to be removed from CSDF;
the glue renders and recognises each construct instead, as decided in
docs/NO_BUILTIN_SYNTAX.md.

Optimisations need information but not meaning; they must never change a
result:

| # | Information | Used by |
|---|---|---|
| Q1 | The variables a clause reads and writes | partial-order reduction, cone of influence (O9) |
| Q2 | Whether a clause is invariant under permutation of IDs | symmetry reduction (O10) |
| Q3 | The maps a clause depends on | restriction (O9), O17 |
| Q4 | Narrowed types for values | approximating the environment and bounded checking (O7) |
| Q5 | The fields, and the parts of a record field, an equality builtin determines: `f = t`, or `f[k1]…[kn] = t` or `f.k1….kn = t` where f is a field of the event, k1 … kn literal keys and t a term over the state and the other fields, wherever a conjunct that reads f is; t is computed before a conjunct reads f, the record f is assembled from the parts bound and those that range, level by level, and a value outside f's type, or the part's at any level, makes the equality false, which agrees with evaluating the guard over the full product of the fields' types when the clauses are pure and raise nothing (below) | computing f, or its part, instead of enumerating it (O7) |
| Q6 | The fields, and the parts of a record field, each conjunct of a guard reads (Q1): a conjunct is asked as soon as they have values, ranged or bound by an equality (Q5), in any order of the conjuncts, which agrees with evaluating the guard over the full product of the fields' types when the clauses are pure and raise nothing (below) | pruning the product of the fields early (O7) |

Q1 and Q3 follow from P2 without asking a glue.

Q2 is asked of a glue for its atoms, and answered by reading their source
(csdfbmc.formal.tells_apart for Python, gosymmetry.TellsApart for Go,
which agree), as a scalarset is: what may hold an ID admits equality,
membership, use as a map key, and being passed and built into a
collection; anything else tells the IDs apart: naming one as a constant,
ordering, arithmetic (set algebra and concatenation of collections keep
the IDs), reading by its spelling, code or hash (len of an ID itself,
`in` or indexing or iterating an ID itself), and giving it to a function
the glue cannot read.

What may hold an ID is told from the types: the checker computes from
TYPES (the values of a record, the parts of an on_demand_record, the value
type V of a map declared K ⇸ V, the types of the families' fields) which
fields may hold an ID and which of them may be one itself, which maps'
values may hold one and which of them are records, and which arguments
may be an ID itself rather than a collection or a record of them, and
sends them with the request; what it cannot tell is taken to hold one,
and to be one. A field read by its name, or a value a map holds, may then
hold an ID only as the table says, so ordering a number field of a record
that also holds an ID, or asking whether a record or a set of IDs has a
key, keeps the clause invariant. A refusal names the expression that
tells the IDs apart and why what it reads may hold an ID.

A call of a definition holds an ID when what it returns may, given what
its arguments may hold, and its body is read by the same rules, a
recursion to a fixed point; so ordering what a definition computes of an
ID, a count, keeps the clause invariant, by induction on the calls. A
function of the environment the checks module gives by a body is read the
same way, its arguments holding what their terms may; one given otherwise
is tried on every value of its arguments' types.

Q5, Q6 and the drawing of values from a map (`@in(t, m)`, or an ∃ whose body
starts with `@in(j, m)`, m a term over the state that may apply
environment functions) rest on one precondition: a clause, a glue's
atoms and environment functions, and the arguments of a builtin are pure
and raise nothing. A model that breaks it has no defined result. Under
it, a conjunction holds of the same values whatever order its conjuncts
are asked in, so a checker may evaluate them in any order, or not at all
where another conjunct is false; it states no order. An expression it
evaluates that raises all the same stops it with the error. Reading an
entry a map does not have, or a field an instance does not observe at
its local state that another state of its family observes
(docs/PROMOTION.md, Observations), is no error but false (Missing), so a
clause that does so stays false whatever the order; a field no state of
the family observes is an error.

Bounded checking tells the bound from the diagram without Q2. A type given
as a sample has more values than the walk ranges over, and the checks
module writes some of them, the values beyond the sample, like any value of
a type. At a state with no way out, csdfbmc tries them all at once, a type
built of the sample by record or partial_map built again with them, and
asks whether a step or an end edge is then enabled; no state is added for
them. If one is, the state is reported as the bound reached, with that step
as the witness; otherwise it is a deadlock. An enabling value beyond the
sample is itself a witness that a value of the real type enables a step, so
no data independence is needed, however the clauses tell the values apart;
and a state no value beyond gives a way out is a deadlock as before, so the
state being judged never hides a real deadlock. This is about that state
only: no state is explored from a value beyond the sample, so a deadlock
reachable only through such values is not found; that is the bound. That the values beyond are values of the
real type is the user's responsibility, as the sample is.

Q5 is read only from builtins, never from atoms, whose text the tools do not
interpret. A value computed outside the declared type of the field, or of
the part, makes the equality false, as the full product over the type has
no such value; `any` lets every value, and a type `TYPES` has not is
refused, as it is where the field ranges over it. The parts of a record are values of their
own: a part an equality determines is computed, and only the parts none
determines range over their values, which a type built by `record` gives;
a type that gives no parts is ranged over as a whole unless equalities
determine every part.

Natural language and formal languages fit the same frame (P15): an atom
without a glue is an uninterpreted predicate of its arguments. There is no
separate tool word for a clause not formalised: it is written as an atom
whose holes are what it reads, such as `$会員 が停止されていない`.

Which atoms are without a glue is declared, never inferred: the checks
module lists them (its `ENVIRONMENT`), and every other atom is the glue's,
so an atom the glue cannot read is an error, not a function of the
environment. A guess from a failure would let a typo in a formal atom pass
as a free parameter and widen what the check allows; a declaration keeps
the meaning in what the author wrote (P12).

An environment function is named by its atom, nothing else (P12): its name
is the atom's text with each hole replaced by the position of the argument
it reads, `$_0`, `$_1` and so on, and its arguments are the distinct terms
the holes read, in the order they first appear (the `holes` indices of the
evaluator protocol). So `$a と $b と $a` is `$_0 と $_1 と $_0` of (a, b),
and `$a と $b と $b` is the other function `$_0 と $_1 と $_1`; one name has
one arity. Atoms with the same such text denote the same function, on every edge
and in every component, whatever their holes are called; no position,
numbering or table outside the diagram names one. A declared function is
given, by the checks module or the command line; one that is not is
refused, never approximated, and the refusal lists every such function. A
declared or given name that names no function of the diagram is refused
too.

A declared function is never chosen for the user, by a seed or otherwise.
A seed-chosen function would be an arbitrary, structureless predicate:
what bounded checking finds under it says no more than the structure of
the diagram with its guards unknown, and a run under it gives a false
sense of coverage. A user who wants pseudo-random functions writes them
in the checks module's `ENVIRONMENT` (with `hashlib`, say), where they
stay visible and reviewable; an undecided function stays refused, listed,
never approximated.

Types and constants differ in how long a value lives, and that difference
is semantic: a field of an event ranges over its type anew at every event
(the x of `c?x → P`), while a constant is fixed for the whole run, a free
parameter of the process; that is why an environment function is pure.
What they share is how they are declared and supplied: one environment,
given from the checks module or the command line. Narrowing a type
(Q4) narrows every field and every function space over it at once; the given
functions reproduce a counterexample (P16), and no seed stands in for one
not given.

## Sketch of the syntax

A clause has two layers: a skeleton that the tools operate on, and atoms
that a language interprets.

```
clause  ::= atom | builtin | clause ∧ clause | ∃ var : type . clause
builtin ::= term = term | term ≠ term | term ∈ dom term | term ∉ dom term
          | map update | frame | term at state, … | term is empty
term    ::= literal | var | var' | term[term].field | envfn(term, …)
```

A variable bound by ∃ may stand for any value, a map included; that is how
an intermediate state is named (P5, P6). A binder carries its type: the
values it ranges over are those of the type, never guessed from its name.

A map is partial: an instance that does not exist has no entry. A clause
that reads an entry a map does not have (`m[x]` with x ∉ dom m) is false,
so a clause about an instance holds only while it exists.

An atom is text with holes. In the examples below the identifiers are
Japanese, as P14 allows:

```
$在庫' = $在庫 - $数量
$在庫 が $数量 以上ある
${locations[from].在庫'} = ${locations[from].在庫} - $数量
```

A hole is written in one of two ways:

- `$x` or `$x'`: a name, optionally primed. It ends where the name ends;
  whatever follows, `[`, `.` or anything else, belongs to the atom's
  language. Where the next character could continue a name, as a Japanese
  particle does, a space separates them.
- `${term}`: any term, closed by its brace, for indexing and fields. Tools
  print this form when substitution puts a term in a hole; authors may write
  it too.

`\$` is a literal dollar sign, for languages that use one. The tools print a
space after a `$x` hole only when the next character could continue its
name.

- The tools know only where the holes are. Substitution (O2, O3) fills a hole
  with a term, so it never parses the text and never captures (P2–P4).
- The holes are the atom's arguments (P9), so obligations, reduction and
  restriction need no glue (Q1, Q3).
- A glue receives the text without the holes and the values for them (P8).
  An instance among them is the map of the variables its family observes,
  with the views it is at and the views of its family, which the glue's
  `at(r, C, …)` reads as `@at` does.
- The builtins are what tools state (P7). Two updates of one map in one step
  bind the intermediate map with ∃ (P5, P6).

### Literals

A literal is a value written in a clause, so that `@eq(n', 0)` compares
with the integer 0 instead of reading a variable named 0. Literals are the
JSON values without null: integers (any integer, not bounded by a machine
word), floats, strings (Unicode), the truth values `true` and `false`,
arrays (ordered lists, not tuples) and objects (records from string keys).

- A float is a finite IEEE 754 binary64, and its zero has no sign. NaN and
  the infinities cannot be written in JSON, and a literal beyond the largest
  float is refused rather than rounded to one. Negative zero is read as
  zero wherever it enters: the literals `-0.0`, `-0e5` and `-1e-400` are
  `0.0`, the integer `-0` is `0`, and a glue's `-0.0` is `0.0` on receipt.
  Refusing it would refuse glues for what they produce routinely (`-x` for
  `x = 0.0`); IEEE 754 already takes `-0.0 == +0.0`; and with no
  arithmetic and no infinities in the language, nothing can observe the
  sign of zero, so reading it as zero loses nothing and keeps one value to
  one encoding.
- Equality on values is structural: two values are equal when they are of
  one kind and their parts are equal. A number with a point or an exponent
  is a float, any other an integer, so `1` and `1.0` are two values, and a
  truth value is no number. With one zero and no NaN, two floats are
  equal exactly when they are equal numbers. Python takes `1 == 1.0` and
  `True == 1`; csdfbmc and every glue compare kinds first.
- A literal is held as its canonical JSON text (`clause.Lit`), so two
  literals are one value exactly when their texts are equal, and it reaches
  a glue in the evaluator protocol as the JSON value it is (P8, P12).
- `true`, `false` and `null` are reserved words and a name does not start
  with a digit, so that a literal is never read as a name (P13).
- A literal adds no free variable (P2), is substituted by nothing (O2, O3)
  and is no path. Permuting IDs (O10) does not permute a literal, so a
  literal holding a symmetric ID refuses symmetry reduction (Q2).
- A literal compared by `@eq` or `@ne` with a variable whose type lists all
  its values, none of them the literal, is refused (O13): the clause would
  be constant, which is a slip, not a meaning.
- A free name that nothing binds - no state variable of the state, no field
  of the event, no ∃ - is refused, never read as a free parameter: a free
  parameter is an environment function, declared and given (P16).
- In the provers (O8) a literal is a constructor of the value type applied
  to pure data, with no axiom: `ValInt`, `ValString`, `ValBool`,
  `ValArray`, `ValDict` and `ValFloat neg sig exp`, the float
  (-1)^neg · sig · 2^exp in its canonical form (sig odd, or the zero
  `ValFloat false 0 0`), which the well-formedness predicate requires, so
  structural equality of the datatype is equality of floats without any
  IEEE 754 library. Isabelle/HOL spells a string as the list of its UTF-8
  bytes.

### Control state

`t at S` says that the instance t is at the state S of its local diagram.
A state is a position, not a value: it is never a hole, never of an environment type
and never permuted by symmetry.

`t at S₁, …, Sₙ` (n ≥ 1) says that t is at one of the states S₁ … Sₙ; with
one state it is `t at S`. The states are listed as the keys of a frame
are, and are distinct names of the local diagram of t's family, none its
start state, which is absence (`@notin` says that). The clause stays a
conjunction: the choice is among the positions of one instance, so no
disjunction of clauses is introduced, and a `constrain` note, conjoined to
every edge of its event, can say it where an edge cannot be split per
state.

`@at` names views of t's local diagram: `t at C`, with C a view
(`CSDF-OBSERVE C = S₁, …, Sₙ`, docs/PROMOTION.md), says that t is at one
of the states of C; it is `t at S₁, …, Sₙ`. A local diagram that declares
no observation has a view of each state but its start state, named after
it, so there `t at S` names the view of the state S alone.

- What it reads: t, and nothing else; the states are names, not variables.
  So free-name extraction (O9), and with it partial-order reduction, cone
  of influence, symmetry and restriction, sees exactly the reads of `t at
  S`.
- Evaluation (O7): it holds when the state of t is among the states. In a
  post that places an instance, csdfbmc takes each state as an option of
  the step, as it takes each value of an ∃.
- Translation (O8): it is the disjunction `csdf_at(t, S₁) ∨ … ∨
  csdf_at(t, Sₙ)` of the state constants, so it needs no lemma of its own;
  the lemma that an instance is at one state at a time covers each state it
  lists.
- Printing and JSON (O12): `@at(t, S₁, …, Sₙ)`; the diagram JSON writes one
  state as `state` and two or more as `states`.

What a clause may read of an instance is bounded three ways, so that
promotion stays a context:

- Reads go downward only. A global diagram reads its local diagrams, an
  outer promotion reads the inner ones, and a clause of a local diagram
  reads only its own instance, because the instances are interleaved (|||)
  and one process does not see another's state. No local diagram reads
  the global diagram or another instance.
- A clause reads data and positions only: values and `at`. It never reads
  what an instance can or cannot do next, its readiness or its refusals;
  a clause that did would make the meaning of a promotion depend on
  refusals of ⟦P♯⟧ in a way no CSP operator does, and promotion would not
  be monotone.
- A clause of the global diagram reads only what the local diagram
  declares as its observation: the declared variables, `at` over the
  declared views, and an instance as the map of its variables when every
  variable is declared. It reads them from the tracker's map, which the public
  events write. Encoding control this way preserves the expanded graph,
  once ρ has forgotten the observations carried, since only transitions
  change it.

Authors write atoms, builtins, ∧ and ∃; tools write ∃ too, when hiding
binds a field or promotion chains two moves. A choice the system makes
nondeterministically is why authors write ∃: `@exists(x : T) (@eq(n', x))`
says that after the step `n` is some value of `T`, and since it names `n'`
it is no forgotten `@eq(n', n)`. Allowing it broke no diagram, a clause
without ∃ meaning what it did. A field computed from the state, such as a
stock check reporting the values it was computed from, still needs no ∃:
an equality builtin determines it (Q5). `!` keeps its meaning of sending a
value already bound at the step; an ∃ never makes a value sent.

An author's ∃ binds a name apart from every name its clause could
otherwise read (a state variable of the source or the target, a field of
the event, an ID of a sync, an environment function the diagram applies)
and from the names of enclosing ∃s, so that no name is read as two things.
A guard is held to the target's variables too, though it reads none of
them, and a global diagram to all of its variables on every clause: one
name stays one thing across the edge and the diagram. This is a rule of the surface only: the bound variable is an index (see
Binding), and a tool's ∃ is held to none of it. Its type is a type form
as a state variable declares one (a name, `any`, or `K ⇸ V`); csdfbmc enumerates it over `TYPES` and refuses `any`, the provers
guard it with the type's predicate, and no axiom is added.

Negation and disjunction are left undefined until an operator needs them;
see the open questions.

### Binding

Names are a surface notation only. Inside the tools, every binder (∃, the
fields of an event, the parameters of a step, the IDs of instances) is
represented without names, by de Bruijn indices or a locally nameless
representation (bound variables as indices, free variables as names).
Substitution, renaming and α-equivalence are then defined once, for every
operator, instead of being handled case by case (P3). Fresh names are
needed only when a clause is printed back (O12), and printing chooses them
so that they capture nothing.

### Livelock analyses

A livelock analysis is stated against failures-divergences, outside ⟦·⟧.
Only operators whose obligation preserves divergence may be used before it:
changes of representation and constructors (for hiding, divergence is part
of what is checked). A constructor used before one must meet its obligation
under failures-divergences, not only =SF; promotion does, since its term
adds only synchronisation and renaming, neither of which introduces τ: the
τ.k.(o, o′) hidden at the outermost diagram are exactly the τ steps of P, made
visible on the way and hidden again. Abstractions and optimisations proven only under ⊑SF
must not be; partial-order reduction preserves divergence only with a cycle
proviso, and must say so before it is used for one.

## Open questions

- Whether a builtin sugar for a free choice, such as `@any(n')` for
  `@exists(x : T) (@eq(n', x))`, earns its place. It is left out until the
  ∃ form proves noisy in real diagrams: it would add a word meaning nothing
  the ∃ does not, and the ∃ already names the type the choice ranges over.

- Translation to logic (O8) and refinement (O11) may need negation; when
  they do, decide whether it belongs to the skeleton.
