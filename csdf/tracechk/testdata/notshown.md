# trace.tsv: REFUSAL NOT SHOWN when every guard is true

After every prefix of the trace, every stable state the diagram may be in can
perform the next event when every guard is taken as true. Whether it can in
fact depends on the clauses below, whose atoms this tool does not evaluate. A
path never revisits a state within one run of `tau` edges, so paths going
round a `tau` cycle, and their obligations, are not listed.

- trace: (none)
- the start edge `[*] --> A` (L5) must admit a valuation: ∃ n@0. "$_0 = 0"(n@0)

## Refusal 1: `q` after the empty prefix: NOT SHOWN

With every guard true, and a `tau` edge making its state unstable whatever
its guard, no state the diagram may be in refuses them.

Each path below reaches a state the diagram may be in after the prefix. The
state refuses them iff every edge listed out of it, each with a guard or a
post, is disabled; this tool does not decide whether one is. The refusal is
one of the diagram iff along some path the clauses can all hold with those
edges disabled.

### Path R1.1: reaches A

| step | event | transition | guard | post |
|-----:|-------|------------|-------|------|
| 0 | (start) | `[*] --> A` (L5) |  | $n' = 0 |

- after step 0: A (n@0)

| edge out of the reached state, which must be disabled | transition | guard | post |
|-------------------------------------------------------|------------|-------|------|
| `q` | `A --> B` (L6) | $n = 0 | true |

Obligation: ∃ n@0. "$_0 = 0"(n@0) ∧ ¬"$_0 = 0"(n@0)

## Prompt

Decide whether every obligation above holds, reading each atom as the
statement its text makes of its holes. Answer HOLDS, or FAILS naming the
first obligation that does not hold and valuations that satisfy its premise
but not its conclusion, or, for a refusal, why no valuation satisfies it.
A guard is not true because it is written down: the trace is a trace of the
diagram only if the clauses make every obligation hold, and each refusal is
one of the diagram only if its obligation holds. FAILS settles that the
trace is not; HOLDS settles it only for the listed paths, since paths going
round a `tau` cycle are not listed. For a refusal it is the other way
round: HOLDS settles that it is one, FAILS only for the listed paths.

