(* The assumptions of ist_promote and ist_syncs can be met: a diagram of receipts, whose local diagram creates, reports, changes and removes
   a receipt, with a constrain on its creation, under the meaning of Glue_Examples. *)
theory IR_Promotion_Examples imports IR_Promotion_Sync_Proofs IR_Moves_Proofs Glue_Examples begin

abbreviation nat_type :: ty where "nat_type \<equiv> TyName ''nat''"
abbreviation dict_ty :: ty where "dict_ty \<equiv> TyDict nat_type (TyTuple (TyName ''StateID'') (TyName ''Record''))"
abbreviation named_edge :: "string \<Rightarrow> IR_Spec.edge_name" where "named_edge n \<equiv> Written [] n [] []"

definition receipt :: local_model where
  "receipt = Local
     [(''pending'', \<lparr>st_name = ''Pending'', st_parent = None, st_vars = [(''amount'', nat_type)]\<rparr>),
      (''accepted'', \<lparr>st_name = ''Accepted'', st_parent = None, st_vars = [(''amount'', nat_type)]\<rparr>)]
     [(''arrive'', nat_type), (''report'', nat_type)]
     [\<lparr>ls_name = named_edge ''arrive'', ls_dst = ''pending'', ls_pattern = Recv ''arrive'' ''v'', ls_guard = Conj [],
        ls_post = Equal (PostVar ''amount'') (RecvVar ''v'')\<rparr>]
     [\<lparr>e_name = named_edge ''accept'', e_src = ''pending'', e_dst = ''accepted'', e_pattern = EvName ''accept'',
        e_guard = Conj [], e_post = keep_var ''amount'', e_reads = [''amount''], e_writes = [''amount''], e_moves = []\<rparr>,
      \<lparr>e_name = named_edge ''report'', e_src = ''accepted'', e_dst = ''accepted'', e_pattern = Send ''report'' (PreVar ''amount''),
        e_guard = Conj [], e_post = keep_var ''amount'', e_reads = [''amount''], e_writes = [''amount''], e_moves = []\<rparr>,
      \<lparr>e_name = named_edge ''change'', e_src = ''pending'', e_dst = ''pending'', e_pattern = event_pattern_t.Tau None,
        e_guard = Conj [], e_post = Conjoin [], e_reads = [''amount''], e_writes = [''amount''], e_moves = []\<rparr>]
     [\<lparr>le_name = named_edge ''remove'', le_src = ''accepted'', le_pattern = EvName ''remove'', le_guard = Conj []\<rparr>]
     [] []"

(* The constrain lets a receipt arrive only with an amount that equals its key. *)
definition receipts :: promote where
  "receipts = Promote ''running'' ''receipts'' ''k'' nat_type (TyName ''Record'') (Some receipt)
     [(CRecv ''arrive'' ''q'', Equal (RecvVar ''q'') (RecvVar ''k''))]"

definition running :: state where "running = \<lparr>st_name = ''Running'', st_parent = None, st_vars = [(''receipts'', dict_ty)]\<rparr>"

definition shop :: model where
  "shop = \<lparr>m_states = [(''running'', running), (''lifted'', \<lparr>st_name = ''receipts'', st_parent = Some ''running'', st_vars = []\<rparr>)],
     m_channels = [], m_start = \<lparr>s_name = named_edge ''start'', s_dst = ''running'', s_post = Conjoin []\<rparr>,
     m_edges = [\<lparr>e_name = named_edge ''wait'', e_src = ''running'', e_dst = ''running'', e_pattern = EvName ''wait'', e_guard = Conj [],
                  e_post = keep_var ''receipts'', e_reads = [''receipts''], e_writes = [''receipts''], e_moves = []\<rparr>],
     m_ends = [], m_promotes = [(''lifted'', receipts)], m_syncs = []\<rparr>"

definition promoted :: model where "promoted = (case promote shop of Ok m \<Rightarrow> m | Err e \<Rightarrow> shop)"

lemma promote_shop: "promote shop = Ok promoted"
proof -
  have "case promote shop of Ok m \<Rightarrow> True | Err e \<Rightarrow> False" by eval
  thus ?thesis unfolding promoted_def by (simp split: result.splits)
qed

abbreviation val_literal :: "ist \<Rightarrow> val" where "val_literal l \<equiv> ev Map.empty Map.empty Map.empty l"
abbreviation val_send :: "ist \<Rightarrow> val env \<Rightarrow> val" where "val_send e r \<equiv> ev Map.empty r Map.empty e"
abbreviation val_leaf :: "ist \<Rightarrow> val env \<Rightarrow> val env \<Rightarrow> bool" where "val_leaf g m r \<equiv> true (ev m r Map.empty g)"
abbreviation val_post :: "ist \<Rightarrow> val env \<Rightarrow> val env \<Rightarrow> val env \<Rightarrow> bool" where "val_post p m r r' \<equiv> true (ev m r r' p)"

interpretation shop: ist_builtin type_values val_literal val_send val_leaf Leaf val_post "\<lambda>e m r s. ev m r s e" true Pair State record_field dict_lookup
  by unfold_locales (simp_all add: ir_meaning.guard_holds_def)

lemma receipt_parts: "l_states receipt = [(''pending'', \<lparr>st_name = ''Pending'', st_parent = None, st_vars = [(''amount'', nat_type)]\<rparr>),
      (''accepted'', \<lparr>st_name = ''Accepted'', st_parent = None, st_vars = [(''amount'', nat_type)]\<rparr>)]"
  "l_channels receipt = [(''arrive'', nat_type), (''report'', nat_type)]"
  by (simp_all add: receipt_def)

lemma amount: "q \<in> {''pending'', ''accepted''} \<Longrightarrow> state_vars (l_states receipt) q = [''amount'']"
  by (auto simp: receipt_parts state_vars_def)

lemma receipt_states: "(q, \<rho>) \<in> shop.states_of (diagram receipt) \<longleftrightarrow> q \<in> {''pending'', ''accepted''} \<and> (\<exists>n. \<rho> = [''amount'' \<mapsto> Nat n])"
proof -
  let ?P = "dom \<rho> = {''amount''} \<and> (\<exists>v \<in> range Nat. \<rho> ''amount'' = Some v)"
  have p: "?P \<longleftrightarrow> (\<exists>n. \<rho> = [''amount'' \<mapsto> Nat n])" by (auto simp: dom_eq_singleton_conv)
  have v: "st_vars st = [(''amount'', nat_type)]" if "(q, st) \<in> set (l_states receipt)" for st
    using that unfolding receipt_parts by auto
  have q: "(\<exists>st. (q, st) \<in> set (l_states receipt)) \<longleftrightarrow> q \<in> {''pending'', ''accepted''}" unfolding receipt_parts by auto
  have "(q, \<rho>) \<in> shop.states_of (diagram receipt) \<longleftrightarrow> (\<exists>st. (q, st) \<in> set (l_states receipt) \<and> dom \<rho> = fst ` set (st_vars st) \<and>
      (\<forall>(y, t) \<in> set (st_vars st). \<exists>v \<in> type_values t. \<rho> y = Some v))"
    unfolding ir_model_base.StateSpace_def by (simp add: diagram_def)
  also have "\<dots> \<longleftrightarrow> (\<exists>st. (q, st) \<in> set (l_states receipt) \<and> ?P)" by (rule ex_cong1) (rule conj_cong[OF refl], simp add: v)
  also have "\<dots> \<longleftrightarrow> q \<in> {''pending'', ''accepted''} \<and> (\<exists>n. \<rho> = [''amount'' \<mapsto> Nat n])" unfolding p q[symmetric] by simp
  finally show ?thesis .
qed

lemma receipt_records:
  assumes "q \<in> {''pending'', ''accepted''}"
  shows "shop.inst_vars receipt q ` type_values (TyName ''Record'') = {\<rho>. (q, \<rho>) \<in> shop.states_of (diagram receipt)}"
proof (intro equalityI subsetI)
  fix \<rho> assume "\<rho> \<in> shop.inst_vars receipt q ` type_values (TyName ''Record'')"
  then obtain f where f: "range f \<subseteq> range Nat" "\<rho> = shop.inst_vars receipt q (Record f)" by auto
  from f(1) obtain n where n: "f ''amount'' = Nat n" by blast
  have "\<rho> = [''amount'' \<mapsto> Nat n]" unfolding f(2) shop.inst_vars_def amount[OF assms] by (rule ext) (simp add: n)
  thus "\<rho> \<in> {\<rho>. (q, \<rho>) \<in> shop.states_of (diagram receipt)}" using assms receipt_states by blast
next
  fix \<rho> assume "\<rho> \<in> {\<rho>. (q, \<rho>) \<in> shop.states_of (diagram receipt)}"
  then obtain n where n: "\<rho> = [''amount'' \<mapsto> Nat n]" using receipt_states by blast
  have "\<rho> = shop.inst_vars receipt q (Record (\<lambda>_. Nat n))" unfolding n shop.inst_vars_def amount[OF assms] by (rule ext) simp
  moreover have "Record (\<lambda>_. Nat n) \<in> type_values (TyName ''Record'')" by auto
  ultimately show "\<rho> \<in> shop.inst_vars receipt q ` type_values (TyName ''Record'')" by (rule image_eqI)
qed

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
  assumes "(q, \<rho>) \<in> shop.states_of (diagram receipt)" "shop.sent (Send ''report'' (PreVar ''amount'')) \<rho> vo"
  shows "shop.fits (l_channels receipt) (Send ''report'' (PreVar ''amount'')) vo"
proof -
  from assms(1) obtain n where "\<rho> = [''amount'' \<mapsto> Nat n]" unfolding receipt_states by blast
  with assms(2) have "vo = Some (Nat n)" by (simp add: shop.sent_def)
  thus ?thesis by (simp add: shop.fits_def shop.carries_def receipt_parts)
qed

(* The local diagram meets the conditions of ist_local under any promote whose constrains read only what they may. *)
lemma receipt_local:
  assumes "\<And>h. h \<in> set (p_constrains p) \<Longrightarrow> shop.constrain_scoped (p_id_param p # oks (form_name (fst h))) us h"
  shows "ist_local type_values val_literal val_send val_leaf Leaf val_post (\<lambda>e m r s. ev m r s e) true Pair State record_field dict_lookup
    p receipt (TyName ''StateID'') (TyName ''Record'') us oks"
proof (unfold_locales, goal_cases)
  case (3 q) hence "q \<in> {''pending'', ''accepted''}" unfolding receipt_ids .
  thus ?case by (rule receipt_records)
next
  case (5 ev c) thus ?case unfolding receipt_patterns by (auto simp: receipt_parts)
next
  case (6 ev) thus ?case unfolding receipt_patterns by (auto simp: proper_def)
next
  case (7 i) show ?case unfolding receipt_start[OF 7] receipt_ids by (simp add: shop.pattern_scoped_def scoped_def amount)
next
  case (8 i)
  note e = receipt_edge[OF 8]
  have "scoped xs [''amount''] [''amount''] (e_post i)" for xs using e(4) by (auto simp: scoped_def keep_var_def)
  moreover have "shop.pattern_scoped [''amount''] (e_pattern i)" using e(5) by (auto simp: shop.pattern_scoped_def scoped_def)
  moreover have "\<forall>\<rho> vo. (e_src i, \<rho>) \<in> shop.states_of (diagram receipt) \<longrightarrow> shop.sent (e_pattern i) \<rho> vo \<longrightarrow> pattern_value (inner_pattern (e_pattern i)) \<noteq> None \<longrightarrow>
      recv_vars_of (e_pattern i) = [] \<longrightarrow> shop.fits (l_channels receipt) (e_pattern i) vo"
    using e(5) sent_amount[of "e_src i"] by (elim insertE emptyE) simp_all
  ultimately show ?case unfolding receipt_ids amount[OF e(1)] amount[OF e(2)] e(3) using e(1,2) by (simp add: scoped_def)
next
  case (9 i) show ?case unfolding receipt_end[OF 9] receipt_ids by (simp add: shop.pattern_scoped_def scoped_def)
next
  case (10 h) thus ?case by (rule assms)
qed (simp_all add: receipt_def subset_iff)

interpretation shop: ist_promote type_values val_literal val_send val_leaf Leaf val_post "\<lambda>e m r s. ev m r s e" true Pair State record_field dict_lookup
  receipts receipt "TyName ''StateID''" "TyName ''Record''" running shop promoted "''lifted''"
proof (rule ist_promote.intro)
  show "ist_local type_values val_literal val_send val_leaf Leaf val_post (\<lambda>e m r s. ev m r s e) true Pair State record_field dict_lookup
    receipts receipt (TyName ''StateID'') (TyName ''Record'') (map fst (st_vars running)) (\<lambda>_. [])"
    by (rule receipt_local) (simp add: receipts_def shop.constrain_scoped_def scoped_def)
qed (unfold_locales, rule promote_shop, simp_all add: shop.receives_declared_def shop_def receipts_def running_def receipt_def)

section \<open>sync をもつ図\<close>

(* The assumptions of ist_syncs can be met: two dictionaries of receipts whose arrivals are synced, so that one receipt of each
   arrives at the same time with the same amount. The constrain on sold reads the key of bought too: the two keys are equal. *)
definition ledgers :: "dict_name \<Rightarrow> promote" where
  "ledgers d = Promote ''running'' d (if d = ''sold'' then ''k'' else ''b'') nat_type (TyName ''Record'') (Some receipt)
     (if d = ''sold'' then [(CRecv ''arrive'' ''q'', Equal (RecvVar ''k'') (RecvVar ''b''))] else [])"

definition ledger_block :: "dict_name \<Rightarrow> state_id" where "ledger_block d = ''lifted_'' @ d"

definition trading :: state where
  "trading = \<lparr>st_name = ''Running'', st_parent = None, st_vars = [(''sold'', dict_ty), (''bought'', dict_ty)]\<rparr>"

definition market :: model where
  "market = \<lparr>m_states = (''running'', trading) # map (\<lambda>d. (ledger_block d, \<lparr>st_name = d, st_parent = Some ''running'', st_vars = []\<rparr>)) [''sold'', ''bought''],
     m_channels = [], m_start = \<lparr>s_name = named_edge ''start'', s_dst = ''running'', s_post = Conjoin []\<rparr>,
     m_edges = [], m_ends = [], m_promotes = map (\<lambda>d. (ledger_block d, ledgers d)) [''sold'', ''bought''],
     m_syncs = [(''arrive'', [''sold'', ''bought''])]\<rparr>"

definition traded :: model where "traded = (case promote market of Ok m \<Rightarrow> m | Err e \<Rightarrow> market)"

lemma promote_market: "promote market = Ok traded"
proof -
  have "case promote market of Ok m \<Rightarrow> True | Err e \<Rightarrow> False" by eval
  thus ?thesis unfolding traded_def by (simp split: result.splits)
qed

(* The channel of the synced event holds the key of each dictionary and the amount, nested in the order of the sync. *)
lemma traded_channel: "(''arrive'', TyTuple nat_type (TyTuple nat_type nat_type)) \<in> set (m_channels traded)" by eval

interpretation market: ist_syncs type_values val_literal val_send val_leaf Leaf val_post "\<lambda>e m r s. ev m r s e" true Pair State record_field dict_lookup
  ledgers "\<lambda>_. receipt" "\<lambda>_. TyName ''StateID''" "\<lambda>_. TyName ''Record''" trading ledger_block "''running''" "[''sold'', ''bought'']" market traded
proof (rule ist_syncs.intro[OF ist_dicts.intro[OF shop.ist_builtin_axioms ist_dicts_axioms.intro] ist_syncs_axioms.intro], goal_cases)
  case (1 d) show ?case by (rule receipt_local) (auto simp: ledgers_def shop.constrain_scoped_def scoped_def sync_keys_def other_keys_def market_def split: if_splits)
next
  case 3 show ?case by (rule promote_market)
qed (auto simp: shop.receives_declared_def market_def ledgers_def ledger_block_def trading_def receipt_def)

section \<open>辺が動かすインスタンス\<close>

(* The diagram of receipts meets the assumptions of promote_sound_moves, and its edges move receipts. *)
lemma "shop.sound promoted" "\<exists>e \<in> set (m_edges promoted). e_moves e \<noteq> []"
proof -
  have "drawn receipt" unfolding receipt_def
    by (rule drawn.intros) (auto simp: local_patterns_def unposted_def)
  thus "shop.sound promoted"
    by (intro shop.promote_sound_moves[OF _ _ promote_shop]) (auto simp: shop_def receipts_def)
  show "\<exists>e \<in> set (m_edges promoted). e_moves e \<noteq> []" by eval
qed

(* An edge whose e_moves takes a receipt to be pending, though the guard does not ask for it, does not meet finds. *)
lemma "\<not> shop.finds \<lparr>e_name = named_edge ''take'', e_src = ''running'', e_dst = ''running'', e_pattern = Recv ''take'' ''k'', e_guard = Conj [],
  e_post = Conjoin [], e_reads = [], e_writes = [], e_moves = [\<lparr>mv_path = [(''receipts'', RecvVar ''k'')], mv_src = Some ''pending'', mv_dst = None\<rparr>]\<rparr>"
proof
  assume "shop.finds \<lparr>e_name = named_edge ''take'', e_src = ''running'', e_dst = ''running'', e_pattern = Recv ''take'' ''k'', e_guard = Conj [],
    e_post = Conjoin [], e_reads = [], e_writes = [], e_moves = [\<lparr>mv_path = [(''receipts'', RecvVar ''k'')], mv_src = Some ''pending'', mv_dst = None\<rparr>]\<rparr>"
  from this[unfolded shop.finds_def, rule_format, of "[''k'' \<mapsto> Nat 0]" "[''receipts'' \<mapsto> Dict []]" Map.empty None]
  show False by (simp add: shop.moved_def shop.place_def)
qed

end
