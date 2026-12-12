Python glue
===========

Implementation notes: how the Python glue, csdfglue-python, meets the
glue protocol (docs/GLUE_PROTOCOL.md). The protocol decides; this file
describes the code.


Implementation
--------------

csdfglue-python runs csdfbmc.python_glue, the Python sources the binary
carries. The rule (docs/GLUE_PROTOCOL.md, Default glues) is that it runs
its interpreter isolated from the current directory and from the user's
site directory: with `-I`, which also implies `-E`, `-s` and `-P`.
Today the launcher gives `-E -s -B -c` (csdfbmc/embed.go): without `-I`
or `-P` the current directory is not kept off `sys.path`, a gap to
close.


Options
-------

csdfglue-python, or any glue in Python, refusing `--convention` exits 2 with argparse's
`unrecognized arguments: --convention`.
