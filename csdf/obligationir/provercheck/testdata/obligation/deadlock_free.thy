theory Csdf_Obligation
  imports Csdf_Diagram
begin

context csdf_diagram
begin

theorem deadlock_free: "csdf_deadlock_free csdf_init csdf_trans csdf_ends"
  unfolding csdf_deadlock_free_def
proof (intro allI impI)
  fix s assume "csdf_reach csdf_init csdf_trans s"
  then have "(csdf_control s = ''a'' \<or> csdf_control s = ''b'') \<and> length (csdf_vars s) = 1 \<and> csdf_ghosts s = [] \<and> csdf_vars s ! 0 \<in> CountValues"
    by induction (auto simp: csdf_init_def csdf_trans_def)
  then show "s \<in> csdf_ends \<or> (\<exists>e s'. (s, e, s') \<in> csdf_trans)"
  proof (elim conjE disjE)
    assume "csdf_control s = ''b''" then show ?thesis by (simp add: csdf_ends_def)
  next
    assume a: "csdf_control s = ''a''" and l: "length (csdf_vars s) = 1" and g: "csdf_ghosts s = []" and v: "csdf_vars s ! 0 \<in> CountValues"
    from v obtain i where i: "csdf_vars s ! 0 = ValInt i" "0 \<le> i" "i \<le> 3" by (auto simp: CountValues_def)
    show ?thesis
    proof (cases "i = 0")
      case True
      have "(s, Csdf_Event ''stop'' [], \<lparr>csdf_control = ''b'', csdf_vars = [ValInt 0], csdf_ghosts = []\<rparr>) \<in> csdf_trans"
        using a l g i True by (simp add: csdf_trans_def CountValues_def AtZero_def)
      then show ?thesis by blast
    next
      case False
      have "(s, Csdf_Tau, \<lparr>csdf_control = ''a'', csdf_vars = [ValInt (i - 1)], csdf_ghosts = []\<rparr>) \<in> csdf_trans"
        using a l g i False by (simp add: csdf_trans_def CountValues_def Pos_def Dec_def)
      then show ?thesis by blast
    qed
  qed
qed

end

end
