# coin_tea.json: REQUIREMENT FAILS

Some run of the diagram performs the trace when every guard is taken as true.
Whether one does in fact depends on the clauses below, whose atoms this tool
does not evaluate. A path never revisits a state within one run of `tau`
edges, so runs going round a `tau` cycle are not listed.

- trace: `coin`, `serveTea`

## Runs

The trace is one of the diagram iff some run below is feasible, that is, iff
the clauses along it can all hold.

### Run 1

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> idle` (spec.puml:L8) |  | true |
| 1 | `coin` | `idle --> paid` (spec.puml:L9) | true | true |
| 2 | `tau` | `paid --> tea` (spec.puml:L10) | true | true |
| 3 | `serveTea` | `tea --> idle` (spec.puml:L12) | true | true |

- after step 0: idle (no variables)
- after step 1: paid (no variables)
- after step 2: tea (no variables)
- after step 3: idle (no variables)

Obligation: true

The diagram is also required never to refuse the next event of the trace by
internal choice: after every prefix, every stable state it may be in can
perform the next event. Each path below reaches a state the diagram may be in
after a prefix; its obligation is that, if the clauses along it hold, the
state has an enabled `tau` edge or an enabled edge for the next event. This
tool does not evaluate the atoms of the clauses. A path never revisits a state
within one run of `tau` edges, so paths going round a `tau` cycle, and
their obligations, are not listed.

## Event 1: `coin` after the empty prefix

### Path 1.1: reaches idle

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> idle` (spec.puml:L8) |  | true |

- after step 0: idle (no variables)

| edge out of the reached state | transition | guard | post |
|-------------------------------|------------|-------|------|
| next | `idle --> paid` (spec.puml:L9) | true | true |

Obligation: true

## Event 2: `serveTea` after `coin`

### Path 2.1: reaches paid

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> idle` (spec.puml:L8) |  | true |
| 1 | `coin` | `idle --> paid` (spec.puml:L9) | true | true |

- after step 0: idle (no variables)
- after step 1: paid (no variables)

| edge out of the reached state | transition | guard | post |
|-------------------------------|------------|-------|------|
| tau | `paid --> tea` (spec.puml:L10) | true | true |
| tau | `paid --> coffee` (spec.puml:L11) | true | true |

Obligation: true

### Path 2.2: reaches tea

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> idle` (spec.puml:L8) |  | true |
| 1 | `coin` | `idle --> paid` (spec.puml:L9) | true | true |
| 2 | `tau` | `paid --> tea` (spec.puml:L10) | true | true |

- after step 0: idle (no variables)
- after step 1: paid (no variables)
- after step 2: tea (no variables)

| edge out of the reached state | transition | guard | post |
|-------------------------------|------------|-------|------|
| next | `tea --> idle` (spec.puml:L12) | true | true |

Obligation: true

### Path 2.3: reaches coffee

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> idle` (spec.puml:L8) |  | true |
| 1 | `coin` | `idle --> paid` (spec.puml:L9) | true | true |
| 2 | `tau` | `paid --> coffee` (spec.puml:L11) | true | true |

- after step 0: idle (no variables)
- after step 1: paid (no variables)
- after step 2: coffee (no variables)

coffee is stable and has no edge for `serveTea`, so the diagram may refuse `serveTea` there
by internal choice, and the requirement fails, unless the path is infeasible.

Obligation: false

## Prompt

Decide whether every obligation above holds, reading each atom as the
statement its text makes of its holes. Answer HOLDS, or FAILS naming the
first obligation that does not hold and valuations that satisfy its premise
but not its conclusion, or, for the runs or a refusal, why no valuation
satisfies it. A guard is not true because it is written down: the
requirement holds only if the clauses make every obligation hold. For the
obligations of the paths, FAILS settles that the requirement fails; HOLDS
settles that it holds only for the listed paths, since paths going round a
`tau` cycle are not listed. For the runs and each refusal it is the other
way round: HOLDS settles them, FAILS only for the listed paths.

