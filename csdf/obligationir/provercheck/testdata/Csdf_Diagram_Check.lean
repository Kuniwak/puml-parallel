-- Checks of the model the reference glue emits of the counter
-- (csdf/bmc/leanglue/testdata/emit): it starts at 3, counts down by tau,
-- stops only at zero, and ends from b.
import Csdf_Diagram

namespace Csdf_Diagram

variable (csdf_env_0 : Val → Prop)

abbrev at_ (c : String) (i : Int) : csdf_state := ⟨c, [.ValInt i], []⟩

theorem csdf_init_at_three : at_ "a" 3 ∈ csdf_init := by
  simp [Membership.mem, Set.Mem, setOf, csdf_init, CountValues]

theorem csdf_counts_down : (at_ "a" 3, csdf_event.Csdf_Tau, at_ "a" 2) ∈ csdf_trans csdf_env_0 := by
  simp [Membership.mem, Set.Mem, setOf, csdf_trans, CountValues, Pos, Dec]

theorem csdf_stops_only_at_zero : (at_ "a" 3, csdf_event.Csdf_Event "stop" [], at_ "b" 3) ∉ csdf_trans csdf_env_0 := by
  simp [Membership.mem, Set.Mem, csdf_trans, AtZero]

theorem csdf_reaches_two : csdf_reach csdf_init (csdf_trans csdf_env_0) (at_ "a" 2) :=
  .csdf_reach_step (.csdf_reach_init csdf_init_at_three) (csdf_counts_down csdf_env_0)

theorem csdf_ends_at_b : at_ "b" 0 ∈ csdf_ends := by
  simp [Membership.mem, Set.Mem, csdf_ends]

end Csdf_Diagram


#print axioms Csdf_Diagram.csdf_reaches_two
#print axioms Csdf_Diagram.csdf_stops_only_at_zero
