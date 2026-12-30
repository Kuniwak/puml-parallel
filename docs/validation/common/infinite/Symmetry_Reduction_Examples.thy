(* The lock of Model_Examples, whose holders 0 and 1 the model does not tell apart, and a search of it that records one of
   them meet every assumption of symmetry_search (Symmetry_Reduction_Proofs): the theorem is not vacuous, and the search
   leaves out a state that the model reaches. The monitor keeps the state it read last, so that its auxiliary state is
   one the symmetries change. *)
theory Symmetry_Reduction_Examples imports Symmetry_Reduction_Proofs Model_Examples begin

(* The transitions and the runs of the lock. *)
abbreviation lk_step where "lk_step \<equiv> model_finite_steps.takes lk_state_id lk_edges lk_events (\<lambda>_ _ _. True) lk_trans"
abbreviation lk_run where "lk_run \<equiv> model_finite_steps.run lk_state_id lk_edges lk_events (\<lambda>_ _ _. True) lk_trans"

lemmas lk_run_simps [simp] = model_finite_steps.run.simps[OF lock.model_finite_steps_axioms]

abbreviation lk_upd :: "lloc \<Rightarrow> lev event \<Rightarrow> lloc \<Rightarrow> bool \<times> lloc" where "lk_upd h b s \<equiv> (True, s)"

lemma lk_feed: "feed lk_upd (True, s) w = (True, end_of s w)" for w :: "(ledge, lev, lloc) path"
  by (induction "lk_upd" "(True, s)" w arbitrary: s rule: feed.induct) simp_all

lemma lk_holds: "holds lk_upd (True, s) w" for w :: "(ledge, lev, lloc) path"
  by (induction "lk_upd" "(True, s)" w arbitrary: s rule: holds.induct) simp_all

lemma end_of_mapped: "end_of (f s) (mapped f g w) = f (end_of s w)"
  by (induction w arbitrary: s) auto

lemma lk_takes: "lk_step s (e, b) s' \<longleftrightarrow>
    s = Free \<and> e = LTake \<and> (b = Visible (take 0) \<and> s' = Held 0 \<or> b = Visible (take 1) \<and> s' = Held 1)
    \<or> (\<exists>v. s = Held v) \<and> e = LRel \<and> b = Visible rel \<and> s' = Free"
  unfolding model_finite_steps.takes_def[OF lock.model_finite_steps_axioms] fst_conv snd_conv lk_out
  by (cases s; cases e) (auto simp: lk_events_def lk_trans_def)

(* 探索は、Held 1 を記録しない。 *)
definition lk_nodes :: "(lloc \<times> lloc) set" where "lk_nodes = {(Free, Free), (Held 0, Held 0)}"

interpretation lock_search: symmetry_search
  lk_state_id lk_edges LStart lk_name lk_is_event UNIV "\<lambda>_. Op (list_all id) []"
  "[Free]" lk_events "\<lambda>_ _ _. True" "\<lambda>_ _ _. []" lk_trans
  lk_syms "\<lambda>_. [(lk_perm_state id, lk_perm_ev id), (lk_perm_state swap01, lk_perm_ev swap01)]"
  "\<lambda>s. (True, s)" lk_upd "\<lambda>f g h. f h" lk_nodes
proof unfold_locales
  have i: "(lk_perm_state id, lk_perm_ev id) \<in> lk_syms" by (rule lk_symsI) (simp add: admissible_def lk_sym_def)
  have w: "(lk_perm_state swap01, lk_perm_ev swap01) \<in> lk_syms" by (rule lk_symsI[OF lk_swap01])
  show "fst (True, s) \<and> (\<exists>(f, g) \<in> lk_syms. (f s, f (snd (True, s))) \<in> lk_nodes)" if "s \<in> set [Free]" for s
    using that by (intro conjI bexI[OF _ i]) (simp_all add: lk_nodes_def lk_perm_id)
  show "fst (lk_upd h b t') \<and> (\<exists>(f, g) \<in> lk_syms. (f t', f (snd (lk_upd h b t'))) \<in> lk_nodes)"
    if "(t, h) \<in> lk_nodes" "lk_step t (e, b) t'" for t h e b t'
  proof -
    from that(2) consider "t' = Free \<or> t' = Held 0" | "t' = Held 1" by (auto simp: lk_takes)
    then show ?thesis
    proof cases
      case 1 then show ?thesis using i by (intro conjI bexI[OF _ i]) (auto simp: lk_nodes_def lk_perm_id)
    next
      case 2 then show ?thesis by (intro conjI bexI[OF _ w]) (auto simp: lk_nodes_def swap01_def)
    qed
  qed
  show "\<exists>s w. s \<in> set [Free] \<and> lk_run s w \<and> end_of s w = t \<and> holds lk_upd (True, s) w \<and> snd (feed lk_upd (True, s) w) = h"
    if "(t, h) \<in> lk_nodes" for t h
  proof -
    from that consider "t = Free" "h = Free" | "t = Held 0" "h = Held 0" by (auto simp: lk_nodes_def)
    then show ?thesis
    proof cases
      case 1 then show ?thesis by (intro exI[of _ Free] exI[of _ "[]"]) simp
    next
      case 2 then show ?thesis by (intro exI[of _ Free] exI[of _ "[((LTake, Visible (take 0)), Held 0)]"]) (simp add: lk_takes)
    qed
  qed
qed (simp_all add: lk_holds lk_feed end_of_mapped)

(* 探索が記録しない Held 1 に、モデルは到達する。 *)
lemma left_out: "lk_run Free [((LTake, Visible (take 1)), Held 1)]" "\<forall>h. (Held 1, h) \<notin> lk_nodes"
  by (simp_all add: lk_takes lk_nodes_def)

end
