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
| `sample` | `sample(T) ⊆ values(T)`, finite, per type `T`: the list the type's sample function of DEFS gives |
| `broken` | `broken(s)`, the names of the invariants of the checks data that the state `s` breaks, in the order of the checks data |
| `witness` | `witness(s)`, of a state with no step within the sample: some step `s −e,a→ s'` taking a value outside the sample, received or left open by the post, if any |
| `edges` | per edge index, the control state it leaves, its event pattern, and the file and line it was drawn at |
| `removed` | per pass over the diagram, the variables it removed |
| `independent` | per control state, the maps whose instances move independently, the edges moving one, and the received value naming the instance |
| `symmetric` | `symmetric(s)`, the representative of the renamings of `s` by the IDs of the types the checks data declares symmetric |
| `counting` | per edge, how much work the model did at it as it was asked |

Exploration draws a value received on `c` only from
`inputs(s, c) ∩ sample(T)`, `T` the type of `c`'s value, and a value the
post leaves open only from `sample(T)`, `T` its variable's type.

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
 "deadlocks": [{AT, TRACE}, ...],
 "bound_reached": [{"witness": TEXT, AT, TRACE}, ...],
 "violations": [{"invariant": NAME, AT, TRACE}, ...],
 "left_out": [NAME, ...], "removed": {PASS: [NAME, ...], ...},
 "reductions": [NAME, ...], "stats": [STAT, ...]}

AT    = "at": {"state": NAME, "values": [VALUE, ...], "ghosts": {NAME: VALUE, ...}}
TRACE = "trace": [EVENT, ...]
STAT  = {"edge": TEXT, "index": INDEX, COUNT: N, ...}
```

- `states` is the number of states explored; `truncated` says the bound
  on the number of states, `bound`, stopped the exploration.
- `at` gives the control state, the values of its variables in
  declaration order and the ghosts by name; `trace` the events reaching
  it, each written as text. `witness` is the witness's step as text.
- `left_out` names the variables the reductions left out, `removed`
  those each pass removed, and `reductions` the reductions used.
- `stats`, present only with `counting`, gives per edge each count
  `counting` keeps, by its name.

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
