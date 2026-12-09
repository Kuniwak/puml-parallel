import Lean
import LeanGlue.Markers
import LeanGlue.Lint

/-! The tokens of an atom as Lean's own lexer cuts them, under the notation
of the environment lint parses in: each hole read as the identifier
«$N», which tokens make a conjunct or an argument is then decided on the
tokens (LeanGlue.Markers.lift), as csdf/bmc/provermarkers does. -/

namespace LeanGlue.Lexer

open Lean Markers

/-- The atom's text, each hole the identifier Lint.holeName set apart by
spaces, and for each of its characters the index of seq it comes from. -/
def source (seq : Seq) : String × Array Nat := Id.run do
  let mut out := ""
  let mut origin : Array Nat := #[]
  for h : k in [0:seq.size] do
    match seq[k] with
    | .ch c =>
      out := out.push c
      origin := origin.push k
    | .hole i =>
      for c in s!" {Lint.holeName i} ".toList do
        out := out.push c
        origin := origin.push k
  return (out, origin)

/-- The hole an identifier reads, none for any other. -/
def holeOf (name : String) : Option Nat :=
  (name.dropPrefix? "«$").bind fun rest => (rest.toString.dropSuffix? "»").bind (·.toString.toNat?)

/-- The tokens of seq, cut by Lean's lexer in env; a text Lean cannot cut,
or a string holding a hole, is a marker error. -/
def scan (env : Environment) (seq : Seq) : Py (Array Token) := do
  let (input, origin) := source seq
  let ictx := Parser.mkInputContext input "<atom>"
  let pmctx : Parser.ParserModuleContext := { env, options := {} }
  let table := Parser.getTokenTable env
  let charAt (byte : String.Pos.Raw) : Nat := Lint.charIndex input byte.byteIdx
  let mut s := Parser.whitespace.run ictx pmctx table (Parser.mkParserState input)
  let mut out : Array Token := #[]
  while !ictx.atEnd s.pos do
    s := (Parser.tokenFn []).run ictx pmctx table s
    if let some e := s.errorMsg then
      throw (marker s!"does not read as Lean: {e}")
    let stx := s.stxStack.back
    s := s.popSyntax
    let some a := stx.getPos? | throw (marker "holds a token of no place")
    let some b := stx.getTailPos? | throw (marker "holds a token of no place")
    let (i, j) := (charAt a, charAt b)
    let start := origin[i]!
    let stop := origin[j - 1]! + 1
    let text := String.Pos.Raw.extract input a b
    let spans := (seq.extract start stop).any fun | .hole _ => true | _ => false
    match stx with
    | .ident .. =>
      match holeOf text with
      | some h => out := out.push { kind := .hole, val := "", hole := h, start, stop }
      | none => out := out.push { kind := .id, val := text, start, stop }
    | .atom _ v =>
      -- () and [] are one token of Lean, two brackets of the markers.
      if v == "()" || v == "[]" then
        out := out.push { kind := .punct, val := v.take 1 |>.toString, start, stop := start + 1 }
        out := out.push { kind := .punct, val := v.drop 1 |>.toString, start := stop - 1, stop }
      else
        out := out.push { kind := if ["(", ")", "[", "]", ","].contains v then .punct else .op, val := v, start, stop }
    | _ =>
      if stx.isOfKind strLitKind then
        if spans then throw (marker "holds a hole in a string")
        let some v := stx.isStrLit? | throw (marker "holds a string Lean cannot read")
        out := out.push { kind := .string, val := v, start, stop }
      else if stx.isOfKind numLitKind then
        out := out.push { kind := .num, val := text, start, stop }
      else
        out := out.push { kind := .op, val := text, start, stop }
  return out

end LeanGlue.Lexer
