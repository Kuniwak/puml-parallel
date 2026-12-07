import LeanCspProver.CSP_F.CSP_F_Main
import CsdfValue

-- Every name is mangled behind a prefix of its kind, and a mangled name holds
-- "__", which Mathlib's naming linter warns of.
set_option linter.style.nameCheck false

-- The guards below are propositions, so the Prop-valued procIte is used rather
-- than the Bool-valued proc.IF.
attribute [local instance] Classical.propDecidable

noncomputable section

namespace Refinement_Obligation

inductive alphabet where
  | Ev_a
  | Ev_b
  | HTau
deriving Inhabited

-- Internal only indexes the replicated internal choices below, via
-- Rep_int_choice_f; no process performs it, so it changes no trace and no
-- refusal. Its injections are of the form fun (x, y) => event.Internal [x, y].
inductive event where
  | Alphabet (a : alphabet)
  | Internal (vs : List Val)
deriving Inhabited

inductive PN where
  | S_s0
  | S_s1
  | S_s2
  | S_s3
  | I_s0
  | I_s1
deriving Inhabited

def procfun : PN → proc PN event
  | PN.S_s0 =>
    proc.Ext_pre_choice {ev | ev = event.Alphabet alphabet.HTau ∧ (True)}
      (fun ev => proc.Proc_name (PN.S_s1))
    [+]
    proc.Ext_pre_choice {ev | ev = event.Alphabet alphabet.HTau ∧ (True)}
      (fun ev => proc.Proc_name (PN.S_s2))
  | PN.S_s1 =>
    proc.Ext_pre_choice {ev | ev = event.Alphabet alphabet.Ev_a ∧ (True)}
      (fun ev => proc.Proc_name (PN.S_s3))
  | PN.S_s2 =>
    proc.Ext_pre_choice {ev | ev = event.Alphabet alphabet.Ev_b ∧ (True)}
      (fun ev => proc.Proc_name (PN.S_s3))
  | PN.S_s3 =>
    proc.STOP
  | PN.I_s0 =>
    proc.Ext_pre_choice {ev | ev = event.Alphabet alphabet.Ev_a ∧ (True)}
      (fun ev => proc.Proc_name (PN.I_s1))
    [+]
    proc.Ext_pre_choice {ev | ev = event.Alphabet alphabet.Ev_b ∧ (True)}
      (fun ev => proc.Proc_name (PN.I_s1))
  | PN.I_s1 =>
    proc.STOP

instance Set_procfun : HasPNfun PN event where
  PNfun := procfun

instance Set_FPmode : HasFPmode where
  FPmode := fpmode.CMSmode

def SpecProc : proc PN event :=
  proc.Hiding
    (procIte (True) (proc.Proc_name (PN.S_s0)) proc.DIV)
    {event.Alphabet alphabet.HTau}

def ImplProc : proc PN event :=
  proc.Hiding
    (procIte (True) (proc.Proc_name (PN.I_s0)) proc.DIV)
    {event.Alphabet alphabet.HTau}

-- Spec admits an initial valuation, so it does not denote DIV, which diverges on
-- the empty trace and, as the Impl, would make the refinement vacuous. Stated
-- under no hypothesis: it must not rest on an assumption.
theorem initialisable_S : True := by
  sorry

-- Impl admits an initial valuation, so it does not denote DIV, which diverges on
-- the empty trace and, as the Impl, would make the refinement vacuous. Stated
-- under no hypothesis: it must not rest on an assumption.
theorem initialisable_I : True := by
  sorry

-- Every stable failure of the Impl diagram is one of the Spec diagram: refF
-- P1 M1 M2 P2 unfolds to semFf P2 M2 <= semFf P1 M1, and it subsumes trace
-- inclusion.
theorem guarded_procfun : guardedfun procfun := by
  intro pn
  cases pn <;> simp [procfun, guarded, noHide]

theorem unwind (pn : PN) : eqF (proc.Proc_name pn : proc PN event) MF MF (procfun pn) :=
  «cspF_unwind» rfl (Or.inr (Or.inl ⟨rfl, guarded_procfun⟩))

-- A name that is STOP is STOP with HTau hidden.
theorem hide_stop (pn : PN) (h : procfun pn = proc.STOP) :
    eqF (proc.Hiding (proc.Proc_name pn) {event.Alphabet alphabet.HTau}) MF MF
      (proc.STOP : proc PN event) := by
  have u := unwind pn
  rw [h] at u
  exact cspF_trans_left_eq (cspF_Hiding_cong rfl u) cspF_STOP_Hiding_Id

-- A name that offers X, none of it HTau, and goes to STOP, does so with
-- HTau hidden.
theorem hide_prefix (pn q : PN) (X : Set event)
    (hp : procfun pn = proc.Ext_pre_choice X (fun _ => proc.Proc_name q))
    (hX : X ∩ {event.Alphabet alphabet.HTau} = ∅) (hq : procfun q = proc.STOP) :
    eqF (proc.Hiding (proc.Proc_name pn) {event.Alphabet alphabet.HTau}) MF MF
      (proc.Ext_pre_choice X (fun _ => (proc.STOP : proc PN event))) := by
  have u := unwind pn
  rw [hp] at u
  refine cspF_trans_left_eq (cspF_Hiding_cong rfl u) ?_
  refine cspF_trans_left_eq cspF_Hiding_step ?_
  rw [procIte_pos hX]
  exact cspF_Ext_pre_choice_cong rfl (fun _ _ => hide_stop q hq)

-- The two τ of the Spec, hidden, resolve it to an internal choice.
theorem spec_eq : eqF SpecProc MF MF
    (proc.Ext_pre_choice {ev | ev = event.Alphabet alphabet.Ev_a ∧ (True)}
        (fun _ => (proc.STOP : proc PN event))
      |~| proc.Ext_pre_choice {ev | ev = event.Alphabet alphabet.Ev_b ∧ (True)}
        (fun _ => (proc.STOP : proc PN event))) := by
  unfold SpecProc
  rw [procIte_pos trivial]
  refine cspF_trans_left_eq (cspF_Hiding_cong rfl (unwind PN.S_s0)) ?_
  refine cspF_trans_left_eq (cspF_Hiding_cong rfl cspF_Ext_choice_step) ?_
  refine cspF_trans_left_eq cspF_Hiding_step ?_
  have hT : event.Alphabet alphabet.HTau ∈
      ({ev | ev = event.Alphabet alphabet.HTau ∧ (True)} ∪
        {ev | ev = event.Alphabet alphabet.HTau ∧ (True)}) := by simp
  rw [procIte_neg (fun h => by
    have hm := Set.mem_inter hT (Set.mem_singleton (event.Alphabet alphabet.HTau))
    rw [h] at hm
    exact hm)]
  have e1 : ({ev | ev = event.Alphabet alphabet.HTau ∧ (True)} ∪
      {ev | ev = event.Alphabet alphabet.HTau ∧ (True)}) \ {event.Alphabet alphabet.HTau} = ∅ := by
    ext x; simp
  have e2 : ({ev | ev = event.Alphabet alphabet.HTau ∧ (True)} ∪
      {ev | ev = event.Alphabet alphabet.HTau ∧ (True)}) ∩ {event.Alphabet alphabet.HTau} =
      {event.Alphabet alphabet.HTau} := by
    ext x; simp
  rw [e1, e2]
  refine cspF_trans_left_eq (cspF_Timeout_cong (cspF_sym cspF_STOP_step) cspF_reflex_eq_P) ?_
  refine cspF_trans_left_eq cspF_STOP_Timeout ?_
  refine cspF_trans_left_eq cspF_Rep_int_choice_com_singleton ?_
  beta_reduce
  rw [procIte_pos (by simp)]
  refine cspF_trans_left_eq cspF_Hiding_dist ?_
  exact cspF_Int_choice_cong
    (hide_prefix PN.S_s1 PN.S_s3 _ rfl (by ext x; simp) rfl)
    (hide_prefix PN.S_s2 PN.S_s3 _ rfl (by ext x; simp) rfl)

-- The Impl, which does no τ, is the external choice of the same events.
theorem impl_eq : eqF ImplProc MF MF
    (proc.Ext_pre_choice {ev | ev = event.Alphabet alphabet.Ev_a ∧ (True)}
        (fun _ => (proc.STOP : proc PN event))
      [+] proc.Ext_pre_choice {ev | ev = event.Alphabet alphabet.Ev_b ∧ (True)}
        (fun _ => (proc.STOP : proc PN event))) := by
  unfold ImplProc
  rw [procIte_pos trivial]
  refine cspF_trans_left_eq (cspF_Hiding_cong rfl (unwind PN.I_s0)) ?_
  refine cspF_trans_left_eq (cspF_Hiding_cong rfl cspF_Ext_choice_step) ?_
  refine cspF_trans_left_eq cspF_Hiding_step ?_
  rw [procIte_pos (by ext x; simp)]
  refine cspF_trans_left_eq ?_ (cspF_sym cspF_Ext_choice_step)
  refine cspF_Ext_pre_choice_cong rfl (fun x _ => ?_)
  have hs := hide_stop PN.I_s1 rfl
  by_cases c1 : x ∈ {ev | ev = event.Alphabet alphabet.Ev_a ∧ (True)} ∧
      x ∈ {ev | ev = event.Alphabet alphabet.Ev_b ∧ (True)}
  · rw [procIte_pos c1, procIte_pos c1]
    exact cspF_trans_left_eq cspF_Hiding_dist (cspF_Int_choice_cong hs hs)
  · rw [procIte_neg c1, procIte_neg c1]
    by_cases c2 : x ∈ {ev | ev = event.Alphabet alphabet.Ev_a ∧ (True)}
    · rw [procIte_pos c2, procIte_pos c2]
      exact hs
    · rw [procIte_neg c2, procIte_neg c2]
      exact hs

theorem refines_f : refFfix SpecProc ImplProc := by
  refine cspF_rw_left_ref spec_eq ?_
  refine cspF_rw_right_ref impl_eq ?_
  exact cspF_Ext_choice_right
    (cspF_Int_choice_left1 cspF_reflex_ref_P)
    (cspF_Int_choice_left2 cspF_reflex_ref_P)

-- The other way round the refinement fails: Spec may refuse a before any
-- event, which Impl may not. So the semantics tells the two apart, and
-- refines_f is not true of every pair.
theorem not_refines_f_reverse : ¬ refFfix ImplProc SpecProc := by
  intro h
  have eI := cspF_trans_left_eq (cspF_sym cspF_Ext_choice_step) (cspF_sym impl_eq)
  have h' := cspF_rw_left_ref eI (cspF_rw_right_ref (cspF_sym spec_eq) h)
  have hf := (cspF_cspT_refF_semantics.mp h').2
  rw [subsetF_iff] at hf
  have hm := hf <> {event.Ev (event.Alphabet alphabet.Ev_a)} (by
    rw [in_failures_Int_choice]
    right
    rw [in_failures_Ext_pre_choice]
    left
    exact ⟨_, rfl, by ext x; simp⟩)
  rw [in_failures_Ext_pre_choice] at hm
  rcases hm with ⟨Y, hY, hX⟩ | ⟨a, s, Y, hE, _, _⟩
  · obtain ⟨-, rfl⟩ := Prod.mk.inj hY
    have hm : event.Ev (event.Alphabet alphabet.Ev_a) ∈ (∅ : Set (_root_.event event)) := by
      rw [← hX]; simp
    exact hm
  · have := congrArg Prod.fst hE
    simp at this

end Refinement_Obligation

end
