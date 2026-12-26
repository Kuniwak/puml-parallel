(* The conditions of Glue_Spec can be met: a meaning of the ISTs that meets them, and a rendering that keeps it.
   An opaque denotes the list of what its parts denote. *)
theory Glue_Examples imports Glue_Spec begin

datatype val = Nat nat | Truth bool | State string | Pair val val | Record "string \<Rightarrow> val" | Dict "(val \<times> val) list" | Parts "val list"

abbreviation true :: "val \<Rightarrow> bool" where "true u \<equiv> u = Truth True"

fun left :: "val \<Rightarrow> val" where "left (Pair a b) = a" | "left u = u"
fun right :: "val \<Rightarrow> val" where "right (Pair a b) = b" | "right u = u"
fun record_field :: "val \<Rightarrow> string \<Rightarrow> val" where "record_field (Record f) n = f n" | "record_field u n = u"
fun dict_lookup :: "val \<Rightarrow> val \<Rightarrow> val option" where "dict_lookup (Dict xs) k = map_of xs k" | "dict_lookup u k = None"

abbreviation dicts :: "val set \<Rightarrow> val set \<Rightarrow> val set" where "dicts A B \<equiv> {Dict xs |xs. dom (map_of xs) \<subseteq> A \<and> ran (map_of xs) \<subseteq> B}"
abbreviation records :: "val set \<Rightarrow> val set" where "records A \<equiv> {Record f |f. range f \<subseteq> A}"

(* StateID and Record name the types of the state IDs and of the records of natural numbers, and Shop the type of the records of
   dictionaries from the natural numbers to pairs of a state ID and a Record; any other name, the natural numbers. *)
fun type_values :: "ty \<Rightarrow> val set" where
  "type_values (TyName n) = (if n = ''StateID'' then range State else if n = ''Record'' then records (range Nat)
     else if n = ''Shop'' then records (dicts (range Nat) {Pair u v |u v. u \<in> range State \<and> v \<in> records (range Nat)}) else range Nat)"
| "type_values (TyTuple a b) = {Pair u v |u v. u \<in> type_values a \<and> v \<in> type_values b}"
| "type_values (TyDict a b) = dicts (type_values a) (type_values b)"

fun ev :: "val env \<Rightarrow> val env \<Rightarrow> val env \<Rightarrow> ist \<Rightarrow> val" and ev_part :: "val env \<Rightarrow> val env \<Rightarrow> val env \<Rightarrow> part \<Rightarrow> val" where
  "ev m r s (Opaque ps) = Parts (map (ev_part m r s) ps)"
| "ev m r s (Conj gs) = Truth (\<forall>x \<in> set (map (ev m r s) gs). true x)"
| "ev m r s (RecvVar n) = the (m n)"
| "ev m r s (PreVar n) = the (r n)"
| "ev m r s (PostVar n) = the (s n)"
| "ev m r s (Member e n) = record_field (ev m r s e) n"
| "ev m r s (Subscript d k) = the (dict_lookup (ev m r s d) (ev m r s k))"
| "ev m r s (Fst e) = left (ev m r s e)"
| "ev m r s (Snd e) = right (ev m r s e)"
| "ev m r s (Tuple a b) = Pair (ev m r s a) (ev m r s b)"
| "ev m r s (AtLocal d k i) = Truth (\<exists>v. dict_lookup (ev m r s d) (ev m r s k) = Some (Pair (State i) v))"
| "ev m r s (Equal a b) = Truth (ev m r s a = ev m r s b)"
| "ev m r s (Implies a b) = Truth (true (ev m r s a) \<longrightarrow> true (ev m r s b))"
| "ev m r s (Absent d k) = Truth (dict_lookup (ev m r s d) (ev m r s k) = None)"
| "ev m r s (Conjoin ps) = Truth (\<forall>x \<in> set (map (ev m r s) ps). true x)"
| "ev m r s (RenameVars p vs) = ev m r s p"
| "ev m r s (KeepVars v a b) = Truth (ev m r s a = ev m r s b)"
| "ev m r s (PutVars v a b k i p) = Truth ((\<exists>u. dict_lookup (ev m r s a) (ev m r s k) = Some (Pair (State i) u)) \<and>
     (\<forall>j. j \<noteq> ev m r s k \<longrightarrow> dict_lookup (ev m r s a) j = dict_lookup (ev m r s b) j) \<and> true (ev m r s p))"
| "ev m r s (RemoveVars v a b k) = Truth (dict_lookup (ev m r s a) (ev m r s k) = None \<and>
     (\<forall>j. j \<noteq> ev m r s k \<longrightarrow> dict_lookup (ev m r s a) j = dict_lookup (ev m r s b) j))"
| "ev_part m r s (Text t) = Nat 1"
| "ev_part m r s (ConstText t n) = Nat 1"
| "ev_part m r s (BoundText t n) = Nat 1"
| "ev_part m r s (Sub e) = ev m r s e"

(* P, Q and R hold of the receive variables, the pre-state variables and the post-state variables a list of names has. *)
definition agree :: "(string \<Rightarrow> bool) \<Rightarrow> (string \<Rightarrow> bool) \<Rightarrow> (string \<Rightarrow> bool) \<Rightarrow> (name_kind \<times> string \<times> bool) set \<Rightarrow> bool" where
  "agree P Q R A \<longleftrightarrow> (\<forall>(k, n, c) \<in> A. case k of NRecv \<Rightarrow> P n | NPre \<Rightarrow> Q n | NPost \<Rightarrow> R n | _ \<Rightarrow> True)"

lemma agree_simps:
  "agree P Q R (A \<union> B) \<longleftrightarrow> agree P Q R A \<and> agree P Q R B"
  "agree P Q R (\<Union>x \<in> S. F x) \<longleftrightarrow> (\<forall>x \<in> S. agree P Q R (F x))"
  unfolding agree_def by (simp_all only: ball_Un ball_UN)

lemma agree_sub: "agree P Q R ((\<lambda>(k, n, c). (k, n, c \<or> n \<in> B)) ` A) \<longleftrightarrow> agree P Q R A"
  unfolding agree_def by (simp add: case_prod_beta cong: name_kind.case_cong)

lemma agree_one:
  "agree P Q R {}" "agree P Q R {(NRecv, n, c)} \<longleftrightarrow> P n" "agree P Q R {(NPre, n, c)} \<longleftrightarrow> Q n" "agree P Q R {(NPost, n, c)} \<longleftrightarrow> R n"
  "agree P Q R {(NConst, n, c)}" "agree P Q R {(NBound, n, c)}"
  unfolding agree_def by simp_all

lemma ev_replace:
  fixes f :: "ist \<Rightarrow> ist" and m r s m' r' s' :: "val env"
  defines "ok \<equiv> agree (\<lambda>n. ev m r s (f (RecvVar n)) = the (m' n)) (\<lambda>n. ev m r s (f (PreVar n)) = the (r' n)) (\<lambda>n. ev m r s (f (PostVar n)) = the (s' n))"
  shows "ok (set (names e)) \<Longrightarrow> ev m r s (map_ident f e) = ev m' r' s' e"
    "ok (set (part_names B p)) \<Longrightarrow> ev_part m r s (map_ident_part f p) = ev_part m' r' s' p"
proof (induction e and p arbitrary: and B)
  case (Opaque ps)
  have "ev_part m r s (map_ident_part f p) = ev_part m' r' s' p" if p: "p \<in> set ps" for p
  proof -
    from Opaque.prems p have "ok (set (part_names (concat (map (\<lambda>p. case p of BoundText t n \<Rightarrow> [n] | _ \<Rightarrow> []) ps)) p))"
      by (simp add: ok_def agree_simps)
    thus ?thesis by (rule Opaque.IH[OF p])
  qed
  thus ?case by (simp cong: map_cong)
qed (simp_all add: ok_def agree_simps agree_sub agree_one)

lemma dict_values: "dict_lookup ` type_values (TyDict a b) = {g. finite (dom g) \<and> dom g \<subseteq> type_values a \<and> ran g \<subseteq> type_values b}" (is "?L = ?R")
proof (intro equalityI subsetI)
  fix g assume "g \<in> ?L"
  then obtain xs where x: "g = dict_lookup (Dict xs)" "dom (map_of xs) \<subseteq> type_values a" "ran (map_of xs) \<subseteq> type_values b" by auto
  have "g = map_of xs" unfolding x(1) by (rule ext) simp
  thus "g \<in> ?R" using x(2,3) finite_dom_map_of[of xs] by simp
next
  fix g assume g: "g \<in> ?R"
  hence "finite (dom g)" by simp
  from finite_list[OF this] obtain ks where ks: "set ks = dom g" by (rule exE)
  let ?xs = "map (\<lambda>k. (k, the (g k))) ks"
  have m: "map_of ?xs = g" by (rule map_of_map_keys[OF ks])
  have "g = dict_lookup (Dict ?xs)" by (rule ext) (simp add: m)
  moreover have "Dict ?xs \<in> type_values (TyDict a b)" using g unfolding type_values.simps by (intro CollectI exI[of _ ?xs] conjI refl) (simp_all only: m mem_Collect_eq)
  ultimately show "g \<in> ?L" by (rule image_eqI)
qed

interpretation example: ist_denotation "\<lambda>e m r s. ev m r s e" true type_values Pair State record_field dict_lookup
proof (unfold_locales, goal_cases)
  case (4 e f m r r' s q q')
  show ?case by (rule ev_replace(1)) (use 4 in \<open>auto simp: agree_def split: name_kind.split\<close>)
next
  case (6 a b) show ?case by (rule dict_values)
qed (auto simp: inj_def)

(* A glue whose language writes an IST as itself keeps the meaning. *)
interpretation example: glue_meaning "\<lambda>e m r s. ev m r s e" true type_values Pair State record_field dict_lookup
  id "\<lambda>e m r. ev m r Map.empty e" "\<lambda>g m r. true (ev m r Map.empty g)" "\<lambda>p m r r'. true (ev m r r' p)"
  by unfold_locales simp_all

(* The meanings of the expressions of a representation that ev gives. *)
abbreviation val_literal :: "ist \<Rightarrow> val" where "val_literal l \<equiv> ev Map.empty Map.empty Map.empty l"
abbreviation val_send :: "ist \<Rightarrow> val env \<Rightarrow> val" where "val_send e r \<equiv> ev Map.empty r Map.empty e"
abbreviation val_leaf :: "ist \<Rightarrow> val env \<Rightarrow> val env \<Rightarrow> bool" where "val_leaf g m r \<equiv> true (ev m r Map.empty g)"
abbreviation val_post :: "ist \<Rightarrow> val env \<Rightarrow> val env \<Rightarrow> val env \<Rightarrow> bool" where "val_post p m r r' \<equiv> true (ev m r r' p)"

end
