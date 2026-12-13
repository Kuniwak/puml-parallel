Guard judge
===========

Replays traces over a model and says, per trace, which leaves of which
guards its runs cover with which truth values, for judging a coverage
criterion over guards.


Outputs it reads
----------------

| Output | Definition |
|---|---|
| `edges` | per edge index, the control state it leaves, its event pattern, and the file and line it was drawn at |
| `leaves` | `leaves(s, e, v)`, the evaluation of the guard of the edge `e` at the state `s` with the received value `v` (none when `e` receives none), taken or not: per conjunct of the guard, in order, `not-evaluated` (as after a false one), `failed` (as one reading what is missing), or `evaluated` with a truth value per leaf of its truth structure, the structure the `boundaries` request answers (docs/GLUE_PROTOCOL.md, Boundaries), none for a leaf left unevaluated |


Operations on values
--------------------

Reading a literal of the glue's language back as a value, for a trace's
events; equality.


Formats
-------

It reads traces. A trace is a JSON object `{"version": 3, "steps":
[STEP, ...]}`, each STEP `{"event": EVENT}`, EVENT a visible event
written `c` or `c.v` with `v` a literal of the glue's language, and
last, if the trace ends, `{"end": true}` for ✓. It prints one JSON line
per trace, in order:

```
{"trace": NAME, "runs": N, "all": [ITEM, ...], "some": [ITEM, ...]}
ITEM = {"edge": INDEX, "conjunct": N, "leaf": N, "value": BOOL}
```

`runs` is the number of runs of the trace, `all` the items every run
covers, `some` those only some runs cover. A run going on by τ
past the trace's last event counts toward `some` alone. Exit status 0
when judged and printed, 2 when refused.


Errors
------

It exits 2 given a trace it cannot read, naming it; a trace whose runs
exceed its bound on runs, naming it, never judged in part; an edge not
out of the state; and when the model fails.


Rationale
---------

It is asked of many traces at once, so it runs over one batch.
