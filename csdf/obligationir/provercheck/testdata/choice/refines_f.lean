import Csdf_Spec
import Csdf_Impl

set_option linter.style.nameCheck false

namespace Csdf_Obligation

abbrev st (c : String) : csdf_state := ⟨c, [], []⟩

theorem impl_init (s : csdf_state) (h : s ∈ Csdf_Impl.csdf_init) : s = st "s0" := by
  obtain ⟨c, vs, gs⟩ := s
  obtain ⟨hc, hl, hg⟩ := h
  simp only at hc hl hg
  simp [List.length_eq_zero_iff.mp hl, hc, hg]

theorem impl_path_s1 {s s' : csdf_state} {tr : List csdf_event}
    (h : csdf_path Csdf_Impl.csdf_trans s tr s') (hc : s.csdf_control = "s1") : tr = [] ∧ s' = s := by
  cases h with
  | csdf_path_nil => exact ⟨rfl, rfl⟩
  | csdf_path_tau ht _ => rcases ht with h | h <;> simp_all
  | csdf_path_event ht _ _ => rcases ht with h | h <;> simp_all

theorem impl_path {tr : List csdf_event} {s : csdf_state} (h : csdf_path Csdf_Impl.csdf_trans (st "s0") tr s) :
    (tr = [] ∧ s = st "s0") ∨
      ((tr = [csdf_event.Csdf_Event "a" []] ∨ tr = [csdf_event.Csdf_Event "b" []]) ∧ s.csdf_control = "s1") := by
  cases h with
  | csdf_path_nil => exact Or.inl ⟨rfl, rfl⟩
  | csdf_path_tau ht _ => rcases ht with h | h <;> simp_all
  | csdf_path_event ht _ hp =>
    right
    rcases ht with h | h <;>
    · obtain ⟨_, _, _, hc, _, _, rfl⟩ := h
      obtain ⟨rfl, rfl⟩ := impl_path_s1 hp hc
      simp [hc]

theorem spec_tau (c : String) (h : c = "s1" ∨ c = "s2") : (st "s0", csdf_event.Csdf_Tau, st c) ∈ Csdf_Spec.csdf_trans := by
  rcases h with rfl | rfl <;> simp [Membership.mem, Set.Mem, Csdf_Spec.csdf_trans]

theorem spec_s0_s1 : csdf_path Csdf_Spec.csdf_trans (st "s0") [] (st "s1") :=
  .csdf_path_tau (spec_tau "s1" (.inl rfl)) .csdf_path_nil

theorem spec_s0_a : csdf_path Csdf_Spec.csdf_trans (st "s0") [csdf_event.Csdf_Event "a" []] (st "s3") :=
  .csdf_path_tau (spec_tau "s1" (.inl rfl))
    (.csdf_path_event (by simp [Membership.mem, Set.Mem, Csdf_Spec.csdf_trans]) (by simp) .csdf_path_nil)

theorem spec_s0_b : csdf_path Csdf_Spec.csdf_trans (st "s0") [csdf_event.Csdf_Event "b" []] (st "s3") :=
  .csdf_path_tau (spec_tau "s2" (.inr rfl))
    (.csdf_path_event (by simp [Membership.mem, Set.Mem, Csdf_Spec.csdf_trans]) (by simp) .csdf_path_nil)

theorem spec_init : st "s0" ∈ Csdf_Spec.csdf_init := by
  simp [Membership.mem, Set.Mem, Csdf_Spec.csdf_init]

theorem spec_trace {tr : List csdf_event} {s : csdf_state} (h : csdf_path Csdf_Spec.csdf_trans (st "s0") tr s) :
    tr ∈ csdf_traces Csdf_Spec.csdf_init Csdf_Spec.csdf_trans Csdf_Spec.csdf_ends :=
  Or.inl ⟨st "s0", spec_init, s, h⟩

theorem spec_failure {tr : List csdf_event} {s : csdf_state} {X : Set csdf_event}
    (h : csdf_path Csdf_Spec.csdf_trans (st "s0") tr s) (r : csdf_refuses Csdf_Spec.csdf_trans Csdf_Spec.csdf_ends s X) :
    (tr, X) ∈ csdf_failures Csdf_Spec.csdf_init Csdf_Spec.csdf_trans Csdf_Spec.csdf_ends :=
  Or.inl ⟨st "s0", spec_init, s, h, r⟩

theorem impl_trace {tr : List csdf_event} (h : tr ∈ csdf_traces Csdf_Impl.csdf_init Csdf_Impl.csdf_trans Csdf_Impl.csdf_ends) :
    ∃ s, csdf_path Csdf_Impl.csdf_trans (st "s0") tr s := by
  rcases h with ⟨s0, h0, s, hp⟩ | ⟨_, _, _, _, s, hs, _⟩
  · exact ⟨s, impl_init s0 h0 ▸ hp⟩
  · exact absurd hs id

theorem impl_failure {tr : List csdf_event} {X : Set csdf_event}
    (h : (tr, X) ∈ csdf_failures Csdf_Impl.csdf_init Csdf_Impl.csdf_trans Csdf_Impl.csdf_ends) :
    ∃ s, csdf_path Csdf_Impl.csdf_trans (st "s0") tr s ∧ csdf_refuses Csdf_Impl.csdf_trans Csdf_Impl.csdf_ends s X := by
  rcases h with ⟨s0, h0, s, hp, hr⟩ | ⟨_, _, _, _, s, hs, _⟩
  · exact ⟨s, impl_init s0 h0 ▸ hp, hr⟩
  · exact absurd hs id

theorem spec_stop (X : Set csdf_event) : csdf_refuses Csdf_Spec.csdf_trans Csdf_Spec.csdf_ends (st "s3") X :=
  ⟨fun _ h => by simp [Membership.mem, Set.Mem, Csdf_Spec.csdf_trans] at h,
   fun _ _ => ⟨fun _ h => h, fun _ _ h => by simp [Membership.mem, Set.Mem, Csdf_Spec.csdf_trans] at h⟩⟩

theorem refines_f : csdf_failures_refine Csdf_Spec.csdf_init Csdf_Spec.csdf_trans Csdf_Spec.csdf_ends Csdf_Impl.csdf_init Csdf_Impl.csdf_trans Csdf_Impl.csdf_ends := by
  unfold csdf_failures_refine csdf_traces_refine
  constructor
  · intro tr h
    obtain ⟨s, hp⟩ := impl_trace h
    rcases impl_path hp with ⟨rfl, _⟩ | ⟨rfl | rfl, _⟩
    · exact spec_trace .csdf_path_nil
    · exact spec_trace spec_s0_a
    · exact spec_trace spec_s0_b
  · rintro ⟨tr, X⟩ h
    obtain ⟨s, hp, hr⟩ := impl_failure h
    rcases impl_path hp with ⟨rfl, rfl⟩ | ⟨rfl | rfl, _⟩
    · have ha : csdf_event.Csdf_Event "a" [] ∉ X := fun hx =>
        (hr.2 _ hx).2 (by simp) (st "s1") (by simp [Membership.mem, Set.Mem, Csdf_Impl.csdf_trans])
      refine spec_failure spec_s0_s1 ⟨fun _ h => by simp [Membership.mem, Set.Mem, Csdf_Spec.csdf_trans] at h, fun e he => ⟨fun _ h => h, fun _ s' h => ?_⟩⟩
      simp only [Membership.mem, Set.Mem, Csdf_Spec.csdf_trans] at h
      rcases h with h | h | h | h <;> simp at h
      exact ha (h.2.2.2 ▸ he)
    · exact spec_failure spec_s0_a (spec_stop X)
    · exact spec_failure spec_s0_b (spec_stop X)

/-- The reverse, Spec refining Impl, is false: the Spec refuses b after
choosing a, the Impl offers both. -/
theorem not_refines_f_reverse : ¬ csdf_failures_refine Csdf_Impl.csdf_init Csdf_Impl.csdf_trans Csdf_Impl.csdf_ends Csdf_Spec.csdf_init Csdf_Spec.csdf_trans Csdf_Spec.csdf_ends := by
  unfold csdf_failures_refine csdf_traces_refine
  rintro ⟨_, hf⟩
  have spec : ([], {csdf_event.Csdf_Event "b" []}) ∈ csdf_failures Csdf_Spec.csdf_init Csdf_Spec.csdf_trans Csdf_Spec.csdf_ends := by
    refine spec_failure spec_s0_s1 ⟨fun _ h => by simp [Membership.mem, Set.Mem, Csdf_Spec.csdf_trans] at h, fun e he => ⟨fun _ h => h, fun _ s' h => ?_⟩⟩
    simp only [Set.mem_singleton_iff] at he
    subst he
    simp [Membership.mem, Set.Mem, Csdf_Spec.csdf_trans] at h
  obtain ⟨s, hp, hr⟩ := impl_failure (hf spec)
  rcases impl_path hp with ⟨_, rfl⟩ | ⟨h, _⟩
  · exact (hr.2 _ rfl).2 (by simp) (st "s1") (by simp [Membership.mem, Set.Mem, Csdf_Impl.csdf_trans])
  · rcases h with h | h <;> cases h


end Csdf_Obligation
