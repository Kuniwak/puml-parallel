# coin_refuse_tea.json: ACCEPTED when every guard is true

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
| 0 | (start) | `[*] --> idle` (spec.puml:L8) |  | true |
| 1 | `coin` | `idle --> paid` (spec.puml:L9) | true | true |

- after step 0: idle (no variables)
- after step 1: paid (no variables)

Obligation: true

## Refusal 1: `serveTea` after `coin`

Each path below reaches a state the diagram may be in after the prefix. The
state refuses them iff every edge listed out of it, each with a guard or a
post, is disabled; this tool does not decide whether one is. The refusal is
one of the diagram iff along some path the clauses can all hold with those
edges disabled.

### Path R1.1: reaches coffee

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> idle` (spec.puml:L8) |  | true |
| 1 | `coin` | `idle --> paid` (spec.puml:L9) | true | true |
| 2 | `tau` | `paid --> coffee` (spec.puml:L11) | true | true |

- after step 0: idle (no variables)
- after step 1: paid (no variables)
- after step 2: coffee (no variables)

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

