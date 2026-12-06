import LeanGlue.Protocol

open LeanGlue

/-- strerror of an error reading a file, as Python words it. -/
def strerror : IO.Error → String
  | .noFileOrDirectory .. => "No such file or directory"
  | .permissionDenied .. => "Permission denied"
  | .alreadyExists .. => "File exists"
  | .otherError _ m => m
  | e => toString e

/-- leanglue [DEFS]: answers the requests of standard input, one JSON line
each, on standard output (docs/GLUE_COMMANDS.md, Proof definitions). -/
def main (args : List String) : IO UInt32 := do
  let stderr ← IO.getStderr
  if args.length > 1 then
    stderr.putStrLn "usage: leanglue [DEFS]"
    return 1
  let prelude ← match args.head? with
    | none => pure ""
    | some p =>
      match ← (IO.FS.readFile p).toBaseIO with
      | .ok text => pure text
      | .error e =>
        stderr.putStrLn s!"csdfglue-lean: cannot read the DEFS {p}: {strerror e}"
        return 2
  let stdin ← IO.getStdin
  let stdout ← IO.getStdout
  let mut session : Protocol.Session := { prelude }
  repeat
    let line ← stdin.getLine
    if line.isEmpty then break
    if (strStrip line).isEmpty then continue
    let (s, out) ← Protocol.answer session line
    session := s
    stdout.putStr (out ++ "\n")
    stdout.flush
  return 0
