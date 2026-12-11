# trace.json: REJECTED

After the empty prefix (0 of 0 events) the diagram may be in A.
None of them is stable.
Each has a `tau` edge or an edge for some of `x` with no guard
and no post, so the diagram cannot refuse them there, whatever its clauses.

An edge with no guard and no post is taken as enabled, and a false guard
only removes states the diagram may be in.

