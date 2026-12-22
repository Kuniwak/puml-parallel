(* The meaning of a model in each mode: its transitions, reachable states, traces and stable failures.
   A model is what emit writes in one language: the parts of MODEL_ja.md (Model_Spec).
   An internal representation, which keeps the text of each declaration of CSDF-LANG opaque, is not a model;
   Model_Of_IR states which models are generated from one.
   The traces and the stable failures are defined once, on a labelled transition system (LTS): its initial states,
   its transitions and its states that can terminate (✓). Each mode of a model is such a system:
   the finite mode tries the events of the event enumerator, and the infinite mode every event of the event predicate.
   For a model of both modes, the finite mode's system is a part of the infinite mode's, so its reachable states and
   traces are the infinite mode's, and a reachable state breaking a safety property that the finite mode finds breaks
   it in the infinite mode too. *)
theory Model_Semantics imports Model_Spec begin

(* LTS の遷移の型：step s b s' は、状態 s からイベント b で状態 s' に移ることを表す。 *)
type_synonym ('s, 'a) step = "'s \<Rightarrow> 'a event \<Rightarrow> 's \<Rightarrow> bool"

inductive lts_reach :: "('s \<Rightarrow> bool) \<Rightarrow> ('s, 'a) step \<Rightarrow> 's \<Rightarrow> bool" for init step where
  start: "init s \<Longrightarrow> lts_reach init step s"
| succ:  "lts_reach init step s \<Longrightarrow> step s b s' \<Longrightarrow> lts_reach init step s'"

(* 安全性の証明に使う不変条件の規則。 *)
theorem lts_invariant:
  assumes base: "\<And>s. init s \<Longrightarrow> I s"
      and pres: "\<And>s b s'. I s \<Longrightarrow> step s b s' \<Longrightarrow> I s'"
      and r: "lts_reach init step s"
  shows "I s"
  using r by induction (auto intro: base pres)

(* lts_after step s t s'：s から、可視イベントの列 t で s' に移る。内部イベントの遷移は列に現れない。 *)
inductive lts_after :: "('s, 'a) step \<Rightarrow> 's \<Rightarrow> 'a event list \<Rightarrow> 's \<Rightarrow> bool" for step where
  nil: "lts_after step s [] s"
| tau: "step s (Tau x) s' \<Longrightarrow> lts_after step s' t s'' \<Longrightarrow> lts_after step s t s''"
| vis: "step s (Visible a) s' \<Longrightarrow> lts_after step s' t s'' \<Longrightarrow> lts_after step s (Visible a # t) s''"

(* トレース：✓ は事後状態をもたないので、終了しうる状態 term の性質として列の最後に付ける。 *)
definition lts_traces :: "('s \<Rightarrow> bool) \<Rightarrow> ('s, 'a) step \<Rightarrow> ('s \<Rightarrow> bool) \<Rightarrow> 'a event list set" where
  "lts_traces init step term = {t. \<exists>s0 s. init s0 \<and> lts_after step s0 t s}
     \<union> {t @ [Tick] | t. \<exists>s0 s. init s0 \<and> lts_after step s0 t s \<and> term s}"

definition lts_stable :: "('s, 'a) step \<Rightarrow> 's \<Rightarrow> bool" where
  "lts_stable step s \<longleftrightarrow> \<not> (\<exists>x s'. step s (Tau x) s')"

(* 安定な状態 s は、X のどのイベントでも移れないとき X を拒否する。 *)
definition lts_refuses :: "('s, 'a) step \<Rightarrow> ('s \<Rightarrow> bool) \<Rightarrow> 's \<Rightarrow> 'a event set \<Rightarrow> bool" where
  "lts_refuses step term s X \<longleftrightarrow> lts_stable step s \<and> (\<forall>x. Tau x \<notin> X)
     \<and> (Tick \<in> X \<longrightarrow> \<not> term s)
     \<and> (\<forall>a. Visible a \<in> X \<longrightarrow> \<not> (\<exists>s'. step s (Visible a) s'))"

definition lts_failures :: "('s \<Rightarrow> bool) \<Rightarrow> ('s, 'a) step \<Rightarrow> ('s \<Rightarrow> bool) \<Rightarrow> ('a event list \<times> 'a event set) set" where
  "lts_failures init step term =
     {(t, X). \<exists>s0 s. init s0 \<and> lts_after step s0 t s \<and> lts_refuses step term s X}
   \<union> {(t, X). \<exists>s0 s. init s0 \<and> lts_after step s0 t s \<and> term s \<and> Tick \<notin> X \<and> (\<forall>x. Tau x \<notin> X)}
   \<union> {(t @ [Tick], X) | t X. \<exists>s0 s. init s0 \<and> lts_after step s0 t s \<and> term s}"

(* 失敗の列はどれもトレースである。 *)
theorem lts_failures_traces: "(t, X) \<in> lts_failures init step term \<Longrightarrow> t \<in> lts_traces init step term"
  unfolding lts_failures_def lts_traces_def by blast

lemma lts_empty_trace: "init s \<Longrightarrow> [] \<in> lts_traces init step term"
  by (auto simp: lts_traces_def intro: lts_after.nil)

(* 部分系：初期状態・遷移・終了しうる状態がどれも他方のものであるとき、到達状態とトレースは他方のものである。 *)
lemma lts_after_mono:
  assumes "\<And>s b s'. step1 s b s' \<Longrightarrow> step2 s b s'" and "lts_after step1 s t s'"
  shows "lts_after step2 s t s'"
  using assms(2)
proof induction
  case (nil s) show ?case by (rule lts_after.nil)
next
  case (tau s x s' t s'') show ?case by (rule lts_after.tau[OF assms(1)[OF tau.hyps(1)] tau.IH])
next
  case (vis s a s' t s'') show ?case by (rule lts_after.vis[OF assms(1)[OF vis.hyps(1)] vis.IH])
qed

lemma lts_reach_mono:
  assumes "\<And>s. init1 s \<Longrightarrow> init2 s" "\<And>s b s'. step1 s b s' \<Longrightarrow> step2 s b s'" and "lts_reach init1 step1 s"
  shows "lts_reach init2 step2 s"
  using assms(3)
proof induction
  case (start s) show ?case using assms(1)[OF start] by (rule lts_reach.start)
next
  case (succ s b s') show ?case by (rule lts_reach.succ[OF succ.IH assms(2)[OF succ.hyps(2)]])
qed

lemma lts_traces_mono:
  assumes "\<And>s. init1 s \<Longrightarrow> init2 s" "\<And>s b s'. step1 s b s' \<Longrightarrow> step2 s b s'" "\<And>s. term1 s \<Longrightarrow> term2 s"
  shows "lts_traces init1 step1 term1 \<subseteq> lts_traces init2 step2 term2"
proof
  fix u assume "u \<in> lts_traces init1 step1 term1"
  then consider (run) s0 s where "init1 s0" "lts_after step1 s0 u s"
    | (tick) t s0 s where "u = t @ [Tick]" "init1 s0" "lts_after step1 s0 t s" "term1 s"
    unfolding lts_traces_def by blast
  then show "u \<in> lts_traces init2 step2 term2"
  proof cases
    case run
    have "init2 s0" using assms(1) run(1) .
    moreover have "lts_after step2 s0 u s" by (rule lts_after_mono[OF assms(2) run(2)])
    ultimately show ?thesis unfolding lts_traces_def by blast
  next
    case tick
    have "init2 s0" using assms(1) tick(2) .
    moreover have "lts_after step2 s0 t s" by (rule lts_after_mono[OF assms(2) tick(3)])
    moreover have "term2 s" using assms(3) tick(4) .
    ultimately show ?thesis unfolding lts_traces_def using tick(1) by blast
  qed
qed

context model_infinite begin

(* step s b s'：s から、事後状態をもつ辺で、イベント b により s' に移る。終端の辺は事後状態をもたないので、step に入らない。 *)
definition step :: "('s, 'a) step" where
  "step s b s' \<longleftrightarrow> (\<exists>e t. (state_id s, e, Some t) \<in> set edges \<and> is_event e s b \<and> guard_infinite e s b \<and> trans_infinite e s b s')"

(* ✓ は事後状態をもたないので、事前状態の性質である。 *)
definition terminates :: "'s \<Rightarrow> bool" where
  "terminates s \<longleftrightarrow> (\<exists>e. (state_id s, e, None) \<in> set edges \<and> guard_infinite e s Tick)"

abbreviation reach :: "'s \<Rightarrow> bool" where "reach \<equiv> lts_reach init_infinite step"
abbreviation traces :: "'a event list set" where "traces \<equiv> lts_traces init_infinite step terminates"
abbreviation failures :: "('a event list \<times> 'a event set) set" where "failures \<equiv> lts_failures init_infinite step terminates"

end

context model_finite begin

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
  by (rule lts_reach_mono[OF init_sound step_finite_sound])

theorem traces_finite_sound: "traces_finite \<subseteq> traces"
  by (rule lts_traces_mono[OF init_sound step_finite_sound terminates_finite_sound])

end

end
