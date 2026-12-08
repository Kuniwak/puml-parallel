import CsdfValue

set_option linter.style.nameCheck false

inductive St where
  | St_a (csdf_v_n : Val) (csdf_v_r : Val) -- a (n, r)

-- TODO(csdf): not formalised; this predicate is uninterpreted.
-- n
opaque csdf_type_n : Val → Prop

-- TODO(csdf): not formalised; this predicate is uninterpreted.
-- r
opaque csdf_type_r : Val → Prop

def init (s' : St) : Prop :=
  ∃ (csdf_v_n_u27u : Val) (csdf_v_r_u27u : Val), s' = .St_a csdf_v_n_u27u csdf_v_r_u27u ∧ csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ csdf_type_r csdf_v_r_u27u ∧ csdf_wf csdf_v_r_u27u ∧ (csdf_v_n_u27u = (Val.ValInt 0) ∧ csdf_v_r_u27u = (Val.ValDict [("xs", Val.ValArray [Val.ValFloat false 3 (-1), Val.ValBool true, Val.ValInt (-3)]), ("名前", Val.ValString "a\"b")]))

def step (s s' : St) : Prop :=
  (∃ (csdf_v_n : Val) (csdf_v_r : Val) (csdf_v_n_u27u : Val) (csdf_v_r_u27u : Val), s = .St_a csdf_v_n csdf_v_r ∧ s' = .St_a csdf_v_n_u27u csdf_v_r_u27u ∧ csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ csdf_type_r csdf_v_r_u27u ∧ csdf_wf csdf_v_r_u27u ∧ ((¬(csdf_v_n = (Val.ValFloat false 1 0))) ∧ (¬(csdf_v_r = (Val.ValArray [Val.ValFloat false 3602879701896397 (-55), Val.ValFloat false 1 (-1074), Val.ValFloat true 8406091369059075 945, Val.ValString "", Val.ValBool false, Val.ValDict []]))) ∧ csdf_v_n_u27u = (Val.ValInt (-12345678901234567890)) ∧ csdf_v_r_u27u = csdf_v_r))

inductive Reachable : St → Prop where
  | base (s : St) : init s → Reachable s
  | step (s s' : St) : Reachable s → step s s' → Reachable s'

def tauStep (s s' : St) : Prop :=
  (∃ (csdf_v_n : Val) (csdf_v_r : Val) (csdf_v_n_u27u : Val) (csdf_v_r_u27u : Val), s = .St_a csdf_v_n csdf_v_r ∧ s' = .St_a csdf_v_n_u27u csdf_v_r_u27u ∧ csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ csdf_type_r csdf_v_r_u27u ∧ csdf_wf csdf_v_r_u27u ∧ ((¬(csdf_v_n = (Val.ValFloat false 1 0))) ∧ (¬(csdf_v_r = (Val.ValArray [Val.ValFloat false 3602879701896397 (-55), Val.ValFloat false 1 (-1074), Val.ValFloat true 8406091369059075 945, Val.ValString "", Val.ValBool false, Val.ValDict []]))) ∧ csdf_v_n_u27u = (Val.ValInt (-12345678901234567890)) ∧ csdf_v_r_u27u = csdf_v_r))

theorem livelock_free :
    WellFounded (fun s' s => Reachable s ∧ tauStep s s') := by
  sorry
