import CsdfValue

-- The DEFS of the countdown: the type Nat and its atoms.
def NatValues : Set Val := {v | ∃ i : Int, v = .ValInt i ∧ 0 ≤ i}

def Pos (n : Val) : Prop := ∃ i : Int, n = .ValInt i ∧ 0 < i

def Dec (n n' : Val) : Prop := ∃ i : Int, n = .ValInt i ∧ n' = .ValInt (i - 1)
