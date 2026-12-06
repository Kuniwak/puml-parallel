import Lake
open Lake DSL

-- The Lean glue csdfglue-lean runs (README.md, docs/GLUE_COMMANDS.md):
-- `lake build` writes .lake/build/bin/leanglue.
package leanglue

lean_lib LeanGlue

@[default_target] lean_exe leanglue where
  root := `Main
  supportInterpreter := true
