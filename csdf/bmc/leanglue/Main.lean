import LeanGlue.Protocol
import LeanGlue.Lint
import LeanGlue.Lexer

open LeanGlue

/-- strerror of an error reading a file, as Python words it. -/
def strerror : IO.Error → String
  | .noFileOrDirectory .. => "No such file or directory"
  | .permissionDenied .. => "Permission denied"
  | .alreadyExists .. => "File exists"
  | .otherError _ m => m
  | e => toString e

/-- build, built once: at the first atom it is asked for, so that a
session asking none starts at once. -/
def once (build : IO Lean.Environment) : IO (IO Lean.Environment) := do
  let cache ← IO.mkRef (none : Option (Except IO.Error Lean.Environment))
  return do
    let built ← match ← cache.get with
      | some built => pure built
      | none =>
        let built ← build.toBaseIO
        cache.set (some built)
        pure built
    IO.ofExcept built

/-- Whether name is the name of a module of Lean a DEFS may have: an
identifier of ASCII letters, digits and underscores, not beginning with
a digit, as csdfglue-lean-noprover reads it. -/
def moduleName (name : String) : Bool :=
  match name.toList with
  | c :: cs => (c.isAlpha || c == '_') && cs.all fun c => c.isAlphanum || c == '_'
  | [] => false

/-- The base module the skeleton writes, whose name no DEFS has. -/
def baseModule : String := "CsdfValue"

/-- Why the DEFS at path is not named after a module of its own, as
csdfglue-lean-noprover words it, none when it is. -/
def misnamed (path : String) : Option String :=
  let file := (System.FilePath.mk path).fileName.getD path
  let unnamed := s!"the DEFS {path} is not named after a module of lean: a DEFS is a file NAME.lean, NAME the name of its module"
  match file.dropSuffix? ".lean" with
  | some m =>
    let m := m.toString
    if !moduleName m then some unnamed
    else if m == baseModule then some s!"the DEFS {path} is named after the base module {baseModule}; rename it"
    else none
  | none => some unnamed

/-- leanglue [DEFS]: answers the requests of standard input, one JSON line
each, on standard output (docs/GLUE_COMMANDS.md, Proof definitions). -/
unsafe def main (args : List String) : IO UInt32 := do
  let stderr ← IO.getStderr
  if args.length > 1 then
    stderr.putStrLn "usage: leanglue [DEFS]"
    return 1
  let path := args.head?.getD "<no DEFS>"
  let defs ← match args.head? with
    | none => pure []
    | some p =>
      if let some why := misnamed p then
        stderr.putStrLn s!"csdfglue-lean: {why}"
        return 2
      match ← (IO.FS.readFile p).toBaseIO with
      | .ok text => pure [((System.FilePath.mk p).fileName.getD p, text)]
      | .error e =>
        stderr.putStrLn s!"csdfglue-lean: cannot read the DEFS {p}: {strerror e}"
        return 2
  Lean.enableInitializersExecution
  -- lint parses an atom under the notation of DEFS; lift cuts it in Init
  -- alone, so that it reads a diagram whatever DEFS holds.
  let initEnv ← once Lint.initEnvironment
  let defsEnv ← once do Lint.environment (← initEnv) ((defs.head?.map (·.2)).getD "") path
  let lint : Protocol.Lint := fun pieces holes => return Lint.check (← defsEnv) pieces holes
  let stdin ← IO.getStdin
  let stdout ← IO.getStdout
  let mut session : Protocol.Session := { defs, lint, scan := return Lexer.scan (← initEnv) }
  repeat
    let line ← stdin.getLine
    if line.isEmpty then break
    if (strStrip line).isEmpty then continue
    let (s, out) ← Protocol.answer session line
    session := s
    stdout.putStr (out ++ "\n")
    stdout.flush
  return 0
