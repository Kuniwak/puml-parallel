Witness search
==============

Explores the states of a model breadth first, from its initial states,
within a bound on the number of states, and writes, for each edge and
each end edge it reaches, the shortest trace reaching it.


Outputs it reads
----------------

| Output | Definition |
|---|---|
| `sample` | `sample(T) ⊆ values(T)`, finite, per type `T`: the list the type's sample function of DEFS gives |
| `edges` | per edge index, the control state it leaves, its event pattern, and the file and line it was drawn at |

Exploration draws a value received on `c` only from
`inputs(s, c) ∩ sample(T)`, `T` the type of `c`'s value, and a value the
post leaves open only from `sample(T)`, `T` its variable's type.


Operations on values
--------------------

Equality and hashing, to tell states apart; writing a value as a literal
of the glue's language, for the traces.


Formats
-------

A trace is a JSON object `{"version": 3, "steps": [STEP, ...]}`, each
STEP `{"event": EVENT}`, EVENT a visible event written `c` or `c.v` with
`v` a literal of the glue's language, and last, if the trace ends,
`{"end": true}` for ✓. One trace per edge and end edge reached, each a
file under the directory it writes; their paths on standard output, one
per line under the header `path`; what has no trace, as warnings on
standard error. Exit status 0 when written, 2 when the search failed.


Errors
------

It exits 2 given a directory it cannot write, and when the model fails.


Rationale
---------

Breadth first, each trace is a shortest one, which makes a witness easy
to read and to replay.
