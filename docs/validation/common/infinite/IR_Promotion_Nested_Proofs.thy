(* 入れ子の Promotion の正しさ。

   局所の図 L が promote をもつとき、promote_all は、L を平らにした局所の図 L'（promote_all_local）を持ち上げる。
   L' は、L を1つの図と見たもの（opened L）を promote した図に等しい（promote_all_local_promote）。
   したがって、内側の Promotion の正しさは、外側と同じ定理（IR_Promotion_Sync_Proofs の sync_step など）が、opened L について述べる。
   外側の Promotion の正しさは、同じ定理が、局所の図を L' に置き換えた図（flat_inner）について述べる。この置き換えは promote_all の結果を変えない（promote_all_flat_inner）。
   L' が外側の定理の仮定を満たすことは、L についての条件（nested_ok と local_scoped）から導く（promote_all_local_local）。
   ただし、L' の状態 ID とレコードが型の値として読めること（local_ok_local の仮定）は、言語グルーの型の意味によるので、L' について仮定する。
   promote を1つもつ図が外側の定理の仮定を満たすことは、promote_all_applies が、図から確かめられる条件から導く。
   仮定を満たす図の例は、IR_Promotion_Examples と IR_Promotion_Generated_Examples が与える。 *)
theory IR_Promotion_Nested_Proofs imports IR_Promotion_Operand_Proofs begin

section \<open>平らにした局所の図\<close>

lemma promote_all_local_plain: "promote_all_local L = Ok L' \<Longrightarrow> l_promotes L' = [] \<and> l_syncs L' = [] \<and> l_starts L' = l_starts L \<and> l_ends L' = l_ends L"
  by (cases L) (auto simp: Let_def split: list.splits result.splits)

(* promote のそれぞれの局所の図を、平らにした局所の図に置き換える。 *)
definition flat_inner :: "(state_id \<times> promote) list \<Rightarrow> (state_id \<times> promote) list" where
  "flat_inner ps = map (\<lambda>(i, p). (i, promote_with_local_ir p (case p_ir p of Some L \<Rightarrow> (case promote_all_local L of Ok L' \<Rightarrow> Some L' | Err e \<Rightarrow> None) | None \<Rightarrow> None))) ps"

lemma inner_flat: "map (\<lambda>(i, p, r). (i, promote_with_local_ir p (case r of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None))) (map (\<lambda>(i, p). (i, p, map_option promote_all_local (p_ir p))) ps) = flat_inner ps"
  unfolding flat_inner_def by (induction ps) (auto split: option.split result.split)

lemma inner_errs: "[e. (i, p, Some (Err e)) \<leftarrow> map (\<lambda>(i, p). (i, p, map_option promote_all_local (p_ir p))) ps] = [] \<longleftrightarrow> (\<forall>(i, p) \<in> set ps. \<forall>L. p_ir p = Some L \<longrightarrow> (\<exists>L'. promote_all_local L = Ok L'))"
proof (induction ps)
  case (Cons x ps)
  obtain i p where x: "x = (i, p)" by (cases x)
  show ?case
  proof (cases "p_ir p")
    case None thus ?thesis using Cons.IH unfolding x by simp
  next
    case (Some L)
    show ?thesis using Cons.IH unfolding x by (cases "promote_all_local L") (simp_all add: Some)
  qed
qed simp

lemma errs_ok: "(case es of e # es' \<Rightarrow> Err e | [] \<Rightarrow> x) = Ok y \<longleftrightarrow> es = [] \<and> x = Ok y"
  by (cases es) simp_all

lemma promote_all_iff: "promote_all M = Ok N \<longleftrightarrow> (\<forall>(i, p) \<in> set (ir_promotes M). \<forall>L. p_ir p = Some L \<longrightarrow> (\<exists>L'. promote_all_local L = Ok L')) \<and>
    (\<exists>sts chs es. promote (ir_states M) (ir_channels M) (original_fieldless_names M) (flat_inner (ir_promotes M)) (ir_syncs M) = Ok (sts, chs, es) \<and>
       N = M\<lparr>ir_states := sts, ir_channels := chs, ir_edges := ir_edges M @ es, ir_promotes := [], ir_syncs := []\<rparr>)"
  unfolding promote_all_def Let_def errs_ok inner_errs inner_flat by (auto split: result.splits)

lemma promote_all_local_iff: "promote_all_local (Local sts chs ss es ts ps sy) = Ok L' \<longleftrightarrow> (\<forall>(i, p) \<in> set ps. \<forall>L. p_ir p = Some L \<longrightarrow> (\<exists>L'. promote_all_local L = Ok L')) \<and>
    (\<exists>sts' chs' es'. promote sts chs (fieldless_names (map inner_pattern (local_patterns (Local sts chs ss es ts ps sy)))) (flat_inner ps) sy = Ok (sts', chs', es') \<and>
       L' = Local sts' chs' ss (es @ es') ts [] [])"
  unfolding promote_all_local.simps Let_def errs_ok inner_errs inner_flat by (auto split: result.splits)

lemma promote_all_local_again: "promote_all_local L = Ok L' \<Longrightarrow> promote_all_local L' = Ok L'"
  using promote_all_local_plain[of L L'] promote_all_local_flat[of L'] by blast

lemma with_ir_simps: "p_ir (promote_with_local_ir p l) = l" "promote_with_local_ir (promote_with_local_ir p l) l' = promote_with_local_ir p l'" by (simp_all add: promote_with_local_ir_def)

lemma flat_inner_again:
  assumes "\<forall>(i, p) \<in> set ps. \<forall>L. p_ir p = Some L \<longrightarrow> (\<exists>L'. promote_all_local L = Ok L')"
  shows "flat_inner (flat_inner ps) = flat_inner ps" "\<forall>(i, p) \<in> set (flat_inner ps). \<forall>L. p_ir p = Some L \<longrightarrow> (\<exists>L'. promote_all_local L = Ok L')"
    "(i, p) \<in> set (flat_inner ps) \<Longrightarrow> p_ir p = Some L \<Longrightarrow> l_promotes L = [] \<and> l_syncs L = []"
proof -
  define F where "F p = (case p_ir p of Some L \<Rightarrow> (case promote_all_local L of Ok L' \<Rightarrow> Some L' | Err e \<Rightarrow> None) | None \<Rightarrow> None)" for p
  have f: "flat_inner qs = map (\<lambda>(i, p). (i, promote_with_local_ir p (F p))) qs" for qs unfolding flat_inner_def F_def ..
  have k: "\<exists>K. promote_all_local K = Ok L" if "F p = Some L" for p L using that unfolding F_def by (auto split: option.splits result.splits)
  have a: "F (promote_with_local_ir p (F p)) = F p" for p
  proof (cases "F p")
    case None thus ?thesis unfolding F_def[of "promote_with_local_ir p (F p)"] with_ir_simps by simp
  next
    case (Some L)
    from k[OF this] have "promote_all_local L = Ok L" using promote_all_local_again by blast
    hence "F (promote_with_local_ir p (Some L)) = Some L" by (simp add: F_def[of "promote_with_local_ir p (Some L)"] with_ir_simps)
    thus ?thesis unfolding Some .
  qed
  show "flat_inner (flat_inner ps) = flat_inner ps" unfolding f using a by (simp add: with_ir_simps case_prod_beta)
  have m: "\<exists>K. promote_all_local K = Ok L" if "(i, p) \<in> set (flat_inner ps)" "p_ir p = Some L" for i p L
  proof -
    from that(1) obtain q where "p = promote_with_local_ir q (F q)" unfolding f by auto
    thus ?thesis using that(2) k by (simp add: with_ir_simps)
  qed
  show "\<forall>(i, p) \<in> set (flat_inner ps). \<forall>L. p_ir p = Some L \<longrightarrow> (\<exists>L'. promote_all_local L = Ok L')" using m promote_all_local_again by blast
  show "l_promotes L = [] \<and> l_syncs L = []" if "(i, p) \<in> set (flat_inner ps)" "p_ir p = Some L" using m[OF that] promote_all_local_plain by blast
qed

(* 局所の図を、平らにした局所の図に置き換えても、promote_all の結果は変わらない。 *)
theorem promote_all_flat_inner: "promote_all M = Ok N \<Longrightarrow> promote_all (M\<lparr>ir_promotes := flat_inner (ir_promotes M)\<rparr>) = Ok N"
proof -
  assume ok: "promote_all M = Ok N"
  note a = flat_inner_again[OF ok[unfolded promote_all_iff, THEN conjunct1]]
  have e: "original_fieldless_names (M\<lparr>ir_promotes := qs\<rparr>) = original_fieldless_names M" for qs by (simp add: original_fieldless_names_def)
  show ?thesis using ok[unfolded promote_all_iff, THEN conjunct2] a(2) unfolding promote_all_iff e by (auto simp: a(1))
qed

section \<open>局所の図を1つの図と見る\<close>

(* 局所の図 L の、開始の辺と終了の辺のほかからなる図。promote と sync も含む。 *)
definition opened :: "local_ir \<Rightarrow> ir" where
  "opened L = (diagram L)\<lparr>ir_promotes := l_promotes L, ir_syncs := l_syncs L\<rparr>"

lemma promote_names:
  assumes "promote sts chs pl ps sy = Ok z" "set pl' \<subseteq> set pl"
  shows "promote sts chs pl' ps sy = Ok z"
proof -
  have err: "((if c then Err m else x) = Ok y) = (\<not> c \<and> x = Ok y)" for c m x and y :: "(state_id \<times> state) list \<times> (chan_name \<times> ty) list \<times> edge list" by simp
  have opt: "((case z of Some e \<Rightarrow> Err e | None \<Rightarrow> x) = Ok y) = (z = None \<and> x = Ok y)" for z x and y :: "(state_id \<times> state) list \<times> (chan_name \<times> ty) list \<times> edge list"
    by (cases z) simp_all
  have l: "\<not> list_ex A pl \<Longrightarrow> \<not> list_ex A pl'" for A using assms(2) unfolding list_ex_iff by blast
  show ?thesis using assms(1) unfolding promote_def Let_def err opt by (elim conjE) (intro conjI; (assumption | erule l))
qed

(* 局所の図を平らにした結果は、局所の図を1つの図と見て promote した結果である。開始の辺と終了の辺は変わらない。 *)
theorem promote_all_local_promote:
  assumes "promote_all_local L = Ok L'"
  shows "promote_all (opened L) = Ok (diagram L')"
proof -
  obtain sts chs ss es ts ps sy where L: "L = Local sts chs ss es ts ps sy" by (cases L)
  note f = assms[unfolded L promote_all_local_iff]
  from f obtain sts' chs' es' where core: "promote sts chs (fieldless_names (map inner_pattern (local_patterns L))) (flat_inner ps) sy = Ok (sts', chs', es')"
    and L': "L' = Local sts' chs' ss (es @ es') ts [] []" unfolding L by blast
  have "set (original_fieldless_names (opened L)) \<subseteq> set (fieldless_names (map inner_pattern (local_patterns L)))"
    by (auto simp: L original_fieldless_names_def fieldless_names_def local_patterns_def opened_def diagram_def)
  from promote_names[OF core this] f show ?thesis unfolding promote_all_iff by (simp add: L L' opened_def diagram_def)
qed

(* 内側の Promotion の正しさは、この等式を通して、外側と同じ定理が述べる。 *)
corollary promote_all_local_promote_inner:
  "promote_all_local L = Ok L' \<Longrightarrow> promote_all ((opened L)\<lparr>ir_promotes := flat_inner (l_promotes L)\<rparr>) = Ok (diagram L')"
  using promote_all_flat_inner[OF promote_all_local_promote, of L L'] by (simp add: opened_def)

section \<open>生成する辺の式が指す状態変数\<close>

(* 式 e が指す事前の状態変数は A に、事後の状態変数は B に含まれる。 *)
definition vars_in :: "var_name set \<Rightarrow> var_name set \<Rightarrow> ist \<Rightarrow> bool" where
  "vars_in A B e \<longleftrightarrow> (\<forall>n c. ((NPre, n, c) \<in> set (names_in_ist e) \<longrightarrow> n \<in> A) \<and> ((NPost, n, c) \<in> set (names_in_ist e) \<longrightarrow> n \<in> B))"

lemma scoped_vars: "scoped xs vs ws e \<longleftrightarrow> recv_names e \<subseteq> set xs \<and> vars_in (set vs) (set ws) e"
  unfolding scoped_def vars_in_def recv_names_def by blast

lemma vars_eqs:
  "vars_in A B (Conj gs) \<longleftrightarrow> (\<forall>g \<in> set gs. vars_in A B g)" "vars_in A B (Conjoin gs) \<longleftrightarrow> (\<forall>g \<in> set gs. vars_in A B g)"
  "vars_in A B (RecvVar n)" "vars_in A B (PreVar n) \<longleftrightarrow> n \<in> A" "vars_in A B (PostVar n) \<longleftrightarrow> n \<in> B"
  "vars_in A B (Typed a t) \<longleftrightarrow> vars_in A B a" "vars_in A B (Member a n) \<longleftrightarrow> vars_in A B a" "vars_in A B (Subscript a b) \<longleftrightarrow> vars_in A B a \<and> vars_in A B b"
  "vars_in A B (Fst a) \<longleftrightarrow> vars_in A B a" "vars_in A B (Snd a) \<longleftrightarrow> vars_in A B a"
  "vars_in A B (Equal a b) \<longleftrightarrow> vars_in A B a \<and> vars_in A B b" "vars_in A B (Implies a b) \<longleftrightarrow> vars_in A B a \<and> vars_in A B b"
  "vars_in A B (Absent a b) \<longleftrightarrow> vars_in A B a \<and> vars_in A B b" "vars_in A B (AtLocal a b i) \<longleftrightarrow> vars_in A B a \<and> vars_in A B b"
  "vars_in A B (Tuple a b) \<longleftrightarrow> vars_in A B a \<and> vars_in A B b" "vars_in A B (RenameVars q vs) \<longleftrightarrow> vars_in A B q"
  "vars_in A B (KeepVars v a b) \<longleftrightarrow> vars_in A B a \<and> vars_in A B b"
  "vars_in A B (PutVars d a b k i q) \<longleftrightarrow> vars_in A B a \<and> vars_in A B b \<and> vars_in A B k \<and> vars_in A B q"
  "vars_in A B (RemoveVars d a b k) \<longleftrightarrow> vars_in A B a \<and> vars_in A B b \<and> vars_in A B k"
  unfolding vars_in_def by auto

lemma vars_mono: "vars_in A B e \<Longrightarrow> A \<subseteq> A' \<Longrightarrow> B \<subseteq> B' \<Longrightarrow> vars_in A' B' e"
  unfolding vars_in_def by blast

(* 名前の種類と名前の組の集合 S のどの名前も、f で置き換えると、A と B の状態変数だけを指す式になる。 *)
definition maps_in :: "var_name set \<Rightarrow> var_name set \<Rightarrow> (ist \<Rightarrow> ist) \<Rightarrow> (name_kind \<times> string \<times> bool) set \<Rightarrow> bool" where
  "maps_in A B f S \<longleftrightarrow> (\<forall>(k, m, c) \<in> S. case k of NRecv \<Rightarrow> vars_in A B (f (RecvVar m)) | NPre \<Rightarrow> vars_in A B (f (PreVar m)) | NPost \<Rightarrow> vars_in A B (f (PostVar m)) | _ \<Rightarrow> True)"

lemma maps_simps:
  "maps_in A B f (S \<union> T) \<longleftrightarrow> maps_in A B f S \<and> maps_in A B f T" "maps_in A B f (\<Union>x \<in> X. F x) \<longleftrightarrow> (\<forall>x \<in> X. maps_in A B f (F x))"
  "maps_in A B f ((\<lambda>(k, n, c). (k, n, c \<or> n \<in> R)) ` S) \<longleftrightarrow> maps_in A B f S"
  "maps_in A B f {(NRecv, m, c)} \<longleftrightarrow> vars_in A B (f (RecvVar m))" "maps_in A B f {(NPre, m, c)} \<longleftrightarrow> vars_in A B (f (PreVar m))"
  "maps_in A B f {(NPost, m, c)} \<longleftrightarrow> vars_in A B (f (PostVar m))"
  unfolding maps_in_def by (simp_all only: ball_Un ball_UN) (simp_all add: case_prod_beta cong: name_kind.case_cong)

definition part_vars_in :: "var_name set \<Rightarrow> var_name set \<Rightarrow> part \<Rightarrow> bool" where
  "part_vars_in A B p \<longleftrightarrow> (\<forall>e. p = Sub e \<longrightarrow> vars_in A B e)"

lemma vars_opaque: "vars_in A B (Opaque ps) \<longleftrightarrow> (\<forall>p \<in> set ps. part_vars_in A B p)"
proof -
  have "(k, n, c) \<in> set (names_in_part R p) \<Longrightarrow> k = NPre \<or> k = NPost \<Longrightarrow> \<exists>e c'. p = Sub e \<and> (k, n, c') \<in> set (names_in_ist e)" for k n c R p by (cases p) auto
  moreover have "(k, n, c) \<in> set (names_in_ist e) \<Longrightarrow> (k, n, c \<or> n \<in> set R) \<in> set (names_in_part R (Sub e))" for k n c R e by force
  ultimately show ?thesis unfolding vars_in_def part_vars_in_def names_in_ist.simps set_concat set_map by (intro iffI ballI allI impI conjI) (blast+)
qed

lemma vars_map_ident:
  "maps_in A B f (set (names_in_ist e)) \<Longrightarrow> vars_in A B (map_ident f e)"
  "maps_in A B f (set (names_in_part R p)) \<Longrightarrow> part_vars_in A B (map_ident_part f p)"
proof (induction e and p arbitrary: and R)
  case (Opaque ps)
  have "part_vars_in A B (map_ident_part f p)" if p: "p \<in> set ps" for p
  proof -
    from Opaque.prems p have "maps_in A B f (set (names_in_part (concat (map (\<lambda>p. case p of BoundText t n \<Rightarrow> [n] | _ \<Rightarrow> []) ps)) p))" by (simp add: maps_simps)
    thus ?thesis by (rule Opaque.IH[OF p])
  qed
  thus ?case by (simp add: vars_opaque)
qed (simp_all add: maps_simps vars_eqs part_vars_in_def)

lemma vars_substs:
  assumes "vars_in A B e" "\<And>t. t \<in> snd ` set \<sigma> \<Longrightarrow> vars_in A B t"
  shows "vars_in A B (subst_recv_vars \<sigma> e)"
proof -
  have "vars_in A B (case map_of \<sigma> m of Some t \<Rightarrow> t | None \<Rightarrow> RecvVar m)" for m
  proof (cases "map_of \<sigma> m")
    case (Some t)
    hence "t \<in> snd ` set \<sigma>" using map_of_SomeD[OF Some] by force
    thus ?thesis using assms(2) Some by simp
  qed (simp add: vars_eqs)
  thus ?thesis unfolding subst_recv_vars_def by (intro vars_map_ident(1)) (use assms(1) in \<open>auto simp: maps_in_def vars_eqs vars_in_def split: name_kind.split\<close>)
qed

lemma vars_add_suffix: "vars_in A B e \<Longrightarrow> vars_in A B (add_suffix_to_recv_vars x e)"
  unfolding add_suffix_to_recv_vars_def by (rule vars_map_ident(1)) (auto simp: maps_in_def vars_eqs vars_in_def split: name_kind.split)

(* インスタンスの式は、辞書だけを指す。 *)
lemma vars_localize: "vars_in UNIV Y e \<Longrightarrow> vars_in A B \<kappa> \<Longrightarrow> d \<in> A \<Longrightarrow> Y = {} \<or> d \<in> B \<Longrightarrow> vars_in A B (localize d \<kappa> e)"
  unfolding localize_def by (rule vars_map_ident(1)) (auto simp: maps_in_def vars_eqs split: name_kind.split, auto simp: vars_in_def)

lemma vars_snds: "vars_in A B (iterate_snd i w) \<longleftrightarrow> vars_in A B w" by (induction i arbitrary: w) (simp_all add: vars_eqs)

lemma vars_lift_key: "vars_in A B (lift_key w p) \<longleftrightarrow> vars_in A B w" by (simp add: lift_key_def vars_eqs)

lemma vars_keep: "vars_in A B (keep_var v) \<longleftrightarrow> v \<in> A \<and> v \<in> B" by (auto simp: keep_var_def vars_eqs)

(* イベントパターンの中の式が、事後の状態変数を指さず、A の状態変数だけを指す。 *)
definition pattern_vars :: "var_name set \<Rightarrow> event_pattern \<Rightarrow> bool" where
  "pattern_vars A p \<longleftrightarrow> (\<forall>v. pattern_field (inner_pattern p) = Some v \<longrightarrow> vars_in A {} v)"

lemma pattern_map_vars: "pattern_vars V p \<Longrightarrow> (\<And>v. vars_in V {} v \<Longrightarrow> vars_in A {} (f (g v))) \<Longrightarrow> pattern_vars A (map_pattern f id (map_pattern g h p))"
  by (induction p rule: inner_pattern.induct) (auto simp: pattern_vars_def vars_eqs)

lemma constrain_guard_vars:
  assumes "constrain_guard loc \<omega> f c ev = Some c'" and "vars_in A {} c" "\<And>n l. f = CLit n l \<Longrightarrow> vars_in A {} l"
    and "pattern_vars UNIV ev" and loc: "\<And>t. vars_in UNIV {} t \<Longrightarrow> vars_in A {} (loc t)" and \<omega>: "\<And>t. t \<in> snd ` set \<omega> \<Longrightarrow> vars_in A {} t"
  shows "vars_in A {} c'"
proof -
  have s: "vars_in A {} (subst_recv_vars \<omega> c)" by (rule vars_substs[OF assms(2) \<omega>])
  have t: "vars_in A {} (subst_recv_vars ((q, loc v) # \<omega>) c)" if "vars_in UNIV {} v" for q v
    by (rule vars_substs[OF assms(2)]) (use loc[OF that] \<omega> in auto)
  show ?thesis using assms(1,3,4) s t loc
    by (cases "(loc, \<omega>, f, c, ev)" rule: constrain_guard.cases) (auto simp: vars_eqs pattern_vars_def split: option.splits if_splits; (cases ev; simp add: vars_eqs)?)+
qed

lemma lift_field_vars':
  assumes "lift_field loc w p = (\<sigma>, gs)" "pattern_vars V p" "\<And>t. vars_in V {} t \<Longrightarrow> vars_in A {} (loc t)" "vars_in A {} w"
  shows "\<forall>t \<in> snd ` set \<sigma> \<union> set gs. vars_in A {} t"
  using assms by (induction loc w p arbitrary: \<sigma> gs rule: lift_field.induct) (auto simp: vars_eqs pattern_vars_def)

lemma unify_vars:
  assumes "unify_patterns p q = Some (u, extra, \<sigma>, \<tau>)" "pattern_vars A p" "pattern_vars A q"
  shows "pattern_vars A u \<and> (\<forall>t \<in> set extra \<union> snd ` set \<sigma> \<union> snd ` set \<tau>. vars_in A {} t)"
  using assms by (cases p; cases q; auto simp: pattern_vars_def vars_eqs split: if_splits)

lemma unify_all_patterns_vars:
  assumes "unify_all_patterns ps = Some (u, extra, \<sigma>s)" "\<And>p. p \<in> set ps \<Longrightarrow> pattern_vars A p"
  shows "pattern_vars A u \<and> (\<forall>t \<in> set extra. vars_in A {} t) \<and> (\<forall>\<sigma> \<in> set \<sigma>s. \<forall>t \<in> snd ` set \<sigma>. vars_in A {} t)"
  using assms
proof (induction ps arbitrary: u extra \<sigma>s rule: unify_all_patterns.induct)
  case (3 e e' es)
  from 3(2) obtain u0 gs0 \<sigma>s0 gs' \<sigma>a \<sigma>b where a: "unify_all_patterns (e' # es) = Some (u0, gs0, \<sigma>s0)" and b: "unify_patterns e u0 = Some (u, gs', \<sigma>a, \<sigma>b)"
    and r: "extra = gs' @ map (subst_recv_vars \<sigma>b) gs0" "\<sigma>s = \<sigma>a # map (\<lambda>\<sigma>. compose_substs \<sigma> \<sigma>b) \<sigma>s0" by (auto split: option.splits)
  have i: "pattern_vars A u0 \<and> (\<forall>t \<in> set gs0. vars_in A {} t) \<and> (\<forall>\<sigma> \<in> set \<sigma>s0. \<forall>t \<in> snd ` set \<sigma>. vars_in A {} t)" by (rule 3(1)[OF a]) (use 3(3) in simp)
  have j: "pattern_vars A u \<and> (\<forall>t \<in> set gs' \<union> snd ` set \<sigma>a \<union> snd ` set \<sigma>b. vars_in A {} t)" by (rule unify_vars[OF b]) (use i 3(3) in simp_all)
  have s: "vars_in A {} (subst_recv_vars \<sigma>b t)" if "vars_in A {} t" for t by (rule vars_substs[OF that]) (use j in blast)
  have k: "\<forall>t \<in> snd ` set (compose_substs \<sigma> \<sigma>b). vars_in A {} t" if "\<sigma> \<in> set \<sigma>s0" for \<sigma>
    unfolding compose_substs_sets using i j s that by blast
  show ?case unfolding r using i j s k by auto
qed auto

section \<open>持ち上げた辺の式が指す状態変数\<close>

(* 局所の図 L のガードと、送信式の値は、事後の状態変数を指さない。 *)
definition local_vars :: "local_ir \<Rightarrow> bool" where
  "local_vars L \<longleftrightarrow> (\<forall>i \<in> set (l_starts L). pattern_vars UNIV (ls_pattern i) \<and> vars_in UNIV {} (ls_guard i)) \<and>
     (\<forall>i \<in> set (l_edges L). pattern_vars UNIV (e_pattern i) \<and> vars_in UNIV {} (e_guard i)) \<and>
     (\<forall>i \<in> set (l_ends L). pattern_vars UNIV (le_pattern i) \<and> vars_in UNIV {} (le_guard i))"

(* 持ち上げる前の辺 G の式は、加える式が U の状態変数だけを指すとき、U の状態変数だけを指す。 *)
definition gen_vars :: "var_name set \<Rightarrow> liftable_edge \<Rightarrow> bool" where
  "gen_vars U G \<longleftrightarrow> pattern_vars UNIV (g_pattern G) \<and> g_dict G \<in> U \<and> (\<forall>ks \<kappa> \<sigma> gs.
     (\<forall>t \<in> snd ` set ks \<union> {\<kappa>} \<union> snd ` set \<sigma> \<union> set gs. vars_in U {} t) \<longrightarrow>
     vars_in U {} (e_guard (g_make_edge G ks \<kappa> \<sigma> gs)) \<and> vars_in U U (e_post (g_make_edge G ks \<kappa> \<sigma> gs)))"

lemma make_liftable_edge_vars:
  assumes p: "pattern_vars UNIV ev" "vars_in UNIV {} g" and d: "p_dict p \<in> U" and pre: "\<And>\<kappa>. vars_in U {} \<kappa> \<Longrightarrow> vars_in U {} (pre \<kappa>)"
    and post: "\<And>\<kappa> \<sigma>. vars_in U {} \<kappa> \<Longrightarrow> (\<forall>t \<in> snd ` set \<sigma>. vars_in U {} t) \<Longrightarrow> vars_in U U (post \<kappa> \<sigma>)"
    and cons: "\<And>a xs f c. (a, xs, f, c) \<in> set cons \<Longrightarrow> vars_in U {} c \<and> (\<forall>n l. f = CLit n l \<longrightarrow> vars_in U {} l)"
  shows "gen_vars U (make_liftable_edge j p cons n ev g pre post keeps)"
  unfolding gen_vars_def
proof (intro conjI allI impI)
  show "pattern_vars UNIV (g_pattern (make_liftable_edge j p cons n ev g pre post keeps))" "g_dict (make_liftable_edge j p cons n ev g pre post keeps) \<in> U"
    using p(1) d by (simp_all add: make_liftable_edge_pattern)
  fix ks :: "(dict_name \<times> ist) list" and \<kappa> and \<sigma> :: "(string \<times> ist) list" and gs assume k: "\<forall>t \<in> snd ` set ks \<union> {\<kappa>} \<union> snd ` set \<sigma> \<union> set gs. vars_in U {} t"
  let ?loc = "\<lambda>t. localize (p_dict p) \<kappa> (subst_recv_vars \<sigma> t)"
  have loc: "vars_in U {} (?loc t)" if "vars_in UNIV {} t" for t
    by (rule vars_localize[OF vars_substs[OF that]]) (use k d in \<open>auto intro: vars_mono\<close>)
  have c: "vars_in U {} c'" if a: "(a, xs, f, c) \<in> set cons" "constrain_guard ?loc ((a, \<kappa>) # dict_keys_by_id_param xs ks) f c ev = Some c'" for a xs f c c'
  proof (rule constrain_guard_vars[OF a(2) _ _ p(1) loc])
    show "vars_in U {} c" "\<And>n l. f = CLit n l \<Longrightarrow> vars_in U {} l" using cons[OF a(1)] by blast+
    show "vars_in U {} t" if "t \<in> snd ` set ((a, \<kappa>) # dict_keys_by_id_param xs ks)" for t
      using that dict_keys_by_id_param_sets(2)[of xs ks] k by auto
  qed
  have "e_guard (g_make_edge (make_liftable_edge j p cons n ev g pre post keeps) ks \<kappa> \<sigma> gs) = Conj ([pre \<kappa>, ?loc g] @ gs @
      concat [(case constrain_guard ?loc ((a, \<kappa>) # dict_keys_by_id_param xs ks) f c ev of Some c' \<Rightarrow> [c'] | None \<Rightarrow> []). (a, xs, f, c) \<leftarrow> cons])"
    "e_post (g_make_edge (make_liftable_edge j p cons n ev g pre post keeps) ks \<kappa> \<sigma> gs) = post \<kappa> \<sigma>"
    unfolding make_liftable_edge_def Let_def by simp_all
  note e = this
  show "vars_in U {} (e_guard (g_make_edge (make_liftable_edge j p cons n ev g pre post keeps) ks \<kappa> \<sigma> gs))"
    unfolding e vars_eqs set_append ball_Un using pre loc[OF p(2)] k c by (auto split: option.splits)
  show "vars_in U U (e_post (g_make_edge (make_liftable_edge j p cons n ev g pre post keeps) ks \<kappa> \<sigma> gs))" unfolding e by (rule post) (use k in auto)
qed

lemma put_vars: "d \<in> U \<Longrightarrow> vars_in U {} \<kappa> \<Longrightarrow> (\<forall>t \<in> snd ` set \<sigma>. vars_in U {} t) \<Longrightarrow> vars_in U U (put_inst d \<kappa> i (subst_recv_vars \<sigma> q))"
proof -
  assume a: "d \<in> U" "vars_in U {} \<kappa>" "\<forall>t \<in> snd ` set \<sigma>. vars_in U {} t"
  have u: "vars_in UNIV UNIV t" for t unfolding vars_in_def by simp
  have k: "vars_in U U \<kappa>" by (rule vars_mono[OF a(2)]) simp_all
  thus ?thesis unfolding put_inst_def vars_eqs using vars_localize[OF u k] a(1) by simp
qed

lemma liftable_edges_vars:
  assumes L: "local_vars L" and d: "p_dict p \<in> U" and cons: "\<And>a xs f c. (a, xs, f, c) \<in> set cons \<Longrightarrow> vars_in U {} c \<and> (\<forall>n l. f = CLit n l \<longrightarrow> vars_in U {} l)"
    and G: "G \<in> set (liftable_edges j p cons L)"
  shows "gen_vars U G"
proof -
  have r: "vars_in U U (remove_inst (p_dict p) \<kappa>)" if "vars_in U {} \<kappa>" for \<kappa> unfolding remove_inst_def vars_eqs using d vars_mono[OF that] by simp
  from G show ?thesis unfolding liftable_edges_def Let_def set_append set_map
  proof (elim UnE imageE)
    fix i assume i: "G = make_liftable_edge j p cons (ls_name i) (ls_pattern i) (ls_guard i)
        (\<lambda>k. Absent (PreVar (p_dict p)) k) (\<lambda>k \<sigma>. put_inst (p_dict p) k (ls_dst i) (subst_recv_vars \<sigma> (ls_post i))) False" "i \<in> set (l_starts L)"
    show ?thesis unfolding i(1) by (rule make_liftable_edge_vars) (use L i(2) d cons put_vars in \<open>auto simp: local_vars_def vars_eqs\<close>)
  next
    fix i assume i: "G = make_liftable_edge j p cons (e_name i) (e_pattern i) (e_guard i)
        (\<lambda>k. AtLocal (PreVar (p_dict p)) k (e_src i)) (\<lambda>k \<sigma>. put_inst (p_dict p) k (e_dst i) (subst_recv_vars \<sigma> (e_post i))) (e_src i = e_dst i \<and> e_writes i = [])" "i \<in> set (l_edges L)"
    show ?thesis unfolding i(1) by (rule make_liftable_edge_vars) (use L i(2) d cons put_vars in \<open>auto simp: local_vars_def vars_eqs\<close>)
  next
    fix i assume i: "G = make_liftable_edge j p cons (le_name i) (le_pattern i) (le_guard i)
        (\<lambda>k. AtLocal (PreVar (p_dict p)) k (le_src i)) (\<lambda>k \<sigma>. remove_inst (p_dict p) k) False" "i \<in> set (l_ends L)"
    show ?thesis unfolding i(1) by (rule make_liftable_edge_vars) (use L i(2) d cons r in \<open>auto simp: local_vars_def vars_eqs\<close>)
  qed
qed

lemma lift_unsynced_edge_vars:
  assumes "gen_vars U G"
  shows "vars_in U {} (e_guard (lift_unsynced_edge G)) \<and> vars_in U U (e_post (lift_unsynced_edge G))"
proof -
  let ?w = "RecvVar (g_id_param G)" let ?\<kappa> = "lift_key ?w (g_pattern G)"
  obtain \<sigma> gs where v: "lift_field (localize (g_dict G) ?\<kappa>) ?w (g_pattern G) = (\<sigma>, gs)" by (rule prod.exhaust)
  have k: "vars_in U {} ?\<kappa>" by (simp add: vars_lift_key vars_eqs)
  have "\<forall>t \<in> snd ` set \<sigma> \<union> set gs. vars_in U {} t"
    by (rule lift_field_vars'[OF v, of UNIV]) (use assms k in \<open>auto simp: gen_vars_def vars_eqs intro: vars_localize\<close>)
  with k have "\<forall>t \<in> snd ` set [] \<union> {?\<kappa>} \<union> snd ` set \<sigma> \<union> set gs. vars_in U {} t" by simp
  thus ?thesis using assms unfolding gen_vars_def lift_unsynced_edge_def Let_def v prod.case by simp
qed

context ist_builtin begin

lemma lift_synced_edges_vars:
  assumes C: "lift_synced_edges (c, ds) gs = Some (ds', e)" and gs: "\<And>g. g \<in> set gs \<Longrightarrow> gen_vars U g"
  shows "vars_in U {} (e_guard e) \<and> vars_in U U (e_post e)"
proof -
  let ?q = "g_id_param (hd gs)" and ?I = "[0..<length gs]"
  obtain u extra \<sigma>s \<tau> lgs where un: "unify_all_patterns (map (pattern_at gs) ?I) = Some (u, extra, \<sigma>s)" and L: "lift_field id (iterate_snd (length gs - 1) (RecvVar ?q)) u = (\<tau>, lgs)"
    and eg: "e_guard e = Conj ([subst_recv_vars (compose_substs \<sigma> \<tau>) (e_guard e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map (edge_at gs) ?I)] @ extra @ lgs)"
    and ep: "e_post e = Conjoin [subst_recv_vars (compose_substs \<sigma> \<tau>) (e_post e). (\<sigma>, e) \<leftarrow> zip \<sigma>s (map (edge_at gs) ?I)]"
    by (rule lift_synced_edges_shape[OF C])
  have k: "vars_in A B (key_at gs i)" for A B i by (simp add: key_at_def Let_def vars_lift_key vars_snds vars_eqs)
  have g: "gen_vars U (gs ! i)" if "i < length gs" for i using gs that by simp
  have p: "pattern_vars U p" if m: "p \<in> set (map (pattern_at gs) ?I)" for p
  proof -
    from m obtain i where i: "i < length gs" "p = pattern_at gs i" by auto
    have l: "vars_in U {} (localize (g_dict (gs ! i)) (key_at gs i) (add_suffix_to_recv_vars (suffix_at gs i) v))" if "vars_in UNIV {} v" for v
      by (rule vars_localize[OF vars_add_suffix[OF that] k]) (use g[OF i(1)] in \<open>simp_all add: gen_vars_def\<close>)
    have "pattern_vars UNIV (g_pattern (gs ! i))" using g[OF i(1)] unfolding gen_vars_def by blast
    thus ?thesis unfolding i(2) pattern_at_def localize_pattern_def add_suffix_to_pattern_recv_vars_def by (rule pattern_map_vars) (rule l)
  qed
  note R = unify_all_patterns_vars[OF un p]
  have T: "\<forall>t \<in> snd ` set \<tau> \<union> set lgs. vars_in U {} t"
  proof (rule lift_field_vars'[OF L])
    show "pattern_vars U u" using R by blast
  qed (simp_all add: vars_snds vars_eqs)
  have E: "vars_in U {} (e_guard (edge_at gs i)) \<and> vars_in U U (e_post (edge_at gs i))" if i: "i < length gs" for i
  proof -
    have "\<forall>t \<in> snd ` set (keys_at gs) \<union> {key_at gs i} \<union> snd ` set (recv_at gs i) \<union> set []. vars_in U {} t"
      using k unfolding keys_at_def recv_at_def by (auto dest!: set_zip_rightD simp: vars_eqs)
    thus ?thesis using g[OF i] unfolding gen_vars_def edge_at_def by blast
  qed
  have s: "\<forall>t \<in> snd ` set (compose_substs \<sigma> \<tau>). vars_in U {} t" if "\<sigma> \<in> set \<sigma>s" for \<sigma>
  proof -
    have "vars_in U {} (subst_recv_vars \<tau> t)" if "vars_in U {} t" for t by (rule vars_substs[OF that]) (use T in blast)
    thus ?thesis unfolding compose_substs_sets using R T that by blast
  qed
  have w: "vars_in U {} (subst_recv_vars (compose_substs \<sigma> \<tau>) (e_guard x)) \<and> vars_in U U (subst_recv_vars (compose_substs \<sigma> \<tau>) (e_post x))"
    if x: "(\<sigma>, x) \<in> set (zip \<sigma>s (map (edge_at gs) ?I))" for \<sigma> x
  proof -
    have a: "\<sigma> \<in> set \<sigma>s" "\<exists>i < length gs. x = edge_at gs i" using set_zip_leftD[OF x] set_zip_rightD[OF x] by auto
    have b: "vars_in U U t" if "t \<in> snd ` set (compose_substs \<sigma> \<tau>)" for t by (rule vars_mono[of U "{}"]) (use s[OF a(1)] that in auto)
    show ?thesis using a(2) E s[OF a(1)] b by (auto intro!: vars_substs)
  qed
  have "vars_in U {} (e_guard e)" unfolding eg vars_eqs set_append ball_Un using w R T by auto
  moreover have "vars_in U U (e_post e)" unfolding ep vars_eqs using w by auto
  ultimately show ?thesis ..
qed

lemma keep_vars_except_dicts_vars:
  "e_guard (keep_vars_except_dicts sts (ds, e)) = e_guard e" "vars_in U U (e_post e) \<Longrightarrow> set (state_vars sts (e_src e)) \<subseteq> U \<Longrightarrow> vars_in U U (e_post (keep_vars_except_dicts sts (ds, e)))"
  "e_src (keep_vars_except_dicts sts (ds, e)) = e_src e" "e_dst (keep_vars_except_dicts sts (ds, e)) = e_dst e"
  unfolding keep_vars_except_dicts_def Let_def by (simp_all, cases "e_post e", auto simp: vars_eqs vars_keep)

lemma avoid_vars:
  assumes "vars_in U {} (e_guard e)" "vars_in U U (e_post e)"
  shows "vars_in U {} (e_guard (avoid_recv_var_capture sts e))" "vars_in U U (e_post (avoid_recv_var_capture sts e))"
proof -
  have s: "vars_in A B (subst_recv_vars [(x, RecvVar y)] t)" if "vars_in A B t" for A B x y t by (rule vars_substs[OF that]) (auto simp: vars_eqs)
  show "vars_in U {} (e_guard (avoid_recv_var_capture sts e))" "vars_in U U (e_post (avoid_recv_var_capture sts e))"
    using assms s unfolding avoid_recv_var_capture_def Let_def by (simp_all split: list.split)
qed

section \<open>promote_all が生成する辺\<close>

(* promote が生成する辺は、1本の局所の辺を持ち上げた辺か、同じ親の状態で持ち上げた辺の列を組み合わせた辺である。
   ds は、辺が書き換える辞書の列であり、互いに異なる。 *)
lemma promote_edges_dicts:
  assumes core: "promote sts chs pl ps syncs = Ok (sts', chs', es')" and e: "e \<in> set es'"
  defines "gen G \<equiv> \<exists>i p L. (i, p) \<in> set ps \<and> dict_local_ir ps (p_dict p) = Some L \<and> G \<in> set (liftable_edges i p (dict_constrains ps (p_dict p)) L)"
  obtains ds y where "e = avoid_recv_var_capture sts (keep_vars_except_dicts sts (ds, y))" "distinct ds"
    "(\<exists>G. gen G \<and> ds = [g_dict G] \<and> y = lift_unsynced_edge G) \<or> (\<exists>s gs. lift_synced_edges s gs = Some (ds, y) \<and> gs \<noteq> [] \<and> (\<forall>G \<in> set gs. gen G \<and> g_parent G = g_parent (hd gs)))"
proof -
  let ?dicts = "remdups (map (p_dict \<circ> snd) ps)"
  let ?s = "\<lambda>d c. \<exists>(c', ds) \<in> set syncs. c' = c \<and> d \<in> set ds"
  let ?of = "\<lambda>d. concat [liftable_edges i p (dict_constrains ps d) L. (i, p) \<leftarrow> ps, p_dict p = d, L \<leftarrow> (case dict_local_ir ps d of Some L \<Rightarrow> [L] | None \<Rightarrow> [])]"
  let ?gens = "map (\<lambda>d. (d, ?of d)) ?dicts"
  let ?plain = "[([g_dict g], lift_unsynced_edge g). (d, gs) \<leftarrow> ?gens, g \<leftarrow> gs, case pattern_name (g_pattern g) of Some c \<Rightarrow> \<not> ?s d c | None \<Rightarrow> True]"
  let ?es = "map (keep_vars_except_dicts sts) (?plain @ concat (map (lift_all_synced_edges ?gens) syncs))"
  have err: "((if c then Err m else x) = Ok y) = (\<not> c \<and> x = Ok y)" for c m x and y :: "(state_id \<times> state) list \<times> (chan_name \<times> ty) list \<times> edge list" by simp
  have opt: "((case z of Some e \<Rightarrow> Err e | None \<Rightarrow> x) = Ok y) = (z = None \<and> x = Ok y)" for z x and y :: "(state_id \<times> state) list \<times> (chan_name \<times> ty) list \<times> edge list"
    by (cases z) simp_all
  note K = core[unfolded promote_def Let_def err opt result.inject prod.inject]
  have K: "sync_error ps syncs = None" "map (avoid_recv_var_capture sts) ?es = es'" using K by - (elim conjE, assumption)+
  have chain: "(if A then Some x else E) = None \<longleftrightarrow> \<not> A \<and> E = None" for A :: bool and x :: string and E by simp
  note S = K(1)[unfolded sync_error_def Let_def chain]
  have ne: "\<not> list_ex (\<lambda>(c, ds). ds = []) syncs" using S by (elim conjE)
  have di: "\<not> list_ex (\<lambda>(c, ds). \<not> distinct ds) syncs" using S by (elim conjE)
  have G: "gen G" if g: "G \<in> set (?of d)" for G d
  proof -
    from g obtain i p L where "(i, p) \<in> set ps" "p_dict p = d" "dict_local_ir ps d = Some L" "G \<in> set (liftable_edges i p (dict_constrains ps d) L)"
      by (auto split: option.splits if_splits) metis
    thus ?thesis unfolding gen_def by blast
  qed
  have dict: "g_dict G = d" if g: "G \<in> set (?of d)" for G d
    using g unfolding liftable_edges_def make_liftable_edge_def Let_def by (auto split: option.splits if_splits)
  from e obtain x where x: "x \<in> set ?es" "e = avoid_recv_var_capture sts x" unfolding K(2)[symmetric] set_map[of "avoid_recv_var_capture sts"] by (elim imageE)
  have split: "z \<in> set (A @ concat (map f zs)) \<Longrightarrow> z \<in> set A \<or> (\<exists>s \<in> set zs. z \<in> set (f s))"
    for z :: "var_name list \<times> edge" and A and f :: "sync \<Rightarrow> (var_name list \<times> edge) list" and zs by auto
  from x(1) obtain z where z: "x = keep_vars_except_dicts sts z" "z \<in> set (?plain @ concat (map (lift_all_synced_edges ?gens) syncs))" unfolding set_map[of "keep_vars_except_dicts sts"] by (rule imageE)
  obtain ds y where p: "z = (ds, y)" by (rule prod.exhaust)
  from split[OF z(2)[unfolded p]] have "distinct ds \<and> ((\<exists>G. gen G \<and> ds = [g_dict G] \<and> y = lift_unsynced_edge G) \<or> (\<exists>s gs. lift_synced_edges s gs = Some (ds, y) \<and> gs \<noteq> [] \<and> (\<forall>G \<in> set gs. gen G \<and> g_parent G = g_parent (hd gs))))"
  proof
    assume m: "(ds, y) \<in> set ?plain"
    have pick: "\<exists>d g. g \<in> set (F d) \<and> ds = [g_dict g] \<and> y = lift_unsynced_edge g"
      if "(ds, y) \<in> set [([g_dict g], lift_unsynced_edge g). (d, gs) \<leftarrow> map (\<lambda>d. (d, F d)) xs, g \<leftarrow> gs, A d g]" for F A and xs :: "dict_name list"
      using that by (auto split: if_splits)
    from pick[OF m] obtain d g where g: "g \<in> set (?of d)" and d: "ds = [g_dict g]" and y: "y = lift_unsynced_edge g" by (elim exE conjE)
    have "distinct ds" unfolding d by simp
    thus ?thesis using G[OF g] d y by blast
  next
    assume "\<exists>s \<in> set syncs. (ds, y) \<in> set (lift_all_synced_edges ?gens s)"
    then obtain s where s: "s \<in> set syncs" "(ds, y) \<in> set (lift_all_synced_edges ?gens s)" by blast
    obtain c es where s': "s = (c, es)" by (rule prod.exhaust)
    let ?at = "\<lambda>d. filter (\<lambda>g. pattern_name (g_pattern g) = Some c) (case map_of ?gens d of Some gs \<Rightarrow> gs | None \<Rightarrow> [])"
    from s(2) obtain gs where gs: "gs \<in> set (product_lists (map ?at es))" "list_all (\<lambda>g. g_parent g = g_parent (hd gs)) gs" "lift_synced_edges (c, es) gs = Some (ds, y)"
      unfolding lift_all_synced_edges_def Let_def s' prod.case concat_if by (auto split: option.splits)
    from gs(1) have l: "length gs = length es" and i: "\<And>i. i < length es \<Longrightarrow> gs ! i \<in> set (?at (es ! i))"
      unfolding product_lists_all2 list_all2_conv_all_nth by auto
    have g: "gen (gs ! i) \<and> g_dict (gs ! i) = es ! i" if n: "i < length es" for i
    proof -
      have pick: "\<exists>gs. m = Some gs \<and> g \<in> set gs" if "g \<in> set (filter A (case m of Some gs \<Rightarrow> gs | None \<Rightarrow> []))"
        for m :: "liftable_edge list option" and g A using that by (cases m) auto
      obtain gs' where m: "map_of ?gens (es ! i) = Some gs'" "gs ! i \<in> set gs'" using pick[OF i[OF n]] by blast
      have "gs' = f d" if "map_of (map (\<lambda>d. (d, f d)) xs) d = Some gs'" for f :: "dict_name \<Rightarrow> liftable_edge list" and xs d
        using map_of_SomeD[OF that] by auto
      from this[OF m(1)] have "gs' = ?of (es ! i)" .
      with m(2) show ?thesis using G dict by blast
    qed
    have "es \<noteq> []" using ne s(1) unfolding s' list_ex_iff by auto
    hence "gs \<noteq> []" using l by auto
    moreover have "gen G \<and> g_parent G = g_parent (hd gs)" if "G \<in> set gs" for G using that g gs(2) l by (auto simp: in_set_conv_nth list_all_iff)
    moreover have "ds = es"
    proof -
      have "ds = map g_dict gs" by (rule lift_synced_edges_shape[OF gs(3)])
      thus ?thesis using g l by (auto intro: nth_equalityI)
    qed
    hence "distinct ds" using di s(1) unfolding s' list_ex_iff by auto
    ultimately show ?thesis using gs(3) by blast
  qed
  thus thesis using that[OF x(2)[unfolded z(1) p]] by blast
qed

lemma promote_edges:
  assumes core: "promote sts chs pl ps syncs = Ok (sts', chs', es')" and e: "e \<in> set es'"
  defines "gen G \<equiv> \<exists>i p L. (i, p) \<in> set ps \<and> dict_local_ir ps (p_dict p) = Some L \<and> G \<in> set (liftable_edges i p (dict_constrains ps (p_dict p)) L)"
  obtains ds y where "e = avoid_recv_var_capture sts (keep_vars_except_dicts sts (ds, y))"
    "(\<exists>G. gen G \<and> y = lift_unsynced_edge G) \<or> (\<exists>s gs. lift_synced_edges s gs = Some (ds, y) \<and> gs \<noteq> [] \<and> (\<forall>G \<in> set gs. gen G \<and> g_parent G = g_parent (hd gs)))"
proof (rule promote_edges_dicts[OF core e])
  fix ds y assume a: "e = avoid_recv_var_capture sts (keep_vars_except_dicts sts (ds, y))"
    and b: "(\<exists>G. (\<exists>i p L. (i, p) \<in> set ps \<and> dict_local_ir ps (p_dict p) = Some L \<and> G \<in> set (liftable_edges i p (dict_constrains ps (p_dict p)) L)) \<and> ds = [g_dict G] \<and> y = lift_unsynced_edge G) \<or>
      (\<exists>s gs. lift_synced_edges s gs = Some (ds, y) \<and> gs \<noteq> [] \<and> (\<forall>G \<in> set gs. (\<exists>i p L. (i, p) \<in> set ps \<and> dict_local_ir ps (p_dict p) = Some L \<and> G \<in> set (liftable_edges i p (dict_constrains ps (p_dict p)) L)) \<and> g_parent G = g_parent (hd gs)))"
  show thesis by (rule that[OF a], unfold gen_def, rule disj_forward[OF b]) (iprover, assumption)
qed

(* 生成した辺は、promote をもつ親の状態の中の辺であり、その式は、親の状態の状態変数だけを指す。 *)
lemma promote_vars:
  assumes core: "promote sts chs pl ps syncs = Ok (sts', chs', es')" and e: "e \<in> set es'"
    and dict: "\<And>i p. (i, p) \<in> set ps \<Longrightarrow> p_dict p \<in> set (state_vars sts (p_parent p))"
    and locals: "\<And>i p L. (i, p) \<in> set ps \<Longrightarrow> p_ir p = Some L \<Longrightarrow> local_vars L"
    and cons: "\<And>i p j q f c. (i, p) \<in> set ps \<Longrightarrow> (j, q) \<in> set ps \<Longrightarrow> p_dict q = p_dict p \<Longrightarrow> (f, c) \<in> set (p_constrains q) \<Longrightarrow>
      vars_in (set (state_vars sts (p_parent p))) {} c \<and> (\<forall>n l. f = CLit n l \<longrightarrow> vars_in {} {} l)"
  shows "\<exists>(i, p) \<in> set ps. e_src e = p_parent p \<and> e_dst e = p_parent p" "vars_in (set (state_vars sts (e_src e))) {} (e_guard e)"
    "vars_in (set (state_vars sts (e_src e))) (set (state_vars sts (e_src e))) (e_post e)"
proof -
  let ?U = "\<lambda>q. set (state_vars sts q)"
  define gen where "gen G \<longleftrightarrow> (\<exists>i p L. (i, p) \<in> set ps \<and> dict_local_ir ps (p_dict p) = Some L \<and> G \<in> set (liftable_edges i p (dict_constrains ps (p_dict p)) L))" for G
  obtain ds y where y: "e = avoid_recv_var_capture sts (keep_vars_except_dicts sts (ds, y))"
    "(\<exists>G. gen G \<and> y = lift_unsynced_edge G) \<or> (\<exists>s gs. lift_synced_edges s gs = Some (ds, y) \<and> gs \<noteq> [] \<and> (\<forall>G \<in> set gs. gen G \<and> g_parent G = g_parent (hd gs)))"
    using promote_edges[OF core e] unfolding gen_def by blast
  have G: "gen_vars (?U (g_parent G)) G \<and> (\<exists>(i, p) \<in> set ps. g_parent G = p_parent p) \<and> (\<forall>os \<kappa> \<sigma> gs. e_src (g_make_edge G os \<kappa> \<sigma> gs) = g_parent G \<and> e_dst (g_make_edge G os \<kappa> \<sigma> gs) = g_parent G)"
    if g: "gen G" for G
  proof -
    from g obtain i p L where p: "(i, p) \<in> set ps" "dict_local_ir ps (p_dict p) = Some L" "G \<in> set (liftable_edges i p (dict_constrains ps (p_dict p)) L)" unfolding gen_def by blast
    have L: "local_vars L" using dict_local_ir_block[OF p(2)] locals by blast
    have c: "vars_in (?U (p_parent p)) {} c \<and> (\<forall>n l. f = CLit n l \<longrightarrow> vars_in (?U (p_parent p)) {} l)" if "(a, xs, f, c) \<in> set (dict_constrains ps (p_dict p))" for a xs f c
    proof -
      from that obtain j q where "(j, q) \<in> set ps" "p_dict q = p_dict p" "(f, c) \<in> set (p_constrains q)" unfolding dict_constrains_def by (auto split: if_splits)
      from cons[OF p(1) this] show ?thesis using vars_mono[of "{}" "{}" _ "?U (p_parent p)" "{}"] by blast
    qed
    have s: "g_parent G = p_parent p" "\<forall>os \<kappa> \<sigma> gs. e_src (g_make_edge G os \<kappa> \<sigma> gs) = g_parent G \<and> e_dst (g_make_edge G os \<kappa> \<sigma> gs) = g_parent G"
      using p(3) by (auto simp: liftable_edges_def make_liftable_edge_def Let_def)
    show ?thesis using liftable_edges_vars[OF L dict[OF p(1)] c p(3)] p(1) s by auto
  qed
  have Y: "(\<exists>(i, p) \<in> set ps. e_src y = p_parent p \<and> e_dst y = p_parent p) \<and> vars_in (?U (e_src y)) {} (e_guard y) \<and> vars_in (?U (e_src y)) (?U (e_src y)) (e_post y)"
    using y(2)
  proof (elim disjE exE conjE)
    fix G assume g: "gen G" "y = lift_unsynced_edge G"
    have s: "e_src y = g_parent G" "e_dst y = g_parent G" using G[OF g(1)] unfolding g(2) lift_unsynced_edge_def Let_def by (simp_all split: prod.split)
    show ?thesis using G[OF g(1)] lift_unsynced_edge_vars[of "?U (g_parent G)" G] unfolding s unfolding g(2) by auto
  next
    fix s gs assume c: "lift_synced_edges s gs = Some (ds, y)" "gs \<noteq> []" and g: "\<forall>G \<in> set gs. gen G \<and> g_parent G = g_parent (hd gs)"
    obtain c' es where s': "s = (c', es)" by (rule prod.exhaust)
    have h: "gen (hd gs)" using g c(2) by simp
    have "e_src y = e_src (edge_at gs 0) \<and> e_dst y = e_dst (edge_at gs 0)" by (rule lift_synced_edges_shape[OF c(1)[unfolded s']]) (use c(2) in blast)
    moreover have "gs ! 0 = hd gs" using c(2) by (simp add: hd_conv_nth)
    ultimately have s: "e_src y = g_parent (hd gs)" "e_dst y = g_parent (hd gs)" using G[OF h] unfolding edge_at_def by simp_all
    have "gen_vars (?U (g_parent (hd gs))) G" if "G \<in> set gs" for G using G[of G] g that by metis
    from lift_synced_edges_vars[OF c(1)[unfolded s'] this] show ?thesis unfolding s using G[OF h] by auto
  qed
  have ends: "e_src e = e_src y" "e_dst e = e_dst y" unfolding y(1) by (simp_all add: avoid_ends keep_vars_except_dicts_vars)
  show "\<exists>(i, p) \<in> set ps. e_src e = p_parent p \<and> e_dst e = p_parent p" using Y unfolding ends by blast
  show "vars_in (?U (e_src e)) {} (e_guard e)" "vars_in (?U (e_src e)) (?U (e_src e)) (e_post e)"
    unfolding ends unfolding y(1) using Y keep_vars_except_dicts_vars(1,2) by (auto intro!: avoid_vars)
qed

lemma lift_pattern_proper: "proper p \<Longrightarrow> proper (lift_pattern d k p)"
proof -
  have "pattern_name (lift_pattern d k q) = pattern_name q" if "pattern_name q \<noteq> None" for q using that by (cases q) simp_all
  moreover assume "proper p"
  ultimately show ?thesis by (cases "(d, k, p)" rule: lift_pattern.cases) (auto simp: proper_def)
qed

lemma promote_proper:
  assumes core: "promote sts chs pl ps syncs = Ok (sts', chs', es')" and e: "e \<in> set es'"
    and locals: "\<And>i p L ev. (i, p) \<in> set ps \<Longrightarrow> p_ir p = Some L \<Longrightarrow> ev \<in> set (local_patterns L) \<Longrightarrow> proper ev"
  shows "proper (e_pattern e)"
proof -
  have nm: "pattern_name (map_pattern f g q) = pattern_name q" for q f g
  proof (cases q)
    case (Tau x) thus ?thesis by (cases x) simp_all
  qed simp_all
  have m: "proper q \<Longrightarrow> proper (map_pattern f g q)" for q f g
  proof (cases q)
    case (Tau x) thus "proper q \<Longrightarrow> ?thesis" by (cases x) (simp_all add: proper_def nm)
  qed (simp_all add: proper_def)
  from promote_edges[OF core e] obtain ds y where y: "e = avoid_recv_var_capture sts (keep_vars_except_dicts sts (ds, y))"
    "(\<exists>G. (\<exists>i p L. (i, p) \<in> set ps \<and> dict_local_ir ps (p_dict p) = Some L \<and> G \<in> set (liftable_edges i p (dict_constrains ps (p_dict p)) L)) \<and> y = lift_unsynced_edge G) \<or>
     (\<exists>s gs. lift_synced_edges s gs = Some (ds, y))" by (rule promote_edges[OF core e]) blast
  have "proper (e_pattern y)" using y(2)
  proof (elim disjE exE conjE)
    fix G i p L assume g: "y = lift_unsynced_edge G" "dict_local_ir ps (p_dict p) = Some L" "G \<in> set (liftable_edges i p (dict_constrains ps (p_dict p)) L)"
    have "proper (g_pattern G)" using dict_local_ir_block[OF g(2)] locals liftable_edges_pattern(1)[OF g(3)] by blast
    thus ?thesis unfolding g(1) lift_unsynced_edge_def Let_def by (simp add: lift_pattern_proper split: prod.split)
  next
    fix s gs assume c: "lift_synced_edges s gs = Some (ds, y)"
    obtain c' es where s: "s = (c', es)" by (rule prod.exhaust)
    from lift_synced_edges_pattern[OF c[unfolded s]] show ?thesis by (auto simp: proper_def)
  qed
  thus ?thesis unfolding y(1) by (cases rule: avoid_cases[of sts "keep_vars_except_dicts sts (ds, y)"]) (simp_all add: keep_vars_except_dicts_pattern m)
qed

lemma promote_merge:
  assumes "promote sts chs pl ps syncs = Ok (sts', chs', es')"
  obtains CH where "chs' = merge_channels chs (remdups CH)" "\<forall>(c, t) \<in> set CH. \<forall>(c', t') \<in> set CH. c = c' \<longrightarrow> t = t'" "\<forall>n \<in> set pl. n \<notin> fst ` set CH"
proof -
  have err: "((if c then Err m else x) = Ok y) = (\<not> c \<and> x = Ok y)" for c m x and y :: "(state_id \<times> state) list \<times> (chan_name \<times> ty) list \<times> edge list" by simp
  have opt: "((case z of Some e \<Rightarrow> Err e | None \<Rightarrow> x) = Ok y) = (z = None \<and> x = Ok y)" for z x and y :: "(state_id \<times> state) list \<times> (chan_name \<times> ty) list \<times> edge list"
    by (cases z) simp_all
  note K = assms[unfolded promote_def Let_def err opt result.inject prod.inject]
  let ?CH = "concat [dict_unsynced_channels ps (\<lambda>c. \<exists>(c', ds) \<in> set syncs. c' = c \<and> d \<in> set ds) d. d \<leftarrow> remdups (map (p_dict \<circ> snd) ps)] @ map (sync_channel ps) syncs"
  have K: "merge_channels chs (remdups ?CH) = chs'" "\<not> \<not> (\<forall>(c, t) \<in> set ?CH. \<forall>(c', t') \<in> set ?CH. c = c' \<longrightarrow> t = t')" "\<not> list_ex (\<lambda>n. n \<in> fst ` set ?CH) pl"
    using K by - (elim conjE, assumption)+
  show thesis by (rule that[OF K(1)[symmetric] notnotD[OF K(2)]]) (use K(3) in \<open>unfold list_ex_iff, blast\<close>)
qed

section \<open>平らにした局所の図についての仮定\<close>

(* 局所の図 L についての ist_local の仮定のうち、キーの型と要素の型と constrain のほかのもの。 *)
definition local_ok :: "local_ir \<Rightarrow> bool" where
  "local_ok L \<longleftrightarrow> distinct (map fst (l_channels L)) \<and>
     (\<forall>ev \<in> set (local_patterns L). proper ev \<and> (\<forall>c. pattern_name (inner_pattern ev) = Some c \<longrightarrow> (pattern_field (inner_pattern ev) \<noteq> None \<longleftrightarrow> c \<in> fst ` set (l_channels L)))) \<and>
     (\<forall>i \<in> set (l_starts L). ls_dst i \<in> fst ` set (l_states L) \<and> pattern_scoped [] (ls_pattern i) \<and>
         scoped (recv_vars_of (ls_pattern i)) [] [] (ls_guard i) \<and>
         scoped (recv_vars_of (ls_pattern i)) [] (state_vars (l_states L) (ls_dst i)) (ls_post i) \<and>
         (\<forall>vo. sent (ls_pattern i) Map.empty vo \<longrightarrow> pattern_field (inner_pattern (ls_pattern i)) \<noteq> None \<longrightarrow>
            recv_vars_of (ls_pattern i) = [] \<longrightarrow> fits (l_channels L) (ls_pattern i) vo)) \<and>
     (\<forall>i \<in> set (l_edges L). e_src i \<in> fst ` set (l_states L) \<and> e_dst i \<in> fst ` set (l_states L) \<and>
         pattern_scoped (state_vars (l_states L) (e_src i)) (e_pattern i) \<and>
         scoped (recv_vars_of (e_pattern i)) (state_vars (l_states L) (e_src i)) [] (e_guard i) \<and>
         scoped (recv_vars_of (e_pattern i)) (state_vars (l_states L) (e_src i)) (state_vars (l_states L) (e_dst i)) (e_post i) \<and>
         (\<forall>\<rho> vo. (e_src i, \<rho>) \<in> states_of (diagram L) \<longrightarrow> sent (e_pattern i) \<rho> vo \<longrightarrow> pattern_field (inner_pattern (e_pattern i)) \<noteq> None \<longrightarrow>
            recv_vars_of (e_pattern i) = [] \<longrightarrow> fits (l_channels L) (e_pattern i) vo)) \<and>
     (\<forall>i \<in> set (l_ends L). le_src i \<in> fst ` set (l_states L) \<and>
         pattern_scoped (state_vars (l_states L) (le_src i)) (le_pattern i) \<and>
         scoped (recv_vars_of (le_pattern i)) (state_vars (l_states L) (le_src i)) [] (le_guard i) \<and>
         (\<forall>\<rho> vo. (le_src i, \<rho>) \<in> states_of (diagram L) \<longrightarrow> sent (le_pattern i) \<rho> vo \<longrightarrow> pattern_field (inner_pattern (le_pattern i)) \<noteq> None \<longrightarrow>
            recv_vars_of (le_pattern i) = [] \<longrightarrow> fits (l_channels L) (le_pattern i) vo))"

lemma local_ok_local:
  assumes "local_ok L" "state_value ` fst ` set (l_states L) \<subseteq> denotes_type Q" "denotes_type Q \<subseteq> range state_value"
    "\<And>q. q \<in> fst ` set (l_states L) \<Longrightarrow> inst_vars L q ` denotes_type I = {\<rho>. (q, \<rho>) \<in> states_of (diagram L)}"
    "\<And>a ys f g. (a, ys, f, g) \<in> set cons \<Longrightarrow> constrain_scoped (a # oks ys (constrain_name f)) us (f, g)"
  shows "ist_local denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post denotes is_true pair state_value member_value lookup L Q I us cons oks"
proof -
  note L = assms(1)[unfolded local_ok_def]
  show ?thesis
  proof (unfold_locales, goal_cases)
  case 1 show ?case by (rule assms(2)) next
  case 2 show ?case by (rule assms(3)) next
  case (3 q) thus ?case by (rule assms(4)) next
  case 4 show ?case using L by (elim conjE) next
  case (5 ev c) from L have "\<forall>ev \<in> set (local_patterns L). proper ev \<and> (\<forall>c. pattern_name (inner_pattern ev) = Some c \<longrightarrow> (pattern_field (inner_pattern ev) \<noteq> None \<longleftrightarrow> c \<in> fst ` set (l_channels L)))" by (elim conjE)
  from bspec[OF this 5(1)] 5(2) show ?case by simp next
  case (6 ev) from L have "\<forall>ev \<in> set (local_patterns L). proper ev \<and> (\<forall>c. pattern_name (inner_pattern ev) = Some c \<longrightarrow> (pattern_field (inner_pattern ev) \<noteq> None \<longleftrightarrow> c \<in> fst ` set (l_channels L)))" by (elim conjE)
  from bspec[OF this 6] show ?case by simp next
  case (7 i) show ?case by (rule bspec[OF L[THEN conjunct2, THEN conjunct2, THEN conjunct1] 7]) next
  case (8 i) show ?case by (rule bspec[OF L[THEN conjunct2, THEN conjunct2, THEN conjunct2, THEN conjunct1] 8]) next
  case (9 i) show ?case by (rule bspec[OF L[THEN conjunct2, THEN conjunct2, THEN conjunct2, THEN conjunct2] 9]) next
  case (10 a ys f g) thus ?case by (rule assms(5))
  qed
qed

lemma local_local_ok:
  assumes "ist_local denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post denotes is_true pair state_value member_value lookup L Q I us cons oks"
  shows "local_ok L"
proof -
  interpret l: ist_local denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post denotes is_true pair state_value member_value lookup _ L Q I us cons oks
    by (rule assms)
  show ?thesis unfolding local_ok_def
  proof (rule conjI[OF l.channels(1)], rule conjI, goal_cases)
    case 1 show ?case by (intro ballI conjI allI impI) (erule l.patterns, rule l.channels(2))
  next
    case 2 show ?case by (rule conjI, rule ballI, erule l.starts) (rule conjI, rule ballI, erule l.edges, rule ballI, erule l.ends)
  qed
qed

(* 入れ子の promote をもつ局所の図 L についての条件：L の辺は local_ok を満たし、promote の状態に触れない。
   promote の親の状態は L の状態であって、辞書をもつ。constrain のガードは、辞書を動かすどの親の状態でも、その状態変数だけを指す。内側の局所の図も同じ条件を満たす。 *)
function nested_ok :: "local_ir \<Rightarrow> bool" where
  "nested_ok (Local sts chs ss es ts ps sy) \<longleftrightarrow> local_ok (Local sts chs ss es ts ps sy) \<and>
     (\<forall>i \<in> set ss. ls_dst i \<notin> fst ` set ps) \<and> (\<forall>i \<in> set es. e_src i \<notin> fst ` set ps \<and> e_dst i \<notin> fst ` set ps) \<and> (\<forall>i \<in> set ts. le_src i \<notin> fst ` set ps) \<and>
     (\<forall>(j, p) \<in> set ps. p_parent p \<in> fst ` set sts \<and> p_parent p \<notin> fst ` set ps \<and> p_dict p \<in> set (state_vars sts (p_parent p)) \<and>
        (\<forall>(j', q) \<in> set ps. p_dict q = p_dict p \<longrightarrow> (\<forall>(f, c) \<in> set (p_constrains q). vars_in (set (state_vars sts (p_parent p))) {} c \<and> (\<forall>n l. f = CLit n l \<longrightarrow> vars_in {} {} l))) \<and>
        (\<forall>L. p_ir p = Some L \<longrightarrow> nested_ok L))"
  by pat_completeness auto
termination by (relation "measure size") (auto intro: inner_smaller)

lemma local_ok_vars: "local_ok L \<Longrightarrow> local_vars L"
proof -
  assume L: "local_ok L"
  have p: "pattern_vars UNIV ev" if "pattern_scoped vs ev" for vs ev
    using that unfolding pattern_scoped_def pattern_vars_def by (cases "inner_pattern ev") (auto simp: scoped_vars vars_eqs intro: vars_mono)
  have g: "vars_in UNIV {} e" if "scoped xs vs [] e" for xs vs e using that unfolding scoped_vars by (auto intro: vars_mono)
  show ?thesis using L p g unfolding local_ok_def local_vars_def by blast
qed

lemma state_vars_filter: "q \<notin> X \<Longrightarrow> state_vars (filter (\<lambda>(i, s). i \<notin> X) sts) q = state_vars sts q"
  unfolding state_vars_def by (induction sts) auto

lemma fits_more: "fits cs ev vo \<Longrightarrow> set cs \<subseteq> set cs' \<Longrightarrow> fits cs' ev vo"
  unfolding fits_def carries_def by (auto split: if_splits)

(* 平らにした局所の図は、外側の Promotion の定理が局所の図に置く仮定を満たす。 *)
theorem promote_all_local_local: "nested_ok L \<Longrightarrow> local_scoped L \<Longrightarrow> promote_all_local L = Ok L' \<Longrightarrow> local_ok L'"
proof (induction L arbitrary: L' rule: promote_all_local.induct)
  case (1 sts chs ss es ts ps sy)
  let ?L = "Local sts chs ss es ts ps sy" and ?X = "fst ` set ps"
  note O = 1(2)[unfolded nested_ok.simps] and S = 1(3)[unfolded local_scoped.simps]
  have LO: "local_ok ?L" by (rule O[THEN conjunct1])
  have O': "\<forall>i \<in> set ss. ls_dst i \<notin> ?X" "\<forall>i \<in> set es. e_src i \<notin> ?X \<and> e_dst i \<notin> ?X" "\<forall>i \<in> set ts. le_src i \<notin> ?X"
    by (rule O[THEN conjunct2, THEN conjunct1] O[THEN conjunct2, THEN conjunct2, THEN conjunct1] O[THEN conjunct2, THEN conjunct2, THEN conjunct2, THEN conjunct1])+
  from 1(4) obtain sts' chs' es' where core: "promote sts chs (fieldless_names (map inner_pattern (local_patterns ?L))) (flat_inner ps) sy = Ok (sts', chs', es')"
    and L': "L' = Local sts' chs' ss (es @ es') ts [] []" and fl: "\<forall>(i, p) \<in> set ps. \<forall>L. p_ir p = Some L \<longrightarrow> (\<exists>L'. promote_all_local L = Ok L')"
    unfolding promote_all_local_iff by blast
  have inner: "\<exists>j q M. (j, q) \<in> set ps \<and> p_ir q = Some M \<and> promote_all_local M = Ok K" if "(i, p) \<in> set (flat_inner ps)" "p_ir p = Some K" for i p K
    using that unfolding flat_inner_def by (auto simp: with_ir_simps split: option.splits result.splits) blast
  have same: "\<exists>q. (i, q) \<in> set ps \<and> p_parent p = p_parent q \<and> p_dict p = p_dict q \<and> p_constrains p = p_constrains q" if "(i, p) \<in> set (flat_inner ps)" for i p
    using that unfolding flat_inner_def by (auto simp: promote_with_local_ir_def)
  have ok: "local_ok K" and fs: "flat_scoped K" if K: "(i, p) \<in> set (flat_inner ps)" "p_ir p = Some K" for i p K
  proof -
    from inner[OF K] obtain j q M where m: "(j, q) \<in> set ps" "p_ir q = Some M" "promote_all_local M = Ok K" by blast
    have a: "nested_ok M" "local_scoped M" using O S m(1,2) by blast+
    show "local_ok K" by (rule 1(1)[OF m(1) refl m(2) a m(3)])
    show "flat_scoped K" by (rule promote_all_local_scoped[OF a(2) m(3)])
  qed
  have X: "fst ` set (flat_inner ps) = ?X" unfolding flat_inner_def by (force simp: image_iff)
  have cr: "constrain_reads sy (flat_inner ps) p h" if "(j, p) \<in> set (flat_inner ps)" "h \<in> set (p_constrains p)" for j p h
    using again(1)[of ps sy promote_all_local j p h] S fl that promote_all_local_scoped unfolding inner_flat by blast
  have st: "sts' = filter (\<lambda>(i, s). i \<notin> ?X) sts" using promote_scoped(1)[OF core cr fs] unfolding X .
  have R: "reads_own (e_pattern e) [e_guard e, e_post e]" if "e \<in> set es'" for e by (rule promote_scoped(2)[OF core _ _ that, THEN conjunct1]) (erule cr, assumption, erule fs, assumption)
  have C: "set chs \<subseteq> set chs'" "\<And>e. e \<in> set es' \<Longrightarrow> \<exists>c x. recv_of (e_pattern e) = Some (c, x) \<and> c \<in> fst ` set chs'"
    by (rule promote_channels[OF core], erule fs, assumption) (rule promote_channels[OF core], erule fs, assumption+)
  have pr: "proper (e_pattern e)" if "e \<in> set es'" for e
    by (rule promote_proper[OF core that]) (use ok in \<open>unfold local_ok_def, blast\<close>)
  have B: "p_parent p \<in> fst ` set sts \<and> p_parent p \<notin> ?X \<and> p_dict p \<in> set (state_vars sts (p_parent p)) \<and>
      (\<forall>(j', q) \<in> set ps. p_dict q = p_dict p \<longrightarrow> (\<forall>(f, c) \<in> set (p_constrains q). vars_in (set (state_vars sts (p_parent p))) {} c \<and> (\<forall>n l. f = CLit n l \<longrightarrow> vars_in {} {} l)))"
    if "(j, p) \<in> set ps" for j p
    using bspec[OF O[THEN conjunct2, THEN conjunct2, THEN conjunct2, THEN conjunct2] that, unfolded prod.case] by (elim conjE) (intro conjI; assumption)
  have V: "\<exists>(i, p) \<in> set (flat_inner ps). e_src e = p_parent p \<and> e_dst e = p_parent p" "vars_in (set (state_vars sts (e_src e))) {} (e_guard e)"
      "vars_in (set (state_vars sts (e_src e))) (set (state_vars sts (e_src e))) (e_post e)" if e: "e \<in> set es'" for e
  proof -
    have d: "p_dict p \<in> set (state_vars sts (p_parent p))" if "(i, p) \<in> set (flat_inner ps)" for i p
    proof -
      from same[OF that] obtain q where q: "(i, q) \<in> set ps" "p_parent p = p_parent q" "p_dict p = p_dict q" by blast
      show ?thesis unfolding q(2,3) using B[OF q(1)] by blast
    qed
    have c: "vars_in (set (state_vars sts (p_parent p))) {} c \<and> (\<forall>n l. f = CLit n l \<longrightarrow> vars_in {} {} l)"
      if "(i, p) \<in> set (flat_inner ps)" "(j, q) \<in> set (flat_inner ps)" "p_dict q = p_dict p" "(f, c) \<in> set (p_constrains q)" for i p j q f c
    proof -
      from same[OF that(1)] obtain p' where p: "(i, p') \<in> set ps" "p_parent p = p_parent p'" "p_dict p = p_dict p'" by blast
      from same[OF that(2)] obtain q' where q: "(j, q') \<in> set ps" "p_dict q = p_dict q'" "p_constrains q = p_constrains q'" by blast
      have "\<forall>(j', q) \<in> set ps. p_dict q = p_dict p' \<longrightarrow> (\<forall>(f, c) \<in> set (p_constrains q). vars_in (set (state_vars sts (p_parent p'))) {} c \<and> (\<forall>n l. f = CLit n l \<longrightarrow> vars_in {} {} l))" using B[OF p(1)] by blast
      from bspec[OF this q(1)] that(3,4) show ?thesis unfolding p(2,3) q(2,3) by fastforce
    qed
    note v = promote_vars[OF core e d local_ok_vars[OF ok] c]
    show "\<exists>(i, p) \<in> set (flat_inner ps). e_src e = p_parent p \<and> e_dst e = p_parent p" "vars_in (set (state_vars sts (e_src e))) {} (e_guard e)"
      "vars_in (set (state_vars sts (e_src e))) (set (state_vars sts (e_src e))) (e_post e)" by (rule v; assumption)+
  qed
  have parent: "e_src e \<in> fst ` set sts \<and> e_src e \<notin> ?X \<and> e_dst e = e_src e" if e: "e \<in> set es'" for e
  proof -
    from V(1)[OF e] obtain i p where p: "(i, p) \<in> set (flat_inner ps)" "e_src e = p_parent p" "e_dst e = p_parent p" by blast
    from same[OF p(1)] obtain q where q: "(i, q) \<in> set ps" "p_parent p = p_parent q" by blast
    show ?thesis unfolding p(2,3) q(2) using B[OF q(1)] by blast
  qed
  have sv: "state_vars sts' q = state_vars sts q" if "q \<notin> ?X" for q unfolding st by (rule state_vars_filter[OF that])
  have si: "q \<in> fst ` set sts'" if "q \<in> fst ` set sts" "q \<notin> ?X" for q unfolding st using that by force
  have so: "(q, \<rho>) \<in> states_of (diagram L') \<Longrightarrow> (q, \<rho>) \<in> states_of (diagram ?L)" for q \<rho>
    unfolding ir_model_base.StateSpace_def by (auto simp: diagram_def L' st)
  have rv: "recv_of p = Some (c, x) \<Longrightarrow> inner_pattern p = Recv c x \<and> recv_vars_of p = [x]" for p c x by (induction p rule: inner_pattern.induct) auto
  from promote_merge[OF core] obtain CH where CH: "chs' = merge_channels chs (remdups CH)" "\<forall>(c, t) \<in> set CH. \<forall>(c', t') \<in> set CH. c = c' \<longrightarrow> t = t'"
    "\<forall>n \<in> set (fieldless_names (map inner_pattern (local_patterns ?L))). n \<notin> fst ` set CH" by blast
  have own: "proper ev \<and> (\<forall>c. pattern_name (inner_pattern ev) = Some c \<longrightarrow> (pattern_field (inner_pattern ev) \<noteq> None \<longleftrightarrow> c \<in> fst ` set chs'))"
    if ev: "ev \<in> set (local_patterns ?L)" for ev
  proof -
    have o: "proper ev \<and> (\<forall>c. pattern_name (inner_pattern ev) = Some c \<longrightarrow> (pattern_field (inner_pattern ev) \<noteq> None \<longleftrightarrow> c \<in> fst ` set chs))"
      using LO ev unfolding local_ok_def by simp
    have n: "c \<notin> fst ` set CH" if "pattern_name (inner_pattern ev) = Some c" "pattern_field (inner_pattern ev) = None" for c
    proof -
      have "inner_pattern ev = EvName c" using that by (cases "inner_pattern ev") simp_all
      hence "c \<in> set (fieldless_names (map inner_pattern (local_patterns ?L)))" unfolding fieldless_names_def using ev by force
      thus ?thesis using CH(3) by blast
    qed
    have m: "c \<in> fst ` set chs' \<longleftrightarrow> c \<in> fst ` set chs \<or> c \<in> fst ` set CH" for c
    proof -
      have "c \<in> fst ` set (A @ filter (\<lambda>(d, _). d \<notin> fst ` set A) (remdups B)) \<longleftrightarrow> c \<in> fst ` set A \<or> c \<in> fst ` set B" for A B :: "(chan_name \<times> ty) list"
      proof
        show "c \<in> fst ` set (A @ filter (\<lambda>(d, _). d \<notin> fst ` set A) (remdups B)) \<Longrightarrow> c \<in> fst ` set A \<or> c \<in> fst ` set B" by auto
        assume "c \<in> fst ` set A \<or> c \<in> fst ` set B"
        thus "c \<in> fst ` set (A @ filter (\<lambda>(d, _). d \<notin> fst ` set A) (remdups B))" by (cases "c \<in> fst ` set A") (force, force)
      qed
      thus ?thesis unfolding CH(1) merge_channels_def .
    qed
    show ?thesis
    proof (intro conjI allI impI iffI)
      show "proper ev" using o by blast
      fix c assume c: "pattern_name (inner_pattern ev) = Some c"
      note oc = o[THEN conjunct2, THEN spec, THEN mp, OF c]
      show "c \<in> fst ` set chs'" if "pattern_field (inner_pattern ev) \<noteq> None" using oc that unfolding m by simp
      show "pattern_field (inner_pattern ev) \<noteq> None" if "c \<in> fst ` set chs'"
      proof
        assume v: "pattern_field (inner_pattern ev) = None"
        show False using n[OF c v] oc v that unfolding m by simp
      qed
    qed
  qed
  have dist: "distinct (map fst chs')"
  proof -
    have "distinct (map fst chs)" using LO unfolding local_ok_def by simp
    moreover have "inj_on fst (set CH)" using CH(2) by (fastforce simp: inj_on_def)
    hence "distinct (map fst (filter (\<lambda>(d, _). d \<notin> fst ` set chs) (remdups CH)))" by (simp add: distinct_map inj_on_def)
    ultimately show ?thesis unfolding CH(1) merge_channels_def by auto force
  qed
  have pats: "proper ev \<and> (\<forall>c. pattern_name (inner_pattern ev) = Some c \<longrightarrow> (pattern_field (inner_pattern ev) \<noteq> None \<longleftrightarrow> c \<in> fst ` set chs'))"
    if ev: "ev \<in> set (local_patterns L')" for ev
  proof (cases "ev \<in> set (local_patterns ?L)")
    case False
    then obtain e where e: "e \<in> set es'" "ev = e_pattern e" using ev unfolding L' local_patterns_def by auto
    from C(2)[OF e(1)] obtain c x where c: "recv_of ev = Some (c, x)" "c \<in> fst ` set chs'" unfolding e(2) by blast
    show ?thesis using pr[OF e(1)] rv[OF c(1)] c(2) unfolding e(2) by simp
  qed (rule own)
  have starts: "ls_dst i \<in> fst ` set sts' \<and> pattern_scoped [] (ls_pattern i) \<and> scoped (recv_vars_of (ls_pattern i)) [] [] (ls_guard i) \<and>
      scoped (recv_vars_of (ls_pattern i)) [] (state_vars sts' (ls_dst i)) (ls_post i) \<and>
      (\<forall>vo. sent (ls_pattern i) Map.empty vo \<longrightarrow> pattern_field (inner_pattern (ls_pattern i)) \<noteq> None \<longrightarrow> recv_vars_of (ls_pattern i) = [] \<longrightarrow> fits chs' (ls_pattern i) vo)"
    if i: "i \<in> set ss" for i
  proof -
    have n: "ls_dst i \<notin> ?X" using O'(1,3) i by simp
    have "i \<in> set (l_starts ?L)" using i by simp
    with LO have o: "ls_dst i \<in> fst ` set sts" "pattern_scoped [] (ls_pattern i)" "scoped (recv_vars_of (ls_pattern i)) [] [] (ls_guard i)"
      "scoped (recv_vars_of (ls_pattern i)) [] (state_vars sts (ls_dst i)) (ls_post i)"
      "\<forall>vo. sent (ls_pattern i) Map.empty vo \<longrightarrow> pattern_field (inner_pattern (ls_pattern i)) \<noteq> None \<longrightarrow> recv_vars_of (ls_pattern i) = [] \<longrightarrow> fits chs (ls_pattern i) vo"
      unfolding local_ok_def by simp_all
    show ?thesis unfolding sv[OF n]
      by (intro conjI allI impI; (rule si[OF o(1) n] o(2-4) | rule fits_more[OF _ C(1)], rule o(5)[rule_format]; assumption))
  qed
  have ends: "le_src i \<in> fst ` set sts' \<and> pattern_scoped (state_vars sts' (le_src i)) (le_pattern i) \<and> scoped (recv_vars_of (le_pattern i)) (state_vars sts' (le_src i)) [] (le_guard i) \<and>
      (\<forall>\<rho> vo. (le_src i, \<rho>) \<in> states_of (diagram L') \<longrightarrow> sent (le_pattern i) \<rho> vo \<longrightarrow> pattern_field (inner_pattern (le_pattern i)) \<noteq> None \<longrightarrow> recv_vars_of (le_pattern i) = [] \<longrightarrow> fits chs' (le_pattern i) vo)"
    if i: "i \<in> set ts" for i
  proof -
    have n: "le_src i \<notin> ?X" using O'(1,3) i by simp
    have "i \<in> set (l_ends ?L)" using i by simp
    with LO have o: "le_src i \<in> fst ` set sts" "pattern_scoped (state_vars sts (le_src i)) (le_pattern i)" "scoped (recv_vars_of (le_pattern i)) (state_vars sts (le_src i)) [] (le_guard i)"
      "\<forall>\<rho> vo. (le_src i, \<rho>) \<in> states_of (diagram ?L) \<longrightarrow> sent (le_pattern i) \<rho> vo \<longrightarrow> pattern_field (inner_pattern (le_pattern i)) \<noteq> None \<longrightarrow> recv_vars_of (le_pattern i) = [] \<longrightarrow> fits chs (le_pattern i) vo"
      unfolding local_ok_def by simp_all
    show ?thesis unfolding sv[OF n]
      by (intro conjI allI impI; (rule si[OF o(1) n] o(2,3) | rule fits_more[OF _ C(1)], rule o(4)[rule_format, OF so]; assumption))
  qed
  have edges: "e_src i \<in> fst ` set sts' \<and> e_dst i \<in> fst ` set sts' \<and> pattern_scoped (state_vars sts' (e_src i)) (e_pattern i) \<and>
      scoped (recv_vars_of (e_pattern i)) (state_vars sts' (e_src i)) [] (e_guard i) \<and>
      scoped (recv_vars_of (e_pattern i)) (state_vars sts' (e_src i)) (state_vars sts' (e_dst i)) (e_post i) \<and>
      (\<forall>\<rho> vo. (e_src i, \<rho>) \<in> states_of (diagram L') \<longrightarrow> sent (e_pattern i) \<rho> vo \<longrightarrow> pattern_field (inner_pattern (e_pattern i)) \<noteq> None \<longrightarrow> recv_vars_of (e_pattern i) = [] \<longrightarrow> fits chs' (e_pattern i) vo)"
    if i: "i \<in> set (es @ es')" for i
  proof (cases "i \<in> set es")
    case True
    have n: "e_src i \<notin> ?X" "e_dst i \<notin> ?X" using O'(2) True by simp_all
    have "i \<in> set (l_edges ?L)" using True by simp
    with LO have o: "e_src i \<in> fst ` set sts" "e_dst i \<in> fst ` set sts" "pattern_scoped (state_vars sts (e_src i)) (e_pattern i)"
      "scoped (recv_vars_of (e_pattern i)) (state_vars sts (e_src i)) [] (e_guard i)" "scoped (recv_vars_of (e_pattern i)) (state_vars sts (e_src i)) (state_vars sts (e_dst i)) (e_post i)"
      "\<forall>\<rho> vo. (e_src i, \<rho>) \<in> states_of (diagram ?L) \<longrightarrow> sent (e_pattern i) \<rho> vo \<longrightarrow> pattern_field (inner_pattern (e_pattern i)) \<noteq> None \<longrightarrow> recv_vars_of (e_pattern i) = [] \<longrightarrow> fits chs (e_pattern i) vo"
      unfolding local_ok_def by simp_all
    show ?thesis unfolding sv[OF n(1)] sv[OF n(2)] 
      by (intro conjI allI impI; (rule si[OF o(1) n(1)] si[OF o(2) n(2)] o(3-5) | rule fits_more[OF _ C(1)], rule o(6)[rule_format, OF so]; assumption))
  next
    case False
    hence e: "i \<in> set es'" using i by simp
    note q = parent[OF e]
    from C(2)[OF e] obtain c x where c: "recv_of (e_pattern i) = Some (c, x)" by blast
    have "recv_names (e_guard i) \<subseteq> set (recv_vars_of (e_pattern i))" "recv_names (e_post i) \<subseteq> set (recv_vars_of (e_pattern i))" using R[OF e] unfolding reads_own_def by simp_all
    hence "scoped (recv_vars_of (e_pattern i)) (state_vars sts (e_src i)) [] (e_guard i)" "scoped (recv_vars_of (e_pattern i)) (state_vars sts (e_src i)) (state_vars sts (e_src i)) (e_post i)"
      unfolding scoped_vars using V(2,3)[OF e] by simp_all
    moreover have "pattern_scoped vs (e_pattern i)" for vs using rv[OF c] unfolding pattern_scoped_def by simp
    ultimately show ?thesis using q si rv[OF c] by (simp add: sv)
  qed
  show ?case unfolding local_ok_def using dist pats starts edges ends by (simp add: L')
qed

(* promote を1つもつ図 M の Promotion の定理（ist_promote）の仮定を、図から確かめられる条件にまとめる。
   局所の図 L は promote をもっていてもよい。結論は、M の局所の図を、L を平らにした図 L' に置き換えた図について述べる。
   言語グルーの型の意味には、状態 ID の型 Q の値が状態 ID の値にちょうど等しいこと（state_ids）と、
   要素の型の値が、L' のどの状態でも、状態変数の値の組とちょうど対応すること（items）だけを求める。 *)
theorem promote_all_applies:
  assumes ok: "promote_all M = Ok N" and one: "ir_promotes M = [(j, p)]" "ir_syncs M = []" "p_ir p = Some L"
    and L: "nested_ok L" "local_scoped L" "promote_all_local L = Ok L'"
    and ids: "distinct (map fst (ir_states M))" "p_parent p \<noteq> j" "(p_parent p, st0) \<in> set (ir_states M)" "distinct (map fst (l_states L'))"
    and vars0: "distinct (map fst (st_vars st0))" "(p_dict p, TyDict (p_id_type p) (TyTuple Q (p_item_type p))) \<in> set (st_vars st0)"
    and hand: "receives_declared M"
    and restrict: "\<And>f g. (f, g) \<in> set (p_constrains p) \<Longrightarrow> constrain_scoped [p_id_param p] (map fst (st_vars st0)) (f, g)"
    and state_ids: "denotes_type Q = range state_value"
    and items: "\<And>q. q \<in> fst ` set (l_states L') \<Longrightarrow> inst_vars L' q ` denotes_type (p_item_type p) = {\<rho>. (q, \<rho>) \<in> states_of (diagram L')}"
  shows "ist_promote denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post denotes is_true pair state_value member_value lookup
    (promote_with_local_ir p (Some L')) L' Q (p_item_type p) st0 (M\<lparr>ir_promotes := flat_inner (ir_promotes M)\<rparr>) N j"
proof (rule ist_promote.intro[OF local_ok_local[OF promote_all_local_local[OF L]] ist_promote_axioms.intro], goal_cases)
  case 5 show ?case by (rule promote_all_flat_inner[OF ok])
next
  case 6 show ?case by (simp add: one flat_inner_def L(3))
qed (use one ids vars0 hand restrict state_ids items promote_all_local_plain[OF L(3)] in \<open>auto simp: promote_with_local_ir_def receives_declared_def\<close>)

end

end
