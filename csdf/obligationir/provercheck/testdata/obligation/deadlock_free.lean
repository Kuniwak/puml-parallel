import Csdf_Diagram

set_option linter.style.nameCheck false

namespace Csdf_Obligation

variable (csdf_env_0 : Val → Prop)

theorem shape (s : csdf_state) (h : csdf_reach Csdf_Diagram.csdf_init (Csdf_Diagram.csdf_trans csdf_env_0) s) :
    (s.csdf_control = "a" ∨ s.csdf_control = "b") ∧ s.csdf_vars.length = 1 ∧ s.csdf_ghosts = [] ∧
      s.csdf_vars[0]! ∈ CountValues := by
  induction h with
  | csdf_reach_init hi =>
    simp only [Membership.mem, Set.Mem, Csdf_Diagram.csdf_init] at hi
    exact ⟨Or.inl hi.1, hi.2.1, hi.2.2.1, hi.2.2.2.1⟩
  | csdf_reach_step _ ht _ =>
    simp only [Membership.mem, Set.Mem, Csdf_Diagram.csdf_trans] at ht
    rcases ht with h | h | h
    · exact ⟨Or.inl h.2.2.2.2.1, h.2.2.2.2.2.1, h.2.2.2.2.2.2.1, h.2.2.2.2.2.2.2.1⟩
    · exact ⟨Or.inl h.2.2.2.2.1, h.2.2.2.2.2.1, h.2.2.2.2.2.2.1, h.2.2.2.2.2.2.2.1⟩
    · exact ⟨Or.inr h.2.2.2.2.1, h.2.2.2.2.2.1, h.2.2.2.2.2.2.1, h.2.2.2.2.2.2.2.1⟩

theorem deadlock_free : csdf_deadlock_free Csdf_Diagram.csdf_init (Csdf_Diagram.csdf_trans csdf_env_0) Csdf_Diagram.csdf_ends := by
  intro s h
  obtain ⟨hc, hl, hg, hv⟩ := shape csdf_env_0 s h
  obtain ⟨c, vs, gs⟩ := s
  simp only at hc hl hg hv
  subst hg
  match vs, hl with
  | [v], _ =>
    obtain ⟨i, rfl, h0, h3⟩ := hv
    rcases hc with rfl | rfl
    · right
      by_cases hz : i = 0
      · subst hz
        exact ⟨csdf_event.Csdf_Event "stop" [], ⟨"b", [.ValInt 0], []⟩, by
          simp [Membership.mem, Set.Mem, setOf, Csdf_Diagram.csdf_trans, CountValues, AtZero]⟩
      · exact ⟨csdf_event.Csdf_Tau, ⟨"a", [.ValInt (i - 1)], []⟩, by
          simp [Membership.mem, Set.Mem, setOf, Csdf_Diagram.csdf_trans, CountValues, Pos, Dec]; omega⟩
    · left
      simp [Membership.mem, Set.Mem, Csdf_Diagram.csdf_ends]

end Csdf_Obligation
