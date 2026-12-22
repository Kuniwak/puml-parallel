(* The meaning of a model (Model_Spec) in each mode, as a labelled transition system (LTS_Spec): the finite mode tries the
   events of the event enumerator, and the infinite mode every event of the event predicate.
   For a model of both modes, the finite mode's system is a part of the infinite mode's, so its reachable states and
   traces are the infinite mode's, and a reachable state breaking a safety property that the finite mode finds breaks
   it in the infinite mode too. *)
theory Model_Proofs imports Model_Spec LTS_Proofs begin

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
