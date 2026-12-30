(* 有限モードの事後状態は無限モードの事後条件を満たすという条件（model_both の trans_sound、Model_Spec）を、図の演算が保つこと。

   model_both_steps_of_ir（Model_Of_IR_Spec）は、この条件を、内部表現の事後条件の意味について仮定する（init_post_sound と trans_post_sound）。
   この理論は、演算の対象の図の事後条件が条件 ir_sound を満たすとき、並行合成・隠蔽・改名・Promotion の結果の事後条件も ir_sound を満たすことを証明する。
   したがって、条件を確かめるのは、手で書いた図の事後条件についてだけでよい。
   ir_sound は、ガードが真のときに、有限モードの事後条件が返すどの事後状態も、次の2つを満たすことである：
   遷移先の状態の状態変数のすべてに、またそれだけに値を与えること、および、無限モードの事後条件を満たすこと。
   ガードが偽のときの事後条件は、どんな事後状態を返してもよい。
   ir_sound は、このほかに、送る式とリテラルが事後の状態変数を読まないことと、事後条件が変数だけの式でないこと（post_shaped、Glue_Spec）を求める。
   最後の2つの定理は、ir_sound を満たす内部表現を render したモデルが、init_post_sound と trans_post_sound を満たすことを示す。
   これらの仮定を同時に満たせることは、IR_Finite_Examples が示す。

   有限モードが無限モードの事後状態を漏れなく返すことは、求めず、証明もしない。有限モードは、値の一部だけを調べるモードだからである。 *)
theory IR_Finite_Proofs imports IR_Promotion_Nested_Proofs begin

section \<open>事後条件の条件\<close>

locale ist_finite = ist_builtin denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post
    denotes is_true pair state_value member_value lookup +
  ist_denotation_finite denotes is_true denotes_type pair state_value member_value lookup denotes_posts dict_put dict_delete record_of
  for denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of denotes_post
    and denotes is_true pair state_value member_value lookup denotes_posts dict_put dict_delete record_of
begin

(* 受信変数の値が m、事前の状態変数の値が r のとき、事後条件 p が返すどの事後状態も、ちょうど V の状態変数に値を与え、
   その値をもつどの事後状態も、無限モードの p を満たす。 *)
definition sound_at :: "ist \<Rightarrow> var_name set \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> bool" where
  "sound_at p V m r \<longleftrightarrow> (\<forall>q \<in> set (denotes_posts p m r). dom q = V \<and> (\<forall>r'. q \<subseteq>\<^sub>m r' \<longrightarrow> is_true (denotes p m r r')))"

(* 事後条件 p は変数だけの式でなく、ガード g が真のとき sound_at を満たす。 *)
definition sound :: "ist \<Rightarrow> ist \<Rightarrow> var_name set \<Rightarrow> bool" where
  "sound g p V \<longleftrightarrow> post_shaped p \<and> (\<forall>m r. is_true (denotes g m r Map.empty) \<longrightarrow> sound_at p V m r)"

lemma soundI: "post_shaped p \<Longrightarrow> (\<And>m r. is_true (denotes g m r Map.empty) \<Longrightarrow> sound_at p V m r) \<Longrightarrow> sound g p V" unfolding sound_def by blast
lemma soundD: "sound g p V \<Longrightarrow> is_true (denotes g m r Map.empty) \<Longrightarrow> sound_at p V m r" unfolding sound_def by blast
lemma sound_shaped: "sound g p V \<Longrightarrow> post_shaped p" unfolding sound_def by blast

lemma shaped_map: "post_shaped p \<Longrightarrow> post_shaped (map_ident h p)" by (induction p rule: post_shaped.induct) simp_all

(* 事後の状態変数を読まない式の値は、事後の状態変数の値によらない。 *)
lemma no_post: "vars_in UNIV {} t \<Longrightarrow> denotes t m r r' = denotes t m r Map.empty"
  by (rule value_frame) (auto simp: vars_in_def)

(* 識別子の置き換え h が、受信変数と事前の状態変数に与える値。 *)
abbreviation recv_by :: "(ist \<Rightarrow> ist) \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env" where "recv_by h m r \<equiv> \<lambda>n. Some (denotes (h (RecvVar n)) m r Map.empty)"
abbreviation pre_by :: "(ist \<Rightarrow> ist) \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env" where "pre_by h m r \<equiv> \<lambda>n. Some (denotes (h (PreVar n)) m r Map.empty)"

lemma free_vars: "post_free t \<longleftrightarrow> vars_in UNIV {} t" by (auto simp: post_free_def vars_in_def)

lemma posts_by:
  assumes "post_shaped p" "\<And>n. vars_in UNIV {} (h (RecvVar n))" "\<And>n. vars_in UNIV {} (h (PreVar n))" "\<And>n. \<not> vars_in UNIV {} (h (PostVar n))"
  shows "denotes_posts (map_ident h p) m r = denotes_posts p (recv_by h m r) (pre_by h m r)"
  by (rule posts_replace) (simp_all add: free_vars assms)

lemma value_by:
  assumes "\<And>n. vars_in UNIV {} (h (RecvVar n))" "\<And>n. vars_in UNIV {} (h (PreVar n))" "\<And>n c. (NPost, n, c) \<in> set (names_in_ist e) \<Longrightarrow> denotes (h (PostVar n)) m r r' = the (s n)"
  shows "denotes (map_ident h e) m r r' = denotes e (recv_by h m r) (pre_by h m r) s"
proof (rule replace, goal_cases)
  case (1 n c) show ?case by (simp add: no_post[OF assms(1), where m = m and r = r and r' = r'])
next
  case (2 n c) show ?case by (simp add: no_post[OF assms(2), where m = m and r = r and r' = r'])
next
  case (3 n c) thus ?case by (rule assms(3))
qed

section \<open>組み込み関数\<close>

lemma sound_weaken: "sound g p V \<Longrightarrow> (\<And>m r. is_true (denotes g' m r Map.empty) \<Longrightarrow> is_true (denotes g m r Map.empty)) \<Longrightarrow> sound g' p V"
  unfolding sound_def by blast

lemma sound_keep: "sound g (keep_var v) {v}"
  by (rule soundI, simp add: keep_var_def) (auto simp: sound_at_def keep_var_def posts_keepvars free_vars vars_eqs keepvars pre_var post_var map_le_def, metis option.sel)

lemma foldr_dom: "list_all2 (\<lambda>q V. dom q = V) qs Vs \<Longrightarrow> dom (foldr (++) qs Map.empty) = \<Union>(set Vs)"
  by (induction qs Vs rule: list_all2_induct) auto

lemma foldr_le: "list_all2 (\<lambda>q V. dom q = V) qs Vs \<Longrightarrow> sorted_wrt (\<lambda>A B. A \<inter> B = {}) Vs \<Longrightarrow> foldr (++) qs Map.empty \<subseteq>\<^sub>m r' \<Longrightarrow> q \<in> set qs \<Longrightarrow> q \<subseteq>\<^sub>m r'"
proof (induction qs Vs arbitrary: q rule: list_all2_induct)
  case (Cons p qs V Vs)
  let ?t = "foldr (++) qs Map.empty"
  have "dom p \<inter> dom ?t = {}" using foldr_dom[OF Cons(2)] Cons(1,4) by auto
  hence p: "p \<subseteq>\<^sub>m p ++ ?t" and t: "?t \<subseteq>\<^sub>m p ++ ?t" by (metis map_le_map_add map_add_comm)+
  show ?case
  proof (cases "q = p")
    case True thus ?thesis using map_le_trans[OF p] Cons(5) by simp
  next
    case False thus ?thesis using Cons(3)[OF _ map_le_trans[OF t]] Cons(4-6) by simp
  qed
qed simp

lemma sound_conjoin:
  assumes ps: "list_all2 (sound g) ps Vs" and d: "sorted_wrt (\<lambda>A B. A \<inter> B = {}) Vs"
  shows "sound g (Conjoin ps) (\<Union>(set Vs))"
proof (rule soundI)
  have "\<exists>V. sound g p V" if "p \<in> set ps" for p using ps that unfolding list_all2_conv_all_nth in_set_conv_nth by blast
  thus "post_shaped (Conjoin ps)" using sound_shaped by simp blast
next
  fix m r assume g: "is_true (denotes g m r Map.empty)"
  have at: "list_all2 (\<lambda>p V. sound_at p V m r) ps Vs" using ps by (rule list_all2_mono) (rule soundD[OF _ g])
  have p: "denotes_posts (Conjoin ps) m r = map (\<lambda>qs. foldr (++) qs Map.empty) (product_lists (map (\<lambda>p. denotes_posts p m r) ps))"
    by (rule posts_conjoin[OF _ d]) (use at in \<open>rule list_all2_mono, simp add: sound_at_def\<close>)
  show "sound_at (Conjoin ps) (\<Union>(set Vs)) m r" unfolding sound_at_def p set_map ball_simps
  proof (rule ballI)
    fix qs assume "qs \<in> set (product_lists (map (\<lambda>p. denotes_posts p m r) ps))"
    hence qs: "list_all2 (\<lambda>q p. q \<in> set (denotes_posts p m r)) qs ps" by (simp add: product_lists_set list_all2_map2)
    have D: "list_all2 (\<lambda>q V. dom q = V) qs Vs" by (rule list_all2_trans[OF _ qs at]) (simp add: sound_at_def)
    have "is_true (denotes (Conjoin ps) m r r')" if le: "foldr (++) qs Map.empty \<subseteq>\<^sub>m r'" for r'
      unfolding conjoin
    proof
      fix x assume "x \<in> set ps"
      then obtain i where i: "i < length ps" "x = ps ! i" by (auto simp: in_set_conv_nth)
      hence "qs ! i \<in> set (denotes_posts x m r)" "qs ! i \<in> set qs" "sound_at x (Vs ! i) m r" using qs at by (auto simp: list_all2_conv_all_nth)
      thus "is_true (denotes x m r r')" using foldr_le[OF D d le] unfolding sound_at_def by blast
    qed
    thus "dom (foldr (++) qs Map.empty) = \<Union>(set Vs) \<and> (\<forall>r'. foldr (++) qs Map.empty \<subseteq>\<^sub>m r' \<longrightarrow> is_true (denotes (Conjoin ps) m r r'))"
      using foldr_dom[OF D] by blast
  qed
qed

(* 事後の状態変数を変えない置き換え。 *)
lemma sound_ident:
  assumes s: "sound g p V" and h: "\<And>n. vars_in UNIV {} (h (RecvVar n))" "\<And>n. vars_in UNIV {} (h (PreVar n))" "\<And>n. h (PostVar n) = PostVar n"
  shows "sound (map_ident h g) (map_ident h p) V"
proof (rule soundI)
  show "post_shaped (map_ident h p)" by (rule shaped_map[OF sound_shaped[OF s]])
next
  fix m r assume g: "is_true (denotes (map_ident h g) m r Map.empty)"
  have v: "denotes (map_ident h e) m r r' = denotes e (recv_by h m r) (pre_by h m r) r'" for e r'
    by (rule value_by[OF h(1,2)]) (simp add: h(3) post_var)
  hence "is_true (denotes g (recv_by h m r) (pre_by h m r) Map.empty)" using g by simp
  from soundD[OF s this] show "sound_at (map_ident h p) V m r"
    unfolding sound_at_def v by (subst posts_by[OF sound_shaped[OF s] h(1,2)]) (simp_all add: h(3) vars_eqs)
qed

lemma sound_substs: "sound g p V \<Longrightarrow> \<forall>t \<in> snd ` set \<sigma>. vars_in UNIV {} t \<Longrightarrow> sound (subst_recv_vars \<sigma> g) (subst_recv_vars \<sigma> p) V"
  unfolding subst_recv_vars_def by (rule sound_ident) (force simp: vars_eqs dest: map_of_SomeD split: option.split)+

(* 並行合成の一方の図の事後条件。 *)
lemma sound_side:
  assumes s: "sound g p (set vs)" and d: "distinct vs"
  shows "sound (add_suffix x g) (parallel_operand_post x vs p) ((\<lambda>v. v @ x) ` set vs)"
proof (rule soundI)
  show "post_shaped (parallel_operand_post x vs p)" unfolding parallel_operand_post_def add_suffix_def by (simp add: shaped_map sound_shaped[OF s])
next
  define h where "h = (\<lambda>i. case i of RecvVar n \<Rightarrow> RecvVar (n @ x) | PreVar n \<Rightarrow> PreVar (n @ x) | PostVar n \<Rightarrow> PostVar (n @ x))"
  let ?vs = "[(v, v @ x). v \<leftarrow> vs]"
  have r: "add_suffix x = map_ident h" unfolding add_suffix_def h_def ..
  have h: "vars_in UNIV {} (h (RecvVar n))" "vars_in UNIV {} (h (PreVar n))" "h (PostVar n) = PostVar (n @ x)" for n by (simp_all add: h_def vars_eqs)
  fix m r assume "is_true (denotes (add_suffix x g) m r Map.empty)"
  hence "is_true (denotes g (recv_by h m r) (pre_by h m r) Map.empty)"
    unfolding r by (subst (asm) value_by[OF h(1,2), where s = Map.empty]) (simp_all add: h(3) post_var)
  note at = soundD[OF s this, unfolded sound_at_def]
  have sw: "map_of (map prod.swap ?vs) (v @ x) = (if v \<in> set vs then Some v else None)" for v by (induction vs) auto
  have so: "map_of (map prod.swap ?vs) n = None" if "n \<notin> (\<lambda>v. v @ x) ` set vs" for n using that by (induction vs) auto
  have hp: "denotes_posts (map_ident h p) m r = denotes_posts p (recv_by h m r) (pre_by h m r)" by (rule posts_by[OF sound_shaped[OF s] h(1,2)]) (simp add: h(3) vars_eqs)
  have p: "denotes_posts (parallel_operand_post x vs p) m r = map (\<lambda>q n. Option.bind (map_of (map prod.swap ?vs) n) q) (denotes_posts p (recv_by h m r) (pre_by h m r))"
    unfolding parallel_operand_post_def r hp[symmetric]
    by (rule posts_renamevars) (use d at in \<open>simp_all add: hp comp_def distinct_map inj_on_def\<close>)
  have "dom (\<lambda>n. Option.bind (map_of (map prod.swap ?vs) n) q) = (\<lambda>v. v @ x) ` set vs \<and>
      (\<forall>r'. (\<lambda>n. Option.bind (map_of (map prod.swap ?vs) n) q) \<subseteq>\<^sub>m r' \<longrightarrow> is_true (denotes (parallel_operand_post x vs p) m r r'))"
    if q: "q \<in> set (denotes_posts p (recv_by h m r) (pre_by h m r))" for q
  proof -
    let ?q = "\<lambda>n. Option.bind (map_of (map prod.swap ?vs) n) q"
    note aq = bspec[OF at q]
    have dq: "dom q = set vs" by (rule aq[THEN conjunct1])
    have qx: "?q (v @ x) = q v" for v
    proof (cases "v \<in> set vs")
      case False thus ?thesis using dq by (simp only: sw if_False bind.simps) (blast intro: sym)
    qed (simp only: sw if_True bind.simps)
    have "n \<in> dom ?q \<longleftrightarrow> n \<in> (\<lambda>v. v @ x) ` set vs" for n
    proof (cases "n \<in> (\<lambda>v. v @ x) ` set vs")
      case True then obtain v where v: "v \<in> set vs" "n = v @ x" by blast
      thus ?thesis using dq qx[of v] by (auto simp: domIff)
    next
      case False show ?thesis by (simp only: domIff so[OF False] bind.simps False simp_thms)
    qed
    moreover have "is_true (denotes (parallel_operand_post x vs p) m r r')" if le: "?q \<subseteq>\<^sub>m r'" for r'
    proof -
      have "q \<subseteq>\<^sub>m (\<lambda>v. r' (v @ x))"
        unfolding map_le_def
      proof
        fix v assume v: "v \<in> dom q"
        hence "v @ x \<in> dom ?q" using qx[of v] by (simp add: domIff)
        from le[unfolded map_le_def, rule_format, OF this] show "q v = r' (v @ x)" unfolding qx .
      qed
      hence "is_true (denotes p (recv_by h m r) (pre_by h m r) (\<lambda>v. r' (v @ x)))" by (rule aq[THEN conjunct2, rule_format])
      thus ?thesis unfolding parallel_operand_post_def renamevars r by (subst value_by[OF h(1,2), where s = "\<lambda>v. r' (v @ x)"]) (simp_all add: h(3) post_var)
    qed
    ultimately show ?thesis by blast
  qed
  thus "sound_at (parallel_operand_post x vs p) ((\<lambda>v. v @ x) ` set vs) m r" unfolding sound_at_def p by simp
qed

(* インスタンスの事後条件。 *)
lemma sound_put:
  assumes s: "sound g p V" and g: "vars_in UNIV {} g" and \<kappa>: "vars_in UNIV {} \<kappa>" and \<sigma>: "\<forall>t \<in> snd ` set \<sigma>. vars_in UNIV {} t"
  shows "sound (localize d \<kappa> (subst_recv_vars \<sigma> g)) (put_inst d \<kappa> i (subst_recv_vars \<sigma> p)) {d}"
proof (rule soundI)
  show "post_shaped (put_inst d \<kappa> i (subst_recv_vars \<sigma> p))" unfolding put_inst_def subst_recv_vars_def localize_def by (simp add: shaped_map sound_shaped[OF s])
next
  have l: "localize d \<kappa> (subst_recv_vars \<sigma> t) = localize d \<kappa> (map_ident id (subst_recv_vars \<sigma> t))" for t by (simp add: map_ident_id id_def)
  define h where "h = (\<lambda>i. localize d \<kappa> (case i of RecvVar m \<Rightarrow> (case map_of \<sigma> m of Some t \<Rightarrow> t | None \<Rightarrow> i) | _ \<Rightarrow> i))"
  have lh: "localize d \<kappa> (subst_recv_vars \<sigma> t) = map_ident h t" for t unfolding h_def subst_recv_vars_def localize_def map_ident_comp ..
  have h: "vars_in UNIV {} (h (RecvVar n))" "vars_in UNIV {} (h (PreVar n))" "h (PostVar n) = Member (Snd (Subscript (PostVar d) \<kappa>)) n" for n
  proof -
    have "vars_in UNIV {} (case map_of \<sigma> n of Some t \<Rightarrow> t | None \<Rightarrow> RecvVar n)" using \<sigma> by (force simp: vars_eqs dest: map_of_SomeD split: option.split)
    thus "vars_in UNIV {} (h (RecvVar n))" unfolding h_def using vars_localize[OF _ \<kappa>, of "{}" _ d] by simp
  qed (simp_all add: h_def localize_def vars_eqs \<kappa>)
  fix m r assume "is_true (denotes (localize d \<kappa> (subst_recv_vars \<sigma> g)) m r Map.empty)"
  hence "is_true (denotes g (recv_by h m r) (pre_by h m r) Map.empty)"
    unfolding lh by (subst (asm) value_by[OF h(1,2), where s = Map.empty]) (use g in \<open>auto simp: vars_in_def\<close>)
  note at = soundD[OF s this, unfolded sound_at_def]
  let ?k = "denotes \<kappa> m r Map.empty"
  have "is_true (denotes (put_inst d \<kappa> i (subst_recv_vars \<sigma> p)) m r r')"
    if q: "q \<in> set (denotes_posts p (recv_by h m r) (pre_by h m r))" and le: "[d \<mapsto> dict_put (the (r d)) ?k (pair (state_value i) (record_of q))] \<subseteq>\<^sub>m r'" for q r'
  proof -
    have rd: "r' d = Some (dict_put (the (r d)) ?k (pair (state_value i) (record_of q)))" using le by (simp add: map_le_def)
    have k: "denotes \<kappa> m r r' = ?k" by (rule no_post[OF \<kappa>])
    have "denotes (Subscript (PostVar d) \<kappa>) m r r' = pair (state_value i) (record_of q)" by (rule subscript) (simp add: post_var rd k lookup_upd)
    from snd[OF this] have m: "denotes (h (PostVar n)) m r r' = member_value (record_of q) n" for n unfolding h(3) member by simp
    have "q \<subseteq>\<^sub>m (\<lambda>n. Some (member_value (record_of q) n))" unfolding map_le_def using field_pack by force
    hence "is_true (denotes p (recv_by h m r) (pre_by h m r) (\<lambda>n. Some (member_value (record_of q) n)))" by (rule bspec[OF at q, THEN conjunct2, rule_format])
    hence "is_true (denotes (map_ident h p) m r r')" by (subst value_by[OF h(1,2), where s = "\<lambda>n. Some (member_value (record_of q) n)"]) (simp_all add: m)
    thus ?thesis unfolding put_inst_def lh putvars by (auto simp: post_var pre_var rd k lookup_upd)
  qed
  moreover have hp: "denotes_posts (map_ident h p) m r = denotes_posts p (recv_by h m r) (pre_by h m r)" by (rule posts_by[OF sound_shaped[OF s] h(1,2)]) (simp add: h(3) vars_eqs)
  ultimately show "sound_at (put_inst d \<kappa> i (subst_recv_vars \<sigma> p)) {d} m r" unfolding sound_at_def
    by (simp add: put_inst_def[of _ _ _ "subst_recv_vars \<sigma> p"] posts_putvars free_vars vars_eqs \<kappa> lh hp pre_var)
qed

lemma sound_remove:
  assumes \<kappa>: "vars_in UNIV {} \<kappa>" shows "sound g (remove_inst d \<kappa>) {d}"
proof (rule soundI)
  show "post_shaped (remove_inst d \<kappa>)" by (simp add: remove_inst_def)
next
  fix m r
  have "is_true (denotes (remove_inst d \<kappa>) m r r')" if "[d \<mapsto> dict_delete (the (r d)) (denotes \<kappa> m r Map.empty)] \<subseteq>\<^sub>m r'" for r'
  proof -
    have "r' d = Some (dict_delete (the (r d)) (denotes \<kappa> m r Map.empty))" using that by (simp add: map_le_def)
    thus ?thesis unfolding remove_inst_def removevars pre_var post_var no_post[OF \<kappa>, of m r r'] by (simp add: lookup_del)
  qed
  thus "sound_at (remove_inst d \<kappa>) {d} m r" unfolding sound_at_def by (simp add: remove_inst_def posts_removevars free_vars vars_eqs \<kappa> pre_var)
qed

section \<open>内部表現\<close>

(* 状態 sts の図の辺 e の、ガードの下での事後条件の条件。
   e のイベントパターンの値の式は、事後の状態変数を読まない。遷移先の状態は図にある。 *)
definition edge_sound :: "(state_id \<times> state) list \<Rightarrow> edge \<Rightarrow> bool" where
  "edge_sound sts e \<longleftrightarrow> sound (e_guard e) (e_post e) (set (state_vars sts (e_dst e))) \<and> pattern_vars UNIV (e_pattern e) \<and> e_dst e \<in> fst ` set sts"

(* 内部表現 M の事後条件が、有限モード \<subseteq> 無限モードの条件を満たすこと。1つの状態の状態変数の名前は互いに異なる。 *)
definition ir_sound :: "ir \<Rightarrow> bool" where
  "ir_sound M \<longleftrightarrow> sound (Conj []) (s_post (ir_start M)) (set (state_vars (ir_states M) (s_dst (ir_start M)))) \<and> s_dst (ir_start M) \<in> fst ` set (ir_states M) \<and>
     (\<forall>e \<in> set (ir_edges M). edge_sound (ir_states M) e) \<and> (\<forall>(q, st) \<in> set (ir_states M). distinct (map fst (st_vars st)))"

lemma distinct_vars: "\<forall>(q, st) \<in> set sts. distinct (map fst (st_vars st)) \<Longrightarrow> distinct (state_vars sts q)"
  unfolding state_vars_def by (auto split: option.split dest!: map_of_SomeD)

lemma map_pattern_id: "map_pattern id id p = p"
  by (induction p rule: inner_pattern.induct) simp_all

lemma pattern_map:
  assumes "pattern_vars UNIV p" "\<And>v. vars_in UNIV {} v \<Longrightarrow> vars_in UNIV {} (f v)" shows "pattern_vars UNIV (map_pattern f g p)"
proof -
  have "pattern_vars UNIV (map_pattern id id (map_pattern f g p))" by (rule pattern_map_vars[OF assms(1)]) (unfold id_apply, rule assms(2))
  thus ?thesis unfolding map_pattern_id .
qed

lemma avoid_sound: "edge_sound sts e \<Longrightarrow> edge_sound sts (avoid_recv_var_capture us e)"
proof -
  assume e: "edge_sound sts e"
  have s: "\<forall>t \<in> snd ` set [(x, RecvVar y)]. vars_in UNIV {} t" for x y by (simp add: vars_eqs)
  have p: "pattern_vars UNIV (map_pattern (subst_recv_vars [(x, RecvVar y)]) (\<lambda>_. y) p)" if "pattern_vars UNIV p" for x y p
    by (rule pattern_map[OF that]) (rule vars_substs, assumption, rule bspec[OF s])
  have "edge_sound sts (e\<lparr>e_pattern := map_pattern (subst_recv_vars [(x, RecvVar y)]) (\<lambda>_. y) (e_pattern e), e_guard := subst_recv_vars [(x, RecvVar y)] (e_guard e),
      e_post := subst_recv_vars [(x, RecvVar y)] (e_post e)\<rparr>)" for x y
    using e p[of "e_pattern e" x y] sound_substs[OF _ s, of "e_guard e" "e_post e" _ x y] unfolding edge_sound_def by simp
  thus ?thesis using e unfolding avoid_recv_var_capture_def Let_def by (simp split: list.split)
qed

subsection \<open>並行合成\<close>

theorem parallel_sound:
  assumes ok: "parallel S L R = Ok Q" and ids: "distinct (map fst (ir_states L))" "distinct (map fst (ir_states R))"
    and L: "ir_sound L" and R: "ir_sound R"
  shows "ir_sound Q"
proof -
  let ?P = "parallel_unsafe S L R" let ?s = "\<lambda>x. image (\<lambda>v. v @ x)" let ?V = "\<lambda>M q. set (state_vars (ir_states M) q)"
  have Q: "Q = ?P\<lparr>ir_edges := map (avoid_recv_var_capture (ir_states ?P)) (ir_edges ?P)\<rparr>" using ok unfolding parallel_def Let_def by (auto split: if_splits)
  have dp: "distinct (map fst (ir_states ?P))" using parallel_distinct[OF ok ids] unfolding Q by simp
  note L' = L[unfolded ir_sound_def] and R' = R[unfolded ir_sound_def]
  have dL: "distinct (state_vars (ir_states L) q)" and dR: "distinct (state_vars (ir_states R) q)" for q using L' R' by (blast intro: distinct_vars)+
  have D: "?V ?P (parallel_state_id a b) = ?s ''_1'' (?V L a) \<union> ?s ''_2'' (?V R b) \<and> parallel_state_id a b \<in> fst ` set (ir_states ?P)"
    if a: "a \<in> fst ` set (ir_states L)" and b: "b \<in> fst ` set (ir_states R)" for a b
  proof -
    from a b obtain x y where x: "(a, x) \<in> set (ir_states L)" and y: "(b, y) \<in> set (ir_states R)" by auto
    have p: "(parallel_state_id a b, parallel_state x y) \<in> set (ir_states ?P)" unfolding parallel_unsafe_def using x y by force
    hence "map_of (ir_states ?P) (parallel_state_id a b) = Some (parallel_state x y)" using dp by simp
    moreover have "map_of (ir_states L) a = Some x" "map_of (ir_states R) b = Some y" using x y ids by simp_all
    ultimately show ?thesis using p unfolding state_vars_def by (auto simp: parallel_state_def image_iff image_Un image_image case_prod_beta intro: rev_bexI)
  qed
  have both: "sound g (Conjoin [p, q]) (?s ''_1'' V \<union> ?s ''_2'' W)" if "sound g p (?s ''_1'' V)" "sound g q (?s ''_2'' W)" for g p q V W
  proof -
    have "?s ''_1'' V \<inter> ?s ''_2'' W = {}" by auto
    thus ?thesis using sound_conjoin[of g "[p, q]" "[?s ''_1'' V, ?s ''_2'' W]"] that by simp
  qed
  have keeps: "list_all2 (sound g) (map (\<lambda>(v, _). keep_var (v @ x)) vs) (map (\<lambda>(v, _). {v @ x}) vs)" for g x and vs :: "(var_name \<times> ty) list"
    by (induction vs) (auto intro: sound_keep)
  have ks: "\<Union>(set (map (\<lambda>(v, _). {v @ x}) vs)) = ?s x (fst ` set vs)" for x and vs :: "(var_name \<times> ty) list" by force
  have kd: "distinct (map fst vs) \<Longrightarrow> sorted_wrt (\<lambda>A B. A \<inter> B = {}) (map (\<lambda>(v, _). {v @ x}) vs)" for x and vs :: "(var_name \<times> ty) list"
    by (induction vs) force+
  have start: "sound (Conj []) (s_post (ir_start ?P)) (?V ?P (s_dst (ir_start ?P))) \<and> s_dst (ir_start ?P) \<in> fst ` set (ir_states ?P)"
  proof -
    note d = D[OF L'[THEN conjunct2, THEN conjunct1] R'[THEN conjunct2, THEN conjunct1]]
    have q: "s_dst (ir_start ?P) = parallel_state_id (s_dst (ir_start L)) (s_dst (ir_start R))" by (simp add: parallel_unsafe_def)
    have t: "sound (Conj []) (parallel_operand_post x vs p) (?s x (set vs))" if "sound (Conj []) p (set vs)" "distinct vs" for x vs p
      using sound_side[OF that] by (simp add: add_suffix_def)
    show ?thesis unfolding q d[THEN conjunct1] using d[THEN conjunct2] both[OF t t] L' R' dL dR by (simp add: parallel_unsafe_def)
  qed
  have edge: "edge_sound (ir_states ?P) e" if e: "e \<in> set (ir_edges ?P)" for e
  proof -
    have EL: "sound (e_guard a) (e_post a) (?V L (e_dst a))" "pattern_vars UNIV (e_pattern a)" "e_dst a \<in> fst ` set (ir_states L)" if "a \<in> set (ir_edges L)" for a
      using L' that unfolding edge_sound_def by blast+
    have ER: "sound (e_guard a) (e_post a) (?V R (e_dst a))" "pattern_vars UNIV (e_pattern a)" "e_dst a \<in> fst ` set (ir_states R)" if "a \<in> set (ir_edges R)" for a
      using R' that unfolding edge_sound_def by blast+
    have rp: "pattern_vars UNIV (add_suffix_to_pattern x p)" if "pattern_vars UNIV p" for x p
      unfolding add_suffix_to_pattern_def
    proof (rule pattern_map[OF that])
      show "vars_in UNIV {} (add_suffix x v)" if "vars_in UNIV {} v" for v
        unfolding add_suffix_def by (rule vars_map_ident(1)) (use that in \<open>auto simp: maps_in_def vars_eqs vars_in_def split: name_kind.split\<close>)
    qed
    from that consider a b where "a \<in> set (ir_edges L)" "b \<in> set (ir_edges R)" "parallel_sync_edge (ir_states L) (ir_states R) a b = Some e"
      | a w where "a \<in> set (ir_edges L)" "w \<in> set (ir_states R)" "e = parallel_left_edge (ir_states L) a w" | b w where "b \<in> set (ir_edges R)" "w \<in> set (ir_states L)" "e = parallel_right_edge (ir_states R) w b"
      unfolding parallel_unsafe_def by (auto split: option.splits if_splits)
    thus ?thesis
    proof cases
      case (1 a b)
      from 1(3) obtain ev extra \<sigma> \<tau> where u: "unify_patterns (add_suffix_to_pattern ''_1'' (e_pattern a)) (add_suffix_to_pattern ''_2'' (e_pattern b)) = Some (ev, extra, \<sigma>, \<tau>)"
        and p: "e_dst e = parallel_state_id (e_dst a) (e_dst b)" "e_pattern e = ev"
          "e_guard e = Conj ([subst_recv_vars \<sigma> (add_suffix ''_1'' (e_guard a)), subst_recv_vars \<tau> (add_suffix ''_2'' (e_guard b))] @ extra)"
          "e_post e = Conjoin [subst_recv_vars \<sigma> (parallel_operand_post ''_1'' (state_vars (ir_states L) (e_dst a)) (e_post a)), subst_recv_vars \<tau> (parallel_operand_post ''_2'' (state_vars (ir_states R) (e_dst b)) (e_post b))]"
        unfolding parallel_sync_edge_def by (auto split: option.splits)
      note U = unify_vars[OF u rp[OF EL(2)[OF 1(1)]] rp[OF ER(2)[OF 1(2)]]]
      note d = D[OF EL(3)[OF 1(1)] ER(3)[OF 1(2)]]
      have a: "sound (e_guard e) (subst_recv_vars \<sigma> (parallel_operand_post ''_1'' (state_vars (ir_states L) (e_dst a)) (e_post a))) (?s ''_1'' (?V L (e_dst a)))"
        by (rule sound_weaken[OF sound_substs[OF sound_side[OF EL(1)[OF 1(1)] dL]]]) (use U in \<open>auto simp: p(3) conj\<close>)
      have b: "sound (e_guard e) (subst_recv_vars \<tau> (parallel_operand_post ''_2'' (state_vars (ir_states R) (e_dst b)) (e_post b))) (?s ''_2'' (?V R (e_dst b)))"
        by (rule sound_weaken[OF sound_substs[OF sound_side[OF ER(1)[OF 1(2)] dR]]]) (use U in \<open>auto simp: p(3) conj\<close>)
      show ?thesis unfolding edge_sound_def p(1,2,4) d[THEN conjunct1] using both[OF a b] U d by blast
    next
      case (2 a w)
      have w: "fst w \<in> fst ` set (ir_states R)" "state_vars (ir_states R) (fst w) = map fst (st_vars (snd w))" using 2(2) map_of_is_SomeI[OF ids(2), of "fst w" "snd w"] by (simp_all add: state_vars_def)
      note d = D[OF EL(3)[OF 2(1)] w(1)]
      have dw: "distinct (map fst (st_vars (snd w)))" using dR[of "fst w"] unfolding w(2) .
      have "sound (e_guard e) (e_post e) (\<Union>(set (?s ''_1'' (?V L (e_dst a)) # map (\<lambda>(v, _). {v @ ''_2''}) (st_vars (snd w)))))"
        unfolding 2(3) parallel_left_edge_def edge_t.simps
        by (rule sound_conjoin) (use sound_side[OF EL(1)[OF 2(1)] dL] keeps kd[OF dw] in auto)
      thus ?thesis unfolding edge_sound_def 2(3) using d rp[OF EL(2)[OF 2(1)]] ks[of "''_2''" "st_vars (snd w)"] by (simp add: parallel_left_edge_def w(2))
    next
      case (3 b w)
      have w: "fst w \<in> fst ` set (ir_states L)" "state_vars (ir_states L) (fst w) = map fst (st_vars (snd w))" using 3(2) map_of_is_SomeI[OF ids(1), of "fst w" "snd w"] by (simp_all add: state_vars_def)
      note d = D[OF w(1) ER(3)[OF 3(1)]]
      have dw: "distinct (map fst (st_vars (snd w)))" using dL[of "fst w"] unfolding w(2) .
      have "sound (e_guard e) (e_post e) (\<Union>(set (map (\<lambda>(v, _). {v @ ''_1''}) (st_vars (snd w)) @ [?s ''_2'' (?V R (e_dst b))])))"
        unfolding 3(3) parallel_right_edge_def edge_t.simps
        by (rule sound_conjoin) (use sound_side[OF ER(1)[OF 3(1)] dR] keeps kd[OF dw] in \<open>auto simp: sorted_wrt_append intro!: list_all2_appendI\<close>)
      thus ?thesis unfolding edge_sound_def 3(3) using d rp[OF ER(2)[OF 3(1)]] ks[of "''_1''" "st_vars (snd w)"] by (simp add: parallel_right_edge_def w(2) Un_commute)
    qed
  qed
  have "distinct (map fst (st_vars st))" if st: "(q, st) \<in> set (ir_states ?P)" for q st
  proof -
    from st obtain x y where x: "x \<in> set (ir_states L)" "y \<in> set (ir_states R)" "st = parallel_state (snd x) (snd y)" unfolding parallel_unsafe_def by auto
    have d: "distinct (map fst (st_vars (snd x)))" "distinct (map fst (st_vars (snd y)))" using L' R' x(1,2) by auto
    have f: "map fst (map (\<lambda>(v, t). (v @ z, t)) V) = map (\<lambda>v. v @ z) (map fst V)" for z and V :: "(var_name \<times> ty) list" by (induction V) auto
    show ?thesis unfolding x(3) parallel_state_def state.simps map_append f using d by (auto simp: distinct_map inj_on_def)
  qed
  thus ?thesis unfolding ir_sound_def Q using start edge by (auto simp: avoid_sound)
qed

subsection \<open>隠蔽と改名\<close>

theorem hide_sound: "hide H M = Ok N \<Longrightarrow> ir_sound M \<Longrightarrow> ir_sound N"
proof -
  have "pattern_vars UNIV (hide_pattern H p) = pattern_vars UNIV p" for p
    unfolding hide_pattern_def pattern_vars_def by (auto split: option.split)
  thus "hide H M = Ok N \<Longrightarrow> ir_sound M \<Longrightarrow> ir_sound N" unfolding hide_def ir_sound_def edge_sound_def by (auto split: if_splits intro: rev_image_eqI)
qed

theorem rename_sound: "rename E M = Ok N \<Longrightarrow> ir_sound M \<Longrightarrow> ir_sound N"
proof -
  have "pattern_vars UNIV (rename_pattern E p) = pattern_vars UNIV p" for p
    unfolding pattern_vars_def by (induction p rule: inner_pattern.induct) auto
  thus "rename E M = Ok N \<Longrightarrow> ir_sound M \<Longrightarrow> ir_sound N" unfolding rename_def ir_sound_def edge_sound_def Let_def by (auto split: if_splits intro: rev_image_eqI)
qed

subsection \<open>Promotion\<close>

(* 局所の図 L の、手で書いた開始と辺の事後条件の条件。 *)
definition local_sound :: "local_ir \<Rightarrow> bool" where
  "local_sound L \<longleftrightarrow> (\<forall>i \<in> set (l_starts L). sound (ls_guard i) (ls_post i) (set (state_vars (l_states L) (ls_dst i)))) \<and>
     (\<forall>i \<in> set (l_edges L). sound (e_guard i) (e_post i) (set (state_vars (l_states L) (e_dst i)))) \<and>
     (\<forall>(q, st) \<in> set (l_states L). distinct (map fst (st_vars st)))"

(* 持ち上げる前の辺 G は、キーの式と置き換えが事後の状態変数を読まないとき、辞書だけに値を与える。 *)
definition gen_sound :: "liftable_edge \<Rightarrow> bool" where
  "gen_sound G \<longleftrightarrow> pattern_vars UNIV (g_pattern G) \<and> (\<forall>ks \<kappa> \<sigma> gs. vars_in UNIV {} \<kappa> \<longrightarrow> (\<forall>t \<in> snd ` set \<sigma>. vars_in UNIV {} t) \<longrightarrow>
     sound (e_guard (g_make_edge G ks \<kappa> \<sigma> gs)) (e_post (g_make_edge G ks \<kappa> \<sigma> gs)) {g_dict G} \<and> (\<forall>ps. e_post (g_make_edge G ks \<kappa> \<sigma> gs) \<noteq> Conjoin ps))"

lemma make_liftable_edge_sound:
  assumes "pattern_vars UNIV ev"
    and "\<And>\<kappa> \<sigma>. vars_in UNIV {} \<kappa> \<Longrightarrow> \<forall>t \<in> snd ` set \<sigma>. vars_in UNIV {} t \<Longrightarrow> sound (localize (p_dict p) \<kappa> (subst_recv_vars \<sigma> g)) (post \<kappa> \<sigma>) {p_dict p}"
    and "\<And>\<kappa> \<sigma> ps. post \<kappa> \<sigma> \<noteq> Conjoin ps"
  shows "gen_sound (make_liftable_edge j p cons n ev g pre post keeps)"
  unfolding gen_sound_def make_liftable_edge_def Let_def liftable_edge.simps edge_t.simps
  by (intro conjI allI impI) (rule assms(1), rule sound_weaken[OF assms(2)], assumption, assumption, simp add: conj, rule assms(3))

lemma liftable_edges_sound:
  assumes v: "local_vars L" and s: "local_sound L" and G: "G \<in> set (liftable_edges j p cons L)"
  shows "gen_sound G"
proof -
  from G show ?thesis unfolding liftable_edges_def Let_def set_append set_map
  proof (elim UnE imageE)
    fix i assume i: "G = make_liftable_edge j p cons (ls_name i) (ls_pattern i) (ls_guard i)
        (\<lambda>k. Absent (PreVar (p_dict p)) k) (\<lambda>k \<sigma>. put_inst (p_dict p) k (ls_dst i) (subst_recv_vars \<sigma> (ls_post i))) False" "i \<in> set (l_starts L)"
    show ?thesis unfolding i(1) by (rule make_liftable_edge_sound) (use v s i(2) in \<open>auto simp: local_vars_def local_sound_def put_inst_def[of _ _ _ "subst_recv_vars _ _"] intro!: sound_put[unfolded put_inst_def]\<close>)
  next
    fix i assume i: "G = make_liftable_edge j p cons (e_name i) (e_pattern i) (e_guard i)
        (\<lambda>k. AtLocal (PreVar (p_dict p)) k (e_src i)) (\<lambda>k \<sigma>. put_inst (p_dict p) k (e_dst i) (subst_recv_vars \<sigma> (e_post i))) (e_src i = e_dst i \<and> e_writes i = [])" "i \<in> set (l_edges L)"
    show ?thesis unfolding i(1) by (rule make_liftable_edge_sound) (use v s i(2) in \<open>auto simp: local_vars_def local_sound_def put_inst_def[of _ _ _ "subst_recv_vars _ _"] intro!: sound_put[unfolded put_inst_def]\<close>)
  next
    fix i assume i: "G = make_liftable_edge j p cons (le_name i) (le_pattern i) (le_guard i)
        (\<lambda>k. AtLocal (PreVar (p_dict p)) k (le_src i)) (\<lambda>k \<sigma>. remove_inst (p_dict p) k) False" "i \<in> set (l_ends L)"
    show ?thesis unfolding i(1) by (rule make_liftable_edge_sound) (use v i(2) sound_remove in \<open>auto simp: local_vars_def remove_inst_def\<close>)
  qed
qed

(* 辺 y の事後条件は、辞書 ds のそれぞれに値を与える事後条件を並べたものである。 *)
definition parts_sound :: "dict_name list \<Rightarrow> edge \<Rightarrow> bool" where
  "parts_sound ds y \<longleftrightarrow> (\<exists>fs. list_all2 (sound (e_guard y)) fs (map (\<lambda>d. {d}) ds) \<and> (e_post y = Conjoin fs \<or> fs = [e_post y] \<and> (\<forall>ps. e_post y \<noteq> Conjoin ps)))"

lemma lift_pattern_vars: "pattern_vars UNIV (lift_pattern d k p)"
  by (induction d k p rule: lift_pattern.induct) (auto simp: pattern_vars_def vars_eqs split: option.split)

lemma lift_unsynced_edge_sound:
  assumes G: "gen_sound G" shows "parts_sound [g_dict G] (lift_unsynced_edge G) \<and> pattern_vars UNIV (e_pattern (lift_unsynced_edge G))"
proof -
  let ?w = "RecvVar (g_id_param G)" let ?\<kappa> = "lift_key ?w (g_pattern G)"
  obtain \<sigma> gs where v: "lift_field (localize (g_dict G) ?\<kappa>) ?w (g_pattern G) = (\<sigma>, gs)" by (rule prod.exhaust)
  have k: "vars_in UNIV {} ?\<kappa>" by (simp add: vars_lift_key vars_eqs)
  have "\<forall>t \<in> snd ` set \<sigma> \<union> set gs. vars_in UNIV {} t"
    by (rule lift_field_vars'[OF v, of UNIV]) (use G k in \<open>auto simp: gen_sound_def vars_eqs intro: vars_localize\<close>)
  hence s: "\<forall>t \<in> snd ` set \<sigma>. vars_in UNIV {} t" by blast
  show ?thesis using G[unfolded gen_sound_def] k s lift_pattern_vars unfolding parts_sound_def lift_unsynced_edge_def Let_def v prod.case by simp
qed

lemma unify_all_patterns_length: "unify_all_patterns ps = Some (u, extra, \<sigma>s) \<Longrightarrow> length \<sigma>s = length ps"
  by (induction ps arbitrary: u extra \<sigma>s rule: unify_all_patterns.induct) (auto split: option.splits)

lemma lift_synced_edges_sound:
  assumes C: "lift_synced_edges (c, es) gs = Some (ds, e)" and gs: "\<And>g. g \<in> set gs \<Longrightarrow> gen_sound g"
  shows "parts_sound ds e \<and> pattern_vars UNIV (e_pattern e)"
proof -
  let ?q = "g_id_param (hd gs)" and ?I = "[0..<length gs]"
  obtain u extra \<sigma>s \<tau> lgs where un: "unify_all_patterns (map (pattern_at gs) ?I) = Some (u, extra, \<sigma>s)" and L: "lift_field id (iterate_snd (length gs - 1) (RecvVar ?q)) u = (\<tau>, lgs)"
    and eg: "e_guard e = Conj ([subst_recv_vars (compose_substs \<sigma> \<tau>) (e_guard e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map (edge_at gs) ?I)] @ extra @ lgs)"
    and ep: "e_post e = Conjoin [subst_recv_vars (compose_substs \<sigma> \<tau>) (e_post e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map (edge_at gs) ?I)]"
    and d: "ds = map g_dict gs" and pt: "e_pattern e = Recv c ?q"
    by (rule lift_synced_edges_shape[OF C])
  have k: "vars_in A B (key_at gs i)" for A B i by (simp add: key_at_def Let_def vars_lift_key vars_snds vars_eqs)
  have p: "pattern_vars UNIV p" if m: "p \<in> set (map (pattern_at gs) ?I)" for p
  proof -
    from m obtain i where i: "i < length gs" "p = pattern_at gs i" by auto
    have l: "vars_in UNIV {} (localize (g_dict (gs ! i)) (key_at gs i) (add_suffix_to_recv_vars (suffix_at gs i) v))" if "vars_in UNIV {} v" for v
      by (rule vars_localize[OF vars_add_suffix[OF that] k]) simp_all
    have "pattern_vars UNIV (g_pattern (gs ! i))" using gs[OF nth_mem[OF i(1)]] unfolding gen_sound_def by blast
    thus ?thesis unfolding i(2) pattern_at_def localize_pattern_def add_suffix_to_pattern_recv_vars_def by (rule pattern_map_vars) (rule l)
  qed
  note R = unify_all_patterns_vars[OF un p]
  have T: "\<forall>t \<in> snd ` set \<tau> \<union> set lgs. vars_in UNIV {} t"
    by (rule lift_field_vars'[OF L, of UNIV]) (use R in \<open>simp_all add: vars_snds vars_eqs\<close>)
  have s: "\<forall>t \<in> snd ` set (compose_substs \<sigma> \<tau>). vars_in UNIV {} t" if "\<sigma> \<in> set \<sigma>s" for \<sigma>
  proof -
    have "vars_in UNIV {} (subst_recv_vars \<tau> t)" if "vars_in UNIV {} t" for t by (rule vars_substs[OF that]) (use T in blast)
    thus ?thesis unfolding compose_substs_sets using R T that by blast
  qed
  have n: "length \<sigma>s = length gs" using unify_all_patterns_length[OF un] by simp
  let ?P = "\<lambda>i. subst_recv_vars (compose_substs (\<sigma>s ! i) \<tau>) (e_post (edge_at gs i))"
  have ps: "e_post e = Conjoin (map ?P ?I)" unfolding ep by (rule arg_cong[of _ _ Conjoin], rule nth_equalityI) (simp_all add: n)
  have "sound (e_guard e) (?P i) {g_dict (gs ! i)}" if i: "i < length gs" for i
  proof -
    have "\<forall>t \<in> snd ` set (recv_at gs i). vars_in UNIV {} t" unfolding recv_at_def by (auto simp: vars_eqs)
    hence "sound (e_guard (edge_at gs i)) (e_post (edge_at gs i)) {g_dict (gs ! i)}"
      using gs[OF nth_mem[OF i]] k unfolding gen_sound_def edge_at_def by blast
    from sound_substs[OF this s, of "\<sigma>s ! i"] have t: "sound (subst_recv_vars (compose_substs (\<sigma>s ! i) \<tau>) (e_guard (edge_at gs i))) (?P i) {g_dict (gs ! i)}" using i n by simp
    have "(\<sigma>s ! i, edge_at gs i) \<in> set (zip \<sigma>s (map (edge_at gs) ?I))" using i n by (auto simp: set_zip intro!: exI[of _ i])
    hence m: "subst_recv_vars (compose_substs (\<sigma>s ! i) \<tau>) (e_guard (edge_at gs i)) \<in> set [subst_recv_vars (compose_substs \<sigma> \<tau>) (e_guard e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map (edge_at gs) ?I)]" by force
    show ?thesis by (rule sound_weaken[OF t]) (use m in \<open>unfold eg conj set_append, blast\<close>)
  qed
  hence "list_all2 (sound (e_guard e)) (map ?P ?I) (map (\<lambda>d. {d}) ds)" unfolding d by (simp add: list_all2_conv_all_nth)
  thus ?thesis unfolding parts_sound_def ps pt by (auto simp: pattern_vars_def vars_eqs)
qed

(* 辞書のほかの状態変数を変えないという事後条件を加えると、親の状態の状態変数のすべてに値を与える。 *)
lemma keep_vars_except_dicts_sound:
  assumes y: "parts_sound ds y" and d: "distinct ds" "set ds \<subseteq> set (state_vars sts (e_src y))" and v: "distinct (state_vars sts (e_src y))"
  shows "sound (e_guard y) (e_post (keep_vars_except_dicts sts (ds, y))) (set (state_vars sts (e_src y)))"
proof -
  let ?r = "filter (\<lambda>v. v \<notin> set ds) (state_vars sts (e_src y))"
  from y obtain fs where fs: "list_all2 (sound (e_guard y)) fs (map (\<lambda>d. {d}) ds)" and f: "e_post y = Conjoin fs \<or> fs = [e_post y] \<and> (\<forall>ps. e_post y \<noteq> Conjoin ps)"
    unfolding parts_sound_def by blast
  have p: "e_post (keep_vars_except_dicts sts (ds, y)) = Conjoin (fs @ map keep_var ?r)" using f unfolding keep_vars_except_dicts_def Let_def by (cases "e_post y") auto
  have k: "list_all2 (sound (e_guard y)) (map keep_var vs) (map (\<lambda>d. {d}) vs)" for vs by (induction vs) (simp_all add: sound_keep)
  have s: "distinct vs \<Longrightarrow> sorted_wrt (\<lambda>A B. A \<inter> B = {}) (map (\<lambda>d. {d}) vs)" for vs :: "var_name list" by (induction vs) auto
  have "sound (e_guard y) (Conjoin (fs @ map keep_var ?r)) (\<Union>(set (map (\<lambda>d. {d}) (ds @ ?r))))"
    by (rule sound_conjoin) (use fs k in \<open>simp add: list_all2_appendI\<close>, rule s, use d(1) v in auto)
  moreover have "\<Union>(set (map (\<lambda>d. {d}) (ds @ ?r))) = set (state_vars sts (e_src y))" using d(2) by auto
  ultimately show ?thesis unfolding p by simp
qed

lemma promote_sound:
  assumes core: "promote sts chs pl ps syncs = Ok (sts', chs', es')" and e: "e \<in> set es'"
    and parent: "\<And>i p. (i, p) \<in> set ps \<Longrightarrow> p_parent p \<in> fst ` set sts \<and> p_dict p \<in> set (state_vars sts (p_parent p))"
    and env_of: "\<And>q. distinct (state_vars sts q)"
    and locals: "\<And>i p L. (i, p) \<in> set ps \<Longrightarrow> p_ir p = Some L \<Longrightarrow> local_vars L \<and> local_sound L"
  shows "edge_sound sts e \<and> (\<exists>(i, p) \<in> set ps. e_dst e = p_parent p)"
proof (rule promote_edges_dicts[OF core e])
  fix ds y assume y: "e = avoid_recv_var_capture sts (keep_vars_except_dicts sts (ds, y))" and dd: "distinct ds"
    and b: "(\<exists>G. (\<exists>i p L. (i, p) \<in> set ps \<and> dict_local_ir ps (p_dict p) = Some L \<and> G \<in> set (liftable_edges i p (dict_constrains ps (p_dict p)) L)) \<and> ds = [g_dict G] \<and> y = lift_unsynced_edge G) \<or>
      (\<exists>s gs. lift_synced_edges s gs = Some (ds, y) \<and> gs \<noteq> [] \<and> (\<forall>G \<in> set gs. (\<exists>i p L. (i, p) \<in> set ps \<and> dict_local_ir ps (p_dict p) = Some L \<and> G \<in> set (liftable_edges i p (dict_constrains ps (p_dict p)) L)) \<and> g_parent G = g_parent (hd gs)))"
  define gen where "gen G \<longleftrightarrow> (\<exists>i p L. (i, p) \<in> set ps \<and> dict_local_ir ps (p_dict p) = Some L \<and> G \<in> set (liftable_edges i p (dict_constrains ps (p_dict p)) L))" for G
  have G: "gen_sound G \<and> (\<exists>(i, p) \<in> set ps. g_parent G = p_parent p) \<and> g_dict G \<in> set (state_vars sts (g_parent G)) \<and>
      (\<forall>os \<kappa> \<sigma> gs. e_src (g_make_edge G os \<kappa> \<sigma> gs) = g_parent G \<and> e_dst (g_make_edge G os \<kappa> \<sigma> gs) = g_parent G)" if g: "gen G" for G
  proof -
    from g obtain i p L where p: "(i, p) \<in> set ps" "dict_local_ir ps (p_dict p) = Some L" "G \<in> set (liftable_edges i p (dict_constrains ps (p_dict p)) L)" unfolding gen_def by blast
    have L: "local_vars L \<and> local_sound L" using dict_local_ir_block[OF p(2)] locals by blast
    have "g_parent G = p_parent p \<and> g_dict G = p_dict p \<and> (\<forall>os \<kappa> \<sigma> gs. e_src (g_make_edge G os \<kappa> \<sigma> gs) = g_parent G \<and> e_dst (g_make_edge G os \<kappa> \<sigma> gs) = g_parent G)"
      using p(3) by (auto simp: liftable_edges_def make_liftable_edge_def Let_def)
    thus ?thesis using liftable_edges_sound[OF _ _ p(3)] L parent[OF p(1)] p(1) by auto
  qed
  have Y: "parts_sound ds y \<and> pattern_vars UNIV (e_pattern y) \<and> set ds \<subseteq> set (state_vars sts (e_src y)) \<and> e_dst y = e_src y \<and> (\<exists>(i, p) \<in> set ps. e_src y = p_parent p)"
    using b[folded gen_def]
  proof (elim disjE exE conjE)
    fix G assume g: "gen G" "ds = [g_dict G]" "y = lift_unsynced_edge G"
    have s: "e_src y = g_parent G" "e_dst y = g_parent G" using G[OF g(1)] unfolding g(3) lift_unsynced_edge_def Let_def by (simp_all split: prod.split)
    show ?thesis unfolding s using G[OF g(1)] lift_unsynced_edge_sound[of G] unfolding g(2,3) by auto
  next
    fix s gs assume c: "lift_synced_edges s gs = Some (ds, y)" "gs \<noteq> []" and g: "\<forall>G \<in> set gs. gen G \<and> g_parent G = g_parent (hd gs)"
    obtain c' es where s': "s = (c', es)" by (rule prod.exhaust)
    have h: "gen (hd gs)" using g c(2) by simp
    have dg: "ds = map g_dict gs" by (rule lift_synced_edges_shape[OF c(1)[unfolded s']])
    have "e_src y = e_src (edge_at gs 0) \<and> e_dst y = e_dst (edge_at gs 0)" by (rule lift_synced_edges_shape[OF c(1)[unfolded s']]) (use c(2) in blast)
    moreover have "gs ! 0 = hd gs" using c(2) by (simp add: hd_conv_nth)
    ultimately have s: "e_src y = g_parent (hd gs)" "e_dst y = g_parent (hd gs)" using G[OF h] unfolding edge_at_def by simp_all
    have i: "gen_sound K" "g_dict K \<in> set (state_vars sts (g_parent (hd gs)))" if "K \<in> set gs" for K using G[of K] g that by metis+
    show ?thesis unfolding s using lift_synced_edges_sound[OF c(1)[unfolded s'] i(1)] i(2) G[OF h] unfolding dg by auto
  qed
  have "edge_sound sts (keep_vars_except_dicts sts (ds, y))"
    unfolding edge_sound_def keep_vars_except_dicts_vars using keep_vars_except_dicts_sound[OF _ dd _ env_of] Y parent by (auto simp: keep_vars_except_dicts_def Let_def)
  hence "edge_sound sts e" unfolding y by (rule avoid_sound)
  moreover have "e_dst e = e_dst y" unfolding y by (simp add: avoid_ends keep_vars_except_dicts_vars)
  ultimately show ?thesis using Y by auto
qed

lemma promote_states: "promote sts chs pl ps syncs = Ok (sts', chs', es') \<Longrightarrow> sts' = filter (\<lambda>(i, s). i \<notin> fst ` set ps) sts"
proof -
  assume core: "promote sts chs pl ps syncs = Ok (sts', chs', es')"
  have err: "((if c then Err m else x) = Ok y) = (\<not> c \<and> x = Ok y)" for c m x and y :: "(state_id \<times> state) list \<times> (chan_name \<times> ty) list \<times> edge list" by simp
  have opt: "((case z of Some e \<Rightarrow> Err e | None \<Rightarrow> x) = Ok y) = (z = None \<and> x = Ok y)" for z x and y :: "(state_id \<times> state) list \<times> (chan_name \<times> ty) list \<times> edge list"
    by (cases z) simp_all
  show ?thesis using core[unfolded promote_def Let_def err opt result.inject prod.inject] by (elim conjE) (rule sym)
qed

(* 局所の図 L とその内側の局所の図の、手で書いた事後条件の条件。 *)
function nested_sound :: "local_ir \<Rightarrow> bool" where
  "nested_sound (Local sts chs ss es ts ps sy) \<longleftrightarrow> local_sound (Local sts chs ss es ts ps sy) \<and> (\<forall>(j, p) \<in> set ps. \<forall>L. p_ir p = Some L \<longrightarrow> nested_sound L)"
  by pat_completeness auto
termination by (relation "measure size") (auto intro: inner_smaller)

lemma flat_inner_keys: "fst ` set (flat_inner ps) = fst ` set ps" unfolding flat_inner_def by (force simp: image_iff)

lemma flat_inner_from:
  assumes "(i, p) \<in> set (flat_inner ps)"
  shows "\<exists>q. (i, q) \<in> set ps \<and> p_parent p = p_parent q \<and> p_dict p = p_dict q \<and> (\<forall>K. p_ir p = Some K \<longrightarrow> (\<exists>M. p_ir q = Some M \<and> promote_all_local M = Ok K))"
  using assms unfolding flat_inner_def by (auto simp: promote_with_local_ir_def split: option.splits result.splits)

lemma flat_inner_parent:
  assumes "(i, p) \<in> set (flat_inner ps)" "\<And>i p. (i, p) \<in> set ps \<Longrightarrow> A (p_parent p) (p_dict p)" shows "A (p_parent p) (p_dict p)"
proof -
  from flat_inner_from[OF assms(1)] obtain q where "(i, q) \<in> set ps" "p_parent p = p_parent q" "p_dict p = p_dict q" by blast
  thus ?thesis using assms(2) by simp
qed

lemma edge_sound_filter: "edge_sound sts e \<Longrightarrow> e_dst e \<notin> X \<Longrightarrow> edge_sound (filter (\<lambda>(i, s). i \<notin> X) sts) e"
  unfolding edge_sound_def by (force simp: state_vars_filter)

(* 入れ子の Promotion で平らにした局所の図も、条件を満たす。 *)
theorem promote_all_local_sound: "nested_ok L \<Longrightarrow> local_scoped L \<Longrightarrow> nested_sound L \<Longrightarrow> promote_all_local L = Ok L' \<Longrightarrow> local_sound L'"
proof (induction L arbitrary: L' rule: promote_all_local.induct)
  case (1 sts chs ss es ts ps sy)
  let ?X = "fst ` set ps"
  note O = 1(2)[unfolded nested_ok.simps] and S = 1(3)[unfolded local_scoped.simps] and P = 1(4)[unfolded nested_sound.simps]
  have ends: "\<forall>i \<in> set ss. ls_dst i \<notin> ?X" "\<forall>i \<in> set es. e_dst i \<notin> ?X" using O[THEN conjunct2, THEN conjunct1] O[THEN conjunct2, THEN conjunct2, THEN conjunct1] by simp_all
  have LS: "local_sound (Local sts chs ss es ts ps sy)" by (rule P[THEN conjunct1])
  from 1(5) obtain sts' chs' es' where core: "promote sts chs (fieldless_names (map inner_pattern (local_patterns (Local sts chs ss es ts ps sy)))) (flat_inner ps) sy = Ok (sts', chs', es')"
    and L': "L' = Local sts' chs' ss (es @ es') ts [] []" unfolding promote_all_local_iff by blast
  have st: "sts' = filter (\<lambda>(i, s). i \<notin> ?X) sts" using promote_states[OF core] unfolding flat_inner_keys .
  have B: "p_parent p \<in> fst ` set sts \<and> p_parent p \<notin> ?X \<and> p_dict p \<in> set (state_vars sts (p_parent p))" if "(j, p) \<in> set ps" for j p
    using bspec[OF O[THEN conjunct2, THEN conjunct2, THEN conjunct2, THEN conjunct2] that, unfolded prod.case] by (elim conjE) (intro conjI; assumption)
  have E: "edge_sound sts e \<and> (\<exists>(i, p) \<in> set (flat_inner ps). e_dst e = p_parent p)" if e: "e \<in> set es'" for e
  proof (rule promote_sound[OF core e])
    show "p_parent p \<in> fst ` set sts \<and> p_dict p \<in> set (state_vars sts (p_parent p))" if "(i, p) \<in> set (flat_inner ps)" for i p
      by (rule flat_inner_parent[OF that]) (use B in blast)
    show "distinct (state_vars sts q)" for q by (rule distinct_vars) (use LS in \<open>simp add: local_sound_def\<close>)
    show "local_vars K \<and> local_sound K" if k: "(i, p) \<in> set (flat_inner ps)" "p_ir p = Some K" for i p K
    proof -
      from flat_inner_from[OF k(1)] k(2) obtain q M where m: "(i, q) \<in> set ps" "p_ir q = Some M" "promote_all_local M = Ok K" by blast
      have a: "nested_ok M" "local_scoped M" "nested_sound M" using O S P m(1,2) by blast+
      show ?thesis using local_ok_vars[OF promote_all_local_local[OF a(1,2) m(3)]] 1(1)[OF m(1) refl m(2) a m(3)] ..
    qed
  qed
  have X: "e_dst e \<notin> ?X" if e: "e \<in> set es'" for e
  proof -
    from E[OF e] obtain i p where p: "(i, p) \<in> set (flat_inner ps)" "e_dst e = p_parent p" by blast
    show ?thesis unfolding p(2) by (rule flat_inner_parent[OF p(1)]) (use B in blast)
  qed
  have "sound (e_guard e) (e_post e) (set (state_vars sts' (e_dst e)))" if "e \<in> set es'" for e
    using E[OF that] X[OF that] unfolding st edge_sound_def by (simp add: state_vars_filter)
  thus ?case using LS ends unfolding L' local_sound_def by (auto simp: st state_vars_filter)
qed

(* promote の親の状態は、図の状態であって promote の状態ではなく、辞書をもつ。手で書いた開始と辺は、promote の状態に入らない。 *)
definition promotes_ok :: "ir \<Rightarrow> bool" where
  "promotes_ok M \<longleftrightarrow> s_dst (ir_start M) \<notin> fst ` set (ir_promotes M) \<and> (\<forall>e \<in> set (ir_edges M). e_dst e \<notin> fst ` set (ir_promotes M)) \<and>
     (\<forall>(i, p) \<in> set (ir_promotes M). p_parent p \<in> fst ` set (ir_states M) \<and> p_parent p \<notin> fst ` set (ir_promotes M) \<and> p_dict p \<in> set (state_vars (ir_states M) (p_parent p)))"

theorem promote_all_sound:
  assumes ok: "promote_all M = Ok N" and M: "ir_sound M" "promotes_ok M"
    and locals: "\<And>i p L. (i, p) \<in> set (ir_promotes M) \<Longrightarrow> p_ir p = Some L \<Longrightarrow> nested_ok L \<and> local_scoped L \<and> nested_sound L"
  shows "ir_sound N"
proof -
  let ?ps = "ir_promotes M" let ?X = "fst ` set ?ps" and ?sts = "ir_states M"
  note M' = M(1)[unfolded ir_sound_def] and B = M(2)[unfolded promotes_ok_def]
  from ok obtain sts chs es where core: "promote ?sts (ir_channels M) (original_fieldless_names M) (flat_inner ?ps) (ir_syncs M) = Ok (sts, chs, es)"
    and N: "N = M\<lparr>ir_states := sts, ir_channels := chs, ir_edges := ir_edges M @ es, ir_promotes := [], ir_syncs := []\<rparr>" unfolding promote_all_iff by blast
  have st: "sts = filter (\<lambda>(i, s). i \<notin> ?X) ?sts" using promote_states[OF core] unfolding flat_inner_keys .
  have B': "p_parent p \<in> fst ` set ?sts \<and> p_dict p \<in> set (state_vars ?sts (p_parent p))" if "(i, p) \<in> set ?ps" for i p using B that by blast
  have E: "edge_sound ?sts e \<and> (\<exists>(i, p) \<in> set (flat_inner ?ps). e_dst e = p_parent p)" if e: "e \<in> set es" for e
  proof (rule promote_sound[OF core e])
    show "p_parent p \<in> fst ` set ?sts \<and> p_dict p \<in> set (state_vars ?sts (p_parent p))" if "(i, p) \<in> set (flat_inner ?ps)" for i p
      by (rule flat_inner_parent[OF that]) (rule B')
    show "distinct (state_vars ?sts q)" for q by (rule distinct_vars) (use M' in blast)
    show "local_vars K \<and> local_sound K" if k: "(i, p) \<in> set (flat_inner ?ps)" "p_ir p = Some K" for i p K
    proof -
      from flat_inner_from[OF k(1)] k(2) obtain q L where m: "(i, q) \<in> set ?ps" "p_ir q = Some L" "promote_all_local L = Ok K" by blast
      note a = locals[OF m(1,2)]
      show ?thesis using a local_ok_vars[OF promote_all_local_local[OF _ _ m(3)]] promote_all_local_sound[OF _ _ _ m(3)] by blast
    qed
  qed
  have X: "e_dst e \<notin> ?X" if e: "e \<in> set es" for e
  proof -
    from E[OF e] obtain i p where p: "(i, p) \<in> set (flat_inner ?ps)" "e_dst e = p_parent p" by blast
    show ?thesis unfolding p(2) by (rule flat_inner_parent[OF p(1)]) (use B in blast)
  qed
  have "edge_sound sts e" if "e \<in> set (ir_edges M @ es)" for e
    unfolding st by (rule edge_sound_filter) (use that M' E X B in auto)
  moreover have "s_dst (ir_start M) \<in> fst ` set sts" using M'[THEN conjunct2, THEN conjunct1] B[THEN conjunct1] unfolding st by force
  moreover have "state_vars sts (s_dst (ir_start M)) = state_vars ?sts (s_dst (ir_start M))" unfolding st by (rule state_vars_filter[OF B[THEN conjunct1]])
  moreover have "\<forall>(q, st) \<in> set sts. distinct (map fst (st_vars st))" using M'[THEN conjunct2, THEN conjunct2, THEN conjunct2] unfolding st by auto
  ultimately show ?thesis using M'[THEN conjunct1] unfolding ir_sound_def N by simp
qed

end

section \<open>生成したモデルの条件\<close>

(* 言語グルーが IST の有限モードの意味と無限モードの意味を保つとき、生成したモデルは model_both_steps_of_ir の init_post_sound と trans_post_sound を満たす。
   図の演算の結果 M が ir_sound を満たすことは、この理論の定理が示す。式についての仮定 renderable は、emit が受け取る式の条件である。 *)
locale ist_finite_render = ist_finite denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post
    denotes is_true pair state_value member_value lookup denotes_posts dict_put dict_delete record_of +
  glue_meaning_finite denotes is_true denotes_type pair state_value member_value lookup render text_value text_guard text_post parsed denotes_posts dict_put dict_delete record_of text_posts
  for denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of denotes_post
    and denotes is_true pair state_value member_value lookup denotes_posts dict_put dict_delete record_of
    and render :: "ist \<Rightarrow> 'exp" and text_value text_guard text_post parsed text_posts
begin

theorem rendered_init_post_sound:
  assumes M: "ir_sound M" and p: "renderable parsed [] [] (state_vars (ir_states M) (s_dst (ir_start M))) (s_post (ir_start M))"
    and q: "q \<in> set (text_posts (render (s_post (ir_start M))) Map.empty Map.empty)"
  shows "text_post (render (s_post (ir_start M))) Map.empty Map.empty q" "dom q = set (state_vars (ir_states M) (s_dst (ir_start M)))"
proof -
  have "sound_at (s_post (ir_start M)) (set (state_vars (ir_states M) (s_dst (ir_start M)))) Map.empty Map.empty"
    using M unfolding ir_sound_def by (auto intro!: soundD simp: conj)
  moreover have "q \<in> set (denotes_posts (s_post (ir_start M)) Map.empty Map.empty)" using q render_posts[OF p, of Map.empty Map.empty] by simp
  ultimately have "dom q = set (state_vars (ir_states M) (s_dst (ir_start M))) \<and> is_true (denotes (s_post (ir_start M)) Map.empty Map.empty q)"
    unfolding sound_at_def by simp
  thus "text_post (render (s_post (ir_start M))) Map.empty Map.empty q" "dom q = set (state_vars (ir_states M) (s_dst (ir_start M)))"
    using render_post[OF p, of Map.empty Map.empty q] by simp_all
qed

theorem rendered_trans_post_sound:
  assumes M: "ir_sound M" and e: "e \<in> set (ir_edges M)" and g: "renderable parsed xs vs [] (e_guard e)" and p: "renderable parsed xs vs (state_vars (ir_states M) (e_dst e)) (e_post e)"
    and m: "dom m = set xs" "dom r = set vs" "text_guard (render (e_guard e)) m r" and q: "q \<in> set (text_posts (render (e_post e)) m r)"
  shows "text_post (render (e_post e)) m r q" "dom q = set (state_vars (ir_states M) (e_dst e))"
proof -
  have "sound (e_guard e) (e_post e) (set (state_vars (ir_states M) (e_dst e)))" using M e unfolding ir_sound_def edge_sound_def by blast
  hence "sound_at (e_post e) (set (state_vars (ir_states M) (e_dst e))) m r" by (rule soundD) (use render_guard[OF g m(1,2)] m(3) in simp)
  moreover have "q \<in> set (denotes_posts (e_post e) m r)" using q render_posts[OF p m(1,2)] by simp
  ultimately have "dom q = set (state_vars (ir_states M) (e_dst e)) \<and> is_true (denotes (e_post e) m r q)" unfolding sound_at_def by simp
  thus "text_post (render (e_post e)) m r q" "dom q = set (state_vars (ir_states M) (e_dst e))" using render_post[OF p m(1,2)] by simp_all
qed

end

end
