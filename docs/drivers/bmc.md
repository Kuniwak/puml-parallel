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


Parts of the model it reads
---------------------------

The model (docs/MODEL.md) and the outputs below. Of the binding's
operations on values it needs equality and hashing, to deduplicate
states, and writing a value as a literal of the glue's language, for its
report.


Outputs it reads
----------------

Each is emitted when `emit`'s `with` names it (docs/GLUE_PROTOCOL.md,
Emitted models).

| Output | Definition | Read for |
|---|---|---|
| `sample` | `sample(T) ⊆ values(T)`, finite: the values of the type `T` the exploration draws, as `TYPES` gives them; `inputs` is read within it | every exploration |
| `broken` | `broken(s)`, the names of the invariants of the checks data broken at the state `s`, in the order of the checks data | every exploration |
| `witness` | `witness(s)`, of a state with no step within the sample, the first step a received value outside the sample enables; none when none does | telling a sample's bound from a deadlock |
| `edges` | per edge index, the control state it leaves, its channel and the form of its event, and the file and line it was drawn at, those of its local edge for an edge read from an `!include` | a finding's source line and `--stats` |
| `removed` | per pass over the diagram (`csdfirbmcshrink -cone`), the variables it removed | the report |
| `independent` | the maps whose instances move independently in each control state, with the edges that move one and the received value naming the instance, as `csdfirbmcshrink -por` annotates the diagram | `--por` |
| `symmetric` | the representative of the renamings of a state by the IDs of the types `SYMMETRIC` declares, as `csdfirbmcshrink -symmetry` annotates the diagram | `--symmetry` |
| `counting` | the model counting what each edge takes as it is asked (each value tried and offered to the guard, the conjuncts evaluated, the guard held, each state after the step checked), and what it counted | `--stats` |

A `SYMMETRIC` declaration is the user's assertion; a wrong one makes
`--symmetry` unsound, and `csdflint -checks` judges it.


Errors
------

It exits 2, never exploring, given an option it does not take (its
usage), `--por`, `--symmetry` or `--stats` of a model emitted without the
output each reads, naming the output; and with the trace so far when the
model fails.


Formats
-------

Its report is csdfirbmc's JSON report, on standard output, and its exit
status csdfirbmc's.


Rationale
---------

Consistency: the options, their meaning and the report are csdfirbmc's,
so a user moves between csdfirbmc and a model's checker without
relearning, and a driver of any language claiming the interface is held
to it by the conformance suite.
