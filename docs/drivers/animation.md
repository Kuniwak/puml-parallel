Animation (planned)
===================

Lets a user step through a model, entering any value of a received
value's type and of a value a step leaves open, not only those a sample
gives. It answers step queries for the REPL family and the web page.

Interface
---------

| Transport | Arguments | Output | Exit status | Conformance cases |
|---|---|---|---|---|
| a main over its standard streams, or WebAssembly over a Web Worker's messages | none | its messages (Formats), a JSON message per line or per worker message | 2 an option it does not take; none otherwise: a failed request is answered by an error message | the order of the edges only |


Parts of the model it reads
---------------------------

Core and checked, `edges` and `removed`, which `hello` answers, and
`identity`; it builds the sources itself (Formats). Of the binding's
operations on values (docs/models/README.md, Values, states and events)
it needs reading and writing a value as VALUE (docs/glues/README.md,
Values), writing one as a literal of the glue's language, and equality.


Options and refusals
--------------------

It takes no option, and refuses every option with exit 2. It refuses no
value a user enters for being outside a sample.


Formats
-------

JSON messages, one per line over its standard streams or one per message
of a Web Worker, alike over both transports, each request carrying an
`id` its answer repeats:

```
{"id": N, "op": "hello"}  -> {"id": N, "identity", "runtime", "schema", "edges", "removed"}
{"id": N, "op": "initial"}                     -> {"id": N, "states": [STATE, ...]}
{"id": N, "op": "transitions", "state": STATE} -> {"id": N, "transitions": [LABELLED, ...]}
{"id": N, "op": "transitions", "state": STATE,
          "inputs": {CHANNEL: [VALUE, ...]}, "choices": {EDGE: [[VALUE, ...], ...]}}
                                               -> {"id": N, "transitions": [LABELLED, ...]}
{"id": N, "op": "inputs", "state": STATE, "channel": C} -> {"id": N, "values": [VALUE, ...]}
{"id": N, "op": "choose", "state": STATE, "edge": E}    -> {"id": N, "tuples": [[VALUE, ...], ...]}
{"id": N, "op": "values", "type": T}           -> {"id": N, "values": [VALUE, ...]}
{"id": N, "op": "broken", "state": STATE}      -> {"id": N, "invariants": [NAME, ...]}
{"id": N, "op": "witness", "state": STATE}     -> {"id": N, "witness": TEXT}
{"id": N, "op": "cancel", "of": M}             -> M answers {"id": M, "error": "cancelled", "code": "cancelled"}
```

- VALUE is a value as the glue protocol writes it (docs/glues/README.md,
  Values); STATE is `[CONTROL, VALUE, ...]`, the control state, the
  variables and the ghosts in the order of the schema; LABELLED is
  `{"edge": INDEX, "event": EVENT, "value": VALUE, "next": STATE}`,
  `edge` -1 and `value` left out for ✓, `value` left out of an event
  carrying none, EVENT written as csdfirbmc's report writes it
  (docs/drivers/bmc.md, Formats).
- `runtime` names what the model runs on, which a dump records apart
  from the identity. `choose` answers the model's own chooser.
- `transitions` with neither `inputs` nor `choices` is asked with the
  model's own sources: what csdfreplweb's "select" shows, the
  transitions of the sample. With them it is asked with sources
  answering, of each channel and edge named, the values given, and the
  model's own of the others: what "detail" does, the values the user
  entered for the received value and for the values the step leaves
  open, whatever the sample, of any value of their types. A state the
  user enters is asked as any other. The animation builds those sources
  itself, complete, so the model is given no source missing.
- A request that fails is answered with the error the part gave
  (docs/models/README.md, The parts), its kind as `code`:

  ```
  {"id": N, "error": MESSAGE, "code": "failed"}
  {"id": N, "error": MESSAGE, "code": "unbounded"}
  {"id": N, "error": "cancelled", "code": "cancelled"}
  {"id": N, "error": MESSAGE, "code": "precondition", "edge": INDEX, "hint": HINT, "key": KEY, "state": STATE}
  ```

  Each request runs until it is answered or `cancel` names it.

A Web Worker has no signal: the page stops it, and the animation, whose
session is its history, writes no dump; `cancel` stops a long request.

The animation reads the label and the clauses of an edge of the diagram
it displays, by the edge's index: its reading of the diagram and the
model's IR list the edges in one order, which a case of the conformance
suite holds. The protocol of the REPL's sessions is unchanged.


Further: Where the built artifact is
------------------------------------

csdfrepl, csdfrepld and csdfreplcmd take `-model CMD`, the command line
of the built animation over its standard streams, which they start;
csdfreplweb takes `-model-worker DIR`, the directory of the animation
built for a Web Worker as the user chooses, its files bundled into the
page unread, its entry `worker.js`:

```console
$ csdfreplweb -model-worker model/wasm -prose ja=a.ja.puml a.puml > a.html
```

The page stays files a static host serves, with no server of the
tool's.


Rationale
---------

Consistency: the REPL family and the page read a model through the same
messages; the transport alone differs, and a model server answers them
too (docs/drivers/model-server.md). Every error carries its kind as a
code, any other failure `failed`. The sample is the checker's way of bounding a search, not a
part of the meaning, so an animation does not inherit it.
