Trace checking with an evaluator
================================

Status: decided (2026-12-04).
Not implemented: applies from the major release, after step 8 of
docs/GLUE_COMMANDS.md (the shared `-evaluator`). This is a design record.


Context
-------

csdftracechk takes every guard as true. When an event has several edges
and a branch later gets stuck, it rejects the trace on the condition that
some path to the stuck state is feasible, and leaves that condition to a
reader. A trace recorded from an implementation chose its edges by
evaluating the guards, so a correct trace may be rejected on such a
condition, and replaying recorded traces mechanically needs a person at
every rejection.

Every other tool reading clauses takes a glue by `-evaluator`;
csdftracechk does not.


Decision
--------

### Values in a trace

A trace may have a second column, `values`, beside `event`: a JSON object
from the names of the event's fields to their values, in the JSON form of
values of the glue protocol (docs/GLUE_CAPABILITIES.md). The column may
be absent, and a cell may be empty, meaning no values are given.

```
event	values
order?qty	{"qty": 3}
ship
```

### With an evaluator

Given `-evaluator CMD` (repeatable, the glue chosen by the diagram's
language, as in every tool), csdftracechk evaluates along each path the
guards and posts with the values of the trace, and drops a path on which
a guard is false or a post is not satisfied by the values. It then
decides each event:

- every remaining path reaches a state that is unstable or performs the
  event: the event passes;
- some remaining path reaches a stable state refusing it: the trace is
  rejected, without a condition.

The report lists no obligation and no prompt. The exit status is 0 when
every trace passes and 1 when one is rejected. When a value a clause
reads is missing from the trace, or the glue cannot evaluate an atom, the
event is inconclusive: the report says where, and the exit status is 2
unless a trace is rejected.

### Without an evaluator

The behavior is unchanged; the `values` column is read and ignored.


Consequences
------------

- Traces recorded from an implementation are replayed and judged without
  a reader.
- csdftracechk names its glue as every other tool does.
- A recorded trace must carry the values its clauses read; a trace
  without them is inconclusive under an evaluator.
