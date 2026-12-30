(* sync をもつ図の、内部表現の promote_all（IR_Ops_Spec）の正しさ（CSP_Proofs の証明の方針の層2）：
   promote_all が作る図の遷移は、もとの図の遷移か、sync が定める辞書の列の、辞書ごとに1つのキーのインスタンスが、
   同じ局所のイベントで同時に動く遷移である（sync_step）。
   後者は、局所の図の遷移系に Promotion_Sync_Proofs の演算子を施したものの遷移であり（sync_sound）、
   逆に、その演算子の遷移のうち、キーが型の値で、constrain が許すものは、どれも大局の図で起こせる（sync_complete）。

   証明は5つに分かれる。
   - 局所の図のイベントパターンを単一化した結果と加えるガードは、どのイベントパターンも同じ値を許すことを表す（unify_all_patterns_admits）。
   - 組み合わせた辺が受信する大局の値は、キーと局所の値を入れ子の組にしたものであり、辺ごとのキーの式は、その辺のキーを読む（key_at_value）。
   - 持ち上げる前の辺の1本は、キーのインスタンスが起こす局所の図の遷移の1つである（gen_sound、gen_complete）。
   - sync が選んだ辺を組み合わせた1本の辺は、選んだどの辺も同じ局所の値で遷移できるときに限り遷移し、選んだどの辺の事後条件も満たす（lift_synced_edges_correct）。
   - sync の辺の遷移は、同期するどの辞書でも、1つのキーのインスタンスが、同じ局所のイベントで同時に動く遷移である（sync_fires）。

   対象は、局所の図が promote をもたない Promotion である（局所の図が promote をもつ場合は、IR_Promotion_Nested_Proofs がこの場合に帰着させる）。同じ辞書をいくつもの親の状態で動かしてもよく、
   親の状態ごとに、その状態からの遷移を述べる。promote をもたない状態からの遷移は、もとの図の遷移である（other_step）。
   仮定を満たす図の例は、IR_Promotion_Examples が与える。 *)
theory IR_Promotion_Sync_Proofs imports IR_Promotion_Proofs Promotion_Sync_Proofs begin

context ist_builtin begin


section \<open>同期するイベントパターンの単一化\<close>

(* q は大局の値を受信する識別子、w は大局の値、r は大局の事前の状態変数の値、v は局所の値である。 *)
context
  fixes q :: string and w :: 'v and r :: "'v env" and v :: 'v
begin

(* 式 e の値は、受信変数 q の値が w である限り、ほかの受信変数と事後の状態変数の値によらず u である。 *)
definition fixed :: "ist \<Rightarrow> 'v \<Rightarrow> bool" where
  "fixed e u \<longleftrightarrow> (\<forall>M s. M q = Some w \<longrightarrow> denotes e M r s = u)"

(* イベントパターンが送る式。リテラルを含む。 *)
fun sends :: "event_pattern \<Rightarrow> ist option" where
  "sends (Chan c l) = Some l"
| "sends (Send c e) = Some e"
| "sends _ = None"

definition settled :: "event_pattern \<Rightarrow> bool" where
  "settled p \<longleftrightarrow> (\<forall>e. sends p = Some e \<longrightarrow> (\<exists>u. fixed e u))"

(* イベントパターン p のフィールドの値が v でありうる。受信は、どの値も許す。 *)
definition admits :: "event_pattern \<Rightarrow> bool" where
  "admits p \<longleftrightarrow> (\<forall>e. sends p = Some e \<longrightarrow> fixed e v)"

(* 置き換え \<sigma> は、イベントパターン p の受信変数を、単一化した結果 u が受信する変数でなければ、値が v の式に置き換える。 *)
definition gives :: "event_pattern \<Rightarrow> (string \<times> ist) list \<Rightarrow> event_pattern \<Rightarrow> bool" where
  "gives u \<sigma> p \<longleftrightarrow> (\<forall>(y, t) \<in> set \<sigma>. y \<noteq> q \<and> (\<forall>M s. M q = Some w \<longrightarrow> (\<forall>z \<in> set (recv_vars_of u). M z = Some v) \<longrightarrow> denotes t M r s = v)) \<and>
                 (\<forall>y \<in> set (recv_vars_of p). y \<in> fst ` set \<sigma> \<or> recv_vars_of u = [y])"

lemma fixed_eq: "fixed e u \<Longrightarrow> fixed e u' \<longleftrightarrow> u = u'"
  unfolding fixed_def by (metis fun_upd_same)

lemma fixed_guard: "fixed a u \<Longrightarrow> fixed b u' \<Longrightarrow> M q = Some w \<Longrightarrow> guard_holds (Equal a b) M r \<longleftrightarrow> u = u'"
  unfolding fixed_def guard_equal by simp

lemma unify_admits:
  assumes u: "unify_patterns p p' = Some (u, gs, \<sigma>, \<tau>)" and s: "settled p" "settled p'" and n: "q \<notin> set (recv_vars_of p) \<union> set (recv_vars_of p')"
  shows "M q = Some w \<Longrightarrow> admits p \<and> admits p' \<longleftrightarrow> admits u \<and> (\<forall>g \<in> set gs. guard_holds g M r)"
    "admits p \<Longrightarrow> admits p' \<Longrightarrow> gives u \<sigma> p \<and> gives u \<tau> p'"
    "settled u \<and> set (recv_vars_of u) \<subseteq> set (recv_vars_of p) \<union> set (recv_vars_of p') \<and> (pattern_field u = None \<longleftrightarrow> pattern_field p = None)"
proof -
  have give: "gives u' [(y, t)] (Recv c y)" if "y \<noteq> q" "fixed t v" for u' y t c
    using that unfolding gives_def fixed_def by simp
  have nil: "gives u' [] u'" for u' unfolding gives_def
  proof (intro conjI ballI)
    fix y assume y: "y \<in> set (recv_vars_of u')"
    then obtain x xs where x: "recv_vars_of u' = x # xs" by (cases "recv_vars_of u'") simp_all
    from recv_single[OF x] y show "y \<in> fst ` set [] \<or> recv_vars_of u' = [y]" unfolding x by simp
  qed simp
  have none: "gives u' [] p" if "recv_vars_of p = []" for u' p using that unfolding gives_def by simp
  have R: "((M q = Some w \<longrightarrow> (admits p \<and> admits p' \<longleftrightarrow> admits u \<and> (\<forall>g \<in> set gs. guard_holds g M r))) \<and>
    (admits p \<longrightarrow> admits p' \<longrightarrow> gives u \<sigma> p \<and> gives u \<tau> p')) \<and>
    (settled u \<and> set (recv_vars_of u) \<subseteq> set (recv_vars_of p) \<union> set (recv_vars_of p') \<and> (pattern_field u = None \<longleftrightarrow> pattern_field p = None))"
  proof -
    have k: "recv_vars_of p = [] \<and> pattern_field p \<noteq> None" if "sends p = Some e" for p e using that by (cases p) simp_all
    consider (ev) d where "p = EvName d" "p' = EvName d" "u = EvName d" "gs = []" "\<sigma> = []" "\<tau> = []"
      | (ss) a b where "sends p = Some a" "sends p' = Some b" "sends u = Some a \<or> sends u = Some b" "gs = [Equal a b]" "\<sigma> = []" "\<tau> = []"
      | (rs) d x where "p = Recv d x" "p' = u" "sends u \<noteq> None" "gs = []" "\<sigma> = [(x, the (sends u))]" "\<tau> = []"
      | (sr) d x where "p' = Recv d x" "p = u" "sends u \<noteq> None" "gs = []" "\<tau> = [(x, the (sends u))]" "\<sigma> = []"
      | (rr) d x y where "p = Recv d x" "p' = Recv d y" "u = Recv d x" "gs = []" "\<sigma> = []" "\<tau> = [(y, RecvVar x)]"
      using u by (cases p; cases p') (auto split: if_splits)
    thus ?thesis
    proof cases
      case ev thus ?thesis by (simp add: admits_def settled_def none)
    next
      case ss
      obtain x y where f: "fixed a x" "fixed b y" using s ss(1,2) unfolding settled_def by auto
      have ku: "recv_vars_of u = [] \<and> pattern_field u \<noteq> None" using ss(3) k by blast
      have "settled u" using ss(3) f by (auto simp: settled_def)
      moreover have "admits p \<and> admits p' \<longleftrightarrow> admits u \<and> (\<forall>g \<in> set gs. guard_holds g M r)" if M: "M q = Some w"
        using ss(1-3) fixed_eq[OF f(1), of v] fixed_eq[OF f(2), of v] fixed_guard[where M = M, OF f M] unfolding admits_def ss(4) by auto
      ultimately show ?thesis using k[OF ss(1)] k[OF ss(2)] ku none unfolding ss(5,6) by auto
    next
      case rs
      obtain e where e: "sends u = Some e" using rs(3) by blast
      have k: "recv_vars_of u = []" "pattern_field u \<noteq> None" using k[OF e] by blast+
      show ?thesis using give[of x e] none[OF k(1)] n s k unfolding rs by (simp add: admits_def e)
    next
      case sr
      obtain e where e: "sends u = Some e" using sr(3) by blast
      have k: "recv_vars_of u = []" "pattern_field u \<noteq> None" using k[OF e] by blast+
      show ?thesis using give[of x e] none[OF k(1)] n s k unfolding sr by (simp add: admits_def e)
    next
      case rr
      have "gives (Recv d x) [(y, RecvVar x)] (Recv d y)" using n unfolding rr gives_def by (auto simp: recv_var)
      thus ?thesis using nil[of "Recv d x"] unfolding rr by (simp add: admits_def settled_def)
    qed
  qed
  show "M q = Some w \<Longrightarrow> admits p \<and> admits p' \<longleftrightarrow> admits u \<and> (\<forall>g \<in> set gs. guard_holds g M r)" by (rule mp[OF conjunct1[OF conjunct1[OF R]]])
  show "admits p \<Longrightarrow> admits p' \<Longrightarrow> gives u \<sigma> p \<and> gives u \<tau> p'" by (rule mp[OF mp[OF conjunct2[OF conjunct1[OF R]]]])
  show "settled u \<and> set (recv_vars_of u) \<subseteq> set (recv_vars_of p) \<union> set (recv_vars_of p') \<and> (pattern_field u = None \<longleftrightarrow> pattern_field p = None)" by (rule conjunct2[OF R])
qed

(* 置き換え \<sigma> を施した式の、受信変数の値が m のときの値は、受信変数の値が put \<sigma> m のときの、もとの式の値である。 *)
definition put :: "(string \<times> ist) list \<Rightarrow> 'v env \<Rightarrow> 'v env" where
  "put \<sigma> m = (\<lambda>n. case map_of \<sigma> n of Some t \<Rightarrow> Some (denotes_value t m r) | None \<Rightarrow> m n)"

lemma put_other: "y \<notin> fst ` set \<sigma> \<Longrightarrow> put \<sigma> m y = m y"
  unfolding put_def by (simp add: map_of_eq_None_iff[THEN iffD2])

lemma put_key: "gives u \<sigma> p \<Longrightarrow> put \<sigma> m q = m q" by (rule put_other) (auto simp: gives_def)

lemma put_given:
  assumes g: "gives u \<sigma> p" and y: "y \<in> fst ` set \<sigma>" and m: "m q = Some w" "\<forall>z \<in> set (recv_vars_of u). m z = Some v"
  shows "put \<sigma> m y = Some v"
proof -
  from y obtain t where t: "map_of \<sigma> y = Some t" by (metis map_of_eq_None_iff not_None_eq)
  from map_of_SomeD[OF t] g m have "denotes_value t m r = v" unfolding gives_def by blast
  thus ?thesis unfolding put_def t by simp
qed

lemma gives_put:
  assumes g: "gives u \<sigma> p" and m: "m q = Some w" "\<forall>z \<in> set (recv_vars_of u). m z = Some v"
  shows "\<forall>y \<in> set (recv_vars_of p). put \<sigma> m y = Some v"
proof
  fix y assume "y \<in> set (recv_vars_of p)"
  hence "y \<in> fst ` set \<sigma> \<or> recv_vars_of u = [y]" using g unfolding gives_def by blast
  thus "put \<sigma> m y = Some v"
  proof
    assume "y \<in> fst ` set \<sigma>" thus ?thesis by (rule put_given[OF g _ m])
  next
    assume "recv_vars_of u = [y]" hence "m y = Some v" using m(2) by simp
    thus ?thesis by (cases "y \<in> fst ` set \<sigma>") (simp_all add: put_given[OF g _ m] put_other)
  qed
qed

lemma gives_then:
  assumes a: "gives u \<sigma> p" and b: "gives u' \<tau> u"
  shows "gives u' (compose_substs \<sigma> \<tau>) p"
proof -
  have t: "denotes (subst_recv_vars \<tau> t) M r s = v"
    if "(y, t) \<in> set \<sigma>" "M q = Some w" "\<forall>z \<in> set (recv_vars_of u'). M z = Some v" for y t M s
  proof -
    have "denotes (subst_recv_vars \<tau> t) M r s = denotes t (put \<tau> M) r s" unfolding put_def
    proof (rule value_substs)
      fix y t assume "(y, t) \<in> set \<tau>"
      hence "denotes t M r s' = v" for s' using b that(2,3) unfolding gives_def by blast
      thus "denotes t M r s = denotes_value t M r" by simp
    qed
    also have "\<dots> = v"
      using a that(1) gives_put[OF b that(2,3)] put_key[OF b, of M] that(2) unfolding gives_def by fastforce
    finally show ?thesis .
  qed
  have "\<forall>(y, t) \<in> set (compose_substs \<sigma> \<tau>). y \<noteq> q \<and> (\<forall>M s. M q = Some w \<longrightarrow> (\<forall>z \<in> set (recv_vars_of u'). M z = Some v) \<longrightarrow> denotes t M r s = v)"
  proof (intro ballI, clarify, intro conjI allI impI)
    fix y t assume "(y, t) \<in> set (compose_substs \<sigma> \<tau>)"
    then consider t' where "(y, t') \<in> set \<sigma>" "t = subst_recv_vars \<tau> t'" | "(y, t) \<in> set \<tau>" unfolding compose_substs_def by auto
    note c = this
    show "y \<noteq> q" using c a b unfolding gives_def by cases blast+
    fix M s assume M: "M q = Some w" "\<forall>z \<in> set (recv_vars_of u'). M z = Some v"
    from c show "denotes t M r s = v"
    proof cases
      case 1 show ?thesis unfolding 1(2) by (rule t[OF 1(1) M])
    next
      case 2 thus ?thesis using b M unfolding gives_def by blast
    qed
  qed
  moreover have "y \<in> fst ` set (compose_substs \<sigma> \<tau>) \<or> recv_vars_of u' = [y]" if y: "y \<in> set (recv_vars_of p)" for y
  proof -
    have i: "fst ` set (compose_substs \<sigma> \<tau>) = fst ` set \<sigma> \<union> fst ` set \<tau>" unfolding compose_substs_def by force
    from a y have "y \<in> fst ` set \<sigma> \<or> recv_vars_of u = [y]" unfolding gives_def by blast
    moreover have "y \<in> fst ` set \<tau> \<or> recv_vars_of u' = [y]" if "recv_vars_of u = [y]" using b that unfolding gives_def by simp
    ultimately show ?thesis unfolding i by blast
  qed
  ultimately show ?thesis unfolding gives_def by blast
qed

(* 単一化した結果と加えるガードは、どのイベントパターンも値 v を許すことを表す。 *)
theorem unify_all_patterns_admits:
  assumes "unify_all_patterns ps = Some (u, gs, \<sigma>s)" and "\<And>p. p \<in> set ps \<Longrightarrow> settled p \<and> q \<notin> set (recv_vars_of p)"
  shows "(\<forall>M. M q = Some w \<longrightarrow> ((\<forall>p \<in> set ps. admits p) \<longleftrightarrow> admits u \<and> (\<forall>g \<in> set gs. guard_holds g M r))) \<and>
         ((\<forall>p \<in> set ps. admits p) \<longrightarrow> list_all2 (gives u) \<sigma>s ps) \<and>
         settled u \<and> q \<notin> set (recv_vars_of u) \<and> (pattern_field u = None \<longleftrightarrow> pattern_field (hd ps) = None)"
  using assms
proof (induction ps arbitrary: u gs \<sigma>s rule: unify_all_patterns.induct)
  case (2 e)
  have g: "gives e [] e" unfolding gives_def
  proof (intro conjI ballI)
    fix y assume y: "y \<in> set (recv_vars_of e)"
    then obtain x xs where x: "recv_vars_of e = x # xs" by (cases "recv_vars_of e") simp_all
    from recv_single[OF x] y show "y \<in> fst ` set [] \<or> recv_vars_of e = [y]" unfolding x by simp
  qed simp
  from 2(1) have e: "u = e" "gs = []" "\<sigma>s = [[]]" by simp_all
  show ?case unfolding e using g 2(2)[of e] by simp
next
  case (3 e e' es)
  let ?ps = "e' # es"
  from 3(2) obtain u0 gs0 \<sigma>0 gs' \<sigma>a \<sigma>b where a: "unify_all_patterns ?ps = Some (u0, gs0, \<sigma>0)" and b: "unify_patterns e u0 = Some (u, gs', \<sigma>a, \<sigma>b)"
    and gs: "gs = gs' @ map (subst_recv_vars \<sigma>b) gs0" and s: "\<sigma>s = \<sigma>a # map (\<lambda>\<sigma>. compose_substs \<sigma> \<sigma>b) \<sigma>0"
    by (auto split: option.splits)
  have ps: "settled p \<and> q \<notin> set (recv_vars_of p)" if "p \<in> set ?ps" for p by (rule 3(3)[OF list.set_intros(2)[OF that]])
  have i: "(\<forall>M. M q = Some w \<longrightarrow> ((\<forall>p \<in> set ?ps. admits p) \<longleftrightarrow> admits u0 \<and> (\<forall>g \<in> set gs0. guard_holds g M r))) \<and>
         ((\<forall>p \<in> set ?ps. admits p) \<longrightarrow> list_all2 (gives u0) \<sigma>0 ?ps) \<and>
         settled u0 \<and> q \<notin> set (recv_vars_of u0) \<and> (pattern_field u0 = None \<longleftrightarrow> pattern_field (hd ?ps) = None)"
    by (rule 3(1)[OF a]) (rule ps)
  have IH: "(\<forall>p \<in> set ?ps. admits p) \<longleftrightarrow> admits u0 \<and> (\<forall>g \<in> set gs0. guard_holds g M r)" if "M q = Some w" for M
    using conjunct1[OF i] that by blast
  have IH2: "(\<forall>p \<in> set ?ps. admits p) \<Longrightarrow> list_all2 (gives u0) \<sigma>0 ?ps" by (rule mp[OF conjunct1[OF conjunct2[OF i]]])
  have IH3: "settled u0" "q \<notin> set (recv_vars_of u0)" using conjunct2[OF conjunct2[OF i]] by simp_all
  have e: "settled e" "q \<notin> set (recv_vars_of e)" using 3(3)[OF list.set_intros(1)] by blast+
  have n: "q \<notin> set (recv_vars_of e) \<union> set (recv_vars_of u0)" using e(2) IH3(2) by simp
  note U = unify_admits[OF b e(1) IH3(1) n]
  have G: "(\<forall>p \<in> set (e # ?ps). admits p) \<longleftrightarrow> admits u \<and> (\<forall>g \<in> set gs. guard_holds g M r)" if M: "M q = Some w" for M
  proof -
    have g: "(\<forall>g \<in> set (map (subst_recv_vars \<sigma>b) gs0). guard_holds g M r) \<longleftrightarrow> (\<forall>g \<in> set gs0. guard_holds g M r)" if A: "admits e" "admits u0"
    proof -
      from U(2)[OF A] have "gives u \<sigma>b u0" by blast
      hence q: "put \<sigma>b M q = Some w" using put_key M by simp
      have "(\<forall>g \<in> set (map (subst_recv_vars \<sigma>b) gs0). guard_holds g M r) \<longleftrightarrow> (\<forall>g \<in> set gs0. guard_holds g (put \<sigma>b M) r)"
        by (simp add: guard_substs put_def)
      also have "\<dots> \<longleftrightarrow> (\<forall>g \<in> set gs0. guard_holds g M r)" using IH[where M = "put \<sigma>b M", OF q] IH[where M = M, OF M] A(2) by argo
      finally show ?thesis .
    qed
    have "(\<forall>p \<in> set (e # ?ps). admits p) \<longleftrightarrow> admits e \<and> admits u0 \<and> (\<forall>g \<in> set gs0. guard_holds g M r)"
      unfolding IH[where M = M, OF M, symmetric] by simp
    also have "\<dots> \<longleftrightarrow> (admits e \<and> admits u0) \<and> (\<forall>g \<in> set (map (subst_recv_vars \<sigma>b) gs0). guard_holds g M r)" using g by argo
    also have "\<dots> \<longleftrightarrow> admits u \<and> (\<forall>g \<in> set gs. guard_holds g M r)" unfolding U(1)[where M = M, OF M] gs set_append ball_Un by argo
    finally show ?thesis .
  qed
  have L: "list_all2 (gives u) \<sigma>s (e # ?ps)" if A: "\<forall>p \<in> set (e # ?ps). admits p"
  proof -
    have e: "admits e" and r: "\<forall>p \<in> set ?ps. admits p" using A by simp_all
    from IH[of "[q \<mapsto> w]"] r have u0: "admits u0" by simp
    from U(2)[OF e u0] have G: "gives u \<sigma>a e" "gives u \<sigma>b u0" by blast+
    have "list_all2 (\<lambda>\<sigma>. gives u (compose_substs \<sigma> \<sigma>b)) \<sigma>0 ?ps" by (rule list_all2_mono[OF IH2[OF r]]) (rule gives_then[OF _ G(2)])
    thus ?thesis unfolding s using G(1) by (simp add: list_all2_map1)
  qed
  have "settled u" "q \<notin> set (recv_vars_of u)" "pattern_field u = None \<longleftrightarrow> pattern_field (hd (e # ?ps)) = None" using U(3) n by (simp_all) blast
  thus ?case using G L by blast
qed simp

end

(* 置き換え \<sigma> の値がすべて定まるとき、置き換えた式と事後条件は、受信変数の値を put \<sigma> m にしたときの、もとの式と事後条件である。 *)
lemma put_guard: "guard_holds (subst_recv_vars \<sigma> g) m r = guard_holds g (put r \<sigma> m) r"
  unfolding guard_substs put_def ..

lemma put_post_of:
  assumes g: "gives q w r v u \<sigma> p" and m: "m q = Some w" "\<forall>z \<in> set (recv_vars_of u). m z = Some v"
  shows "denotes_post (subst_recv_vars \<sigma> P) m r r' = denotes_post P (put r \<sigma> m) r r'"
  unfolding post_value put_def
proof (subst value_substs)
  fix y t assume "(y, t) \<in> set \<sigma>"
  hence "denotes t m r s = v" for s using g m unfolding gives_def by blast
  thus "denotes t m r r' = denotes_value t m r" by simp
qed (rule refl)

lemma unify_name: "unify_patterns p p' = Some (u, gs, \<sigma>, \<tau>) \<Longrightarrow> pattern_name u = pattern_name p"
  by (cases p; cases p') (auto split: if_splits)

lemma unify_all_patterns_name: "unify_all_patterns ps = Some (u, gs, \<sigma>s) \<Longrightarrow> pattern_name u = pattern_name (hd ps)"
  by (cases ps rule: unify_all_patterns.cases) (auto split: option.splits dest: unify_name)

lemma map_of_same: "y \<in> set ys \<Longrightarrow> map_of [(y, f y). y \<leftarrow> ys] y = Some (f y)"
  by (induction ys) auto

section \<open>大局の値\<close>

(* sync の大局の値：sync に書いた順のキーを外側から並べ、局所の値を最も内側に置いた入れ子の組。 *)
fun sync_value :: "'v list \<Rightarrow> 'v option \<Rightarrow> 'v" where
  "sync_value [] vo = the vo"
| "sync_value [k] vo = global_value k vo"
| "sync_value (k # ks) vo = pair k (sync_value ks vo)"

lemma snds_value: "denotes e m r s = sync_value ks vo \<Longrightarrow> i < length ks \<Longrightarrow> denotes (iterate_snd i e) m r s = sync_value (drop i ks) vo"
proof (induction i arbitrary: e ks)
  case (Suc i)
  then obtain k k' ks' where ks: "ks = k # k' # ks'" by (cases ks; cases "tl ks") auto
  have "denotes (Snd e) m r s = sync_value (k' # ks') vo" by (rule snd[of _ _ _ _ k]) (simp add: Suc.prems(1) ks)
  from Suc.IH[OF this] Suc.prems(2) show ?case unfolding ks by simp
qed simp

lemma last_value: "ks \<noteq> [] \<Longrightarrow> sync_value (drop (length ks - 1) ks) vo = global_value (ks ! (length ks - 1)) vo"
proof -
  assume "ks \<noteq> []"
  hence "drop (length ks - 1) ks = [ks ! (length ks - 1)]" by (metis append_butlast_last_id append_eq_conv_conj last_conv_nth length_butlast)
  thus ?thesis by simp
qed

(* 局所の図の式の受信変数の名前を改めてから、インスタンスの式にした式の値。 *)
lemma renamed_value:
  assumes k: "\<And>r s. denotes \<kappa> m r s = k" and s: "scoped [] vs [] e" and pre: "holds_inst (the (r d)) k \<rho> (set vs)"
  shows "denotes (localize d \<kappa> (add_suffix_to_recv_vars x e)) m r r' = denotes e Map.empty \<rho> Map.empty"
  unfolding localize_def add_suffix_to_recv_vars_def map_ident_comp
proof (rule replace, goal_cases)
  case (2 n c)
  hence "n \<in> set vs" using s unfolding scoped_def by blast
  with pre obtain q u where u: "lookup (the (r d)) k = Some (pair q u)" "member_value u n = the (\<rho> n)" unfolding holds_inst_def by blast
  have "denotes (Member (Snd (Subscript (PreVar d) \<kappa>)) n) m r r' = member_value u n" by (rule member_denotes) (simp add: pre_var k u(1))
  thus ?case by (simp add: u(2))
qed (use s in \<open>auto simp: scoped_def\<close>)

section \<open>組み合わせた辺\<close>

lemma longer: "y @ ''_'' @ q @ z \<noteq> q" 
proof
  assume "y @ ''_'' @ q @ z = q"
  hence "length (y @ ''_'' @ q @ z) = length q" by (rule arg_cong)
  thus False by simp
qed

(* sync が選んだ辺 gs の i 番目について、大局の値からキーを読む式、選んだ辺すべてのキーの式、受信変数に付ける接尾辞、受信変数の置き換え、作る辺、インスタンスの式にしたイベントパターン。 *)
definition key_at :: "liftable_edge list \<Rightarrow> nat \<Rightarrow> ist" where
  "key_at gs i = (let w = iterate_snd i (RecvVar (g_id_param (hd gs))) in if Suc i < length gs then Fst w else lift_key w (g_pattern (gs ! i)))"
definition suffix_at :: "liftable_edge list \<Rightarrow> nat \<Rightarrow> string" where
  "suffix_at gs i = ''_'' @ g_id_param (hd gs) @ ''_'' @ digits (Suc i)"
definition recv_at :: "liftable_edge list \<Rightarrow> nat \<Rightarrow> (string \<times> ist) list" where
  "recv_at gs i = [(y, RecvVar (y @ suffix_at gs i)). y \<leftarrow> recv_vars_of (g_pattern (gs ! i))]"
definition keys_at :: "liftable_edge list \<Rightarrow> (dict_name \<times> ist) list" where
  "keys_at gs = zip (map g_dict gs) (map (key_at gs) [0..<length gs])"
definition edge_at :: "liftable_edge list \<Rightarrow> nat \<Rightarrow> edge" where
  "edge_at gs i = g_make_edge (gs ! i) (keys_at gs) (key_at gs i) (recv_at gs i) []"
definition pattern_at :: "liftable_edge list \<Rightarrow> nat \<Rightarrow> event_pattern" where
  "pattern_at gs i = localize_pattern (g_dict (gs ! i)) (key_at gs i) (add_suffix_to_pattern_recv_vars (suffix_at gs i) (g_pattern (gs ! i)))"

(* 組み合わせた辺の構成。 *)
lemma lift_synced_edges_eq:
  "lift_synced_edges (c, ds) gs = (case unify_all_patterns (map (pattern_at gs) [0..<length gs]) of None \<Rightarrow> None
     | Some (u, extra, \<sigma>s) \<Rightarrow> (case lift_field id (iterate_snd (length gs - 1) (RecvVar (g_id_param (hd gs)))) u of
       (\<tau>, lgs) \<Rightarrow> let es = map (edge_at gs) [0..<length gs] in
         Some (map g_dict gs, \<lparr>e_name = PromotionSync (map e_name es), e_src = e_src (hd es), e_dst = e_dst (hd es), e_pattern = Recv c (g_id_param (hd gs)),
           e_guard = Conj ([subst_recv_vars (compose_substs \<sigma> \<tau>) (e_guard e). (\<sigma>, e) \<leftarrow> zip \<sigma>s es] @ extra @ lgs),
           e_post = Conjoin [subst_recv_vars (compose_substs \<sigma> \<tau>) (e_post e). (\<sigma>, e) \<leftarrow> zip \<sigma>s es],
           e_reads = concat (map e_reads es), e_writes = concat (map e_writes es)\<rparr>)))"
proof -
  define n where "n = length gs"
  define q where "q = g_id_param (hd gs)"
  define \<kappa> where "\<kappa> = key_at gs"
  define x where "x = suffix_at gs"
  let ?I = "[0..<n]"
  have z: "zip gs (zip (map \<kappa> ?I) (map x ?I)) = map (\<lambda>i. (gs ! i, \<kappa> i, x i)) ?I" by (rule nth_equalityI) (simp_all add: n_def)
  have kx: "[(if Suc i < n then Fst (iterate_snd i (RecvVar q)) else lift_key (iterate_snd i (RecvVar q)) (g_pattern g)). (i, g) \<leftarrow> zip ?I gs] = map \<kappa> ?I"
    "map (\<lambda>i. ''_'' @ q @ ''_'' @ digits i) [1..<Suc n] = map x ?I"
    by (rule nth_equalityI; simp add: n_def \<kappa>_def x_def q_def key_at_def suffix_at_def Let_def del: digits.simps upt_Suc)+
  have ka: "zip (map g_dict gs) (map \<kappa> ?I) = keys_at gs" by (simp add: keys_at_def \<kappa>_def n_def)
  have es: "map (\<lambda>(g, \<kappa>, x). g_make_edge g (keys_at gs) \<kappa> (map (\<lambda>y. (y, RecvVar (y @ x))) (recv_vars_of (g_pattern g))) []) (map (\<lambda>i. (gs ! i, \<kappa> i, x i)) ?I) = map (edge_at gs) ?I"
    by (simp add: edge_at_def recv_at_def \<kappa>_def x_def)
  have pl: "map (\<lambda>(g, \<kappa>, x). localize_pattern (g_dict g) \<kappa> (add_suffix_to_pattern_recv_vars x (g_pattern g))) (map (\<lambda>i. (gs ! i, \<kappa> i, x i)) ?I) = map (pattern_at gs) ?I"
    by (simp add: pattern_at_def \<kappa>_def x_def)
  show ?thesis unfolding lift_synced_edges_def Let_def prod.case q_def[symmetric] n_def[symmetric] kx ka z es pl ..
qed

lemma lift_synced_edges_shape:
  assumes c: "lift_synced_edges (c, ds) gs = Some (ds', e)"
  obtains u extra \<sigma>s \<tau> lgs where "unify_all_patterns (map (pattern_at gs) [0..<length gs]) = Some (u, extra, \<sigma>s)"
    "lift_field id (iterate_snd (length gs - 1) (RecvVar (g_id_param (hd gs)))) u = (\<tau>, lgs)"
    "e_guard e = Conj ([subst_recv_vars (compose_substs \<sigma> \<tau>) (e_guard e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map (edge_at gs) [0..<length gs])] @ extra @ lgs)"
    "e_post e = Conjoin [subst_recv_vars (compose_substs \<sigma> \<tau>) (e_post e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map (edge_at gs) [0..<length gs])]"
    "ds' = map g_dict gs" "e_pattern e = Recv c (g_id_param (hd gs))"
    "gs \<noteq> [] \<Longrightarrow> e_src e = e_src (edge_at gs 0) \<and> e_dst e = e_dst (edge_at gs 0)"
proof -
  let ?I = "[0..<length gs]"
  note c' = c[unfolded lift_synced_edges_eq Let_def]
  from c' obtain u extra \<sigma>s where U: "unify_all_patterns (map (pattern_at gs) ?I) = Some (u, extra, \<sigma>s)" by (cases "unify_all_patterns (map (pattern_at gs) ?I)") auto
  obtain \<tau> lgs where L: "lift_field id (iterate_snd (length gs - 1) (RecvVar (g_id_param (hd gs)))) u = (\<tau>, lgs)" by (rule prod.exhaust)
  note r = c'[unfolded U option.case prod.case L option.inject prod.inject, THEN conjunct1] c'[unfolded U option.case prod.case L option.inject prod.inject, THEN conjunct2]
  have h: "hd (map (edge_at gs) ?I) = edge_at gs 0" if "gs \<noteq> []" using that by (simp add: hd_map)
  show thesis by (rule that[OF U L]) (simp_all add: r(1)[symmetric] r(2)[symmetric] h)
qed

(* i 番目の辺のキーの式は、i 番目のキーを読む。 *)
lemma key_at_value:
  assumes len: "length ks = length gs" and i: "i < length gs" and name: "pattern_name (g_pattern (gs ! i)) \<noteq> None" and fit: "fits cs (g_pattern (gs ! i)) vo"
    and M: "M (g_id_param (hd gs)) = Some (sync_value ks vo)"
  shows "denotes (key_at gs i) M a b = ks ! i"
proof -
  define n where "n = length gs"
  define q where "q = g_id_param (hd gs)"
  define ev where "ev = g_pattern (gs ! i)"
  have at: "denotes (RecvVar q) M a b = sync_value ks vo" using M by (simp add: recv_var q_def)
  have i: "i < n" using i by (simp add: n_def)
  have ks0: "ks \<noteq> []" "length ks = n" using i len by (auto simp: n_def)
  have sn: "denotes (iterate_snd i (RecvVar q)) M a b = sync_value (drop i ks) vo" by (rule snds_value[OF at]) (simp add: ks0(2) i)
  have F: "pattern_field ev = None \<longleftrightarrow> vo = None" and nt: "inner_pattern ev = ev"
    using fit name unfolding ev_def by (cases "g_pattern (gs ! i)"; auto simp: fits_def)+
  show ?thesis
  proof (cases "Suc i < n")
    case True
    then obtain k' ks' where d: "drop i ks = ks ! i # k' # ks'" using ks0(2) by (metis Cons_nth_drop_Suc Suc_lessD)
    have "denotes (iterate_snd i (RecvVar q)) M a b = pair (ks ! i) (sync_value (k' # ks') vo)" unfolding sn d by simp
    from fst[OF this] show ?thesis using True by (simp add: key_at_def Let_def q_def n_def)
  next
    case False
    hence i': "i = length ks - 1" using i ks0(2) by simp
    have g: "denotes (iterate_snd i (RecvVar q)) M a b = global_value (ks ! i) vo" unfolding sn unfolding i' by (rule last_value[OF ks0(1)])
    note kd = key_at_def[of gs i, unfolded Let_def if_not_P[OF False[unfolded n_def]] lift_key_def ev_def[symmetric] nt q_def[symmetric]]
    show ?thesis
    proof (cases vo)
      case None thus ?thesis using g F by (simp add: kd global_value_def)
    next
      case (Some a')
      have p: "denotes (iterate_snd i (RecvVar q)) M a b = pair (ks ! i) a'" using g by (simp add: Some global_value_def)
      have pv: "pattern_field ev \<noteq> None" using F Some by simp
      show ?thesis unfolding kd if_not_P[OF pv] by (rule fst[OF p])
    qed
  qed
qed

(* sync が選んだ辺 gs を組み合わせた辺は、キー ks と局所の値 vo のイベントで、gs のどの辺も同じ局所の値で遷移できるときに限り、遷移する。
   m' i は、i 番目の辺の式を読むときの受信変数の値である。 *)
theorem lift_synced_edges_correct:
  assumes c: "lift_synced_edges (c, ds) gs = Some (ds', e)" and ne: "gs \<noteq> []" and len: "length ks = length gs"
    and name: "\<And>i. i < length gs \<Longrightarrow> pattern_name (g_pattern (gs ! i)) = Some c"
    and fit: "\<And>i. i < length gs \<Longrightarrow> fits (cs i) (g_pattern (gs ! i)) vo"
    and ps: "\<And>i. i < length gs \<Longrightarrow> pattern_scoped (vs i) (g_pattern (gs ! i))"
    and pre: "\<And>i. i < length gs \<Longrightarrow> holds_inst (the (r (g_dict (gs ! i)))) (ks ! i) (\<rho> i) (set (vs i))"
  defines "m \<equiv> [g_id_param (hd gs) \<mapsto> sync_value ks vo]" and "agreed \<equiv> \<forall>i < length gs. sent (g_pattern (gs ! i)) (\<rho> i) vo"
  shows "\<exists>m'. (agreed \<longrightarrow> (\<forall>i < length gs. reads (g_dict (gs ! i)) (key_at gs i) (recv_at gs i) (g_pattern (gs ! i)) (m' i) (ks ! i) vo \<and>
        (\<forall>j < length gs. \<forall>a b. denotes (key_at gs j) (m' i) a b = ks ! j))) \<and>
    (guard_holds (e_guard e) m r \<longleftrightarrow> agreed \<and> (\<forall>i < length gs. guard_holds (e_guard (edge_at gs i)) (m' i) r)) \<and>
    (agreed \<longrightarrow> (\<forall>r'. denotes_post (e_post e) m r r' \<longleftrightarrow> (\<forall>i < length gs. denotes_post (e_post (edge_at gs i)) (m' i) r r')))"
proof -
  define n where "n = length gs"
  define q where "q = g_id_param (hd gs)"
  define w where "w = sync_value ks vo"
  define v where "v = the vo"
  define ev where "ev i = g_pattern (gs ! i)" for i
  define dn where "dn i = g_dict (gs ! i)" for i
  define x where "x i = suffix_at gs i" for i
  define \<kappa> where "\<kappa> i = key_at gs i" for i
  define \<sigma> where "\<sigma> i = recv_at gs i" for i
  define E where "E i = edge_at gs i" for i
  define P where "P i = pattern_at gs i" for i
  let ?I = "[0..<n]"
  have n0: "0 < n" using ne by (simp add: n_def)
  obtain u extra \<sigma>s \<tau> lgs where U: "unify_all_patterns (map P ?I) = Some (u, extra, \<sigma>s)" and L: "lift_field id (iterate_snd (n - 1) (RecvVar q)) u = (\<tau>, lgs)"
    and eg: "e_guard e = Conj ([subst_recv_vars (compose_substs \<sigma> \<tau>) (e_guard e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map E ?I)] @ extra @ lgs)"
    and ep: "e_post e = Conjoin [subst_recv_vars (compose_substs \<sigma> \<tau>) (e_post e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map E ?I)]"
    by (rule lift_synced_edges_shape[OF c]) (simp add: P_def[abs_def] E_def[abs_def] n_def q_def)
  have key: "denotes (\<kappa> i) M a b = ks ! i" if "M q = Some w" "i < n" for M a b i
    unfolding \<kappa>_def by (rule key_at_value[OF len _ _ fit]) (use that name in \<open>simp_all add: n_def q_def w_def\<close>)
  have ks0: "ks \<noteq> []" "length ks = n" using ne len by (auto simp: n_def)
  have F: "pattern_field (ev i) = None \<longleftrightarrow> vo = None" and nt: "inner_pattern (ev i) = ev i" "\<And>o'. ev i \<noteq> event_pattern_t.Tau o'" if "i < n" for i
    using fit[OF that[unfolded n_def]] name[OF that[unfolded n_def]] unfolding ev_def by (cases "g_pattern (gs ! i)"; auto simp: fits_def)+
  have at: "denotes (RecvVar q) M a b = sync_value ks vo" if "M q = Some w" for M a b using that by (simp add: recv_var w_def)
  have sn: "denotes (iterate_snd i (RecvVar q)) M a b = sync_value (drop i ks) vo" if "M q = Some w" "i < n" for M a b i
    by (rule snds_value[OF at[where M = M, OF that(1)]]) (simp add: len that(2)[unfolded n_def])
  have val: "denotes (Snd (iterate_snd (n - 1) (RecvVar q))) M a b = v" if "M q = Some w" "vo \<noteq> None" for M a b
  proof (rule snd)
    show "denotes (iterate_snd (n - 1) (RecvVar q)) M a b = pair (ks ! (n - 1)) v"
      using sn[where M = M and i = "n - 1" and a = a and b = b, OF that(1)] last_value[OF ks0(1), of vo] n0 that(2) unfolding ks0(2) by (auto simp: global_value_def v_def)
  qed
  have sd: "sends (P i) = map_option (\<lambda>e. localize (dn i) (\<kappa> i) (add_suffix_to_recv_vars (x i) e)) (sends (ev i))"
    "recv_vars_of (P i) = map (\<lambda>y. y @ x i) (recv_vars_of (ev i))" "pattern_field (P i) = None \<longleftrightarrow> pattern_field (ev i) = None" if "i < n" for i
    using nt(2)[OF that] unfolding P_def pattern_at_def dn_def[symmetric] \<kappa>_def[symmetric] x_def[symmetric] ev_def[symmetric] localize_pattern_def add_suffix_to_pattern_recv_vars_def by (cases "ev i"; simp)+
  have se: "scoped [] (vs i) [] a" if "i < n" "sends (ev i) = Some a" for i a
    using ps[OF that(1)[unfolded n_def]] that(2) nt(1)[OF that(1)] unfolding ev_def[symmetric] pattern_scoped_def by (cases "ev i") (auto simp: scoped_def)
  have fx: "fixed q w r (localize (dn i) (\<kappa> i) (add_suffix_to_recv_vars (x i) a)) (denotes a Map.empty (\<rho> i) Map.empty)" if "i < n" "sends (ev i) = Some a" for i a
    unfolding fixed_def
  proof (intro allI impI)
    fix M s assume M: "M q = Some w"
    show "denotes (localize (dn i) (\<kappa> i) (add_suffix_to_recv_vars (x i) a)) M r s = denotes a Map.empty (\<rho> i) Map.empty"
      by (rule renamed_value[where r = r and d = "dn i" and m = M and k = "ks ! i" and \<kappa> = "\<kappa> i", OF key[where M = M, OF M that(1)] se[OF that] pre[OF that(1)[unfolded n_def], folded dn_def]])
  qed
  have ad: "admits q w r v (P i) \<longleftrightarrow> sent (ev i) (\<rho> i) vo" if i: "i < n" for i
  proof (cases "sends (ev i)")
    case None thus ?thesis unfolding admits_def sd[OF i] sent_def by (cases "ev i") (simp_all add: nt[OF i])
  next
    case (Some a)
    have "vo \<noteq> None" using Some F[OF i] by (cases "ev i") auto
    then obtain v' where v': "vo = Some v'" by blast
    have "admits q w r v (P i) \<longleftrightarrow> denotes a Map.empty (\<rho> i) Map.empty = v" unfolding admits_def sd[OF i] Some using fixed_eq[OF fx[OF i Some], of v] by simp
    also have "\<dots> \<longleftrightarrow> sent (ev i) (\<rho> i) vo"
    proof (cases "ev i")
      case (Chan c l)
      have a: "a = l" using Some by (simp add: Chan)
      have s: "scoped [] [] [] l" using ps[OF i[unfolded n_def]] unfolding ev_def[symmetric] pattern_scoped_def nt(1)[OF i] by (simp add: Chan)
      show ?thesis unfolding sent_def nt(1)[OF i] unfolding Chan a closed_value[OF s] by (auto simp: v' v_def)
    qed (use Some in \<open>auto simp: sent_def v' v_def send_value\<close>)
    finally show ?thesis .
  qed
  have all: "settled q w r p \<and> q \<notin> set (recv_vars_of p)" if "p \<in> set (map P ?I)" for p
  proof -
    from that obtain i where i: "i < n" "p = P i" by auto
    have "settled q w r p" unfolding settled_def i(2) sd(1)[OF i(1)] using fx[OF i(1)] by blast
    moreover have "q \<notin> set (recv_vars_of p)" unfolding i(2) sd(2)[OF i(1)] x_def suffix_at_def q_def[symmetric] using longer by (metis (no_types, lifting) ex_map_conv)
    ultimately show ?thesis ..
  qed
  have A: "(\<forall>M. M q = Some w \<longrightarrow> ((\<forall>p \<in> set (map P ?I). admits q w r v p) \<longleftrightarrow> admits q w r v u \<and> (\<forall>g \<in> set extra. guard_holds g M r))) \<and>
         ((\<forall>p \<in> set (map P ?I). admits q w r v p) \<longrightarrow> list_all2 (gives q w r v u) \<sigma>s (map P ?I)) \<and>
         settled q w r u \<and> q \<notin> set (recv_vars_of u) \<and> (pattern_field u = None \<longleftrightarrow> pattern_field (hd (map P ?I)) = None)"
    by (rule unify_all_patterns_admits[OF U]) (rule all)
  have mq: "m q = Some w" by (simp add: m_def q_def w_def)
  have ag: "(\<forall>p \<in> set (map P ?I). admits q w r v p) \<longleftrightarrow> agreed" unfolding agreed_def using ad by (auto simp: n_def ev_def)
  have hd: "pattern_field u = None \<longleftrightarrow> vo = None"
  proof -
    have "hd (map P ?I) = P 0" using n0 by (simp add: hd_map)
    thus ?thesis using A F[OF n0] sd(3)[OF n0] by simp
  qed
  have u: "settled q w r u" "q \<notin> set (recv_vars_of u)" using A by blast+
  have "pattern_name u = Some c" using unify_all_patterns_name[OF U] name[of 0] n0 F[OF n0] nt(1)[OF n0]
    by (simp add: hd_map P_def pattern_at_def localize_pattern_def add_suffix_to_pattern_recv_vars_def n_def ev_def) (cases "g_pattern (gs ! 0)"; simp)
  note un = this
  have "gives q w r v (EvName []) \<tau> u \<and> ((\<forall>g \<in> set lgs. guard_holds g m r) \<longleftrightarrow> admits q w r v u)"
  proof (cases "sends u")
    case None
    then consider d where "u = EvName d" | d y where "u = Recv d y" using un by (cases u) auto
    thus ?thesis
    proof cases
      case 1 show ?thesis using L unfolding 1 by (auto simp: gives_def admits_def)
    next
      case 2
      have l: "\<tau> = [(y, Snd (iterate_snd (n - 1) (RecvVar q)))]" "lgs = []" using L unfolding 2 by simp_all
      have "vo \<noteq> None" using hd unfolding 2 by simp
      hence "denotes (Snd (iterate_snd (n - 1) (RecvVar q))) M r s = v" if "M q = Some w" for M s using val[where M = M, OF that] by blast
      thus ?thesis using u(2) unfolding l 2 gives_def admits_def by auto
    qed
  next
    case (Some a)
    have l: "\<tau> = []" "lgs = [Equal (Snd (iterate_snd (n - 1) (RecvVar q))) a]" "recv_vars_of u = []" "pattern_field u \<noteq> None" using L Some by (cases u; auto)+
    from u(1) Some obtain a' where a': "fixed q w r a a'" unfolding settled_def by blast
    have "vo \<noteq> None" using hd l(4) by blast
    hence f: "fixed q w r (Snd (iterate_snd (n - 1) (RecvVar q))) v" unfolding fixed_def using val by blast
    have "guard_holds (Equal (Snd (iterate_snd (n - 1) (RecvVar q))) a) m r \<longleftrightarrow> v = a'" by (rule fixed_guard[where M = m, OF f a' mq])
    moreover have "admits q w r v u \<longleftrightarrow> a' = v" unfolding admits_def Some using fixed_eq[OF a', of v] by simp
    ultimately show ?thesis unfolding l(1,2) by (auto simp: gives_def l(3))
  qed
  hence \<tau>: "gives q w r v (EvName []) \<tau> u" and lg: "(\<forall>g \<in> set lgs. guard_holds g m r) \<longleftrightarrow> admits q w r v u" by blast+
  have rest: "(\<forall>g \<in> set extra. guard_holds g m r) \<and> (\<forall>g \<in> set lgs. guard_holds g m r) \<longleftrightarrow> agreed"
    unfolding lg ag[symmetric] using A mq by blast
  define m' where "m' i = put r (compose_substs (\<sigma>s ! i) \<tau>) m" for i
  have g: "length \<sigma>s = n \<and> (\<forall>i < n. gives q w r v (EvName []) (compose_substs (\<sigma>s ! i) \<tau>) (P i))" if agreed
  proof -
    have "list_all2 (gives q w r v u) \<sigma>s (map P ?I)" using A that unfolding ag by blast
    hence "length \<sigma>s = n" "\<And>i. i < n \<Longrightarrow> gives q w r v u (\<sigma>s ! i) (P i)" by (auto simp: list_all2_conv_all_nth)
    thus ?thesis using gives_then[OF _ \<tau>] by blast
  qed
  have re: "reads (dn i) (\<kappa> i) (\<sigma> i) (ev i) (m' i) (ks ! i) vo \<and> (\<forall>j < n. \<forall>a b. denotes (\<kappa> j) (m' i) a b = ks ! j)" if a: agreed and i: "i < n" for i
  proof -
    have gi: "gives q w r v (EvName []) (compose_substs (\<sigma>s ! i) \<tau>) (P i)" using g[OF a] i by blast
    have mq': "m' i q = Some w" unfolding m'_def put_key[OF gi] by (rule mq)
    have "\<exists>t. map_of (\<sigma> i) y = Some t \<and> (\<forall>r s. denotes (localize (dn i) (\<kappa> i) t) (m' i) r s = the vo)" if y: "y \<in> set (recv_vars_of (ev i))" for y
    proof -
      have "m' i (y @ x i) = Some v" unfolding m'_def using gives_put[where m = m, OF gi mq] y unfolding sd(2)[OF i] by simp
      thus ?thesis unfolding \<sigma>_def recv_at_def ev_def[symmetric] x_def[symmetric] map_of_same[OF y] by (simp add: localize_def recv_var v_def)
    qed
    thus ?thesis unfolding reads_def using key[where M = "m' i", OF mq'] i by blast
  qed
  have zi: "(\<forall>p \<in> set (zip \<sigma>s (map E ?I)). B p) \<longleftrightarrow> (\<forall>i < n. B (\<sigma>s ! i, E i))" if "length \<sigma>s = n" for B
  proof -
    have "zip \<sigma>s (map E ?I) = map (\<lambda>i. (\<sigma>s ! i, E i)) ?I" by (rule nth_equalityI) (simp_all add: that)
    thus ?thesis by auto
  qed
  have G: "guard_holds (e_guard e) m r \<longleftrightarrow> agreed \<and> (\<forall>i < n. guard_holds (e_guard (E i)) (m' i) r)"
  proof -
    have "guard_holds (e_guard e) m r \<longleftrightarrow> (\<forall>p \<in> set (zip \<sigma>s (map E ?I)). guard_holds (subst_recv_vars (compose_substs (fst p) \<tau>) (e_guard (snd p))) m r) \<and> agreed"
      unfolding eg guard_conj set_append ball_Un rest by (auto simp: case_prod_beta)
    also have "\<dots> \<longleftrightarrow> agreed \<and> (\<forall>i < n. guard_holds (e_guard (E i)) (m' i) r)"
      using g unfolding m'_def by (cases agreed) (simp_all add: zi put_guard)
    finally show ?thesis .
  qed
  have O: "denotes_post (e_post e) m r r' \<longleftrightarrow> (\<forall>i < n. denotes_post (e_post (E i)) (m' i) r r')" if a: agreed for r'
  proof -
    have "denotes_post (e_post e) m r r' \<longleftrightarrow> (\<forall>p \<in> set (zip \<sigma>s (map E ?I)). denotes_post (subst_recv_vars (compose_substs (fst p) \<tau>) (e_post (snd p))) m r r')"
      unfolding ep post_conjoin by (auto simp: case_prod_beta)
    also have "\<dots> \<longleftrightarrow> (\<forall>i < n. denotes_post (subst_recv_vars (compose_substs (\<sigma>s ! i) \<tau>) (e_post (E i))) m r r')" using g[OF a] by (simp add: zi)
    also have "\<dots> \<longleftrightarrow> (\<forall>i < n. denotes_post (e_post (E i)) (m' i) r r')"
    proof -
      have "denotes_post (subst_recv_vars (compose_substs (\<sigma>s ! i) \<tau>) (e_post (E i))) m r r' = denotes_post (e_post (E i)) (m' i) r r'" if "i < n" for i
        unfolding m'_def by (rule put_post_of[of q w r v "EvName []" _ "P i"]) (use g[OF a] that mq in auto)
      thus ?thesis by simp
    qed
    finally show ?thesis .
  qed
  show ?thesis using re G O unfolding n_def dn_def \<kappa>_def \<sigma>_def ev_def E_def by blast
qed

(* 名前が等しく、フィールドの有無もそろったイベントパターンは、単一化できる。 *)
lemma unify_all_patterns_some:
  assumes "ps \<noteq> []" and "\<And>p. p \<in> set ps \<Longrightarrow> pattern_name p = Some c \<and> (pattern_field p = None \<longleftrightarrow> b)"
  shows "\<exists>u gs \<sigma>s. unify_all_patterns ps = Some (u, gs, \<sigma>s) \<and> pattern_name u = Some c \<and> (pattern_field u = None \<longleftrightarrow> b)"
  using assms
proof (induction ps rule: unify_all_patterns.induct)
  case (3 e e' es)
  have "\<exists>u gs \<sigma>s. unify_all_patterns (e' # es) = Some (u, gs, \<sigma>s) \<and> pattern_name u = Some c \<and> (pattern_field u = None \<longleftrightarrow> b)"
    by (rule 3(1)) (simp_all add: 3(3))
  then obtain u gs \<sigma>s where u: "unify_all_patterns (e' # es) = Some (u, gs, \<sigma>s)" "pattern_name u = Some c" "pattern_field u = None \<longleftrightarrow> b" by blast
  have e: "pattern_name e = Some c" "pattern_field e = None \<longleftrightarrow> b" using 3(3)[of e] by simp_all
  have "\<exists>u' gs' \<sigma>a \<sigma>b. unify_patterns e u = Some (u', gs', \<sigma>a, \<sigma>b) \<and> pattern_name u' = Some c \<and> (pattern_field u' = None \<longleftrightarrow> b)"
    using u(2,3) e by (cases e; cases u) auto
  thus ?case using u(1) by auto
qed simp_all

lemma lift_synced_edges_some:
  assumes ne: "gs \<noteq> []" and name: "\<And>i. i < length gs \<Longrightarrow> pattern_name (g_pattern (gs ! i)) = Some c"
    and fit: "\<And>i. i < length gs \<Longrightarrow> fits (cs i) (g_pattern (gs ! i)) vo"
  shows "\<exists>ds' e. lift_synced_edges (c, ds) gs = Some (ds', e)"
proof -
  let ?P = "map (pattern_at gs) [0..<length gs]"
  have "\<exists>u gs' \<sigma>s. unify_all_patterns ?P = Some (u, gs', \<sigma>s) \<and> pattern_name u = Some c \<and> (pattern_field u = None \<longleftrightarrow> vo = None)"
  proof (rule unify_all_patterns_some)
    fix p assume "p \<in> set ?P"
    then obtain i where i: "i < length gs" "p = pattern_at gs i" by auto
    show "pattern_name p = Some c \<and> (pattern_field p = None \<longleftrightarrow> vo = None)"
      using name[OF i(1)] fit[OF i(1)] unfolding i(2) pattern_at_def localize_pattern_def add_suffix_to_pattern_recv_vars_def
      by (cases "g_pattern (gs ! i)") (auto simp: fits_def)
  qed (use ne in simp)
  thus ?thesis unfolding lift_synced_edges_eq Let_def by (auto split: prod.split)
qed

lemma unify_dom: "unify_patterns p p' = Some (u, gs, \<sigma>, \<tau>) \<Longrightarrow> fst ` set \<sigma> \<subseteq> set (recv_vars_of p) \<and> fst ` set \<tau> \<subseteq> set (recv_vars_of p') \<and>
    set (recv_vars_of u) \<subseteq> set (recv_vars_of p) \<union> set (recv_vars_of p')"
  by (cases p; cases p') (auto split: if_splits)

lemma unify_all_patterns_dom: "unify_all_patterns ps = Some (u, gs, \<sigma>s) \<Longrightarrow> length \<sigma>s = length ps \<and> (\<forall>\<sigma> \<in> set \<sigma>s. fst ` set \<sigma> \<subseteq> (\<Union>p \<in> set ps. set (recv_vars_of p))) \<and>
    set (recv_vars_of u) \<subseteq> (\<Union>p \<in> set ps. set (recv_vars_of p))"
proof (induction ps arbitrary: u gs \<sigma>s rule: unify_all_patterns.induct)
  case (3 e e' es)
  let ?ps = "e' # es"
  let ?R = "\<Union>p \<in> set ?ps. set (recv_vars_of p)"
  from 3(2) obtain u0 gs0 \<sigma>0 gs' \<sigma>a \<sigma>b where a: "unify_all_patterns ?ps = Some (u0, gs0, \<sigma>0)" and b: "unify_patterns e u0 = Some (u, gs', \<sigma>a, \<sigma>b)"
    and s: "\<sigma>s = \<sigma>a # map (\<lambda>\<sigma>. compose_substs \<sigma> \<sigma>b) \<sigma>0" by (auto split: option.splits)
  note i = 3(1)[OF a] and d = unify_dom[OF b]
  have R: "(\<Union>p \<in> set (e # ?ps). set (recv_vars_of p)) = set (recv_vars_of e) \<union> ?R" by (simp only: list.set(2) UN_insert)
  have t: "fst ` set (compose_substs \<sigma> \<sigma>b) = fst ` set \<sigma> \<union> fst ` set \<sigma>b" for \<sigma> unfolding compose_substs_def by force
  have "\<forall>\<sigma> \<in> set \<sigma>s. fst ` set \<sigma> \<subseteq> set (recv_vars_of e) \<union> ?R"
  proof
    fix \<sigma> assume "\<sigma> \<in> set \<sigma>s"
    then consider "\<sigma> = \<sigma>a" | \<sigma>' where "\<sigma>' \<in> set \<sigma>0" "\<sigma> = compose_substs \<sigma>' \<sigma>b" unfolding s by auto
    thus "fst ` set \<sigma> \<subseteq> set (recv_vars_of e) \<union> ?R"
    proof cases
      case 1 thus ?thesis using d by blast
    next
      case 2
      have "fst ` set \<sigma>' \<subseteq> ?R" using i 2(1) by blast
      moreover have "fst ` set \<sigma>b \<subseteq> ?R" using d i by blast
      ultimately show ?thesis unfolding 2(2) t by blast
    qed
  qed
  moreover have "length \<sigma>s = length (e # ?ps)" using i unfolding s by simp
  moreover have "set (recv_vars_of u) \<subseteq> set (recv_vars_of e) \<union> ?R" using d i by blast
  ultimately show ?case unfolding R by blast
qed auto

(* 組み合わせた辺のガードが成り立つとき、選んだどの辺のガードも、その辺のキーを読む受信変数の値のもとで成り立つ。
   インスタンスが存在することは、辺のガードから従うので、仮定しない。 *)
theorem lift_synced_edges_guards:
  assumes c: "lift_synced_edges (c, ds) gs = Some (ds', e)" and len: "length ks = length gs"
    and name: "\<And>i. i < length gs \<Longrightarrow> pattern_name (g_pattern (gs ! i)) = Some c"
    and fit: "\<And>i. i < length gs \<Longrightarrow> fits (cs i) (g_pattern (gs ! i)) vo"
    and g: "guard_holds (e_guard e) [g_id_param (hd gs) \<mapsto> sync_value ks vo] r" and i: "i < length gs"
  shows "\<exists>M. (\<forall>a b. denotes (key_at gs i) M a b = ks ! i) \<and> guard_holds (e_guard (edge_at gs i)) M r"
proof -
  let ?I = "[0..<length gs]" and ?q = "g_id_param (hd gs)" and ?m = "[g_id_param (hd gs) \<mapsto> sync_value ks vo]"
  obtain u extra \<sigma>s \<tau> lgs where U: "unify_all_patterns (map (pattern_at gs) ?I) = Some (u, extra, \<sigma>s)" and L: "lift_field id (iterate_snd (length gs - 1) (RecvVar ?q)) u = (\<tau>, lgs)"
    and eg: "e_guard e = Conj ([subst_recv_vars (compose_substs \<sigma> \<tau>) (e_guard e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map (edge_at gs) ?I)] @ extra @ lgs)"
    by (rule lift_synced_edges_shape[OF c])
  let ?R = "\<Union>p \<in> set (map (pattern_at gs) ?I). set (recv_vars_of p)"
  let ?\<sigma> = "compose_substs (\<sigma>s ! i) \<tau>"
  note d = unify_all_patterns_dom[OF U]
  have l: "i < length \<sigma>s" using d i by simp
  have nq: "?q \<notin> ?R"
  proof
    assume "?q \<in> ?R"
    then obtain j where j: "j < length gs" "?q \<in> set (recv_vars_of (pattern_at gs j))" by auto
    have "recv_vars_of (pattern_at gs j) = map (\<lambda>y. y @ suffix_at gs j) (recv_vars_of (g_pattern (gs ! j)))"
      using name[OF j(1)] unfolding pattern_at_def localize_pattern_def add_suffix_to_pattern_recv_vars_def by (cases "g_pattern (gs ! j)") simp_all
    with j(2) obtain y where "?q = y @ suffix_at gs j" by auto
    thus False unfolding suffix_at_def using longer by metis
  qed
  have "fst ` set \<tau> \<subseteq> set (recv_vars_of u)" using L by (induction u rule: recv_vars_of.induct) auto
  hence t: "fst ` set \<tau> \<subseteq> ?R" by (rule subset_trans) (rule conjunct2[OF conjunct2[OF d]])
  have s: "fst ` set (\<sigma>s ! i) \<subseteq> ?R" by (rule bspec[OF conjunct1[OF conjunct2[OF d]] nth_mem[OF l]])
  have "fst ` set ?\<sigma> = fst ` set (\<sigma>s ! i) \<union> fst ` set \<tau>" unfolding compose_substs_def by force
  hence "fst ` set ?\<sigma> \<subseteq> ?R" using Un_least[OF s t] by (simp only:)
  hence "?q \<notin> fst ` set ?\<sigma>" by (rule contra_subsetD) (rule nq)
  hence M: "put r ?\<sigma> ?m ?q = Some (sync_value ks vo)" by (simp add: put_other)
  have "(\<sigma>s ! i, edge_at gs i) \<in> set (zip \<sigma>s (map (edge_at gs) ?I))" 
  proof -
    have z: "zip \<sigma>s (map (edge_at gs) ?I) ! i = (\<sigma>s ! i, edge_at gs i)" "i < length (zip \<sigma>s (map (edge_at gs) ?I))" using l i by simp_all
    from nth_mem[OF z(2)] show ?thesis unfolding z(1) .
  qed
  hence "subst_recv_vars ?\<sigma> (e_guard (edge_at gs i)) \<in> set [subst_recv_vars (compose_substs \<sigma> \<tau>) (e_guard e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map (edge_at gs) ?I)]"
    unfolding set_map by (rule rev_image_eqI) simp
  hence "guard_holds (subst_recv_vars ?\<sigma> (e_guard (edge_at gs i))) ?m r" using g unfolding eg guard_conj set_append ball_Un by blast
  hence "guard_holds (e_guard (edge_at gs i)) (put r ?\<sigma> ?m) r" unfolding put_guard .
  moreover have "denotes (key_at gs i) (put r ?\<sigma> ?m) a b = ks ! i" for a b
    by (rule key_at_value[where gs = gs and i = i and ks = ks and M = "put r ?\<sigma> ?m", OF len i _ fit[OF i] M]) (simp add: name[OF i])
  ultimately show ?thesis by blast
qed

end

section \<open>持ち上げる前の辺\<close>

context ist_local begin

context
  fixes r r' :: "'v env" and D D' :: 'v and ks :: "(dict_name \<times> 'v) list"
  assumes D: "r d = Some D" "D \<in> denotes_type (TyDict (p_id_type p) (TyTuple Q I))"
    and D': "r' d = Some D'" "D' \<in> denotes_type (TyDict (p_id_type p) (TyTuple Q I))"
begin

(* 固定した D と D' についての、インスタンスの遷移の補題。 *)
lemmas inst_here =
  absent_key[where r = r and r' = r' and D = D and D' = D', OF D D']
  local_key[where r = r and r' = r' and D = D and D' = D', OF D D']
  now_absent[where r = r and r' = r' and D = D and D' = D', OF D D']
  now_state[where r = r and r' = r' and D = D and D' = D', OF D D']
  now_holds[where r = r and r' = r' and D = D and D' = D', OF D D']
  moves_def[where r = r and r' = r' and D = D and D' = D', OF D D']
  local_moves[where r = r and r' = r' and D = D and D' = D', OF D D']

(* キー k の局所の遷移：局所のイベント a で、キー k のインスタンスだけが動く。 *)
definition inst_step :: "'v \<Rightarrow> (chan_name \<times> 'v option) event \<Rightarrow> bool" where
  "inst_step k a \<longleftrightarrow> local_step L (permits ks r k) (inst L D k) a (inst L D' k) \<and> (\<forall>i. i \<noteq> k \<longrightarrow> lookup D' i = lookup D i)"

(* 持ち上げる前の辺 g は、局所の遷移元の条件 PRE、局所のガード gd、局所の事後条件 POST で書ける。 *)
definition means :: "liftable_edge \<Rightarrow> var_name list \<Rightarrow> ('v \<Rightarrow> bool) \<Rightarrow> ist \<Rightarrow> ('v \<Rightarrow> 'v env \<Rightarrow> bool) \<Rightarrow> bool" where
  "means g vs PRE gd POST \<longleftrightarrow> g_dict g = d \<and> g_pattern g \<in> set (local_patterns L) \<and> pattern_scoped vs (g_pattern g) \<and>
     (\<forall>k. PRE k \<longrightarrow> holds_inst (the (r d)) k (now D k) (set vs)) \<and>
     (\<forall>os \<kappa> \<sigma> m k. (\<forall>a b. denotes \<kappa> m a b = k) \<longrightarrow> guard_holds (e_guard (g_make_edge g os \<kappa> \<sigma> [])) m r \<longrightarrow> PRE k) \<and>
     (\<forall>os \<kappa> \<sigma> m k vo. knows_all cons (\<lambda>ys. oks ys (pattern_name (g_pattern g))) ks os m r \<longrightarrow> reads d \<kappa> \<sigma> (g_pattern g) m k vo \<longrightarrow> fits cs (g_pattern g) vo \<longrightarrow> sent (g_pattern g) (now D k) vo \<longrightarrow> PRE k \<longrightarrow>
        (guard_holds (e_guard (g_make_edge g os \<kappa> \<sigma> [])) m r \<longleftrightarrow> permits ks r k (g_pattern g) vo \<and> guard_holds gd (received (g_pattern g) vo) (now D k)) \<and>
        (denotes_post (e_post (g_make_edge g os \<kappa> \<sigma> [])) m r r' \<longleftrightarrow> POST k (received (g_pattern g) vo)))"

lemma one_means:
  assumes ev: "ev \<in> set (local_patterns L)" and ps: "pattern_scoped vs ev" and g: "scoped (recv_vars_of ev) vs [] gd"
    and h: "\<And>k. PRE k \<Longrightarrow> holds_inst (the (r d)) k (now D k) (set vs)"
    and pre: "\<And>\<kappa> m k. denotes_value \<kappa> m r = k \<Longrightarrow> guard_holds (pre \<kappa>) m r \<longleftrightarrow> PRE k"
    and post: "\<And>\<kappa> \<sigma> m k vo. reads d \<kappa> \<sigma> ev m k vo \<Longrightarrow> PRE k \<Longrightarrow> denotes_post (post \<kappa> \<sigma>) m r r' \<longleftrightarrow> POST k (received ev vo)"
  shows "means (make_liftable_edge j p cons nm ev gd pre post keeps) vs PRE gd POST"
proof -
  let ?g = "make_liftable_edge j p cons nm ev gd pre post keeps"
  have l: "g_pattern ?g = ev" "g_dict ?g = d" unfolding make_liftable_edge_def Let_def by simp_all
  let ?loc = "\<lambda>\<kappa> \<sigma> t. localize d \<kappa> (subst_recv_vars \<sigma> t)"
  let ?cs = "\<lambda>os \<kappa> \<sigma>. concat [(case constrain_guard (?loc \<kappa> \<sigma>) ((a, \<kappa>) # dict_keys_by_id_param ys os) f c ev of Some c' \<Rightarrow> [c'] | None \<Rightarrow> []). (a, ys, f, c) \<leftarrow> cons]"
  have e: "e_guard (g_make_edge ?g os \<kappa> \<sigma> []) = Conj ([pre \<kappa>, ?loc \<kappa> \<sigma> gd] @ [] @ ?cs os \<kappa> \<sigma>)" "e_post (g_make_edge ?g os \<kappa> \<sigma> []) = post \<kappa> \<sigma>" for os \<kappa> \<sigma>
    unfolding make_liftable_edge_def Let_def by simp_all
  have c: "(\<forall>g \<in> set (?cs os \<kappa> \<sigma>). guard_holds g m r) \<longleftrightarrow>
      (\<forall>(a, ys, f, g) \<in> set cons. case constrain_guard (?loc \<kappa> \<sigma>) ((a, \<kappa>) # dict_keys_by_id_param ys os) f g ev of None \<Rightarrow> True | Some g' \<Rightarrow> guard_holds g' m r)" for m os \<kappa> \<sigma>
    by (simp add: case_prod_beta split: option.split) (metis option.exhaust)
  have G: "guard_holds (e_guard (g_make_edge ?g os \<kappa> \<sigma> [])) m r \<longleftrightarrow> guard_holds (pre \<kappa>) m r \<and> guard_holds (?loc \<kappa> \<sigma> gd) m r \<and>
      (\<forall>(a, ys, f, g) \<in> set cons. case constrain_guard (?loc \<kappa> \<sigma>) ((a, \<kappa>) # dict_keys_by_id_param ys os) f g ev of None \<Rightarrow> True | Some g' \<Rightarrow> guard_holds g' m r)" for os \<kappa> \<sigma> m
    unfolding e guard_conj set_append ball_Un c by simp
  show ?thesis unfolding means_def l
  proof (intro conjI allI impI)
    fix os \<kappa> \<sigma> m k assume "\<forall>a b. denotes \<kappa> m a b = k" "guard_holds (e_guard (g_make_edge ?g os \<kappa> \<sigma> [])) m r"
    thus "PRE k" unfolding G using pre[of \<kappa> m k] by blast
  next
    fix os \<kappa> \<sigma> m k vo assume K: "knows_all cons (\<lambda>ys. oks ys (pattern_name ev)) ks os m r" and a: "reads d \<kappa> \<sigma> ev m k vo" "fits cs ev vo" "sent ev (now D k) vo" "PRE k"
    show "guard_holds (e_guard (g_make_edge ?g os \<kappa> \<sigma> [])) m r \<longleftrightarrow> permits ks r k ev vo \<and> guard_holds gd (received ev vo) (now D k)"
      unfolding G local_guards[where r = r, OF K a(1-3) h[OF a(4)] ps g] using pre[OF reads_key[OF a(1)]] a(4) by blast
    show "denotes_post (e_post (g_make_edge ?g os \<kappa> \<sigma> [])) m r r' \<longleftrightarrow> POST k (received ev vo)" unfolding e by (rule post[OF a(1,4)])
  qed (use ev ps h in blast)+
qed

abbreviation "start_gen j i \<equiv> make_liftable_edge j p cons (ls_name i) (ls_pattern i) (ls_guard i)
      (\<lambda>k. Absent (PreVar d) k) (\<lambda>k \<sigma>. put_inst d k (ls_dst i) (subst_recv_vars \<sigma> (ls_post i))) False"
abbreviation "edge_gen j i \<equiv> make_liftable_edge j p cons (e_name i) (e_pattern i) (e_guard i)
      (\<lambda>k. AtLocal (PreVar d) k (e_src i)) (\<lambda>k \<sigma>. put_inst d k (e_dst i) (subst_recv_vars \<sigma> (e_post i))) (e_src i = e_dst i \<and> e_writes i = [])"
abbreviation "end_gen j i \<equiv> make_liftable_edge j p cons (le_name i) (le_pattern i) (le_guard i)
      (\<lambda>k. AtLocal (PreVar d) k (le_src i)) (\<lambda>k \<sigma>. remove_inst d k) False"

lemma start_means:
  assumes i: "i \<in> set (l_starts L)"
  shows "means (start_gen j i) [] (\<lambda>k. lookup D k = None) (ls_guard i) (\<lambda>k. moves D D' k (ls_dst i) (ls_post i))"
proof (rule one_means)
  note w = starts[OF i]
  show "ls_pattern i \<in> set (local_patterns L)" using i by (simp add: local_patterns_def)
  show "pattern_scoped [] (ls_pattern i)" "scoped (recv_vars_of (ls_pattern i)) [] [] (ls_guard i)" using w by blast+
  have s: "scoped (recv_vars_of (ls_pattern i)) [] (state_vars (l_states L) (ls_dst i)) (ls_post i)" using w by blast
  show h: "holds_inst (the (r d)) k (now D k) (set [])" for k by (simp add: holds_inst_def)
  show "guard_holds (Absent (PreVar d) \<kappa>) m r \<longleftrightarrow> lookup D k = None" if "denotes_value \<kappa> m r = k" for \<kappa> m k by (rule inst_here(1)[OF that])
  show "denotes_post (put_inst d \<kappa> (ls_dst i) (subst_recv_vars \<sigma> (ls_post i))) m r r' \<longleftrightarrow> moves D D' k (ls_dst i) (ls_post i) (received (ls_pattern i) vo)"
    if "reads d \<kappa> \<sigma> (ls_pattern i) m k vo" for \<kappa> \<sigma> m k vo
    unfolding put_post[where r = r and r' = r', OF that h s] inst_here(6) D(1) D'(1) option.sel ..
qed

lemma edge_means:
  assumes i: "i \<in> set (l_edges L)"
  shows "means (edge_gen j i) (state_vars (l_states L) (e_src i)) (\<lambda>k. \<exists>u. lookup D k = Some (pair (state_value (e_src i)) u)) (e_guard i)
    (\<lambda>k. moves D D' k (e_dst i) (e_post i))"
proof (rule one_means)
  note w = edges[OF i]
  show "e_pattern i \<in> set (local_patterns L)" using i by (simp add: local_patterns_def)
  show "pattern_scoped (state_vars (l_states L) (e_src i)) (e_pattern i)"
    "scoped (recv_vars_of (e_pattern i)) (state_vars (l_states L) (e_src i)) [] (e_guard i)" using w by blast+
  have s: "scoped (recv_vars_of (e_pattern i)) (state_vars (l_states L) (e_src i)) (state_vars (l_states L) (e_dst i)) (e_post i)" using w by blast
  show h: "holds_inst (the (r d)) k (now D k) (set (state_vars (l_states L) (e_src i)))" if "\<exists>u. lookup D k = Some (pair (state_value (e_src i)) u)" for k
    by (rule inst_here(5)[OF that])
  show "guard_holds (AtLocal (PreVar d) \<kappa> (e_src i)) m r \<longleftrightarrow> (\<exists>u. lookup D k = Some (pair (state_value (e_src i)) u))"
    if "denotes_value \<kappa> m r = k" for \<kappa> m k by (rule inst_here(2)[OF that])
  show "denotes_post (put_inst d \<kappa> (e_dst i) (subst_recv_vars \<sigma> (e_post i))) m r r' \<longleftrightarrow> moves D D' k (e_dst i) (e_post i) (received (e_pattern i) vo)"
    if "reads d \<kappa> \<sigma> (e_pattern i) m k vo" "\<exists>u. lookup D k = Some (pair (state_value (e_src i)) u)" for \<kappa> \<sigma> m k vo
    unfolding put_post[where r = r and r' = r', OF that(1) h[OF that(2)] s] inst_here(6) D(1) D'(1) option.sel ..
qed

lemma end_means:
  assumes i: "i \<in> set (l_ends L)"
  shows "means (end_gen j i) (state_vars (l_states L) (le_src i)) (\<lambda>k. \<exists>u. lookup D k = Some (pair (state_value (le_src i)) u)) (le_guard i)
    (\<lambda>k m. lookup D' k = None \<and> (\<forall>i. i \<noteq> k \<longrightarrow> lookup D' i = lookup D i))"
proof (rule one_means)
  note w = ends[OF i]
  show "le_pattern i \<in> set (local_patterns L)" using i by (simp add: local_patterns_def)
  show "pattern_scoped (state_vars (l_states L) (le_src i)) (le_pattern i)"
    "scoped (recv_vars_of (le_pattern i)) (state_vars (l_states L) (le_src i)) [] (le_guard i)" using w by blast+
  show "holds_inst (the (r d)) k (now D k) (set (state_vars (l_states L) (le_src i)))" if "\<exists>u. lookup D k = Some (pair (state_value (le_src i)) u)" for k
    by (rule inst_here(5)[OF that])
  show "guard_holds (AtLocal (PreVar d) \<kappa> (le_src i)) m r \<longleftrightarrow> (\<exists>u. lookup D k = Some (pair (state_value (le_src i)) u))"
    if "denotes_value \<kappa> m r = k" for \<kappa> m k by (rule inst_here(2)[OF that])
  show "denotes_post (remove_inst d \<kappa>) m r r' \<longleftrightarrow> lookup D' k = None \<and> (\<forall>i. i \<noteq> k \<longrightarrow> lookup D' i = lookup D i)"
    if "reads d \<kappa> \<sigma> (le_pattern i) m k vo" for \<kappa> \<sigma> m k vo unfolding remove_post[OF that] D(1) D'(1) option.sel ..
qed

(* 辺 g が、キー k とフィールドの値 vo で遷移する条件。 *)
definition moves_by :: "liftable_edge \<Rightarrow> ('v \<Rightarrow> bool) \<Rightarrow> ist \<Rightarrow> ('v \<Rightarrow> 'v env \<Rightarrow> bool) \<Rightarrow> 'v \<Rightarrow> 'v option \<Rightarrow> bool" where
  "moves_by g PRE gd POST k vo \<longleftrightarrow> PRE k \<and> fits cs (g_pattern g) vo \<and> sent (g_pattern g) (now D k) vo \<and> permits ks r k (g_pattern g) vo \<and>
     guard_holds gd (received (g_pattern g) vo) (now D k) \<and> POST k (received (g_pattern g) vo)"

lemma gens_split: "g \<in> set (liftable_edges j p cons L) \<longleftrightarrow>
    (\<exists>i \<in> set (l_starts L). g = start_gen j i) \<or> (\<exists>i \<in> set (l_edges L). g = edge_gen j i) \<or> (\<exists>i \<in> set (l_ends L). g = end_gen j i)"
  unfolding liftable_edges_def Let_def set_append set_map by blast

lemma gen_local: "g_pattern (start_gen j i) = ls_pattern i" "g_pattern (edge_gen j i') = e_pattern i'" "g_pattern (end_gen j i'') = le_pattern i''"
  unfolding make_liftable_edge_def Let_def by simp_all

(* キー k の局所の遷移 a は、持ち上げる前の辺のどれかが、a のフィールドの値で起こす遷移である。 *)
lemma inst_step_gens:
  assumes a: "a \<noteq> event.Tick"
  shows "inst_step k a \<longleftrightarrow> k \<in> K \<and>
    ((\<exists>i \<in> set (l_starts L). \<exists>vo. a = shape (ls_pattern i) vo \<and> moves_by (start_gen j i) (\<lambda>k. lookup D k = None) (ls_guard i) (\<lambda>k. moves D D' k (ls_dst i) (ls_post i)) k vo) \<or>
     (\<exists>i \<in> set (l_edges L). \<exists>vo. a = shape (e_pattern i) vo \<and> moves_by (edge_gen j i) (\<lambda>k. \<exists>u. lookup D k = Some (pair (state_value (e_src i)) u)) (e_guard i)
        (\<lambda>k. moves D D' k (e_dst i) (e_post i)) k vo) \<or>
     (\<exists>i \<in> set (l_ends L). \<exists>vo. a = shape (le_pattern i) vo \<and> moves_by (end_gen j i) (\<lambda>k. \<exists>u. lookup D k = Some (pair (state_value (le_src i)) u)) (le_guard i)
        (\<lambda>k m. lookup D' k = None \<and> (\<forall>i. i \<noteq> k \<longrightarrow> lookup D' i = lookup D i)) k vo))"
proof -
  have s: "acts ks r k (ls_pattern i) (now D k) (ls_guard i) ((=) a) B \<longleftrightarrow> (\<exists>vo. fits cs (ls_pattern i) vo \<and> sent (ls_pattern i) (now D k) vo \<and> a = shape (ls_pattern i) vo \<and>
      permits ks r k (ls_pattern i) vo \<and> guard_holds (ls_guard i) (received (ls_pattern i) vo) (now D k) \<and> B (received (ls_pattern i) vo))"
    if i: "i \<in> set (l_starts L)" and n: "lookup D k = None" for i B
  proof (rule acts_fits)
    show "ls_pattern i \<in> set (local_patterns L)" using i by (simp add: local_patterns_def)
    show "fits cs (ls_pattern i) vo" if "sent (ls_pattern i) (now D k) vo" "pattern_field (inner_pattern (ls_pattern i)) \<noteq> None" "recv_vars_of (ls_pattern i) = []" for vo
      using starts[OF i] that unfolding inst_here(3)[OF n] by blast
  qed
  have e: "acts ks r k (e_pattern i) (now D k) (e_guard i) ((=) a) B \<longleftrightarrow> (\<exists>vo. fits cs (e_pattern i) vo \<and> sent (e_pattern i) (now D k) vo \<and> a = shape (e_pattern i) vo \<and>
      permits ks r k (e_pattern i) vo \<and> guard_holds (e_guard i) (received (e_pattern i) vo) (now D k) \<and> B (received (e_pattern i) vo))"
    if i: "i \<in> set (l_edges L)" and n: "\<exists>u. lookup D k = Some (pair (state_value (e_src i)) u)" for i B
  proof (rule acts_fits)
    show "e_pattern i \<in> set (local_patterns L)" using i by (simp add: local_patterns_def)
    show "fits cs (e_pattern i) vo" if "sent (e_pattern i) (now D k) vo" "pattern_field (inner_pattern (e_pattern i)) \<noteq> None" "recv_vars_of (e_pattern i) = []" for vo
      using edges[OF i] that inst_here(4)[OF n] by blast
  qed
  have t: "acts ks r k (le_pattern i) (now D k) (le_guard i) ((=) a) B \<longleftrightarrow> (\<exists>vo. fits cs (le_pattern i) vo \<and> sent (le_pattern i) (now D k) vo \<and> a = shape (le_pattern i) vo \<and>
      permits ks r k (le_pattern i) vo \<and> guard_holds (le_guard i) (received (le_pattern i) vo) (now D k) \<and> B (received (le_pattern i) vo))"
    if i: "i \<in> set (l_ends L)" and n: "\<exists>u. lookup D k = Some (pair (state_value (le_src i)) u)" for i B
  proof (rule acts_fits)
    show "le_pattern i \<in> set (local_patterns L)" using i by (simp add: local_patterns_def)
    show "fits cs (le_pattern i) vo" if "sent (le_pattern i) (now D k) vo" "pattern_field (inner_pattern (le_pattern i)) \<noteq> None" "recv_vars_of (le_pattern i) = []" for vo
      using ends[OF i] that inst_here(4)[OF n] by blast
  qed
  have "inst_step k a \<longleftrightarrow> (\<exists>b. b \<noteq> event.Tick \<and> a = b \<and> local_step L (permits ks r k) (inst L D k) b (inst L D' k) \<and> (\<forall>i. i \<noteq> k \<longrightarrow> lookup D' i = lookup D i))"
    unfolding inst_step_def using a by blast
  thus ?thesis unfolding inst_here(7)[where A = "(=) a"] moves_by_def gen_local using s e t by (simp cong: bex_cong conj_cong) blast
qed

(* 持ち上げる前の辺の意味と、その遷移が局所の遷移であること。 *)
theorem gen_sound:
  assumes g: "g \<in> set (liftable_edges j p cons L)"
  shows "\<exists>vs PRE gd POST. means g vs PRE gd POST \<and> (\<forall>k \<in> K. \<forall>vo. moves_by g PRE gd POST k vo \<longrightarrow> inst_step k (shape (g_pattern g) vo))"
proof -
  have nt: "shape (g_pattern g) vo \<noteq> event.Tick" if "g_pattern g \<in> set (local_patterns L)" for vo by (rule shape_not_tick[OF patterns[OF that]])
  from g[unfolded gens_split] show ?thesis
  proof (elim disjE bexE)
    fix i assume i: "i \<in> set (l_starts L)" and e: "g = start_gen j i"
    have "g_pattern g \<in> set (local_patterns L)" using i unfolding e gen_local by (simp add: local_patterns_def)
    note n = nt[OF this]
    show ?thesis unfolding e using start_means[OF i, of j] i inst_step_gens[OF n[unfolded e gen_local], where j = j] unfolding gen_local by blast
  next
    fix i assume i: "i \<in> set (l_edges L)" and e: "g = edge_gen j i"
    have "g_pattern g \<in> set (local_patterns L)" using i unfolding e gen_local by (simp add: local_patterns_def)
    note n = nt[OF this]
    show ?thesis unfolding e using edge_means[OF i, of j] i inst_step_gens[OF n[unfolded e gen_local], where j = j] unfolding gen_local by blast
  next
    fix i assume i: "i \<in> set (l_ends L)" and e: "g = end_gen j i"
    have "g_pattern g \<in> set (local_patterns L)" using i unfolding e gen_local by (simp add: local_patterns_def)
    note n = nt[OF this]
    show ?thesis unfolding e using end_means[OF i, of j] i inst_step_gens[OF n[unfolded e gen_local], where j = j] unfolding gen_local by blast
  qed
qed

theorem gen_complete:
  assumes s: "inst_step k a" and a: "a \<noteq> event.Tick"
  shows "k \<in> K \<and> (\<exists>g \<in> set (liftable_edges j p cons L). \<exists>vs PRE gd POST vo. means g vs PRE gd POST \<and> moves_by g PRE gd POST k vo \<and> a = shape (g_pattern g) vo)"
proof -
  note h = s[unfolded inst_step_gens[OF a, where j = j]]
  from conjunct2[OF h] have "\<exists>g \<in> set (liftable_edges j p cons L). \<exists>vs PRE gd POST vo. means g vs PRE gd POST \<and> moves_by g PRE gd POST k vo \<and> a = shape (g_pattern g) vo"
  proof (elim disjE bexE exE conjE)
    fix i vo assume i: "i \<in> set (l_starts L)" "a = shape (ls_pattern i) vo"
      "moves_by (start_gen j i) (\<lambda>k. lookup D k = None) (ls_guard i) (\<lambda>k. moves D D' k (ls_dst i) (ls_post i)) k vo"
    show ?thesis by (rule bexI[of _ "start_gen j i"], intro exI conjI, rule start_means[OF i(1)], rule i(3), unfold gen_local, rule i(2)) (use i(1) gens_split in blast)
  next
    fix i vo assume i: "i \<in> set (l_edges L)" "a = shape (e_pattern i) vo"
      "moves_by (edge_gen j i) (\<lambda>k. \<exists>u. lookup D k = Some (pair (state_value (e_src i)) u)) (e_guard i) (\<lambda>k. moves D D' k (e_dst i) (e_post i)) k vo"
    show ?thesis by (rule bexI[of _ "edge_gen j i"], intro exI conjI, rule edge_means[OF i(1)], rule i(3), unfold gen_local, rule i(2)) (use i(1) gens_split in blast)
  next
    fix i vo assume i: "i \<in> set (l_ends L)" "a = shape (le_pattern i) vo"
      "moves_by (end_gen j i) (\<lambda>k. \<exists>u. lookup D k = Some (pair (state_value (le_src i)) u)) (le_guard i) (\<lambda>k m. lookup D' k = None \<and> (\<forall>i. i \<noteq> k \<longrightarrow> lookup D' i = lookup D i)) k vo"
    show ?thesis by (rule bexI[of _ "end_gen j i"], intro exI conjI, rule end_means[OF i(1)], rule i(3), unfold gen_local, rule i(2)) (use i(1) gens_split in blast)
  qed
  thus ?thesis using h by blast
qed

end
end

lemma product_lists_all2: "gs \<in> set (product_lists xss) \<longleftrightarrow> list_all2 (\<lambda>g xs. g \<in> set xs) gs xss"
  by (induction xss arbitrary: gs) (auto simp: list_all2_Cons2)

section \<open>sync の辺の遷移\<close>

lemma dict_keys_by_id_param_map: "dict_keys_by_id_param xs (map (map_prod (\<lambda>a. a) f) os) = map (map_prod (\<lambda>a. a) f) (dict_keys_by_id_param xs os)"
proof -
  have m: "map_of (map (map_prod (\<lambda>a. a) f) os) d = map_option f (map_of os d)" for d by (induction os) auto
  show ?thesis by (induction xs) (auto simp: dict_keys_by_id_param_def m split: option.split)
qed

lemma dict_keys_by_id_param_Cons: "dict_keys_by_id_param ((d, x) # xs) ks = (case map_of ks d of Some k \<Rightarrow> [(x, k)] | None \<Rightarrow> []) @ dict_keys_by_id_param xs ks"
  by (simp add: dict_keys_by_id_param_def)

lemma dict_keys_by_id_param_set: "(y, k) \<in> set (dict_keys_by_id_param xs ks) \<longleftrightarrow> (\<exists>d. (d, y) \<in> set xs \<and> map_of ks d = Some k)"
proof (induction xs)
  case (Cons a xs)
  obtain d x where a: "a = (d, x)" by (cases a)
  show ?case unfolding a dict_keys_by_id_param_Cons using Cons by (cases "map_of ks d") auto
qed (simp add: dict_keys_by_id_param_def)

lemma dict_keys_by_id_param_dom: "length ks = length ds \<Longrightarrow> dom (map_of (dict_keys_by_id_param xs (zip ds ks))) = {y. \<exists>d. (d, y) \<in> set xs \<and> d \<in> set ds}"
proof -
  assume l: "length ks = length ds"
  have z: "(\<exists>k. map_of (zip ds ks) d = Some k) \<longleftrightarrow> d \<in> set ds" for d using map_of_zip_is_Some[OF l[symmetric], of d] by blast
  have "y \<in> dom (map_of (dict_keys_by_id_param xs (zip ds ks))) \<longleftrightarrow> (\<exists>k. (y, k) \<in> set (dict_keys_by_id_param xs (zip ds ks)))" for y
    unfolding dom_map_of_conv_image_fst by force
  thus ?thesis unfolding dict_keys_by_id_param_set using z by blast
qed

lemma dict_keys_by_id_param_apart: "d \<notin> fst ` set xs \<Longrightarrow> dict_keys_by_id_param xs [(d, k)] = []"
  by (induction xs) (auto simp: dict_keys_by_id_param_def)

(* sync が選んだ辺のキーの式は、どれも、辞書ごとのキーを読む。 *)
lemma (in ist_builtin) knows_at:
  assumes ds: "map g_dict gs = ds" and len: "length ks = length gs" and k: "\<forall>j < length gs. \<forall>a b. denotes (key_at gs j) m a b = ks ! j"
    and ys: "set ys \<subseteq> {y. \<exists>d. (d, y) \<in> set xs \<and> d \<in> set ds}"
  shows "knows xs ys (zip ds ks) (keys_at gs) m r"
proof -
  have "zip ds ks = map (map_prod (\<lambda>a. a) (\<lambda>t. denotes_value t m r)) (keys_at gs)"
    by (rule nth_equalityI) (use len k ds in \<open>auto simp: keys_at_def\<close>)
  hence e: "dict_keys_by_id_param xs (zip ds ks) = map (map_prod (\<lambda>a. a) (\<lambda>t. denotes_value t m r)) (dict_keys_by_id_param xs (keys_at gs))" by (simp only: dict_keys_by_id_param_map)
  have "map_of (map (map_prod (\<lambda>a. a) f) os) y = map_option f (map_of os y)" for f :: "ist \<Rightarrow> 'v" and os :: "(string \<times> ist) list" and y by (induction os) auto
  moreover have "length ks = length ds" using len ds by auto
  ultimately show ?thesis unfolding knows_def dict_keys_by_id_param_dom[OF \<open>length ks = length ds\<close>] using ys unfolding e by simp
qed

corollary (in ist_builtin) knows_all_at:
  assumes ds: "map g_dict gs = ds" and len: "length ks = length gs" and k: "\<forall>j < length gs. \<forall>a b. denotes (key_at gs j) m a b = ks ! j"
    and ys: "\<And>a ys h. (a, ys, h) \<in> set cons \<Longrightarrow> set (ok ys) \<subseteq> {y. \<exists>d. (d, y) \<in> set ys \<and> d \<in> set ds}"
  shows "knows_all cons ok (zip ds ks) (keys_at gs) m r"
  unfolding knows_all_def by (intro ballI, clarify, rule knows_at[OF ds len k], erule ys)

(* 1つの親の状態 par で動く、辞書の族。辞書 d の promote_all は P d、局所の図は LL d、promote の状態は J d である。
   CC d は、辞書 d の constrain の列であり、辞書 d を動かすほかの親の状態の promote に書いた constrain も含む。
   KK d ys n は、constrain を書いた promote と同じ親の状態で動くほかの辞書の ID の引数名 ys のうち、名前が n のイベントの constrain が読めるものである。 *)
locale ist_dicts = ist_builtin denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post
    denotes is_true pair state_value member_value lookup
  for denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of denotes_post
    and denotes is_true pair state_value member_value lookup +
  fixes P :: "dict_name \<Rightarrow> promote" and LL :: "dict_name \<Rightarrow> local_ir" and Q I :: "dict_name \<Rightarrow> ty" and us :: "var_name list"
    and CC :: "dict_name \<Rightarrow> (string \<times> (dict_name \<times> string) list \<times> constrain_form \<times> ist) list"
    and KK :: "dict_name \<Rightarrow> (dict_name \<times> string) list \<Rightarrow> chan_name option \<Rightarrow> string list"
    and J :: "dict_name \<Rightarrow> state_id" and par :: state_id and dicts :: "dict_name list"
  assumes each: "d \<in> set dicts \<Longrightarrow> ist_local denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post
      denotes is_true pair state_value member_value lookup (LL d) (Q d) (I d) us (CC d) (KK d)"
    and places: "d \<in> set dicts \<Longrightarrow> p_dict (P d) = d \<and> p_parent (P d) = par"
begin

abbreviation "keys d \<equiv> denotes_type (p_id_type (P d))"
abbreviation "gens_of d \<equiv> liftable_edges (J d) (P d) (CC d) (LL d)"

(* 辞書 d の constrain が、同時に動かす辞書ごとのキーが ks のとき、キー k のインスタンスの遷移を許す条件。 *)
definition may :: "dict_name \<Rightarrow> (dict_name \<times> 'v) list \<Rightarrow> 'v env \<Rightarrow> 'v \<Rightarrow> event_pattern \<Rightarrow> 'v option \<Rightarrow> bool" where
  "may d ks r k ev vo \<longleftrightarrow> (\<forall>(a, ys, f, g) \<in> set (CC d). allows ((map_of (dict_keys_by_id_param ys ks))(a \<mapsto> k)) r f g ev vo)"

(* constrain のガードが大局の状態変数を読まないとき、constrain が許すか否かは、大局の状態によらず、
   キーと局所のイベントで決まる。このような constrain は、イベントの制限（CSP_Proofs の lts_only）として働く。 *)
lemma may_stateless:
  assumes "\<And>a ys f g. (a, ys, f, g) \<in> set (CC d) \<Longrightarrow> scoped zs [] [] g"
  shows "may d ks r k ev vo = may d ks r' k ev vo"
proof -
  have g: "guard_holds g M r = guard_holds g M r'" if "scoped zs [] [] g" for g M
    unfolding guard_value by (rule arg_cong[where f = is_true], rule value_frame) (use that in \<open>auto simp: scoped_def\<close>)
  have "allows M r f g ev vo = allows M r' f g ev vo" if "(a, ys, f, g) \<in> set (CC d)" for a ys M f g
    using g[OF assms[OF that]] by (cases "(M, r, f, g, ev, vo)" rule: allows.cases) auto
  thus ?thesis unfolding may_def by blast
qed

(* 辞書 d のキー k のインスタンスだけが、局所のイベント a で動く。 *)
definition dict_step :: "dict_name \<Rightarrow> (dict_name \<times> 'v) list \<Rightarrow> 'v env \<Rightarrow> 'v \<Rightarrow> (chan_name \<times> 'v option) event \<Rightarrow> 'v env \<Rightarrow> bool" where
  "dict_step d ks r k a r' \<longleftrightarrow> local_step (LL d) (may d ks r k) (inst (LL d) (the (r d)) k) a (inst (LL d) (the (r' d)) k) \<and>
     (\<forall>i. i \<noteq> k \<longrightarrow> lookup (the (r' d)) i = lookup (the (r d)) i)"

definition typed :: "dict_name \<Rightarrow> 'v env \<Rightarrow> bool" where
  "typed d r \<longleftrightarrow> (\<exists>D. r d = Some D \<and> D \<in> denotes_type (TyDict (p_id_type (P d)) (TyTuple (Q d) (I d))))"

(* vo は、辞書 d の局所の図の、名前が c のイベントパターンのフィールドの値である。 *)
definition fits_name :: "dict_name \<Rightarrow> chan_name \<Rightarrow> 'v option \<Rightarrow> bool" where
  "fits_name d c vo \<longleftrightarrow> (\<forall>ev \<in> set (local_patterns (LL d)). pattern_name ev = Some c \<longrightarrow> fits (l_channels (LL d)) ev vo)"

lemma fits_same:
  assumes d: "d \<in> set dicts" and e: "ev \<in> set (local_patterns (LL d))" "pattern_name ev = Some c" "fits (l_channels (LL d)) ev vo"
  shows "fits_name d c vo"
  unfolding fits_name_def
proof (intro ballI impI)
  interpret L: ist_local denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post denotes is_true pair state_value member_value lookup
    "P d" "LL d" "Q d" "I d" us "CC d" "KK d" by (rule each[OF d])
  fix ev' assume e': "ev' \<in> set (local_patterns (LL d))" "pattern_name ev' = Some c"
  have i: "inner_pattern ev = ev" "inner_pattern ev' = ev'"
    using e(2) apply (cases ev; simp) using e'(2) by (cases ev'; simp)
  have "pattern_field ev \<noteq> None \<longleftrightarrow> pattern_field ev' \<noteq> None"
    using L.channels(2)[OF e(1), unfolded i, OF e(2)] L.channels(2)[OF e'(1), unfolded i, OF e'(2)] by blast
  thus "fits (l_channels (LL d)) ev' vo" using e(2,3) e'(2) unfolding fits_def i by auto
qed

lemma shape_visible: "proper ev \<Longrightarrow> shape ev vo = Visible (c, vo') \<longleftrightarrow> pattern_name ev = Some c \<and> vo' = vo"
  by (cases "(ev, vo)" rule: shape.cases) (auto simp: proper_def)

(* 持ち上げる前の辺 g についての、キー k と値 vo での意味をまとめたもの。A は前提となる遷移元の条件である。 *)
lemma edge_facts:
  assumes d: "d \<in> set dicts" and T: "typed d r" "typed d r'" and g: "g \<in> set (gens_of d)" "pattern_name (g_pattern g) = Some c"
  shows "\<exists>vs PRE \<rho>. g_dict g = d \<and> pattern_scoped vs (g_pattern g) \<and> g_pattern g \<in> set (local_patterns (LL d)) \<and>
    (\<forall>k. PRE k \<longrightarrow> holds_inst (the (r d)) k (\<rho> k) (set vs)) \<and>
    (\<forall>os \<kappa> \<sigma> m k. (\<forall>a b. denotes \<kappa> m a b = k) \<longrightarrow> guard_holds (e_guard (g_make_edge g os \<kappa> \<sigma> [])) m r \<longrightarrow> PRE k) \<and>
    (\<forall>os \<kappa> \<sigma> m k vo. knows_all (CC d) (\<lambda>ys. KK d ys (Some c)) ks os m r \<longrightarrow> reads d \<kappa> \<sigma> (g_pattern g) m k vo \<longrightarrow> fits (l_channels (LL d)) (g_pattern g) vo \<longrightarrow> sent (g_pattern g) (\<rho> k) vo \<longrightarrow> PRE k \<longrightarrow> k \<in> keys d \<longrightarrow>
       guard_holds (e_guard (g_make_edge g os \<kappa> \<sigma> [])) m r \<longrightarrow> denotes_post (e_post (g_make_edge g os \<kappa> \<sigma> [])) m r r' \<longrightarrow> dict_step d ks r k (Visible (c, vo)) r')"
proof -
  interpret L: ist_local denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post denotes is_true pair state_value member_value lookup
    "P d" "LL d" "Q d" "I d" us "CC d" "KK d" by (rule each[OF d])
  have p: "p_dict (P d) = d" using places[OF d] by blast
  from T obtain D D' where D: "r d = Some D" "D \<in> denotes_type (TyDict (p_id_type (P d)) (TyTuple (Q d) (I d)))"
    "r' d = Some D'" "D' \<in> denotes_type (TyDict (p_id_type (P d)) (TyTuple (Q d) (I d)))" unfolding typed_def by blast
  have X: "r (p_dict (P d)) = Some D" "r' (p_dict (P d)) = Some D'" using D(1,3) p by simp_all
  note N = X(1) D(2) X(2) D(4)
  from L.gen_sound[where r = r and r' = r' and D = D and D' = D' and ks = ks and j = "J d", OF N g(1)]
  obtain vs PRE gd POST where m: "L.means r r' D ks g vs PRE gd POST"
    and s: "\<And>k vo. k \<in> keys d \<Longrightarrow> L.moves_by r D ks g PRE gd POST k vo \<Longrightarrow> L.inst_step r D D' ks k (shape (g_pattern g) vo)" by blast
  note m' = m[unfolded L.means_def[where r = r and r' = r' and D = D and D' = D' and ks = ks, OF N] p]
  show ?thesis
  proof (rule exI[of _ vs], rule exI[of _ PRE], rule exI[of _ "L.now D"], intro conjI)
    show "g_dict g = d" "pattern_scoped vs (g_pattern g)" "g_pattern g \<in> set (local_patterns (LL d))" "\<forall>k. PRE k \<longrightarrow> holds_inst (the (r d)) k (L.now D k) (set vs)"
      "\<forall>os \<kappa> \<sigma> m k. (\<forall>a b. denotes \<kappa> m a b = k) \<longrightarrow> guard_holds (e_guard (g_make_edge g os \<kappa> \<sigma> [])) m r \<longrightarrow> PRE k" using m' by blast+
    show "\<forall>os \<kappa> \<sigma> m k vo. knows_all (CC d) (\<lambda>ys. KK d ys (Some c)) ks os m r \<longrightarrow> reads d \<kappa> \<sigma> (g_pattern g) m k vo \<longrightarrow> fits (l_channels (LL d)) (g_pattern g) vo \<longrightarrow> sent (g_pattern g) (L.now D k) vo \<longrightarrow> PRE k \<longrightarrow> k \<in> keys d \<longrightarrow>
       guard_holds (e_guard (g_make_edge g os \<kappa> \<sigma> [])) m r \<longrightarrow> denotes_post (e_post (g_make_edge g os \<kappa> \<sigma> [])) m r r' \<longrightarrow> dict_step d ks r k (Visible (c, vo)) r'"
    proof (intro allI impI)
      fix os \<kappa> \<sigma> m k vo
      assume K: "knows_all (CC d) (\<lambda>ys. KK d ys (Some c)) ks os m r" and a: "reads d \<kappa> \<sigma> (g_pattern g) m k vo" "fits (l_channels (LL d)) (g_pattern g) vo" "sent (g_pattern g) (L.now D k) vo" "PRE k" "k \<in> keys d"
        "guard_holds (e_guard (g_make_edge g os \<kappa> \<sigma> [])) m r" "denotes_post (e_post (g_make_edge g os \<kappa> \<sigma> [])) m r r'"
      have "L.moves_by r D ks g PRE gd POST k vo"
        unfolding L.moves_by_def[where r = r and r' = r' and D = D and D' = D' and ks = ks, OF N] using K[folded g(2)] a m' by blast
      from s[OF a(5) this] have "L.inst_step r D D' ks k (Visible (c, vo))"
        using shape_visible[OF L.patterns[of "g_pattern g"], of vo c vo] m' g(2) by simp
      thus "dict_step d ks r k (Visible (c, vo)) r'"
        unfolding L.inst_step_def[where r = r and r' = r' and D = D and D' = D' and ks = ks, OF N] dict_step_def D(1,3) option.sel
        by (simp add: L.permits_def[abs_def] may_def[abs_def])
    qed
  qed
qed

lemma step_edge:
  assumes d: "d \<in> set dicts" and T: "typed d r" "typed d r'" and s: "dict_step d ks r k (Visible (c, vo)) r'"
  shows "k \<in> keys d \<and> (\<exists>g \<in> set (gens_of d). \<exists>vs \<rho>. pattern_name (g_pattern g) = Some c \<and> g_dict g = d \<and> pattern_scoped vs (g_pattern g) \<and> g_pattern g \<in> set (local_patterns (LL d)) \<and>
     fits (l_channels (LL d)) (g_pattern g) vo \<and> sent (g_pattern g) \<rho> vo \<and> holds_inst (the (r d)) k \<rho> (set vs) \<and>
     (\<forall>os \<kappa> \<sigma> m. knows_all (CC d) (\<lambda>ys. KK d ys (Some c)) ks os m r \<longrightarrow> reads d \<kappa> \<sigma> (g_pattern g) m k vo \<longrightarrow> guard_holds (e_guard (g_make_edge g os \<kappa> \<sigma> [])) m r \<and> denotes_post (e_post (g_make_edge g os \<kappa> \<sigma> [])) m r r'))"
proof -
  interpret L: ist_local denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post denotes is_true pair state_value member_value lookup
    "P d" "LL d" "Q d" "I d" us "CC d" "KK d" by (rule each[OF d])
  have p: "p_dict (P d) = d" using places[OF d] by blast
  from T obtain D D' where D: "r d = Some D" "D \<in> denotes_type (TyDict (p_id_type (P d)) (TyTuple (Q d) (I d)))"
    "r' d = Some D'" "D' \<in> denotes_type (TyDict (p_id_type (P d)) (TyTuple (Q d) (I d)))" unfolding typed_def by blast
  have X: "r (p_dict (P d)) = Some D" "r' (p_dict (P d)) = Some D'" using D(1,3) p by simp_all
  note N = X(1) D(2) X(2) D(4)
  have "L.inst_step r D D' ks k (Visible (c, vo))"
    using s unfolding L.inst_step_def[where r = r and r' = r' and D = D and D' = D' and ks = ks, OF N] dict_step_def D(1,3) option.sel
    by (simp add: L.permits_def[abs_def] may_def[abs_def])
  from L.gen_complete[where r = r and r' = r' and D = D and D' = D' and ks = ks and j = "J d", OF N this]
  obtain g vs PRE gd POST vo' where k: "k \<in> keys d" and g: "g \<in> set (gens_of d)" and m: "L.means r r' D ks g vs PRE gd POST" and b: "L.moves_by r D ks g PRE gd POST k vo'"
    and sh: "Visible (c, vo) = shape (g_pattern g) vo'" by blast
  note m' = m[unfolded L.means_def[where r = r and r' = r' and D = D and D' = D' and ks = ks, OF N] p]
  note b' = b[unfolded L.moves_by_def[where r = r and r' = r' and D = D and D' = D' and ks = ks, OF N]]
  have ev: "g_pattern g \<in> set (local_patterns (LL d))" using m' by blast
  have n: "pattern_name (g_pattern g) = Some c" "vo' = vo" using shape_visible[OF L.patterns[OF ev], of vo' c vo] sh by auto
  have "\<forall>os \<kappa> \<sigma> m. knows_all (CC d) (\<lambda>ys. KK d ys (Some c)) ks os m r \<longrightarrow> reads d \<kappa> \<sigma> (g_pattern g) m k vo \<longrightarrow> guard_holds (e_guard (g_make_edge g os \<kappa> \<sigma> [])) m r \<and> denotes_post (e_post (g_make_edge g os \<kappa> \<sigma> [])) m r r'"
    using m' b' unfolding n by simp
  moreover have "holds_inst (the (r d)) k (L.now D k) (set vs)" using m' b' by blast
  ultimately show ?thesis using k g n(1) ev m' b' unfolding n(2)
    by (intro conjI bexI[of _ g] exI[of _ vs] exI[of _ "L.now D k"]) blast+
qed

(* 組み合わせた辺は、親の状態の中の辺であり、書き換える辞書は同期する辞書である。 *)
lemma combined_ends:
  assumes ds: "ds \<noteq> []" "set ds \<subseteq> set dicts" and len: "length gs = length ds"
    and g: "\<forall>i < length ds. gs ! i \<in> set (gens_of (ds ! i)) \<and> pattern_name (g_pattern (gs ! i)) = Some c" and C: "lift_synced_edges (c, ds) gs = Some (ds', e)"
  shows "e_src e = par \<and> e_dst e = par \<and> ds' = ds \<and> e_pattern e = Recv c (g_id_param (hd gs))"
proof -
  have ne: "gs \<noteq> []" using ds(1) len by auto
  have gd: "g_dict (gs ! i) = ds ! i \<and> e_src (edge_at gs i) = par \<and> e_dst (edge_at gs i) = par" if i: "i < length ds" for i
  proof -
    have "ds ! i \<in> set dicts" using ds(2) i by auto
    thus ?thesis using g[rule_format, OF i] places unfolding edge_at_def liftable_edges_def make_liftable_edge_def Let_def by auto
  qed
  have "map g_dict gs = ds" by (rule nth_equalityI) (use len gd in auto)
  thus ?thesis using lift_synced_edges_shape[OF C] gd[of 0] ds(1) ne by (metis length_greater_0_conv)
qed

(* 辞書の列 ds を同期する sync の辺の遷移は、どの辞書でも1つのキーのインスタンスが、同じ局所のイベントで同時に動く遷移である。
   大局のイベントは、キーの列 ks と局所の値 vo の入れ子の組をフィールドの値にもつ。 *)
theorem sync_fires:
  assumes ds: "ds \<noteq> []" "set ds \<subseteq> set dicts"
    and dom: "dom r = set (state_vars sts par)" "dom r' = set (state_vars sts par)"
    and T: "\<And>d. d \<in> set ds \<Longrightarrow> typed d r \<and> typed d r'"
    and ch: "\<And>w. carries (ir_channels N) c w \<longleftrightarrow> (\<exists>ks vo. length ks = length ds \<and> (\<forall>i < length ds. ks ! i \<in> keys (ds ! i) \<and> fits_name (ds ! i) c vo) \<and> w = sync_value ks vo)"
    and other: "\<And>d a ys h. d \<in> set ds \<Longrightarrow> (a, ys, h) \<in> set (CC d) \<Longrightarrow> set (KK d ys (Some c)) \<subseteq> {y. \<exists>d'. (d', y) \<in> set ys \<and> d' \<in> set ds}"
  shows "(\<exists>gs ds' e. length gs = length ds \<and> (\<forall>i < length ds. gs ! i \<in> set (gens_of (ds ! i)) \<and> pattern_name (g_pattern (gs ! i)) = Some c) \<and>
      lift_synced_edges (c, ds) gs = Some (ds', e) \<and> fires N (keep_vars_except_dicts sts (ds', e)) (q, r) b (q', r')) \<longleftrightarrow>
    q = par \<and> q' = par \<and> (\<exists>ks vo. length ks = length ds \<and> b = Visible (c, Some (sync_value ks vo)) \<and>
      (\<forall>i < length ds. dict_step (ds ! i) (zip ds ks) r (ks ! i) (Visible (c, vo)) r') \<and> (\<forall>v. v \<notin> set ds \<longrightarrow> r' v = r v))"
    (is "?L \<longleftrightarrow> ?R")
proof -
  let ?n = "length ds"
  have di: "ds ! i \<in> set dicts" "ds ! i \<in> set ds" if "i < ?n" for i using ds(2) that by auto
  have fin: "fires N (keep_vars_except_dicts sts (ds, e)) (q, r) b (q', r') \<longleftrightarrow> q = par \<and> q' = par \<and> (\<exists>w. carries (ir_channels N) c w \<and> b = Visible (c, Some w) \<and>
      guard_holds (e_guard e) [k0 \<mapsto> w] r \<and> denotes_post (e_post e) [k0 \<mapsto> w] r r' \<and> (\<forall>v. v \<notin> set ds \<longrightarrow> r' v = r v))"
    if e: "e_src e = par" "e_dst e = par" "e_pattern e = Recv c k0" for e k0
  proof -
    have f: "e_src (keep_vars_except_dicts sts (ds, e)) = par" "e_dst (keep_vars_except_dicts sts (ds, e)) = par" "e_pattern (keep_vars_except_dicts sts (ds, e)) = Recv c k0" "e_guard (keep_vars_except_dicts sts (ds, e)) = e_guard e"
      unfolding keep_vars_except_dicts_def Let_def by (simp_all add: e)
    have po: "denotes_post (e_post (keep_vars_except_dicts sts (ds, e))) m r r' \<longleftrightarrow> denotes_post (e_post e) m r r' \<and> (\<forall>v. v \<notin> set ds \<longrightarrow> r' v = r v)" for m
    proof -
      have "(\<forall>v \<in> dom r - set ds. r' v = r v) \<longleftrightarrow> (\<forall>v. v \<notin> set ds \<longrightarrow> r' v = r v)" using dom by (metis DiffE DiffI domIff)
      thus ?thesis using keep_vars_except_dicts_post[of sts e r r' ds m] dom unfolding e by simp
    qed
    show ?thesis unfolding fires_def fst_conv snd_conv f po recv_events carries_def by blast
  qed
  show ?thesis
  proof
    assume ?L
    then obtain gs ds' e where len: "length gs = ?n" and g: "\<forall>i < ?n. gs ! i \<in> set (gens_of (ds ! i)) \<and> pattern_name (g_pattern (gs ! i)) = Some c"
      and C: "lift_synced_edges (c, ds) gs = Some (ds', e)" and F: "fires N (keep_vars_except_dicts sts (ds', e)) (q, r) b (q', r')" by blast
    note se = combined_ends[OF ds len g C]
    from F se fin[of e "g_id_param (hd gs)"] obtain w where w: "q = par" "q' = par" "carries (ir_channels N) c w" "b = Visible (c, Some w)"
      "guard_holds (e_guard e) [g_id_param (hd gs) \<mapsto> w] r" "denotes_post (e_post e) [g_id_param (hd gs) \<mapsto> w] r r'" "\<forall>v. v \<notin> set ds \<longrightarrow> r' v = r v" by auto
    from w(3)[unfolded ch] obtain ks vo where k: "length ks = ?n" "\<And>i. i < ?n \<Longrightarrow> ks ! i \<in> keys (ds ! i) \<and> fits_name (ds ! i) c vo" "w = sync_value ks vo" by blast
    have "\<forall>i. \<exists>vs PRE \<rho>. i < ?n \<longrightarrow> g_dict (gs ! i) = ds ! i \<and> pattern_scoped vs (g_pattern (gs ! i)) \<and> g_pattern (gs ! i) \<in> set (local_patterns (LL (ds ! i))) \<and>
      (\<forall>k. PRE k \<longrightarrow> holds_inst (the (r (ds ! i))) k (\<rho> k) (set vs)) \<and>
      (\<forall>os \<kappa> \<sigma> m k. (\<forall>a b. denotes \<kappa> m a b = k) \<longrightarrow> guard_holds (e_guard (g_make_edge (gs ! i) os \<kappa> \<sigma> [])) m r \<longrightarrow> PRE k) \<and>
      (\<forall>os \<kappa> \<sigma> m k vo. knows_all (CC (ds ! i)) (\<lambda>ys. KK (ds ! i) ys (Some c)) (zip ds ks) os m r \<longrightarrow> reads (ds ! i) \<kappa> \<sigma> (g_pattern (gs ! i)) m k vo \<longrightarrow> fits (l_channels (LL (ds ! i))) (g_pattern (gs ! i)) vo \<longrightarrow> sent (g_pattern (gs ! i)) (\<rho> k) vo \<longrightarrow> PRE k \<longrightarrow> k \<in> keys (ds ! i) \<longrightarrow>
       guard_holds (e_guard (g_make_edge (gs ! i) os \<kappa> \<sigma> [])) m r \<longrightarrow> denotes_post (e_post (g_make_edge (gs ! i) os \<kappa> \<sigma> [])) m r r' \<longrightarrow> dict_step (ds ! i) (zip ds ks) r k (Visible (c, vo)) r')"
      (is "\<forall>i. \<exists>vs PRE \<rho>. i < ?n \<longrightarrow> ?A i vs PRE \<rho>")
    proof
      fix i show "\<exists>vs PRE \<rho>. i < ?n \<longrightarrow> ?A i vs PRE \<rho>"
      proof (cases "i < ?n")
        case True
        from T[OF di(2)[OF True]] have t: "typed (ds ! i) r" "typed (ds ! i) r'" by blast+
        from g True have h: "gs ! i \<in> set (gens_of (ds ! i))" "pattern_name (g_pattern (gs ! i)) = Some c" by blast+
        from edge_facts[OF di(1)[OF True] t h, of "zip ds ks"] obtain vs PRE \<rho> where "?A i vs PRE \<rho>" by (elim exE) (rule that)
        thus ?thesis by (intro exI impI)
      qed simp
    qed
    then obtain vs PRE \<rho> where A: "\<And>i. i < ?n \<Longrightarrow> ?A i (vs i) (PRE i) (\<rho> i)" unfolding choice_iff by blast
    have name: "pattern_name (g_pattern (gs ! i)) = Some c" if "i < length gs" for i using g that len by simp
    have fit: "fits (l_channels (LL (ds ! i))) (g_pattern (gs ! i)) vo" if "i < length gs" for i
      using k(2)[of i] A[of i] name[OF that] that len unfolding fits_name_def by simp
    have lk: "length ks = length gs" using k(1) len by simp
    have pre: "PRE i (ks ! i)" if i: "i < length gs" for i
      using lift_synced_edges_guards[OF C lk name fit w(5)[unfolded k(3)] i] A[of i] i len unfolding edge_at_def by auto
    let ?agreed = "\<forall>i < length gs. sent (g_pattern (gs ! i)) (\<rho> i (ks ! i)) vo"
    have ne: "gs \<noteq> []" using ds(1) len by auto
    have ps: "pattern_scoped (vs i) (g_pattern (gs ! i))" if "i < length gs" for i using A[of i] that len by simp
    have hi: "holds_inst (the (r (g_dict (gs ! i)))) (ks ! i) (\<rho> i (ks ! i)) (set (vs i))" if "i < length gs" for i using A[of i] pre[OF that] that len by simp
    from lift_synced_edges_correct[OF C ne lk name fit ps hi] obtain m' where
      R: "?agreed \<longrightarrow> (\<forall>i < length gs. reads (g_dict (gs ! i)) (key_at gs i) (recv_at gs i) (g_pattern (gs ! i)) (m' i) (ks ! i) vo \<and> (\<forall>j < length gs. \<forall>a b. denotes (key_at gs j) (m' i) a b = ks ! j))"
      and G: "guard_holds (e_guard e) [g_id_param (hd gs) \<mapsto> sync_value ks vo] r \<longleftrightarrow> ?agreed \<and> (\<forall>i < length gs. guard_holds (e_guard (edge_at gs i)) (m' i) r)"
      and O: "?agreed \<longrightarrow> (\<forall>r'. denotes_post (e_post e) [g_id_param (hd gs) \<mapsto> sync_value ks vo] r r' \<longleftrightarrow> (\<forall>i < length gs. denotes_post (e_post (edge_at gs i)) (m' i) r r'))" by blast
    have gd: "map g_dict gs = ds" using se C lift_synced_edges_shape by blast
    have ag: ?agreed using G w(5) unfolding k(3) by blast
    have "dict_step (ds ! i) (zip ds ks) r (ks ! i) (Visible (c, vo)) r'" if i: "i < ?n" for i
    proof -
      have i': "i < length gs" using i len by simp
      have "reads (ds ! i) (key_at gs i) (recv_at gs i) (g_pattern (gs ! i)) (m' i) (ks ! i) vo" 
      proof -
        have d: "g_dict (gs ! i) = ds ! i" using A[OF i] by blast
        show ?thesis using R ag i' unfolding d[symmetric] by blast
      qed
      moreover have "knows_all (CC (ds ! i)) (\<lambda>ys. KK (ds ! i) ys (Some c)) (zip ds ks) (keys_at gs) (m' i) r"
        by (rule knows_all_at[OF gd lk _ other[OF di(2)[OF i]]]) (use R ag i' in blast)
      moreover have "guard_holds (e_guard (g_make_edge (gs ! i) (keys_at gs) (key_at gs i) (recv_at gs i) [])) (m' i) r" using G w(5) i' unfolding k(3) edge_at_def by blast
      moreover have "denotes_post (e_post (g_make_edge (gs ! i) (keys_at gs) (key_at gs i) (recv_at gs i) [])) (m' i) r r'" using O ag w(6) i' unfolding k(3) edge_at_def by blast
      ultimately show ?thesis using A[OF i] fit[OF i'] ag i' pre[OF i'] k(2)[OF i] by blast
    qed
    thus ?R using w(1,2,4,7) k(1,3) by blast
  next
    assume ?R
    then obtain ks vo where q: "q = par" "q' = par" and k: "length ks = ?n" "b = Visible (c, Some (sync_value ks vo))"
      and s: "\<And>i. i < ?n \<Longrightarrow> dict_step (ds ! i) (zip ds ks) r (ks ! i) (Visible (c, vo)) r'" and fr: "\<forall>v. v \<notin> set ds \<longrightarrow> r' v = r v" by blast
    have "\<forall>i. \<exists>g vs \<rho>. i < ?n \<longrightarrow> g \<in> set (gens_of (ds ! i)) \<and> pattern_name (g_pattern g) = Some c \<and> g_dict g = ds ! i \<and> pattern_scoped vs (g_pattern g) \<and> g_pattern g \<in> set (local_patterns (LL (ds ! i))) \<and>
     fits (l_channels (LL (ds ! i))) (g_pattern g) vo \<and> sent (g_pattern g) \<rho> vo \<and> holds_inst (the (r (ds ! i))) (ks ! i) \<rho> (set vs) \<and>
     (\<forall>os \<kappa> \<sigma> m. knows_all (CC (ds ! i)) (\<lambda>ys. KK (ds ! i) ys (Some c)) (zip ds ks) os m r \<longrightarrow> reads (ds ! i) \<kappa> \<sigma> (g_pattern g) m (ks ! i) vo \<longrightarrow> guard_holds (e_guard (g_make_edge g os \<kappa> \<sigma> [])) m r \<and> denotes_post (e_post (g_make_edge g os \<kappa> \<sigma> [])) m r r')"
      (is "\<forall>i. \<exists>g vs \<rho>. i < ?n \<longrightarrow> ?B i g vs \<rho>")
    proof
      fix i show "\<exists>g vs \<rho>. i < ?n \<longrightarrow> ?B i g vs \<rho>"
      proof (cases "i < ?n")
        case True
        from T[OF di(2)[OF True]] have t: "typed (ds ! i) r" "typed (ds ! i) r'" by blast+
        from step_edge[OF di(1)[OF True] t s[OF True]] obtain g vs \<rho> where "?B i g vs \<rho>" by (elim conjE bexE exE) (rule that, intro conjI)
        thus ?thesis by (intro exI impI)
      qed simp
    qed
    then obtain g vs \<rho> where B: "\<And>i. i < ?n \<Longrightarrow> ?B i (g i) (vs i) (\<rho> i)" unfolding choice_iff by blast
    define gs where "gs = map g [0..<?n]"
    have len: "length gs = ?n" and nth: "\<And>i. i < ?n \<Longrightarrow> gs ! i = g i" by (simp_all add: gs_def)
    have ne: "gs \<noteq> []" using ds(1) len by auto
    have lk: "length ks = length gs" using k(1) len by simp
    have B': "?B i (gs ! i) (vs i) (\<rho> i)" if "i < length gs" for i using B[of i] that nth[of i] len by simp
    have name: "pattern_name (g_pattern (gs ! i)) = Some c" and fit: "fits (l_channels (LL (ds ! i))) (g_pattern (gs ! i)) vo" and ps: "pattern_scoped (vs i) (g_pattern (gs ! i))"
      and hi: "holds_inst (the (r (g_dict (gs ! i)))) (ks ! i) (\<rho> i) (set (vs i))" and st: "sent (g_pattern (gs ! i)) (\<rho> i) vo" if "i < length gs" for i using B'[OF that] by simp_all
    from lift_synced_edges_some[OF ne name fit, of ds] obtain ds' e where C: "lift_synced_edges (c, ds) gs = Some (ds', e)" by blast
    have g: "\<forall>i < ?n. gs ! i \<in> set (gens_of (ds ! i)) \<and> pattern_name (g_pattern (gs ! i)) = Some c" using B' len by simp
    note se = combined_ends[OF ds len g C]
    from lift_synced_edges_correct[OF C ne lk name fit ps hi] obtain m' where
      R: "\<forall>i < length gs. reads (g_dict (gs ! i)) (key_at gs i) (recv_at gs i) (g_pattern (gs ! i)) (m' i) (ks ! i) vo \<and> (\<forall>j < length gs. \<forall>a b. denotes (key_at gs j) (m' i) a b = ks ! j)"
      and G: "guard_holds (e_guard e) [g_id_param (hd gs) \<mapsto> sync_value ks vo] r \<longleftrightarrow> (\<forall>i < length gs. guard_holds (e_guard (edge_at gs i)) (m' i) r)"
      and O: "denotes_post (e_post e) [g_id_param (hd gs) \<mapsto> sync_value ks vo] r r' \<longleftrightarrow> (\<forall>i < length gs. denotes_post (e_post (edge_at gs i)) (m' i) r r')" using st by blast
    have gd: "map g_dict gs = ds" using se C lift_synced_edges_shape by blast
    have go: "guard_holds (e_guard (edge_at gs i)) (m' i) r \<and> denotes_post (e_post (edge_at gs i)) (m' i) r r'" if i: "i < length gs" for i
    proof -
      have d: "g_dict (gs ! i) = ds ! i" using B'[OF i] by blast
      have "reads (ds ! i) (key_at gs i) (recv_at gs i) (g_pattern (gs ! i)) (m' i) (ks ! i) vo" using R i unfolding d[symmetric] by blast
      moreover have "knows_all (CC (ds ! i)) (\<lambda>ys. KK (ds ! i) ys (Some c)) (zip ds ks) (keys_at gs) (m' i) r"
        by (rule knows_all_at[OF gd lk _ other[OF di(2)]]) (use R i len in auto)
      ultimately show ?thesis using B'[OF i] unfolding edge_at_def by blast
    qed
    have kk: "ks ! i \<in> keys (ds ! i)" if i: "i < ?n" for i using step_edge[OF di(1)[OF i] _ _ s[OF i]] T[OF di(2)[OF i]] by blast
    have fn: "fits_name (ds ! i) c vo" if i: "i < ?n" for i using fits_same[OF di(1)[OF i]] B[OF i] by blast
    have "carries (ir_channels N) c (sync_value ks vo)" unfolding ch using k(1) kk fn by blast
    hence "fires N (keep_vars_except_dicts sts (ds, e)) (q, r) b (q', r')" using fin[of e "g_id_param (hd gs)"] se q k(2) fr G O go by blast
    thus ?L using len g C se by blast
  qed
qed

end

section \<open>sync をもつ図の promote_all の結果\<close>

lemma head_const:
  assumes "\<And>u. u \<in> set l \<Longrightarrow> u = t" "t \<in> set l"
  shows "(case l of a # as \<Rightarrow> a | [] \<Rightarrow> z) = t"
proof -
  from assms(2) obtain a as where l: "l = a # as" by (cases l) auto
  have "a = t" by (rule assms(1)) (simp add: l)
  thus ?thesis unfolding l by simp
qed

lemma set_concat_map: "set (concat (map f xs)) = (\<Union>x \<in> set xs. set (f x))"
  by simp

lemma ex_split: "(\<And>x y z. J x y z \<Longrightarrow> B x z \<or> A x z) \<Longrightarrow>
    (\<exists>x y z. J x y z \<and> E x y z \<and> A x z) \<or> (\<exists>x y z. J x y z \<and> E x y z \<and> B x z) \<longleftrightarrow> (\<exists>x y z. J x y z \<and> E x y z)"
  by blast

lemma concat_if: "x \<in> set (concat (concat (map (\<lambda>g. if A g then [F g] else []) gs))) \<longleftrightarrow> (\<exists>g \<in> set gs. A g \<and> x \<in> set (F g))"
  by (induction gs) auto

lemma all_const: "0 < n \<Longrightarrow> (\<And>i. i < n \<Longrightarrow> F i \<longleftrightarrow> C) \<Longrightarrow> (\<forall>i < n. A i \<and> F i) \<longleftrightarrow> (\<forall>i < n. A i) \<and> C" for n :: nat and C :: bool
  by blast

context ist_builtin begin

(* 入れ子の組の型の値は、キーの列と局所の値の組である。 *)
lemma nested_some: "w \<in> denotes_type (foldr TyTuple ts t) \<longleftrightarrow>
    (\<exists>ks v. length ks = length ts \<and> (\<forall>i < length ts. ks ! i \<in> denotes_type (ts ! i)) \<and> v \<in> denotes_type t \<and> w = sync_value ks (Some v))"
proof (induction ts arbitrary: w)
  case (Cons a ts)
  have s: "sync_value (k # ks) (Some v) = pair k (sync_value ks (Some v))" for k ks v by (cases ks) (simp_all add: global_value_def)
  show ?case (is "?L \<longleftrightarrow> ?R")
  proof
    assume ?L
    then obtain k u where k: "w = pair k u" "k \<in> denotes_type a" "u \<in> denotes_type (foldr TyTuple ts t)" by (auto simp: tuple_type)
    from k(3)[unfolded Cons] obtain ks v where "length ks = length ts" "\<forall>i < length ts. ks ! i \<in> denotes_type (ts ! i)" "v \<in> denotes_type t" "u = sync_value ks (Some v)" by blast
    thus ?R using k by (intro exI[of _ "k # ks"] exI[of _ v]) (auto simp: s nth_Cons split: nat.split)
  next
    assume ?R
    then obtain ks v where k: "length ks = length (a # ts)" "\<forall>i < length (a # ts). ks ! i \<in> denotes_type ((a # ts) ! i)" "v \<in> denotes_type t" "w = sync_value ks (Some v)" by blast
    then obtain k ks' where e: "ks = k # ks'" by (cases ks) auto
    have "sync_value ks' (Some v) \<in> denotes_type (foldr TyTuple ts t)" unfolding Cons using k(1,2,3) unfolding e by (intro exI[of _ ks'] exI[of _ v]) fastforce
    moreover have "k \<in> denotes_type a" using k(2) unfolding e by fastforce
    ultimately show ?L unfolding k(4) e s by (auto simp: tuple_type)
  qed
qed simp

lemma nested_none: "ts \<noteq> [] \<Longrightarrow> w \<in> denotes_type (foldr TyTuple (butlast ts) (last ts)) \<longleftrightarrow>
    (\<exists>ks. length ks = length ts \<and> (\<forall>i < length ts. ks ! i \<in> denotes_type (ts ! i)) \<and> w = sync_value ks None)"
proof (induction ts arbitrary: w)
  case (Cons a ts)
  show ?case
  proof (cases "ts = []")
    case True thus ?thesis by (auto simp: length_Suc_conv global_value_def)
  next
    case False
    have s: "sync_value (k # ks) None = pair k (sync_value ks None)" if "length ks = length ts" for k ks using that False by (cases ks) simp_all
    show ?thesis (is "?L \<longleftrightarrow> ?R")
    proof
      assume ?L
      then obtain k u where k: "w = pair k u" "k \<in> denotes_type a" "u \<in> denotes_type (foldr TyTuple (butlast ts) (last ts))" using False by (auto simp: tuple_type)
      from k(3)[unfolded Cons.IH[OF False]] obtain ks where h: "length ks = length ts" "\<forall>i < length ts. ks ! i \<in> denotes_type (ts ! i)" "u = sync_value ks None" by blast
      thus ?R using k by (intro exI[of _ "k # ks"]) (auto simp: s[OF h(1)] nth_Cons split: nat.split)
    next
      assume ?R
      then obtain ks where k: "length ks = length (a # ts)" "\<forall>i < length (a # ts). ks ! i \<in> denotes_type ((a # ts) ! i)" "w = sync_value ks None" by blast
      then obtain k ks' where e: "ks = k # ks'" by (cases ks) auto
      have l: "length ks' = length ts" using k(1) unfolding e by simp
      have "sync_value ks' None \<in> denotes_type (foldr TyTuple (butlast ts) (last ts))" unfolding Cons.IH[OF False] using k(2) l unfolding e by (intro exI[of _ ks']) fastforce
      moreover have "k \<in> denotes_type a" using k(2) unfolding e by fastforce
      ultimately show ?L unfolding k(3) e s[OF l] using False by (auto simp: tuple_type)
    qed
  qed
qed simp

end

(* 辞書 d の、名前が n のイベントの constrain が読める、ほかの辞書の ID の引数名：xs のうち、そのイベントを d と同期する辞書のもの。 *)
definition sync_keys :: "sync list \<Rightarrow> (dict_name \<times> string) list \<Rightarrow> dict_name \<Rightarrow> chan_name option \<Rightarrow> string list" where
  "sync_keys ss xs d n = [y. (d', y) \<leftarrow> xs, \<exists>(c, ds) \<in> set ss. n = Some c \<and> d \<in> set ds \<and> d' \<in> set ds]"

(* 対象の図 M と、その promote_all の結果 N、M の親の状態の1つ par。par の中で動く辞書の列は dicts であり、辞書 d は、par の中の状態 J d の promote_all の P d が動かす。
   M は、ほかの親の状態をいくつもってもよく、同じ辞書をほかの親の状態で動かしてもよい。辞書の局所の図は、入れ子の promote をもたない。
   親の状態のそれぞれについての性質は、par をその状態として得る。 *)
locale ist_syncs = ist_dicts denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post
    denotes is_true pair state_value member_value lookup P LL Q I "map fst (st_vars st0)"
    "dict_constrains (ir_promotes M)" "\<lambda>d ys. sync_keys (ir_syncs M) ys d" J par dicts
  for denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of denotes_post
    and denotes is_true pair state_value member_value lookup and P LL Q I st0 J par dicts and M :: ir +
  fixes N :: ir
  assumes ok: "promote_all M = Ok N"
    and blocks: "{(i, p) \<in> set (ir_promotes M). p_parent p = par} = (\<lambda>d. (J d, P d)) ` set dicts"
    and locals: "\<And>d. d \<in> set dicts \<Longrightarrow> dict_local_ir (ir_promotes M) d = Some (LL d)"
      "\<And>i p L. (i, p) \<in> set (ir_promotes M) \<Longrightarrow> p_ir p = Some L \<Longrightarrow> l_promotes L = [] \<and> l_syncs L = []"
    and ids: "distinct (map fst (ir_states M))" "(par, st0) \<in> set (ir_states M)" "par \<notin> fst ` set (ir_promotes M)"
    and vars0: "distinct (map fst (st_vars st0))"
      "\<And>d. d \<in> set dicts \<Longrightarrow> (d, TyDict (p_id_type (P d)) (TyTuple (Q d) (I d))) \<in> set (st_vars st0)"
    and hand: "receives_declared M"
begin

abbreviation "sts \<equiv> ir_states M"
abbreviation "syncs \<equiv> ir_syncs M"
abbreviation "ps \<equiv> ir_promotes M"
abbreviation "CC \<equiv> dict_constrains ps"
abbreviation "KK \<equiv> \<lambda>d ys. sync_keys syncs ys d"

(* M のすべての親の状態の辞書と、そのうちの辞書 d の、すべての親の状態での持ち上げる前の辺。 *)
abbreviation "all_dicts \<equiv> remdups (map (p_dict \<circ> snd) ps)"
abbreviation "raw d \<equiv> concat [liftable_edges i p (dict_constrains ps d) L. (i, p) \<leftarrow> ps, p_dict p = d, L \<leftarrow> (case dict_local_ir ps d of Some L \<Rightarrow> [L] | None \<Rightarrow> [])]"
abbreviation "gens_all \<equiv> map (\<lambda>d. (d, raw d)) all_dicts"

(* 辞書 d の、名前が c のイベントパターンを、sync が選ぶ。 *)
definition synced :: "dict_name \<Rightarrow> chan_name \<Rightarrow> bool" where
  "synced d c \<longleftrightarrow> (\<exists>(c', ds) \<in> set syncs. c' = c \<and> d \<in> set ds)"

abbreviation "free d \<equiv> (\<lambda>c. \<not> synced d c)"

lemma block: "d \<in> set dicts \<Longrightarrow> (J d, P d) \<in> set ps"
  using blocks by blast

lemma result:
  "ir_states N = filter (\<lambda>(i, s). i \<notin> fst ` set ps) sts" "ir_start N = ir_start M" "ir_ends N = ir_ends M"
  "\<exists>es. ir_edges N = ir_edges M @ map (avoid_recv_var_capture sts) (map (keep_vars_except_dicts sts) es) \<and>
     set es = {([g_dict g], lift_unsynced_edge g) |d g. d \<in> set all_dicts \<and> g \<in> set (raw d) \<and> apart (free d) (g_pattern g)} \<union> (\<Union>s \<in> set syncs. set (lift_all_synced_edges gens_all s))"
  "\<exists>CH. ir_channels N = merge_channels (ir_channels M) CH \<and> common_channels_have_same_type (ir_channels M) CH \<and> (\<forall>(c, t) \<in> set CH. \<forall>(c', t') \<in> set CH. c = c' \<longrightarrow> t = t') \<and>
        (\<forall>d \<in> set dicts. \<forall>ev \<in> set (local_patterns (LL d)). apart (free d) ev \<longrightarrow> set (lift_channel d (p_id_type (P d)) (l_channels (LL d)) ev) \<subseteq> set CH) \<and> sync_channel ps ` set syncs \<subseteq> set CH"
  "sync_error ps syncs = None"
  "d \<in> set dicts \<Longrightarrow> dict_key_ty ps d = p_id_type (P d)"
proof -
  let ?in = "map (\<lambda>(i, p). (i, p, map_option Ok (p_ir p)))"
  have wm: "promote_with_local_ir p (case map_option Ok (p_ir p) of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None) = p" for p by (cases p) (simp add: promote_with_local_ir_def split: option.split)
  have fl: "map_option promote_all_local (p_ir p) = map_option Ok (p_ir p)" if "(i, p) \<in> set ps" for i p
    using locals(2)[OF that] promote_all_local_flat by (cases "p_ir p") simp_all
  have inner: "map (\<lambda>(i, p). (i, p, map_option promote_all_local (p_ir p))) ps = ?in ps" using fl by auto
  have errs: "[e. (i, p, Some (Err e)) \<leftarrow> ?in xs] = []" for xs :: "(state_id \<times> promote) list" by (induction xs) (auto split: option.split)
  have again: "map (\<lambda>(i, p, r). (i, promote_with_local_ir p (case r of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None))) (?in ps) = ps" by (rule map_idI[THEN trans[rotated]]) (use wm in auto)
  from ok obtain sts' chs es where core: "promote sts (ir_channels M) (original_fieldless_names M) ps syncs = Ok (sts', chs, es)"
    and N: "N = M\<lparr>ir_states := sts', ir_channels := chs, ir_edges := ir_edges M @ es, ir_promotes := [], ir_syncs := []\<rparr>"
    unfolding promote_all_def Let_def inner errs again by (auto split: result.splits)
  let ?s = "\<lambda>d c. \<exists>(c', ds) \<in> set syncs. c' = c \<and> d \<in> set ds"
  let ?CH = "concat (map (\<lambda>d. dict_unsynced_channels ps (?s d) d) all_dicts) @ map (sync_channel ps) syncs"
  let ?plain = "\<lambda>gens :: (dict_name \<times> liftable_edge list) list. [([g_dict g], lift_unsynced_edge g). (d, gs) \<leftarrow> gens, g \<leftarrow> gs, case pattern_name (g_pattern g) of Some c \<Rightarrow> \<not> ?s d c | None \<Rightarrow> True]"
  have f: "sync_error ps syncs = None \<and> sts' = filter (\<lambda>(i, s). i \<notin> fst ` set ps) sts \<and> chs = merge_channels (ir_channels M) (remdups ?CH) \<and>
      es = map (avoid_recv_var_capture sts) (map (keep_vars_except_dicts sts) (?plain gens_all @ concat (map (lift_all_synced_edges gens_all) syncs))) \<and>
      common_channels_have_same_type (ir_channels M) ?CH \<and> (\<forall>(c, t) \<in> set ?CH. \<forall>(c', t') \<in> set ?CH. c = c' \<longrightarrow> t = t')"
    using core[unfolded promote_def Let_def] by (simp split: if_split_asm option.splits)
  have "\<not> list_ex (\<lambda>(i, p). list_ex (\<lambda>(j, q). p_dict q = p_dict p \<and> p_id_type q \<noteq> p_id_type p) ps) ps"
    using core[unfolded promote_def Let_def] by (simp split: if_split_asm)
  hence kt: "p_id_type q = p_id_type p" if "(i, p) \<in> set ps" "(j, q) \<in> set ps" "p_dict q = p_dict p" for i j p q using that unfolding list_ex_iff by blast
  show K: "dict_key_ty ps d = p_id_type (P d)" if d: "d \<in> set dicts" for d
  proof -
    let ?l = "[p_id_type p. (i, p) \<leftarrow> ps, p_dict p = d]"
    have p: "p_dict (P d) = d" using places[OF d] by blast
    have "t = p_id_type (P d)" if "t \<in> set ?l" for t using that kt[OF block[OF d]] p by (auto split: if_splits)
    moreover have "p_id_type (P d) \<in> set ?l" using block[OF d] p by force
    ultimately show ?thesis unfolding dict_key_ty_def by (rule head_const)
  qed
  show "ir_states N = filter (\<lambda>(i, s). i \<notin> fst ` set ps) sts" "ir_start N = ir_start M" "ir_ends N = ir_ends M" "sync_error ps syncs = None"
    using f unfolding N by simp_all
  have pl: "set (?plain gens_all) = {([g_dict g], lift_unsynced_edge g) |d g. d \<in> set all_dicts \<and> g \<in> set (raw d) \<and> apart (free d) (g_pattern g)}"
  proof -
    have "set (?plain (map (\<lambda>d. (d, R d)) ds)) = {([g_dict g], lift_unsynced_edge g) |d g. d \<in> set ds \<and> g \<in> set (R d) \<and> apart (free d) (g_pattern g)}" for ds and R :: "dict_name \<Rightarrow> liftable_edge list"
      unfolding apart_def synced_def by (auto split: if_splits)
    thus ?thesis .
  qed
  show "\<exists>es. ir_edges N = ir_edges M @ map (avoid_recv_var_capture sts) (map (keep_vars_except_dicts sts) es) \<and>
     set es = {([g_dict g], lift_unsynced_edge g) |d g. d \<in> set all_dicts \<and> g \<in> set (raw d) \<and> apart (free d) (g_pattern g)} \<union> (\<Union>s \<in> set syncs. set (lift_all_synced_edges gens_all s))"
    by (rule exI[of _ "?plain gens_all @ concat (map (lift_all_synced_edges gens_all) syncs)"], rule conjI, use f in \<open>simp add: N\<close>, unfold set_append, rule arg_cong2[where f = "(\<union>)", OF pl set_concat_map])
  have ch: "set (lift_channel d (p_id_type (P d)) (l_channels (LL d)) ev) \<subseteq> set ?CH" if d: "d \<in> set dicts" and ev: "ev \<in> set (local_patterns (LL d))" "apart (free d) ev" for d ev
  proof -
    have "set (lift_channel d (p_id_type (P d)) (l_channels (LL d)) ev) \<subseteq> set (dict_unsynced_channels ps (?s d) d)"
      using ev unfolding dict_unsynced_channels_def locals(1)[OF d] K[OF d] apart_def synced_def by (auto split: if_splits)
    moreover have "d \<in> set all_dicts" using block[OF d] places[OF d] by force
    ultimately show ?thesis by fastforce
  qed
  show "\<exists>CH. ir_channels N = merge_channels (ir_channels M) CH \<and> common_channels_have_same_type (ir_channels M) CH \<and> (\<forall>(c, t) \<in> set CH. \<forall>(c', t') \<in> set CH. c = c' \<longrightarrow> t = t') \<and>
        (\<forall>d \<in> set dicts. \<forall>ev \<in> set (local_patterns (LL d)). apart (free d) ev \<longrightarrow> set (lift_channel d (p_id_type (P d)) (l_channels (LL d)) ev) \<subseteq> set CH) \<and> sync_channel ps ` set syncs \<subseteq> set CH"
    using f ch unfolding N by (intro exI[of _ "remdups ?CH"]) (simp add: common_channels_have_same_type_def)
qed

lemmas dict_facts = locals(1) result(7)

(* 持ち上げる前の辺は、それを作った promote の親の状態の中の辺である。 *)
lemma raw_gens: "g \<in> set (raw d) \<longleftrightarrow> (\<exists>i p L. (i, p) \<in> set ps \<and> p_dict p = d \<and> dict_local_ir ps d = Some L \<and> g \<in> set (liftable_edges i p (dict_constrains ps d) L))"
  by (cases "dict_local_ir ps d") (auto split: if_splits)

lemma lift_ends: "g \<in> set (liftable_edges j p cs L) \<Longrightarrow> g_parent g = p_parent p \<and> g_dict g = p_dict p \<and> e_src (g_make_edge g os \<kappa> \<sigma> gs) = p_parent p \<and> e_dst (g_make_edge g os \<kappa> \<sigma> gs) = p_parent p"
  by (auto simp: liftable_edges_def make_liftable_edge_def Let_def)

lemma raw_ends:
  assumes "g \<in> set (raw d)"
  shows "g_dict g = d" "g_parent g \<in> p_parent ` snd ` set ps" "e_src (g_make_edge g os \<kappa> \<sigma> gs) = g_parent g" "e_src (lift_unsynced_edge g) = g_parent g"
proof -
  from assms[unfolded raw_gens] obtain i p L where g: "(i, p) \<in> set ps" "p_dict p = d" "g \<in> set (liftable_edges i p (dict_constrains ps d) L)" by blast
  note e = lift_ends[OF g(3)]
  show "g_dict g = d" "e_src (g_make_edge g os \<kappa> \<sigma> gs) = g_parent g" using e g(2) by simp_all
  show "g_parent g \<in> p_parent ` snd ` set ps" using e g(1) by force
  show "e_src (lift_unsynced_edge g) = g_parent g" using e by (simp add: lift_unsynced_edge_def Let_def split: prod.split)
qed

(* 親の状態 par の中の、持ち上げる前の辺は、par で動く辞書の promote が作る。 *)
lemma raw_here: "g \<in> set (raw d) \<and> g_parent g = par \<longleftrightarrow> d \<in> set dicts \<and> g \<in> set (gens_of d)"
proof
  assume h: "g \<in> set (raw d) \<and> g_parent g = par"
  then obtain i p L where g: "(i, p) \<in> set ps" "p_dict p = d" "dict_local_ir ps d = Some L" "g \<in> set (liftable_edges i p (dict_constrains ps d) L)" unfolding raw_gens by blast
  have "p_parent p = par" using lift_ends[OF g(4)] h by simp
  hence "(i, p) \<in> (\<lambda>d. (J d, P d)) ` set dicts" using g(1) unfolding blocks[symmetric] by blast
  then obtain e where e: "e \<in> set dicts" "i = J e" "p = P e" by blast
  hence "e = d" using places[OF e(1)] g(2) by simp
  thus "d \<in> set dicts \<and> g \<in> set (gens_of d)" using e g(3,4) locals(1) by simp
next
  assume h: "d \<in> set dicts \<and> g \<in> set (gens_of d)"
  hence "g \<in> set (raw d)" unfolding raw_gens using block locals(1) places by blast
  thus "g \<in> set (raw d) \<and> g_parent g = par" using h lift_ends places by blast
qed

(* sync の宣言は、空でなく重複のない辞書の列を、イベントの名前ごとに1つ与える。同期する辞書は、その名前のイベントパターンと、同じ型のチャネルをもつ。 *)
lemma syncs_ok:
  "distinct (map fst syncs)"
  "(c, ds) \<in> set syncs \<Longrightarrow> ds \<noteq> [] \<and> distinct ds \<and> set ds \<subseteq> set all_dicts"
  "(c, ds) \<in> set syncs \<Longrightarrow> d \<in> set ds \<Longrightarrow> d \<in> set dicts \<Longrightarrow> \<exists>ev \<in> set (local_patterns (LL d)). pattern_name ev = Some c"
  "(c, ds) \<in> set syncs \<Longrightarrow> d \<in> set ds \<Longrightarrow> d' \<in> set ds \<Longrightarrow> d \<in> set dicts \<Longrightarrow> d' \<in> set dicts \<Longrightarrow> map_of (l_channels (LL d)) c = map_of (l_channels (LL d')) c"
proof -
  have chain: "(if A then Some x else E) = None \<longleftrightarrow> \<not> A \<and> E = None" for A :: bool and x :: string and E by simp
  note e = result(6)[unfolded sync_error_def Let_def chain]
  let ?has = "\<lambda>d c. case dict_local_ir ps d of Some L \<Rightarrow> c \<in> set (concat (map (\<lambda>ev. case pattern_name ev of Some n \<Rightarrow> [n] | None \<Rightarrow> []) (local_patterns L))) | None \<Rightarrow> False"
  let ?ty = "\<lambda>d c. case dict_local_ir ps d of Some L \<Rightarrow> map_of (l_channels L) c | None \<Rightarrow> None"
  show "distinct (map fst syncs)" using e by blast
  have a: "\<not> list_ex (\<lambda>(c, ds). ds = []) syncs" "\<not> list_ex (\<lambda>(c, ds). \<not> distinct ds) syncs" "\<not> list_ex (\<lambda>(c, ds). list_ex (\<lambda>d. d \<notin> set all_dicts) ds) syncs"
    "\<not> list_ex (\<lambda>(c, ds). list_ex (\<lambda>d. \<not> ?has d c) ds) syncs" "\<not> list_ex (\<lambda>(c, ds). \<not> (\<forall>d \<in> set ds. \<forall>d' \<in> set ds. ?ty d c = ?ty d' c)) syncs"
    using e by - (elim conjE, assumption)+
  show "(c, ds) \<in> set syncs \<Longrightarrow> ds \<noteq> [] \<and> distinct ds \<and> set ds \<subseteq> set all_dicts" for c ds using a(1-3) unfolding list_ex_iff by blast
  show "\<exists>ev \<in> set (local_patterns (LL d)). pattern_name ev = Some c" if "(c, ds) \<in> set syncs" "d \<in> set ds" and d: "d \<in> set dicts"
  proof -
    have "?has d c" using a(4) that(1,2) unfolding list_ex_iff by blast
    thus ?thesis unfolding dict_facts(1)[OF d] by (auto split: option.splits)
  qed
  show "map_of (l_channels (LL d)) c = map_of (l_channels (LL d')) c" if "(c, ds) \<in> set syncs" "d \<in> set ds" "d' \<in> set ds" and d: "d \<in> set dicts" "d' \<in> set dicts"
  proof -
    have "?ty d c = ?ty d' c" using a(5) that(1-3) unfolding list_ex_iff by blast
    thus ?thesis unfolding dict_facts(1)[OF d(1)] dict_facts(1)[OF d(2)] by simp
  qed
qed

section \<open>大局の図のチャネル\<close>

(* sync が選ばないイベントパターンのチャネルの値は、キーと局所の値の組のすべてである。 *)
lemma free_channel:
  assumes d: "d \<in> set dicts" and ev: "ev \<in> set (local_patterns (LL d))" "apart (free d) ev"
  shows "carries (ir_channels N) (lift_name d ev) u \<longleftrightarrow> (\<exists>k \<in> keys d. \<exists>vo. fits (l_channels (LL d)) ev vo \<and> u = global_value k vo)"
proof -
  interpret L: ist_local denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post denotes is_true pair state_value member_value lookup
    "P d" "LL d" "Q d" "I d" "map fst (st_vars st0)" "CC d" "KK d" by (rule each[OF d])
  have p: "p_dict (P d) = d" using places[OF d] by blast
  from result(5) obtain CH where CH: "ir_channels N = merge_channels (ir_channels M) CH" "common_channels_have_same_type (ir_channels M) CH"
    "\<forall>(c, t) \<in> set CH. \<forall>(c', t') \<in> set CH. c = c' \<longrightarrow> t = t'"
    "\<forall>d \<in> set dicts. \<forall>ev \<in> set (local_patterns (LL d)). apart (free d) ev \<longrightarrow> set (lift_channel d (p_id_type (P d)) (l_channels (LL d)) ev) \<subseteq> set CH" "sync_channel ps ` set syncs \<subseteq> set CH" by blast
  have m: "(lift_name d ev, L.lifted_type ev) \<in> set CH" using CH(4) d ev L.lift_channel_type[OF ev(1), unfolded p] by fastforce
  show ?thesis by (rule L.lifted_type_values[OF ev(1), unfolded p]) (unfold CH(1), rule merged_channel[OF CH(2,3) m])
qed

lemma fits_name_type:
  assumes d: "d \<in> set dicts" and e: "\<exists>ev \<in> set (local_patterns (LL d)). pattern_name ev = Some c"
  shows "fits_name d c vo \<longleftrightarrow> (case map_of (l_channels (LL d)) c of None \<Rightarrow> vo = None | Some t \<Rightarrow> \<exists>v \<in> denotes_type t. vo = Some v)"
proof -
  interpret L: ist_local denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post denotes is_true pair state_value member_value lookup
    "P d" "LL d" "Q d" "I d" "map fst (st_vars st0)" "CC d" "KK d" by (rule each[OF d])
  have one: "fits (l_channels (LL d)) ev vo \<longleftrightarrow> (case map_of (l_channels (LL d)) c of None \<Rightarrow> vo = None | Some t \<Rightarrow> \<exists>v \<in> denotes_type t. vo = Some v)"
    if ev: "ev \<in> set (local_patterns (LL d))" "pattern_name ev = Some c" for ev
  proof -
    have i: "inner_pattern ev = ev" using ev(2) by (cases ev) simp_all
    have c: "pattern_field ev \<noteq> None \<longleftrightarrow> c \<in> fst ` set (l_channels (LL d))" using L.channels(2)[OF ev(1), of c] ev(2) unfolding i by blast
    show ?thesis
    proof (cases "map_of (l_channels (LL d)) c")
      case None
      hence "pattern_field ev = None" using c by (simp add: map_of_eq_None_iff)
      thus ?thesis unfolding fits_def i None by simp
    next
      case (Some t)
      hence m: "(c, t) \<in> set (l_channels (LL d))" by (rule map_of_SomeD)
      hence "pattern_field ev \<noteq> None" using c by force
      moreover have "carries (l_channels (LL d)) c u \<longleftrightarrow> u \<in> denotes_type t" for u
        unfolding carries_def using m L.channels(1) by (metis Some map_of_is_SomeI option.inject)
      ultimately show ?thesis unfolding fits_def i Some ev(2) by auto
    qed
  qed
  show ?thesis unfolding fits_name_def using one e by blast
qed

(* sync が組み合わせるイベントのチャネルの値は、キーの列と局所の値の、入れ子の組のすべてである。 *)
lemma synced_channel:
  assumes s: "(c, ds) \<in> set syncs" and sub: "set ds \<subseteq> set dicts"
  shows "carries (ir_channels N) c w \<longleftrightarrow> (\<exists>ks vo. length ks = length ds \<and> (\<forall>i < length ds. ks ! i \<in> keys (ds ! i) \<and> fits_name (ds ! i) c vo) \<and> w = sync_value ks vo)"
proof -
  note o = syncs_ok(2)[OF s]
  from result(5) obtain CH where CH: "ir_channels N = merge_channels (ir_channels M) CH" "common_channels_have_same_type (ir_channels M) CH"
    "\<forall>(c, t) \<in> set CH. \<forall>(c', t') \<in> set CH. c = c' \<longrightarrow> t = t'"
    "\<forall>d \<in> set dicts. \<forall>ev \<in> set (local_patterns (LL d)). apart (free d) ev \<longrightarrow> set (lift_channel d (p_id_type (P d)) (l_channels (LL d)) ev) \<subseteq> set CH" "sync_channel ps ` set syncs \<subseteq> set CH" by blast
  let ?t = "map_of (l_channels (LL (hd ds))) c" and ?ts = "map (\<lambda>d. p_id_type (P d)) ds"
  have h: "hd ds \<in> set ds" "hd ds \<in> set dicts" using o sub by auto
  have ts: "map (dict_key_ty ps) ds = ?ts" using sub dict_facts(2) by (intro map_cong refl) blast
  have T: "sync_channel ps (c, ds) = (c, case ?t of Some t \<Rightarrow> foldr TyTuple ?ts t | None \<Rightarrow> foldr TyTuple (butlast ?ts) (last ?ts))"
    unfolding sync_channel_def Let_def prod.case ts using o dict_facts(1)[OF h(2)] by (cases ds) (simp_all split: option.split)
  have m: "(c, snd (sync_channel ps (c, ds))) \<in> set CH" by (rule subsetD[OF CH(5)], rule image_eqI[OF _ s]) (simp add: T)
  have v: "carries (ir_channels N) c w \<longleftrightarrow> w \<in> denotes_type (snd (sync_channel ps (c, ds)))"
    unfolding carries_def CH(1) merged_channel[OF CH(2,3) m] by (simp only: simp_thms)
  have f: "fits_name (ds ! i) c vo \<longleftrightarrow> (case ?t of None \<Rightarrow> vo = None | Some t \<Rightarrow> \<exists>v \<in> denotes_type t. vo = Some v)" if i: "i < length ds" for i vo
  proof -
    have n: "ds ! i \<in> set ds" "ds ! i \<in> set dicts" using sub i by auto
    show ?thesis unfolding fits_name_type[OF n(2) syncs_ok(3)[OF s n]] syncs_ok(4)[OF s n(1) h(1) n(2) h(2)] ..
  qed
  have ne: "0 < length ds" using o by simp
  have g: "(\<forall>i < length ds. ks ! i \<in> keys (ds ! i) \<and> fits_name (ds ! i) c vo) \<longleftrightarrow> (\<forall>i < length ds. ks ! i \<in> keys (ds ! i)) \<and> (case ?t of None \<Rightarrow> vo = None | Some t \<Rightarrow> \<exists>v \<in> denotes_type t. vo = Some v)" for ks vo
    by (rule all_const[OF ne f])
  show ?thesis
  proof (cases ?t)
    case None
    have "(\<exists>ks vo. length ks = length ds \<and> (\<forall>i < length ds. ks ! i \<in> keys (ds ! i) \<and> fits_name (ds ! i) c vo) \<and> w = sync_value ks vo) \<longleftrightarrow>
        (\<exists>ks. length ks = length ds \<and> (\<forall>i < length ds. ks ! i \<in> keys (ds ! i)) \<and> w = sync_value ks None)" unfolding g None by simp
    moreover have "?ts \<noteq> []" using ne by simp
    ultimately show ?thesis unfolding v T None using nested_none[of ?ts w] by simp
  next
    case (Some t)
    have "(\<exists>ks vo. length ks = length ds \<and> (\<forall>i < length ds. ks ! i \<in> keys (ds ! i) \<and> fits_name (ds ! i) c vo) \<and> w = sync_value ks vo) \<longleftrightarrow>
        (\<exists>ks v. length ks = length ds \<and> (\<forall>i < length ds. ks ! i \<in> keys (ds ! i)) \<and> v \<in> denotes_type t \<and> w = sync_value ks (Some v))" unfolding g Some by auto
    thus ?thesis unfolding v T Some using nested_some[of w ?ts t] by simp
  qed
qed

section \<open>大局の図の遷移\<close>

lemma parent_vars:
  assumes "(par, r) \<in> states_of N"
  shows "dom r = set (state_vars sts par)" "d \<in> set dicts \<Longrightarrow> typed d r"
proof -
  have sv: "state_vars sts par = map fst (st_vars st0)" using ids(1,2) by (simp add: state_vars_def)
  from assms obtain st where st: "(par, st) \<in> set (ir_states N)" "dom r = fst ` set (st_vars st)"
    "\<forall>(y, t) \<in> set (st_vars st). \<exists>v \<in> denotes_type t. r y = Some v" unfolding ir_model_base.StateSpace_def by auto
  have "(par, st) \<in> set sts" using st(1) unfolding result(1) by simp
  hence e: "st = st0" using ids(1,2) by (metis map_of_is_SomeI option.inject)
  show "dom r = set (state_vars sts par)" using st(2) unfolding e sv by simp
  show "d \<in> set dicts \<Longrightarrow> typed d r" using st(3) vars0(2) unfolding e typed_def by fastforce
qed

(* sync が選ばないイベントの constrain は、ほかの辞書のキーを読まない。同期するイベントの constrain は、同期する辞書のキーだけを読む。 *)
lemma free_keys: "apart (free d) ev \<Longrightarrow> KK d ys (pattern_name ev) = []"
  unfolding sync_keys_def apart_def synced_def by (cases "pattern_name ev") (auto simp: concat_eq_Nil_conv)

lemma synced_keys: "(c, ds) \<in> set syncs \<Longrightarrow> set (KK d ys (Some c)) \<subseteq> {y. \<exists>d'. (d', y) \<in> set ys \<and> d' \<in> set ds}"
proof -
  assume c: "(c, ds) \<in> set syncs"
  have "es = ds" if "(c, es) \<in> set syncs" for es using that c syncs_ok(1) by (metis eq_key_imp_eq_value)
  thus ?thesis unfolding sync_keys_def by (auto split: if_splits)
qed

lemma own_key: "(a, ys, h) \<in> set (CC d) \<Longrightarrow> dict_keys_by_id_param ys [(d, k)] = []"
  by (rule dict_keys_by_id_param_apart) (auto simp: dict_constrains_def other_dict_id_params_def split: if_splits)

(* sync が選ばない辺の遷移は、1つの辞書の1つのキーのインスタンスの遷移である。 *)
lemma free_fires:
  assumes d: "d \<in> set dicts" and t: "(par, r) \<in> states_of N" "(par, r') \<in> states_of N"
  shows "(\<exists>g \<in> set (gens_of d). apart (free d) (g_pattern g) \<and> fires N (keep_vars_except_dicts sts ([d], lift_unsynced_edge g)) (par, r) b (par, r')) \<longleftrightarrow>
    (\<exists>k a. a \<noteq> event.Tick \<and> apart_event (free d) a \<and> b = lift_event d k a \<and> dict_step d [(d, k)] r k a r' \<and> (\<forall>v. v \<noteq> d \<longrightarrow> r' v = r v))"
proof -
  have p: "p_dict (P d) = d" "p_parent (P d) = par" using places[OF d] by blast+
  have I: "ist_dict denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post denotes is_true pair state_value member_value lookup
    (P d) (LL d) (Q d) (I d) (map fst (st_vars st0)) (CC d) (KK d) N (free d)"
    by (rule ist_dict.intro[OF each[OF d]], rule ist_dict_axioms.intro, unfold p, rule free_channel[OF d], assumption+, rule free_keys)
  interpret L: ist_dict denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post denotes is_true pair state_value member_value lookup
    "P d" "LL d" "Q d" "I d" "map fst (st_vars st0)" "CC d" "KK d" N sts "J d" "free d" by (rule I)
  from parent_vars(2)[OF t(1) d] parent_vars(2)[OF t(2) d] obtain D D' where D: "r d = Some D" "D \<in> denotes_type (TyDict (p_id_type (P d)) (TyTuple (Q d) (I d)))"
    "r' d = Some D'" "D' \<in> denotes_type (TyDict (p_id_type (P d)) (TyTuple (Q d) (I d)))" unfolding typed_def by blast
  have gd: "g_dict g = d" if "g \<in> set (gens_of d)" for g using that p by (auto simp: liftable_edges_def make_liftable_edge_def Let_def)
  have m: "L.permits [] r k = may d [(d, k)] r k" for k by (intro ext) (auto simp: L.permits_def may_def own_key dict_keys_by_id_param_nil intro!: ball_cong)
  have "(\<exists>g \<in> set (gens_of d). apart (free d) (g_pattern g) \<and> fires N (keep_vars_except_dicts sts ([d], lift_unsynced_edge g)) (par, r) b (par, r')) \<longleftrightarrow>
      (\<exists>g \<in> set (gens_of d). apart (free d) (g_pattern g) \<and> fires N (lifted sts g) (par, r) b (par, r'))"
    by (rule bex_cong[OF refl]) (simp only: lifted_def gd)
  also have "\<dots> \<longleftrightarrow> (\<exists>k a. a \<noteq> event.Tick \<and> apart_event (free d) a \<and> b = lift_event d k a \<and> dict_step d [(d, k)] r k a r' \<and> (\<forall>v. v \<noteq> d \<longrightarrow> r' v = r v))"
    using L.gens_fire[unfolded p, OF parent_vars(1)[OF t(1)] parent_vars(1)[OF t(2)] D, of par b par]
    unfolding dict_step_def D(1,3) option.sel m by (simp only: simp_thms conj_assoc)
  finally show ?thesis .
qed

lemma lift_all_synced_edges_iff:
  assumes s: "(c, ds) \<in> set syncs"
  shows "x \<in> set (lift_all_synced_edges gens_all (c, ds)) \<longleftrightarrow> (\<exists>gs. length gs = length ds \<and> (\<forall>i < length ds. gs ! i \<in> set (raw (ds ! i)) \<and> pattern_name (g_pattern (gs ! i)) = Some c) \<and>
    (\<forall>i < length ds. g_parent (gs ! i) = g_parent (hd gs)) \<and> lift_synced_edges (c, ds) gs = Some x)"
proof -
  let ?per = "map (\<lambda>d. filter (\<lambda>g. pattern_name (g_pattern g) = Some c) (case map_of gens_all d of Some gs \<Rightarrow> gs | None \<Rightarrow> [])) ds"
  have m: "map_of gens_all d = Some (raw d)" if "d \<in> set ds" for d
    using syncs_ok(2)[OF s] that unfolding map_of_map_restrict restrict_map_def by auto
  have per: "?per = map (\<lambda>d. filter (\<lambda>g. pattern_name (g_pattern g) = Some c) (raw d)) ds" by (intro map_cong refl) (simp only: m option.case)
  have ch: "gs \<in> set (product_lists ?per) \<longleftrightarrow> length gs = length ds \<and> (\<forall>i < length ds. gs ! i \<in> set (raw (ds ! i)) \<and> pattern_name (g_pattern (gs ! i)) = Some c)" for gs
    unfolding per product_lists_all2 list_all2_conv_all_nth by auto
  have src: "list_all (\<lambda>g. g_parent g = g_parent (hd gs)) gs \<longleftrightarrow> (\<forall>i < length ds. g_parent (gs ! i) = g_parent (hd gs))" if "length gs = length ds" for gs
    unfolding list_all_length that ..
  have one: "x \<in> set (case lift_synced_edges (c, ds) gs of Some r \<Rightarrow> [r] | None \<Rightarrow> []) \<longleftrightarrow> lift_synced_edges (c, ds) gs = Some x" for gs by (cases x) (auto split: option.split)
  have "x \<in> set (lift_all_synced_edges gens_all (c, ds)) \<longleftrightarrow> (\<exists>gs \<in> set (product_lists ?per). list_all (\<lambda>g. g_parent g = g_parent (hd gs)) gs \<and> x \<in> set (case lift_synced_edges (c, ds) gs of Some r \<Rightarrow> [r] | None \<Rightarrow> []))"
    unfolding lift_all_synced_edges_def Let_def prod.case by (rule concat_if)
  thus ?thesis unfolding one using ch src by blast
qed

(* sync の宣言 (c, ds) が作る辺は、1つの親の状態の中の辺である。それが par であるのは、辞書の列 ds のすべてが par で動き、par での辺を組み合わせたときである。 *)
lemma lift_all_synced_edges_src:
  assumes s: "(c, ds) \<in> set syncs" and x: "x \<in> set (lift_all_synced_edges gens_all (c, ds))"
  obtains gs where "length gs = length ds" "\<And>i. i < length ds \<Longrightarrow> gs ! i \<in> set (raw (ds ! i)) \<and> pattern_name (g_pattern (gs ! i)) = Some c \<and> g_parent (gs ! i) = e_src (snd x)"
    "lift_synced_edges (c, ds) gs = Some x" "e_src (snd x) \<in> p_parent ` snd ` set ps"
  using x unfolding lift_all_synced_edges_iff[OF s]
proof (elim exE conjE)
  fix gs assume l: "length gs = length ds" and g: "\<forall>i < length ds. gs ! i \<in> set (raw (ds ! i)) \<and> pattern_name (g_pattern (gs ! i)) = Some c"
    and h: "\<forall>i < length ds. g_parent (gs ! i) = g_parent (hd gs)" and c: "lift_synced_edges (c, ds) gs = Some x"
  obtain ds' e where xe: "x = (ds', e)" by (cases x)
  have n: "0 < length ds" "gs \<noteq> []" using syncs_ok(2)[OF s] l by auto
  have r: "gs ! 0 \<in> set (raw (ds ! 0))" using g n(1) by blast
  have "e_src e = g_parent (gs ! 0)" using lift_synced_edges_shape[OF c[unfolded xe]] n(2) raw_ends(3)[OF r] unfolding edge_at_def by metis
  hence e: "e_src (snd x) = g_parent (gs ! 0)" "g_parent (hd gs) = g_parent (gs ! 0)" using xe n(2) by (simp_all add: hd_conv_nth)
  show thesis by (rule that[OF l _ c]) (use g h e raw_ends(2)[OF r] in simp_all)
qed

lemma lift_all_synced_edges_here:
  assumes s: "(c, ds) \<in> set syncs"
  shows "x \<in> set (lift_all_synced_edges gens_all (c, ds)) \<and> e_src (snd x) = par \<longleftrightarrow> set ds \<subseteq> set dicts \<and> (\<exists>gs. length gs = length ds \<and>
    (\<forall>i < length ds. gs ! i \<in> set (gens_of (ds ! i)) \<and> pattern_name (g_pattern (gs ! i)) = Some c) \<and> lift_synced_edges (c, ds) gs = Some x)"
    (is "?L \<longleftrightarrow> ?R")
proof
  assume h: ?L
  then obtain gs where g: "length gs = length ds" "\<And>i. i < length ds \<Longrightarrow> gs ! i \<in> set (raw (ds ! i)) \<and> pattern_name (g_pattern (gs ! i)) = Some c \<and> g_parent (gs ! i) = e_src (snd x)"
    "lift_synced_edges (c, ds) gs = Some x" using lift_all_synced_edges_src[OF s] by blast
  have r: "ds ! i \<in> set dicts \<and> gs ! i \<in> set (gens_of (ds ! i))" if "i < length ds" for i using g(2)[OF that] h raw_here[of "gs ! i" "ds ! i"] by simp
  hence "set ds \<subseteq> set dicts" by (metis in_set_conv_nth subsetI)
  thus ?R using g r by blast
next
  assume ?R
  then obtain gs where d: "set ds \<subseteq> set dicts" and g: "length gs = length ds" "\<forall>i < length ds. gs ! i \<in> set (gens_of (ds ! i)) \<and> pattern_name (g_pattern (gs ! i)) = Some c"
    "lift_synced_edges (c, ds) gs = Some x" by blast
  have r: "gs ! i \<in> set (raw (ds ! i)) \<and> g_parent (gs ! i) = par" if "i < length ds" for i
  proof (rule raw_here[THEN iffD2], rule conjI)
    show "ds ! i \<in> set dicts" using d that by auto
    show "gs ! i \<in> set (gens_of (ds ! i))" using g(2) that by blast
  qed
  have n: "ds \<noteq> []" using syncs_ok(2)[OF s] by blast
  hence "g_parent (hd gs) = par" using r[of 0] g(1) by (metis hd_conv_nth length_greater_0_conv)
  hence "x \<in> set (lift_all_synced_edges gens_all (c, ds))" unfolding lift_all_synced_edges_iff[OF s] using r g by (intro exI[of _ gs]) simp
  moreover obtain ds' e where xe: "x = (ds', e)" by (cases x)
  ultimately show ?L using combined_ends[OF n d g(1,2) g(3)[unfolded xe]] by simp
qed

(* 同期する辞書の列と局所のイベント a の組を、大局のイベントの名前とフィールドの値にする。 *)
definition sync_named :: "(dict_name \<times> 'v) list \<times> (chan_name \<times> 'v option) option \<Rightarrow> chan_name \<times> 'v option" where
  "sync_named e = (case e of (is, None) \<Rightarrow> (fst (hd is), Some (snd (hd is))) | (is, Some (c, vo)) \<Rightarrow> (c, Some (sync_value (map snd is) vo)))"

lemma sync_named_one: "map_event sync_named (at_key (zip [d] [k]) a) = lift_event d k a"
  by (cases "(d, k, a)" rule: lift_event.cases) (simp_all add: sync_named_def)

lemma sync_named_visible: "length ks = length ds \<Longrightarrow> map_event sync_named (at_key (zip ds ks) (Visible (c, vo))) = Visible (c, Some (sync_value ks vo))"
  by (simp add: sync_named_def)

(* イベントを同時に起こす辞書の列：sync の宣言が、イベントの名前に与える。 *)
definition partners :: "chan_name \<times> 'v option \<Rightarrow> dict_name list option" where "partners e = map_of syncs (fst e)"

lemma movers_partners: "movers partners a ds \<longleftrightarrow> (\<exists>c vo. a = Visible (c, vo) \<and> (c, ds) \<in> set syncs) \<or> (\<exists>d. ds = [d] \<and> apart_event (free d) a)"
proof -
  have m: "map_of syncs c = Some es \<longleftrightarrow> (c, es) \<in> set syncs" for c es using syncs_ok(1) by simp
  have "(\<forall>e es. a = Visible e \<longrightarrow> partners e = Some es \<longrightarrow> d \<notin> set es) \<longleftrightarrow> apart_event (free d) a" for d
    unfolding partners_def m synced_def by (cases "(free d, a)" rule: apart_event.cases) auto
  thus ?thesis unfolding movers_def partners_def m by auto
qed

(* 辞書の列 ds の、列 ks の対応するキーのインスタンスが、局所のイベント a で同時に動く、大局の図の遷移。 *)
definition joint :: "'v env \<Rightarrow> dict_name list \<Rightarrow> 'v list \<Rightarrow> (chan_name \<times> 'v option) event \<Rightarrow> 'v env \<Rightarrow> bool" where
  "joint r ds ks a r' \<longleftrightarrow> a \<noteq> event.Tick \<and> set ds \<subseteq> set dicts \<and> length ks = length ds \<and> movers partners a ds \<and>
     (\<forall>i < length ds. dict_step (ds ! i) (zip ds ks) r (ks ! i) a r') \<and> (\<forall>v. v \<notin> set ds \<longrightarrow> r' v = r v)"

(* promote_all が作る図の辺：もとの図の辺のほかに、promote_all が加える辺の列 es がある。es の辺は、どれも、promote をもつ親の状態の中の辺である。 *)
lemma step_added:
  obtains es where "\<And>s b q' r'. (q', r') \<in> states_of N \<Longrightarrow> denotes_step N s b (q', r') \<longleftrightarrow> denotes_step M s b (q', r') \<or> (\<exists>x \<in> set es. fires N (keep_vars_except_dicts sts x) s b (q', r'))"
    "set es = {([g_dict g], lift_unsynced_edge g) |d g. d \<in> set all_dicts \<and> g \<in> set (raw d) \<and> apart (free d) (g_pattern g)} \<union> (\<Union>s \<in> set syncs. set (lift_all_synced_edges gens_all s))"
    "\<And>x. x \<in> set es \<Longrightarrow> e_src (snd x) \<in> p_parent ` snd ` set ps"
proof -
  have sub: "states_of N \<subseteq> states_of M" unfolding ir_model_base.StateSpace_def result(1) by auto
  have av: "fires N (avoid_recv_var_capture sts e) s c s' = fires N e s c s'" for sts e s c s' unfolding fires_def avoid_ends avoid_events ..
  from result(5) obtain CH where ch: "ir_channels N = merge_channels (ir_channels M) CH" by blast
  have h: "fires N i s c s' = fires M i s c s'" if "i \<in> set (ir_edges M)" for i s c s' unfolding fires_def hand_events[OF hand that ch] ..
  from result(4) obtain es where es: "ir_edges N = ir_edges M @ map (avoid_recv_var_capture sts) (map (keep_vars_except_dicts sts) es)"
    "set es = {([g_dict g], lift_unsynced_edge g) |d g. d \<in> set all_dicts \<and> g \<in> set (raw d) \<and> apart (free d) (g_pattern g)} \<union> (\<Union>s \<in> set syncs. set (lift_all_synced_edges gens_all s))" by blast
  have "denotes_step N s b (q', r') \<longleftrightarrow> denotes_step M s b (q', r') \<or> (\<exists>x \<in> set es. fires N (keep_vars_except_dicts sts x) s b (q', r'))"
    if t: "(q', r') \<in> states_of N" for s b q' r'
  proof -
    have "denotes_step N s b (q', r') \<longleftrightarrow> (\<exists>i \<in> set (ir_edges M). fires M i s b (q', r')) \<or> (\<exists>x \<in> set es. fires N (keep_vars_except_dicts sts x) s b (q', r'))"
      unfolding step_fires es(1) using t h by (simp add: bex_Un av)
    also have "(\<exists>i \<in> set (ir_edges M). fires M i s b (q', r')) \<longleftrightarrow> denotes_step M s b (q', r')" unfolding step_fires using t sub by blast
    finally show ?thesis .
  qed
  moreover have "e_src (snd x) \<in> p_parent ` snd ` set ps" if x: "x \<in> set es" for x
    using x[unfolded es(2)]
  proof (elim UnE)
    assume "x \<in> {([g_dict g], lift_unsynced_edge g) |d g. d \<in> set all_dicts \<and> g \<in> set (raw d) \<and> apart (free d) (g_pattern g)}"
    then obtain d g where g: "x = ([g_dict g], lift_unsynced_edge g)" "g \<in> set (raw d)" by blast
    show ?thesis unfolding g(1) snd_conv raw_ends(4)[OF g(2)] by (rule raw_ends(2)[OF g(2)])
  next
    assume "x \<in> (\<Union>s \<in> set syncs. set (lift_all_synced_edges gens_all s))"
    then obtain c ds where "(c, ds) \<in> set syncs" "x \<in> set (lift_all_synced_edges gens_all (c, ds))" by auto
    thus ?thesis by (rule lift_all_synced_edges_src)
  qed
  ultimately show thesis by (rule that[OF _ es(2)])
qed

lemma keep_vars_except_dicts_src: "e_src (keep_vars_except_dicts sts x) = e_src (snd x)"
  by (cases x) (simp add: keep_vars_except_dicts_def Let_def)

(* promote をもたない状態からの遷移は、もとの図の遷移である。 *)
theorem other_step:
  assumes "(q', r') \<in> states_of N" "q \<notin> p_parent ` snd ` set ps"
  shows "denotes_step N (q, r) b (q', r') \<longleftrightarrow> denotes_step M (q, r) b (q', r')"
proof -
  obtain es where es: "\<And>s b q' r'. (q', r') \<in> states_of N \<Longrightarrow> denotes_step N s b (q', r') \<longleftrightarrow> denotes_step M s b (q', r') \<or> (\<exists>x \<in> set es. fires N (keep_vars_except_dicts sts x) s b (q', r'))"
    "\<And>x. x \<in> set es \<Longrightarrow> e_src (snd x) \<in> p_parent ` snd ` set ps" by (rule step_added) blast
  have "\<not> fires N (keep_vars_except_dicts sts x) (q, r) b (q', r')" if "x \<in> set es" for x
    using es(2)[OF that] assms(2) unfolding fires_def keep_vars_except_dicts_src fst_conv by metis
  thus ?thesis using es(1)[OF assms(1)] by blast
qed

(* promote_all が作る図の、親の状態 par からの遷移は、もとの図の遷移か、sync が定める辞書の列のインスタンスが同時に起こす、局所の図の遷移である。 *)
theorem sync_step:
  assumes t: "(par, r) \<in> states_of N" "(q', r') \<in> states_of N"
  shows "denotes_step N (par, r) b (q', r') \<longleftrightarrow> denotes_step M (par, r) b (q', r') \<or>
    q' = par \<and> (\<exists>ds ks a. joint r ds ks a r' \<and> b = map_event sync_named (at_key (zip ds ks) a))"
proof -
  obtain es where es: "\<And>s b q' r'. (q', r') \<in> states_of N \<Longrightarrow> denotes_step N s b (q', r') \<longleftrightarrow> denotes_step M s b (q', r') \<or> (\<exists>x \<in> set es. fires N (keep_vars_except_dicts sts x) s b (q', r'))"
    "set es = {([g_dict g], lift_unsynced_edge g) |d g. d \<in> set all_dicts \<and> g \<in> set (raw d) \<and> apart (free d) (g_pattern g)} \<union> (\<Union>s \<in> set syncs. set (lift_all_synced_edges gens_all s))" by (rule step_added) blast
  let ?F = "\<lambda>x. fires N (keep_vars_except_dicts sts x) (par, r) b (q', r')"
  let ?free = "\<exists>d \<in> set dicts. \<exists>g \<in> set (gens_of d). apart (free d) (g_pattern g) \<and> ?F ([d], lift_unsynced_edge g)"
  let ?G = "\<lambda>c ds. \<exists>gs ds' e. length gs = length ds \<and> (\<forall>i < length ds. gs ! i \<in> set (gens_of (ds ! i)) \<and> pattern_name (g_pattern (gs ! i)) = Some c) \<and>
      lift_synced_edges (c, ds) gs = Some (ds', e) \<and> ?F (ds', e)"
  let ?sync = "\<exists>(c, ds) \<in> set syncs. set ds \<subseteq> set dicts \<and> ?G c ds"
  have src: "?F x \<Longrightarrow> e_src (snd x) = par" for x unfolding fires_def keep_vars_except_dicts_src by simp
  have fr: "(\<exists>x \<in> {([g_dict g], lift_unsynced_edge g) |d g. d \<in> set all_dicts \<and> g \<in> set (raw d) \<and> apart (free d) (g_pattern g)}. ?F x) \<longleftrightarrow> ?free"
  proof
    assume "\<exists>x \<in> {([g_dict g], lift_unsynced_edge g) |d g. d \<in> set all_dicts \<and> g \<in> set (raw d) \<and> apart (free d) (g_pattern g)}. ?F x"
    then obtain d g where g: "g \<in> set (raw d)" "apart (free d) (g_pattern g)" "?F ([g_dict g], lift_unsynced_edge g)" by blast
    have "g_parent g = par" using src[OF g(3)] raw_ends(4)[OF g(1)] by simp
    hence "d \<in> set dicts \<and> g \<in> set (gens_of d)" using g(1) raw_here by blast
    thus ?free using g(2,3) raw_ends(1)[OF g(1)] by auto
  next
    assume ?free
    then obtain d g where g: "d \<in> set dicts" "g \<in> set (gens_of d)" "apart (free d) (g_pattern g)" "?F ([d], lift_unsynced_edge g)" by blast
    have "g \<in> set (raw d)" using g(1,2) raw_here by blast
    moreover have "d \<in> set all_dicts" using block[OF g(1)] places[OF g(1)] by force
    moreover have "[d] = [g_dict g]" using raw_ends(1)[OF calculation(1)] by simp
    ultimately have "([d], lift_unsynced_edge g) \<in> {([g_dict g], lift_unsynced_edge g) |d g. d \<in> set all_dicts \<and> g \<in> set (raw d) \<and> apart (free d) (g_pattern g)}"
      using g(3) by (intro CollectI exI[of _ d] exI[of _ g] conjI) (assumption | rule arg_cong2[where f = Pair] refl)+
    thus "\<exists>x \<in> {([g_dict g], lift_unsynced_edge g) |d g. d \<in> set all_dicts \<and> g \<in> set (raw d) \<and> apart (free d) (g_pattern g)}. ?F x" by (rule bexI[rotated]) (rule g(4))
  qed
  have ap: "(\<exists>x \<in> set (lift_all_synced_edges gens_all (c, ds)). ?F x) \<longleftrightarrow> set ds \<subseteq> set dicts \<and> ?G c ds" if "(c, ds) \<in> set syncs" for c ds
  proof -
    have "(\<exists>x \<in> set (lift_all_synced_edges gens_all (c, ds)). ?F x) \<longleftrightarrow> (\<exists>x. (x \<in> set (lift_all_synced_edges gens_all (c, ds)) \<and> e_src (snd x) = par) \<and> ?F x)" using src by blast
    thus ?thesis unfolding lift_all_synced_edges_here[OF that] split_paired_Ex by blast
  qed
  have "(\<exists>x \<in> set es. ?F x) \<longleftrightarrow> ?free \<or> (\<exists>s \<in> set syncs. \<exists>x \<in> set (lift_all_synced_edges gens_all s). ?F x)" unfolding es(2) bex_Un fr by blast
  also have "(\<exists>s \<in> set syncs. \<exists>x \<in> set (lift_all_synced_edges gens_all s). ?F x) \<longleftrightarrow> ?sync" by (rule bex_cong[OF refl], clarify, rule ap)
  also have "?free \<or> ?sync \<longleftrightarrow> q' = par \<and> (\<exists>ds ks a. joint r ds ks a r' \<and> b = map_event sync_named (at_key (zip ds ks) a))"
  proof (cases "q' = par")
    case True
    hence T: "(par, r) \<in> states_of N" "(par, r') \<in> states_of N" using t by blast+
    have f: "?free \<longleftrightarrow> (\<exists>ds ks a. joint r ds ks a r' \<and> b = map_event sync_named (at_key (zip ds ks) a) \<and> (\<exists>d. ds = [d] \<and> apart_event (free d) a))" (is "_ \<longleftrightarrow> ?A")
    proof
      assume ?free
      then obtain d k a where a: "d \<in> set dicts" "a \<noteq> event.Tick" "apart_event (free d) a" "b = lift_event d k a" "dict_step d [(d, k)] r k a r'" "\<forall>v. v \<noteq> d \<longrightarrow> r' v = r v"
        using free_fires[OF _ T, of _ b] True by blast
      hence "joint r [d] [k] a r'" unfolding joint_def movers_partners by simp
      thus ?A using a(3,4) sync_named_one[of d k a] by metis
    next
      assume ?A
      then obtain d ks a where a: "joint r [d] ks a r'" "b = map_event sync_named (at_key (zip [d] ks) a)" "apart_event (free d) a" by blast
      from a(1) obtain k where k: "ks = [k]" unfolding joint_def by (auto simp: length_Suc_conv)
      have "d \<in> set dicts" "a \<noteq> event.Tick" "dict_step d [(d, k)] r k a r'" "\<forall>v. v \<noteq> d \<longrightarrow> r' v = r v" using a(1) unfolding joint_def k by simp_all
      thus ?free using free_fires[OF _ T, of d b] a(2,3) True unfolding k sync_named_one by blast
    qed
    have s: "set ds \<subseteq> set dicts \<and> ?G c ds \<longleftrightarrow> (\<exists>ks vo. joint r ds ks (Visible (c, vo)) r' \<and> b = map_event sync_named (at_key (zip ds ks) (Visible (c, vo))))" if c: "(c, ds) \<in> set syncs" for c ds
    proof (cases "set ds \<subseteq> set dicts")
      case False thus ?thesis unfolding joint_def by blast
    next
      case sub: True
      note o = syncs_ok(2)[OF c]
      have "movers partners (Visible (c, vo)) ds" for vo unfolding movers_partners using c by blast
      hence "(\<exists>ks vo. joint r ds ks (Visible (c, vo)) r' \<and> b = map_event sync_named (at_key (zip ds ks) (Visible (c, vo)))) \<longleftrightarrow>
        (\<exists>ks vo. length ks = length ds \<and> b = Visible (c, Some (sync_value ks vo)) \<and> (\<forall>i < length ds. dict_step (ds ! i) (zip ds ks) r (ks ! i) (Visible (c, vo)) r') \<and> (\<forall>v. v \<notin> set ds \<longrightarrow> r' v = r v))"
        unfolding joint_def using sub sync_named_visible[of _ ds c] by (intro ex_cong1) auto
      moreover have "typed d r \<and> typed d r'" if "d \<in> set ds" for d using parent_vars(2)[OF T(1)] parent_vars(2)[OF T(2)] sub that by blast
      ultimately show ?thesis
        using sync_fires[OF conjunct1[OF o] sub parent_vars(1)[OF T(1)] parent_vars(1)[OF T(2)] _ synced_channel[OF c sub] synced_keys[OF c], of par b q'] True sub by simp
    qed
    have "?sync \<longleftrightarrow> (\<exists>(c, ds) \<in> set syncs. \<exists>ks vo. joint r ds ks (Visible (c, vo)) r' \<and> b = map_event sync_named (at_key (zip ds ks) (Visible (c, vo))))"
      by (rule bex_cong[OF refl], clarify, rule s)
    also have "\<dots> \<longleftrightarrow> (\<exists>ds ks a. joint r ds ks a r' \<and> b = map_event sync_named (at_key (zip ds ks) a) \<and> (\<exists>c vo. a = Visible (c, vo) \<and> (c, ds) \<in> set syncs))"
      by blast
    finally have g: "?sync \<longleftrightarrow> (\<exists>ds ks a. joint r ds ks a r' \<and> b = map_event sync_named (at_key (zip ds ks) a) \<and> (\<exists>c vo. a = Visible (c, vo) \<and> (c, ds) \<in> set syncs))" .
    have mv: "(\<exists>c vo. a = Visible (c, vo) \<and> (c, ds) \<in> set syncs) \<or> (\<exists>d. ds = [d] \<and> apart_event (free d) a)" if "joint r ds ks a r'" for ds ks a
      using that unfolding joint_def movers_partners by blast
    have "?free \<or> ?sync \<longleftrightarrow> (\<exists>ds ks a. joint r ds ks a r' \<and> b = map_event sync_named (at_key (zip ds ks) a))"
      unfolding f g by (rule ex_split) (rule mv)
    thus ?thesis using True by simp
  next
    case False
    have "\<not> ?free"
    proof -
      have "e_dst (keep_vars_except_dicts sts ([d], lift_unsynced_edge g)) = par" if "d \<in> set dicts" "g \<in> set (gens_of d)" for d g
        using lift_ends[OF that(2)] places[OF that(1)] by (simp add: keep_vars_except_dicts_def lift_unsynced_edge_def Let_def split: prod.split)
      thus ?thesis using False unfolding fires_def by auto
    qed
    moreover have "\<not> ?sync"
    proof -
      have "e_dst (keep_vars_except_dicts sts (ds', e)) = par"
        if "(c, ds) \<in> set syncs" "set ds \<subseteq> set dicts" "length gs = length ds" "\<forall>i < length ds. gs ! i \<in> set (gens_of (ds ! i)) \<and> pattern_name (g_pattern (gs ! i)) = Some c" "lift_synced_edges (c, ds) gs = Some (ds', e)" for c ds gs ds' e
        using combined_ends[OF _ that(2-5)] syncs_ok(2)[OF that(1)] by (simp add: keep_vars_except_dicts_def Let_def)
      thus ?thesis using False unfolding fires_def snd_conv fst_conv by blast
    qed
    ultimately show ?thesis using False by blast
  qed
  finally show ?thesis using es(1)[OF t(2)] by blast
qed

lemma sync_init_term: "denotes_term N = denotes_term M" "ir_start N = ir_start M"
  using result(2,3) unfolding fun_eq_iff denotes_term_def by simp_all

section \<open>sync をもつ Promotion の演算子との対応\<close>

(* 親の状態の状態変数の値 r がもつ、辞書とキーの組ごとのインスタンスの局所の状態：演算子の、大局の状態。 *)
definition locals_of :: "'v env \<Rightarrow> dict_name \<times> 'v \<Rightarrow> (state_id \<times> 'v env) option" where
  "locals_of r i = (if fst i \<in> set dicts then inst (LL (fst i)) (the (r (fst i))) (snd i) else None)"

(* 局所の図の遷移を、constrain を課さずに演算子に渡す。 *)
abbreviation "sync_op \<equiv> lts_sync (\<lambda>d. local_step (LL d) (\<lambda>_ _. True)) partners"

(* 健全性：promote_all が加えた遷移は、sync をもつ Promotion の演算子の遷移である。 *)
theorem sync_sound:
  assumes t: "(par, r) \<in> states_of N" "(q', r') \<in> states_of N" "denotes_step N (par, r) b (q', r')" "\<not> denotes_step M (par, r) b (q', r')"
  shows "\<exists>e. b = map_event sync_named e \<and> sync_op (locals_of r) e (locals_of r')"
proof -
  from sync_step[OF t(1,2), of b] t(3,4) obtain ds ks a where j: "joint r ds ks a r'" and b: "b = map_event sync_named (at_key (zip ds ks) a)" by blast
  note J = j[unfolded joint_def]
  have "sync_op (locals_of r) (at_key (zip ds ks) a) (locals_of r')"
  proof (rule syncI)
    show "a \<noteq> event.Tick" "length ks = length ds" "movers partners a ds" using J by blast+
    show "local_step (LL d) (\<lambda>_ _. True) (locals_of r (d, k)) a (locals_of r' (d, k))" if m: "(d, k) \<in> set (zip ds ks)" for d k
    proof -
      from m obtain i where i: "i < length ds" "d = ds ! i" "k = ks ! i" by (auto simp: in_set_zip)
      hence d: "d \<in> set dicts" using J by auto
      have "dict_step d (zip ds ks) r k a r'" using J i by blast
      thus ?thesis unfolding dict_step_def locals_of_def fst_conv snd_conv using d local_step_mono by auto
    qed
    show "locals_of r' i = locals_of r i" if n: "i \<notin> set (zip ds ks)" for i
    proof (cases "fst i \<in> set ds")
      case True
      then obtain l where l: "l < length ds" "ds ! l = fst i" by (metis in_set_conv_nth)
      have "ks ! l \<noteq> snd i"
      proof
        assume "ks ! l = snd i"
        hence "i \<in> set (zip ds ks)" using l J by (auto simp: in_set_zip intro!: exI[of _ l])
        thus False using n by blast
      qed
      moreover have "\<forall>k. k \<noteq> ks ! l \<longrightarrow> lookup (the (r' (fst i))) k = lookup (the (r (fst i))) k" using J l unfolding dict_step_def by metis
      ultimately have "lookup (the (r' (fst i))) (snd i) = lookup (the (r (fst i))) (snd i)" by metis
      thus ?thesis unfolding locals_of_def inst_def by simp
    next
      case False
      hence "r' (fst i) = r (fst i)" using J by blast
      thus ?thesis unfolding locals_of_def by simp
    qed
  qed
  thus ?thesis using b by blast
qed

lemma movers_distinct: "movers partners a ds \<Longrightarrow> distinct ds"
  unfolding movers_partners using syncs_ok(2) by auto

(* 完全性：演算子の遷移のうち、動くインスタンスのキーがキーの型の値であり、constrain が許すものは、どれも大局の図で起こせる。 *)
theorem sync_complete:
  assumes t: "(par, r) \<in> states_of N" and a: "a \<noteq> event.Tick" and st: "sync_op (locals_of r) (at_key is a) G"
    and ds: "\<And>d k. (d, k) \<in> set is \<Longrightarrow> d \<in> set dicts \<and> k \<in> keys d \<and> local_step (LL d) (may d is r k) (locals_of r (d, k)) a (G (d, k))"
  shows "\<exists>r'. (par, r') \<in> states_of N \<and> locals_of r' = G \<and> denotes_step N (par, r) (map_event sync_named (at_key is a)) (par, r')"
proof -
  let ?ds = "map fst is" and ?T = "\<lambda>d. TyDict (p_id_type (P d)) (TyTuple (Q d) (I d))"
  have mv: "movers partners a ?ds" by (rule sync_frame(3)[OF st a])
  have dist: "distinct ?ds" by (rule movers_distinct[OF mv])
  have sub: "set ?ds \<subseteq> set dicts" using ds by auto
  have "\<forall>d. \<exists>D'. \<forall>k. (d, k) \<in> set is \<longrightarrow> D' \<in> denotes_type (?T d) \<and> (\<forall>i. i \<noteq> k \<longrightarrow> lookup D' i = lookup (the (r d)) i) \<and> inst (LL d) D' k = G (d, k)"
  proof
    fix d
    show "\<exists>D'. \<forall>k. (d, k) \<in> set is \<longrightarrow> D' \<in> denotes_type (?T d) \<and> (\<forall>i. i \<noteq> k \<longrightarrow> lookup D' i = lookup (the (r d)) i) \<and> inst (LL d) D' k = G (d, k)"
    proof (cases "d \<in> set ?ds")
      case True
      then obtain k where k: "(d, k) \<in> set is" by auto
      note h = ds[OF k]
      interpret L: ist_local denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post denotes is_true pair state_value member_value lookup
        "P d" "LL d" "Q d" "I d" "map fst (st_vars st0)" "CC d" "KK d" by (rule each) (use h in blast)
      have D: "the (r d) \<in> denotes_type (?T d)" using parent_vars(2)[OF t, of d] h unfolding typed_def by auto
      have g: "s \<in> states_of (diagram (LL d))" if "G (d, k) = Some s" for s
        using h unfolding that by (cases "locals_of r (d, k)") simp_all
      from L.replace_entry[OF D _ g] h obtain D' where D': "D' \<in> denotes_type (?T d)" "\<forall>i. i \<noteq> k \<longrightarrow> lookup D' i = lookup (the (r d)) i" "inst (LL d) D' k = G (d, k)" by blast
      have "k' = k" if "(d, k') \<in> set is" for k' using that k dist by (metis eq_key_imp_eq_value)
      thus ?thesis using D' by blast
    qed force
  qed
  then obtain D' where D': "\<And>d k. (d, k) \<in> set is \<Longrightarrow> D' d \<in> denotes_type (?T d) \<and> (\<forall>i. i \<noteq> k \<longrightarrow> lookup (D' d) i = lookup (the (r d)) i) \<and> inst (LL d) (D' d) k = G (d, k)"
    unfolding choice_iff by blast
  let ?r = "\<lambda>v. if v \<in> set ?ds then Some (D' v) else r v"
  have loc: "locals_of ?r = G"
  proof
    fix i :: "dict_name \<times> 'v"
    obtain d k where i: "i = (d, k)" by (cases i)
    show "locals_of ?r i = G i"
    proof (cases "i \<in> set is")
      case True
      thus ?thesis using D' ds unfolding i locals_of_def by (auto simp: image_iff)
    next
      case False
      have "G i = locals_of r i" by (rule sync_frame(2)[OF st a False])
      moreover have "locals_of ?r i = locals_of r i"
      proof (cases "d \<in> set ?ds")
        case True
        then obtain k' where k': "(d, k') \<in> set is" by auto
        hence "k \<noteq> k'" using False i by blast
        hence "lookup (D' d) k = lookup (the (r d)) k" using D'[OF k'] by blast
        thus ?thesis unfolding i locals_of_def inst_def using True by simp
      qed (simp add: i locals_of_def)
      ultimately show ?thesis by simp
    qed
  qed
  have r': "(par, ?r) \<in> states_of N"
  proof -
    from t obtain st' where st': "(par, st') \<in> set (ir_states N)" "dom r = fst ` set (st_vars st')"
      "\<forall>(y, t) \<in> set (st_vars st'). \<exists>v \<in> denotes_type t. r y = Some v" unfolding ir_model_base.StateSpace_def by auto
    have "(par, st') \<in> set sts" using st'(1) unfolding result(1) by simp
    hence e: "st' = st0" using ids(1,2) by (metis map_of_is_SomeI option.inject)
    have dt: "t = ?T d" if "(d, t) \<in> set (st_vars st0)" "d \<in> set dicts" for d t using that vars0 by (metis map_of_is_SomeI option.inject)
    have ty: "\<exists>v \<in> denotes_type t. ?r y = Some v" if y: "(y, t) \<in> set (st_vars st')" for y t
    proof (cases "y \<in> set ?ds")
      case True
      then obtain k where "(y, k) \<in> set is" by auto
      moreover have "t = ?T y" by (rule dt) (use y sub True in \<open>auto simp: e\<close>)
      ultimately have "D' y \<in> denotes_type t" using D' by blast
      thus ?thesis using True by simp
    next
      case False
      moreover have "\<exists>v \<in> denotes_type t. r y = Some v" using st'(3) y by blast
      ultimately show ?thesis by simp
    qed
    have "set ?ds \<subseteq> dom r" using sub parent_vars(2)[OF t] unfolding typed_def by blast
    hence "dom ?r = fst ` set (st_vars st')" unfolding st'(2)[symmetric] dom_def by auto
    thus ?thesis unfolding ir_model_base.StateSpace_def using st'(1) ty by blast
  qed
  have j: "joint r ?ds (map snd is) a ?r" unfolding joint_def
  proof (intro conjI allI impI)
    show "a \<noteq> event.Tick" "set ?ds \<subseteq> set dicts" "movers partners a ?ds" by (rule a sub mv)+
    show "dict_step (?ds ! i) (zip ?ds (map snd is)) r (map snd is ! i) a ?r" if i: "i < length ?ds" for i
    proof -
      obtain d k where dk: "is ! i = (d, k)" by (cases "is ! i")
      hence m: "(d, k) \<in> set is" using i by (metis length_map nth_mem)
      have s: "d \<in> set ?ds" "d \<in> set dicts" using m ds[OF m] by force+
      have "local_step (LL d) (may d is r k) (inst (LL d) (the (r d)) k) a (G (d, k))" using ds[OF m] s(2) unfolding locals_of_def by simp
      thus ?thesis using s(1) D'[OF m] i dk unfolding dict_step_def zip_map_fst_snd by simp
    qed
  qed simp_all
  have "denotes_step N (par, r) (map_event sync_named (at_key is a)) (par, ?r)"
  proof (subst sync_step[OF t r'], intro disjI2 conjI exI, rule refl)
    show "joint r ?ds (map snd is) a ?r" by (rule j)
    show "map_event sync_named (at_key is a) = map_event sync_named (at_key (zip ?ds (map snd is)) a)" by (simp only: zip_map_fst_snd)
  qed
  thus ?thesis by (intro exI[of _ ?r] conjI r' loc)
qed

end
end
