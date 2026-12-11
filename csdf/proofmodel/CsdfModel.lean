import CsdfValue

set_option linter.style.nameCheck false

-- The state of a model, as csdf/bmc/model State lays it out: the control
-- state, the values of the variables and those of the ghosts, in the
-- orders of the diagram and of the checks.
structure csdf_state where
  csdf_control : String
  csdf_vars : List Val
  csdf_ghosts : List Val

-- An event of a model: a channel with the values of its fields, tau, or
-- the termination of an end edge.
inductive csdf_event where
  | Csdf_Event (channel : String) (fields : List Val)
  | Csdf_Tau
  | Csdf_Tick

-- The states a model reaches: the inductive closure of its transitions T
-- from its initial states Init.
inductive csdf_reach (Init : Set csdf_state) (T : Set (csdf_state × csdf_event × csdf_state)) :
    csdf_state → Prop where
  | csdf_reach_init {s : csdf_state} : s ∈ Init → csdf_reach Init T s
  | csdf_reach_step {s s' : csdf_state} {e : csdf_event} :
      csdf_reach Init T s → (s, e, s') ∈ T → csdf_reach Init T s'
