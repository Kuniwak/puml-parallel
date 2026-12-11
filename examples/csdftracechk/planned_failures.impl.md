# spec_nonfailures/t000001.json: ABSENT

After the empty prefix (0 of 0 events) the diagram may be in idle.
Each has a `tau` edge or an edge for some of `coin` with no guard
and no post, so the diagram cannot refuse them there, whatever its clauses.

An edge with no guard and no post is taken as enabled, and a false guard
only removes states the diagram may be in.

# spec_nonfailures/t000002.json: ABSENT

After `coin` (1 of 1 events) the diagram may be in paid.
Each has a `tau` edge or an edge for some of `serveCoffee`, `serveTea` with no guard
and no post, so the diagram cannot refuse them there, whatever its clauses.

An edge with no guard and no post is taken as enabled, and a false guard
only removes states the diagram may be in.

# spec_nonfailures/t000003.json: ABSENT

After `coin` (1 of 2 events) the diagram may be in paid.
None of them has an edge for `serveCoffee`, so no run of the diagram performs the trace
even when every guard is true: this is not a trace of the diagram. A false
guard only removes runs, so it is none whatever the clauses.

- visible events enabled at these states: `serveTea`

# spec_nonfailures/t000004.json: ABSENT

After `coin`, `serveTea` (2 of 2 events) the diagram may be in idle.
Each has a `tau` edge or an edge for some of `coin` with no guard
and no post, so the diagram cannot refuse them there, whatever its clauses.

An edge with no guard and no post is taken as enabled, and a false guard
only removes states the diagram may be in.

