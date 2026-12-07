// Package isabelleglue is the Isabelle glue, the program csdfglue-isabelle
// runs (docs/GLUE_COMMANDS.md, Proof definitions): a proof glue written in
// Isabelle/ML, in this directory, which bin/isabelleglue loads into
// isabelle ML_process on the heap of HOL. It answers as the Python glue
// csdfbmc.prover_glue isabelle answers, byte for byte (testdata).
package isabelleglue

import "github.com/Kuniwak/puml-parallel/v14/csdfbmc"

// Choice is how csdfglue-isabelle finds the Isabelle glue:
// $CSDF_ISABELLE_GLUE, a path or a name on the PATH, else isabelleglue on
// the PATH.
var Choice = csdfbmc.Choice{Variable: "CSDF_ISABELLE_GLUE", Default: "isabelleglue"}

// Script is the script running the Isabelle glue, relative to this
// directory.
const Script = "bin/isabelleglue"
