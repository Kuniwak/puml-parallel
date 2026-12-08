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

def csdf_empty (csdf_v_m : Val) : Prop :=
  csdf_is_map csdf_v_m ∧ (∀ (csdf_v_k : Val), ¬csdf_in csdf_v_k csdf_v_m)

def csdf_frame1 (csdf_v_n csdf_v_m csdf_v_k1 : Val) : Prop :=
  csdf_is_map csdf_v_n ∧ csdf_is_map csdf_v_m ∧ (∀ (csdf_v_j : Val), (¬(csdf_v_j = csdf_v_k1)) → ((csdf_in csdf_v_j csdf_v_n → csdf_in csdf_v_j csdf_v_m) ∧ (csdf_in csdf_v_j csdf_v_m → (csdf_in csdf_v_j csdf_v_n ∧ csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j))))

inductive alphabet where
  | Ev_PUT (a1 : Val)
  | HTau
deriving Inhabited

-- Internal only indexes the replicated internal choices below, via
-- Rep_int_choice_f; no process performs it, so it changes no trace and no
-- refusal. Its injections are of the form fun (x, y) => event.Internal [x, y].
inductive event where
  | Alphabet (a : alphabet)
  | Internal (vs : List Val)
deriving Inhabited

-- TODO(csdf): not formalised; this predicate is uninterpreted.
-- $_0 は古い
opaque csdf_atom__u24u__0_u20u_u306fu_u53e4u_u3044u : Val → Prop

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
-- 鍵
opaque csdf_type__u9375u : Val → Prop

-- TODO(csdf): not formalised; this predicate is uninterpreted.
-- 鍵 ⇸ 値
opaque csdf_type__u9375u_u20u_u21f8u_u20u_u5024u : Val → Prop

-- TODO(csdf): not formalised; this predicate is uninterpreted.
-- n
opaque csdf_type_n : Val → Prop

theorem csdf_lemma_1 : ∀ (csdf_v_m : Val) (csdf_v_k : Val), csdf_empty csdf_v_m → (¬csdf_in csdf_v_k csdf_v_m) :=
  fun _ k h => And.right h k

theorem csdf_lemma_2 : ∀ (csdf_v_n : Val) (csdf_v_m : Val) (csdf_v_k1 : Val), csdf_frame1 csdf_v_n csdf_v_m csdf_v_k1 → (∀ (csdf_v_j : Val), (¬(csdf_v_j = csdf_v_k1)) → ((csdf_in csdf_v_j csdf_v_n → csdf_in csdf_v_j csdf_v_m) ∧ (csdf_in csdf_v_j csdf_v_m → (csdf_in csdf_v_j csdf_v_n ∧ csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j)))) :=
  fun _ _ _ h => And.right (And.right h)

-- TODO(csdf): not formalised; this assumption is uninterpreted.
-- PUT は無限に起きない
opaque assume_fair_S : Prop

inductive PN where
  | S_s (csdf_v_m : Val) (csdf_v_memo : Val) -- s (m, memo)
  | I_a (csdf_v_n : Val) -- a (n)
deriving Inhabited

def procfun : PN → proc PN event
  | PN.S_s csdf_v_m csdf_v_memo =>
    proc.Ext_pre_choice {ev | ∃ (csdf_v_k : Val), csdf_type__u9375u csdf_v_k ∧ csdf_wf csdf_v_k ∧ (ev = event.Alphabet (alphabet.Ev_PUT csdf_v_k) ∧ (∃ (csdf_v_m_u27u : Val) (csdf_v_memo_u27u : Val), csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ csdf_wf csdf_v_memo_u27u ∧ ((¬csdf_in csdf_v_k csdf_v_m) ∧ csdf_frame1 csdf_v_m_u27u csdf_v_m csdf_v_k ∧ csdf_in csdf_v_k csdf_v_m_u27u ∧ csdf_v_memo_u27u = csdf_v_memo)))}
      (fun ev => Rep_int_choice_f (fun (csdf_v_m_u27u, csdf_v_memo_u27u) => event.Internal [csdf_v_m_u27u, csdf_v_memo_u27u]) {(csdf_v_m_u27u, csdf_v_memo_u27u) | ∃ (csdf_v_k : Val), csdf_type__u9375u csdf_v_k ∧ csdf_wf csdf_v_k ∧ (ev = event.Alphabet (alphabet.Ev_PUT csdf_v_k) ∧ (csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ csdf_wf csdf_v_memo_u27u ∧ ((¬csdf_in csdf_v_k csdf_v_m) ∧ csdf_frame1 csdf_v_m_u27u csdf_v_m csdf_v_k ∧ csdf_in csdf_v_k csdf_v_m_u27u ∧ csdf_v_memo_u27u = csdf_v_memo)))}
        (fun (csdf_v_m_u27u, csdf_v_memo_u27u) => proc.Proc_name (PN.S_s csdf_v_m_u27u csdf_v_memo_u27u)))
    [+]
    proc.Ext_pre_choice {ev | ev = event.Alphabet alphabet.HTau ∧ (∃ (csdf_v_m_u27u : Val) (csdf_v_memo_u27u : Val), csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ csdf_wf csdf_v_memo_u27u ∧ ((∃ (csdf_v_k : Val), csdf_type__u9375u csdf_v_k ∧ csdf_wf csdf_v_k ∧ (csdf_in csdf_v_k csdf_v_m ∧ csdf_atom__u24u__0_u20u_u306fu_u53e4u_u3044u csdf_v_k)) ∧ csdf_v_m_u27u = csdf_v_m ∧ csdf_v_memo_u27u = csdf_v_memo))}
      (fun ev => Rep_int_choice_f (fun (csdf_v_m_u27u, csdf_v_memo_u27u) => event.Internal [csdf_v_m_u27u, csdf_v_memo_u27u]) {(csdf_v_m_u27u, csdf_v_memo_u27u) | ev = event.Alphabet alphabet.HTau ∧ (csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ csdf_wf csdf_v_memo_u27u ∧ ((∃ (csdf_v_k : Val), csdf_type__u9375u csdf_v_k ∧ csdf_wf csdf_v_k ∧ (csdf_in csdf_v_k csdf_v_m ∧ csdf_atom__u24u__0_u20u_u306fu_u53e4u_u3044u csdf_v_k)) ∧ csdf_v_m_u27u = csdf_v_m ∧ csdf_v_memo_u27u = csdf_v_memo))}
        (fun (csdf_v_m_u27u, csdf_v_memo_u27u) => proc.Proc_name (PN.S_s csdf_v_m_u27u csdf_v_memo_u27u)))
  | PN.I_a csdf_v_n =>
    proc.Ext_pre_choice {ev | ev = event.Alphabet alphabet.HTau ∧ (∃ (csdf_v_n_u27u : Val), csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (csdf_atom__u24u__0_u20u_u3eu_u20u0 csdf_v_n ∧ csdf_atom__u24u__0_u20u_u3du_u20u_u24u__1_u20u_u2du_u20u1 csdf_v_n_u27u csdf_v_n))}
      (fun ev => Rep_int_choice_f (fun csdf_v_n_u27u => event.Internal [csdf_v_n_u27u]) {csdf_v_n_u27u | ev = event.Alphabet alphabet.HTau ∧ (csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (csdf_atom__u24u__0_u20u_u3eu_u20u0 csdf_v_n ∧ csdf_atom__u24u__0_u20u_u3du_u20u_u24u__1_u20u_u2du_u20u1 csdf_v_n_u27u csdf_v_n))}
        (fun csdf_v_n_u27u => proc.Proc_name (PN.I_a csdf_v_n_u27u)))

instance Set_procfun : HasPNfun PN event where
  PNfun := procfun

instance Set_FPmode : HasFPmode where
  FPmode := fpmode.CMSmode

def SpecProc : proc PN event :=
  proc.Hiding
    (Rep_int_choice_f (fun (csdf_v_m_u27u, csdf_v_memo_u27u) => event.Internal [csdf_v_m_u27u, csdf_v_memo_u27u]) {(csdf_v_m_u27u, csdf_v_memo_u27u) | csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ csdf_wf csdf_v_memo_u27u ∧ (csdf_empty csdf_v_m_u27u ∧ csdf_v_memo_u27u = (Val.ValInt 0))}
        (fun (csdf_v_m_u27u, csdf_v_memo_u27u) => proc.Proc_name (PN.S_s csdf_v_m_u27u csdf_v_memo_u27u)))
    {event.Alphabet alphabet.HTau}

def ImplProc : proc PN event :=
  proc.Hiding
    (Rep_int_choice_f (fun csdf_v_n_u27u => event.Internal [csdf_v_n_u27u]) {csdf_v_n_u27u | csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (csdf_atom__u24u__0_u20u_u3du_u20u10 csdf_v_n_u27u)}
        (fun csdf_v_n_u27u => proc.Proc_name (PN.I_a csdf_v_n_u27u)))
    {event.Alphabet alphabet.HTau}

inductive St_S where
  | St_S_s (csdf_v_m : Val) (csdf_v_memo : Val) -- s (m, memo)

def init_S (s' : St_S) : Prop :=
  ∃ (csdf_v_m_u27u : Val) (csdf_v_memo_u27u : Val), s' = .St_S_s csdf_v_m_u27u csdf_v_memo_u27u ∧ csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ csdf_wf csdf_v_memo_u27u ∧ (csdf_empty csdf_v_m_u27u ∧ csdf_v_memo_u27u = (Val.ValInt 0))

def step_S (s s' : St_S) : Prop :=
  (∃ (csdf_v_m : Val) (csdf_v_memo : Val) (csdf_v_m_u27u : Val) (csdf_v_memo_u27u : Val), s = .St_S_s csdf_v_m csdf_v_memo ∧ s' = .St_S_s csdf_v_m_u27u csdf_v_memo_u27u ∧ csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ csdf_wf csdf_v_memo_u27u ∧ (∃ (csdf_v_k : Val), csdf_type__u9375u csdf_v_k ∧ csdf_wf csdf_v_k ∧ ((¬csdf_in csdf_v_k csdf_v_m) ∧ csdf_frame1 csdf_v_m_u27u csdf_v_m csdf_v_k ∧ csdf_in csdf_v_k csdf_v_m_u27u ∧ csdf_v_memo_u27u = csdf_v_memo))) ∨ (∃ (csdf_v_m : Val) (csdf_v_memo : Val) (csdf_v_m_u27u : Val) (csdf_v_memo_u27u : Val), s = .St_S_s csdf_v_m csdf_v_memo ∧ s' = .St_S_s csdf_v_m_u27u csdf_v_memo_u27u ∧ csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ csdf_wf csdf_v_memo_u27u ∧ ((∃ (csdf_v_k : Val), csdf_type__u9375u csdf_v_k ∧ csdf_wf csdf_v_k ∧ (csdf_in csdf_v_k csdf_v_m ∧ csdf_atom__u24u__0_u20u_u306fu_u53e4u_u3044u csdf_v_k)) ∧ csdf_v_m_u27u = csdf_v_m ∧ csdf_v_memo_u27u = csdf_v_memo))

inductive Reachable_S : St_S → Prop where
  | base (s : St_S) : init_S s → Reachable_S s
  | step (s s' : St_S) : Reachable_S s → step_S s s' → Reachable_S s'

def tauStep_S (s s' : St_S) : Prop :=
  (∃ (csdf_v_m : Val) (csdf_v_memo : Val) (csdf_v_m_u27u : Val) (csdf_v_memo_u27u : Val), s = .St_S_s csdf_v_m csdf_v_memo ∧ s' = .St_S_s csdf_v_m_u27u csdf_v_memo_u27u ∧ csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ csdf_wf csdf_v_memo_u27u ∧ ((∃ (csdf_v_k : Val), csdf_type__u9375u csdf_v_k ∧ csdf_wf csdf_v_k ∧ (csdf_in csdf_v_k csdf_v_m ∧ csdf_atom__u24u__0_u20u_u306fu_u53e4u_u3044u csdf_v_k)) ∧ csdf_v_m_u27u = csdf_v_m ∧ csdf_v_memo_u27u = csdf_v_memo))

theorem livelock_free_S (h_assume_fair_S : assume_fair_S) :
    WellFounded (fun s' s => Reachable_S s ∧ tauStep_S s s') := by
  sorry

-- Spec admits an initial valuation, so it does not denote DIV, which diverges on
-- the empty trace and, as the Impl, would make the refinement vacuous. Stated
-- under no hypothesis: it must not rest on an assumption.
theorem initialisable_S : ∃ (csdf_v_m_u27u : Val) (csdf_v_memo_u27u : Val), csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u ∧ csdf_wf csdf_v_m_u27u ∧ csdf_wf csdf_v_memo_u27u ∧ (csdf_empty csdf_v_m_u27u ∧ csdf_v_memo_u27u = (Val.ValInt 0)) := by
  sorry

inductive St_I where
  | St_I_a (csdf_v_n : Val) -- a (n)

def init_I (s' : St_I) : Prop :=
  ∃ (csdf_v_n_u27u : Val), s' = .St_I_a csdf_v_n_u27u ∧ csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (csdf_atom__u24u__0_u20u_u3du_u20u10 csdf_v_n_u27u)

def step_I (s s' : St_I) : Prop :=
  (∃ (csdf_v_n : Val) (csdf_v_n_u27u : Val), s = .St_I_a csdf_v_n ∧ s' = .St_I_a csdf_v_n_u27u ∧ csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (csdf_atom__u24u__0_u20u_u3eu_u20u0 csdf_v_n ∧ csdf_atom__u24u__0_u20u_u3du_u20u_u24u__1_u20u_u2du_u20u1 csdf_v_n_u27u csdf_v_n))

inductive Reachable_I : St_I → Prop where
  | base (s : St_I) : init_I s → Reachable_I s
  | step (s s' : St_I) : Reachable_I s → step_I s s' → Reachable_I s'

def tauStep_I (s s' : St_I) : Prop :=
  (∃ (csdf_v_n : Val) (csdf_v_n_u27u : Val), s = .St_I_a csdf_v_n ∧ s' = .St_I_a csdf_v_n_u27u ∧ csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (csdf_atom__u24u__0_u20u_u3eu_u20u0 csdf_v_n ∧ csdf_atom__u24u__0_u20u_u3du_u20u_u24u__1_u20u_u2du_u20u1 csdf_v_n_u27u csdf_v_n))

theorem livelock_free_I :
    WellFounded (fun s' s => Reachable_I s ∧ tauStep_I s s') := by
  sorry

-- Impl admits an initial valuation, so it does not denote DIV, which diverges on
-- the empty trace and, as the Impl, would make the refinement vacuous. Stated
-- under no hypothesis: it must not rest on an assumption.
theorem initialisable_I : ∃ (csdf_v_n_u27u : Val), csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (csdf_atom__u24u__0_u20u_u3du_u20u10 csdf_v_n_u27u) := by
  sorry

-- lean-csp-prover has no FD model, so this is the standard reduction: for
-- divergence-free processes, FD refinement coincides with the F refinement.
-- Divergence of SpecProc/ImplProc arises from an infinite HTau run of the
-- underlying diagram or from a side that cannot start at all, which the
-- well-foundedness and initialisability obligations above rule out respectively.
-- Every stable failure of the Impl diagram is one of the Spec diagram: refF
-- P1 M1 M2 P2 unfolds to semFf P2 M2 <= semFf P1 M1, and it subsumes trace
-- inclusion.
theorem refines_f : refFfix SpecProc ImplProc := by
  sorry

end Refinement_Obligation

end
