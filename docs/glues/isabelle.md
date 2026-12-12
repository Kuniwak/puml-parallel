Isabelle glue
=============

Implementation notes: how the Isabelle glue, csdfglue-isabelle, meets
the glue protocol (docs/GLUE_PROTOCOL.md). The protocol decides; this
file describes the code.


Implementation
--------------

It is csdf/glue/isabelle, a program of Isabelle/ML. Its supported
releases are `isabelle.Releases`, and it reads atoms by
`Syntax.tokenize` and `Syntax.parse_term`.
