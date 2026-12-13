# Promotion

> This document has a Japanese version, [`PROMOTION_ja.md`](PROMOTION_ja.md). When you change either, change the other to match.

Promotion is a composition that makes, from a diagram of one instance (a local diagram), a diagram that has a dictionary of instances (a global diagram).
It is used to write a system with many instances of the same kind (e.g., a member per membership card, a receipt record per receipt) readably as a diagram of one instance.
The meaning of Promotion follows Z's free promotion.
Promotion is realized by the model combinators `promote_init`, `promote_trans`, and `promote_input` (see [`MODEL.md`](MODEL.md#combinators)).


## Notation

```plantuml
@startuml RECEIPTS
' CSDF-LANG python go

state "Running" as running {
  state "receipts" as runningReceipts <<promote>> {
    !include local/RECEIPT.puml
  }
}
running : python: receipts ; dict[ReceiptId, Receipt]
running : go: receipts ; csdfbuiltin.Dict[ReceiptId, Receipt]
runningReceipts : python: receipt_id ; ReceiptId ; Receipt
runningReceipts : go: receiptID ; ReceiptId ; Receipt

[*] --> running : python: receipts = {}
[*] --> running : go: receipts = csdfbuiltin.Dict[ReceiptId, Receipt]{}
@enduml
```

A Promotion is written inside the parent state as a composite state with the stereotype `<<promote>>`.
Its title is the name of the state variable (dictionary) that holds the instances.
The parameter name of the ID, the type of the ID, and the type of the instance are written in the description line of the `<<promote>>` composite state (`<alias> : <representation>: <ID> ; <Key> ; <Item>`).
The parent state declares the dictionary as a state variable of a type corresponding to `Dict(<Key>, <Item>)`.
Its body is a single `!include` pointing to the local diagram.
Because `!include` brings all local diagrams into a single namespace, state IDs must be unique within one global diagram.

Promotions can be nested.
That is, a local diagram may itself have a `<<promote>>` composite state.

When one dictionary is operated in multiple states, a `<<promote>>` composite state is written in each of those states.
Only one of them has the `!include`, and the others have no body.
This is because, when the same file is `!include`d twice, PlantUML merges the two boxes whose state IDs collide into one.


## Local diagram

`[*]` in a local diagram represents that the instance does not exist.
`[*] --> S : e ; g ; p` is an edge that creates an instance, and `S --> [*] : e ; g` is an edge that deletes an instance.
Both have an event and a guard, and an edge that creates an instance also has a postcondition.
There may be multiple edges that create an instance.
An edge that creates an instance refuses when an instance with that ID already exists.
The state in which the instance does not exist is written with `[*]`, because writing it as an ordinary state gives the illusion that it is an ordinary state.

The parser accepts start edges and end edges both with and without events in every diagram.
Whether a diagram is a local diagram is determined by whether it is brought in by a Promotion's `!include`.
Start edges and end edges without events in a local diagram, and start edges and end edges with events in a diagram that is not a local diagram, are rejected.


## Global diagram

Because instances exist in every mode, every state has every dictionary.
In a state that has a dictionary but no `<<promote>>` composite state for it, the instances of that dictionary are frozen.
Events of a frozen instance (including internal events) are refused, and the instance keeps its local state and values.

In a global diagram, besides the edges generated from local diagrams, hand-written edges (e.g., an edge that switches the operating mode) can be written.

The guards, postconditions, and `constrain` of a global diagram can read the state variables of instances and the local state the instance is in.
The local state the instance is in is read with `At` (e.g., `csdfbuiltin.At(...)` in Go).
Being in one of several states is written as a disjunction of `At`.


## Events

An event that carries a value `V` in a local diagram carries `tuple K V` in the global diagram (`K` is the type of the instance's ID).
An event that carries no value in a local diagram carries `K` in the global diagram.
A `tau` of a local diagram becomes, in the global diagram, a `tau` whose original holds which Promotion's `tau` it is.
The ID of the instance that moved is carried by the original, as with the events of the local diagram (it does not appear in traces).


## sync


`sync` represents that instances of multiple dictionaries take one event together.

```plantuml
note as sync1
  sync python: LOG : receipts(receipt_id), cycles(base_date)
  sync go: LOG : receipts(receiptID), cycles(baseDate)
end note
```

`sync e : m₁(p₁), m₂(p₂)` combines the edges each dictionary generates for `e` into one edge.
The event of the combined edge carries the values carried by the edges each dictionary generates (`K` or `tuple K V`), arranged in the order written in `sync`, as a right-nested `tuple` (e.g., `tuple (tuple K₁ V₁) K₂`).
The only edge that a dictionary written in `sync` generates for that event is the combined edge.
`tau` cannot be `sync`ed.


## constrain

`constrain` adds a condition to the guards of generated edges.
A condition invisible from the local diagram (e.g., a condition about instances of another dictionary) is written here.

```plantuml
note bottom of runningReceipts
  constrain RECEIVE?r ; the quantity of r is a multiple of the number of items per box
end note
```

`constrain e?q ; c` adds `c` as a conjunction to the guards of all generated edges whose channel name and value direction match `e?q`.
`q` binds the value carried by the generated edge (`K` or `tuple K V`).
It is not added to hand-written edges.
The composite state the note is attached to is for rendering, and does not narrow the target.

## Edge names

The scope path of the name of an edge of a local diagram lists the titles of the Promotions enclosing the edge from the outside in (see Edge names in [`MODEL.md`](MODEL.md)).
