(* A model of two switches, and a search of it that takes one edge alone, meet every assumption of reduced_search
   (Reduction_Proofs): the theorem is not vacuous, and the search leaves out a state that the model reaches. *)
theory Reduction_Examples imports Reduction_Proofs begin

(* 状態は、状態変数 x と y の値の組である。辺 SetX は x を、辺 SetY は y を、1度だけ真にする。 *)
datatype sw_edge = SwStart | SetX | SetY
datatype sw_event = set_x | set_y
type_synonym sw_state = "bool \<times> bool"

definition sw_edges :: "(state_id \<times> sw_edge \<times> state_id option) list" where
  "sw_edges = [(''on'', SetX, Some ''on''), (''on'', SetY, Some ''on'')]"

fun sw_name :: "sw_edge \<Rightarrow> edge_name" where
  "sw_name SwStart = ''start''" | "sw_name SetX = ''x''" | "sw_name SetY = ''y''"

fun sw_events :: "sw_edge \<Rightarrow> sw_state \<Rightarrow> sw_event event list" where
  "sw_events SetX s = [Visible set_x]" | "sw_events SetY s = [Visible set_y]" | "sw_events SwStart s = []"

fun sw_guard :: "sw_edge \<Rightarrow> sw_state \<Rightarrow> sw_event event \<Rightarrow> bool" where
  "sw_guard SetX s b = (\<not> fst s)" | "sw_guard SetY s b = (\<not> snd s)" | "sw_guard SwStart s b = True"

fun sw_trans :: "sw_edge \<Rightarrow> sw_state \<Rightarrow> sw_event event \<Rightarrow> sw_state list" where
  "sw_trans SetX s b = [(True, snd s)]" | "sw_trans SetY s b = [(fst s, True)]" | "sw_trans SwStart s b = []"

definition sw_var_of :: "sw_state \<Rightarrow> var_name \<Rightarrow> bool option" where
  "sw_var_of s x = (if x = ''x'' then Some (fst s) else if x = ''y'' then Some (snd s) else None)"

fun sw_hint :: "sw_edge \<Rightarrow> var_name list" where
  "sw_hint SetX = [''x'']" | "sw_hint SetY = [''y'']" | "sw_hint SwStart = []"

abbreviation "sw_is_event e s b \<equiv> b \<in> set (sw_events e s)"
abbreviation "sw_leaves e s b \<equiv> [Some (sw_guard e s b)]"

lemma sw_out: "(p, e, q) \<in> set sw_edges \<longleftrightarrow> p = ''on'' \<and> q = Some ''on'' \<and> (e = SetX \<or> e = SetY)"
  by (auto simp: sw_edges_def)

interpretation sw_steps: model_finite_steps "\<lambda>_. ''on''" sw_edges SwStart sw_name sw_is_event UNIV
    "\<lambda>_. Leaf 0" "[(False, False)]" sw_events sw_guard sw_leaves sw_trans
  by unfold_locales (auto simp: sw_out, auto simp: sw_edges_def)

interpretation sw_hinted: model_hinted "\<lambda>_. ''on''" sw_edges SwStart sw_name sw_is_event UNIV
    "\<lambda>_. Leaf 0" "[(False, False)]" sw_events sw_guard sw_leaves sw_trans sw_var_of sw_hint sw_hint "\<lambda>_. None" "\<lambda>_. None"
proof unfold_locales
  fix s1 s2 :: sw_state assume "sw_var_of s1 = sw_var_of s2"
  from fun_cong[OF this, of "''x''"] fun_cong[OF this, of "''y''"] show "s1 = s2" by (simp add: sw_var_of_def prod_eq_iff)
qed (auto simp: sw_out sw_var_of_def)

(* モニターは、いつも真を返し、x だけを読むと宣言する。
   探索は、初期状態で SetY だけを調べるので、x だけが真の状態 (True, False) を記録しない。 *)
definition sw_nodes :: "(sw_state \<times> unit) set" where
  "sw_nodes = {((False, False), ()), ((False, True), ()), ((True, True), ())}"

(* 記録した順の番号と、1本だけ調べる辺。 *)
fun sw_order :: "sw_state \<times> unit \<Rightarrow> nat" where "sw_order ((x, y), _) = of_bool x + of_bool y"
fun sw_alone :: "sw_state \<times> unit \<Rightarrow> sw_edge option" where "sw_alone (s, _) = (if s = (False, False) then Some SetY else None)"

lemma sw_takes: "sw_steps.takes s (e, b) s' \<longleftrightarrow>
    e = SetX \<and> b = Visible set_x \<and> \<not> fst s \<and> s' = (True, snd s) \<or> e = SetY \<and> b = Visible set_y \<and> \<not> snd s \<and> s' = (fst s, True)"
  by (cases e) (auto simp: sw_steps.takes_def sw_out)

lemma sw_before: "sw_hinted.runs_before s SetY {SetX}"
  by (auto simp: sw_hinted.runs_before_def sw_takes sw_out)

lemma sw_true: "fst (feed (\<lambda>_ _ _. (True, ())) (True, ()) w)" for w :: "(sw_edge, sw_event, sw_state) path"
  by (induction w) auto

interpretation sw_search: reduced_search "\<lambda>_. ''on''" sw_edges SwStart sw_name sw_is_event UNIV
    "\<lambda>_. Leaf 0" "[(False, False)]" sw_events sw_guard sw_leaves sw_trans sw_var_of sw_hint sw_hint "\<lambda>_. None" "\<lambda>_. None"
    "\<lambda>_. (True, ())" "\<lambda>_ _ _. (True, ())" "[''x'']" "{''x'', ''y''}" sw_nodes
    sw_order sw_alone
proof unfold_locales
  show "fst (feed (\<lambda>_ _ _. (True, ())) (True, ()) w) = fst (feed (\<lambda>_ _ _. (True, ())) (True, ()) w')"
    for w w' :: "(sw_edge, sw_event, sw_state) path" by (simp add: sw_true)
  show "finite sw_nodes" by (simp add: sw_nodes_def)
  let ?y = "((SetY, Visible set_y), (False, True)) :: (sw_edge \<times> sw_event event) \<times> sw_state"
  let ?x = "((SetX, Visible set_x), (True, True)) :: (sw_edge \<times> sw_event event) \<times> sw_state"
  show "\<exists>s w. s \<in> set [(False, False)] \<and> sw_steps.run s w \<and> end_of s w = t \<and> feed (\<lambda>_ _ _. (True, ())) (True, ()) w = (True, g)"
    if "(t, g) \<in> sw_nodes" for t g
  proof -
    from that consider "t = (False, False)" | "t = (False, True)" | "t = (True, True)" by (auto simp: sw_nodes_def)
    thus ?thesis
    proof cases
      case 1 thus ?thesis by (intro exI[of _ "(False, False)"] exI[of _ "[]"]) simp
    next
      case 2 thus ?thesis by (intro exI[of _ "(False, False)"] exI[of _ "[?y]"]) (simp add: sw_takes)
    next
      case 3 thus ?thesis by (intro exI[of _ "(False, False)"] exI[of _ "[?y, ?x]"]) (simp add: sw_takes)
    qed
  qed
  show "(\<exists>b q. sw_steps.takes t (e, b) q) \<and> (''on'', e, Some ''on'') \<in> set sw_edges \<and> set (sw_hint e) \<inter> set [''x''] = {}
      \<and> (\<exists>B. sw_hinted.runs_before t e B \<and> (\<forall>f \<in> B. sw_hinted.independent e f))"
    if "(t, g) \<in> sw_nodes" "sw_alone (t, g) = Some e" for t g e
  proof -
    have e: "e = SetY" "t = (False, False)" using that(2) by (auto split: if_splits)
    show ?thesis unfolding e using sw_before[of "(False, False)"]
      by (intro conjI exI[of _ "{SetX}"]) (simp_all add: sw_takes sw_out sw_hinted.independent_def)
  qed
  show "set (sw_hint e) \<subseteq> {''x'', ''y''}" for e by (cases e) simp_all
  show "fst (True, ()) \<and> (\<exists>r. (r, snd (True, ())) \<in> sw_nodes \<and> sw_hinted.same {''x'', ''y''} s r)"
    if "s \<in> set [(False, False)]" for s using that by (intro conjI exI[of _ s]) (simp_all add: sw_nodes_def)
  show "fst (True, ()) \<and> (\<exists>r. (r, snd (True, ())) \<in> sw_nodes \<and> sw_hinted.same {''x'', ''y''} t' r
      \<and> (sw_alone (t, g) = Some e \<longrightarrow>
         sw_order (t, g) < sw_order (r, snd (True, ()))))"
    if n: "(t, g) \<in> sw_nodes" and h: "sw_steps.takes t (e, b) t'"
      and a: "sw_alone (t, g) = None
        \<or> sw_alone (t, g) = Some e" for t g e b t'
  proof -
    from n consider "t = (False, False)" | "t = (False, True)" | "t = (True, True)" by (auto simp: sw_nodes_def)
    thus ?thesis
    proof cases
      case 1 thus ?thesis using h a by (intro conjI exI[of _ t']) (simp_all add: sw_takes sw_nodes_def)
    next
      case 2 thus ?thesis using h by (intro conjI exI[of _ t']) (simp_all add: sw_takes sw_nodes_def)
    next
      case 3 thus ?thesis using h by (simp add: sw_takes)
    qed
  qed
qed simp_all

(* 探索が記録しない状態にも、モデルは到達する。 *)
lemma "sw_steps.run (False, False) [((SetX, Visible set_x), (True, False))]" "((True, False), ()) \<notin> sw_nodes"
  by (simp_all add: sw_takes sw_nodes_def)

(* 同じモデルの、関係しない状態変数 y の値だけが異なる状態のうち1つだけを記録する探索。
   {''x''} は関係する状態変数の集合であり、探索は、どの記録した組からもすべての遷移を調べる。 *)
definition sw_relevant_nodes :: "(sw_state \<times> unit) set" where
  "sw_relevant_nodes = {((False, False), ()), ((True, False), ())}"

interpretation sw_relevant: reduced_search "\<lambda>_. ''on''" sw_edges SwStart sw_name sw_is_event UNIV
    "\<lambda>_. Leaf 0" "[(False, False)]" sw_events sw_guard sw_leaves sw_trans sw_var_of sw_hint sw_hint "\<lambda>_. None" "\<lambda>_. None"
    "\<lambda>_. (True, ())" "\<lambda>_ _ _. (True, ())" "[''x'']" "{''x''}" sw_relevant_nodes sw_order "\<lambda>_. None"
proof unfold_locales
  show "fst (feed (\<lambda>_ _ _. (True, ())) (True, ()) w) = fst (feed (\<lambda>_ _ _. (True, ())) (True, ()) w')"
    for w w' :: "(sw_edge, sw_event, sw_state) path" by (simp add: sw_true)
  show "finite sw_relevant_nodes" by (simp add: sw_relevant_nodes_def)
  show "set (sw_hint e) \<subseteq> {''x''}" if "(p, e, Some q) \<in> set sw_edges" "p \<noteq> q \<or> set (sw_hint e) \<inter> {''x''} \<noteq> {}" for p e q
    using that by (cases e) (simp_all add: sw_out)
  show "fst (True, ()) \<and> (\<exists>r. (r, snd (True, ())) \<in> sw_relevant_nodes \<and> sw_hinted.same {''x''} s r)"
    if "s \<in> set [(False, False)]" for s using that by (intro conjI exI[of _ s]) (simp_all add: sw_relevant_nodes_def)
  show "fst (True, ()) \<and> (\<exists>r. (r, snd (True, ())) \<in> sw_relevant_nodes \<and> sw_hinted.same {''x''} t' r
      \<and> (None = Some e \<longrightarrow> sw_order (t, g) < sw_order (r, snd (True, ()))))"
    for t g e t' by (intro conjI exI[of _ "(fst t', False)"]) (simp_all add: sw_relevant_nodes_def sw_hinted.same_def sw_var_of_def)
  let ?x = "((SetX, Visible set_x), (True, False)) :: (sw_edge \<times> sw_event event) \<times> sw_state"
  show "\<exists>s w. s \<in> set [(False, False)] \<and> sw_steps.run s w \<and> end_of s w = t \<and> feed (\<lambda>_ _ _. (True, ())) (True, ()) w = (True, g)"
    if "(t, g) \<in> sw_relevant_nodes" for t g
  proof -
    from that consider "t = (False, False)" | "t = (True, False)" by (auto simp: sw_relevant_nodes_def)
    thus ?thesis
    proof cases
      case 1 thus ?thesis by (intro exI[of _ "(False, False)"] exI[of _ "[]"]) simp
    next
      case 2 thus ?thesis by (intro exI[of _ "(False, False)"] exI[of _ "[?x]"]) (simp add: sw_takes)
    qed
  qed
qed simp_all

end
