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

end
