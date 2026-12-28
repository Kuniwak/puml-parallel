(* The bounded model checker's symmetry reduction (DRIVER_ja.md, SYMMETRY) keeps the verdict: when a search that makes it ends
   without finding a counterexample of the monitor, the model has none.
   Of the monitor, the proof assumes the two conditions on it: that of DEFS_ja.md on the symmetry judges (counterexample), and
   that of DRIVER_ja.md on the map of the auxiliary state (permute_reads).
   The other direction needs no proof: the search only takes transitions of the model, so a counterexample it finds is one.
   The theorem is about this reduction made alone, not together with those of Reduction_Proofs.
   ../../7/finite/drivers.py's symmetry_reduction makes an executable search of this form. *)
theory Symmetry_Reduction_Proofs imports Reduction_Proofs begin

(* モニターが、列 w を値 m から読み進めるあいだ、いつも真を返すこと。値 m の真偽値も真であることを含む。 *)
fun holds :: "('g \<Rightarrow> 'a event \<Rightarrow> 's \<Rightarrow> bool \<times> 'g) \<Rightarrow> bool \<times> 'g \<Rightarrow> ('edge_id, 'a, 's) path \<Rightarrow> bool" where
  "holds upd m [] \<longleftrightarrow> fst m"
| "holds upd m (((e, b), s) # w) \<longleftrightarrow> fst m \<and> holds upd (upd (snd m) b s) w"

lemma holds_fst: "holds upd m w \<Longrightarrow> fst m"
  by (cases "(upd, m, w)" rule: holds.cases) auto

lemma holds_append: "holds upd m (u @ w) \<longleftrightarrow> holds upd m u \<and> holds upd (feed upd m u) w"
  by (induction upd m u rule: holds.induct) (auto dest: holds_fst)

lemma holds_feed: "holds upd m w \<Longrightarrow> fst (feed upd m w)"
  using holds_append[of upd m w "[]"] by simp

(* 列のすべてのイベントとすべての状態に、対称変換 (f, g) を施した列。 *)
definition mapped :: "('s \<Rightarrow> 's) \<Rightarrow> ('a \<Rightarrow> 'a) \<Rightarrow> ('edge_id, 'a, 's) path \<Rightarrow> ('edge_id, 'a, 's) path" where
  "mapped f g = map (\<lambda>((e, b), s). ((e, map_event g b), f s))"

lemma mapped_simps [simp]: "mapped f g [] = []" "mapped f g (((e, b), s) # w) = ((e, map_event g b), f s) # mapped f g w"
  "mapped f g (u @ w) = mapped f g u @ mapped f g w"
  by (simp_all add: mapped_def)

(* モニターと補助の状態の変換子 permute、および対称性削減をした探索。
   bound は、DRIVER_ja.md のドライバーの事前条件3である。
   counterexample は、DEFS_ja.md の対称判定子の条件である：実行が反例であるのは、対称変換を施した実行が反例であるときに限る。
   permute_reads は、DRIVER_ja.md の補助の状態の変換子の事後条件である。
   nodes は、探索が記録した、状態と補助の状態の値の組の集合である。
   探索は、対称変換で変換できる組のうち、1つだけを記録する（starts、meets）。 *)
locale symmetry_search =
  model_finite_symmetry state_id edges start_edge edge_name is_event states
    guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite syms perms_finite
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and states :: "'s set"
    and guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite
    and syms :: "(('s \<Rightarrow> 's) \<times> ('a \<Rightarrow> 'a)) set" and perms_finite +
  fixes minit   :: "'s \<Rightarrow> bool \<times> 'g"                              (* モニターの初期化子 *)
    and upd     :: "'g \<Rightarrow> 'a event \<Rightarrow> 's \<Rightarrow> bool \<times> 'g"              (* モニターの更新子 *)
    and permute :: "('s \<Rightarrow> 's) \<Rightarrow> ('a \<Rightarrow> 'a) \<Rightarrow> 'g \<Rightarrow> 'g"         (* 補助の状態の変換子 *)
    and nodes   :: "('s \<times> 'g) set"
  assumes bound: "reach_finite s \<Longrightarrow> s \<in> states"
    and counterexample: "(f, g) \<in> syms \<Longrightarrow> s \<in> set init_finite \<Longrightarrow> run s w \<Longrightarrow>
      holds upd (minit (f s)) (mapped f g w) \<longleftrightarrow> holds upd (minit s) w"
    and permute_reads: "(f, g) \<in> syms \<Longrightarrow> s \<in> set init_finite \<Longrightarrow> run s w \<Longrightarrow>
      snd (feed upd (minit (f s)) (mapped f g w)) = permute f g (snd (feed upd (minit s) w))"
    (* 探索は、初期状態と、調べた遷移の遷移先とで、反例を見つけず、対称変換で変換した組を記録した。 *)
    and starts: "s \<in> set init_finite \<Longrightarrow> fst (minit s) \<and> (\<exists>(f, g) \<in> syms. (f s, permute f g (snd (minit s))) \<in> nodes)"
    and meets: "(t, h) \<in> nodes \<Longrightarrow> takes t (e, b) t' \<Longrightarrow>
      fst (upd h b t') \<and> (\<exists>(f, g) \<in> syms. (f t', permute f g (snd (upd h b t'))) \<in> nodes)"
    (* 記録した組は、反例でないモデルの実行を読んで得たものである。 *)
    and nodes_run: "(t, h) \<in> nodes \<Longrightarrow>
      \<exists>s w. s \<in> set init_finite \<and> run s w \<and> end_of s w = t \<and> holds upd (minit s) w \<and> snd (feed upd (minit s) w) = h"
begin

lemma init_reach: "s \<in> set init_finite \<Longrightarrow> reach_finite s" by (rule lts_reach.start)

(* 対称変換を施した遷移は、同じ辺の遷移である。 *)
lemma takes_mapped:
  assumes "(f, g) \<in> syms" "reach_finite s" "takes s (e, b) s'"
  shows "takes (f s) (e, map_event g b) (f s')"
proof -
  have s: "s \<in> states" by (rule bound[OF assms(2)])
  from assms(3) obtain t where o: "(state_id s, e, Some t) \<in> set edges" and b: "b \<in> set (events_finite e s)"
    and c: "guard_finite e s b" and s': "s' \<in> set (trans_finite e s b)" unfolding takes_def by auto
  show ?thesis unfolding takes_def
    using o b c s' state_id_perm[OF assms(1) s] events_perm[OF assms(1) s o] guard_perm[OF assms(1) s o b] trans_perm[OF assms(1) s o b c]
    by auto
qed

lemma run_mapped: "run s w \<Longrightarrow> (f, g) \<in> syms \<Longrightarrow> reach_finite s \<Longrightarrow> run (f s) (mapped f g w)"
proof (induction s w rule: run.induct)
  case (2 s l s' w)
  obtain e b where l: "l = (e, b)" by (cases l)
  show ?case using "2.IH" "2.prems" takes_mapped takes_reach by (auto simp: l)
qed simp

(* 実行 u の後に列 w を加えた実行が反例でないことは、対称変換を施した u の後の値から、変換した w を読んで確かめられる。 *)
lemma holds_back:
  assumes sym: "(f, g) \<in> syms" and s: "s \<in> set init_finite" and r: "run s (u @ w)" and u: "holds upd (minit s) u"
    and w: "holds upd (True, permute f g (snd (feed upd (minit s) u))) (mapped f g w)"
  shows "holds upd (feed upd (minit s) u) w"
proof -
  have ru: "run s u" using r by (simp add: run_append)
  have c: "holds upd (minit (f s)) (mapped f g u)" using counterexample[OF sym s ru] u by simp
  have "feed upd (minit (f s)) (mapped f g u) = (True, permute f g (snd (feed upd (minit s) u)))"
    using holds_feed[OF c] permute_reads[OF sym s ru] by (simp add: prod_eq_iff)
  hence "holds upd (minit (f s)) (mapped f g (u @ w))" using c w by (simp add: holds_append)
  thus ?thesis using counterexample[OF sym s r] by (simp add: holds_append)
qed

(* 記録した組からの実行は、どれも反例でない。 *)
lemma holds_from: "(t, h) \<in> nodes \<Longrightarrow> run t w \<Longrightarrow> holds upd (True, h) w"
proof (induction "length w" arbitrary: t h w)
  case (Suc n)
  then obtain e b t' w' where w: "w = ((e, b), t') # w'" by (cases w) auto
  have k: "takes t (e, b) t'" and r: "run t' w'" using Suc.prems(2) by (simp_all add: w)
  from meets[OF Suc.prems(1) k] obtain f g where ok: "fst (upd h b t')" and sym: "(f, g) \<in> syms"
    and n: "(f t', permute f g (snd (upd h b t'))) \<in> nodes" by blast
  from nodes_run[OF Suc.prems(1)] obtain s u where s: "s \<in> set init_finite" and u: "run s u" "end_of s u = t"
    "holds upd (minit s) u" "snd (feed upd (minit s) u) = h" by blast
  let ?u = "u @ [((e, b), t')]"
  have f: "feed upd (minit s) ?u = upd h b t'" using u(4) by (simp add: feed_append)
  have "reach_finite t'" using run_reach[OF init_reach[OF s] u(1)] u(2) takes_reach[OF _ k] by simp
  hence "holds upd (True, permute f g (snd (upd h b t'))) (mapped f g w')"
    using Suc.hyps(2) run_mapped[OF r sym] by (intro Suc.hyps(1)[OF _ n]) (simp_all add: w mapped_def)
  moreover have "run s (?u @ w')" using u(1,2) k r by (simp add: run_append)
  moreover have "holds upd (minit s) ?u" using u(3) ok holds_feed[OF u(3)] u(4) by (simp add: holds_append)
  ultimately have "holds upd (upd h b t') w'" using holds_back[OF sym s, of ?u w'] unfolding f by blast
  thus ?case by (simp add: w)
qed simp

(* 対称性削減をした探索が反例を見つけずに終わったとき、モデルのどの実行も反例でない。 *)
theorem symmetry_reduction_keeps_the_verdict:
  assumes s: "s \<in> set init_finite" and w: "run s w"
  shows "holds upd (minit s) w"
proof -
  from starts[OF s] obtain f g where ok: "fst (minit s)" and sym: "(f, g) \<in> syms" and n: "(f s, permute f g (snd (minit s))) \<in> nodes" by blast
  have "holds upd (True, permute f g (snd (minit s))) (mapped f g w)"
    by (rule holds_from[OF n run_mapped[OF w sym init_reach[OF s]]])
  thus ?thesis using holds_back[OF sym s, of "[]" w] w ok by simp
qed

end

end
