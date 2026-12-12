Bounded model checker
=====================

Explores the states a model reaches breadth first, within a bound, and
reports the deadlocks and the broken invariants it finds, each with its
shortest trace, as csdfirbmc does. It claims csdfirbmc's report
interface (docs/DRIVERS.md, Recommendations).


Interface
---------

| Transport | Usage | Output | Exit status | Conformance cases |
|---|---|---|---|---|
| main, standard streams | the built model's main, `-h` | csdfirbmc's JSON report on stdout | 0 nothing found, 1 a deadlock or a broken invariant, 2 could not explore | the conformance suite: a report expected per case |

A precondition error of the model (docs/MODEL.md, Preconditions) stops
the exploration with exit 2, naming the edge's line, the hint, the key
and the state, with the trace to the state.


Parts of the model it reads
---------------------------

Every part of core and checked, `edges` for a finding's source line and
`--stats`, `removed` for the report, `independent` for `--por`,
`symmetric` for `--symmetry`, and `counting` for `--stats`. Of the
binding's operations on values it needs equality and hashing, to
deduplicate states, and writing a value as a literal of the glue's
language, for its report.


Formats
-------

Its report is csdfirbmc's JSON report, on standard output, and its exit
status csdfirbmc's.


Further: Lint
-------------

A lint of the state space reads core and does not explore: the product
of the sizes of the values of the variables' types bounds the states. A
lint that explores is a driver of a traversal, a visitor and a folder
(docs/DRIVERS.md, Traversal, visitors and folders), as this one is.


Rationale
---------

Consistency: the options, their meaning and the report are csdfirbmc's,
so a user moves between csdfirbmc and a model's checker without
relearning, and a driver of any language claiming the interface is held
to it by the conformance suite.
