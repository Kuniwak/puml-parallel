Bounded model checker
=====================

Explores the states of a model breadth first, from its initial states,
within a bound on the number of states, and reports the deadlocks, the
states reaching the sample's bound and the broken invariants it finds,
each with a shortest trace reaching it.


Outputs it reads
----------------

| Output | Definition |
|---|---|
| `sample` | `sample(T) ⊆ values(T)`, finite, per type `T`: the values exploration draws. A received value is drawn only from `inputs(s, c) ∩ sample(T)`, and a value the post leaves open only from the sample of its type |
| `broken` | `broken(s)`, the names of the invariants of the checks data that the state `s` breaks, in the order of the checks data |
| `witness` | `witness(s)`, of a state with no step within the sample: some `(e, v, s')` with `s −e,c.v→ s'` and `v` outside the sample, if any |
| `edges` | per edge index, the control state it leaves, its event pattern, and the file and line it was drawn at |
| `removed` | per pass over the diagram, the variables it removed |
| `independent` | per control state, the maps whose instances move independently, the edges moving one, and the received value naming the instance |
| `symmetric` | `symmetric(s)`, the representative of the renamings of `s` by the IDs of the types the checks data declares symmetric |
| `counting` | per edge, how much work the model did at it as it was asked |

A symmetric declaration is the user's assertion: a wrong one makes the
reduction by `symmetric` unsound.


Operations on values
--------------------

Equality and hashing, to tell states apart; writing a value as a literal
of the glue's language, for the report.


Formats
-------

A JSON report on standard output:

```
{"states": N, "truncated": BOOL, "bound": N,
 "deadlocks": [FINDING, ...], "bound_reached": [FINDING, ...],
 "violations": [FINDING, ...], ...}
```

A FINDING gives the control state, the values of the variables and the
ghosts, and the trace of events reaching it; one in `bound_reached` also
gives its witness, and one in `violations` the invariant. `truncated`
says the bound on the number of states stopped the exploration. Further
keys report the reductions used, what each pass removed and the counts.
Exit status 0 when it found nothing, 1 when it found any finding, 2 when
it could not explore.


Errors
------

It exits 2, before exploring, given a reduction whose output the model
was emitted without (`independent`, `symmetric`, `counting`), naming
the output. It exits 2 when the model fails, with the trace to the state.


Findings
--------

- A state with no step within the sample, and no ✓, is a **deadlock**
  only when `witness` gives none: no step exists even outside the
  sample. Otherwise it is a finding of its own, reaching the sample's
  bound, with the witness.
- A state the bound on the number of states cut off is not explored and
  is not a deadlock.
- A state `broken` names invariants of is a **violation** of each.


Dumps
-----

Stopped by a signal, it reports what it found. It may write a dump of
its walk, the same encoding in every language, carrying the model's
identity. A dump is taken up only by a model of the same identity, and
only with the same choices of what states are met or counted; a bound
raised takes a truncated walk further.


Rationale
---------

Telling a sample's bound from a deadlock by `witness` keeps a finding
true of the model, not of its sample.
