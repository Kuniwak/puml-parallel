import LeanGlue.Protocol
import LeanGlue.Lint
import LeanGlue.Lexer

/-! The session a glue starts with, given its DEFS: lint parsing an atom
under the syntax DEFS declares, and lift cutting it in Init alone, so that it
reads a diagram whatever DEFS holds. -/

namespace LeanGlue.Start

/-- build, built once: at the first time it is asked for, so that a
session asking for no atom starts at once. -/
def once (build : IO α) : IO (IO α) := do
  let cache ← IO.mkRef (none : Option (Except IO.Error α))
  return do
    let built ← match ← cache.get with
      | some built => pure built
      | none =>
        let built ← build.toBaseIO
        cache.set (some built)
        pure built
    IO.ofExcept built

/-- The session of a glue given defs, the files of DEFS by their base
names (none or one), read from path. -/
def session (defs : List (String × String)) (path : String) : IO Protocol.Session := do
  let initEnv ← once Lint.initEnvironment
  let defsEnv ← once do Lint.environment (← initEnv) ((defs.head?.map (·.2)).getD "") path
  return { defs, lint := fun pieces holes => return Lint.check (← defsEnv) pieces holes, scan := return Lexer.scan (← initEnv) }

end LeanGlue.Start
