import LeanGlue.Unicode

/-! The character classes of Python's str methods (LeanGlue.Unicode). -/

namespace LeanGlue

private def inRanges (rs : Array (Nat × Nat)) (c : Nat) : Bool := Id.run do
  let mut lo := 0
  let mut hi := rs.size
  while lo < hi do
    let mid := (lo + hi) / 2
    let (a, b) := rs[mid]!
    if c < a then hi := mid
    else if c > b then lo := mid + 1
    else return true
  return false

def isSpace (c : Char) : Bool := inRanges Unicode.space c.toNat
def isAlpha (c : Char) : Bool := inRanges Unicode.alpha c.toNat
def isAlnum (c : Char) : Bool := inRanges Unicode.alnum c.toNat
def isDigit (c : Char) : Bool := inRanges Unicode.digit c.toNat
def isPrintable (c : Char) : Bool := inRanges Unicode.printable c.toNat

/-- The value of a decimal digit, as int reads it; none for any other character. -/
def decimalValue (c : Char) : Option Nat := Id.run do
  let n := c.toNat
  for (a, b, z) in Unicode.decimal do
    if a ≤ n ∧ n ≤ b then return some (n - z)
  return none

/-- str.isdigit of a string: not empty, every character a digit. -/
def strIsDigit (s : String) : Bool := !s.isEmpty && s.toList.all isDigit

/-- str.isspace of a string. -/
def strIsSpace (s : String) : Bool := !s.isEmpty && s.toList.all isSpace

/-- str.strip() of a string. -/
def strStrip (s : String) : String :=
  String.ofList ((s.toList.dropWhile isSpace).reverse.dropWhile isSpace).reverse

end LeanGlue
