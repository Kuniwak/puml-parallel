Animation
=========

Steps a model with values its user enters, for a REPL or a page: any
value of the type, not only a sample's. It answers the animation's
interface below over the transport its context needs: a child's
standard streams for a REPL, a Web Worker's messages for a page.


Outputs it reads
----------------

| Output | Definition |
|---|---|
| `sample` | `sample(T) ⊆ values(T)`, finite, per type `T`: the list the type's sample function of DEFS gives |
| `edges` | per edge index, the control state it leaves, its event pattern, and the file and line it was drawn at |
| `json` | per type, writing a value as JSON and reading it back |

`sample` gives the candidates it suggests.


Operations on values
--------------------

Equality; writing a value as JSON and reading one back, per type.


Formats
-------

One JSON message per request and per answer, each carrying the
request's `id`:

```
{"id": N, "op": "hello"}                       -> {"id": N, "identity": TEXT, "edges": [EDGE, ...]}
{"id": N, "op": "initial"}                     -> {"id": N, "states": [STATE, ...]}
{"id": N, "op": "transitions", "state": STATE} -> {"id": N, "transitions": [LABELLED, ...]}
{"id": N, "op": "transitions", "state": STATE,
          "inputs": {CHANNEL: [VALUE, ...]}, "choices": {EDGE-INDEX: [[VALUE, ...], ...]}}
                                               -> {"id": N, "transitions": [LABELLED, ...]}
{"id": N, "op": "inputs", "state": STATE, "channel": C} -> {"id": N, "values": [VALUE, ...]}
{"id": N, "op": "sample", "type": T}           -> {"id": N, "values": [VALUE, ...]}
{"id": N, "op": "cancel", "of": M}             -> M answers {"id": M, "error": "cancelled"}
```

- STATE is the control state and the values of the variables, each
  VALUE as `json` writes it; EDGE is an entry of `edges`.
- LABELLED is `{"edge": INDEX, "event": EVENT, "next": STATE}`, or
  `{"edge": INDEX, "event": "✓"}` of an end edge.
- `transitions` without `inputs` or `choices` steps with the sample;
  with them, with the values given for the channels named and, for the
  edges named, the values the post leaves open, the sample for the rest.
- `inputs` answers `inputs(s, c)`, `sample` answers `sample(T)`.
- A failed request is answered `{"id": N, "error": MESSAGE}`.


Errors
------

A request naming a state, channel, edge or type the model does not have
is answered with an error; so is one the model fails on.


Rationale
---------

The REPL family and the page read one model through the same messages,
the transport alone differing. The sample only suggests values: it
never limits what the user enters.
