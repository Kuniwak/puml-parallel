Glossary
========

Composable State Diagram Format
-------------------------------
A representation format for state transition diagrams.
Refer to SYNTAX.md for grammar rules.
It is a subset of PlantUML's state diagram notation.

Assumption
----------
What a diagram assumes of its runs as a whole, written as a floating note
holding one `assume` line. A fairness assumption is the typical one: no guard
can say that a job whose priority keeps being raised eventually completes,
because a guard is about one step. The text is opaque, like a predicate, and
the obligation compilers carry it as a hypothesis of the theorem.
Refer to SYNTAX.md.

Promotion
---------
Writing a family of like instances as one state variable holding a partial map
from instance IDs to local states, and every local transition as a self-loop on
the global state that updates one key of that map.
The term is Z's; the CSP reading is `F_G(⟦Local♯⟧) = (||| id : ID @ Local♯[[e.(o, o') <- e.id.(o, o')]]) [| E_pub |] M_G`, the local diagram with its observations in parallel with the tracker M_G (docs/CLAUSE_DESIGN.md).
`csdfpromote` generates that form from the diagram of one instance.
Refer to PROMOTION.md.

Global diagram
--------------
The diagram that holds the promotion directives and the state variables the
families live in. It is hand-written and it renders.

Local diagram
-------------
The Composable State Diagram of one instance, named by a `<<promote>>` block's
`!include`. Its start state means that the instance does not exist.
Its grammar is the ordinary one.

Expanded form
-------------
What `csdfpromote` prints: plain Composable State Diagram syntax with every
directive consumed, each family kept as a `<<family>>` block
(docs/PROMOTION.md, Output). It is what the other tools read, and it is never
drawn.

Glue
----
A command that reads and evaluates a diagram's clauses in one language, and
may emit the diagram's model, answering the tools over the glue protocol.
Refer to docs/glues/README.md and docs/glues/capabilities.md.

Model
-----
A diagram's labelled transition system as a package of one language, written
by a glue's `emit`: its parts, values, states and events, and the model
protocol, specified language-neutrally with a binding per language.
Refer to docs/models/README.md.

Driver
------
A package that adds a capability to a model (bounded model checking, the
witness search, judging guards, animation) and gives it an interface, chosen
for the context it is used in. It depends on the model specification alone.
Refer to docs/drivers/README.md and docs/drivers/.
