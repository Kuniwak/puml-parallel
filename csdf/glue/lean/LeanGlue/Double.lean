/-! Binary64 floats as their bits, read and written as Python reads and
writes them: the nearest float of a rational, repr, and the parts of a
float. -/

namespace LeanGlue.Double

def signBit : UInt64 := 0x8000000000000000
def posInf : UInt64 := 0x7FF0000000000000
def negInf : UInt64 := 0xFFF0000000000000
def nan : UInt64 := 0x7FF8000000000000

def isNeg (b : UInt64) : Bool := b &&& signBit != 0
def expField (b : UInt64) : Nat := ((b >>> 52) &&& 0x7FF).toNat
def fracField (b : UInt64) : Nat := (b &&& 0xFFFFFFFFFFFFF).toNat
def isNaN (b : UInt64) : Bool := expField b == 0x7FF && fracField b != 0
def isInf (b : UInt64) : Bool := expField b == 0x7FF && fracField b == 0
def isFinite (b : UInt64) : Bool := expField b != 0x7FF
def isZero (b : UInt64) : Bool := b &&& 0x7FFFFFFFFFFFFFFF == 0
/-- The float with its zero unsigned (csdfbmc.values.unsigned_zero). -/
def unsignedZero (b : UInt64) : UInt64 := if isZero b then 0 else b
def neg (b : UInt64) : UInt64 := b ^^^ signBit

/-- A finite float's magnitude as m · 2^e, m an integer. -/
def magnitude (b : UInt64) : Nat × Int :=
  let e := expField b
  let f := fracField b
  if e == 0 then (f, -1074) else (f + 2 ^ 52, (e : Int) - 1075)

private def pow2 (n : Nat) : Nat := 2 ^ n

/-- Whether num/den ≥ 2^e. -/
private def geTwoPow (num den : Nat) (e : Int) : Bool :=
  if e ≥ 0 then num ≥ den * pow2 e.toNat else num * pow2 (-e).toNat ≥ den

/-- The bits of the positive float nearest num/den, ties to even; none when
it overflows. num and den are positive. -/
def ofRatio (num den : Nat) : Option UInt64 := Id.run do
  let mut e : Int := (Nat.log2 num : Int) - Nat.log2 den
  if !geTwoPow num den e then e := e - 1
  if geTwoPow num den (e + 1) then e := e + 1
  let mut ex := if e < -1022 then (-1022 : Int) else e
  let shift : Int := 52 - ex
  let (n, d) := if shift ≥ 0 then (num * pow2 shift.toNat, den) else (num, den * pow2 (-shift).toNat)
  let mut q := n / d
  let r := n % d
  if 2 * r > d || (2 * r == d && q % 2 == 1) then q := q + 1
  if q == pow2 53 then
    q := pow2 52
    ex := ex + 1
  if ex > 1023 then return none
  if q < pow2 52 then return some (UInt64.ofNat q)
  return some (UInt64.ofNat (((ex + 1023).toNat <<< 52) + (q - pow2 52)))

/-- The float nearest (-1)^neg · num/den, infinite when it overflows. -/
def ofSigned (neg : Bool) (num den : Nat) : UInt64 :=
  let mag := if num == 0 then 0 else (ofRatio num den).getD posInf
  if neg then mag ||| signBit else mag

private def pow10 (n : Nat) : Nat := 10 ^ n

/-- The value of a finite positive float as a ratio. -/
private def ratio (b : UInt64) : Nat × Nat :=
  let (m, e) := magnitude b
  if e ≥ 0 then (m * pow2 e.toNat, 1) else (m, pow2 (-e).toNat)

/-- The float digits × 10^p reads as, positive digits. -/
private def readsAs (digits : Nat) (p : Int) : Option UInt64 :=
  if p ≥ 0 then ofRatio (digits * pow10 p.toNat) 1 else ofRatio digits (pow10 (-p).toNat)

/-- The shortest digits of a finite positive float that read back as it,
the nearest of those: (digits, decpt), the value 0.digits × 10^decpt. -/
def shortest (b : UInt64) : String × Int := Id.run do
  let (num, den) := ratio b
  -- d10: 10^d10 ≤ v < 10^(d10+1)
  let mut d10 : Int := ((Nat.log2 num : Int) - Nat.log2 den) * 30103 / 100000
  let ge (k : Int) : Bool := if k ≥ 0 then num ≥ den * pow10 k.toNat else num * pow10 (-k).toNat ≥ den
  while !ge d10 do d10 := d10 - 1
  while ge (d10 + 1) do d10 := d10 + 1
  for k in [1:18] do
    let p : Int := d10 - (k : Int) + 1
    -- v / 10^p = num / (den · 10^p)
    let (n, d) := if p ≥ 0 then (num, den * pow10 p.toNat) else (num * pow10 (-p).toNat, den)
    let lo := n / d
    let hi := if n % d == 0 then lo else lo + 1
    let mut best : Option Nat := none
    for c in [lo, hi] do
      if c != 0 && readsAs c p == some b then
        match best with
        | none => best := some c
        | some x =>
          -- the nearer to v: |c·d - n| against |x·d - n|
          let dist (y : Nat) : Nat := if y * d ≥ n then y * d - n else n - y * d
          if dist c < dist x then best := some c
    if let some c := best then
      let s := toString c
      let trimmed := (s.toList.reverse.dropWhile (· == '0')).reverse
      return (String.ofList trimmed, p + s.length)
  return (toString num, 0)

/-- repr of a float, as Python writes it. -/
def repr (b : UInt64) : String :=
  if isNaN b then "nan"
  else if isInf b then (if isNeg b then "-inf" else "inf")
  else
    let sign := if isNeg b then "-" else ""
    if isZero b then sign ++ "0.0" else
    let (digits, decpt) := shortest (b &&& 0x7FFFFFFFFFFFFFFF)
    let n : Int := digits.length
    if decpt - 1 < -4 || decpt - 1 ≥ 16 then
      let x := decpt - 1
      let mant := match digits.toList with
        | [d] => String.singleton d
        | d :: rest => String.singleton d ++ "." ++ String.ofList rest
        | [] => "0"
      let es := toString x.natAbs
      let es := if es.length < 2 then "0" ++ es else es
      sign ++ mant ++ "e" ++ (if x < 0 then "-" else "+") ++ es
    else if decpt ≤ 0 then
      sign ++ "0." ++ String.ofList (List.replicate (-decpt).toNat '0') ++ digits
    else if decpt ≥ n then
      sign ++ digits ++ String.ofList (List.replicate (decpt - n).toNat '0') ++ ".0"
    else
      let ds := digits.toList
      sign ++ String.ofList (ds.take decpt.toNat) ++ "." ++ String.ofList (ds.drop decpt.toNat)

/-- The float of the integer n, as float(n): none when it overflows. -/
def ofInt (n : Int) : Option UInt64 :=
  if n == 0 then some 0 else
  (ofRatio n.natAbs 1).map fun b => if n < 0 then b ||| signBit else b

/-- math.ldexp(x, e) of a finite float x: none when it overflows. -/
def ldexp (x : UInt64) (e : Int) : Option UInt64 :=
  if isZero x then some x else
  let (m, e0) := magnitude x
  let ex := e0 + e
  -- beyond any float either way
  if ex > 1100 then none
  else if ex < -1200 then some (if isNeg x then signBit else 0)
  else
    let r := if ex ≥ 0 then ofRatio (m * pow2 ex.toNat) 1 else ofRatio m (pow2 (-ex).toNat)
    r.map fun b => if isNeg x then b ||| signBit else b

end LeanGlue.Double
