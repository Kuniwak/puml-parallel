(* The assumptions of render_correct (Glue_Proofs) can be met by a language that writes the names of its variables alike, and its premise
   that no name is captured is needed. *)
theory Glue_Render_Examples imports IR_Operand_Proofs Glue_Examples begin

interpretation vals: ist_builtin type_values val_literal val_send val_leaf Leaf val_post "\<lambda>e m r s. ev m r s e" true Pair State record_field dict_lookup
  by unfold_locales (simp_all add: ir_meaning.guard_holds_def)

lemma map_ident_id: "map_ident (\<lambda>i. i) e = e" "map_ident_part (\<lambda>i. i) p = p"
  by (induction e and p) (simp_all add: map_idI)

(* A language in which a receive variable shadows the state variable of its name: ev reads a pre-state variable in r ++ m. *)
lemma ev_shadow:
  assumes free: "capture_free xs vs e" and m: "dom m \<subseteq> set xs"
  shows "ev m (r ++ m) s e = ev m r s e"
proof -
  have "m n = None" if "(NPre, n, c) \<in> set (names e)" for n c
    using that free m unfolding capture_free_def by fastforce
  hence "agree (\<lambda>n. ev m (r ++ m) s (RecvVar n) = the (m n)) (\<lambda>n. ev m (r ++ m) s (PreVar n) = the (r n)) (\<lambda>n. ev m (r ++ m) s (PostVar n) = the (s n)) (set (names e))"
    unfolding agree_def by (auto simp: map_add_def split: name_kind.split)
  from ev_replace(1)[of m "r ++ m" s "\<lambda>i. i" m r s e, OF this] show ?thesis unfolding map_ident_id .
qed

interpretation shadow: ist_render type_values val_literal val_send val_leaf Leaf val_post "\<lambda>e m r s. ev m r s e" true Pair State record_field dict_lookup
  id "\<lambda>e m r. ev m (r ++ m) Map.empty e" "\<lambda>g m r. true (ev m (r ++ m) Map.empty g)" "\<lambda>p m r r'. true (ev m (r ++ m) r' p)"
  val_literal val_send "\<lambda>g m r. val_leaf g m (r ++ m)" Leaf
  by unfold_locales (simp_all add: ir_meaning.guard_holds_def ev_shadow)

(* A diagram whose edge receives n and compares it with the state variable n: the rendered n = n reads the receive variable twice. *)
definition clash :: ir where
  "clash = \<lparr>ir_states = [(''s'', \<lparr>st_name = ''S'', st_parent = None, st_vars = [(''n'', TyName ''nat'')]\<rparr>)], ir_channels = [(''c'', TyName ''nat'')],
     ir_start = \<lparr>s_name = Written [] ''[*]'' [] ''s'', s_dst = ''s'', s_post = Conjoin []\<rparr>,
     ir_edges = [\<lparr>e_name = Written [] ''s'' [] ''s'', e_src = ''s'', e_dst = ''s'', e_pattern = Recv ''c'' ''n'',
       e_guard = Equal (PreVar ''n'') (RecvVar ''n''), e_post = Conjoin [], e_reads = [''n''], e_writes = [''n'']\<rparr>],
     ir_ends = [], ir_promotes = [], ir_syncs = []\<rparr>"

lemma "\<not> ir_capture_free clash" by eval

lemma clash_states: "t \<in> vals.states_of clash \<longleftrightarrow> (\<exists>k. t = (''s'', [''n'' \<mapsto> Nat k]))"
proof -
  have "dom r = {''n''} \<and> (\<exists>v \<in> range Nat. r ''n'' = Some v) \<longleftrightarrow> (\<exists>k. r = [''n'' \<mapsto> Nat k])" for r :: "val env"
    by (auto simp: dom_eq_singleton_conv)
  thus ?thesis unfolding ir_model_base.StateSpace_def by (cases t) (simp add: clash_def)
qed

(* Counterexample: without the premise of render_correct, the system of the rendered representation is not bisimilar to the one of clash:
   it receives every value in every state, and clash receives only the value of n. *)
lemma "\<not> lts_bisimilar (shadow.lang.denotes_init (render_ir id clash)) (shadow.lang.denotes_step (render_ir id clash)) (shadow.lang.denotes_term (render_ir id clash))
                       (vals.denotes_init clash) (vals.denotes_step clash) (vals.denotes_term clash)"
proof
  let ?N = "render_ir id clash" and ?s = "\<lambda>k. (''s'', [''n'' \<mapsto> Nat k])" and ?b = "\<lambda>k. Visible (''c'', Some (Nat k))"
  have S: "shadow.lang.states_of ?N = vals.states_of clash" unfolding ir_model_base.StateSpace_def render_ir_def by simp
  have lang: "shadow.lang.denotes_step ?N (?s j) (?b k) (?s 0)" for j k
    unfolding shadow.lang.denotes_step_def S clash_states
    by (auto simp: clash_def render_ir_def render_edge_def ir_model_base.denotes_event_pattern.simps shadow.lang.guard_holds_def)
  have ist: "k = 0" if "vals.denotes_step clash (?s 0) (?b k) t" for k t
    using that unfolding vals.denotes_step_def
    by (auto simp: clash_def ir_model_base.denotes_event_pattern.simps vals.guard_holds_def)
  assume "lts_bisimilar (shadow.lang.denotes_init ?N) (shadow.lang.denotes_step ?N) (shadow.lang.denotes_term ?N)
                        (vals.denotes_init clash) (vals.denotes_step clash) (vals.denotes_term clash)"
  then obtain R where R: "lts_bisim R (shadow.lang.denotes_step ?N) (shadow.lang.denotes_term ?N) (vals.denotes_step clash) (vals.denotes_term clash)"
    and I: "\<And>t. vals.denotes_init clash t \<Longrightarrow> \<exists>s. shadow.lang.denotes_init ?N s \<and> R s t"
    unfolding lts_bisimilar_def by blast
  have "vals.denotes_init clash (?s 0)" unfolding vals.denotes_init_def clash_states by (auto simp: clash_def)
  from I[OF this] obtain s where s: "shadow.lang.denotes_init ?N s" "R s (?s 0)" by blast
  from s(1) obtain j where "s = ?s j" unfolding shadow.lang.denotes_init_def S clash_states by blast
  with s(2) lang[of j 1] R obtain t where "vals.denotes_step clash (?s 0) (?b 1) t" unfolding lts_bisim_def by blast
  from ist[OF this] show False by simp
qed

end
