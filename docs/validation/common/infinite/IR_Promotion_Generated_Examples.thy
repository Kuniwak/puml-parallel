(* The theorems of Promotion apply to the examples of Promotion that ../finite/ir_examples.py writes (../../promotion-single and
   ../../promotion-nested), which the implementations of csdfirpromote are tested with: each example meets the assumptions of ist_promote
   under every meaning of the ISTs whose type state_id has exactly the state IDs as its values, and whose type of the instances has
   exactly the records of the state variables. The meaning of Glue_Examples is such a meaning. *)
theory IR_Promotion_Generated_Examples imports IR_Ops_Generated_Examples IR_Promotion_Examples begin

lemma single_promoted: "promote_all promotion_single = Ok promotion_single_output" by eval
lemma nested_promoted: "promote_all promotion_nested = Ok promotion_nested_output" by eval

definition single_block :: promote where "single_block = snd (hd (ir_promotes promotion_single))"
definition single_local :: local_ir where "single_local = the (p_ir single_block)"
definition nested_block :: promote where "nested_block = snd (hd (ir_promotes promotion_nested))"
definition nested_local :: local_ir where "nested_local = the (p_ir nested_block)"
definition nested_flat :: local_ir where "nested_flat = (case promote_all_local nested_local of Ok L \<Rightarrow> L | Err e \<Rightarrow> nested_local)"
definition inner_block :: promote where "inner_block = snd (hd (l_promotes nested_local))"
definition inner_local :: local_ir where "inner_local = the (p_ir inner_block)"

lemma promote_all_local_nested: "promote_all_local nested_local = Ok nested_flat"
proof -
  have "case promote_all_local nested_local of Ok m \<Rightarrow> True | Err e \<Rightarrow> False" by eval
  thus ?thesis unfolding nested_flat_def by (simp split: result.splits)
qed
lemma promote_all_local_single: "promote_all_local single_local = Ok single_local" by eval
lemma promote_all_local_inner: "promote_all_local inner_local = Ok inner_local" by eval

lemmas single_defs = single_block_def single_local_def promotion_single_def
lemmas nested_defs = nested_block_def nested_local_def inner_block_def inner_local_def promotion_nested_def

lemma single_scoped: "local_scoped single_local"
  by (auto simp: single_defs reads_own_def pattern_reads_def constrain_reads_def recv_eqs recv_keep recv_names_def)
lemma nested_scoped: "local_scoped nested_local" "local_scoped inner_local"
  by (auto simp: nested_defs reads_own_def pattern_reads_def constrain_reads_def recv_eqs recv_keep recv_names_def)

context ist_builtin begin

lemma single_ok: "nested_ok single_local"
  by (auto simp: single_defs local_ok_def local_patterns_def proper_def pattern_scoped_def scoped_def state_vars_def)
lemma inner_ok: "nested_ok inner_local"
  by (auto simp: nested_defs local_ok_def local_patterns_def proper_def pattern_scoped_def scoped_def state_vars_def)
lemma nested_local_ok: "nested_ok nested_local"
  using inner_ok by (auto simp: nested_defs local_ok_def local_patterns_def proper_def pattern_scoped_def scoped_def state_vars_def)

(* The values of the type I are the records of the state variables of each state of the local diagram L. *)
abbreviation keeps :: "local_ir \<Rightarrow> string \<Rightarrow> bool" where
  "keeps L I \<equiv> \<forall>q \<in> fst ` set (l_states L). inst_vars L q ` denotes_type (TyName I) = {\<rho>. (q, \<rho>) \<in> states_of (diagram L)}"

theorem single_applies:
  assumes "denotes_type (TyName ''state_id'') = range state_value" "keeps single_local ''Receipt''"
  shows "ist_promote denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post denotes is_true pair state_value member_value lookup
    single_block single_local (TyName ''state_id'') (TyName ''Receipt'') (the (map_of (ir_states promotion_single) ''running'')) promotion_single promotion_single_output ''runningReceipts''"
proof -
  have a: "promote_with_local_ir single_block (Some single_local) = single_block" "p_item_type single_block = TyName ''Receipt''"
    "promotion_single\<lparr>ir_promotes := flat_inner (ir_promotes promotion_single)\<rparr> = promotion_single" by eval+
  show ?thesis
  proof (rule promote_all_applies[OF single_promoted _ _ _ single_ok single_scoped promote_all_local_single, where p = single_block and Q = "TyName ''state_id''" and j = "''runningReceipts''", unfolded a], goal_cases)
    case 12 show ?case by (rule assms(1))
  next
    case (13 q) thus ?case using assms(2) by blast
  qed (auto simp: single_defs receives_declared_def constrain_scoped_def scoped_def)
qed

(* The outer Promotion, whose local diagram is the flat one, and the inner Promotion, which gives the flat one. *)
theorem nested_applies:
  assumes "denotes_type (TyName ''state_id'') = range state_value" "keeps inner_local ''Box''" "keeps nested_flat ''Shelf''"
  shows "ist_promote denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post denotes is_true pair state_value member_value lookup
      (promote_with_local_ir nested_block (Some nested_flat)) nested_flat (TyName ''state_id'') (TyName ''Shelf'') (the (map_of (ir_states promotion_nested) ''running''))
      (promotion_nested\<lparr>ir_promotes := flat_inner (ir_promotes promotion_nested)\<rparr>) promotion_nested_output ''runningShelves''"
    "ist_promote denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post denotes is_true pair state_value member_value lookup
      inner_block inner_local (TyName ''state_id'') (TyName ''Box'') (the (map_of (l_states nested_local) ''open'')) (opened nested_local) (diagram nested_flat) ''openBoxes''"
proof -
  have a: "promote_with_local_ir inner_block (Some inner_local) = inner_block" "p_item_type inner_block = TyName ''Box''"
    "(opened nested_local)\<lparr>ir_promotes := flat_inner (ir_promotes (opened nested_local))\<rparr> = opened nested_local" by eval+
  have i: "p_item_type nested_block = TyName ''Shelf''" by eval
  have s: "l_states nested_flat = [(''open'', the (map_of (l_states nested_local) ''open''))]" by eval
  show "ist_promote denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post denotes is_true pair state_value member_value lookup
      (promote_with_local_ir nested_block (Some nested_flat)) nested_flat (TyName ''state_id'') (TyName ''Shelf'') (the (map_of (ir_states promotion_nested) ''running''))
      (promotion_nested\<lparr>ir_promotes := flat_inner (ir_promotes promotion_nested)\<rparr>) promotion_nested_output ''runningShelves''"
  proof (rule promote_all_applies[OF nested_promoted _ _ _ nested_local_ok nested_scoped(1) promote_all_local_nested, where p = nested_block and Q = "TyName ''state_id''" and j = "''runningShelves''", unfolded i], goal_cases)
    case 12 show ?case by (rule assms(1))
  next
    case (13 q) thus ?case using assms(3) by blast
  qed (auto simp: s nested_defs receives_declared_def constrain_scoped_def scoped_def)
  show "ist_promote denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post denotes is_true pair state_value member_value lookup
      inner_block inner_local (TyName ''state_id'') (TyName ''Box'') (the (map_of (l_states nested_local) ''open'')) (opened nested_local) (diagram nested_flat) ''openBoxes''"
  proof (rule promote_all_applies[OF promote_all_local_promote[OF promote_all_local_nested] _ _ _ inner_ok nested_scoped(2) promote_all_local_inner, where p = inner_block and Q = "TyName ''state_id''" and j = "''openBoxes''", unfolded a], goal_cases)
    case 12 show ?case by (rule assms(1))
  next
    case (13 q) thus ?case using assms(2) by blast
  qed (auto simp: opened_def diagram_def nested_defs receives_declared_def constrain_scoped_def scoped_def)
qed

end

section \<open>The meaning of Glue_Examples is such a meaning\<close>

lemma single_keeps: "vals.keeps single_local ''Receipt''"
proof
  fix q assume q: "q \<in> fst ` set (l_states single_local)"
  show "vals.inst_vars single_local q ` type_values (TyName ''Receipt'') = {\<rho>. (q, \<rho>) \<in> vals.states_of (diagram single_local)}"
    by (rule one_var_records[OF _ q, where y = "''amount''" and t = nat_type]) (use q in \<open>auto simp: single_defs state_vars_def\<close>)
qed

lemma inner_keeps: "vals.keeps inner_local ''Box''"
proof
  fix q assume q: "q \<in> fst ` set (l_states inner_local)"
  show "vals.inst_vars inner_local q ` type_values (TyName ''Box'') = {\<rho>. (q, \<rho>) \<in> vals.states_of (diagram inner_local)}"
    by (rule one_var_records[OF _ q, where y = "''weight''" and t = nat_type]) (use q in \<open>auto simp: nested_defs state_vars_def\<close>)
qed

lemma nested_flat_states: "l_states nested_flat =
    [(''open'', \<lparr>st_name = ''Open'', st_parent = None, st_vars = [(''boxes'', TyDict (TyName ''BoxId'') (TyTuple (TyName ''state_id'') (TyName ''Box'')))]\<rparr>)]"
  by eval

lemma nested_keeps: "vals.keeps nested_flat ''Shelf''"
proof
  fix q assume q: "q \<in> fst ` set (l_states nested_flat)"
  show "vals.inst_vars nested_flat q ` type_values (TyName ''Shelf'') = {\<rho>. (q, \<rho>) \<in> vals.states_of (diagram nested_flat)}"
    by (rule one_var_records[OF _ q, where y = "''boxes''" and t = "TyDict (TyName ''BoxId'') (TyTuple (TyName ''state_id'') (TyName ''Box''))"])
      (use q in \<open>auto simp: nested_flat_states state_vars_def\<close>)
qed

lemma state_ids: "type_values (TyName ''state_id'') = range State" by simp

lemmas single_applies = vals.single_applies[OF state_ids single_keeps]
lemmas nested_applies = vals.nested_applies[OF state_ids inner_keeps nested_keeps]

end
