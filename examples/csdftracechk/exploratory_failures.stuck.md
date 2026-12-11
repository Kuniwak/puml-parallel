# stuck_failures/t000001.json: ACCEPTED when every guard is true

Some run of the diagram performs the trace when every guard is taken as true.
Whether one does in fact depends on the clauses below, whose atoms this tool
does not evaluate. A path never revisits a state within one run of `tau`
edges, so runs going round a `tau` cycle are not listed.

- trace: (none)

## Runs

The trace is one of the diagram iff some run below is feasible, that is, iff
the clauses along it can all hold.

### Run 1

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> idle` (spec.puml:L8) |  | true |

- after step 0: idle (no variables)

Obligation: true

## Refusal 1: `serveCoffee`, `serveTea` after the empty prefix

Each path below reaches a state the diagram may be in after the prefix. The
state refuses them iff every edge listed out of it, each with a guard or a
post, is disabled; this tool does not decide whether one is. The refusal is
one of the diagram iff along some path the clauses can all hold with those
edges disabled.

### Path R1.1: reaches idle

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> idle` (spec.puml:L8) |  | true |

- after step 0: idle (no variables)

Obligation: true

## Prompt

Decide whether every obligation above holds, reading each atom as the
statement its text makes of its holes. Answer HOLDS, or FAILS naming the
first obligation that does not hold and why no valuation satisfies it. A
guard is not true because it is written down: the trace is a trace of the
diagram only if its obligation holds, and each refusal is one of the diagram
only if its obligation holds. HOLDS settles that the trace and each refusal
are; FAILS settles that one is not only for the listed paths, since paths
going round a `tau` cycle are not listed.

# stuck_failures/t000002.json: REJECTED

After `coin` (1 of 1 events) the diagram may be in coffee, paid, tea.
Each has a `tau` edge or an edge for some of `coin`, `serveCoffee`, `serveTea` with no guard
and no post, so the diagram cannot refuse them there, whatever its clauses.

An edge with no guard and no post is taken as enabled, and a false guard
only removes states the diagram may be in.

