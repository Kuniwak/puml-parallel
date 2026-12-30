(* 演算の結果の内部表現が、次の演算の対象になれること。

   演算の正しさの定理（IR_Ops_Proofs）と書き出しの正しさの定理（Glue_Proofs）は、演算の対象の内部表現について条件を仮定する。
   この理論は、ir_renderable（Glue_Operand_Proofs が扱う）のほかの条件をまとめた述語 operand を定義し、並行合成・隠蔽・改名の結果が operand を満たすことを証明する。
   したがって、もとの図が operand を満たせば、これらの演算をどの順に何回適用しても、それぞれの定理を使える。
   例：並行合成の結合則は、内部表現の上でも成り立つ（parallel_assoc）。 *)
theory IR_Operand_Proofs imports Glue_Proofs begin

section \<open>演算の対象の条件\<close>

lemma recv_vars_single: "recv_vars_of p = x # xs \<Longrightarrow> xs = []"
  by (induction p rule: recv_vars_of.induct) simp_all

context ist_builtin begin

(* 演算の対象の内部表現の条件：状態 ID に重複がなく、受信するチャネルを宣言し、辺が表すイベントのフィールドの値がチャネルの型の値であり、
   リテラルの値が状態変数の値によらず、イベントパターンの式が事後の状態変数を読まず、辺の式がその辺の受信変数だけを読む。 *)
definition operand :: "ir \<Rightarrow> bool" where
  "operand M \<longleftrightarrow> distinct (map fst (ir_states M)) \<and> receives_declared M \<and> ir_typed M \<and> literals_constant M \<and>
     (\<forall>i \<in> set (ir_edges M). \<forall>v. pattern_field (e_pattern i) = Some v \<longrightarrow> no_post [v]) \<and> ir_scoped M"

(* 2つの図が operand を満たせば、並行合成の定理の仮定が成り立つ。 *)
lemma operand_parallel:
  assumes "operand L" "operand R" "parallel S L R = Ok Q"
  shows "ist_parallel denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post denotes is_true pair state_value member_value lookup
    S L R (parallel_unsafe S L R) Q"
  using assms unfolding operand_def by unfold_locales auto

lemma plain_event: "(b, m) \<in> events_of M p r \<Longrightarrow> (d, None) \<in> set_event b \<Longrightarrow> d \<in> fieldless_names_of p"
proof (induction p arbitrary: b)
  case (Tau o') thus ?case by (cases o') (auto simp: tau_events simple_events)
qed (auto simp: simple_events recv_events)

(* ir_typed のうち、イベントパターンから直ちには分からない部分：フィールドの値が、そのチャネルの型の値であること。 *)
lemma typed_iff:
  "ir_typed M \<longleftrightarrow> (\<forall>i \<in> set (ir_edges M). \<forall>r b m d v. (e_src i, r) \<in> states_of M \<longrightarrow> (b, m) \<in> events_of M (e_pattern i) r \<longrightarrow>
     (d, Some v) \<in> set_event b \<longrightarrow> (\<exists>t. (d, t) \<in> set (ir_channels M) \<and> v \<in> denotes_type t))" (is "_ \<longleftrightarrow> ?r")
proof
  assume ty: "ir_typed M"
  show ?r
  proof (intro ballI allI impI)
    fix i r b m d v assume "i \<in> set (ir_edges M)" "(e_src i, r) \<in> states_of M" "(b, m) \<in> events_of M (e_pattern i) r" and d: "(d, Some v) \<in> set_event b"
    hence "set_event b \<subseteq> ir_model_base.Events M denotes_type" using ty[unfolded ir_typed_def, THEN bspec, THEN spec, THEN spec, THEN spec, THEN mp, THEN mp] by simp
    from subsetD[OF this d] show "\<exists>t. (d, t) \<in> set (ir_channels M) \<and> v \<in> denotes_type t" unfolding ir_model_base.Events_def by simp
  qed
next
  assume r: ?r
  have "x \<in> ir_model_base.Events M denotes_type"
    if i: "i \<in> set (ir_edges M)" "(e_src i, r) \<in> states_of M" "(b, m) \<in> events_of M (e_pattern i) r" "x \<in> set_event b" for i r b m x
  proof (cases x)
    case (Pair d w)
    show ?thesis
    proof (cases w)
      case None thus ?thesis using plain_event[OF i(3)] i(1,4) unfolding Pair ir_model_base.Events_def by blast
    next
      case (Some v)
      have "\<exists>t. (d, t) \<in> set (ir_channels M) \<and> v \<in> denotes_type t"
        by (rule r[THEN bspec, THEN spec, THEN spec, THEN spec, THEN spec, THEN spec, THEN mp, THEN mp, THEN mp, OF i(1-3)]) (use i(4) Pair Some in simp)
      thus ?thesis unfolding Pair Some ir_model_base.Events_def by simp
    qed
  qed
  thus "ir_typed M" unfolding ir_typed_def by blast
qed

section \<open>名前の捕獲を避ける改名\<close>

(* 名前の捕獲を避ける改名は、辺を変えないか、受信変数 x を y に改める。 *)
lemma avoid_cases:
  obtains "avoid_recv_var_capture sts e = e"
  | x y where "recv_vars_of (e_pattern e) = [x]" "e_pattern (avoid_recv_var_capture sts e) = map_pattern (subst_recv_vars [(x, RecvVar y)]) (\<lambda>_. y) (e_pattern e)"
      "e_guard (avoid_recv_var_capture sts e) = subst_recv_vars [(x, RecvVar y)] (e_guard e)" "e_post (avoid_recv_var_capture sts e) = subst_recv_vars [(x, RecvVar y)] (e_post e)"
proof (cases "avoid_recv_var_capture sts e = e")
  case False
  then obtain x xs where x: "recv_vars_of (e_pattern e) = x # xs" unfolding avoid_recv_var_capture_def by (cases "recv_vars_of (e_pattern e)") auto
  define y where "y = fresh_name (builtin_names @ map (\<lambda>(k, n, c). n) (names_in_edge e) @ edge_state_vars sts e) x"
  have "avoid_recv_var_capture sts e = e\<lparr>e_pattern := map_pattern (subst_recv_vars [(x, RecvVar y)]) (\<lambda>_. y) (e_pattern e),
      e_guard := subst_recv_vars [(x, RecvVar y)] (e_guard e), e_post := subst_recv_vars [(x, RecvVar y)] (e_post e)\<rparr>"
    using False x unfolding avoid_recv_var_capture_def y_def by (simp add: Let_def split: if_splits)
  thus ?thesis using that(2)[of x y] x recv_vars_single[OF x] by simp
qed (rule that(1))

lemma recv_pattern_map:
  assumes "recv_vars_of p = [x]"
  shows "recv_vars_of (map_pattern f (\<lambda>_. y) p) = [y]" "pattern_field (inner_pattern (map_pattern f (\<lambda>_. y) p)) = Some (RecvVar y)"
    "pattern_field (map_pattern f (\<lambda>_. y) p) \<in> {None, Some (RecvVar y)}" "map_pattern f (\<lambda>_. y) p \<noteq> Chan c l"
    "map_option fst (recv_of (map_pattern f (\<lambda>_. y) p)) = map_option fst (recv_of p)"
  using assms by (induction p rule: recv_vars_of.induct) simp_all

lemma avoid_scoped: assumes s: "edge_scoped e" shows "edge_scoped (avoid_recv_var_capture sts e)"
proof (cases rule: avoid_cases[of sts e])
  case 1 thus ?thesis using s by simp
next
  case (2 x y)
  have "recv_names (subst_recv_vars [(x, RecvVar y)] g) \<subseteq> {y}" if "recv_names g \<subseteq> {x}" for g
    using recv_substs[of "[(x, RecvVar y)]" g] that by (auto simp: recv_names_simps)
  thus ?thesis using s unfolding scoped_exprs 2(2-4) recv_pattern_map(1,2)[OF 2(1)] by (simp add: 2(1) recv_names_simps)
qed

lemma avoid_pattern_events:
  assumes "(b, m) \<in> events_of M (e_pattern (avoid_recv_var_capture sts e)) r" shows "\<exists>m'. (b, m') \<in> events_of M (e_pattern e) r"
proof (cases rule: avoid_cases[of sts e])
  case 1 thus ?thesis using assms by auto
next
  case (2 x y) thus ?thesis using assms unfolding 2(2) recv_renamed[OF 2(1)] by blast
qed

lemma avoid_operand:
  assumes P: "operand P" and Q: "Q = P\<lparr>ir_edges := map (avoid_recv_var_capture sts) (ir_edges P)\<rparr>"
  shows "operand Q"
proof -
  have S: "states_of Q = states_of P" by (rule states_cong) (simp add: Q)
  have E: "events_of Q = events_of P" by (intro ext events_cong) (simp add: Q)
  note P' = P[unfolded operand_def]
  have rd: "receives_declared Q" unfolding receives_declared_def
  proof (intro ballI allI impI)
    fix i c x assume "i \<in> set (ir_edges Q)" and c: "recv_of (e_pattern i) = Some (c, x)"
    then obtain e where e: "e \<in> set (ir_edges P)" "i = avoid_recv_var_capture sts e" unfolding Q by auto
    have "map_option fst (recv_of (e_pattern i)) = map_option fst (recv_of (e_pattern e))"
      by (cases rule: avoid_cases[of sts e]) (simp_all add: e(2) recv_pattern_map(5))
    hence "map_option fst (recv_of (e_pattern e)) = Some c" unfolding c by simp
    then obtain z where "recv_of (e_pattern e) = Some (c, z)" by (cases "recv_of (e_pattern e)") auto
    thus "c \<in> fst ` set (ir_channels Q)" using P' e(1) unfolding receives_declared_def Q by auto
  qed
  have ty: "ir_typed Q" unfolding typed_iff
  proof (intro ballI allI impI)
    fix i r b m d v assume "i \<in> set (ir_edges Q)" and s: "(e_src i, r) \<in> states_of Q" and b: "(b, m) \<in> events_of Q (e_pattern i) r" and d: "(d, Some v) \<in> set_event b"
    then obtain e where e: "e \<in> set (ir_edges P)" "i = avoid_recv_var_capture sts e" unfolding Q by auto
    obtain m' where "(b, m') \<in> events_of P (e_pattern e) r" using avoid_pattern_events b unfolding e(2) E by blast
    moreover have "(e_src e, r) \<in> states_of P" using s unfolding S e(2) avoid_ends .
    ultimately have "\<exists>t. (d, t) \<in> set (ir_channels P) \<and> v \<in> denotes_type t" using P' e(1) d unfolding typed_iff by blast
    thus "\<exists>t. (d, t) \<in> set (ir_channels Q) \<and> v \<in> denotes_type t" unfolding Q by simp
  qed
  have lit: "literals_constant Q" unfolding literals_constant_def
  proof (intro ballI allI impI)
    fix i c l r assume "i \<in> set (ir_edges Q)" and c: "e_pattern i = Chan c l"
    then obtain e where e: "e \<in> set (ir_edges P)" "i = avoid_recv_var_capture sts e" unfolding Q by auto
    have "e_pattern e = Chan c l" by (cases rule: avoid_cases[of sts e]) (use c recv_pattern_map(4) in \<open>auto simp: e(2)\<close>)
    thus "denotes_value l Map.empty r = denotes_literal l" using P' e(1) unfolding literals_constant_def by blast
  qed
  have np: "no_post [v]" if "i \<in> set (ir_edges Q)" and v: "pattern_field (e_pattern i) = Some v" for i v
  proof -
    from that obtain e where e: "e \<in> set (ir_edges P)" "i = avoid_recv_var_capture sts e" unfolding Q by auto
    show ?thesis
    proof (cases rule: avoid_cases[of sts e])
      case 1 thus ?thesis using P' e v by auto
    next
      case (2 x y)
      have "v = RecvVar y" using recv_pattern_map(3)[OF 2(1), of "subst_recv_vars [(x, RecvVar y)]" y] v unfolding e(2) 2(2) by auto
      thus ?thesis by (simp add: no_post_def)
    qed
  qed
  have "ir_scoped Q" using P' avoid_scoped unfolding ir_scoped_def Q by auto
  thus ?thesis unfolding operand_def using P' rd ty lit np by (simp add: Q)
qed

section \<open>並行合成\<close>

(* 単一化したイベントパターンは、2つのイベントパターンのどちらかである。 *)
lemma unify_either: "unify_patterns p q = Some (ev, extra, \<sigma>, \<tau>) \<Longrightarrow> ev = p \<or> ev = q"
  by (induction p q rule: unify_patterns.induct) (auto split: if_splits)

lemma add_suffix_to_pattern_inv:
  "recv_of (add_suffix_to_pattern x p) = map_option (\<lambda>(c, n). (c, n @ x)) (recv_of p)"
  "pattern_field (add_suffix_to_pattern x p) = map_option (add_suffix x) (pattern_field p)"
  "add_suffix_to_pattern x p = Chan c l \<longleftrightarrow> (\<exists>k. p = Chan c k \<and> l = add_suffix x k)"
  unfolding add_suffix_to_pattern_def
  by (induction p rule: recv_vars_of.induct) (auto simp: add_suffix_def)

end

context ist_parallel begin

(* 積の図の辺のイベントパターンは、どちらかの図の、同じ状態から出る辺のイベントパターンに、接尾辞を付けたものである。 *)
lemma P_pattern:
  assumes "i \<in> set (ir_edges P)"
  obtains a q where "a \<in> set (ir_edges L)" "e_src i = parallel_state_id (e_src a) q" "e_pattern i = add_suffix_to_pattern ''_1'' (e_pattern a)"
  | b q where "b \<in> set (ir_edges R)" "e_src i = parallel_state_id q (e_src b)" "e_pattern i = add_suffix_to_pattern ''_2'' (e_pattern b)"
  using assms unfolding edges_P
proof (elim disjE bexE conjE)
  fix a b assume ab: "a \<in> set (ir_edges L)" "b \<in> set (ir_edges R)" "parallel_sync_edge (ir_states L) (ir_states R) a b = Some i"
  then obtain ev extra \<sigma> \<tau> where u: "unify_patterns (add_suffix_to_pattern ''_1'' (e_pattern a)) (add_suffix_to_pattern ''_2'' (e_pattern b)) = Some (ev, extra, \<sigma>, \<tau>)"
    and "e_src i = parallel_state_id (e_src a) (e_src b)" "e_pattern i = ev"
    unfolding parallel_sync_edge_def by (auto split: option.splits)
  thus ?thesis using unify_either[OF u] ab that by blast
qed (use that in \<open>auto simp: parallel_left_edge_def parallel_right_edge_def\<close>)

lemma pair_state_parts:
  assumes "(parallel_state_id q1 q2, r) \<in> states_of P"
  obtains r1 r2 where "r = join r1 r2" "(q1, r1) \<in> states_of L" "(q2, r2) \<in> states_of R"
  using assms unfolding states_pair pair_of_def by (auto simp: pair_id_inj)

lemma parallel_unsafe_operand:
  assumes "ir_scoped L" "ir_scoped R" shows "operand P"
proof -
  have C: "c \<in> fst ` set (ir_channels L) \<union> fst ` set (ir_channels R) \<Longrightarrow> c \<in> fst ` set (ir_channels P)" for c
    unfolding P_def(2) merge_channels_def by (cases "c \<in> fst ` set (ir_channels L)") (force, force)
  have "map fst (ir_states P) = map (\<lambda>(a, b). parallel_state_id a b) (List.product (map fst (ir_states L)) (map fst (ir_states R)))"
    by (simp add: P_def(1) product_concat_map map_concat comp_def)
  moreover have "inj_on (\<lambda>(a, b). parallel_state_id a b) A" for A by (rule inj_onI) (auto simp: pair_id_inj)
  ultimately have d: "distinct (map fst (ir_states P))" using ids by (simp add: distinct_map distinct_product)
  have rd: "receives_declared P" unfolding receives_declared_def
  proof (intro ballI allI impI)
    fix i c x assume i: "i \<in> set (ir_edges P)" and c: "recv_of (e_pattern i) = Some (c, x)"
    show "c \<in> fst ` set (ir_channels P)"
      by (rule C, rule P_pattern[OF i]) (use c declared in \<open>force simp: receives_declared_def add_suffix_to_pattern_inv(1)\<close>)+
  qed
  have ty: "ir_typed P" unfolding typed_iff
  proof (intro ballI allI impI)
    fix i r b m d v assume i: "i \<in> set (ir_edges P)" and s: "(e_src i, r) \<in> states_of P" and b: "(b, m) \<in> events_of P (e_pattern i) r" and d: "(d, Some v) \<in> set_event b"
    show "\<exists>t. (d, t) \<in> set (ir_channels P) \<and> v \<in> denotes_type t"
    proof (rule P_pattern[OF i])
      fix a q assume a: "a \<in> set (ir_edges L)" "e_src i = parallel_state_id (e_src a) q" "e_pattern i = add_suffix_to_pattern ''_1'' (e_pattern a)"
      from pair_state_parts[OF s[unfolded a(2)]] obtain r1 r2 where r: "r = join r1 r2" "(e_src a, r1) \<in> states_of L" by metis
      have rd: "recv_of (e_pattern a) = Some (d, y) \<Longrightarrow> (\<exists>t. (d, t) \<in> set (ir_channels P) \<and> v \<in> denotes_type t) \<longleftrightarrow> (\<exists>t. (d, t) \<in> set (ir_channels L) \<and> v \<in> denotes_type t)" for d y v
        using declared(1) a(1) T_left[of d v] unfolding receives_declared_def T_def by blast
      have "(\<exists>m'. (b, m') \<in> events_of P (add_suffix_to_pattern ''_1'' (e_pattern a)) (join r1 r2) \<and> True) \<longleftrightarrow> (\<exists>m. (b, m) \<in> events_of L (e_pattern a) r1 \<and> True)"
        by (rule add_suffix_to_pattern_events) (simp add: join_1, rule rd)
      hence "\<exists>m. (b, m) \<in> events_of L (e_pattern a) r1" using b unfolding a(3) r(1) by blast
      hence l: "\<exists>t. (d, t) \<in> set (ir_channels L) \<and> v \<in> denotes_type t" using typed(1) a(1) r(2) d unfolding typed_iff by blast
      hence "d \<in> fst ` set (ir_channels L)" by force
      from T_left[OF this, of v] l show ?thesis unfolding T_def by blast
    next
      fix a q assume a: "a \<in> set (ir_edges R)" "e_src i = parallel_state_id q (e_src a)" "e_pattern i = add_suffix_to_pattern ''_2'' (e_pattern a)"
      from pair_state_parts[OF s[unfolded a(2)]] obtain r1 r2 where r: "r = join r1 r2" "(e_src a, r2) \<in> states_of R" by metis
      have rd: "recv_of (e_pattern a) = Some (d, y) \<Longrightarrow> (\<exists>t. (d, t) \<in> set (ir_channels P) \<and> v \<in> denotes_type t) \<longleftrightarrow> (\<exists>t. (d, t) \<in> set (ir_channels R) \<and> v \<in> denotes_type t)" for d y v
        using declared(2) a(1) T_right[of d v] unfolding receives_declared_def T_def by blast
      have "(\<exists>m'. (b, m') \<in> events_of P (add_suffix_to_pattern ''_2'' (e_pattern a)) (join r1 r2) \<and> True) \<longleftrightarrow> (\<exists>m. (b, m) \<in> events_of R (e_pattern a) r2 \<and> True)"
        by (rule add_suffix_to_pattern_events) (simp add: join_2, rule rd)
      hence "\<exists>m. (b, m) \<in> events_of R (e_pattern a) r2" using b unfolding a(3) r(1) by blast
      hence l: "\<exists>t. (d, t) \<in> set (ir_channels R) \<and> v \<in> denotes_type t" using typed(2) a(1) r(2) d unfolding typed_iff by blast
      hence "d \<in> fst ` set (ir_channels R)" by force
      from T_right[OF this, of v] l show ?thesis unfolding T_def by blast
    qed
  qed
  have lit: "literals_constant P" unfolding literals_constant_def
  proof (intro ballI allI impI)
    fix i c l r assume i: "i \<in> set (ir_edges P)" and c: "e_pattern i = Chan c l"
    have v: "denotes_value (add_suffix x k) Map.empty r = denotes_literal (add_suffix x k)" if "\<And>r. denotes_value k Map.empty r = denotes_literal k" for x k
      using value_add_suffix[of Map.empty x Map.empty r "\<lambda>n. r (n @ x)" k] that by (simp add: add_suffix_literal)
    have w: "denotes_value l Map.empty r = denotes_literal l"
      if M: "literals_constant M" "a \<in> set (ir_edges M)" and p: "e_pattern i = add_suffix_to_pattern x (e_pattern a)" for M a x
    proof -
      obtain k where k: "e_pattern a = Chan c k" "l = add_suffix x k" using p unfolding c by (metis add_suffix_to_pattern_inv(3))
      show ?thesis unfolding k(2) by (rule v) (use M k(1) in \<open>simp add: literals_constant_def\<close>)
    qed
    show "denotes_value l Map.empty r = denotes_literal l" by (rule P_pattern[OF i]) (erule w[OF literals(1)], assumption, erule w[OF literals(2)], assumption)
  qed
  have np: "no_post [v]" if i: "i \<in> set (ir_edges P)" and v: "pattern_field (e_pattern i) = Some v" for i v
    by (rule P_pattern[OF i]) (use v values_pre no_post_add_suffix in \<open>auto simp: add_suffix_to_pattern_inv(2)\<close>)
  have "ir_scoped P" unfolding parallel_unsafe by (rule parallel_unsafe_scoped[OF assms])
  thus ?thesis unfolding operand_def using d rd ty lit np by blast
qed

lemma result_ends_apart:
  assumes "ends_apart L" "ends_apart R" shows "ends_apart Q"
proof -
  have e: "e_src ` set (ir_edges Q) = e_src ` set (ir_edges P)" unfolding Q_def by (simp add: image_image avoid_ends)
  have "e_src i \<noteq> parallel_state_id (t_src x) (t_src y)" if i: "i \<in> set (ir_edges P)" and xy: "x \<in> set (ir_ends L)" "y \<in> set (ir_ends R)" for i x y
    by (rule P_pattern[OF i]) (use assms xy in \<open>auto simp: ends_apart_def pair_id_inj\<close>)
  thus ?thesis unfolding ends_apart_def e by (auto simp: Q_def P_def(6)) (metis)
qed

end

context ist_builtin begin

(* 並行合成の結果は、演算の対象の条件を満たす。 *)
theorem parallel_operand:
  assumes "operand L" "operand R" "parallel S L R = Ok Q"
  shows "operand Q"
proof -
  interpret ist_parallel denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post denotes is_true pair state_value member_value lookup
    S L R "parallel_unsafe S L R" Q by (rule operand_parallel[OF assms])
  show ?thesis by (rule avoid_operand[OF parallel_unsafe_operand Q_def]) (use assms(1,2) in \<open>simp_all add: operand_def\<close>)
qed

(* 3つ以上の図の並行合成の結果もそうである。 *)
corollary parallels_operand:
  assumes "\<forall>M \<in> set (M # Ms). operand M" "parallel_all S M Ms = Ok Q" shows "operand Q"
proof -
  have "operand M \<Longrightarrow> \<forall>M \<in> set Ms. operand M \<Longrightarrow> parallel_fold S M Ms = Ok Q \<Longrightarrow> operand Q" for M
    by (induction Ms arbitrary: M) (auto split: result.splits dest: parallel_operand)
  thus ?thesis using assms unfolding parallel_all_def by (auto split: if_splits)
qed

section \<open>隠蔽と改名\<close>

theorem hide_operand:
  assumes M: "operand M" and ok: "hide H M = Ok N" shows "operand N"
proof -
  let ?h = "\<lambda>e. e\<lparr>e_pattern := hide_pattern H (e_pattern e)\<rparr>"
  have N: "N = M\<lparr>ir_edges := map ?h (ir_edges M)\<rparr>" using ok unfolding hide_def by (auto split: if_splits)
  have S: "states_of N = states_of M" by (rule states_cong) (simp add: N)
  have E: "events_of N = events_of M" by (intro ext events_cong) (simp add: N)
  have h: "hide_pattern H p = p \<or> hide_pattern H p = event_pattern_t.Tau (Some p)" for p unfolding hide_pattern_def by (auto split: option.splits)
  note M' = M[unfolded operand_def]
  have r: "recv_of (hide_pattern H p) = recv_of p" "recv_vars_of (hide_pattern H p) = recv_vars_of p"
    "pattern_field (inner_pattern (hide_pattern H p)) = pattern_field (inner_pattern p)" for p using h[of p] by auto
  have "receives_declared N" using M' unfolding receives_declared_def N by (simp add: r)
  moreover have "ir_typed N" unfolding typed_iff
  proof (intro ballI allI impI)
    fix i r b m d v assume "i \<in> set (ir_edges N)" and s: "(e_src i, r) \<in> states_of N" and b: "(b, m) \<in> events_of N (e_pattern i) r" and d: "(d, Some v) \<in> set_event b"
    then obtain e where e: "e \<in> set (ir_edges M)" "i = ?h e" unfolding N by auto
    obtain b' where b': "b = hide_event (named H) b'" "(b', m) \<in> events_of M (e_pattern e) r" using b unfolding E e(2) by (auto simp: hide_events)
    have "set_event b = set_event b'" unfolding b'(1) by (cases b') auto
    hence "\<exists>t. (d, t) \<in> set (ir_channels M) \<and> v \<in> denotes_type t" using M' e s b'(2) d unfolding typed_iff S by fastforce
    thus "\<exists>t. (d, t) \<in> set (ir_channels N) \<and> v \<in> denotes_type t" unfolding N by simp
  qed
  moreover have "literals_constant N" unfolding literals_constant_def
  proof (intro ballI allI impI)
    fix i c l r assume "i \<in> set (ir_edges N)" and c: "e_pattern i = Chan c l"
    then obtain e where e: "e \<in> set (ir_edges M)" "i = ?h e" unfolding N by auto
    have "e_pattern e = Chan c l" using h[of "e_pattern e"] c unfolding e(2) by auto
    thus "denotes_value l Map.empty r = denotes_literal l" using M' e(1) unfolding literals_constant_def by blast
  qed
  moreover have "no_post [v]" if "i \<in> set (ir_edges N)" and v: "pattern_field (e_pattern i) = Some v" for i v
  proof -
    from that obtain e where e: "e \<in> set (ir_edges M)" "i = ?h e" unfolding N by auto
    have "pattern_field (e_pattern e) = Some v" using h[of "e_pattern e"] v unfolding e(2) by auto
    thus ?thesis using M' e(1) by blast
  qed
  moreover have "ir_scoped N" using M' unfolding ir_scoped_def scoped_exprs N by (simp add: r)
  ultimately show ?thesis unfolding operand_def using M' by (simp add: N)
qed

lemma rename_pattern_inv:
  "map_option fst (recv_of (rename_pattern R p)) = map_option (rename_name R \<circ> fst) (recv_of p)"
  "pattern_field (rename_pattern R p) = pattern_field p" "rename_pattern R p = Chan c l \<Longrightarrow> \<exists>d. p = Chan d l"
  by (induction p rule: recv_vars_of.induct) auto

theorem rename_operand:
  assumes M: "operand M" and ok: "rename R M = Ok N" shows "operand N"
proof -
  let ?h = "\<lambda>e. e\<lparr>e_pattern := rename_pattern R (e_pattern e)\<rparr>"
  let ?C = "remdups (map (\<lambda>(c, t). (rename_name R c, t)) (ir_channels M))"
  have N: "N = M\<lparr>ir_channels := ?C, ir_edges := map ?h (ir_edges M)\<rparr>" and ag: "common_channels_have_same_type ?C ?C"
    using ok unfolding rename_def Let_def by (auto split: if_splits)
  have C: "(c, t) \<in> set (ir_channels M) \<Longrightarrow> (rename_name R c, t) \<in> set (ir_channels N)" for c t by (force simp: N)
  have S: "states_of N = states_of M" by (rule states_cong) (simp add: N)
  note M' = M[unfolded operand_def]
  have ch: "(\<exists>t. (rename_name R c, t) \<in> set (ir_channels N) \<and> v \<in> denotes_type t) \<longleftrightarrow> (\<exists>t. (c, t) \<in> set (ir_channels M) \<and> v \<in> denotes_type t)"
    if "c \<in> fst ` set (ir_channels M)" for c v
  proof -
    from that obtain u where u: "(c, u) \<in> set (ir_channels M)" by auto
    have "t = u" if "(rename_name R c, t) \<in> set (ir_channels N)" for t
    proof -
      have "\<And>c t u. (c, t) \<in> set ?C \<Longrightarrow> (c, u) \<in> set ?C \<Longrightarrow> t = u" using ag unfolding common_channels_have_same_type_def by blast
      moreover have "set (ir_channels N) = set ?C" by (simp add: N)
      ultimately show ?thesis using that C[OF u] by metis
    qed
    thus ?thesis using C u by blast
  qed
  have "receives_declared N" unfolding receives_declared_def
  proof (intro ballI allI impI)
    fix i c x assume "i \<in> set (ir_edges N)" and c: "recv_of (e_pattern i) = Some (c, x)"
    then obtain e where e: "e \<in> set (ir_edges M)" "i = ?h e" unfolding N by auto
    have "map_option (rename_name R \<circ> fst) (recv_of (e_pattern e)) = Some c" using rename_pattern_inv(1)[of R "e_pattern e"] c unfolding e(2) by simp
    then obtain d y where d: "recv_of (e_pattern e) = Some (d, y)" "c = rename_name R d" by auto
    then obtain t where "(d, t) \<in> set (ir_channels M)" using M' e(1) unfolding receives_declared_def by fastforce
    from C[OF this] show "c \<in> fst ` set (ir_channels N)" unfolding d(2) by force
  qed
  moreover have "ir_typed N" unfolding typed_iff
  proof (intro ballI allI impI)
    fix i r b m d v assume "i \<in> set (ir_edges N)" and s: "(e_src i, r) \<in> states_of N" and b: "(b, m) \<in> events_of N (e_pattern i) r" and d: "(d, Some v) \<in> set_event b"
    then obtain e where e: "e \<in> set (ir_edges M)" "i = ?h e" unfolding N by auto
    have rd: "\<And>c x. recv_of (e_pattern e) = Some (c, x) \<Longrightarrow> c \<in> fst ` set (ir_channels M)" using M' e(1) unfolding receives_declared_def by blast
    obtain b' where b': "b = map_event (new_event R) b'" "(b', m) \<in> events_of M (e_pattern e) r"
      using b rename_of[OF ch rd, where m = m and r = r] unfolding e(2) by auto
    obtain x where x: "x \<in> set_event b'" "(d, Some v) = new_event R x" using d unfolding b'(1) event.set_map by blast
    from x(2) have c': "x = (fst x, Some v)" "d = rename_name R (fst x)" by (simp_all add: new_event_def prod_eq_iff)
    then obtain c where c: "x = (c, Some v)" "d = rename_name R c" by blast
    obtain t where "(c, t) \<in> set (ir_channels M)" "v \<in> denotes_type t" using M' e s b'(2) x(1) unfolding typed_iff S c(1) by fastforce
    thus "\<exists>t. (d, t) \<in> set (ir_channels N) \<and> v \<in> denotes_type t" unfolding c(2) using C by blast
  qed
  moreover have "literals_constant N" unfolding literals_constant_def
  proof (intro ballI allI impI)
    fix i c l r assume "i \<in> set (ir_edges N)" and c: "e_pattern i = Chan c l"
    then obtain e where e: "e \<in> set (ir_edges M)" "i = ?h e" unfolding N by auto
    obtain d where "e_pattern e = Chan d l" using rename_pattern_inv(3)[of R "e_pattern e" c l] c unfolding e(2) by auto
    thus "denotes_value l Map.empty r = denotes_literal l" using M' e(1) unfolding literals_constant_def by blast
  qed
  moreover have "\<forall>i \<in> set (ir_edges N). \<forall>v. pattern_field (e_pattern i) = Some v \<longrightarrow> no_post [v]" using M' by (simp add: N rename_pattern_inv(2))
  moreover have "ir_scoped N" using M' unfolding ir_scoped_def scoped_exprs N by (simp add: rename_pattern_same)
  ultimately show ?thesis unfolding operand_def using M' by (simp add: N)
qed

section \<open>内部表現の上の代数的性質\<close>

(* 並行合成の交換則。 *)
theorem parallel_comm:
  assumes "operand L" "operand R" "parallel S L R = Ok Q" "parallel S R L = Ok Q'"
  shows "lts_bisimilar (denotes_init Q) (denotes_step Q) (denotes_term Q) (denotes_init Q') (denotes_step Q') (denotes_term Q')"
  by (rule bisimilar_trans[OF ist_parallel.parallel_correct[OF operand_parallel[OF assms(1-3)]]
      bisimilar_trans[OF par_comm bisimilar_sym[OF ist_parallel.parallel_correct[OF operand_parallel[OF assms(2,1,4)]]]]])

(* 並行合成の結合則。 *)
theorem parallel_assoc:
  assumes o: "operand A" "operand B" "operand C"
    and l: "parallel S A B = Ok AB" "parallel S AB C = Ok Q" and r: "parallel S B C = Ok BC" "parallel S A BC = Ok Q'"
  shows "lts_bisimilar (denotes_init Q) (denotes_step Q) (denotes_term Q) (denotes_init Q') (denotes_step Q') (denotes_term Q')"
proof -
  note c = ist_parallel.parallel_correct[OF operand_parallel]
  have AB: "operand AB" and BC: "operand BC" using parallel_operand o l(1) r(1) by blast+
  note L = bisimilar_trans[OF c[OF AB o(3) l(2)] par_cong[OF c[OF o(1,2) l(1)] bisimilar_refl]]
  note R = bisimilar_trans[OF c[OF o(1) BC r(2)] par_cong[OF bisimilar_refl c[OF o(2,3) r(1)]]]
  show ?thesis by (rule bisimilar_trans[OF L bisimilar_trans[OF par_assoc bisimilar_sym[OF R]]])
qed

end

end
