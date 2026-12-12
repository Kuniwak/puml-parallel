Witness search
==============

Explores the states a model reaches breadth first, as the bounded model
checker does, and writes a trace to each edge of the diagram and to each
end it reaches, the first met, in place of a report.


Interface
---------

| Transport | Arguments | Output | Exit status | Conformance cases |
|---|---|---|---|---|
| main, standard streams and files | `--witness DIR`, `--max-states`, `--jobs` | trace JSONs under DIR, their paths as a TSV of the column `path` on stdout, warnings on stderr | 0 written, 2 the search failed | none language-neutral (#690) |


Parts of the model it reads
---------------------------

Core, and `edges` to tell the edges apart. Of the binding's operations
on values (docs/models/README.md, Values, states and events) it needs equality and hashing,
to deduplicate states, and writing a value as a literal of the glue's
language, for its traces.


Options and refusals
--------------------

It takes `--witness DIR`, `--max-states` and `--jobs`, and refuses every
other option with exit 2, naming it; the bounded model checker's options
it does not take are named as the options of another driver. csdfirbmc
does not take `--witness`.


Formats
-------

A trace JSON per edge and per end it reaches, the first met, under DIR
(README, Trace checking); on standard output their paths, a TSV of the
column `path`; warnings on standard error.


Rationale
---------

Maintainability: it reuses the bounded model checker's breadth-first
traversal with its own visitor, the edges a state takes, and its own
folder, the first trace to each edge and end (docs/drivers/README.md,
Traversal, visitors and folders), so it adds no traversal of its own.
Breadth first, each trace is a shortest one.
