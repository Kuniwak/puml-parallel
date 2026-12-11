# spec_nonfailures/t000001.json: ABSENT

After the empty prefix (0 of 0 events) the diagram may be in idle.
Each has a `tau` edge or an edge for some of `coin` with no guard
and no post, so the diagram cannot refuse them there, whatever its clauses.

An edge with no guard and no post is taken as enabled, and a false guard
only removes states the diagram may be in.

# spec_nonfailures/t000002.json: PRESENT

Some run of the diagram performs the trace when every guard is taken as true.
Whether one does in fact depends on the clauses below, whose atoms this tool
does not evaluate. A path never revisits a state within one run of `tau`
edges, so runs going round a `tau` cycle are not listed.

- trace: `coin`

## Runs

The trace is one of the diagram iff some run below is feasible, that is, iff
the clauses along it can all hold.

### Run 1

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> idle` (stuck.puml:L6) |  | true |
| 1 | `coin` | `idle --> paid` (stuck.puml:L7) | true | true |

- after step 0: idle (no variables)
- after step 1: paid (no variables)

Obligation: true

## Refusal 1: `serveCoffee`, `serveTea` after `coin`

Each path below reaches a state the diagram may be in after the prefix. The
state refuses them iff every edge listed out of it, each with a guard or a
post, is disabled; this tool does not decide whether one is. The refusal is
one of the diagram iff along some path the clauses can all hold with those
edges disabled.

### Path R1.1: reaches paid

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> idle` (stuck.puml:L6) |  | true |
| 1 | `coin` | `idle --> paid` (stuck.puml:L7) | true | true |

- after step 0: idle (no variables)
- after step 1: paid (no variables)

Obligation: true

## Absence

The trace with its refusals is expected to be absent from the diagram, and
every obligation above holds whatever the clauses: it is present.

# spec_nonfailures/t000003.json: ABSENT

After `coin` (1 of 2 events) the diagram may be in paid.
None of them has an edge for `serveCoffee`, so no run of the diagram performs the trace
even when every guard is true: this is not a trace of the diagram. A false
guard only removes runs, so it is none whatever the clauses.

- visible events enabled at these states: (none)

# spec_nonfailures/t000004.json: ABSENT

After `coin` (1 of 2 events) the diagram may be in paid.
None of them has an edge for `serveTea`, so no run of the diagram performs the trace
even when every guard is true: this is not a trace of the diagram. A false
guard only removes runs, so it is none whatever the clauses.

- visible events enabled at these states: (none)

