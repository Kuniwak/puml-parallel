Animation
=========

Answers the model protocol over a transport, so that a REPL or a page
steps a model with values its user enters: any value of a field's type,
not only a sample's. Over a child's standard streams it serves the REPL
family; built to WebAssembly, it serves a page from a Web Worker.


Outputs it reads
----------------

| Output | Definition |
|---|---|
| `sample` | `sample(T) ⊆ values(T)`, finite, per type `T`: the candidates it suggests |
| `edges` | per edge index, the control state it leaves, its event pattern, and the file and line it was drawn at |
| `json` | per type, writing a value as JSON and reading it back |


Operations on values
--------------------

Equality; writing a value as JSON and reading one back, per type.


Formats
-------

The model protocol, one JSON message per request and per answer, each
carrying the request's `id`:

```
{"id": N, "op": "hello"}                       -> {"id": N, "identity", "schema", "edges"}
{"id": N, "op": "initial"}                     -> {"id": N, "states": [STATE, ...]}
{"id": N, "op": "transitions", "state": STATE} -> {"id": N, "transitions": [LABELLED, ...]}
{"id": N, "op": "transitions", "state": STATE,
          "inputs": {CHANNEL: [VALUE, ...]}, "choices": {EDGE: [[VALUE, ...], ...]}}
                                               -> {"id": N, "transitions": [LABELLED, ...]}
{"id": N, "op": "inputs", "state": STATE, "channel": C} -> {"id": N, "values": [VALUE, ...]}
{"id": N, "op": "values", "type": T}           -> {"id": N, "values": [VALUE, ...]}
{"id": N, "op": "cancel", "of": M}             -> M answers {"id": M, "error": "cancelled"}
```

LABELLED is `{"edge": INDEX, "event": EVENT, "next": STATE}`. `transitions`
without `inputs` or `choices` steps with the sample; with them, with the
values given for the channels and edges they name and the sample for the
rest. A failed request is answered `{"id": N, "error": MESSAGE}`.


Errors
------

A request naming a state, channel, edge or type the model does not have
is answered with an error; so is one the model fails on.


Rationale
---------

Consistency: the REPL family and the page read one model through the
same messages, the transport alone differing. The sample bounds a
search, not the meaning, so an animation does not inherit it.
