import Lake
open Lake DSL

-- The Lean glue csdfglue-lean runs (README.md, docs/GLUE_COMMANDS.md):
-- `lake build` writes .lake/build/bin/leanglue.
package leanglue

-- The tables LeanGlue reads with include_str, which lake does not track:
-- needed, so that a change of one rebuilds the library.
input_file messagesJson where
  path := "../../../csdfbmc/messages/messages.json"
  text := true

input_file constructsJson where
  path := "../../../csdfbmc/constructs/constructs.json"
  text := true

input_file valueLean where
  path := "../../obligationir/lean/CsdfValue.lean"
  text := true

input_file modelLean where
  path := "../../proofmodel/CsdfModel.lean"
  text := true

lean_lib LeanGlue where
  needs := #[messagesJson, constructsJson, valueLean, modelLean]

@[default_target] lean_exe leanglue where
  root := `Main
  supportInterpreter := true

-- The tests of LeanGlue run when lake builds them (LeanGlueTests): a test
-- that fails fails the build.
@[default_target] lean_lib LeanGlueTests where
  globs := #[.submodules `LeanGlueTests]
