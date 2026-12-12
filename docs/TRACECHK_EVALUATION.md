Trace checking with an evaluator
================================

Status: decided (2026-12-04).
Not implemented: applies from the major release, after step 8 of
docs/glues/README.md (the shared `-evaluator`). This is a design record.


Context
-------

csdftracechk takes every guard as true. When an event has several edges
and a branch later gets stuck, it rejects the trace on the condition that
some path to the stuck state is feasible, and leaves that condition to a
reader. A trace recorded from an implementation chose its edges by
evaluating the guards, so a correct trace may be rejected on such a
condition, and replaying recorded traces mechanically needs a person at
every rejection.

csdftracechk takes `-evaluator` already, for rendering and the lift of
markers only; it never asks the glue to evaluate.

The question it leaves to a reader, whether a stable state the diagram
may be in after a prefix s refuses the next event a, is whether (s, {a})
is a failure of the diagram: the diagram side of csdfe2e
(docs/E2E_ADAPTER.md, Judgement), which computes it with the glue.


Decision
--------

### One computation

csdftracechk, given a glue providing `evaluation`, judges each event of a
trace by the diagram side of csdfe2e: the states the diagram may be in
after the prefix (docs/REFINEMENT_ALGORITHM_en.md, §4), each a control
state with the values of its variables, and whether one of them is
stable and refuses the event (§6). The two tools share that computation
as one package; csdftracechk adds no semantics.

From the major release the diagram side is computed of the
core of the model (docs/models/README.md) emitted of the diagram (its initial states and its
transitioner, τ among the events), not through a glue of `evaluation`;
the computation is still the one csdfe2e shares.

- A state is reached through every value a post may give, enumerated over
  the field values of the glue's types and its `boundaries` points, as
  csdfe2e enumerates offers. A set that cannot be made finite is refused
  with exit 2, never approximated.
- τ closure runs over pairs of a control state and values, so a τ cycle
  that changes a variable is followed until no new pair is reached.
- A state is stable when no τ edge has its guard true.
- When no stable state is reached after the prefix, no failure has the
  event, and the event passes.

With a glue that does not provide `evaluation`, such as a natural-language
glue, csdftracechk behaves as it does now.

### Values in a trace

A trace may have a second column, `fields`, beside `event`: a JSON array
of the event's field values in the channel's order, each a VALUE of the
glue protocol (docs/glues/capabilities.md), as the `fields` of csdfe2e's
EVENT. The column may be absent, and the single-column traces of today
are read as before.

```
event	fields
order?qty	[3]
ship	[]
```

The lookup still finds the channel and edges from `event`. A value written
in `event` that differs from `fields` is an unreadable input (exit 2). An
event whose channel has fields, with no `fields` cell or a `null` in it,
is inconclusive under an evaluator: its value is what the trace was to
record.

### Report and exit status

The report lists no obligation and no prompt. For a rejected event it
gives the prefix, the stable state refusing the event with its values,
and a path reaching it; for an inconclusive event, the trace and the row.

Exit status, as csdfe2e: 0 when no event is rejected, 1 when one is, 2 on
a usage error, an unreadable input or a set that cannot be made finite.
Inconclusive events do not set it; their count is printed to standard
error.


Not yet decided
---------------

- How a refusal in the `refuse` column of a trace is judged under an
  evaluator: whether some state with its values, after the prefix, has
  every `tau` edge and every edge for the refused events disabled, where
  csdftracechk today decides stability, as the rest, with every guard true;
  and how the `fields` column sits beside `refuse`, which the reader
  accepts as the only other column today.


Consequences
------------

- Traces recorded from an implementation are replayed and judged without
  a reader.
- csdftracechk and csdfe2e judge by one computation, the second over
  observed answers and the first over a recorded trace.
- A recorded trace must carry the values of its fields; one without them
  is inconclusive under an evaluator.
