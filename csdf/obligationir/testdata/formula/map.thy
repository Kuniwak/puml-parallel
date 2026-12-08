theory Livelock_Obligation
  imports Csdf_Value
begin

definition csdf_empty :: "val \<Rightarrow> bool"
  where "csdf_empty csdf_v_m \<equiv> csdf_is_map csdf_v_m \<and> (\<forall>(csdf_v_k::val). \<not> csdf_in csdf_v_k csdf_v_m)"

definition csdf_frame1 :: "val \<Rightarrow> val \<Rightarrow> val \<Rightarrow> bool"
  where "csdf_frame1 csdf_v_n csdf_v_m csdf_v_k1 \<equiv> csdf_is_map csdf_v_n \<and> csdf_is_map csdf_v_m \<and> (\<forall>(csdf_v_j::val). (\<not> (csdf_v_j = csdf_v_k1)) \<longrightarrow> ((csdf_in csdf_v_j csdf_v_n \<longrightarrow> csdf_in csdf_v_j csdf_v_m) \<and> (csdf_in csdf_v_j csdf_v_m \<longrightarrow> (csdf_in csdf_v_j csdf_v_n \<and> csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j))))"

datatype st = St_s val val (* s (m, memo) *)

(* TODO(csdf): not formalised; this predicate is uninterpreted. *)
(* $_0 は古い *)
consts csdf_atom__u24u__0_u20u_u306fu_u53e4u_u3044u :: "val \<Rightarrow> bool"

(* TODO(csdf): not formalised; this predicate is uninterpreted. *)
(* 鍵 *)
consts csdf_type__u9375u :: "val \<Rightarrow> bool"

(* TODO(csdf): not formalised; this predicate is uninterpreted. *)
(* 鍵 ⇸ 値 *)
consts csdf_type__u9375u_u20u_u21f8u_u20u_u5024u :: "val \<Rightarrow> bool"

lemma csdf_lemma_1: "\<forall>(csdf_v_m::val) (csdf_v_k::val). csdf_empty csdf_v_m \<longrightarrow> (\<not> csdf_in csdf_v_k csdf_v_m)"
  by (auto simp: csdf_empty_def csdf_frame1_def split: val.splits)

lemma csdf_lemma_2: "\<forall>(csdf_v_n::val) (csdf_v_m::val) (csdf_v_k1::val). csdf_frame1 csdf_v_n csdf_v_m csdf_v_k1 \<longrightarrow> (\<forall>(csdf_v_j::val). (\<not> (csdf_v_j = csdf_v_k1)) \<longrightarrow> ((csdf_in csdf_v_j csdf_v_n \<longrightarrow> csdf_in csdf_v_j csdf_v_m) \<and> (csdf_in csdf_v_j csdf_v_m \<longrightarrow> (csdf_in csdf_v_j csdf_v_n \<and> csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j))))"
  by (auto simp: csdf_empty_def csdf_frame1_def split: val.splits)

(* TODO(csdf): not formalised; this assumption is uninterpreted. *)
(* PUT は無限に起きない *)
consts assume_fair :: "bool"

definition init :: "st \<Rightarrow> bool"
  where "init s' \<equiv> \<exists>(csdf_v_m_u27u::val) (csdf_v_memo_u27u::val). s' = St_s csdf_v_m_u27u csdf_v_memo_u27u \<and> csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> csdf_wf csdf_v_memo_u27u \<and> (csdf_empty csdf_v_m_u27u \<and> csdf_v_memo_u27u = (ValInt 0))"

definition step :: "st \<Rightarrow> st \<Rightarrow> bool"
  where "step s s' \<equiv> (\<exists>(csdf_v_m::val) (csdf_v_memo::val) (csdf_v_m_u27u::val) (csdf_v_memo_u27u::val). s = St_s csdf_v_m csdf_v_memo \<and> s' = St_s csdf_v_m_u27u csdf_v_memo_u27u \<and> csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> csdf_wf csdf_v_memo_u27u \<and> (\<exists>(csdf_v_k::val). csdf_type__u9375u csdf_v_k \<and> csdf_wf csdf_v_k \<and> ((\<not> csdf_in csdf_v_k csdf_v_m) \<and> csdf_frame1 csdf_v_m_u27u csdf_v_m csdf_v_k \<and> csdf_in csdf_v_k csdf_v_m_u27u \<and> csdf_v_memo_u27u = csdf_v_memo))) \<or> (\<exists>(csdf_v_m::val) (csdf_v_memo::val) (csdf_v_m_u27u::val) (csdf_v_memo_u27u::val). s = St_s csdf_v_m csdf_v_memo \<and> s' = St_s csdf_v_m_u27u csdf_v_memo_u27u \<and> csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> csdf_wf csdf_v_memo_u27u \<and> ((\<exists>(csdf_v_k::val). csdf_type__u9375u csdf_v_k \<and> csdf_wf csdf_v_k \<and> (csdf_in csdf_v_k csdf_v_m \<and> csdf_atom__u24u__0_u20u_u306fu_u53e4u_u3044u csdf_v_k)) \<and> csdf_v_m_u27u = csdf_v_m \<and> csdf_v_memo_u27u = csdf_v_memo))"

inductive reachable :: "st \<Rightarrow> bool"
  where base: "init s \<Longrightarrow> reachable s"
  | step: "reachable s \<Longrightarrow> step s s' \<Longrightarrow> reachable s'"

definition tau_step :: "st \<Rightarrow> st \<Rightarrow> bool"
  where "tau_step s s' \<equiv> (\<exists>(csdf_v_m::val) (csdf_v_memo::val) (csdf_v_m_u27u::val) (csdf_v_memo_u27u::val). s = St_s csdf_v_m csdf_v_memo \<and> s' = St_s csdf_v_m_u27u csdf_v_memo_u27u \<and> csdf_type__u9375u_u20u_u21f8u_u20u_u5024u csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> csdf_wf csdf_v_memo_u27u \<and> ((\<exists>(csdf_v_k::val). csdf_type__u9375u csdf_v_k \<and> csdf_wf csdf_v_k \<and> (csdf_in csdf_v_k csdf_v_m \<and> csdf_atom__u24u__0_u20u_u306fu_u53e4u_u3044u csdf_v_k)) \<and> csdf_v_m_u27u = csdf_v_m \<and> csdf_v_memo_u27u = csdf_v_memo))"

theorem livelock_free:
  assumes "assume_fair"
  shows "wf_on {s. reachable s} {(s', s). tau_step s s'}"
  oops

end
