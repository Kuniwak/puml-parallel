import CsdfValue

set_option linter.style.nameCheck false

def csdf_empty (csdf_v_m : Val) : Prop :=
  csdf_is_map csdf_v_m ∧ (∀ (csdf_v_k : Val), ¬csdf_in csdf_v_k csdf_v_m)

def csdf_frame1 (csdf_v_n csdf_v_m csdf_v_k1 : Val) : Prop :=
  csdf_is_map csdf_v_n ∧ csdf_is_map csdf_v_m ∧ (∀ (csdf_v_j : Val), (¬(csdf_v_j = csdf_v_k1)) → ((csdf_in csdf_v_j csdf_v_n → csdf_in csdf_v_j csdf_v_m) ∧ (csdf_in csdf_v_j csdf_v_m → (csdf_in csdf_v_j csdf_v_n ∧ csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j))))

inductive St where
  | St_s (csdf_v_m : Val) (csdf_v_memo : Val) -- s (m, memo)

-- TODO(csdf): not formalised; this predicate is uninterpreted.
-- $_0 は古い
opaque csdf_atom__u24u__0_u20u_u306fu_u53e4u_u3044u : Val → Prop

-- TODO(csdf): not formalised; this predicate is uninterpreted.
-- 鍵
opaque csdf_type__u9375u : Val → Prop

-- TODO(csdf): not formalised; this predicate is uninterpreted.
-- 鍵 ⇸ 値
opaque csdf_type__u9375u_u20u_u21f8u_u20u_u5024u : Val → Prop

theorem csdf_lemma_1 : ∀ (csdf_v_m : Val) (csdf_v_k : Val), csdf_empty csdf_v_m → (¬csdf_in csdf_v_k csdf_v_m) :=
  fun _ k h => And.right h k

theorem csdf_lemma_2 : ∀ (csdf_v_n : Val) (csdf_v_m : Val) (csdf_v_k1 : Val), csdf_frame1 csdf_v_n csdf_v_m csdf_v_k1 → (∀ (csdf_v_j : Val), (¬(csdf_v_j = csdf_v_k1)) → ((csdf_in csdf_v_j csdf_v_n → csdf_in csdf_v_j csdf_v_m) ∧ (csdf_in csdf_v_j csdf_v_m → (csdf_in csdf_v_j csdf_v_n ∧ csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j)))) :=
  fun _ _ _ h => And.right (And.right h)

-- TODO(csdf): not formalised; this assumption is uninterpreted.
-- PUT は無限に起きない
opaque assume_fair : Prop

def init (s' : St) : Prop :=
  ∃ (csdf_v_m_u27u : Val) (csdf_v_memo_u27u : Val), s' = .St_s csdf_v_m_u27u csdf_v_memo_u27u ∧ csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ csdf_wf csdf_v_memo_u27u ∧ (csdf_empty csdf_v_m_u27u ∧ csdf_v_memo_u27u = (Val.ValInt 0))

def step (s s' : St) : Prop :=
  (∃ (csdf_v_m : Val) (csdf_v_memo : Val) (csdf_v_m_u27u : Val) (csdf_v_memo_u27u : Val), s = .St_s csdf_v_m csdf_v_memo ∧ s' = .St_s csdf_v_m_u27u csdf_v_memo_u27u ∧ csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ csdf_wf csdf_v_memo_u27u ∧ (∃ (csdf_v_k : Val), csdf_type__u9375u csdf_v_k ∧ csdf_wf csdf_v_k ∧ ((¬csdf_in csdf_v_k csdf_v_m) ∧ csdf_frame1 csdf_v_m_u27u csdf_v_m csdf_v_k ∧ csdf_in csdf_v_k csdf_v_m_u27u ∧ csdf_v_memo_u27u = csdf_v_memo))) ∨ (∃ (csdf_v_m : Val) (csdf_v_memo : Val) (csdf_v_m_u27u : Val) (csdf_v_memo_u27u : Val), s = .St_s csdf_v_m csdf_v_memo ∧ s' = .St_s csdf_v_m_u27u csdf_v_memo_u27u ∧ csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ csdf_wf csdf_v_memo_u27u ∧ ((∃ (csdf_v_k : Val), csdf_type__u9375u csdf_v_k ∧ csdf_wf csdf_v_k ∧ (csdf_in csdf_v_k csdf_v_m ∧ csdf_atom__u24u__0_u20u_u306fu_u53e4u_u3044u csdf_v_k)) ∧ csdf_v_m_u27u = csdf_v_m ∧ csdf_v_memo_u27u = csdf_v_memo))

inductive Reachable : St → Prop where
  | base (s : St) : init s → Reachable s
  | step (s s' : St) : Reachable s → step s s' → Reachable s'

def tauStep (s s' : St) : Prop :=
  (∃ (csdf_v_m : Val) (csdf_v_memo : Val) (csdf_v_m_u27u : Val) (csdf_v_memo_u27u : Val), s = .St_s csdf_v_m csdf_v_memo ∧ s' = .St_s csdf_v_m_u27u csdf_v_memo_u27u ∧ csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ csdf_wf csdf_v_memo_u27u ∧ ((∃ (csdf_v_k : Val), csdf_type__u9375u csdf_v_k ∧ csdf_wf csdf_v_k ∧ (csdf_in csdf_v_k csdf_v_m ∧ csdf_atom__u24u__0_u20u_u306fu_u53e4u_u3044u csdf_v_k)) ∧ csdf_v_m_u27u = csdf_v_m ∧ csdf_v_memo_u27u = csdf_v_memo))

theorem livelock_free (h_assume_fair : assume_fair) :
    WellFounded (fun s' s => Reachable s ∧ tauStep s s') := by
  sorry
