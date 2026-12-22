(* The meaning of a model in each mode: its transitions, reachable states, traces and stable failures.
   A model is what emit writes in one language: the parts of MODEL_ja.md (Model_Spec).
   An internal representation, which keeps the text of each declaration of CSDF-LANG opaque, is not a model;
   Model_Of_IR states which models are generated from one.
   The finite mode tries the events of the event enumerator, and the infinite mode every event of the event predicate.
   For a model of both modes, the finite mode's transitions, reachable states and traces are the infinite mode's, so
   a reachable state breaking a safety property that the finite mode finds breaks it in the infinite mode too. *)
theory Model_Semantics imports Model_Spec begin

context model_infinite begin

(* step s b s'：s から、事後状態をもつ辺で、イベント b により s' に移る。終端の辺は事後状態をもたないので、step に入らない。 *)
definition step :: "'s \<Rightarrow> 'a event \<Rightarrow> 's \<Rightarrow> bool" where
  "step s b s' \<longleftrightarrow> (\<exists>e t. (state_id s, e, Some t) \<in> set edges \<and> is_event e s b \<and> guard_infinite e s b \<and> trans_infinite e s b s')"

(* ✓ は事後状態をもたないので、事前状態の性質である。 *)
definition terminates :: "'s \<Rightarrow> bool" where
  "terminates s \<longleftrightarrow> (\<exists>e. (state_id s, e, None) \<in> set edges \<and> guard_infinite e s Tick)"

inductive reach :: "'s \<Rightarrow> bool" where
  start: "init_infinite s \<Longrightarrow> reach s"
| succ:  "reach s \<Longrightarrow> step s b s' \<Longrightarrow> reach s'"

(* 安全性の証明に使う不変条件の規則。 *)
theorem invariant:
  assumes base: "\<And>s. init_infinite s \<Longrightarrow> I s"
      and pres: "\<And>s b s'. I s \<Longrightarrow> step s b s' \<Longrightarrow> I s'"
      and r: "reach s"
  shows "I s"
  using r by induction (auto intro: base pres)

(* after s t s'：s から、可視イベントの列 t で s' に移る。内部イベントの遷移は列に現れない。 *)
inductive after :: "'s \<Rightarrow> 'a event list \<Rightarrow> 's \<Rightarrow> bool" where
  nil: "after s [] s"
| tau: "step s (Tau x) s' \<Longrightarrow> after s' t s'' \<Longrightarrow> after s t s''"
| vis: "step s (Visible a) s' \<Longrightarrow> after s' t s'' \<Longrightarrow> after s (Visible a # t) s''"

definition traces :: "'a event list set" where
  "traces = {t. \<exists>s0 s. init_infinite s0 \<and> after s0 t s}
          \<union> {t @ [Tick] | t. \<exists>s0 s. init_infinite s0 \<and> after s0 t s \<and> terminates s}"

lemma empty_trace: "init_infinite s \<Longrightarrow> [] \<in> traces"
  by (auto simp: traces_def intro: after.nil)

definition stable :: "'s \<Rightarrow> bool" where
  "stable s \<longleftrightarrow> \<not> (\<exists>x s'. step s (Tau x) s')"

(* 安定な状態 s は、X のどのイベントでも移れないとき X を拒否する。 *)
definition refuses :: "'s \<Rightarrow> 'a event set \<Rightarrow> bool" where
  "refuses s X \<longleftrightarrow> stable s \<and> (\<forall>x. Tau x \<notin> X)
     \<and> (Tick \<in> X \<longrightarrow> \<not> terminates s)
     \<and> (\<forall>a. Visible a \<in> X \<longrightarrow> \<not> (\<exists>s'. step s (Visible a) s'))"

definition failures :: "('a event list \<times> 'a event set) set" where
  "failures =
     {(t, X). \<exists>s0 s. init_infinite s0 \<and> after s0 t s \<and> refuses s X}
   \<union> {(t, X). \<exists>s0 s. init_infinite s0 \<and> after s0 t s \<and> terminates s \<and> Tick \<notin> X \<and> (\<forall>x. Tau x \<notin> X)}
   \<union> {(t @ [Tick], X) | t X. \<exists>s0 s. init_infinite s0 \<and> after s0 t s \<and> terminates s}"

(* 失敗の列はどれもモデルのトレースである。 *)
theorem failures_traces: "(t, X) \<in> failures \<Longrightarrow> t \<in> traces"
  unfolding failures_def traces_def by blast

end

context model_finite begin

(* 有限モードの遷移：イベント列挙子のイベントだけを試す。 *)
definition step_finite :: "'s \<Rightarrow> 'a event \<Rightarrow> 's \<Rightarrow> bool" where
  "step_finite s b s' \<longleftrightarrow> (\<exists>e t. (state_id s, e, Some t) \<in> set edges \<and> b \<in> set (events_finite e s)
     \<and> guard_finite e s b \<and> s' \<in> set (trans_finite e s b))"

definition terminates_finite :: "'s \<Rightarrow> bool" where
  "terminates_finite s \<longleftrightarrow> (\<exists>e. (state_id s, e, None) \<in> set edges \<and> Tick \<in> set (events_finite e s) \<and> guard_finite e s Tick)"

inductive reach_finite :: "'s \<Rightarrow> bool" where
  start: "s \<in> set init_finite \<Longrightarrow> reach_finite s"
| succ:  "reach_finite s \<Longrightarrow> step_finite s b s' \<Longrightarrow> reach_finite s'"

inductive after_finite :: "'s \<Rightarrow> 'a event list \<Rightarrow> 's \<Rightarrow> bool" where
  nil: "after_finite s [] s"
| tau: "step_finite s (Tau x) s' \<Longrightarrow> after_finite s' t s'' \<Longrightarrow> after_finite s t s''"
| vis: "step_finite s (Visible a) s' \<Longrightarrow> after_finite s' t s'' \<Longrightarrow> after_finite s (Visible a # t) s''"

definition traces_finite :: "'a event list set" where
  "traces_finite = {t. \<exists>s0 s. s0 \<in> set init_finite \<and> after_finite s0 t s}
          \<union> {t @ [Tick] | t. \<exists>s0 s. s0 \<in> set init_finite \<and> after_finite s0 t s \<and> terminates_finite s}"

end

context model_both begin

theorem step_finite_sound: "step_finite s b s' \<Longrightarrow> step s b s'"
proof -
  assume "step_finite s b s'"
  then obtain e t where o: "(state_id s, e, Some t) \<in> set edges" and b: "b \<in> set (events_finite e s)"
    and g: "guard_finite e s b" and s': "s' \<in> set (trans_finite e s b)"
    unfolding step_finite_def by blast
  from events_sound[OF o b] have i: "is_event e s b" .
  from guard_sound[OF o i] g have "guard_infinite e s b" by simp
  moreover from trans_sound[OF o i g s'] have "trans_infinite e s b s'" .
  ultimately show "step s b s'" unfolding step_def using o i by blast
qed

theorem terminates_finite_sound: "terminates_finite s \<Longrightarrow> terminates s"
proof -
  assume "terminates_finite s"
  then obtain e where o: "(state_id s, e, None) \<in> set edges" and b: "Tick \<in> set (events_finite e s)"
    and g: "guard_finite e s Tick"
    unfolding terminates_finite_def by blast
  from events_sound[OF o b] have i: "is_event e s Tick" .
  from guard_sound[OF o i] g have "guard_infinite e s Tick" by simp
  then show "terminates s" unfolding terminates_def using o by blast
qed

theorem reach_finite_sound: "reach_finite s \<Longrightarrow> reach s"
proof (induction rule: reach_finite.induct)
  case (start s) thus ?case by (rule reach.start[OF init_sound])
next
  case (succ s b s') show ?case by (rule reach.succ[OF succ.IH step_finite_sound[OF succ.hyps(2)]])
qed

lemma after_finite_sound: "after_finite s t s' \<Longrightarrow> after s t s'"
proof (induction rule: after_finite.induct)
  case (nil s) thus ?case by (rule after.nil)
next
  case (tau s x s' t s'') show ?case by (rule after.tau[OF step_finite_sound[OF tau.hyps(1)] tau.IH])
next
  case (vis s a s' t s'') show ?case by (rule after.vis[OF step_finite_sound[OF vis.hyps(1)] vis.IH])
qed

theorem traces_finite_sound: "traces_finite \<subseteq> traces"
proof
  fix u assume "u \<in> traces_finite"
  then consider (run) s0 s where "s0 \<in> set init_finite" "after_finite s0 u s"
    | (tick) t s0 s where "u = t @ [Tick]" "s0 \<in> set init_finite" "after_finite s0 t s" "terminates_finite s"
    unfolding traces_finite_def by blast
  then show "u \<in> traces"
  proof cases
    case run
    hence "init_infinite s0" "after s0 u s" using init_sound after_finite_sound by blast+
    thus ?thesis unfolding traces_def by blast
  next
    case tick
    hence "init_infinite s0" "after s0 t s" "terminates s" using init_sound after_finite_sound terminates_finite_sound by blast+
    thus ?thesis unfolding traces_def using tick(1) by blast
  qed
qed

end

end
