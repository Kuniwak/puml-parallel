theory Refinement_Obligation
  imports CSP_F.CSP_F Csdf_Value
begin

datatype alphabet = Ev_inc val
  | Ev_show val
  | HTau

(* Internal only indexes the replicated internal choices below, via
   Rep_int_choice_f; no process performs it, so it changes no trace and no
   refusal. The injections into it are of the form \<lambda>(x, y). Internal [x, y],
   whose inj side condition is discharged by (simp add: inj_def). *)
datatype event = Alphabet alphabet
  | Internal "val list"

(* TODO(csdf): not formalised; this predicate is uninterpreted. *)
(* $_0 = 0 *)
consts csdf_atom__u24u__0_u20u_u3du_u20u0 :: "val \<Rightarrow> bool"

(* TODO(csdf): not formalised; this predicate is uninterpreted. *)
(* $_0 = $_1 + $_2 *)
consts csdf_atom__u24u__0_u20u_u3du_u20u_u24u__1_u20u_u2bu_u20u_u24u__2 :: "val \<Rightarrow> val \<Rightarrow> val \<Rightarrow> bool"

(* TODO(csdf): not formalised; this predicate is uninterpreted. *)
(* $_0 > 0 *)
consts csdf_atom__u24u__0_u20u_u3eu_u20u0 :: "val \<Rightarrow> bool"

(* TODO(csdf): not formalised; this predicate is uninterpreted. *)
(* k *)
consts csdf_type_k :: "val \<Rightarrow> bool"

(* TODO(csdf): not formalised; this predicate is uninterpreted. *)
(* n *)
consts csdf_type_n :: "val \<Rightarrow> bool"

datatype PN = S_s val (* s (n) *)
  | I_s val (* s (n) *)

primrec
  procfun :: "(PN, event) pnfun"
where
  "procfun (S_s csdf_v_n) =
     (? ev:{ev. \<exists>(csdf_v_k::val). csdf_type_k csdf_v_k \<and> csdf_wf csdf_v_k \<and> (ev = Alphabet (Ev_inc csdf_v_k) \<and> (\<exists>(csdf_v_n_u27u::val). csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (csdf_atom__u24u__0_u20u_u3eu_u20u0 csdf_v_k \<and> csdf_atom__u24u__0_u20u_u3du_u20u_u24u__1_u20u_u2bu_u20u_u24u__2 csdf_v_n_u27u csdf_v_n csdf_v_k)))} -> (!<(\<lambda>csdf_v_n_u27u. Internal [csdf_v_n_u27u])> csdf_v_n_u27u:{csdf_v_n_u27u. \<exists>(csdf_v_k::val). csdf_type_k csdf_v_k \<and> csdf_wf csdf_v_k \<and> (ev = Alphabet (Ev_inc csdf_v_k) \<and> (csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (csdf_atom__u24u__0_u20u_u3eu_u20u0 csdf_v_k \<and> csdf_atom__u24u__0_u20u_u3du_u20u_u24u__1_u20u_u2bu_u20u_u24u__2 csdf_v_n_u27u csdf_v_n csdf_v_k)))} .. $(S_s csdf_v_n_u27u)))
     [+]
     (? ev:{ev. ev = Alphabet (Ev_show csdf_v_n) \<and> (\<exists>(csdf_v_n_u27u::val). csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (csdf_v_n_u27u = csdf_v_n))} -> (!<(\<lambda>csdf_v_n_u27u. Internal [csdf_v_n_u27u])> csdf_v_n_u27u:{csdf_v_n_u27u. ev = Alphabet (Ev_show csdf_v_n) \<and> (csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (csdf_v_n_u27u = csdf_v_n))} .. $(S_s csdf_v_n_u27u)))
     [+]
     (? ev:{ev. ev = Alphabet HTau \<and> (\<exists>(csdf_v_n_u27u::val). csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (\<exists>(csdf_v_m::val). csdf_type_n csdf_v_m \<and> csdf_wf csdf_v_m \<and> (csdf_v_n_u27u = csdf_v_m)))} -> (!<(\<lambda>csdf_v_n_u27u. Internal [csdf_v_n_u27u])> csdf_v_n_u27u:{csdf_v_n_u27u. ev = Alphabet HTau \<and> (csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (\<exists>(csdf_v_m::val). csdf_type_n csdf_v_m \<and> csdf_wf csdf_v_m \<and> (csdf_v_n_u27u = csdf_v_m)))} .. $(S_s csdf_v_n_u27u)))"
| "procfun (I_s csdf_v_n) =
     (? ev:{ev. \<exists>(csdf_v_k::val). csdf_type_k csdf_v_k \<and> csdf_wf csdf_v_k \<and> (ev = Alphabet (Ev_inc csdf_v_k) \<and> (\<exists>(csdf_v_n_u27u::val). csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (csdf_atom__u24u__0_u20u_u3eu_u20u0 csdf_v_k \<and> csdf_atom__u24u__0_u20u_u3du_u20u_u24u__1_u20u_u2bu_u20u_u24u__2 csdf_v_n_u27u csdf_v_n csdf_v_k)))} -> (!<(\<lambda>csdf_v_n_u27u. Internal [csdf_v_n_u27u])> csdf_v_n_u27u:{csdf_v_n_u27u. \<exists>(csdf_v_k::val). csdf_type_k csdf_v_k \<and> csdf_wf csdf_v_k \<and> (ev = Alphabet (Ev_inc csdf_v_k) \<and> (csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (csdf_atom__u24u__0_u20u_u3eu_u20u0 csdf_v_k \<and> csdf_atom__u24u__0_u20u_u3du_u20u_u24u__1_u20u_u2bu_u20u_u24u__2 csdf_v_n_u27u csdf_v_n csdf_v_k)))} .. $(I_s csdf_v_n_u27u)))
     [+]
     (? ev:{ev. ev = Alphabet (Ev_show csdf_v_n) \<and> (\<exists>(csdf_v_n_u27u::val). csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (csdf_v_n_u27u = csdf_v_n))} -> (!<(\<lambda>csdf_v_n_u27u. Internal [csdf_v_n_u27u])> csdf_v_n_u27u:{csdf_v_n_u27u. ev = Alphabet (Ev_show csdf_v_n) \<and> (csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (csdf_v_n_u27u = csdf_v_n))} .. $(I_s csdf_v_n_u27u)))
     [+]
     (? ev:{ev. ev = Alphabet HTau \<and> (\<exists>(csdf_v_n_u27u::val). csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (\<exists>(csdf_v_m::val). csdf_type_n csdf_v_m \<and> csdf_wf csdf_v_m \<and> (csdf_v_n_u27u = csdf_v_m)))} -> (!<(\<lambda>csdf_v_n_u27u. Internal [csdf_v_n_u27u])> csdf_v_n_u27u:{csdf_v_n_u27u. ev = Alphabet HTau \<and> (csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (\<exists>(csdf_v_m::val). csdf_type_n csdf_v_m \<and> csdf_wf csdf_v_m \<and> (csdf_v_n_u27u = csdf_v_m)))} .. $(I_s csdf_v_n_u27u)))"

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
  where "SpecProc \<equiv> (!<(\<lambda>csdf_v_n_u27u. Internal [csdf_v_n_u27u])> csdf_v_n_u27u:{csdf_v_n_u27u. csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (csdf_atom__u24u__0_u20u_u3du_u20u0 csdf_v_n_u27u)} .. $(S_s csdf_v_n_u27u)) -- {Alphabet HTau}"

definition ImplProc :: "(PN, event) proc"
  where "ImplProc \<equiv> (!<(\<lambda>csdf_v_n_u27u. Internal [csdf_v_n_u27u])> csdf_v_n_u27u:{csdf_v_n_u27u. csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (csdf_atom__u24u__0_u20u_u3du_u20u0 csdf_v_n_u27u)} .. $(I_s csdf_v_n_u27u)) -- {Alphabet HTau}"

(* Spec admits an initial valuation, so it does not denote DIV, which
   diverges on the empty trace and, as the Impl, would make the refinement
   vacuous. Stated under no hypothesis: it must not rest on an assumption. *)
theorem initialisable_S: "\<exists>(csdf_v_n_u27u::val). csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (csdf_atom__u24u__0_u20u_u3du_u20u0 csdf_v_n_u27u)"
  oops

(* Impl admits an initial valuation, so it does not denote DIV, which
   diverges on the empty trace and, as the Impl, would make the refinement
   vacuous. Stated under no hypothesis: it must not rest on an assumption. *)
theorem initialisable_I: "\<exists>(csdf_v_n_u27u::val). csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (csdf_atom__u24u__0_u20u_u3du_u20u0 csdf_v_n_u27u)"
  oops

(* Every stable failure of the Impl diagram is one of the Spec diagram: in
   CSP-Prover P <=F Q unfolds to failures Q <= failures P, and <=F subsumes
   trace inclusion. *)
theorem refines_f: "SpecProc <=F ImplProc"
  oops

end
