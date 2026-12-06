# trace.tsv: REFUSAL NOT SHOWN when every guard is true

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
| 0 | (start) | `[*] --> A` (L5) |  | $n' = 0 |

- after step 0: A (n@0)

Obligation: ∃ n@0. "$_0 = 0"(n@0)

## Refusal 1: `q` after the empty prefix: NOT SHOWN

With every guard true, and a `tau` edge making its state unstable whatever
its guard, no state the diagram may be in refuses them. A state below
refuses them only if every edge listed out of it, each with a guard or a
post, is disabled; this tool does not decide whether one is.

| edge with a guard or a post, which must be disabled | transition | guard | post |
|-----------------------------------------------------|------------|-------|------|
| `q` | `A --> B` (L6) | $n = 0 | true |

## Absence

The trace with its refusals is expected to be absent from the diagram. A
refusal not shown is made only if, out of some state listed under it, every
edge listed is disabled, so the trace with its refusals is absent if, for
some refusal not shown, every state listed under it has an enabled edge
listed out of it, or if some obligation above fails.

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

