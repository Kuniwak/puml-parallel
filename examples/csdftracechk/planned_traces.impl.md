# spec_nontraces/t000001.json: ABSENT

After the empty prefix (0 of 1 events) the diagram may be in idle.
None of them has an edge for `serveCoffee`, so no run of the diagram performs the trace
even when every guard is true: this is not a trace of the diagram. A false
guard only removes runs, so it is none whatever the clauses.

- visible events enabled at these states: `coin`

# spec_nontraces/t000002.json: ABSENT

After the empty prefix (0 of 1 events) the diagram may be in idle.
None of them has an edge for `serveTea`, so no run of the diagram performs the trace
even when every guard is true: this is not a trace of the diagram. A false
guard only removes runs, so it is none whatever the clauses.

- visible events enabled at these states: `coin`

# spec_nontraces/t000003.json: ABSENT

After `coin` (1 of 2 events) the diagram may be in paid.
None of them has an edge for `coin`, so no run of the diagram performs the trace
even when every guard is true: this is not a trace of the diagram. A false
guard only removes runs, so it is none whatever the clauses.

- visible events enabled at these states: `serveTea`

# spec_nontraces/t000004.json: ABSENT

After `coin` (1 of 3 events) the diagram may be in paid.
None of them has an edge for `serveCoffee`, so no run of the diagram performs the trace
even when every guard is true: this is not a trace of the diagram. A false
guard only removes runs, so it is none whatever the clauses.

- visible events enabled at these states: `serveTea`

# spec_nontraces/t000005.json: ABSENT

After `coin` (1 of 3 events) the diagram may be in paid.
None of them has an edge for `serveCoffee`, so no run of the diagram performs the trace
even when every guard is true: this is not a trace of the diagram. A false
guard only removes runs, so it is none whatever the clauses.

- visible events enabled at these states: `serveTea`

# spec_nontraces/t000006.json: ABSENT

After `coin`, `serveTea` (2 of 3 events) the diagram may be in idle.
None of them has an edge for `serveCoffee`, so no run of the diagram performs the trace
even when every guard is true: this is not a trace of the diagram. A false
guard only removes runs, so it is none whatever the clauses.

- visible events enabled at these states: `coin`

# spec_nontraces/t000007.json: ABSENT

After `coin`, `serveTea` (2 of 3 events) the diagram may be in idle.
None of them has an edge for `serveTea`, so no run of the diagram performs the trace
even when every guard is true: this is not a trace of the diagram. A false
guard only removes runs, so it is none whatever the clauses.

- visible events enabled at these states: `coin`

