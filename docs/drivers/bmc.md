Bounded model checker
=====================

Explores the states of a model breadth first, from its initial states,
within a bound on the number of states, and reports the deadlocks and
the broken invariants it finds, each with a shortest trace reaching it.


Outputs it reads
----------------

| Output | Definition |
|---|---|
| `sample` | `sample(T) ⊆ values(T)`, finite, per type `T`: the values exploration draws: a received value only from `inputs(s, c) ∩ sample(T)`, and a value the post leaves open only from the sample of its type |
| `broken` | `broken(s)`, the names of the invariants of the checks data that the state `s` breaks, in the order of the checks data |
| `witness` | `witness(s)`, of a state with no step within the sample: some `(e, v, s')` with `s −e,c.v→ s'` and `v` outside the sample, if any |
| `edges` | per edge index, the control state it leaves, its event pattern, and the file and line it was drawn at |
| `removed` | per pass over the diagram, the variables it removed |
| `independent` | per control state, the maps whose instances move independently, the edges moving one, and the received value naming the instance |
| `symmetric` | `symmetric(s)`, the representative of the renamings of `s` by the IDs of the types the checks data declares symmetric |
| `counting` | the work each edge does as it is asked (values tried, conjuncts evaluated, guards held, post-states checked), and the counts so far |

A symmetric declaration is the user's assertion: a wrong one makes the
reduction by `symmetric` unsound.


Findings
--------

- A state with no step within the sample, and no ✓, is reported as a
  **deadlock** only when `witness` gives none: no step exists even
  outside the sample. Otherwise it is reported as reaching the sample's
  bound, with the witness.
- A state the bound on the number of states cut off is not explored and
  is not a deadlock; the report says the exploration was truncated.
- A state `broken` names invariants of is a **violation** of each.


Operations on values
--------------------

Equality and hashing, to tell states apart; writing a value as a literal
of the glue's language, for the report.


Formats
-------

csdfirbmc's JSON report on standard output. Exit status 0 when it found
nothing, 1 when it found any finding above, 2 when it could not explore.


Dumps
-----

On SIGINT or SIGTERM it stops at the boundary of a batch of the
breadth-first order and prints the report of what it found; asked to, it
writes a dump of its walk, the same encoding in every language, carrying
the model's identity. A later run takes up a dump only of a model of the
same identity, and only with the same options changing what states are
met or what is counted; a bound raised takes a truncated walk further.


Errors
------

It exits 2, before exploring, given an option it does not take, naming
it, or given a reduction whose output the model was emitted without
(`independent`, `symmetric`, `counting`), naming the output. It exits 2
when the model fails, with the trace to the state.


Rationale
---------

Consistency: its options, report and exit status are csdfirbmc's, so a
user moves between the two without relearning. Telling a sample's bound
from a deadlock by `witness` keeps a finding true of the model, not of
its sample.
