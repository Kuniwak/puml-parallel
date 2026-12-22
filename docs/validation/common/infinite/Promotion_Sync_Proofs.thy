(* sync をもつ Promotion を、遷移系の上の演算子として定め、その性質を証明する（CSP_Proofs の証明の方針の層1）。

   大局の図は、辞書 d ごとに、局所の図の遷移系 step d をもつ。大局の図の状態は、辞書 d とキー k の組から局所の状態への関数である。
   sync は、イベント e に、e を同時に起こす辞書の列 S e を与える。S e が None のとき、e を同期する sync はない。
   同期する辞書は、それぞれ1つのキーのインスタンスで、同じイベント e を起こす。
   sync のない辞書が起こすイベントと、内部イベントは、1つのインスタンスだけが起こす。

   この理論が述べるのは、辞書を1つの親の状態で動かす Promotion である。
   内部表現の promote がこの演算子に一致すること（層2）は、IR_Promotion_Sync_Proofs が証明する。 *)
theory Promotion_Sync_Proofs imports Promotion_Proofs begin

section \<open>演算子\<close>

(* イベント a を同時に起こす辞書の列：a を同期する辞書の列か、a を同期しない1つの辞書である。 *)
definition movers :: "('a \<Rightarrow> 'd list option) \<Rightarrow> 'a event \<Rightarrow> 'd list \<Rightarrow> bool" where
  "movers S a ds \<longleftrightarrow> (\<exists>e. a = Visible e \<and> S e = Some ds) \<or>
                     (\<exists>d. ds = [d] \<and> (\<forall>e es. a = Visible e \<longrightarrow> S e = Some es \<longrightarrow> d \<notin> set es))"

(* 列 ds の各辞書の、列 ks の対応するキーのインスタンスが、局所のイベント a を同時に起こし、ほかのインスタンスは変わらない。
   大局のイベントは、辞書とキーの組の列と a の組である。 *)
definition lts_sync :: "('d \<Rightarrow> ('l option, 'a) step) \<Rightarrow> ('a \<Rightarrow> 'd list option)
    \<Rightarrow> ('d \<times> 'k \<Rightarrow> 'l option, ('d \<times> 'k) list \<times> 'a option) step" where
  "lts_sync step S G b G' \<longleftrightarrow> (\<exists>ds ks a. a \<noteq> Tick \<and> length ks = length ds \<and> movers S a ds \<and> b = at_key (zip ds ks) a \<and>
     (\<forall>(d, k) \<in> set (zip ds ks). step d (G (d, k)) a (G' (d, k))) \<and> (\<forall>i. i \<notin> set (zip ds ks) \<longrightarrow> G' i = G i))"

lemma syncE:
  assumes "lts_sync step S G b G'"
  obtains ds ks a where "a \<noteq> Tick" "length ks = length ds" "movers S a ds" "b = at_key (zip ds ks) a"
    "\<And>d k. (d, k) \<in> set (zip ds ks) \<Longrightarrow> step d (G (d, k)) a (G' (d, k))" "\<And>i. i \<notin> set (zip ds ks) \<Longrightarrow> G' i = G i"
  using assms unfolding lts_sync_def by blast

lemma syncI:
  assumes "a \<noteq> Tick" "length ks = length ds" "movers S a ds"
    "\<And>d k. (d, k) \<in> set (zip ds ks) \<Longrightarrow> step d (G (d, k)) a (G' (d, k))" "\<And>i. i \<notin> set (zip ds ks) \<Longrightarrow> G' i = G i"
  shows "lts_sync step S G (at_key (zip ds ks) a) G'"
  unfolding lts_sync_def
proof (intro exI conjI)
  show "\<forall>(d, k) \<in> set (zip ds ks). step d (G (d, k)) a (G' (d, k))" by (rule ballI, clarify, rule assms(4))
  show "\<forall>i. i \<notin> set (zip ds ks) \<longrightarrow> G' i = G i" by (intro allI impI, rule assms(5))
qed (rule assms refl)+

(* イベントは、動くインスタンスと局所のイベントを定める。 *)
theorem sync_frame:
  assumes st: "lts_sync step S G (at_key is a) G'" and a: "a \<noteq> Tick"
  shows "(d, k) \<in> set is \<Longrightarrow> step d (G (d, k)) a (G' (d, k))" "i \<notin> set is \<Longrightarrow> G' i = G i" "movers S a (map fst is)"
proof -
  from st obtain ds ks c where c: "c \<noteq> Tick" "length ks = length ds" "movers S c ds" "at_key is a = at_key (zip ds ks) c"
    "\<And>d k. (d, k) \<in> set (zip ds ks) \<Longrightarrow> step d (G (d, k)) c (G' (d, k))" "\<And>i. i \<notin> set (zip ds ks) \<Longrightarrow> G' i = G i" by (rule syncE) blast
  have e: "is = zip ds ks" "a = c" using at_key_inj[OF c(4) a] by blast+
  show "(d, k) \<in> set is \<Longrightarrow> step d (G (d, k)) a (G' (d, k))" unfolding e by (rule c(5))
  show "i \<notin> set is \<Longrightarrow> G' i = G i" unfolding e by (rule c(6))
  show "movers S a (map fst is)" unfolding e using c(2,3) by simp
qed

section \<open>sync のない Promotion との関係\<close>

lemma movers_none: "movers (\<lambda>_. None) a ds \<longleftrightarrow> (\<exists>d. ds = [d])" by (simp add: movers_def)

(* sync がないとき、大局の遷移は、1つの辞書の Promotion の遷移であり、ほかの辞書は変わらない。 *)
theorem sync_none:
  "lts_sync step (\<lambda>_. None) G b G' \<longleftrightarrow>
     (\<exists>d c. b = map_event (map_prod (\<lambda>k. [(d, k)]) id) c \<and> lts_promote (step d) (\<lambda>k. G (d, k)) c (\<lambda>k. G' (d, k)) \<and>
            (\<forall>e k. e \<noteq> d \<longrightarrow> G' (e, k) = G (e, k)))" (is "?L \<longleftrightarrow> ?R")
proof
  have ev: "map_event (map_prod (\<lambda>k. [(d, k)]) id) (at_key k a) = at_key [(d, k)] a" for d k and a :: "'c event" by (cases a) simp_all
  {
    assume ?L
    from this obtain ds ks a where a: "a \<noteq> Tick" "length ks = length ds" "movers (\<lambda>_. None) a ds" "b = at_key (zip ds ks) a"
      "\<And>d k. (d, k) \<in> set (zip ds ks) \<Longrightarrow> step d (G (d, k)) a (G' (d, k))" "\<And>i. i \<notin> set (zip ds ks) \<Longrightarrow> G' i = G i" by (rule syncE) blast
    from a(3) obtain d where d: "ds = [d]" unfolding movers_none by blast
    with a(2) obtain k where k: "ks = [k]" by (cases ks) simp_all
    have s: "step d (G (d, k)) a (G' (d, k))" using a(5) unfolding d k by simp
    have f: "G' i = G i" if "i \<noteq> (d, k)" for i using a(6)[of i] that unfolding d k by simp
    have "lts_promote (step d) (\<lambda>k. G (d, k)) (at_key k a) (\<lambda>k. G' (d, k))"
      unfolding lts_promote_def using a(1) s f by (intro exI[of _ k] exI[of _ a]) simp
    moreover have "b = map_event (map_prod (\<lambda>k. [(d, k)]) id) (at_key k a)" unfolding ev a(4) d k by simp
    ultimately show ?R using f by (intro exI[of _ d] exI[of _ "at_key k a"]) simp
  next
    assume ?R
    then obtain d c where c: "b = map_event (map_prod (\<lambda>k. [(d, k)]) id) c" "lts_promote (step d) (\<lambda>k. G (d, k)) c (\<lambda>k. G' (d, k))"
      "\<And>e k. e \<noteq> d \<Longrightarrow> G' (e, k) = G (e, k)" by blast
    from c(2) obtain k a where k: "a \<noteq> Tick" "c = at_key k a" "step d (G (d, k)) a (G' (d, k))" "\<And>j. j \<noteq> k \<Longrightarrow> G' (d, j) = G (d, j)"
      unfolding lts_promote_def by blast
    have "lts_sync step (\<lambda>_. None) G (at_key (zip [d] [k]) a) G'"
    proof (rule syncI[OF k(1)])
      show "movers (\<lambda>_. None) a [d]" unfolding movers_none by blast
      fix i assume i: "i \<notin> set (zip [d] [k])"
      obtain e j where e: "i = (e, j)" by (cases i)
      show "G' i = G i" unfolding e by (cases "e = d") (use i e k(4) c(3) in simp_all)
    qed (use k(3) in simp_all)
    thus ?L unfolding c(1) k(2) ev by simp
  }
qed

(* 1つの辞書だけを書いた sync は、sync がないことと同じである。 *)
theorem sync_single:
  assumes "\<And>e. T e = (case S e of Some [d] \<Rightarrow> None | o' \<Rightarrow> o')"
  shows "lts_sync step T = lts_sync step S"
proof -
  have "movers T a ds \<longleftrightarrow> movers S a ds" for a ds
  proof (cases a)
    case (Visible e)
    have v: "movers U a ds \<longleftrightarrow> U e = Some ds \<or> (\<exists>d. ds = [d] \<and> (\<forall>es. U e = Some es \<longrightarrow> d \<notin> set es))" for U unfolding Visible movers_def by simp
    consider (one) f where "S e = Some [f]" | (other) "T e = S e" using assms[of e] by (auto split: option.splits list.splits)
    thus ?thesis
    proof cases
      case (one f) hence n: "T e = None" using assms[of e] by simp
      have "(Some [f] = Some ds \<or> (\<exists>d. ds = [d] \<and> d \<noteq> f)) \<longleftrightarrow> (\<exists>d. ds = [d])" by (cases "ds = [f]") auto
      thus ?thesis unfolding v n one by simp
    next
      case other thus ?thesis unfolding v by simp
    qed
  qed (simp_all add: movers_def)
  thus ?thesis unfolding lts_sync_def by (intro ext) simp
qed

section \<open>射影\<close>

(* 大局で到達可能な状態では、どの辞書のどのインスタンスの局所の状態も、その辞書の局所の図で到達可能である。 *)
theorem sync_reach_local:
  assumes "lts_reach (\<lambda>G. \<forall>d k. init d (G (d, k))) (lts_sync step S) G"
  shows "lts_reach (init d) (step d) (G (d, k))"
  using assms
proof induction
  case (start G) thus ?case by (blast intro: lts_reach.start)
next
  case (succ G b G')
  from succ(2) obtain ds ks a where "a \<noteq> Tick" "length ks = length ds" "movers S a ds" "b = at_key (zip ds ks) a" and a:
    "\<And>d k. (d, k) \<in> set (zip ds ks) \<Longrightarrow> step d (G (d, k)) a (G' (d, k))" "\<And>i. i \<notin> set (zip ds ks) \<Longrightarrow> G' i = G i" by (rule syncE) blast
  show ?case
  proof (cases "(d, k) \<in> set (zip ds ks)")
    case True from lts_reach.succ[OF succ.IH a(1)[OF True]] show ?thesis .
  next
    case False from succ.IH show ?thesis unfolding a(2)[OF False] .
  qed
qed

(* 局所の図の不変条件は、大局の図のその辞書のすべてのインスタンスの不変条件である。 *)
corollary sync_invariant:
  assumes "\<And>s. lts_reach (init d) (step d) s \<Longrightarrow> I s" and "lts_reach (\<lambda>G. \<forall>d k. init d (G (d, k))) (lts_sync step S) G"
  shows "I (G (d, k))"
  by (rule assms(1)[OF sync_reach_local[OF assms(2)]])

section \<open>同期\<close>

(* 同期するイベントは、同期する辞書のすべてのインスタンスが起こせるとき、またそのときに限り起こせる。 *)
theorem sync_enabled:
  assumes S: "S e = Some ds" "distinct ds" and n: "length ks = length ds"
  shows "(\<exists>G'. lts_sync step S G (Visible (zip ds ks, Some e)) G') \<longleftrightarrow> (\<forall>(d, k) \<in> set (zip ds ks). \<exists>s. step d (G (d, k)) (Visible e) s)"
    (is "?L \<longleftrightarrow> ?R")
proof
  assume ?L
  then obtain G' where G': "lts_sync step S G (at_key (zip ds ks) (Visible e)) G'" by auto
  from sync_frame(1)[OF G'] show ?R by blast
next
  assume ?R
  hence "\<forall>i. \<exists>s. i \<in> set (zip ds ks) \<longrightarrow> step (fst i) (G i) (Visible e) s" by auto
  from choice[OF this] obtain f where f: "\<And>i. i \<in> set (zip ds ks) \<Longrightarrow> step (fst i) (G i) (Visible e) (f i)" by blast
  have "lts_sync step S G (at_key (zip ds ks) (Visible e)) (\<lambda>i. if i \<in> set (zip ds ks) then f i else G i)"
  proof (rule syncI)
    show "movers S (Visible e) ds" using S(1) unfolding movers_def by blast
    fix d k assume "(d, k) \<in> set (zip ds ks)"
    with f[OF this] show "step d (G (d, k)) (Visible e) (if (d, k) \<in> set (zip ds ks) then f (d, k) else G (d, k))" by simp
  qed (use n in simp_all)
  thus ?L by auto
qed

(* 同期するイベントを、同期する辞書の一部のインスタンスだけが起こすことはない。 *)
theorem sync_together:
  assumes "S e = Some ds" and "lts_sync step S G (Visible (is, Some e)) G'" and "(d, k) \<in> set is" "d \<in> set ds"
  shows "map fst is = ds"
proof -
  have "movers S (Visible e) (map fst is)" using sync_frame(3)[of step S G "is" "Visible e" G'] assms(2) by simp
  moreover have "d \<in> set (map fst is)" using assms(3) by force
  ultimately show ?thesis using assms(1,4) unfolding movers_def by auto
qed

section \<open>インスタンスどうしの独立\<close>

(* 共通のインスタンスをもたない2つのイベントは、順序を入れ替えても同じ状態に至る。 *)
theorem sync_commute:
  assumes dj: "set is \<inter> set js = {}" and a: "a \<noteq> Tick" "b \<noteq> Tick"
    and st: "lts_sync step S G (at_key is a) G1" "lts_sync step S G1 (at_key js b) G2"
  shows "\<exists>G1'. lts_sync step S G (at_key js b) G1' \<and> lts_sync step S G1' (at_key is a) G2"
proof (intro exI conjI)
  note f1 = sync_frame[OF st(1) a(1)] and f2 = sync_frame[OF st(2) a(2)]
  let ?H = "\<lambda>i. if i \<in> set js then G2 i else G i"
  have z: "zip (map fst xs) (map snd xs) = xs" for xs :: "('a \<times> 'b) list" by (rule zip_map_fst_snd)
  have "lts_sync step S G (at_key (zip (map fst js) (map snd js)) b) ?H"
  proof (rule syncI[OF a(2) _ f2(3)], unfold z)
    fix d k assume i: "(d, k) \<in> set js"
    hence "(d, k) \<notin> set is" using dj by blast
    with f2(1)[OF i] f1(2)[OF this] i show "step d (G (d, k)) b (?H (d, k))" by simp
  qed simp_all
  thus "lts_sync step S G (at_key js b) ?H" unfolding z .
  have "lts_sync step S ?H (at_key (zip (map fst is) (map snd is)) a) G2"
  proof (rule syncI[OF a(1) _ f1(3)], unfold z)
    fix d k assume i: "(d, k) \<in> set is"
    hence "(d, k) \<notin> set js" using dj by blast
    with f1(1)[OF i] f2(2)[OF this] show "step d (?H (d, k)) a (G2 (d, k))" by simp
  next
    fix i assume i: "i \<notin> set is"
    show "G2 i = ?H i" by (cases "i \<in> set js") (use f1(2)[OF i] f2(2)[of i] in simp_all)
  qed simp
  thus "lts_sync step S ?H (at_key is a) G2" unfolding z .
qed

section \<open>反例\<close>

(* 同期する相手の辞書のインスタンスがイベントを起こせないと、同期したイベントは起こせない。sync がなければ、起こせる。 *)
definition only :: "bool \<Rightarrow> (unit option, unit) step" where "only d s b s' \<longleftrightarrow> d \<and> s = None \<and> b = Visible () \<and> s' = Some ()"

lemma
  "\<not> lts_sync only (\<lambda>_. Some [True, False]) Map.empty (Visible ([(True, k), (False, j)], Some ())) G"
  "lts_sync only (\<lambda>_. None) Map.empty (Visible ([(True, k)], Some ())) (Map.empty((True, k) := Some ()))"
proof -
  show "\<not> lts_sync only (\<lambda>_. Some [True, False]) Map.empty (Visible ([(True, k), (False, j)], Some ())) G"
  proof
    assume "lts_sync only (\<lambda>_. Some [True, False]) Map.empty (Visible ([(True, k), (False, j)], Some ())) G"
    hence "lts_sync only (\<lambda>_. Some [True, False]) Map.empty (at_key [(True, k), (False, j)] (Visible ())) G" by simp
    from sync_frame(1)[OF this, of False j] show False by (simp add: only_def)
  qed
  have "lts_sync only (\<lambda>_. None) Map.empty (at_key (zip [True] [k]) (Visible ())) (Map.empty((True, k) := Some ()))"
  proof (rule syncI)
    show "movers (\<lambda>_. None) (Visible ()) [True]" unfolding movers_none by blast
  qed (simp_all add: only_def)
  thus "lts_sync only (\<lambda>_. None) Map.empty (Visible ([(True, k)], Some ())) (Map.empty((True, k) := Some ()))" by simp
qed

end
