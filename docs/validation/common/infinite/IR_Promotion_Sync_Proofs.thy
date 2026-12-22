(* 内部表現の Promotion の sync（IR_Ops_Spec の combine）の正しさ（CSP_Proofs の証明の方針の層2）：
   sync の辺の遷移は、同期するどの辞書でも、1つのキーのインスタンスが、同じ局所のイベントで同時に動く遷移である（sync_fires）。

   証明は4つに分かれる。
   - 局所の図のイベントパターンを単一化した結果と加えるガードは、どのイベントパターンも同じ値を許すことを表す（unify_all_admits）。
   - 組み合わせた辺が受信する大局の値は、キーと局所の値を入れ子の組にしたものであり、辺ごとのキーの式は、その辺のキーを読む（key_at_value）。
   - 持ち上げる前の辺の1本は、キーのインスタンスが起こす局所の図の遷移の1つである（gen_sound、gen_complete）。
   - sync が選んだ辺を組み合わせた1本の辺は、選んだどの辺も同じ局所の値で遷移できるときに限り遷移し、選んだどの辺の事後条件も満たす（combine_correct）。

   promote の結果の全体が Promotion_Sync_Proofs の演算子に一致することは、まだ証明していない。 *)
theory IR_Promotion_Sync_Proofs imports IR_Promotion_Proofs begin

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
  assumes u: "unify p p' = Some (u, gs, \<sigma>, \<tau>)" and s: "settled p" "settled p'" and n: "q \<notin> set (recv_vars_of p) \<union> set (recv_vars_of p')"
  shows "M q = Some w \<Longrightarrow> admits p \<and> admits p' \<longleftrightarrow> admits u \<and> (\<forall>g \<in> set gs. guard_holds g M r)"
    "admits p \<Longrightarrow> admits p' \<Longrightarrow> gives u \<sigma> p \<and> gives u \<tau> p'"
    "settled u \<and> set (recv_vars_of u) \<subseteq> set (recv_vars_of p) \<union> set (recv_vars_of p') \<and> (pattern_value u = None \<longleftrightarrow> pattern_value p = None)"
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
    (settled u \<and> set (recv_vars_of u) \<subseteq> set (recv_vars_of p) \<union> set (recv_vars_of p') \<and> (pattern_value u = None \<longleftrightarrow> pattern_value p = None))"
  proof -
    have k: "recv_vars_of p = [] \<and> pattern_value p \<noteq> None" if "sends p = Some e" for p e using that by (cases p) simp_all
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
      have ku: "recv_vars_of u = [] \<and> pattern_value u \<noteq> None" using ss(3) k by blast
      have "settled u" using ss(3) f by (auto simp: settled_def)
      moreover have "admits p \<and> admits p' \<longleftrightarrow> admits u \<and> (\<forall>g \<in> set gs. guard_holds g M r)" if M: "M q = Some w"
        using ss(1-3) fixed_eq[OF f(1), of v] fixed_eq[OF f(2), of v] fixed_guard[where M = M, OF f M] unfolding admits_def ss(4) by auto
      ultimately show ?thesis using k[OF ss(1)] k[OF ss(2)] ku none unfolding ss(5,6) by auto
    next
      case rs
      obtain e where e: "sends u = Some e" using rs(3) by blast
      have k: "recv_vars_of u = []" "pattern_value u \<noteq> None" using k[OF e] by blast+
      show ?thesis using give[of x e] none[OF k(1)] n s k unfolding rs by (simp add: admits_def e)
    next
      case sr
      obtain e where e: "sends u = Some e" using sr(3) by blast
      have k: "recv_vars_of u = []" "pattern_value u \<noteq> None" using k[OF e] by blast+
      show ?thesis using give[of x e] none[OF k(1)] n s k unfolding sr by (simp add: admits_def e)
    next
      case rr
      have "gives (Recv d x) [(y, RecvVar x)] (Recv d y)" using n unfolding rr gives_def by (auto simp: recv_var)
      thus ?thesis using nil[of "Recv d x"] unfolding rr by (simp add: admits_def settled_def)
    qed
  qed
  show "M q = Some w \<Longrightarrow> admits p \<and> admits p' \<longleftrightarrow> admits u \<and> (\<forall>g \<in> set gs. guard_holds g M r)" by (rule mp[OF conjunct1[OF conjunct1[OF R]]])
  show "admits p \<Longrightarrow> admits p' \<Longrightarrow> gives u \<sigma> p \<and> gives u \<tau> p'" by (rule mp[OF mp[OF conjunct2[OF conjunct1[OF R]]]])
  show "settled u \<and> set (recv_vars_of u) \<subseteq> set (recv_vars_of p) \<union> set (recv_vars_of p') \<and> (pattern_value u = None \<longleftrightarrow> pattern_value p = None)" by (rule conjunct2[OF R])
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
  shows "gives u' (then_substs \<sigma> \<tau>) p"
proof -
  have t: "denotes (substs \<tau> t) M r s = v"
    if "(y, t) \<in> set \<sigma>" "M q = Some w" "\<forall>z \<in> set (recv_vars_of u'). M z = Some v" for y t M s
  proof -
    have "denotes (substs \<tau> t) M r s = denotes t (put \<tau> M) r s" unfolding put_def
    proof (rule value_substs)
      fix y t assume "(y, t) \<in> set \<tau>"
      hence "denotes t M r s' = v" for s' using b that(2,3) unfolding gives_def by blast
      thus "denotes t M r s = denotes_value t M r" by simp
    qed
    also have "\<dots> = v"
      using a that(1) gives_put[OF b that(2,3)] put_key[OF b, of M] that(2) unfolding gives_def by fastforce
    finally show ?thesis .
  qed
  have "\<forall>(y, t) \<in> set (then_substs \<sigma> \<tau>). y \<noteq> q \<and> (\<forall>M s. M q = Some w \<longrightarrow> (\<forall>z \<in> set (recv_vars_of u'). M z = Some v) \<longrightarrow> denotes t M r s = v)"
  proof (intro ballI, clarify, intro conjI allI impI)
    fix y t assume "(y, t) \<in> set (then_substs \<sigma> \<tau>)"
    then consider t' where "(y, t') \<in> set \<sigma>" "t = substs \<tau> t'" | "(y, t) \<in> set \<tau>" unfolding then_substs_def by auto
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
  moreover have "y \<in> fst ` set (then_substs \<sigma> \<tau>) \<or> recv_vars_of u' = [y]" if y: "y \<in> set (recv_vars_of p)" for y
  proof -
    have i: "fst ` set (then_substs \<sigma> \<tau>) = fst ` set \<sigma> \<union> fst ` set \<tau>" unfolding then_substs_def by force
    from a y have "y \<in> fst ` set \<sigma> \<or> recv_vars_of u = [y]" unfolding gives_def by blast
    moreover have "y \<in> fst ` set \<tau> \<or> recv_vars_of u' = [y]" if "recv_vars_of u = [y]" using b that unfolding gives_def by simp
    ultimately show ?thesis unfolding i by blast
  qed
  ultimately show ?thesis unfolding gives_def by blast
qed

(* 単一化した結果と加えるガードは、どのイベントパターンも値 v を許すことを表す。 *)
theorem unify_all_admits:
  assumes "unify_all ps = Some (u, gs, \<sigma>s)" and "\<And>p. p \<in> set ps \<Longrightarrow> settled p \<and> q \<notin> set (recv_vars_of p)"
  shows "(\<forall>M. M q = Some w \<longrightarrow> ((\<forall>p \<in> set ps. admits p) \<longleftrightarrow> admits u \<and> (\<forall>g \<in> set gs. guard_holds g M r))) \<and>
         ((\<forall>p \<in> set ps. admits p) \<longrightarrow> list_all2 (gives u) \<sigma>s ps) \<and>
         settled u \<and> q \<notin> set (recv_vars_of u) \<and> (pattern_value u = None \<longleftrightarrow> pattern_value (hd ps) = None)"
  using assms
proof (induction ps arbitrary: u gs \<sigma>s rule: unify_all.induct)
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
  from 3(2) obtain u0 gs0 \<sigma>0 gs' \<sigma>a \<sigma>b where a: "unify_all ?ps = Some (u0, gs0, \<sigma>0)" and b: "unify e u0 = Some (u, gs', \<sigma>a, \<sigma>b)"
    and gs: "gs = gs' @ map (substs \<sigma>b) gs0" and s: "\<sigma>s = \<sigma>a # map (\<lambda>\<sigma>. then_substs \<sigma> \<sigma>b) \<sigma>0"
    by (auto split: option.splits)
  have ps: "settled p \<and> q \<notin> set (recv_vars_of p)" if "p \<in> set ?ps" for p by (rule 3(3)[OF list.set_intros(2)[OF that]])
  have i: "(\<forall>M. M q = Some w \<longrightarrow> ((\<forall>p \<in> set ?ps. admits p) \<longleftrightarrow> admits u0 \<and> (\<forall>g \<in> set gs0. guard_holds g M r))) \<and>
         ((\<forall>p \<in> set ?ps. admits p) \<longrightarrow> list_all2 (gives u0) \<sigma>0 ?ps) \<and>
         settled u0 \<and> q \<notin> set (recv_vars_of u0) \<and> (pattern_value u0 = None \<longleftrightarrow> pattern_value (hd ?ps) = None)"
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
    have g: "(\<forall>g \<in> set (map (substs \<sigma>b) gs0). guard_holds g M r) \<longleftrightarrow> (\<forall>g \<in> set gs0. guard_holds g M r)" if A: "admits e" "admits u0"
    proof -
      from U(2)[OF A] have "gives u \<sigma>b u0" by blast
      hence q: "put \<sigma>b M q = Some w" using put_key M by simp
      have "(\<forall>g \<in> set (map (substs \<sigma>b) gs0). guard_holds g M r) \<longleftrightarrow> (\<forall>g \<in> set gs0. guard_holds g (put \<sigma>b M) r)"
        by (simp add: guard_substs put_def)
      also have "\<dots> \<longleftrightarrow> (\<forall>g \<in> set gs0. guard_holds g M r)" using IH[where M = "put \<sigma>b M", OF q] IH[where M = M, OF M] A(2) by argo
      finally show ?thesis .
    qed
    have "(\<forall>p \<in> set (e # ?ps). admits p) \<longleftrightarrow> admits e \<and> admits u0 \<and> (\<forall>g \<in> set gs0. guard_holds g M r)"
      unfolding IH[where M = M, OF M, symmetric] by simp
    also have "\<dots> \<longleftrightarrow> (admits e \<and> admits u0) \<and> (\<forall>g \<in> set (map (substs \<sigma>b) gs0). guard_holds g M r)" using g by argo
    also have "\<dots> \<longleftrightarrow> admits u \<and> (\<forall>g \<in> set gs. guard_holds g M r)" unfolding U(1)[where M = M, OF M] gs set_append ball_Un by argo
    finally show ?thesis .
  qed
  have L: "list_all2 (gives u) \<sigma>s (e # ?ps)" if A: "\<forall>p \<in> set (e # ?ps). admits p"
  proof -
    have e: "admits e" and r: "\<forall>p \<in> set ?ps. admits p" using A by simp_all
    from IH[of "[q \<mapsto> w]"] r have u0: "admits u0" by simp
    from U(2)[OF e u0] have G: "gives u \<sigma>a e" "gives u \<sigma>b u0" by blast+
    have "list_all2 (\<lambda>\<sigma>. gives u (then_substs \<sigma> \<sigma>b)) \<sigma>0 ?ps" by (rule list_all2_mono[OF IH2[OF r]]) (rule gives_then[OF _ G(2)])
    thus ?thesis unfolding s using G(1) by (simp add: list_all2_map1)
  qed
  have "settled u" "q \<notin> set (recv_vars_of u)" "pattern_value u = None \<longleftrightarrow> pattern_value (hd (e # ?ps)) = None" using U(3) n by (simp_all) blast
  thus ?case using G L by blast
qed simp

end

(* 置き換え \<sigma> の値がすべて定まるとき、置き換えた式と事後条件は、受信変数の値を put \<sigma> m にしたときの、もとの式と事後条件である。 *)
lemma put_guard: "guard_holds (substs \<sigma> g) m r = guard_holds g (put r \<sigma> m) r"
  unfolding guard_substs put_def ..

lemma put_post_of:
  assumes g: "gives q w r v u \<sigma> p" and m: "m q = Some w" "\<forall>z \<in> set (recv_vars_of u). m z = Some v"
  shows "denotes_post (substs \<sigma> P) m r r' = denotes_post P (put r \<sigma> m) r r'"
  unfolding post_value put_def
proof (subst value_substs)
  fix y t assume "(y, t) \<in> set \<sigma>"
  hence "denotes t m r s = v" for s using g m unfolding gives_def by blast
  thus "denotes t m r r' = denotes_value t m r" by simp
qed (rule refl)

lemma unify_name: "unify p p' = Some (u, gs, \<sigma>, \<tau>) \<Longrightarrow> pattern_name u = pattern_name p"
  by (cases p; cases p') (auto split: if_splits)

lemma unify_all_name: "unify_all ps = Some (u, gs, \<sigma>s) \<Longrightarrow> pattern_name u = pattern_name (hd ps)"
  by (cases ps rule: unify_all.cases) (auto split: option.splits dest: unify_name)

lemma map_of_same: "y \<in> set ys \<Longrightarrow> map_of [(y, f y). y \<leftarrow> ys] y = Some (f y)"
  by (induction ys) auto

section \<open>大局の値\<close>

(* sync の大局の値：sync に書いた順のキーを外側から並べ、局所の値を最も内側に置いた入れ子の組。 *)
fun sync_value :: "'v list \<Rightarrow> 'v option \<Rightarrow> 'v" where
  "sync_value [] vo = the vo"
| "sync_value [k] vo = global_value k vo"
| "sync_value (k # ks) vo = pair k (sync_value ks vo)"

lemma snds_value: "denotes e m r s = sync_value ks vo \<Longrightarrow> i < length ks \<Longrightarrow> denotes (snds i e) m r s = sync_value (drop i ks) vo"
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
  shows "denotes (localize d \<kappa> (rename_recv_vars x e)) m r r' = denotes e Map.empty \<rho> Map.empty"
  unfolding localize_def rename_recv_vars_def map_ident_comp
proof (rule replace, goal_cases)
  case (2 n c)
  hence "n \<in> set vs" using s unfolding scoped_def by blast
  with pre obtain q u where u: "lookup (the (r d)) k = Some (pair q u)" "field u n = the (\<rho> n)" unfolding holds_inst_def by blast
  have "denotes (Member (Snd (Subscript (PreVar d) \<kappa>)) n) m r r' = field u n" by (rule member_value) (simp add: pre_var k u(1))
  thus ?case by (simp add: u(2))
qed (use s in \<open>auto simp: scoped_def\<close>)

section \<open>組み合わせた辺\<close>

lemma longer: "y @ ''_'' @ q @ z \<noteq> q" 
proof
  assume "y @ ''_'' @ q @ z = q"
  hence "length (y @ ''_'' @ q @ z) = length q" by (rule arg_cong)
  thus False by simp
qed

(* sync が選んだ辺 gs の i 番目について、大局の値からキーを読む式、受信変数に付ける接尾辞、受信変数の置き換え、作る辺、インスタンスの式にしたイベントパターン。 *)
definition key_at :: "gen_edge list \<Rightarrow> nat \<Rightarrow> ist" where
  "key_at gs i = (let w = snds i (RecvVar (g_key (hd gs))) in if Suc i < length gs then Fst w else lift_key w (g_local (gs ! i)))"
definition suffix_at :: "gen_edge list \<Rightarrow> nat \<Rightarrow> string" where
  "suffix_at gs i = ''_'' @ g_key (hd gs) @ ''_'' @ digits (Suc i)"
definition recv_at :: "gen_edge list \<Rightarrow> nat \<Rightarrow> (string \<times> ist) list" where
  "recv_at gs i = [(y, RecvVar (y @ suffix_at gs i)). y \<leftarrow> recv_vars_of (g_local (gs ! i))]"
definition edge_at :: "gen_edge list \<Rightarrow> nat \<Rightarrow> edge" where
  "edge_at gs i = g_at (gs ! i) (key_at gs i) (recv_at gs i) []"
definition pattern_at :: "gen_edge list \<Rightarrow> nat \<Rightarrow> event_pattern" where
  "pattern_at gs i = localize_pattern (g_dict (gs ! i)) (key_at gs i) (rename_recv_vars_pattern (suffix_at gs i) (g_local (gs ! i)))"

(* 組み合わせた辺の構成。 *)
lemma combine_eq:
  "combine (c, ds) gs = (case unify_all (map (pattern_at gs) [0..<length gs]) of None \<Rightarrow> None
     | Some (u, extra, \<sigma>s) \<Rightarrow> (case lift_value id (snds (length gs - 1) (RecvVar (g_key (hd gs)))) u of
       (\<tau>, lgs) \<Rightarrow> let es = map (edge_at gs) [0..<length gs] in
         Some (map g_dict gs, \<lparr>e_name = PromotionSync (map e_name es), e_src = e_src (hd es), e_dst = e_dst (hd es), e_pattern = Recv c (g_key (hd gs)),
           e_guard = Conj ([substs (then_substs \<sigma> \<tau>) (e_guard e). (\<sigma>, e) \<leftarrow> zip \<sigma>s es] @ extra @ lgs),
           e_post = Conjoin [substs (then_substs \<sigma> \<tau>) (e_post e). (\<sigma>, e) \<leftarrow> zip \<sigma>s es],
           e_reads = foldr hints_join (map e_reads es) (Some []), e_writes = foldr hints_join (map e_writes es) (Some [])\<rparr>)))"
proof -
  define n where "n = length gs"
  define q where "q = g_key (hd gs)"
  define \<kappa> where "\<kappa> = key_at gs"
  define x where "x = suffix_at gs"
  let ?I = "[0..<n]"
  have z: "zip gs (zip (map \<kappa> ?I) (map x ?I)) = map (\<lambda>i. (gs ! i, \<kappa> i, x i)) ?I" by (rule nth_equalityI) (simp_all add: n_def)
  have kx: "[(if Suc i < n then Fst (snds i (RecvVar q)) else lift_key (snds i (RecvVar q)) (g_local g)). (i, g) \<leftarrow> zip ?I gs] = map \<kappa> ?I"
    "map (\<lambda>i. ''_'' @ q @ ''_'' @ digits i) [1..<Suc n] = map x ?I"
    by (rule nth_equalityI; simp add: n_def \<kappa>_def x_def q_def key_at_def suffix_at_def Let_def del: digits.simps upt_Suc)+
  have es: "map (\<lambda>(g, \<kappa>, x). g_at g \<kappa> (map (\<lambda>y. (y, RecvVar (y @ x))) (recv_vars_of (g_local g))) []) (map (\<lambda>i. (gs ! i, \<kappa> i, x i)) ?I) = map (edge_at gs) ?I"
    by (simp add: edge_at_def recv_at_def \<kappa>_def x_def)
  have pl: "map (\<lambda>(g, \<kappa>, x). localize_pattern (g_dict g) \<kappa> (rename_recv_vars_pattern x (g_local g))) (map (\<lambda>i. (gs ! i, \<kappa> i, x i)) ?I) = map (pattern_at gs) ?I"
    by (simp add: pattern_at_def \<kappa>_def x_def)
  show ?thesis unfolding combine_def Let_def prod.case q_def[symmetric] n_def[symmetric] kx z es pl conj_def ..
qed

lemma combine_shape:
  assumes c: "combine (c, ds) gs = Some (ds', e)"
  obtains u extra \<sigma>s \<tau> lgs where "unify_all (map (pattern_at gs) [0..<length gs]) = Some (u, extra, \<sigma>s)"
    "lift_value id (snds (length gs - 1) (RecvVar (g_key (hd gs)))) u = (\<tau>, lgs)"
    "e_guard e = Conj ([substs (then_substs \<sigma> \<tau>) (e_guard e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map (edge_at gs) [0..<length gs])] @ extra @ lgs)"
    "e_post e = Conjoin [substs (then_substs \<sigma> \<tau>) (e_post e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map (edge_at gs) [0..<length gs])]"
    "ds' = map g_dict gs" "e_pattern e = Recv c (g_key (hd gs))"
    "gs \<noteq> [] \<Longrightarrow> e_src e = e_src (edge_at gs 0) \<and> e_dst e = e_dst (edge_at gs 0)"
proof -
  let ?I = "[0..<length gs]"
  note c' = c[unfolded combine_eq Let_def]
  from c' obtain u extra \<sigma>s where U: "unify_all (map (pattern_at gs) ?I) = Some (u, extra, \<sigma>s)" by (cases "unify_all (map (pattern_at gs) ?I)") auto
  obtain \<tau> lgs where L: "lift_value id (snds (length gs - 1) (RecvVar (g_key (hd gs)))) u = (\<tau>, lgs)" by (rule prod.exhaust)
  note r = c'[unfolded U option.case prod.case L option.inject prod.inject, THEN conjunct1] c'[unfolded U option.case prod.case L option.inject prod.inject, THEN conjunct2]
  have h: "hd (map (edge_at gs) ?I) = edge_at gs 0" if "gs \<noteq> []" using that by (simp add: hd_map)
  show thesis by (rule that[OF U L]) (simp_all add: r(1)[symmetric] r(2)[symmetric] h)
qed

(* i 番目の辺のキーの式は、i 番目のキーを読む。 *)
lemma key_at_value:
  assumes len: "length ks = length gs" and i: "i < length gs" and name: "pattern_name (g_local (gs ! i)) \<noteq> None" and fit: "fits cs (g_local (gs ! i)) vo"
    and M: "M (g_key (hd gs)) = Some (sync_value ks vo)"
  shows "denotes (key_at gs i) M a b = ks ! i"
proof -
  define n where "n = length gs"
  define q where "q = g_key (hd gs)"
  define ev where "ev = g_local (gs ! i)"
  have at: "denotes (RecvVar q) M a b = sync_value ks vo" using M by (simp add: recv_var q_def)
  have i: "i < n" using i by (simp add: n_def)
  have ks0: "ks \<noteq> []" "length ks = n" using i len by (auto simp: n_def)
  have sn: "denotes (snds i (RecvVar q)) M a b = sync_value (drop i ks) vo" by (rule snds_value[OF at]) (simp add: ks0(2) i)
  have F: "pattern_value ev = None \<longleftrightarrow> vo = None" and nt: "inner_pattern ev = ev"
    using fit name unfolding ev_def by (cases "g_local (gs ! i)"; auto simp: fits_def)+
  show ?thesis
  proof (cases "Suc i < n")
    case True
    then obtain k' ks' where d: "drop i ks = ks ! i # k' # ks'" using ks0(2) by (metis Cons_nth_drop_Suc Suc_lessD)
    have "denotes (snds i (RecvVar q)) M a b = pair (ks ! i) (sync_value (k' # ks') vo)" unfolding sn d by simp
    from fst[OF this] show ?thesis using True by (simp add: key_at_def Let_def q_def n_def)
  next
    case False
    hence i': "i = length ks - 1" using i ks0(2) by simp
    have g: "denotes (snds i (RecvVar q)) M a b = global_value (ks ! i) vo" unfolding sn unfolding i' by (rule last_value[OF ks0(1)])
    note kd = key_at_def[of gs i, unfolded Let_def if_not_P[OF False[unfolded n_def]] lift_key_def ev_def[symmetric] nt q_def[symmetric]]
    show ?thesis
    proof (cases vo)
      case None thus ?thesis using g F by (simp add: kd global_value_def)
    next
      case (Some a')
      have p: "denotes (snds i (RecvVar q)) M a b = pair (ks ! i) a'" using g by (simp add: Some global_value_def)
      have pv: "pattern_value ev \<noteq> None" using F Some by simp
      show ?thesis unfolding kd if_not_P[OF pv] by (rule fst[OF p])
    qed
  qed
qed

(* sync が選んだ辺 gs を組み合わせた辺は、キー ks と局所の値 vo のイベントで、gs のどの辺も同じ局所の値で遷移できるときに限り、遷移する。
   m' i は、i 番目の辺の式を読むときの受信変数の値である。 *)
theorem combine_correct:
  assumes c: "combine (c, ds) gs = Some (ds', e)" and ne: "gs \<noteq> []" and len: "length ks = length gs"
    and name: "\<And>i. i < length gs \<Longrightarrow> pattern_name (g_local (gs ! i)) = Some c"
    and fit: "\<And>i. i < length gs \<Longrightarrow> fits (cs i) (g_local (gs ! i)) vo"
    and ps: "\<And>i. i < length gs \<Longrightarrow> pattern_scoped (vs i) (g_local (gs ! i))"
    and pre: "\<And>i. i < length gs \<Longrightarrow> holds_inst (the (r (g_dict (gs ! i)))) (ks ! i) (\<rho> i) (set (vs i))"
  defines "m \<equiv> [g_key (hd gs) \<mapsto> sync_value ks vo]" and "agreed \<equiv> \<forall>i < length gs. sent (g_local (gs ! i)) (\<rho> i) vo"
  shows "\<exists>m'. (agreed \<longrightarrow> (\<forall>i < length gs. reads (g_dict (gs ! i)) (key_at gs i) (recv_at gs i) (g_local (gs ! i)) (m' i) (ks ! i) vo)) \<and>
    (guard_holds (e_guard e) m r \<longleftrightarrow> agreed \<and> (\<forall>i < length gs. guard_holds (e_guard (edge_at gs i)) (m' i) r)) \<and>
    (agreed \<longrightarrow> (\<forall>r'. denotes_post (e_post e) m r r' \<longleftrightarrow> (\<forall>i < length gs. denotes_post (e_post (edge_at gs i)) (m' i) r r')))"
proof -
  define n where "n = length gs"
  define q where "q = g_key (hd gs)"
  define w where "w = sync_value ks vo"
  define v where "v = the vo"
  define ev where "ev i = g_local (gs ! i)" for i
  define dn where "dn i = g_dict (gs ! i)" for i
  define x where "x i = suffix_at gs i" for i
  define \<kappa> where "\<kappa> i = key_at gs i" for i
  define \<sigma> where "\<sigma> i = recv_at gs i" for i
  define E where "E i = edge_at gs i" for i
  define P where "P i = pattern_at gs i" for i
  let ?I = "[0..<n]"
  have n0: "0 < n" using ne by (simp add: n_def)
  obtain u extra \<sigma>s \<tau> lgs where U: "unify_all (map P ?I) = Some (u, extra, \<sigma>s)" and L: "lift_value id (snds (n - 1) (RecvVar q)) u = (\<tau>, lgs)"
    and eg: "e_guard e = Conj ([substs (then_substs \<sigma> \<tau>) (e_guard e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map E ?I)] @ extra @ lgs)"
    and ep: "e_post e = Conjoin [substs (then_substs \<sigma> \<tau>) (e_post e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map E ?I)]"
    by (rule combine_shape[OF c]) (simp add: P_def[abs_def] E_def[abs_def] n_def q_def)
  have key: "denotes (\<kappa> i) M a b = ks ! i" if "M q = Some w" "i < n" for M a b i
    unfolding \<kappa>_def by (rule key_at_value[OF len _ _ fit]) (use that name in \<open>simp_all add: n_def q_def w_def\<close>)
  have ks0: "ks \<noteq> []" "length ks = n" using ne len by (auto simp: n_def)
  have F: "pattern_value (ev i) = None \<longleftrightarrow> vo = None" and nt: "inner_pattern (ev i) = ev i" "\<And>o'. ev i \<noteq> event_pattern_t.Tau o'" if "i < n" for i
    using fit[OF that[unfolded n_def]] name[OF that[unfolded n_def]] unfolding ev_def by (cases "g_local (gs ! i)"; auto simp: fits_def)+
  have at: "denotes (RecvVar q) M a b = sync_value ks vo" if "M q = Some w" for M a b using that by (simp add: recv_var w_def)
  have sn: "denotes (snds i (RecvVar q)) M a b = sync_value (drop i ks) vo" if "M q = Some w" "i < n" for M a b i
    by (rule snds_value[OF at[where M = M, OF that(1)]]) (simp add: len that(2)[unfolded n_def])
  have val: "denotes (Snd (snds (n - 1) (RecvVar q))) M a b = v" if "M q = Some w" "vo \<noteq> None" for M a b
  proof (rule snd)
    show "denotes (snds (n - 1) (RecvVar q)) M a b = pair (ks ! (n - 1)) v"
      using sn[where M = M and i = "n - 1" and a = a and b = b, OF that(1)] last_value[OF ks0(1), of vo] n0 that(2) unfolding ks0(2) by (auto simp: global_value_def v_def)
  qed
  have sd: "sends (P i) = map_option (\<lambda>e. localize (dn i) (\<kappa> i) (rename_recv_vars (x i) e)) (sends (ev i))"
    "recv_vars_of (P i) = map (\<lambda>y. y @ x i) (recv_vars_of (ev i))" "pattern_value (P i) = None \<longleftrightarrow> pattern_value (ev i) = None" if "i < n" for i
    using nt(2)[OF that] unfolding P_def pattern_at_def dn_def[symmetric] \<kappa>_def[symmetric] x_def[symmetric] ev_def[symmetric] localize_pattern_def rename_recv_vars_pattern_def by (cases "ev i"; simp)+
  have se: "scoped [] (vs i) [] a" if "i < n" "sends (ev i) = Some a" for i a
    using ps[OF that(1)[unfolded n_def]] that(2) nt(1)[OF that(1)] unfolding ev_def[symmetric] pattern_scoped_def by (cases "ev i") (auto simp: scoped_def)
  have fx: "fixed q w r (localize (dn i) (\<kappa> i) (rename_recv_vars (x i) a)) (denotes a Map.empty (\<rho> i) Map.empty)" if "i < n" "sends (ev i) = Some a" for i a
    unfolding fixed_def
  proof (intro allI impI)
    fix M s assume M: "M q = Some w"
    show "denotes (localize (dn i) (\<kappa> i) (rename_recv_vars (x i) a)) M r s = denotes a Map.empty (\<rho> i) Map.empty"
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
         settled q w r u \<and> q \<notin> set (recv_vars_of u) \<and> (pattern_value u = None \<longleftrightarrow> pattern_value (hd (map P ?I)) = None)"
    by (rule unify_all_admits[OF U]) (rule all)
  have mq: "m q = Some w" by (simp add: m_def q_def w_def)
  have ag: "(\<forall>p \<in> set (map P ?I). admits q w r v p) \<longleftrightarrow> agreed" unfolding agreed_def using ad by (auto simp: n_def ev_def)
  have hd: "pattern_value u = None \<longleftrightarrow> vo = None"
  proof -
    have "hd (map P ?I) = P 0" using n0 by (simp add: hd_map)
    thus ?thesis using A F[OF n0] sd(3)[OF n0] by simp
  qed
  have u: "settled q w r u" "q \<notin> set (recv_vars_of u)" using A by blast+
  have "pattern_name u = Some c" using unify_all_name[OF U] name[of 0] n0 F[OF n0] nt(1)[OF n0]
    by (simp add: hd_map P_def pattern_at_def localize_pattern_def rename_recv_vars_pattern_def n_def ev_def) (cases "g_local (gs ! 0)"; simp)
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
      have l: "\<tau> = [(y, Snd (snds (n - 1) (RecvVar q)))]" "lgs = []" using L unfolding 2 by simp_all
      have "vo \<noteq> None" using hd unfolding 2 by simp
      hence "denotes (Snd (snds (n - 1) (RecvVar q))) M r s = v" if "M q = Some w" for M s using val[where M = M, OF that] by blast
      thus ?thesis using u(2) unfolding l 2 gives_def admits_def by auto
    qed
  next
    case (Some a)
    have l: "\<tau> = []" "lgs = [Equal (Snd (snds (n - 1) (RecvVar q))) a]" "recv_vars_of u = []" "pattern_value u \<noteq> None" using L Some by (cases u; auto)+
    from u(1) Some obtain a' where a': "fixed q w r a a'" unfolding settled_def by blast
    have "vo \<noteq> None" using hd l(4) by blast
    hence f: "fixed q w r (Snd (snds (n - 1) (RecvVar q))) v" unfolding fixed_def using val by blast
    have "guard_holds (Equal (Snd (snds (n - 1) (RecvVar q))) a) m r \<longleftrightarrow> v = a'" by (rule fixed_guard[where M = m, OF f a' mq])
    moreover have "admits q w r v u \<longleftrightarrow> a' = v" unfolding admits_def Some using fixed_eq[OF a', of v] by simp
    ultimately show ?thesis unfolding l(1,2) by (auto simp: gives_def l(3))
  qed
  hence \<tau>: "gives q w r v (EvName []) \<tau> u" and lg: "(\<forall>g \<in> set lgs. guard_holds g m r) \<longleftrightarrow> admits q w r v u" by blast+
  have rest: "(\<forall>g \<in> set extra. guard_holds g m r) \<and> (\<forall>g \<in> set lgs. guard_holds g m r) \<longleftrightarrow> agreed"
    unfolding lg ag[symmetric] using A mq by blast
  define m' where "m' i = put r (then_substs (\<sigma>s ! i) \<tau>) m" for i
  have g: "length \<sigma>s = n \<and> (\<forall>i < n. gives q w r v (EvName []) (then_substs (\<sigma>s ! i) \<tau>) (P i))" if agreed
  proof -
    have "list_all2 (gives q w r v u) \<sigma>s (map P ?I)" using A that unfolding ag by blast
    hence "length \<sigma>s = n" "\<And>i. i < n \<Longrightarrow> gives q w r v u (\<sigma>s ! i) (P i)" by (auto simp: list_all2_conv_all_nth)
    thus ?thesis using gives_then[OF _ \<tau>] by blast
  qed
  have re: "reads (dn i) (\<kappa> i) (\<sigma> i) (ev i) (m' i) (ks ! i) vo" if a: agreed and i: "i < n" for i
  proof -
    have gi: "gives q w r v (EvName []) (then_substs (\<sigma>s ! i) \<tau>) (P i)" using g[OF a] i by blast
    have mq': "m' i q = Some w" unfolding m'_def put_key[OF gi] by (rule mq)
    have "\<exists>t. map_of (\<sigma> i) y = Some t \<and> (\<forall>r s. denotes (localize (dn i) (\<kappa> i) t) (m' i) r s = the vo)" if y: "y \<in> set (recv_vars_of (ev i))" for y
    proof -
      have "m' i (y @ x i) = Some v" unfolding m'_def using gives_put[where m = m, OF gi mq] y unfolding sd(2)[OF i] by simp
      thus ?thesis unfolding \<sigma>_def recv_at_def ev_def[symmetric] x_def[symmetric] map_of_same[OF y] by (simp add: localize_def recv_var v_def)
    qed
    thus ?thesis unfolding reads_def using key[where M = "m' i", OF mq' i] by blast
  qed
  have zi: "(\<forall>p \<in> set (zip \<sigma>s (map E ?I)). B p) \<longleftrightarrow> (\<forall>i < n. B (\<sigma>s ! i, E i))" if "length \<sigma>s = n" for B
  proof -
    have "zip \<sigma>s (map E ?I) = map (\<lambda>i. (\<sigma>s ! i, E i)) ?I" by (rule nth_equalityI) (simp_all add: that)
    thus ?thesis by auto
  qed
  have G: "guard_holds (e_guard e) m r \<longleftrightarrow> agreed \<and> (\<forall>i < n. guard_holds (e_guard (E i)) (m' i) r)"
  proof -
    have "guard_holds (e_guard e) m r \<longleftrightarrow> (\<forall>p \<in> set (zip \<sigma>s (map E ?I)). guard_holds (substs (then_substs (fst p) \<tau>) (e_guard (snd p))) m r) \<and> agreed"
      unfolding eg guard_conj set_append ball_Un rest by (auto simp: case_prod_beta)
    also have "\<dots> \<longleftrightarrow> agreed \<and> (\<forall>i < n. guard_holds (e_guard (E i)) (m' i) r)"
      using g unfolding m'_def by (cases agreed) (simp_all add: zi put_guard)
    finally show ?thesis .
  qed
  have O: "denotes_post (e_post e) m r r' \<longleftrightarrow> (\<forall>i < n. denotes_post (e_post (E i)) (m' i) r r')" if a: agreed for r'
  proof -
    have "denotes_post (e_post e) m r r' \<longleftrightarrow> (\<forall>p \<in> set (zip \<sigma>s (map E ?I)). denotes_post (substs (then_substs (fst p) \<tau>) (e_post (snd p))) m r r')"
      unfolding ep post_conjoin by (auto simp: case_prod_beta)
    also have "\<dots> \<longleftrightarrow> (\<forall>i < n. denotes_post (substs (then_substs (\<sigma>s ! i) \<tau>) (e_post (E i))) m r r')" using g[OF a] by (simp add: zi)
    also have "\<dots> \<longleftrightarrow> (\<forall>i < n. denotes_post (e_post (E i)) (m' i) r r')"
    proof -
      have "denotes_post (substs (then_substs (\<sigma>s ! i) \<tau>) (e_post (E i))) m r r' = denotes_post (e_post (E i)) (m' i) r r'" if "i < n" for i
        unfolding m'_def by (rule put_post_of[of q w r v "EvName []" _ "P i"]) (use g[OF a] that mq in auto)
      thus ?thesis by simp
    qed
    finally show ?thesis .
  qed
  show ?thesis using re G O unfolding n_def dn_def \<kappa>_def \<sigma>_def ev_def E_def by blast
qed

(* 名前が等しく、フィールドの有無もそろったイベントパターンは、単一化できる。 *)
lemma unify_all_some:
  assumes "ps \<noteq> []" and "\<And>p. p \<in> set ps \<Longrightarrow> pattern_name p = Some c \<and> (pattern_value p = None \<longleftrightarrow> b)"
  shows "\<exists>u gs \<sigma>s. unify_all ps = Some (u, gs, \<sigma>s) \<and> pattern_name u = Some c \<and> (pattern_value u = None \<longleftrightarrow> b)"
  using assms
proof (induction ps rule: unify_all.induct)
  case (3 e e' es)
  have "\<exists>u gs \<sigma>s. unify_all (e' # es) = Some (u, gs, \<sigma>s) \<and> pattern_name u = Some c \<and> (pattern_value u = None \<longleftrightarrow> b)"
    by (rule 3(1)) (simp_all add: 3(3))
  then obtain u gs \<sigma>s where u: "unify_all (e' # es) = Some (u, gs, \<sigma>s)" "pattern_name u = Some c" "pattern_value u = None \<longleftrightarrow> b" by blast
  have e: "pattern_name e = Some c" "pattern_value e = None \<longleftrightarrow> b" using 3(3)[of e] by simp_all
  have "\<exists>u' gs' \<sigma>a \<sigma>b. unify e u = Some (u', gs', \<sigma>a, \<sigma>b) \<and> pattern_name u' = Some c \<and> (pattern_value u' = None \<longleftrightarrow> b)"
    using u(2,3) e by (cases e; cases u) auto
  thus ?case using u(1) by auto
qed simp_all

lemma combine_some:
  assumes ne: "gs \<noteq> []" and name: "\<And>i. i < length gs \<Longrightarrow> pattern_name (g_local (gs ! i)) = Some c"
    and fit: "\<And>i. i < length gs \<Longrightarrow> fits (cs i) (g_local (gs ! i)) vo"
  shows "\<exists>ds' e. combine (c, ds) gs = Some (ds', e)"
proof -
  let ?P = "map (pattern_at gs) [0..<length gs]"
  have "\<exists>u gs' \<sigma>s. unify_all ?P = Some (u, gs', \<sigma>s) \<and> pattern_name u = Some c \<and> (pattern_value u = None \<longleftrightarrow> vo = None)"
  proof (rule unify_all_some)
    fix p assume "p \<in> set ?P"
    then obtain i where i: "i < length gs" "p = pattern_at gs i" by auto
    show "pattern_name p = Some c \<and> (pattern_value p = None \<longleftrightarrow> vo = None)"
      using name[OF i(1)] fit[OF i(1)] unfolding i(2) pattern_at_def localize_pattern_def rename_recv_vars_pattern_def
      by (cases "g_local (gs ! i)") (auto simp: fits_def)
  qed (use ne in simp)
  thus ?thesis unfolding combine_eq Let_def by (auto split: prod.split)
qed

lemma unify_dom: "unify p p' = Some (u, gs, \<sigma>, \<tau>) \<Longrightarrow> fst ` set \<sigma> \<subseteq> set (recv_vars_of p) \<and> fst ` set \<tau> \<subseteq> set (recv_vars_of p') \<and>
    set (recv_vars_of u) \<subseteq> set (recv_vars_of p) \<union> set (recv_vars_of p')"
  by (cases p; cases p') (auto split: if_splits)

lemma unify_all_dom: "unify_all ps = Some (u, gs, \<sigma>s) \<Longrightarrow> length \<sigma>s = length ps \<and> (\<forall>\<sigma> \<in> set \<sigma>s. fst ` set \<sigma> \<subseteq> (\<Union>p \<in> set ps. set (recv_vars_of p))) \<and>
    set (recv_vars_of u) \<subseteq> (\<Union>p \<in> set ps. set (recv_vars_of p))"
proof (induction ps arbitrary: u gs \<sigma>s rule: unify_all.induct)
  case (3 e e' es)
  let ?ps = "e' # es"
  let ?R = "\<Union>p \<in> set ?ps. set (recv_vars_of p)"
  from 3(2) obtain u0 gs0 \<sigma>0 gs' \<sigma>a \<sigma>b where a: "unify_all ?ps = Some (u0, gs0, \<sigma>0)" and b: "unify e u0 = Some (u, gs', \<sigma>a, \<sigma>b)"
    and s: "\<sigma>s = \<sigma>a # map (\<lambda>\<sigma>. then_substs \<sigma> \<sigma>b) \<sigma>0" by (auto split: option.splits)
  note i = 3(1)[OF a] and d = unify_dom[OF b]
  have R: "(\<Union>p \<in> set (e # ?ps). set (recv_vars_of p)) = set (recv_vars_of e) \<union> ?R" by (simp only: list.set(2) UN_insert)
  have t: "fst ` set (then_substs \<sigma> \<sigma>b) = fst ` set \<sigma> \<union> fst ` set \<sigma>b" for \<sigma> unfolding then_substs_def by force
  have "\<forall>\<sigma> \<in> set \<sigma>s. fst ` set \<sigma> \<subseteq> set (recv_vars_of e) \<union> ?R"
  proof
    fix \<sigma> assume "\<sigma> \<in> set \<sigma>s"
    then consider "\<sigma> = \<sigma>a" | \<sigma>' where "\<sigma>' \<in> set \<sigma>0" "\<sigma> = then_substs \<sigma>' \<sigma>b" unfolding s by auto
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
theorem combine_guards:
  assumes c: "combine (c, ds) gs = Some (ds', e)" and len: "length ks = length gs"
    and name: "\<And>i. i < length gs \<Longrightarrow> pattern_name (g_local (gs ! i)) = Some c"
    and fit: "\<And>i. i < length gs \<Longrightarrow> fits (cs i) (g_local (gs ! i)) vo"
    and g: "guard_holds (e_guard e) [g_key (hd gs) \<mapsto> sync_value ks vo] r" and i: "i < length gs"
  shows "\<exists>M. (\<forall>a b. denotes (key_at gs i) M a b = ks ! i) \<and> guard_holds (e_guard (edge_at gs i)) M r"
proof -
  let ?I = "[0..<length gs]" and ?q = "g_key (hd gs)" and ?m = "[g_key (hd gs) \<mapsto> sync_value ks vo]"
  obtain u extra \<sigma>s \<tau> lgs where U: "unify_all (map (pattern_at gs) ?I) = Some (u, extra, \<sigma>s)" and L: "lift_value id (snds (length gs - 1) (RecvVar ?q)) u = (\<tau>, lgs)"
    and eg: "e_guard e = Conj ([substs (then_substs \<sigma> \<tau>) (e_guard e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map (edge_at gs) ?I)] @ extra @ lgs)"
    by (rule combine_shape[OF c])
  let ?R = "\<Union>p \<in> set (map (pattern_at gs) ?I). set (recv_vars_of p)"
  let ?\<sigma> = "then_substs (\<sigma>s ! i) \<tau>"
  note d = unify_all_dom[OF U]
  have l: "i < length \<sigma>s" using d i by simp
  have nq: "?q \<notin> ?R"
  proof
    assume "?q \<in> ?R"
    then obtain j where j: "j < length gs" "?q \<in> set (recv_vars_of (pattern_at gs j))" by auto
    have "recv_vars_of (pattern_at gs j) = map (\<lambda>y. y @ suffix_at gs j) (recv_vars_of (g_local (gs ! j)))"
      using name[OF j(1)] unfolding pattern_at_def localize_pattern_def rename_recv_vars_pattern_def by (cases "g_local (gs ! j)") simp_all
    with j(2) obtain y where "?q = y @ suffix_at gs j" by auto
    thus False unfolding suffix_at_def using longer by metis
  qed
  have "fst ` set \<tau> \<subseteq> set (recv_vars_of u)" using L by (induction u rule: recv_vars_of.induct) auto
  hence t: "fst ` set \<tau> \<subseteq> ?R" by (rule subset_trans) (rule conjunct2[OF conjunct2[OF d]])
  have s: "fst ` set (\<sigma>s ! i) \<subseteq> ?R" by (rule bspec[OF conjunct1[OF conjunct2[OF d]] nth_mem[OF l]])
  have "fst ` set ?\<sigma> = fst ` set (\<sigma>s ! i) \<union> fst ` set \<tau>" unfolding then_substs_def by force
  hence "fst ` set ?\<sigma> \<subseteq> ?R" using Un_least[OF s t] by (simp only:)
  hence "?q \<notin> fst ` set ?\<sigma>" by (rule contra_subsetD) (rule nq)
  hence M: "put r ?\<sigma> ?m ?q = Some (sync_value ks vo)" by (simp add: put_other)
  have "(\<sigma>s ! i, edge_at gs i) \<in> set (zip \<sigma>s (map (edge_at gs) ?I))" 
  proof -
    have z: "zip \<sigma>s (map (edge_at gs) ?I) ! i = (\<sigma>s ! i, edge_at gs i)" "i < length (zip \<sigma>s (map (edge_at gs) ?I))" using l i by simp_all
    from nth_mem[OF z(2)] show ?thesis unfolding z(1) .
  qed
  hence "substs ?\<sigma> (e_guard (edge_at gs i)) \<in> set [substs (then_substs \<sigma> \<tau>) (e_guard e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map (edge_at gs) ?I)]"
    unfolding set_map by (rule rev_image_eqI) simp
  hence "guard_holds (substs ?\<sigma> (e_guard (edge_at gs i))) ?m r" using g unfolding eg guard_conj set_append ball_Un by blast
  hence "guard_holds (e_guard (edge_at gs i)) (put r ?\<sigma> ?m) r" unfolding put_guard .
  moreover have "denotes (key_at gs i) (put r ?\<sigma> ?m) a b = ks ! i" for a b
    by (rule key_at_value[where gs = gs and i = i and ks = ks and M = "put r ?\<sigma> ?m", OF len i _ fit[OF i] M]) (simp add: name[OF i])
  ultimately show ?thesis by blast
qed

end

section \<open>持ち上げる前の辺\<close>

context ist_local begin

context
  fixes r r' :: "'v env" and D D' :: 'v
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
  "inst_step k a \<longleftrightarrow> local_step L (permits r k) (inst L D k) a (inst L D' k) \<and> (\<forall>i. i \<noteq> k \<longrightarrow> lookup D' i = lookup D i)"

(* 持ち上げる前の辺 g は、局所の遷移元の条件 PRE、局所のガード gd、局所の事後条件 POST で書ける。 *)
definition means :: "gen_edge \<Rightarrow> var_name list \<Rightarrow> ('v \<Rightarrow> bool) \<Rightarrow> ist \<Rightarrow> ('v \<Rightarrow> 'v env \<Rightarrow> bool) \<Rightarrow> bool" where
  "means g vs PRE gd POST \<longleftrightarrow> g_dict g = d \<and> g_local g \<in> set (local_patterns L) \<and> pattern_scoped vs (g_local g) \<and>
     (\<forall>k. PRE k \<longrightarrow> holds_inst (the (r d)) k (now D k) (set vs)) \<and>
     (\<forall>\<kappa> \<sigma> m k. (\<forall>a b. denotes \<kappa> m a b = k) \<longrightarrow> guard_holds (e_guard (g_at g \<kappa> \<sigma> [])) m r \<longrightarrow> PRE k) \<and>
     (\<forall>\<kappa> \<sigma> m k vo. reads d \<kappa> \<sigma> (g_local g) m k vo \<longrightarrow> fits cs (g_local g) vo \<longrightarrow> sent (g_local g) (now D k) vo \<longrightarrow> PRE k \<longrightarrow>
        (guard_holds (e_guard (g_at g \<kappa> \<sigma> [])) m r \<longleftrightarrow> permits r k (g_local g) vo \<and> guard_holds gd (received (g_local g) vo) (now D k)) \<and>
        (denotes_post (e_post (g_at g \<kappa> \<sigma> [])) m r r' \<longleftrightarrow> POST k (received (g_local g) vo)))"

lemma one_means:
  assumes ev: "ev \<in> set (local_patterns L)" and ps: "pattern_scoped vs ev" and g: "scoped (recv_vars_of ev) vs [] gd"
    and h: "\<And>k. PRE k \<Longrightarrow> holds_inst (the (r d)) k (now D k) (set vs)"
    and pre: "\<And>\<kappa> m k. denotes_value \<kappa> m r = k \<Longrightarrow> guard_holds (pre \<kappa>) m r \<longleftrightarrow> PRE k"
    and post: "\<And>\<kappa> \<sigma> m k vo. reads d \<kappa> \<sigma> ev m k vo \<Longrightarrow> PRE k \<Longrightarrow> denotes_post (post \<kappa> \<sigma>) m r r' \<longleftrightarrow> POST k (received ev vo)"
  shows "means (lift_one j p cons nm ev gd pre post keeps) vs PRE gd POST"
proof -
  let ?g = "lift_one j p cons nm ev gd pre post keeps"
  have l: "g_local ?g = ev" "g_dict ?g = d" unfolding lift_one_def Let_def by simp_all
  let ?loc = "\<lambda>\<kappa> \<sigma> t. localize d \<kappa> (substs \<sigma> t)"
  let ?cs = "\<lambda>\<kappa> \<sigma>. concat [(case constrain_guard (?loc \<kappa> \<sigma>) [(a, \<kappa>)] f c ev of Some c' \<Rightarrow> [c'] | None \<Rightarrow> []). (a, f, c) \<leftarrow> cons]"
  have e: "e_guard (g_at ?g \<kappa> \<sigma> []) = Conj ([pre \<kappa>, ?loc \<kappa> \<sigma> gd] @ [] @ ?cs \<kappa> \<sigma>)" "e_post (g_at ?g \<kappa> \<sigma> []) = post \<kappa> \<sigma>" for \<kappa> \<sigma>
    unfolding lift_one_def Let_def conj_def by simp_all
  have c: "(\<forall>g \<in> set (?cs \<kappa> \<sigma>). guard_holds g m r) \<longleftrightarrow>
      (\<forall>(a, f, g) \<in> set cons. case constrain_guard (?loc \<kappa> \<sigma>) [(a, \<kappa>)] f g ev of None \<Rightarrow> True | Some g' \<Rightarrow> guard_holds g' m r)" for m \<kappa> \<sigma>
    by (simp add: case_prod_beta split: option.split) (metis option.exhaust)
  have G: "guard_holds (e_guard (g_at ?g \<kappa> \<sigma> [])) m r \<longleftrightarrow> guard_holds (pre \<kappa>) m r \<and> guard_holds (?loc \<kappa> \<sigma> gd) m r \<and>
      (\<forall>(a, f, g) \<in> set cons. case constrain_guard (?loc \<kappa> \<sigma>) [(a, \<kappa>)] f g ev of None \<Rightarrow> True | Some g' \<Rightarrow> guard_holds g' m r)" for \<kappa> \<sigma> m
    unfolding e guard_conj set_append ball_Un c by simp
  show ?thesis unfolding means_def l
  proof (intro conjI allI impI)
    fix \<kappa> \<sigma> m k assume "\<forall>a b. denotes \<kappa> m a b = k" "guard_holds (e_guard (g_at ?g \<kappa> \<sigma> [])) m r"
    thus "PRE k" unfolding G using pre[of \<kappa> m k] by blast
  next
    fix \<kappa> \<sigma> m k vo assume a: "reads d \<kappa> \<sigma> ev m k vo" "fits cs ev vo" "sent ev (now D k) vo" "PRE k"
    show "guard_holds (e_guard (g_at ?g \<kappa> \<sigma> [])) m r \<longleftrightarrow> permits r k ev vo \<and> guard_holds gd (received ev vo) (now D k)"
      unfolding G local_guards[where r = r, OF a(1-3) h[OF a(4)] ps g] using pre[OF reads_key[OF a(1)]] a(4) by blast
    show "denotes_post (e_post (g_at ?g \<kappa> \<sigma> [])) m r r' \<longleftrightarrow> POST k (received ev vo)" unfolding e by (rule post[OF a(1,4)])
  qed (use ev ps h in blast)+
qed

abbreviation "start_gen j i \<equiv> lift_one j p cons (ls_name i) (ls_pattern i) (ls_guard i)
      (\<lambda>k. Absent (PreVar d) k) (\<lambda>k \<sigma>. put_inst d k (ls_dst i) (substs \<sigma> (ls_post i))) False"
abbreviation "edge_gen j i \<equiv> lift_one j p cons (e_name i) (e_pattern i) (e_guard i)
      (\<lambda>k. AtLocal (PreVar d) k (e_src i)) (\<lambda>k \<sigma>. put_inst d k (e_dst i) (substs \<sigma> (e_post i))) (e_src i = e_dst i \<and> e_writes i = Some [])"
abbreviation "end_gen j i \<equiv> lift_one j p cons (le_name i) (le_pattern i) (le_guard i)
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
  show "denotes_post (put_inst d \<kappa> (ls_dst i) (substs \<sigma> (ls_post i))) m r r' \<longleftrightarrow> moves D D' k (ls_dst i) (ls_post i) (received (ls_pattern i) vo)"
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
  show "denotes_post (put_inst d \<kappa> (e_dst i) (substs \<sigma> (e_post i))) m r r' \<longleftrightarrow> moves D D' k (e_dst i) (e_post i) (received (e_pattern i) vo)"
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
definition moves_by :: "gen_edge \<Rightarrow> ('v \<Rightarrow> bool) \<Rightarrow> ist \<Rightarrow> ('v \<Rightarrow> 'v env \<Rightarrow> bool) \<Rightarrow> 'v \<Rightarrow> 'v option \<Rightarrow> bool" where
  "moves_by g PRE gd POST k vo \<longleftrightarrow> PRE k \<and> fits cs (g_local g) vo \<and> sent (g_local g) (now D k) vo \<and> permits r k (g_local g) vo \<and>
     guard_holds gd (received (g_local g) vo) (now D k) \<and> POST k (received (g_local g) vo)"

lemma gens_split: "g \<in> set (lift_local j p cons L) \<longleftrightarrow>
    (\<exists>i \<in> set (l_starts L). g = start_gen j i) \<or> (\<exists>i \<in> set (l_edges L). g = edge_gen j i) \<or> (\<exists>i \<in> set (l_ends L). g = end_gen j i)"
  unfolding lift_local_def Let_def set_append set_map by blast

lemma gen_local: "g_local (start_gen j i) = ls_pattern i" "g_local (edge_gen j i') = e_pattern i'" "g_local (end_gen j i'') = le_pattern i''"
  unfolding lift_one_def Let_def by simp_all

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
  have s: "acts r k (ls_pattern i) (now D k) (ls_guard i) ((=) a) B \<longleftrightarrow> (\<exists>vo. fits cs (ls_pattern i) vo \<and> sent (ls_pattern i) (now D k) vo \<and> a = shape (ls_pattern i) vo \<and>
      permits r k (ls_pattern i) vo \<and> guard_holds (ls_guard i) (received (ls_pattern i) vo) (now D k) \<and> B (received (ls_pattern i) vo))"
    if i: "i \<in> set (l_starts L)" and n: "lookup D k = None" for i B
  proof (rule acts_fits)
    show "ls_pattern i \<in> set (local_patterns L)" using i by (simp add: local_patterns_def)
    show "fits cs (ls_pattern i) vo" if "sent (ls_pattern i) (now D k) vo" "pattern_value (inner_pattern (ls_pattern i)) \<noteq> None" "recv_vars_of (ls_pattern i) = []" for vo
      using starts[OF i] that unfolding inst_here(3)[OF n] by blast
  qed
  have e: "acts r k (e_pattern i) (now D k) (e_guard i) ((=) a) B \<longleftrightarrow> (\<exists>vo. fits cs (e_pattern i) vo \<and> sent (e_pattern i) (now D k) vo \<and> a = shape (e_pattern i) vo \<and>
      permits r k (e_pattern i) vo \<and> guard_holds (e_guard i) (received (e_pattern i) vo) (now D k) \<and> B (received (e_pattern i) vo))"
    if i: "i \<in> set (l_edges L)" and n: "\<exists>u. lookup D k = Some (pair (state_value (e_src i)) u)" for i B
  proof (rule acts_fits)
    show "e_pattern i \<in> set (local_patterns L)" using i by (simp add: local_patterns_def)
    show "fits cs (e_pattern i) vo" if "sent (e_pattern i) (now D k) vo" "pattern_value (inner_pattern (e_pattern i)) \<noteq> None" "recv_vars_of (e_pattern i) = []" for vo
      using edges[OF i] that inst_here(4)[OF n] by blast
  qed
  have t: "acts r k (le_pattern i) (now D k) (le_guard i) ((=) a) B \<longleftrightarrow> (\<exists>vo. fits cs (le_pattern i) vo \<and> sent (le_pattern i) (now D k) vo \<and> a = shape (le_pattern i) vo \<and>
      permits r k (le_pattern i) vo \<and> guard_holds (le_guard i) (received (le_pattern i) vo) (now D k) \<and> B (received (le_pattern i) vo))"
    if i: "i \<in> set (l_ends L)" and n: "\<exists>u. lookup D k = Some (pair (state_value (le_src i)) u)" for i B
  proof (rule acts_fits)
    show "le_pattern i \<in> set (local_patterns L)" using i by (simp add: local_patterns_def)
    show "fits cs (le_pattern i) vo" if "sent (le_pattern i) (now D k) vo" "pattern_value (inner_pattern (le_pattern i)) \<noteq> None" "recv_vars_of (le_pattern i) = []" for vo
      using ends[OF i] that inst_here(4)[OF n] by blast
  qed
  have "inst_step k a \<longleftrightarrow> (\<exists>b. b \<noteq> event.Tick \<and> a = b \<and> local_step L (permits r k) (inst L D k) b (inst L D' k) \<and> (\<forall>i. i \<noteq> k \<longrightarrow> lookup D' i = lookup D i))"
    unfolding inst_step_def using a by blast
  thus ?thesis unfolding inst_here(7)[where A = "(=) a"] moves_by_def gen_local using s e t by (simp cong: bex_cong conj_cong) blast
qed

(* 持ち上げる前の辺の意味と、その遷移が局所の遷移であること。 *)
theorem gen_sound:
  assumes g: "g \<in> set (lift_local j p cons L)"
  shows "\<exists>vs PRE gd POST. means g vs PRE gd POST \<and> (\<forall>k \<in> K. \<forall>vo. moves_by g PRE gd POST k vo \<longrightarrow> inst_step k (shape (g_local g) vo))"
proof -
  have nt: "shape (g_local g) vo \<noteq> event.Tick" if "g_local g \<in> set (local_patterns L)" for vo by (rule shape_not_tick[OF patterns[OF that]])
  from g[unfolded gens_split] show ?thesis
  proof (elim disjE bexE)
    fix i assume i: "i \<in> set (l_starts L)" and e: "g = start_gen j i"
    have "g_local g \<in> set (local_patterns L)" using i unfolding e gen_local by (simp add: local_patterns_def)
    note n = nt[OF this]
    show ?thesis unfolding e using start_means[OF i, of j] i inst_step_gens[OF n[unfolded e gen_local], where j = j] unfolding gen_local by blast
  next
    fix i assume i: "i \<in> set (l_edges L)" and e: "g = edge_gen j i"
    have "g_local g \<in> set (local_patterns L)" using i unfolding e gen_local by (simp add: local_patterns_def)
    note n = nt[OF this]
    show ?thesis unfolding e using edge_means[OF i, of j] i inst_step_gens[OF n[unfolded e gen_local], where j = j] unfolding gen_local by blast
  next
    fix i assume i: "i \<in> set (l_ends L)" and e: "g = end_gen j i"
    have "g_local g \<in> set (local_patterns L)" using i unfolding e gen_local by (simp add: local_patterns_def)
    note n = nt[OF this]
    show ?thesis unfolding e using end_means[OF i, of j] i inst_step_gens[OF n[unfolded e gen_local], where j = j] unfolding gen_local by blast
  qed
qed

theorem gen_complete:
  assumes s: "inst_step k a" and a: "a \<noteq> event.Tick"
  shows "k \<in> K \<and> (\<exists>g \<in> set (lift_local j p cons L). \<exists>vs PRE gd POST vo. means g vs PRE gd POST \<and> moves_by g PRE gd POST k vo \<and> a = shape (g_local g) vo)"
proof -
  note h = s[unfolded inst_step_gens[OF a, where j = j]]
  from conjunct2[OF h] have "\<exists>g \<in> set (lift_local j p cons L). \<exists>vs PRE gd POST vo. means g vs PRE gd POST \<and> moves_by g PRE gd POST k vo \<and> a = shape (g_local g) vo"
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

lemma choices_all2: "gs \<in> set (choices xss) \<longleftrightarrow> list_all2 (\<lambda>g xs. g \<in> set xs) gs xss"
  by (induction xss arbitrary: gs) (auto simp: list_all2_Cons2)

section \<open>sync の辺の遷移\<close>

(* 1つの親の状態 par で動く、辞書の族。辞書 d の promote は P d、局所の図は LL d、promote の状態は J d である。 *)
locale ist_dicts = ist_builtin denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post
    denotes is_true pair state_value field lookup
  for denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of denotes_post
    and denotes is_true pair state_value field lookup +
  fixes P :: "dict_name \<Rightarrow> promote" and LL :: "dict_name \<Rightarrow> local_model" and Q I :: "dict_name \<Rightarrow> ty" and us :: "var_name list"
    and J :: "dict_name \<Rightarrow> state_id" and par :: state_id and dicts :: "dict_name list"
  assumes each: "d \<in> set dicts \<Longrightarrow> ist_local denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post
      denotes is_true pair state_value field lookup (P d) (LL d) (Q d) (I d) us"
    and places: "d \<in> set dicts \<Longrightarrow> p_dict (P d) = d \<and> p_parent (P d) = par"
begin

abbreviation "keys d \<equiv> denotes_type (p_id_type (P d))"
abbreviation "gens_of d \<equiv> lift_local (J d) (P d) (map (\<lambda>(f, g). (p_id_param (P d), f, g)) (p_constrains (P d))) (LL d)"

(* 辞書 d の constrain が、キー k のインスタンスの遷移を許す条件。 *)
definition may :: "dict_name \<Rightarrow> 'v env \<Rightarrow> 'v \<Rightarrow> event_pattern \<Rightarrow> 'v option \<Rightarrow> bool" where
  "may d r k ev vo \<longleftrightarrow> (\<forall>(f, g) \<in> set (p_constrains (P d)). allows (p_id_param (P d)) k r f g ev vo)"

(* 辞書 d のキー k のインスタンスだけが、局所のイベント a で動く。 *)
definition dict_step :: "dict_name \<Rightarrow> 'v env \<Rightarrow> 'v \<Rightarrow> (chan_name \<times> 'v option) event \<Rightarrow> 'v env \<Rightarrow> bool" where
  "dict_step d r k a r' \<longleftrightarrow> local_step (LL d) (may d r k) (inst (LL d) (the (r d)) k) a (inst (LL d) (the (r' d)) k) \<and>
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
  interpret L: ist_local denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post denotes is_true pair state_value field lookup
    "P d" "LL d" "Q d" "I d" us by (rule each[OF d])
  fix ev' assume e': "ev' \<in> set (local_patterns (LL d))" "pattern_name ev' = Some c"
  have i: "inner_pattern ev = ev" "inner_pattern ev' = ev'"
    using e(2) apply (cases ev; simp) using e'(2) by (cases ev'; simp)
  have "pattern_value ev \<noteq> None \<longleftrightarrow> pattern_value ev' \<noteq> None"
    using L.channels(2)[OF e(1), unfolded i, OF e(2)] L.channels(2)[OF e'(1), unfolded i, OF e'(2)] by blast
  thus "fits (l_channels (LL d)) ev' vo" using e(2,3) e'(2) unfolding fits_def i by auto
qed

lemma shape_visible: "proper ev \<Longrightarrow> shape ev vo = Visible (c, vo') \<longleftrightarrow> pattern_name ev = Some c \<and> vo' = vo"
  by (cases "(ev, vo)" rule: shape.cases) (auto simp: proper_def)

(* 持ち上げる前の辺 g についての、キー k と値 vo での意味をまとめたもの。A は前提となる遷移元の条件である。 *)
lemma edge_facts:
  assumes d: "d \<in> set dicts" and T: "typed d r" "typed d r'" and g: "g \<in> set (gens_of d)" "pattern_name (g_local g) = Some c"
  shows "\<exists>vs PRE \<rho>. g_dict g = d \<and> pattern_scoped vs (g_local g) \<and> g_local g \<in> set (local_patterns (LL d)) \<and>
    (\<forall>k. PRE k \<longrightarrow> holds_inst (the (r d)) k (\<rho> k) (set vs)) \<and>
    (\<forall>\<kappa> \<sigma> m k. (\<forall>a b. denotes \<kappa> m a b = k) \<longrightarrow> guard_holds (e_guard (g_at g \<kappa> \<sigma> [])) m r \<longrightarrow> PRE k) \<and>
    (\<forall>\<kappa> \<sigma> m k vo. reads d \<kappa> \<sigma> (g_local g) m k vo \<longrightarrow> fits (l_channels (LL d)) (g_local g) vo \<longrightarrow> sent (g_local g) (\<rho> k) vo \<longrightarrow> PRE k \<longrightarrow> k \<in> keys d \<longrightarrow>
       guard_holds (e_guard (g_at g \<kappa> \<sigma> [])) m r \<longrightarrow> denotes_post (e_post (g_at g \<kappa> \<sigma> [])) m r r' \<longrightarrow> dict_step d r k (Visible (c, vo)) r')"
proof -
  interpret L: ist_local denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post denotes is_true pair state_value field lookup
    "P d" "LL d" "Q d" "I d" us by (rule each[OF d])
  have p: "p_dict (P d) = d" using places[OF d] by blast
  from T obtain D D' where D: "r d = Some D" "D \<in> denotes_type (TyDict (p_id_type (P d)) (TyTuple (Q d) (I d)))"
    "r' d = Some D'" "D' \<in> denotes_type (TyDict (p_id_type (P d)) (TyTuple (Q d) (I d)))" unfolding typed_def by blast
  have X: "r (p_dict (P d)) = Some D" "r' (p_dict (P d)) = Some D'" using D(1,3) p by simp_all
  note N = X(1) D(2) X(2) D(4)
  from L.gen_sound[where r = r and r' = r' and D = D and D' = D' and j = "J d", OF N g(1)]
  obtain vs PRE gd POST where m: "L.means r r' D g vs PRE gd POST"
    and s: "\<And>k vo. k \<in> keys d \<Longrightarrow> L.moves_by r D g PRE gd POST k vo \<Longrightarrow> L.inst_step r D D' k (shape (g_local g) vo)" by blast
  note m' = m[unfolded L.means_def[where r = r and r' = r' and D = D and D' = D', OF N] p]
  show ?thesis
  proof (rule exI[of _ vs], rule exI[of _ PRE], rule exI[of _ "L.now D"], intro conjI)
    show "g_dict g = d" "pattern_scoped vs (g_local g)" "g_local g \<in> set (local_patterns (LL d))" "\<forall>k. PRE k \<longrightarrow> holds_inst (the (r d)) k (L.now D k) (set vs)"
      "\<forall>\<kappa> \<sigma> m k. (\<forall>a b. denotes \<kappa> m a b = k) \<longrightarrow> guard_holds (e_guard (g_at g \<kappa> \<sigma> [])) m r \<longrightarrow> PRE k" using m' by blast+
    show "\<forall>\<kappa> \<sigma> m k vo. reads d \<kappa> \<sigma> (g_local g) m k vo \<longrightarrow> fits (l_channels (LL d)) (g_local g) vo \<longrightarrow> sent (g_local g) (L.now D k) vo \<longrightarrow> PRE k \<longrightarrow> k \<in> keys d \<longrightarrow>
       guard_holds (e_guard (g_at g \<kappa> \<sigma> [])) m r \<longrightarrow> denotes_post (e_post (g_at g \<kappa> \<sigma> [])) m r r' \<longrightarrow> dict_step d r k (Visible (c, vo)) r'"
    proof (intro allI impI)
      fix \<kappa> \<sigma> m k vo
      assume a: "reads d \<kappa> \<sigma> (g_local g) m k vo" "fits (l_channels (LL d)) (g_local g) vo" "sent (g_local g) (L.now D k) vo" "PRE k" "k \<in> keys d"
        "guard_holds (e_guard (g_at g \<kappa> \<sigma> [])) m r" "denotes_post (e_post (g_at g \<kappa> \<sigma> [])) m r r'"
      have "L.moves_by r D g PRE gd POST k vo"
        unfolding L.moves_by_def[where r = r and r' = r' and D = D and D' = D', OF N] using a m' by blast
      from s[OF a(5) this] have "L.inst_step r D D' k (Visible (c, vo))"
        using shape_visible[OF L.patterns[of "g_local g"], of vo c vo] m' g(2) by simp
      thus "dict_step d r k (Visible (c, vo)) r'"
        unfolding L.inst_step_def[where r = r and r' = r' and D = D and D' = D', OF N] dict_step_def D(1,3) option.sel
        by (simp add: L.permits_def[abs_def] may_def[abs_def])
    qed
  qed
qed

lemma step_edge:
  assumes d: "d \<in> set dicts" and T: "typed d r" "typed d r'" and s: "dict_step d r k (Visible (c, vo)) r'"
  shows "k \<in> keys d \<and> (\<exists>g \<in> set (gens_of d). \<exists>vs \<rho>. pattern_name (g_local g) = Some c \<and> g_dict g = d \<and> pattern_scoped vs (g_local g) \<and> g_local g \<in> set (local_patterns (LL d)) \<and>
     fits (l_channels (LL d)) (g_local g) vo \<and> sent (g_local g) \<rho> vo \<and> holds_inst (the (r d)) k \<rho> (set vs) \<and>
     (\<forall>\<kappa> \<sigma> m. reads d \<kappa> \<sigma> (g_local g) m k vo \<longrightarrow> guard_holds (e_guard (g_at g \<kappa> \<sigma> [])) m r \<and> denotes_post (e_post (g_at g \<kappa> \<sigma> [])) m r r'))"
proof -
  interpret L: ist_local denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post denotes is_true pair state_value field lookup
    "P d" "LL d" "Q d" "I d" us by (rule each[OF d])
  have p: "p_dict (P d) = d" using places[OF d] by blast
  from T obtain D D' where D: "r d = Some D" "D \<in> denotes_type (TyDict (p_id_type (P d)) (TyTuple (Q d) (I d)))"
    "r' d = Some D'" "D' \<in> denotes_type (TyDict (p_id_type (P d)) (TyTuple (Q d) (I d)))" unfolding typed_def by blast
  have X: "r (p_dict (P d)) = Some D" "r' (p_dict (P d)) = Some D'" using D(1,3) p by simp_all
  note N = X(1) D(2) X(2) D(4)
  have "L.inst_step r D D' k (Visible (c, vo))"
    using s unfolding L.inst_step_def[where r = r and r' = r' and D = D and D' = D', OF N] dict_step_def D(1,3) option.sel
    by (simp add: L.permits_def[abs_def] may_def[abs_def])
  from L.gen_complete[where r = r and r' = r' and D = D and D' = D' and j = "J d", OF N this]
  obtain g vs PRE gd POST vo' where k: "k \<in> keys d" and g: "g \<in> set (gens_of d)" and m: "L.means r r' D g vs PRE gd POST" and b: "L.moves_by r D g PRE gd POST k vo'"
    and sh: "Visible (c, vo) = shape (g_local g) vo'" by blast
  note m' = m[unfolded L.means_def[where r = r and r' = r' and D = D and D' = D', OF N] p]
  note b' = b[unfolded L.moves_by_def[where r = r and r' = r' and D = D and D' = D', OF N]]
  have ev: "g_local g \<in> set (local_patterns (LL d))" using m' by blast
  have n: "pattern_name (g_local g) = Some c" "vo' = vo" using shape_visible[OF L.patterns[OF ev], of vo' c vo] sh by auto
  have "\<forall>\<kappa> \<sigma> m. reads d \<kappa> \<sigma> (g_local g) m k vo \<longrightarrow> guard_holds (e_guard (g_at g \<kappa> \<sigma> [])) m r \<and> denotes_post (e_post (g_at g \<kappa> \<sigma> [])) m r r'"
    using m' b' unfolding n(2) by blast
  moreover have "holds_inst (the (r d)) k (L.now D k) (set vs)" using m' b' by blast
  ultimately show ?thesis using k g n(1) ev m' b' unfolding n(2)
    by (intro conjI bexI[of _ g] exI[of _ vs] exI[of _ "L.now D k"]) blast+
qed

(* 組み合わせた辺は、親の状態の中の辺であり、書き換える辞書は同期する辞書である。 *)
lemma combined_ends:
  assumes ds: "ds \<noteq> []" "set ds \<subseteq> set dicts" and len: "length gs = length ds"
    and g: "\<forall>i < length ds. gs ! i \<in> set (gens_of (ds ! i)) \<and> pattern_name (g_local (gs ! i)) = Some c" and C: "combine (c, ds) gs = Some (ds', e)"
  shows "e_src e = par \<and> e_dst e = par \<and> ds' = ds \<and> e_pattern e = Recv c (g_key (hd gs))"
proof -
  have ne: "gs \<noteq> []" using ds(1) len by auto
  have gd: "g_dict (gs ! i) = ds ! i \<and> e_src (edge_at gs i) = par \<and> e_dst (edge_at gs i) = par" if i: "i < length ds" for i
  proof -
    have "ds ! i \<in> set dicts" using ds(2) i by auto
    thus ?thesis using g[rule_format, OF i] places unfolding edge_at_def lift_local_def lift_one_def Let_def by auto
  qed
  have "map g_dict gs = ds" by (rule nth_equalityI) (use len gd in auto)
  thus ?thesis using combine_shape[OF C] gd[of 0] ds(1) ne by (metis length_greater_0_conv)
qed

(* 辞書の列 ds を同期する sync の辺の遷移は、どの辞書でも1つのキーのインスタンスが、同じ局所のイベントで同時に動く遷移である。
   大局のイベントは、キーの列 ks と局所の値 vo の入れ子の組をフィールドの値にもつ。 *)
theorem sync_fires:
  assumes ds: "ds \<noteq> []" "set ds \<subseteq> set dicts"
    and dom: "dom r = set (state_vars sts par)" "dom r' = set (state_vars sts par)"
    and T: "\<And>d. d \<in> set ds \<Longrightarrow> typed d r \<and> typed d r'"
    and ch: "\<And>w. carries (m_channels N) c w \<longleftrightarrow> (\<exists>ks vo. length ks = length ds \<and> (\<forall>i < length ds. ks ! i \<in> keys (ds ! i) \<and> fits_name (ds ! i) c vo) \<and> w = sync_value ks vo)"
  shows "(\<exists>gs ds' e. length gs = length ds \<and> (\<forall>i < length ds. gs ! i \<in> set (gens_of (ds ! i)) \<and> pattern_name (g_local (gs ! i)) = Some c) \<and>
      combine (c, ds) gs = Some (ds', e) \<and> fires N (finish sts (ds', e)) (q, r) b (q', r')) \<longleftrightarrow>
    q = par \<and> q' = par \<and> (\<exists>ks vo. length ks = length ds \<and> b = Visible (c, Some (sync_value ks vo)) \<and>
      (\<forall>i < length ds. dict_step (ds ! i) r (ks ! i) (Visible (c, vo)) r') \<and> (\<forall>v. v \<notin> set ds \<longrightarrow> r' v = r v))"
    (is "?L \<longleftrightarrow> ?R")
proof -
  let ?n = "length ds"
  have di: "ds ! i \<in> set dicts" "ds ! i \<in> set ds" if "i < ?n" for i using ds(2) that by auto
  have fin: "fires N (finish sts (ds, e)) (q, r) b (q', r') \<longleftrightarrow> q = par \<and> q' = par \<and> (\<exists>w. carries (m_channels N) c w \<and> b = Visible (c, Some w) \<and>
      guard_holds (e_guard e) [k0 \<mapsto> w] r \<and> denotes_post (e_post e) [k0 \<mapsto> w] r r' \<and> (\<forall>v. v \<notin> set ds \<longrightarrow> r' v = r v))"
    if e: "e_src e = par" "e_dst e = par" "e_pattern e = Recv c k0" for e k0
  proof -
    have f: "e_src (finish sts (ds, e)) = par" "e_dst (finish sts (ds, e)) = par" "e_pattern (finish sts (ds, e)) = Recv c k0" "e_guard (finish sts (ds, e)) = e_guard e"
      unfolding finish_def Let_def by (simp_all add: e)
    have po: "denotes_post (e_post (finish sts (ds, e))) m r r' \<longleftrightarrow> denotes_post (e_post e) m r r' \<and> (\<forall>v. v \<notin> set ds \<longrightarrow> r' v = r v)" for m
    proof -
      have "(\<forall>v \<in> dom r - set ds. r' v = r v) \<longleftrightarrow> (\<forall>v. v \<notin> set ds \<longrightarrow> r' v = r v)" using dom by (metis DiffE DiffI domIff)
      thus ?thesis using finish_post[of sts e r r' ds m] dom unfolding e by simp
    qed
    show ?thesis unfolding fires_def fst_conv snd_conv f po recv_events carries_def by blast
  qed
  show ?thesis
  proof
    assume ?L
    then obtain gs ds' e where len: "length gs = ?n" and g: "\<forall>i < ?n. gs ! i \<in> set (gens_of (ds ! i)) \<and> pattern_name (g_local (gs ! i)) = Some c"
      and C: "combine (c, ds) gs = Some (ds', e)" and F: "fires N (finish sts (ds', e)) (q, r) b (q', r')" by blast
    note se = combined_ends[OF ds len g C]
    from F se fin[of e "g_key (hd gs)"] obtain w where w: "q = par" "q' = par" "carries (m_channels N) c w" "b = Visible (c, Some w)"
      "guard_holds (e_guard e) [g_key (hd gs) \<mapsto> w] r" "denotes_post (e_post e) [g_key (hd gs) \<mapsto> w] r r'" "\<forall>v. v \<notin> set ds \<longrightarrow> r' v = r v" by auto
    from w(3)[unfolded ch] obtain ks vo where k: "length ks = ?n" "\<And>i. i < ?n \<Longrightarrow> ks ! i \<in> keys (ds ! i) \<and> fits_name (ds ! i) c vo" "w = sync_value ks vo" by blast
    have "\<forall>i. \<exists>vs PRE \<rho>. i < ?n \<longrightarrow> g_dict (gs ! i) = ds ! i \<and> pattern_scoped vs (g_local (gs ! i)) \<and> g_local (gs ! i) \<in> set (local_patterns (LL (ds ! i))) \<and>
      (\<forall>k. PRE k \<longrightarrow> holds_inst (the (r (ds ! i))) k (\<rho> k) (set vs)) \<and>
      (\<forall>\<kappa> \<sigma> m k. (\<forall>a b. denotes \<kappa> m a b = k) \<longrightarrow> guard_holds (e_guard (g_at (gs ! i) \<kappa> \<sigma> [])) m r \<longrightarrow> PRE k) \<and>
      (\<forall>\<kappa> \<sigma> m k vo. reads (ds ! i) \<kappa> \<sigma> (g_local (gs ! i)) m k vo \<longrightarrow> fits (l_channels (LL (ds ! i))) (g_local (gs ! i)) vo \<longrightarrow> sent (g_local (gs ! i)) (\<rho> k) vo \<longrightarrow> PRE k \<longrightarrow> k \<in> keys (ds ! i) \<longrightarrow>
       guard_holds (e_guard (g_at (gs ! i) \<kappa> \<sigma> [])) m r \<longrightarrow> denotes_post (e_post (g_at (gs ! i) \<kappa> \<sigma> [])) m r r' \<longrightarrow> dict_step (ds ! i) r k (Visible (c, vo)) r')"
      (is "\<forall>i. \<exists>vs PRE \<rho>. i < ?n \<longrightarrow> ?A i vs PRE \<rho>")
    proof
      fix i show "\<exists>vs PRE \<rho>. i < ?n \<longrightarrow> ?A i vs PRE \<rho>"
      proof (cases "i < ?n")
        case True
        from T[OF di(2)[OF True]] have t: "typed (ds ! i) r" "typed (ds ! i) r'" by blast+
        from g True have h: "gs ! i \<in> set (gens_of (ds ! i))" "pattern_name (g_local (gs ! i)) = Some c" by blast+
        from edge_facts[OF di(1)[OF True] t h] obtain vs PRE \<rho> where "?A i vs PRE \<rho>" by (elim exE) (rule that)
        thus ?thesis by (intro exI impI)
      qed simp
    qed
    then obtain vs PRE \<rho> where A: "\<And>i. i < ?n \<Longrightarrow> ?A i (vs i) (PRE i) (\<rho> i)" unfolding choice_iff by blast
    have name: "pattern_name (g_local (gs ! i)) = Some c" if "i < length gs" for i using g that len by simp
    have fit: "fits (l_channels (LL (ds ! i))) (g_local (gs ! i)) vo" if "i < length gs" for i
      using k(2)[of i] A[of i] name[OF that] that len unfolding fits_name_def by simp
    have lk: "length ks = length gs" using k(1) len by simp
    have pre: "PRE i (ks ! i)" if i: "i < length gs" for i
      using combine_guards[OF C lk name fit w(5)[unfolded k(3)] i] A[of i] i len unfolding edge_at_def by auto
    let ?agreed = "\<forall>i < length gs. sent (g_local (gs ! i)) (\<rho> i (ks ! i)) vo"
    have ne: "gs \<noteq> []" using ds(1) len by auto
    have ps: "pattern_scoped (vs i) (g_local (gs ! i))" if "i < length gs" for i using A[of i] that len by simp
    have hi: "holds_inst (the (r (g_dict (gs ! i)))) (ks ! i) (\<rho> i (ks ! i)) (set (vs i))" if "i < length gs" for i using A[of i] pre[OF that] that len by simp
    from combine_correct[OF C ne lk name fit ps hi] obtain m' where
      R: "?agreed \<longrightarrow> (\<forall>i < length gs. reads (g_dict (gs ! i)) (key_at gs i) (recv_at gs i) (g_local (gs ! i)) (m' i) (ks ! i) vo)"
      and G: "guard_holds (e_guard e) [g_key (hd gs) \<mapsto> sync_value ks vo] r \<longleftrightarrow> ?agreed \<and> (\<forall>i < length gs. guard_holds (e_guard (edge_at gs i)) (m' i) r)"
      and O: "?agreed \<longrightarrow> (\<forall>r'. denotes_post (e_post e) [g_key (hd gs) \<mapsto> sync_value ks vo] r r' \<longleftrightarrow> (\<forall>i < length gs. denotes_post (e_post (edge_at gs i)) (m' i) r r'))" by blast
    have ag: ?agreed using G w(5) unfolding k(3) by blast
    have "dict_step (ds ! i) r (ks ! i) (Visible (c, vo)) r'" if i: "i < ?n" for i
    proof -
      have i': "i < length gs" using i len by simp
      have "reads (ds ! i) (key_at gs i) (recv_at gs i) (g_local (gs ! i)) (m' i) (ks ! i) vo" 
      proof -
        have d: "g_dict (gs ! i) = ds ! i" using A[OF i] by blast
        show ?thesis using R ag i' unfolding d[symmetric] by blast
      qed
      moreover have "guard_holds (e_guard (g_at (gs ! i) (key_at gs i) (recv_at gs i) [])) (m' i) r" using G w(5) i' unfolding k(3) edge_at_def by blast
      moreover have "denotes_post (e_post (g_at (gs ! i) (key_at gs i) (recv_at gs i) [])) (m' i) r r'" using O ag w(6) i' unfolding k(3) edge_at_def by blast
      ultimately show ?thesis using A[OF i] fit[OF i'] ag i' pre[OF i'] k(2)[OF i] by blast
    qed
    thus ?R using w(1,2,4,7) k(1,3) by blast
  next
    assume ?R
    then obtain ks vo where q: "q = par" "q' = par" and k: "length ks = ?n" "b = Visible (c, Some (sync_value ks vo))"
      and s: "\<And>i. i < ?n \<Longrightarrow> dict_step (ds ! i) r (ks ! i) (Visible (c, vo)) r'" and fr: "\<forall>v. v \<notin> set ds \<longrightarrow> r' v = r v" by blast
    have "\<forall>i. \<exists>g vs \<rho>. i < ?n \<longrightarrow> g \<in> set (gens_of (ds ! i)) \<and> pattern_name (g_local g) = Some c \<and> g_dict g = ds ! i \<and> pattern_scoped vs (g_local g) \<and> g_local g \<in> set (local_patterns (LL (ds ! i))) \<and>
     fits (l_channels (LL (ds ! i))) (g_local g) vo \<and> sent (g_local g) \<rho> vo \<and> holds_inst (the (r (ds ! i))) (ks ! i) \<rho> (set vs) \<and>
     (\<forall>\<kappa> \<sigma> m. reads (ds ! i) \<kappa> \<sigma> (g_local g) m (ks ! i) vo \<longrightarrow> guard_holds (e_guard (g_at g \<kappa> \<sigma> [])) m r \<and> denotes_post (e_post (g_at g \<kappa> \<sigma> [])) m r r')"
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
    have name: "pattern_name (g_local (gs ! i)) = Some c" and fit: "fits (l_channels (LL (ds ! i))) (g_local (gs ! i)) vo" and ps: "pattern_scoped (vs i) (g_local (gs ! i))"
      and hi: "holds_inst (the (r (g_dict (gs ! i)))) (ks ! i) (\<rho> i) (set (vs i))" and st: "sent (g_local (gs ! i)) (\<rho> i) vo" if "i < length gs" for i using B'[OF that] by simp_all
    from combine_some[OF ne name fit, of ds] obtain ds' e where C: "combine (c, ds) gs = Some (ds', e)" by blast
    have g: "\<forall>i < ?n. gs ! i \<in> set (gens_of (ds ! i)) \<and> pattern_name (g_local (gs ! i)) = Some c" using B' len by simp
    note se = combined_ends[OF ds len g C]
    from combine_correct[OF C ne lk name fit ps hi] obtain m' where
      R: "\<forall>i < length gs. reads (g_dict (gs ! i)) (key_at gs i) (recv_at gs i) (g_local (gs ! i)) (m' i) (ks ! i) vo"
      and G: "guard_holds (e_guard e) [g_key (hd gs) \<mapsto> sync_value ks vo] r \<longleftrightarrow> (\<forall>i < length gs. guard_holds (e_guard (edge_at gs i)) (m' i) r)"
      and O: "denotes_post (e_post e) [g_key (hd gs) \<mapsto> sync_value ks vo] r r' \<longleftrightarrow> (\<forall>i < length gs. denotes_post (e_post (edge_at gs i)) (m' i) r r')" using st by blast
    have go: "guard_holds (e_guard (edge_at gs i)) (m' i) r \<and> denotes_post (e_post (edge_at gs i)) (m' i) r r'" if i: "i < length gs" for i
    proof -
      have d: "g_dict (gs ! i) = ds ! i" using B'[OF i] by blast
      have "reads (ds ! i) (key_at gs i) (recv_at gs i) (g_local (gs ! i)) (m' i) (ks ! i) vo" using R i unfolding d[symmetric] by blast
      thus ?thesis using B'[OF i] unfolding edge_at_def by blast
    qed
    have kk: "ks ! i \<in> keys (ds ! i)" if i: "i < ?n" for i using step_edge[OF di(1)[OF i] _ _ s[OF i]] T[OF di(2)[OF i]] by blast
    have fn: "fits_name (ds ! i) c vo" if i: "i < ?n" for i using fits_same[OF di(1)[OF i]] B[OF i] by blast
    have "carries (m_channels N) c (sync_value ks vo)" unfolding ch using k(1) kk fn by blast
    hence "fires N (finish sts (ds, e)) (q, r) b (q', r')" using fin[of e "g_key (hd gs)"] se q k(2) fr G O go by blast
    thus ?L using len g C se by blast
  qed
qed

end
end
