Model server (planned)
======================

Serves a model to another process, worker or language: it answers its
messages (Formats) for any client, so that a driver of another
language, or a model of a prover's language, is read across a process
boundary.


Interface
---------

| Transport | Arguments | Output | Exit status | Conformance cases |
|---|---|---|---|---|
| a main over its standard streams | none | its messages (Formats), a JSON message per line | 2 an option it does not take; none otherwise: a failed request is answered by an error message | none yet |


Parts of the model it reads
---------------------------

Every part a message asks: core and checked, `edges`, `removed` and
`identity`. Of the binding's operations on values it needs reading and
writing a value as VALUE (docs/glues/README.md, Values) and writing one
as a literal of the glue's language.


Options and refusals
--------------------

It takes no option, and refuses every option with exit 2.


Formats
-------

JSON messages, one per line over its standard streams or one per message
of a worker, alike over every transport, each request carrying an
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
  model's own sources. With them it is asked with sources answering, of
  each channel and edge named, the values given, and the model's own of
  the others, so the model is given no source missing.
- A request that fails is answered with the error the part gave
  (docs/models/README.md, The parts), its kind as `code`:

  ```
  {"id": N, "error": MESSAGE, "code": "failed"}
  {"id": N, "error": MESSAGE, "code": "unbounded"}
  {"id": N, "error": "cancelled", "code": "cancelled"}
  {"id": N, "error": MESSAGE, "code": "precondition", "edge": INDEX, "hint": HINT, "key": KEY, "state": STATE}
  ```

  Each request runs until it is answered or `cancel` names it.

Further: Remote models
----------------------

A language's binding may provide a **remote model**: a model whose parts
are asked of a model server over a transport, a pair of receiving and
sending a message. Its transitioner sends the sources it is given as
tables, and decides nothing of them: the inputter's of each channel of
the schema that receives a value, the chooser's of each edge with chosen
names, both asked at the state. It gives each error back as the kind its
`code` names, and a dump the runtime `hello` reports. A driver reads a
remote model as any other, so a model of a language this repository has
no driver of, a proof model exported by Isabelle among them, is read by
every driver here (docs/drivers/difftest.md).


Rationale
---------

Consistency: one message set serves the animation (docs/drivers/animation.md), a model of another
language and a prover's model, so a client reads each alike. Asking and
sending the sources at every state is slow beside a model in process;
it is accepted, as a model server serves the differential test and a
model of another language, not the speed of a search. Every error
carries its kind as a code, any other failure `failed`.
