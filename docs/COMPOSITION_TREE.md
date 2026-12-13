# Composition tree

> This document has a Japanese version, [`COMPOSITION_TREE_ja.md`](COMPOSITION_TREE_ja.md). When you change either, change the other to match.

A composition tree is JSON that represents an expression that composes multiple diagrams into one model by parallel composition and hiding.
The meaning of the composition follows CSP's interface parallel composition and hiding.

```json
{
  "op": "HIDE",
  "events": [{"type": "CHANNEL", "name": "a"}, {"type": "EVENT", "name": "b"}],
  "proc": {
    "op": "INTERFACE_PARALLEL",
    "sync": [{"type": "CHANNEL", "name": "a"}],
    "procs": [
      {"op": "REFER", "path": "path/to/A.puml"},
      {"op": "REFER", "path": "path/to/B.puml"}
    ]
  }
}
```


## Types

```typescript
type Proc = Refer | Hide | InterfaceParallel;

type EventSetElem = {"type": "EVENT"; "name": EventID} // An event e that carries no value
                  | {"type": "CHANNEL"; "name": ChannelID}; // All events of channel c {|c|}

type Refer = {
  "op": "REFER";
  "path": string; // The path to the diagram file. A relative path is computed from the directory of the composition tree file.
};

type Hide = {
  "op": "HIDE";
  "events": EventSetElem[]; // The set of events to hide.
  "proc": Proc;
};

type InterfaceParallel = {
  "op": "INTERFACE_PARALLEL";
  "sync": EventSetElem[]; // The set of events to synchronize.
  "procs": Proc[]; // One or more.
};
```

`REFER` refers to a diagram.
The path must not be empty.
When the composition tree is read from standard input, a relative path is computed from the current directory.

`HIDE` is `P \ A` (`A` is the union of the elements of `events`).
The edges of events contained in `A` become `tau` edges.

`INTERFACE_PARALLEL` is `P [| A |] Q` (`A` is the union of the elements of `sync`).
If there is one process, the result of the composition is that process itself.
If there are three or more processes, they are folded from the left with the same synchronization set.

The names in `events` and `sync` are matched against the events and channels of the child processes (an event of a Promotion's local diagram is a channel in the global diagram).
A name that appears in no child process, and a name whose kind mismatches (such as a name written as `EVENT` that is a channel), are errors.

Each expression of a composition tree corresponds to a model combinator (the combinators in [`MODEL.md`](MODEL.md)).

| Expression           | Combinator                    |
|:--------------------:|:-----------------------------:|
| `HIDE`               | `hide_trans`                  |
| `INTERFACE_PARALLEL` | `join_init`, `join_trans`     |
