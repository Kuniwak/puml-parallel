# trace.json: REFUSAL POSSIBLE when every guard is true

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
| 0 | (start) | `[*] --> A` (test.puml:L7) |  | $n' = 0 |
| 1 | `p` | `A --> C` (test.puml:L9) | true | true |
| 2 | `q` | `C --> D` (test.puml:L10) | true | true |

- after step 0: A (n@0)
- after step 1: C (no variables)
- after step 2: D (no variables)

Obligation: ∃ n@0. "$_0 = 0"(n@0)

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
| 0 | (start) | `[*] --> A` (test.puml:L7) |  | $n' = 0 |

- after step 0: A (n@0)

| edge out of the reached state | transition | guard | post |
|-------------------------------|------------|-------|------|
| next | `A --> B` (test.puml:L8) | $n = 0 | true |
| next | `A --> C` (test.puml:L9) | true | true |

Obligation: true

## Event 2: `q` after `p`

### Path 2.1: reaches B

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> A` (test.puml:L7) |  | $n' = 0 |
| 1 | `p` | `A --> B` (test.puml:L8) | $n = 0 | true |

- after step 0: A (n@0)
- after step 1: B (no variables)

B is stable and has no edge for `q`, so the diagram may refuse `q` there
by internal choice, and the requirement fails, unless the path is infeasible.

Obligation: ∀ n@0. ¬("$_0 = 0"(n@0) ∧ "$_0 = 0"(n@0))

### Path 2.2: reaches C

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> A` (test.puml:L7) |  | $n' = 0 |
| 1 | `p` | `A --> C` (test.puml:L9) | true | true |

- after step 0: A (n@0)
- after step 1: C (no variables)

| edge out of the reached state | transition | guard | post |
|-------------------------------|------------|-------|------|
| next | `C --> D` (test.puml:L10) | true | true |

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

