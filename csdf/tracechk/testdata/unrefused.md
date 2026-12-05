# trace.tsv: REJECTED

After `p` (1 of 1 events) the diagram may be in B.
B is stable and has an edge for some of `q`, so the diagram cannot refuse them
there when every guard is true: this is not a refusal of the diagram.

A false guard disables its edge, so the diagram may still refuse them when
some guard is false; this tool does not decide that.

