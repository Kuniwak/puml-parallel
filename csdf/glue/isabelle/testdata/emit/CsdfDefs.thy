theory CsdfDefs
  imports Csdf_Value
begin

(* The DEFS of the emit cases: the type Count and the atoms of the
   counter. *)
definition CountValues :: "val set" where
  "CountValues = ValInt ` {0..3}"

definition Pos :: "val \<Rightarrow> bool" where
  "Pos n \<equiv> (\<exists>i. n = ValInt i \<and> 0 < i)"

definition AtZero :: "val \<Rightarrow> bool" where
  "AtZero n \<equiv> n = ValInt 0"

definition Dec :: "val \<Rightarrow> val \<Rightarrow> bool" where
  "Dec n n' \<equiv> (\<exists>i. n = ValInt i \<and> n' = ValInt (i - 1))"

end
