(* promote_all の結果に名前の捕獲がないこと：promote_all の結果は、render_correct（Glue_Proofs）の仮定 ir_capture_free を満たす（promote_all_capture_free）。

   promote_all は、生成した辺ごとに検査 unavoidable_capture をしてから、受信変数の名前を改める（avoid_recv_var_capture）。
   検査に通った辺に名前の捕獲がないこと（avoid_edge_capture_free）は、辺の式が、その辺の受信変数だけを読むことを仮定する。
   この理論は、局所の図の辺の式と constrain のガードが、読んでよい受信変数だけを読むとき（ir_locals_scoped）、
   生成したどの辺もこの仮定を満たすことを証明する。対象は、sync をもつ Promotion と、入れ子の Promotion を含む。 *)
theory Glue_Promotion_Proofs imports Glue_Proofs IR_Promotion_Sync_Proofs begin

section \<open>局所の図の受信変数の有効範囲\<close>

(* イベントパターン p は ✓ でなく、その式が読む受信変数は、K の要素か、p の受信変数である。 *)
definition pattern_reads :: "string set \<Rightarrow> event_pattern \<Rightarrow> bool" where
  "pattern_reads K p \<longleftrightarrow> inner_pattern p \<noteq> event_pattern_t.Tick \<and>
     (\<forall>v. pattern_field (inner_pattern p) = Some v \<longrightarrow> recv_names v \<subseteq> K \<union> set (recv_vars_of p))"

(* 局所の図の辺のイベントパターン p は ✓ でなく、p の式と辺の式 gs は、p の受信変数だけを読む。 *)
definition reads_own :: "event_pattern \<Rightarrow> ist list \<Rightarrow> bool" where
  "reads_own p gs \<longleftrightarrow> pattern_reads {} p \<and> (\<forall>g \<in> set gs. recv_names g \<subseteq> set (recv_vars_of p))"

(* promote p の constrain のガードは、p の ID の引数名と、値に付けた識別子と、同じイベントで同時に動く辞書の ID の引数名だけを読む。
   リテラルは、受信変数を読まない。 *)
definition constrain_reads :: "sync list \<Rightarrow> (state_id \<times> promote) list \<Rightarrow> promote \<Rightarrow> constrain_form \<times> ist \<Rightarrow> bool" where
  "constrain_reads ss ps p h \<longleftrightarrow> (case h of (f, g) \<Rightarrow>
     recv_names g \<subseteq> set (p_id_param p # constrain_arg f @ sync_keys ss (other_dict_id_params ps p) (p_dict p) (constrain_name f)) \<and>
     (\<forall>c l. f = CLit c l \<longrightarrow> recv_names l = {}))"

(* 局所の図 L の辺と constrain は、読んでよい受信変数だけを読む。入れ子の局所の図も同じである。 *)
function local_scoped :: "local_ir \<Rightarrow> bool" where
  "local_scoped (Local sts chs ss es ts ps sy) \<longleftrightarrow>
     (\<forall>i \<in> set ss. reads_own (ls_pattern i) [ls_guard i, ls_post i]) \<and> (\<forall>i \<in> set es. reads_own (e_pattern i) [e_guard i, e_post i]) \<and>
     (\<forall>i \<in> set ts. reads_own (le_pattern i) [le_guard i]) \<and>
     (\<forall>(j, p) \<in> set ps. (\<forall>h \<in> set (p_constrains p). constrain_reads sy ps p h) \<and> (\<forall>L. p_ir p = Some L \<longrightarrow> local_scoped L))"
  by pat_completeness auto
termination by (relation "measure size") (auto intro: inner_smaller)

(* 内部表現 M のどの promote の局所の図と constrain も、読んでよい受信変数だけを読む。 *)
definition ir_locals_scoped :: "ir \<Rightarrow> bool" where
  "ir_locals_scoped M \<longleftrightarrow> (\<forall>(j, p) \<in> set (ir_promotes M).
     (\<forall>h \<in> set (p_constrains p). constrain_reads (ir_syncs M) (ir_promotes M) p h) \<and> (\<forall>L. p_ir p = Some L \<longrightarrow> local_scoped L))"

section \<open>式の書き換えと受信変数\<close>

lemma recv_more:
  "recv_names (Fst a) = recv_names a" "recv_names (Snd a) = recv_names a" "recv_names (Absent a b) = recv_names a \<union> recv_names b"
  "recv_names (AtLocal a b i) = recv_names a \<union> recv_names b" "recv_names (Implies a b) = recv_names a \<union> recv_names b"
  "recv_names (PutVars d a b k i q) = recv_names a \<union> recv_names b \<union> recv_names k \<union> recv_names q"
  "recv_names (RemoveVars d a b k) = recv_names a \<union> recv_names b \<union> recv_names k"
  "recv_names (Typed a t) = recv_names a" "recv_names (Member a n) = recv_names a" "recv_names (Subscript a b) = recv_names a \<union> recv_names b"
  unfolding recv_names_def by auto

lemmas recv_eqs = recv_names_simps recv_more

lemma recv_map_ident:
  assumes "n \<in> recv_names (map_ident f e)"
  shows "(\<exists>m \<in> recv_names e. n \<in> recv_names (f (RecvVar m))) \<or> (\<exists>m. n \<in> recv_names (f (PreVar m))) \<or> (\<exists>m. n \<in> recv_names (f (PostVar m)))"
proof -
  from assms obtain c where "(NRecv, n, c) \<in> set (names_in_ist (map_ident f e))" unfolding recv_names_def by (elim CollectE exE)
  moreover have "m \<in> recv_names e" if "(NRecv, m, d) \<in> set (names_in_ist e)" for m d unfolding recv_names_def using that by (intro CollectI exI)
  ultimately show ?thesis using names_map_ident(1) by meson
qed

lemma recv_localize: "recv_names (localize d \<kappa> e) \<subseteq> recv_names e \<union> recv_names \<kappa>"
  unfolding localize_def by (rule subsetI, drule recv_map_ident) (simp add: recv_eqs)

lemma recv_add_suffix_vars: "recv_names (add_suffix_to_recv_vars x e) \<subseteq> (\<lambda>n. n @ x) ` recv_names e"
  unfolding add_suffix_to_recv_vars_def by (rule subsetI, drule recv_map_ident) (auto simp: recv_eqs)

lemma recv_substs_into:
  assumes "recv_names g - fst ` set \<sigma> \<subseteq> V" "\<And>t. t \<in> snd ` set \<sigma> \<Longrightarrow> recv_names t \<subseteq> V"
  shows "recv_names (subst_recv_vars \<sigma> g) \<subseteq> V"
  by (intro order_trans[OF recv_substs] Un_least UN_least assms)

lemma compose_substs_sets:
  "fst ` set (compose_substs \<sigma> \<tau>) = fst ` set \<sigma> \<union> fst ` set \<tau>" "snd ` set (compose_substs \<sigma> \<tau>) = subst_recv_vars \<tau> ` snd ` set \<sigma> \<union> snd ` set \<tau>"
  by (auto simp: compose_substs_def image_Un image_image case_prod_beta)

lemma recv_snds: "recv_names (iterate_snd i w) = recv_names w" by (induction i arbitrary: w) (simp_all add: recv_eqs)

lemma recv_lift_key: "recv_names (lift_key w p) = recv_names w" by (simp add: lift_key_def recv_eqs)

context ist_builtin begin

(* 辺の式が辺の受信変数だけを読むことは、名前の捕獲を避けても、変えない状態変数を加えても保たれる。 *)
lemma recv_avoid: "edge_scoped e \<Longrightarrow> edge_scoped (avoid_recv_var_capture sts e) \<and> (inner_pattern (e_pattern e) \<noteq> event_pattern_t.Tick \<longrightarrow> inner_pattern (e_pattern (avoid_recv_var_capture sts e)) \<noteq> event_pattern_t.Tick)"
proof (cases "recv_vars_of (e_pattern e)")
  case Nil
  assume "edge_scoped e" thus ?thesis unfolding avoid_recv_var_capture_def Nil by simp
next
  case (Cons x xs)
  assume e: "edge_scoped e"
  have xs: "xs = []" by (rule recv_single[OF Cons])
  have p: "recv_vars_of (map_pattern s (\<lambda>_. y) q) = [y] \<and> pattern_field (inner_pattern (map_pattern s (\<lambda>_. y) q)) = Some (RecvVar y) \<and>
      inner_pattern (map_pattern s (\<lambda>_. y) q) \<noteq> event_pattern_t.Tick" if "recv_vars_of q = x # xs" for s y and q :: event_pattern
    using that by (induction q rule: recv_vars_of.induct) simp_all
  have s: "recv_names (subst_recv_vars [(x, RecvVar y)] g) \<subseteq> {y}" if "recv_names g \<subseteq> {x}" for g y
    by (rule recv_substs_into) (use that in \<open>auto simp: recv_eqs\<close>)
  have "edge_scoped (e\<lparr>e_pattern := map_pattern (subst_recv_vars [(x, RecvVar y)]) (\<lambda>_. y) (e_pattern e), e_guard := subst_recv_vars [(x, RecvVar y)] (e_guard e),
      e_post := subst_recv_vars [(x, RecvVar y)] (e_post e)\<rparr>)" for y
    using e s unfolding scoped_exprs by (simp add: p[OF Cons] Cons xs recv_eqs)
  thus ?thesis using e p[OF Cons] unfolding avoid_recv_var_capture_def Cons by (simp add: Let_def)
qed

end

lemma recv_keep_vars_except_dicts: "edge_scoped e \<Longrightarrow> edge_scoped (keep_vars_except_dicts sts (ds, e)) \<and> e_pattern (keep_vars_except_dicts sts (ds, e)) = e_pattern e"
  unfolding keep_vars_except_dicts_def scoped_exprs Let_def by (cases "e_post e") (auto simp: recv_eqs recv_keep)

section \<open>イベントパターンの単一化と受信変数\<close>

lemma unify_reads:
  assumes "unify_patterns p q = Some (ev, extra, \<sigma>, \<tau>)" and "pattern_reads K p" "pattern_reads K q"
  shows "pattern_reads K ev" "set (recv_vars_of p) \<subseteq> fst ` set \<sigma> \<union> set (recv_vars_of ev)" "set (recv_vars_of q) \<subseteq> fst ` set \<tau> \<union> set (recv_vars_of ev)"
    "t \<in> snd ` set \<sigma> \<union> snd ` set \<tau> \<union> set extra \<Longrightarrow> recv_names t \<subseteq> K \<union> set (recv_vars_of ev)"
    "extra \<noteq> [] \<or> recv_vars_of q = [] \<Longrightarrow> recv_vars_of ev = []"
  using assms by (cases p; cases q; auto simp: pattern_reads_def recv_eqs split: if_splits)+

lemma unify_all_patterns_reads:
  assumes "unify_all_patterns ps = Some (u, gs, \<sigma>s)" and "\<And>p. p \<in> set ps \<Longrightarrow> pattern_reads K p"
  shows "pattern_reads K u \<and> length \<sigma>s = length ps \<and> (\<forall>g \<in> set gs. recv_names g \<subseteq> K) \<and> (gs \<noteq> [] \<longrightarrow> recv_vars_of u = []) \<and>
    (\<forall>i < length ps. set (recv_vars_of (ps ! i)) \<subseteq> fst ` set (\<sigma>s ! i) \<union> set (recv_vars_of u) \<and>
       (\<forall>t \<in> snd ` set (\<sigma>s ! i). recv_names t \<subseteq> K \<union> set (recv_vars_of u)))"
  using assms
proof (induction ps arbitrary: u gs \<sigma>s rule: unify_all_patterns.induct)
  case (3 e e' es)
  let ?ps = "e' # es"
  from 3(2) obtain u0 gs0 \<sigma>0 gs' \<sigma>a \<sigma>b where a: "unify_all_patterns ?ps = Some (u0, gs0, \<sigma>0)" and b: "unify_patterns e u0 = Some (u, gs', \<sigma>a, \<sigma>b)"
    and r: "gs = gs' @ map (subst_recv_vars \<sigma>b) gs0" "\<sigma>s = \<sigma>a # map (\<lambda>\<sigma>. compose_substs \<sigma> \<sigma>b) \<sigma>0"
    by (auto split: option.splits)
  note I = 3(1)[OF a 3(3)[OF list.set_intros(2)]]
  note U = unify_reads[OF b 3(3)[OF list.set_intros(1)] I[THEN conjunct1]]
  let ?V = "K \<union> set (recv_vars_of u)"
  have s: "recv_names (subst_recv_vars \<sigma>b t) \<subseteq> ?V" if "recv_names t \<subseteq> K \<union> set (recv_vars_of u0)" for t
    by (rule recv_substs_into) (use that U(3,4) in blast)+
  have h: "set (recv_vars_of ((e # ?ps) ! i)) \<subseteq> fst ` set (\<sigma>s ! i) \<union> set (recv_vars_of u) \<and> (\<forall>t \<in> snd ` set (\<sigma>s ! i). recv_names t \<subseteq> ?V)"
    if i: "i < length (e # ?ps)" for i
  proof (cases i)
    case 0 thus ?thesis unfolding r using U(2,4) by simp
  next
    case (Suc j)
    hence j: "j < length ?ps" "j < length \<sigma>0" using i I by simp_all
    have "\<sigma>s ! i = compose_substs (\<sigma>0 ! j) \<sigma>b" unfolding r Suc using j(2) by simp
    moreover have "set (recv_vars_of (?ps ! j)) \<subseteq> fst ` set (\<sigma>0 ! j) \<union> set (recv_vars_of u0)" "\<forall>t \<in> snd ` set (\<sigma>0 ! j). recv_names t \<subseteq> K \<union> set (recv_vars_of u0)"
      using I j(1) by blast+
    ultimately show ?thesis unfolding Suc nth_Cons_Suc using s U(3,4) by (simp only: compose_substs_sets) blast
  qed
  moreover have z: "gs \<noteq> [] \<longrightarrow> recv_vars_of u = []" unfolding r using U(5) I by auto
  moreover have "recv_names g \<subseteq> K" if g: "g \<in> set gs" for g
  proof -
    from g consider "g \<in> set gs'" | t where "t \<in> set gs0" "g = subst_recv_vars \<sigma>b t" unfolding r by auto
    hence "recv_names g \<subseteq> ?V"
    proof cases
      case 1 thus ?thesis using U(4) by blast
    next
      case 2 show ?thesis unfolding 2(2) by (rule s) (use I 2(1) in blast)
    qed
    moreover have "recv_vars_of u = []" using z g by auto
    ultimately show ?thesis by simp
  qed
  moreover have "length \<sigma>s = length (e # ?ps)" using I unfolding r by simp
  ultimately show ?case using U(1) by blast
qed auto

(* 大局の値から読む局所の値は、大局の値を受信する識別子だけを読む。 *)
lemma lift_field_reads:
  assumes "lift_field loc w p = (\<sigma>, gs)" "pattern_reads K p" "recv_names w \<subseteq> V" "\<And>t. recv_names t \<subseteq> K \<Longrightarrow> recv_names (loc t) \<subseteq> V"
  shows "set (recv_vars_of p) \<subseteq> fst ` set \<sigma> \<and> (\<forall>t \<in> snd ` set \<sigma> \<union> set gs. recv_names t \<subseteq> V)"
  using assms by (induction loc w p arbitrary: \<sigma> gs rule: lift_field.induct) (auto simp: pattern_reads_def recv_eqs)

lemma lift_pattern_reads:
  "inner_pattern p \<noteq> event_pattern_t.Tick \<Longrightarrow> recv_vars_of (lift_pattern d k p) = [k] \<and> pattern_field (inner_pattern (lift_pattern d k p)) = Some (RecvVar k) \<and>
     inner_pattern (lift_pattern d k p) \<noteq> event_pattern_t.Tick"
  by (induction d k p rule: lift_pattern.induct) simp_all

section \<open>持ち上げた辺の受信変数\<close>

lemma constrain_guard_reads:
  assumes "constrain_guard loc \<kappa> f g p = Some g'" and "pattern_reads {} p" and "\<And>t. recv_names t \<subseteq> set (recv_vars_of p) \<Longrightarrow> recv_names (loc t) \<subseteq> V"
    and "\<And>t. t \<in> snd ` set \<kappa> \<Longrightarrow> recv_names t \<subseteq> V" and "recv_names g \<subseteq> set (constrain_arg f) \<union> fst ` set \<kappa>" and "\<And>c l. f = CLit c l \<Longrightarrow> recv_names l = {}"
  shows "recv_names g' \<subseteq> V"
proof -
  have s: "recv_names (subst_recv_vars \<kappa> g) \<subseteq> V" if "constrain_arg f = []" by (rule recv_substs_into) (use assms(4,5) that in auto)
  have q: "recv_names (subst_recv_vars ((y, loc t) # \<kappa>) g) \<subseteq> V" if "constrain_arg f = [y]" "recv_names t \<subseteq> set (recv_vars_of p)" for y t
    by (rule recv_substs_into) (use assms(3)[OF that(2)] assms(4,5) that(1) in auto)
  show ?thesis
  proof (cases f)
    case (CBind c y)
    have "g' = subst_recv_vars ((y, loc w) # \<kappa>) g \<and> recv_names w \<subseteq> set (recv_vars_of p)" if "pattern_field p = Some w" for w
      using assms(1,2) that unfolding CBind by (cases p) (auto simp: pattern_reads_def recv_eqs split: if_splits)
    moreover have "pattern_field p \<noteq> None" using assms(1) unfolding CBind by (auto split: option.splits)
    ultimately obtain w where "g' = subst_recv_vars ((y, loc w) # \<kappa>) g" "recv_names w \<subseteq> set (recv_vars_of p)" by blast
    thus ?thesis using q[of y w] unfolding CBind by simp
  next
    case (CLit c l)
    have "g' = Implies (Equal (loc w) l) (subst_recv_vars \<kappa> g) \<and> recv_names w \<subseteq> set (recv_vars_of p)" if "pattern_field p = Some w" for w
      using assms(1,2) that unfolding CLit by (cases p) (auto simp: pattern_reads_def recv_eqs split: if_splits)
    moreover have "pattern_field p \<noteq> None" using assms(1) unfolding CLit by (auto split: option.splits)
    ultimately obtain w where "g' = Implies (Equal (loc w) l) (subst_recv_vars \<kappa> g)" "recv_names w \<subseteq> set (recv_vars_of p)" by blast
    thus ?thesis using assms(3)[of w] assms(6)[OF CLit] s unfolding CLit by (simp add: recv_eqs)
  next
    case (CEvent c) thus ?thesis using assms(1) s by (cases p) (auto split: if_splits)
  next
    case CTau thus ?thesis using assms(1) s by (cases p) auto
  qed
qed

lemma constrain_guard_name: "constrain_guard loc \<kappa> f g p = Some g' \<Longrightarrow> constrain_name f = pattern_name p"
  by (cases f; cases p) (auto split: if_splits)

lemma dict_keys_by_id_param_sets:
  "fst ` set (dict_keys_by_id_param xs ks) = {x. \<exists>d. (d, x) \<in> set xs \<and> d \<in> fst ` set ks}" "snd ` set (dict_keys_by_id_param xs ks) \<subseteq> snd ` set ks"
proof -
  have m: "(x, k) \<in> set (dict_keys_by_id_param xs ks) \<longleftrightarrow> (\<exists>d. (d, x) \<in> set xs \<and> map_of ks d = Some k)" for x k
    unfolding dict_keys_by_id_param_def by (auto split: option.splits) (metis option.simps(5) list.set_intros(1))+
  have k: "d \<in> fst ` set ks \<longleftrightarrow> (\<exists>k. map_of ks d = Some k)" for d by (metis map_of_eq_None_iff not_Some_eq)
  show "fst ` set (dict_keys_by_id_param xs ks) = {x. \<exists>d. (d, x) \<in> set xs \<and> d \<in> fst ` set ks}" using m unfolding k by (force simp del: not_None_eq)
  show "snd ` set (dict_keys_by_id_param xs ks) \<subseteq> snd ` set ks" by (auto simp: m dest!: map_of_SomeD) force
qed

(* 持ち上げる前の辺 G から作った辺の式は、キーの式と、局所の受信変数を置き換えた式が読む受信変数だけを読む。
   ks は、G のイベントを同期するどの辞書のキーの式ももつ。 *)
definition gen_reads :: "sync list \<Rightarrow> liftable_edge \<Rightarrow> bool" where
  "gen_reads ss G \<longleftrightarrow> pattern_reads {} (g_pattern G) \<and> (\<forall>V ks \<kappa> \<sigma> gs.
     recv_names \<kappa> \<subseteq> V \<and> set (recv_vars_of (g_pattern G)) \<subseteq> fst ` set \<sigma> \<and> (\<forall>t \<in> snd ` set \<sigma> \<union> snd ` set ks \<union> set gs. recv_names t \<subseteq> V) \<and>
     (\<forall>(c, ds) \<in> set ss. pattern_name (g_pattern G) = Some c \<and> g_dict G \<in> set ds \<longrightarrow> set ds \<subseteq> fst ` set ks) \<longrightarrow>
     recv_names (e_guard (g_make_edge G ks \<kappa> \<sigma> gs)) \<subseteq> V \<and> recv_names (e_post (g_make_edge G ks \<kappa> \<sigma> gs)) \<subseteq> V)"

lemma make_liftable_edge_reads:
  assumes own: "reads_own ev [g]" and pre: "\<And>\<kappa>. recv_names (pre \<kappa>) \<subseteq> recv_names \<kappa>"
    and post: "\<And>\<kappa> \<sigma> V. recv_names \<kappa> \<subseteq> V \<Longrightarrow> set (recv_vars_of ev) \<subseteq> fst ` set \<sigma> \<Longrightarrow> (\<forall>t \<in> snd ` set \<sigma>. recv_names t \<subseteq> V) \<Longrightarrow> recv_names (post \<kappa> \<sigma>) \<subseteq> V"
    and cons: "\<And>a xs f c. (a, xs, f, c) \<in> set cons \<Longrightarrow> recv_names c \<subseteq> set (a # constrain_arg f @ sync_keys ss xs (p_dict p) (constrain_name f)) \<and> (\<forall>n l. f = CLit n l \<longrightarrow> recv_names l = {})"
  shows "gen_reads ss (make_liftable_edge j p cons n ev g pre post keeps)"
proof -
  have c: "recv_names c' \<subseteq> V"
    if a: "(a, xs, f, c) \<in> set cons" and g: "constrain_guard (\<lambda>t. localize (p_dict p) \<kappa> (subst_recv_vars \<sigma> t)) ((a, \<kappa>) # dict_keys_by_id_param xs ks) f c ev = Some c'"
      and k: "recv_names \<kappa> \<subseteq> V" "set (recv_vars_of ev) \<subseteq> fst ` set \<sigma>" "\<forall>t \<in> snd ` set \<sigma> \<union> snd ` set ks \<union> set gs. recv_names t \<subseteq> V"
      and s: "\<forall>(c, ds) \<in> set ss. pattern_name ev = Some c \<and> p_dict p \<in> set ds \<longrightarrow> set ds \<subseteq> fst ` set ks" for a xs f c \<kappa> \<sigma> ks c' V gs
  proof (rule constrain_guard_reads[OF g])
    show "pattern_reads {} ev" using own unfolding reads_own_def by blast
    show "recv_names (localize (p_dict p) \<kappa> (subst_recv_vars \<sigma> t)) \<subseteq> V" if "recv_names t \<subseteq> set (recv_vars_of ev)" for t
      by (rule order_trans[OF recv_localize Un_least[OF recv_substs_into k(1)]]) (use that k(2,3) in blast)+
    show "recv_names t \<subseteq> V" if "t \<in> snd ` set ((a, \<kappa>) # dict_keys_by_id_param xs ks)" for t
    proof -
      from that have "t = \<kappa> \<or> t \<in> snd ` set ks" using dict_keys_by_id_param_sets(2)[of xs ks] by (simp only: list.set image_insert snd_conv insert_iff) blast
      thus ?thesis using k(1,3) by blast
    qed
    have "set (sync_keys ss xs (p_dict p) (constrain_name f)) \<subseteq> fst ` set (dict_keys_by_id_param xs ks)"
    proof
      fix y assume "y \<in> set (sync_keys ss xs (p_dict p) (constrain_name f))"
      then obtain d' c ds where y: "(d', y) \<in> set xs" "(c, ds) \<in> set ss" "pattern_name ev = Some c" "p_dict p \<in> set ds" "d' \<in> set ds"
        unfolding sync_keys_def constrain_guard_name[OF g] by (auto split: if_splits)
      from bspec[OF s y(2)] y(3,4) have "set ds \<subseteq> fst ` set ks" by simp
      with y(1,5) show "y \<in> fst ` set (dict_keys_by_id_param xs ks)" unfolding dict_keys_by_id_param_sets(1) by (intro CollectI exI conjI) (assumption, rule subsetD)
    qed
    thus "recv_names c \<subseteq> set (constrain_arg f) \<union> fst ` set ((a, \<kappa>) # dict_keys_by_id_param xs ks)" using cons[OF a] by auto
    show "recv_names l = {}" if "f = CLit n l" for n l using cons[OF a] that by blast
  qed
  have l: "recv_names (localize (p_dict p) \<kappa> (subst_recv_vars \<sigma> g)) \<subseteq> V"
    if "recv_names \<kappa> \<subseteq> V" "set (recv_vars_of ev) \<subseteq> fst ` set \<sigma>" "\<forall>t \<in> snd ` set \<sigma>. recv_names t \<subseteq> V" for \<kappa> \<sigma> V
    by (rule order_trans[OF recv_localize Un_least[OF recv_substs_into that(1)]]) (use own that(2,3) in \<open>unfold reads_own_def, auto\<close>)
  show ?thesis unfolding gen_reads_def
  proof (intro conjI[OF _ allI[OF allI[OF allI[OF allI[OF allI[OF impI]]]]]], goal_cases)
    case 1 show ?case using own by (simp add: make_liftable_edge_def Let_def reads_own_def)
  next
    case (2 V ks \<kappa> \<sigma> gs)
    hence k: "recv_names \<kappa> \<subseteq> V" "set (recv_vars_of ev) \<subseteq> fst ` set \<sigma>" "\<forall>t \<in> snd ` set \<sigma> \<union> snd ` set ks \<union> set gs. recv_names t \<subseteq> V"
      "\<forall>(c, ds) \<in> set ss. pattern_name ev = Some c \<and> p_dict p \<in> set ds \<longrightarrow> set ds \<subseteq> fst ` set ks" by (simp_all add: make_liftable_edge_def Let_def)
    let ?loc = "\<lambda>t. localize (p_dict p) \<kappa> (subst_recv_vars \<sigma> t)"
    let ?cs = "concat [(case constrain_guard ?loc ((a, \<kappa>) # dict_keys_by_id_param xs ks) f c ev of Some c' \<Rightarrow> [c'] | None \<Rightarrow> []). (a, xs, f, c) \<leftarrow> cons]"
    have a: "recv_names (post \<kappa> \<sigma>) \<subseteq> V" by (rule post) (use k in blast)+
    have "recv_names (?loc g) \<subseteq> V" by (rule l) (use k in blast)+
    moreover have "recv_names (pre \<kappa>) \<subseteq> V" by (rule order_trans[OF pre k(1)])
    moreover have "recv_names t \<subseteq> V" if t: "t \<in> set ?cs" for t
    proof -
      from t obtain a xs f c where "(a, xs, f, c) \<in> set cons" "constrain_guard ?loc ((a, \<kappa>) # dict_keys_by_id_param xs ks) f c ev = Some t" by (auto split: option.splits)
      thus ?thesis by (rule c[OF _ _ k])
    qed
    moreover have "recv_names t \<subseteq> V" if "t \<in> set gs" for t using k(3) that by blast
    ultimately have b: "recv_names t \<subseteq> V" if "t \<in> set ([pre \<kappa>, ?loc g] @ gs @ ?cs)" for t
      using that unfolding set_append list.set by (elim UnE insertE emptyE) simp_all
    have "recv_names (Conj ([pre \<kappa>, ?loc g] @ gs @ ?cs)) \<subseteq> V" unfolding recv_names_simps by (rule UN_least) (rule b)
    thus ?case using a unfolding make_liftable_edge_def Let_def liftable_edge.select_convs edge_t.select_convs by blast
  qed
qed

lemma put_reads:
  assumes "recv_names q \<subseteq> A" "recv_names \<kappa> \<subseteq> V" "A \<subseteq> fst ` set \<sigma>" "\<forall>t \<in> snd ` set \<sigma>. recv_names t \<subseteq> V"
  shows "recv_names (put_inst d \<kappa> i (subst_recv_vars \<sigma> q)) \<subseteq> V"
proof -
  have "recv_names (subst_recv_vars \<sigma> q) \<subseteq> V" by (rule recv_substs_into) (use assms in blast)+
  thus ?thesis using recv_localize[of d \<kappa> "subst_recv_vars \<sigma> q"] assms(2) unfolding put_inst_def recv_eqs by blast
qed

(* 局所の図の辺は、どれも gen_reads を満たす形になる。 *)
lemma liftable_edges_reads:
  assumes L: "\<forall>i \<in> set (l_starts L). reads_own (ls_pattern i) [ls_guard i, ls_post i]" "\<forall>i \<in> set (l_edges L). reads_own (e_pattern i) [e_guard i, e_post i]"
      "\<forall>i \<in> set (l_ends L). reads_own (le_pattern i) [le_guard i]"
    and cons: "\<And>a xs f c. (a, xs, f, c) \<in> set cons \<Longrightarrow> recv_names c \<subseteq> set (a # constrain_arg f @ sync_keys ss xs (p_dict p) (constrain_name f)) \<and> (\<forall>n l. f = CLit n l \<longrightarrow> recv_names l = {})"
    and G: "G \<in> set (liftable_edges j p cons L)"
  shows "gen_reads ss G" "g_dict G = p_dict p" "g_id_param G = p_id_param p"
proof -
  show "g_dict G = p_dict p" "g_id_param G = p_id_param p" using G by (auto simp: liftable_edges_def make_liftable_edge_def Let_def)
  from G consider i where "i \<in> set (l_starts L)" "G = make_liftable_edge j p cons (ls_name i) (ls_pattern i) (ls_guard i)
        (\<lambda>k. Absent (PreVar (p_dict p)) k) (\<lambda>k \<sigma>. put_inst (p_dict p) k (ls_dst i) (subst_recv_vars \<sigma> (ls_post i))) False"
    | i where "i \<in> set (l_edges L)" "G = make_liftable_edge j p cons (e_name i) (e_pattern i) (e_guard i)
        (\<lambda>k. AtLocal (PreVar (p_dict p)) k (e_src i)) (\<lambda>k \<sigma>. put_inst (p_dict p) k (e_dst i) (subst_recv_vars \<sigma> (e_post i))) (e_src i = e_dst i \<and> e_writes i = [])"
    | i where "i \<in> set (l_ends L)" "G = make_liftable_edge j p cons (le_name i) (le_pattern i) (le_guard i)
        (\<lambda>k. AtLocal (PreVar (p_dict p)) k (le_src i)) (\<lambda>k \<sigma>. remove_inst (p_dict p) k) False"
    unfolding liftable_edges_def Let_def by auto
  thus "gen_reads ss G"
  proof cases
    case 1
    have o: "reads_own (ls_pattern i) [ls_guard i]" "recv_names (ls_post i) \<subseteq> set (recv_vars_of (ls_pattern i))" using L(1) 1(1) unfolding reads_own_def by auto
    show ?thesis unfolding 1(2) by (rule make_liftable_edge_reads[OF o(1)]) (simp add: recv_eqs, rule put_reads[OF o(2)], assumption+, rule cons)
  next
    case 2
    have o: "reads_own (e_pattern i) [e_guard i]" "recv_names (e_post i) \<subseteq> set (recv_vars_of (e_pattern i))" using L(2) 2(1) unfolding reads_own_def by auto
    show ?thesis unfolding 2(2) by (rule make_liftable_edge_reads[OF o(1)]) (simp add: recv_eqs, rule put_reads[OF o(2)], assumption+, rule cons)
  next
    case 3
    have o: "reads_own (le_pattern i) [le_guard i]" using L(3) 3(1) by blast
    show ?thesis unfolding 3(2) by (rule make_liftable_edge_reads[OF o]) (simp add: recv_eqs, simp add: remove_inst_def recv_eqs, rule cons)
  qed
qed

(* sync で組み合わせない辺を持ち上げた辺の式は、大局の値を受信する識別子だけを読む。 *)
lemma lift_unsynced_edge_scoped:
  assumes G: "gen_reads ss G" and free: "\<And>c ds. (c, ds) \<in> set ss \<Longrightarrow> pattern_name (g_pattern G) = Some c \<Longrightarrow> g_dict G \<notin> set ds"
  shows "edge_scoped (lift_unsynced_edge G) \<and> inner_pattern (e_pattern (lift_unsynced_edge G)) \<noteq> event_pattern_t.Tick"
proof -
  let ?k = "g_id_param G" and ?p = "g_pattern G" let ?\<kappa> = "lift_key (RecvVar ?k) ?p"
  obtain \<sigma> gs where v: "lift_field (localize (g_dict G) ?\<kappa>) (RecvVar ?k) ?p = (\<sigma>, gs)" by (rule prod.exhaust)
  have p: "pattern_reads {} ?p" using G unfolding gen_reads_def by blast
  have \<kappa>: "recv_names ?\<kappa> \<subseteq> {?k}" by (simp add: recv_lift_key recv_eqs)
  have "set (recv_vars_of ?p) \<subseteq> fst ` set \<sigma> \<and> (\<forall>t \<in> snd ` set \<sigma> \<union> set gs. recv_names t \<subseteq> {?k})"
    by (rule lift_field_reads[OF v p]) (simp add: recv_eqs, use recv_localize \<kappa> in blast)
  hence "recv_names (e_guard (g_make_edge G [] ?\<kappa> \<sigma> gs)) \<subseteq> {?k} \<and> recv_names (e_post (g_make_edge G [] ?\<kappa> \<sigma> gs)) \<subseteq> {?k}"
    using G[unfolded gen_reads_def, THEN conjunct2, rule_format, of ?\<kappa> "{?k}" \<sigma> "[]" gs] \<kappa> free by auto
  thus ?thesis using lift_pattern_reads[of ?p "g_dict G" ?k] p unfolding lift_unsynced_edge_def Let_def v prod.case scoped_exprs pattern_reads_def by (simp add: recv_eqs)
qed

context ist_builtin begin

(* sync で組み合わせた辺の式も同じである。 *)
lemma lift_synced_edges_scoped:
  assumes C: "lift_synced_edges (c, ds) gs = Some (ds', e)" and ne: "gs \<noteq> []" and one: "distinct (map fst ss)" "(c, ds) \<in> set ss"
    and gs: "\<And>i. i < length gs \<Longrightarrow> gen_reads ss (gs ! i) \<and> pattern_name (g_pattern (gs ! i)) = Some c" and gd: "map g_dict gs = ds"
  shows "edge_scoped e \<and> inner_pattern (e_pattern e) \<noteq> event_pattern_t.Tick"
proof -
  let ?q = "g_id_param (hd gs)" and ?I = "[0..<length gs]"
  obtain u extra \<sigma>s \<tau> lgs where U: "unify_all_patterns (map (pattern_at gs) ?I) = Some (u, extra, \<sigma>s)" and L: "lift_field id (iterate_snd (length gs - 1) (RecvVar ?q)) u = (\<tau>, lgs)"
    and eg: "e_guard e = Conj ([subst_recv_vars (compose_substs \<sigma> \<tau>) (e_guard e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map (edge_at gs) ?I)] @ extra @ lgs)"
    and ep: "e_post e = Conjoin [subst_recv_vars (compose_substs \<sigma> \<tau>) (e_post e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map (edge_at gs) ?I)]" and pt: "e_pattern e = Recv c ?q"
    by (rule lift_synced_edges_shape[OF C])
  have \<kappa>: "recv_names (key_at gs i) \<subseteq> {?q}" for i by (simp add: key_at_def Let_def recv_lift_key recv_snds recv_eqs)
  have pat: "pattern_reads {?q} (pattern_at gs i) \<and> recv_vars_of (pattern_at gs i) = map (\<lambda>y. y @ suffix_at gs i) (recv_vars_of (g_pattern (gs ! i)))" if i: "i < length gs" for i
  proof -
    have r: "recv_names (localize d (key_at gs i) (add_suffix_to_recv_vars x v)) \<subseteq> {?q}" if "recv_names v = {}" for d x v
      using recv_localize[of d "key_at gs i" "add_suffix_to_recv_vars x v"] recv_add_suffix_vars[of x v] \<kappa>[of i] that by auto
    show ?thesis using gs[OF i] r unfolding gen_reads_def pattern_at_def localize_pattern_def add_suffix_to_pattern_recv_vars_def
      by (cases "g_pattern (gs ! i)") (auto simp: pattern_reads_def recv_eqs)
  qed
  have "pattern_reads {?q} p" if "p \<in> set (map (pattern_at gs) ?I)" for p using that pat by auto
  note R = unify_all_patterns_reads[OF U this, simplified length_map length_upt minus_nat.diff_0]
  have "set (recv_vars_of u) \<subseteq> fst ` set \<tau> \<and> (\<forall>t \<in> snd ` set \<tau> \<union> set lgs. recv_names t \<subseteq> {?q})"
    by (rule lift_field_reads[OF L R[THEN conjunct1]]) (simp_all add: recv_snds recv_eqs)
  note T = this
  have extra: "recv_names g \<subseteq> {?q}" if "g \<in> set extra" for g using R that by blast
  have within: "recv_names (subst_recv_vars (compose_substs (\<sigma>s ! i) \<tau>) t) \<subseteq> {?q}"
    if i: "i < length gs" and t: "recv_names t \<subseteq> insert ?q ((\<lambda>y. y @ suffix_at gs i) ` set (recv_vars_of (g_pattern (gs ! i))))" for i t
  proof (rule recv_substs_into)
    have d: "set (recv_vars_of (pattern_at gs i)) \<subseteq> fst ` set (\<sigma>s ! i) \<union> set (recv_vars_of u)" "\<forall>t \<in> snd ` set (\<sigma>s ! i). recv_names t \<subseteq> insert ?q (set (recv_vars_of u))"
      using R i by (simp_all add: nth_map)
    show "recv_names t - fst ` set (compose_substs (\<sigma>s ! i) \<tau>) \<subseteq> {?q}" 
    proof -
      have "set (recv_vars_of (pattern_at gs i)) = (\<lambda>y. y @ suffix_at gs i) ` set (recv_vars_of (g_pattern (gs ! i)))" using pat[OF i] by simp
      with t have "recv_names t \<subseteq> insert ?q (set (recv_vars_of (pattern_at gs i)))" by simp
      thus ?thesis using d(1) T unfolding compose_substs_sets by blast
    qed
    show "recv_names t' \<subseteq> {?q}" if "t' \<in> snd ` set (compose_substs (\<sigma>s ! i) \<tau>)" for t'
    proof -
      have "recv_names (subst_recv_vars \<tau> t0) \<subseteq> {?q}" if "t0 \<in> snd ` set (\<sigma>s ! i)" for t0 by (rule recv_substs_into) (use d(2) that T in blast)+
      thus ?thesis using that T unfolding compose_substs_sets by blast
    qed
  qed
  define V where "V i = insert ?q ((\<lambda>y. y @ suffix_at gs i) ` set (recv_vars_of (g_pattern (gs ! i))))" for i
  have E: "recv_names (e_guard (edge_at gs i)) \<subseteq> V i \<and> recv_names (e_post (edge_at gs i)) \<subseteq> V i" if i: "i < length gs" for i
  proof -
    have "recv_names (key_at gs i) \<subseteq> V i" using \<kappa>[of i] unfolding V_def by blast
    moreover have "set (recv_vars_of (g_pattern (gs ! i))) \<subseteq> fst ` set (recv_at gs i)" by (simp add: recv_at_def image_image)
    moreover have "\<forall>t \<in> snd ` set (recv_at gs i) \<union> snd ` set (keys_at gs) \<union> set []. recv_names t \<subseteq> V i"
    proof -
      have "\<forall>t \<in> snd ` set (keys_at gs). recv_names t \<subseteq> {?q}" using \<kappa> unfolding keys_at_def by (auto dest!: set_zip_rightD) blast
      thus ?thesis unfolding V_def by (auto simp: recv_at_def recv_eqs)
    qed
    moreover have "\<forall>(c', ds') \<in> set ss. pattern_name (g_pattern (gs ! i)) = Some c' \<and> g_dict (gs ! i) \<in> set ds' \<longrightarrow> set ds' \<subseteq> fst ` set (keys_at gs)"
    proof -
      have k: "fst ` set (keys_at gs) = set ds" unfolding keys_at_def gd[symmetric] set_map[symmetric] by (subst map_fst_zip) simp_all
      have "ds' = ds" if "(c, ds') \<in> set ss" for ds' by (rule eq_key_imp_eq_value[OF one(1) that one(2)])
      thus ?thesis unfolding k using gs[OF i] by auto
    qed
    ultimately show ?thesis unfolding edge_at_def
      by (intro gs[OF i, THEN conjunct1, unfolded gen_reads_def, THEN conjunct2, rule_format] conjI)
  qed
  have len: "length \<sigma>s = length gs" using R by simp
  have z: "\<exists>i < length gs. \<sigma> = \<sigma>s ! i \<and> x = edge_at gs i" if "(\<sigma>, x) \<in> set (zip \<sigma>s (map (edge_at gs) ?I))" for \<sigma> x
    using that len by (auto simp: in_set_zip)
  have "recv_names (subst_recv_vars (compose_substs \<sigma> \<tau>) (e_guard x)) \<subseteq> {?q}" "recv_names (subst_recv_vars (compose_substs \<sigma> \<tau>) (e_post x)) \<subseteq> {?q}"
    if x: "(\<sigma>, x) \<in> set (zip \<sigma>s (map (edge_at gs) ?I))" for \<sigma> x
    using z[OF x] within E unfolding V_def by blast+
  note w = this
  have "recv_names (e_guard e) \<subseteq> {?q}" unfolding eg recv_names_simps
  proof (rule UN_least)
    fix g assume "g \<in> set ([subst_recv_vars (compose_substs \<sigma> \<tau>) (e_guard e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map (edge_at gs) ?I)] @ extra @ lgs)"
    then consider \<sigma> x where "(\<sigma>, x) \<in> set (zip \<sigma>s (map (edge_at gs) ?I))" "g = subst_recv_vars (compose_substs \<sigma> \<tau>) (e_guard x)" | "g \<in> set extra" | "g \<in> set lgs" by auto
    thus "recv_names g \<subseteq> {?q}" using w(1) extra T by cases blast+
  qed
  moreover have "recv_names (e_post e) \<subseteq> {?q}" unfolding ep recv_names_simps
  proof (rule UN_least)
    fix g assume "g \<in> set [subst_recv_vars (compose_substs \<sigma> \<tau>) (e_post e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map (edge_at gs) ?I)]"
    then obtain \<sigma> x where "(\<sigma>, x) \<in> set (zip \<sigma>s (map (edge_at gs) ?I))" "g = subst_recv_vars (compose_substs \<sigma> \<tau>) (e_post x)" by auto
    thus "recv_names g \<subseteq> {?q}" using w(2) by blast
  qed
  ultimately show ?thesis unfolding scoped_exprs pt by (simp add: recv_eqs)
qed

section \<open>promote_all の結果\<close>

(* 局所の図 L の辺は、辺の受信変数だけを読む。L の promote については述べない。 *)
definition flat_scoped :: "local_ir \<Rightarrow> bool" where
  "flat_scoped L \<longleftrightarrow> (\<forall>i \<in> set (l_starts L). reads_own (ls_pattern i) [ls_guard i, ls_post i]) \<and>
     (\<forall>i \<in> set (l_edges L). reads_own (e_pattern i) [e_guard i, e_post i]) \<and> (\<forall>i \<in> set (l_ends L). reads_own (le_pattern i) [le_guard i])"

lemma reads_scoped: "reads_own (e_pattern e) [e_guard e, e_post e] \<longleftrightarrow> edge_scoped e \<and> inner_pattern (e_pattern e) \<noteq> event_pattern_t.Tick"
  unfolding reads_own_def pattern_reads_def scoped_exprs by auto

lemma dict_local_ir_block:
  assumes "dict_local_ir ps d = Some L" shows "\<exists>(i, p) \<in> set ps. p_dict p = d \<and> p_ir p = Some L"
proof -
  have "concat [(case p_ir p of Some L \<Rightarrow> [L] | None \<Rightarrow> []). (i, p) \<leftarrow> ps, p_dict p = d] = [L]"
    using assms unfolding dict_local_ir_def by (auto split: list.splits)
  hence "L \<in> set (concat [(case p_ir p of Some L \<Rightarrow> [L] | None \<Rightarrow> []). (i, p) \<leftarrow> ps, p_dict p = d])" by simp
  then obtain i p where "(i, p) \<in> set ps" "p_dict p = d" "p_ir p = Some L" by (auto split: option.splits if_splits)
  thus ?thesis by blast
qed

(* promote が生成するどの辺も、辺の受信変数だけを読み、名前の捕獲がない。 *)
lemma promote_scoped:
  assumes core: "promote sts chs pl ps syncs = Ok (sts', chs', es')"
    and cons: "\<And>j p h. (j, p) \<in> set ps \<Longrightarrow> h \<in> set (p_constrains p) \<Longrightarrow> constrain_reads syncs ps p h"
    and locals: "\<And>j p L. (j, p) \<in> set ps \<Longrightarrow> p_ir p = Some L \<Longrightarrow> flat_scoped L"
  shows "sts' = filter (\<lambda>(i, s). i \<notin> fst ` set ps) sts"
    "e \<in> set es' \<Longrightarrow> reads_own (e_pattern e) [e_guard e, e_post e] \<and> edge_capture_free sts e"
proof -
  let ?dicts = "remdups (map (p_dict \<circ> snd) ps)"
  let ?s = "\<lambda>d c. \<exists>(c', ds) \<in> set syncs. c' = c \<and> d \<in> set ds"
  let ?of = "\<lambda>d. concat [liftable_edges i p (dict_constrains ps d) L. (i, p) \<leftarrow> ps, p_dict p = d, L \<leftarrow> (case dict_local_ir ps d of Some L \<Rightarrow> [L] | None \<Rightarrow> [])]"
  let ?gens = "map (\<lambda>d. (d, ?of d)) ?dicts"
  let ?plain = "[([g_dict g], lift_unsynced_edge g). (d, gs) \<leftarrow> ?gens, g \<leftarrow> gs, case pattern_name (g_pattern g) of Some c \<Rightarrow> \<not> ?s d c | None \<Rightarrow> True]"
  let ?es = "map (keep_vars_except_dicts sts) (?plain @ concat (map (lift_all_synced_edges ?gens) syncs))"
  have err: "((if c then Err m else x) = Ok y) = (\<not> c \<and> x = Ok y)" for c m x and y :: "(state_id \<times> state) list \<times> (chan_name \<times> ty) list \<times> edge list" by simp
  have opt: "((case z of Some e \<Rightarrow> Err e | None \<Rightarrow> x) = Ok y) = (z = None \<and> x = Ok y)" for z x and y :: "(state_id \<times> state) list \<times> (chan_name \<times> ty) list \<times> edge list"
    by (cases z) simp_all
  note K = core[unfolded promote_def Let_def err opt result.inject prod.inject]
  have K: "sync_error ps syncs = None" "\<not> list_ex (\<lambda>e. unavoidable_capture (edge_state_vars sts e) (names_in_edge e)) ?es"
    "filter (\<lambda>(i, s). i \<notin> fst ` set ps) sts = sts'" "map (avoid_recv_var_capture sts) ?es = es'"
    using K by - (elim conjE, assumption)+
  show "sts' = filter (\<lambda>(i, s). i \<notin> fst ` set ps) sts" using K(3) by simp
  have chain: "(if A then Some x else E) = None \<longleftrightarrow> \<not> A \<and> E = None" for A :: bool and x :: string and E by simp
  note S = K(1)[unfolded sync_error_def Let_def chain]
  have sy: "distinct (map fst syncs)" using S by (elim conjE, elim notnotD)
  have ne: "\<not> list_ex (\<lambda>(c, ds). ds = []) syncs" using S by (elim conjE)
  have G: "gen_reads syncs G \<and> g_dict G = d" if g: "G \<in> set (?of d)" for G d
  proof -
    from g obtain i p L where p: "(i, p) \<in> set ps" "p_dict p = d" "dict_local_ir ps d = Some L" "G \<in> set (liftable_edges i p (dict_constrains ps d) L)"
      by (auto split: option.splits if_splits) metis
    from dict_local_ir_block[OF p(3)] locals have L: "flat_scoped L" by blast
    have c: "recv_names c \<subseteq> set (a # constrain_arg f @ sync_keys syncs xs (p_dict p) (constrain_name f)) \<and> (\<forall>n l. f = CLit n l \<longrightarrow> recv_names l = {})"
      if "(a, xs, f, c) \<in> set (dict_constrains ps d)" for a xs f c
    proof -
      from that obtain j p' where "(j, p') \<in> set ps" "p_dict p' = d" "(f, c) \<in> set (p_constrains p')" "a = p_id_param p'" "xs = other_dict_id_params ps p'"
        unfolding dict_constrains_def by (auto split: if_splits)
      with cons[of j p' "(f, c)"] p(2) show ?thesis unfolding constrain_reads_def by simp
    qed
    show ?thesis using liftable_edges_reads(1,2)[OF L[unfolded flat_scoped_def, THEN conjunct1] _ _ c p(4)] L p(2) unfolding flat_scoped_def by blast
  qed
  have P: "edge_scoped x \<and> inner_pattern (e_pattern x) \<noteq> event_pattern_t.Tick" if x: "(ds, x) \<in> set ?plain" for ds x
  proof -
    have pick: "\<exists>d g. g \<in> set (F d) \<and> x = lift_unsynced_edge g \<and> A d g"
      if "(ds, x) \<in> set [([g_dict g], lift_unsynced_edge g). (d, gs) \<leftarrow> map (\<lambda>d. (d, F d)) xs, g \<leftarrow> gs, A d g]" for F A and xs :: "dict_name list"
      using that by (auto split: if_splits)
    from pick[OF x] obtain d g where g: "g \<in> set (?of d)" "x = lift_unsynced_edge g" "case pattern_name (g_pattern g) of Some c \<Rightarrow> \<not> ?s d c | None \<Rightarrow> True"
      by blast
    show ?thesis unfolding g(2) by (rule lift_unsynced_edge_scoped) (use G[OF g(1)] g(3) in auto)
  qed
  have C: "edge_scoped x \<and> inner_pattern (e_pattern x) \<noteq> event_pattern_t.Tick" if s: "s \<in> set syncs" and x: "(ds', x) \<in> set (lift_all_synced_edges ?gens s)" for s ds' x
  proof -
    obtain c ds where s': "s = (c, ds)" by (rule prod.exhaust)
    let ?at = "\<lambda>d. filter (\<lambda>g. pattern_name (g_pattern g) = Some c) (case map_of ?gens d of Some gs \<Rightarrow> gs | None \<Rightarrow> [])"
    from x obtain gs where gs: "gs \<in> set (product_lists (map ?at ds))" "lift_synced_edges (c, ds) gs = Some (ds', x)"
      unfolding lift_all_synced_edges_def Let_def s' prod.case by (auto split: option.splits if_splits)
    from gs(1) have l: "length gs = length ds" and i: "\<And>i. i < length ds \<Longrightarrow> gs ! i \<in> set (?at (ds ! i))"
      unfolding product_lists_all2 list_all2_conv_all_nth by auto
    have g: "gen_reads syncs (gs ! i) \<and> g_dict (gs ! i) = ds ! i \<and> pattern_name (g_pattern (gs ! i)) = Some c" if n: "i < length ds" for i
    proof -
      have pick: "\<exists>gs. m = Some gs \<and> g \<in> set gs \<and> A g" if "g \<in> set (filter A (case m of Some gs \<Rightarrow> gs | None \<Rightarrow> []))"
        for m :: "liftable_edge list option" and g A using that by (cases m) auto
      obtain gs' where m: "map_of ?gens (ds ! i) = Some gs'" "gs ! i \<in> set gs'" "pattern_name (g_pattern (gs ! i)) = Some c"
        using pick[OF i[OF n]] by blast
      have "gs' = f d" if "map_of (map (\<lambda>d. (d, f d)) xs) d = Some gs'" for f :: "dict_name \<Rightarrow> liftable_edge list" and xs d
        using map_of_SomeD[OF that] by auto
      from this[OF m(1)] have "gs' = ?of (ds ! i)" .
      with m G[of "gs ! i" "ds ! i"] show ?thesis by blast
    qed
    have "ds \<noteq> []" using ne s unfolding s' list_ex_iff by auto
    hence ne: "gs \<noteq> []" using l by auto
    have gd: "map g_dict gs = ds" by (rule nth_equalityI) (use l g in auto)
    show ?thesis by (rule lift_synced_edges_scoped[OF gs(2) ne sy s[unfolded s'] _ gd]) (use g l in auto)
  qed
  assume "e \<in> set es'"
  then obtain x where x: "x \<in> set ?es" "e = avoid_recv_var_capture sts x" unfolding K(4)[symmetric] set_map[of "avoid_recv_var_capture sts"] by (elim imageE)
  have split: "z \<in> set (A @ concat (map f zs)) \<Longrightarrow> z \<in> set A \<or> (\<exists>s \<in> set zs. z \<in> set (f s))"
    for z :: "var_name list \<times> edge" and A and f :: "sync \<Rightarrow> (var_name list \<times> edge) list" and zs by auto
  from x(1) obtain z where z: "x = keep_vars_except_dicts sts z" "z \<in> set (?plain @ concat (map (lift_all_synced_edges ?gens) syncs))" unfolding set_map[of "keep_vars_except_dicts sts"] by (rule imageE)
  obtain ds y where p: "z = (ds, y)" by (rule prod.exhaust)
  note y = z(1)[unfolded p] split[OF z(2)[unfolded p]]
  have "edge_scoped y \<and> inner_pattern (e_pattern y) \<noteq> event_pattern_t.Tick" using y(2) P C by blast
  hence X: "edge_scoped x \<and> inner_pattern (e_pattern x) \<noteq> event_pattern_t.Tick" unfolding y(1) using recv_keep_vars_except_dicts by metis
  have "\<not> unavoidable_capture (edge_state_vars sts x) (names_in_edge x)" using K(2) x(1) unfolding list_ex_iff by blast
  hence "edge_capture_free sts e" unfolding x(2) by (rule avoid_edge_capture_free) (rule scoped_names[OF X[THEN conjunct1]])
  moreover have "reads_own (e_pattern e) [e_guard e, e_post e]" unfolding reads_scoped x(2) using X recv_avoid by blast
  ultimately show "reads_own (e_pattern e) [e_guard e, e_post e] \<and> edge_capture_free sts e" by blast
qed

(* 平らにした局所の図 L' を promote に戻しても、constrain の条件は変わらない。 *)
lemma again:
  fixes ps :: "(state_id \<times> promote) list" and k :: "local_ir \<Rightarrow> local_ir result"
  defines "ps' \<equiv> map (\<lambda>(i, p, r). (i, promote_with_local_ir p (case r of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None))) (map (\<lambda>(i, p). (i, p, map_option k (p_ir p))) ps)"
  assumes c: "\<And>j p h. (j, p) \<in> set ps \<Longrightarrow> h \<in> set (p_constrains p) \<Longrightarrow> constrain_reads ss ps p h"
    and l: "\<And>j p L L'. (j, p) \<in> set ps \<Longrightarrow> p_ir p = Some L \<Longrightarrow> k L = Ok L' \<Longrightarrow> flat_scoped L'"
  shows "(j, p) \<in> set ps' \<Longrightarrow> h \<in> set (p_constrains p) \<Longrightarrow> constrain_reads ss ps' p h"
    "(j, p) \<in> set ps' \<Longrightarrow> p_ir p = Some L \<Longrightarrow> flat_scoped L" "fst ` set ps' = fst ` set ps"
proof -
  define w where "w p = promote_with_local_ir p (case map_option k (p_ir p) of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None)" for p
  have ps': "ps' = map (\<lambda>(i, p). (i, w p)) ps" by (simp add: ps'_def w_def case_prod_beta comp_def)
  have w: "p_dict (w p) = p_dict p" "p_id_param (w p) = p_id_param p" "p_parent (w p) = p_parent p" "p_constrains (w p) = p_constrains p"
    "p_ir (w p) = (case map_option k (p_ir p) of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None)" for p by (simp_all add: w_def promote_with_local_ir_def)
  have o: "other_dict_id_params ps' (w p) = other_dict_id_params ps p" for p unfolding other_dict_id_params_def ps' by (induction ps) (auto simp: w)
  show "constrain_reads ss ps' p h" if "(j, p) \<in> set ps'" "h \<in> set (p_constrains p)"
  proof -
    from that obtain q where q: "(j, q) \<in> set ps" "p = w q" unfolding ps' by auto
    show ?thesis using c[OF q(1), of h] that(2) unfolding q(2) constrain_reads_def o w by simp
  qed
  show "flat_scoped L" if "(j, p) \<in> set ps'" "p_ir p = Some L"
  proof -
    from that obtain q where q: "(j, q) \<in> set ps" "p = w q" unfolding ps' by auto
    from that(2) obtain L0 where "p_ir q = Some L0" "k L0 = Ok L" unfolding q(2) w by (auto split: option.splits result.splits)
    from l[OF q(1) this] show ?thesis .
  qed
  show "fst ` set ps' = fst ` set ps" unfolding ps' by (force simp: image_iff)
qed

(* 入れ子の Promotion を平らにした局所の図の辺も、辺の受信変数だけを読む。 *)
lemma promote_all_local_scoped: "local_scoped L \<Longrightarrow> promote_all_local L = Ok L' \<Longrightarrow> flat_scoped L'"
proof (induction L arbitrary: L' rule: promote_all_local.induct)
  case (1 sts chs ss es ts ps sy)
  let ?inner = "map (\<lambda>(i, p). (i, p, map_option promote_all_local (p_ir p))) ps"
  let ?ps = "map (\<lambda>(i, p, r). (i, promote_with_local_ir p (case r of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None))) ?inner"
  let ?pl = "fieldless_names (map inner_pattern (local_patterns (Local sts chs ss es ts ps sy)))"
  note S = 1(2)[unfolded local_scoped.simps]
  from 1(3) obtain sts' chs' es' where core: "promote sts chs ?pl ?ps sy = Ok (sts', chs', es')" and L': "L' = Local sts' chs' ss (es @ es') ts [] []"
    unfolding promote_all_local.simps Let_def by (auto split: list.splits result.splits)
  have c: "constrain_reads sy ps p h" if "(j, p) \<in> set ps" "h \<in> set (p_constrains p)" for j p h using S that by blast
  have l: "flat_scoped L''" if "(j, p) \<in> set ps" "p_ir p = Some L" "promote_all_local L = Ok L''" for j p L L''
    by (rule 1(1)[OF that(1) refl _ _ that(3)]) (use S that in auto)
  have e: "reads_own (e_pattern e) [e_guard e, e_post e]" if "e \<in> set es'" for e
    by (rule promote_scoped(2)[OF core again(1)[OF c l] again(2)[OF c l] that, THEN conjunct1])
  show ?case unfolding L' flat_scoped_def using S e by auto
qed

(* Promotion の結果 N の、どの式にも名前の捕獲がない。 *)
theorem promote_all_capture_free:
  assumes ok: "promote_all M = Ok N" and d: "distinct (map fst (ir_states M))" and own: "ir_capture_free M" and locals: "ir_locals_scoped M"
  shows "ir_capture_free N"
proof -
  let ?sts = "ir_states M"
  let ?inner = "map (\<lambda>(i, p). (i, p, map_option promote_all_local (p_ir p))) (ir_promotes M)"
  let ?ps = "map (\<lambda>(i, p, r). (i, promote_with_local_ir p (case r of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None))) ?inner"
  from ok obtain sts chs es where core: "promote ?sts (ir_channels M) (original_fieldless_names M) ?ps (ir_syncs M) = Ok (sts, chs, es)"
    and N: "N = M\<lparr>ir_states := sts, ir_channels := chs, ir_edges := ir_edges M @ es, ir_promotes := [], ir_syncs := []\<rparr>"
    unfolding promote_all_def Let_def by (auto split: list.splits result.splits)
  have c: "constrain_reads (ir_syncs M) (ir_promotes M) p h" if "(j, p) \<in> set (ir_promotes M)" "h \<in> set (p_constrains p)" for j p h
    using locals that unfolding ir_locals_scoped_def by blast
  have l: "flat_scoped L'" if "(j, p) \<in> set (ir_promotes M)" "p_ir p = Some L" "promote_all_local L = Ok L'" for j p L L'
    by (rule promote_all_local_scoped[OF _ that(3)]) (use locals that in \<open>unfold ir_locals_scoped_def, blast\<close>)
  note P = promote_scoped[OF core again(1)[OF c l] again(2)[OF c l]]
  have sts: "sts = filter (\<lambda>(i, s). i \<notin> fst ` set ?ps) ?sts" by (rule P(1))
  have vs: "set (state_vars sts q) \<subseteq> set (state_vars ?sts q)" for q
  proof (cases "map_of sts q")
    case (Some st)
    hence "(q, st) \<in> set ?sts" using map_of_SomeD[OF Some] by (subst (asm) sts) simp
    hence "map_of ?sts q = Some st" using d by simp
    thus ?thesis unfolding state_vars_def Some by simp
  qed (simp add: state_vars_def)
  have free: "edge_capture_free sts e" if "edge_capture_free ?sts e" for e
    using that vs unfolding edge_capture_free_def edge_state_vars_def by (metis Un_mono capture_free_mono set_append)
  have "\<forall>e \<in> set (ir_edges N). edge_capture_free sts e" using own P(2) free unfolding N ir_capture_free_def by auto
  moreover have "capture_free [] (state_vars sts (s_dst (ir_start M))) (s_post (ir_start M))"
    using own vs capture_free_mono unfolding ir_capture_free_def by blast
  ultimately show ?thesis unfolding ir_capture_free_def N by simp
qed

lemma promote_all_distinct:
  assumes "promote_all M = Ok N" and d: "distinct (map fst (ir_states M))" shows "distinct (map fst (ir_states N))"
proof -
  have f: "\<exists>A. sts' = filter A sts" if "promote sts chs pl ps syncs = Ok (sts', chs', es')" for sts chs pl ps syncs sts' chs' es'
    using that unfolding promote_def Let_def by (auto split: if_split_asm option.splits)
  from assms(1) obtain A where "ir_states N = filter A (ir_states M)"
    unfolding promote_all_def Let_def by (auto split: list.splits result.splits dest!: f)
  thus ?thesis using d by (simp add: distinct_map_filter)
qed

end

end
