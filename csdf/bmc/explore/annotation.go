package explore

// Annotation is the name of the annotation the reductions of bounded
// model checking write (core.Diagram.Annotations), the pass csdfirbmcshrink,
// each under its own key: {"removed": [the variables Coned removed]};
// {"independent": {CONTROL STATE: {MAP: {EDGE INDEX: KEY FIELD}}}}, the
// maps whose instances move independently in each control state
// (Independence), each with the edges that move an instance of it, by
// their index among the diagram's edges, and the received field whose
// instance each moves, a control state with none left out; and
// {"symmetry": core.Symmetry} (SymmetryAnnotated).
const Annotation = "csdfirbmcshrink"
