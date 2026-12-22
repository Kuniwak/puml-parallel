(* CSP の演算子を、遷移系（LTS：初期状態・遷移・終了しうる状態の組）の上の演算子として定め、その代数的性質を証明する。

   証明の方針。内部表現（IR）の上の演算（並行合成・隠蔽・改名・Promotion）の正しさを、次の3つの層で証明する。
   前提：演算は、Equal・Conj・Conjoin・RenameVars・PutVars などの組み込み関数を式に差し込む。
     意味関数（Model_Of_IR_Spec の denotes_*）に、組み込み関数の値と、変数の改名・置換と値の関係の条件を課す。
     条件は BUILTIN_ja.md の定義に従う。この条件がなければ、演算から生成したモデルの値について何も言えない。
   層1（この理論と LTS_Proofs）：遷移系の上の演算子と、その代数的性質。
     2つの遷移系の等しさは強双模倣で述べる。強双模倣な遷移系は、トレースと安定失敗が等しい（bisimilar_traces・bisimilar_failures）。
     弱双模倣は発散を区別しないので、安定失敗を保たない。
     代数的性質は、この層で一度だけ証明する。例：並行合成の交換則（par_comm）。
   層2（IR_Ops_Proofs。Model_Of_IR_Proofs の上）：IR の演算 op について、op(M) から生成した無限モードのモデルの遷移系は、
     M から生成したモデルの遷移系に層1の演算子を施したものと強双模倣である。
   層1と層2から、IR の上の代数的性質が得られる。例：parallel S M1 M2 と parallel S M2 M1 は、トレースと安定失敗が等しい。

   ✓ について。モデルの ✓ は、終端の辺をもつ状態の性質であり、事後状態をもたない（Model_Proofs）。
   並行合成は、両側がともに終了しうる状態の組を、終了しうる状態とする（IR_Ops_Spec の parallel の終端の辺に同じ）。
   FDR の並行合成は、一方が終了しうるとき、その側を内部イベントで Ω に遷移させる（fdr_par）。
   2つの並行合成のトレースは等しい（par_traces_fdr）。安定失敗は、終了しうる状態がほかの遷移をもたないとき（LTS_Proofs の ends_alone）等しい（par_failures_fdr）。
   この条件がないと安定失敗は異なりうる：P = SKIP □ b → STOP と Q = a → SKIP の P ||| Q（CSP_Examples）。
   図と内部表現は、この状態をもたない：終端の辺が出る状態からは、ほかの辺が出ない
   （SYNTAX_ja.md の意味解析の条件1、INTERNAL_REPRESENTATION_ja.md の不変条件10）。
   層2は、不変条件10から ends_alone を導く。 *)
theory CSP_Proofs imports LTS_Proofs begin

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

(* 並行合成は、条件 ends_alone を保つ。 *)
lemma par_ends_alone:
  "ends_alone step1 term1 \<Longrightarrow> ends_alone step2 term2 \<Longrightarrow> ends_alone (lts_par S step1 step2) (lts_both term1 term2)"
  unfolding ends_alone_def lts_par_def lts_both_def by blast

section \<open>FDR の並行合成との一致\<close>

(* FDR の並行合成。状態は、各側の状態か、その側が終了した後の Ω（None）の組である。
   一方が終了しうるとき、その側は内部イベントで Ω に遷移する。 *)
inductive fdr_par :: "'a set \<Rightarrow> ('s1, 'a) step \<Rightarrow> ('s1 \<Rightarrow> bool) \<Rightarrow> ('s2, 'a) step \<Rightarrow> ('s2 \<Rightarrow> bool) \<Rightarrow> ('s1 option \<times> 's2 option, 'a) step"
  for S step1 term1 step2 term2 where
  sync:  "a \<in> S \<Longrightarrow> step1 p (Visible a) p' \<Longrightarrow> step2 q (Visible a) q' \<Longrightarrow> fdr_par S step1 term1 step2 term2 (Some p, Some q) (Visible a) (Some p', Some q')"
| left:  "(\<And>a. b = Visible a \<Longrightarrow> a \<notin> S) \<Longrightarrow> step1 p b p' \<Longrightarrow> fdr_par S step1 term1 step2 term2 (Some p, y) b (Some p', y)"
| right: "(\<And>a. b = Visible a \<Longrightarrow> a \<notin> S) \<Longrightarrow> step2 q b q' \<Longrightarrow> fdr_par S step1 term1 step2 term2 (x, Some q) b (x, Some q')"
| end_left:  "term1 p \<Longrightarrow> fdr_par S step1 term1 step2 term2 (Some p, y) (Tau None) (None, y)"
| end_right: "term2 q \<Longrightarrow> fdr_par S step1 term1 step2 term2 (x, Some q) (Tau None) (x, None)"

(* 両側が Ω になった状態だけが、✓ を起こす。 *)
definition fdr_term :: "'s1 option \<times> 's2 option \<Rightarrow> bool" where
  "fdr_term c \<longleftrightarrow> c = (None, None)"

definition fdr_init :: "('s1 \<Rightarrow> bool) \<Rightarrow> ('s2 \<Rightarrow> bool) \<Rightarrow> 's1 option \<times> 's2 option \<Rightarrow> bool" where
  "fdr_init init1 init2 c \<longleftrightarrow> (\<exists>p q. c = (Some p, Some q) \<and> init1 p \<and> init2 q)"

(* 一方の側の状態 p と、FDR の並行合成でのその側の状態 x の対応：x は p であるか、p が終了した後の Ω である。 *)
definition side_of :: "('s \<Rightarrow> bool) \<Rightarrow> 's \<Rightarrow> 's option \<Rightarrow> bool" where
  "side_of term p x \<longleftrightarrow> x = Some p \<or> x = None \<and> term p"

lemma par_step_cases:
  assumes "lts_par S step1 step2 (p, q) b (p', q')"
  obtains (sync) a where "b = Visible a" "a \<in> S" "step1 p b p'" "step2 q b q'"
    | (left) "\<And>a. b = Visible a \<Longrightarrow> a \<notin> S" "step1 p b p'" "q' = q"
    | (right) "\<And>a. b = Visible a \<Longrightarrow> a \<notin> S" "step2 q b q'" "p' = p"
  using assms unfolding lts_par_def by auto

(* この理論の並行合成の遷移は、どれも FDR の並行合成の遷移である。 *)
lemma par_step_fdr: "lts_par S step1 step2 (p, q) b (p', q') \<Longrightarrow> fdr_par S step1 term1 step2 term2 (Some p, Some q) b (Some p', Some q')"
  by (erule par_step_cases) (simp_all add: fdr_par.sync fdr_par.left fdr_par.right)

lemma par_after_fdr:
  "lts_after (lts_par S step1 step2) s t s' \<Longrightarrow>
   lts_after (fdr_par S step1 term1 step2 term2) (Some (fst s), Some (snd s)) t (Some (fst s'), Some (snd s'))"
proof (induction rule: lts_after.induct)
  case (nil s) show ?case by (rule lts_after.nil)
next
  case (tau s x s' t s'')
  have "fdr_par S step1 term1 step2 term2 (Some (fst s), Some (snd s)) (Tau x) (Some (fst s'), Some (snd s'))"
    by (rule par_step_fdr) (simp add: tau.hyps)
  from lts_after.tau[of "fdr_par S step1 term1 step2 term2", OF this tau.IH] show ?case .
next
  case (vis s a s' t s'')
  have "fdr_par S step1 term1 step2 term2 (Some (fst s), Some (snd s)) (Visible a) (Some (fst s'), Some (snd s'))"
    by (rule par_step_fdr) (simp add: vis.hyps)
  from lts_after.vis[of "fdr_par S step1 term1 step2 term2", OF this vis.IH] show ?case .
qed

(* FDR の並行合成の1つの遷移は、この理論の並行合成の遷移1つか、状態を変えない終了に対応する。 *)
lemma fdr_step_par:
  assumes "fdr_par S step1 term1 step2 term2 c b c'" "side_of term1 p (fst c)" "side_of term2 q (snd c)"
  shows "(\<exists>p' q'. lts_par S step1 step2 (p, q) b (p', q') \<and> side_of term1 p' (fst c') \<and> side_of term2 q' (snd c'))
       \<or> b = Tau None \<and> side_of term1 p (fst c') \<and> side_of term2 q (snd c')"
  using assms
proof (cases rule: fdr_par.cases)
  case (sync a p0 p' q0 q')
  hence "lts_par S step1 step2 (p, q) b (p', q')" using assms(2,3) by (simp add: side_of_def lts_par_def)
  thus ?thesis using sync by (auto simp: side_of_def)
next
  case (left p0 p' y)
  hence "lts_par S step1 step2 (p, q) b (p', q)" using assms(2,3) by (simp add: side_of_def lts_par_def)
  thus ?thesis using left assms(3) by (auto simp: side_of_def)
next
  case (right q0 q' x)
  hence "lts_par S step1 step2 (p, q) b (p, q')" using assms(2,3) by (simp add: side_of_def lts_par_def)
  thus ?thesis using right assms(2) by (auto simp: side_of_def)
qed (simp_all add: side_of_def)

lemma fdr_after_par:
  "lts_after (fdr_par S step1 term1 step2 term2) c t c' \<Longrightarrow> side_of term1 p (fst c) \<Longrightarrow> side_of term2 q (snd c) \<Longrightarrow>
   \<exists>p' q'. lts_after (lts_par S step1 step2) (p, q) t (p', q') \<and> side_of term1 p' (fst c') \<and> side_of term2 q' (snd c')"
proof (induction arbitrary: p q rule: lts_after.induct)
  case (nil c) show ?case by (intro exI[of _ p] exI[of _ q]) (simp add: lts_after.nil nil.prems)
next
  case (tau c x c' t c'')
  from fdr_step_par[OF tau.hyps(1) tau.prems] show ?case
  proof (elim disjE exE conjE)
    fix p' q' assume st: "lts_par S step1 step2 (p, q) (Tau x) (p', q')" and "side_of term1 p' (fst c')" "side_of term2 q' (snd c')"
    from tau.IH[OF this(2,3)] show ?thesis using lts_after.tau[of "lts_par S step1 step2", OF st] by blast
  qed (rule tau.IH)
next
  case (vis c a c' t c'')
  from fdr_step_par[OF vis.hyps(1) vis.prems] show ?case
  proof (elim disjE exE conjE)
    fix p' q' assume st: "lts_par S step1 step2 (p, q) (Visible a) (p', q')" and "side_of term1 p' (fst c')" "side_of term2 q' (snd c')"
    from vis.IH[OF this(2,3)] show ?thesis using lts_after.vis[of "lts_par S step1 step2", OF st] by blast
  qed simp
qed

(* 終了しうる側をすべて Ω に遷移させる。 *)
definition ended :: "('s \<Rightarrow> bool) \<Rightarrow> 's \<Rightarrow> 's option" where "ended term p = (if term p then None else Some p)"

lemma fdr_end:
  "lts_after (fdr_par S step1 term1 step2 term2) (Some p, Some q) [] (ended term1 p, ended term2 q)"
proof -
  let ?st = "fdr_par S step1 term1 step2 term2"
  have r: "lts_after ?st (x, Some q) [] (x, ended term2 q)" for x
    by (cases "term2 q") (simp_all add: ended_def lts_after.nil after_tau[of ?st, OF fdr_par.end_right[of term2 q S step1 term1 step2 x]])
  have l: "lts_after ?st (Some p, Some q) [] (ended term1 p, Some q)"
    by (cases "term1 p") (simp_all add: ended_def lts_after.nil after_tau[of ?st, OF fdr_par.end_left[of term1 p S step1 step2 term2 "Some q"]])
  from after_append[OF l r] show ?thesis by simp
qed

lemma par_reaches_ended:
  assumes "lts_after (lts_par S step1 step2) s t (p, q)"
  shows "lts_after (fdr_par S step1 term1 step2 term2) (Some (fst s), Some (snd s)) t (ended term1 p, ended term2 q)"
  using after_append[OF par_after_fdr[OF assms] fdr_end] by simp

lemma both_ended: "lts_both term1 term2 (p, q) \<Longrightarrow> (ended term1 p, ended term2 q) = (None, None)"
  by (simp add: lts_both_def ended_def)

lemma fdr_both: "side_of term1 p None \<Longrightarrow> side_of term2 q None \<Longrightarrow> lts_both term1 term2 (p, q)"
  by (simp add: lts_both_def side_of_def)

(* トレースは、条件なしに一致する。 *)
theorem par_traces_fdr:
  "lts_traces (lts_both init1 init2) (lts_par S step1 step2) (lts_both term1 term2)
 = lts_traces (fdr_init init1 init2) (fdr_par S step1 term1 step2 term2) fdr_term"
  (is "?L = ?R")
proof (intro equalityI subsetI)
  fix u assume "u \<in> ?L"
  then consider (run) s0 s where "lts_both init1 init2 s0" "lts_after (lts_par S step1 step2) s0 u s"
    | (tick) t s0 s where "u = t @ [Tick]" "lts_both init1 init2 s0" "lts_after (lts_par S step1 step2) s0 t s" "lts_both term1 term2 s"
    unfolding lts_traces_def by blast
  then show "u \<in> ?R"
  proof cases
    case run
    have "fdr_init init1 init2 (Some (fst s0), Some (snd s0))" using run(1) by (simp add: fdr_init_def lts_both_def)
    with par_after_fdr[OF run(2)] show ?thesis unfolding lts_traces_def by blast
  next
    case tick
    obtain p q where s: "s = (p, q)" by (cases s)
    have i: "fdr_init init1 init2 (Some (fst s0), Some (snd s0))" using tick(2) by (simp add: fdr_init_def lts_both_def)
    have "lts_after (fdr_par S step1 term1 step2 term2) (Some (fst s0), Some (snd s0)) t (None, None)"
      using par_reaches_ended[OF tick(3)[unfolded s], of term1 term2] both_ended[OF tick(4)[unfolded s]] by simp
    with i show ?thesis unfolding lts_traces_def tick(1) by (auto simp: fdr_term_def)
  qed
next
  fix u assume "u \<in> ?R"
  then consider (run) c0 c where "fdr_init init1 init2 c0" "lts_after (fdr_par S step1 term1 step2 term2) c0 u c"
    | (tick) t c0 where "u = t @ [Tick]" "fdr_init init1 init2 c0" "lts_after (fdr_par S step1 term1 step2 term2) c0 t (None, None)"
    unfolding lts_traces_def fdr_term_def by blast
  then show "u \<in> ?L"
  proof cases
    case run
    from run(1) obtain p q where c: "c0 = (Some p, Some q)" and i: "lts_both init1 init2 (p, q)" by (auto simp: fdr_init_def lts_both_def)
    from fdr_after_par[OF run(2), of p q] obtain s where "lts_after (lts_par S step1 step2) (p, q) u s" unfolding c by (auto simp: side_of_def)
    with i show ?thesis unfolding lts_traces_def by blast
  next
    case tick
    from tick(2) obtain p q where c: "c0 = (Some p, Some q)" and i: "lts_both init1 init2 (p, q)" by (auto simp: fdr_init_def lts_both_def)
    from fdr_after_par[OF tick(3), of p q] obtain p' q' where a: "lts_after (lts_par S step1 step2) (p, q) t (p', q')"
      and s: "side_of term1 p' None" "side_of term2 q' None" unfolding c by (auto simp: side_of_def)
    from i a fdr_both[OF s] show ?thesis unfolding lts_traces_def tick(1) by blast
  qed
qed

(* この理論の並行合成が拒否する集合は、終了しうる側をすべて Ω に遷移させた状態が拒否する。 *)
lemma par_refuses_fdr:
  assumes r: "lts_refuses (lts_par S step1 step2) (lts_both term1 term2) (p, q) X"
  shows "lts_refuses (fdr_par S step1 term1 step2 term2) fdr_term (ended term1 p, ended term2 q) X"
proof -
  have bwd: "\<exists>s'. lts_par S step1 step2 (p, q) b s'"
    if "fdr_par S step1 term1 step2 term2 (ended term1 p, ended term2 q) b c" for b c
    using that by (cases rule: fdr_par.cases) (auto simp: ended_def lts_par_def split: if_splits)
  have tick: "lts_both term1 term2 (p, q)" if "fdr_term (ended term1 p, ended term2 q)"
    using that by (simp add: fdr_term_def ended_def lts_both_def split: if_splits)
  show ?thesis unfolding lts_refuses_def lts_stable_def
  proof (intro conjI allI impI notI)
    fix z assume "Tau z \<in> X" thus False using r unfolding lts_refuses_def by blast
  next
    assume "\<exists>x s'. fdr_par S step1 term1 step2 term2 (ended term1 p, ended term2 q) (Tau x) s'"
    then obtain x where "\<exists>s'. lts_par S step1 step2 (p, q) (Tau x) s'" using bwd by blast
    thus False using r unfolding lts_refuses_def lts_stable_def by blast
  next
    assume "Tick \<in> X" "fdr_term (ended term1 p, ended term2 q)"
    thus False using r tick unfolding lts_refuses_def by blast
  next
    fix a assume X: "Visible a \<in> X" and "\<exists>s'. fdr_par S step1 term1 step2 term2 (ended term1 p, ended term2 q) (Visible a) s'"
    then have "\<exists>s'. lts_par S step1 step2 (p, q) (Visible a) s'" using bwd by blast
    thus False using r X unfolding lts_refuses_def by blast
  qed
qed

(* 逆は、終了しうる状態がほかの遷移をもたないときに成り立つ。 *)
lemma fdr_refuses_par:
  assumes e: "ends_alone step1 term1" "ends_alone step2 term2"
    and r: "lts_refuses (fdr_par S step1 term1 step2 term2) fdr_term c X"
    and s: "side_of term1 p (fst c)" "side_of term2 q (snd c)"
  shows "lts_refuses (lts_par S step1 step2) (lts_both term1 term2) (p, q) X"
proof -
  let ?st = "fdr_par S step1 term1 step2 term2"
  obtain x y where c: "c = (x, y)" by (cases c)
  from r have stable: "\<not> ?st c (Tau z) c'" for z c' unfolding lts_refuses_def lts_stable_def by blast
  have n1: "\<not> term1 p" if "x = Some p" using stable[of None "(None, y)"] fdr_par.end_left[of term1 p] that unfolding c by blast
  have n2: "\<not> term2 q" if "y = Some q" using stable[of None "(x, None)"] fdr_par.end_right[of term2 q] that unfolding c by blast
  have fwd: "\<exists>c'. ?st c b c'" if st: "lts_par S step1 step2 (p, q) b (p', q')" for b p' q'
    using st
  proof (cases rule: par_step_cases)
    case (sync a)
    have "\<not> term1 p" "\<not> term2 q" using e sync(3,4) unfolding ends_alone_def by blast+
    hence "x = Some p" "y = Some q" using s unfolding c by (simp_all add: side_of_def)
    thus ?thesis unfolding c sync(1)
      using fdr_par.sync[of a S step1 p p' step2 q q' term1 term2, OF sync(2) sync(3,4)[unfolded sync(1)]] by blast
  next
    case left
    have "\<not> term1 p" using e(1) left(2) unfolding ends_alone_def by blast
    hence "x = Some p" using s unfolding c by (simp add: side_of_def)
    thus ?thesis unfolding c using fdr_par.left[of b S step1 p p' term1 step2 term2 y, OF left(1,2)] by blast
  next
    case right
    have "\<not> term2 q" using e(2) right(2) unfolding ends_alone_def by blast
    hence "y = Some q" using s unfolding c by (simp add: side_of_def)
    thus ?thesis unfolding c using fdr_par.right[of b S step2 q q' step1 term1 term2 x, OF right(1,2)] by blast
  qed
  have tick: "fdr_term c" if "lts_both term1 term2 (p, q)"
    using that n1 n2 s unfolding c side_of_def lts_both_def fdr_term_def by auto
  show ?thesis unfolding lts_refuses_def lts_stable_def
  proof (intro conjI allI impI notI)
    fix z assume "Tau z \<in> X" thus False using r unfolding lts_refuses_def by blast
  next
    assume "\<exists>x s'. lts_par S step1 step2 (p, q) (Tau x) s'"
    then obtain x p' q' where "lts_par S step1 step2 (p, q) (Tau x) (p', q')" by auto
    from fwd[OF this] show False using stable by blast
  next
    assume "Tick \<in> X" "lts_both term1 term2 (p, q)"
    thus False using r tick unfolding lts_refuses_def by blast
  next
    fix a assume X: "Visible a \<in> X" and "\<exists>s'. lts_par S step1 step2 (p, q) (Visible a) s'"
    then obtain p' q' where "lts_par S step1 step2 (p, q) (Visible a) (p', q')" by auto
    from fwd[OF this] show False using r X unfolding lts_refuses_def by blast
  qed
qed

(* 安定失敗：この理論の並行合成の安定失敗は、どれも FDR の並行合成の安定失敗である。 *)
theorem par_failures_sub_fdr:
  "lts_failures (lts_both init1 init2) (lts_par S step1 step2) (lts_both term1 term2)
 \<subseteq> lts_failures (fdr_init init1 init2) (fdr_par S step1 term1 step2 term2) fdr_term"
proof (rule subrelI)
  fix u X assume "(u, X) \<in> lts_failures (lts_both init1 init2) (lts_par S step1 step2) (lts_both term1 term2)"
  then obtain t s0 p q where i: "lts_both init1 init2 s0" and a: "lts_after (lts_par S step1 step2) s0 t (p, q)"
    and f: "u = t \<and> lts_refuses (lts_par S step1 step2) (lts_both term1 term2) (p, q) X
          \<or> u = t \<and> lts_both term1 term2 (p, q) \<and> Tick \<notin> X \<and> (\<forall>x. Tau x \<notin> X)
          \<or> u = t @ [Tick] \<and> lts_both term1 term2 (p, q) \<and> (\<forall>x. Tau x \<notin> X)"
    unfolding lts_failures_def by auto
  have i': "fdr_init init1 init2 (Some (fst s0), Some (snd s0))" using i by (simp add: fdr_init_def lts_both_def)
  note a' = par_reaches_ended[OF a, of term1 term2]
  have te: "fdr_term (ended term1 p, ended term2 q)" if "lts_both term1 term2 (p, q)" using both_ended[OF that] by (simp add: fdr_term_def)
  have "u = t \<and> lts_refuses (fdr_par S step1 term1 step2 term2) fdr_term (ended term1 p, ended term2 q) X
          \<or> u = t \<and> fdr_term (ended term1 p, ended term2 q) \<and> Tick \<notin> X \<and> (\<forall>x. Tau x \<notin> X)
          \<or> u = t @ [Tick] \<and> fdr_term (ended term1 p, ended term2 q) \<and> (\<forall>x. Tau x \<notin> X)"
    using f te par_refuses_fdr[of S step1 step2 term1 term2 p q X] by blast
  with i' a' show "(u, X) \<in> lts_failures (fdr_init init1 init2) (fdr_par S step1 term1 step2 term2) fdr_term"
    by (rule failuresI)
qed

(* 終了しうる状態がほかの遷移をもたないとき、2つの並行合成の安定失敗は等しい。 *)
theorem par_failures_fdr:
  assumes e: "ends_alone step1 term1" "ends_alone step2 term2"
  shows "lts_failures (lts_both init1 init2) (lts_par S step1 step2) (lts_both term1 term2)
       = lts_failures (fdr_init init1 init2) (fdr_par S step1 term1 step2 term2) fdr_term"
proof (rule equalityI[OF par_failures_sub_fdr], rule subrelI)
  fix u X assume "(u, X) \<in> lts_failures (fdr_init init1 init2) (fdr_par S step1 term1 step2 term2) fdr_term"
  then obtain t c0 c where i: "fdr_init init1 init2 c0" and a: "lts_after (fdr_par S step1 term1 step2 term2) c0 t c"
    and f: "u = t \<and> lts_refuses (fdr_par S step1 term1 step2 term2) fdr_term c X
          \<or> u = t \<and> fdr_term c \<and> Tick \<notin> X \<and> (\<forall>x. Tau x \<notin> X)
          \<or> u = t @ [Tick] \<and> fdr_term c \<and> (\<forall>x. Tau x \<notin> X)"
    unfolding lts_failures_def by auto
  from i obtain p0 q0 where c0: "c0 = (Some p0, Some q0)" and i': "lts_both init1 init2 (p0, q0)" by (auto simp: fdr_init_def lts_both_def)
  from fdr_after_par[OF a, of p0 q0] obtain p q where a': "lts_after (lts_par S step1 step2) (p0, q0) t (p, q)"
    and s: "side_of term1 p (fst c)" "side_of term2 q (snd c)" unfolding c0 by (auto simp: side_of_def)
  have te: "lts_both term1 term2 (p, q)" if "fdr_term c" using that s fdr_both unfolding fdr_term_def by auto
  have "u = t \<and> lts_refuses (lts_par S step1 step2) (lts_both term1 term2) (p, q) X
          \<or> u = t \<and> (lts_both term1 term2) (p, q) \<and> Tick \<notin> X \<and> (\<forall>x. Tau x \<notin> X)
          \<or> u = t @ [Tick] \<and> (lts_both term1 term2) (p, q) \<and> (\<forall>x. Tau x \<notin> X)"
    using f te fdr_refuses_par[OF e _ s, of S X] by blast
  with i' a' show "(u, X) \<in> lts_failures (lts_both init1 init2) (lts_par S step1 step2) (lts_both term1 term2)"
    by (rule failuresI)
qed

end
