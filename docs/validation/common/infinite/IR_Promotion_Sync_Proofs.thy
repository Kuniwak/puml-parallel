(* 内部表現の Promotion の sync（IR_Ops_Spec の combine）の正しさ（CSP_Proofs の証明の方針の層2）：
   sync が選んだ辺を組み合わせた1本の辺は、選んだどの辺も同じ局所の値で遷移できるときに限り遷移し、
   その遷移は、選んだどの辺の事後条件も満たす（combine_correct）。

   証明は2つに分かれる。
   - 局所の図のイベントパターンを単一化した結果と加えるガードは、どのイベントパターンも同じ値を許すことを表す（unify_all_admits）。
   - 組み合わせた辺が受信する大局の値は、キーと局所の値を入れ子の組にしたものであり、辺ごとのキーの式は、その辺のキーを読む（combine_correct の key）。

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

(* sync が選んだ辺 gs を組み合わせた辺は、キー ks と局所の値 vo のイベントで、gs のどの辺も同じ局所の値で遷移できるときに限り、遷移する。
   \<kappa> i と \<sigma> i は、i 番目の辺のキーの式と受信変数の置き換えであり、m' i は、その辺の式を読むときの受信変数の値である。 *)
theorem combine_correct:
  assumes c: "combine (c, ds) gs = Some (ds', e)" and ne: "gs \<noteq> []" and len: "length ks = length gs"
    and name: "\<And>i. i < length gs \<Longrightarrow> pattern_name (g_local (gs ! i)) = Some c"
    and fit: "\<And>i. i < length gs \<Longrightarrow> fits (cs i) (g_local (gs ! i)) vo"
    and ps: "\<And>i. i < length gs \<Longrightarrow> pattern_scoped (vs i) (g_local (gs ! i))"
    and pre: "\<And>i. i < length gs \<Longrightarrow> holds_inst (the (r (g_dict (gs ! i)))) (ks ! i) (\<rho> i) (set (vs i))"
  defines "m \<equiv> [g_key (hd gs) \<mapsto> sync_value ks vo]" and "agreed \<equiv> \<forall>i < length gs. sent (g_local (gs ! i)) (\<rho> i) vo"
  shows "\<exists>\<kappa> \<sigma> m'. (agreed \<longrightarrow> (\<forall>i < length gs. reads (g_dict (gs ! i)) (\<kappa> i) (\<sigma> i) (g_local (gs ! i)) (m' i) (ks ! i) vo)) \<and>
    (guard_holds (e_guard e) m r \<longleftrightarrow> agreed \<and> (\<forall>i < length gs. guard_holds (e_guard (g_at (gs ! i) (\<kappa> i) (\<sigma> i) [])) (m' i) r)) \<and>
    (agreed \<longrightarrow> (\<forall>r'. denotes_post (e_post e) m r r' \<longleftrightarrow> (\<forall>i < length gs. denotes_post (e_post (g_at (gs ! i) (\<kappa> i) (\<sigma> i) [])) (m' i) r r')))"
proof -
  define n where "n = length gs"
  define q where "q = g_key (hd gs)"
  define w where "w = sync_value ks vo"
  define v where "v = the vo"
  define ev where "ev i = g_local (gs ! i)" for i
  define dn where "dn i = g_dict (gs ! i)" for i
  define x where "x i = ''_'' @ q @ ''_'' @ digits (Suc i)" for i
  define \<kappa> where "\<kappa> i = (if Suc i < n then Fst (snds i (RecvVar q)) else lift_key (snds i (RecvVar q)) (ev i))" for i
  define \<sigma> where "\<sigma> i = [(y, RecvVar (y @ x i)). y \<leftarrow> recv_vars_of (ev i)]" for i
  define E where "E i = g_at (gs ! i) (\<kappa> i) (\<sigma> i) []" for i
  define P where "P i = localize_pattern (dn i) (\<kappa> i) (rename_recv_vars_pattern (x i) (ev i))" for i
  let ?I = "[0..<n]"
  have n0: "0 < n" using ne by (simp add: n_def)
  have z: "zip gs (zip (map \<kappa> ?I) (map x ?I)) = map (\<lambda>i. (gs ! i, \<kappa> i, x i)) ?I" by (rule nth_equalityI) (simp_all add: n_def)
  have kx: "[(if Suc i < n then Fst (snds i (RecvVar q)) else lift_key (snds i (RecvVar q)) (g_local g)). (i, g) \<leftarrow> zip ?I gs] = map \<kappa> ?I"
    "map (\<lambda>i. ''_'' @ q @ ''_'' @ digits i) [1..<Suc n] = map x ?I"
    by (rule nth_equalityI; simp add: n_def \<kappa>_def x_def ev_def del: digits.simps upt_Suc)+
  obtain u extra \<sigma>s \<tau> lgs where U: "unify_all (map P ?I) = Some (u, extra, \<sigma>s)" and L: "lift_value id (snds (n - 1) (RecvVar q)) u = (\<tau>, lgs)"
    and eg: "e_guard e = Conj ([substs (then_substs \<sigma> \<tau>) (e_guard e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map E ?I)] @ extra @ lgs)"
    and ep: "e_post e = Conjoin [substs (then_substs \<sigma> \<tau>) (e_post e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map E ?I)]"
  proof -
    have es: "map (\<lambda>(g, \<kappa>, x). g_at g \<kappa> (map (\<lambda>y. (y, RecvVar (y @ x))) (recv_vars_of (g_local g))) []) (map (\<lambda>i. (gs ! i, \<kappa> i, x i)) ?I) = map E ?I"
      by (simp add: E_def \<sigma>_def ev_def)
    have pl: "map (\<lambda>(g, \<kappa>, x). localize_pattern (g_dict g) \<kappa> (rename_recv_vars_pattern x (g_local g))) (map (\<lambda>i. (gs ! i, \<kappa> i, x i)) ?I) = map P ?I"
      by (simp add: P_def dn_def ev_def)
    note c' = c[unfolded combine_def Let_def prod.case q_def[symmetric] kx z es pl n_def[symmetric]]
    from c' obtain u extra \<sigma>s where U: "unify_all (map P ?I) = Some (u, extra, \<sigma>s)" by (cases "unify_all (map P ?I)") auto
    obtain \<tau> lgs where L: "lift_value id (snds (n - 1) (RecvVar q)) u = (\<tau>, lgs)" by (rule prod.exhaust)
    from c' have e: "e_guard e = Conj ([substs (then_substs \<sigma> \<tau>) (e_guard e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map E ?I)] @ extra @ lgs)"
      "e_post e = Conjoin [substs (then_substs \<sigma> \<tau>) (e_post e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map E ?I)]"
      unfolding U option.case prod.case L conj_def by (auto simp del: upt_Suc)
    from that[OF U L e] show thesis .
  qed
  have at: "denotes (RecvVar q) M a b = sync_value ks vo" if "M q = Some w" for M a b using that by (simp add: recv_var w_def)
  have sn: "denotes (snds i (RecvVar q)) M a b = sync_value (drop i ks) vo" if "M q = Some w" "i < n" for M a b i
    by (rule snds_value[OF at[where M = M, OF that(1)]]) (simp add: len that(2)[unfolded n_def])
  have ks0: "ks \<noteq> []" "length ks = n" using ne len by (auto simp: n_def)
  have F: "pattern_value (ev i) = None \<longleftrightarrow> vo = None" and nt: "inner_pattern (ev i) = ev i" "\<And>o'. ev i \<noteq> event_pattern_t.Tau o'" if "i < n" for i
    using fit[OF that[unfolded n_def]] name[OF that[unfolded n_def]] unfolding ev_def by (cases "g_local (gs ! i)"; auto simp: fits_def)+
  have key: "denotes (\<kappa> i) M a b = ks ! i" if M: "M q = Some w" and i: "i < n" for M a b i
  proof (cases "Suc i < n")
    case True
    then obtain k' ks' where d: "drop i ks = ks ! i # k' # ks'" using ks0(2) by (metis Cons_nth_drop_Suc Suc_lessD)
    have "denotes (snds i (RecvVar q)) M a b = pair (ks ! i) (sync_value (k' # ks') vo)" unfolding sn[where M = M, OF M i] d by simp
    from fst[OF this] show ?thesis using True by (simp add: \<kappa>_def)
  next
    case False
    hence i': "i = length ks - 1" using i ks0(2) by simp
    have g: "denotes (snds i (RecvVar q)) M a b = global_value (ks ! i) vo" unfolding sn[where M = M, OF M i] unfolding i' by (rule last_value[OF ks0(1)])
    show ?thesis
    proof (cases vo)
      case None thus ?thesis using False g F[OF i] by (simp add: \<kappa>_def lift_key_def nt[OF i] global_value_def)
    next
      case (Some a')
      have "denotes (snds i (RecvVar q)) M a b = pair (ks ! i) a'" using g by (simp add: Some global_value_def)
      note p = this
      have pv: "pattern_value (ev i) \<noteq> None" using F[OF i] Some by simp
      show ?thesis unfolding \<kappa>_def lift_key_def nt(1)[OF i] if_not_P[OF False] if_not_P[OF pv] by (rule fst[OF p])
    qed
  qed
  have val: "denotes (Snd (snds (n - 1) (RecvVar q))) M a b = v" if "M q = Some w" "vo \<noteq> None" for M a b
  proof (rule snd)
    show "denotes (snds (n - 1) (RecvVar q)) M a b = pair (ks ! (n - 1)) v"
      using sn[where M = M and i = "n - 1" and a = a and b = b, OF that(1)] last_value[OF ks0(1), of vo] n0 that(2) unfolding ks0(2) by (auto simp: global_value_def v_def)
  qed
  have sd: "sends (P i) = map_option (\<lambda>e. localize (dn i) (\<kappa> i) (rename_recv_vars (x i) e)) (sends (ev i))"
    "recv_vars_of (P i) = map (\<lambda>y. y @ x i) (recv_vars_of (ev i))" "pattern_value (P i) = None \<longleftrightarrow> pattern_value (ev i) = None" if "i < n" for i
    using nt(2)[OF that] unfolding P_def localize_pattern_def rename_recv_vars_pattern_def by (cases "ev i"; simp)+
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
    moreover have "q \<notin> set (recv_vars_of p)" unfolding i(2) sd(2)[OF i(1)] x_def using longer by (metis (no_types, lifting) ex_map_conv)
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
    by (simp add: hd_map P_def localize_pattern_def rename_recv_vars_pattern_def n_def ev_def) (cases "g_local (gs ! 0)"; simp)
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
      thus ?thesis unfolding \<sigma>_def map_of_same[OF y] by (simp add: localize_def recv_var v_def)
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
  show ?thesis using re G O unfolding n_def[symmetric] ev_def[symmetric] dn_def[symmetric] E_def[symmetric]
    by (intro exI[of _ \<kappa>] exI[of _ \<sigma>] exI[of _ m']) (simp add: E_def)
qed

end
end
