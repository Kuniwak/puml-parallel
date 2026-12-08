theory Livelock_Obligation
  imports Csdf_Value
begin

datatype st = St_counting val (* counting (n) *)
  | St_counting__done (* counting_done *)

(* TODO(csdf): not formalised; this predicate is uninterpreted. *)
(* $_0 = 0 *)
consts csdf_atom__u24u__0_u20u_u3du_u20u0 :: "val \<Rightarrow> bool"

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
(* Nat *)
consts csdf_type_Nat :: "val \<Rightarrow> bool"

definition init :: "st \<Rightarrow> bool"
  where "init s' \<equiv> \<exists>(csdf_v_n_u27u::val). s' = St_counting csdf_v_n_u27u \<and> csdf_type_Nat csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (csdf_atom__u24u__0_u20u_u3du_u20u10 csdf_v_n_u27u)"

definition step :: "st \<Rightarrow> st \<Rightarrow> bool"
  where "step s s' \<equiv> (\<exists>(csdf_v_n::val) (csdf_v_n_u27u::val). s = St_counting csdf_v_n \<and> s' = St_counting csdf_v_n_u27u \<and> csdf_type_Nat csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (csdf_atom__u24u__0_u20u_u3eu_u20u0 csdf_v_n \<and> csdf_atom__u24u__0_u20u_u3du_u20u_u24u__1_u20u_u2du_u20u1 csdf_v_n_u27u csdf_v_n)) \<or> (\<exists>(csdf_v_n::val). s = St_counting csdf_v_n \<and> s' = St_counting__done \<and> csdf_atom__u24u__0_u20u_u3du_u20u0 csdf_v_n)"

inductive reachable :: "st \<Rightarrow> bool"
  where base: "init s \<Longrightarrow> reachable s"
  | step: "reachable s \<Longrightarrow> step s s' \<Longrightarrow> reachable s'"

definition tau_step :: "st \<Rightarrow> st \<Rightarrow> bool"
  where "tau_step s s' \<equiv> (\<exists>(csdf_v_n::val) (csdf_v_n_u27u::val). s = St_counting csdf_v_n \<and> s' = St_counting csdf_v_n_u27u \<and> csdf_type_Nat csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> (csdf_atom__u24u__0_u20u_u3eu_u20u0 csdf_v_n \<and> csdf_atom__u24u__0_u20u_u3du_u20u_u24u__1_u20u_u2du_u20u1 csdf_v_n_u27u csdf_v_n)) \<or> (\<exists>(csdf_v_n::val). s = St_counting csdf_v_n \<and> s' = St_counting__done \<and> csdf_atom__u24u__0_u20u_u3du_u20u0 csdf_v_n)"

theorem livelock_free: "wf_on {s. reachable s} {(s', s). tau_step s s'}"
  oops

end
