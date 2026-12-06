theory Livelock_Obligation
  imports Csdf_Value
begin

datatype st = St_a val val (* a (n, r) *)

(* TODO(csdf): not formalised; this predicate is uninterpreted. *)
(* n *)
consts csdf_type_n :: "val \<Rightarrow> bool"

(* TODO(csdf): not formalised; this predicate is uninterpreted. *)
(* r *)
consts csdf_type_r :: "val \<Rightarrow> bool"

definition init :: "st \<Rightarrow> bool"
  where "init s' \<equiv> \<exists>(csdf_v_n_u27u::val) (csdf_v_r_u27u::val). s' = St_a csdf_v_n_u27u csdf_v_r_u27u \<and> csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> csdf_type_r csdf_v_r_u27u \<and> csdf_wf csdf_v_r_u27u \<and> (csdf_v_n_u27u = (ValInt 0) \<and> csdf_v_r_u27u = (ValDict [([CHR 0x78, CHR 0x73], ValArray [ValFloat False 3 (-1), ValBool True, ValInt (-3)]), ([CHR 0xE5, CHR 0x90, CHR 0x8D, CHR 0xE5, CHR 0x89, CHR 0x8D], ValString [CHR 0x61, CHR 0x22, CHR 0x62])]))"

definition step :: "st \<Rightarrow> st \<Rightarrow> bool"
  where "step s s' \<equiv> (\<exists>(csdf_v_n::val) (csdf_v_r::val) (csdf_v_n_u27u::val) (csdf_v_r_u27u::val). s = St_a csdf_v_n csdf_v_r \<and> s' = St_a csdf_v_n_u27u csdf_v_r_u27u \<and> csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> csdf_type_r csdf_v_r_u27u \<and> csdf_wf csdf_v_r_u27u \<and> ((\<not> (csdf_v_n = (ValFloat False 1 0))) \<and> (\<not> (csdf_v_r = (ValArray [ValFloat False 3602879701896397 (-55), ValFloat False 1 (-1074), ValFloat True 8406091369059075 945, ValString [], ValBool False, ValDict []]))) \<and> csdf_v_n_u27u = (ValInt (-12345678901234567890)) \<and> csdf_v_r_u27u = csdf_v_r))"

inductive reachable :: "st \<Rightarrow> bool"
  where base: "init s \<Longrightarrow> reachable s"
  | step: "reachable s \<Longrightarrow> step s s' \<Longrightarrow> reachable s'"

definition tau_step :: "st \<Rightarrow> st \<Rightarrow> bool"
  where "tau_step s s' \<equiv> (\<exists>(csdf_v_n::val) (csdf_v_r::val) (csdf_v_n_u27u::val) (csdf_v_r_u27u::val). s = St_a csdf_v_n csdf_v_r \<and> s' = St_a csdf_v_n_u27u csdf_v_r_u27u \<and> csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> csdf_type_r csdf_v_r_u27u \<and> csdf_wf csdf_v_r_u27u \<and> ((\<not> (csdf_v_n = (ValFloat False 1 0))) \<and> (\<not> (csdf_v_r = (ValArray [ValFloat False 3602879701896397 (-55), ValFloat False 1 (-1074), ValFloat True 8406091369059075 945, ValString [], ValBool False, ValDict []]))) \<and> csdf_v_n_u27u = (ValInt (-12345678901234567890)) \<and> csdf_v_r_u27u = csdf_v_r))"

theorem livelock_free: "wf_on {s. reachable s} {(s', s). tau_step s s'}"
  oops

end
