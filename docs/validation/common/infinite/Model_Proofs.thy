(* The meaning of a model (Model_Spec) in each mode, as a labelled transition system (LTS_Spec): the finite mode tries the
   events of the event enumerator, and the infinite mode every event of the event predicate.
   For a model of both modes, the finite mode's system is a part of the infinite mode's, so its reachable states and
   traces are the infinite mode's, and a reachable state breaking a safety property that the finite mode finds breaks
   it in the infinite mode too. *)
theory Model_Proofs imports Model_Spec LTS_Proofs begin

lemma possible_leaf_values_simps [simp]:
  "v \<in> possible_leaf_values []"
  "v \<in> possible_leaf_values (y # ys) \<longleftrightarrow> (case y of None \<Rightarrow> True | Some x \<Rightarrow> v 0 = x) \<and> (\<lambda>i. v (Suc i)) \<in> possible_leaf_values ys"
  by (simp_all add: possible_leaf_values_def All_less_Suc2 split: option.split)

context model_infinite_steps begin

(* ✓ は事後状態をもたないので、事前状態の性質である。 *)
definition terminates :: "'s \<Rightarrow> bool" where
  "terminates s \<longleftrightarrow> (\<exists>e. (state_id s, e, None) \<in> set edges \<and> guard_infinite e s Tick)"

abbreviation traces :: "'a event list set" where "traces \<equiv> lts_traces init_infinite step terminates"
abbreviation failures :: "('a event list \<times> 'a event set) set" where "failures \<equiv> lts_failures init_infinite step terminates"

end

context model_finite_steps begin

(* 有限モードの遷移：イベント列挙子のイベントだけを試す。 *)
definition step_finite :: "('s, 'a) step" where
  "step_finite s b s' \<longleftrightarrow> (\<exists>e t. (state_id s, e, Some t) \<in> set edges \<and> b \<in> set (events_finite e s)
     \<and> guard_finite e s b \<and> s' \<in> set (trans_finite e s b))"

definition terminates_finite :: "'s \<Rightarrow> bool" where
  "terminates_finite s \<longleftrightarrow> (\<exists>e. (state_id s, e, None) \<in> set edges \<and> Tick \<in> set (events_finite e s) \<and> guard_finite e s Tick)"

abbreviation reach_finite :: "'s \<Rightarrow> bool" where "reach_finite \<equiv> lts_reach (\<lambda>s. s \<in> set init_finite) step_finite"
abbreviation traces_finite :: "'a event list set" where
  "traces_finite \<equiv> lts_traces (\<lambda>s. s \<in> set init_finite) step_finite terminates_finite"

end

context model_both_steps begin

theorem step_finite_sound: "reach s \<Longrightarrow> step_finite s b s' \<Longrightarrow> step s b s'"
proof -
  assume r: "reach s" and "step_finite s b s'"
  then obtain e t where o: "(state_id s, e, Some t) \<in> set edges" and b: "b \<in> set (events_finite e s)"
    and g: "guard_finite e s b" and s': "s' \<in> set (trans_finite e s b)"
    unfolding step_finite_def by blast
  from events_sound[OF UNIV_I o b] have i: "is_event e s b" .
  from guard_sound[OF r o i] g have "guard_infinite e s b" by simp
  moreover from trans_sound[OF r o i g s'] have "trans_infinite e s b s'" .
  ultimately show "step s b s'" unfolding step_of_def using o i by blast
qed

theorem terminates_finite_sound: "reach s \<Longrightarrow> terminates_finite s \<Longrightarrow> terminates s"
proof -
  assume r: "reach s" and "terminates_finite s"
  then obtain e where o: "(state_id s, e, None) \<in> set edges" and b: "Tick \<in> set (events_finite e s)"
    and g: "guard_finite e s Tick"
    unfolding terminates_finite_def by blast
  from events_sound[OF UNIV_I o b] have i: "is_event e s Tick" .
  from guard_sound[OF r o i] g have "guard_infinite e s Tick" by simp
  then show "terminates s" unfolding terminates_def using o by blast
qed

theorem reach_finite_sound: "reach_finite s \<Longrightarrow> reach s"
  by (rule lts_reach_mono[OF init_sound step_finite_sound])

theorem traces_finite_sound: "traces_finite \<subseteq> traces"
  by (rule lts_traces_mono[OF init_sound step_finite_sound terminates_finite_sound])

end

(* 辺ごとに、一方の reads と、両方の writes の共通部分からなるヒントは、2組のヒントがどちらも正しければ正しい。
   人間の宣言（CSDF-HINT-READS・CSDF-HINT-WRITES）による HINTS の答えの上書きが正しいことの根拠である。 *)
locale hints_override =
  a: model_finite_hints state_id edges start_edge edge_name is_event states
    guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite var_of reads writes +
  b: model_finite_hints state_id edges start_edge edge_name is_event states
    guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite var_of reads' writes'
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and states :: "'s set"
    and guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite
    and var_of :: "'s \<Rightarrow> var_name \<Rightarrow> 'v option" and reads writes reads' writes' +
  fixes R W :: "'edge_id \<Rightarrow> var_name list"
  assumes r: "R e = reads e \<or> R e = reads' e" and w: "set (W e) = set (writes e) \<inter> set (writes' e)"

lemma image_eq_iff: "f ` A = f ` B \<longleftrightarrow> (\<forall>s \<in> A. \<exists>s' \<in> B. f s = f s') \<and> (\<forall>s \<in> B. \<exists>s' \<in> A. f s = f s')"
proof
  assume e: "f ` A = f ` B"
  have "\<exists>s' \<in> B. f s = f s'" if "s \<in> A" for s using imageI[OF that, of f] unfolding e by blast
  moreover have "\<exists>s' \<in> A. f s = f s'" if "s \<in> B" for s using imageI[OF that, of f] unfolding e[symmetric] by blast
  ultimately show "(\<forall>s \<in> A. \<exists>s' \<in> B. f s = f s') \<and> (\<forall>s \<in> B. \<exists>s' \<in> A. f s = f s')" by blast
qed (force simp: image_iff)

lemma image_map_eq_iff: "(\<lambda>s. map (v s) xs) ` A = (\<lambda>s. map (v s) xs) ` B \<longleftrightarrow>
  (\<forall>s \<in> A. \<exists>s' \<in> B. \<forall>x \<in> set xs. v s x = v s' x) \<and> (\<forall>s \<in> B. \<exists>s' \<in> A. \<forall>x \<in> set xs. v s x = v s' x)"
  unfolding image_eq_iff map_eq_conv ..

lemma image_map_eq_mono: "(\<lambda>s. map (v s) xs) ` A = (\<lambda>s. map (v s) xs) ` B \<Longrightarrow> set ys \<subseteq> set xs \<Longrightarrow>
    (\<lambda>s. map (v s) ys) ` A = (\<lambda>s. map (v s) ys) ` B"
  unfolding image_map_eq_iff by (meson subsetD)

sublocale hints_override \<subseteq> model_finite_hints state_id edges start_edge edge_name is_event states
    guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite var_of R W
proof unfold_locales
  fix s e t b s' x
  assume "s \<in> states" "(state_id s, e, Some t) \<in> set edges" "is_event e s b" "guard_finite e s b" "s' \<in> set (trans_finite e s b)" "x \<notin> set (W e)"
  then show "var_of s x = var_of s' x" using a.writes_sound b.writes_sound w by blast
next
  fix s1 s2 e q
  assume h: "s1 \<in> states" "s2 \<in> states" "(state_id s1, e, q) \<in> set edges" "state_id s1 = state_id s2" "\<And>x. x \<in> set (R e) \<Longrightarrow> var_of s1 x = var_of s2 x"
  show "is_event e s1 = is_event e s2 \<and> set (events_finite e s1) = set (events_finite e s2)"
    using r[of e] a.reads_events[OF h(1-4)] b.reads_events[OF h(1-4)] h(5) by metis
next
  fix s1 s2 e q b
  assume h: "s1 \<in> states" "s2 \<in> states" "(state_id s1, e, q) \<in> set edges" "state_id s1 = state_id s2" "\<And>x. x \<in> set (R e) \<Longrightarrow> var_of s1 x = var_of s2 x" "is_event e s1 b"
  show "guard_finite e s1 b = guard_finite e s2 b"
    using r[of e] a.reads_guard[OF h(1-4) _ h(6)] b.reads_guard[OF h(1-4) _ h(6)] h(5) by metis
  show "leaves_finite e s1 b = leaves_finite e s2 b"
    using r[of e] a.reads_leaves[OF h(1-4) _ h(6)] b.reads_leaves[OF h(1-4) _ h(6)] h(5) by metis
next
  fix s1 s2 e t b
  assume h: "s1 \<in> states" "s2 \<in> states" "(state_id s1, e, Some t) \<in> set edges" "state_id s1 = state_id s2" "\<And>x. x \<in> set (R e) \<Longrightarrow> var_of s1 x = var_of s2 x" "is_event e s1 b"
    "guard_finite e s1 b"
  have W: "set (W e) \<subseteq> set (writes e)" "set (W e) \<subseteq> set (writes' e)" using w[of e] by blast+
  from r[of e] show "(\<lambda>s'. map (var_of s') (W e)) ` set (trans_finite e s1 b) = (\<lambda>s'. map (var_of s') (W e)) ` set (trans_finite e s2 b)"
  proof
    assume "R e = reads e" with h(5) show ?thesis by (intro image_map_eq_mono[OF a.reads_trans[OF h(1-4) _ h(6,7)] W(1)]) simp
  next
    assume "R e = reads' e" with h(5) show ?thesis by (intro image_map_eq_mono[OF b.reads_trans[OF h(1-4) _ h(6,7)] W(2)]) simp
  qed
qed

(* 自明なヒントと自明な対称変換：ヒントを絞らず、対称判定子をもたない図のモデルも、有限モードのモデルの条件を満たす。 *)
theorem all_vars_hints:
  assumes steps: "model_finite_steps state_id edges start_edge edge_name is_event states
      guard_tree_finite events_finite guard_finite leaves_finite trans_finite"
    and vars: "model_vars state_id var_of dict_of"
    and R: "\<And>s e q. (state_id s, e, q) \<in> set edges \<Longrightarrow> dom (var_of s) \<subseteq> set (R e)"
    and W: "\<And>s e t b s'. (state_id s, e, Some t) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_finite e s b \<Longrightarrow> s' \<in> set (trans_finite e s b) \<Longrightarrow>
      dom (var_of s) \<union> dom (var_of s') \<subseteq> set (W e)"
  shows "model_finite_hints state_id edges start_edge edge_name is_event states
      guard_tree_finite events_finite guard_finite leaves_finite trans_finite var_of R W"
proof (intro model_finite_hints.intro[OF steps] model_finite_hints_axioms.intro)
  have same: "s1 = s2" if e: "(state_id s1, e, q) \<in> set edges" and i: "state_id s1 = state_id s2" and x: "\<And>x. x \<in> set (R e) \<Longrightarrow> var_of s1 x = var_of s2 x"
    for s1 s2 e q
  proof (rule model_vars.vars_determine[OF vars i], rule ext)
    fix x show "var_of s1 x = var_of s2 x"
    proof (cases "x \<in> set (R e)")
      case False
      hence "x \<notin> dom (var_of s1)" "x \<notin> dom (var_of s2)" using R[OF e] R[OF e[unfolded i]] by blast+
      thus ?thesis by (simp add: domIff)
    qed (rule x)
  qed
  show "var_of s x = var_of s' x" if "s \<in> states" "(state_id s, e, Some t) \<in> set edges" "is_event e s b" "guard_finite e s b" "s' \<in> set (trans_finite e s b)" "x \<notin> set (W e)"
    for s e t b s' x using W[OF that(2-5)] that(6) by (metis UnCI domIff subsetD)
  show "is_event e s1 = is_event e s2 \<and> set (events_finite e s1) = set (events_finite e s2)"
    if "s1 \<in> states" "s2 \<in> states" "(state_id s1, e, q) \<in> set edges" "state_id s1 = state_id s2" "\<And>x. x \<in> set (R e) \<Longrightarrow> var_of s1 x = var_of s2 x" for s1 s2 e q
    using same[OF that(3-5)] by simp
  show "guard_finite e s1 b = guard_finite e s2 b"
    if "s1 \<in> states" "s2 \<in> states" "(state_id s1, e, q) \<in> set edges" "state_id s1 = state_id s2" "\<And>x. x \<in> set (R e) \<Longrightarrow> var_of s1 x = var_of s2 x" for s1 s2 e q b
    using same[OF that(3-5)] by simp
  show "leaves_finite e s1 b = leaves_finite e s2 b"
    if "s1 \<in> states" "s2 \<in> states" "(state_id s1, e, q) \<in> set edges" "state_id s1 = state_id s2" "\<And>x. x \<in> set (R e) \<Longrightarrow> var_of s1 x = var_of s2 x" for s1 s2 e q b
    using same[OF that(3-5)] by simp
  show "(\<lambda>s'. map (var_of s') (W e)) ` set (trans_finite e s1 b) = (\<lambda>s'. map (var_of s') (W e)) ` set (trans_finite e s2 b)"
    if "s1 \<in> states" "s2 \<in> states" "(state_id s1, e, Some t) \<in> set edges" "state_id s1 = state_id s2" "\<And>x. x \<in> set (R e) \<Longrightarrow> var_of s1 x = var_of s2 x"
    for s1 s2 e t b using same[OF that(3-5)] by simp
qed

theorem no_symmetry:
  assumes "model_finite_steps state_id edges start_edge edge_name is_event states
      guard_tree_finite events_finite guard_finite leaves_finite trans_finite"
  shows "model_finite_symmetry state_id edges start_edge edge_name is_event states
      guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite {(id, id)} (\<lambda>_. [])"
  by (intro model_finite_symmetry.intro[OF assms] model_finite_symmetry_axioms.intro) (auto simp: event.map_id)

(* 辞書をもたない図のモデルの、要素設定子とキー列挙子。 *)
theorem no_dicts:
  assumes vars: "model_vars state_id var_of dict_of" and none: "\<And>d. dict_of d = None"
    and all: "\<And>s. distinct (vars_finite s) \<and> set (vars_finite s) = dom (var_of s)"
  shows "model_finite_vars state_id var_of dict_of vars_finite (\<lambda>_. []) (\<lambda>_ _ _ _. None)"
proof (intro model_finite_vars.intro[OF vars] model_finite_vars_axioms.intro all)
  show "distinct [] \<and> set [] = dom f" if "dict_of d = Some f" for d f using that by (simp add: none)
  show "None = Some s' \<longleftrightarrow> model_vars.with_entry state_id var_of dict_of x k y s s'" for x k y s s'
    unfolding model_vars.with_entry_def[OF vars] by (simp add: none)
qed

(* 与えられたイベントのうち、イベント判定子が真を返すものも試すイベント列挙子。 *)
definition trying :: "('edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool) \<Rightarrow> 'a event list \<Rightarrow> ('edge_id \<Rightarrow> 's \<Rightarrow> 'a event list) \<Rightarrow> 'edge_id \<Rightarrow> 's \<Rightarrow> 'a event list" where
  "trying is_event given events e s = events e s @ filter (\<lambda>b. b \<notin> set (events e s) \<and> is_event e s b) given"

(* 与えられたイベントも試す有限モードは、無限モードの標本のままである。
   したがって、model_both_steps の上の定理は、イベント列挙子を trying に替えても成り立つ。 *)
theorem (in model_both_steps) trying_within_infinite:
  "model_both_steps state_id edges start_edge edge_name is_event guard_tree_finite init_finite
     (trying is_event given events_finite) guard_finite leaves_finite trans_finite init_infinite guard_infinite trans_infinite"
proof (unfold_locales, goal_cases)
  case (1 s e q b)
  then show ?case using events_sound[OF UNIV_I] by (auto simp: trying_def)
qed (rule UNIV_I leaves_numbered leaves_sound guard_sound init_sound trans_sound trans_finite_lands; assumption?)+

(* 与えられたイベントは、辺がそのイベントを起こせるとき、必ず試される。 *)
lemma trying_iff: "b \<in> set given \<Longrightarrow> b \<in> set (trying is_event given events e s) \<longleftrightarrow> b \<in> set (events e s) \<or> is_event e s b"
  by (auto simp: trying_def)

end
