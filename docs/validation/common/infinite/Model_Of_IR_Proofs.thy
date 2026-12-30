(* A model emit generates from an internal representation (model_finite_steps_of_ir, model_infinite_steps_of_ir) meets the soundness
   conditions the drivers rely on (model_finite, model_infinite) when its hints and its symmetries do, and its transition system in the infinite mode is
   strongly bisimilar to the one the internal representation gives (denotes_step), whatever the glue chooses for the types of
   states, events and edges. *)
theory Model_Of_IR_Proofs imports Model_Of_IR_Spec Model_Proofs CSP_Proofs begin

lemma denotes_guard_tree_map: "denotes_guard_tree (map_tree g T) f = denotes_guard_tree T (f \<circ> g)"
proof (induction T)
  case (Op h ts) hence "map ((\<lambda>t. denotes_guard_tree t f) \<circ> map_tree g) ts = map (\<lambda>t. denotes_guard_tree t (f \<circ> g)) ts" by (simp add: comp_def)
  thus ?case by (simp add: comp_def del: map_eq_conv)
qed simp

lemma denotes_guard_tree_leaves: "(\<And>l. l \<in> set (leaves_of T) \<Longrightarrow> f l = g l) \<Longrightarrow> denotes_guard_tree T f = denotes_guard_tree T g"
proof (induction T)
  case (Op h ts) hence "map (\<lambda>t. denotes_guard_tree t f) ts = map (\<lambda>t. denotes_guard_tree t g) ts" by auto
  thus ?case by (simp del: map_eq_conv)
qed simp

lemma map_tick: "map_event f b = event.Tick \<longleftrightarrow> b = event.Tick" by (cases b) auto

context model_structure_of_ir begin

lemma edge_in:
  assumes "(p, e, q) \<in> set edges"
  shows "edge_of e \<in> Edges" "src_of (edge_of e) = Some p" "dst_of (edge_of e) = q"
proof -
  have "(Some p, edge_of e, q) \<in> (\<lambda>(p, e, q). (Some p, edge_of e, q)) ` set edges" using assms by (rule rev_image_eqI) simp
  also have "\<dots> = (\<lambda>i. (src_of i, i, dst_of i)) ` Edges" by (rule conjunct2[OF edges_ok[unfolded sound_edges_def]])
  finally obtain i where i: "(Some p, edge_of e, q) = (src_of i, i, dst_of i)" "i \<in> Edges" by (rule imageE)
  thus "edge_of e \<in> Edges" "src_of (edge_of e) = Some p" "dst_of (edge_of e) = q" by simp_all
qed

lemma state_id_view: "state_id s = fst (state_view s)"
  using state_id_ok by (simp add: pre_state_id_def post_state_id_def)

lemma out: "(state_id s, e, q) \<in> set edges \<Longrightarrow> outgoing e s"
  using edge_in by (simp add: outgoing_def state_id_view)

lemma event: "s \<in> States \<Longrightarrow> (state_id s, e, q) \<in> set edges \<Longrightarrow> is_event e s b \<longleftrightarrow> (\<exists>m. occurs e s b m)"
  using out is_event_ok by (simp add: pre_is_event_def post_is_event_def event_at_def)

lemma not_tick: "p \<noteq> event_pattern_t.Tick \<Longrightarrow> (event.Tick, m) \<notin> denotes_event_pattern p r"
  by (cases "(p, r)" rule: denotes_event_pattern.cases) auto

lemma names: "distinct (map (edge_name_text \<circ> edge_name_of) (StartE (ir_start M) # map EdgeE (ir_edges M) @ map EndE (ir_ends M)))"
proof -
  have q: "map edge_name_of (StartE (ir_start M) # map EdgeE (ir_edges M) @ map EndE (ir_ends M)) = s_name (ir_start M) # map e_name (ir_edges M) @ map t_name (ir_ends M)"
    by (simp add: comp_def)
  have "distinct (map edge_name_text (map edge_name_of (StartE (ir_start M) # map EdgeE (ir_edges M) @ map EndE (ir_ends M))))" unfolding q by (rule ir_names)
  thus ?thesis by (simp only: map_map)
qed

sublocale struct: model_structure state_id edges start_edge edge_name is_event States
proof unfold_locales
  have d: "distinct (map (\<lambda>(_, e, _). edge_of e) edges)" using edges_ok by (simp add: sound_edges_def)
  hence "distinct (map edge_of (map (\<lambda>(_, e, _). e) edges))" by (simp add: comp_def case_prod_unfold)
  thus "distinct (map (\<lambda>(_, e, _). e) edges)" using distinct_map by blast
  show "(p, start_edge, q) \<notin> set edges" for p q
    using edge_in(1) start_ok by (fastforce simp: sound_start_edge_def Edges_def)
  have i: "inj_on (edge_name_text \<circ> edge_name_of) (insert (StartE (ir_start M)) Edges)"
    using names unfolding distinct_map Edges_def by (simp only: list.set set_append set_map)
  have n: "edge_name e = (edge_name_text \<circ> edge_name_of) (edge_of e)" if "edge_of e \<in> insert (StartE (ir_start M)) Edges" for e
    using name_ok that by (simp add: pre_edge_name_def post_edge_name_def)
  have E: "edge_of ` set (map (\<lambda>(_, e, _). e) edges) \<subseteq> Edges"
  proof (intro subsetI, elim imageE)
    fix i e assume i: "i = edge_of e" and "e \<in> set (map (\<lambda>(_, e, _). e) edges)"
    then obtain p q where "(p, e, q) \<in> set edges" by auto
    thus "i \<in> Edges" unfolding i by (rule edge_in(1))
  qed
  have s: "edge_of start_edge = StartE (ir_start M)" using start_ok by (simp add: sound_start_edge_def)
  have "distinct (map edge_of (start_edge # map (\<lambda>(_, e, _). e) edges))"
    using d E s by (auto simp: comp_def case_prod_unfold Edges_def)
  moreover have "set (map edge_of (start_edge # map (\<lambda>(_, e, _). e) edges)) = insert (StartE (ir_start M)) (edge_of ` set (map (\<lambda>(_, e, _). e) edges))"
    by (simp only: set_map list.set image_insert s)
  hence "set (map edge_of (start_edge # map (\<lambda>(_, e, _). e) edges)) \<subseteq> insert (StartE (ir_start M)) Edges" using E by blast
  ultimately have "distinct (map (edge_name_text \<circ> edge_name_of) (map edge_of (start_edge # map (\<lambda>(_, e, _). e) edges)))"
    unfolding distinct_map[of "edge_name_text \<circ> edge_name_of"] using inj_on_subset[OF i] by blast
  also have "map (edge_name_text \<circ> edge_name_of) (map edge_of (start_edge # map (\<lambda>(_, e, _). e) edges)) = map edge_name (start_edge # map (\<lambda>(_, e, _). e) edges)"
    unfolding map_map
  proof (rule map_cong[OF refl])
    fix e assume "e \<in> set (start_edge # map (\<lambda>(_, e, _). e) edges)"
    hence "edge_of e \<in> insert (StartE (ir_start M)) Edges" using E s by (auto simp del: set_map)
    thus "((edge_name_text \<circ> edge_name_of) \<circ> edge_of) e = edge_name e" using n by simp
  qed
  finally show "distinct (edge_name start_edge # map (\<lambda>(_, e, _). edge_name e) edges)" by (simp add: comp_def case_prod_unfold)
  show "is_event e s b = (b = event.Tick)" if v: "s \<in> States" and a: "(state_id s, e, None) \<in> set edges" for s e b
    using edge_in[OF a] event[OF v a] by (cases "edge_of e") (auto simp: occurs_def map_tick)
  show "\<not> is_event e s event.Tick" if v: "s \<in> States" and a: "(state_id s, e, Some t) \<in> set edges" for s e t
    using edge_in[OF a] event[OF v a] ir_no_tick not_tick by (cases "edge_of e") (auto simp: occurs_def Edges_def)
qed

lemma edge_lands:
  assumes "(state_id s, e, Some t) \<in> set edges"
  obtains i where "edge_of e = EdgeE i" "e_dst i = t"
  using edge_in[OF assms] that by (cases "edge_of e") (auto simp: Edges_def)
end

context model_infinite_steps_of_ir begin
lemma states: "s \<in> States" using state_view_onto by (auto simp: States_def)
lemma States_UNIV: "States = UNIV" using states by blast
sublocale model_infinite_steps state_id edges start_edge edge_name is_event init_infinite guard_infinite trans_infinite
proof (intro model_infinite_steps.intro[OF struct.model_structure_axioms[unfolded States_UNIV]] model_infinite_steps_axioms.intro)
  fix s e t b s'
  assume a: "(state_id s, e, Some t) \<in> set edges" and b: "is_event e s b" and g: "guard_infinite e s b" and t: "trans_infinite e s b s'"
  from event[OF states a] b obtain m where m: "occurs e s b m" by blast
  have "guard_true e s m" using guard_ok[of e s b] g m states out[OF a] by (auto simp: pre_guard_def event_at_def post_guard_def)
  hence "pre_trans_infinite e s b s'" using m states out[OF a] edge_in(3)[OF a] by (auto simp: pre_trans_infinite_def enabled_def)
  hence p: "post_trans_infinite e s b s' True" using trans_ok[of e s b s'] t by simp
  obtain i where i: "edge_of e = EdgeE i" "e_dst i = t" by (rule edge_lands[OF a])
  show "state_id s' = t" using p i m unfolding post_trans_infinite_def state_id_view by blast
qed
end

context ir_model_finite begin
(* どの葉も不明でないガード解析子は、事後条件を満たす。 *)
lemma all_leaves_known:
  assumes "\<And>m. occurs e s b m \<Longrightarrow> y = map (\<lambda>l. Some (denotes_leaf l m (env_of s))) (leaves_of (guard_tree_of e))"
  shows "post_leaves_finite e s b y"
  unfolding post_leaves_finite_def
proof (intro allI impI conjI)
  fix m assume m: "occurs e s b m"
  show "list_all2 (\<lambda>x l. x = None \<or> x = Some (denotes_leaf l m (env_of s))) y (leaves_of (guard_tree_of e))"
    unfolding assms[OF m] by (simp add: list_all2_map1 list_all2_same)
  fix t v assume t: "post_guard_tree_finite e t" and v: "v \<in> possible_leaf_values y"
  have n: "leaves_of t = [0..<length (leaves_of (guard_tree_of e))]" "map_tree (\<lambda>i. leaves_of (guard_tree_of e) ! i) t = guard_tree_of e"
    using t by (simp_all add: post_guard_tree_finite_def)
  have "denotes_guard_tree t v = denotes_guard_tree t ((\<lambda>l. denotes_leaf l m (env_of s)) \<circ> (\<lambda>i. leaves_of (guard_tree_of e) ! i))"
    using v unfolding assms[OF m] by (intro denotes_guard_tree_leaves) (simp add: n(1) possible_leaf_values_def)
  also have "\<dots> = guard_true e s m" unfolding denotes_guard_tree_map[symmetric] n(2) by (simp add: guard_true_def)
  finally show "denotes_guard_tree t v = guard_true e s m" .
qed
end

context model_finite_steps_of_ir begin
sublocale model_finite_steps state_id edges start_edge edge_name is_event States guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite
proof unfold_locales
  fix s e q b assume v: "s \<in> States" and a: "(state_id s, e, q) \<in> set edges"
  have p: "pre_guard_tree_finite e" using edge_in(1)[OF a] by (simp add: pre_guard_tree_finite_def)
  { assume b: "b \<in> set (events_finite e s)"
    have "post_events_finite e s (events_finite e s)" using events_ok v out[OF a] by (simp add: pre_events_finite_def)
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
    thus "is_event e s b" unfolding event[OF v a] . }
  assume "is_event e s b"
  then obtain m where m: "occurs e s b m" using event[OF v a] by blast
  hence pg: "pre_guard e s b" using v out[OF a] by (auto simp: pre_guard_def event_at_def)
  have pl: "pre_leaves_finite e s b" using m v out[OF a] by (auto simp: pre_leaves_finite_def event_at_def)
  have l: "list_all2 (\<lambda>x l. x = None \<or> x = Some (denotes_leaf l m (env_of s))) (leaves_finite e s b) (leaves_of (guard_tree_of e))"
      "\<And>t v. post_guard_tree_finite e t \<Longrightarrow> v \<in> possible_leaf_values (leaves_finite e s b) \<Longrightarrow> denotes_guard_tree t v = guard_true e s m"
    using leaves_ok[OF pl] m by (simp_all add: post_leaves_finite_def)
  show "leaves_of (guard_tree_finite e) = [0..<length (leaves_finite e s b)]"
    using tree_ok[OF p] list_all2_lengthD[OF l(1)] by (simp add: post_guard_tree_finite_def)
  show "guard_finite e s b = denotes_guard_tree (guard_tree_finite e) v" if "v \<in> possible_leaf_values (leaves_finite e s b)" for v
    using l(2)[OF tree_ok[OF p] that] guard_ok[OF pg] m by (simp add: post_guard_def)
next
  fix s e t b s'
  assume v: "s \<in> States" and a: "(state_id s, e, Some t) \<in> set edges" and b: "is_event e s b" and g: "guard_finite e s b" and t: "s' \<in> set (trans_finite e s b)"
  from event[OF v a] b obtain m where m: "occurs e s b m" by blast
  have "guard_true e s m" using guard_ok[of e s b] g m v out[OF a] by (auto simp: pre_guard_def event_at_def post_guard_def)
  hence "pre_trans_finite e s b" using m v out[OF a] edge_in(3)[OF a] by (auto simp: pre_trans_finite_def enabled_def)
  hence p: "post_trans_finite e s b (trans_finite e s b)" by (rule trans_ok)
  obtain i where i: "edge_of e = EdgeE i" "e_dst i = t" by (rule edge_lands[OF a])
  have q: "map state_view (trans_finite e s b) = map (Pair t) (denotes_post_finite (e_post i) m (env_of s))"
    using p i m unfolding post_trans_finite_def by blast
  have "state_view s' \<in> set (map state_view (trans_finite e s b))" using t by simp
  hence "state_view s' \<in> set (map (Pair t) (denotes_post_finite (e_post i) m (env_of s)))" unfolding q .
  thus "state_id s' = t" by (auto simp: state_id_view)
qed
end

context model_both_steps_of_ir begin
sublocale model_both_steps state_id edges start_edge edge_name is_event guard_tree_finite
    init_finite events_finite guard_finite leaves_finite trans_finite init_infinite guard_infinite trans_infinite
proof (intro model_both_steps.intro[OF fin.model_finite_steps_axioms[unfolded inf.States_UNIV] inf.model_infinite_steps_axioms] model_both_steps_axioms.intro)
  fix s assume s: "s \<in> set init_finite"
  have "map state_view init_finite = map (Pair (s_dst (ir_start M))) (denotes_post_finite (s_post (ir_start M)) Map.empty Map.empty)"
    using fin.init_ok by (simp add: fin.sound_init_finite_def)
  moreover have "state_view s \<in> set (map state_view init_finite)" using s by simp
  ultimately obtain r' where v: "state_view s = (s_dst (ir_start M), r')"
    and r': "r' \<in> set (denotes_post_finite (s_post (ir_start M)) Map.empty Map.empty)" by auto
  have "inf.post_init_infinite s (init_infinite s)" using inf.init_ok by (simp add: inf.pre_init_infinite_def)
  thus "init_infinite s" using v init_post_sound[OF r'] by (simp add: inf.post_init_infinite_def)
next
  fix s e q b assume a: "(state_id s, e, q) \<in> set edges" and b: "is_event e s b"
  from fin.event[OF inf.states a] b obtain m where m: "fin.occurs e s b m" by blast
  hence p: "fin.pre_guard e s b" using inf.states fin.out[OF a] by (auto simp: fin.pre_guard_def fin.event_at_def)
  have "guard_finite e s b = fin.guard_true e s m" using fin.guard_ok[OF p] m by (simp add: fin.post_guard_def)
  moreover have "guard_infinite e s b = fin.guard_true e s m" using inf.guard_ok[OF p] m by (simp add: fin.post_guard_def)
  ultimately show "guard_finite e s b = guard_infinite e s b" by simp
next
  fix s e t b s'
  assume rs: "lts_reach init_infinite (step_of state_id edges is_event guard_infinite trans_infinite) s"
  assume a: "(state_id s, e, Some t) \<in> set edges" and b: "is_event e s b" and g: "guard_finite e s b" and t: "s' \<in> set (trans_finite e s b)"
  from fin.event[OF inf.states a] b obtain m where m: "fin.occurs e s b m" by blast
  have h: "fin.guard_true e s m" using fin.guard_ok[of e s b] g m inf.states fin.out[OF a] by (auto simp: fin.pre_guard_def fin.event_at_def fin.post_guard_def)
  have n: "fin.enabled e s b" using h m inf.states fin.out[OF a] fin.edge_in(3)[OF a] by (auto simp: fin.enabled_def)
  hence p: "fin.pre_trans_finite e s b" "inf.pre_trans_infinite e s b s'" by (simp_all add: fin.pre_trans_finite_def inf.pre_trans_infinite_def)
  obtain i where i: "edge_of e = EdgeE i" "e_dst i = t" by (rule fin.edge_lands[OF a])
  have "map state_view (trans_finite e s b) = map (Pair t) (denotes_post_finite (e_post i) m (fin.env_of s))"
    using fin.trans_ok[OF p(1)] i m unfolding fin.post_trans_finite_def by blast
  moreover have "state_view s' \<in> set (map state_view (trans_finite e s b))" using t by simp
  ultimately obtain r' where v: "state_view s' = (t, r')" and r': "r' \<in> set (denotes_post_finite (e_post i) m (fin.env_of s))" by auto
  have "inf.post_trans_infinite e s b s' (trans_infinite e s b s')" by (rule inf.trans_ok[OF p(2)])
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

abbreviation states_of :: "'exp ir_t \<Rightarrow> (state_id \<times> 'v env) set" where
  "states_of M \<equiv> ir_model_base.StateSpace M denotes_type"
abbreviation events_of :: "'exp ir_t \<Rightarrow> 'exp event_pattern_t \<Rightarrow> 'v env \<Rightarrow> ((chan_name \<times> 'v option) event \<times> 'v env) set" where
  "events_of M \<equiv> ir_model_base.denotes_event_pattern M denotes_type denotes_literal denotes_send"

definition guard_holds :: "'exp \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> bool" where
  "guard_holds g m r \<longleftrightarrow> denotes_guard_tree (tree_of g) (\<lambda>l. denotes_leaf l m r)"

definition denotes_init :: "'exp ir_t \<Rightarrow> state_id \<times> 'v env \<Rightarrow> bool" where
  "denotes_init M t \<longleftrightarrow> t \<in> states_of M \<and> fst t = s_dst (ir_start M) \<and> denotes_post (s_post (ir_start M)) Map.empty Map.empty (snd t)"

definition denotes_step :: "'exp ir_t \<Rightarrow> (state_id \<times> 'v env, chan_name \<times> 'v option) step" where
  "denotes_step M t b t' \<longleftrightarrow> t' \<in> states_of M \<and> (\<exists>i \<in> set (ir_edges M). \<exists>m. e_src i = fst t \<and> e_dst i = fst t' \<and>
     (b, m) \<in> events_of M (e_pattern i) (snd t) \<and> guard_holds (e_guard i) m (snd t) \<and> denotes_post (e_post i) m (snd t) (snd t'))"

(* M のリテラルと送る式の値は、チャネルの型の値である：M の辺が状態空間の状態で表すイベントの可視イベントは、どれも M の可視イベントである。 *)
definition ir_typed :: "'exp ir_t \<Rightarrow> bool" where
  "ir_typed M \<longleftrightarrow> (\<forall>i \<in> set (ir_edges M). \<forall>r b m. (e_src i, r) \<in> states_of M \<longrightarrow> (b, m) \<in> events_of M (e_pattern i) r \<longrightarrow>
     set_event b \<subseteq> ir_model_base.Events M denotes_type)"

definition denotes_term :: "'exp ir_t \<Rightarrow> state_id \<times> 'v env \<Rightarrow> bool" where
  "denotes_term M t \<longleftrightarrow> (\<exists>i \<in> set (ir_ends M). t_src i = fst t)"

(* IR_ja.md の不変条件10の一部：終端の辺が出る状態から、終端の辺でない辺は出ない。
   この条件を満たす内部表現の遷移系では、終了しうる状態は遷移をもたない。 *)
definition ends_apart :: "'exp ir_t \<Rightarrow> bool" where
  "ends_apart M \<longleftrightarrow> t_src ` set (ir_ends M) \<inter> e_src ` set (ir_edges M) = {}"

lemma ir_ends_alone: "ends_apart M \<Longrightarrow> ends_alone (denotes_step M) (denotes_term M)"
  unfolding ends_apart_def ends_alone_def denotes_step_def denotes_term_def by (metis (no_types) disjoint_iff image_eqI)

end

context model_structure_of_ir begin

lemma edge_ex:
  assumes "i \<in> Edges" "src_of i = Some (fst (state_view s))"
  obtains e where "(state_id s, e, dst_of i) \<in> set edges" "edge_of e = i"
proof -
  have "(src_of i, i, dst_of i) \<in> (\<lambda>(p, e, q). (Some p, edge_of e, q)) ` set edges"
    using assms(1) edges_ok by (simp add: sound_edges_def)
  then obtain p e q where e: "(p, e, q) \<in> set edges" "src_of i = Some p" "i = edge_of e" "dst_of i = q" by auto
  with assms(2) have "p = state_id s" by (simp add: state_id_view)
  with e that show ?thesis by blast
qed

end

context model_infinite_steps_of_ir begin

sublocale meaning: ir_meaning denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post_infinite .

(* M の辺のイベントパターンが表すイベントは、どれも、生成したモデルのイベントが表す。 *)
lemma event_named:
  assumes "meaning.ir_typed M" "j \<in> set (ir_edges M)" "e_src j = fst (state_view s)" "(c, m) \<in> denotes_event_pattern (e_pattern j) (env_of s)"
  shows "\<exists>b. c = map_event event_view b"
proof -
  have "(e_src j, env_of s) \<in> StateSpace" using state_view_onto unfolding assms(3) by auto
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
  shows "(\<exists>b. c = map_event event_view b \<and> step s b s') \<longleftrightarrow> meaning.denotes_step M (state_view s) c (state_view s')"
proof
  assume "\<exists>b. c = map_event event_view b \<and> step s b s'"
  then obtain b e t where c: "c = map_event event_view b" and o: "(state_id s, e, Some t) \<in> set edges"
    and i: "is_event e s b" and g: "guard_infinite e s b" and tr: "trans_infinite e s b s'" unfolding step_of_def by blast
  obtain j where j: "edge_of e = EdgeE j" "e_dst j = t" by (rule edge_lands[OF o])
  have J: "j \<in> set (ir_edges M)" "e_src j = fst (state_view s)"
    using edge_in(1,2)[OF o] unfolding j(1) Edges_def state_id_view by auto
  from i event[OF states o] obtain m where m: "occurs e s b m" by blast
  have h: "guard_true e s m" using guard_ok[of e s b] g m states out[OF o] unfolding pre_guard_def event_at_def post_guard_def by blast
  have "pre_trans_infinite e s b s'" using m h states out[OF o] edge_in(3)[OF o] unfolding pre_trans_infinite_def enabled_def by auto
  from trans_ok[OF this] tr j m have p: "fst (state_view s') = e_dst j" "denotes_post_infinite (e_post j) m (env_of s) (env_of s')"
    unfolding post_trans_infinite_def by auto
  have "state_view s' \<in> StateSpace" using state_view_onto by blast
  moreover have "(c, m) \<in> denotes_event_pattern (e_pattern j) (env_of s)" using m unfolding occurs_def c j(1) by simp
  moreover have "meaning.guard_holds (e_guard j) m (env_of s)" using h unfolding guard_true_def guard_tree_of_def j(1) meaning.guard_holds_def by simp
  ultimately show "meaning.denotes_step M (state_view s) c (state_view s')" unfolding meaning.denotes_step_def using J p by auto
next
  assume "meaning.denotes_step M (state_view s) c (state_view s')"
  then obtain j m where J: "j \<in> set (ir_edges M)" "e_src j = fst (state_view s)" "e_dst j = fst (state_view s')"
    and c: "(c, m) \<in> denotes_event_pattern (e_pattern j) (env_of s)" and g: "meaning.guard_holds (e_guard j) m (env_of s)"
    and p: "denotes_post_infinite (e_post j) m (env_of s) (env_of s')" unfolding meaning.denotes_step_def by blast
  have "EdgeE j \<in> Edges" "src_of (EdgeE j) = Some (fst (state_view s))" using J by (simp_all add: Edges_def)
  then obtain e where o: "(state_id s, e, dst_of (EdgeE j)) \<in> set edges" and e: "edge_of e = EdgeE j" by (rule edge_ex)
  have o': "(state_id s, e, Some (e_dst j)) \<in> set edges" using o by simp
  obtain b where b: "c = map_event event_view b" using event_named[OF ty J(1,2) c] by blast
  have m: "occurs e s b m" using c unfolding occurs_def e b by simp
  have h: "guard_true e s m" using g unfolding guard_true_def guard_tree_of_def e meaning.guard_holds_def by simp
  have i: "is_event e s b" using event[OF states o'] m by blast
  have "guard_infinite e s b" using guard_ok[of e s b] h m states out[OF o'] unfolding pre_guard_def event_at_def post_guard_def by blast
  moreover have "pre_trans_infinite e s b s'" using m h states out[OF o'] e unfolding pre_trans_infinite_def enabled_def by auto
  from trans_ok[OF this] e m J(3) p have "trans_infinite e s b s'" unfolding post_trans_infinite_def by auto
  ultimately show "\<exists>b. c = map_event event_view b \<and> step s b s'" using b o' i unfolding step_of_def by blast
qed

lemma view_term: "terminates s \<longleftrightarrow> meaning.denotes_term M (state_view s)"
proof
  assume "terminates s"
  then obtain e where o: "(state_id s, e, None) \<in> set edges" unfolding terminates_def by blast
  from edge_in[OF o] obtain j where "edge_of e = EndE j" "j \<in> set (ir_ends M)" "t_src j = state_id s"
    by (cases "edge_of e") (auto simp: Edges_def)
  thus "meaning.denotes_term M (state_view s)" unfolding meaning.denotes_term_def state_id_view by blast
next
  assume "meaning.denotes_term M (state_view s)"
  then obtain j where j: "j \<in> set (ir_ends M)" "t_src j = fst (state_view s)" unfolding meaning.denotes_term_def by blast
  let ?i = "EndE j :: 'exp ir_edge"
  have "?i \<in> Edges" "src_of ?i = Some (fst (state_view s))" using j by (simp_all add: Edges_def)
  then obtain e where o: "(state_id s, e, dst_of ?i) \<in> set edges" and e: "edge_of e = ?i" by (rule edge_ex)
  have o': "(state_id s, e, None) \<in> set edges" using o by simp
  have m: "occurs e s event.Tick Map.empty" unfolding occurs_def e by simp
  have h: "guard_true e s Map.empty" unfolding guard_true_def guard_tree_of_def e by simp
  have "guard_infinite e s event.Tick" using guard_ok[of e s event.Tick] h m states out[OF o'] unfolding pre_guard_def event_at_def post_guard_def by blast
  thus "terminates s" unfolding terminates_def using o' by blast
qed

lemma view_init: "init_infinite s \<longleftrightarrow> meaning.denotes_init M (state_view s)"
  using init_ok[of s] state_view_onto unfolding pre_init_infinite_def post_init_infinite_def meaning.denotes_init_def by auto

(* M から生成したモデルの遷移系は、イベントをその名前とフィールドの値の組で書くとき、M の遷移系と強双模倣である。 *)
theorem ir_bisimilar:
  assumes "meaning.ir_typed M"
  shows "lts_bisimilar init_infinite (lts_relabel (map_event event_view) step) terminates
                 (meaning.denotes_init M) (meaning.denotes_step M) (meaning.denotes_term M)"
proof -
  have st: "lts_relabel (map_event event_view) step s c s' \<longleftrightarrow> meaning.denotes_step M (state_view s) c (state_view s')" for s c s'
    unfolding lts_relabel_def by (rule view_step[OF assms])
  have onto: "\<exists>s. t = state_view s" if "t \<in> StateSpace" for t using that state_view_onto by auto
  have "lts_bisim (\<lambda>s t. t = state_view s) (lts_relabel (map_event event_view) step) terminates (meaning.denotes_step M) (meaning.denotes_term M)"
  proof (rule bisimI)
    fix s t c t' assume t: "t = state_view s" and a: "meaning.denotes_step M t c t'"
    then obtain s' where s': "t' = state_view s'" using onto unfolding meaning.denotes_step_def by blast
    show "\<exists>s'. lts_relabel (map_event event_view) step s c s' \<and> t' = state_view s'"
      using a unfolding t s' st[symmetric] by blast
  qed (simp_all add: st view_term del: split_paired_Ex)
  moreover have "\<exists>s. init_infinite s \<and> t = state_view s" if "meaning.denotes_init M t" for t
  proof -
    from that onto obtain s where "t = state_view s" unfolding meaning.denotes_init_def by blast
    thus ?thesis using that view_init by blast
  qed
  moreover have "\<exists>t. meaning.denotes_init M t \<and> t = state_view s" if "init_infinite s" for s using that view_init by blast
  ultimately show ?thesis unfolding lts_bisimilar_def by (intro exI[of _ "\<lambda>s t. t = state_view s"] conjI allI impI)
qed

end

section "The state variables"

context model_vars_of_ir begin

lemma var_view: "map_option value_view (var_of s x) = snd (state_view s) x"
  using var_of_ok by (simp add: pre_var_of_def post_var_of_def)

lemma dict_none: "dict_of d = None \<longleftrightarrow> dict_view (value_view d) = None"
  using dict_of_ok[of d] by (auto simp: pre_dict_of_def post_dict_of_def split: option.splits)

lemma dict_some:
  assumes "dict_of d = Some g"
  obtains f where "dict_view (value_view d) = Some f" "\<And>k. map_option value_view (g k) = f (value_view k)" "dom f \<subseteq> range value_view"
  using dict_of_ok[of d] assms that by (auto simp: pre_dict_of_def post_dict_of_def split: option.splits)

lemma value_eq: "map_option value_view a = map_option value_view b \<longleftrightarrow> a = b"
  using view_ok(2) by (cases a; cases b) (auto dest: injD)

(* A dictionary's partial map of the values is determined by the one of the values of the glue's type. *)
lemma dict_view_eq:
  assumes "\<And>k. f (value_view k) = f' (value_view k)" "dom f \<subseteq> range value_view" "dom f' \<subseteq> range value_view"
  shows "f = f'"
proof
  fix k show "f k = f' k"
  proof (cases "k \<in> range value_view")
    case True thus ?thesis using assms(1) by blast
  next
    case False hence "k \<notin> dom f" "k \<notin> dom f'" using assms(2,3) by blast+
    thus ?thesis by (simp add: domIff)
  qed
qed

lemma vars_eq: "snd (state_view s1) = snd (state_view s2) \<longleftrightarrow> var_of s1 = var_of s2"
proof
  assume "snd (state_view s1) = snd (state_view s2)"
  hence "map_option value_view (var_of s1 x) = map_option value_view (var_of s2 x)" for x by (simp add: var_view)
  thus "var_of s1 = var_of s2" by (simp add: value_eq fun_eq_iff)
qed (simp add: fun_eq_iff var_view[symmetric])

lemma dict_eq: "dict_of d1 = Some g \<Longrightarrow> dict_of d2 = Some g \<Longrightarrow> d1 = d2"
proof -
  assume 1: "dict_of d1 = Some g" and 2: "dict_of d2 = Some g"
  obtain f1 where f1: "dict_view (value_view d1) = Some f1" "\<And>k. map_option value_view (g k) = f1 (value_view k)" "dom f1 \<subseteq> range value_view" by (rule dict_some[OF 1]) blast
  obtain f2 where f2: "dict_view (value_view d2) = Some f2" "\<And>k. map_option value_view (g k) = f2 (value_view k)" "dom f2 \<subseteq> range value_view" by (rule dict_some[OF 2]) blast
  have "f1 = f2" by (rule dict_view_eq[OF _ f1(3) f2(3)]) (simp add: f1(2)[symmetric] f2(2)[symmetric])
  thus "d1 = d2" using dict_view_ok[OF f1(1)] f2(1) view_ok(2) by (auto dest: injD)
qed

theorem model_vars_of_ir_sound:
  assumes id: "\<And>s. state_id s = fst (state_view s)"
  shows "model_vars state_id var_of dict_of"
proof
  fix s1 s2 assume "state_id s1 = state_id s2" "var_of s1 = var_of s2"
  hence "state_view s1 = state_view s2" using vars_eq by (simp add: id prod_eq_iff)
  thus "s1 = s2" using view_ok(1) by (auto dest: injD)
qed (rule dict_eq)

end

context model_finite_vars_of_ir begin

theorem model_finite_vars_of_ir_sound:
  assumes id: "\<And>s. state_id s = fst (state_view s)"
  shows "model_finite_vars state_id var_of dict_of vars_finite keys_finite put_entry_finite"
proof (intro model_finite_vars.intro[OF model_vars_of_ir_sound[OF id]] model_finite_vars_axioms.intro)
  fix s
  have "dom (snd (state_view s)) = dom (var_of s)" by (auto simp: dom_def var_view[symmetric])
  thus "distinct (vars_finite s) \<and> set (vars_finite s) = dom (var_of s)"
    using vars_ok[of s] by (simp add: pre_vars_finite_def post_vars_finite_def)
next
  fix d g assume d: "dict_of d = Some g"
  obtain f where f: "dict_view (value_view d) = Some f" "\<And>k. map_option value_view (g k) = f (value_view k)" "dom f \<subseteq> range value_view"
    by (rule dict_some[OF d]) blast
  have k: "distinct (keys_finite d)" "value_view ` set (keys_finite d) = dom f"
    using keys_ok[of d] f(1) by (simp_all add: pre_keys_finite_def post_keys_finite_def)
  have "k \<in> set (keys_finite d) \<longleftrightarrow> value_view k \<in> dom f" for k
    unfolding k(2)[symmetric] by (rule inj_image_mem_iff[OF view_ok(2), symmetric])
  moreover have "value_view k \<in> dom f \<longleftrightarrow> k \<in> dom g" for k by (simp add: domIff f(2)[symmetric])
  ultimately show "distinct (keys_finite d) \<and> set (keys_finite d) = dom g" using k(1) by blast
next
  fix x k y s s'
  have "put_entry_finite x k y s = Some s' \<longleftrightarrow> with_entry_view x (value_view k) (map_option value_view y) (state_view s) (state_view s')"
    using put_entry_ok[of x k y s] by (simp add: pre_put_entry_finite_def post_put_entry_finite_def)
  also have "\<dots> \<longleftrightarrow> model_vars.with_entry state_id var_of dict_of x k y s s'"
    unfolding model_vars.with_entry_def[OF model_vars_of_ir_sound[OF id]]
  proof
    assume "with_entry_view x (value_view k) (map_option value_view y) (state_view s) (state_view s')"
    then obtain d1 d2 f where d: "snd (state_view s) x = Some d1" "dict_view d1 = Some f" "dict_view d2 = Some (f(value_view k := map_option value_view y))"
      "state_view s' = (fst (state_view s), (snd (state_view s))(x \<mapsto> d2))" unfolding with_entry_view_def by blast
    obtain c1 where c1: "var_of s x = Some c1" "value_view c1 = d1" using d(1) var_view[of s x] by (cases "var_of s x") auto
    obtain c2 where c2: "var_of s' x = Some c2" "value_view c2 = d2" using d(4) var_view[of s' x] by (cases "var_of s' x") auto
    obtain g1 where g1: "dict_of c1 = Some g1" using dict_none[of c1] c1(2) d(2) by auto
    obtain g2 where g2: "dict_of c2 = Some g2" using dict_none[of c2] c2(2) d(3) by auto
    have v1: "map_option value_view (g1 j) = f (value_view j)" for j by (rule dict_some[OF g1]) (use c1(2) d(2) in simp)
    have v2: "map_option value_view (g2 j) = (f(value_view k := map_option value_view y)) (value_view j)" for j by (rule dict_some[OF g2]) (use c2(2) d(3) in simp)
    have "g2 j = (g1(k := y)) j" for j
    proof -
      have "map_option value_view (g2 j) = map_option value_view ((g1(k := y)) j)"
        using v2[of j] v1[of j] view_ok(2) by (auto simp: inj_eq)
      thus ?thesis by (simp only: value_eq)
    qed
    hence g: "g2 = g1(k := y)" by (rule ext)
    have "var_of s' x' = var_of s x'" if "x' \<noteq> x" for x'
    proof -
      have "map_option value_view (var_of s' x') = map_option value_view (var_of s x')" using d(4) that by (simp add: var_view)
      thus ?thesis by (simp only: value_eq)
    qed
    thus "state_id s' = state_id s \<and> (\<forall>x'. x' \<noteq> x \<longrightarrow> var_of s' x' = var_of s x') \<and>
      (\<exists>d1 d2 f. var_of s x = Some d1 \<and> dict_of d1 = Some f \<and> var_of s' x = Some d2 \<and> dict_of d2 = Some (f(k := y)))"
      using c1(1) c2(1) g1 g2 g d(4) by (simp add: id)
  next
    assume "state_id s' = state_id s \<and> (\<forall>x'. x' \<noteq> x \<longrightarrow> var_of s' x' = var_of s x') \<and>
      (\<exists>d1 d2 f. var_of s x = Some d1 \<and> dict_of d1 = Some f \<and> var_of s' x = Some d2 \<and> dict_of d2 = Some (f(k := y)))"
    then obtain c1 c2 g where a: "state_id s' = state_id s" "\<And>x'. x' \<noteq> x \<Longrightarrow> var_of s' x' = var_of s x'"
      "var_of s x = Some c1" "dict_of c1 = Some g" "var_of s' x = Some c2" "dict_of c2 = Some (g(k := y))" by blast
    obtain f1 where f1: "dict_view (value_view c1) = Some f1" "\<And>j. map_option value_view (g j) = f1 (value_view j)" "dom f1 \<subseteq> range value_view"
      by (rule dict_some[OF a(4)]) blast
    obtain f2 where f2: "dict_view (value_view c2) = Some f2" "\<And>j. map_option value_view ((g(k := y)) j) = f2 (value_view j)" "dom f2 \<subseteq> range value_view"
      by (rule dict_some[OF a(6)]) blast
    have "f2 = f1(value_view k := map_option value_view y)"
    proof (rule dict_view_eq[OF _ f2(3)])
      show "f2 (value_view j) = (f1(value_view k := map_option value_view y)) (value_view j)" for j
        using f2(2)[of j] f1(2)[of j] view_ok(2) by (auto simp: inj_eq split: if_splits)
      show "dom (f1(value_view k := map_option value_view y)) \<subseteq> range value_view" using f1(3) by (auto split: if_splits)
    qed
    moreover have "snd (state_view s') = (snd (state_view s))(x \<mapsto> value_view c2)"
    proof
      fix x' show "snd (state_view s') x' = ((snd (state_view s))(x \<mapsto> value_view c2)) x'"
        using a(2)[of x'] a(5) by (cases "x' = x") (simp_all add: var_view[symmetric])
    qed
    ultimately show "with_entry_view x (value_view k) (map_option value_view y) (state_view s) (state_view s')"
      unfolding with_entry_view_def using a(1,3) f1(1) f2(1) var_view[of s x] by (intro exI[of _ "value_view c1"] exI[of _ "value_view c2"] exI[of _ f1]) (simp add: id prod_eq_iff)
  qed
  finally show "put_entry_finite x k y s = Some s' \<longleftrightarrow> model_vars.with_entry state_id var_of dict_of x k y s s'" .
qed

end

(* A model emit generates meets every condition of a finite-mode model, when the hints of the internal representation and the
   symmetries the glue makes from DEFS meet theirs. *)
theorem model_finite_of_ir_sound:
  assumes steps: "model_finite_steps_of_ir M denotes_type denotes_literal denotes_send denotes_leaf tree_of edge_name_text state_view event_view edge_of
      state_id edges start_edge edge_name is_event denotes_post_finite input
      guard_tree_finite reads_finite writes_finite init_finite events_finite guard_finite leaves_finite trans_finite"
    and env_of: "model_finite_vars_of_ir state_view dict_view local_view value_view var_of dict_of local_id vars_finite keys_finite put_entry_finite"
    and hints: "model_finite_hints state_id edges start_edge edge_name is_event (ir_model_base.States M denotes_type state_view)
      guard_tree_finite events_finite guard_finite leaves_finite trans_finite var_of reads_finite writes_finite"
    and symmetry: "model_finite_symmetry state_id edges start_edge edge_name is_event (ir_model_base.States M denotes_type state_view)
      guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite syms perms_finite"
  shows "model_finite state_id edges start_edge edge_name is_event (ir_model_base.States M denotes_type state_view) var_of dict_of
      guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite
      reads_finite writes_finite syms perms_finite vars_finite keys_finite put_entry_finite"
proof -
  interpret s: model_finite_steps_of_ir M denotes_type denotes_literal denotes_send denotes_leaf tree_of edge_name_text state_view event_view edge_of
      state_id edges start_edge edge_name is_event denotes_post_finite input
      guard_tree_finite reads_finite writes_finite init_finite events_finite guard_finite leaves_finite trans_finite by (rule steps)
  note v = model_finite_vars_of_ir.model_finite_vars_of_ir_sound[OF env_of s.state_id_view]
  show ?thesis
    by (intro model_finite.intro model_base.intro hints symmetry v model_finite_vars.axioms(1)[OF v] s.struct.model_structure_axioms)
qed

end
