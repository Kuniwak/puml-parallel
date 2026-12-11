# trace.json: ACCEPTED when every guard is true

Some run of the diagram performs the trace when every guard is taken as true.
Whether one does in fact depends on the clauses below, whose atoms this tool
does not evaluate. A path never revisits a state within one run of `tau`
edges, so runs going round a `tau` cycle are not listed.

- trace: `x`, `✓`

## Runs

The trace is one of the diagram iff some run below is feasible, that is, iff
the clauses along it can all hold.

### Run 1

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> a` (test.puml:L6) |  | $n' = 0 |
| 1 | `x` | `a --> b` (test.puml:L7) | true | $n' = $n + 1 |
| 2 | `✓` | `b --> [*]` (test.puml:L8) | true | true |

- after step 0: a (n@0)
- after step 1: b (n@1)

Obligation: ∃ n@0 n@1. "$_0 = 0"(n@0) ∧ "$_0 = $_1 + 1"(n@1, n@0)

The diagram is also required never to refuse the next event of the trace by
internal choice: after every prefix, every stable state it may be in can
perform the next event. Each path below reaches a state the diagram may be in
after a prefix; its obligation is that, if the clauses along it hold, the
state has an enabled `tau` edge or an enabled edge for the next event. This
tool does not evaluate the atoms of the clauses. A path never revisits a state
within one run of `tau` edges, so paths going round a `tau` cycle, and
their obligations, are not listed.

## Event 1: `x` after the empty prefix

### Path 1.1: reaches a

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> a` (test.puml:L6) |  | $n' = 0 |

- after step 0: a (n@0)

| edge out of the reached state | transition | guard | post |
|-------------------------------|------------|-------|------|
| next | `a --> b` (test.puml:L7) | true | $n' = $n + 1 |

Obligation: ∀ n@0. "$_0 = 0"(n@0) → ∃ n'. "$_0 = $_1 + 1"(n', n@0)

## Event 2: `✓` after `x`

### Path 2.1: reaches b

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> a` (test.puml:L6) |  | $n' = 0 |
| 1 | `x` | `a --> b` (test.puml:L7) | true | $n' = $n + 1 |

- after step 0: a (n@0)
- after step 1: b (n@1)

| edge out of the reached state | transition | guard | post |
|-------------------------------|------------|-------|------|
| next | `b --> [*]` (test.puml:L8) | true | true |

Obligation: true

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

