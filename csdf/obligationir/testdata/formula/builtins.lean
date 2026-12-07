import CsdfValue

set_option linter.style.nameCheck false

def csdf_empty (csdf_v_m : Val) : Prop :=
  csdf_is_map csdf_v_m ∧ (∀ (csdf_v_k : Val), ¬csdf_in csdf_v_k csdf_v_m)

def csdf_update (csdf_v_n csdf_v_m csdf_v_k csdf_v_v : Val) : Prop :=
  csdf_is_map csdf_v_n ∧ csdf_is_map csdf_v_m ∧ (csdf_in csdf_v_k csdf_v_n ∧ csdf_index csdf_v_n csdf_v_k = csdf_v_v ∧ (∀ (csdf_v_j : Val), (¬(csdf_v_j = csdf_v_k)) → ((csdf_in csdf_v_j csdf_v_n → csdf_in csdf_v_j csdf_v_m) ∧ (csdf_in csdf_v_j csdf_v_m → (csdf_in csdf_v_j csdf_v_n ∧ csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j)))))

def csdf_frame0 (csdf_v_n csdf_v_m : Val) : Prop :=
  csdf_is_map csdf_v_n ∧ csdf_is_map csdf_v_m ∧ (∀ (csdf_v_j : Val), True → ((csdf_in csdf_v_j csdf_v_n → csdf_in csdf_v_j csdf_v_m) ∧ (csdf_in csdf_v_j csdf_v_m → (csdf_in csdf_v_j csdf_v_n ∧ csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j))))

def csdf_frame1 (csdf_v_n csdf_v_m csdf_v_k1 : Val) : Prop :=
  csdf_is_map csdf_v_n ∧ csdf_is_map csdf_v_m ∧ (∀ (csdf_v_j : Val), (¬(csdf_v_j = csdf_v_k1)) → ((csdf_in csdf_v_j csdf_v_n → csdf_in csdf_v_j csdf_v_m) ∧ (csdf_in csdf_v_j csdf_v_m → (csdf_in csdf_v_j csdf_v_n ∧ csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j))))

def csdf_at : Val → Val → Prop
  | .ValRecord st _, s => st = s
  | _, _ => False

def csdf_state__u2euA : Val := .ValInt 0

def csdf_state__u2euB : Val := .ValInt 1

inductive St where
  | St_s (csdf_v_t : Val) (csdf_v_m : Val) -- s (t, m)

-- TODO(csdf): not formalised; this predicate is uninterpreted.
-- 鍵
opaque csdf_type__u9375u : Val → Prop

-- TODO(csdf): not formalised; this predicate is uninterpreted.
-- m
opaque csdf_type_m : Val → Prop

-- TODO(csdf): not formalised; this predicate is uninterpreted.
-- t
opaque csdf_type_t : Val → Prop

theorem csdf_lemma_1 : ∀ (csdf_v_m : Val) (csdf_v_k : Val), csdf_empty csdf_v_m → (¬csdf_in csdf_v_k csdf_v_m) :=
  fun _ k h => And.right h k

theorem csdf_lemma_2 : ∀ (csdf_v_n : Val) (csdf_v_m : Val) (csdf_v_k : Val) (csdf_v_v : Val), csdf_update csdf_v_n csdf_v_m csdf_v_k csdf_v_v → (csdf_in csdf_v_k csdf_v_n ∧ csdf_index csdf_v_n csdf_v_k = csdf_v_v ∧ (∀ (csdf_v_j : Val), (¬(csdf_v_j = csdf_v_k)) → ((csdf_in csdf_v_j csdf_v_n → csdf_in csdf_v_j csdf_v_m) ∧ (csdf_in csdf_v_j csdf_v_m → (csdf_in csdf_v_j csdf_v_n ∧ csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j))))) :=
  fun _ _ _ _ h => And.right (And.right h)

theorem csdf_lemma_3 : ∀ (csdf_v_n : Val) (csdf_v_m : Val), csdf_frame0 csdf_v_n csdf_v_m → (∀ (csdf_v_j : Val), True → ((csdf_in csdf_v_j csdf_v_n → csdf_in csdf_v_j csdf_v_m) ∧ (csdf_in csdf_v_j csdf_v_m → (csdf_in csdf_v_j csdf_v_n ∧ csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j)))) :=
  fun _ _ h => And.right (And.right h)

theorem csdf_lemma_4 : ∀ (csdf_v_n : Val) (csdf_v_m : Val) (csdf_v_k1 : Val), csdf_frame1 csdf_v_n csdf_v_m csdf_v_k1 → (∀ (csdf_v_j : Val), (¬(csdf_v_j = csdf_v_k1)) → ((csdf_in csdf_v_j csdf_v_n → csdf_in csdf_v_j csdf_v_m) ∧ (csdf_in csdf_v_j csdf_v_m → (csdf_in csdf_v_j csdf_v_n ∧ csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j)))) :=
  fun _ _ _ h => And.right (And.right h)

theorem csdf_lemma_5 : ∀ (csdf_v_t : Val), ¬(csdf_at csdf_v_t csdf_state__u2euA ∧ csdf_at csdf_v_t csdf_state__u2euB) :=
  by
    intro t h
    cases t <;> simp_all [csdf_at, csdf_state__u2euA, csdf_state__u2euB]
    all_goals (obtain ⟨rfl, h2⟩ := h; simp at h2)

def init (s' : St) : Prop :=
  ∃ (csdf_v_t_u27u : Val) (csdf_v_m_u27u : Val), s' = .St_s csdf_v_t_u27u csdf_v_m_u27u ∧ csdf_type_t csdf_v_t_u27u ∧ csdf_wf csdf_v_t_u27u ∧ csdf_type_m csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ (csdf_at csdf_v_t_u27u csdf_state__u2euA ∧ csdf_empty csdf_v_m_u27u)

def step (s s' : St) : Prop :=
  (∃ (csdf_v_t : Val) (csdf_v_m : Val) (csdf_v_t_u27u : Val) (csdf_v_m_u27u : Val), s = .St_s csdf_v_t csdf_v_m ∧ s' = .St_s csdf_v_t_u27u csdf_v_m_u27u ∧ csdf_type_t csdf_v_t_u27u ∧ csdf_wf csdf_v_t_u27u ∧ csdf_type_m csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ (csdf_at csdf_v_t csdf_state__u2euA ∧ csdf_at csdf_v_t_u27u csdf_state__u2euB ∧ csdf_frame0 csdf_v_m_u27u csdf_v_m)) ∨ (∃ (csdf_v_t : Val) (csdf_v_m : Val) (csdf_v_t_u27u : Val) (csdf_v_m_u27u : Val), s = .St_s csdf_v_t csdf_v_m ∧ s' = .St_s csdf_v_t_u27u csdf_v_m_u27u ∧ csdf_type_t csdf_v_t_u27u ∧ csdf_wf csdf_v_t_u27u ∧ csdf_type_m csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ (csdf_at csdf_v_t csdf_state__u2euB ∧ csdf_at csdf_v_t_u27u csdf_state__u2euA ∧ (∃ (csdf_v_k : Val), csdf_type__u9375u csdf_v_k ∧ csdf_wf csdf_v_k ∧ (csdf_update csdf_v_m_u27u csdf_v_m csdf_v_k csdf_v_t)))) ∨ (∃ (csdf_v_t : Val) (csdf_v_m : Val) (csdf_v_t_u27u : Val) (csdf_v_m_u27u : Val), s = .St_s csdf_v_t csdf_v_m ∧ s' = .St_s csdf_v_t_u27u csdf_v_m_u27u ∧ csdf_type_t csdf_v_t_u27u ∧ csdf_wf csdf_v_t_u27u ∧ csdf_type_m csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ (csdf_at csdf_v_t csdf_state__u2euB ∧ csdf_at csdf_v_t_u27u csdf_state__u2euB ∧ (∃ (csdf_v_k : Val), csdf_type__u9375u csdf_v_k ∧ csdf_wf csdf_v_k ∧ (csdf_frame1 csdf_v_m_u27u csdf_v_m csdf_v_k ∧ (¬csdf_in csdf_v_k csdf_v_m_u27u))))) ∨ (∃ (csdf_v_t : Val) (csdf_v_m : Val) (csdf_v_t_u27u : Val) (csdf_v_m_u27u : Val), s = .St_s csdf_v_t csdf_v_m ∧ s' = .St_s csdf_v_t_u27u csdf_v_m_u27u ∧ csdf_type_t csdf_v_t_u27u ∧ csdf_wf csdf_v_t_u27u ∧ csdf_type_m csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ ((csdf_at csdf_v_t csdf_state__u2euA ∨ csdf_at csdf_v_t csdf_state__u2euB) ∧ csdf_at csdf_v_t_u27u csdf_state__u2euA ∧ csdf_frame0 csdf_v_m_u27u csdf_v_m))

inductive Reachable : St → Prop where
  | base (s : St) : init s → Reachable s
  | step (s s' : St) : Reachable s → step s s' → Reachable s'

def tauStep (s s' : St) : Prop :=
  (∃ (csdf_v_t : Val) (csdf_v_m : Val) (csdf_v_t_u27u : Val) (csdf_v_m_u27u : Val), s = .St_s csdf_v_t csdf_v_m ∧ s' = .St_s csdf_v_t_u27u csdf_v_m_u27u ∧ csdf_type_t csdf_v_t_u27u ∧ csdf_wf csdf_v_t_u27u ∧ csdf_type_m csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ (csdf_at csdf_v_t csdf_state__u2euA ∧ csdf_at csdf_v_t_u27u csdf_state__u2euB ∧ csdf_frame0 csdf_v_m_u27u csdf_v_m)) ∨ (∃ (csdf_v_t : Val) (csdf_v_m : Val) (csdf_v_t_u27u : Val) (csdf_v_m_u27u : Val), s = .St_s csdf_v_t csdf_v_m ∧ s' = .St_s csdf_v_t_u27u csdf_v_m_u27u ∧ csdf_type_t csdf_v_t_u27u ∧ csdf_wf csdf_v_t_u27u ∧ csdf_type_m csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ (csdf_at csdf_v_t csdf_state__u2euB ∧ csdf_at csdf_v_t_u27u csdf_state__u2euA ∧ (∃ (csdf_v_k : Val), csdf_type__u9375u csdf_v_k ∧ csdf_wf csdf_v_k ∧ (csdf_update csdf_v_m_u27u csdf_v_m csdf_v_k csdf_v_t)))) ∨ (∃ (csdf_v_t : Val) (csdf_v_m : Val) (csdf_v_t_u27u : Val) (csdf_v_m_u27u : Val), s = .St_s csdf_v_t csdf_v_m ∧ s' = .St_s csdf_v_t_u27u csdf_v_m_u27u ∧ csdf_type_t csdf_v_t_u27u ∧ csdf_wf csdf_v_t_u27u ∧ csdf_type_m csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ (csdf_at csdf_v_t csdf_state__u2euB ∧ csdf_at csdf_v_t_u27u csdf_state__u2euB ∧ (∃ (csdf_v_k : Val), csdf_type__u9375u csdf_v_k ∧ csdf_wf csdf_v_k ∧ (csdf_frame1 csdf_v_m_u27u csdf_v_m csdf_v_k ∧ (¬csdf_in csdf_v_k csdf_v_m_u27u))))) ∨ (∃ (csdf_v_t : Val) (csdf_v_m : Val) (csdf_v_t_u27u : Val) (csdf_v_m_u27u : Val), s = .St_s csdf_v_t csdf_v_m ∧ s' = .St_s csdf_v_t_u27u csdf_v_m_u27u ∧ csdf_type_t csdf_v_t_u27u ∧ csdf_wf csdf_v_t_u27u ∧ csdf_type_m csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ ((csdf_at csdf_v_t csdf_state__u2euA ∨ csdf_at csdf_v_t csdf_state__u2euB) ∧ csdf_at csdf_v_t_u27u csdf_state__u2euA ∧ csdf_frame0 csdf_v_m_u27u csdf_v_m))

theorem livelock_free :
    WellFounded (fun s' s => Reachable s ∧ tauStep s s') := by
  sorry
