(* A model emit generates from an internal representation (model_finite_of_ir, model_infinite_of_ir) meets the soundness
   conditions the drivers rely on (model_finite, model_infinite), and its transition system in the infinite mode is
   strongly bisimilar to the one the internal representation gives (ir_step), whatever the glue chooses for the types of
   states, events and edges. *)
theory Model_Of_IR_Proofs imports Model_Of_IR_Spec Model_Proofs CSP_Proofs begin

lemma evaluate_map: "evaluate f (map_tree g T) = evaluate (f \<circ> g) T"
proof (induction T)
  case (Op h ts) hence "map (evaluate f \<circ> map_tree g) ts = map (evaluate (f \<circ> g)) ts" by (simp add: comp_def)
  thus ?case by (simp add: comp_def del: map_eq_conv)
qed simp

lemma evaluate_leaves: "(\<And>l. l \<in> set (leaves_of T) \<Longrightarrow> f l = g l) \<Longrightarrow> evaluate f T = evaluate g T"
proof (induction T)
  case (Op h ts) hence "map (evaluate f) ts = map (evaluate g) ts" by auto
  thus ?case by (simp del: map_eq_conv)
qed simp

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

sublocale struct: model_base state_id edges start_edge edge_name is_event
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
sublocale model_infinite state_id edges start_edge edge_name is_event init_infinite guard_infinite trans_infinite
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
sublocale model_finite state_id edges start_edge edge_name is_event guard_tree_finite reads_finite writes_finite init_finite events_finite guard_finite leaves_finite trans_finite
proof unfold_locales
  fix s e q b assume a: "(state_id s, e, q) \<in> set edges"
  have p: "pre_guard_tree_finite e" using edge_in(1)[OF a] by (simp add: pre_guard_tree_finite_def)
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
  have n: "leaves_of (guard_tree_finite e) = [0..<length (leaves_of (guard_of e))]" "map_tree (\<lambda>i. leaves_of (guard_of e) ! i) (guard_tree_finite e) = guard_of e"
    using tree_ok[OF p] by (simp_all add: post_guard_tree_finite_def)
  show "leaves_of (guard_tree_finite e) = [0..<length (leaves_finite e s b)]" using l n(1) by simp
  have "guard_finite e s b = evaluate (\<lambda>l. denotes_leaf l m (vars s)) (guard_of e)" using guard_ok[OF pg] m by (simp add: post_guard_def holds_def)
  also have "\<dots> = evaluate (\<lambda>l. denotes_leaf l m (vars s)) (map_tree (\<lambda>i. leaves_of (guard_of e) ! i) (guard_tree_finite e))" unfolding n(2) ..
  also have "\<dots> = evaluate ((!) (leaves_finite e s b)) (guard_tree_finite e)"
    unfolding evaluate_map by (rule evaluate_leaves) (simp add: n(1) l)
  finally show "guard_finite e s b = evaluate ((!) (leaves_finite e s b)) (guard_tree_finite e)" .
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

context model_both_of_ir begin
sublocale model_both state_id edges start_edge edge_name is_event guard_tree_finite reads_finite writes_finite
    init_finite events_finite guard_finite leaves_finite trans_finite init_infinite guard_infinite trans_infinite
proof unfold_locales
  fix s assume s: "s \<in> set init_finite"
  have "map state_view init_finite = map (Pair (s_dst (m_start M))) (denotes_post_finite (s_post (m_start M)) Map.empty Map.empty)"
    using fin.init_ok by (simp add: fin.post_init_finite_def)
  moreover have "state_view s \<in> set (map state_view init_finite)" using s by simp
  ultimately obtain r' where v: "state_view s = (s_dst (m_start M), r')"
    and r': "r' \<in> set (denotes_post_finite (s_post (m_start M)) Map.empty Map.empty)" by auto
  have "inf.post_init_infinite s (init_infinite s)" using inf.init_ok by (simp add: inf.pre_init_infinite_def)
  thus "init_infinite s" using v init_post_sound[OF r'] by (simp add: inf.post_init_infinite_def)
next
  fix s e q b assume a: "(state_id s, e, q) \<in> set edges" and b: "is_event e s b"
  from fin.event[OF a] b obtain m where m: "fin.occurs e s b m" by blast
  hence p: "fin.pre_guard e s b" using fin.out[OF a] by (auto simp: fin.pre_guard_def)
  have "guard_finite e s b = fin.holds e s m" using fin.guard_ok[OF p] m by (simp add: fin.post_guard_def)
  moreover have "guard_infinite e s b = fin.holds e s m" using inf.guard_ok[OF p] m by (simp add: fin.post_guard_def)
  ultimately show "guard_finite e s b = guard_infinite e s b" by simp
next
  fix s e t b s'
  assume rs: "lts_reach init_infinite (step_of state_id edges is_event guard_infinite trans_infinite) s"
  assume a: "(state_id s, e, Some t) \<in> set edges" and b: "is_event e s b" and g: "guard_finite e s b" and t: "s' \<in> set (trans_finite e s b)"
  from fin.event[OF a] b obtain m where m: "fin.occurs e s b m" by blast
  have h: "fin.holds e s m" using fin.guard_ok[of e s b] g m fin.out[OF a] by (auto simp: fin.pre_guard_def fin.post_guard_def)
  have p: "fin.pre_trans e s b" using h m fin.out[OF a] fin.edge_in(3)[OF a] by (auto simp: fin.pre_trans_def)
  obtain i where i: "edge_of e = EdgeE i" "e_dst i = t" by (rule fin.edge_lands[OF a])
  have "map state_view (trans_finite e s b) = map (Pair t) (denotes_post_finite (e_post i) m (fin.vars s))"
    using fin.trans_ok[OF p] i m unfolding fin.post_trans_finite_def by blast
  moreover have "state_view s' \<in> set (map state_view (trans_finite e s b))" using t by simp
  ultimately obtain r' where v: "state_view s' = (t, r')" and r': "r' \<in> set (denotes_post_finite (e_post i) m (fin.vars s))" by auto
  have "inf.post_trans_infinite e s b s' (trans_infinite e s b s')" by (rule inf.trans_ok[OF p])
  thus "trans_infinite e s b s'" using i m v trans_post_sound[OF rs fin.out[OF a] m h i(1) r'] unfolding inf.post_trans_infinite_def by simp
qed
end

section \<open>内部表現の遷移系\<close>

(* 内部表現 M と意味関数から直接定める、無限モードの遷移系。状態は状態 ID と状態変数の値の組、可視イベントは名前とフィールドの値の組である。
   言語グルーが選ぶ、状態・イベント・辺のデータの表し方によらない。 *)
locale ir_meaning =
  fixes denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal :: "'exp \<Rightarrow> 'v" and denotes_send :: "'exp \<Rightarrow> 'v env \<Rightarrow> 'v"
    and denotes_leaf :: "'exp \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> bool" and tree_of :: "'exp \<Rightarrow> 'exp tree"
    and denotes_post :: "'exp \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> bool"
begin

abbreviation states_of :: "'exp model_t \<Rightarrow> (state_id \<times> 'v env) set" where
  "states_of M \<equiv> ir_model_base.StateSpace M denotes_type"
abbreviation events_of :: "'exp model_t \<Rightarrow> 'exp event_pattern_t \<Rightarrow> 'v env \<Rightarrow> ((chan_name \<times> 'v option) event \<times> 'v env) set" where
  "events_of M \<equiv> ir_model_base.denotes_event_pattern M denotes_type denotes_literal denotes_send"

definition guard_holds :: "'exp \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> bool" where
  "guard_holds g m r \<longleftrightarrow> evaluate (\<lambda>l. denotes_leaf l m r) (tree_of g)"

definition ir_init :: "'exp model_t \<Rightarrow> state_id \<times> 'v env \<Rightarrow> bool" where
  "ir_init M t \<longleftrightarrow> t \<in> states_of M \<and> fst t = s_dst (m_start M) \<and> denotes_post (s_post (m_start M)) Map.empty Map.empty (snd t)"

definition ir_step :: "'exp model_t \<Rightarrow> (state_id \<times> 'v env, chan_name \<times> 'v option) step" where
  "ir_step M t b t' \<longleftrightarrow> t' \<in> states_of M \<and> (\<exists>i \<in> set (m_edges M). \<exists>m. e_src i = fst t \<and> e_dst i = fst t' \<and>
     (b, m) \<in> events_of M (e_pattern i) (snd t) \<and> guard_holds (e_guard i) m (snd t) \<and> denotes_post (e_post i) m (snd t) (snd t'))"

(* M のリテラルと送る式の値は、チャネルの型の値である：M の辺が状態空間の状態で表すイベントの可視イベントは、どれも M の可視イベントである。 *)
definition ir_typed :: "'exp model_t \<Rightarrow> bool" where
  "ir_typed M \<longleftrightarrow> (\<forall>i \<in> set (m_edges M). \<forall>r b m. (e_src i, r) \<in> states_of M \<longrightarrow> (b, m) \<in> events_of M (e_pattern i) r \<longrightarrow>
     set_event b \<subseteq> ir_model_base.Events M denotes_type)"

definition ir_term :: "'exp model_t \<Rightarrow> state_id \<times> 'v env \<Rightarrow> bool" where
  "ir_term M t \<longleftrightarrow> (\<exists>i \<in> set (m_ends M). t_src i = fst t)"

(* INTERNAL_REPRESENTATION_ja.md の不変条件10の一部：終端の辺が出る状態から、終端の辺でない辺は出ない。
   この条件を満たす内部表現の遷移系では、終了しうる状態は遷移をもたない。 *)
definition ends_apart :: "'exp model_t \<Rightarrow> bool" where
  "ends_apart M \<longleftrightarrow> t_src ` set (m_ends M) \<inter> e_src ` set (m_edges M) = {}"

lemma ir_ends_alone: "ends_apart M \<Longrightarrow> ends_alone (ir_step M) (ir_term M)"
  unfolding ends_apart_def ends_alone_def ir_step_def ir_term_def by (metis (no_types) disjoint_iff image_eqI)

end

context model_base_of_ir begin

lemma edge_ex:
  assumes "i \<in> Edges" "src_of i = Some (fst (state_view s))"
  obtains e where "(state_id s, e, dst_of i) \<in> set edges" "edge_of e = i"
proof -
  have "(src_of i, i, dst_of i) \<in> (\<lambda>(p, e, q). (Some p, edge_of e, q)) ` set edges"
    using assms(1) edges_ok by (simp add: post_edges_def)
  then obtain p e q where e: "(p, e, q) \<in> set edges" "src_of i = Some p" "i = edge_of e" "dst_of i = q" by auto
  with assms(2) have "p = state_id s" by (simp add: state_id_view)
  with e that show ?thesis by blast
qed

end

context model_infinite_of_ir begin

sublocale meaning: ir_meaning denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post_infinite .

(* M の辺のイベントパターンが表すイベントは、どれも、生成したモデルのイベントが表す。 *)
lemma event_named:
  assumes "meaning.ir_typed M" "j \<in> set (m_edges M)" "e_src j = fst (state_view s)" "(c, m) \<in> denotes_event_pattern (e_pattern j) (vars s)"
  shows "\<exists>b. c = map_event event_view b"
proof -
  have "(e_src j, vars s) \<in> StateSpace" using state_view_onto unfolding assms(3) by auto
  with assms(1,2,4) have "set_event c \<subseteq> Events" unfolding meaning.ir_typed_def by blast
  hence v: "set_event c \<subseteq> range event_view" using event_view_ok(2) by blast
  show ?thesis
  proof (cases c)
    case (Visible a)
    with v obtain x where "a = event_view x" by auto
    thus ?thesis unfolding Visible by (intro exI[of _ "event.Visible x"]) simp
  next
    case (Tau o')
    show ?thesis
    proof (cases o')
      case None thus ?thesis unfolding Tau by (intro exI[of _ "event.Tau None"]) simp
    next
      case (Some a)
      with v Tau obtain x where "a = event_view x" by auto
      thus ?thesis unfolding Tau Some by (intro exI[of _ "event.Tau (Some x)"]) simp
    qed
  next
    case Tick thus ?thesis by (intro exI[of _ event.Tick]) simp
  qed
qed

lemma view_step:
  assumes ty: "meaning.ir_typed M"
  shows "(\<exists>b. c = map_event event_view b \<and> step s b s') \<longleftrightarrow> meaning.ir_step M (state_view s) c (state_view s')"
proof
  assume "\<exists>b. c = map_event event_view b \<and> step s b s'"
  then obtain b e t where c: "c = map_event event_view b" and o: "(state_id s, e, Some t) \<in> set edges"
    and i: "is_event e s b" and g: "guard_infinite e s b" and tr: "trans_infinite e s b s'" unfolding step_of_def by blast
  obtain j where j: "edge_of e = EdgeE j" "e_dst j = t" by (rule edge_lands[OF o])
  have J: "j \<in> set (m_edges M)" "e_src j = fst (state_view s)"
    using edge_in(1,2)[OF o] unfolding j(1) Edges_def state_id_view by auto
  from i event[OF o] obtain m where m: "occurs e s b m" by blast
  have h: "holds e s m" using guard_ok[of e s b] g m out[OF o] unfolding pre_guard_def post_guard_def by blast
  have "pre_trans e s b" using m h out[OF o] edge_in(3)[OF o] unfolding pre_trans_def by auto
  from trans_ok[OF this, of s'] tr j m have p: "fst (state_view s') = e_dst j" "denotes_post_infinite (e_post j) m (vars s) (vars s')"
    unfolding post_trans_infinite_def by auto
  have "state_view s' \<in> StateSpace" using state_view_onto by blast
  moreover have "(c, m) \<in> denotes_event_pattern (e_pattern j) (vars s)" using m unfolding occurs_def c j(1) by simp
  moreover have "meaning.guard_holds (e_guard j) m (vars s)" using h unfolding holds_def guard_of_def j(1) meaning.guard_holds_def by simp
  ultimately show "meaning.ir_step M (state_view s) c (state_view s')" unfolding meaning.ir_step_def using J p by auto
next
  assume "meaning.ir_step M (state_view s) c (state_view s')"
  then obtain j m where J: "j \<in> set (m_edges M)" "e_src j = fst (state_view s)" "e_dst j = fst (state_view s')"
    and c: "(c, m) \<in> denotes_event_pattern (e_pattern j) (vars s)" and g: "meaning.guard_holds (e_guard j) m (vars s)"
    and p: "denotes_post_infinite (e_post j) m (vars s) (vars s')" unfolding meaning.ir_step_def by blast
  have "EdgeE j \<in> Edges" "src_of (EdgeE j) = Some (fst (state_view s))" using J by (simp_all add: Edges_def)
  then obtain e where o: "(state_id s, e, dst_of (EdgeE j)) \<in> set edges" and e: "edge_of e = EdgeE j" by (rule edge_ex)
  have o': "(state_id s, e, Some (e_dst j)) \<in> set edges" using o by simp
  obtain b where b: "c = map_event event_view b" using event_named[OF ty J(1,2) c] by blast
  have m: "occurs e s b m" using c unfolding occurs_def e b by simp
  have h: "holds e s m" using g unfolding holds_def guard_of_def e meaning.guard_holds_def by simp
  have i: "is_event e s b" using event[OF o'] m by blast
  have "guard_infinite e s b" using guard_ok[of e s b] h m out[OF o'] unfolding pre_guard_def post_guard_def by blast
  moreover have "pre_trans e s b" using m h out[OF o'] e unfolding pre_trans_def by auto
  from trans_ok[OF this, of s'] e m J(3) p have "trans_infinite e s b s'" unfolding post_trans_infinite_def by auto
  ultimately show "\<exists>b. c = map_event event_view b \<and> step s b s'" using b o' i unfolding step_of_def by blast
qed

lemma view_term: "terminates s \<longleftrightarrow> meaning.ir_term M (state_view s)"
proof
  assume "terminates s"
  then obtain e where o: "(state_id s, e, None) \<in> set edges" unfolding terminates_def by blast
  from edge_in[OF o] obtain j where "edge_of e = EndE j" "j \<in> set (m_ends M)" "t_src j = state_id s"
    by (cases "edge_of e") (auto simp: Edges_def)
  thus "meaning.ir_term M (state_view s)" unfolding meaning.ir_term_def state_id_view by blast
next
  assume "meaning.ir_term M (state_view s)"
  then obtain j where j: "j \<in> set (m_ends M)" "t_src j = fst (state_view s)" unfolding meaning.ir_term_def by blast
  let ?i = "EndE j :: 'exp ir_edge"
  have "?i \<in> Edges" "src_of ?i = Some (fst (state_view s))" using j by (simp_all add: Edges_def)
  then obtain e where o: "(state_id s, e, dst_of ?i) \<in> set edges" and e: "edge_of e = ?i" by (rule edge_ex)
  have o': "(state_id s, e, None) \<in> set edges" using o by simp
  have m: "occurs e s event.Tick Map.empty" unfolding occurs_def e by simp
  have h: "holds e s Map.empty" unfolding holds_def guard_of_def e by simp
  have "guard_infinite e s event.Tick" using guard_ok[of e s event.Tick] h m out[OF o'] unfolding pre_guard_def post_guard_def by blast
  thus "terminates s" unfolding terminates_def using o' by blast
qed

lemma view_init: "init_infinite s \<longleftrightarrow> meaning.ir_init M (state_view s)"
  using init_ok[of s] state_view_onto unfolding pre_init_infinite_def post_init_infinite_def meaning.ir_init_def by auto

(* M から生成したモデルの遷移系は、イベントをその名前とフィールドの値の組で書くとき、M の遷移系と強双模倣である。 *)
theorem ir_bisimilar:
  assumes "meaning.ir_typed M"
  shows "lts_bisimilar init_infinite (lts_relabel (map_event event_view) step) terminates
                 (meaning.ir_init M) (meaning.ir_step M) (meaning.ir_term M)"
proof -
  have st: "lts_relabel (map_event event_view) step s c s' \<longleftrightarrow> meaning.ir_step M (state_view s) c (state_view s')" for s c s'
    unfolding lts_relabel_def by (rule view_step[OF assms])
  have onto: "\<exists>s. t = state_view s" if "t \<in> StateSpace" for t using that state_view_onto by auto
  have "lts_bisim (\<lambda>s t. t = state_view s) (lts_relabel (map_event event_view) step) terminates (meaning.ir_step M) (meaning.ir_term M)"
  proof (rule bisimI)
    fix s t c t' assume t: "t = state_view s" and a: "meaning.ir_step M t c t'"
    then obtain s' where s': "t' = state_view s'" using onto unfolding meaning.ir_step_def by blast
    show "\<exists>s'. lts_relabel (map_event event_view) step s c s' \<and> t' = state_view s'"
      using a unfolding t s' st[symmetric] by blast
  qed (simp_all add: st view_term del: split_paired_Ex)
  moreover have "\<exists>s. init_infinite s \<and> t = state_view s" if "meaning.ir_init M t" for t
  proof -
    from that onto obtain s where "t = state_view s" unfolding meaning.ir_init_def by blast
    thus ?thesis using that view_init by blast
  qed
  moreover have "\<exists>t. meaning.ir_init M t \<and> t = state_view s" if "init_infinite s" for s using that view_init by blast
  ultimately show ?thesis unfolding lts_bisimilar_def by (intro exI[of _ "\<lambda>s t. t = state_view s"] conjI allI impI)
qed

end

section "The instances of a promoted diagram"

context ir_model_instances begin

lemma put_at_here: "put_at p y r r' \<Longrightarrow> instance_at p r' = y"
  by (induction p arbitrary: r r') (auto split: if_splits)

lemma put_at_apart:
  "put_at p y r r' \<Longrightarrow> take (length p) p' \<noteq> p \<Longrightarrow> take (length p') p \<noteq> p' \<Longrightarrow> instance_at p' r' = instance_at p' r"
proof (induction p arbitrary: r r' p')
  case (Cons a p)
  obtain d k where a: "a = (d, k)" by fastforce
  show ?case
  proof (cases p')
    case Nil thus ?thesis by simp
  next
    case (Cons b p'')
    obtain d' k' where b: "b = (d', k')" by fastforce
    show ?thesis
    proof (cases "b = a")
      case False
      from Cons.prems(1) obtain D D' where D: "r d = Some D" "r' = r(d \<mapsto> D')" "\<And>j. j \<noteq> k \<Longrightarrow> dict_view D' j = dict_view D j"
        unfolding a by auto
      show ?thesis
      proof (cases "d' = d")
        case True
        with False have "k' \<noteq> k" unfolding a b by simp
        thus ?thesis unfolding local.Cons b True using D(1,2) D(3)[of k'] by simp
      next
        case False thus ?thesis unfolding local.Cons b using D(2) by simp
      qed
    next
      case True
      from Cons.prems(2,3) have ne: "take (length p) p'' \<noteq> p" "take (length p'') p \<noteq> p''" unfolding local.Cons True by simp_all
      hence nn: "p \<noteq> []" "p'' \<noteq> []" by auto
      from Cons.prems(1) nn(1) obtain D D' q u u' where D: "r d = Some D" "r' = r(d \<mapsto> D')" "dict_view D k = Some (q, u)"
        "dict_view D' k = Some (q, u')" "put_at p y u u'" unfolding a by auto
      from Cons.IH[OF D(5) ne] show ?thesis unfolding local.Cons True a using D(1-4) nn(2) by simp
    qed
  qed
qed simp

lemma put_at_vars: "put_at p y r r' \<Longrightarrow> x \<noteq> fst (hd p) \<Longrightarrow> r' x = r x"
  by (cases p) auto

end

context model_instances_of_ir begin

lemma path_view_inj: "path_view p = path_view p' \<Longrightarrow> p = p'"
proof -
  have "inj (\<lambda>(d :: var_name, k). (d, key_view k))" using key_view_ok by (auto simp: inj_def)
  thus "path_view p = path_view p' \<Longrightarrow> p = p'" by (metis inj_map_eq_map)
qed

lemma path_view_names: "map fst (path_view p) = map fst p" by (induction p) auto

(* What the instance enumerator gives at a place is the instance the state has there. *)
lemma instances_view:
  "map_of (instances_finite s) p = Some (q, l) \<longleftrightarrow> map fst p \<in> DictPaths \<and> instance_at (path_view p) (vars s) = Some (q, local_view l)"
proof -
  let ?f = "\<lambda>(p, q, l). (path_view p, q, local_view l)"
  from instances_ok[of s] have d: "distinct (map fst (instances_finite s))"
    and im: "?f ` set (instances_finite s) = {(p, x). map fst p \<in> DictPaths \<and> instance_at p (vars s) = Some x}"
    unfolding pre_instances_finite_def post_instances_finite_def by auto
  have "inj ?f" using path_view_inj local_view_ok by (auto simp: inj_def)
  hence "(p, q, l) \<in> set (instances_finite s) \<longleftrightarrow> ?f (p, q, l) \<in> ?f ` set (instances_finite s)" by (rule inj_image_mem_iff[symmetric])
  also have "\<dots> \<longleftrightarrow> map fst p \<in> DictPaths \<and> instance_at (path_view p) (vars s) = Some (q, local_view l)"
    unfolding im by (simp only: prod.case mem_Collect_eq path_view_names)
  finally show ?thesis using d by simp
qed

lemma instances_distinct: "distinct (map fst (instances_finite s))"
  using instances_ok[of s] unfolding pre_instances_finite_def post_instances_finite_def by simp

lemma put_view:
  assumes "pre_put_instance_finite p y s"
  shows "fst (state_view (put_instance_finite p y s)) = fst (state_view s)"
    "put_at (path_view p) (map_option (map_prod id local_view) y) (vars s) (vars (put_instance_finite p y s))" "map fst p \<in> DictPaths"
  using put_ok[OF assms] assms unfolding post_put_instance_finite_def pre_put_instance_finite_def by blast+

lemma put_here:
  assumes "pre_put_instance_finite p y s"
  shows "map_of (instances_finite (put_instance_finite p y s)) p = y"
proof -
  have at: "instance_at (path_view p) (vars (put_instance_finite p y s)) = map_option (map_prod id local_view) y"
    by (rule put_at_here[OF put_view(2)[OF assms]])
  show ?thesis
  proof (cases y)
    case None
    have "map_of (instances_finite (put_instance_finite p y s)) p \<noteq> Some (q, l)" for q l using at by (simp add: instances_view None)
    thus ?thesis unfolding None by (cases "map_of (instances_finite (put_instance_finite p None s)) p") auto
  next
    case (Some x)
    obtain q l where x: "x = (q, l)" by fastforce
    show ?thesis using put_view(3)[OF assms] at unfolding Some x by (simp add: instances_view)
  qed
qed

lemma put_apart:
  assumes "pre_put_instance_finite p y s" "take (length p) p' \<noteq> p" "take (length p') p \<noteq> p'"
  shows "map_of (instances_finite (put_instance_finite p y s)) p' = map_of (instances_finite s) p'"
proof -
  from assms(2) have 1: "take (length (path_view p)) (path_view p') \<noteq> path_view p" by (auto simp only: take_map length_map dest: path_view_inj)
  from assms(3) have 2: "take (length (path_view p')) (path_view p) \<noteq> path_view p'" by (auto simp only: take_map length_map dest: path_view_inj)
  have at: "instance_at (path_view p') (vars (put_instance_finite p y s)) = instance_at (path_view p') (vars s)"
    by (rule put_at_apart[OF put_view(2)[OF assms(1)] 1 2])
  have "map_of (instances_finite (put_instance_finite p y s)) p' = Some x \<longleftrightarrow> map_of (instances_finite s) p' = Some x" for x
    by (cases x) (simp only: instances_view at)
  thus ?thesis by (metis not_None_eq)
qed

(* The operations on instances emit generates meet the conditions of model_instances. That an edge finds and leaves its
   instances where e_moves says, and that they can be replaced (the last three premises), are conditions on M: for
   the first two, IR_Moves_Proofs proves that what an edge of a diagram the operations make says of its instances is so. *)
theorem model_instances_of_ir_sound:
  fixes state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list"
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"
    and init_finite events_finite guard_finite trans_finite
  defines "reach \<equiv> lts_reach (\<lambda>s. s \<in> set init_finite) (model_finite.step_finite state_id edges events_finite guard_finite trans_finite)"
  assumes hints: "model_hints state_id edges start_edge edge_name is_event guard_tree_finite reads_finite writes_finite
      events_finite guard_finite leaves_finite trans_finite (\<lambda>x s1 s2. vars s1 x = vars s2 x)"
    and id: "\<And>s. state_id s = fst (state_view s)"
    and src: "\<And>s e t b p q q'. reach s \<Longrightarrow> (state_id s, e, Some t) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_finite e s b \<Longrightarrow>
       (p, q, q') \<in> set (moves_finite e s b) \<Longrightarrow> map_option fst (map_of (instances_finite s) p) = q"
    and dst: "\<And>s e t b s' p q q'. reach s \<Longrightarrow> (state_id s, e, Some t) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_finite e s b \<Longrightarrow>
       s' \<in> set (trans_finite e s b) \<Longrightarrow> (p, q, q') \<in> set (moves_finite e s b) \<Longrightarrow> map_option fst (map_of (instances_finite s') p) = q'"
    and can: "\<And>s e t b s' p q q' y. reach s \<Longrightarrow> (state_id s, e, Some t) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_finite e s b \<Longrightarrow>
       s' \<in> set (trans_finite e s b) \<Longrightarrow> (p, q, q') \<in> set (moves_finite e s b) \<Longrightarrow>
       butlast p = [] \<or> map_of (instances_finite s') (butlast p) \<noteq> None \<Longrightarrow>
       y = None \<or> (\<exists>p' s''. reach s'' \<and> map fst p' = map fst p \<and> map_of (instances_finite s'') p' = y) \<Longrightarrow> pre_put_instance_finite p y s'"
  shows "model_instances state_id edges start_edge edge_name is_event guard_tree_finite reads_finite writes_finite
      init_finite events_finite guard_finite leaves_finite trans_finite (\<lambda>x s1 s2. vars s1 x = vars s2 x)
      instances_finite put_instance_finite moves_finite pre_put_instance_finite"
proof (intro model_instances.intro[OF hints] model_instances_axioms.intro)
  show "distinct (map fst (instances_finite s))" for s by (rule instances_distinct)
  show "state_id (put_instance_finite p y s) = state_id s" if "pre_put_instance_finite p y s" for p y s
    using put_view(1)[OF that] by (simp add: id)
  show "vars s x = vars (put_instance_finite p y s) x" if "pre_put_instance_finite p y s" "x \<noteq> fst (hd p)" for p y s x
  proof -
    have "p \<noteq> []" using put_view(2)[OF that(1)] by auto
    hence "x \<noteq> fst (hd (path_view p))" using that(2) by (cases p) auto
    thus ?thesis using put_at_vars[OF put_view(2)[OF that(1)]] by simp
  qed
qed (fact put_here put_apart src[unfolded reach_def] dst[unfolded reach_def] can[unfolded reach_def])+

end

end
