theory Livelock_Obligation
  imports Csdf_Value
begin

definition csdf_empty :: "val \<Rightarrow> bool"
  where "csdf_empty csdf_v_m \<equiv> csdf_is_map csdf_v_m \<and> (\<forall>(csdf_v_k::val). \<not> csdf_in csdf_v_k csdf_v_m)"

definition csdf_update :: "val \<Rightarrow> val \<Rightarrow> val \<Rightarrow> val \<Rightarrow> bool"
  where "csdf_update csdf_v_n csdf_v_m csdf_v_k csdf_v_v \<equiv> csdf_is_map csdf_v_n \<and> csdf_is_map csdf_v_m \<and> (csdf_in csdf_v_k csdf_v_n \<and> csdf_index csdf_v_n csdf_v_k = csdf_v_v \<and> (\<forall>(csdf_v_j::val). (\<not> (csdf_v_j = csdf_v_k)) \<longrightarrow> ((csdf_in csdf_v_j csdf_v_n \<longrightarrow> csdf_in csdf_v_j csdf_v_m) \<and> (csdf_in csdf_v_j csdf_v_m \<longrightarrow> (csdf_in csdf_v_j csdf_v_n \<and> csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j)))))"

definition csdf_frame0 :: "val \<Rightarrow> val \<Rightarrow> bool"
  where "csdf_frame0 csdf_v_n csdf_v_m \<equiv> csdf_is_map csdf_v_n \<and> csdf_is_map csdf_v_m \<and> (\<forall>(csdf_v_j::val). True \<longrightarrow> ((csdf_in csdf_v_j csdf_v_n \<longrightarrow> csdf_in csdf_v_j csdf_v_m) \<and> (csdf_in csdf_v_j csdf_v_m \<longrightarrow> (csdf_in csdf_v_j csdf_v_n \<and> csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j))))"

definition csdf_frame1 :: "val \<Rightarrow> val \<Rightarrow> val \<Rightarrow> bool"
  where "csdf_frame1 csdf_v_n csdf_v_m csdf_v_k1 \<equiv> csdf_is_map csdf_v_n \<and> csdf_is_map csdf_v_m \<and> (\<forall>(csdf_v_j::val). (\<not> (csdf_v_j = csdf_v_k1)) \<longrightarrow> ((csdf_in csdf_v_j csdf_v_n \<longrightarrow> csdf_in csdf_v_j csdf_v_m) \<and> (csdf_in csdf_v_j csdf_v_m \<longrightarrow> (csdf_in csdf_v_j csdf_v_n \<and> csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j))))"

definition csdf_at :: "val \<Rightarrow> val \<Rightarrow> bool"
  where "csdf_at t s \<equiv> (case t of ValRecord st fs \<Rightarrow> st = s | _ \<Rightarrow> False)"

definition csdf_state__u2euA :: val
  where "csdf_state__u2euA \<equiv> ValInt 0"

definition csdf_state__u2euB :: val
  where "csdf_state__u2euB \<equiv> ValInt 1"

datatype st = St_s val val (* s (t, m) *)

(* TODO(csdf): not formalised; this predicate is uninterpreted. *)
(* 鍵 *)
consts csdf_type__u9375u :: "val \<Rightarrow> bool"

(* TODO(csdf): not formalised; this predicate is uninterpreted. *)
(* m *)
consts csdf_type_m :: "val \<Rightarrow> bool"

(* TODO(csdf): not formalised; this predicate is uninterpreted. *)
(* t *)
consts csdf_type_t :: "val \<Rightarrow> bool"

lemma csdf_lemma_1: "\<forall>(csdf_v_m::val) (csdf_v_k::val). csdf_empty csdf_v_m \<longrightarrow> (\<not> csdf_in csdf_v_k csdf_v_m)"
  by (auto simp: csdf_empty_def csdf_update_def csdf_frame0_def csdf_frame1_def csdf_at_def csdf_state__u2euA_def csdf_state__u2euB_def split: val.splits)

lemma csdf_lemma_2: "\<forall>(csdf_v_n::val) (csdf_v_m::val) (csdf_v_k::val) (csdf_v_v::val). csdf_update csdf_v_n csdf_v_m csdf_v_k csdf_v_v \<longrightarrow> (csdf_in csdf_v_k csdf_v_n \<and> csdf_index csdf_v_n csdf_v_k = csdf_v_v \<and> (\<forall>(csdf_v_j::val). (\<not> (csdf_v_j = csdf_v_k)) \<longrightarrow> ((csdf_in csdf_v_j csdf_v_n \<longrightarrow> csdf_in csdf_v_j csdf_v_m) \<and> (csdf_in csdf_v_j csdf_v_m \<longrightarrow> (csdf_in csdf_v_j csdf_v_n \<and> csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j)))))"
  by (auto simp: csdf_empty_def csdf_update_def csdf_frame0_def csdf_frame1_def csdf_at_def csdf_state__u2euA_def csdf_state__u2euB_def split: val.splits)

lemma csdf_lemma_3: "\<forall>(csdf_v_n::val) (csdf_v_m::val). csdf_frame0 csdf_v_n csdf_v_m \<longrightarrow> (\<forall>(csdf_v_j::val). True \<longrightarrow> ((csdf_in csdf_v_j csdf_v_n \<longrightarrow> csdf_in csdf_v_j csdf_v_m) \<and> (csdf_in csdf_v_j csdf_v_m \<longrightarrow> (csdf_in csdf_v_j csdf_v_n \<and> csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j))))"
  by (auto simp: csdf_empty_def csdf_update_def csdf_frame0_def csdf_frame1_def csdf_at_def csdf_state__u2euA_def csdf_state__u2euB_def split: val.splits)

lemma csdf_lemma_4: "\<forall>(csdf_v_n::val) (csdf_v_m::val) (csdf_v_k1::val). csdf_frame1 csdf_v_n csdf_v_m csdf_v_k1 \<longrightarrow> (\<forall>(csdf_v_j::val). (\<not> (csdf_v_j = csdf_v_k1)) \<longrightarrow> ((csdf_in csdf_v_j csdf_v_n \<longrightarrow> csdf_in csdf_v_j csdf_v_m) \<and> (csdf_in csdf_v_j csdf_v_m \<longrightarrow> (csdf_in csdf_v_j csdf_v_n \<and> csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j))))"
  by (auto simp: csdf_empty_def csdf_update_def csdf_frame0_def csdf_frame1_def csdf_at_def csdf_state__u2euA_def csdf_state__u2euB_def split: val.splits)

lemma csdf_lemma_5: "\<forall>(csdf_v_t::val). \<not> (csdf_at csdf_v_t csdf_state__u2euA \<and> csdf_at csdf_v_t csdf_state__u2euB)"
  by (auto simp: csdf_empty_def csdf_update_def csdf_frame0_def csdf_frame1_def csdf_at_def csdf_state__u2euA_def csdf_state__u2euB_def split: val.splits)

definition init :: "st \<Rightarrow> bool"
  where "init s' \<equiv> \<exists>(csdf_v_t_u27u::val) (csdf_v_m_u27u::val). s' = St_s csdf_v_t_u27u csdf_v_m_u27u \<and> csdf_type_t csdf_v_t_u27u \<and> csdf_wf csdf_v_t_u27u \<and> csdf_type_m csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> (csdf_at csdf_v_t_u27u csdf_state__u2euA \<and> csdf_empty csdf_v_m_u27u)"

definition step :: "st \<Rightarrow> st \<Rightarrow> bool"
  where "step s s' \<equiv> (\<exists>(csdf_v_t::val) (csdf_v_m::val) (csdf_v_t_u27u::val) (csdf_v_m_u27u::val). s = St_s csdf_v_t csdf_v_m \<and> s' = St_s csdf_v_t_u27u csdf_v_m_u27u \<and> csdf_type_t csdf_v_t_u27u \<and> csdf_wf csdf_v_t_u27u \<and> csdf_type_m csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> (csdf_at csdf_v_t csdf_state__u2euA \<and> csdf_at csdf_v_t_u27u csdf_state__u2euB \<and> csdf_frame0 csdf_v_m_u27u csdf_v_m)) \<or> (\<exists>(csdf_v_t::val) (csdf_v_m::val) (csdf_v_t_u27u::val) (csdf_v_m_u27u::val). s = St_s csdf_v_t csdf_v_m \<and> s' = St_s csdf_v_t_u27u csdf_v_m_u27u \<and> csdf_type_t csdf_v_t_u27u \<and> csdf_wf csdf_v_t_u27u \<and> csdf_type_m csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> (csdf_at csdf_v_t csdf_state__u2euB \<and> csdf_at csdf_v_t_u27u csdf_state__u2euA \<and> (\<exists>(csdf_v_k::val). csdf_type__u9375u csdf_v_k \<and> csdf_wf csdf_v_k \<and> (csdf_update csdf_v_m_u27u csdf_v_m csdf_v_k csdf_v_t)))) \<or> (\<exists>(csdf_v_t::val) (csdf_v_m::val) (csdf_v_t_u27u::val) (csdf_v_m_u27u::val). s = St_s csdf_v_t csdf_v_m \<and> s' = St_s csdf_v_t_u27u csdf_v_m_u27u \<and> csdf_type_t csdf_v_t_u27u \<and> csdf_wf csdf_v_t_u27u \<and> csdf_type_m csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> (csdf_at csdf_v_t csdf_state__u2euB \<and> csdf_at csdf_v_t_u27u csdf_state__u2euB \<and> (\<exists>(csdf_v_k::val). csdf_type__u9375u csdf_v_k \<and> csdf_wf csdf_v_k \<and> (csdf_frame1 csdf_v_m_u27u csdf_v_m csdf_v_k \<and> (\<not> csdf_in csdf_v_k csdf_v_m_u27u))))) \<or> (\<exists>(csdf_v_t::val) (csdf_v_m::val) (csdf_v_t_u27u::val) (csdf_v_m_u27u::val). s = St_s csdf_v_t csdf_v_m \<and> s' = St_s csdf_v_t_u27u csdf_v_m_u27u \<and> csdf_type_t csdf_v_t_u27u \<and> csdf_wf csdf_v_t_u27u \<and> csdf_type_m csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> ((csdf_at csdf_v_t csdf_state__u2euA \<or> csdf_at csdf_v_t csdf_state__u2euB) \<and> csdf_at csdf_v_t_u27u csdf_state__u2euA \<and> csdf_frame0 csdf_v_m_u27u csdf_v_m))"

inductive reachable :: "st \<Rightarrow> bool"
  where base: "init s \<Longrightarrow> reachable s"
  | step: "reachable s \<Longrightarrow> step s s' \<Longrightarrow> reachable s'"

definition tau_step :: "st \<Rightarrow> st \<Rightarrow> bool"
  where "tau_step s s' \<equiv> (\<exists>(csdf_v_t::val) (csdf_v_m::val) (csdf_v_t_u27u::val) (csdf_v_m_u27u::val). s = St_s csdf_v_t csdf_v_m \<and> s' = St_s csdf_v_t_u27u csdf_v_m_u27u \<and> csdf_type_t csdf_v_t_u27u \<and> csdf_wf csdf_v_t_u27u \<and> csdf_type_m csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> (csdf_at csdf_v_t csdf_state__u2euA \<and> csdf_at csdf_v_t_u27u csdf_state__u2euB \<and> csdf_frame0 csdf_v_m_u27u csdf_v_m)) \<or> (\<exists>(csdf_v_t::val) (csdf_v_m::val) (csdf_v_t_u27u::val) (csdf_v_m_u27u::val). s = St_s csdf_v_t csdf_v_m \<and> s' = St_s csdf_v_t_u27u csdf_v_m_u27u \<and> csdf_type_t csdf_v_t_u27u \<and> csdf_wf csdf_v_t_u27u \<and> csdf_type_m csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> (csdf_at csdf_v_t csdf_state__u2euB \<and> csdf_at csdf_v_t_u27u csdf_state__u2euA \<and> (\<exists>(csdf_v_k::val). csdf_type__u9375u csdf_v_k \<and> csdf_wf csdf_v_k \<and> (csdf_update csdf_v_m_u27u csdf_v_m csdf_v_k csdf_v_t)))) \<or> (\<exists>(csdf_v_t::val) (csdf_v_m::val) (csdf_v_t_u27u::val) (csdf_v_m_u27u::val). s = St_s csdf_v_t csdf_v_m \<and> s' = St_s csdf_v_t_u27u csdf_v_m_u27u \<and> csdf_type_t csdf_v_t_u27u \<and> csdf_wf csdf_v_t_u27u \<and> csdf_type_m csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> (csdf_at csdf_v_t csdf_state__u2euB \<and> csdf_at csdf_v_t_u27u csdf_state__u2euB \<and> (\<exists>(csdf_v_k::val). csdf_type__u9375u csdf_v_k \<and> csdf_wf csdf_v_k \<and> (csdf_frame1 csdf_v_m_u27u csdf_v_m csdf_v_k \<and> (\<not> csdf_in csdf_v_k csdf_v_m_u27u))))) \<or> (\<exists>(csdf_v_t::val) (csdf_v_m::val) (csdf_v_t_u27u::val) (csdf_v_m_u27u::val). s = St_s csdf_v_t csdf_v_m \<and> s' = St_s csdf_v_t_u27u csdf_v_m_u27u \<and> csdf_type_t csdf_v_t_u27u \<and> csdf_wf csdf_v_t_u27u \<and> csdf_type_m csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> ((csdf_at csdf_v_t csdf_state__u2euA \<or> csdf_at csdf_v_t csdf_state__u2euB) \<and> csdf_at csdf_v_t_u27u csdf_state__u2euA \<and> csdf_frame0 csdf_v_m_u27u csdf_v_m))"

theorem livelock_free: "wf_on {s. reachable s} {(s', s). tau_step s s'}"
  oops

end
