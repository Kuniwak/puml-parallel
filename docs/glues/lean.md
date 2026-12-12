Lean glue
=========

Implementation notes: how the Lean glue, csdfglue-lean, meets the glue
protocol (docs/GLUE_PROTOCOL.md). The protocol decides; this file
describes the code.


Implementation
--------------

It is csdf/glue/lean, a program of Lean 4, lexing by
`Lean.Parser.tokenFn`.


Building
--------

Build it with `lake build` in csdf/glue/lean of a checkout and put
`.lake/build/bin/leanglue` on the PATH as `leanglue`.
