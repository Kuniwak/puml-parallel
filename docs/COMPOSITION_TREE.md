Composition Tree Format
=======================
A JSON representation of the reference, hiding, and interface parallel expressions
needed to reduce every component's Composable State Diagram (see [SYNTAX.md](./SYNTAX.md))
to the single diagram that is checked for stable-failures refinement against a
top-level specification.

`csdfcompplantuml` reads a composition tree and prints the composed diagram as PlantUML.

```json
{
  "op": "HIDE",
  "proc": {
    "op": "INTERFACE_PARALLEL",
    "sync": ["EVT-A"],
    "procs": [
      {"op": "REFER", "path": "path/to/COMPONENT-A.puml"},
      {"op": "REFER", "path": "path/to/COMPONENT-B.puml"}
    ]
  },
  "channels": ["EVT-A", "EVT-B"]
}
```


Elements
--------
### Process expression
A reference expression, a hiding expression, or an interface parallel expression.

```
proc = refer-expr | hide-expr | para-expr
```


### Reference expression
A file path to an existing state diagram in the [CSDF](./SYNTAX.md) format. Both
`.puml` text files and `.png` images written by PlantUML are accepted, as
everywhere else in this repository. A relative path is resolved against the
directory of the tree file (against the current directory when the tree is read
from standard input), which `csdfcompplantuml -base` overrides. The path must not be empty.

```json
{
  "op": "REFER",
  "path": string
}
```


### Hiding expression
Hides the given channels of the given process (CSP hiding, `P \ {|c|}`): every
edge on one of them becomes an internal `tau` transition, whatever its fields. A
hidden field is a value the `tau` chooses, which the clauses still read by its
name. Channels that do not occur in the process are ignored.

```json
{
  "op": "HIDE",
  "channels": string[],
  "proc": proc
}
```


### Interface parallel expression
Composes the given processes in parallel synchronising on the given events (CSP
interface parallel). A single process composes to itself, and more than two
processes are folded with the same synchronisation set. At least one process is
required. A composition terminates once all its processes have: a process that
takes an end edge (`state --> [*]`) moves, by `tau`, to a state labelled `✓`
where it takes no event, and the composition has one end edge, from the state
where every process is in its `✓`.

```json
{
  "op": "INTERFACE_PARALLEL",
  "sync": string[],
  "procs": proc[]
}
```
