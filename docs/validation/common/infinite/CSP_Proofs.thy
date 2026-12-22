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
   FDR の CSP は、一方の ✓ を内部イベントにして、その側を Ω に遷移させる。この2つは、終了しうる状態が ✓ のほかの遷移も
   もつとき、異なる安定失敗を与えうる。例：P = SKIP □ b → STOP と Q = a → SKIP の P ||| Q。
   図と内部表現は、この状態をもたない：終端の辺が出る状態からは、ほかの辺が出ない
   （SYNTAX_ja.md の意味解析の条件1、INTERNAL_REPRESENTATION_ja.md の不変条件10）。
   LTS_Proofs は、この条件を遷移系の条件 ends_alone とする。層2は、不変条件10から ends_alone を導く。 *)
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

end
