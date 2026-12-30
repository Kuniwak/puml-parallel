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

(* state_id names the type of the state IDs, Receipt and Box the type of the records of natural numbers, and Shop and Shelf the type of the
   records of dictionaries from the natural numbers to pairs of a state ID and a Receipt; any other name, the natural numbers. *)
fun type_values :: "ty \<Rightarrow> val set" where
  "type_values (TyName n) = (if n = ''state_id'' then range State else if n \<in> {''Receipt'', ''Box''} then records (range Nat)
     else if n \<in> {''Shop'', ''Shelf''} then records (dicts (range Nat) {Pair u v |u v. u \<in> range State \<and> v \<in> records (range Nat)}) else range Nat)"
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
| "ev m r s (Typed e t) = ev m r s e"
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
  shows "ok (set (names_in_ist e)) \<Longrightarrow> ev m r s (map_ident f e) = ev m' r' s' e"
    "ok (set (names_in_part B p)) \<Longrightarrow> ev_part m r s (map_ident_part f p) = ev_part m' r' s' p"
proof (induction e and p arbitrary: and B)
  case (Opaque ps)
  have "ev_part m r s (map_ident_part f p) = ev_part m' r' s' p" if p: "p \<in> set ps" for p
  proof -
    from Opaque.prems p have "ok (set (names_in_part (concat (map (\<lambda>p. case p of BoundText t n \<Rightarrow> [n] | _ \<Rightarrow> []) ps)) p))"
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
  id "\<lambda>e m r. ev m r Map.empty e" "\<lambda>g m r. true (ev m r Map.empty g)" "\<lambda>p m r r'. true (ev m r r' p)" UNIV
  by unfold_locales simp_all

(* The meanings of the expressions of a representation that ev gives. *)
abbreviation val_literal :: "ist \<Rightarrow> val" where "val_literal l \<equiv> ev Map.empty Map.empty Map.empty l"
abbreviation val_send :: "ist \<Rightarrow> val env \<Rightarrow> val" where "val_send e r \<equiv> ev Map.empty r Map.empty e"
abbreviation val_leaf :: "ist \<Rightarrow> val env \<Rightarrow> val env \<Rightarrow> bool" where "val_leaf g m r \<equiv> true (ev m r Map.empty g)"
abbreviation val_post :: "ist \<Rightarrow> val env \<Rightarrow> val env \<Rightarrow> val env \<Rightarrow> bool" where "val_post p m r r' \<equiv> true (ev m r r' p)"

(* A language that writes a text as it is spelled renders the text n and the variable n alike. It can meet glue_meaning only if parse
   never returns the name n of a variable as a text: otherwise all values would be equal. *)
lemma (in glue_meaning) text_language:
  assumes p: "[Text n] \<in> parsed" and same: "render (Opaque [Text n]) = render (PreVar n)" and n: "n \<notin> set builtin_names" "is_diagram_name n"
  shows "u = (v :: 'v)"
proof -
  have c: "renderable parsed [] [n] [] (Opaque [Text n])" "renderable parsed [] [n] [] (PreVar n)"
    using n p by (simp_all add: renderable_def scoped_def capture_free_def)
  have x: "denotes (Opaque [Text n]) Map.empty [n \<mapsto> w] Map.empty = w" for w
    using render_value[OF c(1), of Map.empty "[n \<mapsto> w]"] render_value[OF c(2), of Map.empty "[n \<mapsto> w]"] by (simp add: same pre_var)
  have "denotes (Opaque [Text n]) Map.empty [n \<mapsto> u] Map.empty = denotes (Opaque [Text n]) Map.empty [n \<mapsto> v] Map.empty"
    using replace[of "Opaque [Text n]" "\<lambda>i. i" Map.empty "[n \<mapsto> u]" Map.empty Map.empty "[n \<mapsto> v]" Map.empty] by simp
  thus ?thesis unfolding x .
qed

section \<open>A language that writes names_in_ist as they are spelled\<close>

(* The spelling of a variable: the receive variable n and the pre-state variable n are written n, and the post-state variable n is written n'.
   Lemmas on word say which strings a reader of the language takes for a name. *)
definition post_word :: "string \<Rightarrow> string" where "post_word n = n @ [char_of (39 :: nat)]"
definition is_word :: "string \<Rightarrow> bool" where "is_word s \<longleftrightarrow> is_diagram_name s \<or> (\<exists>n. is_diagram_name n \<and> s = post_word n)"

(* What a reader of the language sees: RecvVar s stands for the word s, whether it came from a variable, a constant or a text.
   The language forgets the kind of a name, as a string does. It keeps the tree of the expression: how a string is parsed back to a tree,
   for example by brackets, is left to each language. *)
fun spell :: "ist \<Rightarrow> ist" and spell_part :: "part \<Rightarrow> part" where
  "spell (Opaque ps) = Opaque (map spell_part ps)"
| "spell (Conj gs) = Conj (map spell gs)"
| "spell (RecvVar n) = RecvVar n"
| "spell (PreVar n) = RecvVar n"
| "spell (PostVar n) = RecvVar (post_word n)"
| "spell (Member e n) = Member (spell e) n"
| "spell (Subscript d k) = Subscript (spell d) (spell k)"
| "spell (Fst e) = Fst (spell e)"
| "spell (Snd e) = Snd (spell e)"
| "spell (Tuple a b) = Tuple (spell a) (spell b)"
| "spell (Typed e t) = Typed (spell e) t"
| "spell (AtLocal d k i) = AtLocal (spell d) (spell k) i"
| "spell (Equal a b) = Equal (spell a) (spell b)"
| "spell (Implies a b) = Implies (spell a) (spell b)"
| "spell (Absent d k) = Absent (spell d) (spell k)"
| "spell (Conjoin ps) = Conjoin (map spell ps)"
| "spell (RenameVars p vs) = RenameVars (spell p) vs"
| "spell (KeepVars v a b) = KeepVars v (spell a) (spell b)"
| "spell (PutVars v a b k i p) = PutVars v (spell a) (spell b) (spell k) i (spell p)"
| "spell (RemoveVars v a b k) = RemoveVars v (spell a) (spell b) (spell k)"
| "spell_part (Text s) = (if is_word s then Sub (RecvVar s) else Text s)"
| "spell_part (ConstText s n) = Sub (RecvVar s)"
| "spell_part (BoundText s n) = Sub (RecvVar s)"
| "spell_part (Sub e) = Sub (spell e)"

(* The scope of the language: a receive variable hides a state variable, and a variable hides a constant. Every constant has the value Nat 1. *)
definition word_env :: "val env \<Rightarrow> val env \<Rightarrow> val env \<Rightarrow> val env" where
  "word_env m r s w = (case m w of Some v \<Rightarrow> Some v | None \<Rightarrow> (case r w of Some v \<Rightarrow> Some v | None \<Rightarrow>
     (if w \<noteq> [] \<and> w = post_word (butlast w) \<and> s (butlast w) \<noteq> None then s (butlast w) else Some (Nat 1))))"

abbreviation read_word :: "ist \<Rightarrow> val env \<Rightarrow> val env \<Rightarrow> val env \<Rightarrow> val" where "read_word e m r s \<equiv> ev (word_env m r s) Map.empty Map.empty e"

(* What parse returns: a word of the string that names no variable is a constant (GLUE_ja.md, parse), never a text. The language binds no variable. *)
definition word_parts :: "part list set" where
  "word_parts = {ps. \<forall>p \<in> set ps. case p of Text s \<Rightarrow> \<not> is_word s | ConstText s n \<Rightarrow> is_diagram_name n \<and> s \<in> {n, post_word n} | BoundText s n \<Rightarrow> False | Sub e \<Rightarrow> True}"

lemma post_word: "\<not> is_diagram_name (post_word n)" "butlast (post_word n) = n" "post_word n \<noteq> []" "is_diagram_name n \<Longrightarrow> n \<noteq> post_word k"
  by (auto simp: is_diagram_name_def post_word_def is_name_char_def Let_def)

(* The names of an expression that is read in m, r and s. *)
definition reads :: "val env \<Rightarrow> val env \<Rightarrow> val env \<Rightarrow> (name_kind \<times> string \<times> bool) set \<Rightarrow> bool" where
  "reads m r s A \<longleftrightarrow> (\<forall>(k, n, c) \<in> A. case k of NRecv \<Rightarrow> n \<in> dom m | NPre \<Rightarrow> n \<in> dom r - dom m | NPost \<Rightarrow> n \<in> dom s | NConst \<Rightarrow> n \<notin> dom m \<union> dom r \<union> dom s | NBound \<Rightarrow> True)"

lemma reads_simps:
  "reads m r s (A \<union> B) \<longleftrightarrow> reads m r s A \<and> reads m r s B"
  "reads m r s (\<Union>x \<in> S. F x) \<longleftrightarrow> (\<forall>x \<in> S. reads m r s (F x))"
  "reads m r s ((\<lambda>(k, n, c). (k, n, c \<or> n \<in> R)) ` A) \<longleftrightarrow> reads m r s A"
  unfolding reads_def by (simp_all only: ball_Un ball_UN) (simp add: case_prod_beta cong: name_kind.case_cong)

lemma reads_one:
  "reads m r s {}" "reads m r s {(NRecv, n, c)} \<longleftrightarrow> n \<in> dom m" "reads m r s {(NPre, n, c)} \<longleftrightarrow> n \<in> dom r - dom m" "reads m r s {(NPost, n, c)} \<longleftrightarrow> n \<in> dom s"
  "reads m r s {(NConst, n, c)} \<longleftrightarrow> n \<notin> dom m \<union> dom r \<union> dom s"
  unfolding reads_def by simp_all

lemma spell_value:
  assumes names_in_ist: "\<forall>n \<in> dom m \<union> dom r. is_diagram_name n"
  shows "opaque_shapes e \<subseteq> word_parts \<Longrightarrow> reads m r s (set (names_in_ist e)) \<Longrightarrow> read_word (spell e) m r s = ev m r s e"
    "opaque_shapes_in_part p \<subseteq> word_parts \<Longrightarrow> [blank_part p] \<in> word_parts \<Longrightarrow> reads m r s (set (names_in_part B p)) \<Longrightarrow> ev_part (word_env m r s) Map.empty Map.empty (spell_part p) = ev_part m r s p"
proof (induction e and p arbitrary: and B)
  case (Opaque ps)
  have "ev_part (word_env m r s) Map.empty Map.empty (spell_part p) = ev_part m r s p" if p: "p \<in> set ps" for p
  proof (rule Opaque.IH[OF p])
    show "opaque_shapes_in_part p \<subseteq> word_parts" using Opaque.prems(1) p by auto
    show "[blank_part p] \<in> word_parts" using Opaque.prems(1) p unfolding word_parts_def by auto
    show "reads m r s (set (names_in_part (concat (map (\<lambda>p. case p of BoundText t n \<Rightarrow> [n] | _ \<Rightarrow> []) ps)) p))"
      using Opaque.prems(2) p by (simp add: reads_simps)
  qed
  thus ?case by (simp cong: map_cong)
next
  case (RecvVar n) thus ?case by (auto simp: reads_one word_env_def)
next
  case (PreVar n) thus ?case by (auto simp: reads_one word_env_def split: option.split)
next
  case (PostVar n)
  have "post_word n \<notin> dom m \<union> dom r" using names_in_ist post_word(1) by blast
  thus ?case using PostVar.prems(2) by (auto simp: reads_one word_env_def post_word domIff split: option.split)
next
  case (ConstText t n)
  hence n: "is_diagram_name n" "t = n \<or> t = post_word n" "n \<notin> dom m \<union> dom r \<union> dom s" by (auto simp: word_parts_def reads_one)
  have "post_word n \<notin> dom m \<union> dom r" using names_in_ist post_word(1) by blast
  hence "word_env m r s t = Some (Nat 1)" using n post_word(4)[OF n(1)] by (auto simp: word_env_def post_word domIff split: option.split)
  thus ?case by simp
next
  case (Text t) thus ?case by (simp add: word_parts_def)
next
  case (BoundText t n) thus ?case by (simp add: word_parts_def)
next
  case (Sub e) thus ?case by (simp add: reads_simps)
qed (simp_all add: reads_simps UN_subset_iff cong: ball_cong)

lemma renderable_reads:
  assumes "renderable A xs vs ws e" "dom m = set xs" "dom r = set vs" "dom s = set ws"
  shows "\<forall>n \<in> dom m \<union> dom r. is_diagram_name n" "opaque_shapes e \<subseteq> A" "reads m r s (set (names_in_ist e))"
  using assms unfolding renderable_def scoped_def capture_free_def reads_def by (auto split: name_kind.split)

(* The glue of this language, which tells neither a receive variable from a pre-state variable nor a variable from a constant, keeps the meaning:
   the conditions of glue_meaning can be met by a glue that writes names as they are spelled. *)
interpretation words: glue_meaning "\<lambda>e m r s. ev m r s e" true type_values Pair State record_field dict_lookup
  spell "\<lambda>e m r. read_word e m r Map.empty" "\<lambda>g m r. true (read_word g m r Map.empty)" "\<lambda>p m r r'. true (read_word p m r r')" word_parts
proof (unfold_locales, goal_cases)
  case (1 xs vs e m r) from renderable_reads[OF this, of Map.empty] show ?case by (simp add: spell_value(1))
next
  case (2 xs vs g m r) from renderable_reads[OF this, of Map.empty] show ?case by (simp add: spell_value(1))
next
  case (3 xs vs ws p m r r') from renderable_reads[OF this] show ?case by (simp add: spell_value(1))
qed

(* It writes the variable n and the text n alike. *)
lemma "is_diagram_name n \<Longrightarrow> spell (Opaque [Text n]) = spell (Opaque [Sub (PreVar n)])" by (simp add: is_word_def)

end
