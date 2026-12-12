import CsdfModel

-- The DEFS of the obligation cases: the type Count, the atoms of the
-- counter (testdata/emit) and its invariant Bounded.
def CountValues : Set Val := {v | ∃ i : Int, v = .ValInt i ∧ 0 ≤ i ∧ i ≤ 3}

def Pos (n : Val) : Prop := ∃ i : Int, n = .ValInt i ∧ 0 < i

def AtZero (n : Val) : Prop := n = .ValInt 0

def Dec (n n' : Val) : Prop := ∃ i : Int, n = .ValInt i ∧ n' = .ValInt (i - 1)

def Bounded (s : csdf_state) : Prop := s.csdf_vars[0]! ∈ CountValues
