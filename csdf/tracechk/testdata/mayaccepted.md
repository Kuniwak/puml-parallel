# trace.tsv: ACCEPTED when every guard is true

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
| 0 | (start) | `[*] --> A` (L9) |  | $n' = 0 |
| 1 | `p` | `A --> C` (L11) | $n > 0 | @eq(n', n) |
| 2 | `q` | `C --> A` (L13) | true | @eq(n', n) |

- after step 0: A (n@0)
- after step 1: C (n@1)
- after step 2: A (n@2)

### Run 2

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> A` (L9) |  | $n' = 0 |
| 1 | `p` | `A --> D` (L12) | true | true |
| 2 | `q` | `D --> A` (L14) | true | $n' = 1 |

- after step 0: A (n@0)
- after step 1: D (no variables)
- after step 2: A (n@2)

Obligation: (∃ n@0 n@1 n@2. "$_0 = 0"(n@0) ∧ "$_0 > 0"(n@0) ∧ n@1 = n@0 ∧ n@2 = n@1) ∨ ∃ n@0 n@2. "$_0 = 0"(n@0) ∧ "$_0 = 1"(n@2)

## Refusal 1: `q` after `p`

Each path below reaches a stable state with no edge for any of them. The
refusal is one of the diagram iff some path is feasible.

### Path R1.1: reaches B

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> A` (L9) |  | $n' = 0 |
| 1 | `p` | `A --> B` (L10) | $n = 0 | @eq(n', n) |

- after step 0: A (n@0)
- after step 1: B (n@1)

Obligation: ∃ n@0 n@1. "$_0 = 0"(n@0) ∧ "$_0 = 0"(n@0) ∧ n@1 = n@0

## Prompt

Decide whether every obligation above holds, reading each atom as the
statement its text makes of its holes. Answer HOLDS, or FAILS naming the
first obligation that does not hold and why no valuation satisfies it. A
guard is not true because it is written down: the trace is a trace of the
diagram only if its obligation holds, and each refusal is one of the diagram
only if its obligation holds. HOLDS settles that the trace and each refusal
are; FAILS settles that one is not only for the listed paths, since paths
going round a `tau` cycle are not listed.

