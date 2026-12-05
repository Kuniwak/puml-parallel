theory Livelock_Obligation
  imports Main "HOL-Library.Countable"
begin

datatype val = ValInt int
  | ValFloat bool nat int
  | ValString string
  | ValBool bool
  | ValArray "val list"
  | ValDict "(string \<times> val) list"
  | ValRecord val "(string \<times> val) list"
  | ValMap "(val \<times> val) list"

datatype st = St_s val val (* s (t, m) *)

(* TODO(csdf): not formalised; this predicate is uninterpreted. *)
(* 鍵 *)
consts csdf_type__u9375u :: "val \<Rightarrow> bool"

(* TODO(csdf): not formalised; this predicate is uninterpreted. *)
(* m *)
consts csdf_type_m :: "val \<Rightarrow> bool"

(* TODO(csdf): not formalised; this predicate is uninterpreted. *)
(* t *)
consts csdf_type_t :: "val \<Rightarrow> bool"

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

definition csdf_empty :: "val \<Rightarrow> bool"
  where "csdf_empty csdf_v_m \<equiv> csdf_is_map csdf_v_m \<and> (\<forall>(csdf_v_k::val). \<not> csdf_in csdf_v_k csdf_v_m)"

definition csdf_update :: "val \<Rightarrow> val \<Rightarrow> val \<Rightarrow> val \<Rightarrow> bool"
  where "csdf_update csdf_v_n csdf_v_m csdf_v_k csdf_v_v \<equiv> csdf_is_map csdf_v_n \<and> csdf_is_map csdf_v_m \<and> (csdf_in csdf_v_k csdf_v_n \<and> csdf_index csdf_v_n csdf_v_k = csdf_v_v \<and> (\<forall>(csdf_v_j::val). (\<not> (csdf_v_j = csdf_v_k)) \<longrightarrow> ((csdf_in csdf_v_j csdf_v_n \<longrightarrow> csdf_in csdf_v_j csdf_v_m) \<and> (csdf_in csdf_v_j csdf_v_m \<longrightarrow> (csdf_in csdf_v_j csdf_v_n \<and> csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j)))))"

definition csdf_frame0 :: "val \<Rightarrow> val \<Rightarrow> bool"
  where "csdf_frame0 csdf_v_n csdf_v_m \<equiv> csdf_is_map csdf_v_n \<and> csdf_is_map csdf_v_m \<and> (\<forall>(csdf_v_j::val). True \<longrightarrow> ((csdf_in csdf_v_j csdf_v_n \<longrightarrow> csdf_in csdf_v_j csdf_v_m) \<and> (csdf_in csdf_v_j csdf_v_m \<longrightarrow> (csdf_in csdf_v_j csdf_v_n \<and> csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j))))"

definition csdf_frame1 :: "val \<Rightarrow> val \<Rightarrow> val \<Rightarrow> bool"
  where "csdf_frame1 csdf_v_n csdf_v_m csdf_v_k1 \<equiv> csdf_is_map csdf_v_n \<and> csdf_is_map csdf_v_m \<and> (\<forall>(csdf_v_j::val). (\<not> (csdf_v_j = csdf_v_k1)) \<longrightarrow> ((csdf_in csdf_v_j csdf_v_n \<longrightarrow> csdf_in csdf_v_j csdf_v_m) \<and> (csdf_in csdf_v_j csdf_v_m \<longrightarrow> (csdf_in csdf_v_j csdf_v_n \<and> csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j))))"

definition csdf_at :: "val \<Rightarrow> val \<Rightarrow> bool"
  where "csdf_at t s \<equiv> (case t of ValRecord st fs \<Rightarrow> st = s | _ \<Rightarrow> False)"

definition csdf_state__u2euA :: val
  where "csdf_state__u2euA \<equiv> ValInt 0"

definition csdf_state__u2euB :: val
  where "csdf_state__u2euB \<equiv> ValInt 1"

lemma csdf_lemma_1: "\<forall>(csdf_v_m::val) (csdf_v_k::val). csdf_empty csdf_v_m \<longrightarrow> (\<not> csdf_in csdf_v_k csdf_v_m)"
  by (auto simp: csdf_empty_def csdf_update_def csdf_frame0_def csdf_frame1_def csdf_at_def csdf_state__u2euA_def csdf_state__u2euB_def split: val.splits)

lemma csdf_lemma_2: "\<forall>(csdf_v_n::val) (csdf_v_m::val) (csdf_v_k::val) (csdf_v_v::val). csdf_update csdf_v_n csdf_v_m csdf_v_k csdf_v_v \<longrightarrow> (csdf_in csdf_v_k csdf_v_n \<and> csdf_index csdf_v_n csdf_v_k = csdf_v_v \<and> (\<forall>(csdf_v_j::val). (\<not> (csdf_v_j = csdf_v_k)) \<longrightarrow> ((csdf_in csdf_v_j csdf_v_n \<longrightarrow> csdf_in csdf_v_j csdf_v_m) \<and> (csdf_in csdf_v_j csdf_v_m \<longrightarrow> (csdf_in csdf_v_j csdf_v_n \<and> csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j)))))"
  by (auto simp: csdf_empty_def csdf_update_def csdf_frame0_def csdf_frame1_def csdf_at_def csdf_state__u2euA_def csdf_state__u2euB_def split: val.splits)

lemma csdf_lemma_3: "\<forall>(csdf_v_n::val) (csdf_v_m::val). csdf_frame0 csdf_v_n csdf_v_m \<longrightarrow> (\<forall>(csdf_v_j::val). True \<longrightarrow> ((csdf_in csdf_v_j csdf_v_n \<longrightarrow> csdf_in csdf_v_j csdf_v_m) \<and> (csdf_in csdf_v_j csdf_v_m \<longrightarrow> (csdf_in csdf_v_j csdf_v_n \<and> csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j))))"
  by (auto simp: csdf_empty_def csdf_update_def csdf_frame0_def csdf_frame1_def csdf_at_def csdf_state__u2euA_def csdf_state__u2euB_def split: val.splits)

lemma csdf_lemma_4: "\<forall>(csdf_v_n::val) (csdf_v_m::val) (csdf_v_k1::val). csdf_frame1 csdf_v_n csdf_v_m csdf_v_k1 \<longrightarrow> (\<forall>(csdf_v_j::val). (\<not> (csdf_v_j = csdf_v_k1)) \<longrightarrow> ((csdf_in csdf_v_j csdf_v_n \<longrightarrow> csdf_in csdf_v_j csdf_v_m) \<and> (csdf_in csdf_v_j csdf_v_m \<longrightarrow> (csdf_in csdf_v_j csdf_v_n \<and> csdf_index csdf_v_n csdf_v_j = csdf_index csdf_v_m csdf_v_j))))"
  by (auto simp: csdf_empty_def csdf_update_def csdf_frame0_def csdf_frame1_def csdf_at_def csdf_state__u2euA_def csdf_state__u2euB_def split: val.splits)

lemma csdf_lemma_5: "\<forall>(csdf_v_t::val). \<not> (csdf_at csdf_v_t csdf_state__u2euA \<and> csdf_at csdf_v_t csdf_state__u2euB)"
  by (auto simp: csdf_empty_def csdf_update_def csdf_frame0_def csdf_frame1_def csdf_at_def csdf_state__u2euA_def csdf_state__u2euB_def split: val.splits)

definition init :: "st \<Rightarrow> bool"
  where "init s' \<equiv> \<exists>(csdf_v_t_u27u::val) (csdf_v_m_u27u::val). s' = St_s csdf_v_t_u27u csdf_v_m_u27u \<and> csdf_type_t csdf_v_t_u27u \<and> csdf_wf csdf_v_t_u27u \<and> csdf_type_m csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> (csdf_at csdf_v_t_u27u csdf_state__u2euA \<and> csdf_empty csdf_v_m_u27u)"

definition step :: "st \<Rightarrow> st \<Rightarrow> bool"
  where "step s s' \<equiv> (\<exists>(csdf_v_t::val) (csdf_v_m::val) (csdf_v_t_u27u::val) (csdf_v_m_u27u::val). s = St_s csdf_v_t csdf_v_m \<and> s' = St_s csdf_v_t_u27u csdf_v_m_u27u \<and> csdf_type_t csdf_v_t_u27u \<and> csdf_wf csdf_v_t_u27u \<and> csdf_type_m csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> (csdf_at csdf_v_t csdf_state__u2euA \<and> csdf_at csdf_v_t_u27u csdf_state__u2euB \<and> csdf_frame0 csdf_v_m_u27u csdf_v_m)) \<or> (\<exists>(csdf_v_t::val) (csdf_v_m::val) (csdf_v_t_u27u::val) (csdf_v_m_u27u::val). s = St_s csdf_v_t csdf_v_m \<and> s' = St_s csdf_v_t_u27u csdf_v_m_u27u \<and> csdf_type_t csdf_v_t_u27u \<and> csdf_wf csdf_v_t_u27u \<and> csdf_type_m csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> (csdf_at csdf_v_t csdf_state__u2euB \<and> csdf_at csdf_v_t_u27u csdf_state__u2euA \<and> (\<exists>(csdf_v_k::val). csdf_type__u9375u csdf_v_k \<and> csdf_wf csdf_v_k \<and> (csdf_update csdf_v_m_u27u csdf_v_m csdf_v_k csdf_v_t)))) \<or> (\<exists>(csdf_v_t::val) (csdf_v_m::val) (csdf_v_t_u27u::val) (csdf_v_m_u27u::val). s = St_s csdf_v_t csdf_v_m \<and> s' = St_s csdf_v_t_u27u csdf_v_m_u27u \<and> csdf_type_t csdf_v_t_u27u \<and> csdf_wf csdf_v_t_u27u \<and> csdf_type_m csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> (csdf_at csdf_v_t csdf_state__u2euB \<and> csdf_at csdf_v_t_u27u csdf_state__u2euB \<and> (\<exists>(csdf_v_k::val). csdf_type__u9375u csdf_v_k \<and> csdf_wf csdf_v_k \<and> (csdf_frame1 csdf_v_m_u27u csdf_v_m csdf_v_k \<and> (\<not> csdf_in csdf_v_k csdf_v_m_u27u))))) \<or> (\<exists>(csdf_v_t::val) (csdf_v_m::val) (csdf_v_t_u27u::val) (csdf_v_m_u27u::val). s = St_s csdf_v_t csdf_v_m \<and> s' = St_s csdf_v_t_u27u csdf_v_m_u27u \<and> csdf_type_t csdf_v_t_u27u \<and> csdf_wf csdf_v_t_u27u \<and> csdf_type_m csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> ((csdf_at csdf_v_t csdf_state__u2euA \<or> csdf_at csdf_v_t csdf_state__u2euB) \<and> csdf_at csdf_v_t_u27u csdf_state__u2euA \<and> csdf_frame0 csdf_v_m_u27u csdf_v_m))"

inductive reachable :: "st \<Rightarrow> bool"
  where base: "init s \<Longrightarrow> reachable s"
  | step: "reachable s \<Longrightarrow> step s s' \<Longrightarrow> reachable s'"

definition tau_step :: "st \<Rightarrow> st \<Rightarrow> bool"
  where "tau_step s s' \<equiv> (\<exists>(csdf_v_t::val) (csdf_v_m::val) (csdf_v_t_u27u::val) (csdf_v_m_u27u::val). s = St_s csdf_v_t csdf_v_m \<and> s' = St_s csdf_v_t_u27u csdf_v_m_u27u \<and> csdf_type_t csdf_v_t_u27u \<and> csdf_wf csdf_v_t_u27u \<and> csdf_type_m csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> (csdf_at csdf_v_t csdf_state__u2euA \<and> csdf_at csdf_v_t_u27u csdf_state__u2euB \<and> csdf_frame0 csdf_v_m_u27u csdf_v_m)) \<or> (\<exists>(csdf_v_t::val) (csdf_v_m::val) (csdf_v_t_u27u::val) (csdf_v_m_u27u::val). s = St_s csdf_v_t csdf_v_m \<and> s' = St_s csdf_v_t_u27u csdf_v_m_u27u \<and> csdf_type_t csdf_v_t_u27u \<and> csdf_wf csdf_v_t_u27u \<and> csdf_type_m csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> (csdf_at csdf_v_t csdf_state__u2euB \<and> csdf_at csdf_v_t_u27u csdf_state__u2euA \<and> (\<exists>(csdf_v_k::val). csdf_type__u9375u csdf_v_k \<and> csdf_wf csdf_v_k \<and> (csdf_update csdf_v_m_u27u csdf_v_m csdf_v_k csdf_v_t)))) \<or> (\<exists>(csdf_v_t::val) (csdf_v_m::val) (csdf_v_t_u27u::val) (csdf_v_m_u27u::val). s = St_s csdf_v_t csdf_v_m \<and> s' = St_s csdf_v_t_u27u csdf_v_m_u27u \<and> csdf_type_t csdf_v_t_u27u \<and> csdf_wf csdf_v_t_u27u \<and> csdf_type_m csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> (csdf_at csdf_v_t csdf_state__u2euB \<and> csdf_at csdf_v_t_u27u csdf_state__u2euB \<and> (\<exists>(csdf_v_k::val). csdf_type__u9375u csdf_v_k \<and> csdf_wf csdf_v_k \<and> (csdf_frame1 csdf_v_m_u27u csdf_v_m csdf_v_k \<and> (\<not> csdf_in csdf_v_k csdf_v_m_u27u))))) \<or> (\<exists>(csdf_v_t::val) (csdf_v_m::val) (csdf_v_t_u27u::val) (csdf_v_m_u27u::val). s = St_s csdf_v_t csdf_v_m \<and> s' = St_s csdf_v_t_u27u csdf_v_m_u27u \<and> csdf_type_t csdf_v_t_u27u \<and> csdf_wf csdf_v_t_u27u \<and> csdf_type_m csdf_v_m_u27u \<and> csdf_wf csdf_v_m_u27u \<and> ((csdf_at csdf_v_t csdf_state__u2euA \<or> csdf_at csdf_v_t csdf_state__u2euB) \<and> csdf_at csdf_v_t_u27u csdf_state__u2euA \<and> csdf_frame0 csdf_v_m_u27u csdf_v_m))"

theorem livelock_free: "wf_on {s. reachable s} {(s', s). tau_step s s'}"
  oops

end
