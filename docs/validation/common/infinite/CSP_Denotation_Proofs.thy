(* CSP の演算子の表示的意味との一致。
   CSP_Proofs の演算子は、遷移系から遷移系を作る操作的な定義である。
   CSP の文献（Roscoe, The Theory and Practice of Concurrency の安定失敗モデル）は、演算子を、
   トレースの集合と安定失敗の集合の上の関数として定める。この理論は、文献の関数を定義し、
   遷移系の上の演算子を施した結果のトレースと安定失敗が、もとの遷移系のトレースと安定失敗に
   文献の関数を施したものに等しいことを証明する。
   この理論の安定失敗は内部イベントを型に含むので、拒否集合が内部イベントを含まないという条件を、文献の式に加える。 *)
theory CSP_Denotation_Proofs imports CSP_Proofs Promotion_Proofs begin

(* 内部イベントを含まない集合：文献の拒否集合は、可視イベントと ✓ の集合である。 *)
definition no_tau :: "'a event set \<Rightarrow> bool" where "no_tau X \<longleftrightarrow> (\<forall>x. Tau x \<notin> X)"

section \<open>並行合成\<close>

(* 同期するイベント：S の可視イベントと ✓。 *)
definition sync_events :: "'a set \<Rightarrow> 'a event set" where "sync_events S = insert Tick (Visible ` S)"

(* 列の合成 s [|S|] t：merge S s t u は、u が s と t の合成の1つであることを表す。
   同期するイベントは両方の列から同時に取り、ほかのイベントは一方の列から取る。 *)
inductive merge :: "'a set \<Rightarrow> 'a event list \<Rightarrow> 'a event list \<Rightarrow> 'a event list \<Rightarrow> bool" for S where
  empty: "merge S [] [] []"
| both:  "e \<in> sync_events S \<Longrightarrow> merge S s t u \<Longrightarrow> merge S (e # s) (e # t) (e # u)"
| left:  "e \<notin> sync_events S \<Longrightarrow> merge S s t u \<Longrightarrow> merge S (e # s) t (e # u)"
| right: "e \<notin> sync_events S \<Longrightarrow> merge S s t u \<Longrightarrow> merge S s (e # t) (e # u)"

(* 並行合成のトレース。 *)
definition par_traces :: "'a set \<Rightarrow> 'a event list set \<Rightarrow> 'a event list set \<Rightarrow> 'a event list set" where
  "par_traces S T1 T2 = {u. \<exists>s \<in> T1. \<exists>t \<in> T2. merge S s t u}"

(* 並行合成の安定失敗：同期するイベントは一方が拒否すれば拒否し、ほかのイベントは両方が拒否するときに拒否する。 *)
definition par_failures :: "'a set \<Rightarrow> ('a event list \<times> 'a event set) set \<Rightarrow> ('a event list \<times> 'a event set) set \<Rightarrow> ('a event list \<times> 'a event set) set" where
  "par_failures S F1 F2 = {(u, Y \<union> Z) | u Y Z. Y - sync_events S = Z - sync_events S \<and>
     (\<exists>s t. (s, Y) \<in> F1 \<and> (t, Z) \<in> F2 \<and> merge S s t u)}"

lemma after_visible: "lts_after step s t s' \<Longrightarrow> e \<in> set t \<Longrightarrow> \<exists>a. e = Visible a"
  by (induction rule: lts_after.induct) auto

lemma after_no_tick: "lts_after step s t s' \<Longrightarrow> Tick \<notin> set t"
  using after_visible by fastforce

lemma after_Cons:
  assumes "lts_after step s (e # t) s'"
  obtains a s1 s2 where "e = Visible a" "lts_after step s [] s1" "step s1 e s2" "lts_after step s2 t s'"
proof -
  have "\<exists>a s1 s2. e = Visible a \<and> lts_after step s [] s1 \<and> step s1 e s2 \<and> lts_after step s2 t s'"
    using assms
  proof (induction s "e # t" s' rule: lts_after.induct)
    case (tau s x s1 s')
    then obtain a u v where a: "e = Visible a" "lts_after step s1 [] u" "step u e v" "lts_after step v t s'" by blast
    from lts_after.tau[of step, OF tau.hyps(1) a(2)] a show ?case by blast
  next
    case (vis s a s1 s')
    show ?case using vis.hyps lts_after.nil[of step s] by blast
  qed
  thus thesis using that by blast
qed

lemma merge_tick: "merge S s t u \<Longrightarrow> (Tick \<in> set s \<longleftrightarrow> Tick \<in> set u) \<and> (Tick \<in> set t \<longleftrightarrow> Tick \<in> set u)"
  by (induction rule: merge.induct) (auto simp: sync_events_def)

lemma merge_snoc: "merge S s t u \<Longrightarrow> merge S (s @ [Tick]) (t @ [Tick]) (u @ [Tick])"
  by (induction rule: merge.induct) (auto intro: merge.intros simp: sync_events_def)

lemma merge_snocD:
  assumes "merge S s' t' u" "s' = s @ [Tick]" "t' = t @ [Tick]" "Tick \<notin> set s" "Tick \<notin> set t"
  shows "\<exists>v. u = v @ [Tick] \<and> merge S s t v"
  using assms
proof (induction arbitrary: s t rule: merge.induct)
  case empty thus ?case by simp
next
  case (both e s0 t0 u)
  show ?case
  proof (cases "e = Tick")
    case True
    have "s = []" using both.prems(1,3) True by (cases s) auto
    moreover have "t = []" using both.prems(2,4) True by (cases t) auto
    ultimately have "s = [] \<and> t = []" by simp
    moreover from this have "merge S [] [] u" using both by simp
    hence "u = []" by (cases rule: merge.cases) simp_all
    ultimately show ?thesis using True by (auto intro: merge.empty)
  next
    case False
    obtain s1 where s1: "s = e # s1" using both.prems(1) False by (cases s) simp_all
    obtain t1 where t1: "t = e # t1" using both.prems(2) False by (cases t) simp_all
    note * = s1 t1
    with both.IH[of s1 t1] both.prems obtain v where "u = v @ [Tick]" "merge S s1 t1 v" by auto
    thus ?thesis using * both.hyps(1) by (auto intro: merge.both)
  qed
next
  case (left e s0 t0 u)
  hence "e \<noteq> Tick" by (auto simp: sync_events_def)
  then obtain s1 where *: "s = e # s1" using left.prems by (cases s) auto
  with left.IH[of s1 t] left.prems obtain v where "u = v @ [Tick]" "merge S s1 t v" by auto
  thus ?case using * left.hyps(1) by (auto intro: merge.left)
next
  case (right e s0 t0 u)
  hence "e \<noteq> Tick" by (auto simp: sync_events_def)
  then obtain t1 where *: "t = e # t1" using right.prems by (cases t) auto
  with right.IH[of s t1] right.prems obtain v where "u = v @ [Tick]" "merge S s t1 v" by auto
  thus ?case using * right.hyps(1) by (auto intro: merge.right)
qed

lemma after_tau_left: "lts_after step1 p t p' \<Longrightarrow> t = [] \<Longrightarrow> lts_after (lts_par S step1 step2) (p, q) [] (p', q)"
proof (induction rule: lts_after.induct)
  case (nil s) show ?case by (rule lts_after.nil)
next
  case (tau s x s' t s'')
  have "lts_par S step1 step2 (s, q) (Tau x) (s', q)" using tau.hyps(1) by (simp add: lts_par_def)
  from lts_after.tau[of "lts_par S step1 step2", OF this tau.IH[OF tau.prems]] show ?case .
qed simp

lemma after_tau_right: "lts_after step2 q t q' \<Longrightarrow> t = [] \<Longrightarrow> lts_after (lts_par S step1 step2) (p, q) [] (p, q')"
proof (induction rule: lts_after.induct)
  case (nil s) show ?case by (rule lts_after.nil)
next
  case (tau s x s' t s'')
  have "lts_par S step1 step2 (p, s) (Tau x) (p, s')" using tau.hyps(1) by (simp add: lts_par_def)
  from lts_after.tau[of "lts_par S step1 step2", OF this tau.IH[OF tau.prems]] show ?case .
qed simp

lemma after_step: "lts_after step s [] s1 \<Longrightarrow> step s1 (Visible a) s2 \<Longrightarrow> lts_after step s2 t s' \<Longrightarrow> lts_after step s (Visible a # t) s'"
  using after_append[of step s "[]" s1 "Visible a # t" s'] by (auto intro: lts_after.vis)

(* 並行合成の動作は、両側の動作の合成である。 *)
lemma par_afterI:
  assumes "merge S s t u" "lts_after step1 p s p'" "lts_after step2 q t q'"
  shows "lts_after (lts_par S step1 step2) (p, q) u (p', q')"
  using assms
proof (induction arbitrary: p q rule: merge.induct)
  case empty
  show ?case using after_append[OF after_tau_left[OF empty(1) refl] after_tau_right[OF empty(2) refl]] by simp
next
  case (both e s t u)
  from after_Cons[OF both.prems(1)] obtain a p1 p2 where a: "e = Visible a" "lts_after step1 p [] p1" "step1 p1 e p2" "lts_after step1 p2 s p'" .
  from after_Cons[OF both.prems(2)] obtain b q1 q2 where b: "e = Visible b" "lts_after step2 q [] q1" "step2 q1 e q2" "lts_after step2 q2 t q'" .
  have 1: "lts_after (lts_par S step1 step2) (p, q) [] (p1, q1)"
    using after_append[OF after_tau_left[OF a(2) refl] after_tau_right[OF b(2) refl]] by simp
  have 2: "lts_par S step1 step2 (p1, q1) (Visible a) (p2, q2)" using a b both.hyps(1) by (auto simp: lts_par_def sync_events_def)
  show ?case unfolding a(1) by (rule after_step[OF 1 2 both.IH[OF a(4) b(4)]])
next
  case (left e s t u)
  from after_Cons[OF left.prems(1)] obtain a p1 p2 where a: "e = Visible a" "lts_after step1 p [] p1" "step1 p1 e p2" "lts_after step1 p2 s p'" .
  have 2: "lts_par S step1 step2 (p1, q) (Visible a) (p2, q)" using a left.hyps(1) by (auto simp: lts_par_def sync_events_def)
  show ?case unfolding a(1) by (rule after_step[OF after_tau_left[OF a(2) refl] 2 left.IH[OF a(4) left.prems(2)]])
next
  case (right e s t u)
  from after_Cons[OF right.prems(2)] obtain a q1 q2 where a: "e = Visible a" "lts_after step2 q [] q1" "step2 q1 e q2" "lts_after step2 q2 t q'" .
  have 2: "lts_par S step1 step2 (p, q1) (Visible a) (p, q2)" using a right.hyps(1) by (auto simp: lts_par_def sync_events_def)
  show ?case unfolding a(1) by (rule after_step[OF after_tau_right[OF a(2) refl] 2 right.IH[OF right.prems(1) a(4)]])
qed

lemma par_afterD:
  assumes "lts_after (lts_par S step1 step2) c u c'"
  shows "\<exists>s t. lts_after step1 (fst c) s (fst c') \<and> lts_after step2 (snd c) t (snd c') \<and> merge S s t u"
  using assms
proof (induction rule: lts_after.induct)
  case (nil c) show ?case by (blast intro: lts_after.nil merge.empty)
next
  case (tau c x c1 u c')
  from tau.IH obtain s t where st: "lts_after step1 (fst c1) s (fst c')" "lts_after step2 (snd c1) t (snd c')" "merge S s t u" by blast
  from tau.hyps(1) consider "step1 (fst c) (Tau x) (fst c1)" "snd c1 = snd c" | "step2 (snd c) (Tau x) (snd c1)" "fst c1 = fst c"
    unfolding lts_par_def by blast
  thus ?case
  proof cases
    case 1 thus ?thesis using st lts_after.tau[of step1, OF 1(1) st(1)] by auto
  next
    case 2 thus ?thesis using st lts_after.tau[of step2, OF 2(1) st(2)] by auto
  qed
next
  case (vis c a c1 u c')
  from vis.IH obtain s t where st: "lts_after step1 (fst c1) s (fst c')" "lts_after step2 (snd c1) t (snd c')" "merge S s t u" by blast
  from vis.hyps(1) consider "a \<in> S" "step1 (fst c) (Visible a) (fst c1)" "step2 (snd c) (Visible a) (snd c1)"
    | "a \<notin> S" "step1 (fst c) (Visible a) (fst c1)" "snd c1 = snd c" | "a \<notin> S" "step2 (snd c) (Visible a) (snd c1)" "fst c1 = fst c"
    unfolding lts_par_def by blast
  thus ?case
  proof cases
    case 1
    have "merge S (Visible a # s) (Visible a # t) (Visible a # u)" using 1 st(3) by (auto intro: merge.both simp: sync_events_def)
    thus ?thesis using lts_after.vis[of step1, OF 1(2) st(1)] lts_after.vis[of step2, OF 1(3) st(2)] by blast
  next
    case 2
    have "merge S (Visible a # s) t (Visible a # u)" using 2 st(3) by (auto intro: merge.left simp: sync_events_def)
    thus ?thesis using lts_after.vis[of step1, OF 2(2) st(1)] st(2) 2(3) by auto
  next
    case 3
    have "merge S s (Visible a # t) (Visible a # u)" using 3 st(3) by (auto intro: merge.right simp: sync_events_def)
    thus ?thesis using lts_after.vis[of step2, OF 3(2) st(2)] st(1) 3(3) by auto
  qed
qed

lemma tracesE:
  assumes "u \<in> lts_traces init step term"
  obtains (run) s0 s where "init s0" "lts_after step s0 u s"
    | (tick) t s0 s where "u = t @ [Tick]" "init s0" "lts_after step s0 t s" "term s"
  using assms unfolding lts_traces_def by blast

lemma tracesI:
  "init s0 \<Longrightarrow> lts_after step s0 t s \<Longrightarrow> u = t \<or> u = t @ [Tick] \<and> term s \<Longrightarrow> u \<in> lts_traces init step term"
  unfolding lts_traces_def by blast

(* 並行合成のトレースは、文献の式に等しい。 *)
theorem par_traces_denotation:
  "lts_traces (lts_both init1 init2) (lts_par S step1 step2) (lts_both term1 term2)
   = par_traces S (lts_traces init1 step1 term1) (lts_traces init2 step2 term2)" (is "?L = ?R")
proof (intro equalityI subsetI)
  fix u assume "u \<in> ?L"
  then obtain v c0 c where i: "lts_both init1 init2 c0" "lts_after (lts_par S step1 step2) c0 v c"
    and u: "u = v \<or> u = v @ [Tick] \<and> lts_both term1 term2 c" by (cases rule: tracesE) blast+
  from par_afterD[OF i(2)] obtain s t where a: "lts_after step1 (fst c0) s (fst c)" "lts_after step2 (snd c0) t (snd c)" "merge S s t v" by blast
  from i(1) have j: "init1 (fst c0)" "init2 (snd c0)" by (simp_all add: lts_both_def)
  from u show "u \<in> ?R"
  proof
    assume "u = v"
    moreover have "s \<in> lts_traces init1 step1 term1" by (rule tracesI[OF _ a(1)]) (simp_all add: j)
    moreover have "t \<in> lts_traces init2 step2 term2" by (rule tracesI[OF _ a(2)]) (simp_all add: j)
    ultimately show ?thesis unfolding par_traces_def using a(3) by blast
  next
    assume e: "u = v @ [Tick] \<and> lts_both term1 term2 c"
    have "s @ [Tick] \<in> lts_traces init1 step1 term1" by (rule tracesI[OF _ a(1)]) (use e j in \<open>simp_all add: lts_both_def\<close>)
    moreover have "t @ [Tick] \<in> lts_traces init2 step2 term2" by (rule tracesI[OF _ a(2)]) (use e j in \<open>simp_all add: lts_both_def\<close>)
    ultimately show ?thesis unfolding par_traces_def using e merge_snoc[OF a(3)] by blast
  qed
next
  fix u assume "u \<in> ?R"
  then obtain s t where st: "s \<in> lts_traces init1 step1 term1" "t \<in> lts_traces init2 step2 term2" "merge S s t u" unfolding par_traces_def by blast
  from st(1) obtain s' p0 p where p: "init1 p0" "lts_after step1 p0 s' p" "s = s' \<or> s = s' @ [Tick] \<and> term1 p" by (cases rule: tracesE) blast+
  from st(2) obtain t' q0 q where q: "init2 q0" "lts_after step2 q0 t' q" "t = t' \<or> t = t' @ [Tick] \<and> term2 q" by (cases rule: tracesE) blast+
  note n = after_no_tick[OF p(2)] after_no_tick[OF q(2)]
  have i: "lts_both init1 init2 (p0, q0)" using p(1) q(1) by (simp add: lts_both_def)
  from p(3) q(3) merge_tick[OF st(3)] n consider "s = s'" "t = t'" | "s = s' @ [Tick]" "t = t' @ [Tick]" "term1 p" "term2 q" by auto
  thus "u \<in> ?L"
  proof cases
    case 1 show ?thesis by (rule tracesI[OF _ par_afterI[OF st(3)[unfolded 1] p(2) q(2)]]) (simp_all add: i)
  next
    case 2
    from merge_snocD[OF st(3) 2(1,2) n] obtain v where v: "u = v @ [Tick]" "merge S s' t' v" by blast
    show ?thesis by (rule tracesI[OF _ par_afterI[OF v(2) p(2) q(2)]]) (use i in \<open>simp_all add: v(1) lts_both_def 2\<close>)
  qed
qed

lemma failuresE:
  assumes "(u, X) \<in> lts_failures init step term"
  obtains (refuse) s0 s where "init s0" "lts_after step s0 u s" "lts_refuses step term s X"
    | (may_end) s0 s where "init s0" "lts_after step s0 u s" "term s" "Tick \<notin> X" "no_tau X"
    | (ended) t s0 s where "u = t @ [Tick]" "init s0" "lts_after step s0 t s" "term s" "no_tau X"
  using assms unfolding lts_failures_def no_tau_def by blast

(* 終了しうる状態がほかの遷移をもたないとき、安定失敗は2種類になる。 *)
lemma failures_aloneE:
  assumes "ends_alone step term" "(u, X) \<in> lts_failures init step term"
  obtains (refuse) s0 s where "init s0" "lts_after step s0 u s" "lts_refuses step term s X"
    | (ended) t s0 s where "u = t @ [Tick]" "init s0" "lts_after step s0 t s" "term s" "no_tau X"
  using assms(2) by (cases rule: failuresE) (use ends_alone_refuses[OF assms(1)] that in \<open>auto simp: no_tau_def\<close>)

(* 並行合成が起こせるイベント。 *)
lemma par_can_visible:
  "(\<exists>c. lts_par S step1 step2 (p, q) (Visible a) c) \<longleftrightarrow>
     (if a \<in> S then (\<exists>p'. step1 p (Visible a) p') \<and> (\<exists>q'. step2 q (Visible a) q')
      else (\<exists>p'. step1 p (Visible a) p') \<or> (\<exists>q'. step2 q (Visible a) q'))"
  by (cases "a \<in> S") (simp_all add: lts_par_def split_paired_Ex ex_disj_distrib)

lemma par_stable: "lts_stable (lts_par S step1 step2) (p, q) \<longleftrightarrow> lts_stable step1 p \<and> lts_stable step2 q"
  unfolding lts_stable_def by (simp add: lts_par_def split_paired_Ex ex_disj_distrib)

lemma par_refuses_split:
  assumes r: "lts_refuses (lts_par S step1 step2) (lts_both term1 term2) (p, q) X"
  shows "\<exists>Y Z. X = Y \<union> Z \<and> Y - sync_events S = Z - sync_events S \<and> lts_refuses step1 term1 p Y \<and> lts_refuses step2 term2 q Z"
proof -
  define r1 where "r1 e \<longleftrightarrow> (e = Tick \<longrightarrow> \<not> term1 p) \<and> (\<forall>a. e = Visible a \<longrightarrow> \<not> (\<exists>p'. step1 p (Visible a) p'))" for e
  define r2 where "r2 e \<longleftrightarrow> (e = Tick \<longrightarrow> \<not> term2 q) \<and> (\<forall>a. e = Visible a \<longrightarrow> \<not> (\<exists>q'. step2 q (Visible a) q'))" for e
  let ?Y = "{e \<in> X. r1 e}" and ?Z = "{e \<in> X. r2 e}"
  from r have st: "lts_stable step1 p" "lts_stable step2 q" and nt: "\<forall>x. Tau x \<notin> X" and tk: "Tick \<in> X \<longrightarrow> \<not> (term1 p \<and> term2 q)"
    and vs: "\<And>a. Visible a \<in> X \<Longrightarrow> \<not> (\<exists>c. lts_par S step1 step2 (p, q) (Visible a) c)"
    unfolding lts_refuses_def par_stable by (simp_all add: lts_both_def)
  have o: "r1 e \<and> r2 e" if "e \<in> X" "e \<notin> sync_events S" for e
  proof (cases e)
    case (Visible a)
    hence "a \<notin> S" using that(2) by (auto simp: sync_events_def)
    thus ?thesis using vs[of a, unfolded par_can_visible] that(1) Visible by (simp add: r1_def r2_def)
  qed (use that nt in \<open>auto simp: sync_events_def\<close>)
  have s: "r1 e \<or> r2 e" if "e \<in> X" for e
  proof (cases e)
    case (Visible a) thus ?thesis using that vs[of a, unfolded par_can_visible] by (simp add: r1_def r2_def split: if_splits)
  qed (use that nt tk in \<open>auto simp: r1_def r2_def\<close>)
  have "X = ?Y \<union> ?Z" using s by blast
  moreover have "?Y - sync_events S = ?Z - sync_events S" using o by blast
  moreover have "lts_refuses step1 term1 p ?Y" "lts_refuses step2 term2 q ?Z"
    unfolding lts_refuses_def by (simp_all add: st nt r1_def r2_def)
  ultimately show ?thesis by blast
qed

lemma par_refuses_join:
  assumes d: "Y - sync_events S = Z - sync_events S" and r: "lts_refuses step1 term1 p Y" "lts_refuses step2 term2 q Z"
  shows "lts_refuses (lts_par S step1 step2) (lts_both term1 term2) (p, q) (Y \<union> Z)"
proof -
  have o: "Visible a \<in> Y \<and> Visible a \<in> Z" if "a \<notin> S" "Visible a \<in> Y \<union> Z" for a
  proof -
    have "Visible a \<notin> sync_events S" using that(1) by (auto simp: sync_events_def)
    thus ?thesis using that(2) d by blast
  qed
  have "\<not> (\<exists>c. lts_par S step1 step2 (p, q) (Visible a) c)" if "Visible a \<in> Y \<union> Z" for a
  proof -
    have y: "\<not> (\<exists>p'. step1 p (Visible a) p')" if "Visible a \<in> Y" using r(1) that unfolding lts_refuses_def by blast
    have z: "\<not> (\<exists>q'. step2 q (Visible a) q')" if "Visible a \<in> Z" using r(2) that unfolding lts_refuses_def by blast
    show ?thesis
    proof (cases "a \<in> S")
      case True
      from that have "Visible a \<in> Y \<or> Visible a \<in> Z" by simp
      thus ?thesis unfolding par_can_visible by (elim disjE) (simp_all only: True y z if_True simp_thms not_False_eq_True)
    next
      case False
      from o[OF this that] show ?thesis unfolding par_can_visible by (simp only: False y z if_False simp_thms not_False_eq_True)
    qed
  qed
  moreover have "Tick \<in> Y \<union> Z \<Longrightarrow> \<not> lts_both term1 term2 (p, q)" "\<forall>x. Tau x \<notin> Y \<union> Z" "lts_stable step1 p" "lts_stable step2 q"
    using r unfolding lts_refuses_def lts_both_def by auto
  ultimately show ?thesis unfolding lts_refuses_def par_stable by blast
qed

(* 終了しうる状態がほかの遷移をもたないとき、並行合成の安定失敗は、文献の式に等しい。 *)
theorem par_failures_denotation:
  assumes e: "ends_alone step1 term1" "ends_alone step2 term2"
  shows "lts_failures (lts_both init1 init2) (lts_par S step1 step2) (lts_both term1 term2)
       = par_failures S (lts_failures init1 step1 term1) (lts_failures init2 step2 term2)" (is "?L = ?R")
proof (rule equalityI; rule subrelI)
  fix u X assume "(u, X) \<in> ?L"
  with par_ends_alone[OF e] show "(u, X) \<in> ?R"
  proof (cases rule: failures_aloneE)
    case (refuse c0 c)
    from par_afterD[OF refuse(2)] obtain s t where a: "lts_after step1 (fst c0) s (fst c)" "lts_after step2 (snd c0) t (snd c)" "merge S s t u" by blast
    from par_refuses_split[of S step1 step2 term1 term2 "fst c" "snd c" X] refuse(3) obtain Y Z where
      r: "X = Y \<union> Z" "Y - sync_events S = Z - sync_events S" "lts_refuses step1 term1 (fst c) Y" "lts_refuses step2 term2 (snd c) Z" by auto
    have "(s, Y) \<in> lts_failures init1 step1 term1" "(t, Z) \<in> lts_failures init2 step2 term2"
      using refuse(1) r(3,4) by (auto simp: lts_both_def intro: failuresI[OF _ a(1)] failuresI[OF _ a(2)])
    thus ?thesis unfolding par_failures_def using r(1,2) a(3) by blast
  next
    case (ended v c0 c)
    from par_afterD[OF ended(3)] obtain s t where a: "lts_after step1 (fst c0) s (fst c)" "lts_after step2 (snd c0) t (snd c)" "merge S s t v" by blast
    have "(s @ [Tick], X) \<in> lts_failures init1 step1 term1" "(t @ [Tick], X) \<in> lts_failures init2 step2 term2"
      using ended(2,4,5) by (auto simp: lts_both_def no_tau_def intro: failuresI[OF _ a(1)] failuresI[OF _ a(2)])
    hence "(u, X \<union> X) \<in> ?R" unfolding par_failures_def ended(1) using merge_snoc[OF a(3)] by blast
    thus ?thesis by simp
  qed
next
  fix u X assume "(u, X) \<in> ?R"
  then obtain s t Y Z where X: "X = Y \<union> Z" "Y - sync_events S = Z - sync_events S" and m: "merge S s t u"
    and f: "(s, Y) \<in> lts_failures init1 step1 term1" "(t, Z) \<in> lts_failures init2 step2 term2" unfolding par_failures_def by blast
  from f(1) obtain s' p0 p where p: "init1 p0" "lts_after step1 p0 s' p"
    "s = s' \<and> lts_refuses step1 term1 p Y \<or> s = s' @ [Tick] \<and> term1 p \<and> no_tau Y" by (cases rule: failures_aloneE[OF e(1)]) blast+
  from f(2) obtain t' q0 q where q: "init2 q0" "lts_after step2 q0 t' q"
    "t = t' \<and> lts_refuses step2 term2 q Z \<or> t = t' @ [Tick] \<and> term2 q \<and> no_tau Z" by (cases rule: failures_aloneE[OF e(2)]) blast+
  note n = after_no_tick[OF p(2)] after_no_tick[OF q(2)]
  have i: "lts_both init1 init2 (p0, q0)" using p(1) q(1) by (simp add: lts_both_def)
  from p(3) q(3) merge_tick[OF m] n consider "s = s'" "t = t'" "lts_refuses step1 term1 p Y" "lts_refuses step2 term2 q Z"
    | "s = s' @ [Tick]" "t = t' @ [Tick]" "term1 p" "term2 q" "no_tau Y" "no_tau Z" by auto
  thus "(u, X) \<in> ?L"
  proof cases
    case 1
    show ?thesis by (rule failuresI[OF _ par_afterI[OF m[unfolded 1(1,2)] p(2) q(2)]]) (simp_all add: i X(1) par_refuses_join[OF X(2) 1(3,4)])
  next
    case 2
    from merge_snocD[OF m 2(1,2) n] obtain v where v: "u = v @ [Tick]" "merge S s' t' v" by blast
    show ?thesis by (rule failuresI[OF _ par_afterI[OF v(2) p(2) q(2)]]) (use i v(1) 2 X(1) in \<open>simp_all add: lts_both_def no_tau_def\<close>)
  qed
qed

section \<open>隠蔽\<close>

(* 列から、H の可視イベントを除いた列。 *)
definition hide_trace :: "'a set \<Rightarrow> 'a event list \<Rightarrow> 'a event list" where
  "hide_trace H t = filter (\<lambda>e. e \<notin> Visible ` H) t"

(* 隠蔽のトレースと安定失敗：隠蔽した後に X を拒否するのは、隠蔽する前に X と H のすべてを拒否するときである。 *)
definition hide_traces :: "'a set \<Rightarrow> 'a event list set \<Rightarrow> 'a event list set" where
  "hide_traces H T = hide_trace H ` T"

definition hide_failures :: "'a set \<Rightarrow> ('a event list \<times> 'a event set) set \<Rightarrow> ('a event list \<times> 'a event set) set" where
  "hide_failures H F = {(hide_trace H t, X) | t X. (t, X \<union> Visible ` H) \<in> F}"

lemma hide_afterI: "lts_after step s t s' \<Longrightarrow> lts_after (lts_hide H step) s (hide_trace H t) s'"
proof (induction rule: lts_after.induct)
  case (nil s) show ?case by (simp add: hide_trace_def lts_after.nil)
next
  case (tau s x s1 t s')
  have "lts_hide H step s (Tau x) s1" unfolding lts_relabel_def by (rule exI[of _ "Tau x"]) (simp add: tau.hyps(1))
  from lts_after.tau[of "lts_hide H step", OF this tau.IH] show ?case .
next
  case (vis s a s1 t s')
  have st: "lts_hide H step s (hide_event H (Visible a)) s1" unfolding lts_relabel_def using vis.hyps(1) by blast
  show ?case
  proof (cases "a \<in> H")
    case True
    with st have "lts_hide H step s (Tau (Some a)) s1" by simp
    from lts_after.tau[of "lts_hide H step", OF this vis.IH] show ?thesis using True by (simp add: hide_trace_def)
  next
    case False
    with st have "lts_hide H step s (Visible a) s1" by simp
    from lts_after.vis[of "lts_hide H step", OF this vis.IH] show ?thesis using False by (auto simp: hide_trace_def)
  qed
qed

lemma hide_afterD: "lts_after (lts_hide H step) s u s' \<Longrightarrow> \<exists>t. u = hide_trace H t \<and> lts_after step s t s'"
proof (induction rule: lts_after.induct)
  case (nil s) show ?case by (rule exI[of _ "[]"]) (simp add: hide_trace_def lts_after.nil)
next
  case (tau s x s1 u s')
  from tau.IH obtain t where t: "u = hide_trace H t" "lts_after step s1 t s'" by blast
  from tau.hyps(1) obtain b where b: "Tau x = hide_event H b" "step s b s1" unfolding lts_relabel_def by blast
  show ?case
  proof (cases b)
    case (Visible a)
    hence "a \<in> H" using b(1) by (auto split: if_splits)
    thus ?thesis using t lts_after.vis[of step, OF b(2)[unfolded Visible] t(2)] by (intro exI[of _ "Visible a # t"]) (simp add: hide_trace_def)
  next
    case (Tau y) thus ?thesis using t lts_after.tau[of step, OF b(2)[unfolded Tau] t(2)] by blast
  qed (use b(1) in simp)
next
  case (vis s a s1 u s')
  from vis.IH obtain t where t: "u = hide_trace H t" "lts_after step s1 t s'" by blast
  from vis.hyps(1) obtain b where b: "Visible a = hide_event H b" "step s b s1" unfolding lts_relabel_def by blast
  hence c: "b = Visible a" "a \<notin> H" by (cases b; auto split: if_splits)+
  show ?case using t c lts_after.vis[of step, OF b(2)[unfolded c(1)] t(2)] by (intro exI[of _ "Visible a # t"]) (auto simp: hide_trace_def)
qed

lemma hide_snoc: "hide_trace H (t @ [Tick]) = hide_trace H t @ [Tick]" by (auto simp: hide_trace_def)

theorem hide_traces_denotation:
  "lts_traces init (lts_hide H step) term = hide_traces H (lts_traces init step term)" (is "?L = ?R")
proof (intro equalityI subsetI)
  fix u assume "u \<in> ?L"
  then obtain v s0 s where i: "init s0" "lts_after (lts_hide H step) s0 v s" "u = v \<or> u = v @ [Tick] \<and> term s" by (cases rule: tracesE) blast+
  from hide_afterD[OF i(2)] obtain t where t: "v = hide_trace H t" "lts_after step s0 t s" by blast
  have "t \<in> lts_traces init step term" "term s \<Longrightarrow> t @ [Tick] \<in> lts_traces init step term" by (rule tracesI[OF _ t(2)]; simp add: i(1))+
  thus "u \<in> ?R" unfolding hide_traces_def using i(3) t(1) hide_snoc[of H t] by (metis imageI)
next
  fix u assume "u \<in> ?R"
  then obtain t where t: "u = hide_trace H t" "t \<in> lts_traces init step term" unfolding hide_traces_def by blast
  from t(2) show "u \<in> ?L"
  proof (cases rule: tracesE)
    case (run s0 s) show ?thesis by (rule tracesI[OF _ hide_afterI[OF run(2)]]) (simp_all add: run(1) t(1))
  next
    case (tick t' s0 s) show ?thesis by (rule tracesI[OF _ hide_afterI[OF tick(3)]]) (simp_all add: tick(2) t(1) tick(1,4) hide_snoc)
  qed
qed

lemma hide_refuses: "lts_refuses (lts_hide H step) term s X \<longleftrightarrow> lts_refuses step term s (X \<union> Visible ` H)"
proof -
  have t: "(\<exists>x s'. lts_hide H step s (Tau x) s') \<longleftrightarrow> (\<exists>x s'. step s (Tau x) s') \<or> (\<exists>a \<in> H. \<exists>s'. step s (Visible a) s')"
  proof
    assume "\<exists>x s'. lts_hide H step s (Tau x) s'"
    then obtain x s' b where "Tau x = hide_event H b" "step s b s'" unfolding lts_relabel_def by blast
    thus "(\<exists>x s'. step s (Tau x) s') \<or> (\<exists>a \<in> H. \<exists>s'. step s (Visible a) s')" by (cases b) (auto split: if_splits)
  next
    assume "(\<exists>x s'. step s (Tau x) s') \<or> (\<exists>a \<in> H. \<exists>s'. step s (Visible a) s')"
    then obtain b x s' where "hide_event H b = Tau x" "step s b s'" by (metis hide_event.simps(1,2))
    thus "\<exists>x s'. lts_hide H step s (Tau x) s'" unfolding lts_relabel_def by metis
  qed
  have v: "lts_hide H step s (Visible a) s' \<longleftrightarrow> a \<notin> H \<and> step s (Visible a) s'" for a s'
  proof
    assume "lts_hide H step s (Visible a) s'"
    then obtain b where "Visible a = hide_event H b" "step s b s'" unfolding lts_relabel_def by blast
    thus "a \<notin> H \<and> step s (Visible a) s'" by (cases b) (auto split: if_splits)
  next
    assume "a \<notin> H \<and> step s (Visible a) s'"
    thus "lts_hide H step s (Visible a) s'" unfolding lts_relabel_def by (intro exI[of _ "Visible a"]) simp
  qed
  show ?thesis unfolding lts_refuses_def lts_stable_def t v by blast
qed

theorem hide_failures_denotation:
  "lts_failures init (lts_hide H step) term = hide_failures H (lts_failures init step term)" (is "?L = ?R")
proof (rule equalityI; rule subrelI)
  fix u X assume "(u, X) \<in> ?L"
  then obtain v s0 s where i: "init s0" "lts_after (lts_hide H step) s0 v s"
    "u = v \<and> lts_refuses (lts_hide H step) term s X \<or> u = v \<and> term s \<and> Tick \<notin> X \<and> no_tau X \<or> u = v @ [Tick] \<and> term s \<and> no_tau X"
    by (cases rule: failuresE) blast+
  from hide_afterD[OF i(2)] obtain t where t: "v = hide_trace H t" "lts_after step s0 t s" by blast
  have "\<exists>t'. u = hide_trace H t' \<and> (t', X \<union> Visible ` H) \<in> lts_failures init step term" using i(3)
  proof (elim disjE conjE)
    assume "u = v" "lts_refuses (lts_hide H step) term s X"
    thus ?thesis using t(1) by (intro exI[of _ t] conjI failuresI[OF _ t(2)]) (simp_all add: i(1) hide_refuses)
  next
    assume "u = v" "term s" "Tick \<notin> X" "no_tau X"
    thus ?thesis using t(1) by (intro exI[of _ t] conjI failuresI[OF _ t(2)]) (auto simp: i(1) no_tau_def)
  next
    assume "u = v @ [Tick]" "term s" "no_tau X"
    thus ?thesis using t(1) by (intro exI[of _ "t @ [Tick]"] conjI failuresI[OF _ t(2)]) (auto simp: i(1) no_tau_def hide_snoc)
  qed
  thus "(u, X) \<in> ?R" unfolding hide_failures_def by blast
next
  fix u X assume "(u, X) \<in> ?R"
  then obtain t where t: "u = hide_trace H t" "(t, X \<union> Visible ` H) \<in> lts_failures init step term" unfolding hide_failures_def by blast
  from t(2) show "(u, X) \<in> ?L"
  proof (cases rule: failuresE)
    case (refuse s0 s) show ?thesis by (rule failuresI[OF _ hide_afterI[OF refuse(2)]]) (simp_all add: refuse(1) t(1) hide_refuses refuse(3))
  next
    case (may_end s0 s) show ?thesis by (rule failuresI[OF _ hide_afterI[OF may_end(2)]]) (use may_end t(1) in \<open>auto simp: no_tau_def\<close>)
  next
    case (ended t' s0 s) show ?thesis by (rule failuresI[OF _ hide_afterI[OF ended(3)]]) (use ended t(1) in \<open>auto simp: no_tau_def hide_snoc\<close>)
  qed
qed

section \<open>改名\<close>

(* 改名のトレースと安定失敗。f による改名が X を拒否するのは、もとが X の逆像を拒否するときである。 *)
definition rename_traces :: "('a \<Rightarrow> 'b) \<Rightarrow> 'a event list set \<Rightarrow> 'b event list set" where
  "rename_traces f T = map (map_event f) ` T"

definition rename_failures :: "('a \<Rightarrow> 'b) \<Rightarrow> ('a event list \<times> 'a event set) set \<Rightarrow> ('b event list \<times> 'b event set) set" where
  "rename_failures f F = {(map (map_event f) t, X) | t X. no_tau X \<and> (t, map_event f -` X) \<in> F}"

lemma rename_step_event:
  "lts_rename f step s (Visible c) s' \<longleftrightarrow> (\<exists>a. c = f a \<and> step s (Visible a) s')"
  "lts_rename f step s (Tau y) s' \<longleftrightarrow> (\<exists>x. y = map_option f x \<and> step s (Tau x) s')"
proof -
  have "Visible c = map_event f b \<longleftrightarrow> (\<exists>a. b = Visible a \<and> c = f a)" for b by (cases b) auto
  thus "lts_rename f step s (Visible c) s' \<longleftrightarrow> (\<exists>a. c = f a \<and> step s (Visible a) s')" unfolding lts_relabel_def by auto
  have "Tau y = map_event f b \<longleftrightarrow> (\<exists>x. b = Tau x \<and> y = map_option f x)" for b by (cases b) auto
  thus "lts_rename f step s (Tau y) s' \<longleftrightarrow> (\<exists>x. y = map_option f x \<and> step s (Tau x) s')" unfolding lts_relabel_def by auto
qed

lemma rename_afterI: "lts_after step s t s' \<Longrightarrow> lts_after (lts_rename f step) s (map (map_event f) t) s'"
proof (induction rule: lts_after.induct)
  case (nil s) show ?case by (simp add: lts_after.nil)
next
  case (tau s x s1 t s')
  have "lts_rename f step s (Tau (map_option f x)) s1" by (rule iffD2[OF rename_step_event(2)]) (use tau.hyps(1) in blast)
  from lts_after.tau[of "lts_rename f step", OF this tau.IH] show ?case .
next
  case (vis s a s1 t s')
  have "lts_rename f step s (Visible (f a)) s1" by (rule iffD2[OF rename_step_event(1)]) (use vis.hyps(1) in blast)
  from lts_after.vis[of "lts_rename f step", OF this vis.IH] show ?case by simp
qed

lemma rename_afterD: "lts_after (lts_rename f step) s u s' \<Longrightarrow> \<exists>t. u = map (map_event f) t \<and> lts_after step s t s'"
proof (induction rule: lts_after.induct)
  case (nil s) show ?case by (rule exI[of _ "[]"]) (simp add: lts_after.nil)
next
  case (tau s x s1 u s') thus ?case unfolding rename_step_event by (blast intro: lts_after.tau)
next
  case (vis s c s1 u s')
  from vis.IH obtain t where t: "u = map (map_event f) t" "lts_after step s1 t s'" by blast
  from vis.hyps(1) obtain a where a: "c = f a" "step s (Visible a) s1" unfolding rename_step_event by blast
  show ?case using t a lts_after.vis[of step, OF a(2) t(2)] by (intro exI[of _ "Visible a # t"]) simp
qed

theorem rename_traces_denotation:
  "lts_traces init (lts_rename f step) term = rename_traces f (lts_traces init step term)" (is "?L = ?R")
proof (intro equalityI subsetI)
  fix u assume "u \<in> ?L"
  then obtain v s0 s where i: "init s0" "lts_after (lts_rename f step) s0 v s" "u = v \<or> u = v @ [Tick] \<and> term s" by (cases rule: tracesE) blast+
  from rename_afterD[OF i(2)] obtain t where t: "v = map (map_event f) t" "lts_after step s0 t s" by blast
  have m: "t \<in> lts_traces init step term" "term s \<Longrightarrow> t @ [Tick] \<in> lts_traces init step term" by (rule tracesI[OF _ t(2)]; simp add: i(1))+
  from i(3) show "u \<in> ?R" unfolding rename_traces_def
  proof
    assume "u = v" thus "u \<in> map (map_event f) ` lts_traces init step term" using t(1) m(1) by blast
  next
    assume "u = v @ [Tick] \<and> term s"
    thus "u \<in> map (map_event f) ` lts_traces init step term" using t(1) m(2) by (intro image_eqI[of _ _ "t @ [Tick]"]) simp_all
  qed
next
  fix u assume "u \<in> ?R"
  then obtain t where t: "u = map (map_event f) t" "t \<in> lts_traces init step term" unfolding rename_traces_def by blast
  from t(2) show "u \<in> ?L"
  proof (cases rule: tracesE)
    case (run s0 s) show ?thesis by (rule tracesI[OF _ rename_afterI[OF run(2)]]) (simp_all add: run(1) t(1))
  next
    case (tick t' s0 s) show ?thesis by (rule tracesI[OF _ rename_afterI[OF tick(3)]]) (simp_all add: tick(2) t(1) tick(1,4))
  qed
qed

lemma rename_refuses:
  "lts_refuses (lts_rename f step) term s X \<longleftrightarrow> no_tau X \<and> lts_refuses step term s (map_event f -` X)"
  unfolding lts_refuses_def lts_stable_def rename_step_event no_tau_def by auto

theorem rename_failures_denotation:
  "lts_failures init (lts_rename f step) term = rename_failures f (lts_failures init step term)" (is "?L = ?R")
proof (rule equalityI; rule subrelI)
  fix u X assume "(u, X) \<in> ?L"
  then obtain v s0 s where i: "init s0" "lts_after (lts_rename f step) s0 v s"
    "u = v \<and> lts_refuses (lts_rename f step) term s X \<or> u = v \<and> term s \<and> Tick \<notin> X \<and> no_tau X \<or> u = v @ [Tick] \<and> term s \<and> no_tau X"
    by (cases rule: failuresE) blast+
  from rename_afterD[OF i(2)] obtain t where t: "v = map (map_event f) t" "lts_after step s0 t s" by blast
  have "\<exists>t'. u = map (map_event f) t' \<and> no_tau X \<and> (t', map_event f -` X) \<in> lts_failures init step term" using i(3)
  proof (elim disjE conjE)
    assume "u = v" "lts_refuses (lts_rename f step) term s X"
    thus ?thesis using t(1) by (intro exI[of _ t] conjI failuresI[OF _ t(2)]) (simp_all add: i(1) rename_refuses)
  next
    assume "u = v" "term s" "Tick \<notin> X" "no_tau X"
    thus ?thesis using t(1) by (intro exI[of _ t] conjI failuresI[OF _ t(2)]) (simp_all add: i(1) no_tau_def)
  next
    assume "u = v @ [Tick]" "term s" "no_tau X"
    thus ?thesis using t(1) by (intro exI[of _ "t @ [Tick]"] conjI failuresI[OF _ t(2)]) (simp_all add: i(1) no_tau_def)
  qed
  thus "(u, X) \<in> ?R" unfolding rename_failures_def by blast
next
  fix u X assume "(u, X) \<in> ?R"
  then obtain t where t: "u = map (map_event f) t" "no_tau X" "(t, map_event f -` X) \<in> lts_failures init step term" unfolding rename_failures_def by blast
  from t(3) show "(u, X) \<in> ?L"
  proof (cases rule: failuresE)
    case (refuse s0 s) show ?thesis by (rule failuresI[OF _ rename_afterI[OF refuse(2)]]) (simp_all add: refuse(1) t(1,2) rename_refuses refuse(3))
  next
    case (may_end s0 s) show ?thesis by (rule failuresI[OF _ rename_afterI[OF may_end(2)]]) (use may_end t(1,2) in \<open>auto simp: no_tau_def\<close>)
  next
    case (ended t' s0 s) show ?thesis by (rule failuresI[OF _ rename_afterI[OF ended(3)]]) (use ended t(1,2) in \<open>auto simp: no_tau_def\<close>)
  qed
qed

section \<open>Promotion\<close>

(* 大局の可視イベントの列のうち、どのイベントも、あるキーの局所の可視イベントであるもの。 *)
definition keyed :: "('k \<times> 'a option) event list \<Rightarrow> bool" where
  "keyed t \<longleftrightarrow> (\<forall>e \<in> set t. \<exists>k a. e = Visible (k, Some a))"

lemma promote_after_keyed: "lts_after (lts_promote step) G t G' \<Longrightarrow> keyed t"
proof (induction rule: lts_after.induct)
  case (vis G e G' t G'')
  from promoteE[OF vis.hyps(1)] obtain k a where "Visible e = at_key k a" "a \<noteq> Tick" by blast
  thus ?case using vis.IH by (cases a) (auto simp: keyed_def)
qed (simp_all add: keyed_def)

(* 1つのキーの局所の内部イベントの列は、大局の内部イベントの列である。 *)
lemma promote_tau_run:
  "lts_after step s u s' \<Longrightarrow> u = [] \<Longrightarrow> G k = s \<Longrightarrow> lts_after (lts_promote step) G [] (G(k := s'))"
proof (induction arbitrary: G rule: lts_after.induct)
  case (nil s)
  hence "G(k := s) = G" by (simp add: fun_upd_idem)
  thus ?case by (simp add: lts_after.nil)
next
  case (tau s x s1 t s')
  have "lts_promote step G (at_key k (Tau x)) (G(k := s1))" by (rule promoteI) (use tau in simp_all)
  hence 1: "lts_promote step G (Tau (Some (k, x))) (G(k := s1))" by simp
  have "lts_after (lts_promote step) (G(k := s1)) [] ((G(k := s1))(k := s'))" by (rule tau.IH[OF tau.prems(1)]) (rule fun_upd_same)
  hence "lts_after (lts_promote step) (G(k := s1)) [] (G(k := s'))" by (simp only: fun_upd_upd)
  from lts_after.tau[of "lts_promote step", OF 1 this] show ?case .
qed simp

(* キーの有限集合の内部イベントの列。 *)
lemma promote_tau_runs:
  assumes "finite K" "\<And>k. k \<in> K \<Longrightarrow> lts_after step (G k) [] (G' k)" "\<And>k. k \<notin> K \<Longrightarrow> G' k = G k"
  shows "lts_after (lts_promote step) G [] G'"
  using assms
proof (induction arbitrary: G' rule: finite_induct)
  case empty hence "G' = G" by auto thus ?case by (simp add: lts_after.nil)
next
  case (insert k K)
  have 1: "lts_after (lts_promote step) G [] (G'(k := G k))"
    by (rule insert.IH) (use insert in \<open>auto simp: fun_upd_def\<close>)
  have 2: "lts_after (lts_promote step) (G'(k := G k)) [] ((G'(k := G k))(k := G' k))"
    by (rule promote_tau_run[of step "G k" "[]" "G' k"]) (use insert.prems(1) in simp_all)
  show ?case using after_append[OF 1 2] by simp
qed

(* 局所の動作をキーごとに与えると、それらを射影にもつ大局の動作がある。 *)
lemma promote_afterI:
  assumes "keyed t" "finite K" "\<And>k. k \<in> K \<Longrightarrow> lts_after step (G k) (project k t) (G' k)" "\<And>k. k \<notin> K \<Longrightarrow> G' k = G k \<and> project k t = []"
  shows "lts_after (lts_promote step) G t G'"
  using assms
proof (induction t arbitrary: G)
  case Nil thus ?case by (intro promote_tau_runs[of K]) simp_all
next
  case (Cons e t)
  from Cons.prems(1) obtain k a where e: "e = Visible (k, Some a)" and kt: "keyed t" by (auto simp: keyed_def)
  have k: "k \<in> K" using Cons.prems(4)[of k] by (auto simp: e)
  from Cons.prems(3)[OF k] have "lts_after step (G k) (Visible a # project k t) (G' k)" by (simp add: e)
  from after_Cons[OF this] obtain s1 s2 where s: "lts_after step (G k) [] s1" "step s1 (Visible a) s2" "lts_after step s2 (project k t) (G' k)" by blast
  have 1: "lts_after (lts_promote step) G [] (G(k := s1))" by (rule promote_tau_run[of step "G k" "[]" s1 G k]) (simp_all add: s(1))
  have "lts_promote step (G(k := s1)) (at_key k (Visible a)) ((G(k := s1))(k := s2))" by (rule promoteI) (simp_all add: s(2))
  hence 2: "lts_promote step (G(k := s1)) (Visible (k, Some a)) (G(k := s2))" by simp
  have 3: "lts_after (lts_promote step) (G(k := s2)) t G'"
  proof (rule Cons.IH[OF kt Cons.prems(2)])
    fix j assume "j \<in> K" thus "lts_after step ((G(k := s2)) j) (project j t) (G' j)" using Cons.prems(3)[of j] s(3) by (auto simp: e split: if_splits)
  next
    fix j assume j: "j \<notin> K"
    with k have "j \<noteq> k" by blast
    thus "G' j = (G(k := s2)) j \<and> project j t = []" using Cons.prems(4)[OF j] by (simp add: e)
  qed
  show ?case unfolding e by (rule after_step[OF 1 2 3])
qed

lemma project_finite: "finite {k. project k t \<noteq> []}"
proof (induction t)
  case (Cons e t)
  have "{k. project k (e # t) \<noteq> []} \<subseteq> {k. project k t \<noteq> []} \<union> (case e of Visible (j, _) \<Rightarrow> {j} | _ \<Rightarrow> {})"
  proof
    fix k assume "k \<in> {k. project k (e # t) \<noteq> []}"
    thus "k \<in> {k. project k t \<noteq> []} \<union> (case e of Visible (j, _) \<Rightarrow> {j} | _ \<Rightarrow> {})"
      by (cases "(k, e # t)" rule: project.cases) (auto split: if_splits)
  qed
  moreover have "finite (case e of Visible (j, _) \<Rightarrow> {j} | _ \<Rightarrow> {})" by (auto split: event.split)
  ultimately show ?case using Cons.IH finite_subset by blast
qed simp

lemma no_end_traces: "t \<in> lts_traces init step (\<lambda>_. False) \<longleftrightarrow> (\<exists>s0 s. init s0 \<and> lts_after step s0 t s)"
  unfolding lts_traces_def by blast

(* Promotion のトレース：キーごとの射影がどれも局所の図のトレースである列。
   これは、キー k の局所の図が k の付いたイベントだけを起こすとしたときの、文献のアルファベット化並行合成のトレースの式である。 *)
theorem promote_traces_denotation:
  "lts_traces (lts_each init) (lts_promote step) (\<lambda>_. False)
   = {t. keyed t \<and> (\<forall>k. project k t \<in> lts_traces init step (\<lambda>_. False))}" (is "?L = ?R")
proof (intro equalityI subsetI)
  fix t assume "t \<in> ?L"
  then obtain G G' where G: "lts_each init G" "lts_after (lts_promote step) G t G'" unfolding no_end_traces by blast
  show "t \<in> ?R" using promote_after_keyed[OF G(2)] promote_after_local[OF G(2)] G(1) unfolding no_end_traces lts_each_def by blast
next
  fix t assume "t \<in> ?R"
  hence k: "keyed t" "\<forall>k. \<exists>s0 s. init s0 \<and> lts_after step s0 (project k t) s" unfolding no_end_traces by simp_all
  from k(2) obtain G G1 where G: "\<And>k. init (G k)" "\<And>k. lts_after step (G k) (project k t) (G1 k)" by metis
  let ?K = "{k. project k t \<noteq> []}" and ?G' = "\<lambda>k. if project k t \<noteq> [] then G1 k else G k"
  have "lts_after (lts_promote step) G t ?G'" by (rule promote_afterI[OF k(1) project_finite]) (use G(2) in auto)
  thus "t \<in> ?L" unfolding no_end_traces lts_each_def using G(1) by blast
qed

(* 大局の拒否集合 X のうち、キー k の局所のイベント。 *)
definition project_set :: "'k \<Rightarrow> ('k \<times> 'a option) event set \<Rightarrow> 'a event set" where
  "project_set k X = {Visible a | a. Visible (k, Some a) \<in> X}"

lemma promote_refuses:
  assumes n: "\<And>s s'. \<not> step s Tick s'"
  shows "lts_refuses (lts_promote step) (\<lambda>_. False) G X \<longleftrightarrow> no_tau X \<and> (\<forall>k. lts_refuses step (\<lambda>_. False) (G k) (project_set k X))"
proof -
  have t: "(\<exists>x G'. lts_promote step G (Tau x) G') \<longleftrightarrow> (\<exists>k x s. step (G k) (Tau x) s)"
  proof
    assume "\<exists>x G'. lts_promote step G (Tau x) G'"
    then obtain x G' k a where "Tau x = at_key k a" "step (G k) a (G' k)" unfolding lts_promote_def by blast
    thus "\<exists>k x s. step (G k) (Tau x) s" by (cases a) auto
  next
    assume "\<exists>k x s. step (G k) (Tau x) s"
    then obtain k x s where "step (G k) (Tau x) s" by blast
    from promoteI[of "Tau x" step G k s, OF _ this] show "\<exists>x G'. lts_promote step G (Tau x) G'" by auto
  qed
  have v: "(\<exists>G'. lts_promote step G (Visible e) G') \<longleftrightarrow> (\<exists>k a s. e = (k, Some a) \<and> step (G k) (Visible a) s)" for e
  proof
    assume "\<exists>G'. lts_promote step G (Visible e) G'"
    then obtain G' k a where "Visible e = at_key k a" "step (G k) a (G' k)" unfolding lts_promote_def by blast
    thus "\<exists>k a s. e = (k, Some a) \<and> step (G k) (Visible a) s" by (cases a) auto
  next
    assume "\<exists>k a s. e = (k, Some a) \<and> step (G k) (Visible a) s"
    then obtain k a s where e: "e = (k, Some a)" "step (G k) (Visible a) s" by blast
    from promoteI[of "Visible a" step G k s, OF _ e(2)] show "\<exists>G'. lts_promote step G (Visible e) G'" by (auto simp: e(1))
  qed
  show ?thesis unfolding lts_refuses_def lts_stable_def t v no_tau_def project_set_def by auto
qed

lemma no_end_failures:
  "(t, X) \<in> lts_failures init step (\<lambda>_. False) \<longleftrightarrow> (\<exists>s0 s. init s0 \<and> lts_after step s0 t s \<and> lts_refuses step (\<lambda>_. False) s X)"
  unfolding lts_failures_def by blast

(* Promotion の安定失敗：キーが有限個のとき、キーごとの射影がどれも局所の図の安定失敗である組。
   キーが無限にあるときは、安定になるまでに無限個のインスタンスが内部イベントを起こす必要がありうるので、等しいとは限らない。 *)
theorem promote_failures_denotation:
  fixes step :: "('l option, 'a) step"
  assumes n: "\<And>s s'. \<not> step s Tick s'" and f: "finite (UNIV :: 'k set)"
  shows "lts_failures (lts_each init) (lts_promote step) (\<lambda>_. False)
       = {(t, X). keyed t \<and> no_tau X \<and> (\<forall>k :: 'k. (project k t, project_set k X) \<in> lts_failures init step (\<lambda>_. False))}" (is "?L = ?R")
proof (rule equalityI; rule subrelI)
  fix t X assume "(t, X) \<in> ?L"
  then obtain G G' where G: "lts_each init G" "lts_after (lts_promote step) G t G'" "lts_refuses (lts_promote step) (\<lambda>_. False) G' X" unfolding no_end_failures by blast
  have "keyed t" "no_tau X" and r: "\<And>k. lts_refuses step (\<lambda>_. False) (G' k) (project_set k X)"
    using promote_after_keyed[OF G(2)] G(3) promote_refuses[of step G' X] n by blast+
  moreover have "(project k t, project_set k X) \<in> lts_failures init step (\<lambda>_. False)" for k
    unfolding no_end_failures using promote_after_local[OF G(2)] G(1) r unfolding lts_each_def by blast
  ultimately show "(t, X) \<in> ?R" by simp
next
  fix t X assume "(t, X) \<in> ?R"
  hence k: "keyed t" "no_tau X" "\<forall>k. \<exists>s0 s. init s0 \<and> lts_after step s0 (project k t) s \<and> lts_refuses step (\<lambda>_. False) s (project_set k X)"
    unfolding no_end_failures by simp_all
  from k(3) obtain G G' where G: "\<And>k. init (G k)" "\<And>k. lts_after step (G k) (project k t) (G' k)" "\<And>k. lts_refuses step (\<lambda>_. False) (G' k) (project_set k X)" by metis
  have "lts_after (lts_promote step) G t G'" by (rule promote_afterI[OF k(1) f]) (use G(2) in auto)
  thus "(t, X) \<in> ?L" unfolding no_end_failures lts_each_def using G(1,3) k(2) promote_refuses[of step G' X] n by blast
qed

end
