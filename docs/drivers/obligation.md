Obligation
==========

Writes a proof obligation over a proof glue's model: the theorem stated
over the binding's initial states, transitions, termination ↓ and
inputs, with the build files the prover's own tool reads.


Outputs it reads
----------------

None beyond the model. The model is the proof glue's binding in the
prover's language, its definitions and DEFS included
(docs/GLUE_PROTOCOL.md, Proof definitions).


Operations on values
--------------------

None: a uniform value or state type the theorem needs is the
obligation's own.


Formats
-------

A directory, new or empty, holding the binding, the obligation and the
build files, built by the prover's own tool in it.


Errors
------

It refuses a directory that is neither new nor empty.


Rationale
---------

A proof reads the same model the other drivers read, so what is proved
is what is checked and animated.
