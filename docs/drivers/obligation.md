Obligation (planned, #529, #693)
================================

States the proof obligations of a diagram over its emitted model in a
prover's language, and writes them with the build files (ROOT,
lakefile). #693 fills in this record.


Interface
---------

To be decided with its implementation (#693).


Parts of the model it reads
---------------------------

The emitted theory `Csdf_Diagram`, `Init` and `T` (docs/models/README.md,
Language bindings, Isabelle and Lean). It generates the uniform state
type a proof needs (#512).


Options and refusals
--------------------

To be decided with its implementation (#693).


Formats
-------

To be decided with its implementation (#693).


Rationale
---------

Consistency: as every driver, it owns its entry point and build step
(docs/drivers/README.md, What a driver is).
