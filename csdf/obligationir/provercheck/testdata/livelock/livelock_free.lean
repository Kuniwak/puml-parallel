import Csdf_Diagram

set_option linter.style.nameCheck false

namespace Csdf_Obligation

def count : Val → Nat
  | .ValInt i => i.toNat
  | _ => 0

theorem livelock_free : csdf_livelock_free Csdf_Diagram.csdf_init Csdf_Diagram.csdf_trans := by
  apply Subrelation.wf (h₂ := (measure (fun s : csdf_state => count s.csdf_vars[0]!)).wf)
  intro s' s ⟨_, ht⟩
  simp only [Membership.mem, Set.Mem, Csdf_Diagram.csdf_trans] at ht
  obtain ⟨⟨i, hi, hp⟩, ⟨j, hj, hj'⟩⟩ := ht.2.2.2.2.2.2.2.2.2
  rw [hi] at hj; cases hj
  show count s'.csdf_vars[0]! < count s.csdf_vars[0]!
  rw [hj', hi]; simp [count]; omega

end Csdf_Obligation
