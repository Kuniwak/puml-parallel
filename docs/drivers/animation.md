Animation (planned)
===================

Lets a user step through a model, entering any value of a received
value's type and of a value a step leaves open, not only those a sample
gives. It answers step queries for the REPL family and the web page.

Interface
---------

| Transport | Arguments | Output | Exit status | Conformance cases |
|---|---|---|---|---|
| a main over its standard streams, or WebAssembly over a Web Worker's messages | none | the model server's messages (Formats), a JSON message per line or per worker message | 2 an option it does not take; none otherwise: a failed request is answered by an error message | the order of the edges only |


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

The model server's messages (docs/drivers/model-server.md, Formats),
one per line over its standard streams or one per message of a Web
Worker, alike over both transports. On top of them the animation builds
the sources itself: `transitions` with neither `inputs` nor `choices` is
what csdfreplweb's "select" shows, the transitions of the sample; with
them it is what "detail" does, the values the user entered for the
received value and for the values the step leaves open, whatever the
sample, of any value of their types, the model's own sources answering
the rest. A state the user enters is asked as any other.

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
messages, the model server's; the transport alone differs. The sample
is the checker's way of bounding a search, not a part of the meaning, so an animation does not inherit it.
