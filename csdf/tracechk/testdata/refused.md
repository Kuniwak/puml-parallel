# trace.json: ACCEPTED when every guard is true

Some run of the diagram performs the trace when every guard is taken as true.
Whether one does in fact depends on the clauses below, whose atoms this tool
does not evaluate. A path never revisits a state within one run of `tau`
edges, so runs going round a `tau` cycle are not listed.

- trace: `p`

## Runs

The trace is one of the diagram iff some run below is feasible, that is, iff
the clauses along it can all hold.

### Run 1

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> A` (test.puml:L8) |  | $n' = 0 |
| 1 | `p` | `A --> B` (test.puml:L9) | $n = 0 | $n' = $n |

- after step 0: A (n@0)
- after step 1: B (n@1)

### Run 2

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> A` (test.puml:L8) |  | $n' = 0 |
| 1 | `p` | `A --> C` (test.puml:L10) |  | $n' = $n |

- after step 0: A (n@0)
- after step 1: C (n@1)

Obligation: (∃ n@0 n@1. "$_0 = 0"(n@0) ∧ "$_0 = 0"(n@0) ∧ "$_0 = $_1"(n@1, n@0)) ∨ ∃ n@0 n@1. "$_0 = 0"(n@0) ∧ "$_0 = $_1"(n@1, n@0)

The diagram is also required never to refuse the next event of the trace by
internal choice: after every prefix, every stable state it may be in can
perform the next event. Each path below reaches a state the diagram may be in
after a prefix; its obligation is that, if the clauses along it hold, the
state has an enabled `tau` edge or an enabled edge for the next event. This
tool does not evaluate the atoms of the clauses. A path never revisits a state
within one run of `tau` edges, so paths going round a `tau` cycle, and
their obligations, are not listed.

## Event 1: `p` after the empty prefix

### Path 1.1: reaches A

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> A` (test.puml:L8) |  | $n' = 0 |

- after step 0: A (n@0)

| edge out of the reached state | transition | guard | post |
|-------------------------------|------------|-------|------|
| next | `A --> B` (test.puml:L9) | $n = 0 | $n' = $n |
| next | `A --> C` (test.puml:L10) |  | $n' = $n |

Obligation: ∀ n@0. "$_0 = 0"(n@0) → (∃ n'. "$_0 = 0"(n@0) ∧ "$_0 = $_1"(n', n@0)) ∨ ∃ n'. "$_0 = $_1"(n', n@0)

## Refusal 1: `q` after `p`

Each path below reaches a state the diagram may be in after the prefix. The
state refuses them iff every edge listed out of it, each with a guard or a
post, is disabled; this tool does not decide whether one is. The refusal is
one of the diagram iff along some path the clauses can all hold with those
edges disabled.

### Path R1.1: reaches B

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> A` (test.puml:L8) |  | $n' = 0 |
| 1 | `p` | `A --> B` (test.puml:L9) | $n = 0 | $n' = $n |

- after step 0: A (n@0)
- after step 1: B (n@1)

### Path R1.2: reaches C

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> A` (test.puml:L8) |  | $n' = 0 |
| 1 | `p` | `A --> C` (test.puml:L10) |  | $n' = $n |

- after step 0: A (n@0)
- after step 1: C (n@1)

| edge out of the reached state, which must be disabled | transition | guard | post |
|-------------------------------------------------------|------------|-------|------|
| `q` | `C --> A` (test.puml:L11) |  | $n' = $n |

Obligation: (∃ n@0 n@1. "$_0 = 0"(n@0) ∧ "$_0 = 0"(n@0) ∧ "$_0 = $_1"(n@1, n@0)) ∨ ∃ n@0 n@1. "$_0 = 0"(n@0) ∧ "$_0 = $_1"(n@1, n@0) ∧ ¬∃ n'. "$_0 = $_1"(n', n@1)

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

