import CsdfValue

-- The DEFS of the emit cases: the type Count and the atoms of the counter.
def CountValues : Set Val := {v | ∃ i : Int, v = .ValInt i ∧ 0 ≤ i ∧ i ≤ 3}

def Pos (n : Val) : Prop := ∃ i : Int, n = .ValInt i ∧ 0 < i

def AtZero (n : Val) : Prop := n = .ValInt 0

def Dec (n n' : Val) : Prop := ∃ i : Int, n = .ValInt i ∧ n' = .ValInt (i - 1)
