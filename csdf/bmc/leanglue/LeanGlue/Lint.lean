import Lean
import LeanGlue.Py
import LeanGlue.Sysroot

/-! lint: whether an atom parses as a term of Lean, its holes read as
identifiers, under the notation DEFS declares. It checks syntax only: it
does not elaborate the atom, so a name DEFS does not define or a term of
the wrong type is not its finding. -/

namespace LeanGlue.Lint

open Lean

/-- The environment of Init, of the toolchain the glue was built with. -/
def initEnvironment : IO Environment := do
  let root ← sysroot
  initSearchPath root
  try importModules #[{ module := `Init }] {} (loadExts := true)
  catch e => throw (IO.userError s!"cannot import Init of the toolchain {root} (set $LEAN_SYSROOT to the toolchain the glue was built with): {e}")

/-- The environment atoms are parsed in: init, Init's, then the commands of DEFS
after its header run, so that the syntax and the notation it declares
parse. The modules its header imports are not read, and what DEFS fails
to elaborate, such as a definition over the base module's Val, which is
not there, is no matter: only its syntax is read. -/
def environment (init : Environment) (defs : String) (path : String) : IO Environment := do
  let env := init
  let inputCtx := Parser.mkInputContext defs path
  let (_, afterHeader, _) ← Parser.parseHeader inputCtx
  let s ← Elab.IO.processCommands inputCtx afterHeader (Elab.Command.mkState env {} {})
  -- A command of DEFS that does not parse declares no notation, so every
  -- atom using it would be refused for the atom's fault: DEFS is refused.
  if let some cmd := s.commands.find? (·.hasMissing) then
    let line := match cmd.getPos? with
      | some pos => s!" at line {(inputCtx.fileMap.toPosition pos).line}"
      | none => ""
    throw (IO.userError s!"the DEFS {path} does not parse as Lean{line}")
  return s.commandState.env

/-- The identifier a hole is read as: the hole as it is shown, $N, quoted. -/
def holeName (i : Nat) : String := s!"«${i}»"

/-- The hole an identifier is, holeName's inverse; none for any other. -/
def holeOf (name : String) : Option Nat :=
  (name.dropPrefix? "«$").bind fun rest => (rest.toString.dropSuffix? "»").bind (·.toString.toNat?)

/-- The text of an atom with its holes as identifiers, each set apart by
spaces if pad, and for each of its characters the place it comes from in
the atom's sequence: each character of its pieces and each hole, in turn. -/
def text (pieces : Array String) (holes : Array Nat) (pad : Bool) : String × Array Nat := Id.run do
  let mut out := ""
  let mut origin : Array Nat := #[]
  let mut k := 0
  for h : p in [0:pieces.size] do
    for c in pieces[p].toList do
      out := out.push c
      origin := origin.push k
      k := k + 1
    if let some i := holes[p]? then
      for c in (if pad then s!" {holeName i} " else holeName i).toList do
        out := out.push c
        origin := origin.push k
      k := k + 1
  return (out, origin)

/-- The column of the atom as shown, its holes as $N, at which each place of
its sequence stands, and its end. -/
def columns (pieces : Array String) (holes : Array Nat) : Array Nat := Id.run do
  let mut cols : Array Nat := #[]
  let mut col := 0
  for h : p in [0:pieces.size] do
    for _ in pieces[p].toList do
      cols := cols.push col
      col := col + 1
    if let some i := holes[p]? then
      cols := cols.push col
      col := col + s!"${i}".length
  return cols.push col

/-- The index of the character at the byte offset byte of s. -/
def charIndex (s : String) (byte : Nat) : Nat := Id.run do
  let mut b := 0
  let mut k := 0
  for c in s.toList do
    if b ≥ byte then return k
    b := b + c.utf8Size
    k := k + 1
  return k

/-- Why the atom is no term of Lean, none when it parses as one. -/
def check (env : Environment) (pieces : Array String) (holes : Array Nat) : Option String := Id.run do
  let (input, origin) := text pieces holes (pad := false)
  let places := columns pieces holes
  let cols := (origin.map (places[·]!)).push places.back!
  let shown := pieces[0]!.toList ++ (holes.zip (pieces.extract 1 pieces.size)).toList.flatMap fun (h, p) => s!"${h}".toList ++ p.toList
  let ictx := Parser.mkInputContext input "<atom>"
  let p := Parser.andthenFn Parser.whitespace (Parser.categoryParserFnImpl `term)
  let s := p.run ictx { env, options := {} } (Parser.getTokenTable env) (Parser.mkParserState input)
  let s := if s.allErrors.isEmpty && !ictx.atEnd s.pos then s.mkError "end of input" else s
  let some (pos, _, err) := s.allErrors[0]? | return none
  let idx := charIndex input pos.byteIdx
  let off := cols[idx]?.getD (cols.back?.getD 0)
  let before := shown.take off
  let line := before.count '\n' + 1
  let col := match before.reverse.findIdx? (· == '\n') with
    | some k => k + 1
    | none => off + 1
  let place := if shown.contains '\n' then s!"at line {line}, column {col}" else s!"at column {col}"
  return some s!"the atom {PyVal.strRepr (String.ofList shown)} does not parse as a term of Lean: {place}: {toString err}"

end LeanGlue.Lint
