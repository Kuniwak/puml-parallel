Proof glues without a prover
============================

Implementation notes: how csdfglue-isabelle-noprover and csdfglue-lean-
noprover meet the glue protocol (docs/GLUE_PROTOCOL.md). The protocol
decides; this file describes the code.


Implementation
--------------

They are csdf/glue/noprover, written in Go, the reference the Isabelle
and Lean glues are tested against.
