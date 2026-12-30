(* 言語グルーが書き出した内部表現の意味：主張2（演算の正しさ、IR_Ops_Proofs）と主張1（生成したモデルの正しさ、Model_Of_IR_Proofs）をつなぐ。

   演算の正しさは、IST を式の位置にもつ内部表現の遷移系について述べ、IST の意味関数 denotes で式を解釈する。
   生成したモデルの正しさは、言語の式をもつ内部表現の遷移系について述べ、言語の式の意味関数（text_ で始まる引数）で式を解釈する。
   この理論は、式が parse の返す部品の並びからなり、読める変数だけを読み（ir_renderable）、名前の捕獲がない（ir_capture_free）内部表現について、2つの遷移系が強双模倣であることを、言語グルーの条件（Glue_Spec の glue_meaning）から証明する。 *)
theory Glue_Proofs imports IR_Ops_Proofs begin

section \<open>書き出した内部表現\<close>

definition render_edge :: "(ist \<Rightarrow> 'exp) \<Rightarrow> edge \<Rightarrow> 'exp edge_t" where
  "render_edge f e = \<lparr>e_name = e_name e, e_src = e_src e, e_dst = e_dst e, e_pattern = map_event_pattern_t f (e_pattern e),
     e_guard = f (e_guard e), e_post = f (e_post e), e_reads = e_reads e, e_writes = e_writes e\<rparr>"

(* 合成し終わった内部表現 M の各 IST を、関数 f で言語の式にしたもの。合成し終わった内部表現は、promote をもたない。 *)
definition render_ir :: "(ist \<Rightarrow> 'exp) \<Rightarrow> ir \<Rightarrow> 'exp ir_t" where
  "render_ir f M = \<lparr>ir_states = ir_states M, ir_channels = ir_channels M,
     ir_start = \<lparr>s_name = s_name (ir_start M), s_dst = s_dst (ir_start M), s_post = f (s_post (ir_start M))\<rparr>,
     ir_edges = map (render_edge f) (ir_edges M), ir_ends = ir_ends M, ir_promotes = [], ir_syncs = ir_syncs M\<rparr>"

lemma render_plain: "fieldless_names_of (map_event_pattern_t f p) = fieldless_names_of p"
proof (induction p)
  case (Tau o') thus ?case by (cases o') simp_all
qed simp_all

section \<open>名前の捕獲がない内部表現\<close>

(* 辺の式：ガード、事後条件、イベントパターンのリテラルか送る式。 *)
definition edge_exprs :: "edge \<Rightarrow> ist list" where
  "edge_exprs e = e_guard e # e_post e # (case pattern_field (inner_pattern (e_pattern e)) of Some v \<Rightarrow> [v] | None \<Rightarrow> [])"

lemma capture_free_mono: "capture_free xs vs g \<Longrightarrow> set ws \<subseteq> set vs \<Longrightarrow> capture_free xs ws g"
  unfolding capture_free_def by fastforce

definition edge_capture_free :: "(state_id \<times> state) list \<Rightarrow> edge \<Rightarrow> bool" where
  "edge_capture_free sts e \<longleftrightarrow> (\<forall>g \<in> set (edge_exprs e). capture_free (recv_vars_of (e_pattern e)) (edge_state_vars sts e) g)"

(* 内部表現のどの式にも、名前の捕獲がない。 *)
definition ir_capture_free :: "ir \<Rightarrow> bool" where
  "ir_capture_free M \<longleftrightarrow> capture_free [] (state_vars (ir_states M) (s_dst (ir_start M))) (s_post (ir_start M)) \<and>
     (\<forall>e \<in> set (ir_edges M). edge_capture_free (ir_states M) e)"

(* 内部表現の辺と開始の辺の式の、Opaque の部品の並びの集合。 *)
definition edge_shapes :: "edge \<Rightarrow> part list set" where "edge_shapes e = (\<Union>g \<in> set (edge_exprs e). opaque_shapes g)"
definition ir_shapes :: "ir \<Rightarrow> part list set" where
  "ir_shapes M = opaque_shapes (s_post (ir_start M)) \<union> (\<Union>e \<in> set (ir_edges M). edge_shapes e)"

lemma edge_shapes_iff:
  "edge_shapes e \<subseteq> A \<longleftrightarrow> opaque_shapes (e_guard e) \<subseteq> A \<and> opaque_shapes (e_post e) \<subseteq> A \<and> (\<forall>v. pattern_field (inner_pattern (e_pattern e)) = Some v \<longrightarrow> opaque_shapes v \<subseteq> A)"
  unfolding edge_shapes_def edge_exprs_def by (cases "pattern_field (inner_pattern (e_pattern e))") auto

lemma ir_shapes_iff: "ir_shapes M \<subseteq> A \<longleftrightarrow> opaque_shapes (s_post (ir_start M)) \<subseteq> A \<and> (\<forall>e \<in> set (ir_edges M). edge_shapes e \<subseteq> A)"
  unfolding ir_shapes_def by blast

(* 内部表現 M の状態変数と受信変数の名前は、どれも図の名前である。 *)
definition ir_named :: "ir \<Rightarrow> bool" where
  "ir_named M \<longleftrightarrow> (\<forall>(q, st) \<in> set (ir_states M). \<forall>v \<in> fst ` set (st_vars st). is_diagram_name v) \<and>
     (\<forall>e \<in> set (ir_edges M). \<forall>x \<in> set (recv_vars_of (e_pattern e)). is_diagram_name x)"

(* 内部表現 M の式は、その場所で読める変数だけを読む（IR_ja.md の「文字列が指しうる名前」）。
   両端の状態が M にない辺は、遷移を起こさないので、条件を課さない。 *)
definition ir_in_scope :: "ir \<Rightarrow> bool" where
  "ir_in_scope M \<longleftrightarrow> (let ids = fst ` set (ir_states M); env_of = state_vars (ir_states M) in
     (s_dst (ir_start M) \<in> ids \<longrightarrow> scoped [] [] (env_of (s_dst (ir_start M))) (s_post (ir_start M))) \<and>
     (\<forall>e \<in> set (ir_edges M). e_src e \<in> ids \<longrightarrow> pattern_scoped (env_of (e_src e)) (e_pattern e) \<and>
        (e_dst e \<in> ids \<longrightarrow> scoped (recv_vars_of (e_pattern e)) (env_of (e_src e)) [] (e_guard e) \<and>
           scoped (recv_vars_of (e_pattern e)) (env_of (e_src e)) (env_of (e_dst e)) (e_post e))))"

(* 内部表現 M の式は、parse が返す部品の並び A だけからなり、読める変数だけを読む。 *)
definition ir_renderable :: "part list set \<Rightarrow> ir \<Rightarrow> bool" where
  "ir_renderable A M \<longleftrightarrow> ir_shapes M \<subseteq> A \<and> ir_named M \<and> ir_in_scope M"

lemmas renderable_defs = ir_renderable_def ir_shapes_def edge_shapes_def edge_exprs_def ir_named_def is_diagram_name_def is_name_char_def ir_in_scope_def Let_def
  state_vars_def pattern_scoped_def scoped_def

lemma recv_value_of: "recv_vars_of p = x # xs \<Longrightarrow> pattern_field (inner_pattern p) = Some (RecvVar x)"
  by (induction p rule: recv_vars_of.induct) auto

context ist_builtin begin

(* 検査 unavoidable_capture に通り、捕獲を避けた辺は、名前の捕獲がない。 *)
theorem avoid_edge_capture_free:
  assumes c: "\<not> unavoidable_capture (edge_state_vars sts e) (names_in_edge e)"
    and scoped: "\<And>n c. (NRecv, n, c) \<in> set (names_in_edge e) \<Longrightarrow> n \<in> set (recv_vars_of (e_pattern e))"
  shows "edge_capture_free sts (avoid_recv_var_capture sts e)"
proof -
  let ?a = "avoid_recv_var_capture sts e"
  have env_of: "edge_state_vars sts ?a = edge_state_vars sts e" unfolding edge_state_vars_def avoid_recv_var_capture_def by (simp add: Let_def split: list.splits)
  have gp: "capture_free (recv_vars_of (e_pattern ?a)) (edge_state_vars sts e) g" if "g = e_guard ?a \<or> g = e_post ?a" for g
    by (rule avoid_capture_free[OF c scoped that])
  have "capture_free (recv_vars_of (e_pattern ?a)) (edge_state_vars sts e) v" if v: "pattern_field (inner_pattern (e_pattern ?a)) = Some v" for v
  proof (cases "recv_vars_of (e_pattern ?a)")
    case (Cons x xs)
    have "v = RecvVar x" using v recv_value_of[OF Cons] by simp
    thus ?thesis using gp[of "e_guard ?a"] recv_single[OF Cons] unfolding capture_free_def Cons by auto
  next
    case Nil
    have r: "recv_vars_of (e_pattern e) = []"
    proof (rule ccontr)
      assume "recv_vars_of (e_pattern e) \<noteq> []"
      moreover have "recv_vars_of (map_pattern f h q) = map h (recv_vars_of q)" for f h and q :: event_pattern
        by (induction q rule: recv_vars_of.induct) simp_all
      ultimately show False using Nil unfolding avoid_recv_var_capture_def by (auto simp: Let_def split: list.splits if_splits)
    qed
    have a: "?a = e" unfolding avoid_recv_var_capture_def r by simp
    have n: "set (names_in_ist v) \<subseteq> set (names_in_edge e)" using v unfolding a names_in_edge_def by auto
    have vs: "set (edge_state_vars sts e) \<inter> set builtin_names = {}"
      and nc: "(k, n, c) \<in> set (names_in_edge e) \<Longrightarrow> (c \<longrightarrow> k = NRecv) \<and> (k = NConst \<longrightarrow> n \<notin> set (edge_state_vars sts e))" for k n c
      using c unfolding unavoidable_capture_def list_ex_iff by blast+
    show ?thesis unfolding capture_free_def a r using vs nc n scoped[unfolded r] by fastforce
  qed
  thus ?thesis unfolding edge_capture_free_def edge_exprs_def env_of using gp by (auto split: option.splits)
qed

end

section \<open>受信変数の有効範囲\<close>

(* 式が読む受信変数の名前。 *)
definition recv_names :: "ist \<Rightarrow> string set" where "recv_names e = {n. \<exists>c. (NRecv, n, c) \<in> set (names_in_ist e)}"

(* 辺の式は、その辺のイベントパターンの受信変数だけを読む（IR_ja.md の「文字列が指しうる名前」）。 *)
definition edge_scoped :: "edge \<Rightarrow> bool" where
  "edge_scoped e \<longleftrightarrow> (\<forall>g \<in> set (edge_exprs e). recv_names g \<subseteq> set (recv_vars_of (e_pattern e)))"

(* 内部表現のどの辺もそうであり、開始の辺の事後条件は受信変数を読まない。 *)
definition ir_scoped :: "ir \<Rightarrow> bool" where
  "ir_scoped M \<longleftrightarrow> recv_names (s_post (ir_start M)) = {} \<and> (\<forall>e \<in> set (ir_edges M). edge_scoped e)"

lemma names_in_edge_exprs: "set (names_in_edge e) = (\<Union>g \<in> set (edge_exprs e). set (names_in_ist g))"
  unfolding names_in_edge_def edge_exprs_def by (auto split: option.splits)

lemma scoped_names: "edge_scoped e \<Longrightarrow> (NRecv, n, c) \<in> set (names_in_edge e) \<Longrightarrow> n \<in> set (recv_vars_of (e_pattern e))"
  unfolding edge_scoped_def names_in_edge_exprs recv_names_def by blast

(* 識別子を f で置き換えた式が読む受信変数は、もとの式の識別子を置き換えた式のどれかが読む。 *)
lemma names_map_ident:
  "(NRecv, n, c) \<in> set (names_in_ist (map_ident f e)) \<Longrightarrow>
     (\<exists>m d. (NRecv, m, d) \<in> set (names_in_ist e) \<and> n \<in> recv_names (f (RecvVar m))) \<or>
     (\<exists>m d. (NPre, m, d) \<in> set (names_in_ist e) \<and> n \<in> recv_names (f (PreVar m))) \<or> (\<exists>m d. (NPost, m, d) \<in> set (names_in_ist e) \<and> n \<in> recv_names (f (PostVar m)))"
  "(NRecv, n, c) \<in> set (names_in_part B (map_ident_part f p)) \<Longrightarrow>
     (\<exists>m d. (NRecv, m, d) \<in> set (names_in_part B' p) \<and> n \<in> recv_names (f (RecvVar m))) \<or>
     (\<exists>m d. (NPre, m, d) \<in> set (names_in_part B' p) \<and> n \<in> recv_names (f (PreVar m))) \<or> (\<exists>m d. (NPost, m, d) \<in> set (names_in_part B' p) \<and> n \<in> recv_names (f (PostVar m)))"
proof (induction e and p arbitrary: c and c B B')
  case (Sub e)
  then obtain d where "(NRecv, n, d) \<in> set (names_in_ist (map_ident f e))" by auto
  from Sub.IH[OF this] show ?case by (simp add: image_iff case_prod_beta) (metis fst_conv snd_conv)
next
  case (Opaque ps)
  then obtain p B where p: "p \<in> set ps" "(NRecv, n, c) \<in> set (names_in_part B (map_ident_part f p))" by auto
  from Opaque.IH[OF p, of "concat (map (\<lambda>p. case p of BoundText t n \<Rightarrow> [n] | _ \<Rightarrow> []) ps)"] p(1) show ?case by auto blast+
qed (auto simp: recv_names_def, blast+)

lemma recv_add_suffix: "recv_names (add_suffix x e) \<subseteq> (\<lambda>n. n @ x) ` recv_names e"
  unfolding add_suffix_def by (rule subsetI, unfold recv_names_def mem_Collect_eq, elim exE, drule names_map_ident(1)) (auto simp: recv_names_def)

lemma recv_substs: "recv_names (subst_recv_vars \<sigma> e) \<subseteq> (recv_names e - fst ` set \<sigma>) \<union> (\<Union>t \<in> snd ` set \<sigma>. recv_names t)"
proof
  fix n assume "n \<in> recv_names (subst_recv_vars \<sigma> e)"
  then obtain c where "(NRecv, n, c) \<in> set (names_in_ist (subst_recv_vars \<sigma> e))" unfolding recv_names_def by blast
  from names_map_ident(1)[OF this[unfolded subst_recv_vars_def]] obtain m d where m: "(NRecv, m, d) \<in> set (names_in_ist e)"
      "n \<in> recv_names (case map_of \<sigma> m of Some t \<Rightarrow> t | None \<Rightarrow> RecvVar m)"
    by (auto simp: recv_names_def)
  show "n \<in> (recv_names e - fst ` set \<sigma>) \<union> (\<Union>t \<in> snd ` set \<sigma>. recv_names t)"
  proof (cases "map_of \<sigma> m")
    case None
    have "n = m" using m(2) unfolding None by (simp add: recv_names_def)
    moreover have "m \<notin> fst ` set \<sigma>" using None by (simp add: map_of_eq_None_iff)
    ultimately    show ?thesis using m(1) unfolding recv_names_def by blast
  next
    case (Some t)
    hence "t \<in> snd ` set \<sigma>" using map_of_SomeD[OF Some] by force
    thus ?thesis using m(2) unfolding Some by auto
  qed
qed

lemma recv_names_simps:
  "recv_names (Conjoin gs) = (\<Union>g \<in> set gs. recv_names g)" "recv_names (Conj gs) = (\<Union>g \<in> set gs. recv_names g)"
  "recv_names (RenameVars q vs) = recv_names q" "recv_names (Equal a b) = recv_names a \<union> recv_names b"
  "recv_names (KeepVars v a b) = recv_names a \<union> recv_names b" "recv_names (RecvVar n) = {n}" "recv_names (PreVar n) = {}" "recv_names (PostVar n) = {}"
  unfolding recv_names_def by auto

lemma recv_side: "recv_names (parallel_operand_post x vs q) \<subseteq> (\<lambda>n. n @ x) ` recv_names q" unfolding parallel_operand_post_def recv_names_simps by (rule recv_add_suffix)

lemma recv_keep: "recv_names (keep_var v) = {}" unfolding keep_var_def by (simp add: recv_names_simps)

lemma recv_add_suffix_pattern: "recv_vars_of (add_suffix_to_pattern x p) = map (\<lambda>n. n @ x) (recv_vars_of p)"
  unfolding add_suffix_to_pattern_def by (induction p rule: recv_vars_of.induct) simp_all

lemma value_add_suffix_pattern: "pattern_field (inner_pattern (add_suffix_to_pattern x p)) = map_option (add_suffix x) (pattern_field (inner_pattern p))"
  unfolding add_suffix_to_pattern_def by (induction p rule: recv_vars_of.induct) (simp_all add: add_suffix_def)

lemma scoped_exprs:
  "edge_scoped e \<longleftrightarrow> recv_names (e_guard e) \<subseteq> set (recv_vars_of (e_pattern e)) \<and> recv_names (e_post e) \<subseteq> set (recv_vars_of (e_pattern e)) \<and>
     (\<forall>v. pattern_field (inner_pattern (e_pattern e)) = Some v \<longrightarrow> recv_names v \<subseteq> set (recv_vars_of (e_pattern e)))"
  unfolding edge_scoped_def edge_exprs_def by (cases "pattern_field (inner_pattern (e_pattern e))") auto

lemma left_scoped: "edge_scoped a \<Longrightarrow> edge_scoped (parallel_left_edge sl a w)"
  unfolding scoped_exprs parallel_left_edge_def edge_t.simps recv_add_suffix_pattern value_add_suffix_pattern
  using recv_add_suffix[of "''_1''"] recv_side[of "''_1''"] by (auto simp: recv_names_simps recv_keep) blast+

lemma right_scoped: "edge_scoped b \<Longrightarrow> edge_scoped (parallel_right_edge sr w b)"
  unfolding scoped_exprs parallel_right_edge_def edge_t.simps recv_add_suffix_pattern value_add_suffix_pattern
  using recv_add_suffix[of "''_2''"] recv_side[of "''_2''"] by (auto simp: recv_names_simps recv_keep) blast+

lemma map_pattern_of_tau: "map_pattern ex bd (event_pattern_t.Tau o') = event_pattern_t.Tau (map_option (map_pattern ex bd) o')"
  by (cases o') simp_all

lemma recv_add_suffix_empty: "recv_names v = {} \<Longrightarrow> recv_names (add_suffix x v) = {}" using recv_add_suffix[of x v] by simp

(* 単一化したイベントパターン ev は、2つのイベントパターンの受信変数のうち置き換えないものを受信し、置き換える式と加えるガードは、ev の受信変数だけを読む。 *)
lemma unify_scoped:
  assumes "unify_patterns (add_suffix_to_pattern ''_1'' p) (add_suffix_to_pattern ''_2'' q) = Some (ev, extra, \<sigma>, \<tau>)"
    and "\<forall>v. pattern_field (inner_pattern p) = Some v \<longrightarrow> recv_names v \<subseteq> set (recv_vars_of p)"
    and "\<forall>v. pattern_field (inner_pattern q) = Some v \<longrightarrow> recv_names v \<subseteq> set (recv_vars_of q)"
  shows "(\<lambda>n. n @ ''_1'') ` set (recv_vars_of p) \<subseteq> fst ` set \<sigma> \<union> set (recv_vars_of ev)"
    "(\<lambda>n. n @ ''_2'') ` set (recv_vars_of q) \<subseteq> fst ` set \<tau> \<union> set (recv_vars_of ev)"
    "t \<in> snd ` set \<sigma> \<union> snd ` set \<tau> \<union> set extra \<Longrightarrow> recv_names t \<subseteq> set (recv_vars_of ev)"
    "pattern_field (inner_pattern ev) = Some v \<Longrightarrow> recv_names v \<subseteq> set (recv_vars_of ev)"
  using assms by (cases p; cases q; auto simp: add_suffix_to_pattern_def map_pattern_of_tau recv_names_simps recv_add_suffix_empty split: if_splits)+

lemma recv_substs_in:
  assumes "recv_names g \<subseteq> (\<lambda>n. n @ x) ` A" "(\<lambda>n. n @ x) ` A \<subseteq> fst ` set \<sigma> \<union> V" "\<And>t. t \<in> snd ` set \<sigma> \<Longrightarrow> recv_names t \<subseteq> V"
  shows "recv_names (subst_recv_vars \<sigma> g) \<subseteq> V"
proof -
  have "recv_names g - fst ` set \<sigma> \<subseteq> V" using subset_trans[OF assms(1,2)] by (simp add: Diff_subset_conv)
  moreover have "(\<Union>t \<in> snd ` set \<sigma>. recv_names t) \<subseteq> V" by (rule UN_least) (rule assms(3))
  ultimately show ?thesis by (intro subset_trans[OF recv_substs] Un_least)
qed

lemma sync_scoped:
  assumes a: "edge_scoped a" and b: "edge_scoped b" and e: "parallel_sync_edge sl sr a b = Some e"
  shows "edge_scoped e"
proof -
  obtain ev extra \<sigma> \<tau> where u: "unify_patterns (add_suffix_to_pattern ''_1'' (e_pattern a)) (add_suffix_to_pattern ''_2'' (e_pattern b)) = Some (ev, extra, \<sigma>, \<tau>)"
    using e unfolding parallel_sync_edge_def by (cases "unify_patterns (add_suffix_to_pattern ''_1'' (e_pattern a)) (add_suffix_to_pattern ''_2'' (e_pattern b))") auto
  note E = e[unfolded parallel_sync_edge_def u option.case prod.case option.inject, symmetric]
  have p: "e_pattern e = ev" and g: "e_guard e = Conj ([subst_recv_vars \<sigma> (add_suffix ''_1'' (e_guard a)), subst_recv_vars \<tau> (add_suffix ''_2'' (e_guard b))] @ extra)"
    and q: "e_post e = Conjoin [subst_recv_vars \<sigma> (parallel_operand_post ''_1'' (state_vars sl (e_dst a)) (e_post a)), subst_recv_vars \<tau> (parallel_operand_post ''_2'' (state_vars sr (e_dst b)) (e_post b))]"
    unfolding E by (simp_all only: edge_t.select_convs)
  note A = a[unfolded scoped_exprs] and B = b[unfolded scoped_exprs]
  note U = unify_scoped[OF u A[THEN conjunct2, THEN conjunct2] B[THEN conjunct2, THEN conjunct2]]
  let ?V = "set (recv_vars_of ev)"
  have l: "recv_names (subst_recv_vars \<sigma> h) \<subseteq> ?V" if "recv_names h \<subseteq> (\<lambda>n. n @ ''_1'') ` set (recv_vars_of (e_pattern a))" for h
    by (rule recv_substs_in[OF that U(1)]) (rule U(3), simp)
  have r: "recv_names (subst_recv_vars \<tau> h) \<subseteq> ?V" if "recv_names h \<subseteq> (\<lambda>n. n @ ''_2'') ` set (recv_vars_of (e_pattern b))" for h
    by (rule recv_substs_in[OF that U(2)]) (rule U(3), simp)
  have "recv_names (subst_recv_vars \<sigma> (add_suffix ''_1'' (e_guard a))) \<subseteq> ?V" "recv_names (subst_recv_vars \<sigma> (parallel_operand_post ''_1'' vs (e_post a))) \<subseteq> ?V" for vs
    by (rule l, rule order_trans[OF recv_add_suffix image_mono], rule A[THEN conjunct1]) (rule l, rule order_trans[OF recv_side image_mono], rule A[THEN conjunct2, THEN conjunct1])
  moreover have "recv_names (subst_recv_vars \<tau> (add_suffix ''_2'' (e_guard b))) \<subseteq> ?V" "recv_names (subst_recv_vars \<tau> (parallel_operand_post ''_2'' vs (e_post b))) \<subseteq> ?V" for vs
    by (rule r, rule order_trans[OF recv_add_suffix image_mono], rule B[THEN conjunct1]) (rule r, rule order_trans[OF recv_side image_mono], rule B[THEN conjunct2, THEN conjunct1])
  moreover have "recv_names t \<subseteq> ?V" if "t \<in> set extra" for t by (rule U(3)) (simp add: that)
  ultimately have "recv_names (e_guard e) \<subseteq> ?V \<and> recv_names (e_post e) \<subseteq> ?V"
    unfolding g q recv_names_simps by (simp add: UN_subset_iff)
  thus ?thesis unfolding scoped_exprs p using U(4) by blast
qed

lemma parallel_unsafe_scoped:
  assumes L: "ir_scoped L" and R: "ir_scoped R" shows "ir_scoped (parallel_unsafe S L R)"
proof -
  have "edge_scoped e" if "e \<in> set (ir_edges (parallel_unsafe S L R))" for e
    using that L R unfolding parallel_unsafe_def ir_scoped_def by (auto intro: left_scoped right_scoped sync_scoped split: option.splits if_splits)
  moreover have "recv_names (s_post (ir_start (parallel_unsafe S L R))) = {}"
    using L R recv_side[of "''_1''"] recv_side[of "''_2''"] unfolding parallel_unsafe_def ir_scoped_def by (auto simp: recv_names_simps) blast+
  ultimately show ?thesis unfolding ir_scoped_def by blast
qed

context ist_builtin begin

(* 並行合成の結果は、名前の捕獲がない。 *)
theorem parallel_capture_free:
  assumes ok: "parallel S L R = Ok Q" and L: "ir_scoped L" and R: "ir_scoped R"
  shows "ir_capture_free Q"
proof -
  let ?P = "parallel_unsafe S L R"
  have err: "((if c then Err m else x) = Ok y) = (\<not> c \<and> x = Ok y)" for c m x and y :: ir by simp
  note K = ok[unfolded parallel_def Let_def err de_Morgan_disj result.inject]
  have Q: "Q = ?P\<lparr>ir_edges := map (avoid_recv_var_capture (ir_states ?P)) (ir_edges ?P)\<rparr>" using K by (elim conjE) (rule sym)
  have s: "\<not> unavoidable_capture (state_vars (ir_states ?P) (s_dst (ir_start ?P))) (names_in_ist (s_post (ir_start ?P)))" using K by (elim conjE)
  have le: "\<not> list_ex (\<lambda>e. unavoidable_capture (edge_state_vars (ir_states ?P) e) (names_in_edge e)) (ir_edges ?P)" using K by (elim conjE)
  have P: "recv_names (s_post (ir_start ?P)) = {}" "\<And>e. e \<in> set (ir_edges ?P) \<Longrightarrow> edge_scoped e"
    using parallel_unsafe_scoped[OF L R, of S] unfolding ir_scoped_def by simp_all
  have start: "capture_free [] vs x" if "\<not> unavoidable_capture vs (names_in_ist x)" "recv_names x = {}" for vs x
    using that unfolding unavoidable_capture_def list_ex_iff capture_free_def recv_names_def by auto
  have "capture_free [] (state_vars (ir_states ?P) (s_dst (ir_start ?P))) (s_post (ir_start ?P))" by (rule start[OF s P(1)])
  moreover have "edge_capture_free (ir_states ?P) (avoid_recv_var_capture (ir_states ?P) i)" if i: "i \<in> set (ir_edges ?P)" for i
  proof (rule avoid_edge_capture_free)
    show "\<not> unavoidable_capture (edge_state_vars (ir_states ?P) i) (names_in_edge i)" using le i unfolding list_ex_iff by blast
  qed (rule scoped_names[OF P(2)[OF i]])
  ultimately show ?thesis unfolding ir_capture_free_def Q by simp
qed

end

(* 並行合成の結果の状態 ID は互いに異なる。 *)
lemma parallel_distinct:
  assumes ok: "parallel S L R = Ok Q" and d: "distinct (map fst (ir_states L))" "distinct (map fst (ir_states R))"
  shows "distinct (map fst (ir_states Q))"
proof -
  have "ir_states Q = ir_states (parallel_unsafe S L R)" using ok unfolding parallel_def Let_def by (auto split: if_splits)
  hence "map fst (ir_states Q) = map (\<lambda>(a, b). parallel_state_id a b) (List.product (map fst (ir_states L)) (map fst (ir_states R)))"
    by (simp add: parallel_unsafe_def product_concat_map map_concat comp_def)
  moreover have "inj_on (\<lambda>(a, b). parallel_state_id a b) A" for A by (rule inj_onI) (auto simp: pair_id_inj)
  ultimately show ?thesis using d by (simp add: distinct_map distinct_product)
qed

(* 隠蔽と改名は、式を変えないので、名前の捕獲がない内部表現から、名前の捕獲がない内部表現を作る。 *)
lemma same_exprs_free:
  assumes "ir_states N = ir_states M" "ir_start N = ir_start M" "ir_edges N = map (\<lambda>e. e\<lparr>e_pattern := f (e_pattern e)\<rparr>) (ir_edges M)"
    and "\<And>p. recv_vars_of (f p) = recv_vars_of p" "\<And>p. pattern_field (inner_pattern (f p)) = pattern_field (inner_pattern p)"
  shows "ir_capture_free N \<longleftrightarrow> ir_capture_free M"
  unfolding ir_capture_free_def edge_capture_free_def edge_exprs_def edge_state_vars_def assms(1-3) by (simp add: assms(4,5))

lemma hide_capture_free: "hide H M = Ok N \<Longrightarrow> ir_capture_free N \<longleftrightarrow> ir_capture_free M"
  by (rule same_exprs_free[where f = "hide_pattern H"]) (auto simp: hide_def hide_pattern_def split: if_splits option.splits)

lemma rename_pattern_same:
  "recv_vars_of (rename_pattern R p) = recv_vars_of p \<and> pattern_field (inner_pattern (rename_pattern R p)) = pattern_field (inner_pattern p)"
  by (induction p rule: recv_vars_of.induct) simp_all

lemma rename_capture_free: "rename R M = Ok N \<Longrightarrow> ir_capture_free N \<longleftrightarrow> ir_capture_free M"
  by (rule same_exprs_free[where f = "rename_pattern R"]) (auto simp: rename_def Let_def rename_pattern_same split: if_splits)

section \<open>書き出した内部表現の遷移系\<close>

(* emit がモデルに書く式の意味関数（text_ で始まる引数）と、それが意味を保つ IST の意味関数。
   text_literal・text_send・text_leaf・text_tree は、Model_Of_IR_Spec の denotes_literal・denotes_send・denotes_leaf・tree_of に渡すものである。 *)
locale ist_render = ist_builtin denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post
    denotes is_true pair state_value member_value lookup +
  glue_meaning denotes is_true denotes_type pair state_value member_value lookup render text_value text_guard text_post parsed +
  lang: ir_meaning denotes_type text_literal text_send text_leaf text_tree text_post
  for denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of denotes_post
    and denotes is_true pair state_value member_value lookup
    and render :: "ist \<Rightarrow> 'exp" and text_value text_guard text_post parsed text_literal text_send text_leaf text_tree +
  assumes text_literal: "text_literal x = text_value x Map.empty Map.empty"
    and text_send: "text_send x r = text_value x Map.empty r"
    and text_guard: "ir_meaning.guard_holds text_leaf text_tree x m r = text_guard x m r"
begin

lemma events_dom: "(b, m) \<in> events_of M p r \<Longrightarrow> dom m = set (recv_vars_of p)"
proof (induction p arbitrary: b)
  case (Tau o') thus ?case by (cases o') (auto simp: ir_model_base.denotes_event_pattern.simps)
qed (auto simp: ir_model_base.denotes_event_pattern.simps split: if_splits)

lemma render_events:
  assumes "\<And>v. pattern_field (inner_pattern p) = Some v \<Longrightarrow> opaque_shapes v \<subseteq> parsed \<and> capture_free (recv_vars_of p) vs v"
    and "pattern_scoped vs p" "\<forall>n \<in> set vs. is_diagram_name n" "dom r = set vs"
  shows "lang.events_of (render_ir render M) (map_event_pattern_t render p) r = events_of M p r"
  using assms
proof (induction p)
  case (Tau o') thus ?case by (cases o') (auto simp: ir_model_base.denotes_event_pattern.simps pattern_scoped_def)
next
  case (Chan c l)
  hence "capture_free [] vs l" by simp
  hence "renderable parsed [] [] [] l" using Chan capture_free_mono[of "[]" vs l "[]"] by (simp add: renderable_def pattern_scoped_def)
  from render_value[OF this, of Map.empty Map.empty] show ?case
    by (simp add: ir_model_base.denotes_event_pattern.simps text_literal literal_value)
next
  case (Send c x)
  hence "renderable parsed [] vs [] x" by (simp add: renderable_def pattern_scoped_def)
  from render_value[OF this, of Map.empty r] Send.prems(4) show ?case
    by (simp add: ir_model_base.denotes_event_pattern.simps text_send send_value)
qed (simp_all add: ir_model_base.denotes_event_pattern.simps render_ir_def)

lemma state_dom:
  assumes "distinct (map fst (ir_states M))" "(q, r) \<in> states_of M"
  shows "dom r = set (state_vars (ir_states M) q)"
proof -
  from assms(2) obtain st where st: "(q, st) \<in> set (ir_states M)" "dom r = fst ` set (st_vars st)" unfolding ir_model_base.StateSpace_def by blast
  have "map_of (ir_states M) q = Some st" by (rule map_of_is_SomeI[OF assms(1) st(1)])
  thus ?thesis unfolding state_vars_def st(2) by simp
qed

lemma state_id: "(q, r) \<in> states_of M \<Longrightarrow> q \<in> fst ` set (ir_states M)"
  unfolding ir_model_base.StateSpace_def by force

lemma named_vars:
  assumes "ir_named M" "n \<in> set (state_vars (ir_states M) q)" shows "is_diagram_name n"
proof -
  from assms(2) obtain st where st: "map_of (ir_states M) q = Some st" "n \<in> fst ` set (st_vars st)"
    unfolding state_vars_def by (cases "map_of (ir_states M) q") simp_all
  from map_of_SomeD[OF st(1)] assms(1) st(2) show ?thesis unfolding ir_named_def by blast
qed

(* 式が parse の返す並びからなり、読める変数だけを読み、名前の捕獲がない内部表現 M の遷移系と、M の各 IST を render した内部表現の遷移系は、強双模倣である。 *)
theorem render_correct:
  assumes d: "distinct (map fst (ir_states M))" and free: "ir_capture_free M" and read: "ir_renderable parsed M"
  shows "lts_bisimilar (lang.denotes_init (render_ir render M)) (lang.denotes_step (render_ir render M)) (lang.denotes_term (render_ir render M))
                       (denotes_init M) (denotes_step M) (denotes_term M)"
proof -
  let ?N = "render_ir render M"
  have S: "lang.states_of ?N = states_of M" unfolding ir_model_base.StateSpace_def render_ir_def by simp
  have post0: "text_post (render (s_post (ir_start M))) Map.empty Map.empty r' = denotes_post (s_post (ir_start M)) Map.empty Map.empty r'"
    if "(s_dst (ir_start M), r') \<in> states_of M" for r'
  proof -
    have "renderable parsed [] [] (state_vars (ir_states M) (s_dst (ir_start M))) (s_post (ir_start M))"
      using free read state_id[OF that] named_vars[of M]
      unfolding renderable_def ir_renderable_def ir_shapes_iff ir_in_scope_def Let_def ir_capture_free_def by simp
    from render_post[OF this, of Map.empty Map.empty r'] show ?thesis using state_dom[OF d that] unfolding post_value by simp
  qed
  have init: "lang.denotes_init ?N t = denotes_init M t" for t
    unfolding lang.denotes_init_def denotes_init_def S using post0 by (cases t) (auto simp: render_ir_def)
  have edge: "(\<exists>m. (b, m) \<in> lang.events_of ?N (e_pattern (render_edge render e)) r \<and> lang.guard_holds (e_guard (render_edge render e)) m r \<and>
        text_post (e_post (render_edge render e)) m r r') \<longleftrightarrow>
      (\<exists>m. (b, m) \<in> events_of M (e_pattern e) r \<and> guard_holds (e_guard e) m r \<and> denotes_post (e_post e) m r r')"
    if e: "e \<in> set (ir_edges M)" and s: "(e_src e, r) \<in> states_of M" "(e_dst e, r') \<in> states_of M" for e b r r'
  proof -
    note r = state_dom[OF d s(1)] state_dom[OF d s(2)]
    let ?xs = "recv_vars_of (e_pattern e)" and ?vs = "state_vars (ir_states M) (e_src e)" and ?ws = "state_vars (ir_states M) (e_dst e)"
    have f: "capture_free ?xs (?vs @ ?ws) g" if "g \<in> set (edge_exprs e)" for g
      using free e that unfolding ir_capture_free_def edge_capture_free_def edge_state_vars_def by blast
    have h: "opaque_shapes g \<subseteq> parsed" if "g \<in> set (edge_exprs e)" for g
      using read e that unfolding ir_renderable_def ir_shapes_iff edge_shapes_def by blast
    have n: "\<forall>n \<in> set (?xs @ ?vs @ ?ws). is_diagram_name n"
    proof -
      have nm: "ir_named M" using read unfolding ir_renderable_def by blast
      hence "\<forall>x \<in> set ?xs. is_diagram_name x" using e unfolding ir_named_def by blast
      thus ?thesis using named_vars[OF nm] unfolding set_append ball_Un by blast
    qed
    have s: "pattern_scoped ?vs (e_pattern e)" "scoped ?xs ?vs [] (e_guard e)" "scoped ?xs ?vs ?ws (e_post e)"
      using bspec[OF read[unfolded ir_renderable_def ir_in_scope_def Let_def, THEN conjunct2, THEN conjunct2, THEN conjunct2] e] state_id[OF s(1)] state_id[OF s(2)] by simp_all
    have ev: "lang.events_of ?N (map_event_pattern_t render (e_pattern e)) r = events_of M (e_pattern e) r"
      by (rule render_events[OF _ s(1) _ r(1)]) (use h f n capture_free_mono[of _ "?vs @ ?ws" _ ?vs] in \<open>auto simp: edge_exprs_def\<close>)
    have "renderable parsed ?xs ?vs [] (e_guard e)"
      unfolding renderable_def using h[of "e_guard e"] f[of "e_guard e"] n s(2) capture_free_mono[of ?xs "?vs @ ?ws" "e_guard e" ?vs] by (simp add: edge_exprs_def ball_Un)
    from render_guard[OF this _ r(1)] have g: "lang.guard_holds (render (e_guard e)) m r = guard_holds (e_guard e) m r" if "dom m = set ?xs" for m
      unfolding text_guard guard_value using that .
    have "renderable parsed ?xs ?vs ?ws (e_post e)"
      unfolding renderable_def using h[of "e_post e"] f[of "e_post e"] n s(3) by (simp add: edge_exprs_def ball_Un)
    from render_post[OF this _ r] have p: "text_post (render (e_post e)) m r r' = denotes_post (e_post e) m r r'" if "dom m = set ?xs" for m
      unfolding post_value using that .
    show ?thesis unfolding render_edge_def edge_t.simps ev using g p events_dom by blast
  qed
  have ends: "e_src (render_edge render e) = e_src e" "e_dst (render_edge render e) = e_dst e" for e by (simp_all add: render_edge_def)
  have step: "lang.denotes_step ?N s b t = denotes_step M s b t" if s: "s \<in> states_of M" for s b t
  proof (cases "t \<in> states_of M")
    case True
    have E: "ir_edges ?N = map (render_edge render) (ir_edges M)" by (simp add: render_ir_def)
    have k: "(e_src e, snd s) \<in> states_of M" "(e_dst e, snd t) \<in> states_of M" if "e_src e = fst s" "e_dst e = fst t" for e
      using s True that by simp_all
    have "(\<exists>m. e_src (render_edge render e) = fst s \<and> e_dst (render_edge render e) = fst t \<and> (b, m) \<in> lang.events_of ?N (e_pattern (render_edge render e)) (snd s) \<and>
          lang.guard_holds (e_guard (render_edge render e)) m (snd s) \<and> text_post (e_post (render_edge render e)) m (snd s) (snd t)) \<longleftrightarrow>
        (\<exists>m. e_src e = fst s \<and> e_dst e = fst t \<and> (b, m) \<in> events_of M (e_pattern e) (snd s) \<and>
          guard_holds (e_guard e) m (snd s) \<and> denotes_post (e_post e) m (snd s) (snd t))" if "e \<in> set (ir_edges M)" for e
    proof (cases "e_src e = fst s \<and> e_dst e = fst t")
      case True with edge[OF that k[of e], of b] show ?thesis by (simp add: ends)
    qed (auto simp: ends)
    thus ?thesis unfolding lang.denotes_step_def denotes_step_def S E set_map bex_simps by (intro conj_cong refl bex_cong) blast+
  qed (simp add: lang.denotes_step_def denotes_step_def S)
  have terms: "lang.denotes_term ?N t = denotes_term M t" for t unfolding lang.denotes_term_def denotes_term_def by (simp add: render_ir_def)
  have target: "t \<in> states_of M" if "denotes_step M s b t" for s b t using that unfolding denotes_step_def by simp
  let ?R = "\<lambda>s t. s = t \<and> s \<in> states_of M"
  have "lts_bisim ?R (lang.denotes_step ?N) (lang.denotes_term ?N) (denotes_step M) (denotes_term M)"
    by (rule bisimI) (auto simp: step terms dest: target)
  moreover have "t \<in> states_of M" if "denotes_init M t" for t using that unfolding denotes_init_def by simp
  ultimately show ?thesis unfolding lts_bisimilar_def init by (intro exI[of _ ?R]) blast
qed

lemma render_typed:
  assumes d: "distinct (map fst (ir_states M))" and free: "ir_capture_free M" and read: "ir_renderable parsed M" and ty: "ir_typed M"
  shows "lang.ir_typed (render_ir render M)"
proof -
  let ?N = "render_ir render M"
  have S: "lang.states_of ?N = states_of M" unfolding ir_model_base.StateSpace_def render_ir_def by simp
  have E: "ir_model_base.Events ?N denotes_type = ir_model_base.Events M denotes_type"
    unfolding ir_model_base.Events_def by (simp add: render_ir_def render_edge_def render_plain)
  have "lang.events_of ?N (e_pattern (render_edge render i)) r = events_of M (e_pattern i) r"
    if i: "i \<in> set (ir_edges M)" and s: "(e_src i, r) \<in> states_of M" for i r
  proof -
    let ?vs = "state_vars (ir_states M) (e_src i)"
    have "opaque_shapes v \<subseteq> parsed \<and> capture_free (recv_vars_of (e_pattern i)) ?vs v" if v: "pattern_field (inner_pattern (e_pattern i)) = Some v" for v
    proof -
      have "v \<in> set (edge_exprs i)" using v unfolding edge_exprs_def by simp
      hence "opaque_shapes v \<subseteq> parsed" "capture_free (recv_vars_of (e_pattern i)) (?vs @ state_vars (ir_states M) (e_dst i)) v"
        using free read i unfolding ir_renderable_def ir_shapes_iff edge_shapes_def ir_capture_free_def edge_capture_free_def edge_state_vars_def by blast+
      thus ?thesis by (auto intro: capture_free_mono)
    qed
    moreover have "pattern_scoped ?vs (e_pattern i)" using read i state_id[OF s] unfolding ir_renderable_def ir_in_scope_def Let_def by blast
    moreover have "\<forall>n \<in> set ?vs. is_diagram_name n" using read named_vars unfolding ir_renderable_def by blast
    ultimately show ?thesis unfolding render_edge_def edge_t.simps using state_dom[OF d s] by (rule render_events)
  qed
  thus ?thesis using ty unfolding lang.ir_typed_def ir_typed_def S E by (simp add: render_ir_def) (metis edge_t.select_convs(2) render_edge_def)
qed

(* M の各 IST を render した内部表現から生成したモデルの遷移系は、M の遷移系と強双模倣である。 *)
theorem emit_correct:
  assumes A: "model_infinite_steps_of_ir (render_ir render M) denotes_type text_literal text_send text_leaf text_tree nt sv ev eo si es se en ie text_post ii gi ti"
    and d: "distinct (map fst (ir_states M))" and free: "ir_capture_free M" and read: "ir_renderable parsed M" and ty: "ir_typed M"
  shows "lts_bisimilar ii (lts_relabel (map_event ev) (step_of si es ie gi ti)) (model_infinite_steps.terminates si es gi)
                       (denotes_init M) (denotes_step M) (denotes_term M)"
  by (rule bisimilar_trans[OF model_infinite_steps_of_ir.ir_bisimilar[OF A render_typed[OF d free read ty]] render_correct[OF d free read]])

end

end
