theory CsdfDefs
  imports Csdf_Model
begin

(* The DEFS of the obligation cases: the type Count, the atoms of the
   counter (testdata/emit) and its invariant Bounded. *)
definition CountValues :: "val set" where
  "CountValues = ValInt ` {0..3}"

definition Pos :: "val \<Rightarrow> bool" where
  "Pos n \<equiv> (\<exists>i. n = ValInt i \<and> 0 < i)"

definition AtZero :: "val \<Rightarrow> bool" where
  "AtZero n \<equiv> n = ValInt 0"

definition Dec :: "val \<Rightarrow> val \<Rightarrow> bool" where
  "Dec n n' \<equiv> (\<exists>i. n = ValInt i \<and> n' = ValInt (i - 1))"

definition Bounded :: "csdf_state \<Rightarrow> bool" where
  "Bounded s \<longleftrightarrow> csdf_vars s ! 0 \<in> CountValues"

end
