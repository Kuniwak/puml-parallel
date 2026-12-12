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

-- Every state reached holds Inv.
def csdf_invariant (Init : Set csdf_state) (T : Set (csdf_state × csdf_event × csdf_state))
    (Inv : csdf_state → Prop) : Prop :=
  ∀ s, csdf_reach Init T s → Inv s

-- Every state reached has terminated, a state an end edge leaves, or
-- takes a transition.
def csdf_deadlock_free (Init : Set csdf_state) (T : Set (csdf_state × csdf_event × csdf_state))
    (Ends : Set csdf_state) : Prop :=
  ∀ s, csdf_reach Init T s → s ∈ Ends ∨ ∃ e s', (s, e, s') ∈ T

-- No state reached starts an infinite run of tau.
def csdf_livelock_free (Init : Set csdf_state) (T : Set (csdf_state × csdf_event × csdf_state)) : Prop :=
  WellFounded (fun s' s => csdf_reach Init T s ∧ (s, csdf_event.Csdf_Tau, s') ∈ T)

-- csdf_path T s tr s': from s, T reaches s' by a run whose events other
-- than tau are tr.
inductive csdf_path (T : Set (csdf_state × csdf_event × csdf_state)) :
    csdf_state → List csdf_event → csdf_state → Prop where
  | csdf_path_nil {s : csdf_state} : csdf_path T s [] s
  | csdf_path_tau {s s1 s' : csdf_state} {tr : List csdf_event} :
      (s, csdf_event.Csdf_Tau, s1) ∈ T → csdf_path T s1 tr s' → csdf_path T s tr s'
  | csdf_path_event {s s1 s' : csdf_state} {e : csdf_event} {tr : List csdf_event} :
      (s, e, s1) ∈ T → e ≠ csdf_event.Csdf_Tau → csdf_path T s1 tr s' → csdf_path T s (e :: tr) s'

-- The traces of a model: the events of its runs from an initial state,
-- and those ending at a state an end edge leaves followed by its
-- termination.
def csdf_traces (Init : Set csdf_state) (T : Set (csdf_state × csdf_event × csdf_state))
    (Ends : Set csdf_state) : Set (List csdf_event) :=
  {tr | ∃ s0 ∈ Init, ∃ s, csdf_path T s0 tr s} ∪
  {tr | ∃ tr', tr = tr' ++ [csdf_event.Csdf_Tick] ∧ ∃ s0 ∈ Init, ∃ s ∈ Ends, csdf_path T s0 tr' s}

-- A state refuses X when it is stable, taking no tau, and takes no event
-- of X: termination when it is no state an end edge leaves.
def csdf_refuses (T : Set (csdf_state × csdf_event × csdf_state)) (Ends : Set csdf_state)
    (s : csdf_state) (X : Set csdf_event) : Prop :=
  (∀ s', (s, csdf_event.Csdf_Tau, s') ∉ T) ∧
  ∀ e ∈ X, (e = csdf_event.Csdf_Tick → s ∉ Ends) ∧ (e ≠ csdf_event.Csdf_Tick → ∀ s', (s, e, s') ∉ T)

-- The stable failures of a model: a trace with what the stable state it
-- reaches refuses, and a trace ending in termination with any set.
def csdf_failures (Init : Set csdf_state) (T : Set (csdf_state × csdf_event × csdf_state))
    (Ends : Set csdf_state) : Set (List csdf_event × Set csdf_event) :=
  {f | ∃ s0 ∈ Init, ∃ s, csdf_path T s0 f.1 s ∧ csdf_refuses T Ends s f.2} ∪
  {f | ∃ tr', f.1 = tr' ++ [csdf_event.Csdf_Tick] ∧ ∃ s0 ∈ Init, ∃ s ∈ Ends, csdf_path T s0 tr' s}

-- Spec ⊑T Impl: the traces of the Impl, of its initial states InitI,
-- transitions TI and states EndsI an end edge leaves, are traces of the
-- Spec.
def csdf_traces_refine (InitS : Set csdf_state) (TS : Set (csdf_state × csdf_event × csdf_state))
    (EndsS InitI : Set csdf_state) (TI : Set (csdf_state × csdf_event × csdf_state)) (EndsI : Set csdf_state) : Prop :=
  csdf_traces InitI TI EndsI ⊆ csdf_traces InitS TS EndsS

-- Spec ⊑F Impl: the traces and the stable failures of the Impl are those
-- of the Spec.
def csdf_failures_refine (InitS : Set csdf_state) (TS : Set (csdf_state × csdf_event × csdf_state))
    (EndsS InitI : Set csdf_state) (TI : Set (csdf_state × csdf_event × csdf_state)) (EndsI : Set csdf_state) : Prop :=
  csdf_traces_refine InitS TS EndsS InitI TI EndsI ∧ csdf_failures InitI TI EndsI ⊆ csdf_failures InitS TS EndsS
