(* The conditions of ist_denotation_finite and glue_meaning_finite (Glue_Spec) can be met together with the ones of the infinite mode:
   a finite-mode meaning of the ISTs beside the infinite-mode meaning of Glue_Examples. The condition sound (IR_Finite_Proofs) holds of a
   post-condition that gives a value to every state variable of the target, and not of one that leaves a state variable out. *)
theory IR_Finite_Examples imports IR_Finite_Proofs Glue_Render_Examples begin

fun put_entry :: "val \<Rightarrow> val \<Rightarrow> val \<Rightarrow> val" where "put_entry (Dict xs) k w = Dict ((k, w) # xs)" | "put_entry u k w = Dict [(k, w)]"
fun drop_entry :: "val \<Rightarrow> val \<Rightarrow> val" where "drop_entry (Dict xs) k = Dict (filter (\<lambda>x. fst x \<noteq> k) xs)" | "drop_entry u k = u"
definition record_of :: "val env \<Rightarrow> val" where "record_of q = Record (\<lambda>n. case q n of Some w \<Rightarrow> w | None \<Rightarrow> Nat 0)"

(* The post-states of the built-in functions. KeepVars v v' e reads v' = e, and gives v the value of e.
   Any other expression gives no post-state, and so does a built-in function that reads the post-state in the value it assigns. *)
fun post_values :: "val env \<Rightarrow> val env \<Rightarrow> ist \<Rightarrow> val env list" where
  "post_values m r (Conjoin ps) = map (\<lambda>qs. foldr (++) qs Map.empty) (product_lists (map (post_values m r) ps))"
| "post_values m r (RenameVars p vs) = map (\<lambda>q n. Option.bind (map_of (map prod.swap vs) n) q) (post_values m r p)"
| "post_values m r (KeepVars v a b) = (if post_free b then [[v \<mapsto> ev m r Map.empty b]] else [])"
| "post_values m r (PutVars d a b k i p) = (if post_free b \<and> post_free k
     then map (\<lambda>q. [d \<mapsto> put_entry (ev m r Map.empty b) (ev m r Map.empty k) (Pair (State i) (record_of q))]) (post_values m r p) else [])"
| "post_values m r (RemoveVars d a b k) = (if post_free b \<and> post_free k then [[d \<mapsto> drop_entry (ev m r Map.empty b) (ev m r Map.empty k)]] else [])"
| "post_values m r p = []"

lemma post_free_map:
  fixes f :: "ist \<Rightarrow> ist"
  assumes f: "\<And>n. post_free (f (RecvVar n)) \<and> post_free (f (PreVar n)) \<and> \<not> post_free (f (PostVar n))"
  shows "post_free (map_ident f e) \<longleftrightarrow> post_free e"
proof -
  let ?post = "\<lambda>A. NPost \<in> fst ` A"
  have iff: "post_free t \<longleftrightarrow> \<not> ?post (set (names_in_ist t))" for t unfolding post_free_def by force
  have sub: "?post ((\<lambda>(k, n, c). (k, n, c \<or> n \<in> B)) ` A) \<longleftrightarrow> ?post A" for A and B :: "string set" by (force simp: image_iff)
  have "?post (set (names_in_ist (map_ident f e))) \<longleftrightarrow> ?post (set (names_in_ist e))"
    "?post (set (names_in_part B (map_ident_part f p))) \<longleftrightarrow> ?post (set (names_in_part C p))" for p B C
  proof (induction e and p arbitrary: and B C)
    case (Opaque ps) thus ?case by (simp add: image_UN) blast
  qed (use f in \<open>simp_all add: iff image_Un image_UN sub\<close>)
  thus ?thesis unfolding iff by blast
qed

lemma free_value:
  assumes "post_free t" "\<And>n c. (NRecv, n, c) \<in> set (names_in_ist t) \<Longrightarrow> ev m r Map.empty (f (RecvVar n)) = the (s n)"
    "\<And>n c. (NPre, n, c) \<in> set (names_in_ist t) \<Longrightarrow> ev m r Map.empty (f (PreVar n)) = the (q n)"
  shows "ev m r Map.empty (map_ident f t) = ev s q Map.empty t"
proof (rule ev_replace(1), unfold agree_def, clarify)
  fix k n c assume "(k, n, c) \<in> set (names_in_ist t)"
  thus "case k of NRecv \<Rightarrow> ev m r Map.empty (f (RecvVar n)) = the (s n) | NPre \<Rightarrow> ev m r Map.empty (f (PreVar n)) = the (q n)
    | NPost \<Rightarrow> ev m r Map.empty (f (PostVar n)) = the (Map.empty n) | _ \<Rightarrow> True"
    using assms unfolding post_free_def by (cases k) simp_all
qed

lemma post_values_map:
  assumes f: "\<And>n. post_free (f (RecvVar n)) \<and> post_free (f (PreVar n)) \<and> \<not> post_free (f (PostVar n))"
  shows "post_shaped p \<Longrightarrow> (\<And>n c. (NRecv, n, c) \<in> set (names_in_ist p) \<Longrightarrow> ev m r Map.empty (f (RecvVar n)) = the (s n)) \<Longrightarrow>
    (\<And>n c. (NPre, n, c) \<in> set (names_in_ist p) \<Longrightarrow> ev m r Map.empty (f (PreVar n)) = the (q n)) \<Longrightarrow> post_values m r (map_ident f p) = post_values s q p"
proof (induction s q p rule: post_values.induct)
  case (1 s q ps)
  have "post_values m r (map_ident f p) = post_values s q p" if p: "p \<in> set ps" for p
  proof (rule 1(1)[OF p])
    show "post_shaped p" using 1(2) p by simp
    show "ev m r Map.empty (f (RecvVar n)) = the (s n)" if "(NRecv, n, c) \<in> set (names_in_ist p)" for n c by (rule 1(3)[of n c]) (use p that in auto)
    show "ev m r Map.empty (f (PreVar n)) = the (q n)" if "(NPre, n, c) \<in> set (names_in_ist p)" for n c by (rule 1(4)[of n c]) (use p that in auto)
  qed
  hence "map (post_values m r) (map (map_ident f) ps) = map (post_values s q) ps" by simp
  thus ?case by (simp only: map_ident.simps post_values.simps)
next
  case (3 s q v a b)
  have "ev m r Map.empty (map_ident f b) = ev s q Map.empty b" if "post_free b"
  proof (rule free_value[OF that], goal_cases)
    case (1 n c) show ?case by (rule 3(2)[of n c]) (use 1 in simp)
  next
    case (2 n c) show ?case by (rule 3(3)[of n c]) (use 2 in simp)
  qed
  thus ?case by (simp add: post_free_map[OF f])
next
  case (4 s q d a b k i p)
  have "ev m r Map.empty (map_ident f t) = ev s q Map.empty t" if t: "post_free t" "t \<in> {b, k}" for t
  proof (rule free_value[OF t(1)], goal_cases)
    case (1 n c) show ?case by (rule 4(3)[of n c]) (use 1 t(2) in auto)
  next
    case (2 n c) show ?case by (rule 4(4)[of n c]) (use 2 t(2) in auto)
  qed
  moreover have "post_values m r (map_ident f p) = post_values s q p" if "post_free b \<and> post_free k" by (rule 4(1)) (use 4(2-4) that in auto)
  ultimately show ?case by (simp add: post_free_map[OF f])
next
  case (5 s q d a b k)
  have "ev m r Map.empty (map_ident f t) = ev s q Map.empty t" if t: "post_free t" "t \<in> {b, k}" for t
  proof (rule free_value[OF t(1)], goal_cases)
    case (1 n c) show ?case by (rule 5(2)[of n c]) (use 1 t(2) in auto)
  next
    case (2 n c) show ?case by (rule 5(3)[of n c]) (use 2 t(2) in auto)
  qed
  thus ?case by (simp add: post_free_map[OF f])
qed simp_all

interpretation example_finite: ist_denotation_finite "\<lambda>e m r s. ev m r s e" true type_values Pair State record_field dict_lookup
  "\<lambda>p m r. post_values m r p" put_entry drop_entry record_of
proof (unfold_locales, goal_cases)
  case (1 p f m r s q) show ?case by (rule post_values_map) (use 1 in blast)+
next
  case (7 D j w) show ?case by (cases D) auto
next
  case (8 D j)
  have "map_of (filter (\<lambda>x. fst x \<noteq> j) xs) = (map_of xs)(j := None)" for xs :: "(val \<times> val) list" by (induction xs) auto
  thus ?case by (cases D) (auto simp: fun_eq_iff)
qed (simp_all add: record_of_def)

interpretation example_finite: ist_finite_render type_values val_literal val_send val_leaf Leaf val_post "\<lambda>e m r s. ev m r s e" true Pair State record_field dict_lookup
  "\<lambda>p m r. post_values m r p" put_entry drop_entry record_of id "\<lambda>e m r. ev m r Map.empty e" "\<lambda>g m r. true (ev m r Map.empty g)" "\<lambda>p m r r'. true (ev m r r' p)" UNIV
  "\<lambda>p m r. post_values m r p"
  by unfold_locales simp_all

(* x' = a and y' = b, where a and b do not read the post-state. *)
abbreviation assign :: "var_name \<Rightarrow> ist \<Rightarrow> ist" where "assign x a \<equiv> KeepVars x (PostVar x) a"

lemma assign_sound: assumes a: "post_free a" shows "example_finite.sound g (assign x a) {x}"
proof (rule example_finite.soundI)
  fix m r
  have v: "ev m r r' a = ev m r Map.empty a" for r' by (rule example_finite.no_post) (use a in \<open>simp add: example_finite.free_vars\<close>)
  have "true (ev m r r' (assign x a))" if le: "[x \<mapsto> ev m r Map.empty a] \<subseteq>\<^sub>m r'" for r'
  proof -
    have "r' x = Some (ev m r Map.empty a)" using le by (simp add: map_le_def)
    thus ?thesis by (simp add: v[of r'])
  qed
  thus "example_finite.sound_at (assign x a) {x} m r" unfolding example_finite.sound_at_def using a by simp
qed simp

lemma "x \<noteq> y \<Longrightarrow> post_free a \<Longrightarrow> post_free b \<Longrightarrow> example_finite.sound g (Conjoin [assign x a, assign y b]) {x, y}"
  using example_finite.sound_conjoin[of g "[assign x a, assign y b]" "[{x}, {y}]"] assign_sound by (simp add: insert_commute)

(* Counterexample: a glue that writes only x' = a for x' = a and y' = b returns post-states that give y no value, so it does not meet the condition. *)
lemma "x \<noteq> y \<Longrightarrow> post_free a \<Longrightarrow> \<not> example_finite.sound (Conj []) (assign x a) {x, y}"
  unfolding example_finite.sound_def example_finite.sound_at_def by auto

end
