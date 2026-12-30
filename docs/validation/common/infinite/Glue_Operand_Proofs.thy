(* 演算の結果の内部表現の式も、emit が render する式である。

   書き出しの正しさ（Glue_Proofs の render_correct）は、式が parse の返す部品の並びからなり、読める変数だけを読む内部表現について成り立つ（ir_renderable）。
   言語グルーの条件（Glue_Spec の glue_meaning）は、この範囲の式だけに課すので、文字列を書かれたまま render する言語グルーも満たせる（Glue_Examples）。
   この理論は、もとの図が ir_renderable を満たすとき、並行合成・隠蔽・改名・Promotion の結果も満たすことを証明し、
   名前の捕獲がないこと（Glue_Proofs の parallel_capture_free、Glue_Promotion_Proofs の promote_all_capture_free）と合わせて、
   結果を render した内部表現の遷移系が、結果の遷移系と強双模倣であることを導く。 *)
theory Glue_Operand_Proofs imports IR_Promotion_Nested_Proofs begin

section \<open>式の部品の並び\<close>

lemma hole_map: "blank_part (map_ident_part f p) = blank_part p" by (cases p) simp_all

(* 識別子を f で置き換えた式の部品の並びは、もとの式の並びか、置き換える式の並びである。 *)
lemma shapes_map_ident:
  assumes f: "\<And>n. opaque_shapes (f (RecvVar n)) \<subseteq> A" "\<And>n. opaque_shapes (f (PreVar n)) \<subseteq> A" "\<And>n. opaque_shapes (f (PostVar n)) \<subseteq> A"
  shows "opaque_shapes e \<subseteq> A \<Longrightarrow> opaque_shapes (map_ident f e) \<subseteq> A" "opaque_shapes_in_part p \<subseteq> A \<Longrightarrow> opaque_shapes_in_part (map_ident_part f p) \<subseteq> A"
proof (induction e and p)
  case (Opaque ps)
  have "map (blank_part \<circ> map_ident_part f) ps = map blank_part ps" by (simp add: hole_map)
  with Opaque show ?case by (simp only: map_ident.simps opaque_shapes.simps insert_subset map_map set_map image_image UN_subset_iff) simp
qed (simp_all add: f UN_subset_iff)

lemma shapes_add_suffix: "opaque_shapes e \<subseteq> A \<Longrightarrow> opaque_shapes (add_suffix x e) \<subseteq> A"
  unfolding add_suffix_def by (rule shapes_map_ident(1)) simp_all

lemma shapes_substs: "opaque_shapes e \<subseteq> A \<Longrightarrow> (\<And>t. t \<in> snd ` set \<sigma> \<Longrightarrow> opaque_shapes t \<subseteq> A) \<Longrightarrow> opaque_shapes (subst_recv_vars \<sigma> e) \<subseteq> A"
  unfolding subst_recv_vars_def by (rule shapes_map_ident(1)) (auto split: option.split dest!: map_of_SomeD, force)

section \<open>並行合成・隠蔽・改名の結果の部品の並び\<close>

lemma shapes_side: "opaque_shapes q \<subseteq> A \<Longrightarrow> opaque_shapes (parallel_operand_post x vs q) \<subseteq> A" unfolding parallel_operand_post_def by (simp add: shapes_add_suffix)

lemma shapes_keep: "opaque_shapes (keep_var v) = {}" unfolding keep_var_def by simp

lemma value_map_pattern: "pattern_field (inner_pattern (map_pattern s b p)) = Some v \<Longrightarrow>
    (\<exists>w. pattern_field (inner_pattern p) = Some w \<and> v = s w) \<or> (\<exists>n. v = RecvVar n)"
  by (induction p rule: recv_vars_of.induct) auto

lemma value_shapes:
  assumes "\<forall>v. pattern_field (inner_pattern p) = Some v \<longrightarrow> opaque_shapes v \<subseteq> A" "\<And>g. opaque_shapes g \<subseteq> A \<Longrightarrow> opaque_shapes (s g) \<subseteq> A"
  shows "\<forall>v. pattern_field (inner_pattern (map_pattern s b p)) = Some v \<longrightarrow> opaque_shapes v \<subseteq> A"
proof (intro allI impI)
  fix v assume "pattern_field (inner_pattern (map_pattern s b p)) = Some v"
  from value_map_pattern[OF this] show "opaque_shapes v \<subseteq> A" using assms by (elim disjE exE conjE) simp_all
qed

lemma avoid_shapes: "edge_shapes e \<subseteq> A \<Longrightarrow> edge_shapes (avoid_recv_var_capture sts e) \<subseteq> A"
proof -
  assume e: "edge_shapes e \<subseteq> A"
  have s: "opaque_shapes (subst_recv_vars [(x, RecvVar y)] g) \<subseteq> A" if "opaque_shapes g \<subseteq> A" for g x y by (rule shapes_substs[OF that]) simp
  have "edge_shapes (e\<lparr>e_pattern := map_pattern (subst_recv_vars [(x, RecvVar y)]) (\<lambda>_. y) (e_pattern e), e_guard := subst_recv_vars [(x, RecvVar y)] (e_guard e),
      e_post := subst_recv_vars [(x, RecvVar y)] (e_post e)\<rparr>) \<subseteq> A" for x y
  proof -
    note X = e[unfolded edge_shapes_iff]
    note v = value_shapes[where s = "subst_recv_vars [(x, RecvVar y)]" and b = "\<lambda>_. y", OF X[THEN conjunct2, THEN conjunct2] s]
    show ?thesis unfolding edge_shapes_iff using v s X by simp
  qed
  thus ?thesis using e unfolding avoid_recv_var_capture_def by (simp add: Let_def split: list.split)
qed

lemma unify_shapes:
  assumes "unify_patterns p q = Some (ev, extra, \<sigma>, \<tau>)" "\<forall>v. pattern_field (inner_pattern p) = Some v \<longrightarrow> opaque_shapes v \<subseteq> A" "\<forall>v. pattern_field (inner_pattern q) = Some v \<longrightarrow> opaque_shapes v \<subseteq> A"
  shows "(\<forall>v. pattern_field (inner_pattern ev) = Some v \<longrightarrow> opaque_shapes v \<subseteq> A) \<and> (\<forall>t \<in> set extra \<union> snd ` set \<sigma> \<union> snd ` set \<tau>. opaque_shapes t \<subseteq> A)"
  using assms by (cases p; cases q; auto split: if_splits)

lemma value_add_suffix_shapes:
  "\<forall>v. pattern_field (inner_pattern p) = Some v \<longrightarrow> opaque_shapes v \<subseteq> A \<Longrightarrow> \<forall>v. pattern_field (inner_pattern (add_suffix_to_pattern x p)) = Some v \<longrightarrow> opaque_shapes v \<subseteq> A"
  unfolding add_suffix_to_pattern_def by (rule value_shapes, assumption, rule shapes_add_suffix)

lemma sync_shapes:
  assumes a: "edge_shapes a \<subseteq> A" and b: "edge_shapes b \<subseteq> A" and e: "parallel_sync_edge sl sr a b = Some e"
  shows "edge_shapes e \<subseteq> A"
proof -
  obtain ev extra \<sigma> \<tau> where u: "unify_patterns (add_suffix_to_pattern ''_1'' (e_pattern a)) (add_suffix_to_pattern ''_2'' (e_pattern b)) = Some (ev, extra, \<sigma>, \<tau>)"
    using e unfolding parallel_sync_edge_def by (cases "unify_patterns (add_suffix_to_pattern ''_1'' (e_pattern a)) (add_suffix_to_pattern ''_2'' (e_pattern b))") auto
  note E = e[unfolded parallel_sync_edge_def u option.case prod.case option.inject, symmetric]
  note X = a[unfolded edge_shapes_iff] and Y = b[unfolded edge_shapes_iff]
  note U = unify_shapes[OF u value_add_suffix_shapes value_add_suffix_shapes, of A, OF X[THEN conjunct2, THEN conjunct2] Y[THEN conjunct2, THEN conjunct2]]
  have l: "opaque_shapes (subst_recv_vars \<sigma> h) \<subseteq> A" "opaque_shapes (subst_recv_vars \<tau> h) \<subseteq> A" if "opaque_shapes h \<subseteq> A" for h
    by (rule shapes_substs[OF that], use U in blast)+
  show ?thesis unfolding edge_shapes_iff E edge_t.simps 
    using U X Y by (simp add: UN_subset_iff l shapes_add_suffix shapes_side ball_Un)
qed

(* 並行合成の結果の式の部品の並びは、2つの図の式の並びのどれかである。 *)
theorem parallel_shapes:
  assumes ok: "parallel S L R = Ok Q" and L: "ir_shapes L \<subseteq> A" and R: "ir_shapes R \<subseteq> A"
  shows "ir_shapes Q \<subseteq> A"
proof -
  let ?P = "parallel_unsafe S L R"
  have Q: "Q = ?P\<lparr>ir_edges := map (avoid_recv_var_capture (ir_states ?P)) (ir_edges ?P)\<rparr>" using ok unfolding parallel_def Let_def by (auto split: if_splits)
  have l: "edge_shapes (parallel_left_edge sl a w) \<subseteq> A" if "edge_shapes a \<subseteq> A" for sl a w
  proof -
    note X = that[unfolded edge_shapes_iff]
    note v = value_add_suffix_shapes[OF X[THEN conjunct2, THEN conjunct2], of "''_1''"]
    show ?thesis unfolding edge_shapes_iff parallel_left_edge_def edge_t.simps
      by (intro conjI v) (simp_all add: X shapes_add_suffix shapes_side shapes_keep UN_subset_iff case_prod_beta)
  qed
  have r: "edge_shapes (parallel_right_edge sr w b) \<subseteq> A" if "edge_shapes b \<subseteq> A" for sr w b
  proof -
    note X = that[unfolded edge_shapes_iff]
    note v = value_add_suffix_shapes[OF X[THEN conjunct2, THEN conjunct2], of "''_2''"]
    show ?thesis unfolding edge_shapes_iff parallel_right_edge_def edge_t.simps
      by (intro conjI v) (simp_all add: X shapes_add_suffix shapes_side shapes_keep UN_subset_iff case_prod_beta)
  qed
  have "edge_shapes e \<subseteq> A" if "e \<in> set (ir_edges ?P)" for e
  proof -
    from that consider a b where "a \<in> set (ir_edges L)" "b \<in> set (ir_edges R)" "parallel_sync_edge (ir_states L) (ir_states R) a b = Some e"
      | a w where "a \<in> set (ir_edges L)" "e = parallel_left_edge (ir_states L) a w" | b w where "b \<in> set (ir_edges R)" "e = parallel_right_edge (ir_states R) w b"
      unfolding parallel_unsafe_def by (auto split: option.splits if_splits)
    thus ?thesis
    proof cases
      case 1 show ?thesis by (rule sync_shapes[OF _ _ 1(3)]) (use L R 1(1,2) in \<open>unfold ir_shapes_iff, blast\<close>)+
    next
      case 2 show ?thesis unfolding 2(2) by (rule l) (use L 2(1) in \<open>unfold ir_shapes_iff, blast\<close>)
    next
      case 3 show ?thesis unfolding 3(2) by (rule r) (use R 3(1) in \<open>unfold ir_shapes_iff, blast\<close>)
    qed
  qed
  moreover have "opaque_shapes (s_post (ir_start ?P)) \<subseteq> A" using L R unfolding parallel_unsafe_def ir_shapes_iff by (simp add: shapes_side)
  ultimately show ?thesis unfolding Q ir_shapes_iff by (simp add: avoid_shapes)
qed

lemma same_exprs_shapes:
  assumes "ir_start N = ir_start M" "ir_edges N = map (\<lambda>e. e\<lparr>e_pattern := f (e_pattern e)\<rparr>) (ir_edges M)"
    and "\<And>p. pattern_field (inner_pattern (f p)) = pattern_field (inner_pattern p)"
  shows "ir_shapes N = ir_shapes M"
  unfolding ir_shapes_def edge_shapes_def edge_exprs_def assms(1,2) by (simp add: assms(3))

lemma hide_shapes: "hide H M = Ok N \<Longrightarrow> ir_shapes N = ir_shapes M"
  by (rule same_exprs_shapes[where f = "hide_pattern H"]) (auto simp: hide_def hide_pattern_def split: if_splits option.splits)

lemma rename_shapes: "rename R M = Ok N \<Longrightarrow> ir_shapes N = ir_shapes M"
  by (rule same_exprs_shapes[where f = "rename_pattern R"]) (auto simp: rename_def Let_def rename_pattern_same split: if_splits)

section \<open>promote_all の結果の式の部品の並び\<close>

(* 局所の図 L と constrain の式の、Opaque の部品の並びは、どれも A の要素である。入れ子の局所の図も同じである。 *)
definition pattern_within :: "part list set \<Rightarrow> event_pattern \<Rightarrow> bool" where
  "pattern_within A p \<longleftrightarrow> (\<forall>v. pattern_field (inner_pattern p) = Some v \<longrightarrow> opaque_shapes v \<subseteq> A)"

definition constrain_within :: "part list set \<Rightarrow> constrain_form \<times> ist \<Rightarrow> bool" where
  "constrain_within A h \<longleftrightarrow> (case h of (f, g) \<Rightarrow> opaque_shapes g \<subseteq> A \<and> (\<forall>c l. f = CLit c l \<longrightarrow> opaque_shapes l \<subseteq> A))"

definition flat_within :: "part list set \<Rightarrow> local_ir \<Rightarrow> bool" where
  "flat_within A L \<longleftrightarrow> (\<forall>i \<in> set (l_starts L). pattern_within A (ls_pattern i) \<and> opaque_shapes (ls_guard i) \<subseteq> A \<and> opaque_shapes (ls_post i) \<subseteq> A) \<and>
     (\<forall>i \<in> set (l_edges L). pattern_within A (e_pattern i) \<and> opaque_shapes (e_guard i) \<subseteq> A \<and> opaque_shapes (e_post i) \<subseteq> A) \<and>
     (\<forall>i \<in> set (l_ends L). pattern_within A (le_pattern i) \<and> opaque_shapes (le_guard i) \<subseteq> A)"

function local_within :: "part list set \<Rightarrow> local_ir \<Rightarrow> bool" where
  "local_within A (Local sts chs ss es ts ps sy) \<longleftrightarrow> flat_within A (Local sts chs ss es ts ps sy) \<and>
     (\<forall>(j, p) \<in> set ps. (\<forall>h \<in> set (p_constrains p). constrain_within A h) \<and> (\<forall>L. p_ir p = Some L \<longrightarrow> local_within A L))"
  by pat_completeness auto
termination by (relation "measure (size \<circ> snd)") (auto intro: inner_smaller)

(* 内部表現 M の promote の局所の図と constrain の式の並びは、どれも A の要素である。 *)
definition ir_locals_within :: "part list set \<Rightarrow> ir \<Rightarrow> bool" where
  "ir_locals_within A M \<longleftrightarrow> (\<forall>(j, p) \<in> set (ir_promotes M).
     (\<forall>h \<in> set (p_constrains p). constrain_within A h) \<and> (\<forall>L. p_ir p = Some L \<longrightarrow> local_within A L))"

lemma shapes_localize: "opaque_shapes e \<subseteq> A \<Longrightarrow> opaque_shapes \<kappa> \<subseteq> A \<Longrightarrow> opaque_shapes (localize d \<kappa> e) \<subseteq> A"
  unfolding localize_def by (rule shapes_map_ident(1)) simp_all

lemma shapes_add_suffix_recv: "opaque_shapes e \<subseteq> A \<Longrightarrow> opaque_shapes (add_suffix_to_recv_vars x e) \<subseteq> A"
  unfolding add_suffix_to_recv_vars_def by (rule shapes_map_ident(1)) simp_all

lemma shapes_snds: "opaque_shapes (iterate_snd i w) = opaque_shapes w" by (induction i arbitrary: w) simp_all

lemma shapes_lift_key: "opaque_shapes (lift_key w p) = opaque_shapes w" by (simp add: lift_key_def)

lemma shapes_compose_substs:
  assumes "\<forall>t \<in> snd ` set \<sigma>. opaque_shapes t \<subseteq> A" "\<forall>t \<in> snd ` set \<tau>. opaque_shapes t \<subseteq> A"
  shows "\<forall>t \<in> snd ` set (compose_substs \<sigma> \<tau>). opaque_shapes t \<subseteq> A"
proof -
  have "opaque_shapes (subst_recv_vars \<tau> t) \<subseteq> A" if "t \<in> snd ` set \<sigma>" for t by (rule shapes_substs) (use assms that in blast)+
  thus ?thesis using assms(2) unfolding compose_substs_sets by blast
qed

lemma unify_all_patterns_shapes:
  assumes "unify_all_patterns ps = Some (u, gs, \<sigma>s)" and "\<And>p. p \<in> set ps \<Longrightarrow> pattern_within A p"
  shows "pattern_within A u \<and> (\<forall>g \<in> set gs. opaque_shapes g \<subseteq> A) \<and> (\<forall>\<sigma> \<in> set \<sigma>s. \<forall>t \<in> snd ` set \<sigma>. opaque_shapes t \<subseteq> A)"
  using assms
proof (induction ps arbitrary: u gs \<sigma>s rule: unify_all_patterns.induct)
  case (3 e e' es)
  let ?ps = "e' # es"
  from 3(2) obtain u0 gs0 \<sigma>0 gs' \<sigma>a \<sigma>b where a: "unify_all_patterns ?ps = Some (u0, gs0, \<sigma>0)" and b: "unify_patterns e u0 = Some (u, gs', \<sigma>a, \<sigma>b)"
    and r: "gs = gs' @ map (subst_recv_vars \<sigma>b) gs0" "\<sigma>s = \<sigma>a # map (\<lambda>\<sigma>. compose_substs \<sigma> \<sigma>b) \<sigma>0"
    by (auto split: option.splits)
  note I = 3(1)[OF a 3(3)[OF list.set_intros(2)]]
  note U = unify_shapes[OF b 3(3)[OF list.set_intros(1), unfolded pattern_within_def] I[THEN conjunct1, unfolded pattern_within_def]]
  have b': "\<forall>t \<in> snd ` set \<sigma>b. opaque_shapes t \<subseteq> A" using U by blast
  have "opaque_shapes (subst_recv_vars \<sigma>b g) \<subseteq> A" if "g \<in> set gs0" for g by (rule shapes_substs) (use that I b' in blast)+
  moreover have "\<forall>t \<in> snd ` set (compose_substs \<sigma> \<sigma>b). opaque_shapes t \<subseteq> A" if "\<sigma> \<in> set \<sigma>0" for \<sigma> by (rule shapes_compose_substs[OF _ b']) (use that I in blast)
  ultimately show ?case unfolding r pattern_within_def using U by (simp add: ball_Un)
qed auto

lemma lift_field_shapes:
  assumes "lift_field loc w p = (\<sigma>, gs)" "pattern_within A p" "opaque_shapes w \<subseteq> A" "\<And>t. opaque_shapes t \<subseteq> A \<Longrightarrow> opaque_shapes (loc t) \<subseteq> A"
  shows "\<forall>t \<in> snd ` set \<sigma> \<union> set gs. opaque_shapes t \<subseteq> A"
proof -
  have i: "lift_field loc w p = lift_field loc w (inner_pattern p)" "inner_pattern p \<noteq> event_pattern_t.Tau (Some e)" for e
    by (induction p rule: inner_pattern.induct) simp_all
  have v: "opaque_shapes (loc v) \<subseteq> A" if "pattern_field (inner_pattern p) = Some v" for v
    by (rule assms(4)) (use assms(2) that in \<open>unfold pattern_within_def, blast\<close>)
  show ?thesis
  proof (cases "inner_pattern p")
    case (Tau e) thus ?thesis using assms(1) i(2) unfolding i(1) by (cases e) auto
  qed (use assms(1,3) v i(1) in auto)
qed

lemma constrain_guard_shapes:
  assumes "constrain_guard loc \<kappa> f g p = Some g'" and p: "pattern_within A p" and loc: "\<And>t. opaque_shapes t \<subseteq> A \<Longrightarrow> opaque_shapes (loc t) \<subseteq> A"
    and \<kappa>: "\<forall>t \<in> snd ` set \<kappa>. opaque_shapes t \<subseteq> A" and h: "constrain_within A (f, g)"
  shows "opaque_shapes g' \<subseteq> A"
proof -
  have g: "opaque_shapes g \<subseteq> A" using h unfolding constrain_within_def by simp
  have s: "opaque_shapes (subst_recv_vars \<kappa> g) \<subseteq> A" by (rule shapes_substs[OF g]) (use \<kappa> in blast)
  have v: "opaque_shapes (loc w) \<subseteq> A" if "pattern_field p = Some w" for w
    by (rule loc) (use p that in \<open>cases p; simp add: pattern_within_def\<close>)
  have q: "opaque_shapes (subst_recv_vars ((y, loc w) # \<kappa>) g) \<subseteq> A" if "pattern_field p = Some w" for y w
    by (rule shapes_substs[OF g]) (use \<kappa> v[OF that] in auto)
  show ?thesis
  proof (cases f)
    case (CBind c y) thus ?thesis using assms(1) q by (auto split: option.splits if_splits)
  next
    case (CLit c l) thus ?thesis using assms(1) v s h by (auto simp: constrain_within_def split: option.splits if_splits)
  next
    case (CEvent c) thus ?thesis using assms(1) s by (cases p) (auto split: if_splits)
  next
    case CTau thus ?thesis using assms(1) s by (cases p) auto
  qed
qed

(* 持ち上げる前の辺 G から、並びが A の要素である式で作った辺の式の並びは、A の要素である。 *)
definition gen_within :: "part list set \<Rightarrow> liftable_edge \<Rightarrow> bool" where
  "gen_within A G \<longleftrightarrow> pattern_within A (g_pattern G) \<and> (\<forall>ks \<kappa> \<sigma> gs.
     opaque_shapes \<kappa> \<subseteq> A \<longrightarrow> (\<forall>t \<in> snd ` set \<sigma> \<union> snd ` set ks \<union> set gs. opaque_shapes t \<subseteq> A) \<longrightarrow>
     opaque_shapes (e_guard (g_make_edge G ks \<kappa> \<sigma> gs)) \<subseteq> A \<and> opaque_shapes (e_post (g_make_edge G ks \<kappa> \<sigma> gs)) \<subseteq> A)"

lemma make_liftable_edge_shapes:
  assumes ev: "pattern_within A ev" and g: "opaque_shapes g \<subseteq> A" and pre: "\<And>\<kappa>. opaque_shapes \<kappa> \<subseteq> A \<Longrightarrow> opaque_shapes (pre \<kappa>) \<subseteq> A"
    and post: "\<And>\<kappa> \<sigma>. opaque_shapes \<kappa> \<subseteq> A \<Longrightarrow> \<forall>t \<in> snd ` set \<sigma>. opaque_shapes t \<subseteq> A \<Longrightarrow> opaque_shapes (post \<kappa> \<sigma>) \<subseteq> A"
    and cons: "\<And>a xs h. (a, xs, h) \<in> set cons \<Longrightarrow> constrain_within A h"
  shows "gen_within A (make_liftable_edge j p cons n ev g pre post keeps)"
  unfolding gen_within_def
proof (intro conjI[OF _ allI[OF allI[OF allI[OF allI[OF impI[OF impI]]]]]], goal_cases)
  case 1 show ?case using ev by (simp add: make_liftable_edge_def Let_def)
next
  case (2 ks \<kappa> \<sigma> gs)
  let ?loc = "\<lambda>t. localize (p_dict p) \<kappa> (subst_recv_vars \<sigma> t)"
  let ?cs = "concat [(case constrain_guard ?loc ((a, \<kappa>) # dict_keys_by_id_param xs ks) f c ev of Some c' \<Rightarrow> [c'] | None \<Rightarrow> []). (a, xs, f, c) \<leftarrow> cons]"
  have l: "opaque_shapes (?loc t) \<subseteq> A" if "opaque_shapes t \<subseteq> A" for t by (intro shapes_localize shapes_substs that 2(1)) (use 2(2) in blast)
  have c: "opaque_shapes t \<subseteq> A" if t: "t \<in> set ?cs" for t
  proof -
    from t obtain a xs f c where x: "(a, xs, f, c) \<in> set cons" "constrain_guard ?loc ((a, \<kappa>) # dict_keys_by_id_param xs ks) f c ev = Some t" by (auto split: option.splits)
    have "\<forall>t \<in> snd ` set ((a, \<kappa>) # dict_keys_by_id_param xs ks). opaque_shapes t \<subseteq> A"
    proof
      fix t assume "t \<in> snd ` set ((a, \<kappa>) # dict_keys_by_id_param xs ks)"
      hence "t = \<kappa> \<or> t \<in> snd ` set ks" using dict_keys_by_id_param_sets(2)[of xs ks] by (simp only: list.set image_insert snd_conv insert_iff) blast
      thus "opaque_shapes t \<subseteq> A" using 2 by blast
    qed
    from constrain_guard_shapes[OF x(2) ev l this cons[OF x(1)]] show ?thesis .
  qed
  have b: "opaque_shapes t \<subseteq> A" if "t \<in> set ([pre \<kappa>, ?loc g] @ gs @ ?cs)" for t
    using that pre[OF 2(1)] l[OF g] 2(2) c unfolding set_append list.set by (elim UnE insertE emptyE) simp_all
  have "opaque_shapes (Conj ([pre \<kappa>, ?loc g] @ gs @ ?cs)) \<subseteq> A" unfolding opaque_shapes.simps by (rule UN_least) (rule b)
  moreover have "opaque_shapes (post \<kappa> \<sigma>) \<subseteq> A" by (rule post) (use 2 in blast)+
  ultimately show ?case unfolding make_liftable_edge_def Let_def liftable_edge.select_convs edge_t.select_convs by blast
qed

lemma put_shapes: "opaque_shapes q \<subseteq> A \<Longrightarrow> opaque_shapes \<kappa> \<subseteq> A \<Longrightarrow> \<forall>t \<in> snd ` set \<sigma>. opaque_shapes t \<subseteq> A \<Longrightarrow> opaque_shapes (put_inst d \<kappa> i (subst_recv_vars \<sigma> q)) \<subseteq> A"
  unfolding put_inst_def using shapes_localize[OF shapes_substs[of q A \<sigma>], of \<kappa> d] by (simp only: opaque_shapes.simps) blast

lemma liftable_edges_shapes:
  assumes L: "flat_within A L" and cons: "\<And>a xs h. (a, xs, h) \<in> set cons \<Longrightarrow> constrain_within A h" and G: "G \<in> set (liftable_edges j p cons L)"
  shows "gen_within A G"
proof -
  note L = L[unfolded flat_within_def]
  from G consider i where "i \<in> set (l_starts L)" "G = make_liftable_edge j p cons (ls_name i) (ls_pattern i) (ls_guard i)
        (\<lambda>k. Absent (PreVar (p_dict p)) k) (\<lambda>k \<sigma>. put_inst (p_dict p) k (ls_dst i) (subst_recv_vars \<sigma> (ls_post i))) False"
    | i where "i \<in> set (l_edges L)" "G = make_liftable_edge j p cons (e_name i) (e_pattern i) (e_guard i)
        (\<lambda>k. AtLocal (PreVar (p_dict p)) k (e_src i)) (\<lambda>k \<sigma>. put_inst (p_dict p) k (e_dst i) (subst_recv_vars \<sigma> (e_post i))) (e_src i = e_dst i \<and> e_writes i = [])"
    | i where "i \<in> set (l_ends L)" "G = make_liftable_edge j p cons (le_name i) (le_pattern i) (le_guard i)
        (\<lambda>k. AtLocal (PreVar (p_dict p)) k (le_src i)) (\<lambda>k \<sigma>. remove_inst (p_dict p) k) False"
    unfolding liftable_edges_def Let_def by auto
  thus ?thesis
  proof cases
    case 1 show ?thesis unfolding 1(2) by (rule make_liftable_edge_shapes) (use L 1(1) in \<open>simp_all add: put_shapes cons\<close>)
  next
    case 2 show ?thesis unfolding 2(2) by (rule make_liftable_edge_shapes) (use L 2(1) in \<open>simp_all add: put_shapes cons\<close>)
  next
    case 3 show ?thesis unfolding 3(2) by (rule make_liftable_edge_shapes) (use L 3(1) in \<open>simp_all add: remove_inst_def cons\<close>)
  qed
qed

lemma lift_pattern_within: "pattern_within A p \<Longrightarrow> pattern_within A (lift_pattern d k p)"
  unfolding pattern_within_def by (induction d k p rule: lift_pattern.induct) simp_all

lemma lift_unsynced_edge_shapes: "gen_within A G \<Longrightarrow> edge_shapes (lift_unsynced_edge G) \<subseteq> A"
proof -
  assume G: "gen_within A G"
  let ?k = "g_id_param G" and ?p = "g_pattern G" let ?\<kappa> = "lift_key (RecvVar ?k) ?p"
  obtain \<sigma> gs where v: "lift_field (localize (g_dict G) ?\<kappa>) (RecvVar ?k) ?p = (\<sigma>, gs)" by (rule prod.exhaust)
  have p: "pattern_within A ?p" using G unfolding gen_within_def by blast
  have \<kappa>: "opaque_shapes ?\<kappa> \<subseteq> A" by (simp add: shapes_lift_key)
  have "\<forall>t \<in> snd ` set \<sigma> \<union> set gs. opaque_shapes t \<subseteq> A" by (rule lift_field_shapes[OF v p]) (simp_all add: shapes_localize \<kappa>)
  hence "opaque_shapes (e_guard (g_make_edge G [] ?\<kappa> \<sigma> gs)) \<subseteq> A \<and> opaque_shapes (e_post (g_make_edge G [] ?\<kappa> \<sigma> gs)) \<subseteq> A"
    by (intro G[unfolded gen_within_def, THEN conjunct2, rule_format, OF \<kappa>]) auto
  thus ?thesis using lift_pattern_within[OF p, of "g_dict G" ?k] unfolding lift_unsynced_edge_def Let_def v prod.case edge_shapes_iff pattern_within_def by simp
qed

context ist_builtin begin

lemma lift_synced_edges_shapes:
  assumes C: "lift_synced_edges (c, ds) gs = Some (ds', e)" and gs: "\<And>G. G \<in> set gs \<Longrightarrow> gen_within A G"
  shows "edge_shapes e \<subseteq> A"
proof -
  let ?q = "g_id_param (hd gs)" and ?I = "[0..<length gs]"
  obtain u extra \<sigma>s \<tau> lgs where U: "unify_all_patterns (map (pattern_at gs) ?I) = Some (u, extra, \<sigma>s)" and L: "lift_field id (iterate_snd (length gs - 1) (RecvVar ?q)) u = (\<tau>, lgs)"
    and eg: "e_guard e = Conj ([subst_recv_vars (compose_substs \<sigma> \<tau>) (e_guard e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map (edge_at gs) ?I)] @ extra @ lgs)"
    and ep: "e_post e = Conjoin [subst_recv_vars (compose_substs \<sigma> \<tau>) (e_post e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map (edge_at gs) ?I)]" and pt: "e_pattern e = Recv c ?q"
    by (rule lift_synced_edges_shape[OF C])
  have \<kappa>: "opaque_shapes (key_at gs i) \<subseteq> A" for i by (simp add: key_at_def Let_def shapes_lift_key shapes_snds)
  have pat: "pattern_within A (pattern_at gs i)" if i: "i < length gs" for i
  proof -
    have "pattern_within A (g_pattern (gs ! i))" using gs[OF nth_mem[OF i]] unfolding gen_within_def by blast
    thus ?thesis unfolding pattern_within_def pattern_at_def localize_pattern_def add_suffix_to_pattern_recv_vars_def
      by (intro value_shapes) (simp_all add: shapes_localize shapes_add_suffix_recv \<kappa>)
  qed
  have R: "pattern_within A u \<and> (\<forall>g \<in> set extra. opaque_shapes g \<subseteq> A) \<and> (\<forall>\<sigma> \<in> set \<sigma>s. \<forall>t \<in> snd ` set \<sigma>. opaque_shapes t \<subseteq> A)"
    by (rule unify_all_patterns_shapes[OF U]) (use pat in auto)
  have T: "\<forall>t \<in> snd ` set \<tau> \<union> set lgs. opaque_shapes t \<subseteq> A" by (rule lift_field_shapes[OF L R[THEN conjunct1]]) (simp_all add: shapes_snds)
  have E: "opaque_shapes (e_guard (edge_at gs i)) \<subseteq> A \<and> opaque_shapes (e_post (edge_at gs i)) \<subseteq> A" if i: "i < length gs" for i
    unfolding edge_at_def
    by (rule gs[OF nth_mem[OF i], unfolded gen_within_def, THEN conjunct2, rule_format, OF \<kappa>])
      (use \<kappa>[THEN subsetD] in \<open>auto simp: recv_at_def keys_at_def dest!: set_zip_rightD\<close>)
  have w: "opaque_shapes (subst_recv_vars (compose_substs \<sigma> \<tau>) (e_guard x)) \<subseteq> A" "opaque_shapes (subst_recv_vars (compose_substs \<sigma> \<tau>) (e_post x)) \<subseteq> A"
    if x: "(\<sigma>, x) \<in> set (zip \<sigma>s (map (edge_at gs) ?I))" for \<sigma> x
  proof -
    obtain i where i: "i < length gs" "x = edge_at gs i" using set_zip_rightD[OF x] by auto
    have "\<forall>t \<in> snd ` set (compose_substs \<sigma> \<tau>). opaque_shapes t \<subseteq> A" by (rule shapes_compose_substs) (use R T set_zip_leftD[OF x] in blast)+
    hence "opaque_shapes (subst_recv_vars (compose_substs \<sigma> \<tau>) t) \<subseteq> A" if "opaque_shapes t \<subseteq> A" for t by (intro shapes_substs[OF that]) blast
    thus "opaque_shapes (subst_recv_vars (compose_substs \<sigma> \<tau>) (e_guard x)) \<subseteq> A" "opaque_shapes (subst_recv_vars (compose_substs \<sigma> \<tau>) (e_post x)) \<subseteq> A"
      using E[OF i(1)] unfolding i(2) by blast+
  qed
  have "opaque_shapes (e_guard e) \<subseteq> A" unfolding eg opaque_shapes.simps
  proof (rule UN_least)
    fix g assume "g \<in> set ([subst_recv_vars (compose_substs \<sigma> \<tau>) (e_guard e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map (edge_at gs) ?I)] @ extra @ lgs)"
    then consider \<sigma> x where "(\<sigma>, x) \<in> set (zip \<sigma>s (map (edge_at gs) ?I))" "g = subst_recv_vars (compose_substs \<sigma> \<tau>) (e_guard x)" | "g \<in> set extra" | "g \<in> set lgs" by auto
    thus "opaque_shapes g \<subseteq> A" using w(1) R T by cases blast+
  qed
  moreover have "opaque_shapes (e_post e) \<subseteq> A" unfolding ep opaque_shapes.simps
  proof (rule UN_least)
    fix g assume "g \<in> set [subst_recv_vars (compose_substs \<sigma> \<tau>) (e_post e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map (edge_at gs) ?I)]"
    then obtain \<sigma> x where "(\<sigma>, x) \<in> set (zip \<sigma>s (map (edge_at gs) ?I))" "g = subst_recv_vars (compose_substs \<sigma> \<tau>) (e_post x)" by auto
    thus "opaque_shapes g \<subseteq> A" using w(2) by blast
  qed
  ultimately show ?thesis unfolding edge_shapes_iff pt by simp
qed

end

lemma keep_vars_except_dicts_shapes: "edge_shapes e \<subseteq> A \<Longrightarrow> edge_shapes (keep_vars_except_dicts sts (ds, e)) \<subseteq> A"
  unfolding keep_vars_except_dicts_def edge_shapes_iff Let_def by (cases "e_post e") (auto simp: shapes_keep)

lemma set_product_lists_member: "gs \<in> set (product_lists xss) \<Longrightarrow> g \<in> set gs \<Longrightarrow> \<exists>xs \<in> set xss. g \<in> set xs"
  unfolding product_lists_all2 list_all2_conv_all_nth by (metis in_set_conv_nth)

context ist_builtin begin

(* promote が生成する辺の式の並びは、局所の図と constrain の式の並びのどれかである。 *)
lemma promote_shapes:
  assumes core: "promote sts chs pl ps syncs = Ok (sts', chs', es')"
    and cons: "\<And>j p h. (j, p) \<in> set ps \<Longrightarrow> h \<in> set (p_constrains p) \<Longrightarrow> constrain_within A h"
    and locals: "\<And>j p L. (j, p) \<in> set ps \<Longrightarrow> p_ir p = Some L \<Longrightarrow> flat_within A L"
    and e: "e \<in> set es'"
  shows "edge_shapes e \<subseteq> A"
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
  have K: "map (avoid_recv_var_capture sts) ?es = es'" using K by - (elim conjE, assumption)+
  have G: "gen_within A G" if g: "G \<in> set (?of d)" for G d
  proof -
    from g obtain i p L where p: "(i, p) \<in> set ps" "p_dict p = d" "dict_local_ir ps d = Some L" "G \<in> set (liftable_edges i p (dict_constrains ps d) L)"
      by (auto split: option.splits if_splits) metis
    from dict_local_ir_block[OF p(3)] locals have L: "flat_within A L" by blast
    show ?thesis by (rule liftable_edges_shapes[OF L _ p(4)]) (use cons in \<open>auto simp: dict_constrains_def split: if_splits\<close>)
  qed
  have P: "edge_shapes x \<subseteq> A" if x: "(ds, x) \<in> set ?plain" for ds x
  proof -
    have pick: "\<exists>d g. g \<in> set (F d) \<and> x = lift_unsynced_edge g"
      if "(ds, x) \<in> set [([g_dict g], lift_unsynced_edge g). (d, gs) \<leftarrow> map (\<lambda>d. (d, F d)) xs, g \<leftarrow> gs, B d g]" for F B and xs :: "dict_name list"
      using that by (auto split: if_splits)
    from pick[OF x] obtain d g where g: "g \<in> set (?of d)" "x = lift_unsynced_edge g" by blast
    show ?thesis unfolding g(2) by (rule lift_unsynced_edge_shapes[OF G[OF g(1)]])
  qed
  have C: "edge_shapes x \<subseteq> A" if x: "(ds', x) \<in> set (lift_all_synced_edges ?gens s)" for s ds' x
  proof -
    obtain c ds where s': "s = (c, ds)" by (rule prod.exhaust)
    let ?at = "\<lambda>d. filter (\<lambda>g. pattern_name (g_pattern g) = Some c) (case map_of ?gens d of Some gs \<Rightarrow> gs | None \<Rightarrow> [])"
    from x obtain gs where gs: "gs \<in> set (product_lists (map ?at ds))" "lift_synced_edges (c, ds) gs = Some (ds', x)"
      unfolding lift_all_synced_edges_def Let_def s' prod.case by (auto split: option.splits if_splits)
    show ?thesis
    proof (rule lift_synced_edges_shapes[OF gs(2)])
      fix g assume "g \<in> set gs"
      from set_product_lists_member[OF gs(1) this] obtain d where d: "g \<in> set (?at d)" unfolding set_map by blast
      have pick: "\<exists>gs. m = Some gs \<and> g \<in> set gs" if "g \<in> set (filter B (case m of Some gs \<Rightarrow> gs | None \<Rightarrow> []))"
        for m :: "liftable_edge list option" and B using that by (cases m) auto
      obtain gs' where m: "map_of ?gens d = Some gs'" "g \<in> set gs'" using pick[OF d] by blast
      have "gs' = f d" if "map_of (map (\<lambda>d. (d, f d)) xs) d = Some gs'" for f :: "dict_name \<Rightarrow> liftable_edge list" and xs d
        using map_of_SomeD[OF that] by auto
      from this[OF m(1)] have "gs' = ?of d" .
      with m G show "gen_within A g" by blast
    qed
  qed
  from e obtain x where x: "x \<in> set ?es" "e = avoid_recv_var_capture sts x" unfolding K[symmetric] set_map[of "avoid_recv_var_capture sts"] by (elim imageE)
  have split: "z \<in> set (B @ concat (map f zs)) \<Longrightarrow> z \<in> set B \<or> (\<exists>s \<in> set zs. z \<in> set (f s))"
    for z :: "var_name list \<times> edge" and B and f :: "sync \<Rightarrow> (var_name list \<times> edge) list" and zs by auto
  from x(1) obtain z where z: "x = keep_vars_except_dicts sts z" "z \<in> set (?plain @ concat (map (lift_all_synced_edges ?gens) syncs))" unfolding set_map[of "keep_vars_except_dicts sts"] by (rule imageE)
  obtain ds y where p: "z = (ds, y)" by (rule prod.exhaust)
  have "edge_shapes y \<subseteq> A" using split[OF z(2)[unfolded p]] P C by blast
  thus ?thesis unfolding x(2) z(1) p by (intro avoid_shapes keep_vars_except_dicts_shapes)
qed

lemma again_within:
  fixes ps :: "(state_id \<times> promote) list" and k :: "local_ir \<Rightarrow> local_ir result"
  defines "ps' \<equiv> map (\<lambda>(i, p, r). (i, promote_with_local_ir p (case r of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None))) (map (\<lambda>(i, p). (i, p, map_option k (p_ir p))) ps)"
  assumes c: "\<And>j p h. (j, p) \<in> set ps \<Longrightarrow> h \<in> set (p_constrains p) \<Longrightarrow> constrain_within A h"
    and l: "\<And>j p L L'. (j, p) \<in> set ps \<Longrightarrow> p_ir p = Some L \<Longrightarrow> k L = Ok L' \<Longrightarrow> flat_within A L'"
  shows "(j, p) \<in> set ps' \<Longrightarrow> h \<in> set (p_constrains p) \<Longrightarrow> constrain_within A h"
    "(j, p) \<in> set ps' \<Longrightarrow> p_ir p = Some L \<Longrightarrow> flat_within A L"
proof -
  have q: "\<exists>q. (j, q) \<in> set ps \<and> p_constrains p = p_constrains q \<and> (\<forall>L. p_ir p = Some L \<longrightarrow> (\<exists>L0. p_ir q = Some L0 \<and> k L0 = Ok L))"
    if "(j, p) \<in> set ps'" for j p
    using that unfolding ps'_def by (auto simp: promote_with_local_ir_def split: option.splits result.splits)
  show "(j, p) \<in> set ps' \<Longrightarrow> h \<in> set (p_constrains p) \<Longrightarrow> constrain_within A h" using q c by metis
  show "(j, p) \<in> set ps' \<Longrightarrow> p_ir p = Some L \<Longrightarrow> flat_within A L" using q l by metis
qed

lemma promote_all_local_shapes: "local_within A L \<Longrightarrow> promote_all_local L = Ok L' \<Longrightarrow> flat_within A L'"
proof (induction L arbitrary: L' rule: promote_all_local.induct)
  case (1 sts chs ss es ts ps sy)
  let ?inner = "map (\<lambda>(i, p). (i, p, map_option promote_all_local (p_ir p))) ps"
  let ?ps = "map (\<lambda>(i, p, r). (i, promote_with_local_ir p (case r of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None))) ?inner"
  let ?pl = "fieldless_names (map inner_pattern (local_patterns (Local sts chs ss es ts ps sy)))"
  note S = 1(2)[unfolded local_within.simps]
  from 1(3) obtain sts' chs' es' where core: "promote sts chs ?pl ?ps sy = Ok (sts', chs', es')" and L': "L' = Local sts' chs' ss (es @ es') ts [] []"
    unfolding promote_all_local.simps Let_def by (auto split: list.splits result.splits)
  have c: "constrain_within A h" if "(j, p) \<in> set ps" "h \<in> set (p_constrains p)" for j p h using S that by blast
  have l: "flat_within A L''" if "(j, p) \<in> set ps" "p_ir p = Some L" "promote_all_local L = Ok L''" for j p L L''
    by (rule 1(1)[OF that(1) refl _ _ that(3)]) (use S that in auto)
  have e: "edge_shapes e \<subseteq> A" if "e \<in> set es'" for e
    by (rule promote_shapes[OF core again_within(1)[OF c l] again_within(2)[OF c l] that])
  have F: "flat_within A (Local sts chs ss es ts ps sy)" using S by blast
  show ?case using F e unfolding L' flat_within_def edge_shapes_iff pattern_within_def by (simp add: ball_Un)
qed

(* Promotion の結果の式の部品の並びは、大局の図、局所の図、constrain の式の並びのどれかである。 *)
theorem promote_all_shapes:
  assumes ok: "promote_all M = Ok N" and own: "ir_shapes M \<subseteq> A" and locals: "ir_locals_within A M"
  shows "ir_shapes N \<subseteq> A"
proof -
  let ?inner = "map (\<lambda>(i, p). (i, p, map_option promote_all_local (p_ir p))) (ir_promotes M)"
  let ?ps = "map (\<lambda>(i, p, r). (i, promote_with_local_ir p (case r of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None))) ?inner"
  from ok obtain sts chs es where core: "promote (ir_states M) (ir_channels M) (original_fieldless_names M) ?ps (ir_syncs M) = Ok (sts, chs, es)"
    and N: "N = M\<lparr>ir_states := sts, ir_channels := chs, ir_edges := ir_edges M @ es, ir_promotes := [], ir_syncs := []\<rparr>"
    unfolding promote_all_def Let_def by (auto split: list.splits result.splits)
  have c: "constrain_within A h" if "(j, p) \<in> set (ir_promotes M)" "h \<in> set (p_constrains p)" for j p h
    using locals that unfolding ir_locals_within_def by blast
  have l: "flat_within A L'" if "(j, p) \<in> set (ir_promotes M)" "p_ir p = Some L" "promote_all_local L = Ok L'" for j p L L'
    by (rule promote_all_local_shapes[OF _ that(3)]) (use locals that in \<open>unfold ir_locals_within_def, blast\<close>)
  have "edge_shapes e \<subseteq> A" if "e \<in> set es" for e
    by (rule promote_shapes[OF core again_within(1)[OF c l] again_within(2)[OF c l] that])
  thus ?thesis using own unfolding N ir_shapes_iff by auto
qed

end

section \<open>図の名前\<close>

lemma name_append: "is_diagram_name x \<Longrightarrow> \<forall>c \<in> set y. is_name_char c \<Longrightarrow> is_diagram_name (x @ y)"
  unfolding is_diagram_name_def by auto

context ist_builtin begin

lemma digits_name: "\<forall>c \<in> set (digits n). is_name_char c"
proof (induction n rule: digits.induct)
  case (1 n)
  have d: "is_name_char (char_of (48 + k :: nat))" if "k < 10" for k using that by (simp add: is_name_char_def Let_def)
  show ?case
  proof (cases "n < 10")
    case True thus ?thesis using d by (subst digits.simps) simp
  next
    case False thus ?thesis using 1 d[of "n mod 10"] by (subst digits.simps) simp
  qed
qed

lemma side_name: "is_diagram_name x \<Longrightarrow> is_diagram_name (x @ ''_1'')" "is_diagram_name x \<Longrightarrow> is_diagram_name (x @ ''_2'')"
  by (rule name_append, assumption, simp add: is_name_char_def)+

lemma fresh_name_is_name: assumes "is_diagram_name x" shows "is_diagram_name (fresh_name used x)"
proof -
  let ?ys = "filter (\<lambda>y. y \<notin> set used) (map (\<lambda>i. x @ ''_'' @ digits i) [1..<length used + 2])"
  have "?ys \<noteq> []" by (rule fresh_some)
  from hd_in_set[OF this] have "fresh_name used x \<in> (\<lambda>i. x @ ''_'' @ digits i) ` set [1..<length used + 2]" unfolding fresh_name_def set_filter set_map by blast
  then obtain i where "fresh_name used x = x @ ''_'' @ digits i" by blast
  moreover have "is_diagram_name (x @ (''_'' @ digits i))" by (rule name_append[OF assms]) (use digits_name in \<open>auto simp: is_name_char_def\<close>)
  ultimately show ?thesis by simp
qed

end

section \<open>読める変数\<close>

(* 状態 sts をもつ内部表現の辺 e についての、ir_in_scope の条件。 *)
definition edge_in_scope :: "(state_id \<times> state) list \<Rightarrow> edge \<Rightarrow> bool" where
  "edge_in_scope sts e \<longleftrightarrow> (e_src e \<in> fst ` set sts \<longrightarrow> pattern_scoped (state_vars sts (e_src e)) (e_pattern e) \<and>
     (e_dst e \<in> fst ` set sts \<longrightarrow> scoped (recv_vars_of (e_pattern e)) (state_vars sts (e_src e)) [] (e_guard e) \<and>
        scoped (recv_vars_of (e_pattern e)) (state_vars sts (e_src e)) (state_vars sts (e_dst e)) (e_post e)))"

lemma in_scope_iff: "ir_in_scope M \<longleftrightarrow>
    (s_dst (ir_start M) \<in> fst ` set (ir_states M) \<longrightarrow> scoped [] [] (state_vars (ir_states M) (s_dst (ir_start M))) (s_post (ir_start M))) \<and>
    (\<forall>e \<in> set (ir_edges M). edge_in_scope (ir_states M) e)"
  unfolding ir_in_scope_def edge_in_scope_def Let_def ..

lemma vars_suffix: "vars_in A B e \<Longrightarrow> vars_in ((\<lambda>n. n @ x) ` A) ((\<lambda>n. n @ x) ` B) (add_suffix x e)"
  unfolding add_suffix_def by (rule vars_map_ident(1)) (auto simp: maps_in_def vars_eqs vars_in_def split: name_kind.split)

lemma vars_side: "vars_in A B e \<Longrightarrow> vars_in ((\<lambda>n. n @ x) ` A) ((\<lambda>n. n @ x) ` B) (parallel_operand_post x vs e)"
  unfolding parallel_operand_post_def vars_eqs by (rule vars_suffix)

lemma scoped_pattern_vars: "pattern_scoped vs p \<Longrightarrow> pattern_vars (set vs) p"
  unfolding pattern_scoped_def pattern_vars_def by (cases "inner_pattern p") (auto simp: scoped_vars vars_eqs intro: vars_mono)

lemma pattern_scoped_add_suffix:
  assumes p: "pattern_scoped vs p" and u: "(\<lambda>n. n @ x) ` set vs \<subseteq> set us" shows "pattern_scoped us (add_suffix_to_pattern x p)"
proof -
  have r: "scoped [] us [] (add_suffix x e)" if "scoped [] vs [] e" for e
    using that vars_mono[OF vars_suffix[of "set vs" "{}" e x], of "set us" "{}"] u recv_add_suffix_empty[of e x] unfolding scoped_vars by simp
  have l: "scoped [] [] [] (add_suffix x e)" if "scoped [] [] [] e" for e
    using that vars_suffix[of "{}" "{}" e x] recv_add_suffix_empty[of e x] unfolding scoped_vars by simp
  show ?thesis using p unfolding add_suffix_to_pattern_def pattern_scoped_def by (induction p rule: inner_pattern.induct) (simp_all add: r l)
qed

lemma recv_inner: "recv_vars_of p = [x] \<Longrightarrow> \<exists>c. inner_pattern p = Recv c x"
  by (induction p rule: recv_vars_of.induct) simp_all

context ist_builtin begin

lemma avoid_in_scope: assumes "edge_in_scope sts e" shows "edge_in_scope sts (avoid_recv_var_capture sts e)"
proof (cases rule: avoid_cases[of sts e])
  case 1 thus ?thesis using assms by simp
next
  case (2 x y)
  from recv_inner[OF recv_pattern_map(1)[OF 2(1)]] obtain c where "inner_pattern (e_pattern (avoid_recv_var_capture sts e)) = Recv c y" unfolding 2(2) by (rule exE)
  hence p: "pattern_scoped vs (e_pattern (avoid_recv_var_capture sts e))" for vs unfolding pattern_scoped_def by simp
  have s: "scoped [y] vs ws (subst_recv_vars [(x, RecvVar y)] g)" if "scoped [x] vs ws g" for vs ws g
  proof -
    have "recv_names (subst_recv_vars [(x, RecvVar y)] g) \<subseteq> {y}"
      using recv_substs[of "[(x, RecvVar y)]" g] that unfolding scoped_vars by (auto simp: recv_names_simps)
    moreover have "vars_in (set vs) (set ws) (subst_recv_vars [(x, RecvVar y)] g)" by (rule vars_substs) (use that in \<open>auto simp: scoped_vars vars_eqs\<close>)
    ultimately show ?thesis unfolding scoped_vars by simp
  qed
  show ?thesis using assms p s unfolding edge_in_scope_def avoid_ends 2(3,4) unfolding 2(1) unfolding 2(2) recv_pattern_map(1)[OF 2(1)] by blast
qed

lemma avoid_named:
  assumes "\<forall>x \<in> set (recv_vars_of (e_pattern e)). is_diagram_name x" shows "\<forall>x \<in> set (recv_vars_of (e_pattern (avoid_recv_var_capture sts e))). is_diagram_name x"
proof (cases "recv_vars_of (e_pattern e)")
  case Nil thus ?thesis unfolding avoid_recv_var_capture_def by simp
next
  case (Cons x xs)
  hence x: "recv_vars_of (e_pattern e) = [x]" "is_diagram_name x" using recv_vars_single[OF Cons] assms by simp_all
  show ?thesis unfolding avoid_recv_var_capture_def x(1) by (simp add: Let_def x recv_pattern_map(1)[OF x(1)] fresh_name_is_name)
qed

section \<open>並行合成\<close>

lemma parallel_unsafe_cases:
  assumes "e \<in> set (ir_edges (parallel_unsafe S L R))"
  obtains a b where "a \<in> set (ir_edges L)" "b \<in> set (ir_edges R)" "parallel_sync_edge (ir_states L) (ir_states R) a b = Some e"
  | a w where "a \<in> set (ir_edges L)" "w \<in> set (ir_states R)" "e = parallel_left_edge (ir_states L) a w"
  | b w where "b \<in> set (ir_edges R)" "w \<in> set (ir_states L)" "e = parallel_right_edge (ir_states R) w b"
  using assms unfolding parallel_unsafe_def by (auto split: option.splits if_splits)

lemma parallel_unsafe_ids: "parallel_state_id a b \<in> fst ` set (ir_states (parallel_unsafe S L R)) \<longleftrightarrow> a \<in> fst ` set (ir_states L) \<and> b \<in> fst ` set (ir_states R)"
  unfolding parallel_unsafe_def by (force simp: pair_id_inj image_iff)

lemma parallel_unsafe_vars:
  assumes d: "distinct (map fst (ir_states (parallel_unsafe S L R)))" "distinct (map fst (ir_states L))" "distinct (map fst (ir_states R))"
    and a: "a \<in> fst ` set (ir_states L)" and b: "b \<in> fst ` set (ir_states R)"
  shows "set (state_vars (ir_states (parallel_unsafe S L R)) (parallel_state_id a b)) =
    (\<lambda>n. n @ ''_1'') ` set (state_vars (ir_states L) a) \<union> (\<lambda>n. n @ ''_2'') ` set (state_vars (ir_states R) b)"
proof -
  from a b obtain x y where x: "(a, x) \<in> set (ir_states L)" and y: "(b, y) \<in> set (ir_states R)" by auto
  have "(parallel_state_id a b, parallel_state x y) \<in> set (ir_states (parallel_unsafe S L R))" unfolding parallel_unsafe_def using x y by force
  hence "map_of (ir_states (parallel_unsafe S L R)) (parallel_state_id a b) = Some (parallel_state x y)" using d(1) by simp
  thus ?thesis unfolding state_vars_def using x y d(2,3) by (simp add: parallel_state_def image_Un image_image case_prod_beta)
qed

lemma parallel_unsafe_in_scope:
  assumes L: "ir_in_scope L" "ir_scoped L" and R: "ir_in_scope R" "ir_scoped R" and d: "distinct (map fst (ir_states L))" "distinct (map fst (ir_states R))"
    and dp: "distinct (map fst (ir_states (parallel_unsafe S L R)))"
  shows "ir_in_scope (parallel_unsafe S L R)"
proof -
  let ?P = "parallel_unsafe S L R" let ?V = "\<lambda>q. set (state_vars (ir_states ?P) q)"
  let ?l = "\<lambda>q. (\<lambda>n. n @ ''_1'') ` set (state_vars (ir_states L) q)" and ?r = "\<lambda>q. (\<lambda>n. n @ ''_2'') ` set (state_vars (ir_states R) q)"
  note V = parallel_unsafe_vars[OF dp d] and I = parallel_unsafe_ids[of _ _ S L R]
  have P: "recv_names (s_post (ir_start ?P)) = {}" "\<And>e. e \<in> set (ir_edges ?P) \<Longrightarrow> edge_scoped e"
    using parallel_unsafe_scoped[OF L(2) R(2), of S] unfolding ir_scoped_def by simp_all
  have start: "scoped [] [] (state_vars (ir_states ?P) (s_dst (ir_start ?P))) (s_post (ir_start ?P))" if s: "s_dst (ir_start ?P) \<in> fst ` set (ir_states ?P)"
  proof -
    let ?a = "s_dst (ir_start L)" and ?b = "s_dst (ir_start R)"
    have q: "s_dst (ir_start ?P) = parallel_state_id ?a ?b" by (simp add: parallel_unsafe_def)
    have ab: "?a \<in> fst ` set (ir_states L)" "?b \<in> fst ` set (ir_states R)" using s unfolding q I by simp_all
    have "vars_in {} (set (state_vars (ir_states L) ?a)) (s_post (ir_start L))" "vars_in {} (set (state_vars (ir_states R) ?b)) (s_post (ir_start R))"
      using L(1) R(1) ab unfolding in_scope_iff scoped_vars by simp_all
    from vars_side[OF this(1), of "''_1''"] vars_side[OF this(2), of "''_2''"]
    have "vars_in {} (?V (parallel_state_id ?a ?b)) (s_post (ir_start ?P))" unfolding V[OF ab] by (auto simp: parallel_unsafe_def vars_eqs intro: vars_mono)
    thus ?thesis using P(1) unfolding scoped_vars q by simp
  qed
  have edge: "edge_in_scope (ir_states ?P) e" if e: "e \<in> set (ir_edges ?P)" for e
  proof -
    note rv = P(2)[OF e, unfolded scoped_exprs]
    have K: ?thesis if s: "e_src e \<in> fst ` set (ir_states ?P) \<Longrightarrow> pattern_scoped (state_vars (ir_states ?P) (e_src e)) (e_pattern e)"
        "e_src e \<in> fst ` set (ir_states ?P) \<Longrightarrow> e_dst e \<in> fst ` set (ir_states ?P) \<Longrightarrow> vars_in (?V (e_src e)) {} (e_guard e) \<and> vars_in (?V (e_src e)) (?V (e_dst e)) (e_post e)"
      using s rv unfolding edge_in_scope_def scoped_vars by simp
    have EL: "pattern_scoped (state_vars (ir_states L) (e_src a)) (e_pattern a)"
        "e_dst a \<in> fst ` set (ir_states L) \<Longrightarrow> vars_in (set (state_vars (ir_states L) (e_src a))) {} (e_guard a)"
        "e_dst a \<in> fst ` set (ir_states L) \<Longrightarrow> vars_in (set (state_vars (ir_states L) (e_src a))) (set (state_vars (ir_states L) (e_dst a))) (e_post a)"
      if "a \<in> set (ir_edges L)" "e_src a \<in> fst ` set (ir_states L)" for a
      using L(1) that unfolding in_scope_iff edge_in_scope_def scoped_vars by simp_all
    have ER: "pattern_scoped (state_vars (ir_states R) (e_src a)) (e_pattern a)"
        "e_dst a \<in> fst ` set (ir_states R) \<Longrightarrow> vars_in (set (state_vars (ir_states R) (e_src a))) {} (e_guard a)"
        "e_dst a \<in> fst ` set (ir_states R) \<Longrightarrow> vars_in (set (state_vars (ir_states R) (e_src a))) (set (state_vars (ir_states R) (e_dst a))) (e_post a)"
      if "a \<in> set (ir_edges R)" "e_src a \<in> fst ` set (ir_states R)" for a
      using R(1) that unfolding in_scope_iff edge_in_scope_def scoped_vars by simp_all
    have keep: "v \<in> set (map fst (st_vars (snd w))) \<longleftrightarrow> v \<in> set (state_vars M (fst w))" if "w \<in> set M" "distinct (map fst M)" for v w and M :: "(state_id \<times> state) list"
    proof -
      have "map_of M (fst w) = Some (snd w)" by (rule map_of_is_SomeI) (use that in simp_all)
      thus ?thesis unfolding state_vars_def by (simp only: option.case)
    qed
    from e show ?thesis
    proof (cases rule: parallel_unsafe_cases)
      case (2 a w)
      have q: "e_src e = parallel_state_id (e_src a) (fst w)" "e_dst e = parallel_state_id (e_dst a) (fst w)" "e_pattern e = add_suffix_to_pattern ''_1'' (e_pattern a)"
        "e_guard e = add_suffix ''_1'' (e_guard a)" "e_post e = Conjoin (parallel_operand_post ''_1'' (state_vars (ir_states L) (e_dst a)) (e_post a) # map (\<lambda>(v, _). keep_var (v @ ''_2'')) (st_vars (snd w)))"
        unfolding 2(3) parallel_left_edge_def by simp_all
      show ?thesis
      proof (rule K)
        assume s: "e_src e \<in> fst ` set (ir_states ?P)"
        hence a: "e_src a \<in> fst ` set (ir_states L)" "fst w \<in> fst ` set (ir_states R)" unfolding q I by simp_all
        show "pattern_scoped (state_vars (ir_states ?P) (e_src e)) (e_pattern e)" unfolding q
          by (rule pattern_scoped_add_suffix[OF EL(1)[OF 2(1) a(1)]]) (simp add: V[OF a])
        assume "e_dst e \<in> fst ` set (ir_states ?P)"
        hence b: "e_dst a \<in> fst ` set (ir_states L)" unfolding q I by simp
        have "vars_in (?V (e_src e)) {} (e_guard e)" unfolding q V[OF a]
          by (rule vars_mono[OF vars_suffix[OF EL(2)[OF 2(1) a(1) b]]]) simp_all
        moreover have "vars_in (?V (e_src e)) (?V (e_dst e)) (parallel_operand_post ''_1'' vs (e_post a))" for vs unfolding q V[OF a] V[OF b a(2)]
          by (rule vars_mono[OF vars_side[OF EL(3)[OF 2(1) a(1) b]]]) simp_all
        moreover have "vars_in (?V (e_src e)) (?V (e_dst e)) (keep_var (v @ ''_2''))" if "(v, t) \<in> set (st_vars (snd w))" for v t
        proof -
          have "v \<in> set (state_vars (ir_states R) (fst w))" using keep[OF 2(2) d(2), of v] that by force
          thus ?thesis unfolding vars_keep q V[OF a] V[OF b a(2)] by blast
        qed
        ultimately show "vars_in (?V (e_src e)) {} (e_guard e) \<and> vars_in (?V (e_src e)) (?V (e_dst e)) (e_post e)" unfolding q(5) vars_eqs by auto
      qed
    next
      case (3 a w)
      have q: "e_src e = parallel_state_id (fst w) (e_src a)" "e_dst e = parallel_state_id (fst w) (e_dst a)" "e_pattern e = add_suffix_to_pattern ''_2'' (e_pattern a)"
        "e_guard e = add_suffix ''_2'' (e_guard a)" "e_post e = Conjoin (map (\<lambda>(v, _). keep_var (v @ ''_1'')) (st_vars (snd w)) @ [parallel_operand_post ''_2'' (state_vars (ir_states R) (e_dst a)) (e_post a)])"
        unfolding 3(3) parallel_right_edge_def by simp_all
      show ?thesis
      proof (rule K)
        assume s: "e_src e \<in> fst ` set (ir_states ?P)"
        hence a: "fst w \<in> fst ` set (ir_states L)" "e_src a \<in> fst ` set (ir_states R)" unfolding q I by simp_all
        show "pattern_scoped (state_vars (ir_states ?P) (e_src e)) (e_pattern e)" unfolding q
          by (rule pattern_scoped_add_suffix[OF ER(1)[OF 3(1) a(2)]]) (simp add: V[OF a])
        assume "e_dst e \<in> fst ` set (ir_states ?P)"
        hence b: "e_dst a \<in> fst ` set (ir_states R)" unfolding q I by simp
        have "vars_in (?V (e_src e)) {} (e_guard e)" unfolding q V[OF a]
          by (rule vars_mono[OF vars_suffix[OF ER(2)[OF 3(1) a(2) b]]]) simp_all
        moreover have "vars_in (?V (e_src e)) (?V (e_dst e)) (parallel_operand_post ''_2'' vs (e_post a))" for vs unfolding q V[OF a] V[OF a(1) b]
          by (rule vars_mono[OF vars_side[OF ER(3)[OF 3(1) a(2) b]]]) simp_all
        moreover have "vars_in (?V (e_src e)) (?V (e_dst e)) (keep_var (v @ ''_1''))" if "(v, t) \<in> set (st_vars (snd w))" for v t
        proof -
          have "v \<in> set (state_vars (ir_states L) (fst w))" using keep[OF 3(2) d(1), of v] that by force
          thus ?thesis unfolding vars_keep q V[OF a] V[OF a(1) b] by blast
        qed
        ultimately show "vars_in (?V (e_src e)) {} (e_guard e) \<and> vars_in (?V (e_src e)) (?V (e_dst e)) (e_post e)" unfolding q(5) vars_eqs by auto
      qed
    next
      case (1 a b)
      obtain ev extra \<sigma> \<tau> where u: "unify_patterns (add_suffix_to_pattern ''_1'' (e_pattern a)) (add_suffix_to_pattern ''_2'' (e_pattern b)) = Some (ev, extra, \<sigma>, \<tau>)"
        using 1(3) unfolding parallel_sync_edge_def by (cases "unify_patterns (add_suffix_to_pattern ''_1'' (e_pattern a)) (add_suffix_to_pattern ''_2'' (e_pattern b))") auto
      note E = 1(3)[unfolded parallel_sync_edge_def u option.case prod.case option.inject, symmetric]
      have q: "e_src e = parallel_state_id (e_src a) (e_src b)" "e_dst e = parallel_state_id (e_dst a) (e_dst b)" "e_pattern e = ev"
        "e_guard e = Conj ([subst_recv_vars \<sigma> (add_suffix ''_1'' (e_guard a)), subst_recv_vars \<tau> (add_suffix ''_2'' (e_guard b))] @ extra)"
        "e_post e = Conjoin [subst_recv_vars \<sigma> (parallel_operand_post ''_1'' (state_vars (ir_states L) (e_dst a)) (e_post a)), subst_recv_vars \<tau> (parallel_operand_post ''_2'' (state_vars (ir_states R) (e_dst b)) (e_post b))]"
        unfolding E by (simp_all only: edge_t.select_convs)
      show ?thesis
      proof (rule K)
        assume s: "e_src e \<in> fst ` set (ir_states ?P)"
        hence a: "e_src a \<in> fst ` set (ir_states L)" "e_src b \<in> fst ` set (ir_states R)" unfolding q I by simp_all
        have p: "pattern_scoped (state_vars (ir_states ?P) (e_src e)) (add_suffix_to_pattern ''_1'' (e_pattern a))"
          "pattern_scoped (state_vars (ir_states ?P) (e_src e)) (add_suffix_to_pattern ''_2'' (e_pattern b))" unfolding q
          by (rule pattern_scoped_add_suffix[OF EL(1)[OF 1(1) a(1)]], simp add: V[OF a]) (rule pattern_scoped_add_suffix[OF ER(1)[OF 1(2) a(2)]], simp add: V[OF a])
        show "pattern_scoped (state_vars (ir_states ?P) (e_src e)) (e_pattern e)" using unify_either[OF u] p unfolding q(3) by blast
        note U = unify_vars[OF u scoped_pattern_vars[OF p(1)] scoped_pattern_vars[OF p(2)]]
        assume "e_dst e \<in> fst ` set (ir_states ?P)"
        hence b: "e_dst a \<in> fst ` set (ir_states L)" "e_dst b \<in> fst ` set (ir_states R)" unfolding q I by simp_all
        have t: "vars_in (?V (e_src e)) B t" if "t \<in> set extra \<union> snd ` set \<sigma> \<union> snd ` set \<tau>" for t B using U that by (blast intro: vars_mono)
        have g: "vars_in (?V (e_src e)) {} (add_suffix ''_1'' (e_guard a))" "vars_in (?V (e_src e)) {} (add_suffix ''_2'' (e_guard b))" unfolding q V[OF a]
          by (rule vars_mono[OF vars_suffix[OF EL(2)[OF 1(1) a(1) b(1)]]], simp_all) (rule vars_mono[OF vars_suffix[OF ER(2)[OF 1(2) a(2) b(2)]]], simp_all)
        have h: "vars_in (?V (e_src e)) (?V (e_dst e)) (parallel_operand_post ''_1'' vs (e_post a))" "vars_in (?V (e_src e)) (?V (e_dst e)) (parallel_operand_post ''_2'' vs (e_post b))" for vs unfolding q V[OF a] V[OF b]
          by (rule vars_mono[OF vars_side[OF EL(3)[OF 1(1) a(1) b(1)]]], simp_all) (rule vars_mono[OF vars_side[OF ER(3)[OF 1(2) a(2) b(2)]]], simp_all)
        have "vars_in (?V (e_src e)) {} (e_guard e)" unfolding q(4) vars_eqs set_append ball_Un
          using vars_substs[OF g(1), of \<sigma>] vars_substs[OF g(2), of \<tau>] t by simp
        moreover have "vars_in (?V (e_src e)) (?V (e_dst e)) (e_post e)" unfolding q(5) vars_eqs
          using vars_substs[OF h(1), of \<sigma>] vars_substs[OF h(2), of \<tau>] t by simp
        ultimately show "vars_in (?V (e_src e)) {} (e_guard e) \<and> vars_in (?V (e_src e)) (?V (e_dst e)) (e_post e)" by blast
      qed
    qed
  qed
  show ?thesis unfolding in_scope_iff using start edge by blast
qed

lemma recv_add_suffix_vars_of: "recv_vars_of (add_suffix_to_pattern x p) = map (\<lambda>n. n @ x) (recv_vars_of p)"
  unfolding add_suffix_to_pattern_def by (induction p rule: recv_vars_of.induct) simp_all

lemma parallel_unsafe_named: assumes L: "ir_named L" and R: "ir_named R" shows "ir_named (parallel_unsafe S L R)"
proof -
  have "is_diagram_name v" if "(q, st) \<in> set (ir_states (parallel_unsafe S L R))" "v \<in> fst ` set (st_vars st)" for q st v
  proof -
    from that(1) obtain a b where ab: "a \<in> set (ir_states L)" "b \<in> set (ir_states R)" "st = parallel_state (snd a) (snd b)" unfolding parallel_unsafe_def by auto
    from that(2) consider n where "n \<in> fst ` set (st_vars (snd a))" "v = n @ ''_1''" | n where "n \<in> fst ` set (st_vars (snd b))" "v = n @ ''_2''"
      unfolding ab(3) parallel_state_def by force
    thus ?thesis using ab(1,2) L R side_name unfolding ir_named_def by cases (fastforce simp: case_prod_beta)+
  qed
  moreover have "is_diagram_name x" if e: "e \<in> set (ir_edges (parallel_unsafe S L R))" and x: "x \<in> set (recv_vars_of (e_pattern e))" for e x
  proof -
    have l: "is_diagram_name x" if "a \<in> set (ir_edges L)" "e_pattern e = add_suffix_to_pattern ''_1'' (e_pattern a)" for a
      using x L that side_name(1) unfolding that(2) recv_add_suffix_vars_of ir_named_def by auto
    have r: "is_diagram_name x" if "a \<in> set (ir_edges R)" "e_pattern e = add_suffix_to_pattern ''_2'' (e_pattern a)" for a
      using x R that side_name(2) unfolding that(2) recv_add_suffix_vars_of ir_named_def by auto
    from e show ?thesis
    proof (cases rule: parallel_unsafe_cases)
      case (1 a b)
      then obtain extra \<sigma> \<tau> where "unify_patterns (add_suffix_to_pattern ''_1'' (e_pattern a)) (add_suffix_to_pattern ''_2'' (e_pattern b)) = Some (e_pattern e, extra, \<sigma>, \<tau>)"
        unfolding parallel_sync_edge_def by (auto split: option.splits)
      from unify_either[OF this] l[OF 1(1)] r[OF 1(2)] show ?thesis by blast
    qed (use l r in \<open>auto simp: parallel_left_edge_def parallel_right_edge_def\<close>)
  qed
  ultimately show ?thesis unfolding ir_named_def by blast
qed

(* 並行合成の結果の式も、parse が返す部品の並びからなり、読める変数だけを読む。 *)
theorem parallel_renderable:
  assumes ok: "parallel S L R = Ok Q" and s: "ir_scoped L" "ir_scoped R" and d: "distinct (map fst (ir_states L))" "distinct (map fst (ir_states R))"
    and L: "ir_renderable A L" and R: "ir_renderable A R"
  shows "ir_renderable A Q"
proof -
  let ?P = "parallel_unsafe S L R"
  have Q: "Q = ?P\<lparr>ir_edges := map (avoid_recv_var_capture (ir_states ?P)) (ir_edges ?P)\<rparr>" using ok unfolding parallel_def Let_def by (auto split: if_splits)
  note L = L[unfolded ir_renderable_def] and R = R[unfolded ir_renderable_def]
  have "distinct (map fst (ir_states ?P))" using parallel_distinct[OF ok d] unfolding Q by simp
  hence "ir_in_scope ?P" using L R s d by (intro parallel_unsafe_in_scope) simp_all
  hence "ir_in_scope Q" unfolding in_scope_iff Q by (simp add: avoid_in_scope)
  moreover have "ir_named Q"
  proof -
    have n: "ir_named ?P" using parallel_unsafe_named L R by blast
    have "\<forall>x \<in> set (recv_vars_of (e_pattern (avoid_recv_var_capture (ir_states ?P) e))). is_diagram_name x" if "e \<in> set (ir_edges ?P)" for e
      by (rule avoid_named) (use n that in \<open>unfold ir_named_def, blast\<close>)
    thus ?thesis using n unfolding ir_named_def Q by simp
  qed
  moreover have "ir_shapes Q \<subseteq> A" by (rule parallel_shapes[OF ok]) (use L R in simp_all)
  ultimately show ?thesis unfolding ir_renderable_def by blast
qed

section \<open>隠蔽と改名\<close>

lemma same_exprs_renderable:
  assumes N: "ir_states N = ir_states M" "ir_start N = ir_start M" "ir_edges N = map (\<lambda>e. e\<lparr>e_pattern := f (e_pattern e)\<rparr>) (ir_edges M)"
    and f: "\<And>p. recv_vars_of (f p) = recv_vars_of p" "\<And>p vs. pattern_scoped vs (f p) = pattern_scoped vs p" and s: "ir_shapes N = ir_shapes M" and M: "ir_renderable A M"
  shows "ir_renderable A N"
  using M unfolding ir_renderable_def ir_named_def in_scope_iff edge_in_scope_def s N by (simp add: f)

theorem hide_renderable: assumes "hide H M = Ok N" "ir_renderable A M" shows "ir_renderable A N"
proof (rule same_exprs_renderable[where f = "hide_pattern H", OF _ _ _ _ _ hide_shapes[OF assms(1)] assms(2)])
  show "recv_vars_of (hide_pattern H p) = recv_vars_of p" "pattern_scoped vs (hide_pattern H p) = pattern_scoped vs p" for p vs
    unfolding hide_pattern_def pattern_scoped_def by (auto split: option.splits)
qed (use assms(1) in \<open>auto simp: hide_def split: if_splits\<close>)

theorem rename_renderable: assumes "rename E M = Ok N" "ir_renderable A M" shows "ir_renderable A N"
proof (rule same_exprs_renderable[where f = "rename_pattern E", OF _ _ _ _ _ rename_shapes[OF assms(1)] assms(2)])
  show "recv_vars_of (rename_pattern E p) = recv_vars_of p" for p by (induction p rule: recv_vars_of.induct) simp_all
  show "pattern_scoped vs (rename_pattern E p) = pattern_scoped vs p" for p vs
    unfolding pattern_scoped_def by (induction p rule: inner_pattern.induct) simp_all
qed (use assms(1) in \<open>auto simp: rename_def Let_def split: if_splits\<close>)

section \<open>Promotion\<close>

(* 内部表現 M の promote の局所の図と constrain の式は、parse が返す部品の並び A だけからなり、読める変数だけを読む。
   promote の ID の引数名は図の名前であり、親の状態は辞書をもつ。 *)
definition ir_locals_renderable :: "part list set \<Rightarrow> ir \<Rightarrow> bool" where
  "ir_locals_renderable A M \<longleftrightarrow> ir_locals_within A M \<and> (\<forall>(j, p) \<in> set (ir_promotes M).
     is_diagram_name (p_id_param p) \<and> p_dict p \<in> set (state_vars (ir_states M) (p_parent p)) \<and>
     (\<forall>(j', q) \<in> set (ir_promotes M). p_dict q = p_dict p \<longrightarrow>
        (\<forall>(f, c) \<in> set (p_constrains q). vars_in (set (state_vars (ir_states M) (p_parent p))) {} c \<and> (\<forall>n l. f = CLit n l \<longrightarrow> vars_in {} {} l))) \<and>
     (\<forall>L. p_ir p = Some L \<longrightarrow> nested_ok L))"

lemma recv_lift_pattern: "set (recv_vars_of (lift_pattern d k p)) \<subseteq> {k}"
proof (induction d k p rule: lift_pattern.induct)
qed simp_all

lemma promote_named:
  assumes core: "promote sts chs pl ps syncs = Ok (sts', chs', es')" and e: "e \<in> set es'" and k: "\<And>i p. (i, p) \<in> set ps \<Longrightarrow> is_diagram_name (p_id_param p)"
  shows "\<forall>x \<in> set (recv_vars_of (e_pattern e)). is_diagram_name x"
proof -
  define gen where "gen G \<longleftrightarrow> (\<exists>i p L. (i, p) \<in> set ps \<and> dict_local_ir ps (p_dict p) = Some L \<and> G \<in> set (liftable_edges i p (dict_constrains ps (p_dict p)) L))" for G
  obtain ds y where y: "e = avoid_recv_var_capture sts (keep_vars_except_dicts sts (ds, y))"
    "(\<exists>G. gen G \<and> y = lift_unsynced_edge G) \<or> (\<exists>s gs. lift_synced_edges s gs = Some (ds, y) \<and> gs \<noteq> [] \<and> (\<forall>G \<in> set gs. gen G \<and> g_parent G = g_parent (hd gs)))"
    using promote_edges[OF core e] unfolding gen_def by blast
  have g: "is_diagram_name (g_id_param G)" if "gen G" for G using that k unfolding gen_def liftable_edges_def make_liftable_edge_def Let_def by auto
  have "\<forall>x \<in> set (recv_vars_of (e_pattern y)). is_diagram_name x" using y(2)
  proof (elim disjE exE conjE)
    fix G assume G: "gen G" "y = lift_unsynced_edge G"
    have "e_pattern y = lift_pattern (g_dict G) (g_id_param G) (g_pattern G)" unfolding G(2) lift_unsynced_edge_def Let_def by (simp split: prod.split)
    thus ?thesis using recv_lift_pattern[of "g_dict G" "g_id_param G" "g_pattern G"] g[OF G(1)] by auto
  next
    fix s gs assume c: "lift_synced_edges s gs = Some (ds, y)" "gs \<noteq> []" and h: "\<forall>G \<in> set gs. gen G \<and> g_parent G = g_parent (hd gs)"
    obtain c' es where s: "s = (c', es)" by (rule prod.exhaust)
    have "e_pattern y = Recv c' (g_id_param (hd gs))" by (rule lift_synced_edges_shape[OF c(1)[unfolded s]])
    thus ?thesis using g[of "hd gs"] h c(2) by simp
  qed
  thus ?thesis unfolding y(1) by (intro avoid_named) (simp add: keep_vars_except_dicts_pattern)
qed

(* Promotion の結果の式も、parse が返す部品の並びからなり、読める変数だけを読む。 *)
theorem promote_all_legible:
  assumes ok: "promote_all M = Ok N" and M: "ir_renderable A M" and locals: "ir_locals_scoped M" "ir_locals_renderable A M"
  shows "ir_renderable A N"
proof -
  let ?sts = "ir_states M" and ?ps = "ir_promotes M" let ?X = "fst ` set ?ps"
  from ok obtain sts chs es where core: "promote ?sts (ir_channels M) (original_fieldless_names M) (flat_inner ?ps) (ir_syncs M) = Ok (sts, chs, es)"
    and N: "N = M\<lparr>ir_states := sts, ir_channels := chs, ir_edges := ir_edges M @ es, ir_promotes := [], ir_syncs := []\<rparr>" unfolding promote_all_iff by blast
  note B = locals(2)[unfolded ir_locals_renderable_def, THEN conjunct2]
  have same: "\<exists>q. (i, q) \<in> set ?ps \<and> p_parent p = p_parent q \<and> p_dict p = p_dict q \<and> p_constrains p = p_constrains q \<and> p_id_param p = p_id_param q \<and>
      (\<forall>K. p_ir p = Some K \<longrightarrow> (\<exists>L. p_ir q = Some L \<and> promote_all_local L = Ok K))" if "(i, p) \<in> set (flat_inner ?ps)" for i p
    using that unfolding flat_inner_def by (auto simp: promote_with_local_ir_def split: option.splits result.splits)
  have okL: "local_ok K" and fs: "flat_scoped K" if K: "(i, p) \<in> set (flat_inner ?ps)" "p_ir p = Some K" for i p K
  proof -
    from same[OF K(1)] K(2) obtain q L where q: "(i, q) \<in> set ?ps" "p_ir q = Some L" "promote_all_local L = Ok K" by blast
    have a: "nested_ok L" "local_scoped L" using B locals(1) q(1,2) unfolding ir_locals_scoped_def by blast+
    show "local_ok K" by (rule promote_all_local_local[OF a q(3)])
    show "flat_scoped K" by (rule promote_all_local_scoped[OF a(2) q(3)])
  qed
  have X: "fst ` set (flat_inner ?ps) = ?X" unfolding flat_inner_def by (force simp: image_iff)
  have cr: "constrain_reads (ir_syncs M) (flat_inner ?ps) p h" if "(j, p) \<in> set (flat_inner ?ps)" "h \<in> set (p_constrains p)" for j p h
    using again(1)[of ?ps "ir_syncs M" promote_all_local j p h] locals(1) that promote_all_local_scoped unfolding inner_flat ir_locals_scoped_def by blast
  have st: "sts = filter (\<lambda>(i, s). i \<notin> ?X) ?sts" using promote_scoped(1)[OF core cr fs] unfolding X .
  have sv: "state_vars sts q = state_vars ?sts q \<and> q \<in> fst ` set ?sts" if "q \<in> fst ` set sts" for q
    using that state_vars_filter[of q ?X ?sts] unfolding st by force
  have old: "edge_in_scope sts e" if "edge_in_scope ?sts e" for e using that sv unfolding edge_in_scope_def by simp
  have new: "edge_in_scope sts e" if e: "e \<in> set es" for e
  proof -
    have R: "reads_own (e_pattern e) [e_guard e, e_post e]" by (rule promote_scoped(2)[OF core _ _ e, THEN conjunct1]) (erule cr, assumption, erule fs, assumption)
    from promote_channels(2)[OF core _ e] fs obtain c x where c: "recv_of (e_pattern e) = Some (c, x)" by blast
    have "recv_of p = Some (c, x) \<Longrightarrow> pattern_scoped vs p" for p vs unfolding pattern_scoped_def by (induction p rule: inner_pattern.induct) auto
    from this[OF c] have ps: "pattern_scoped vs (e_pattern e)" for vs .
    have d: "p_dict p \<in> set (state_vars ?sts (p_parent p))" if "(i, p) \<in> set (flat_inner ?ps)" for i p
    proof -
      from same[OF that] obtain q where q: "(i, q) \<in> set ?ps" "p_parent p = p_parent q" "p_dict p = p_dict q" by blast
      show ?thesis unfolding q(2,3) using B q(1) by blast
    qed
    have cv: "vars_in (set (state_vars ?sts (p_parent p))) {} c \<and> (\<forall>n l. f = CLit n l \<longrightarrow> vars_in {} {} l)"
      if "(i, p) \<in> set (flat_inner ?ps)" "(j, q) \<in> set (flat_inner ?ps)" "p_dict q = p_dict p" "(f, c) \<in> set (p_constrains q)" for i p j q f c
    proof -
      from same[OF that(1)] obtain p' where p: "(i, p') \<in> set ?ps" "p_parent p = p_parent p'" "p_dict p = p_dict p'" by blast
      from same[OF that(2)] obtain q' where q: "(j, q') \<in> set ?ps" "p_dict q = p_dict q'" "p_constrains q = p_constrains q'" by blast
      have "\<forall>(j', q) \<in> set ?ps. p_dict q = p_dict p' \<longrightarrow> (\<forall>(f, c) \<in> set (p_constrains q). vars_in (set (state_vars ?sts (p_parent p'))) {} c \<and> (\<forall>n l. f = CLit n l \<longrightarrow> vars_in {} {} l))" using B p(1) by blast
      from bspec[OF this q(1)] that(3,4) show ?thesis unfolding p(2,3) q(2,3) by fastforce
    qed
    note v = promote_vars[OF core e d local_ok_vars[OF okL] cv]
    have V: "\<exists>(i, p) \<in> set (flat_inner ?ps). e_src e = p_parent p \<and> e_dst e = p_parent p" "vars_in (set (state_vars ?sts (e_src e))) {} (e_guard e)"
      "vars_in (set (state_vars ?sts (e_src e))) (set (state_vars ?sts (e_src e))) (e_post e)" by (rule v; assumption)+
    have "e_dst e = e_src e" using V(1) by auto
    thus ?thesis using ps V(2,3) R sv unfolding edge_in_scope_def scoped_vars reads_own_def by simp
  qed
  note M' = M[unfolded ir_renderable_def]
  have "ir_in_scope N" using M' old new sv unfolding in_scope_iff N by auto
  moreover have "is_diagram_name (p_id_param p)" if "(i, p) \<in> set (flat_inner ?ps)" for i p using same[OF that] B by fastforce
  hence "ir_named N" using M' promote_named[OF core] unfolding ir_named_def N st by auto
  moreover have "ir_shapes N \<subseteq> A" by (rule promote_all_shapes[OF ok]) (use M' locals(2) in \<open>simp_all add: ir_locals_renderable_def\<close>)
  ultimately show ?thesis unfolding ir_renderable_def by blast
qed

end

section \<open>演算の結果の書き出し\<close>

context ist_render begin

(* 並行合成の結果の各 IST を render した内部表現の遷移系は、2つの内部表現の並行合成 Q の遷移系と強双模倣である。 *)
corollary parallel_render_correct:
  assumes ok: "parallel S L R = Ok Q" and scoped: "ir_scoped L" "ir_scoped R" and d: "distinct (map fst (ir_states L))" "distinct (map fst (ir_states R))"
    and read: "ir_renderable parsed L" "ir_renderable parsed R"
  shows "lts_bisimilar (lang.denotes_init (render_ir render Q)) (lang.denotes_step (render_ir render Q)) (lang.denotes_term (render_ir render Q))
                       (denotes_init Q) (denotes_step Q) (denotes_term Q)"
  by (rule render_correct[OF parallel_distinct[OF ok d] parallel_capture_free[OF ok scoped] parallel_renderable[OF ok scoped d read]])

end

(* Promotion の結果 N の遷移系と、N の各 IST を render した内部表現の遷移系は、強双模倣である。 *)
corollary (in ist_render) promote_all_render_correct:
  assumes ok: "promote_all M = Ok N" and d: "distinct (map fst (ir_states M))" and own: "ir_capture_free M" and locals: "ir_locals_scoped M"
    and read: "ir_renderable parsed M" "ir_locals_renderable parsed M"
  shows "lts_bisimilar (lang.denotes_init (render_ir render N)) (lang.denotes_step (render_ir render N)) (lang.denotes_term (render_ir render N))
                       (denotes_init N) (denotes_step N) (denotes_term N)"
  by (rule render_correct[OF promote_all_distinct[OF ok d] promote_all_capture_free[OF ok d own locals] promote_all_legible[OF ok read(1) locals read(2)]])

end
