(* The meaning of a model in each mode: its transitions, reachable states, traces and stable failures.
   A model is what emit writes in one language: the parts of MODEL_ja.md (Model_Spec).
   An internal representation, which keeps the text of each declaration of CSDF-LANG opaque, is not a model;
   Model_Of_IR_Spec states which models are generated from one.
   The traces and the stable failures are defined once, on a labelled transition system (LTS): its initial states,
   its transitions and its states that can terminate (✓). Each mode of a model is such a system:
   the finite mode tries the events of the event enumerator, and the infinite mode every event of the event predicate.
   For a model of both modes, the finite mode's system is a part of the infinite mode's, so its reachable states and
   traces are the infinite mode's, and a reachable state breaking a safety property that the finite mode finds breaks
   it in the infinite mode too. *)
theory Model_Proofs imports Model_Spec begin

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

(* 部分系：初期状態が他方のものであり、他方で到達可能な状態での遷移と終了が他方のものであるとき、
   到達状態とトレースは他方のものである。 *)
lemma lts_after_mono:
  assumes st: "\<And>s b s'. lts_reach init2 step2 s \<Longrightarrow> step1 s b s' \<Longrightarrow> step2 s b s'"
    and a: "lts_after step1 s t s'" and r: "lts_reach init2 step2 s"
  shows "lts_after step2 s t s' \<and> lts_reach init2 step2 s'"
  using a r
proof induction
  case (nil s) thus ?case by (simp add: lts_after.nil)
next
  case (tau s x s' t s'')
  have h: "step2 s (Tau x) s'" by (rule st[OF tau.prems tau.hyps(1)])
  from tau.IH[OF lts_reach.succ[OF tau.prems h]] show ?case using lts_after.tau[of step2, OF h] by simp
next
  case (vis s a s' t s'')
  have h: "step2 s (Visible a) s'" by (rule st[OF vis.prems vis.hyps(1)])
  from vis.IH[OF lts_reach.succ[OF vis.prems h]] show ?case using lts_after.vis[of step2, OF h] by simp
qed

lemma lts_reach_mono:
  assumes i: "\<And>s. init1 s \<Longrightarrow> init2 s" and st: "\<And>s b s'. lts_reach init2 step2 s \<Longrightarrow> step1 s b s' \<Longrightarrow> step2 s b s'"
    and r: "lts_reach init1 step1 s"
  shows "lts_reach init2 step2 s"
  using r
proof induction
  case (start s) show ?case using i[OF start] by (rule lts_reach.start)
next
  case (succ s b s') show ?case by (rule lts_reach.succ[OF succ.IH st[OF succ.IH succ.hyps(2)]])
qed

lemma lts_traces_mono:
  assumes i: "\<And>s. init1 s \<Longrightarrow> init2 s" and st: "\<And>s b s'. lts_reach init2 step2 s \<Longrightarrow> step1 s b s' \<Longrightarrow> step2 s b s'"
    and te: "\<And>s. lts_reach init2 step2 s \<Longrightarrow> term1 s \<Longrightarrow> term2 s"
  shows "lts_traces init1 step1 term1 \<subseteq> lts_traces init2 step2 term2"
proof
  have that_run: "init2 s0 \<and> lts_after step2 s0 t s \<and> lts_reach init2 step2 s" if "init1 s0" "lts_after step1 s0 t s" for s0 t s
    using i[OF that(1)] lts_after_mono[of init2 step2 step1, OF st that(2) lts_reach.start[of init2, OF i[OF that(1)]]] by simp
  fix u assume "u \<in> lts_traces init1 step1 term1"
  then consider (run) s0 s where "init1 s0" "lts_after step1 s0 u s"
    | (tick) t s0 s where "u = t @ [Tick]" "init1 s0" "lts_after step1 s0 t s" "term1 s"
    unfolding lts_traces_def by blast
  then show "u \<in> lts_traces init2 step2 term2"
  proof cases
    case run
    from \<open>init1 s0\<close> \<open>lts_after step1 s0 u s\<close> have "init2 s0 \<and> lts_after step2 s0 u s" using that_run by blast
    thus ?thesis unfolding lts_traces_def by blast
  next
    case tick
    from that_run[OF tick(2,3)] have a: "init2 s0" "lts_after step2 s0 t s" "lts_reach init2 step2 s" by simp_all
    with te[OF a(3) tick(4)] show ?thesis unfolding lts_traces_def using tick(1) by blast
  qed
qed

context model_infinite begin

(* ✓ は事後状態をもたないので、事前状態の性質である。 *)
definition terminates :: "'s \<Rightarrow> bool" where
  "terminates s \<longleftrightarrow> (\<exists>e. (state_id s, e, None) \<in> set edges \<and> guard_infinite e s Tick)"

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

theorem step_finite_sound: "reach s \<Longrightarrow> step_finite s b s' \<Longrightarrow> step s b s'"
proof -
  assume r: "reach s" and "step_finite s b s'"
  then obtain e t where o: "(state_id s, e, Some t) \<in> set edges" and b: "b \<in> set (events_finite e s)"
    and g: "guard_finite e s b" and s': "s' \<in> set (trans_finite e s b)"
    unfolding step_finite_def by blast
  from events_sound[OF o b] have i: "is_event e s b" .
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
  from events_sound[OF o b] have i: "is_event e s Tick" .
  from guard_sound[OF r o i] g have "guard_infinite e s Tick" by simp
  then show "terminates s" unfolding terminates_def using o by blast
qed

theorem reach_finite_sound: "reach_finite s \<Longrightarrow> reach s"
  by (rule lts_reach_mono[OF init_sound step_finite_sound])

theorem traces_finite_sound: "traces_finite \<subseteq> traces"
  by (rule lts_traces_mono[OF init_sound step_finite_sound terminates_finite_sound])

end

end
