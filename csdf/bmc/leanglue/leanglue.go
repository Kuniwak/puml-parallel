// Package leanglue is the Lean glue, the program csdfglue-lean runs
// (docs/GLUE_COMMANDS.md, Proof definitions): a proof glue written in Lean
// 4, in this directory, that `lake build` writes to .lake/build/bin/leanglue.
// It answers defs, define and render as the reference glue
// csdfglue-lean-noprover (csdf/bmc/proverglue) answers them, byte for byte
// (testdata/conformance), hello too but for lint in its supports; lift
// with the atoms cut by Lean's own lexer, as the reference glue but for the
// words of an error and the spellings Lean reads otherwise (testdata/lift);
// and lint,
// which parses an atom as a term of Lean under the syntax its DEFS declares,
// running none of its code, without elaborating it (testdata/lint).
package leanglue

import "github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"

// Convention is the name of the file of the Lean glue's convention
// (docs/GLUE_COMMANDS.md, Definitions).
const Convention = "CsdfDefs.lean"

// Choice is how csdfglue-lean finds the Lean glue: $CSDF_LEAN_GLUE, a path
// or a name on the PATH, else leanglue on the PATH.
var Choice = gluelaunch.Choice{Variable: "CSDF_LEAN_GLUE", Default: "leanglue"}

// Built is where `lake build` in this directory writes the Lean glue,
// relative to it.
const Built = ".lake/build/bin/leanglue"
