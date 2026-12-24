(* LTS（LTS_Spec）の一般の性質：不変条件の規則、部分系、強双模倣、および終了しうる状態の条件。 *)
theory LTS_Proofs imports LTS_Spec begin

section \<open>不変条件と部分系\<close>

(* 安全性の証明に使う不変条件の規則。 *)
theorem lts_invariant:
  assumes base: "\<And>s. init s \<Longrightarrow> I s"
      and pres: "\<And>s b s'. I s \<Longrightarrow> step s b s' \<Longrightarrow> I s'"
      and r: "lts_reach init step s"
  shows "I s"
  using r by induction (auto intro: base pres)

lemma lts_after_prefix:
  assumes "lts_after step s w s'"
  shows "w = t @ t' \<Longrightarrow> \<exists>u. lts_after step s t u"
  using assms
proof (induction arbitrary: t rule: lts_after.induct)
  case (nil s)
  hence "t = []" by simp
  thus ?case using lts_after.nil[of step s] by blast
next
  case (tau s x s' v s'')
  from tau.IH[OF tau.prems] obtain u where "lts_after step s' t u" ..
  from lts_after.tau[of step, OF tau.hyps(1) this] show ?case ..
next
  case (vis s a s' v s'')
  show ?case
  proof (cases t)
    case Nil show ?thesis unfolding Nil using lts_after.nil[of step s] by (rule exI)
  next
    case (Cons b r)
    with vis.prems have b: "b = Visible a" "v = r @ t'" by simp_all
    from vis.IH[OF b(2)] obtain u where "lts_after step s' r u" ..
    from lts_after.vis[of step, OF vis.hyps(1) this] show ?thesis unfolding Cons b(1) by (rule exI)
  qed
qed

(* トレースの集合は、接頭辞について閉じている。 *)
theorem lts_traces_prefix_closed:
  assumes "t @ t' \<in> lts_traces init step term"
  shows "t \<in> lts_traces init step term"
proof (cases t' rule: rev_cases)
  case Nil thus ?thesis using assms by simp
next
  case (snoc v b)
  from assms obtain s0 s w where i: "init s0" and a: "lts_after step s0 w s" and w: "w = t @ t' \<or> t @ t' = w @ [Tick]"
    unfolding lts_traces_def by blast
  from w obtain z where "w = t @ z" unfolding snoc by auto
  from lts_after_prefix[OF a this] obtain u where "lts_after step s0 t u" ..
  thus ?thesis unfolding lts_traces_def using i by blast
qed

(* 失敗の列はどれもトレースである。 *)
theorem lts_failures_traces: "(t, X) \<in> lts_failures init step term \<Longrightarrow> t \<in> lts_traces init step term"
  unfolding lts_failures_def lts_traces_def by blast

lemma lts_empty_trace: "init s \<Longrightarrow> [] \<in> lts_traces init step term"
  by (auto simp: lts_traces_def intro: lts_after.nil)

(* 安定失敗の集合は、拒否集合の部分集合について閉じている。 *)
theorem lts_failures_down_closed:
  assumes f: "(t, X) \<in> lts_failures init step term" and s: "X' \<subseteq> X"
  shows "(t, X') \<in> lts_failures init step term"
proof -
  have r: "lts_refuses step term u X'" if "lts_refuses step term u X" for u
    using that subsetD[OF s] unfolding lts_refuses_def by auto
  have n: "\<forall>x. Tau x \<notin> X'" if "\<forall>x. Tau x \<notin> X" using that subsetD[OF s] by auto
  from f consider (refused) s0 u where "init s0" "lts_after step s0 t u" "lts_refuses step term u X"
    | (ends) s0 u where "init s0" "lts_after step s0 t u" "term u" "Tick \<notin> X" "\<forall>x. Tau x \<notin> X"
    | (ended) v s0 u where "t = v @ [Tick]" "init s0" "lts_after step s0 v u" "term u" "\<forall>x. Tau x \<notin> X"
    unfolding lts_failures_def by auto
  thus ?thesis
  proof cases
    case refused
    hence "\<exists>s0 u. init s0 \<and> lts_after step s0 t u \<and> lts_refuses step term u X'" using r by blast
    thus ?thesis unfolding lts_failures_def by simp
  next
    case ends
    have "Tick \<notin> X'" using ends(4) subsetD[OF s] by auto
    hence "\<exists>s0 u. init s0 \<and> lts_after step s0 t u \<and> term u \<and> Tick \<notin> X' \<and> (\<forall>x. Tau x \<notin> X')" using ends(1-3) n[OF ends(5)] by blast
    thus ?thesis unfolding lts_failures_def by simp
  next
    case ended
    hence "\<exists>s0 u. init s0 \<and> lts_after step s0 v u \<and> term u \<and> (\<forall>x. Tau x \<notin> X')" using n[OF ended(5)] by blast
    thus ?thesis unfolding lts_failures_def ended(1) by simp
  qed
qed

(* 部分系：初期状態が他方のものであり、他方で到達可能な状態での遷移と終了が他方のものであるとき、
   到達状態とトレースは他方のものである。 *)
lemma lts_after_mono:
  assumes st: "\<And>s b s'. lts_reach init2 step2 s \<Longrightarrow> step1 s b s' \<Longrightarrow> step2 s b s'"
    and a: "lts_after step1 s t s'" and r: "lts_reach init2 step2 s"
  shows "lts_after step2 s t s' \<and> lts_reach init2 step2 s'"
  using a r
proof induction
  case (nil s) thus ?case by (simp add: lts_after.nil)
next
  case (tau s x s' t s'')
  have h: "step2 s (Tau x) s'" by (rule st[OF tau.prems tau.hyps(1)])
  from tau.IH[OF lts_reach.succ[OF tau.prems h]] show ?case using lts_after.tau[of step2, OF h] by simp
next
  case (vis s a s' t s'')
  have h: "step2 s (Visible a) s'" by (rule st[OF vis.prems vis.hyps(1)])
  from vis.IH[OF lts_reach.succ[OF vis.prems h]] show ?case using lts_after.vis[of step2, OF h] by simp
qed

lemma lts_reach_mono:
  assumes i: "\<And>s. init1 s \<Longrightarrow> init2 s" and st: "\<And>s b s'. lts_reach init2 step2 s \<Longrightarrow> step1 s b s' \<Longrightarrow> step2 s b s'"
    and r: "lts_reach init1 step1 s"
  shows "lts_reach init2 step2 s"
  using r
proof induction
  case (start s) show ?case using i[OF start] by (rule lts_reach.start)
next
  case (succ s b s') show ?case by (rule lts_reach.succ[OF succ.IH st[OF succ.IH succ.hyps(2)]])
qed

lemma lts_traces_mono:
  assumes i: "\<And>s. init1 s \<Longrightarrow> init2 s" and st: "\<And>s b s'. lts_reach init2 step2 s \<Longrightarrow> step1 s b s' \<Longrightarrow> step2 s b s'"
    and te: "\<And>s. lts_reach init2 step2 s \<Longrightarrow> term1 s \<Longrightarrow> term2 s"
  shows "lts_traces init1 step1 term1 \<subseteq> lts_traces init2 step2 term2"
proof
  have that_run: "init2 s0 \<and> lts_after step2 s0 t s \<and> lts_reach init2 step2 s" if "init1 s0" "lts_after step1 s0 t s" for s0 t s
    using i[OF that(1)] lts_after_mono[of init2 step2 step1, OF st that(2) lts_reach.start[of init2, OF i[OF that(1)]]] by simp
  fix u assume "u \<in> lts_traces init1 step1 term1"
  then consider (run) s0 s where "init1 s0" "lts_after step1 s0 u s"
    | (tick) t s0 s where "u = t @ [Tick]" "init1 s0" "lts_after step1 s0 t s" "term1 s"
    unfolding lts_traces_def by blast
  then show "u \<in> lts_traces init2 step2 term2"
  proof cases
    case run
    from \<open>init1 s0\<close> \<open>lts_after step1 s0 u s\<close> have "init2 s0 \<and> lts_after step2 s0 u s" using that_run by blast
    thus ?thesis unfolding lts_traces_def by blast
  next
    case tick
    from that_run[OF tick(2,3)] have a: "init2 s0" "lts_after step2 s0 t s" "lts_reach init2 step2 s" by simp_all
    with te[OF a(3) tick(4)] show ?thesis unfolding lts_traces_def using tick(1) by blast
  qed
qed

section \<open>トレースと安定失敗\<close>

lemma after_append: "lts_after step s t s' \<Longrightarrow> lts_after step s' u s'' \<Longrightarrow> lts_after step s (t @ u) s''"
  by (induction rule: lts_after.induct) (auto intro: lts_after.intros)

lemma after_tau:
  assumes "step s (Tau x) s'" shows "lts_after step s [] s'"
  by (rule lts_after.tau[of step, OF assms lts_after.nil])

lemma failuresI:
  assumes "init s0" "lts_after step s0 t s"
    "u = t \<and> lts_refuses step term s X \<or> u = t \<and> term s \<and> Tick \<notin> X \<and> (\<forall>x. Tau x \<notin> X)
     \<or> u = t @ [Tick] \<and> term s \<and> (\<forall>x. Tau x \<notin> X)"
  shows "(u, X) \<in> lts_failures init step term"
  using assms(3)
proof (elim disjE conjE)
  assume "u = t" "lts_refuses step term s X"
  hence "(u, X) \<in> {(t, X). \<exists>s0 s. init s0 \<and> lts_after step s0 t s \<and> lts_refuses step term s X}" using assms(1,2) by blast
  thus ?thesis unfolding lts_failures_def by (intro UnI1)
next
  assume "u = t" "term s" "Tick \<notin> X" "\<forall>x. Tau x \<notin> X"
  hence "(u, X) \<in> {(t, X). \<exists>s0 s. init s0 \<and> lts_after step s0 t s \<and> term s \<and> Tick \<notin> X \<and> (\<forall>x. Tau x \<notin> X)}"
    using assms(1,2) by blast
  thus ?thesis unfolding lts_failures_def by (rule UnI1[OF UnI2])
next
  assume "u = t @ [Tick]" "term s" "\<forall>x. Tau x \<notin> X"
  hence "(u, X) \<in> {(t @ [Tick], X) | t X. \<exists>s0 s. init s0 \<and> lts_after step s0 t s \<and> term s \<and> (\<forall>x. Tau x \<notin> X)}"
    using assms(1,2) by blast
  thus ?thesis unfolding lts_failures_def by (rule UnI2)
qed

section \<open>強双模倣\<close>

(* R は強双模倣である：R で関係づく2つの状態は、同じイベントの遷移を互いにまね、終了しうるか否かが等しい。
   内部イベントの遷移も、元のイベントまで同じラベルの遷移1つでまねる。 *)
definition lts_bisim :: "('s1 \<Rightarrow> 's2 \<Rightarrow> bool) \<Rightarrow> ('s1, 'a) step \<Rightarrow> ('s1 \<Rightarrow> bool) \<Rightarrow> ('s2, 'a) step \<Rightarrow> ('s2 \<Rightarrow> bool) \<Rightarrow> bool" where
  "lts_bisim R step1 term1 step2 term2 \<longleftrightarrow> (\<forall>s1 s2. R s1 s2 \<longrightarrow>
      (\<forall>b s1'. step1 s1 b s1' \<longrightarrow> (\<exists>s2'. step2 s2 b s2' \<and> R s1' s2'))
    \<and> (\<forall>b s2'. step2 s2 b s2' \<longrightarrow> (\<exists>s1'. step1 s1 b s1' \<and> R s1' s2'))
    \<and> (term1 s1 \<longleftrightarrow> term2 s2))"

(* 2つの遷移系は強双模倣である：初期状態どうしを関係づける強双模倣がある。 *)
definition lts_bisimilar ::
  "('s1 \<Rightarrow> bool) \<Rightarrow> ('s1, 'a) step \<Rightarrow> ('s1 \<Rightarrow> bool) \<Rightarrow> ('s2 \<Rightarrow> bool) \<Rightarrow> ('s2, 'a) step \<Rightarrow> ('s2 \<Rightarrow> bool) \<Rightarrow> bool" where
  "lts_bisimilar init1 step1 term1 init2 step2 term2 \<longleftrightarrow> (\<exists>R. lts_bisim R step1 term1 step2 term2
     \<and> (\<forall>s1. init1 s1 \<longrightarrow> (\<exists>s2. init2 s2 \<and> R s1 s2)) \<and> (\<forall>s2. init2 s2 \<longrightarrow> (\<exists>s1. init1 s1 \<and> R s1 s2)))"

lemma bisim_conv: "lts_bisim R step1 term1 step2 term2 \<Longrightarrow> lts_bisim (\<lambda>s2 s1. R s1 s2) step2 term2 step1 term1"
  unfolding lts_bisim_def by blast

lemma bisimilar_sym: "lts_bisimilar init1 step1 term1 init2 step2 term2 \<Longrightarrow> lts_bisimilar init2 step2 term2 init1 step1 term1"
  unfolding lts_bisimilar_def by (blast dest: bisim_conv)

lemma bisimilar_refl: "lts_bisimilar init step term init step term"
  unfolding lts_bisimilar_def lts_bisim_def by (intro exI[of _ "(=)"]) simp

lemma bisim_after:
  assumes B: "lts_bisim R step1 term1 step2 term2" and a: "lts_after step1 s1 t s1'" and r: "R s1 s2"
  shows "\<exists>s2'. lts_after step2 s2 t s2' \<and> R s1' s2'"
  using a r
proof (induction arbitrary: s2)
  case (nil s) thus ?case by (blast intro: lts_after.nil)
next
  case (tau s x s' t s'')
  from B tau.prems tau.hyps(1) obtain u where u: "step2 s2 (Tau x) u" "R s' u" unfolding lts_bisim_def by blast
  from tau.IH[OF u(2)] obtain w where "lts_after step2 u t w" "R s'' w" by blast
  thus ?case using u(1) by (blast intro: lts_after.tau)
next
  case (vis s a s' t s'')
  from B vis.prems vis.hyps(1) obtain u where u: "step2 s2 (Visible a) u" "R s' u" unfolding lts_bisim_def by blast
  from vis.IH[OF u(2)] obtain w where "lts_after step2 u t w" "R s'' w" by blast
  thus ?case using u(1) by (blast intro: lts_after.vis)
qed

lemma bisim_term: "lts_bisim R step1 term1 step2 term2 \<Longrightarrow> R s1 s2 \<Longrightarrow> term1 s1 \<longleftrightarrow> term2 s2"
  unfolding lts_bisim_def by blast

lemma bisimD1: "lts_bisim R step1 term1 step2 term2 \<Longrightarrow> R s1 s2 \<Longrightarrow> step1 s1 b s1' \<Longrightarrow> \<exists>s2'. step2 s2 b s2' \<and> R s1' s2'"
  unfolding lts_bisim_def by blast

lemma bisimD2: "lts_bisim R step1 term1 step2 term2 \<Longrightarrow> R s1 s2 \<Longrightarrow> step2 s2 b s2' \<Longrightarrow> \<exists>s1'. step1 s1 b s1' \<and> R s1' s2'"
  unfolding lts_bisim_def by blast

lemma bisimI:
  assumes "\<And>s1 s2 b s1'. R s1 s2 \<Longrightarrow> step1 s1 b s1' \<Longrightarrow> \<exists>s2'. step2 s2 b s2' \<and> R s1' s2'"
    and "\<And>s1 s2 b s2'. R s1 s2 \<Longrightarrow> step2 s2 b s2' \<Longrightarrow> \<exists>s1'. step1 s1 b s1' \<and> R s1' s2'"
    and "\<And>s1 s2. R s1 s2 \<Longrightarrow> term1 s1 = term2 s2"
  shows "lts_bisim R step1 term1 step2 term2"
  using assms unfolding lts_bisim_def by blast

lemma bisim_trans:
  assumes "lts_bisim R step1 term1 step2 term2" "lts_bisim R' step2 term2 step3 term3"
  shows "lts_bisim (R OO R') step1 term1 step3 term3"
proof (rule bisimI)
  fix s u b s' assume "(R OO R') s u" and st: "step1 s b s'"
  then obtain t where r: "R s t" "R' t u" by blast
  from bisimD1[OF assms(1) r(1) st] obtain t' where t: "step2 t b t'" "R s' t'" by blast
  from bisimD1[OF assms(2) r(2) t(1)] t(2) show "\<exists>u'. step3 u b u' \<and> (R OO R') s' u'" by blast
next
  fix s u b u' assume "(R OO R') s u" and st: "step3 u b u'"
  then obtain t where r: "R s t" "R' t u" by blast
  from bisimD2[OF assms(2) r(2) st] obtain t' where t: "step2 t b t'" "R' t' u'" by blast
  from bisimD2[OF assms(1) r(1) t(1)] t(2) show "\<exists>s'. step1 s b s' \<and> (R OO R') s' u'" by blast
next
  fix s u assume "(R OO R') s u"
  then obtain t where "R s t" "R' t u" by blast
  thus "term1 s = term3 u" using bisim_term[OF assms(1)] bisim_term[OF assms(2)] by simp
qed

theorem bisimilar_trans:
  assumes "lts_bisimilar init1 step1 term1 init2 step2 term2" "lts_bisimilar init2 step2 term2 init3 step3 term3"
  shows "lts_bisimilar init1 step1 term1 init3 step3 term3"
proof -
  from assms(1) obtain R where R: "lts_bisim R step1 term1 step2 term2" "\<And>s. init1 s \<Longrightarrow> \<exists>t. init2 t \<and> R s t" "\<And>t. init2 t \<Longrightarrow> \<exists>s. init1 s \<and> R s t"
    unfolding lts_bisimilar_def by blast
  from assms(2) obtain R' where R': "lts_bisim R' step2 term2 step3 term3" "\<And>s. init2 s \<Longrightarrow> \<exists>t. init3 t \<and> R' s t" "\<And>t. init3 t \<Longrightarrow> \<exists>s. init2 s \<and> R' s t"
    unfolding lts_bisimilar_def by blast
  have "\<exists>u. init3 u \<and> (R OO R') s u" if "init1 s" for s
  proof -
    from R(2)[OF that] obtain t where t: "init2 t" "R s t" by blast
    from R'(2)[OF t(1)] t(2) show ?thesis by blast
  qed
  moreover have "\<exists>s. init1 s \<and> (R OO R') s u" if "init3 u" for u
  proof -
    from R'(3)[OF that] obtain t where t: "init2 t" "R' t u" by blast
    from R(3)[OF t(1)] t(2) show ?thesis by blast
  qed
  ultimately show ?thesis unfolding lts_bisimilar_def using bisim_trans[OF R(1) R'(1)] by (intro exI[of _ "R OO R'"]) simp
qed

(* 状態の全射 g が、初期状態・遷移・終了しうる状態を両方向に保つとき、2つの遷移系は強双模倣である。 *)
lemma bisimilar_map:
  assumes "\<And>t. \<exists>s. t = g s" "\<And>s. init1 s \<longleftrightarrow> init2 (g s)" "\<And>s b s'. step1 s b s' \<longleftrightarrow> step2 (g s) b (g s')" "\<And>s. term1 s \<longleftrightarrow> term2 (g s)"
  shows "lts_bisimilar init1 step1 term1 init2 step2 term2"
proof -
  have "lts_bisim (\<lambda>s t. t = g s) step1 term1 step2 term2"
  proof (rule bisimI)
    fix s t b t' assume "t = g s" "step2 t b t'"
    moreover obtain s' where "t' = g s'" using assms(1) by blast
    ultimately show "\<exists>s'. step1 s b s' \<and> t' = g s'" using assms(3) by blast
  qed (simp_all add: assms(3,4))
  moreover have "\<forall>t. init2 t \<longrightarrow> (\<exists>s. init1 s \<and> t = g s)" using assms(1,2) by metis
  ultimately show ?thesis unfolding lts_bisimilar_def using assms(2) by (intro exI[of _ "\<lambda>s t. t = g s"]) simp
qed

lemma bisim_refuses:
  assumes B: "lts_bisim R step1 term1 step2 term2" and r: "R s1 s2" and x: "lts_refuses step1 term1 s1 X"
  shows "lts_refuses step2 term2 s2 X"
proof -
  have undo: "\<exists>s1'. step1 s1 b s1'" if "step2 s2 b s2'" for b s2'
    using B r that unfolding lts_bisim_def by blast
  show ?thesis
    using x undo bisim_term[OF B r] unfolding lts_refuses_def lts_stable_def by blast
qed

lemma bisimilar_traces_sub:
  assumes "lts_bisimilar init1 step1 term1 init2 step2 term2"
  shows "lts_traces init1 step1 term1 \<subseteq> lts_traces init2 step2 term2"
proof
  from assms obtain R where B: "lts_bisim R step1 term1 step2 term2" and I: "\<And>s1. init1 s1 \<Longrightarrow> \<exists>s2. init2 s2 \<and> R s1 s2"
    unfolding lts_bisimilar_def by blast
  fix u assume "u \<in> lts_traces init1 step1 term1"
  then consider (run) s0 s where "init1 s0" "lts_after step1 s0 u s"
    | (tick) t s0 s where "u = t @ [Tick]" "init1 s0" "lts_after step1 s0 t s" "term1 s"
    unfolding lts_traces_def by blast
  then show "u \<in> lts_traces init2 step2 term2"
  proof cases
    case run
    from I[OF run(1)] obtain r0 where "init2 r0" "R s0 r0" by blast
    with bisim_after[OF B run(2)] show ?thesis unfolding lts_traces_def by blast
  next
    case tick
    from I[OF tick(2)] obtain r0 where r0: "init2 r0" "R s0 r0" by blast
    from bisim_after[OF B tick(3) r0(2)] obtain r where "lts_after step2 r0 t r" "R s r" by blast
    with r0(1) tick(1,4) bisim_term[OF B] show ?thesis unfolding lts_traces_def by blast
  qed
qed

lemma bisimilar_failures_sub:
  assumes "lts_bisimilar init1 step1 term1 init2 step2 term2"
  shows "lts_failures init1 step1 term1 \<subseteq> lts_failures init2 step2 term2"
proof -
  from assms obtain R where B: "lts_bisim R step1 term1 step2 term2" and I: "\<And>s1. init1 s1 \<Longrightarrow> \<exists>s2. init2 s2 \<and> R s1 s2"
    unfolding lts_bisimilar_def by blast
  have run: "\<exists>r0 r. init2 r0 \<and> lts_after step2 r0 t r \<and> R s r" if "init1 s0" "lts_after step1 s0 t s" for s0 t s
  proof -
    from I[OF that(1)] obtain r0 where "init2 r0" "R s0 r0" by blast
    with bisim_after[OF B that(2)] show ?thesis by blast
  qed
  show ?thesis unfolding lts_failures_def
  proof (intro Un_mono subsetI)
    fix f assume f: "f \<in> {(t, X). \<exists>s0 s. init1 s0 \<and> lts_after step1 s0 t s \<and> lts_refuses step1 term1 s X}"
    obtain t X where tX: "f = (t, X)" by (cases f)
    from f obtain s0 s where "init1 s0" "lts_after step1 s0 t s" and x: "lts_refuses step1 term1 s X" unfolding tX by blast
    from run[OF this(1,2)] obtain r0 r where a: "init2 r0" "lts_after step2 r0 t r" "R s r" by blast
    have "lts_refuses step2 term2 r X" by (rule bisim_refuses[OF B a(3) x])
    with a(1,2) show "f \<in> {(t, X). \<exists>s0 s. init2 s0 \<and> lts_after step2 s0 t s \<and> lts_refuses step2 term2 s X}" unfolding tX by blast
  next
    fix f assume f: "f \<in> {(t, X). \<exists>s0 s. init1 s0 \<and> lts_after step1 s0 t s \<and> term1 s \<and> Tick \<notin> X \<and> (\<forall>x. Tau x \<notin> X)}"
    obtain t X where tX: "f = (t, X)" by (cases f)
    from f obtain s0 s where "init1 s0" "lts_after step1 s0 t s" and x: "term1 s" "Tick \<notin> X" "\<forall>x. Tau x \<notin> X" unfolding tX by blast
    from run[OF this(1,2)] obtain r0 r where a: "init2 r0" "lts_after step2 r0 t r" "R s r" by blast
    have "term2 r" using bisim_term[OF B a(3)] x(1) by simp
    with a(1,2) x(2,3) show "f \<in> {(t, X). \<exists>s0 s. init2 s0 \<and> lts_after step2 s0 t s \<and> term2 s \<and> Tick \<notin> X \<and> (\<forall>x. Tau x \<notin> X)}" unfolding tX by blast
  next
    fix f assume f: "f \<in> {(t @ [Tick], X) | t X. \<exists>s0 s. init1 s0 \<and> lts_after step1 s0 t s \<and> term1 s \<and> (\<forall>x. Tau x \<notin> X)}"
    then obtain t X s0 s where tX: "f = (t @ [Tick], X)" and "init1 s0" "lts_after step1 s0 t s" and x: "term1 s" "\<forall>x. Tau x \<notin> X" by blast
    from run[OF this(2,3)] obtain r0 r where a: "init2 r0" "lts_after step2 r0 t r" "R s r" by blast
    have "term2 r" using bisim_term[OF B a(3)] x(1) by simp
    with a(1,2) x(2) show "f \<in> {(t @ [Tick], X) | t X. \<exists>s0 s. init2 s0 \<and> lts_after step2 s0 t s \<and> term2 s \<and> (\<forall>x. Tau x \<notin> X)}" unfolding tX by blast
  qed
qed

theorem bisimilar_traces:
  "lts_bisimilar init1 step1 term1 init2 step2 term2 \<Longrightarrow> lts_traces init1 step1 term1 = lts_traces init2 step2 term2"
  by (rule equalityI[OF bisimilar_traces_sub bisimilar_traces_sub[OF bisimilar_sym]])

theorem bisimilar_failures:
  "lts_bisimilar init1 step1 term1 init2 step2 term2 \<Longrightarrow> lts_failures init1 step1 term1 = lts_failures init2 step2 term2"
  by (rule equalityI[OF bisimilar_failures_sub bisimilar_failures_sub[OF bisimilar_sym]])

section \<open>終了しうる状態\<close>

(* 終了しうる状態は、遷移をもたない。 *)
definition ends_alone :: "('s, 'a) step \<Rightarrow> ('s \<Rightarrow> bool) \<Rightarrow> bool" where
  "ends_alone step term \<longleftrightarrow> (\<forall>s b s'. term s \<longrightarrow> \<not> step s b s')"

(* 終了しうる状態は安定であり、✓ のほかのイベントをすべて拒否する。 *)
lemma ends_alone_refuses:
  "ends_alone step term \<Longrightarrow> term s \<Longrightarrow> lts_refuses step term s X \<longleftrightarrow> Tick \<notin> X \<and> (\<forall>x. Tau x \<notin> X)"
  unfolding ends_alone_def lts_refuses_def lts_stable_def by blast

end
