Python model
============

Implementation notes: how the Python code meets the model specification
(docs/MODEL.md), the driver guideline (docs/DRIVERS.md) and `emit`'s
obligations (docs/GLUE_PROTOCOL.md, Emitted models). The specifications
decide; this file describes the code.

**TypeValues.** The name the generator puts in the scope of the
definitions and the atoms is `type_values("T")`. A Python glue's
`type_values` reads the types of its session, given by the `checks`
request; nothing holds types for the process.

Types in DEFS
-------------

The helpers of csdfbmc.values build a DOMAIN (docs/GLUE_PROTOCOL.md,
Types in DEFS):

| DOMAIN | Python |
| --- | --- |
| the values listed | `("a", "b")` |
| a sample of values and those beyond it | `sample(values, beyond)` |
| records of fields, in order | `record(x=XS, y=YS)` |
| records never listed | `on_demand_record(x=XS, y=YS)` |
| partial maps of at most n keys | `partial_map(KS, VS, n)` |

The name enumerating a type is `type_values("T")` (TypeValues above).

A checks function's names are its parameters' names, and `null` in the
checks data is refused as `None` in a checks module is.

Paths
-----

The evaluator protocol's VALUE is written by csdfbmc/protocol.py.
