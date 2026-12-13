# Trace JSON for the guard exhaustiveness judgment driver

> This document has a Japanese version, [`GUARD_JUDGE_JSON_ja.md`](GUARD_JUDGE_JSON_ja.md). When you change either, change the other to match.

This document defines the format of the trace given to the guard exhaustiveness judgment driver.
One file is one trace.

```typescript
type Trace = {
  "version": 1; // The version number of this format.
  "events": VisibleEvent[]; // The trace (a sequence of visible events). The empty trace is the empty array. ✓, if present, is the last element.
};

type VisibleEvent = PlainEvent | ChannelEvent | Tick;
type PlainEvent = {"event": EventID}; // An event that carries no value.
type ChannelEvent = {"channel": ChannelID; "value": unknown}; // An event that carries a value. value is the value on the model serialized to JSON.
type Tick = {"end": true}; // ✓.
```

The events `c.v`, `c?x`, and `c!n` are all written as `{"channel": "c", "value": v}` using the communicated value `v`.
The driver rejects unknown version numbers and unknown fields.
