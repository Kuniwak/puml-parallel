(* A model emit generates from an internal representation (model_finite_of_ir, model_infinite_of_ir) meets the soundness
   conditions the drivers rely on (model_finite, model_infinite). *)
theory Model_Of_IR imports Model_Of_IR_Spec begin

lemma shape_induct:
  assumes "same_shape T U" "map f (leaves_of T) = map g (leaves_of U)"
  shows "evaluate f T = evaluate g U"
  using assms
proof (induction T arbitrary: U)
  case (Leaf l) thus ?case by (cases U) (auto simp: same_shape_def)
next
  case (Op h ts)
  then obtain us where U: "U = Op h us" and m: "map (map_tree (\<lambda>_. ())) ts = map (map_tree (\<lambda>_. ())) us"
    by (cases U) (auto simp: same_shape_def)
  have len: "length (leaves_of t) = length (leaves_of u)" if "map_tree (\<lambda>_. ()) t = map_tree (\<lambda>_. ()) u" for t :: "'a tree" and u :: "'b tree"
    using that
  proof (induction t arbitrary: u)
    case (Leaf l) thus ?case by (cases u) auto
  next
    case (Op k ts)
    then obtain vs where u: "u = Op k vs" and e: "map (map_tree (\<lambda>_. ())) ts = map (map_tree (\<lambda>_. ())) vs" by (cases u) auto
    have "list_all2 (\<lambda>a b. map_tree (\<lambda>_. ()) a = map_tree (\<lambda>_. ()) b) ts vs"
      using e by (simp add: list.rel_eq[symmetric] list.rel_map)
    hence "list_all2 (\<lambda>a b. length (leaves_of a) = length (leaves_of b)) ts vs"
      by (rule list.rel_mono_strong) (use Op.IH in blast)
    hence "map (length \<circ> leaves_of) ts = map (length \<circ> leaves_of) vs"
      by (simp add: list.rel_eq[symmetric] list.rel_map)
    thus ?case by (simp add: u length_concat)
  qed
  have "list_all2 (\<lambda>a b. map_tree (\<lambda>_. ()) a = map_tree (\<lambda>_. ()) b) ts us"
    using m by (simp add: list.rel_eq[symmetric] list.rel_map)
  moreover have "concat (map (map f \<circ> leaves_of) ts) = concat (map (map g \<circ> leaves_of) us)"
    using Op.prems(2) by (simp add: U map_concat)
  ultimately have "map (evaluate f) ts = map (evaluate g) us" using Op.IH
  proof (induction ts us rule: list_all2_induct)
    case (Cons t ts u us)
    have "length (map f (leaves_of t)) = length (map g (leaves_of u))" using len[OF Cons.hyps(1)] by simp
    with Cons.prems(1) have "map f (leaves_of t) = map g (leaves_of u)"
      "concat (map (map f \<circ> leaves_of) ts) = concat (map (map g \<circ> leaves_of) us)" by (simp_all add: comp_def)
    thus ?case using Cons by (auto simp: same_shape_def)
  qed simp
  thus ?case by (simp add: U)
qed

lemma map_tick: "map_event f b = event.Tick \<longleftrightarrow> b = event.Tick" by (cases b) auto

context model_base_of_ir begin

lemma edge_in:
  assumes "(p, e, q) \<in> set edges"
  shows "edge_of e \<in> Edges" "src_of (edge_of e) = Some p" "dst_of (edge_of e) = q"
proof -
  have "(Some p, edge_of e, q) \<in> (\<lambda>(p, e, q). (Some p, edge_of e, q)) ` set edges" using assms by (rule rev_image_eqI) simp
  also have "\<dots> = (\<lambda>i. (src_of i, i, dst_of i)) ` Edges" by (rule conjunct2[OF edges_ok[unfolded post_edges_def]])
  finally obtain i where i: "(Some p, edge_of e, q) = (src_of i, i, dst_of i)" "i \<in> Edges" by (rule imageE)
  thus "edge_of e \<in> Edges" "src_of (edge_of e) = Some p" "dst_of (edge_of e) = q" by simp_all
qed

lemma state_id_view: "state_id s = fst (state_view s)"
  using state_id_ok by (simp add: pre_state_id_def post_state_id_def)

lemma out: "(state_id s, e, q) \<in> set edges \<Longrightarrow> outgoing e s"
  using edge_in by (simp add: outgoing_def state_id_view)

lemma event: "(state_id s, e, q) \<in> set edges \<Longrightarrow> is_event e s b \<longleftrightarrow> (\<exists>m. occurs e s b m)"
  using out is_event_ok by (simp add: pre_is_event_def post_is_event_def)

lemma not_tick: "p \<noteq> event_pattern_t.Tick \<Longrightarrow> (event.Tick, m) \<notin> denotes_event_pattern p r"
  by (cases "(p, r)" rule: denotes_event_pattern.cases) auto

lemma names: "distinct (map (name_text \<circ> ir_name_of) (StartE (m_start M) # map EdgeE (m_edges M) @ map EndE (m_ends M)))"
proof -
  have q: "map ir_name_of (StartE (m_start M) # map EdgeE (m_edges M) @ map EndE (m_ends M)) = s_name (m_start M) # map e_name (m_edges M) @ map t_name (m_ends M)"
    by (simp add: comp_def)
  have "distinct (map name_text (map ir_name_of (StartE (m_start M) # map EdgeE (m_edges M) @ map EndE (m_ends M))))" unfolding q by (rule ir_names)
  thus ?thesis by (simp only: map_map)
qed

sublocale struct: model_base state_id edges start_edge edge_name is_event guard_tree reads writes
proof unfold_locales
  have d: "distinct (map (\<lambda>(_, e, _). edge_of e) edges)" using edges_ok by (simp add: post_edges_def)
  hence "distinct (map edge_of (map (\<lambda>(_, e, _). e) edges))" by (simp add: comp_def case_prod_unfold)
  thus "distinct (map (\<lambda>(_, e, _). e) edges)" using distinct_map by blast
  show "(p, start_edge, q) \<notin> set edges" for p q
    using edge_in(1) start_ok by (fastforce simp: post_start_edge_def Edges_def)
  have i: "inj_on (name_text \<circ> ir_name_of) (insert (StartE (m_start M)) Edges)"
    using names unfolding distinct_map Edges_def by (simp only: list.set set_append set_map)
  have n: "edge_name e = (name_text \<circ> ir_name_of) (edge_of e)" if "edge_of e \<in> insert (StartE (m_start M)) Edges" for e
    using name_ok that by (simp add: pre_edge_name_def post_edge_name_def)
  have E: "edge_of ` set (map (\<lambda>(_, e, _). e) edges) \<subseteq> Edges"
  proof (intro subsetI, elim imageE)
    fix i e assume i: "i = edge_of e" and "e \<in> set (map (\<lambda>(_, e, _). e) edges)"
    then obtain p q where "(p, e, q) \<in> set edges" by auto
    thus "i \<in> Edges" unfolding i by (rule edge_in(1))
  qed
  have s: "edge_of start_edge = StartE (m_start M)" using start_ok by (simp add: post_start_edge_def)
  have "distinct (map edge_of (start_edge # map (\<lambda>(_, e, _). e) edges))"
    using d E s by (auto simp: comp_def case_prod_unfold Edges_def)
  moreover have "set (map edge_of (start_edge # map (\<lambda>(_, e, _). e) edges)) = insert (StartE (m_start M)) (edge_of ` set (map (\<lambda>(_, e, _). e) edges))"
    by (simp only: set_map list.set image_insert s)
  hence "set (map edge_of (start_edge # map (\<lambda>(_, e, _). e) edges)) \<subseteq> insert (StartE (m_start M)) Edges" using E by blast
  ultimately have "distinct (map (name_text \<circ> ir_name_of) (map edge_of (start_edge # map (\<lambda>(_, e, _). e) edges)))"
    unfolding distinct_map[of "name_text \<circ> ir_name_of"] using inj_on_subset[OF i] by blast
  also have "map (name_text \<circ> ir_name_of) (map edge_of (start_edge # map (\<lambda>(_, e, _). e) edges)) = map edge_name (start_edge # map (\<lambda>(_, e, _). e) edges)"
    unfolding map_map
  proof (rule map_cong[OF refl])
    fix e assume "e \<in> set (start_edge # map (\<lambda>(_, e, _). e) edges)"
    hence "edge_of e \<in> insert (StartE (m_start M)) Edges" using E s by (auto simp del: set_map)
    thus "((name_text \<circ> ir_name_of) \<circ> edge_of) e = edge_name e" using n by simp
  qed
  finally show "distinct (edge_name start_edge # map (\<lambda>(_, e, _). edge_name e) edges)" by (simp add: comp_def case_prod_unfold)
  show "is_event e s b = (b = event.Tick)" if a: "(state_id s, e, None) \<in> set edges" for s e b
    using edge_in[OF a] event[OF a] by (cases "edge_of e") (auto simp: occurs_def map_tick)
  show "\<not> is_event e s event.Tick" if a: "(state_id s, e, Some t) \<in> set edges" for s e t
    using edge_in[OF a] event[OF a] ir_no_tick not_tick by (cases "edge_of e") (auto simp: occurs_def Edges_def)
qed

lemma edge_lands:
  assumes "(state_id s, e, Some t) \<in> set edges"
  obtains i where "edge_of e = EdgeE i" "e_dst i = t"
  using edge_in[OF assms] that by (cases "edge_of e") (auto simp: Edges_def)
end

context model_infinite_of_ir begin
sublocale model_infinite state_id edges start_edge edge_name is_event guard_tree reads writes init_infinite guard_infinite trans_infinite
proof unfold_locales
  fix s e t b s'
  assume a: "(state_id s, e, Some t) \<in> set edges" and b: "is_event e s b" and g: "guard_infinite e s b" and t: "trans_infinite e s b s'"
  from event[OF a] b obtain m where m: "occurs e s b m" by blast
  have "holds e s m" using guard_ok[of e s b] g m out[OF a] by (auto simp: pre_guard_def post_guard_def)
  hence "pre_trans e s b" using m out[OF a] edge_in(3)[OF a] by (auto simp: pre_trans_def)
  hence p: "post_trans_infinite e s b s' True" using trans_ok[of e s b s'] t by simp
  obtain i where i: "edge_of e = EdgeE i" "e_dst i = t" by (rule edge_lands[OF a])
  show "state_id s' = t" using p i m unfolding post_trans_infinite_def state_id_view by blast
qed
end

context model_finite_of_ir begin
sublocale model_finite state_id edges start_edge edge_name is_event guard_tree reads writes init_finite events_finite guard_finite leaves_finite trans_finite
proof unfold_locales
  fix s e q b assume a: "(state_id s, e, q) \<in> set edges"
  have p: "pre_guard_tree e" using edge_in(1)[OF a] by (simp add: pre_guard_tree_def)
  { assume b: "b \<in> set (events_finite e s)"
    have "post_events_finite e s (events_finite e s)" using events_ok out[OF a] by (simp add: pre_events_finite_def)
    hence "\<exists>m. occurs e s b m"
    proof (cases "recv_of (pattern_of (edge_of e))")
      case None
      with \<open>post_events_finite e s (events_finite e s)\<close> obtain b' where "events_finite e s = [b']" "occurs e s b' Map.empty"
        unfolding post_events_finite_def by auto
      thus ?thesis using b by auto
    next
      case (Some cx)
      obtain c x where cx: "cx = (c, x)" by (cases cx)
      have "list_all2 (\<lambda>v b. occurs e s b [x \<mapsto> v]) (input c) (events_finite e s)"
        using \<open>post_events_finite e s (events_finite e s)\<close> unfolding post_events_finite_def Some cx by simp
      then have "\<exists>v. occurs e s b [x \<mapsto> v]" using b unfolding list_all2_conv_all_nth in_set_conv_nth by metis
      thus ?thesis by blast
    qed
    thus "is_event e s b" unfolding event[OF a] . }
  assume "is_event e s b"
  then obtain m where m: "occurs e s b m" using event[OF a] by blast
  hence pg: "pre_guard e s b" using out[OF a] by (auto simp: pre_guard_def)
  have l: "leaves_finite e s b = map (\<lambda>l. denotes_leaf l m (vars s)) (leaves_of (guard_of e))"
    using leaves_ok[OF pg] m by (simp add: post_leaves_finite_def)
  have n: "leaves_of (guard_tree e) = [0..<length (leaves_of (guard_of e))]" using numbers_ok[OF p] by (simp add: post_guard_tree_finite_def)
  show "leaves_of (guard_tree e) = [0..<length (leaves_finite e s b)]" using l n by simp
  have "guard_finite e s b = evaluate (\<lambda>l. denotes_leaf l m (vars s)) (guard_of e)" using guard_ok[OF pg] m by (simp add: post_guard_def holds_def)
  also have "\<dots> = evaluate ((!) (leaves_finite e s b)) (guard_tree e)"
  proof (rule shape_induct[symmetric])
    show "same_shape (guard_tree e) (guard_of e)" using tree_ok[OF p] unfolding post_guard_tree_def .
    have "map ((!) (leaves_finite e s b)) [0..<length (leaves_finite e s b)] = leaves_finite e s b" by (rule map_nth)
    moreover have "length (leaves_finite e s b) = length (leaves_of (guard_of e))" unfolding l by (rule length_map)
    ultimately show "map ((!) (leaves_finite e s b)) (leaves_of (guard_tree e)) = map (\<lambda>l. denotes_leaf l m (vars s)) (leaves_of (guard_of e))"
      unfolding n using l by simp
  qed
  finally show "guard_finite e s b = evaluate ((!) (leaves_finite e s b)) (guard_tree e)" .
next
  fix s e t b s'
  assume a: "(state_id s, e, Some t) \<in> set edges" and b: "is_event e s b" and g: "guard_finite e s b" and t: "s' \<in> set (trans_finite e s b)"
  from event[OF a] b obtain m where m: "occurs e s b m" by blast
  have "holds e s m" using guard_ok[of e s b] g m out[OF a] by (auto simp: pre_guard_def post_guard_def)
  hence "pre_trans e s b" using m out[OF a] edge_in(3)[OF a] by (auto simp: pre_trans_def)
  hence p: "post_trans_finite e s b (trans_finite e s b)" by (rule trans_ok)
  obtain i where i: "edge_of e = EdgeE i" "e_dst i = t" by (rule edge_lands[OF a])
  have q: "map state_view (trans_finite e s b) = map (Pair t) (denotes_post_finite (e_post i) m (vars s))"
    using p i m unfolding post_trans_finite_def by blast
  have "state_view s' \<in> set (map state_view (trans_finite e s b))" using t by simp
  hence "state_view s' \<in> set (map (Pair t) (denotes_post_finite (e_post i) m (vars s)))" unfolding q .
  thus "state_id s' = t" by (auto simp: state_id_view)
qed
end
end
