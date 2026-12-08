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
  | Ev_inc (a1 : Val)
  | Ev_show (a1 : Val)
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
-- $_0 = 0
opaque csdf_atom__u24u__0_u20u_u3du_u20u0 : Val → Prop

-- TODO(csdf): not formalised; this predicate is uninterpreted.
-- $_0 = $_1 + $_2
opaque csdf_atom__u24u__0_u20u_u3du_u20u_u24u__1_u20u_u2bu_u20u_u24u__2 : Val → Val → Val → Prop

-- TODO(csdf): not formalised; this predicate is uninterpreted.
-- $_0 > 0
opaque csdf_atom__u24u__0_u20u_u3eu_u20u0 : Val → Prop

-- TODO(csdf): not formalised; this predicate is uninterpreted.
-- k
opaque csdf_type_k : Val → Prop

-- TODO(csdf): not formalised; this predicate is uninterpreted.
-- n
opaque csdf_type_n : Val → Prop

inductive PN where
  | S_s (csdf_v_n : Val) -- s (n)
  | I_s (csdf_v_n : Val) -- s (n)
deriving Inhabited

def procfun : PN → proc PN event
  | PN.S_s csdf_v_n =>
    proc.Ext_pre_choice {ev | ∃ (csdf_v_k : Val), csdf_type_k csdf_v_k ∧ csdf_wf csdf_v_k ∧ (ev = event.Alphabet (alphabet.Ev_inc csdf_v_k) ∧ (∃ (csdf_v_n_u27u : Val), csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (csdf_atom__u24u__0_u20u_u3eu_u20u0 csdf_v_k ∧ csdf_atom__u24u__0_u20u_u3du_u20u_u24u__1_u20u_u2bu_u20u_u24u__2 csdf_v_n_u27u csdf_v_n csdf_v_k)))}
      (fun ev => Rep_int_choice_f (fun csdf_v_n_u27u => event.Internal [csdf_v_n_u27u]) {csdf_v_n_u27u | ∃ (csdf_v_k : Val), csdf_type_k csdf_v_k ∧ csdf_wf csdf_v_k ∧ (ev = event.Alphabet (alphabet.Ev_inc csdf_v_k) ∧ (csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (csdf_atom__u24u__0_u20u_u3eu_u20u0 csdf_v_k ∧ csdf_atom__u24u__0_u20u_u3du_u20u_u24u__1_u20u_u2bu_u20u_u24u__2 csdf_v_n_u27u csdf_v_n csdf_v_k)))}
        (fun csdf_v_n_u27u => proc.Proc_name (PN.S_s csdf_v_n_u27u)))
    [+]
    proc.Ext_pre_choice {ev | ev = event.Alphabet (alphabet.Ev_show csdf_v_n) ∧ (∃ (csdf_v_n_u27u : Val), csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (csdf_v_n_u27u = csdf_v_n))}
      (fun ev => Rep_int_choice_f (fun csdf_v_n_u27u => event.Internal [csdf_v_n_u27u]) {csdf_v_n_u27u | ev = event.Alphabet (alphabet.Ev_show csdf_v_n) ∧ (csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (csdf_v_n_u27u = csdf_v_n))}
        (fun csdf_v_n_u27u => proc.Proc_name (PN.S_s csdf_v_n_u27u)))
    [+]
    proc.Ext_pre_choice {ev | ev = event.Alphabet alphabet.HTau ∧ (∃ (csdf_v_n_u27u : Val), csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (∃ (csdf_v_m : Val), csdf_type_n csdf_v_m ∧ csdf_wf csdf_v_m ∧ (csdf_v_n_u27u = csdf_v_m)))}
      (fun ev => Rep_int_choice_f (fun csdf_v_n_u27u => event.Internal [csdf_v_n_u27u]) {csdf_v_n_u27u | ev = event.Alphabet alphabet.HTau ∧ (csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (∃ (csdf_v_m : Val), csdf_type_n csdf_v_m ∧ csdf_wf csdf_v_m ∧ (csdf_v_n_u27u = csdf_v_m)))}
        (fun csdf_v_n_u27u => proc.Proc_name (PN.S_s csdf_v_n_u27u)))
  | PN.I_s csdf_v_n =>
    proc.Ext_pre_choice {ev | ∃ (csdf_v_k : Val), csdf_type_k csdf_v_k ∧ csdf_wf csdf_v_k ∧ (ev = event.Alphabet (alphabet.Ev_inc csdf_v_k) ∧ (∃ (csdf_v_n_u27u : Val), csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (csdf_atom__u24u__0_u20u_u3eu_u20u0 csdf_v_k ∧ csdf_atom__u24u__0_u20u_u3du_u20u_u24u__1_u20u_u2bu_u20u_u24u__2 csdf_v_n_u27u csdf_v_n csdf_v_k)))}
      (fun ev => Rep_int_choice_f (fun csdf_v_n_u27u => event.Internal [csdf_v_n_u27u]) {csdf_v_n_u27u | ∃ (csdf_v_k : Val), csdf_type_k csdf_v_k ∧ csdf_wf csdf_v_k ∧ (ev = event.Alphabet (alphabet.Ev_inc csdf_v_k) ∧ (csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (csdf_atom__u24u__0_u20u_u3eu_u20u0 csdf_v_k ∧ csdf_atom__u24u__0_u20u_u3du_u20u_u24u__1_u20u_u2bu_u20u_u24u__2 csdf_v_n_u27u csdf_v_n csdf_v_k)))}
        (fun csdf_v_n_u27u => proc.Proc_name (PN.I_s csdf_v_n_u27u)))
    [+]
    proc.Ext_pre_choice {ev | ev = event.Alphabet (alphabet.Ev_show csdf_v_n) ∧ (∃ (csdf_v_n_u27u : Val), csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (csdf_v_n_u27u = csdf_v_n))}
      (fun ev => Rep_int_choice_f (fun csdf_v_n_u27u => event.Internal [csdf_v_n_u27u]) {csdf_v_n_u27u | ev = event.Alphabet (alphabet.Ev_show csdf_v_n) ∧ (csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (csdf_v_n_u27u = csdf_v_n))}
        (fun csdf_v_n_u27u => proc.Proc_name (PN.I_s csdf_v_n_u27u)))
    [+]
    proc.Ext_pre_choice {ev | ev = event.Alphabet alphabet.HTau ∧ (∃ (csdf_v_n_u27u : Val), csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (∃ (csdf_v_m : Val), csdf_type_n csdf_v_m ∧ csdf_wf csdf_v_m ∧ (csdf_v_n_u27u = csdf_v_m)))}
      (fun ev => Rep_int_choice_f (fun csdf_v_n_u27u => event.Internal [csdf_v_n_u27u]) {csdf_v_n_u27u | ev = event.Alphabet alphabet.HTau ∧ (csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (∃ (csdf_v_m : Val), csdf_type_n csdf_v_m ∧ csdf_wf csdf_v_m ∧ (csdf_v_n_u27u = csdf_v_m)))}
        (fun csdf_v_n_u27u => proc.Proc_name (PN.I_s csdf_v_n_u27u)))

instance Set_procfun : HasPNfun PN event where
  PNfun := procfun

instance Set_FPmode : HasFPmode where
  FPmode := fpmode.CMSmode

def SpecProc : proc PN event :=
  proc.Hiding
    (Rep_int_choice_f (fun csdf_v_n_u27u => event.Internal [csdf_v_n_u27u]) {csdf_v_n_u27u | csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (csdf_atom__u24u__0_u20u_u3du_u20u0 csdf_v_n_u27u)}
        (fun csdf_v_n_u27u => proc.Proc_name (PN.S_s csdf_v_n_u27u)))
    {event.Alphabet alphabet.HTau}

def ImplProc : proc PN event :=
  proc.Hiding
    (Rep_int_choice_f (fun csdf_v_n_u27u => event.Internal [csdf_v_n_u27u]) {csdf_v_n_u27u | csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (csdf_atom__u24u__0_u20u_u3du_u20u0 csdf_v_n_u27u)}
        (fun csdf_v_n_u27u => proc.Proc_name (PN.I_s csdf_v_n_u27u)))
    {event.Alphabet alphabet.HTau}

-- Spec admits an initial valuation, so it does not denote DIV, which diverges on
-- the empty trace and, as the Impl, would make the refinement vacuous. Stated
-- under no hypothesis: it must not rest on an assumption.
theorem initialisable_S : ∃ (csdf_v_n_u27u : Val), csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (csdf_atom__u24u__0_u20u_u3du_u20u0 csdf_v_n_u27u) := by
  sorry

-- Impl admits an initial valuation, so it does not denote DIV, which diverges on
-- the empty trace and, as the Impl, would make the refinement vacuous. Stated
-- under no hypothesis: it must not rest on an assumption.
theorem initialisable_I : ∃ (csdf_v_n_u27u : Val), csdf_type_n csdf_v_n_u27u ∧ csdf_wf csdf_v_n_u27u ∧ (csdf_atom__u24u__0_u20u_u3du_u20u0 csdf_v_n_u27u) := by
  sorry

-- Every stable failure of the Impl diagram is one of the Spec diagram: refF
-- P1 M1 M2 P2 unfolds to semFf P2 M2 <= semFf P1 M1, and it subsumes trace
-- inclusion.
theorem refines_f : refFfix SpecProc ImplProc := by
  sorry

end Refinement_Obligation

end
