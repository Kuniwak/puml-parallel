(* Promotion を、遷移系の上の演算子として定め、その性質を証明する（CSP_Proofs の証明の方針の層1）。

   局所の図の遷移系の状態は、'l option である。None は、インスタンスが存在しない状態（局所の図の [*]）を表す。
   したがって、インスタンスを作る辺は None からの遷移であり、インスタンスを消す辺は None への遷移である。
   大局の図の遷移系の状態は、キーから局所の状態への関数（辞書）である。

   この理論が述べるのは、1つの辞書を1つの親の状態で動かし、sync をもたない Promotion である。
   複数の辞書と sync をもつ Promotion は、Promotion_Sync_Proofs が述べる。
   内部表現の promote がこの演算子に一致すること（層2）は、IR_Promotion_Proofs が証明する。 *)
theory Promotion_Proofs imports LTS_Proofs begin

section \<open>演算子\<close>

(* 持ち上げたイベント：キー k と局所のイベントの組。局所の内部イベントは、キーを元のイベントにもつ内部イベントになる
   （IR_Ops_Spec の lift_pattern に同じ）。 *)
fun at_key :: "'k \<Rightarrow> 'a event \<Rightarrow> ('k \<times> 'a option) event" where
  "at_key k (Visible a) = Visible (k, Some a)"
| "at_key k (Tau x) = Tau (Some (k, x))"
| "at_key k Tick = Tick"

(* 1つのキー k のインスタンスだけが、局所の図の遷移を1つ起こす。局所の図は ✓ をもたない。 *)
definition lts_promote :: "('l option, 'a) step \<Rightarrow> ('k \<Rightarrow> 'l option, 'k \<times> 'a option) step" where
  "lts_promote step G b G' \<longleftrightarrow> (\<exists>k a. a \<noteq> Tick \<and> b = at_key k a \<and> step (G k) a (G' k) \<and> (\<forall>j. j \<noteq> k \<longrightarrow> G' j = G j))"

(* 大局の初期状態：どのキーの局所の状態も、init を満たす。 *)
definition lts_each :: "('l option \<Rightarrow> bool) \<Rightarrow> ('k \<Rightarrow> 'l option) \<Rightarrow> bool" where
  "lts_each init G \<longleftrightarrow> (\<forall>k. init (G k))"

lemma at_key_inj: "at_key k a = at_key j b \<Longrightarrow> a \<noteq> Tick \<Longrightarrow> k = j \<and> a = b"
  by (cases a; cases b) auto

lemma promoteI: "a \<noteq> Tick \<Longrightarrow> step (G k) a s \<Longrightarrow> lts_promote step G (at_key k a) (G(k := s))"
  unfolding lts_promote_def by (intro exI[of _ k] exI[of _ a]) simp

lemma promoteE:
  assumes "lts_promote step G b G'"
  obtains k a where "a \<noteq> Tick" "b = at_key k a" "step (G k) a (G' k)" "G' = G(k := G' k)"
proof -
  from assms obtain k a where k: "a \<noteq> Tick" "b = at_key k a" "step (G k) a (G' k)" "\<forall>j. j \<noteq> k \<longrightarrow> G' j = G j"
    unfolding lts_promote_def by blast
  have "G' = G(k := G' k)" by (rule ext) (simp add: k(4))
  with k(1-3) show ?thesis by (rule that)
qed

(* フレーム則：キー k のイベントは、ほかのキーのインスタンスを変えない。 *)
theorem promote_frame:
  assumes st: "lts_promote step G (at_key k a) G'" and a: "a \<noteq> Tick"
  shows "step (G k) a (G' k)" "j \<noteq> k \<Longrightarrow> G' j = G j"
  using st at_key_inj[of k a] a unfolding lts_promote_def by blast+

section \<open>射影\<close>

(* 大局で到達可能な状態では、どのインスタンスの局所の状態も、局所の図で到達可能である。 *)
theorem promote_reach_local:
  assumes "lts_reach (lts_each init) (lts_promote step) G"
  shows "lts_reach init step (G k)"
  using assms
proof induction
  case (start G) thus ?case unfolding lts_each_def by (blast intro: lts_reach.start)
next
  case (succ G b G')
  from succ(2) obtain j a where j: "step (G j) a (G' j)" "\<And>i. i \<noteq> j \<Longrightarrow> G' i = G i" unfolding lts_promote_def by blast
  show ?case
  proof (cases "k = j")
    case True with succ.IH j(1) show ?thesis by (blast intro: lts_reach.succ)
  next
    case False with succ.IH j(2) show ?thesis by simp
  qed
qed

(* 局所の図の不変条件は、大局の図のすべてのインスタンスの不変条件である。 *)
corollary promote_invariant:
  assumes "\<And>s. lts_reach init step s \<Longrightarrow> I s" and "lts_reach (lts_each init) (lts_promote step) G"
  shows "I (G k)"
  by (rule assms(1)[OF promote_reach_local[OF assms(2)]])

(* 逆に、局所の図で到達可能な状態には、大局の図のどのキーのインスタンスも到達できる。 *)
theorem promote_reach_global:
  assumes no_tick: "\<And>s s'. \<not> step s Tick s'" and "lts_reach init step s"
  shows "\<exists>G. lts_reach (lts_each init) (lts_promote step) G \<and> G k = s"
  using assms(2)
proof induction
  case (start s)
  have "lts_each init (\<lambda>_. s)" using start unfolding lts_each_def by blast
  thus ?case by (blast intro: lts_reach.start)
next
  case (succ s b s')
  then obtain G where G: "lts_reach (lts_each init) (lts_promote step) G" "G k = s" by blast
  have "b \<noteq> Tick" using succ(2) no_tick by blast
  with succ(2) G(2) have "lts_promote step G (at_key k b) (G(k := s'))" by (intro promoteI) simp_all
  from lts_reach.succ[where step = "lts_promote step", OF G(1) this] show ?case by (intro exI[of _ "G(k := s')"] conjI fun_upd_same)
qed

(* 大局の可視イベントの列から、キー k の局所のイベントを取り出した列。 *)
fun project :: "'k \<Rightarrow> ('k \<times> 'a option) event list \<Rightarrow> 'a event list" where
  "project k [] = []"
| "project k (Visible (j, Some a) # t) = (if j = k then Visible a # project k t else project k t)"
| "project k (_ # t) = project k t"

(* 大局の図の動作を1つのキーに射影したものは、局所の図の動作である。 *)
theorem promote_after_local:
  assumes "lts_after (lts_promote step) G t G'"
  shows "lts_after step (G k) (project k t) (G' k)"
  using assms
proof induction
  case (nil G) show ?case by (simp add: lts_after.nil)
next
  case (tau G x G' t G'')
  from promoteE[OF tau(1)] obtain j a where j: "a \<noteq> Tick" "Tau x = at_key j a" "step (G j) a (G' j)" "G' = G(j := G' j)" by blast
  then obtain y where y: "a = Tau y" by (cases a) auto
  show ?case
  proof (cases "k = j")
    case True with j(3) y tau.IH show ?thesis by (blast intro: lts_after.tau)
  next
    case False hence "G' k = G k" using j(4) by (metis fun_upd_other)
    with tau.IH show ?thesis by simp
  qed
next
  case (vis G e G' t G'')
  from promoteE[OF vis(1)] obtain j a where j: "a \<noteq> Tick" "Visible e = at_key j a" "step (G j) a (G' j)" "G' = G(j := G' j)" by blast
  then obtain y where y: "a = Visible y" "e = (j, Some y)" by (cases a) auto
  show ?case
  proof (cases "k = j")
    case True
    have "lts_after step (G j) (Visible y # project j t) (G'' j)" by (rule lts_after.vis) (use j(3) y vis.IH True in simp_all)
    thus ?thesis unfolding y(2) True by simp
  next
    case False hence "G' k = G k" using j(4) by (metis fun_upd_other)
    with vis.IH show ?thesis unfolding y(2) using False by simp
  qed
qed

section \<open>インスタンスどうしの独立\<close>

(* 異なるキーのイベントは、順序を入れ替えても同じ状態に至る。 *)
theorem promote_commute:
  assumes k: "j \<noteq> k" and a: "a \<noteq> Tick" "b \<noteq> Tick"
    and st: "lts_promote step G (at_key j a) G1" "lts_promote step G1 (at_key k b) G2"
  shows "\<exists>G1'. lts_promote step G (at_key k b) G1' \<and> lts_promote step G1' (at_key j a) G2"
proof (intro exI conjI)
  note f1 = promote_frame[OF st(1) a(1)] and f2 = promote_frame[OF st(2) a(2)]
  have "step (G k) b (G2 k)" using f2(1) f1(2)[of k] k by simp
  thus "lts_promote step G (at_key k b) (G(k := G2 k))" by (rule promoteI[OF a(2)])
  have "step ((G(k := G2 k)) j) a (G2 j)" using f1(1) f2(2)[of j] k by simp
  from promoteI[of a step "G(k := G2 k)" j "G2 j", OF a(1) this]
  have "lts_promote step (G(k := G2 k)) (at_key j a) ((G(k := G2 k))(j := G2 j))" .
  moreover have "(G(k := G2 k))(j := G2 j) = G2"
  proof
    fix i show "((G(k := G2 k))(j := G2 j)) i = G2 i" using f1(2)[of i] f2(2)[of i] by simp
  qed
  ultimately show "lts_promote step (G(k := G2 k)) (at_key j a) G2" by simp
qed

(* キーの対称性：キーの置換 p は、大局の遷移を保つ。 *)
theorem promote_symmetry:
  fixes step :: "('l option, 'a) step" and p :: "'k \<Rightarrow> 'k"
  assumes p: "bij p"
  shows "lts_promote step (G \<circ> p) b (G' \<circ> p) \<longleftrightarrow> lts_promote step G (map_event (map_prod p id) b) G'"
proof -
  have ev: "map_event (map_prod p id) (at_key k a) = at_key (p k) a" for k and a :: "'a event" by (cases a) simp_all
  have inj: "map_event (map_prod p id) b = map_event (map_prod p id) c \<Longrightarrow> b = c" for b c :: "('k \<times> 'a option) event"
    using event.inj_map[OF prod.inj_map[OF bij_is_inj[OF p] inj_on_id]] by (rule injD)
  have eq: "map_event (map_prod p id) b = at_key (p k) a \<longleftrightarrow> b = at_key k a" for k and a :: "'a event"
    unfolding ev[symmetric] using inj by blast
  have others: "(\<forall>j. j \<noteq> k \<longrightarrow> G' (p j) = G (p j)) \<longleftrightarrow> (\<forall>i. i \<noteq> p k \<longrightarrow> G' i = G i)" for k
  proof (intro iffI allI impI)
    fix i assume h: "\<forall>j. j \<noteq> k \<longrightarrow> G' (p j) = G (p j)" and i: "i \<noteq> p k"
    obtain j where j: "i = p j" using bij_is_surj[OF p] by (rule surjE)
    with i have "j \<noteq> k" by blast
    with h show "G' i = G i" unfolding j by blast
  next
    fix j assume h: "\<forall>i. i \<noteq> p k \<longrightarrow> G' i = G i" and j: "j \<noteq> k"
    hence "p j \<noteq> p k" using bij_is_inj[OF p] by (simp add: inj_eq)
    with h show "G' (p j) = G (p j)" by blast
  qed
  have onto: "(\<exists>i. P i) \<longleftrightarrow> (\<exists>k. P (p k))" for P using bij_is_surj[OF p] by (metis surjD)
  have "lts_promote step G (map_event (map_prod p id) b) G' \<longleftrightarrow>
        (\<exists>k a. a \<noteq> Tick \<and> map_event (map_prod p id) b = at_key (p k) a \<and> step (G (p k)) a (G' (p k)) \<and> (\<forall>i. i \<noteq> p k \<longrightarrow> G' i = G i))"
    unfolding lts_promote_def by (rule onto)
  also have "\<dots> \<longleftrightarrow> lts_promote step (G \<circ> p) b (G' \<circ> p)"
    unfolding lts_promote_def others[symmetric] eq comp_def by (rule refl)
  finally show ?thesis by blast
qed

section \<open>局所の図の置き換え\<close>

(* 局所の図を強双模倣なものに置き換えても、大局の図は強双模倣である。 *)
theorem promote_cong:
  assumes B: "lts_bisimilar init1 step1 (\<lambda>_. False) init2 step2 (\<lambda>_. False)"
  shows "lts_bisimilar (lts_each init1) (lts_promote step1) (\<lambda>_. False)
           (lts_each init2 :: ('k \<Rightarrow> _) \<Rightarrow> _) (lts_promote step2) (\<lambda>_. False)"
proof -
  from B obtain R where R: "lts_bisim R step1 (\<lambda>_. False) step2 (\<lambda>_. False)"
    and i: "\<And>s. init1 s \<Longrightarrow> \<exists>t. init2 t \<and> R s t" "\<And>t. init2 t \<Longrightarrow> \<exists>s. init1 s \<and> R s t" unfolding lts_bisimilar_def by blast
  let ?R = "\<lambda>(G :: 'k \<Rightarrow> _) H. \<forall>k. R (G k) (H k)"
  have "lts_bisim ?R (lts_promote step1) (\<lambda>_. False) (lts_promote step2) (\<lambda>_. False)"
  proof (rule bisimI)
    fix G H b G' assume r: "?R G H" and st: "lts_promote step1 G b G'"
    from promoteE[OF st] obtain k a where k: "a \<noteq> Tick" "b = at_key k a" "step1 (G k) a (G' k)" "G' = G(k := G' k)" by blast
    from bisimD1[OF R _ k(3)] r obtain t where t: "step2 (H k) a t" "R (G' k) t" by blast
    have "?R G' (H(k := t))" using r t(2) k(4) by (metis fun_upd_apply)
    with promoteI[of a step2 H k t, OF k(1) t(1)] show "\<exists>H'. lts_promote step2 H b H' \<and> ?R G' H'" unfolding k(2) by blast
  next
    fix G H b H' assume r: "?R G H" and st: "lts_promote step2 H b H'"
    from promoteE[OF st] obtain k a where k: "a \<noteq> Tick" "b = at_key k a" "step2 (H k) a (H' k)" "H' = H(k := H' k)" by blast
    from bisimD2[OF R _ k(3)] r obtain s where s: "step1 (G k) a s" "R s (H' k)" by blast
    have "?R (G(k := s)) H'" using r s(2) k(4) by (metis fun_upd_apply)
    with promoteI[of a step1 G k s, OF k(1) s(1)] show "\<exists>G'. lts_promote step1 G b G' \<and> ?R G' H'" unfolding k(2) by blast
  qed simp
  moreover have "\<exists>H. lts_each init2 H \<and> ?R G H" if "lts_each init1 G" for G
  proof -
    have "\<forall>k. \<exists>t. init2 t \<and> R (G k) t" using that i(1) unfolding lts_each_def by blast
    from choice[OF this] show ?thesis unfolding lts_each_def by blast
  qed
  moreover have "\<exists>G. lts_each init1 G \<and> ?R G H" if "lts_each init2 H" for H
  proof -
    have "\<forall>k. \<exists>s. init1 s \<and> R s (H k)" using that i(2) unfolding lts_each_def by blast
    from choice[OF this] show ?thesis unfolding lts_each_def by blast
  qed
  ultimately show ?thesis unfolding lts_bisimilar_def by (intro exI[of _ ?R] conjI allI impI) blast+
qed

section \<open>constrain\<close>

(* constrain：大局の状態とイベントについての条件 C を満たす遷移だけを残す。 *)
definition lts_constrain :: "('s \<Rightarrow> 'a event \<Rightarrow> bool) \<Rightarrow> ('s, 'a) step \<Rightarrow> ('s, 'a) step" where
  "lts_constrain C step s b s' \<longleftrightarrow> C s b \<and> step s b s'"

(* 2つの constrain は、その連言の constrain に等しい。 *)
theorem constrain_conj: "lts_constrain C (lts_constrain D step) = lts_constrain (\<lambda>s b. C s b \<and> D s b) step"
  unfolding lts_constrain_def by (intro ext) blast

(* つねに真の constrain は、何も変えない。つねに偽の constrain は、すべての遷移を除くので、結果は STOP である。 *)
theorem constrain_true: "lts_constrain (\<lambda>_ _. True) step = step"
  unfolding lts_constrain_def by simp

theorem constrain_false: "lts_constrain (\<lambda>_ _. False) step = (\<lambda>_ _ _. False)"
  unfolding lts_constrain_def by simp

corollary constrain_false_stop:
  assumes "init s0"
  shows "lts_bisimilar init (lts_constrain (\<lambda>_ _. False) step) (\<lambda>_. False) (\<lambda>_::unit. True) (\<lambda>_ _ _. False) (\<lambda>_. False)"
  unfolding constrain_false lts_bisimilar_def lts_bisim_def using assms by (intro exI[of _ "\<lambda>_ _. True"]) auto

(* この2つの性質に、「遷移の有無は、その状態とイベントでの条件の真偽だけで決まる」という性質を加えると、演算子は1つに定まる。
   したがって、この3つの性質は、lts_constrain の定義と同値である。 *)
theorem constrain_unique:
  assumes "F (\<lambda>_ _. True) = step" "F (\<lambda>_ _. False) = (\<lambda>_ _ _. False)"
    and pointwise: "\<And>C D s b s'. C s b = D s b \<Longrightarrow> F C s b s' = F D s b s'"
  shows "F C = lts_constrain C step"
proof (intro ext)
  fix s b s' show "F C s b s' = lts_constrain C step s b s'"
    using pointwise[of C s b "\<lambda>_ _. C s b" s'] assms(1,2) by (cases "C s b") (simp_all add: lts_constrain_def)
qed

(* constrain は、トレースと到達可能な状態を増やさない。 *)
theorem constrain_traces: "lts_traces init (lts_constrain C step) term \<subseteq> lts_traces init step term"
  by (rule lts_traces_mono) (simp_all add: lts_constrain_def)

theorem constrain_reach: "lts_reach init (lts_constrain C step) s \<Longrightarrow> lts_reach init step s"
  by (rule lts_reach_mono[of init init step "lts_constrain C step"]) (simp_all add: lts_constrain_def)

(* したがって、局所の図の不変条件は、constrain を付けた大局の図のすべてのインスタンスでも成り立つ。 *)
corollary constrained_promote_invariant:
  assumes "\<And>s. lts_reach init step s \<Longrightarrow> I s"
    and "lts_reach (lts_each init) (lts_constrain C (lts_promote step)) G"
  shows "I (G k)"
  by (rule promote_invariant[OF assms(1) constrain_reach[OF assms(2)]])

(* 反例：真と偽の性質と、連言の性質だけでは、演算子は定まらない。条件がつねに真でないとき、すべての遷移を除く演算子 all_or_none も、
   この3つの性質を満たすが、lts_constrain と異なる。 *)
definition all_or_none :: "('s \<Rightarrow> 'a event \<Rightarrow> bool) \<Rightarrow> ('s, 'a) step \<Rightarrow> ('s, 'a) step" where
  "all_or_none C step s b s' \<longleftrightarrow> (\<forall>u c. C u c) \<and> step s b s'"

lemma "all_or_none (\<lambda>_ _. True) step = step" "all_or_none (\<lambda>_ _. False) step = (\<lambda>_ _ _. False)"
  "all_or_none C (all_or_none D step) = all_or_none (\<lambda>s b. C s b \<and> D s b) step"
  unfolding all_or_none_def by (auto intro!: ext)

lemma "lts_constrain (\<lambda>s _. s) (\<lambda>_ _ _. True) True Tick True" "\<not> all_or_none (\<lambda>s _. s) (\<lambda>_ _ _. True) True Tick True"
  unfolding lts_constrain_def all_or_none_def by auto

(* 反例：constrain は、フレーム則と違って、インスタンスどうしの独立を保たない。
   ほかのインスタンスが存在しないときだけ作れるという constrain を付けると、2つのキーのインスタンスは、どちらも単独では作れるが、
   続けて作ることはできない。 *)
definition create :: "(unit option, unit) step" where "create s b s' \<longleftrightarrow> s = None \<and> b = Visible () \<and> s' = Some ()"
definition alone :: "(bool \<Rightarrow> unit option) \<Rightarrow> (bool \<times> unit option) event \<Rightarrow> bool" where "alone G b \<longleftrightarrow> G = Map.empty"

lemma
  "lts_constrain alone (lts_promote create) Map.empty (at_key k (Visible ())) (Map.empty(k := Some ()))"
  "\<not> lts_constrain alone (lts_promote create) (Map.empty(k := Some ())) (at_key j (Visible ())) G"
proof -
  have "lts_promote create Map.empty (at_key k (Visible ())) (Map.empty(k := Some ()))" by (rule promoteI) (simp_all add: create_def)
  thus "lts_constrain alone (lts_promote create) Map.empty (at_key k (Visible ())) (Map.empty(k := Some ()))"
    unfolding lts_constrain_def alone_def by blast
  have "Map.empty(k := Some ()) \<noteq> Map.empty" by (metis fun_upd_same option.distinct(1))
  thus "\<not> lts_constrain alone (lts_promote create) (Map.empty(k := Some ())) (at_key j (Visible ())) G"
    unfolding lts_constrain_def alone_def by blast
qed

end
