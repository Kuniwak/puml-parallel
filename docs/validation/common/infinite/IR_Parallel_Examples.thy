(* The assumptions of ist_parallel (IR_Ops_Proofs) and of parallel_render_correct (Glue_Operand_Proofs) can be met: a sender and a receiver that are
   synced on one channel, and that each have an event of their own, under the meaning of Glue_Examples. *)
theory IR_Parallel_Examples imports Glue_Render_Examples begin

abbreviation nat_ty :: ty where "nat_ty \<equiv> TyName ''nat''"

(* The sender sends the value of n, which it can raise before. *)
definition sender :: ir where
  "sender = \<lparr>ir_states = [(''idle'', \<lparr>st_name = ''Idle'', st_parent = None, st_vars = [(''n'', nat_ty)]\<rparr>),
                          (''sent'', \<lparr>st_name = ''Sent'', st_parent = None, st_vars = []\<rparr>)],
     ir_channels = [(''c'', nat_ty)],
     ir_start = \<lparr>s_name = Written [] ''[*]'' [] ''idle'', s_dst = ''idle'', s_post = Conjoin []\<rparr>,
     ir_edges = [\<lparr>e_name = Written [] ''idle'' [] ''sent'', e_src = ''idle'', e_dst = ''sent'', e_pattern = Send ''c'' (PreVar ''n''),
                   e_guard = Conj [], e_post = Conjoin [], e_reads = [''n''], e_writes = []\<rparr>,
                 \<lparr>e_name = Written [] ''idle'' [] ''idle'', e_src = ''idle'', e_dst = ''idle'', e_pattern = EvName ''raise'',
                   e_guard = Conj [], e_post = Conjoin [], e_reads = [], e_writes = [''n'']\<rparr>],
     ir_ends = [\<lparr>t_name = Written [] ''sent'' [] ''[*]'', t_src = ''sent''\<rparr>], ir_promotes = [], ir_syncs = []\<rparr>"

(* The receiver keeps the received value in m, a different variable; it can also wait. *)
definition receiver :: ir where
  "receiver = \<lparr>ir_states = [(''ready'', \<lparr>st_name = ''Ready'', st_parent = None, st_vars = []\<rparr>),
                            (''got'', \<lparr>st_name = ''Got'', st_parent = None, st_vars = [(''m'', nat_ty)]\<rparr>)],
     ir_channels = [(''c'', nat_ty)],
     ir_start = \<lparr>s_name = Written [] ''[*]'' [] ''ready'', s_dst = ''ready'', s_post = Conjoin []\<rparr>,
     ir_edges = [\<lparr>e_name = Written [] ''ready'' [] ''got'', e_src = ''ready'', e_dst = ''got'', e_pattern = Recv ''c'' ''x'',
                   e_guard = Conj [], e_post = Equal (PostVar ''m'') (RecvVar ''x''), e_reads = [], e_writes = [''m'']\<rparr>,
                 \<lparr>e_name = Written [] ''ready'' [] ''ready'', e_src = ''ready'', e_dst = ''ready'', e_pattern = EvName ''wait'',
                   e_guard = Conj [], e_post = Conjoin [], e_reads = [], e_writes = []\<rparr>],
     ir_ends = [\<lparr>t_name = Written [] ''got'' [] ''[*]'', t_src = ''got''\<rparr>], ir_promotes = [], ir_syncs = []\<rparr>"

definition exchange :: ir where "exchange = (case parallel [''c''] sender receiver of Ok m \<Rightarrow> m | Err e \<Rightarrow> sender)"

lemma parallel_exchange: "parallel [''c''] sender receiver = Ok exchange"
proof -
  have "case parallel [''c''] sender receiver of Ok m \<Rightarrow> True | Err e \<Rightarrow> False" by eval
  thus ?thesis unfolding exchange_def by (simp split: result.splits)
qed

lemma idle_state: "(''idle'', r) \<in> vals.states_of sender \<Longrightarrow> \<exists>k. r ''n'' = Some (Nat k)"
  unfolding ir_model_base.StateSpace_def by (auto simp: sender_def)

lemma sender_typed: "vals.ir_typed sender"
  unfolding vals.ir_typed_def ir_model_base.Events_def
  by (auto simp: sender_def[THEN arg_cong[where f = ir_edges]] sender_def[THEN arg_cong[where f = ir_channels]] ir_model_base.denotes_event_pattern.simps dest!: idle_state)

lemma receiver_typed: "vals.ir_typed receiver"
  unfolding vals.ir_typed_def ir_model_base.Events_def by (auto simp: receiver_def ir_model_base.denotes_event_pattern.simps)

interpretation exchange: ist_parallel type_values val_literal val_send val_leaf Leaf val_post "\<lambda>e m r s. ev m r s e" true Pair State record_field dict_lookup
  "[''c'']" sender receiver "parallel_unsafe [''c''] sender receiver" exchange
proof (unfold_locales, goal_cases)
  case 2 show ?case by (rule parallel_exchange)
next
  case 7 show ?case by (rule sender_typed)
next
  case 8 show ?case by (rule receiver_typed)
qed (auto simp: sender_def receiver_def vals.receives_declared_def vals.literals_constant_def vals.no_post_def)

(* Both diagrams meet invariant 10, so that the failures are the ones of FDR too. *)
lemma "vals.ends_apart sender \<and> vals.ends_apart receiver" by (simp add: vals.ends_apart_def sender_def receiver_def)

(* The exchange happens: the composition starts in a state that can exchange 3. *)
lemma "\<exists>t t'. vals.denotes_init exchange t \<and> vals.denotes_step exchange t (Visible (''c'', Some (Nat 3))) t'"
proof -
  let ?s = "((''idle'', [''n'' \<mapsto> Nat 3]), (''ready'', Map.empty))" and ?t = "((''sent'', Map.empty), (''got'', [''m'' \<mapsto> Nat 3]))"
  let ?b = "Visible (''c'', Some (Nat 3))"
  have L: "vals.denotes_init sender (fst ?s)" "vals.denotes_step sender (fst ?s) ?b (fst ?t)"
    unfolding vals.denotes_init_def vals.denotes_step_def ir_model_base.StateSpace_def
    by (auto simp: sender_def ir_model_base.denotes_event_pattern.simps vals.guard_holds_def)
  have R: "vals.denotes_init receiver (snd ?s)" "vals.denotes_step receiver (snd ?s) ?b (snd ?t)"
    unfolding vals.denotes_init_def vals.denotes_step_def ir_model_base.StateSpace_def
    by (auto simp: receiver_def ir_model_base.denotes_event_pattern.simps vals.guard_holds_def)
  have "lts_both (vals.denotes_init sender) (vals.denotes_init receiver) ?s" unfolding lts_both_def using L(1) R(1) by blast
  moreover have "lts_par (named [''c'']) (vals.denotes_step sender) (vals.denotes_step receiver) ?s ?b ?t"
    unfolding lts_par_def named_def using L(2) R(2) by simp
  ultimately show ?thesis using exchange.parallel_correct unfolding lts_bisimilar_def lts_bisim_def by meson
qed

(* The expressions of both read only the variables of their places, and hold no string but what parse returns:
   the premises of parallel_render_correct hold for the language that writes names as they are spelled. *)
lemma both_scoped: "ir_scoped sender" "ir_scoped receiver"
  by (simp_all add: ir_scoped_def edge_scoped_def edge_exprs_def recv_names_simps sender_def receiver_def)

lemma both_renderable: "ir_renderable word_parts sender" "ir_renderable word_parts receiver"
  by (simp_all add: renderable_defs sender_def receiver_def)

lemma "lts_bisimilar (words.lang.denotes_init (render_ir spell exchange)) (words.lang.denotes_step (render_ir spell exchange))
                     (words.lang.denotes_term (render_ir spell exchange)) (vals.denotes_init exchange) (vals.denotes_step exchange) (vals.denotes_term exchange)"
  by (rule words.parallel_render_correct[OF parallel_exchange both_scoped exchange.ids both_renderable])

(* Both meet operand (IR_Operand_Proofs), and so does their composition: a further operation can take it. *)
lemma both_operands: "vals.operand sender" "vals.operand receiver"
  unfolding vals.operand_def using exchange.ids exchange.declared exchange.typed exchange.literals exchange.values_pre both_scoped by auto

lemma "vals.operand exchange" by (rule vals.parallel_operand[OF both_operands parallel_exchange])

end
