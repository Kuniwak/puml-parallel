(* The conditions of Glue_Spec can be met: a meaning of the ISTs that meets them, and a rendering that keeps it.
   The values are natural numbers; a truth value is 0 or 1, and an opaque adds up what its parts denote. *)
theory Glue_Examples imports Glue_Spec begin

definition the0 :: "nat option \<Rightarrow> nat" where "the0 u = (case u of Some v \<Rightarrow> v | None \<Rightarrow> 0)"
definition truth :: "bool \<Rightarrow> nat" where "truth b = (if b then 1 else 0)"

fun ev :: "nat env \<Rightarrow> nat env \<Rightarrow> nat env \<Rightarrow> ist \<Rightarrow> nat" and ev_part :: "nat env \<Rightarrow> nat env \<Rightarrow> nat env \<Rightarrow> part \<Rightarrow> nat" where
  "ev m r s (Opaque ps) = sum_list (map (ev_part m r s) ps)"
| "ev m r s (Conj gs) = truth (\<forall>x \<in> set (map (ev m r s) gs). x \<noteq> 0)"
| "ev m r s (RecvVar n) = the0 (m n)"
| "ev m r s (PreVar n) = the0 (r n)"
| "ev m r s (PostVar n) = the0 (s n)"
| "ev m r s (Member e f) = ev m r s e"
| "ev m r s (Subscript e i) = ev m r s e + ev m r s i"
| "ev m r s (Fst e) = ev m r s e"
| "ev m r s (Snd e) = ev m r s e"
| "ev m r s (Tuple a b) = ev m r s a + ev m r s b"
| "ev m r s (AtLocal d k i) = ev m r s d + ev m r s k"
| "ev m r s (Equal a b) = truth (ev m r s a = ev m r s b)"
| "ev m r s (Implies a b) = truth (ev m r s a = 0 \<or> ev m r s b \<noteq> 0)"
| "ev m r s (Absent d k) = ev m r s d + ev m r s k"
| "ev m r s (Conjoin ps) = truth (\<forall>x \<in> set (map (ev m r s) ps). x \<noteq> 0)"
| "ev m r s (RenameVars p vs) = ev m r s p"
| "ev m r s (KeepVars v a b) = truth (ev m r s a = ev m r s b)"
| "ev m r s (PutVars d a b k i p) = ev m r s a + ev m r s b + ev m r s k + ev m r s p"
| "ev m r s (RemoveVars d a b k) = ev m r s a + ev m r s b + ev m r s k"
| "ev_part m r s (Text t) = 1"
| "ev_part m r s (ConstText t n) = 1"
| "ev_part m r s (BoundText t n) = 1"
| "ev_part m r s (Sub e) = ev m r s e"

lemma truth_nz [simp]: "truth b \<noteq> 0 \<longleftrightarrow> b" "0 < truth b \<longleftrightarrow> b" "truth b = truth c \<longleftrightarrow> b = c" by (auto simp: truth_def)

lemma ev_rename:
  assumes "\<And>n. m' (n @ x) = m n" "\<And>n. r' (n @ x) = r n" "\<And>n. s' (n @ x) = s n"
  shows "ev m' r' s' (rename x e) = ev m r s e"
    "ev_part m' r' s' (map_ident_part (\<lambda>i. case i of RecvVar n \<Rightarrow> RecvVar (n @ x)
           | PreVar n \<Rightarrow> PreVar (n @ x) | PostVar n \<Rightarrow> PostVar (n @ x)) p) = ev_part m r s p"
  unfolding rename_def
  by (induction e and p) (simp_all add: assms comp_def cong: map_cong)

(* What an IST denotes depends on no receive variable and no post-state variable that it does not name. *)
definition agree :: "(name_kind \<times> string \<times> bool) set \<Rightarrow> nat env \<Rightarrow> nat env \<Rightarrow> nat env \<Rightarrow> nat env \<Rightarrow> bool" where
  "agree A m m' s s' \<longleftrightarrow> (\<forall>n c. (NRecv, n, c) \<in> A \<longrightarrow> m n = m' n) \<and> (\<forall>n c. (NPost, n, c) \<in> A \<longrightarrow> s n = s' n)"

lemma agree_simps:
  "agree (A \<union> B) m m' s s' \<longleftrightarrow> agree A m m' s s' \<and> agree B m m' s s'"
  "agree (\<Union>x \<in> S. F x) m m' s s' \<longleftrightarrow> (\<forall>x \<in> S. agree (F x) m m' s s')"
  unfolding agree_def by blast+

lemma agree_sub: "agree ((\<lambda>(k, n, c). (k, n, c \<or> n \<in> B)) ` A) m m' s s' \<longleftrightarrow> agree A m m' s s'"
proof -
  let ?f = "\<lambda>(k, n, c). (k, n, c \<or> n \<in> B)"
  have "(\<exists>c. (k, n, c) \<in> ?f ` A) \<longleftrightarrow> (\<exists>c. (k, n, c) \<in> A)" for k n
  proof
    assume "\<exists>c. (k, n, c) \<in> A" then obtain c where "(k, n, c) \<in> A" ..
    from imageI[OF this, of ?f] have "(k, n, c \<or> n \<in> B) \<in> ?f ` A" unfolding prod.case .
    thus "\<exists>c. (k, n, c) \<in> ?f ` A" by (rule exI)
  qed auto
  moreover have "agree X m m' s s' \<longleftrightarrow> (\<forall>n. (\<exists>c. (NRecv, n, c) \<in> X) \<longrightarrow> m n = m' n) \<and> (\<forall>n. (\<exists>c. (NPost, n, c) \<in> X) \<longrightarrow> s n = s' n)" for X
    unfolding agree_def by blast
  ultimately show ?thesis by (simp only:)
qed

lemma agree_one:
  "agree {} m m' s s'"
  "agree {(NRecv, n, c)} m m' s s' \<longleftrightarrow> m n = m' n"
  "agree {(NPost, n, c)} m m' s s' \<longleftrightarrow> s n = s' n"
  "agree {(NPre, n, c)} m m' s s'" "agree {(NConst, n, c)} m m' s s'" "agree {(NBound, n, c)} m m' s s'"
  unfolding agree_def by blast+

lemma ev_frame:
  "agree (set (names e)) m m' s s' \<Longrightarrow> ev m r s e = ev m' r s' e"
  "agree (set (part_names B p)) m m' s s' \<Longrightarrow> ev_part m r s p = ev_part m' r s' p"
proof (induction e and p arbitrary: and B)
  case (Opaque ps)
  have "ev_part m r s p = ev_part m' r s' p" if p: "p \<in> set ps" for p
  proof -
    from Opaque.prems p have "agree (set (part_names (concat (map (\<lambda>p. case p of BoundText t n \<Rightarrow> [n] | _ \<Rightarrow> []) ps)) p)) m m' s s'"
      by (simp add: agree_simps)
    thus ?thesis by (rule Opaque.IH[OF p])
  qed
  thus ?case by (simp cong: map_cong)
qed (simp_all add: agree_simps agree_sub agree_one)

lemma ev_substs:
  assumes "\<And>x t. (x, t) \<in> set \<sigma> \<Longrightarrow> ev m r s t = ev m r Map.empty t"
  shows "ev m r s (substs \<sigma> e) = ev (\<lambda>n. case map_of \<sigma> n of Some t \<Rightarrow> Some (ev m r Map.empty t) | None \<Rightarrow> m n) r s e"
    "ev_part m r s (map_ident_part (\<lambda>i. case i of RecvVar n \<Rightarrow> (case map_of \<sigma> n of Some t \<Rightarrow> t | None \<Rightarrow> i) | _ \<Rightarrow> i) p)
      = ev_part (\<lambda>n. case map_of \<sigma> n of Some t \<Rightarrow> Some (ev m r Map.empty t) | None \<Rightarrow> m n) r s p"
  unfolding substs_def
  by (induction e and p) (simp_all add: comp_def the0_def assms[OF map_of_SomeD] split: option.split cong: map_cong)

interpretation example: ist_denotation "\<lambda>e m r. ev m r Map.empty e" "\<lambda>g m r. ev m r Map.empty g \<noteq> 0" "\<lambda>p m r r'. ev m r r' p \<noteq> 0"
proof (unfold_locales, goal_cases)
  case 1 thus ?case by (simp add: the0_def)
next
  case (6 v r r' m) thus ?case by (auto simp: keep_var_def the0_def)
next
  case (7 m' x m r' r e) thus ?case by (simp add: ev_rename)
next
  case (8 m' x m r' r e) thus ?case by (simp add: ev_rename)
next
  case (9 m' x m r' r s' s e) thus ?case by (simp add: ev_rename)
next
  case (10 \<sigma> g m r) show ?case by (subst ev_substs(1)) (rule refl)+
next
  case (11 \<sigma> p m r r')
  have "ev m r r' t = ev m r Map.empty t" if "(y, t) \<in> set \<sigma>" for y t by (rule ev_frame(1)) (use 11 that in \<open>auto simp: agree_def\<close>)
  from ev_substs(1)[OF this] show ?case by simp
next
  case (12 g m m' r) hence "ev m r Map.empty g = ev m' r Map.empty g" by (intro ev_frame(1)) (auto simp: agree_def)
  thus ?case by simp
next
  case (13 p m m' r r') hence "ev m r r' p = ev m' r r' p" by (intro ev_frame(1)) (auto simp: agree_def)
  thus ?case by simp
qed (simp_all)

(* A glue whose language writes an IST as itself keeps the meaning. *)
interpretation example: glue_meaning "\<lambda>e m r. ev m r Map.empty e" "\<lambda>g m r. ev m r Map.empty g \<noteq> 0" "\<lambda>p m r r'. ev m r r' p \<noteq> 0"
  id "\<lambda>e m r. ev m r Map.empty e" "\<lambda>g m r. ev m r Map.empty g \<noteq> 0" "\<lambda>p m r r'. ev m r r' p \<noteq> 0"
  by unfold_locales simp_all

end
