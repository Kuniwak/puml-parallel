(* The assumptions of ist_promote and ist_syncs can be met: a diagram of receipts, whose local diagram creates, reports, changes and removes
   a receipt, with a constrain on its creation, under the meaning of Glue_Examples. The later sections add diagrams with a sync, with a
   dictionary that moves in two states, and with a nested promote. *)
theory IR_Promotion_Examples imports Glue_Render_Examples begin

abbreviation nat_type :: ty where "nat_type \<equiv> TyName ''nat''"
abbreviation dict_ty :: ty where "dict_ty \<equiv> TyDict nat_type (TyTuple (TyName ''state_id'') (TyName ''Receipt''))"
abbreviation named_edge :: "string \<Rightarrow> IR_Spec.edge_name" where "named_edge n \<equiv> Written [] n [] []"

definition receipt :: local_ir where
  "receipt = Local
     [(''pending'', \<lparr>st_name = ''Pending'', st_parent = None, st_vars = [(''amount'', nat_type)]\<rparr>),
      (''accepted'', \<lparr>st_name = ''Accepted'', st_parent = None, st_vars = [(''amount'', nat_type)]\<rparr>)]
     [(''arrive'', nat_type), (''report'', nat_type)]
     [\<lparr>ls_name = named_edge ''arrive'', ls_dst = ''pending'', ls_pattern = Recv ''arrive'' ''v'', ls_guard = Conj [],
        ls_post = Equal (PostVar ''amount'') (RecvVar ''v'')\<rparr>]
     [\<lparr>e_name = named_edge ''accept'', e_src = ''pending'', e_dst = ''accepted'', e_pattern = EvName ''accept'',
        e_guard = Conj [], e_post = keep_var ''amount'', e_reads = [''amount''], e_writes = [''amount'']\<rparr>,
      \<lparr>e_name = named_edge ''report'', e_src = ''accepted'', e_dst = ''accepted'', e_pattern = Send ''report'' (PreVar ''amount''),
        e_guard = Conj [], e_post = keep_var ''amount'', e_reads = [''amount''], e_writes = [''amount'']\<rparr>,
      \<lparr>e_name = named_edge ''change'', e_src = ''pending'', e_dst = ''pending'', e_pattern = event_pattern_t.Tau None,
        e_guard = Conj [], e_post = Conjoin [], e_reads = [''amount''], e_writes = [''amount'']\<rparr>]
     [\<lparr>le_name = named_edge ''remove'', le_src = ''accepted'', le_pattern = EvName ''remove'', le_guard = Conj []\<rparr>]
     [] []"

(* The constrain lets a receipt arrive only with an amount that equals its key. *)
definition receipts :: promote where
  "receipts = Promote ''running'' ''receipts'' ''k'' nat_type (TyName ''Receipt'') (Some receipt)
     [(CBind ''arrive'' ''q'', Equal (RecvVar ''q'') (RecvVar ''k''))]"

definition running :: state where "running = \<lparr>st_name = ''Running'', st_parent = None, st_vars = [(''receipts'', dict_ty)]\<rparr>"

definition shop :: ir where
  "shop = \<lparr>ir_states = [(''running'', running), (''lifted'', \<lparr>st_name = ''receipts'', st_parent = Some ''running'', st_vars = []\<rparr>)],
     ir_channels = [], ir_start = \<lparr>s_name = named_edge ''start'', s_dst = ''running'', s_post = Conjoin []\<rparr>,
     ir_edges = [\<lparr>e_name = named_edge ''wait'', e_src = ''running'', e_dst = ''running'', e_pattern = EvName ''wait'', e_guard = Conj [],
                  e_post = keep_var ''receipts'', e_reads = [''receipts''], e_writes = [''receipts'']\<rparr>],
     ir_ends = [], ir_promotes = [(''lifted'', receipts)], ir_syncs = []\<rparr>"

definition promoted :: ir where "promoted = (case promote_all shop of Ok m \<Rightarrow> m | Err e \<Rightarrow> shop)"

lemma promote_all_shop: "promote_all shop = Ok promoted"
proof -
  have "case promote_all shop of Ok m \<Rightarrow> True | Err e \<Rightarrow> False" by eval
  thus ?thesis unfolding promoted_def by (simp split: result.splits)
qed

(* The diagram meets the premises of promote_all_render_correct (Glue_Operand_Proofs): the last section draws its conclusion. *)
lemma shop_scoped: "ir_locals_scoped shop"
  by (simp add: ir_locals_scoped_def shop_def receipts_def receipt_def reads_own_def pattern_reads_def constrain_reads_def recv_eqs recv_keep)
lemma shop_free: "distinct (map fst (ir_states shop))" "ir_capture_free shop" by eval+

(* The shop meets operand (IR_Operand_Proofs), and so does the result of its promote: a further operation can take it. *)
lemma shop_operand: "vals.operand shop"
  by (simp add: vals.operand_def vals.typed_iff vals.receives_declared_def vals.literals_constant_def ir_scoped_def scoped_exprs recv_names_simps recv_keep vals.simple_events shop_def)
lemma "vals.operand promoted" by (rule vals.promote_all_operand[OF shop_operand shop_scoped promote_all_shop])

lemma receipt_parts: "l_states receipt = [(''pending'', \<lparr>st_name = ''Pending'', st_parent = None, st_vars = [(''amount'', nat_type)]\<rparr>),
      (''accepted'', \<lparr>st_name = ''Accepted'', st_parent = None, st_vars = [(''amount'', nat_type)]\<rparr>)]"
  "l_channels receipt = [(''arrive'', nat_type), (''report'', nat_type)]"
  by (simp_all add: receipt_def)

lemma amount: "q \<in> {''pending'', ''accepted''} \<Longrightarrow> state_vars (l_states receipt) q = [''amount'']"
  by (auto simp: receipt_parts state_vars_def)

(* A local diagram each of whose states has the one variable y, of the type t: its states, and the records that a dictionary keeps for them. *)
lemma one_var_states:
  assumes v: "\<forall>(q, st) \<in> set (l_states L). st_vars st = [(y, t)]"
  shows "(q, \<rho>) \<in> vals.states_of (diagram L) \<longleftrightarrow> q \<in> fst ` set (l_states L) \<and> (\<exists>v \<in> type_values t. \<rho> = [y \<mapsto> v])"
proof -
  let ?P = "dom \<rho> = {y} \<and> (\<exists>v \<in> type_values t. \<rho> y = Some v)"
  have v': "st_vars st = [(y, t)]" if "(q, st) \<in> set (l_states L)" for q st using v that by blast
  have p: "?P \<longleftrightarrow> (\<exists>v \<in> type_values t. \<rho> = [y \<mapsto> v])" by (auto simp: dom_eq_singleton_conv)
  have "(q, \<rho>) \<in> vals.states_of (diagram L) \<longleftrightarrow> (\<exists>st. (q, st) \<in> set (l_states L) \<and> dom \<rho> = fst ` set (st_vars st) \<and>
      (\<forall>(y, t) \<in> set (st_vars st). \<exists>v \<in> type_values t. \<rho> y = Some v))"
    unfolding ir_model_base.StateSpace_def by (simp add: diagram_def)
  also have "\<dots> \<longleftrightarrow> (\<exists>st. (q, st) \<in> set (l_states L) \<and> ?P)" by (rule ex_cong1) (rule conj_cong[OF refl], simp add: v')
  also have "\<dots> \<longleftrightarrow> q \<in> fst ` set (l_states L) \<and> (\<exists>v \<in> type_values t. \<rho> = [y \<mapsto> v])" unfolding p[symmetric] by force
  finally show ?thesis .
qed

lemma one_var_records:
  assumes v: "\<forall>(q, st) \<in> set (l_states L). st_vars st = [(y, t)]" and q: "q \<in> fst ` set (l_states L)"
    and I: "type_values I = records (type_values t)" and n: "state_vars (l_states L) q = [y]"
  shows "vals.inst_vars L q ` type_values I = {\<rho>. (q, \<rho>) \<in> vals.states_of (diagram L)}"
proof (intro equalityI subsetI)
  fix \<rho> assume "\<rho> \<in> vals.inst_vars L q ` type_values I"
  then obtain f where f: "range f \<subseteq> type_values t" "\<rho> = vals.inst_vars L q (Record f)" unfolding I by auto
  have "\<rho> = [y \<mapsto> f y]" unfolding f(2) vals.inst_vars_def n by (rule ext) simp
  moreover have "f y \<in> type_values t" using f(1) by blast
  ultimately show "\<rho> \<in> {\<rho>. (q, \<rho>) \<in> vals.states_of (diagram L)}" using q unfolding one_var_states[OF v] by blast
next
  fix \<rho> assume "\<rho> \<in> {\<rho>. (q, \<rho>) \<in> vals.states_of (diagram L)}"
  then obtain v where r: "v \<in> type_values t" "\<rho> = [y \<mapsto> v]" unfolding one_var_states[OF v] by blast
  have "\<rho> = vals.inst_vars L q (Record (\<lambda>_. v))" unfolding r(2) vals.inst_vars_def n by (rule ext) simp
  moreover have "Record (\<lambda>_. v) \<in> type_values I" unfolding I using r(1) by blast
  ultimately show "\<rho> \<in> vals.inst_vars L q ` type_values I" by (rule image_eqI)
qed

lemma receipt_vars: "\<forall>(q, st) \<in> set (l_states receipt). st_vars st = [(''amount'', nat_type)]" unfolding receipt_parts by auto

lemma receipt_states: "(q, \<rho>) \<in> vals.states_of (diagram receipt) \<longleftrightarrow> q \<in> {''pending'', ''accepted''} \<and> (\<exists>n. \<rho> = [''amount'' \<mapsto> Nat n])"
  unfolding one_var_states[OF receipt_vars] by (auto simp: receipt_parts)

lemma receipt_records:
  assumes "q \<in> {''pending'', ''accepted''}"
  shows "vals.inst_vars receipt q ` type_values (TyName ''Receipt'') = {\<rho>. (q, \<rho>) \<in> vals.states_of (diagram receipt)}"
  by (rule one_var_records[OF receipt_vars _ _ amount[OF assms]]) (use assms in \<open>auto simp: receipt_parts\<close>)

lemma receipt_patterns: "set (local_patterns receipt) =
  {Recv ''arrive'' ''v'', EvName ''accept'', Send ''report'' (PreVar ''amount''), event_pattern_t.Tau None, EvName ''remove''}"
  by (auto simp: local_patterns_def receipt_def)

lemma receipt_start:
  assumes "i \<in> set (l_starts receipt)"
  shows "ls_dst i = ''pending''" "ls_pattern i = Recv ''arrive'' ''v''" "ls_guard i = Conj []" "ls_post i = Equal (PostVar ''amount'') (RecvVar ''v'')"
  using assms by (simp_all add: receipt_def)

lemma receipt_edge:
  assumes "i \<in> set (l_edges receipt)"
  shows "e_src i \<in> {''pending'', ''accepted''}" "e_dst i \<in> {''pending'', ''accepted''}" "e_guard i = Conj []" "e_post i \<in> {keep_var ''amount'', Conjoin []}"
    "e_pattern i \<in> {EvName ''accept'', Send ''report'' (PreVar ''amount''), event_pattern_t.Tau None}"
  using assms by (auto simp: receipt_def)

lemma receipt_end:
  assumes "i \<in> set (l_ends receipt)"
  shows "le_src i = ''accepted''" "le_guard i = Conj []" "le_pattern i = EvName ''remove''"
  using assms by (simp_all add: receipt_def)

lemma receipt_ids: "fst ` set (l_states receipt) = {''pending'', ''accepted''}" by (simp add: receipt_parts)

lemma sent_amount:
  assumes "(q, \<rho>) \<in> vals.states_of (diagram receipt)" "vals.sent (Send ''report'' (PreVar ''amount'')) \<rho> vo"
  shows "vals.fits (l_channels receipt) (Send ''report'' (PreVar ''amount'')) vo"
proof -
  from assms(1) obtain n where "\<rho> = [''amount'' \<mapsto> Nat n]" unfolding receipt_states by blast
  with assms(2) have "vo = Some (Nat n)" by (simp add: vals.sent_def)
  thus ?thesis by (simp add: vals.fits_def vals.carries_def receipt_parts)
qed

(* The local diagram meets the conditions of ist_local under any promote whose constrains read only what they may. *)
lemma receipt_local:
  assumes "\<And>a ys f g. (a, ys, f, g) \<in> set cons \<Longrightarrow> vals.constrain_scoped (a # oks ys (constrain_name f)) us (f, g)"
  shows "ist_local type_values val_literal val_send val_leaf Leaf val_post (\<lambda>e m r s. ev m r s e) true Pair State record_field dict_lookup
    receipt (TyName ''state_id'') (TyName ''Receipt'') us cons oks"
proof (unfold_locales, goal_cases)
  case (3 q) hence "q \<in> {''pending'', ''accepted''}" unfolding receipt_ids .
  thus ?case by (rule receipt_records)
next
  case (5 ev c) thus ?case unfolding receipt_patterns by (auto simp: receipt_parts)
next
  case (6 ev) thus ?case unfolding receipt_patterns by (auto simp: proper_def)
next
  case (7 i) show ?case unfolding receipt_start[OF 7] receipt_ids by (simp add: pattern_scoped_def scoped_def amount)
next
  case (8 i)
  note e = receipt_edge[OF 8]
  have "scoped xs [''amount''] [''amount''] (e_post i)" for xs using e(4) by (auto simp: scoped_def keep_var_def)
  moreover have "pattern_scoped [''amount''] (e_pattern i)" using e(5) by (auto simp: pattern_scoped_def scoped_def)
  moreover have "\<forall>\<rho> vo. (e_src i, \<rho>) \<in> vals.states_of (diagram receipt) \<longrightarrow> vals.sent (e_pattern i) \<rho> vo \<longrightarrow> pattern_field (inner_pattern (e_pattern i)) \<noteq> None \<longrightarrow>
      recv_vars_of (e_pattern i) = [] \<longrightarrow> vals.fits (l_channels receipt) (e_pattern i) vo"
    using e(5) sent_amount[of "e_src i"] by (elim insertE emptyE) simp_all
  ultimately show ?case unfolding receipt_ids amount[OF e(1)] amount[OF e(2)] e(3) using e(1,2) by (simp add: scoped_def)
next
  case (9 i) show ?case unfolding receipt_end[OF 9] receipt_ids by (simp add: pattern_scoped_def scoped_def)
next
  case (10 a ys f g) thus ?case by (rule assms)
qed (simp_all add: receipt_def subset_iff)

interpretation shop: ist_promote type_values val_literal val_send val_leaf Leaf val_post "\<lambda>e m r s. ev m r s e" true Pair State record_field dict_lookup
  receipts receipt "TyName ''state_id''" "TyName ''Receipt''" running shop promoted "''lifted''"
proof (rule ist_promote.intro)
  show "ist_local type_values val_literal val_send val_leaf Leaf val_post (\<lambda>e m r s. ev m r s e) true Pair State record_field dict_lookup
    receipt (TyName ''state_id'') (TyName ''Receipt'') (map fst (st_vars running)) (map (\<lambda>(f, g). (p_id_param receipts, [], f, g)) (p_constrains receipts)) (\<lambda>_ _. [])"
    by (rule receipt_local) (simp add: receipts_def vals.constrain_scoped_def scoped_def)
qed (unfold_locales, rule promote_all_shop, simp_all add: vals.receives_declared_def shop_def receipts_def running_def receipt_def)

section \<open>sync をもつ図\<close>

(* The assumptions of ist_syncs can be met: two dictionaries of receipts whose arrivals are synced, so that one receipt of each
   arrives at the same time with the same amount. The constrain on sold reads the key of bought too: the two keys are equal. *)
definition ledgers :: "dict_name \<Rightarrow> promote" where
  "ledgers d = Promote ''running'' d (if d = ''sold'' then ''k'' else ''b'') nat_type (TyName ''Receipt'') (Some receipt)
     (if d = ''sold'' then [(CBind ''arrive'' ''q'', Equal (RecvVar ''k'') (RecvVar ''b''))] else [])"

definition ledger_block :: "dict_name \<Rightarrow> state_id" where "ledger_block d = ''lifted_'' @ d"

definition trading :: state where
  "trading = \<lparr>st_name = ''Running'', st_parent = None, st_vars = [(''sold'', dict_ty), (''bought'', dict_ty)]\<rparr>"

definition market :: ir where
  "market = \<lparr>ir_states = (''running'', trading) # map (\<lambda>d. (ledger_block d, \<lparr>st_name = d, st_parent = Some ''running'', st_vars = []\<rparr>)) [''sold'', ''bought''],
     ir_channels = [], ir_start = \<lparr>s_name = named_edge ''start'', s_dst = ''running'', s_post = Conjoin []\<rparr>,
     ir_edges = [], ir_ends = [], ir_promotes = map (\<lambda>d. (ledger_block d, ledgers d)) [''sold'', ''bought''],
     ir_syncs = [(''arrive'', [''sold'', ''bought''])]\<rparr>"

definition traded :: ir where "traded = (case promote_all market of Ok m \<Rightarrow> m | Err e \<Rightarrow> market)"

lemma promote_all_market: "promote_all market = Ok traded"
proof -
  have "case promote_all market of Ok m \<Rightarrow> True | Err e \<Rightarrow> False" by eval
  thus ?thesis unfolding traded_def by (simp split: result.splits)
qed

(* The channel of the synced event holds the key of each dictionary and the amount, nested in the order of the sync. *)
lemma traded_channel: "(''arrive'', TyTuple nat_type (TyTuple nat_type nat_type)) \<in> set (ir_channels traded)" by eval

(* The constrain of sold, which reads the key of the synced dictionary, meets the premise of promote_all_render_correct. *)
lemma market_scoped: "ir_locals_scoped market"
  by (simp add: ir_locals_scoped_def market_def ledgers_def receipt_def reads_own_def pattern_reads_def constrain_reads_def sync_keys_def other_dict_id_params_def recv_eqs recv_keep)
lemma "distinct (map fst (ir_states market)) \<and> ir_capture_free market" by eval
lemma market_operand: "vals.operand market"
  by (simp add: vals.operand_def vals.typed_iff vals.receives_declared_def vals.literals_constant_def ir_scoped_def recv_names_simps market_def ledger_block_def)
lemma "vals.operand traded" by (rule vals.promote_all_operand[OF market_operand market_scoped promote_all_market])

interpretation market: ist_syncs type_values val_literal val_send val_leaf Leaf val_post "\<lambda>e m r s. ev m r s e" true Pair State record_field dict_lookup
  ledgers "\<lambda>_. receipt" "\<lambda>_. TyName ''state_id''" "\<lambda>_. TyName ''Receipt''" trading ledger_block "''running''" "[''sold'', ''bought'']" market traded
proof (rule ist_syncs.intro[OF ist_dicts.intro[OF vals.ist_builtin_axioms ist_dicts_axioms.intro] ist_syncs_axioms.intro], goal_cases)
  case (1 d) show ?case by (rule receipt_local) (auto simp: dict_constrains_def ledgers_def vals.constrain_scoped_def scoped_def sync_keys_def other_dict_id_params_def market_def split: if_splits)
next
  case 3 show ?case by (rule promote_all_market)
qed (auto simp: vals.receives_declared_def market_def dict_local_ir_def ledgers_def ledger_block_def trading_def receipt_def split: if_splits)

section \<open>同じ辞書を2つの親の状態で動かす図\<close>

(* The dictionary sold moves in two states, running and closing. The local diagram is written in the block of running and the constrain in
   the block of closing: the constrain restricts the arrivals in both states, under the ID parameter j of the block it is written in. *)
definition sold_running :: promote where
  "sold_running = Promote ''running'' ''sold'' ''k'' nat_type (TyName ''Receipt'') (Some receipt) []"
definition sold_closing :: promote where
  "sold_closing = Promote ''closing'' ''sold'' ''j'' nat_type (TyName ''Receipt'') None [(CBind ''arrive'' ''q'', Equal (RecvVar ''q'') (RecvVar ''j''))]"

definition selling :: "string \<Rightarrow> state" where "selling n = \<lparr>st_name = n, st_parent = None, st_vars = [(''sold'', dict_ty)]\<rparr>"

definition depot :: ir where
  "depot = \<lparr>ir_states = [(''running'', selling ''Running''), (''closing'', selling ''Closing''),
       (''in_running'', \<lparr>st_name = ''sold'', st_parent = Some ''running'', st_vars = []\<rparr>),
       (''in_closing'', \<lparr>st_name = ''sold'', st_parent = Some ''closing'', st_vars = []\<rparr>)],
     ir_channels = [], ir_start = \<lparr>s_name = named_edge ''start'', s_dst = ''running'', s_post = Conjoin []\<rparr>,
     ir_edges = [\<lparr>e_name = named_edge ''close'', e_src = ''running'', e_dst = ''closing'', e_pattern = EvName ''close'', e_guard = Conj [],
                  e_post = keep_var ''sold'', e_reads = [''sold''], e_writes = [''sold'']\<rparr>],
     ir_ends = [], ir_promotes = [(''in_running'', sold_running), (''in_closing'', sold_closing)], ir_syncs = []\<rparr>"

definition stored :: ir where "stored = (case promote_all depot of Ok m \<Rightarrow> m | Err e \<Rightarrow> depot)"

lemma promote_all_depot: "promote_all depot = Ok stored"
proof -
  have "case promote_all depot of Ok m \<Rightarrow> True | Err e \<Rightarrow> False" by eval
  thus ?thesis unfolding stored_def by (simp split: result.splits)
qed

lemma depot_local:
  "ist_local type_values val_literal val_send val_leaf Leaf val_post (\<lambda>e m r s. ev m r s e) true Pair State record_field dict_lookup
    receipt (TyName ''state_id'') (TyName ''Receipt'') (map fst (st_vars (selling n))) (dict_constrains (ir_promotes depot) ''sold'') (\<lambda>ys. sync_keys (ir_syncs depot) ys ''sold'')"
  by (rule receipt_local) (auto simp: dict_constrains_def sold_running_def sold_closing_def vals.constrain_scoped_def scoped_def sync_keys_def depot_def)

lemmas depot_defs = vals.receives_declared_def depot_def dict_local_ir_def sold_running_def sold_closing_def selling_def receipt_def

interpretation depot_running: ist_syncs type_values val_literal val_send val_leaf Leaf val_post "\<lambda>e m r s. ev m r s e" true Pair State record_field dict_lookup
  "\<lambda>_. sold_running" "\<lambda>_. receipt" "\<lambda>_. TyName ''state_id''" "\<lambda>_. TyName ''Receipt''" "selling ''Running''" "\<lambda>_. ''in_running''" "''running''" "[''sold'']" depot stored
proof (rule ist_syncs.intro[OF ist_dicts.intro[OF vals.ist_builtin_axioms ist_dicts_axioms.intro] ist_syncs_axioms.intro], goal_cases)
  case (1 d) thus ?case using depot_local by simp
next
  case 3 show ?case by (rule promote_all_depot)
qed (auto simp: depot_defs split: if_splits)

interpretation depot_closing: ist_syncs type_values val_literal val_send val_leaf Leaf val_post "\<lambda>e m r s. ev m r s e" true Pair State record_field dict_lookup
  "\<lambda>_. sold_closing" "\<lambda>_. receipt" "\<lambda>_. TyName ''state_id''" "\<lambda>_. TyName ''Receipt''" "selling ''Closing''" "\<lambda>_. ''in_closing''" "''closing''" "[''sold'']" depot stored
proof (rule ist_syncs.intro[OF ist_dicts.intro[OF vals.ist_builtin_axioms ist_dicts_axioms.intro] ist_syncs_axioms.intro], goal_cases)
  case (1 d) thus ?case using depot_local by simp
next
  case 3 show ?case by (rule promote_all_depot)
qed (auto simp: depot_defs split: if_splits)

(* The constrain written in closing holds in running too: an arrival carries its key as the amount. *)
lemma "depot_running.may ''sold'' ks r k (Recv ''arrive'' ''v'') (Some u) \<Longrightarrow> u = k"
  unfolding depot_running.may_def
  by (auto simp: dict_constrains_def depot_def sold_running_def sold_closing_def other_dict_id_params_def dict_keys_by_id_param_def vals.guard_holds_def)

section \<open>入れ子の Promotion\<close>

(* A mall moves shops, and each shop moves receipts. The local diagram of the shops, stall, is the diagram depot with an edge that opens a
   shop: its dictionary of receipts moves in two states. *)
definition stall :: local_ir where
  "stall = Local (ir_states depot) [] [\<lparr>ls_name = named_edge ''open'', ls_dst = ''running'', ls_pattern = EvName ''open'', ls_guard = Conj [], ls_post = Conjoin []\<rparr>]
     (ir_edges depot) [] (ir_promotes depot) []"

definition mall_block :: promote where
  "mall_block = Promote ''mall'' ''shops'' ''s'' nat_type (TyName ''Shop'') (Some stall) []"

definition trade :: state where
  "trade = \<lparr>st_name = ''Mall'', st_parent = None, st_vars = [(''shops'', TyDict nat_type (TyTuple (TyName ''state_id'') (TyName ''Shop'')))]\<rparr>"

definition mall :: ir where
  "mall = \<lparr>ir_states = [(''mall'', trade), (''in_mall'', \<lparr>st_name = ''shops'', st_parent = Some ''mall'', st_vars = []\<rparr>)],
     ir_channels = [], ir_start = \<lparr>s_name = named_edge ''start'', s_dst = ''mall'', s_post = Conjoin []\<rparr>,
     ir_edges = [], ir_ends = [], ir_promotes = [(''in_mall'', mall_block)], ir_syncs = []\<rparr>"

definition flat_stall :: local_ir where "flat_stall = (case promote_all_local stall of Ok L \<Rightarrow> L | Err e \<Rightarrow> stall)"
definition busy_mall :: ir where "busy_mall = (case promote_all mall of Ok m \<Rightarrow> m | Err e \<Rightarrow> mall)"

lemma promote_all_local_stall: "promote_all_local stall = Ok flat_stall"
proof -
  have "case promote_all_local stall of Ok m \<Rightarrow> True | Err e \<Rightarrow> False" by eval
  thus ?thesis unfolding flat_stall_def by (simp split: result.splits)
qed

lemma promote_all_mall: "promote_all mall = Ok busy_mall"
proof -
  have "case promote_all mall of Ok m \<Rightarrow> True | Err e \<Rightarrow> False" by eval
  thus ?thesis unfolding busy_mall_def by (simp split: result.splits)
qed

lemmas mall_defs = stall_def depot_def sold_running_def sold_closing_def selling_def

(* The conditions of promote_all_local_local on the local diagram as written, not on the flat one. *)
lemma stall_scoped: "local_scoped stall"
  by (simp add: mall_defs receipt_def reads_own_def pattern_reads_def constrain_reads_def recv_eqs recv_keep)

lemma stall_ok: "vals.nested_ok stall"
proof -
  have r: "vals.local_ok receipt" by (rule vals.local_local_ok[OF depot_local])
  hence n: "vals.nested_ok receipt" unfolding receipt_def by simp
  have "vals.local_ok stall"
    by (auto simp: vals.local_ok_def mall_defs local_patterns_def proper_def pattern_scoped_def scoped_def state_vars_def keep_var_def)
  thus ?thesis using n by (auto simp: mall_defs state_vars_def vars_eqs)
qed

lemma flat_ok: "vals.local_ok flat_stall" by (rule vals.promote_all_local_local[OF stall_ok stall_scoped promote_all_local_stall])

lemma flat_states: "l_states flat_stall = [(''running'', selling ''Running''), (''closing'', selling ''Closing'')]" by eval

lemma flat_vars: "\<forall>(q, st) \<in> set (l_states flat_stall). st_vars st = [(''sold'', dict_ty)]" unfolding flat_states selling_def by auto

lemma flat_local:
  "ist_local type_values val_literal val_send val_leaf Leaf val_post (\<lambda>e m r s. ev m r s e) true Pair State record_field dict_lookup
    flat_stall (TyName ''state_id'') (TyName ''Shop'') us [] oks"
proof (rule vals.local_ok_local[OF flat_ok], goal_cases)
  case (3 q)
  have "state_vars (l_states flat_stall) q = [''sold'']" using 3 unfolding flat_states by (auto simp: state_vars_def selling_def)
  moreover have "type_values (TyName ''Shop'') = records (type_values dict_ty)" by simp
  ultimately show ?case by (intro one_var_records[OF flat_vars 3])
qed auto

(* The inner Promotion: the flat local diagram is the diagram that promote gives for the local diagram as written. *)
interpretation inner_running: ist_syncs type_values val_literal val_send val_leaf Leaf val_post "\<lambda>e m r s. ev m r s e" true Pair State record_field dict_lookup
  "\<lambda>_. sold_running" "\<lambda>_. receipt" "\<lambda>_. TyName ''state_id''" "\<lambda>_. TyName ''Receipt''" "selling ''Running''" "\<lambda>_. ''in_running''" "''running''" "[''sold'']"
  "opened stall" "diagram flat_stall"
proof (rule ist_syncs.intro[OF ist_dicts.intro[OF vals.ist_builtin_axioms ist_dicts_axioms.intro] ist_syncs_axioms.intro], goal_cases)
  case (1 d) thus ?case using depot_local by (simp add: opened_def stall_def depot_def)
next
  case 3 show ?case by (rule promote_all_local_promote[OF promote_all_local_stall])
qed (auto simp: depot_defs opened_def stall_def diagram_def split: if_splits)

(* The outer Promotion: the same theorems speak of the mall whose shops are given by the flat local diagram. *)
abbreviation flat_block :: promote where "flat_block \<equiv> promote_with_local_ir mall_block (Some flat_stall)"

lemma flat_mall: "flat_inner (ir_promotes mall) = [(''in_mall'', flat_block)]"
  by (simp add: flat_inner_def mall_def mall_block_def promote_all_local_stall)

lemma mall_parts: "ir_states mall = [(''mall'', trade), (''in_mall'', \<lparr>st_name = ''shops'', st_parent = Some ''mall'', st_vars = []\<rparr>)]"
  "ir_channels mall = []" "ir_syncs mall = []" "original_fieldless_names mall = []" "ir_edges mall = []" "ir_ends mall = []" "s_dst (ir_start mall) = ''mall''"
  by (simp_all add: mall_def original_fieldless_names_def fieldless_names_def)

interpretation outer: ist_syncs type_values val_literal val_send val_leaf Leaf val_post "\<lambda>e m r s. ev m r s e" true Pair State record_field dict_lookup
  "\<lambda>_. flat_block" "\<lambda>_. flat_stall" "\<lambda>_. TyName ''state_id''" "\<lambda>_. TyName ''Shop''" trade "\<lambda>_. ''in_mall''" "''mall''" "[''shops'']"
  "mall\<lparr>ir_promotes := flat_inner (ir_promotes mall)\<rparr>" busy_mall
proof (rule ist_syncs.intro[OF ist_dicts.intro[OF vals.ist_builtin_axioms ist_dicts_axioms.intro] ist_syncs_axioms.intro], goal_cases)
  case (1 d)
  have "dict_constrains (flat_inner (ir_promotes mall)) d = []" unfolding flat_mall by (simp add: dict_constrains_def mall_block_def promote_with_local_ir_def)
  thus ?case using flat_local by simp
next
  case 3 show ?case by (rule promote_all_flat_inner[OF promote_all_mall])
next
  case (6 i p L) thus ?case using promote_all_local_plain[OF promote_all_local_stall] by (auto simp: flat_mall with_ir_simps)
qed (auto simp: flat_mall mall_parts mall_block_def trade_def dict_local_ir_def promote_with_local_ir_def vals.receives_declared_def split: if_splits)

section \<open>The results with names_in_ist written as they are spelled\<close>

lemmas locals_renderable_defs = vals.ir_locals_renderable_def ir_locals_within_def flat_within_def pattern_within_def constrain_within_def vars_eqs keep_var_def

lemma receipt_ok: "vals.nested_ok receipt"
  using vals.local_local_ok[OF depot_local] unfolding receipt_def by simp

(* The shop, whose constrain reads the key, and the mall, whose local diagram has a promote of its own, meet the premises of promote_all_render_correct
   for the language of Glue_Examples that writes names as they are spelled. *)
lemma shop_renderable: "ir_renderable word_parts shop" "vals.ir_locals_renderable word_parts shop"
  using receipt_ok by (simp_all add: renderable_defs locals_renderable_defs shop_def running_def receipts_def receipt_def)

lemma "lts_bisimilar (words.lang.denotes_init (render_ir spell promoted)) (words.lang.denotes_step (render_ir spell promoted))
                     (words.lang.denotes_term (render_ir spell promoted)) (vals.denotes_init promoted) (vals.denotes_step promoted) (vals.denotes_term promoted)"
  by (rule words.promote_all_render_correct[OF promote_all_shop shop_free shop_scoped shop_renderable])

lemma mall_free: "distinct (map fst (ir_states mall))" "ir_capture_free mall" by eval+
lemma mall_scoped: "ir_locals_scoped mall" using stall_scoped by (simp add: ir_locals_scoped_def mall_def mall_block_def)

lemma mall_renderable: "ir_renderable word_parts mall" "vals.ir_locals_renderable word_parts mall"
  using stall_ok by (simp_all add: renderable_defs locals_renderable_defs mall_def trade_def mall_block_def mall_defs receipt_def)

lemma "lts_bisimilar (words.lang.denotes_init (render_ir spell busy_mall)) (words.lang.denotes_step (render_ir spell busy_mall))
                     (words.lang.denotes_term (render_ir spell busy_mall)) (vals.denotes_init busy_mall) (vals.denotes_step busy_mall) (vals.denotes_term busy_mall)"
  by (rule words.promote_all_render_correct[OF promote_all_mall mall_free mall_scoped mall_renderable])

end
