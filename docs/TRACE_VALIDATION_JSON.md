# JSON for the trace validation driver

> This document has a Japanese version, [`TRACE_VALIDATION_JSON_ja.md`](TRACE_VALIDATION_JSON_ja.md). When you change either, change the other to match.

This document defines the format of the queries given to the trace validation driver and of their answers.
Queries and answers are one JSON per line.

```typescript
type Query = TraceQuery | FailureQuery;

type TraceQuery = {
  "version": 1;
  "type": "TRACE";
  "events": VisibleEvent[]; // The trace of the implementation (a sequence of visible events).
};

type FailureQuery = {
  "version": 1;
  "type": "FAILURE";
  "events": VisibleEvent[]; // The trace of the implementation (a sequence of visible events).
  "refusals": VisibleEvent[]; // The set of visible events the implementation refused in the stable state after that trace. The order has no meaning.
};

type Answer = {
  "version": 1;
  "member": boolean; // Whether it is in the model's set of traces for TRACE, or in the model's set of failures for FAILURE.
};
```

`VisibleEvent` is defined in [GUARD_JUDGE_JSON.md](GUARD_JUDGE_JSON.md).
To include ✓ in `refusals`, write `{"end": true}`.
The driver rejects unknown version numbers and unknown fields.
