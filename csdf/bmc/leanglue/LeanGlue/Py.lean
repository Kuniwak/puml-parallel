import LeanGlue.Double
import LeanGlue.Unichar

/-! The values the glue reads and writes, as Python's json module reads and
writes them, so that the glue answers what csdfbmc.prover_glue answers
byte for byte, and the exceptions of Python it answers with. -/

namespace LeanGlue

/-- A value of Python: those json.loads gives, and those of the tagged
encoding a request's literals are read as (csdfbmc.values). -/
inductive PyVal where
  | null
  | bool (b : Bool)
  | int (i : Int)
  | float (bits : UInt64)
  | str (s : String)
  | list (xs : Array PyVal)
  /-- A JSON object, its keys in the order first written. -/
  | dict (kvs : Array (String × PyVal))
  | tuple (xs : Array PyVal)
  | fset (xs : Array PyVal)
  | fmap (kvs : Array (PyVal × PyVal))
  /-- An instance of a family: the map of its fields and the views it is at. -/
  | inst (kvs : Array (PyVal × PyVal)) (views : Array String)
  deriving Inhabited

/-- What the glue raises: an exception of Python of a class, a request
lacking a field (csdfbmc.protocol.MalformedRequest), or a marker the
markers do not read (csdfbmc.prover_markers.MarkerError). -/
inductive Err where
  | py (cls msg : String)
  | malformed (msg : String)
  | marker (msg : String)
  deriving Inhabited

abbrev Py := Except Err

def valueError (msg : String) : Err := .py "ValueError" msg
def typeError (msg : String) : Err := .py "TypeError" msg

namespace PyVal

def obj (kvs : List (String × PyVal)) : PyVal := .dict kvs.toArray

def get? : PyVal → String → Option PyVal
  | .dict kvs, k => (kvs.find? (·.1 == k)).map (·.2)
  | _, _ => Option.none

def has (v : PyVal) (k : String) : Bool := (v.get? k).isSome

/-- The object with key set to value: a key written again keeps its place. -/
def set : PyVal → String → PyVal → PyVal
  | .dict kvs, k, v =>
    match kvs.findIdx? (·.1 == k) with
    | some i => .dict (kvs.set! i (k, v))
    | Option.none => .dict (kvs.push (k, v))
  | o, _, _ => o

def typeName : PyVal → String
  | .null => "NoneType" | .bool _ => "bool" | .int _ => "int" | .float _ => "float"
  | .str _ => "str" | .list _ => "list" | .dict _ => "dict" | .tuple _ => "tuple"
  | .fset _ => "FrozenSet" | .fmap _ => "FrozenMap" | .inst .. => "Instance"

private def hex (n width : Nat) : String :=
  let s := String.ofList (Nat.toDigits 16 n)
  String.ofList (List.replicate (width - s.length) '0') ++ s

/-- repr of a string. -/
def strRepr (s : String) : String := Id.run do
  let q := if s.contains '\'' && !s.contains '"' then '"' else '\''
  let mut out := String.singleton q
  for c in s.toList do
    let n := c.toNat
    if c == q || c == '\\' then out := out.push '\\' |>.push c
    else if c == '\t' then out := out ++ "\\t"
    else if c == '\n' then out := out ++ "\\n"
    else if c == '\r' then out := out ++ "\\r"
    else if n < 0x20 || n == 0x7f then out := out ++ "\\x" ++ hex n 2
    else if n < 0x7f || isPrintable c then out := out.push c
    else if n < 0x100 then out := out ++ "\\x" ++ hex n 2
    else if n < 0x10000 then out := out ++ "\\u" ++ hex n 4
    else out := out ++ "\\U" ++ hex n 8
  return out.push q

partial def repr : PyVal → String
  | .null => "None"
  | .bool b => if b then "True" else "False"
  | .int i => toString i
  | .float b => Double.repr b
  | .str s => strRepr s
  | .list xs => "[" ++ ", ".intercalate (xs.toList.map repr) ++ "]"
  | .dict kvs => "{" ++ ", ".intercalate (kvs.toList.map fun (k, v) => strRepr k ++ ": " ++ repr v) ++ "}"
  | .tuple xs => if xs.size == 1 then "(" ++ repr xs[0]! ++ ",)" else "(" ++ ", ".intercalate (xs.toList.map repr) ++ ")"
  | .fset xs => if xs.isEmpty then "set()" else "{" ++ ", ".intercalate (xs.toList.map repr) ++ "}"
  | .fmap kvs => "{" ++ ", ".intercalate (kvs.toList.map fun (k, v) => repr k ++ ": " ++ repr v) ++ "}"
  | .inst kvs views => "Instance(" ++ repr (.fmap kvs) ++ ", at=" ++ repr (.list (views.map .str)) ++ ")"

/-- str of a value: a string itself, anything else its repr. -/
def pyStr : PyVal → String
  | .str s => s
  | v => v.repr

private def jsonString (s : String) : String := Id.run do
  let mut out := "\""
  for c in s.toList do
    match c with
    | '"' => out := out ++ "\\\""
    | '\\' => out := out ++ "\\\\"
    | '\n' => out := out ++ "\\n"
    | '\r' => out := out ++ "\\r"
    | '\t' => out := out ++ "\\t"
    | '\x08' => out := out ++ "\\b"
    | '\x0c' => out := out ++ "\\f"
    | c => out := if c.toNat < 0x20 then out ++ "\\u" ++ hex c.toNat 4 else out.push c
  return out.push '"'

/-- json.dumps(v, ensure_ascii=False) of a value json.loads gives. -/
partial def dumps : PyVal → String
  | .null => "null"
  | .bool b => if b then "true" else "false"
  | .int i => toString i
  | .float b =>
    if Double.isNaN b then "NaN"
    else if Double.isInf b then (if Double.isNeg b then "-Infinity" else "Infinity")
    else Double.repr b
  | .str s => jsonString s
  | .list xs => "[" ++ ", ".intercalate (xs.toList.map dumps) ++ "]"
  | .dict kvs => "{" ++ ", ".intercalate (kvs.toList.map fun (k, v) => jsonString k ++ ": " ++ dumps v) ++ "}"
  | v => v.repr

/-- Python's == of two values json.loads gives: a truth value, an integer
and a float are equal when their numbers are. -/
partial def equal (a b : PyVal) : Bool :=
  match number a, number b with
  | some x, some y => x == y
  | some _, _ => false
  | _, some _ => false
  | _, _ =>
    match a, b with
    | .null, .null => true
    | .str x, .str y => x == y
    | .list xs, .list ys => xs.size == ys.size && (xs.zip ys).all fun (x, y) => equal x y
    | .dict xs, .dict ys => xs.size == ys.size && xs.all fun (k, v) => match (PyVal.dict ys).get? k with
        | some w => equal v w
        | Option.none => false
    | _, _ => false
where
  /-- A number as an exact ratio, with its sign. -/
  number : PyVal → Option (Int × Nat)
    | .bool b => some (if b then 1 else 0, 1)
    | .int i => some (i, 1)
    | .float f =>
      if !Double.isFinite f then Option.none else
      let (m, e) := Double.magnitude f
      let s : Int := if Double.isNeg f then -1 else 1
      if e ≥ 0 then some (s * (m * 2 ^ e.toNat : Nat), 1)
      else
        let d := 2 ^ (-e).toNat
        let g := Nat.gcd m d
        some (s * ((m / g : Nat) : Int), d / g)
    | _ => Option.none

/-- v[key] of a string key. -/
def item (v : PyVal) (key : String) : Py PyVal :=
  match v with
  | .dict _ => match v.get? key with
    | some x => pure x
    | Option.none => throw (.py "KeyError" (strRepr key))
  | .list _ => throw (typeError "list indices must be integers or slices, not str")
  | .str _ => throw (typeError "string indices must be integers, not 'str'")
  | _ => throw (typeError s!"'{v.typeName}' object is not subscriptable")

/-- v[i] of an integer index. -/
def index (v : PyVal) (i : Int) : Py PyVal :=
  match v with
  | .list xs =>
    let k := if i < 0 then i + xs.size else i
    if 0 ≤ k ∧ k < xs.size then pure xs[k.toNat]! else throw (.py "IndexError" "list index out of range")
  | .str s =>
    let cs := s.toList
    let k := if i < 0 then i + cs.length else i
    if 0 ≤ k ∧ k < cs.length then pure (.str (String.singleton cs[k.toNat]!)) else throw (.py "IndexError" "string index out of range")
  | .dict _ => throw (.py "KeyError" (toString i))
  | _ => throw (typeError s!"'{v.typeName}' object is not subscriptable")

/-- len(v). -/
def length : PyVal → Py Nat
  | .list xs => pure xs.size
  | .dict kvs => pure kvs.size
  | .str s => pure s.length
  | v => throw (typeError s!"object of type '{v.typeName}' has no len()")

/-- What iterating v gives: a list's items, a string's characters, an
object's keys. -/
def items : PyVal → Py (Array PyVal)
  | .list xs => pure xs
  | .dict kvs => pure (kvs.map fun (k, _) => .str k)
  | .str s => pure (s.toList.toArray.map fun c => .str (String.singleton c))
  | v => throw (typeError s!"'{v.typeName}' object is not iterable")

end PyVal

/-! json.loads, as CPython's C scanner reads a line. -/

namespace Json

structure St where
  s : Array Char

private def jsonError (s : Array Char) (msg : String) (pos : Nat) : Err :=
  let before := s.extract 0 pos
  let line := before.foldl (fun n c => if c == '\n' then n + 1 else n) 1
  let col := match before.toList.reverse.findIdx? (· == '\n') with
    | some k => k + 1
    | Option.none => pos + 1
  .py "JSONDecodeError" s!"{msg}: line {line} column {col} (char {pos})"

private def isWs (c : Char) : Bool := c == ' ' || c == '\t' || c == '\n' || c == '\r'

private def skipWs (s : Array Char) (i : Nat) : Nat := Id.run do
  let mut i := i
  while h : i < s.size do
    if isWs s[i] then i := i + 1 else break
  return i

private def isAsciiDigit (c : Char) : Bool := '0' ≤ c && c ≤ '9'

private def at? (s : Array Char) (i : Nat) : Option Char := s[i]?

private def hasAt (s : Array Char) (i : Nat) (w : String) : Bool :=
  (w.toList.zipIdx.all fun (c, k) => s[i + k]? == some c)

/-- The value of a number's text: an integer, or a float of a point or an exponent. -/
private def numberValue (text : String) (isFloat : Bool) : PyVal := Id.run do
  if !isFloat then return .int text.toInt!
  let cs := text.toList
  let (neg, cs) := match cs with
    | '-' :: r => (true, r)
    | r => (false, r)
  let (mant, ex) := match cs.findIdx? (fun c => c == 'e' || c == 'E') with
    | some k => (cs.take k, String.ofList (cs.drop (k + 1)))
    | Option.none => (cs, "")
  let (ip, fp) := match mant.findIdx? (· == '.') with
    | some k => (mant.take k, mant.drop (k + 1))
    | Option.none => (mant, [])
  let digits := (String.ofList (ip ++ fp)).toNat!
  let ex : Int := (if ex.isEmpty then 0 else if ex.startsWith "+" then (ex.drop 1).toString.toInt! else ex.toInt!) - fp.length
  -- Far beyond any float either way.
  if digits == 0 then return .float (if neg then Double.signBit else 0)
  if ex > 400 then return .float (if neg then Double.negInf else Double.posInf)
  if ex + (toString digits).length < -400 then return .float (if neg then Double.signBit else 0)
  if ex ≥ 0 then return .float (Double.ofSigned neg (digits * 10 ^ ex.toNat) 1)
  return .float (Double.ofSigned neg digits (10 ^ (-ex).toNat))

private def hex4 (s : Array Char) (i : Nat) : Option Nat := Id.run do
  let mut n := 0
  for k in [0:4] do
    match s[i + k]? with
    | some c =>
      let d := if isAsciiDigit c then c.toNat - '0'.toNat
        else if 'a' ≤ c && c ≤ 'f' then c.toNat - 'a'.toNat + 10
        else if 'A' ≤ c && c ≤ 'F' then c.toNat - 'A'.toNat + 10
        else 16
      if d == 16 then return Option.none
      n := n * 16 + d
    | Option.none => return Option.none
  return some n

/-- The string whose text starts after its quote at i, and where it ends. -/
private def scanString (s : Array Char) (i : Nat) : Py (String × Nat) := do
  let begin := i - 1
  let mut out := ""
  let mut j := i
  repeat
    let mut c : Option Char := Option.none
    while h : j < s.size do
      let x := s[j]
      if x == '"' || x == '\\' then
        c := some x
        break
      if x.toNat ≤ 0x1f then throw (jsonError s "Invalid control character at" j)
      out := out.push x
      j := j + 1
    match c with
    | Option.none => throw (jsonError s "Unterminated string starting at" begin)
    | some '"' => return (out, j + 1)
    | some _ =>
      j := j + 1
      match s[j]? with
      | Option.none => throw (jsonError s "Unterminated string starting at" begin)
      | some e =>
        if e != 'u' then
          let simple : Option Char := match e with
            | '"' => some '"' | '\\' => some '\\' | '/' => some '/' | 'b' => some '\x08'
            | 'f' => some '\x0c' | 'n' => some '\n' | 'r' => some '\r' | 't' => some '\t' | _ => Option.none
          match simple with
          | some x => out := out.push x; j := j + 1
          | Option.none => throw (jsonError s "Invalid \\escape" (j - 1))
        else
          j := j + 1
          if j + 4 ≥ s.size then throw (jsonError s "Invalid \\uXXXX escape" (j - 1))
          let some u := hex4 s j | throw (jsonError s "Invalid \\uXXXX escape" (j - 1))
          j := j + 4
          let mut cp := u
          if 0xd800 ≤ u ∧ u ≤ 0xdbff ∧ j + 6 < s.size ∧ s[j]? == some '\\' ∧ s[j + 1]? == some 'u' then
            let some low := hex4 s (j + 2) | throw (jsonError s "Invalid \\uXXXX escape" (j + 1))
            if 0xdc00 ≤ low ∧ low ≤ 0xdfff then
              cp := 0x10000 + ((u - 0xd800) <<< 10) + (low - 0xdc00)
              j := j + 6
          -- A lone surrogate has no character of Lean: U+FFFD stands for it.
          out := out.push (if 0xd800 ≤ cp ∧ cp ≤ 0xdfff then '�' else Char.ofNat cp)
  return (out, j)

mutual

/-- The value whose text starts at i and where it ends; none when no value
starts there ("Expecting value"). -/
private partial def scan (s : Array Char) (i : Nat) : Py (Option (PyVal × Nat)) := do
  match s[i]? with
  | Option.none => return Option.none
  | some '"' => let (v, j) ← scanString s (i + 1); return some (.str v, j)
  | some '{' => some <$> scanObject s (i + 1)
  | some '[' => some <$> scanArray s (i + 1)
  | some c =>
    if c == 'n' && hasAt s i "null" then return some (.null, i + 4)
    if c == 't' && hasAt s i "true" then return some (.bool true, i + 4)
    if c == 'f' && hasAt s i "false" then return some (.bool false, i + 5)
    if c == 'N' && hasAt s i "NaN" then return some (.float Double.nan, i + 3)
    if c == 'I' && hasAt s i "Infinity" then return some (.float Double.posInf, i + 8)
    if c == '-' && hasAt s i "-Infinity" then return some (.float Double.negInf, i + 9)
    return scanNumber s i

private partial def scanNumber (s : Array Char) (start : Nat) : Option (PyVal × Nat) := Id.run do
  let mut i := start
  if s[i]? == some '-' then i := i + 1
  match s[i]? with
  | some c =>
    if '1' ≤ c && c ≤ '9' then
      i := i + 1
      while (s[i]?.map isAsciiDigit) == some true do i := i + 1
    else if c == '0' then i := i + 1
    else return Option.none
  | Option.none => return Option.none
  let mut isFloat := false
  if s[i]? == some '.' && (s[i + 1]?.map isAsciiDigit) == some true then
    isFloat := true
    i := i + 2
    while (s[i]?.map isAsciiDigit) == some true do i := i + 1
  if s[i]? == some 'e' || s[i]? == some 'E' then
    let eStart := i
    i := i + 1
    if s[i]? == some '+' || s[i]? == some '-' then i := i + 1
    while (s[i]?.map isAsciiDigit) == some true do i := i + 1
    if (s[i - 1]?.map isAsciiDigit) == some true then isFloat := true else i := eStart
  return some (numberValue (String.ofList (s.extract start i).toList) isFloat, i)

private partial def scanObject (s : Array Char) (i : Nat) : Py (PyVal × Nat) := do
  let mut o := PyVal.dict #[]
  let mut j := skipWs s i
  if s[j]? == some '}' then return (o, j + 1)
  repeat
    if s[j]? != some '"' then throw (jsonError s "Expecting property name enclosed in double quotes" j)
    let (k, j1) ← scanString s (j + 1)
    let j2 := skipWs s j1
    if s[j2]? != some ':' then throw (jsonError s "Expecting ':' delimiter" j2)
    let j3 := skipWs s (j2 + 1)
    let some (v, j4) ← scan s j3 | throw (jsonError s "Expecting value" j3)
    o := o.set k v
    let j5 := skipWs s j4
    if s[j5]? == some '}' then return (o, j5 + 1)
    if s[j5]? != some ',' then throw (jsonError s "Expecting ',' delimiter" j5)
    j := skipWs s (j5 + 1)
  return (o, j)

private partial def scanArray (s : Array Char) (i : Nat) : Py (PyVal × Nat) := do
  let mut out : Array PyVal := #[]
  let mut j := skipWs s i
  if s[j]? == some ']' then return (.list out, j + 1)
  repeat
    let some (v, j1) ← scan s j | throw (jsonError s "Expecting value" j)
    out := out.push v
    let j2 := skipWs s j1
    if s[j2]? == some ']' then return (.list out, j2 + 1)
    if s[j2]? != some ',' then throw (jsonError s "Expecting ',' delimiter" j2)
    j := skipWs s (j2 + 1)
  return (.list out, j)

end

/-- json.loads(line). -/
def loads (line : String) : Py PyVal := do
  let s := line.toList.toArray
  let i := skipWs s 0
  let some (v, j) ← scan s i | throw (jsonError s "Expecting value" i)
  let k := skipWs s j
  if k != s.size then throw (jsonError s "Extra data" k)
  return v

end Json

end LeanGlue
