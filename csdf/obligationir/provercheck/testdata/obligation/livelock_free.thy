theory Csdf_Obligation
  imports Csdf_Diagram
begin

context csdf_diagram
begin

fun count :: "val \<Rightarrow> nat" where
  "count (ValInt i) = nat i"
| "count _ = 0"

theorem livelock_free: "csdf_livelock_free csdf_init csdf_trans"
proof -
  have "{(s', s). (s, Csdf_Tau, s') \<in> csdf_trans} \<subseteq> inv_image less_than (\<lambda>s. count (csdf_vars s ! 0))"
    by (auto simp: csdf_trans_def Pos_def Dec_def)
  then have "wf {(s', s). (s, Csdf_Tau, s') \<in> csdf_trans}"
    using wf_subset wf_inv_image wf_less_than by blast
  then show ?thesis
    unfolding csdf_livelock_free_def by (rule wf_on_subset[OF _ subset_UNIV])
qed

end

end
