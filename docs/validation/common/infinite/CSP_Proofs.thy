(* CSP の演算子を、遷移系（LTS：初期状態・遷移・終了しうる状態の組）の上の演算子として定め、その代数的性質を証明する。

   証明の方針。内部表現（IR）の上の演算（並行合成・隠蔽・改名・Promotion）の正しさを、次の3つの層で証明する。
   前提：演算は、Equal・Conj・Conjoin・RenameVars・PutVars などの組み込み関数を式に差し込む。
     意味関数（Model_Of_IR_Spec の denotes_*）に、組み込み関数の値と、変数の改名・置換と値の関係の条件を課す。
     条件は BUILTIN_ja.md の定義に従う。この条件がなければ、演算から生成したモデルの値について何も言えない。
   層1（この理論）：遷移系の上の演算子と、その代数的性質。
     2つの遷移系の等しさは強双模倣で述べる。強双模倣な遷移系は、トレースと安定失敗が等しい（bisimilar_traces・bisimilar_failures）。
     弱双模倣は発散を区別しないので、安定失敗を保たない。
     代数的性質は、この層で一度だけ証明する。例：並行合成の交換則（par_comm）。
   層2（IR_Ops_Proofs。Model_Of_IR_Proofs の上）：IR の演算 op について、op(M) から生成した無限モードのモデルの遷移系は、
     M から生成したモデルの遷移系に層1の演算子を施したものと強双模倣である。
   層1と層2から、IR の上の代数的性質が得られる。例：parallel S M1 M2 と parallel S M2 M1 は、トレースと安定失敗が等しい。

   ✓ について。モデルの ✓ は、終端の辺をもつ状態の性質であり、事後状態をもたない（Model_Proofs）。
   並行合成は、両側がともに終了しうる状態の組を、終了しうる状態とする（IR_Ops_Spec の parallel の終端の辺に同じ）。
   FDR の CSP は、一方の ✓ を内部イベントにして、その側を Ω に遷移させる。この2つは、終了しうる状態が ✓ のほかの遷移も
   もつとき、異なる安定失敗を与えうる。例：P = SKIP □ b → STOP と Q = a → SKIP の P ||| Q。
   図と内部表現は、この状態をもたない：終端の辺が出る状態からは、ほかの辺が出ない
   （SYNTAX_ja.md の意味解析の条件1、INTERNAL_REPRESENTATION_ja.md の不変条件10）。
   この理論は、この条件を遷移系の条件 ends_alone とする。層2は、不変条件10から ends_alone を導く。 *)
theory CSP_Proofs imports Model_Proofs begin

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
    fix f assume f: "f \<in> {(t @ [Tick], X) | t X. \<exists>s0 s. init1 s0 \<and> lts_after step1 s0 t s \<and> term1 s}"
    then obtain t X s0 s where tX: "f = (t @ [Tick], X)" and "init1 s0" "lts_after step1 s0 t s" and x: "term1 s" by blast
    from run[OF this(2,3)] obtain r0 r where a: "init2 r0" "lts_after step2 r0 t r" "R s r" by blast
    have "term2 r" using bisim_term[OF B a(3)] x by simp
    with a(1,2) show "f \<in> {(t @ [Tick], X) | t X. \<exists>s0 s. init2 s0 \<and> lts_after step2 s0 t s \<and> term2 s}" unfolding tX by blast
  qed
qed

theorem bisimilar_traces:
  "lts_bisimilar init1 step1 term1 init2 step2 term2 \<Longrightarrow> lts_traces init1 step1 term1 = lts_traces init2 step2 term2"
  by (rule equalityI[OF bisimilar_traces_sub bisimilar_traces_sub[OF bisimilar_sym]])

theorem bisimilar_failures:
  "lts_bisimilar init1 step1 term1 init2 step2 term2 \<Longrightarrow> lts_failures init1 step1 term1 = lts_failures init2 step2 term2"
  by (rule equalityI[OF bisimilar_failures_sub bisimilar_failures_sub[OF bisimilar_sym]])

section \<open>並行合成\<close>

(* 同期するイベントの集合 S の一般化並行合成 [|S|]。状態は2つの遷移系の状態の組である。
   S の可視イベントは両側が同時に起こし、ほかのイベント（内部イベントを含む）は一方だけが起こす。 *)
definition lts_par :: "'a set \<Rightarrow> ('s1, 'a) step \<Rightarrow> ('s2, 'a) step \<Rightarrow> ('s1 \<times> 's2, 'a) step" where
  "lts_par S step1 step2 s b t \<longleftrightarrow>
     (\<exists>a. b = Visible a \<and> a \<in> S \<and> step1 (fst s) b (fst t) \<and> step2 (snd s) b (snd t))
   \<or> ((\<forall>a. b = Visible a \<longrightarrow> a \<notin> S) \<and> step1 (fst s) b (fst t) \<and> snd t = snd s)
   \<or> ((\<forall>a. b = Visible a \<longrightarrow> a \<notin> S) \<and> step2 (snd s) b (snd t) \<and> fst t = fst s)"

(* 初期状態と、終了しうる状態：両側がともにそうである状態の組。 *)
definition lts_both :: "('s1 \<Rightarrow> bool) \<Rightarrow> ('s2 \<Rightarrow> bool) \<Rightarrow> 's1 \<times> 's2 \<Rightarrow> bool" where
  "lts_both p1 p2 s \<longleftrightarrow> p1 (fst s) \<and> p2 (snd s)"

(* 交換則：P [|S|] Q と Q [|S|] P は、組を入れ替える関係で強双模倣である。 *)
lemma par_swap:
  "lts_bisim (\<lambda>s t. t = prod.swap s) (lts_par S step1 step2) (lts_both term1 term2) (lts_par S step2 step1) (lts_both term2 term1)"
  unfolding lts_bisim_def lts_par_def lts_both_def by auto

theorem par_comm:
  "lts_bisimilar (lts_both init1 init2) (lts_par S step1 step2) (lts_both term1 term2)
                 (lts_both init2 init1) (lts_par S step2 step1) (lts_both term2 term1)"
  unfolding lts_bisimilar_def by (intro exI[of _ "\<lambda>s t. t = prod.swap s"] conjI par_swap) (auto simp: lts_both_def)

section \<open>終了しうる状態\<close>

(* 終了しうる状態は、遷移をもたない。 *)
definition ends_alone :: "('s, 'a) step \<Rightarrow> ('s \<Rightarrow> bool) \<Rightarrow> bool" where
  "ends_alone step term \<longleftrightarrow> (\<forall>s b s'. term s \<longrightarrow> \<not> step s b s')"

(* 終了しうる状態は安定であり、✓ のほかのイベントをすべて拒否する。 *)
lemma ends_alone_refuses:
  "ends_alone step term \<Longrightarrow> term s \<Longrightarrow> lts_refuses step term s X \<longleftrightarrow> Tick \<notin> X \<and> (\<forall>x. Tau x \<notin> X)"
  unfolding ends_alone_def lts_refuses_def lts_stable_def by blast

(* 並行合成は、この条件を保つ。 *)
lemma par_ends_alone:
  "ends_alone step1 term1 \<Longrightarrow> ends_alone step2 term2 \<Longrightarrow> ends_alone (lts_par S step1 step2) (lts_both term1 term2)"
  unfolding ends_alone_def lts_par_def lts_both_def by blast

(* 反例：SKIP □ b → STOP（状態 True が、終了しうるとともに b の遷移をもつ）は、この条件を満たさない。 *)
lemma "\<not> ends_alone (\<lambda>s e s'. s \<and> e = Visible ''b'' \<and> \<not> s') (\<lambda>s. s)"
  unfolding ends_alone_def by blast

end
