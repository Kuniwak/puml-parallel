theory Refinement_Obligation
  imports CSP_F.CSP_F Csdf_Value
begin

definition csdf_empty :: "val \<Rightarrow> bool"
  where "csdf_empty csdf_v_m \<equiv> csdf_is_map csdf_v_m \<and> (\<forall>(csdf_v_k::val). \<not> csdf_in csdf_v_k csdf_v_m)"

definition csdf_frame1 :: "val \<Rightarrow> val \<Rightarrow> val \<Rightarrow> bool"
  where "csdf_frame1 csdf_v_n csdf_v_m csdf_v_k1 \<equiv> csdf_is_map csdf_v_n \<and> csdf_is_map csdf_v_m \<and> (\<forall>(csdf_v_j::val). (\<not> (csdf_v_j = csdf_v_k1)) \<longrightarrow> ((csdf_in csdf_v_j csdf_v_n \<longrightarrow> csdf_in csdf_v_j csdf_v_m) \<and> (csdf_in csdf_v_j csdf_v_m \<longrightarrow> (csdf_in csdf_v_j csdf_v_n \<and> csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j))))"

datatype alphabet = Ev_PUT val
  | HTau

(* Internal only indexes the replicated internal choices below, via
   Rep_int_choice_f; no process performs it, so it changes no trace and no
   refusal. The injections into it are of the form \<lambda>(x, y). Internal [x, y],
   whose inj side condition is discharged by (simp add: inj_def). *)
datatype event = Alphabet alphabet
  | Internal "val list"

(* TODO(csdf): not formalised; this predicate is uninterpreted. *)
(* $_0 は古い *)
consts csdf_atom__u24u__0_u20u_u306fu_u53e4u_u3044u :: "val \<Rightarrow> bool"

(* TODO(csdf): not formalised; this predicate is uninterpreted. *)
(* $_0 = 10 *)
consts csdf_atom__u24u__0_u20u_u3du_u20u10 :: "val \<Rightarrow> bool"

(* TODO(csdf): not formalised; this predicate is uninterpreted. *)
(* $_0 = $_1 - 1 *)
consts csdf_atom__u24u__0_u20u_u3du_u20u_u24u__1_u20u_u2du_u20u1 :: "val \<Rightarrow> val \<Rightarrow> bool"

(* TODO(csdf): not formalised; this predicate is uninterpreted. *)
(* $_0 > 0 *)
consts csdf_atom__u24u__0_u20u_u3eu_u20u0 :: "val \<Rightarrow> bool"

(* TODO(csdf): not formalised; this predicate is uninterpreted. *)
(* 鍵 *)
consts csdf_type__u9375u :: "val \<Rightarrow> bool"

(* TODO(csdf): not formalised; this predicate is uninterpreted. *)
(* 鍵 ⇸ 値 *)
consts csdf_type__u9375u_u20u_u21f8u_u20u_u5024u :: "val \<Rightarrow> bool"

(* TODO(csdf): not formalised; this predicate is uninterpreted. *)
(* n *)
consts csdf_type_n :: "val \<Rightarrow> bool"

lemma csdf_lemma_1: "\<forall>(csdf_v_m::val) (csdf_v_k::val). csdf_empty csdf_v_m \<longrightarrow> (\<not> csdf_in csdf_v_k csdf_v_m)"
  by (auto simp: csdf_empty_def csdf_frame1_def split: val.splits)

lemma csdf_lemma_2: "\<forall>(csdf_v_n::val) (csdf_v_m::val) (csdf_v_k1::val). csdf_frame1 csdf_v_n csdf_v_m csdf_v_k1 \<longrightarrow> (\<forall>(csdf_v_j::val). (\<not> (csdf_v_j = csdf_v_k1)) \<longrightarrow> ((csdf_in csdf_v_j csdf_v_n \<longrightarrow> csdf_in csdf_v_j csdf_v_m) \<and> (csdf_in csdf_v_j csdf_v_m \<longrightarrow> (csdf_in csdf_v_j csdf_v_n \<and> csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j))))"
  by (auto simp: csdf_empty_def csdf_frame1_def split: val.splits)

(* TODO(csdf): not formalised; this assumption is uninterpreted. *)
(* PUT は無限に起きない *)
consts assume_fair_S :: "bool"

datatype PN = S_s val val (* s (m, memo) *)
  | I_a val (* a (n) *)

primrec
  procfun :: "(PN, event) pnfun"
where
  "procfun (S_s csdf_v_m csdf_v_memo) =
     (? ev:{ev. \<exists>(csdf_v_k::val). csdf_type__u9375u csdf_v_k \<and> csdf_wf csdf_v_k \<and> (ev = Alphabet (Ev_PUT csdf_v_k) \<and> (\<exists>(csdf_v_m_u27u::val) (csdf_v_memo_u27u::val). csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> csdf_wf csdf_v_memo_u27u \<and> ((\<not> csdf_in csdf_v_k csdf_v_m) \<and> csdf_frame1 csdf_v_m_u27u csdf_v_m csdf_v_k \<and> csdf_in csdf_v_k csdf_v_m_u27u \<and> csdf_v_memo_u27u = csdf_v_memo)))} -> (!<(\<lambda>(csdf_v_m_u27u, csdf_v_memo_u27u). Internal [csdf_v_m_u27u, csdf_v_memo_u27u])> (csdf_v_m_u27u, csdf_v_memo_u27u):{(csdf_v_m_u27u, csdf_v_memo_u27u). \<exists>(csdf_v_k::val). csdf_type__u9375u csdf_v_k \<and> csdf_wf csdf_v_k \<and> (ev = Alphabet (Ev_PUT csdf_v_k) \<and> (csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> csdf_wf csdf_v_memo_u27u \<and> ((\<not> csdf_in csdf_v_k csdf_v_m) \<and> csdf_frame1 csdf_v_m_u27u csdf_v_m csdf_v_k \<and> csdf_in csdf_v_k csdf_v_m_u27u \<and> csdf_v_memo_u27u = csdf_v_memo)))} .. $(S_s csdf_v_m_u27u csdf_v_memo_u27u)))
     [+]
     (? ev:{ev. ev = Alphabet HTau \<and> (\<exists>(csdf_v_m_u27u::val) (csdf_v_memo_u27u::val). csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> csdf_wf csdf_v_memo_u27u \<and> ((\<exists>(csdf_v_k::val). csdf_type__u9375u csdf_v_k \<and> csdf_wf csdf_v_k \<and> (csdf_in csdf_v_k csdf_v_m \<and> csdf_atom__u24u__0_u20u_u306fu_u53e4u_u3044u csdf_v_k)) \<and> csdf_v_m_u27u = csdf_v_m \<and> csdf_v_memo_u27u = csdf_v_memo))} -> (!<(\<lambda>(csdf_v_m_u27u, csdf_v_memo_u27u). Internal [csdf_v_m_u27u, csdf_v_memo_u27u])> (csdf_v_m_u27u, csdf_v_memo_u27u):{(csdf_v_m_u27u, csdf_v_memo_u27u). ev = Alphabet HTau \<and> (csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> csdf_wf csdf_v_memo_u27u \<and> ((\<exists>(csdf_v_k::val). csdf_type__u9375u csdf_v_k \<and> csdf_wf csdf_v_k \<and> (csdf_in csdf_v_k csdf_v_m \<and> csdf_atom__u24u__0_u20u_u306fu_u53e4u_u3044u csdf_v_k)) \<and> csdf_v_m_u27u = csdf_v_m \<and> csdf_v_memo_u27u = csdf_v_memo))} .. $(S_s csdf_v_m_u27u csdf_v_memo_u27u)))"
| "procfun (I_a csdf_v_n) =
     (? ev:{ev. ev = Alphabet HTau \<and> (\<exists>(csdf_v_n_u27u::val). csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (csdf_atom__u24u__0_u20u_u3eu_u20u0 csdf_v_n \<and> csdf_atom__u24u__0_u20u_u3du_u20u_u24u__1_u20u_u2du_u20u1 csdf_v_n_u27u csdf_v_n))} -> (!<(\<lambda>csdf_v_n_u27u. Internal [csdf_v_n_u27u])> csdf_v_n_u27u:{csdf_v_n_u27u. ev = Alphabet HTau \<and> (csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (csdf_atom__u24u__0_u20u_u3eu_u20u0 csdf_v_n \<and> csdf_atom__u24u__0_u20u_u3du_u20u_u24u__1_u20u_u2du_u20u1 csdf_v_n_u27u csdf_v_n))} .. $(I_a csdf_v_n_u27u)))"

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
  where "SpecProc \<equiv> (!<(\<lambda>(csdf_v_m_u27u, csdf_v_memo_u27u). Internal [csdf_v_m_u27u, csdf_v_memo_u27u])> (csdf_v_m_u27u, csdf_v_memo_u27u):{(csdf_v_m_u27u, csdf_v_memo_u27u). csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> csdf_wf csdf_v_memo_u27u \<and> (csdf_empty csdf_v_m_u27u \<and> csdf_v_memo_u27u = (ValInt 0))} .. $(S_s csdf_v_m_u27u csdf_v_memo_u27u)) -- {Alphabet HTau}"

definition ImplProc :: "(PN, event) proc"
  where "ImplProc \<equiv> (!<(\<lambda>csdf_v_n_u27u. Internal [csdf_v_n_u27u])> csdf_v_n_u27u:{csdf_v_n_u27u. csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (csdf_atom__u24u__0_u20u_u3du_u20u10 csdf_v_n_u27u)} .. $(I_a csdf_v_n_u27u)) -- {Alphabet HTau}"

datatype st_S = St_S_s val val (* s (m, memo) *)

definition init_S :: "st_S \<Rightarrow> bool"
  where "init_S s' \<equiv> \<exists>(csdf_v_m_u27u::val) (csdf_v_memo_u27u::val). s' = St_S_s csdf_v_m_u27u csdf_v_memo_u27u \<and> csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> csdf_wf csdf_v_memo_u27u \<and> (csdf_empty csdf_v_m_u27u \<and> csdf_v_memo_u27u = (ValInt 0))"

definition step_S :: "st_S \<Rightarrow> st_S \<Rightarrow> bool"
  where "step_S s s' \<equiv> (\<exists>(csdf_v_m::val) (csdf_v_memo::val) (csdf_v_m_u27u::val) (csdf_v_memo_u27u::val). s = St_S_s csdf_v_m csdf_v_memo \<and> s' = St_S_s csdf_v_m_u27u csdf_v_memo_u27u \<and> csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> csdf_wf csdf_v_memo_u27u \<and> (\<exists>(csdf_v_k::val). csdf_type__u9375u csdf_v_k \<and> csdf_wf csdf_v_k \<and> ((\<not> csdf_in csdf_v_k csdf_v_m) \<and> csdf_frame1 csdf_v_m_u27u csdf_v_m csdf_v_k \<and> csdf_in csdf_v_k csdf_v_m_u27u \<and> csdf_v_memo_u27u = csdf_v_memo))) \<or> (\<exists>(csdf_v_m::val) (csdf_v_memo::val) (csdf_v_m_u27u::val) (csdf_v_memo_u27u::val). s = St_S_s csdf_v_m csdf_v_memo \<and> s' = St_S_s csdf_v_m_u27u csdf_v_memo_u27u \<and> csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> csdf_wf csdf_v_memo_u27u \<and> ((\<exists>(csdf_v_k::val). csdf_type__u9375u csdf_v_k \<and> csdf_wf csdf_v_k \<and> (csdf_in csdf_v_k csdf_v_m \<and> csdf_atom__u24u__0_u20u_u306fu_u53e4u_u3044u csdf_v_k)) \<and> csdf_v_m_u27u = csdf_v_m \<and> csdf_v_memo_u27u = csdf_v_memo))"

inductive reachable_S :: "st_S \<Rightarrow> bool"
  where base: "init_S s \<Longrightarrow> reachable_S s"
  | step: "reachable_S s \<Longrightarrow> step_S s s' \<Longrightarrow> reachable_S s'"

definition tau_step_S :: "st_S \<Rightarrow> st_S \<Rightarrow> bool"
  where "tau_step_S s s' \<equiv> (\<exists>(csdf_v_m::val) (csdf_v_memo::val) (csdf_v_m_u27u::val) (csdf_v_memo_u27u::val). s = St_S_s csdf_v_m csdf_v_memo \<and> s' = St_S_s csdf_v_m_u27u csdf_v_memo_u27u \<and> csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> csdf_wf csdf_v_memo_u27u \<and> ((\<exists>(csdf_v_k::val). csdf_type__u9375u csdf_v_k \<and> csdf_wf csdf_v_k \<and> (csdf_in csdf_v_k csdf_v_m \<and> csdf_atom__u24u__0_u20u_u306fu_u53e4u_u3044u csdf_v_k)) \<and> csdf_v_m_u27u = csdf_v_m \<and> csdf_v_memo_u27u = csdf_v_memo))"

theorem livelock_free_S:
  assumes "assume_fair_S"
  shows "wf_on {s. reachable_S s} {(s', s). tau_step_S s s'}"
  oops

(* Spec admits an initial valuation, so it does not denote DIV, which
   diverges on the empty trace and, as the Impl, would make the refinement
   vacuous. Stated under no hypothesis: it must not rest on an assumption. *)
theorem initialisable_S: "\<exists>(csdf_v_m_u27u::val) (csdf_v_memo_u27u::val). csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> csdf_wf csdf_v_memo_u27u \<and> (csdf_empty csdf_v_m_u27u \<and> csdf_v_memo_u27u = (ValInt 0))"
  oops

datatype st_I = St_I_a val (* a (n) *)

definition init_I :: "st_I \<Rightarrow> bool"
  where "init_I s' \<equiv> \<exists>(csdf_v_n_u27u::val). s' = St_I_a csdf_v_n_u27u \<and> csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (csdf_atom__u24u__0_u20u_u3du_u20u10 csdf_v_n_u27u)"

definition step_I :: "st_I \<Rightarrow> st_I \<Rightarrow> bool"
  where "step_I s s' \<equiv> (\<exists>(csdf_v_n::val) (csdf_v_n_u27u::val). s = St_I_a csdf_v_n \<and> s' = St_I_a csdf_v_n_u27u \<and> csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (csdf_atom__u24u__0_u20u_u3eu_u20u0 csdf_v_n \<and> csdf_atom__u24u__0_u20u_u3du_u20u_u24u__1_u20u_u2du_u20u1 csdf_v_n_u27u csdf_v_n))"

inductive reachable_I :: "st_I \<Rightarrow> bool"
  where base: "init_I s \<Longrightarrow> reachable_I s"
  | step: "reachable_I s \<Longrightarrow> step_I s s' \<Longrightarrow> reachable_I s'"

definition tau_step_I :: "st_I \<Rightarrow> st_I \<Rightarrow> bool"
  where "tau_step_I s s' \<equiv> (\<exists>(csdf_v_n::val) (csdf_v_n_u27u::val). s = St_I_a csdf_v_n \<and> s' = St_I_a csdf_v_n_u27u \<and> csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (csdf_atom__u24u__0_u20u_u3eu_u20u0 csdf_v_n \<and> csdf_atom__u24u__0_u20u_u3du_u20u_u24u__1_u20u_u2du_u20u1 csdf_v_n_u27u csdf_v_n))"

theorem livelock_free_I: "wf_on {s. reachable_I s} {(s', s). tau_step_I s s'}"
  oops

(* Impl admits an initial valuation, so it does not denote DIV, which
   diverges on the empty trace and, as the Impl, would make the refinement
   vacuous. Stated under no hypothesis: it must not rest on an assumption. *)
theorem initialisable_I: "\<exists>(csdf_v_n_u27u::val). csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (csdf_atom__u24u__0_u20u_u3du_u20u10 csdf_v_n_u27u)"
  oops

(* CSP-Prover has no FD model, so this is the standard reduction: for
   divergence-free processes, FD refinement coincides with <=F. Divergence of
   SpecProc/ImplProc arises from an infinite HTau run of the underlying diagram
   or from a side that cannot start at all, which the well-foundedness and
   initialisability obligations above rule out respectively. *)
(* Every stable failure of the Impl diagram is one of the Spec diagram: in
   CSP-Prover P <=F Q unfolds to failures Q <= failures P, and <=F subsumes
   trace inclusion. *)
theorem refines_f: "SpecProc <=F ImplProc"
  oops

end
