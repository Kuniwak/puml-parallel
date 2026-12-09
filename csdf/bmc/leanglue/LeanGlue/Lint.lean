import Lean
import LeanGlue.Py
import LeanGlue.Sysroot

/-! lint: whether an atom parses as a term of Lean, its holes read as
identifiers, under the syntax DEFS declares, elaborating only its commands
declaring syntax, so that none of its code runs. It checks syntax only: it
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

/-- The commands of DEFS lint elaborates: those declaring syntax and those
scoping it, whose elaboration runs no code of DEFS (#541). -/
def syntaxKinds : List SyntaxNodeKind :=
  [``Parser.Command.syntax, ``Parser.Command.notation, ``Parser.Command.mixfix,
   ``Parser.Command.syntaxCat, ``Parser.Command.namespace, ``Parser.Command.section,
   ``Parser.Command.end, ``Parser.Command.open]

/-- Whether cmd carries attributes, which may run code when they are added:
syntax, notation, the mixfixes, macro and elab hold them, if any, as their
optional second argument. -/
def attributed (cmd : Syntax) : Bool :=
  cmd.getNumArgs > 1 && cmd[1][0].isOfKind ``Parser.Term.attributes

/-- What lint elaborates of a command of DEFS: the command whole, only the
syntax its header declares, the command an open .. in scopes, or nothing. -/
inductive Taken where
  | whole
  | header
  | scoped
  | skipped
  deriving DecidableEq, Repr, Inhabited

/-- What lint elaborates of cmd, a command of DEFS, deciding that no code of
DEFS runs (#541): a command of syntaxKinds whole; of a macro or an elab the
syntax its header declares, never its body; an open .. in of a command it
takes; nothing of any other, nor of one carrying attributes. -/
partial def taken (cmd : Syntax) : Taken :=
  if attributed cmd then .skipped
  else if syntaxKinds.contains cmd.getKind then .whole
  else if cmd.isOfKind ``Parser.Command.macro || cmd.isOfKind ``Parser.Command.elab then .header
  else if cmd.isOfKind ``Parser.Command.in && cmd[0].isOfKind ``Parser.Command.open && taken cmd[2] != .skipped then .scoped
  else .skipped

open Elab Command in
/-- The command lint elaborates of cmd, a command of DEFS, as taken
decides: none when it is skipped. -/
partial def syntaxOf (cmd : Syntax) : CommandElabM (Option Syntax) := do
  match taken cmd with
  | .skipped => return none
  | .whole => return some cmd
  | .scoped => return (← syntaxOf cmd[2]).map fun inner => cmd.setArg 2 inner
  | .header =>
    match cmd with
    | `($[$doc?:docComment]? $attrKind:attrKind macro$[:$prec?]? $[(name := $name?)]? $[(priority := $prio?)]? $args:macroArg* : $cat => $_) =>
      header doc? attrKind prec? name? prio? args cat
    | `($[$doc?:docComment]? $attrKind:attrKind elab$[:$prec?]? $[(name := $name?)]? $[(priority := $prio?)]? $args:macroArg* : $cat $[<= $_]? => $_) =>
      header doc? attrKind prec? name? prio? args cat
    | _ => throwError "lint takes {cmd} as a macro or an elab but cannot read its header"
where
  header doc? attrKind prec? name? prio? args cat := do
    let parts ← args.mapM fun arg => return (← expandMacroArg arg).1
    return some (← `($[$doc?:docComment]? $attrKind:attrKind syntax$[:$prec?]? $[(name := $name?)]? $[(priority := $prio?)]? $[$parts]* : $cat))

/-- The environment atoms are parsed in: init, Init's, then the syntax DEFS
declares, its commands after its header read one by one and only what
syntaxOf takes of each elaborated, so that no code of DEFS runs. The
modules its header imports are not read. A command whose elaboration
fails, such as a notation naming a definition lint skips, is no matter:
the syntax it declares is kept; DEFS with a command that does not parse
is refused. -/
def environment (init : Environment) (defs : String) (path : String) : IO Environment := do
  let inputCtx := Parser.mkInputContext defs path
  let (_, afterHeader, _) ← Parser.parseHeader inputCtx
  let ctx : Elab.Command.Context := { fileName := path, fileMap := inputCtx.fileMap, snap? := none, cancelTk? := none }
  let state ← IO.mkRef (Elab.Command.mkState init {} {})
  let mut pos := afterHeader
  repeat
    let s ← state.get
    let scope := s.scopes.head!
    let pmctx := { env := s.env, options := scope.opts, currNamespace := scope.currNamespace, openDecls := scope.openDecls }
    let (cmd, next, _) := Parser.parseCommand inputCtx pmctx pos {}
    pos := next
    if Parser.isTerminalCommand cmd then break
    let line := match cmd.getPos? with
      | some pos => s!" at line {(inputCtx.fileMap.toPosition pos).line}"
      | none => ""
    -- A command of DEFS that does not parse declares no syntax, so every
    -- atom using it would be refused for the atom's fault: DEFS is refused,
    -- and so it is when lint cannot read what it takes of a command.
    if cmd.hasMissing then
      throw (IO.userError s!"the DEFS {path} does not parse as Lean{line}")
    let stx? ← match ← (syntaxOf cmd ctx state).toBaseIO with
      | .ok stx? => pure stx?
      | .error e => throw (IO.userError s!"the DEFS {path} cannot be read by lint{line}: {← e.toMessageData.toString}")
    -- What elaborating it says, such as an error, is no matter.
    if let some stx := stx? then
      discard <| (Elab.Command.elabCommandTopLevel stx ctx state).toBaseIO
    state.modify fun s => { s with messages := {} }
  return (← state.get).env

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
