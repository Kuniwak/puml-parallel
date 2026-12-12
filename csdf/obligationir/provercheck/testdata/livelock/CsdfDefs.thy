theory CsdfDefs
  imports Csdf_Value
begin

(* The DEFS of the countdown: the type Nat and its atoms. *)
definition NatValues :: "val set" where
  "NatValues = {v. \<exists>i. v = ValInt i \<and> 0 \<le> i}"

definition Pos :: "val \<Rightarrow> bool" where
  "Pos n \<equiv> (\<exists>i. n = ValInt i \<and> 0 < i)"

definition Dec :: "val \<Rightarrow> val \<Rightarrow> bool" where
  "Dec n n' \<equiv> (\<exists>i. n = ValInt i \<and> n' = ValInt (i - 1))"

end
