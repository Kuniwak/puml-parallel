Model server (planned)
======================

Serves a model to another process, worker or language: it answers the
animation's messages for any client, so that a driver of another
language, or a model of a prover's language, is read across a process
boundary.


Interface
---------

| Transport | Arguments | Output | Exit status | Conformance cases |
|---|---|---|---|---|
| a main over its standard streams | none | the animation's messages (docs/drivers/animation.md, Formats), a JSON message per line | 2 an option it does not take; none otherwise: a failed request is answered by an error message | none yet |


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

The animation's messages, as docs/drivers/animation.md, Formats, gives
them, without the animation's own building of sources from what a user
entered: the sources are the ones a request names.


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

Consistency: one message set serves the animation, a model of another
language and a prover's model, so a client reads each alike. Asking and
sending the sources at every state is slow beside a model in process;
it is accepted, as a model server serves the differential test and a
model of another language, not the speed of a search.
