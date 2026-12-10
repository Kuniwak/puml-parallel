import Lean.Elab.Command
import LeanGlue.Constructs

/-! The test of checkRow (constructs.Row.Check): a row that may leave out
shapes has a phrase for that in every language it has a template in. Run
when `lake build` builds LeanGlueTests, which fails it on a wrong case. -/

namespace LeanGlueTests.Constructs

open Lean Elab Command LeanGlue

private def row : String :=
  "{\"name\": \"p\", \"shapes\": [\"term\", \"form\"], \"templates\": {\"en\": \"x\", \"ja\": \"x\"}"

/-- Rows of a table and what checkRow says of each. -/
def cases : List (String × String × Option String) := [
  ("no optional shape", row ++ "}", none),
  ("an omitted template in each language",
    row ++ ", \"optional\": 1, \"omitted_templates\": {\"en\": \"y\", \"ja\": \"y\"}}", none),
  ("a language without one", row ++ ", \"optional\": 1, \"omitted_templates\": {\"en\": \"y\"}}",
    some "the construct p may leave out arguments but has no omitted template in ja")
]

run_cmd do
  let mut wrong := #[]
  for (name, src, want) in cases do
    match Json.loads src with
    | .ok r =>
      let got := checkRow r
      unless got == want do wrong := wrong.push s!"{name}: checkRow gives {repr got}, not {repr want}"
    | .error _ => wrong := wrong.push s!"{name}: the row does not parse"
  unless wrong.isEmpty do throwError ("\n".intercalate wrong.toList)

end LeanGlueTests.Constructs
