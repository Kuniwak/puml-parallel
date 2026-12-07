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
