Python glue
===========

Implementation notes: how the Python glue, csdfglue-python, meets the
glue protocol (docs/GLUE_PROTOCOL.md). The protocol decides; this file
describes the code.


Implementation
--------------

csdfglue-python runs csdfbmc.python_glue, the Python sources the binary
carries, its interpreter run with the flags of csdfbmc/embed.go.


Options
-------

csdfglue-python, or any glue in Python, refusing `--convention` exits 2 with argparse's
`unrecognized arguments: --convention`.
