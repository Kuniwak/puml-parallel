theory Csdf_Obligation
  imports Csdf_Diagram
begin

context csdf_diagram
begin

theorem invariant_0: "csdf_invariant csdf_init csdf_trans Bounded"
  unfolding csdf_invariant_def Bounded_def
proof (intro allI impI)
  fix s assume "csdf_reach csdf_init csdf_trans s"
  then show "csdf_vars s ! 0 \<in> CountValues"
    by induction (auto simp: csdf_init_def csdf_trans_def)
qed

end

end
