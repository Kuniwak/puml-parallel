// Package explore walks the reachable states of a diagram breadth first, as
// csdfirbmc does (csdfbmc/explore.py): it evaluates the builtins and ∃ itself,
// holds the values (csdf/bmc/value), and asks one side process, through the
// evaluator protocol (csdf/glue/protocol), about the atoms, the functions of the
// environment and the checks module.
package explore
