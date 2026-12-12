Python glue
===========

Implementation notes: how the Python glue, csdfglue-python, meets the
glue protocol (docs/glues/README.md). The protocol decides; this file
describes the code.


Implementation
--------------

csdfglue-python runs csdfbmc.python_glue, the Python sources the binary
carries. It runs its interpreter with `-I`, which adds `-P` and leaves
the current directory off `sys.path`, to the `-E -s` the launcher gives
(csdfbmc/embed.go).


Options
-------

csdfglue-python, or any glue in Python, refusing `--convention` exits 2 with argparse's
`unrecognized arguments: --convention`.
