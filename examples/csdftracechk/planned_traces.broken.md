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

# spec_nontraces/t000003.json: PRESENT

Some run of the diagram performs the trace when every guard is taken as true.
Whether one does in fact depends on the clauses below, whose atoms this tool
does not evaluate. A path never revisits a state within one run of `tau`
edges, so runs going round a `tau` cycle are not listed.

- trace: `coin`, `coin`

## Runs

The trace is one of the diagram iff some run below is feasible, that is, iff
the clauses along it can all hold.

### Run 1

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> idle` (broken.puml:L7) |  | true |
| 1 | `coin` | `idle --> paid` (broken.puml:L8) | true | true |
| 2 | `coin` | `paid --> paidTwice` (broken.puml:L9) | true | true |

- after step 0: idle (no variables)
- after step 1: paid (no variables)
- after step 2: paidTwice (no variables)

Obligation: true

## Absence

The trace with its refusals is expected to be absent from the diagram, and
every obligation above holds whatever the clauses: it is present.

# spec_nontraces/t000004.json: ABSENT

After `coin` (1 of 3 events) the diagram may be in paid.
None of them has an edge for `serveCoffee`, so no run of the diagram performs the trace
even when every guard is true: this is not a trace of the diagram. A false
guard only removes runs, so it is none whatever the clauses.

- visible events enabled at these states: `coin`, `serveTea`

# spec_nontraces/t000005.json: ABSENT

After `coin` (1 of 3 events) the diagram may be in paid.
None of them has an edge for `serveCoffee`, so no run of the diagram performs the trace
even when every guard is true: this is not a trace of the diagram. A false
guard only removes runs, so it is none whatever the clauses.

- visible events enabled at these states: `coin`, `serveTea`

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

