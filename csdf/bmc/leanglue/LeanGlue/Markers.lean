import LeanGlue.Constructs

/-! The markers of the Lean proof glue, version 2, as
csdf/bmc/provermarkers spells and lifts them (docs/NO_BUILTIN_SYNTAX.md,
Proof glues): each construct is spelled as an application of the
skeleton's csdf_* constant, its arguments separated by spaces, and exactly
those applications are lifted back. -/

namespace LeanGlue.Markers

open PyVal

/-- The prefix reserved for the skeleton's constants. -/
def prefix_ : String := "csdf_"
def conjunction : String := "∧"
def looser : Array String := #["∨", "→", "↔", "∀", "∃", "λ", "fun", "||", "&&", "->", "<->", "if", "let", "match"]
def operatorChars : List Char := "-<>|&=~:+*/!^%".toList

/-- A character of an atom's text, or a hole, the index of the argument it reads. -/
inductive Piece where
  | ch (c : Char)
  | hole (i : Nat)
  deriving Inhabited, BEq

abbrev Seq := Array Piece

def marker (msg : String) : Err := .marker msg

def chars (s : String) : Seq := s.toList.toArray.map .ch

/-- _index: i as the index of an argument. -/
def index (i : PyVal) : Py Nat :=
  match i with
  | .int n => if n ≥ 0 then pure n.toNat else throw (valueError s!"{i.repr} is not the index of an argument")
  | _ => throw (valueError s!"{i.repr} is not the index of an argument")

/-- list(x) of a piece of text, as its characters. -/
private def textChars (x : PyVal) : Py Seq := do
  let xs ← x.items
  xs.mapM fun
    | .str s => match s.toList with
      | [c] => pure (Piece.ch c)
      | _ => throw (typeError "a piece of an atom's text is a string")
    | _ => throw (typeError "a piece of an atom's text is a string")

/-- text[1:] of the text of an atom. -/
private def tail (text : PyVal) : Py (Array PyVal) := do
  match text with
  | .list xs => pure (xs.extract 1 xs.size)
  | .str s => pure ((s.toList.drop 1).toArray.map fun c => .str (String.singleton c))
  | _ => throw (typeError "the text of an atom is a list")

/-- _flatten: the text of an atom as a list of its characters, each hole
the index of the argument it reads. -/
def flatten (atom : PyVal) : Py Seq := do
  let text ← atom.item "text"
  let holes ← atom.item "holes"
  let nt ← text.length
  let nh ← holes.length
  if nt != nh + 1 then
    throw (valueError s!"an atom has one piece of text more than it has holes, not {nt} pieces for {nh} holes")
  let mut out ← textChars (← text.index 0)
  let hs ← holes.items
  let ts ← tail text
  for (h, t) in hs.zip ts do
    out := out.push (.hole (← index h))
    out := out ++ (← textChars t)
  return out

/-- _unflatten: the pieces of text of seq and the holes between them. -/
def unflatten (seq : Seq) : Array String × Array Nat := Id.run do
  let mut text : Array String := #[]
  let mut holes : Array Nat := #[]
  let mut piece := ""
  for x in seq do
    match x with
    | .hole i => text := text.push piece; holes := holes.push i; piece := ""
    | .ch c => piece := piece.push c
  return (text.push piece, holes)

/-- _shown: an atom's text with its holes as $0, $1, …. -/
def shown (seq : Seq) : String :=
  seq.foldl (fun s x => match x with | .ch c => s.push c | .hole i => s ++ "$" ++ toString i) ""

def isEscaped (c : Char) : Bool := c.toNat < 0x20 || c.toNat == 0x7f

private def hex2 (n : Nat) : String :=
  let s := String.ofList (Nat.toDigits 16 n)
  if s.length < 2 then "0" ++ s else s

/-- _string: a string as Lean writes it in the markers. -/
def string (s : String) : String := Id.run do
  let mut out := "\""
  for c in s.toList do
    if c == '"' || c == '\\' then out := out.push '\\' |>.push c
    else if isEscaped c then out := out ++ "\\x" ++ hex2 c.toNat
    else out := out.push c
  return out.push '"'

def signed (n : Int) : String := if n < 0 then s!"({n})" else toString n

/-- _float_parts: a finite float as (-1)^neg · sig · 2^exp, sig odd. -/
def floatParts (b : UInt64) : Bool × Nat × Int := Id.run do
  if Double.isZero b then return (false, 0, 0)
  let (m, e) := Double.magnitude b
  let mut m := m
  let mut e := e
  while m % 2 == 0 do
    m := m / 2
    e := e + 1
  return (Double.isNeg b, m, e)

/-- _literal: a value as the skeleton's val constructors spell it. -/
partial def literal (v : PyVal) : Py String := do
  match v with
  | .bool b => return s!"Val.ValBool {if b then "true" else "false"}"
  | .int i => return s!"Val.ValInt {signed i}"
  | .float b =>
    if !Double.isFinite b then throw (valueError s!"{v.repr} has no literal in the markers")
    let (neg, sig, ex) := floatParts b
    return s!"Val.ValFloat {if neg then "true" else "false"} {sig} {signed ex}"
  | .str s => return s!"Val.ValString {string s}"
  | .list xs | .tuple xs => return s!"Val.ValArray [{", ".intercalate (← xs.mapM literal).toList}]"
  | .fmap kvs | .inst kvs _ =>
    let some keyed := kvs.mapM (fun | (.str k, x) => some (k, x) | _ => none) | refuse
    let sorted := keyed.qsort (fun a b => a.1 < b.1)
    let entries ← sorted.mapM fun (k, x) => return s!"({string k}, {← literal x})"
    return s!"Val.ValDict [{", ".intercalate entries.toList}]"
  | _ => refuse
where
  refuse : Py String := throw (valueError s!"{v.repr} has no literal in the markers: a literal is an integer, a float, a string, a truth value, or an array or an object of literals")

/-- _only_key: the one key of a form or a term. -/
def onlyKey (form : PyVal) : Py String :=
  match form with
  | .dict #[(k, _)] => pure k
  | _ => throw (valueError s!"a form or a term is an object of one key, not {form.repr}")

/-- _list: the arguments of a construct as a list. -/
def asList (args : PyVal) : Py (Array PyVal) :=
  match args with
  | .list xs => pure xs
  | _ => throw (valueError s!"the arguments of a construct are a list, not {args.repr}")

def seqList (items : Array Seq) : Seq := Id.run do
  let mut out : Seq := #[.ch '[']
  for h : k in [0:items.size] do
    if k > 0 then out := out ++ chars ", "
    out := out ++ items[k]
  return out.push (.ch ']')

def constructNames : String := ", ".intercalate (constructs.toList.map (·.name))

mutual

/-- _top: a FORM standing as a conjunct. -/
partial def top (form : PyVal) : Py Seq := do
  let name ← onlyKey form
  let x := (form.get? name).getD .null
  if name == "and" then return ← conjunction_ x
  if name == "atom" then return ← flatten x
  if let some c := construct? name then
    if c.term then throw (valueError s!"the construct {name} is a TERM, which does not stand as a conjunct")
  construct name x

partial def conjunction_ (forms : PyVal) : Py Seq := do
  let fs ← asList forms
  let mut out : Seq := #[]
  for h : i in [0:fs.size] do
    let f := fs[i]
    if i > 0 then out := out ++ chars s!" {conjunction} "
    let name ← onlyKey f
    if name != "and" && name != "atom" then out := out ++ (← top f)
    else out := out ++ #[.ch '('] ++ (← top f) ++ #[.ch ')']
  return out

partial def construct (name : String) (args : PyVal) : Py Seq := do
  let some c := construct? name
    | throw (valueError s!"no construct {strRepr name}; the constructs are {constructNames}")
  let args ← match c.fields with
    | none => asList args
    | some fs => fs.mapM fun f => args.item f
  let n := c.shapes.size
  let fixed := args.extract 0 n
  let rest := args.extract n args.size
  if fixed.size < n || (c.rest.isNone && !rest.isEmpty) || (c.rest.isSome && rest.size < c.least) then
    throw (valueError s!"the construct {name} takes no {args.size} arguments")
  let mut out := chars c.spelling
  for (shape, a) in c.shapes.zip fixed do
    out := out.push (.ch ' ') ++ (← arg shape a)
  if let some r := c.rest then
    out := out.push (.ch ' ') ++ seqList (← rest.mapM (arg r))
  return out

partial def arg (shape : String) (a : PyVal) : Py Seq := do
  if shape == "term" then
    let kind ← onlyKey a
    let x := (a.get? kind).getD .null
    if kind == "arg" then return #[.hole (← index x)]
    if kind == "value" then return chars ("(" ++ (← literal x) ++ ")")
    if kind == "index" || kind == "field" then return #[.ch '('] ++ (← construct kind x) ++ #[.ch ')']
    if kind == "term" then return #[.ch '('] ++ (← flatten x) ++ #[.ch ')']
    throw (valueError s!"a term is an arg, a value, an index, a field or a term, not {a.repr}")
  if shape == "string" then
    match a with
    | .str s => return chars (string s)
    | _ => throw (valueError s!"{a.repr} is not a name, which a marker writes as a string")
  if shape == "hole" then return #[.hole (← index a)]
  if shape == "holes" then return seqList (← (← asList a).mapM fun h => return #[.hole (← index h)])
  if shape == "pairs" then
    return seqList (← (← asList a).mapM fun p => do
      let x ← index (← p.index 0)
      let y ← index (← p.index 1)
      return #[.ch '(', .hole x, .ch ',', .ch ' ', .hole y, .ch ')'])
  if shape == "bindings" then
    return seqList (← (← asList a).mapM fun b => do
      let h ← index (← b.item "hole")
      let t ← arg "term" (← b.item "term")
      return #[.ch '(', .hole h, .ch ',', .ch ' '] ++ t ++ #[.ch ')'])
  if shape == "form" then return #[.ch '('] ++ (← top a) ++ #[.ch ')']
  throw (valueError s!"no shape {strRepr shape}")

end

/-- atom_of: the ATOM of the pieces and holes, its arguments primed as primed says. -/
def atomOf (text : Array String) (holes : Array Nat) (primed : PyVal) : Py PyVal := do
  for h in holes do
    let n ← primed.length
    if h ≥ n then throw (valueError s!"the form reads an argument beyond the {n} primed says")
  let ps ← primed.items
  return obj [("text", .list (text.map .str)), ("holes", .list (holes.map fun (h : Nat) => PyVal.int (Int.ofNat h))), ("primed", .list ps)]

/-- render: the atom spelling form, its arguments primed as primed says. -/
def render (form primed : PyVal) : Py PyVal := do
  let (text, holes) := unflatten (← top form)
  atomOf text holes primed

/-! lift -/

inductive Kind where
  | hole | string | id | num | punct | op
  deriving BEq, Inhabited

/-- A token: its kind, its text (a string's value; "" for a hole), the hole it
reads, and where it starts and ends in the atom's sequence. -/
structure Token where
  kind : Kind
  val : String
  hole : Nat := 0
  start : Nat
  stop : Nat
  deriving Inhabited

private def strAt (seq : Seq) (i : Nat) : Option Char :=
  match seq[i]? with
  | some (.ch c) => some c
  | _ => none

private def isHexLower (c : Char) : Bool := ('0' ≤ c && c ≤ '9') || ('a' ≤ c && c ≤ 'f')

private def hexValue (s : String) : Nat :=
  s.toList.foldl (fun n c => n * 16 + (if c ≤ '9' then c.toNat - '0'.toNat else c.toNat - 'a'.toNat + 10)) 0

/-- _scan: the tokens of an atom's sequence. -/
def scan (seq : Seq) : Py (Array Token) := do
  let n := seq.size
  let mut tokens : Array Token := #[]
  let mut i := 0
  while i < n do
    match seq[i]! with
    | .hole h =>
      tokens := tokens.push { kind := .hole, val := "", hole := h, start := i, stop := i + 1 }
      i := i + 1
    | .ch x =>
      if isSpace x then
        i := i + 1
      else if "()[],".contains x then
        tokens := tokens.push { kind := .punct, val := String.singleton x, start := i, stop := i + 1 }
        i := i + 1
      else if x == '"' then
        let mut j := i + 1
        let mut cs := ""
        let mut closed := false
        while j < n do
          match seq[j]! with
          | .ch '"' => closed := true; break
          | .hole _ => throw (marker "holds a hole in a string")
          | .ch '\\' =>
            let esc := strAt seq (j + 1)
            if esc == some '"' || esc == some '\\' then
              cs := cs.push esc.get!
              j := j + 2
              continue
            let hexa := String.ofList ((seq.extract (j + 2) (j + 4)).toList.filterMap fun | .ch c => some c | _ => none)
            if esc == some 'x' && hexa.length == 2 && hexa.toList.all isHexLower && isEscaped (Char.ofNat (hexValue hexa)) then
              cs := cs.push (Char.ofNat (hexValue hexa))
              j := j + 4
              continue
            throw (marker "holds an escape the markers do not write: a string escapes only \\\", \\\\ and a control character as \\xhh")
          | .ch c =>
            if isEscaped c then throw (marker "holds a control character unescaped in a string")
            cs := cs.push c
            j := j + 1
        if !closed then throw (marker "holds an unclosed string")
        tokens := tokens.push { kind := .string, val := cs, start := i, stop := j + 1 }
        i := j + 1
      else if x == '\\' && strAt seq (i + 1) == some '<' then
        let mut j := i + 2
        while j < n && (match seq[j]! with | .ch c => c != '>' | .hole _ => false) do j := j + 1
        if j < n then
          if let .hole _ := seq[j]! then
            throw (typeError s!"sequence item {j - i}: expected str instance, int found")
        let text := String.ofList ((seq.extract i (j + 1)).toList.filterMap fun | .ch c => some c | _ => none)
        tokens := tokens.push { kind := .op, val := text, start := i, stop := j + 1 }
        i := j + 1
      else if isAlpha x || x == '_' then
        let mut j := i + 1
        while j < n && (match strAt seq j with | some c => isAlnum c || "_'.".contains c | none => false) do j := j + 1
        tokens := tokens.push { kind := .id, val := String.ofList ((seq.extract i j).toList.filterMap fun | .ch c => some c | _ => none), start := i, stop := j }
        i := j
      else if isDigit x then
        let mut j := i + 1
        while j < n && (match strAt seq j with | some c => isAlnum c | none => false) do j := j + 1
        tokens := tokens.push { kind := .num, val := String.ofList ((seq.extract i j).toList.filterMap fun | .ch c => some c | _ => none), start := i, stop := j }
        i := j
      else if operatorChars.contains x then
        let mut j := i + 1
        while j < n && (match strAt seq j with | some c => operatorChars.contains c | none => false) do j := j + 1
        tokens := tokens.push { kind := .op, val := String.ofList ((seq.extract i j).toList.filterMap fun | .ch c => some c | _ => none), start := i, stop := j }
        i := j
      else
        tokens := tokens.push { kind := .op, val := String.singleton x, start := i, stop := i + 1 }
        i := i + 1
  return tokens

def isOpening (t : Token) : Bool := t.kind == .punct && (t.val == "(" || t.val == "[")
def isClosing (t : Token) : Bool := t.kind == .punct && (t.val == ")" || t.val == "]")

/-- _top_level: the tokens outside any bracket. -/
def topLevel (tokens : Array Token) : Array Token := Id.run do
  let mut out := #[]
  let mut depth : Int := 0
  for t in tokens do
    if isOpening t then depth := depth + 1
    else if isClosing t then depth := depth - 1
    else if depth == 0 then out := out.push t
  return out

/-- _check_balanced. -/
def checkBalanced (tokens : Array Token) : Py Unit := do
  let mut stack : Array String := #[]
  for t in tokens do
    if isOpening t then stack := stack.push t.val
    else if isClosing t then
      match stack.back? with
      | none => throw (marker "holds an unbalanced bracket")
      | some o =>
        stack := stack.pop
        if (if o == "(" then ")" else "]") != t.val then throw (marker "holds an unbalanced bracket")
  if !stack.isEmpty then throw (marker "holds an unclosed bracket")

/-- int(s) of a string of digits, as Python reads it. -/
def pyInt (s : String) : Py Nat := do
  let mut n := 0
  for c in s.toList do
    match decimalValue c with
    | some d => n := n * 10 + d
    | none => throw (valueError s!"invalid literal for int() with base 10: {strRepr s}")
  return n

/-- A literal read from tokens, as literal writes it (_Values); none when the
tokens are no literal. -/
structure Values where
  t : Array Token
  k : Nat := 0

abbrev VM := StateT Values (ExceptT Unit Py)

namespace Values

def notValue : VM α := throw ()
def lift (x : Py α) : VM α := StateT.lift (ExceptT.lift x)

def peek : VM (Option Token) := do
  let s ← get
  return s.t[s.k]?

def take (kind : Kind) (value : Option String := none) : VM Token := do
  let some tok ← peek | notValue
  if tok.kind != kind || (value.isSome && some tok.val != value) then notValue
  modify fun s => { s with k := s.k + 1 }
  return tok

def advance : VM Unit := modify fun s => { s with k := s.k + 1 }

def integer : VM Int := do
  if let some tok ← peek then
    if tok.kind == .num && strIsDigit tok.val then
      advance
      return (← lift (pyInt tok.val))
  let _ ← take .punct "("
  let _ ← take .op "-"
  let n := (← take .num).val
  let _ ← take .punct ")"
  if !strIsDigit n then notValue
  let v ← lift (pyInt n)
  if v == 0 then notValue
  return -(v : Int)

def boolean : VM Bool := do
  let tok ← take .id
  if tok.val == "true" then return true
  if tok.val == "false" then return false
  notValue

def string : VM String := do
  if let some tok ← peek then
    if tok.kind == .string then
      advance
      return tok.val
  notValue

partial def sequence (item : VM α) : VM (Array α) := do
  let _ ← take .punct "["
  let mut out := #[]
  if let some tok ← peek then
    if tok.val == "]" then
      advance
      return out
  repeat
    out := out.push (← item)
    if (← take .punct).val == "]" then return out
    let s ← get
    if s.t[s.k - 1]!.val != "," then notValue
  return out

partial def value : VM PyVal := do
  let name := (← take .id).val
  if name == "Val.ValInt" then return .int (← integer)
  if name == "Val.ValBool" then return .bool (← boolean)
  if name == "Val.ValFloat" then
    let neg ← boolean
    let sig ← integer
    let ex ← integer
    if sig < 0 || !(sig % 2 == 1 || (sig == 0 && ex == 0 && !neg)) then notValue
    let some f := Double.ofInt sig | lift (throw (.py "OverflowError" "int too large to convert to float"))
    let some r := Double.ldexp f ex | lift (throw (.py "OverflowError" "math range error"))
    return .float (if neg then Double.neg r else r)
  if name == "Val.ValString" then return .str (← string)
  if name == "Val.ValArray" then return .tuple (← sequence value)
  if name == "Val.ValDict" then
    let entries ← sequence do
      let _ ← take .punct "("
      let key ← string
      let _ ← take .punct ","
      let v ← value
      let _ ← take .punct ")"
      return (key, v)
    let keys := entries.map (·.1)
    let sorted := (keys.foldl (fun acc k => if acc.contains k then acc else acc.push k) #[]).qsort (· < ·)
    if keys != sorted then notValue
    return .fmap (entries.map fun (k, v) => (.str k, v))
  notValue

/-- read: the literal of all the tokens; none when they are no literal. -/
def read (t : Array Token) : Py (Option PyVal) := do
  match ← ((value.run { t }).run) with
  | .ok (v, s) => return if s.k == t.size then some v else none
  | .error () => return none

def wholeString (t : Array Token) : Py (Option String) := do
  match ← ((string.run { t }).run) with
  | .ok (v, s) => return if s.k == t.size then some v else none
  | .error () => return none

end Values

/-- strip of a sequence: without the spaces at either end. -/
def strip (seq : Seq) : Seq := Id.run do
  let mut a := 0
  let mut b := seq.size
  while a < b && (match seq[a]! with | .ch c => isSpace c | _ => false) do a := a + 1
  while b > a && (match seq[b - 1]! with | .ch c => isSpace c | _ => false) do b := b - 1
  return seq.extract a b

def signature (c : Construct) : String :=
  let words := c.shapes.toList.map String.toUpper
  let words := match c.rest with
    | some r => words ++ ["[" ++ r.toUpper ++ ", ...]"]
    | none => words
  " ".intercalate (c.spelling :: words)

/-- The lifter of an atom's tokens (_Lifter). -/
structure Lifter where
  seq : Seq
  t : Array Token
  primed : Array PyVal

namespace Lifter

def startsMarker (l : Lifter) (a : Nat) : Bool :=
  match l.t[a]? with
  | some tok => tok.kind == .id && tok.val.startsWith prefix_
  | none => false

def closing (l : Lifter) (a : Nat) : Py Nat := do
  let mut depth : Int := 0
  for k in [a:l.t.size] do
    let tok := l.t[k]!
    if isOpening tok then depth := depth + 1
    else if isClosing tok then
      depth := depth - 1
      if depth == 0 then return k
  throw (marker "holds an unclosed bracket")

def conjuncts (l : Lifter) (a b : Nat) : Py (Array (Nat × Nat)) := do
  let mut out := #[]
  let mut depth : Int := 0
  let mut start := a
  for k in [a:b] do
    let tok := l.t[k]!
    if isOpening tok then depth := depth + 1
    else if isClosing tok then depth := depth - 1
    else if depth == 0 && tok.kind == .op && tok.val == conjunction then
      out := out.push (start, k)
      start := k + 1
  out := out.push (start, b)
  if out.any fun (x, y) => x == y then throw (marker "holds a conjunction of an empty operand")
  return out

def applicationEnd (l : Lifter) (k : Nat) : Py Nat := do
  let mut j := k + 1
  while j < l.t.size do
    let tok := l.t[j]!
    if isOpening tok then j := (← l.closing j) + 1
    else if tok.kind == .punct || tok.kind == .op then return j
    else j := j + 1
  return j

def enclosed (l : Lifter) (a b : Nat) : Py Bool := do
  let ta := l.t[a]!
  if !(ta.kind == .punct && ta.val == "(" && (b ≥ 1 && l.t[b - 1]!.val == ")")) then return false
  return (← l.closing a) == b - 1

def atom (l : Lifter) (a b : Nat) : PyVal :=
  let s := l.t[a]!.start
  let e := l.t[b - 1]!.stop
  let (text, holes) := unflatten (strip (if s ≤ e then l.seq.extract s e else #[]))
  obj [("text", .list (text.map .str)), ("holes", .list (holes.map fun (h : Nat) => PyVal.int (Int.ofNat h))), ("primed", .list l.primed)]

def groups (l : Lifter) (a b : Nat) : Py (Array (Nat × Nat)) := do
  let mut out := #[]
  let mut k := a
  while k < b do
    let tok := l.t[k]!
    let mut e := k + 1
    if isOpening tok then e := (← l.closing k) + 1
    else if tok.kind == .punct then throw (marker s!"holds {strRepr tok.val} where an argument is wanted")
    out := out.push (k, e)
    k := e
  return out

def items (l : Lifter) (a b : Nat) (opening : String := "[") : Py (Array (Nat × Nat)) := do
  let ta := l.t[a]!
  if !(ta.val == opening && ta.kind == .punct && (← l.closing a) == b - 1) then throw (marker "")
  let mut out := #[]
  let mut depth : Int := 0
  let mut start := a + 1
  for k in [a + 1:b - 1] do
    let tok := l.t[k]!
    if isOpening tok then depth := depth + 1
    else if isClosing tok then depth := depth - 1
    else if depth == 0 && tok.kind == .punct && tok.val == "," then
      out := out.push (start, k)
      start := k + 1
  if start < b - 1 || !out.isEmpty then out := out.push (start, b - 1)
  if out.any fun (x, y) => x == y then throw (marker "")
  return out

def itemsOfTuple (l : Lifter) (a b : Nat) : Array (Nat × Nat) := Id.run do
  let mut out := #[]
  let mut start := a + 1
  for k in [a + 1:b - 1] do
    if l.t[k]!.kind == .punct && l.t[k]!.val == "," then
      out := out.push (start, k)
      start := k + 1
  return out.push (start, b - 1)

def hole (l : Lifter) (a b : Nat) : Py Nat := do
  if b - a != 1 || b < a || l.t[a]!.kind != .hole then throw (marker "")
  return l.t[a]!.hole

/-- The construct whose marker is at a, if it is a TERM. -/
def termAt (l : Lifter) (a : Nat) : Bool :=
  l.startsMarker a && ((bySpelling? l.t[a]!.val).map (·.term)).getD false

mutual

partial def expr (l : Lifter) (a b : Nat) : Py PyVal := do
  let operands ← l.conjuncts a b
  if operands.size == 1 then return ← l.operand a b
  return obj [("and", .list (← operands.mapM fun (x, y) => l.operand x y))]

partial def operand (l : Lifter) (a b : Nat) : Py PyVal := do
  if l.startsMarker a then
    let some c := bySpelling? l.t[a]!.val | throw (.py "KeyError" (strRepr l.t[a]!.val))
    if c.term then
      throw (marker s!"applies {l.t[a]!.val} where a conjunct stands: want {signature c}, a TERM, where a TERM stands")
    return ← l.construct a b
  if ← l.enclosed a b then
    let inner ← l.conjuncts (a + 1) (b - 1)
    if inner.any fun (x, _) => l.startsMarker x then return ← l.expr (a + 1) (b - 1)
    return obj [("atom", l.atom (a + 1) (b - 1))]
  return obj [("atom", l.atom a b)]

partial def construct (l : Lifter) (a b : Nat) : Py PyVal := do
  let name := l.t[a]!.val
  let some c := bySpelling? name | throw (.py "KeyError" (strRepr name))
  let args ← l.groups (a + 1) b
  let want := c.shapes.size + (if c.rest.isSome then 1 else 0)
  if args.size != want then
    throw (marker s!"applies {name} to {args.size} arguments, but it takes {want}: want {signature c}")
  let attempt : Py (Array PyVal) := do
    let mut values := #[]
    for (s, (x, y)) in c.shapes.zip args do
      values := values.push (← l.arg s x y)
    if let some r := c.rest then
      let (x, y) := args.back!
      let mut rest := #[]
      for (p, q) in ← l.items x y do
        rest := rest.push (← l.arg r p q)
      if rest.size < c.least then throw (marker "")
      values := values ++ rest
    return values
  let values ← match attempt with
    | .error (.marker _) => throw (marker s!"applies {name} to arguments of another shape: want {signature c}")
    | r => r
  for (s, v) in c.shapes.zip values do
    if s == "bindings" then
      let bs ← v.items
      let hs := bs.filterMap fun b => match b.get? "hole" with | some (.int h) => some h | _ => none
      let distinct := hs.foldl (fun acc h => if acc.contains h then acc else acc.push h) #[]
      if distinct.size != bs.size then
        throw (marker s!"applies {name} binding a hole twice: want {signature c}, each hole bound once")
  match c.fields with
  | none => return obj [(c.name, .list values)]
  | some fs => return obj [(c.name, .dict (fs.zip values))]

partial def arg (l : Lifter) (shape : String) (a b : Nat) : Py PyVal := do
  if shape == "term" then
    if b - a == 1 && b > a && l.t[a]!.kind == .hole then return obj [("arg", .int l.t[a]!.hole)]
    if !(← l.enclosed a b) then throw (marker "")
    if l.termAt (a + 1) then return ← l.construct (a + 1) (b - 1)
    if let some v ← Values.read (l.t.extract (a + 1) (b - 1)) then return obj [("value", v)]
    return obj [("term", l.atom (a + 1) (b - 1))]
  if shape == "string" then
    let some s ← Values.wholeString (l.t.extract a b) | throw (marker "")
    return .str s
  if shape == "hole" then return .int (← l.hole a b)
  if shape == "holes" then return .list (← (← l.items a b).mapM fun (x, y) => return PyVal.int (← l.hole x y))
  if shape == "pairs" then
    let mut pairs := #[]
    for (x, y) in ← l.items a b do
      if !(← l.enclosed x y) then throw (marker "")
      let inner := l.itemsOfTuple x y
      if inner.size != 2 then throw (marker "")
      pairs := pairs.push (PyVal.list (← inner.mapM fun (p, q) => return PyVal.int (← l.hole p q)))
    return .list pairs
  if shape == "bindings" then
    let mut bindings := #[]
    for (x, y) in ← l.items a b do
      if !(← l.enclosed x y) then throw (marker "")
      let inner ← l.items x y "("
      if inner.size != 2 then throw (marker "")
      let h ← l.hole inner[0]!.1 inner[0]!.2
      let p : PyVal := if h < l.primed.size then l.primed[h]! else .bool false
      bindings := bindings.push (obj [("hole", .int h), ("primed", p), ("term", ← l.arg "term" inner[1]!.1 inner[1]!.2)])
    if bindings.isEmpty then throw (marker "")
    return .list bindings
  if shape == "form" then
    if !(← l.enclosed a b) || b - a == 2 then throw (marker "")
    return ← l.expr (a + 1) (b - 1)
  throw (marker "")

end

end Lifter

def conjoins (top : Array Token) : Bool := top.any fun t => t.kind == .op && t.val == conjunction

def anyLooser (top : Array Token) : Bool := top.any fun t => (t.kind == .id || t.kind == .op) && looser.contains t.val

/-- _conjunction_of_atoms: the conjunction of atoms seq, holding no marker,
spells at its top; none when it is none or the markers cannot read it. -/
def conjunctionOfAtoms (seq : Seq) (primed : Array PyVal) : Py PyVal := do
  let tokens ← match scan seq with
    | .error (.marker _) => return .null
    | r => r
  match checkBalanced tokens with
  | .error (.marker _) => return .null
  | r => r
  let top := topLevel tokens
  if !conjoins top || anyLooser top then return .null
  match (Lifter.mk seq tokens primed).expr 0 tokens.size with
  | .error (.marker _) => return .null
  | r => r

private def constantNames : String :=
  ", ".intercalate ((constructs.map (·.spelling)).qsort (· < ·)).toList

/-- A marker error of an atom, the atom shown first. -/
private def within (shownAtom : String) (x : Py α) : Py α :=
  match x with
  | .error (.marker m) => throw (marker s!"the atom {shownAtom} {m}")
  | r => r

/-- lift: the FORM atom spells, a marker or a conjunction of markers and
other atoms; none for an opaque atom. -/
def lift (atom : PyVal) : Py PyVal := do
  let seq ← flatten atom
  let primed ← (← atom.item "primed").items
  let joined := String.ofList (seq.toList.filterMap fun | .ch c => some c | _ => none)
  let shownAtom := strRepr (shown seq)
  if (joined.splitOn prefix_).length ≤ 1 then return ← conjunctionOfAtoms seq primed
  let tokens ← within shownAtom (scan seq)
  let reserved := tokens.filter fun t => t.kind == .id && t.val.startsWith prefix_
  if reserved.isEmpty then return .null
  for t in reserved do
    if (bySpelling? t.val).isNone then
      throw (marker s!"the atom {shownAtom} applies {t.val}, which is no constant of the lean markers: the constants are {constantNames}")
  within shownAtom do
    checkBalanced tokens
    let l : Lifter := { seq, t := tokens, primed }
    for h : k in [0:tokens.size] do
      let t := tokens[k]
      if t.kind == .id && t.val.startsWith prefix_ then
        let _ ← l.construct k (← l.applicationEnd k)
    let top := topLevel tokens
    if anyLooser top then return .null
    if conjoins top then return ← l.expr 0 tokens.size
    if !l.startsMarker 0 || (← l.applicationEnd 0) != tokens.size then return .null
    l.construct 0 tokens.size

end LeanGlue.Markers
