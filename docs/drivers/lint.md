Lint
====

Judges a model without exploring it, such as bounding its states by the
product of the sizes of its variables' types, to warn of a state space
too large to explore.


Outputs it reads
----------------

| Output | Definition |
|---|---|
| `sample` | `sample(T) ⊆ values(T)`, finite, per type `T`: the values exploration would draw |
| `edges` | per edge index, the control state it leaves, its event pattern, and the file and line it was drawn at |


Operations on values
--------------------

None.


Formats
-------

Findings as csdflint writes them.


Errors
------

It exits 2 given an option it does not take, naming it.


Rationale
---------

A lint reads the model as every other driver does, so it judges what
the drivers will explore.
