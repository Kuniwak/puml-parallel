theory Csdf_Obligation
  imports Csdf_Spec Csdf_Impl
begin

locale csdf_refinement = Spec: Csdf_Spec.csdf_diagram + Impl: Csdf_Impl.csdf_diagram
begin


abbreviation st :: "string \<Rightarrow> csdf_state" where
  "st c \<equiv> \<lparr>csdf_control = c, csdf_vars = [], csdf_ghosts = []\<rparr>"

lemma impl_init: "s \<in> Impl.csdf_init \<longleftrightarrow> s = st ''s0''"
  by (cases s) (auto simp: Impl.csdf_init_def)

lemma impl_path_s1: "csdf_path Impl.csdf_trans s tr s' \<Longrightarrow> csdf_control s = ''s1'' \<Longrightarrow> tr = [] \<and> s' = s"
  by (induction rule: csdf_path.induct) (auto simp: Impl.csdf_trans_def)

lemma impl_path:
  assumes "csdf_path Impl.csdf_trans (st ''s0'') tr s"
  shows "(tr = [] \<and> s = st ''s0'') \<or> ((tr = [Csdf_Event ''a'' []] \<or> tr = [Csdf_Event ''b'' []]) \<and> csdf_control s = ''s1'')"
  using assms
proof (cases rule: csdf_path.cases)
  case csdf_path_nil then show ?thesis by simp
next
  case csdf_path_tau then show ?thesis by (auto simp: Impl.csdf_trans_def)
next
  case csdf_path_event then show ?thesis using impl_path_s1 by (auto simp: Impl.csdf_trans_def)
qed

lemma spec_init: "s \<in> Spec.csdf_init \<longleftrightarrow> s = st ''s0''"
  by (cases s) (auto simp: Spec.csdf_init_def)

lemma spec_tau: "c = ''s1'' \<or> c = ''s2'' \<Longrightarrow> (st ''s0'', Csdf_Tau, st c) \<in> Spec.csdf_trans"
  by (auto simp: Spec.csdf_trans_def)

lemma spec_s0_s1: "csdf_path Spec.csdf_trans (st ''s0'') [] (st ''s1'')"
  using csdf_path_tau[OF spec_tau csdf_path_nil] by simp

lemma spec_s0_a: "csdf_path Spec.csdf_trans (st ''s0'') [Csdf_Event ''a'' []] (st ''s3'')"
proof -
  have e: "(st ''s1'', Csdf_Event ''a'' [], st ''s3'') \<in> Spec.csdf_trans" by (simp add: Spec.csdf_trans_def)
  have "csdf_path Spec.csdf_trans (st ''s1'') [Csdf_Event ''a'' []] (st ''s3'')"
    by (rule csdf_path_event[OF e]) (simp_all add: csdf_path_nil)
  then show ?thesis using csdf_path_tau[OF spec_tau[of "''s1''"]] by simp
qed

lemma spec_s0_b: "csdf_path Spec.csdf_trans (st ''s0'') [Csdf_Event ''b'' []] (st ''s3'')"
proof -
  have e: "(st ''s2'', Csdf_Event ''b'' [], st ''s3'') \<in> Spec.csdf_trans" by (simp add: Spec.csdf_trans_def)
  have "csdf_path Spec.csdf_trans (st ''s2'') [Csdf_Event ''b'' []] (st ''s3'')"
    by (rule csdf_path_event[OF e]) (simp_all add: csdf_path_nil)
  then show ?thesis using csdf_path_tau[OF spec_tau[of "''s2''"]] by simp
qed

lemma spec_trace: "csdf_path Spec.csdf_trans (st ''s0'') tr s \<Longrightarrow> tr \<in> csdf_traces Spec.csdf_init Spec.csdf_trans Spec.csdf_ends"
  unfolding csdf_traces_def by (rule UnI1, rule CollectI, rule bexI[of _ "st ''s0''"]) (auto simp: spec_init)

lemma spec_failure: "csdf_path Spec.csdf_trans (st ''s0'') tr s \<Longrightarrow> csdf_refuses Spec.csdf_trans Spec.csdf_ends s X \<Longrightarrow>
    (tr, X) \<in> csdf_failures Spec.csdf_init Spec.csdf_trans Spec.csdf_ends"
  unfolding csdf_failures_def by (rule UnI1, simp, rule bexI[of _ "st ''s0''"]) (auto simp: spec_init)

lemma impl_trace: "tr \<in> csdf_traces Impl.csdf_init Impl.csdf_trans Impl.csdf_ends \<Longrightarrow> \<exists>s. csdf_path Impl.csdf_trans (st ''s0'') tr s"
  unfolding csdf_traces_def Impl.csdf_ends_def by (auto simp: impl_init)

lemma impl_failure: "(tr, X) \<in> csdf_failures Impl.csdf_init Impl.csdf_trans Impl.csdf_ends \<Longrightarrow>
    \<exists>s. csdf_path Impl.csdf_trans (st ''s0'') tr s \<and> csdf_refuses Impl.csdf_trans Impl.csdf_ends s X"
  unfolding csdf_failures_def Impl.csdf_ends_def by (auto simp: impl_init)

theorem refines_f: "csdf_failures_refine Spec.csdf_init Spec.csdf_trans Spec.csdf_ends Impl.csdf_init Impl.csdf_trans Impl.csdf_ends"
  unfolding csdf_failures_refine_def csdf_traces_refine_def
proof
  show "csdf_traces Impl.csdf_init Impl.csdf_trans Impl.csdf_ends \<subseteq> csdf_traces Spec.csdf_init Spec.csdf_trans Spec.csdf_ends"
  proof
    fix tr assume "tr \<in> csdf_traces Impl.csdf_init Impl.csdf_trans Impl.csdf_ends"
    then obtain s where "csdf_path Impl.csdf_trans (st ''s0'') tr s" using impl_trace by blast
    then have "tr = [] \<or> tr = [Csdf_Event ''a'' []] \<or> tr = [Csdf_Event ''b'' []]" using impl_path by blast
    then show "tr \<in> csdf_traces Spec.csdf_init Spec.csdf_trans Spec.csdf_ends"
      using spec_trace[OF csdf_path_nil] spec_trace[OF spec_s0_a] spec_trace[OF spec_s0_b] by blast
  qed
next
  show "csdf_failures Impl.csdf_init Impl.csdf_trans Impl.csdf_ends \<subseteq> csdf_failures Spec.csdf_init Spec.csdf_trans Spec.csdf_ends"
  proof (rule subrelI)
    fix tr X assume "(tr, X) \<in> csdf_failures Impl.csdf_init Impl.csdf_trans Impl.csdf_ends"
    then obtain s where p: "csdf_path Impl.csdf_trans (st ''s0'') tr s" and r: "csdf_refuses Impl.csdf_trans Impl.csdf_ends s X"
      using impl_failure by blast
    have stop: "csdf_refuses Spec.csdf_trans Spec.csdf_ends (st ''s3'') X"
      by (auto simp: csdf_refuses_def Spec.csdf_trans_def Spec.csdf_ends_def)
    from impl_path[OF p] show "(tr, X) \<in> csdf_failures Spec.csdf_init Spec.csdf_trans Spec.csdf_ends"
    proof (elim disjE conjE)
      assume "tr = []" "s = st ''s0''"
      have "(st ''s0'', Csdf_Event ''a'' [], st ''s1'') \<in> Impl.csdf_trans" by (simp add: Impl.csdf_trans_def)
      with r \<open>s = st ''s0''\<close> have "Csdf_Event ''a'' [] \<notin> X"
        unfolding csdf_refuses_def by blast
      then have "csdf_refuses Spec.csdf_trans Spec.csdf_ends (st ''s1'') X"
        by (auto simp: csdf_refuses_def Spec.csdf_trans_def Spec.csdf_ends_def)
      with \<open>tr = []\<close> show ?thesis using spec_failure[OF spec_s0_s1] by simp
    next
      assume "tr = [Csdf_Event ''a'' []]"
      then show ?thesis using spec_failure[OF spec_s0_a stop] by simp
    next
      assume "tr = [Csdf_Event ''b'' []]"
      then show ?thesis using spec_failure[OF spec_s0_b stop] by simp
    qed
  qed
qed

(* The reverse, Spec refining Impl, is false: the Spec refuses b after
   choosing a, the Impl offers both. *)
theorem not_refines_f_reverse: "\<not> csdf_failures_refine Impl.csdf_init Impl.csdf_trans Impl.csdf_ends Spec.csdf_init Spec.csdf_trans Spec.csdf_ends"
  unfolding csdf_failures_refine_def csdf_traces_refine_def
proof
  have "csdf_refuses Spec.csdf_trans Spec.csdf_ends (st ''s1'') {Csdf_Event ''b'' []}"
    by (auto simp: csdf_refuses_def Spec.csdf_trans_def Spec.csdf_ends_def)
  then have spec: "([], {Csdf_Event ''b'' []}) \<in> csdf_failures Spec.csdf_init Spec.csdf_trans Spec.csdf_ends"
    by (rule spec_failure[OF spec_s0_s1])
  have "([], {Csdf_Event ''b'' []}) \<notin> csdf_failures Impl.csdf_init Impl.csdf_trans Impl.csdf_ends"
  proof
    assume "([], {Csdf_Event ''b'' []}) \<in> csdf_failures Impl.csdf_init Impl.csdf_trans Impl.csdf_ends"
    then obtain s where p: "csdf_path Impl.csdf_trans (st ''s0'') [] s" and r: "csdf_refuses Impl.csdf_trans Impl.csdf_ends s {Csdf_Event ''b'' []}"
      using impl_failure by blast
    from impl_path[OF p] have "s = st ''s0''" by simp
    moreover have "(st ''s0'', Csdf_Event ''b'' [], st ''s1'') \<in> Impl.csdf_trans" by (simp add: Impl.csdf_trans_def)
    ultimately show False using r unfolding csdf_refuses_def by blast
  qed
  moreover assume "csdf_traces Spec.csdf_init Spec.csdf_trans Spec.csdf_ends \<subseteq> csdf_traces Impl.csdf_init Impl.csdf_trans Impl.csdf_ends \<and>
    csdf_failures Spec.csdf_init Spec.csdf_trans Spec.csdf_ends \<subseteq> csdf_failures Impl.csdf_init Impl.csdf_trans Impl.csdf_ends"
  ultimately show False using spec by blast
qed


end

end
