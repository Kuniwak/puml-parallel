Witness search
==============

Explores the states of a model breadth first, from its initial states,
within a bound on the number of states, and writes, for each edge and
each end edge it reaches, the shortest trace reaching it.


Outputs it reads
----------------

| Output | Definition |
|---|---|
| `sample` | `sample(T) ⊆ values(T)`, finite, per type `T`: the values exploration draws: a received value only from `inputs(s, c) ∩ sample(T)`, and a value the post leaves open only from the sample of its type |
| `edges` | per edge index, the control state it leaves, its event pattern, and the file and line it was drawn at |


Operations on values
--------------------

Equality and hashing, to tell states apart; writing a value as a literal
of the glue's language, for the traces.


Formats
-------

A trace JSON (README, Trace checking) per edge and end edge reached,
under the directory it is given; their paths on standard output as a TSV
of the column `path`; what has no trace, as warnings on standard error.
Exit status 0 when written, 2 when the search failed.


Errors
------

It exits 2 given an option it does not take, naming it, or a directory
it cannot write, and when the model fails.


Rationale
---------

Breadth first, each trace is a shortest one, which makes a witness easy
to read and to replay.
