(* The coin box of Model_Examples, a diagram with an end edge, and its panel, a diagram whose state variables and fields
   have two types, given as internal representations and proved to be generated from them, and counterexamples. *)
theory Model_Of_IR_Examples imports Model_Of_IR_Proofs Model_Examples begin

(* The values of the types of the two diagrams. *)
datatype val = N nat | B bool
primrec num :: "val \<Rightarrow> nat" where "num (N n) = n" | "num (B b) = 0"
primrec truth :: "val \<Rightarrow> bool" where "truth (N n) = False" | "truth (B b) = b"

(* The expressions of the language the two diagrams are written in, as syntax trees. And [] is the empty guard, and
   Assign lists the state variables of the one post-state of a post with the expressions of their values. *)
datatype exp =
    Num nat | Received string | Before string | Plus exp exp | Minus exp exp
  | Less exp exp | LessEq exp exp | Equals exp exp | And "exp list" | Assign "(string \<times> exp) list"

(* The semantic functions. *)
fun denotes_type :: "ty \<Rightarrow> val set" where
  "denotes_type (TyName n) = (if n = ''nat'' then range N else if n = ''bool'' then range B else {})"
| "denotes_type _ = {}"
fun val_of :: "exp \<Rightarrow> val env \<Rightarrow> val env \<Rightarrow> val" where
  "val_of (Num n) m r = N n"
| "val_of (Received x) m r = the (m x)"
| "val_of (Before x) m r = the (r x)"
| "val_of (Plus a b) m r = N (num (val_of a m r) + num (val_of b m r))"
| "val_of (Minus a b) m r = N (num (val_of a m r) - num (val_of b m r))"
| "val_of (Less a b) m r = B (num (val_of a m r) < num (val_of b m r))"
| "val_of (LessEq a b) m r = B (num (val_of a m r) \<le> num (val_of b m r))"
| "val_of (Equals a b) m r = B (val_of a m r = val_of b m r)"
| "val_of (And es) m r = B (\<forall>e \<in> set es. truth (val_of e m r))"
| "val_of (Assign xs) m r = B False"
definition denotes_literal :: "exp \<Rightarrow> val" where "denotes_literal l = val_of l Map.empty Map.empty"
definition denotes_send :: "exp \<Rightarrow> val env \<Rightarrow> val" where "denotes_send x r = val_of x Map.empty r"
definition denotes_leaf :: "exp \<Rightarrow> val env \<Rightarrow> val env \<Rightarrow> bool" where [simp]: "denotes_leaf l m r = truth (val_of l m r)"
fun tree_of :: "exp \<Rightarrow> exp tree" where
  "tree_of (And es) = Op (list_all id) (map tree_of es)" | "tree_of e = Leaf e"
fun denotes_post_finite :: "exp \<Rightarrow> val env \<Rightarrow> val env \<Rightarrow> val env list" where
  "denotes_post_finite (Assign xs) m r = [map_of (map (\<lambda>(x, e). (x, val_of e m r)) xs)]" | "denotes_post_finite _ m r = []"
definition denotes_post_infinite :: "exp \<Rightarrow> val env \<Rightarrow> val env \<Rightarrow> val env \<Rightarrow> bool" where
  "denotes_post_infinite p m r r' \<longleftrightarrow> r' \<in> set (denotes_post_finite p m r)"
fun label_text :: "IR_Spec.edge_name \<Rightarrow> string" where "label_text (Written _ _ ls _) = concat ls" | "label_text _ = []"

primrec event_view :: "ev \<Rightarrow> chan_name \<times> val option" where
  "event_view (coin x) = (''coin'', Some (N x))" | "event_view vend = (''vend'', None)" | "event_view (lamp b) = (''lamp'', Some (B b))"

lemma event_view_ok: "inj event_view"
proof (rule injI)
  fix a b assume "event_view a = event_view b" thus "a = b" by (cases a; cases b) simp_all
qed
lemma coin_event: "event_view a = (''coin'', Some v) \<longleftrightarrow> (\<exists>x. a = coin x \<and> v = N x)" by (cases a) auto
lemma lamp_event: "event_view a = (''lamp'', Some v) \<longleftrightarrow> (\<exists>b. a = lamp b \<and> v = B b)" by (cases a) auto
lemma vend_event: "event_view a = (''vend'', None) \<longleftrightarrow> a = vend" by (cases a) auto
lemmas view = coin_event lamp_event vend_event
lemma visible_view: "map_event event_view b = Visible y \<longleftrightarrow> (\<exists>a. b = Visible a \<and> event_view a = y)" by (cases b) auto
lemma tau_view: "map_event event_view b = event.Tau (Some y) \<longleftrightarrow> (\<exists>a. b = event.Tau (Some a) \<and> event_view a = y)"
  "map_event event_view b = event.Tau None \<longleftrightarrow> b = event.Tau None" by (cases b; auto)+
lemmas views = view visible_view tau_view map_tick

lemma single: assumes "dom r = {x}" "r x = Some w" shows "r = [x \<mapsto> w]"
proof (rule ext)
  fix y show "r y = [x \<mapsto> w] y"
  proof (cases "y = x")
    case False hence "y \<notin> dom r" using assms(1) by simp
    thus ?thesis using False by (simp add: domIff)
  qed (simp add: assms(2))
qed

lemma one [simp]: "[x \<mapsto> v] = [x \<mapsto> w] \<longleftrightarrow> v = w"
proof
  assume "[x \<mapsto> v] = [x \<mapsto> w]"
  hence "[x \<mapsto> v] x = [x \<mapsto> w] x" by (rule fun_cong)
  thus "v = w" by simp
qed simp

(* The coin box. *)
abbreviation nat_state where "nat_state n \<equiv> \<lparr>st_name = n, st_parent = None, st_vars = [(''n'', TyName ''nat'')]\<rparr>"
definition cb_start where "cb_start = \<lparr>s_name = Written [] ''[*]'' [cb_name EStart] ''idle'', s_dst = ''idle'', s_post = Assign [(''n'', Num 0)]\<rparr>"
definition cb_coin where "cb_coin = \<lparr>e_name = Written [] ''idle'' [cb_name ECoin] ''idle'', e_src = ''idle'', e_dst = ''idle'', e_pattern = Recv ''coin'' ''x'',
  e_guard = And [Less (Num 0) (Received ''x''), LessEq (Plus (Before ''n'') (Received ''x'')) (Num 3)],
  e_post = Assign [(''n'', Plus (Before ''n'') (Received ''x''))], e_reads = [''n''], e_writes = [''n'']\<rparr>"
definition cb_vend where "cb_vend = \<lparr>e_name = Written [] ''idle'' [cb_name EVend] ''done'', e_src = ''idle'', e_dst = ''done'', e_pattern = EvName ''vend'',
  e_guard = LessEq (Num 2) (Before ''n''),
  e_post = Assign [(''n'', Minus (Before ''n'') (Num 2))], e_reads = [''n''], e_writes = [''n'']\<rparr>"
definition cb_refund where "cb_refund = \<lparr>e_name = Written [] ''idle'' [cb_name ERefund] ''idle'', e_src = ''idle'', e_dst = ''idle'', e_pattern = event_pattern_t.Tau None,
  e_guard = Equals (Before ''n'') (Num 3),
  e_post = Assign [(''n'', Num 0)], e_reads = [''n''], e_writes = [''n'']\<rparr>"
definition cb_end where "cb_end = \<lparr>t_name = Written [] ''done'' [cb_name EEnd] ''[*]'', t_src = ''done''\<rparr>"
definition CB :: "exp ir_t" where
  "CB = \<lparr>ir_states = [(''idle'', nat_state ''Idle''), (''done'', nat_state ''Done'')], ir_channels = [(''coin'', TyName ''nat'')],
         ir_start = cb_start, ir_edges = [cb_coin, cb_vend, cb_refund], ir_ends = [cb_end], ir_promotes = [], ir_syncs = []\<rparr>"
lemma CB: "ir_states CB = [(''idle'', nat_state ''Idle''), (''done'', nat_state ''Done'')]" "ir_channels CB = [(''coin'', TyName ''nat'')]"
  "ir_start CB = cb_start" "ir_edges CB = [cb_coin, cb_vend, cb_refund]" "ir_ends CB = [cb_end]" by (simp_all add: CB_def)
lemmas cb_edge = cb_start_def cb_coin_def cb_vend_def cb_refund_def cb_end_def

definition CState :: "state \<Rightarrow> state_id \<times> val env" where "CState s = (cb_state_id s, [''n'' \<mapsto> N (snd s)])"
primrec CEdge :: "edge \<Rightarrow> exp ir_edge" where
  "CEdge EStart = StartE cb_start" | "CEdge ECoin = EdgeE cb_coin" | "CEdge EVend = EdgeE cb_vend" | "CEdge ERefund = EdgeE cb_refund" | "CEdge EEnd = EndE cb_end"
definition cb_ir_reads where "cb_ir_reads e = (if e = EEnd then [] else [''n''])"

interpretation cb: ir_model_finite CB denotes_type denotes_literal denotes_send denotes_leaf tree_of label_text CState event_view CEdge denotes_post_finite "\<lambda>c. [N 1, N 2]" .

lemma cb_views: "cb.StateSpace = range CState"
proof (intro set_eqI iffI)
  fix p assume h: "p \<in> cb.StateSpace"
  obtain q r where p: "p = (q, r)" by (cases p)
  from h have q: "q = ''idle'' \<or> q = ''done''" and r: "dom r = {''n''}" "\<exists>k. r ''n'' = Some (N k)" unfolding p cb.StateSpace_def CB by auto
  then obtain k where k: "r ''n'' = Some (N k)" by blast
  from q show "p \<in> range CState"
  proof
    assume "q = ''idle''" thus ?thesis unfolding p single[OF r(1) k] by (intro range_eqI[of _ _ "(Idle, k)"]) (simp add: CState_def cb_state_id_def)
  next
    assume "q = ''done''" thus ?thesis unfolding p single[OF r(1) k] by (intro range_eqI[of _ _ "(Done, k)"]) (simp add: CState_def cb_state_id_def)
  qed
next
  fix p assume "p \<in> range CState"
  then obtain s where p: "p = CState s" by (rule rangeE)
  show "p \<in> cb.StateSpace" unfolding p CState_def cb_state_id_def cb.StateSpace_def CB by (cases "fst s") simp_all
qed

lemma cb_States: "s \<in> cb.States" unfolding cb.States_def cb_views by simp

lemma cb_inj: "inj CState"
proof (rule injI)
  fix a b assume h: "CState a = CState b"
  have "snd (CState a) ''n'' = snd (CState b) ''n''" "fst (CState a) = fst (CState b)" using h by simp_all
  thus "a = b" by (cases a; cases b) (simp add: CState_def cb_state_id_def split: loc.splits)
qed

lemma cb_Edges: "cb.Edges = {EdgeE cb_coin, EdgeE cb_vend, EdgeE cb_refund, EndE cb_end}" unfolding cb.Edges_def CB by auto
lemma cb_neq: "cb_coin \<noteq> cb_vend" "cb_coin \<noteq> cb_refund" "cb_vend \<noteq> cb_refund" by (simp_all add: cb_edge)
lemma cb_events_view: "cb.Events \<subseteq> range event_view"
proof
  fix p assume "p \<in> cb.Events"
  hence "p = (''vend'', None) \<or> (\<exists>x. p = (''coin'', Some (N x)))" unfolding cb.Events_def CB by (auto simp: cb_edge)
  thus "p \<in> range event_view" by (metis event_view.simps(1,2) rangeI)
qed

lemma cb_occurs: "cb.occurs ECoin s b m \<longleftrightarrow> (\<exists>x. b = Visible (coin x) \<and> m = [''x'' \<mapsto> N x])" "cb.occurs EVend s b m \<longleftrightarrow> b = Visible vend \<and> m = Map.empty"
  "cb.occurs ERefund s b m \<longleftrightarrow> b = event.Tau None \<and> m = Map.empty" "cb.occurs EEnd s b m \<longleftrightarrow> b = event.Tick \<and> m = Map.empty"
  unfolding cb.occurs_def by (auto simp: CB cb_edge views)
lemma cb_happens: "(\<exists>m. cb.occurs ECoin s b m) \<longleftrightarrow> (\<exists>x. b = Visible (coin x))" "(\<exists>m. cb.occurs EVend s b m) \<longleftrightarrow> b = Visible vend"
  "(\<exists>m. cb.occurs ERefund s b m) \<longleftrightarrow> b = event.Tau None" "(\<exists>m. cb.occurs EEnd s b m) \<longleftrightarrow> b = event.Tick"
  unfolding cb_occurs by blast+
lemma cb_outgoing: "cb.outgoing e s \<longleftrightarrow> e \<noteq> EStart \<and> (if e = EEnd then fst s = Done else fst s = Idle)"
  unfolding cb.outgoing_def cb_Edges by (cases e; cases "fst s") (simp_all add: cb_edge CState_def cb_state_id_def)
lemma cb_guard_of: "cb.guard_tree_of ECoin = tree_of (e_guard cb_coin)" "cb.guard_tree_of EVend = tree_of (e_guard cb_vend)" "cb.guard_tree_of ERefund = tree_of (e_guard cb_refund)"
  "cb.guard_tree_of EEnd = Op (list_all id) []" unfolding cb.guard_tree_of_def by simp_all
lemma cb_holds: "cb.guard_true ECoin s [''x'' \<mapsto> N x] \<longleftrightarrow> 0 < x \<and> snd s + x \<le> 3" "cb.guard_true EVend s m \<longleftrightarrow> 2 \<le> snd s" "cb.guard_true ERefund s m \<longleftrightarrow> snd s = 3" "cb.guard_true EEnd s m"
  unfolding cb.guard_true_def cb_guard_of by (simp_all add: cb_edge CState_def)

interpretation cb_struct: model_structure_of_ir CB denotes_type denotes_literal denotes_send denotes_leaf tree_of label_text CState event_view CEdge
  cb_state_id cb_edges EStart cb_name cb_is_event
proof unfold_locales
  show "distinct (map label_text (s_name (ir_start CB) # map e_name (ir_edges CB) @ map t_name (ir_ends CB)))" unfolding CB by (simp add: cb_edge)
  show "e_pattern i \<noteq> event_pattern_t.Tick" if "i \<in> set (ir_edges CB)" for i using that unfolding CB by (auto simp: cb_edge)
  show "inj CState" by (rule cb_inj)
  show "cb.StateSpace \<subseteq> range CState" unfolding cb_views ..
  show "inj event_view" by (rule event_view_ok)
  show "cb.Events \<subseteq> range event_view" by (rule cb_events_view)
  show "cb.post_state_id s (cb_state_id s)" if "cb.pre_state_id s" for s unfolding cb.post_state_id_def CState_def by simp
  show "cb.sound_edges cb_edges" unfolding cb.sound_edges_def cb_Edges cb_edges_def using cb_neq by (simp add: cb_edge)
  show "cb.sound_start_edge EStart" unfolding cb.sound_start_edge_def CB by simp
  show "cb.post_edge_name e (cb_name e)" if "cb.pre_edge_name e" for e unfolding cb.post_edge_name_def by (cases e) (simp_all add: cb_edge)
  show "cb.post_is_event e s b (cb_is_event e s b)" if "cb.pre_is_event e s b" for e s b
    using that unfolding cb.post_is_event_def cb.event_at_def cb.pre_is_event_def cb_outgoing by (cases e) (simp_all add: cb_happens)
qed

(* A counterexample: an edge enumerator that leaves out the refund edge is one of a model of another diagram, so it meets the
   conditions the drivers rely on, which do not refer to the diagram, and it breaks sound_edges, which does. *)
definition cb_without_refund where "cb_without_refund = filter (\<lambda>(_, e, _). e \<noteq> ERefund) cb_edges"
lemma "model_structure cb_state_id cb_without_refund EStart cb_name cb_is_event UNIV"
  by unfold_locales (auto simp: cb_without_refund_def cb_edges_def cb_state_id_def split: loc.splits)
lemma "\<not> cb.sound_edges cb_without_refund"
proof
  assume "cb.sound_edges cb_without_refund"
  hence "(Some ''idle'', EdgeE cb_refund, Some ''idle'') \<in> (\<lambda>(p, e, q). (Some p, CEdge e, q)) ` set cb_without_refund"
    unfolding cb.sound_edges_def cb_Edges by (simp add: cb_edge)
  thus False unfolding cb_without_refund_def cb_edges_def using cb_neq by (auto simp: cb_edge)
qed

interpretation cb_finite: model_finite_steps_of_ir CB denotes_type denotes_literal denotes_send denotes_leaf tree_of label_text CState event_view CEdge
  cb_state_id cb_edges EStart cb_name cb_is_event denotes_post_finite "\<lambda>c. [N 1, N 2]"
  cb_tree cb_ir_reads cb_ir_reads cb_init_finite cb_events cb_guard cb_leaves cb_trans_finite
proof unfold_locales
  show "cb.post_guard_tree_finite e (cb_tree e)" if "cb.pre_guard_tree_finite e" for e
    using that unfolding cb.post_guard_tree_finite_def cb.pre_guard_tree_finite_def cb_Edges by (cases e) (simp_all add: cb_guard_of cb_edge upt_rec)
  show "cb.post_reads_finite e (cb_ir_reads e)" if "cb.pre_reads_finite e" for e
    using that unfolding cb.post_reads_finite_def cb.pre_reads_finite_def cb_Edges by (cases e; simp add: cb_ir_reads_def cb_edge)
  show "cb.post_writes_finite e (cb_ir_reads e)" if "cb.pre_writes_finite e" for e
    using that unfolding cb.post_writes_finite_def cb.pre_writes_finite_def cb_Edges by (cases e; simp add: cb_ir_reads_def cb_edge)
  show "cb.sound_init_finite cb_init_finite" unfolding cb.sound_init_finite_def CB by (simp add: cb_init_finite_def CState_def cb_state_id_def cb_edge)
  show "cb.post_events_finite e s (cb_events e s)" if "cb.pre_events_finite e s" for e s
    using that unfolding cb.post_events_finite_def cb.pre_events_finite_def cb_outgoing
    by (cases e) (simp_all add: cb_edge cb_occurs)
  show "cb.post_guard e s b (cb_guard e s b)" if "cb.pre_guard e s b" for e s b
    using that unfolding cb.post_guard_def cb.pre_guard_def cb.event_at_def cb_outgoing by (cases e) (auto simp: cb_occurs cb_holds)
  show "cb.post_leaves_finite e s b (cb_leaves e s b)" if "cb.pre_leaves_finite e s b" for e s b
    using that unfolding cb.pre_leaves_finite_def cb.event_at_def cb_outgoing by (intro cb.all_leaves_known, cases e) (auto simp: cb_occurs cb_guard_of cb_edge CState_def)
  show "cb.post_trans_finite e s b (cb_trans_finite e s b)" if "cb.pre_trans_finite e s b" for e s b
    using that unfolding cb.post_trans_finite_def cb.pre_trans_finite_def cb.enabled_def cb_outgoing
    by (cases e) (auto simp: cb_occurs cb_edge CState_def cb_state_id_def)
qed

(* Counterexamples: event predicates that the soundness conditions of the drivers admit and the diagram does not.
   receives_nothing holds of no event of the coin edge, and receives_inputs of the values of the input function alone. *)
definition receives_nothing where "receives_nothing e s b \<longleftrightarrow> e = EEnd \<and> b = event.Tick"
definition receives_inputs where "receives_inputs e s b \<longleftrightarrow> b \<in> set (cb_events e s)"

lemma "model_both_steps cb_state_id cb_edges EStart cb_name receives_nothing cb_tree
  cb_init_finite (\<lambda>e s. if e = EEnd then [event.Tick] else []) cb_guard cb_leaves cb_trans_finite cb_init_infinite cb_guard cb_trans_infinite"
  by unfold_locales
     (unfold cb_out receives_nothing_def, auto simp: cb_edges_def cb_state_id_def cb_init_finite_def cb_init_infinite_def split: if_splits)
lemma "model_both_steps cb_state_id cb_edges EStart cb_name receives_inputs cb_tree
  cb_init_finite cb_events cb_guard cb_leaves cb_trans_finite cb_init_infinite cb_guard cb_trans_infinite"
  by unfold_locales
     (unfold cb_out receives_inputs_def, auto simp: cb_edges_def cb_state_id_def cb_init_finite_def cb_init_infinite_def)

lemma "cb.pre_is_event ECoin (Idle, 0) (Visible (coin 3))"
  "\<not> cb.post_is_event ECoin (Idle, 0) (Visible (coin 3)) (receives_nothing ECoin (Idle, 0) (Visible (coin 3)))"
  "\<not> cb.post_is_event ECoin (Idle, 0) (Visible (coin 3)) (receives_inputs ECoin (Idle, 0) (Visible (coin 3)))"
  unfolding cb.pre_is_event_def cb_outgoing cb.post_is_event_def cb.event_at_def cb_happens by (simp_all add: cb_States receives_nothing_def receives_inputs_def)
(* An event enumerator that leaves out a value of the input function. *)
lemma "\<not> cb.post_events_finite ECoin (Idle, 0) [Visible (coin 1)]" unfolding cb.post_events_finite_def by (simp add: cb_edge)
(* A guard evaluator, a guard analyser and a transition function of another guard and another post. *)
lemma "cb.pre_guard ECoin (Idle, 0) (Visible (coin 3))" "\<not> cb.post_guard ECoin (Idle, 0) (Visible (coin 3)) False"
  "\<not> cb.post_leaves_finite ECoin (Idle, 0) (Visible (coin 3)) [Some True]"
  "cb.pre_trans_finite ECoin (Idle, 0) (Visible (coin 3))" "\<not> cb.post_trans_finite ECoin (Idle, 0) (Visible (coin 3)) [(Idle, 2)]"
  "\<not> cb.post_trans_finite ECoin (Idle, 0) (Visible (coin 3)) []"
  unfolding cb.pre_guard_def cb.event_at_def cb.post_guard_def cb.post_leaves_finite_def cb.pre_trans_finite_def cb.enabled_def cb.post_trans_finite_def cb_outgoing
  by (auto simp: cb_States cb_occurs cb_holds cb_guard_of cb_edge CState_def cb_state_id_def)
(* Guard trees of another operator, of another order of the numbers, and without a leaf. *)
lemma "\<not> cb.post_guard_tree_finite ECoin (Op (list_ex id) [Leaf 0, Leaf 1])" "\<not> cb.post_guard_tree_finite ECoin (Op (list_all id) [Leaf 1, Leaf 0])"
  "\<not> cb.post_guard_tree_finite ECoin (Op (list_all id) [Leaf 0])"
proof -
  have "list_ex id \<noteq> (list_all id :: bool list \<Rightarrow> bool)" by (auto dest: fun_cong[of _ _ "[]"])
  thus "\<not> cb.post_guard_tree_finite ECoin (Op (list_ex id) [Leaf 0, Leaf 1])" "\<not> cb.post_guard_tree_finite ECoin (Op (list_all id) [Leaf 1, Leaf 0])"
    "\<not> cb.post_guard_tree_finite ECoin (Op (list_all id) [Leaf 0])"
    unfolding cb.post_guard_tree_finite_def by (simp_all add: cb_guard_of cb_edge upt_rec)
qed
(* The precondition leaves the value of an edge that does not leave the state free. *)
lemma "\<not> cb.pre_is_event ECoin (Done, 0) b" "\<not> cb.pre_trans_finite EEnd (Done, 0) b"
  unfolding cb.pre_is_event_def cb.pre_trans_finite_def cb.enabled_def cb_outgoing by simp_all

(* A literal is read with no variable, and a sent expression with the state variables of the pre-state. *)
lemma "cb.denotes_event_pattern (Chan ''coin'' (Num 1)) [''n'' \<mapsto> N 2] = {(Visible (''coin'', Some (N 1)), Map.empty)}"
  "cb.denotes_event_pattern (Send ''coin'' (Plus (Before ''n'') (Num 1))) [''n'' \<mapsto> N 2] = {(Visible (''coin'', Some (N 3)), Map.empty)}"
  by (simp_all add: denotes_literal_def denotes_send_def)

(* The panel. *)
definition pn_start where "pn_start = \<lparr>s_name = Written [] ''[*]'' [pn_name PStart] ''off'', s_dst = ''off'', s_post = Assign [(''k'', Num 1)]\<rparr>"
definition pn_lamp where "pn_lamp = \<lparr>e_name = Written [] ''off'' [pn_name PLamp] ''on'', e_src = ''off'', e_dst = ''on'', e_pattern = Recv ''lamp'' ''b'',
  e_guard = And [Received ''b'', Less (Num 0) (Before ''k'')], e_post = Assign [(''d'', Received ''b'')], e_reads = [''k''], e_writes = [''d'', ''k'']\<rparr>"
definition pn_coin where "pn_coin = \<lparr>e_name = Written [] ''on'' [pn_name PCoin] ''off'', e_src = ''on'', e_dst = ''off'', e_pattern = event_pattern_t.Tau (Some (Recv ''coin'' ''x'')),
  e_guard = And [Less (Num 0) (Received ''x''), Before ''d''], e_post = Assign [(''k'', Received ''x'')], e_reads = [''d''], e_writes = [''d'', ''k'']\<rparr>"
definition PN :: "exp ir_t" where
  "PN = \<lparr>ir_states = [(''off'', \<lparr>st_name = ''Off'', st_parent = None, st_vars = [(''k'', TyName ''nat'')]\<rparr>),
                      (''on'', \<lparr>st_name = ''On'', st_parent = None, st_vars = [(''d'', TyName ''bool'')]\<rparr>)],
         ir_channels = [(''coin'', TyName ''nat''), (''lamp'', TyName ''bool'')],
         ir_start = pn_start, ir_edges = [pn_lamp, pn_coin], ir_ends = [], ir_promotes = [], ir_syncs = []\<rparr>"
lemma PN: "ir_states PN = [(''off'', \<lparr>st_name = ''Off'', st_parent = None, st_vars = [(''k'', TyName ''nat'')]\<rparr>),
                      (''on'', \<lparr>st_name = ''On'', st_parent = None, st_vars = [(''d'', TyName ''bool'')]\<rparr>)]"
  "ir_channels PN = [(''coin'', TyName ''nat''), (''lamp'', TyName ''bool'')]"
  "ir_start PN = pn_start" "ir_edges PN = [pn_lamp, pn_coin]" "ir_ends PN = []" by (simp_all add: PN_def)
lemmas pn_edge = pn_start_def pn_lamp_def pn_coin_def

primrec PState :: "pstate \<Rightarrow> state_id \<times> val env" where "PState (Off k) = (''off'', [''k'' \<mapsto> N k])" | "PState (On d) = (''on'', [''d'' \<mapsto> B d])"
primrec PEdge :: "pedge \<Rightarrow> exp ir_edge" where "PEdge PStart = StartE pn_start" | "PEdge PLamp = EdgeE pn_lamp" | "PEdge PCoin = EdgeE pn_coin"
abbreviation pn_input where "pn_input c \<equiv> if c = ''lamp'' then [B True, B False] else [N 1]"

interpretation pn: ir_model_finite PN denotes_type denotes_literal denotes_send denotes_leaf tree_of label_text PState event_view PEdge denotes_post_finite pn_input .
interpretation pni: ir_model_infinite PN denotes_type denotes_literal denotes_send denotes_leaf tree_of label_text PState event_view PEdge denotes_post_infinite .

lemma pn_views: "pn.StateSpace = range PState"
proof (intro set_eqI iffI)
  fix p assume h: "p \<in> pn.StateSpace"
  obtain q r where p: "p = (q, r)" by (cases p)
  from h have "(q = ''off'' \<and> dom r = {''k''} \<and> (\<exists>k. r ''k'' = Some (N k))) \<or> (q = ''on'' \<and> dom r = {''d''} \<and> (\<exists>d. r ''d'' = Some (B d)))"
    unfolding p pn.StateSpace_def PN by (simp add: conj_disj_distribR ex_disj_distrib image_iff Bex_def) metis
  thus "p \<in> range PState"
  proof (elim disjE conjE exE)
    fix k assume a: "q = ''off''" "dom r = {''k''}" "r ''k'' = Some (N k)"
    show ?thesis unfolding p a(1) single[OF a(2,3)] by (rule range_eqI[of _ _ "Off k"]) simp
  next
    fix d assume a: "q = ''on''" "dom r = {''d''}" "r ''d'' = Some (B d)"
    show ?thesis unfolding p a(1) single[OF a(2,3)] by (rule range_eqI[of _ _ "On d"]) simp
  qed
next
  fix p assume "p \<in> range PState"
  then obtain s where p: "p = PState s" by (rule rangeE)
  show "p \<in> pn.StateSpace" unfolding p pn.StateSpace_def PN by (cases s) simp_all
qed

lemma pn_States: "pn.States = UNIV" unfolding pn.States_def pn_views by simp

lemma pn_inj: "inj PState"
proof (rule injI)
  fix a b assume h: "PState a = PState b"
  have "snd (PState a) ''k'' = snd (PState b) ''k''" "snd (PState a) ''d'' = snd (PState b) ''d''" "fst (PState a) = fst (PState b)" using h by simp_all
  thus "a = b" by (cases a; cases b) simp_all
qed

lemma pn_Edges: "pn.Edges = {EdgeE pn_lamp, EdgeE pn_coin}" unfolding pn.Edges_def PN by auto
lemma pn_events_view: "pn.Events \<subseteq> range event_view"
proof
  fix p assume "p \<in> pn.Events"
  hence "(\<exists>x. p = (''coin'', Some (N x))) \<or> (\<exists>b. p = (''lamp'', Some (B b)))" unfolding pn.Events_def PN by (auto simp: pn_edge)
  thus "p \<in> range event_view" by (metis event_view.simps(1,3) rangeI)
qed

lemma pn_occurs: "pn.occurs PLamp s b m \<longleftrightarrow> (\<exists>v. b = Visible (lamp v) \<and> m = [''b'' \<mapsto> B v])"
  "pn.occurs PCoin s b m \<longleftrightarrow> (\<exists>x. b = event.Tau (Some (coin x)) \<and> m = [''x'' \<mapsto> N x])"
  unfolding pn.occurs_def by (auto simp: PN pn_edge views)
lemma pn_happens: "(\<exists>m. pn.occurs PLamp s b m) \<longleftrightarrow> (\<exists>v. b = Visible (lamp v))" "(\<exists>m. pn.occurs PCoin s b m) \<longleftrightarrow> (\<exists>x. b = event.Tau (Some (coin x)))"
  unfolding pn_occurs by blast+
lemma pn_outgoing: "pn.outgoing e s \<longleftrightarrow> (e = PLamp \<and> (\<exists>k. s = Off k)) \<or> (e = PCoin \<and> (\<exists>d. s = On d))"
  unfolding pn.outgoing_def pn_Edges by (cases e; cases s) (simp_all add: pn_edge)
lemma pn_guard_of: "pn.guard_tree_of PLamp = tree_of (e_guard pn_lamp)" "pn.guard_tree_of PCoin = tree_of (e_guard pn_coin)" unfolding pn.guard_tree_of_def by simp_all
lemma pn_holds: "pn.guard_true PLamp (Off k) [''b'' \<mapsto> B v] \<longleftrightarrow> v \<and> 0 < k" "pn.guard_true PCoin (On d) [''x'' \<mapsto> N x] \<longleftrightarrow> 0 < x \<and> d"
  unfolding pn.guard_true_def pn_guard_of by (simp_all add: pn_edge)

interpretation pn_struct: model_structure_of_ir PN denotes_type denotes_literal denotes_send denotes_leaf tree_of label_text PState event_view PEdge
  pn_state_id pn_edges PStart pn_name pn_is_event
proof unfold_locales
  show "distinct (map label_text (s_name (ir_start PN) # map e_name (ir_edges PN) @ map t_name (ir_ends PN)))" unfolding PN by (simp add: pn_edge)
  show "e_pattern i \<noteq> event_pattern_t.Tick" if "i \<in> set (ir_edges PN)" for i using that unfolding PN by (auto simp: pn_edge)
  show "inj PState" by (rule pn_inj)
  show "pn.StateSpace \<subseteq> range PState" unfolding pn_views ..
  show "inj event_view" by (rule event_view_ok)
  show "pn.Events \<subseteq> range event_view" by (rule pn_events_view)
  show "pn.post_state_id s (pn_state_id s)" if "pn.pre_state_id s" for s unfolding pn.post_state_id_def by (cases s) simp_all
  show "pn.sound_edges pn_edges" unfolding pn.sound_edges_def pn_Edges pn_edges_def by (simp add: pn_edge)
  show "pn.sound_start_edge PStart" unfolding pn.sound_start_edge_def PN by simp
  show "pn.post_edge_name e (pn_name e)" if "pn.pre_edge_name e" for e unfolding pn.post_edge_name_def by (cases e) (simp_all add: pn_edge)
  show "pn.post_is_event e s b (pn_is_event e s b)" if "pn.pre_is_event e s b" for e s b
    using that unfolding pn.post_is_event_def pn.event_at_def pn.pre_is_event_def pn_outgoing by (elim disjE conjE exE) (simp_all add: pn_happens pn_is_event_def)
qed

interpretation pn_finite: model_finite_steps_of_ir PN denotes_type denotes_literal denotes_send denotes_leaf tree_of label_text PState event_view PEdge
  pn_state_id pn_edges PStart pn_name pn_is_event denotes_post_finite pn_input
  pn_tree pn_reads pn_writes "[Off 1]" pn_events pn_guard pn_leaves pn_trans
proof unfold_locales
  show "pn.post_guard_tree_finite e (pn_tree e)" if "pn.pre_guard_tree_finite e" for e
    using that unfolding pn.post_guard_tree_finite_def pn.pre_guard_tree_finite_def pn_Edges by (cases e) (simp_all add: pn_guard_of pn_edge pn_tree_def upt_rec)
  show "pn.post_reads_finite e (pn_reads e)" if "pn.pre_reads_finite e" for e
    using that unfolding pn.post_reads_finite_def pn.pre_reads_finite_def pn_Edges by (cases e; simp add: pn_edge pn_reads_def pn_writes_def pn_lamp_def pn_coin_def)
  show "pn.post_writes_finite e (pn_writes e)" if "pn.pre_writes_finite e" for e
    using that unfolding pn.post_writes_finite_def pn.pre_writes_finite_def pn_Edges by (cases e; simp add: pn_edge pn_reads_def pn_writes_def pn_lamp_def pn_coin_def)
  show "pn.sound_init_finite [Off 1]" unfolding pn.sound_init_finite_def PN by (simp add: pn_edge)
  show "pn.post_events_finite e s (pn_events e s)" if "pn.pre_events_finite e s" for e s
    using that unfolding pn.post_events_finite_def pn.pre_events_finite_def pn_outgoing by (elim disjE conjE exE) (auto simp: pn_edge pn_occurs pn_events_def)
  show "pn.post_guard e s b (pn_guard e s b)" if "pn.pre_guard e s b" for e s b
    using that unfolding pn.post_guard_def pn.pre_guard_def pn.event_at_def pn_outgoing by (auto simp: pn_occurs pn_holds pn_guard_def)
  show "pn.post_leaves_finite e s b (pn_leaves e s b)" if "pn.pre_leaves_finite e s b" for e s b
    using that unfolding pn.pre_leaves_finite_def pn.event_at_def pn_outgoing by (intro pn.all_leaves_known) (auto simp: pn_occurs pn_guard_of pn_edge pn_leaves_def)
  show "pn.post_trans_finite e s b (pn_trans e s b)" if "pn.pre_trans_finite e s b" for e s b
    using that unfolding pn.post_trans_finite_def pn.pre_trans_finite_def pn.enabled_def pn_outgoing by (auto simp: pn_occurs pn_edge pn_trans_def)
qed

interpretation pn_infinite: model_infinite_steps_of_ir PN denotes_type denotes_literal denotes_send denotes_leaf tree_of label_text PState event_view PEdge
  pn_state_id pn_edges PStart pn_name pn_is_event denotes_post_infinite
  "\<lambda>s. s = Off 1" pn_guard "\<lambda>e s b s'. s' \<in> set (pn_trans e s b)"
proof unfold_locales
  show "range PState = pn.StateSpace" by (rule pn_views[symmetric])
  have v: "(PState s = (q, r)) \<longleftrightarrow> (fst (PState s) = q \<and> snd (PState s) = r)" for s q r by (cases "PState s") simp
  have i: "PState s = PState t \<longleftrightarrow> s = t" for s t using pn_inj by (auto dest: injD)
  show "pni.post_init_infinite s (s = Off 1)" if "pni.pre_init_infinite s" for s unfolding pni.post_init_infinite_def PN
    using i[of s "Off 1"] v[of s "''off''" "[''k'' \<mapsto> N 1]"] by (simp add: pn_edge denotes_post_infinite_def)
  show "pn.post_guard e s b (pn_guard e s b)" if "pn.pre_guard e s b" for e s b
    using that unfolding pn.post_guard_def pn.pre_guard_def pn.event_at_def pn_outgoing by (auto simp: pn_occurs pn_holds pn_guard_def)
  show "pni.post_trans_infinite e s b s' (s' \<in> set (pn_trans e s b))" if "pni.pre_trans_infinite e s b s'" for e s b s'
    using that unfolding pni.post_trans_infinite_def pni.pre_trans_infinite_def pn.enabled_def pn_outgoing
    using i[of s' "On _"] i[of s' "Off _"] v[of s' "''off''"] v[of s' "''on''"] by (auto simp: pn_occurs pn_edge pn_trans_def denotes_post_infinite_def)
qed

(* The panel gives both modes: an element of the list of the finite mode's semantic function of posts makes the infinite
   mode's true, so the two models are a model of both modes. *)
interpretation pn_both: model_both_steps_of_ir PN denotes_type denotes_literal denotes_send denotes_leaf tree_of label_text PState event_view PEdge
  pn_state_id pn_edges PStart pn_name pn_is_event denotes_post_finite pn_input
  pn_tree pn_reads pn_writes "[Off 1]" pn_events pn_guard pn_leaves pn_trans
  denotes_post_infinite "\<lambda>s. s = Off 1" pn_guard "\<lambda>e s b s'. s' \<in> set (pn_trans e s b)"
  by unfold_locales (simp_all add: denotes_post_infinite_def)

(* The state variables of the panel, which has no dictionary. *)
primrec pn_value_view :: "pvalue \<Rightarrow> val" where "pn_value_view (PNat n) = N n" | "pn_value_view (PBool b) = B b"

interpretation pn_vars: model_finite_vars_of_ir PState "\<lambda>_. None" "\<lambda>_. None" pn_value_view pn_var_of "\<lambda>_. None" "\<lambda>_. None"
  pn_vars "\<lambda>_. []" "\<lambda>_ _ _ _. None"
proof unfold_locales
  interpret v: ir_model_vars PState "\<lambda>_. None" "\<lambda>_. None" pn_value_view .
  show "inj PState" by (rule pn_inj)
  show "inj pn_value_view"
  proof (rule injI)
    fix a b assume "pn_value_view a = pn_value_view b" thus "a = b" by (cases a; cases b) simp_all
  qed
  show "v.post_var_of s x (pn_var_of s x)" if "v.pre_var_of s x" for s x unfolding v.post_var_of_def by (cases s) simp_all
  show "v.post_dict_of d None" if "v.pre_dict_of d" for d unfolding v.post_dict_of_def by (auto simp: option.map_id split: option.splits)
  show "v.post_local_id e None" if "v.pre_local_id e" for e unfolding v.post_local_id_def by simp
  show "v.post_vars_finite s (pn_vars s)" if "v.pre_vars_finite s" for s unfolding v.post_vars_finite_def by (cases s) simp_all
  show "v.post_put_entry_finite x k y s None" if "v.pre_put_entry_finite x k y s" for x k y s unfolding v.post_put_entry_finite_def v.with_entry_view_def by simp
  show "v.post_keys_finite d []" if "v.pre_keys_finite d" for d using that unfolding v.pre_keys_finite_def by simp
qed simp

(* The panel generated from its internal representation meets every condition of a finite-mode model. *)
lemma "model_finite pn_state_id pn_edges PStart pn_name pn_is_event pn.States pn_var_of (\<lambda>_. None)
  pn_tree [Off 1] pn_events pn_guard pn_leaves pn_trans pn_reads pn_writes {(id, id)} (\<lambda>_. []) pn_vars (\<lambda>_. []) (\<lambda>_ _ _ _. None)"
  by (rule model_finite_of_ir_sound[OF pn_finite.model_finite_steps_of_ir_axioms pn_vars.model_finite_vars_of_ir_axioms
        panel.model_finite_hints_axioms[folded pn_States] panel.model_finite_symmetry_axioms[folded pn_States]])

(* The dictionary of the shelf of Model_Examples, whose values are the values of the semantic functions as they are. *)
interpretation sh_vars: model_finite_vars_of_ir "\<lambda>s. (''shelf'', sh_var_of s)" sh_dict_of sh_local_id id sh_var_of sh_dict_of sh_local_id
  "\<lambda>_. [''items'']" sh_keys sh_put
proof unfold_locales
  interpret v: ir_model_vars "\<lambda>s. (''shelf'', sh_var_of s)" sh_dict_of sh_local_id "id :: shvalue \<Rightarrow> shvalue" .
  show "inj (\<lambda>s. (''shelf'', sh_var_of s))" using model_vars.vars_determine[OF sh_vars] by (intro injI) simp
  show "d1 = d2" if "sh_dict_of d1 = Some f" "sh_dict_of d2 = Some f" for d1 d2 f using that by (rule model_vars.dicts_determine[OF sh_vars])
  show "v.post_var_of s x (sh_var_of s x)" if "v.pre_var_of s x" for s x unfolding v.post_var_of_def by (simp add: option.map_id)
  show "v.post_dict_of d (sh_dict_of d)" if "v.pre_dict_of d" for d unfolding v.post_dict_of_def by (auto simp: option.map_id split: option.splits)
  show "v.post_local_id e (sh_local_id e)" if "v.pre_local_id e" for e unfolding v.post_local_id_def by simp
  show "v.post_vars_finite s [''items'']" if "v.pre_vars_finite s" for s unfolding v.post_vars_finite_def by (simp add: sh_var_of_def)
  show "v.post_keys_finite d (sh_keys d)" if "v.pre_keys_finite d" for d
    using that model_finite_vars.keys_all[OF sh_finite_vars, of d] unfolding v.post_keys_finite_def v.pre_keys_finite_def by auto
  show "v.post_put_entry_finite x k y s (sh_put x k y s)" if "v.pre_put_entry_finite x k y s" for x k y s
  proof (cases "x = ''items''")
    case True thus ?thesis unfolding v.post_put_entry_finite_def v.with_entry_view_def
      using sh_replaced[of "fst t" "snd t" "fst s" "snd s" k y for t] by (auto simp: sh_var_of_def option.map_id)
  next
    case False thus ?thesis unfolding v.post_put_entry_finite_def v.with_entry_view_def sh_put_other[OF False] by (simp add: sh_var_of_def)
  qed
qed simp

(* The precondition of the guard evaluator leaves out an event that is not one of the edge: the lamp's edge has no event of the coin's
   channel. *)
lemma "pn.outgoing PLamp (Off 1)" "\<not> pn.pre_guard PLamp (Off 1) (Visible (coin 1))"
  unfolding pn.pre_guard_def pn.event_at_def pn_outgoing pn_happens by simp_all
(* A counterexample: the event of another channel, with a value of the channel's own type, is no event of the edge. *)
lemma "\<not> pn.post_is_event PLamp (Off 1) (Visible (coin 1)) True" unfolding pn.post_is_event_def pn.event_at_def pn_happens by simp
(* A counterexample: the hidden event is not the visible one. *)
lemma "\<not> pn.post_is_event PCoin (On True) (Visible (coin 1)) True" unfolding pn.post_is_event_def pn.event_at_def pn_happens by simp
end
