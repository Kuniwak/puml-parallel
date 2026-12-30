(* Promotion の結果の内部表現が、次の演算の対象になれること。

   Promotion が生成する辺は、大局の値（キー、またはキーと局所の値の組）を受信する。
   したがって、その辺のイベントのフィールドの値は、宣言したチャネルの型の値であり、イベントパターンに、受信変数のほかの式は現れない。
   この性質は、同じ辞書を複数の状態で操作する Promotion、sync をもつ Promotion、入れ子の Promotion のどれについても成り立つ。 *)
theory IR_Promotion_Operand_Proofs imports IR_Operand_Proofs Glue_Promotion_Proofs begin

section \<open>生成する辺のイベントパターン\<close>

lemma lift_pattern_channel:
  "inner_pattern p \<noteq> event_pattern_t.Tick \<Longrightarrow> \<exists>c \<in> fst ` set (lift_channel d t cs p). recv_of (lift_pattern d k p) = Some (c, k)"
  by (induction d k p rule: lift_pattern.induct) simp_all

lemma make_liftable_edge_pattern: "g_pattern (make_liftable_edge j p cons n ev g pre post keeps) = ev" "g_dict (make_liftable_edge j p cons n ev g pre post keeps) = p_dict p"
  unfolding make_liftable_edge_def Let_def by simp_all

lemma liftable_edges_pattern:
  assumes "G \<in> set (liftable_edges j p cons L)" shows "g_pattern G \<in> set (local_patterns L)" "g_dict G = p_dict p"
  using assms unfolding liftable_edges_def Let_def local_patterns_def set_append set_map Un_iff by (elim disjE imageE; simp add: make_liftable_edge_pattern)+

lemma lift_synced_edges_pattern: "lift_synced_edges (c, ds) gs = Some (ds', e) \<Longrightarrow> \<exists>q. e_pattern e = Recv c q"
proof -
  assume e: "lift_synced_edges (c, ds) gs = Some (ds', e)"
  have pick: "Z e" if "(case U of None \<Rightarrow> None | Some (u, x, s) \<Rightarrow> (case V u of (t, l) \<Rightarrow> Some (A, B u x s t l))) = Some (a, e)" "\<And>u x s t l. Z (B u x s t l)"
    for U :: "('a \<times> 'b \<times> 'c) option" and V :: "'a \<Rightarrow> 'd \<times> 'e" and A a :: 'f and B and e :: 'g and Z
    using that by (cases U) (auto split: prod.splits)
  show ?thesis by (rule pick[OF e[unfolded lift_synced_edges_def Let_def prod.case]]) simp
qed

lemma keep_vars_except_dicts_pattern: "e_pattern (keep_vars_except_dicts sts z) = e_pattern (snd z)"
  unfolding keep_vars_except_dicts_def by (cases z) (simp add: Let_def)

lemma sync_channel_name: "fst (sync_channel ps (c, ds)) = c"
  unfolding sync_channel_def by (simp add: Let_def)

context ist_builtin begin

lemma avoid_recv: "map_option fst (recv_of (e_pattern (avoid_recv_var_capture sts e))) = map_option fst (recv_of (e_pattern e))"
  by (cases rule: avoid_cases[of sts e]) (simp_all add: recv_pattern_map(5))

(* promote が生成するどの辺も、宣言したチャネルから受信する。 *)
lemma promote_channels:
  assumes core: "promote sts chs pl ps syncs = Ok (sts', chs', es')"
    and locals: "\<And>j p L. (j, p) \<in> set ps \<Longrightarrow> p_ir p = Some L \<Longrightarrow> flat_scoped L"
  shows "set chs \<subseteq> set chs'" "e \<in> set es' \<Longrightarrow> \<exists>c x. recv_of (e_pattern e) = Some (c, x) \<and> c \<in> fst ` set chs'"
proof -
  let ?dicts = "remdups (map (p_dict \<circ> snd) ps)"
  let ?s = "\<lambda>d c. \<exists>(c', ds) \<in> set syncs. c' = c \<and> d \<in> set ds"
  let ?of = "\<lambda>d. concat [liftable_edges i p (dict_constrains ps d) L. (i, p) \<leftarrow> ps, p_dict p = d, L \<leftarrow> (case dict_local_ir ps d of Some L \<Rightarrow> [L] | None \<Rightarrow> [])]"
  let ?gens = "map (\<lambda>d. (d, ?of d)) ?dicts"
  let ?plain = "[([g_dict g], lift_unsynced_edge g). (d, gs) \<leftarrow> ?gens, g \<leftarrow> gs, case pattern_name (g_pattern g) of Some c \<Rightarrow> \<not> ?s d c | None \<Rightarrow> True]"
  let ?es = "map (keep_vars_except_dicts sts) (?plain @ concat (map (lift_all_synced_edges ?gens) syncs))"
  let ?CH = "concat [dict_unsynced_channels ps (?s d) d. d \<leftarrow> ?dicts] @ map (sync_channel ps) syncs"
  have err: "((if c then Err m else x) = Ok y) = (\<not> c \<and> x = Ok y)" for c m x and y :: "(state_id \<times> state) list \<times> (chan_name \<times> ty) list \<times> edge list" by simp
  have opt: "((case z of Some e \<Rightarrow> Err e | None \<Rightarrow> x) = Ok y) = (z = None \<and> x = Ok y)" for z x and y :: "(state_id \<times> state) list \<times> (chan_name \<times> ty) list \<times> edge list"
    by (cases z) simp_all
  note K = core[unfolded promote_def Let_def err opt result.inject prod.inject]
  have K: "merge_channels chs (remdups ?CH) = chs'" "map (avoid_recv_var_capture sts) ?es = es'" using K by - (elim conjE, assumption)+
  show "set chs \<subseteq> set chs'" unfolding K(1)[symmetric] merge_channels_def by simp
  have CH: "c \<in> fst ` set chs'" if "c \<in> fst ` set CH" "merge_channels chs (remdups CH) = chs'" for c CH
    using that(1) unfolding that(2)[symmetric] merge_channels_def by (cases "c \<in> fst ` set chs") (force, force)
  let ?ok = "\<lambda>x. \<exists>c y. recv_of (e_pattern x) = Some (c, y) \<and> c \<in> fst ` set chs'"
  have P: "?ok x" if x: "(ds, x) \<in> set ?plain" for ds x
  proof -
    have pick: "\<exists>d g. d \<in> set xs \<and> g \<in> set (F d) \<and> x = lift_unsynced_edge g \<and> A d g"
      if "(ds, x) \<in> set [([g_dict g], lift_unsynced_edge g). (d, gs) \<leftarrow> map (\<lambda>d. (d, F d)) xs, g \<leftarrow> gs, A d g]" for F A and xs :: "dict_name list"
      using that by (auto split: if_splits)
    from pick[OF x] obtain d g where g: "d \<in> set ?dicts" "g \<in> set (?of d)" "x = lift_unsynced_edge g" "case pattern_name (g_pattern g) of Some c \<Rightarrow> \<not> ?s d c | None \<Rightarrow> True"
      by blast
    from g(2) obtain i p L where p: "p_dict p = d" "dict_local_ir ps d = Some L" "g \<in> set (liftable_edges i p (dict_constrains ps d) L)"
      by (auto split: option.splits if_splits) metis
    note l = liftable_edges_pattern[OF p(3)]
    from dict_local_ir_block[OF p(2)] locals have "flat_scoped L" by blast
    hence t: "inner_pattern (g_pattern g) \<noteq> event_pattern_t.Tick"
      using l(1) unfolding flat_scoped_def reads_own_def pattern_reads_def local_patterns_def by auto
    obtain c where c: "c \<in> fst ` set (lift_channel d (dict_key_ty ps d) (l_channels L) (g_pattern g))" "recv_of (lift_pattern d (g_id_param g) (g_pattern g)) = Some (c, g_id_param g)"
      using lift_pattern_channel[OF t] by blast
    have "set (lift_channel d (dict_key_ty ps d) (l_channels L) (g_pattern g)) \<subseteq> set (dict_unsynced_channels ps (?s d) d)"
      using l(1) g(4) unfolding dict_unsynced_channels_def p(2) by auto
    moreover have "set (dict_unsynced_channels ps (?s d) d) \<subseteq> set ?CH" using g(1) by auto
    ultimately have "c \<in> fst ` set ?CH" using c(1) by blast
    from CH[OF this K(1)] have "c \<in> fst ` set chs'" .
    moreover have "e_pattern x = lift_pattern d (g_id_param g) (g_pattern g)" unfolding g(3) lift_unsynced_edge_def Let_def by (simp add: l(2) p(1) split: prod.splits)
    ultimately show ?thesis using c(2) by simp
  qed
  have C: "?ok x" if s: "s \<in> set syncs" and x: "(ds', x) \<in> set (lift_all_synced_edges gens s)" for s ds' x gens
  proof -
    obtain c ds where s': "s = (c, ds)" by (rule prod.exhaust)
    from x obtain gs where "lift_synced_edges (c, ds) gs = Some (ds', x)"
      unfolding lift_all_synced_edges_def Let_def s' prod.case by (auto split: option.splits if_splits)
    from lift_synced_edges_pattern[OF this] obtain q where q: "e_pattern x = Recv c q" by blast
    have "sync_channel ps s \<in> set ?CH" using s by simp
    hence "fst (sync_channel ps s) \<in> fst ` set ?CH" by (rule imageI)
    from CH[OF this[unfolded s' sync_channel_name] K(1)] show ?thesis unfolding q by simp
  qed
  assume "e \<in> set es'"
  then obtain x where x: "x \<in> set ?es" "e = avoid_recv_var_capture sts x" unfolding K(2)[symmetric] set_map[of "avoid_recv_var_capture sts"] by (elim imageE)
  have split: "z \<in> set (A @ concat (map f zs)) \<Longrightarrow> z \<in> set A \<or> (\<exists>s \<in> set zs. z \<in> set (f s))"
    for z :: "var_name list \<times> edge" and A and f :: "sync \<Rightarrow> (var_name list \<times> edge) list" and zs by auto
  from x(1) obtain z where z: "x = keep_vars_except_dicts sts z" "z \<in> set (?plain @ concat (map (lift_all_synced_edges ?gens) syncs))" unfolding set_map[of "keep_vars_except_dicts sts"] by (rule imageE)
  obtain ds y where p: "z = (ds, y)" by (rule prod.exhaust)
  have "?ok y" using split[OF z(2)[unfolded p]] P C by blast
  then obtain c w where c: "recv_of (e_pattern y) = Some (c, w)" "c \<in> fst ` set chs'" by blast
  have "map_option fst (recv_of (e_pattern e)) = Some c" unfolding x(2) avoid_recv z(1) p keep_vars_except_dicts_pattern by (simp add: c(1))
  then obtain x where "recv_of (e_pattern e) = Some (c, x)" by (cases "recv_of (e_pattern e)") auto
  thus "\<exists>c x. recv_of (e_pattern e) = Some (c, x) \<and> c \<in> fst ` set chs'" using c(2) by blast
qed

section \<open>受信するイベントパターン\<close>

lemma recv_events_typed:
  assumes "recv_of p = Some (c, x)"
  shows "p \<noteq> Chan d l" "pattern_field p \<in> {None, Some (RecvVar x)}"
    "(b, m) \<in> events_of N p r \<Longrightarrow> (d, Some v) \<in> set_event b \<Longrightarrow> \<exists>t. (d, t) \<in> set (ir_channels N) \<and> v \<in> denotes_type t"
  using assms by (induction p arbitrary: b rule: recv_vars_of.induct) (auto simp: tau_events recv_events)

lemma no_recv_events: "recv_of p = None \<Longrightarrow> (b, m) \<in> events_of N p r \<longleftrightarrow> (b, m) \<in> events_of M p r"
  by (induction p arbitrary: b rule: recv_vars_of.induct) (auto simp: tau_events simple_events)

section \<open>Promotion の結果\<close>

(* Promotion の結果は、演算の対象の条件を満たす。 *)
theorem promote_all_operand:
  assumes M: "operand M" and locals: "ir_locals_scoped M" and ok: "promote_all M = Ok N"
  shows "operand N"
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
  have P1: "sts = filter (\<lambda>(i, s). i \<notin> fst ` set ?ps) ?sts" by (rule promote_scoped(1)[OF core again(1)[OF c l] again(2)[OF c l]])
  have P2: "reads_own (e_pattern e) [e_guard e, e_post e]" if "e \<in> set es" for e
    by (rule promote_scoped(2)[OF core again(1)[OF c l] again(2)[OF c l] that, THEN conjunct1])
  have C1: "set (ir_channels M) \<subseteq> set chs" by (rule promote_channels(1)[OF core again(2)[OF c l]])
  have C2: "\<exists>c x. recv_of (e_pattern e) = Some (c, x) \<and> c \<in> fst ` set chs" if "e \<in> set es" for e
    by (rule promote_channels(2)[OF core again(2)[OF c l] that])
  note M' = M[unfolded operand_def]
  have S: "states_of N \<subseteq> states_of M"
  proof -
    have "ir_states N = sts" by (simp add: N)
    hence "set (ir_states N) \<subseteq> set (ir_states M)" by (simp only: P1) (rule filter_is_subset)
    thus ?thesis unfolding ir_model_base.StateSpace_def by blast
  qed
  have E: "i \<in> set (ir_edges M) \<or> i \<in> set es" if "i \<in> set (ir_edges N)" for i using that by (auto simp: N)
  have ch: "ir_channels N = chs" by (simp add: N)
  have d: "distinct (map fst (ir_states N))" by (rule promote_all_distinct[OF ok M'[THEN conjunct1]])
  have rd: "receives_declared N" unfolding receives_declared_def ch
  proof (intro ballI allI impI)
    fix i c x assume "i \<in> set (ir_edges N)" and r: "recv_of (e_pattern i) = Some (c, x)"
    from E[OF this(1)] show "c \<in> fst ` set chs"
    proof
      assume "i \<in> set (ir_edges M)"
      hence "c \<in> fst ` set (ir_channels M)" using M' r unfolding receives_declared_def by blast
      thus ?thesis by (rule subsetD[OF image_mono[OF C1]])
    next
      assume "i \<in> set es" from C2[OF this] r show ?thesis by simp
    qed
  qed
  have ty: "ir_typed N" unfolding typed_iff
  proof (intro ballI allI impI)
    fix i r b m d v assume i: "i \<in> set (ir_edges N)" and s: "(e_src i, r) \<in> states_of N" and b: "(b, m) \<in> events_of N (e_pattern i) r" and d: "(d, Some v) \<in> set_event b"
    show "\<exists>t. (d, t) \<in> set (ir_channels N) \<and> v \<in> denotes_type t"
    proof (cases "recv_of (e_pattern i)")
      case None
      hence "i \<in> set (ir_edges M)" using E[OF i] C2[of i] by auto
      moreover have "(b, m) \<in> events_of M (e_pattern i) r" using b no_recv_events[OF None] by blast
      ultimately have "\<exists>t. (d, t) \<in> set (ir_channels M) \<and> v \<in> denotes_type t"
        using M'[unfolded typed_iff] subsetD[OF S s] d by blast
      thus ?thesis unfolding ch using C1 by blast
    next
      case (Some a) thus ?thesis using recv_events_typed(3)[OF _ b d] by (cases a) blast
    qed
  qed
  have lit: "literals_constant N" unfolding literals_constant_def
  proof (intro ballI allI impI)
    fix i c l r assume i: "i \<in> set (ir_edges N)" and p: "e_pattern i = Chan c l"
    have "i \<in> set (ir_edges M)" using E[OF i] C2[of i] p by auto
    thus "denotes_value l Map.empty r = denotes_literal l" using M' p unfolding literals_constant_def by blast
  qed
  have np: "no_post [v]" if i: "i \<in> set (ir_edges N)" and v: "pattern_field (e_pattern i) = Some v" for i v
    using E[OF i]
  proof
    assume "i \<in> set (ir_edges M)" thus ?thesis using M' v by blast
  next
    assume "i \<in> set es"
    from C2[OF this] obtain c x where "recv_of (e_pattern i) = Some (c, x)" by blast
    from recv_events_typed(2)[OF this] v have "v = RecvVar x" by simp
    thus ?thesis by (simp add: no_post_def)
  qed
  have "edge_scoped i" if i: "i \<in> set (ir_edges N)" for i
    using E[OF i]
  proof
    assume "i \<in> set (ir_edges M)" thus ?thesis using M' unfolding ir_scoped_def by blast
  next
    assume "i \<in> set es" from P2[OF this] show ?thesis unfolding reads_scoped by blast
  qed
  hence "ir_scoped N" using M' unfolding ir_scoped_def by (simp add: N)
  thus ?thesis unfolding operand_def using d rd ty lit np by blast
qed

end

end
