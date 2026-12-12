Animation (planned)
===================


Interface
---------

| Driver | Interface | Arguments | Output | Exit status | Conformance cases |
|---|---|---|---|---|---|
| animation (planned) | a main over its standard streams, or WebAssembly over a Web Worker's messages | none | the model protocol, a JSON message per line or per worker message (docs/COMPILED_MODEL.md, Drivers) | 2 an option it does not take (as every main); none otherwise: a failed request is answered by an error message | the order of the edges only |



**The animation** answers the model protocol, alike over both
transports:

`transitions` with neither `inputs` nor `choices` is asked with the
model's own sources: what csdfreplweb's "select" shows, the transitions
of the sample. With them it is asked with sources answering, of each
channel and edge named, the tuples given, and the model's own of the
others: what "detail" does, the values the user entered for the received
fields and for the values the step leaves open, whatever the sample, of
any value of their types. A state the user enters is asked as any other.
A bounded model checker narrows values to the sample; an animation does
not. `anim.Serve` builds that `Sources` itself, complete: an inputter
answering the user's table of a channel named and `m.Inputs` of any
other, and a chooser answering the user's table of an edge named and
`ChooserOf(m)` of any other, so the model is given no source missing.

The animation reads the label and the clauses of an edge of the diagram
it displays, by the edge's index: its reading of the diagram and the
model's IR list the edges in one order, which a test of the conformance
suite holds. csdf/animation/proto, the protocol of the sessions, is
unchanged.

**Where the built artifact is.** csdfrepl, csdfrepld and csdfreplcmd take
`-model CMD`, the command line of a built `cmd/anim`, which they start;
csdfreplweb takes `-model-worker DIR`, the directory of a built
`cmd/wasm` the user builds (with `GOOS=js GOARCH=wasm` for Go), its files
bundled into the page unread, its entry `worker.js`:

```console
$ csdfreplweb -model-worker model/wasm -prose ja=a.ja.puml a.puml > a.html
```
