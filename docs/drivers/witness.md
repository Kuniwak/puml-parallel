Witness search
==============

Explores the states a model reaches breadth first, as the bounded model
checker does, and writes a trace to each edge of the diagram and to each
end it reaches, the first met, in place of a report.


Interface
---------

| Transport | Usage | Output | Exit status | Conformance cases |
|---|---|---|---|---|
| main, standard streams and files | the built model's main with `--witness DIR`, `-h` | trace JSONs under DIR, their paths as a TSV of the column `path` on stdout, warnings on stderr | 0 written, 2 the search failed | none language-neutral |


Parts of the model it reads
---------------------------

The model (docs/MODEL.md), and the outputs `sample` and `edges` of the
bounded model checker (docs/drivers/bmc.md, Outputs it reads). Of the
binding's operations on values it needs equality and hashing, to
deduplicate states, and writing a value as a literal of the glue's
language, for its traces.


Errors
------

It exits 2 given an option it does not take (its usage), a model emitted
without `sample` or `edges`, naming the output, or a DIR it cannot
write; and when the model fails.


Formats
-------

A trace JSON per edge and per end it reaches, the first met, under DIR
(README, Trace checking); on standard output their paths, a TSV of the
column `path`; warnings on standard error.


Rationale
---------

Maintainability: it reuses the bounded model checker's breadth-first
traversal with its own visitor, the edges a state takes, and its own
folder, the first trace to each edge and end (docs/DRIVERS.md,
Traversal, visitors and folders), so it adds no traversal of its own.
Breadth first, each trace is a shortest one.
