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

## Prompt

Decide whether every obligation above holds, reading each atom as the
statement its text makes of its holes. Answer HOLDS, or FAILS naming the
first obligation that does not hold and why no valuation satisfies it. A
guard is not true because it is written down: the trace is a trace of the
diagram only if its obligation holds, and each refusal is one of the diagram
only if its obligation holds. HOLDS settles that the trace and each refusal
are; FAILS settles that one is not only for the listed paths, since paths
going round a `tau` cycle are not listed.

