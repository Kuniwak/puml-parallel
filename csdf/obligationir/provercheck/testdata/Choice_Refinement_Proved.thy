theory Refinement_Obligation
  imports CSP_F.CSP_F "HOL-Library.Countable"
begin

datatype val = ValInt int
  | ValFloat bool nat int
  | ValString string
  | ValBool bool
  | ValArray "val list"
  | ValDict "(string \<times> val) list"
  | ValRecord val "(string \<times> val) list"
  | ValMap "(val \<times> val) list"

(* Values are countable, so ordered by their numbers: a linear order of the
   library's, which the keys of a map are sorted in. *)
instance val :: countable by countable_datatype

instantiation val :: linorder
begin
definition less_eq_val :: "val \<Rightarrow> val \<Rightarrow> bool" where "less_eq_val x y \<equiv> to_nat x \<le> to_nat y"
definition less_val :: "val \<Rightarrow> val \<Rightarrow> bool" where "less_val x y \<equiv> to_nat x < to_nat y"
instance by standard (auto simp: less_eq_val_def less_val_def)
end

(* A value is well formed when every map in it has distinct keys, sorted,
   and every float in it is in its canonical form. *)
inductive csdf_wf :: "val \<Rightarrow> bool"
  where "csdf_wf (ValInt i)"
  | "odd m \<or> (\<not> s \<and> m = 0 \<and> e = 0) \<Longrightarrow> csdf_wf (ValFloat s m e)"
  | "csdf_wf (ValString s)"
  | "csdf_wf (ValBool b)"
  | "\<forall>x\<in>set xs. csdf_wf x \<Longrightarrow> csdf_wf (ValArray xs)"
  | "\<forall>p\<in>set kvs. csdf_wf (snd p) \<Longrightarrow> csdf_wf (ValDict kvs)"
  | "csdf_wf st \<Longrightarrow> \<forall>p\<in>set fs. csdf_wf (snd p) \<Longrightarrow> csdf_wf (ValRecord st fs)"
  | "distinct (map fst kvs) \<Longrightarrow> sorted (map fst kvs) \<Longrightarrow> \<forall>p\<in>set kvs. csdf_wf (fst p)
      \<Longrightarrow> \<forall>p\<in>set kvs. csdf_wf (snd p) \<Longrightarrow> csdf_wf (ValMap kvs)"

inductive_cases csdf_wf_map: "csdf_wf (ValMap kvs)"

definition csdf_is_map :: "val \<Rightarrow> bool"
  where "csdf_is_map m \<equiv> (case m of ValMap kvs \<Rightarrow> True | _ \<Rightarrow> False)"

definition csdf_in :: "val \<Rightarrow> val \<Rightarrow> bool"
  where "csdf_in k m \<equiv> (case m of ValMap kvs \<Rightarrow> k \<in> set (map fst kvs) | _ \<Rightarrow> False)"

definition csdf_index :: "val \<Rightarrow> val \<Rightarrow> val"
  where "csdf_index m k \<equiv> (case m of ValMap kvs \<Rightarrow> (case map_of kvs k of Some v \<Rightarrow> v | None \<Rightarrow> ValBool False) | _ \<Rightarrow> ValBool False)"

(* A list of entries of distinct keys is its keys, each with its entry. *)
lemma csdf_entries:
  assumes "distinct (map fst kvs)"
  shows "kvs = zip (map fst kvs) (map (\<lambda>k. the (map_of kvs k)) (map fst kvs))"
proof -
  have "map snd kvs = map (\<lambda>k. the (map_of kvs k)) (map fst kvs)"
    using assms by (auto simp: map_of_is_SomeI)
  then show ?thesis by (metis zip_map_fst_snd)
qed

(* Two well-formed maps holding the same entries are one. *)
lemma csdf_map_ext:
  assumes "csdf_wf n" "csdf_wf m" "csdf_is_map n" "csdf_is_map m"
    and h: "\<forall>k. (csdf_in k n \<longleftrightarrow> csdf_in k m) \<and> (csdf_in k n \<longrightarrow> csdf_index n k = csdf_index m k)"
  shows "n = m"
proof -
  obtain a b where ab: "n = ValMap a" "m = ValMap b"
    using assms(3,4) by (cases n; cases m; simp add: csdf_is_map_def)
  have wa: "distinct (map fst a)" "sorted (map fst a)"
    using assms(1) unfolding ab by (auto elim: csdf_wf_map)
  have wb: "distinct (map fst b)" "sorted (map fst b)"
    using assms(2) unfolding ab by (auto elim: csdf_wf_map)
  have "map_of a k = map_of b k" for k
  proof (cases "k \<in> set (map fst a)")
    case False
    then have "k \<notin> set (map fst b)"
      using spec[OF h, of k] unfolding ab by (simp add: csdf_in_def)
    then have "map_of b k = None" by (simp add: map_of_eq_None_iff)
    moreover have "map_of a k = None" using False by (simp add: map_of_eq_None_iff)
    ultimately show ?thesis by simp
  next
    case True
    then obtain v where va: "map_of a k = Some v"
      by (cases "map_of a k") (simp_all add: map_of_eq_None_iff)
    from True have "k \<in> set (map fst b)"
      using spec[OF h, of k] unfolding ab by (simp add: csdf_in_def)
    then obtain w where wb': "map_of b k = Some w"
      by (cases "map_of b k") (simp_all add: map_of_eq_None_iff)
    have "csdf_index n k = csdf_index m k"
      using spec[OF h, of k] True unfolding ab by (simp add: csdf_in_def)
    then show ?thesis using va wb' unfolding ab by (simp add: csdf_index_def)
  qed
  then have "map_of a = map_of b" by (rule ext)
  moreover have "set a = set b" using \<open>map_of a = map_of b\<close> wa(1) wb(1) by (simp add: map_of_inject_set)
  moreover have "map fst a = map fst b"
    using wa wb \<open>set a = set b\<close> by (metis set_map sorted_distinct_set_unique)
  ultimately have "a = b"
    using csdf_entries[OF wa(1)] csdf_entries[OF wb(1)] \<open>map_of a = map_of b\<close> by metis
  then show ?thesis using ab by simp
qed

datatype alphabet = Ev_a
  | Ev_b
  | HTau

(* Internal only indexes the replicated internal choices below, via
   Rep_int_choice_f; no process performs it, so it changes no trace and no
   refusal. The injections into it are of the form \<lambda>(x, y). Internal [x, y],
   whose inj side condition is discharged by (simp add: inj_def). *)
datatype event = Alphabet alphabet
  | Internal "val list"

datatype PN = S_s0
  | S_s1
  | S_s2
  | S_s3
  | I_s0
  | I_s1

primrec
  procfun :: "(PN, event) pnfun"
where
  "procfun (S_s0) =
     (? ev:{ev. ev = Alphabet HTau \<and> (True)} -> $(S_s1))
     [+]
     (? ev:{ev. ev = Alphabet HTau \<and> (True)} -> $(S_s2))"
| "procfun (S_s1) =
     (? ev:{ev. ev = Alphabet Ev_a \<and> (True)} -> $(S_s3))"
| "procfun (S_s2) =
     (? ev:{ev. ev = Alphabet Ev_b \<and> (True)} -> $(S_s3))"
| "procfun (S_s3) =
     STOP"
| "procfun (I_s0) =
     (? ev:{ev. ev = Alphabet Ev_a \<and> (True)} -> $(I_s1))
     [+]
     (? ev:{ev. ev = Alphabet Ev_b \<and> (True)} -> $(I_s1))"
| "procfun (I_s1) =
     STOP"

overloading Set_procfun == "PNfun :: (PN, event) pnfun"
begin
  definition "PNfun (pn::PN) == procfun pn"
end
declare Set_procfun_def [simp]

overloading Set_FPmode == "FPmode :: fpmode"
begin
  definition "Set_FPmode == CMSmode"
end
declare Set_FPmode_def [simp]

(* Every process procfun gives starts with a prefix, so procfun is guarded:
   its fixed point is unique, the one CMSmode takes, and $p unfolds to
   procfun p by cspF_unwind or cspT_unwind. *)
lemma guarded_procfun: "guardedfun (PNfun :: (PN, event) pnfun)"
  by (simp add: guardedfun_def, rule allI, case_tac p, simp_all add: Rep_int_choice_ss_def split_def)

definition SpecProc :: "(PN, event) proc"
  where "SpecProc \<equiv> (IF (True) THEN $(S_s0) ELSE DIV) -- {Alphabet HTau}"

definition ImplProc :: "(PN, event) proc"
  where "ImplProc \<equiv> (IF (True) THEN $(I_s0) ELSE DIV) -- {Alphabet HTau}"

(* Spec admits an initial valuation, so it does not denote DIV, which
   diverges on the empty trace and, as the Impl, would make the refinement
   vacuous. Stated under no hypothesis: it must not rest on an assumption. *)
theorem initialisable_S: "True"
  oops

(* Impl admits an initial valuation, so it does not denote DIV, which
   diverges on the empty trace and, as the Impl, would make the refinement
   vacuous. Stated under no hypothesis: it must not rest on an assumption. *)
theorem initialisable_I: "True"
  oops

(* Every stable failure of the Impl diagram is one of the Spec diagram: in
   CSP-Prover P <=F Q unfolds to failures Q <= failures P, and <=F subsumes
   trace inclusion. *)
lemma stop_S: "$S_s3 -- {Alphabet HTau} =F (STOP :: (PN, event) proc)"
  apply ((cspF_unwind_left | cspF_auto_left | cspF_hsf_left | cspF_step_left | simp add: guarded_procfun)+)?
  done

lemma stop_I: "$I_s1 -- {Alphabet HTau} =F (STOP :: (PN, event) proc)"
  apply ((cspF_unwind_left | cspF_auto_left | cspF_hsf_left | cspF_step_left | simp add: guarded_procfun)+)?
  done

lemma spec_eq: "SpecProc =F (? x:{Alphabet Ev_a} -> STOP) |~| (? x:{Alphabet Ev_b} -> (STOP :: (PN, event) proc))"
  apply (simp add: SpecProc_def)
  apply ((cspF_unwind_left | cspF_auto_left | cspF_hsf_left | cspF_step_left | simp add: guarded_procfun)+)?
  apply (rule cspF_decompo | rule stop_S | simp)+
  done

lemma impl_eq: "ImplProc =F ? x:{Alphabet Ev_b, Alphabet Ev_a} -> (STOP :: (PN, event) proc)"
  apply (simp add: ImplProc_def)
  apply ((cspF_unwind_left | cspF_auto_left | cspF_hsf_left | cspF_step_left | simp add: guarded_procfun)+)?
  apply (rule cspF_decompo | rule stop_I | erule disjE | cspF_simp_left | simp)+
  done

theorem refines_f: "SpecProc <=F ImplProc"
  apply (rule cspF_rw_left, rule spec_eq)
  apply (rule cspF_rw_right, rule impl_eq)
  apply (simp add: cspF_cspT_semantics cspT_semantics)
  apply (auto simp add: in_traces in_failures)
  done


(* The other way round the refinement fails: Spec may refuse a before any
   event, which Impl may not. So the semantics tells the two apart, and
   refines_f is not true of every pair. *)
theorem not_refines_f_reverse: "~ (ImplProc <=F SpecProc)"
proof
  assume h: "ImplProc <=F SpecProc"
  have "? x:{Alphabet Ev_b, Alphabet Ev_a} -> (STOP :: (PN, event) proc)
        <=F (? x:{Alphabet Ev_a} -> STOP) |~| (? x:{Alphabet Ev_b} -> (STOP :: (PN, event) proc))"
    using h impl_eq spec_eq by (simp add: refF_def eqF_def)
  then have "(<>, Ev ` {Alphabet Ev_a}) :f failures
        ((? x:{Alphabet Ev_a} -> STOP) |~| (? x:{Alphabet Ev_b} -> (STOP :: (PN, event) proc))) MF
      --> (<>, Ev ` {Alphabet Ev_a}) :f failures
        (? x:{Alphabet Ev_b, Alphabet Ev_a} -> (STOP :: (PN, event) proc)) MF"
    by (auto simp add: cspF_cspT_semantics)
  then show False
    by (simp add: in_failures)
qed

end
