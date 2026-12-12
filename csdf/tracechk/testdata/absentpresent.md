# trace.json: PRESENT when every guard is true

Some run of the diagram performs the trace when every guard is taken as true.
Whether one does in fact depends on the clauses below, whose atoms this tool
does not evaluate. A path never revisits a state within one run of `tau`
edges, so runs going round a `tau` cycle are not listed.

- trace: `p`, `q`

## Runs

The trace is one of the diagram iff some run below is feasible, that is, iff
the clauses along it can all hold.

### Run 1

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> A` (test.puml:L9) |  | $n' = 0 |
| 1 | `p` | `A --> C` (test.puml:L11) | $n > 0 | $n' = $n |
| 2 | `q` | `C --> A` (test.puml:L13) |  | $n' = $n |

- after step 0: A (n@0)
- after step 1: C (n@1)
- after step 2: A (n@2)

### Run 2

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> A` (test.puml:L9) |  | $n' = 0 |
| 1 | `p` | `A --> D` (test.puml:L12) |  |  |
| 2 | `q` | `D --> A` (test.puml:L14) |  | $n' = 1 |

- after step 0: A (n@0)
- after step 1: D (no variables)
- after step 2: A (n@2)

Obligation: (∃ n@0 n@1 n@2. "$_0 = 0"(n@0) ∧ "$_0 > 0"(n@0) ∧ "$_0 = $_1"(n@1, n@0) ∧ "$_0 = $_1"(n@2, n@1)) ∨ ∃ n@0 n@2. "$_0 = 0"(n@0) ∧ "$_0 = 1"(n@2)

## Refusal 1: `q` after `p`

Each path below reaches a state the diagram may be in after the prefix. The
state refuses them iff every edge listed out of it, each with a guard or a
post, is disabled; this tool does not decide whether one is. The refusal is
one of the diagram iff along some path the clauses can all hold with those
edges disabled.

### Path R1.1: reaches B

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> A` (test.puml:L9) |  | $n' = 0 |
| 1 | `p` | `A --> B` (test.puml:L10) | $n = 0 | $n' = $n |

- after step 0: A (n@0)
- after step 1: B (n@1)

### Path R1.2: reaches C

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> A` (test.puml:L9) |  | $n' = 0 |
| 1 | `p` | `A --> C` (test.puml:L11) | $n > 0 | $n' = $n |

- after step 0: A (n@0)
- after step 1: C (n@1)

| edge out of the reached state, which must be disabled | transition | guard | post |
|-------------------------------------------------------|------------|-------|------|
| `q` | `C --> A` (test.puml:L13) |  | $n' = $n |

### Path R1.3: reaches D

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> A` (test.puml:L9) |  | $n' = 0 |
| 1 | `p` | `A --> D` (test.puml:L12) |  |  |

- after step 0: A (n@0)
- after step 1: D (no variables)

| edge out of the reached state, which must be disabled | transition | guard | post |
|-------------------------------------------------------|------------|-------|------|
| `q` | `D --> A` (test.puml:L14) |  | $n' = 1 |

Obligation: (∃ n@0 n@1. "$_0 = 0"(n@0) ∧ "$_0 = 0"(n@0) ∧ "$_0 = $_1"(n@1, n@0)) ∨ (∃ n@0 n@1. "$_0 = 0"(n@0) ∧ "$_0 > 0"(n@0) ∧ "$_0 = $_1"(n@1, n@0) ∧ ¬∃ n'. "$_0 = $_1"(n', n@1)) ∨ ∃ n@0. "$_0 = 0"(n@0) ∧ ¬∃ n'. "$_0 = 1"(n')

## Absence

The trace with its refusals is expected to be absent from the diagram. It is
absent iff some obligation above fails:

Absent iff: ¬((∃ n@0 n@1 n@2. "$_0 = 0"(n@0) ∧ "$_0 > 0"(n@0) ∧ "$_0 = $_1"(n@1, n@0) ∧ "$_0 = $_1"(n@2, n@1)) ∨ ∃ n@0 n@2. "$_0 = 0"(n@0) ∧ "$_0 = 1"(n@2)) ∨ ¬((∃ n@0 n@1. "$_0 = 0"(n@0) ∧ "$_0 = 0"(n@0) ∧ "$_0 = $_1"(n@1, n@0)) ∨ (∃ n@0 n@1. "$_0 = 0"(n@0) ∧ "$_0 > 0"(n@0) ∧ "$_0 = $_1"(n@1, n@0) ∧ ¬∃ n'. "$_0 = $_1"(n', n@1)) ∨ ∃ n@0. "$_0 = 0"(n@0) ∧ ¬∃ n'. "$_0 = 1"(n'))

## Prompt

Decide whether the trace with its refusals is absent from the diagram,
reading each atom as the statement its text makes of its holes. Answer
ABSENT, naming an obligation above that fails and why no valuation
satisfies it, or PRESENT, giving valuations that satisfy every obligation
above. A guard is not true because it is written down. PRESENT settles
that the trace with its refusals is one of the diagram; ABSENT settles
that it is not only for the listed paths, since paths going round a
`tau` cycle are not listed.

