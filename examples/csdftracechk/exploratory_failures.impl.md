# impl_failures/t000001.json: ACCEPTED when every guard is true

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

# impl_failures/t000002.json: ACCEPTED when every guard is true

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

## Refusal 1: `coin`, `serveCoffee` after `coin`

Each path below reaches a state the diagram may be in after the prefix. The
state refuses them iff every edge listed out of it, each with a guard or a
post, is disabled; this tool does not decide whether one is. The refusal is
one of the diagram iff along some path the clauses can all hold with those
edges disabled.

### Path R1.1: reaches tea

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> idle` (spec.puml:L8) |  | true |
| 1 | `coin` | `idle --> paid` (spec.puml:L9) | true | true |
| 2 | `tau` | `paid --> tea` (spec.puml:L10) | true | true |

- after step 0: idle (no variables)
- after step 1: paid (no variables)
- after step 2: tea (no variables)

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

# impl_failures/t000003.json: ACCEPTED when every guard is true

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

## Refusal 1: `serveCoffee`, `serveTea` after `coin`, `serveTea`

Each path below reaches a state the diagram may be in after the prefix. The
state refuses them iff every edge listed out of it, each with a guard or a
post, is disabled; this tool does not decide whether one is. The refusal is
one of the diagram iff along some path the clauses can all hold with those
edges disabled.

### Path R1.1: reaches idle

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

## Prompt

Decide whether every obligation above holds, reading each atom as the
statement its text makes of its holes. Answer HOLDS, or FAILS naming the
first obligation that does not hold and why no valuation satisfies it. A
guard is not true because it is written down: the trace is a trace of the
diagram only if its obligation holds, and each refusal is one of the diagram
only if its obligation holds. HOLDS settles that the trace and each refusal
are; FAILS settles that one is not only for the listed paths, since paths
going round a `tau` cycle are not listed.

# impl_failures/t000004.json: ACCEPTED when every guard is true

Some run of the diagram performs the trace when every guard is taken as true.
Whether one does in fact depends on the clauses below, whose atoms this tool
does not evaluate. A path never revisits a state within one run of `tau`
edges, so runs going round a `tau` cycle are not listed.

- trace: `coin`, `serveTea`, `coin`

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
| 4 | `coin` | `idle --> paid` (spec.puml:L9) | true | true |

- after step 0: idle (no variables)
- after step 1: paid (no variables)
- after step 2: tea (no variables)
- after step 3: idle (no variables)
- after step 4: paid (no variables)

Obligation: true

## Refusal 1: `coin`, `serveCoffee` after `coin`, `serveTea`, `coin`

Each path below reaches a state the diagram may be in after the prefix. The
state refuses them iff every edge listed out of it, each with a guard or a
post, is disabled; this tool does not decide whether one is. The refusal is
one of the diagram iff along some path the clauses can all hold with those
edges disabled.

### Path R1.1: reaches tea

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> idle` (spec.puml:L8) |  | true |
| 1 | `coin` | `idle --> paid` (spec.puml:L9) | true | true |
| 2 | `tau` | `paid --> tea` (spec.puml:L10) | true | true |
| 3 | `serveTea` | `tea --> idle` (spec.puml:L12) | true | true |
| 4 | `coin` | `idle --> paid` (spec.puml:L9) | true | true |
| 5 | `tau` | `paid --> tea` (spec.puml:L10) | true | true |

- after step 0: idle (no variables)
- after step 1: paid (no variables)
- after step 2: tea (no variables)
- after step 3: idle (no variables)
- after step 4: paid (no variables)
- after step 5: tea (no variables)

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

