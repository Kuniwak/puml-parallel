-- The definitions the Lean clauses of vending_machine.puml use, over the
-- skeleton's Val; the glue places them right after Val, before the
-- skeleton's csdf_in and csdf_index, so maps are read by MapIn and MapAt.
-- Stock and cash are maps
-- from a product or a coin's key to a count. Change is paid greedily,
-- 100-yen coins first, which is exact for these two coins. Full,
-- InitialCash, KEY, PRICE and Val.num agree with
-- examples/bmc/vending_stock_formal_defs.py on the values of the declared
-- types (Stock, Cash, Coin, Product, Amount) only: of any other value they
-- give what Python would not, such as 0 or yen100.

-- The integer v holds, 0 of any other value.
def Val.num : Val → Int
  | .ValInt i => i
  | _ => 0

def yen50 : Val := .ValString "yen50"
def yen100 : Val := .ValString "yen100"

-- The price of each product.
def PRICE (p : Val) : Int :=
  match p with
  | .ValString "cola" => 100
  | .ValString "tea" => 150
  | _ => 0

-- The most units of a product the machine holds.
def CAPACITY : Int := 2
-- The most coins of a kind the machine holds.
def MAX_COINS : Int := 4
-- The most credit a customer may put in.
def LIMIT : Int := 200

-- The key of the cash a coin is kept in.
def KEY (coin : Val) : Val := if coin.num = 50 then yen50 else yen100

-- k is a key of the map m.
def MapIn (k m : Val) : Prop :=
  match m with
  | .ValMap kvs => ∃ v, (k, v) ∈ kvs
  | _ => False

-- The value of the map m at k, false where k is no key of m.
open Classical in
noncomputable def MapAt (m k : Val) : Val :=
  match m with
  | .ValMap kvs => if h : ∃ v, (k, v) ∈ kvs then Classical.choose h else .ValBool false
  | _ => .ValBool false

-- The count of m at key k.
noncomputable def Count (m k : Val) : Int := (MapAt m k).num

-- The stock after a restock.
def Full (s : Val) : Prop :=
  Count s (.ValString "cola") = CAPACITY ∧ Count s (.ValString "tea") = CAPACITY

-- The change the machine starts with.
def InitialCash (c : Val) : Prop := Count c yen50 = 1 ∧ Count c yen100 = 0

-- m' is the map m with n added to its count at k.
open Classical in
def Plus (m' m k : Val) (n : Int) : Prop :=
  ∀ j, (MapIn j m' ↔ MapIn j m) ∧
    (MapIn j m → MapAt m' j = if j = k then .ValInt (Count m j + n) else MapAt m j)

-- How many 100-yen coins paying amount from cash takes.
noncomputable def HundredsPaid (cash : Val) (amount : Int) : Int := min (Count cash yen100) (amount / 100)

-- cash can pay amount.
def CanPay (cash : Val) (amount : Int) : Prop :=
  amount - 100 * HundredsPaid cash amount ≤ 50 * Count cash yen50

-- cash' is cash after paying amount.
def Pay (cash' cash : Val) (amount : Int) : Prop :=
  ∃ m, Plus m cash yen100 (-HundredsPaid cash amount) ∧
    Plus cash' m yen50 (-((amount - 100 * HundredsPaid cash amount) / 50))
