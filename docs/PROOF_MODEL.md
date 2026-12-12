The proof model
===============

Status: decided (2026-12-10, #529).
Implemented: steps 2 to 7 of Implementation order: the base libraries
(csdf/proofmodel), `emit` and `obligation` in every proof glue, and the
tools of Tools. The rest is planned; until step 8 the obligation tools
given `-target` work as README.md and docs/GLUE_COMMANDS.md (Proof
definitions) describe. This is a design record.


Context
-------

A diagram's meaning is written three times today:

- the compiled model (docs/COMPILED_MODEL.md), whose state is
  csdf/bmc/model `State`: the control state, the values of the
  variables and the ghosts;
- csdf/obligationir's per-diagram datatype, one constructor per control
  state carrying its variables (`st` in `Livelock_Obligation.thy`), with
  `init`, `step`, an inductive `reachable` and `tau_step`;
- the CSP-Prover process of csdfrefinement
  (csdf/obligationir/isabelle/refinement.go), stated over the one
  flattened diagram, as the livelock obligation is.

The obligation tools (csdflivelockfree, csdfrefinement, obligationirc)
build obligationir in Go and print it by three Go backends (isabelle,
lean, irjson), chosen by `-target`. A proof glue (csdfglue-isabelle,
csdfglue-lean, csdfglue-*-noprover, csdf/glue/noprover) answers only
`defs` and `define`; the shape of the theory is Go's. Every spelling of a
prover lives in Go (csdf/obligationir, spell.go), while a program glue
writes its own language's model by `emit` (docs/GLUE_COMMANDS.md,
Emitted models; #515 step 1.5, #600, which writes the transitions as Go
code and refuses an unhandled shape by name).

The obligation tools read `types` of checks data of `csdf-checks` 1 to
define a type of the skeleton, the samples BMC walks among them; a BMC
reads checks data of version 2, whose types and ghosts' initial values
are functions of the glue's DEFS (docs/GLUE_COMMANDS.md, Checks data and
checks code; #606).

CONTRIBUTING.md puts Consistency first: a proof glue is a glue as any
other, answering the requests every glue answers, and a prover is added
as a glue, not as a backend of the tools.


Decision
--------

### What a proof glue receives

A proof glue provides `emit`, the request a program glue answers, of the
same shape:

```
{"op": "emit", "diagram": IR, "checks": CHECKS}
-> {"files": {PATH: TEXT, ...}}
```

It answers with the model theory (Isabelle) or module (Lean) as files by
path: the diagram's model in the base library's vocabulary (The model).
The model is written in `Csdf_Diagram`, or in the theory the optional
field `"theory"` names, `Csdf_Spec` or `Csdf_Impl`, the sides of a
refinement; another is refused.
A shape it does not translate yet is refused by name, as the Go `emit`
refuses one (docs/GLUE_COMMANDS.md, Emitted models). The reference Go
glue's translation (csdf/glue/noprover, csdfglue-*-noprover) is the
conformance oracle the other proof glues are tested against.

Rationale. Consistency: one request shape for every glue; a form
normalised in Go would keep a second, Go-defined encoding of the
diagram. Maintainability: a prover's spelling lives in its glue only.

### The model

Each proof glue carries a fixed base library, the same for every
diagram. It defines:

- one generic **state**, of the control state, the values of the
  variables and the ghosts, as `model.State` lays it out, and one
  generic **event** type (channel and field values, `tau`, and the
  termination of an end edge);
- `reach`, defined once as the inductive closure of `T` from `Init`.

It is csdf/proofmodel: `Csdf_Model.thy` and `CsdfModel.lean`, importing
the base theory of values, define `csdf_state` (`csdf_control`,
`csdf_vars`, `csdf_ghosts`; a variable holds a `val`), `csdf_event`
(`Csdf_Event`, `Csdf_Tau`, `Csdf_Tick`) and `csdf_reach Init T`, `T` a
set of triples. A type of DEFS is a `val set` constraining `Init` and
`T` (Types).

Per diagram, `emit` defines:

- `Init`, a set of states (the start edge's post);
- `T ⊆ S × E × S`, a relation, possibly infinite: an edge's guard and
  post read as the pairs of states they admit, whatever the post mode
  (docs/NEXT_STATE_FUNCTIONS.md, Proofs);
- `Ends`, the states an end edge leaves: termination is no transition
  of `T`, so no state stands for it (#442), and `terminated s` below is
  `s ∈ Ends`;
- the atoms and functions as DEFS defines them (`define`, as today).

The reference glue writes them as `csdf_init`, `csdf_trans` and
`csdf_ends` in the theory, or module, `Csdf_Diagram`, beside the base
library, of the atoms' text with each hole the value it reads
(`csdf_vars s ! i` of the variable `i` of the state, a field received
bound in its type's set). A variable or a field of the type `T` is in the
`val set` the checks data names (`"types": {"T": NAME}`, a name of
DEFS). Planned (step 7): a refinement emits two diagrams, so the theory
is then named after each.

The functions of the environment are left open: locale parameters in
Isabelle, `variable`s in Lean (`csdf_env_k`, the k-th function of the
checks data's `environment` in the order of their names). A theorem about the model holds for every
environment, not for one sample of it.

Rationale. Consistency: one state layout, the compiled model's, in
programs and proofs alike; `reach` is the livelock skeleton's
`reachable`, derived from that layout instead of obligationir's per-state
`st`. Maintainability: what every diagram shares is written once in the
library, not generated per diagram. Functionality: an open environment
makes a proof a claim about every environment, as the obligation tools
state today.

### Types

A type of the model is defined by DEFS, written as the prover writes a
type (`datatype`, `inductive`), never from the checks data and never
from a BMC sample (#606 moved type definitions, samples and ghosts'
initial values into each language's DEFS). A proof glue's DEFS need give
no sample; a value the glue needs and DEFS does not give is refused when
asked.

Rationale. Consistency: every glue reads its types from its own DEFS, as
the Go glue answers `TypeValues("T")`. Functionality: no sample, a bound
of exploration, can leak into a theorem's meaning.

### Obligations

A proof glue answers a new request, `obligation`:

```
{"op": "obligation", "kind": KIND, "mode": MODE, "diagrams": [IR, ...], "checks": CHECKS}
-> {"files": {PATH: TEXT, ...}}
```

`kind` is one of `invariant`, `deadlock-free`, `livelock-free` and
`refinement`; `mode` (`trace`, `stable-failure`,
`failures-divergence`, as `-m` spells them) is given for `refinement` only, which takes two
diagrams, the Spec first. The answer is the theorem, importing the model
theories `emit` writes, and the build files (`ROOT`, `lakefile.toml`).
No tool names a prover: the glue is chosen by `-prover LANG=CMD` as
today, and `-target` goes (Removed at the major release).

The statements, over `reach`, `T` and `Init` of the base library:

| Kind | Statement |
|---|---|
| `invariant` | `∀s. reach s ⟶ inv s`, for each invariant of the checks |
| `deadlock-free` | `∀s. reach s ⟶ terminated s ∨ (∃e s'. T s e s')` |
| `livelock-free` | `wf_on (Collect reach) tau⁻¹`, `tau` the restriction of `T` to `tau` events |
| `refinement`, `trace` | the traces of the Impl are a subset of those of the Spec |
| `refinement`, `stable-failure` | the stable failures of the Impl are a subset of those of the Spec, and its traces of the Spec's |
| `refinement`, `failures-divergence` | `stable-failure`, and `livelock-free` of each side |

An invariant of the checks data names by `holds` a predicate of DEFS
over a state (`Holds :: csdf_state ⇒ bool`, `Holds : csdf_state → Prop`);
the theorems are `invariant_0`, `invariant_1`, … in the order of the
invariants, `deadlock_free`, `livelock_free`, and of a refinement
`refines_t` (`trace`), `refines_f` (`stable-failure`) and `refines_f`,
`spec_livelock_free` and `impl_livelock_free` (`failures-divergence`),
in the theory `Csdf_Obligation`: in Isabelle in the locale of the model
(`context csdf_diagram`), or of a refinement in
`locale csdf_refinement = Spec: Csdf_Spec.csdf_diagram … + Impl: Csdf_Impl.csdf_diagram …`
sharing the environment; in Lean over the definitions of the model
modules, each applied to the functions of the environment it calls.

A simulation between the two models is not a statement of refinement:
it is a lemma, a method of proving the inclusion, which a glue's library
may offer.

Rationale. Consistency: refinement means what docs/CLAUSE_DESIGN.md
says a diagram means, the stable failures model; FD is reduced as
csdfrefinement reduces it today, the F inclusion plus livelock freedom of
each side. A simulation would refuse true refinements. Maintainability:
the statement is the glue's, as the model is, so no tool keeps a
prover's spelling.

### Tools

One tool per property, as today: csdflivelockfree and csdfrefinement,
plus csdfdeadlockfree and csdfinvariant. Each sends `defs`, `emit` and
`obligation` to the proof glue and writes the answers under `-o DIR`, a
directory new or empty, as csdfiremit writes an emitted model. Nothing
is built. The glue is the one `-prover LANG=CMD` names, of the diagrams'
language, whose markers it reads, and the checks data, of `csdf-checks`
2, is `-checks FILE`; all three are required. csdflivelockfree and
csdfrefinement take this path when given `-prover` and no `-target`,
and the old one otherwise until step 8; csdfdeadlockfree and
csdfinvariant have only this one.

Rationale. Consistency: the tools of one property each, as the existing
two; the output directory as csdfiremit's. Maintainability: a tool knows
no prover.

### Composition

A composed system is proved over its flattened diagram, as the
obligations and the CSP-Prover process are stated today
(csdf/obligationir/isabelle/refinement.go). Compositional lemmas, of a
property of the parts giving one of the whole, may be added to the
glues' libraries later.

Rationale. Consistency: the meaning of a composition is the flattened
diagram's (docs/CLAUSE_DESIGN.md), so a proof states nothing else.
Maintainability: no proof structure of its own for composition.

### Removed at the major release

- obligationir's Go backends (`isabelle`, `lean`, `irjson`);
- `obligationirc`;
- `-target` of the obligation tools;
- the `ir-json` target.

The prover-agnostic form is the diagram IR with the checks; another
prover is added as a glue.

Rationale. Consistency: one prover-agnostic form, the one every glue
reads. Maintainability: the Go spellings of two provers go.

### The CSP-Prover bridge

The first stage states refinement as inclusion only. A later, separate
change adds a bridge from the base library's model to CSP-Prover, in
Isabelle and in Lean (lean-csp-prover) alike, so a refinement may be
proved by CSP-Prover's laws.

Rationale. Maintainability: inclusion needs no process algebra, so the
bridge is a separate step. Consistency: both provers get it together.


Implementation order
--------------------

1. This record, and the notes in docs/GLUE_COMMANDS.md and
   docs/COMPILED_MODEL.md.
2. The base library of each prover, checked by the prover, and the
   reference Go glue's `emit` for the plain shapes (formula guards and
   posts, end edges, types, ghosts, the environment), every other shape
   refused by name, with conformance cases.
3. The Isabelle ML glue's `emit`.
4. The Lean glue's `emit`.
5. `obligation` in every proof glue; csdflivelockfree moves onto it,
   re-proving the existing testdata.
6. csdfdeadlockfree and csdfinvariant.
7. csdfrefinement onto inclusion, the existing `refines_f` and the
   reverse proved false ported.
8. The Go backends, obligationirc and `-target` removed (major release).
9. The CSP-Prover bridge, Isabelle and Lean.
10. The shapes in step with #515 step 1.5: promotion, `∃` and
    `any_value`, the builtins, next-state-func posts and input functions
    (docs/NEXT_STATE_FUNCTIONS.md, revised by #651).
11. Joined with #515 steps 5.1 and 5.2: the definitions of step 3
    exported and tested against the Go model.

Depends on #606 (types in DEFS) and #600 (#515 step 1.5).


Consequences
------------

- A proof glue answers `emit` as a program glue does; a prover is added
  by shipping a glue, and no tool knows a prover by name.
- A diagram's meaning has one state layout, the compiled model's, in
  programs and proofs.
- A theorem holds for every environment, and no type in it comes from a
  BMC sample.
- Until step 8, `-target`, `ir-json` and obligationirc work as README.md
  describes.
