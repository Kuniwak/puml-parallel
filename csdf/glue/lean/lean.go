// Package lean is the Lean glue, lexing by Lean.Parser.tokenFn, the program csdfglue-lean runs
// (docs/GLUE_PROTOCOL.md, Proof definitions): a proof glue written in Lean
// 4, in this directory, that `lake build` writes to .lake/build/bin/leanglue.
// It answers defs, define and render as the reference glue
// csdfglue-lean-noprover (csdf/glue/noprover) answers them, byte for byte
// (testdata/conformance), hello too but for lint in its supports; emit
// alike, the model of a diagram (docs/PROOF_MODEL.md) beside the base
// library it imports, CsdfValue.lean and CsdfModel.lean, read from
// csdf/proofmodel (testdata/emit); lift
// with the atoms cut by Lean's own lexer, as the reference glue but for the
// words of an error and the spellings Lean reads otherwise (testdata/lift);
// and lint,
// which parses an atom as a term of Lean under the syntax its DEFS declares,
// running none of its code, without elaborating it (testdata/lint).
package lean

// Convention is the name of the file of the Lean glue's convention
// (docs/GLUE_PROTOCOL.md, Definitions).
const Convention = "CsdfDefs.lean"

// Command is the name csdfglue-lean finds the Lean glue by on the PATH.
const Command = "leanglue"

// Built is where `lake build` in this directory writes the Lean glue,
// relative to it.
const Built = ".lake/build/bin/leanglue"
