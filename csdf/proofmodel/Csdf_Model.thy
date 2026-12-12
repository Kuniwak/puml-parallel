theory Csdf_Model
  imports Csdf_Value
begin

(* The state of a model, as csdf/bmc/model State lays it out: the control
   state, the values of the variables and those of the ghosts, in the
   orders of the diagram and of the checks. *)
record csdf_state =
  csdf_control :: string
  csdf_vars :: "val list"
  csdf_ghosts :: "val list"

(* An event of a model: a channel with the values of its fields, tau, or
   the termination of an end edge. *)
datatype csdf_event = Csdf_Event string "val list" | Csdf_Tau | Csdf_Tick

(* The states a model reaches: the inductive closure of its transitions T
   from its initial states Init. *)
inductive csdf_reach :: "csdf_state set \<Rightarrow> (csdf_state \<times> csdf_event \<times> csdf_state) set \<Rightarrow> csdf_state \<Rightarrow> bool"
  for Init T
  where csdf_reach_init: "s \<in> Init \<Longrightarrow> csdf_reach Init T s"
  | csdf_reach_step: "csdf_reach Init T s \<Longrightarrow> (s, e, s') \<in> T \<Longrightarrow> csdf_reach Init T s'"

(* Every state reached holds Inv. *)
definition csdf_invariant :: "csdf_state set \<Rightarrow> (csdf_state \<times> csdf_event \<times> csdf_state) set \<Rightarrow> (csdf_state \<Rightarrow> bool) \<Rightarrow> bool" where
  "csdf_invariant Init T Inv \<longleftrightarrow> (\<forall>s. csdf_reach Init T s \<longrightarrow> Inv s)"

(* Every state reached has terminated, a state an end edge leaves, or
   takes a transition. *)
definition csdf_deadlock_free :: "csdf_state set \<Rightarrow> (csdf_state \<times> csdf_event \<times> csdf_state) set \<Rightarrow> csdf_state set \<Rightarrow> bool" where
  "csdf_deadlock_free Init T Ends \<longleftrightarrow> (\<forall>s. csdf_reach Init T s \<longrightarrow> s \<in> Ends \<or> (\<exists>e s'. (s, e, s') \<in> T))"

(* No state reached starts an infinite run of tau. *)
definition csdf_livelock_free :: "csdf_state set \<Rightarrow> (csdf_state \<times> csdf_event \<times> csdf_state) set \<Rightarrow> bool" where
  "csdf_livelock_free Init T \<longleftrightarrow> wf_on (Collect (csdf_reach Init T)) {(s', s). (s, Csdf_Tau, s') \<in> T}"

(* csdf_path T s tr s': from s, T reaches s' by a run whose events other
   than tau are tr. *)
inductive csdf_path :: "(csdf_state \<times> csdf_event \<times> csdf_state) set \<Rightarrow> csdf_state \<Rightarrow> csdf_event list \<Rightarrow> csdf_state \<Rightarrow> bool"
  for T
  where csdf_path_nil: "csdf_path T s [] s"
  | csdf_path_tau: "(s, Csdf_Tau, s1) \<in> T \<Longrightarrow> csdf_path T s1 tr s' \<Longrightarrow> csdf_path T s tr s'"
  | csdf_path_event: "(s, e, s1) \<in> T \<Longrightarrow> e \<noteq> Csdf_Tau \<Longrightarrow> csdf_path T s1 tr s' \<Longrightarrow> csdf_path T s (e # tr) s'"

(* The traces of a model: the events of its runs from an initial state,
   and those ending at a state an end edge leaves followed by its
   termination. *)
definition csdf_traces :: "csdf_state set \<Rightarrow> (csdf_state \<times> csdf_event \<times> csdf_state) set \<Rightarrow> csdf_state set \<Rightarrow> csdf_event list set" where
  "csdf_traces Init T Ends =
    {tr. \<exists>s0\<in>Init. \<exists>s. csdf_path T s0 tr s} \<union>
    {tr @ [Csdf_Tick] | tr. \<exists>s0\<in>Init. \<exists>s\<in>Ends. csdf_path T s0 tr s}"

(* A state refuses X when it is stable, taking no tau, and takes no event
   of X: termination when it is no state an end edge leaves. *)
definition csdf_refuses :: "(csdf_state \<times> csdf_event \<times> csdf_state) set \<Rightarrow> csdf_state set \<Rightarrow> csdf_state \<Rightarrow> csdf_event set \<Rightarrow> bool" where
  "csdf_refuses T Ends s X \<longleftrightarrow> (\<forall>s'. (s, Csdf_Tau, s') \<notin> T) \<and>
    (\<forall>e\<in>X. (e = Csdf_Tick \<longrightarrow> s \<notin> Ends) \<and> (e \<noteq> Csdf_Tick \<longrightarrow> (\<forall>s'. (s, e, s') \<notin> T)))"

(* The stable failures of a model: a trace with what the stable state it
   reaches refuses, and a trace ending in termination with any set. *)
definition csdf_failures :: "csdf_state set \<Rightarrow> (csdf_state \<times> csdf_event \<times> csdf_state) set \<Rightarrow> csdf_state set \<Rightarrow> (csdf_event list \<times> csdf_event set) set" where
  "csdf_failures Init T Ends =
    {(tr, X). \<exists>s0\<in>Init. \<exists>s. csdf_path T s0 tr s \<and> csdf_refuses T Ends s X} \<union>
    {(tr @ [Csdf_Tick], X) | tr X. \<exists>s0\<in>Init. \<exists>s\<in>Ends. csdf_path T s0 tr s}"

(* Spec \<sqsubseteq>T Impl: the traces of the Impl, of its initial states InitI,
   transitions TI and states EndsI an end edge leaves, are traces of the
   Spec. *)
definition csdf_traces_refine :: "csdf_state set \<Rightarrow> (csdf_state \<times> csdf_event \<times> csdf_state) set \<Rightarrow> csdf_state set \<Rightarrow>
    csdf_state set \<Rightarrow> (csdf_state \<times> csdf_event \<times> csdf_state) set \<Rightarrow> csdf_state set \<Rightarrow> bool" where
  "csdf_traces_refine InitS TS EndsS InitI TI EndsI \<longleftrightarrow> csdf_traces InitI TI EndsI \<subseteq> csdf_traces InitS TS EndsS"

(* Spec \<sqsubseteq>F Impl: the traces and the stable failures of the Impl are
   those of the Spec. *)
definition csdf_failures_refine :: "csdf_state set \<Rightarrow> (csdf_state \<times> csdf_event \<times> csdf_state) set \<Rightarrow> csdf_state set \<Rightarrow>
    csdf_state set \<Rightarrow> (csdf_state \<times> csdf_event \<times> csdf_state) set \<Rightarrow> csdf_state set \<Rightarrow> bool" where
  "csdf_failures_refine InitS TS EndsS InitI TI EndsI \<longleftrightarrow>
    csdf_traces_refine InitS TS EndsS InitI TI EndsI \<and> csdf_failures InitI TI EndsI \<subseteq> csdf_failures InitS TS EndsS"

end
