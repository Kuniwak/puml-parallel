Witness search
==============

Explores the states a model reaches breadth first, as the bounded model
checker does, and writes a trace to each edge of the diagram and to each
end it reaches, the first met, in place of a report.


Interface
---------

| Transport | Arguments | Output | Exit status | Conformance cases |
|---|---|---|---|---|
| main, standard streams and files | `--witness DIR`, `--max-states`, `--jobs` | trace JSONs under DIR, their paths as a TSV of the column `path` on stdout, warnings on stderr | 0 written, 2 the search failed | none language-neutral (#690) |

It reads core, and `edges` to tell the edges apart. csdfirbmc does not
take `--witness`. It reuses the bounded model checker's breadth-first
traversal with its own visitor, the edges a state takes, and its own
folder, the first trace to each edge and end.
