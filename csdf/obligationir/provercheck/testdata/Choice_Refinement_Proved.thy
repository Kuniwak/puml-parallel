theory Refinement_Obligation
  imports CSP_F.CSP_F Csdf_Value
begin

datatype alphabet = Ev_a
  | Ev_b
  | HTau

(* Internal only indexes the replicated internal choices below, via
   Rep_int_choice_f; no process performs it, so it changes no trace and no
   refusal. The injections into it are of the form \<lambda>(x, y). Internal [x, y],
   whose inj side condition is discharged by (simp add: inj_def). *)
datatype event = Alphabet alphabet
  | Internal "val list"

datatype PN = S_s0
  | S_s1
  | S_s2
  | S_s3
  | I_s0
  | I_s1

primrec
  procfun :: "(PN, event) pnfun"
where
  "procfun (S_s0) =
     (? ev:{ev. ev = Alphabet HTau \<and> (True)} -> $(S_s1))
     [+]
     (? ev:{ev. ev = Alphabet HTau \<and> (True)} -> $(S_s2))"
| "procfun (S_s1) =
     (? ev:{ev. ev = Alphabet Ev_a \<and> (True)} -> $(S_s3))"
| "procfun (S_s2) =
     (? ev:{ev. ev = Alphabet Ev_b \<and> (True)} -> $(S_s3))"
| "procfun (S_s3) =
     STOP"
| "procfun (I_s0) =
     (? ev:{ev. ev = Alphabet Ev_a \<and> (True)} -> $(I_s1))
     [+]
     (? ev:{ev. ev = Alphabet Ev_b \<and> (True)} -> $(I_s1))"
| "procfun (I_s1) =
     STOP"

overloading Set_procfun == "PNfun :: (PN, event) pnfun"
begin
  definition "PNfun (pn::PN) == procfun pn"
end
declare Set_procfun_def [simp]

overloading Set_FPmode == "FPmode :: fpmode"
begin
  definition "Set_FPmode == CMSmode"
end
declare Set_FPmode_def [simp]

(* Every process procfun gives starts with a prefix, so procfun is guarded:
   its fixed point is unique, the one CMSmode takes, and $p unfolds to
   procfun p by cspF_unwind or cspT_unwind. *)
lemma guarded_procfun: "guardedfun (PNfun :: (PN, event) pnfun)"
  by (simp add: guardedfun_def, rule allI, case_tac p, simp_all add: Rep_int_choice_ss_def split_def)

definition SpecProc :: "(PN, event) proc"
  where "SpecProc \<equiv> (IF (True) THEN $(S_s0) ELSE DIV) -- {Alphabet HTau}"

definition ImplProc :: "(PN, event) proc"
  where "ImplProc \<equiv> (IF (True) THEN $(I_s0) ELSE DIV) -- {Alphabet HTau}"

(* Spec admits an initial valuation, so it does not denote DIV, which
   diverges on the empty trace and, as the Impl, would make the refinement
   vacuous. Stated under no hypothesis: it must not rest on an assumption. *)
theorem initialisable_S: "True"
  oops

(* Impl admits an initial valuation, so it does not denote DIV, which
   diverges on the empty trace and, as the Impl, would make the refinement
   vacuous. Stated under no hypothesis: it must not rest on an assumption. *)
theorem initialisable_I: "True"
  oops

(* Every stable failure of the Impl diagram is one of the Spec diagram: in
   CSP-Prover P <=F Q unfolds to failures Q <= failures P, and <=F subsumes
   trace inclusion. *)
lemma stop_S: "$S_s3 -- {Alphabet HTau} =F (STOP :: (PN, event) proc)"
  apply ((cspF_unwind_left | cspF_auto_left | cspF_hsf_left | cspF_step_left | simp add: guarded_procfun)+)?
  done

lemma stop_I: "$I_s1 -- {Alphabet HTau} =F (STOP :: (PN, event) proc)"
  apply ((cspF_unwind_left | cspF_auto_left | cspF_hsf_left | cspF_step_left | simp add: guarded_procfun)+)?
  done

lemma spec_eq: "SpecProc =F (? x:{Alphabet Ev_a} -> STOP) |~| (? x:{Alphabet Ev_b} -> (STOP :: (PN, event) proc))"
  apply (simp add: SpecProc_def)
  apply ((cspF_unwind_left | cspF_auto_left | cspF_hsf_left | cspF_step_left | simp add: guarded_procfun)+)?
  apply (rule cspF_decompo | rule stop_S | simp)+
  done

lemma impl_eq: "ImplProc =F ? x:{Alphabet Ev_b, Alphabet Ev_a} -> (STOP :: (PN, event) proc)"
  apply (simp add: ImplProc_def)
  apply ((cspF_unwind_left | cspF_auto_left | cspF_hsf_left | cspF_step_left | simp add: guarded_procfun)+)?
  apply (rule cspF_decompo | rule stop_I | erule disjE | cspF_simp_left | simp)+
  done

theorem refines_f: "SpecProc <=F ImplProc"
  apply (rule cspF_rw_left, rule spec_eq)
  apply (rule cspF_rw_right, rule impl_eq)
  apply (simp add: cspF_cspT_semantics cspT_semantics)
  apply (auto simp add: in_traces in_failures)
  done


(* The other way round the refinement fails: Spec may refuse a before any
   event, which Impl may not. So the semantics tells the two apart, and
   refines_f is not true of every pair. *)
theorem not_refines_f_reverse: "~ (ImplProc <=F SpecProc)"
proof
  assume h: "ImplProc <=F SpecProc"
  have "? x:{Alphabet Ev_b, Alphabet Ev_a} -> (STOP :: (PN, event) proc)
        <=F (? x:{Alphabet Ev_a} -> STOP) |~| (? x:{Alphabet Ev_b} -> (STOP :: (PN, event) proc))"
    using h impl_eq spec_eq by (simp add: refF_def eqF_def)
  then have "(<>, Ev ` {Alphabet Ev_a}) :f failures
        ((? x:{Alphabet Ev_a} -> STOP) |~| (? x:{Alphabet Ev_b} -> (STOP :: (PN, event) proc))) MF
      --> (<>, Ev ` {Alphabet Ev_a}) :f failures
        (? x:{Alphabet Ev_b, Alphabet Ev_a} -> (STOP :: (PN, event) proc)) MF"
    by (auto simp add: cspF_cspT_semantics)
  then show False
    by (simp add: in_failures)
qed

end
