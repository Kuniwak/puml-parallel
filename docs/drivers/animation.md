Animation (planned)
===================

Lets a user step through a model, entering any value of a field's type
and of a value a step leaves open, not only those a sample gives. It
answers the model protocol (docs/MODEL.md, The model protocol) for the
REPL family and the web page.


Interface
---------

| Transport | Arguments | Output | Exit status | Conformance cases |
|---|---|---|---|---|
| a main over its standard streams, or WebAssembly over a Web Worker's messages | none | the model protocol, a JSON message per line or per worker message | 2 an option it does not take; none otherwise: a failed request is answered by an error message | the order of the edges only |


Parts of the model it reads
---------------------------

Core and checked, `edges` and `removed`, which `hello` answers, and
`identity`; it builds the sources itself (Formats).


Options and refusals
--------------------

It takes no option, and refuses every option with exit 2. It refuses no
value a user enters for being outside a sample.


Formats
-------

The model protocol (docs/MODEL.md, The model protocol), a JSON message
per line over its standard streams or per message of a Web Worker,
alike over both transports. `transitions` with neither `inputs` nor `choices` is what csdfreplweb's "select" shows,
the transitions of the sample. With them it is what "detail" does, the
values the user entered for the received fields and for the values the
step leaves open, whatever the sample, of any value of their types. A
state the user enters is asked as any other. A bounded model checker
narrows values to the sample; an animation does not. The animation
builds the sources itself, complete: an inputter answering the user's
table of a channel named and the model's `inputs` of any other, and a
chooser answering the user's table of an edge named and the model's own
chooser of any other, so the model is given no source missing.

A precondition error is answered with the code `precondition`. A Web
Worker has no signal: the page stops it, and the animation, whose
session is its history, writes no dump; `cancel` stops a long request.

The animation reads the label and the clauses of an edge of the diagram
it displays, by the edge's index: its reading of the diagram and the
model's IR list the edges in one order, which a case of the conformance
suite holds. csdf/animation/proto, the protocol of the sessions, is
unchanged.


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

Consistency: the REPL family, the page and a model of another
language are read through the same messages; the transport alone
differs. The sample is the checker's way of bounding a search, not a
part of the meaning, so an animation does not inherit it.
