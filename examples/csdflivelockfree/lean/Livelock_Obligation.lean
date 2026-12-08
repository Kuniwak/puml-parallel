import CsdfValue

set_option linter.style.nameCheck false

inductive St where
  | St_counting (csdf_v_n : Val) -- counting (n)
  | St_counting__done -- counting_done

-- TODO(csdf): not formalised; this predicate is uninterpreted.
-- $_0 = 0
opaque csdf_atom__u24u__0_u20u_u3du_u20u0 : Val → Prop

-- TODO(csdf): not formalised; this predicate is uninterpreted.
-- $_0 = 10
opaque csdf_atom__u24u__0_u20u_u3du_u20u10 : Val → Prop

-- TODO(csdf): not formalised; this predicate is uninterpreted.
-- $_0 = $_1 - 1
opaque csdf_atom__u24u__0_u20u_u3du_u20u_u24u__1_u20u_u2du_u20u1 : Val → Val → Prop

-- TODO(csdf): not formalised; this predicate is uninterpreted.
-- $_0 > 0
opaque csdf_atom__u24u__0_u20u_u3eu_u20u0 : Val → Prop

-- TODO(csdf): not formalised; this predicate is uninterpreted.
-- Nat
opaque csdf_type_Nat : Val → Prop

def init (s' : St) : Prop :=
  ∃ (csdf_v_n_u27u : Val), s' = .St_counting csdf_v_n_u27u ∧ csdf_type_Nat csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (csdf_atom__u24u__0_u20u_u3du_u20u10 csdf_v_n_u27u)

def step (s s' : St) : Prop :=
  (∃ (csdf_v_n : Val) (csdf_v_n_u27u : Val), s = .St_counting csdf_v_n ∧ s' = .St_counting csdf_v_n_u27u ∧ csdf_type_Nat csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (csdf_atom__u24u__0_u20u_u3eu_u20u0 csdf_v_n ∧ csdf_atom__u24u__0_u20u_u3du_u20u_u24u__1_u20u_u2du_u20u1 csdf_v_n_u27u csdf_v_n)) ∨ (∃ (csdf_v_n : Val), s = .St_counting csdf_v_n ∧ s' = .St_counting__done ∧ csdf_atom__u24u__0_u20u_u3du_u20u0 csdf_v_n)

inductive Reachable : St → Prop where
  | base (s : St) : init s → Reachable s
  | step (s s' : St) : Reachable s → step s s' → Reachable s'

def tauStep (s s' : St) : Prop :=
  (∃ (csdf_v_n : Val) (csdf_v_n_u27u : Val), s = .St_counting csdf_v_n ∧ s' = .St_counting csdf_v_n_u27u ∧ csdf_type_Nat csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (csdf_atom__u24u__0_u20u_u3eu_u20u0 csdf_v_n ∧ csdf_atom__u24u__0_u20u_u3du_u20u_u24u__1_u20u_u2du_u20u1 csdf_v_n_u27u csdf_v_n)) ∨ (∃ (csdf_v_n : Val), s = .St_counting csdf_v_n ∧ s' = .St_counting__done ∧ csdf_atom__u24u__0_u20u_u3du_u20u0 csdf_v_n)

theorem livelock_free :
    WellFounded (fun s' s => Reachable s ∧ tauStep s s') := by
  sorry
