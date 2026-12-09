import LeanGlue.Lint

/-! The test of what lint elaborates of each command of DEFS (#541), and
that syntaxOf gives the syntax of each it takes in part: run
when `lake build` builds LeanGlueTests, which fails it on a command taken
otherwise than the table says, so that a command able to run code of
DEFS taken by mistake fails the build. -/

namespace LeanGlueTests.Lint

open Lean Elab Command LeanGlue.Lint

/-- Commands of DEFS and what lint elaborates of each. -/
def cases : List (String × Taken) := [
  ("syntax \"a\" : term", .whole),
  ("notation \"b\" => 0", .whole),
  ("/-- doc -/ notation \"b\" => 0", .whole),
  ("local notation \"b\" => 0", .whole),
  ("scoped notation \"b\" => 0", .whole),
  ("infix:65 \" +' \" => f", .whole),
  ("infixl:65 \" +' \" => f", .whole),
  ("infixr:65 \" +' \" => f", .whole),
  ("prefix:max \"♯\" => f", .whole),
  ("postfix:max \"♯\" => f", .whole),
  ("declare_syntax_cat c", .whole),
  ("namespace A", .whole),
  ("section", .whole),
  ("section S", .whole),
  ("end", .whole),
  ("end A", .whole),
  ("open Nat", .whole),
  ("open scoped Nat", .whole),
  ("macro \"m\" : term => `(0)", .header),
  ("elab \"e\" : term => pure default", .header),
  ("open Nat in notation \"b\" => 0", .scoped),
  ("open Nat in macro \"m\" : term => `(0)", .scoped),
  ("open Nat in #eval 1", .skipped),
  ("open Nat in def x := 1", .skipped),
  ("open Nat in @[simp] notation \"b\" => 0", .skipped),
  ("set_option hygiene false in notation \"b\" => 0", .skipped),
  ("def x := 1", .skipped),
  ("theorem t : True := trivial", .skipped),
  ("instance : Inhabited Nat := ⟨0⟩", .skipped),
  ("#eval 1", .skipped),
  ("initialize pure ()", .skipped),
  ("run_cmd pure ()", .skipped),
  ("macro_rules | `(b) => `(0)", .skipped),
  ("elab_rules : term | `(b) => pure default", .skipped),
  ("set_option hygiene false", .skipped),
  ("attribute [simp] x", .skipped),
  ("syntax s := \"x\"", .skipped),
  ("@[inherit_doc] notation \"b\" => 0", .skipped),
  ("@[init f] syntax \"a\" : term", .skipped),
  ("@[simp] infixl:65 \" +' \" => f", .skipped),
  ("@[inherit_doc] macro \"m\" : term => `(0)", .skipped),
  ("@[inherit_doc] elab \"e\" : term => pure default", .skipped)]

#eval show CommandElabM Unit from do
  let mut wrong : Array String := #[]
  for (src, want) in cases do
    match Parser.runParserCategory (← getEnv) `command src with
    | .error e => wrong := wrong.push s!"the case {src} does not parse: {e}"
    | .ok cmd =>
      let got := taken cmd
      unless got == want do
        wrong := wrong.push s!"lint takes of {src} {repr got}, not {repr want}"
      if want == .header || want == .scoped then
        if (← syntaxOf cmd).isNone then
          wrong := wrong.push s!"lint elaborates nothing of {src}, which it takes as {repr want}"
  unless wrong.isEmpty do throwError ("\n".intercalate wrong.toList)

end LeanGlueTests.Lint
