# trace.tsv: PRESENT when every guard is true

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

## Absence

The trace with its refusals is expected to be absent from the diagram, and
the diagram performs the trace and makes each refusal when every guard is
true. It is absent iff some obligation above fails:

Absent iff: ¬((∃ n@0 n@1 n@2. "$_0 = 0"(n@0) ∧ "$_0 > 0"(n@0) ∧ n@1 = n@0 ∧ n@2 = n@1) ∨ ∃ n@0 n@2. "$_0 = 0"(n@0) ∧ "$_0 = 1"(n@2)) ∨ ¬∃ n@0 n@1. "$_0 = 0"(n@0) ∧ "$_0 = 0"(n@0) ∧ n@1 = n@0

## Prompt

Decide whether the trace with its refusals is absent from the diagram,
reading each atom as the statement its text makes of its holes. Answer
ABSENT, naming an obligation above that fails and why no valuation
satisfies it, or a refusal not shown and why every state listed under it
has an enabled edge listed out of it; or PRESENT, giving valuations that
satisfy every obligation above and, for each refusal not shown, a state
listed under it whose listed edges are all disabled. A guard is not true
because it is written down. PRESENT settles that the trace with its
refusals is one of the diagram; ABSENT settles that it is not only for the
listed paths, since paths going round a `tau` cycle are not listed.

