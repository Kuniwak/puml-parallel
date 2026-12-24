(* 辺に付ける e_moves の正しさ：Promotion・並行合成・隠蔽・改名が作る図のどの辺についても、ガードを満たす事前の状態では、
   e_moves の場所のインスタンスが mv_src の局所の状態にあり、事後条件を満たす事後の状態では mv_dst の局所の状態にある（sound_instances）。

   持ち上げた辺のガードと事後条件は、動かすインスタンスの局所の状態を直接に定めるので、
   局所の図と親の図の型付けの仮定を要さない。入れ子の Promotion と sync も対象である。

   証明は、辺の性質 finds を、演算が辺を作る順（辺を持ち上げる、sync で組み合わせる、フレームを加える、名前の捕獲を避ける、並行合成する）に保つ。 *)
theory IR_Moves_Proofs imports IR_Promotion_Sync_Proofs begin

(* 式は事後の状態変数を読まない。 *)
definition unposted :: "ist \<Rightarrow> bool" where "unposted t \<longleftrightarrow> (\<forall>n c. (NPost, n, c) \<notin> set (names t))"

(* イベントパターンの式：リテラルか、送る式。 *)
fun pattern_exprs :: "event_pattern \<Rightarrow> ist list" where
  "pattern_exprs (event_pattern_t.Tau (Some q)) = pattern_exprs q"
| "pattern_exprs (Chan c l) = [l]"
| "pattern_exprs (Send c e) = [e]"
| "pattern_exprs _ = []"

lemma pattern_exprs_map: "pattern_exprs (map_pattern ex bd e) = map ex (pattern_exprs e)" by (induction ex bd e rule: map_pattern.induct) simp_all

(* 手で書いた局所の図：辺はインスタンスを動かさず、イベントパターンの式は事後の状態変数を読まない。入れ子の局所の図も同じである。 *)
inductive drawn :: "local_model \<Rightarrow> bool" where
  "\<forall>e \<in> set es. e_moves e = [] \<Longrightarrow> \<forall>ev \<in> set (local_patterns (Local sts chs ss es ts ps sy)). \<forall>t \<in> set (pattern_exprs ev). unposted t \<Longrightarrow>
   (\<And>i p L. (i, p) \<in> set ps \<Longrightarrow> p_model p = Some L \<Longrightarrow> drawn L) \<Longrightarrow> drawn (Local sts chs ss es ts ps sy)"

(* 状態変数の値 r は、場所 p の辞書を外側から順にもつ。dv は、辞書の値がキーごとにもつインスタンスである（Model_Of_IR_Spec の dict_view）。
   図の型付けから従う条件であり、辞書を状態変数にもつ状態と局所の状態で成り立つ。 *)
fun holds_dicts :: "('v \<Rightarrow> 'v \<Rightarrow> (state_id \<times> 'v env) option) \<Rightarrow> (var_name \<times> 'v) list \<Rightarrow> 'v env \<Rightarrow> bool" where
  "holds_dicts dv [] r \<longleftrightarrow> True"
| "holds_dicts dv ((d, k) # p) r \<longleftrightarrow> (\<exists>D. r d = Some D \<and> (p \<noteq> [] \<longrightarrow> (\<forall>q u. dv D k = Some (q, u) \<longrightarrow> holds_dicts dv p u)))"

context ist_builtin begin

section \<open>辺の性質\<close>

(* 状態変数の値 r の場所 p に、局所の状態 y のインスタンスがある（y が None のとき、インスタンスがない）。
   入れ子の場所では、外側のインスタンスの状態変数の中を見る。 *)
fun found :: "(var_name \<times> 'v) list \<Rightarrow> state_id option \<Rightarrow> 'v env \<Rightarrow> bool" where
  "found [] y r \<longleftrightarrow> False"
| "found ((d, k) # p) y r \<longleftrightarrow> (if p = []
     then (case y of None \<Rightarrow> lookup (the (r d)) k = None | Some q \<Rightarrow> \<exists>u. lookup (the (r d)) k = Some (pair (state_value q) u))
     else \<exists>q u. lookup (the (r d)) k = Some (pair (state_value q) u) \<and> found p y (\<lambda>n. Some (field u n)))"

(* 場所のキーの式を、その値に替えたもの。 *)
definition place :: "'v env \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> move \<Rightarrow> (var_name \<times> 'v) list" where
  "place m r s v = map (\<lambda>(d, \<kappa>). (d, denotes \<kappa> m r s)) (mv_path v)"

(* 事前の状態 r のインスタンスは vs の mv_src にあり、事後の状態 x があれば、そのインスタンスは mv_dst にある。
   キーの式の値は、事後の状態変数の値 s によらない。 *)
definition moved :: "move list \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env option \<Rightarrow> bool" where
  "moved vs m r x \<longleftrightarrow> (\<forall>v \<in> set vs. \<forall>s. found (place m r s v) (mv_src v) r \<and> (\<forall>r'. x = Some r' \<longrightarrow> found (place m r s v) (mv_dst v) r'))"

(* 辺がガードを満たすとき、インスタンスは e_moves のいうとおりの場所にあり、事後条件を満たす事後の状態 x では、いうとおりの場所に移っている。
   入れ子の Promotion で内側の辺のガードを読むとき、事後の状態変数の値 s は定まらないので、どの s でも成り立つとする。 *)
definition finds :: "edge \<Rightarrow> bool" where
  "finds e \<longleftrightarrow> (\<forall>m r s x. is_true (denotes (e_guard e) m r s) \<longrightarrow> (\<forall>r'. x = Some r' \<longrightarrow> is_true (denotes (e_post e) m r r')) \<longrightarrow> moved (e_moves e) m r x)"

section \<open>事後の状態変数を読まない式\<close>

(* 式の値は、事後の状態変数の値によらない。 *)
definition steady :: "ist \<Rightarrow> bool" where "steady t \<longleftrightarrow> (\<forall>m r s s'. denotes t m r s = denotes t m r s')"

lemma steadyD: "steady t \<Longrightarrow> denotes t m r s = denotes_value t m r" unfolding steady_def by blast

lemma unposted_steady: "unposted t \<Longrightarrow> steady t"
  unfolding steady_def unposted_def by (intro allI value_frame) auto

lemma steady_recv: "steady (RecvVar n)" by (rule unposted_steady) (simp add: unposted_def)

lemma steady_map:
  assumes t: "unposted t" and f: "\<And>n. steady (f (RecvVar n))" "\<And>n. steady (f (PreVar n))"
  shows "steady (map_ident f t)"
  unfolding steady_def
proof (intro allI)
  fix m r s s'
  have "denotes (map_ident f t) m r z = denotes t (\<lambda>n. Some (denotes_value (f (RecvVar n)) m r)) (\<lambda>n. Some (denotes_value (f (PreVar n)) m r)) Map.empty" for z
    by (rule replace) (use t in \<open>auto simp: unposted_def steadyD[OF f(1), of _ _ _ z] steadyD[OF f(2), of _ _ _ z]\<close>)
  thus "denotes (map_ident f t) m r s = denotes (map_ident f t) m r s'" by simp
qed

(* 受信変数に \<sigma> の式の値を与えた、受信変数の値。 *)
definition given :: "(string \<times> ist) list \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env" where
  "given \<sigma> m r = (\<lambda>n. case map_of \<sigma> n of Some t \<Rightarrow> Some (denotes_value t m r) | None \<Rightarrow> m n)"

lemma given_value: "\<forall>(y, t) \<in> set \<sigma>. steady t \<Longrightarrow> denotes (substs \<sigma> e) m r s = denotes e (given \<sigma> m r) r s"
  unfolding given_def by (rule value_substs) (auto dest: steadyD)

lemma steady_substs: "\<forall>(y, t) \<in> set \<sigma>. steady t \<Longrightarrow> steady e \<Longrightarrow> steady (substs \<sigma> e)"
  unfolding steady_def[of "substs \<sigma> e"] by (simp only: given_value) (metis steadyD)

lemma steady_then: "\<forall>(y, t) \<in> set \<sigma>. steady t \<Longrightarrow> \<forall>(y, t) \<in> set \<tau>. steady t \<Longrightarrow> \<forall>(y, t) \<in> set (then_substs \<sigma> \<tau>). steady t"
  unfolding then_substs_def by (auto intro: steady_substs)

(* 受信変数を置き換えた移動の場所は、受信変数の値を替えたときの、もとの場所である。 *)
lemma moved_substs: "\<forall>(y, t) \<in> set \<sigma>. steady t \<Longrightarrow> moved (map_moves (substs \<sigma>) vs) m r x \<longleftrightarrow> moved vs (given \<sigma> m r) r x"
  unfolding moved_def map_moves_def place_def by (simp add: comp_def split_def given_value)

section \<open>持ち上げた辺\<close>

(* インスタンスの式の値は、キーのインスタンスの状態変数の値のもとでの、局所の図の式の値である。 *)
lemma local_value:
  assumes \<kappa>: "\<And>s. denotes \<kappa> m r s = k" and \<sigma>: "\<forall>(y, t) \<in> set \<sigma>. steady t \<and> localize d \<kappa> t = t"
    and pre: "lookup (the (r d)) k = Some (pair a u)"
  shows "denotes (localize d \<kappa> (substs \<sigma> e)) m r s = denotes e (given \<sigma> m r) (\<lambda>n. Some (field u n)) (\<lambda>n. Some (denotes (Member (Snd (Subscript (PostVar d) \<kappa>)) n) m r s))"
  unfolding localize_def substs_def map_ident_comp
proof (rule replace, goal_cases)
  case (1 n c) show ?case
  proof (cases "map_of \<sigma> n")
    case (Some t)
    hence t: "steady t" "localize d \<kappa> t = t" using \<sigma> by (auto dest: map_of_SomeD)
    show ?thesis unfolding given_def Some ist.case option.case t(2)[unfolded localize_def] option.sel by (rule steadyD[OF t(1)])
  qed (simp add: given_def recv_var)
next
  case (2 n c)
  have "denotes (Member (Snd (Subscript (PreVar d) \<kappa>)) n) m r s = field u n" by (rule member_value) (simp add: pre_var \<kappa> pre)
  thus ?case by simp
qed simp

lemma local_post_value:
  assumes \<kappa>: "\<And>s. denotes \<kappa> m r s = k" and \<sigma>: "\<forall>(y, t) \<in> set \<sigma>. steady t \<and> localize d \<kappa> t = t"
    and pre: "lookup (the (r d)) k = Some (pair a u)" and post: "lookup (the (r' d)) k = Some (pair a' u')"
  shows "denotes (localize d \<kappa> (substs \<sigma> e)) m r r' = denotes e (given \<sigma> m r) (\<lambda>n. Some (field u n)) (\<lambda>n. Some (field u' n))"
proof -
  have "denotes (Member (Snd (Subscript (PostVar d) \<kappa>)) n) m r r' = field u' n" for n by (rule member_value) (simp add: post_var \<kappa> post)
  thus ?thesis unfolding local_value[OF assms(1-3)] by simp
qed

(* 局所の図の辺は finds を満たす。 *)
definition good :: "local_model \<Rightarrow> bool" where
  "good L \<longleftrightarrow> (\<forall>e \<in> set (l_edges L). finds e) \<and> (\<forall>ev \<in> set (local_patterns L). \<forall>t \<in> set (pattern_exprs ev). unposted t)"

theorem lifted_moves:
  assumes L: "good L" and g: "g \<in> set (lift_local j p cons L)"
    and \<kappa>: "steady \<kappa>" and \<sigma>: "\<forall>(y, t) \<in> set \<sigma>. steady t \<and> localize (p_dict p) \<kappa> t = t"
    and gd: "is_true (denotes (e_guard (g_at g ks \<kappa> \<sigma> gs)) m r s)" and po: "\<And>r'. x = Some r' \<Longrightarrow> is_true (denotes (e_post (g_at g ks \<kappa> \<sigma> gs)) m r r')"
  shows "moved (e_moves (g_at g ks \<kappa> \<sigma> gs)) m r x"
proof -
  let ?d = "p_dict p"
  obtain k where k: "\<And>z. denotes \<kappa> m r z = k" using steadyD[OF \<kappa>] by blast
  from g consider (start) i where "i \<in> set (l_starts L)" "g = lift_one j p cons (ls_name i) (ls_pattern i) (ls_guard i)
        (\<lambda>k. Absent (PreVar ?d) k) (\<lambda>k \<sigma>. put_inst ?d k (ls_dst i) (substs \<sigma> (ls_post i))) False [\<lparr>mv_path = [], mv_src = None, mv_dst = Some (ls_dst i)\<rparr>]"
    | (edge) i where "i \<in> set (l_edges L)" "g = lift_one j p cons (e_name i) (e_pattern i) (e_guard i)
        (\<lambda>k. AtLocal (PreVar ?d) k (e_src i)) (\<lambda>k \<sigma>. put_inst ?d k (e_dst i) (substs \<sigma> (e_post i)))
        (e_src i = e_dst i \<and> e_writes i = []) (\<lparr>mv_path = [], mv_src = Some (e_src i), mv_dst = Some (e_dst i)\<rparr> # e_moves i)"
    | (final) i where "i \<in> set (l_ends L)" "g = lift_one j p cons (le_name i) (le_pattern i) (le_guard i)
        (\<lambda>k. AtLocal (PreVar ?d) k (le_src i)) (\<lambda>k \<sigma>. remove_inst ?d k) False [\<lparr>mv_path = [], mv_src = Some (le_src i), mv_dst = None\<rparr>]"
    unfolding lift_local_def Let_def by auto
  thus ?thesis
  proof cases
    case start
    from gd po[unfolded start(2)] show ?thesis unfolding start(2)
      by (auto simp: lift_one_def Let_def conj_def conj absent putvars put_inst_def pre_var post_var k moved_def map_moves_def place_def)
  next
    case final
    from gd po[unfolded final(2)] show ?thesis unfolding final(2)
      by (auto simp: lift_one_def Let_def conj_def conj at_local removevars remove_inst_def pre_var post_var k moved_def map_moves_def place_def)
  next
    case edge
    let ?P = "localize ?d \<kappa> (substs \<sigma> (e_post i))"
    from gd have a: "\<exists>u. lookup (the (r ?d)) k = Some (pair (state_value (e_src i)) u)" "is_true (denotes (localize ?d \<kappa> (substs \<sigma> (e_guard i))) m r s)"
      unfolding edge(2) by (simp_all add: lift_one_def Let_def conj_def conj at_local pre_var k)
    have b: "\<exists>u. lookup (the (r' ?d)) k = Some (pair (state_value (e_dst i)) u)" "is_true (denotes ?P m r r')" if "x = Some r'" for r'
      using po[OF that] unfolding edge(2) by (simp_all add: lift_one_def Let_def put_inst_def putvars post_var k)
    from a(1) obtain u where u: "lookup (the (r ?d)) k = Some (pair (state_value (e_src i)) u)" by blast
    define u' where "u' = (\<lambda>r'. SOME u. lookup (the (r' ?d)) k = Some (pair (state_value (e_dst i)) u))"
    have u': "lookup (the (r' ?d)) k = Some (pair (state_value (e_dst i)) (u' r'))" if "x = Some r'" for r'
      unfolding u'_def by (rule someI_ex[OF b(1)[OF that]])
    let ?m = "given \<sigma> m r" and ?r = "\<lambda>n. Some (field u n)" and ?x = "map_option (\<lambda>r' n. Some (field (u' r') n)) x"
    have "finds i" using L edge(1) unfolding good_def by blast
    note a' = a(2)[unfolded local_value[where d = ?d and \<kappa> = \<kappa> and m = m and r = r and k = k, OF k \<sigma> u]]
    have b': "is_true (denotes (e_post i) ?m ?r (\<lambda>n. Some (field (u' r') n)))" if "x = Some r'" for r'
      using b(2)[OF that] unfolding local_post_value[where d = ?d and \<kappa> = \<kappa> and m = m and r = r and r' = r' and k = k, OF k \<sigma> u u'[OF that]] .
    have in': "moved (e_moves i) ?m ?r ?x"
      by (rule \<open>finds i\<close>[unfolded finds_def, rule_format, OF a']) (use b' in auto)
    have "found (place m r z (v\<lparr>mv_path := (?d, \<kappa>) # map (\<lambda>(d, k). (d, localize ?d \<kappa> (substs \<sigma> k))) (mv_path v)\<rparr>)) (mv_src v) r \<and>
          (\<forall>r'. x = Some r' \<longrightarrow> found (place m r z (v\<lparr>mv_path := (?d, \<kappa>) # map (\<lambda>(d, k). (d, localize ?d \<kappa> (substs \<sigma> k))) (mv_path v)\<rparr>)) (mv_dst v) r')"
      if v: "v \<in> set (e_moves i)" for v z
    proof -
      let ?z = "\<lambda>n. Some (denotes (Member (Snd (Subscript (PostVar ?d) \<kappa>)) n) m r z)"
      have f: "found (place ?m ?r ?z v) (mv_src v) ?r" "\<And>r'. x = Some r' \<Longrightarrow> found (place ?m ?r ?z v) (mv_dst v) (\<lambda>n. Some (field (u' r') n))"
        using in' v unfolding moved_def by auto
      have ne: "mv_path v \<noteq> []" using f(1) unfolding place_def by auto
      have pl: "place m r z (v\<lparr>mv_path := (?d, \<kappa>) # map (\<lambda>(d, k). (d, localize ?d \<kappa> (substs \<sigma> k))) (mv_path v)\<rparr>) = (?d, k) # place ?m ?r ?z v"
        unfolding place_def by (simp add: k comp_def split_def local_value[where d = ?d and \<kappa> = \<kappa> and m = m and r = r and k = k, OF k \<sigma> u])
      have ne': "place ?m ?r ?z v \<noteq> []" using ne unfolding place_def by simp
      show ?thesis unfolding pl using ne' f u u' by auto
    qed
    moreover have "found (place m r z \<lparr>mv_path = [(?d, \<kappa>)], mv_src = Some (e_src i), mv_dst = Some (e_dst i)\<rparr>) (Some (e_src i)) r \<and>
          (\<forall>r'. x = Some r' \<longrightarrow> found (place m r z \<lparr>mv_path = [(?d, \<kappa>)], mv_src = Some (e_src i), mv_dst = Some (e_dst i)\<rparr>) (Some (e_dst i)) r')" for z
      unfolding place_def using u u' by (auto simp: k)
    ultimately show ?thesis unfolding edge(2) moved_def by (auto simp: lift_one_def Let_def map_moves_def)
  qed
qed

lemma snds_unposted: "unposted w \<Longrightarrow> unposted (snds i w)" by (induction i arbitrary: w) (simp_all add: unposted_def)
lemma snds_local: "localize d k w = w \<Longrightarrow> localize d k (snds i w) = snds i w" by (induction i arbitrary: w) (simp_all add: localize_def)
lemma key_unposted: "unposted w \<Longrightarrow> unposted (lift_key w e)" by (simp add: unposted_def lift_key_def)
lemma lift_value_steady: "lift_value loc w e = (\<sigma>, gs) \<Longrightarrow> unposted w \<Longrightarrow> (y, t) \<in> set \<sigma> \<Longrightarrow> steady t \<and> (localize d k w = w \<longrightarrow> localize d k t = t)"
  by (induction loc w e rule: lift_value.induct) (auto simp: localize_def intro!: unposted_steady, simp_all add: unposted_def)

lemma lift_dict: "g \<in> set (lift_local j p cons L) \<Longrightarrow> g_dict g = p_dict p" by (auto simp: lift_local_def lift_one_def Let_def)

theorem plain_finds:
  assumes "good L" "g \<in> set (lift_local j p cons L)" shows "finds (lift_plain g)"
proof -
  let ?w = "RecvVar (g_key g)" let ?\<kappa> = "lift_key ?w (g_local g)"
  obtain \<sigma> gs where v: "lift_value (localize (g_dict g) ?\<kappa>) ?w (g_local g) = (\<sigma>, gs)" by (rule prod.exhaust)
  have w: "unposted ?w" "localize d k ?w = ?w" for d k by (simp_all add: unposted_def localize_def)
  have \<sigma>: "\<forall>(y, t) \<in> set \<sigma>. steady t \<and> localize (p_dict p) ?\<kappa> t = t" using lift_value_steady[OF v w(1)] w(2) by blast
  note l = lifted_moves[OF assms unposted_steady[OF key_unposted[OF w(1)]] \<sigma>]
  show ?thesis unfolding finds_def lift_plain_def Let_def v prod.case by (auto intro: l)
qed

section \<open>sync で組み合わせた辺\<close>

lemma unify_steady:
  "unify p p' = Some (u, gs, \<sigma>, \<tau>) \<Longrightarrow> \<forall>t \<in> set (pattern_exprs p @ pattern_exprs p'). steady t \<Longrightarrow>
     (\<forall>t \<in> set (pattern_exprs u). steady t) \<and> (\<forall>(y, t) \<in> set \<sigma>. steady t) \<and> (\<forall>(y, t) \<in> set \<tau>. steady t)"
  by (cases "(p, p')" rule: unify.cases) (auto split: if_splits simp: steady_recv)

lemma unify_all_steady:
  "unify_all ps = Some (u, gs, \<sigma>s) \<Longrightarrow> \<forall>p \<in> set ps. \<forall>t \<in> set (pattern_exprs p). steady t \<Longrightarrow>
     (\<forall>t \<in> set (pattern_exprs u). steady t) \<and> (\<forall>\<sigma> \<in> set \<sigma>s. \<forall>(y, t) \<in> set \<sigma>. steady t)"
proof (induction ps arbitrary: u gs \<sigma>s rule: unify_all.induct)
  case (3 e e' es)
  from 3(2) obtain u0 gs0 \<sigma>s0 gsa \<sigma>a \<sigma>b where a: "unify_all (e' # es) = Some (u0, gs0, \<sigma>s0)" and b: "unify e u0 = Some (u, gsa, \<sigma>a, \<sigma>b)"
    and s: "\<sigma>s = \<sigma>a # map (\<lambda>\<sigma>. then_substs \<sigma> \<sigma>b) \<sigma>s0" by (auto split: option.splits)
  have r: "\<forall>p \<in> set (e' # es). \<forall>t \<in> set (pattern_exprs p). steady t" "\<forall>t \<in> set (pattern_exprs e). steady t" using 3(3) by simp_all
  note i = 3(1)[OF a r(1)]
  have "\<forall>t \<in> set (pattern_exprs e @ pattern_exprs u0). steady t" unfolding set_append ball_Un using r(2) i by (rule conjI[OF _ conjunct1])
  note j = unify_steady[OF b this]
  have k: "\<forall>(y, t) \<in> set (then_substs \<sigma> \<sigma>b). steady t" if "\<sigma> \<in> set \<sigma>s0" for \<sigma>
    by (rule steady_then[OF bspec[OF conjunct2[OF i] that] conjunct2[OF conjunct2[OF j]]])
  have "\<forall>\<sigma> \<in> set \<sigma>s. \<forall>(y, t) \<in> set \<sigma>. steady t" unfolding s list.set set_map
    by (intro ballI, elim insertE imageE) (use conjunct1[OF conjunct2[OF j]] in blast, use k in blast)
  thus ?case using conjunct1[OF j] by (rule conjI[rotated])
qed auto

theorem combined_finds:
  assumes gs: "\<And>g. g \<in> set gs \<Longrightarrow> \<exists>j p cons L. good L \<and> g \<in> set (lift_local j p cons L)"
    and c: "combine (c, ds) gs = Some (ds', e)"
  shows "finds e"
proof -
  let ?I = "[0..<length gs]"
  let ?w = "RecvVar (g_key (hd gs))"
  have w: "unposted ?w" "localize d k ?w = ?w" for d k by (simp_all add: unposted_def localize_def)
  have \<kappa>: "steady (key_at gs i)" for i unfolding key_at_def Let_def
    by (rule unposted_steady) (simp add: key_unposted snds_unposted[OF w(1)], simp add: snds_unposted[OF w(1)] unposted_def[of "Fst _"] snds_unposted[OF w(1), unfolded unposted_def])
  from c[unfolded combine_eq Let_def] obtain u extra \<sigma>s where U: "unify_all (map (pattern_at gs) ?I) = Some (u, extra, \<sigma>s)" by (cases "unify_all (map (pattern_at gs) ?I)") auto
  obtain \<tau> lgs where T: "lift_value id (snds (length gs - 1) ?w) u = (\<tau>, lgs)" by (rule prod.exhaust)
  have \<tau>: "\<forall>(y, t) \<in> set \<tau>. steady t" using lift_value_steady[OF T snds_unposted[OF w(1)]] by blast
  have gl: "g_local g \<in> set (local_patterns L)" if "g \<in> set (lift_local j p cons L)" for g j p cons L
    using that unfolding lift_local_def local_patterns_def lift_one_def Let_def by auto
  have "steady t" if i: "i < length gs" and t: "t \<in> set (pattern_exprs (pattern_at gs i))" for i t
  proof -
    from gs[OF nth_mem[OF i]] obtain j p cons L where L: "good L" "gs ! i \<in> set (lift_local j p cons L)" by blast
    from t obtain t0 where t0: "t0 \<in> set (pattern_exprs (g_local (gs ! i)))" "t = localize (g_dict (gs ! i)) (key_at gs i) (rename_recv_vars (suffix_at gs i) t0)"
      unfolding pattern_at_def localize_pattern_def rename_recv_vars_pattern_def pattern_exprs_map by auto
    have p: "unposted t0" using L(1) gl[OF L(2)] t0(1) unfolding good_def by blast
    have "steady (Member (Snd (Subscript (PreVar d) (key_at gs i))) n)" for d n
      unfolding key_at_def Let_def by (rule unposted_steady) (use snds_unposted[OF w(1)] key_unposted[OF snds_unposted[OF w(1)]] in \<open>simp add: unposted_def\<close>)
    thus ?thesis unfolding t0(2) localize_def rename_recv_vars_def map_ident_comp by (intro steady_map[OF p]) (simp_all add: steady_recv)
  qed
  hence "\<forall>\<sigma> \<in> set \<sigma>s. \<forall>(y, t) \<in> set \<sigma>. steady t" using unify_all_steady[OF U] by auto
  hence \<rho>: "\<forall>(y, t) \<in> set (then_substs \<sigma> \<tau>). steady t" if "\<sigma> \<in> set \<sigma>s" for \<sigma> using steady_then \<tau> that by blast
  let ?z = "zip \<sigma>s (map (edge_at gs) ?I)"
  have e: "e_guard e = Conj ([substs (then_substs \<sigma> \<tau>) (e_guard e). (\<sigma>, e) \<leftarrow> ?z] @ extra @ lgs)"
    "e_post e = Conjoin [substs (then_substs \<sigma> \<tau>) (e_post e). (\<sigma>, e) \<leftarrow> ?z]"
    "e_moves e = concat (map (\<lambda>(\<sigma>, e). map_moves (substs (then_substs \<sigma> \<tau>)) (e_moves e)) ?z)"
    using c[unfolded combine_eq Let_def U T option.case prod.case option.inject prod.inject, THEN conjunct2, symmetric] by simp_all
  show ?thesis unfolding finds_def
  proof (intro allI impI)
    fix m r s x assume G: "is_true (denotes (e_guard e) m r s)" and P: "\<forall>r'. x = Some r' \<longrightarrow> is_true (denotes (e_post e) m r r')"
    have "moved (map_moves (substs (then_substs \<sigma> \<tau>)) (e_moves a)) m r x" if z: "(\<sigma>, a) \<in> set ?z" for \<sigma> a
    proof -
      from z obtain i where i: "i < length gs" "a = edge_at gs i" and s: "\<sigma> \<in> set \<sigma>s" by (auto simp: set_zip)
      from gs[OF nth_mem[OF i(1)]] obtain j p cons L where L: "good L" "gs ! i \<in> set (lift_local j p cons L)" by blast
      have h1: "is_true (denotes (substs (then_substs \<sigma> \<tau>) (e_guard a)) m r s)" using G z unfolding e(1) conj by force
      have h2: "is_true (denotes (substs (then_substs \<sigma> \<tau>) (e_post a)) m r r')" if "x = Some r'" for r'
        using P that z unfolding e(2) conjoin by force
      note h = h1[unfolded given_value[OF \<rho>[OF s]] i(2) edge_at_def] h2[unfolded given_value[OF \<rho>[OF s]] i(2) edge_at_def]
      have "\<forall>(y, t) \<in> set (recv_at gs i). steady t \<and> localize (p_dict p) (key_at gs i) t = t"
        unfolding recv_at_def by (auto simp: localize_def steady_recv)
      from lifted_moves[OF L \<kappa> this h] show ?thesis unfolding moved_substs[OF \<rho>[OF s]] i(2) edge_at_def .
    qed
    thus "moved (e_moves e) m r x" unfolding e(3) moved_def by fastforce
  qed
qed

section \<open>promote の結果\<close>

(* promote が作る辺のイベントパターンは、大局の値を受信するか、フィールドをもたないので、式をもたない。 *)
lemma pattern_exprs_lift: "pattern_exprs (lift_pattern d k e) = []"
  by (induction d k e rule: lift_pattern.induct) (auto split: option.split)

lemma finish_finds: "finds e \<Longrightarrow> finds (finish sts (ds, e))"
  unfolding finds_def finish_def Let_def by (auto simp: conjoin split: ist.splits)

lemma avoid_finds:
  assumes "finds e" shows "finds (avoid_capture sts e)"
proof (cases "avoid_capture sts e = e")
  case False
  then obtain x xs where x: "recv_vars_of (e_pattern e) = x # xs" unfolding avoid_capture_def by (cases "recv_vars_of (e_pattern e)") auto
  define y where "y = fresh (builtin_names @ map (\<lambda>(k, n, c). n) (edge_names e) @ edge_vars sts e) x"
  let ?\<sigma> = "[(x, RecvVar y)]"
  have a: "avoid_capture sts e = e\<lparr>e_pattern := map_pattern (substs ?\<sigma>) (\<lambda>_. y) (e_pattern e), e_guard := substs ?\<sigma> (e_guard e), e_post := substs ?\<sigma> (e_post e), e_moves := map_moves (substs ?\<sigma>) (e_moves e)\<rparr>"
    using False x unfolding avoid_capture_def y_def by (simp add: Let_def split: if_splits)
  have s: "\<forall>(z, t) \<in> set ?\<sigma>. steady t" by (simp add: steady_recv)
  show ?thesis using assms unfolding a finds_def by (simp add: given_value[OF s] moved_substs[OF s])
qed (use assms in simp)

lemma avoid_pattern_exprs: "pattern_exprs (e_pattern e) = [] \<Longrightarrow> pattern_exprs (e_pattern (avoid_capture sts e)) = []"
  unfolding avoid_capture_def Let_def by (auto simp: pattern_exprs_map split: list.split)

theorem core_finds:
  assumes ps: "\<And>i p L. (i, p) \<in> set ps \<Longrightarrow> p_model p = Some L \<Longrightarrow> good L"
    and ok: "promote_core sts chs pl ps syncs = Ok (sts', chs', es)" and e: "e \<in> set es"
  shows "finds e \<and> pattern_exprs (e_pattern e) = []"
proof -
  have dm: "good L" if "dict_model ps d = Some L" for d L
  proof -
    from that have "concat [(case p_model p of Some L \<Rightarrow> [L] | None \<Rightarrow> []). (i, p) \<leftarrow> ps, p_dict p = d] = [L]"
      unfolding dict_model_def by (auto split: list.splits)
    hence "L \<in> set (concat [(case p_model p of Some L \<Rightarrow> [L] | None \<Rightarrow> []). (i, p) \<leftarrow> ps, p_dict p = d])" by simp
    thus ?thesis using ps by (auto split: if_splits option.splits)
  qed
  let ?synced = "\<lambda>d c. \<exists>(c', ds) \<in> set syncs. c' = c \<and> d \<in> set ds"
  define gens where "gens = map (\<lambda>d. (d, concat [lift_local i p (dict_constrains ps d) L. (i, p) \<leftarrow> ps, p_dict p = d,
      L \<leftarrow> (case dict_model ps d of Some L \<Rightarrow> [L] | None \<Rightarrow> [])])) (remdups (map (p_dict \<circ> snd) ps))"
  have gen: "\<exists>j p cons L. good L \<and> g \<in> set (lift_local j p cons L)" if "(d, gs) \<in> set gens" "g \<in> set gs" for d gs g
    using that dm unfolding gens_def by (fastforce split: if_splits option.splits)
  let ?plain = "[([g_dict g], lift_plain g). (d, gs) \<leftarrow> gens, g \<leftarrow> gs, case pattern_name (g_local g) of Some c \<Rightarrow> \<not> ?synced d c | None \<Rightarrow> True]"
  have es: "es = map (avoid_capture sts) (map (finish sts) (?plain @ concat (map (apply_sync gens) syncs)))"
    using ok unfolding promote_core_def Let_def gens_def[symmetric] by (simp split: if_split_asm option.splits)
  let ?fine = "\<lambda>e. finds e \<and> pattern_exprs (e_pattern e) = []"
  have "pattern_exprs (e_pattern (lift_plain g)) = []" for g unfolding lift_plain_def Let_def by (simp add: pattern_exprs_lift split: prod.split)
  hence "?fine (snd x)" if "x \<in> set ?plain" for x
    using that gen plain_finds by (fastforce split: if_splits)
  moreover have "?fine (snd x)" if s: "s \<in> set syncs" and x: "x \<in> set (apply_sync gens s)" for s x
  proof -
    obtain c ds where cd: "s = (c, ds)" by (cases s)
    let ?per = "[filter (\<lambda>g. pattern_name (g_local g) = Some c) (case map_of gens d of Some gs \<Rightarrow> gs | None \<Rightarrow> []). d \<leftarrow> ds]"
    from x obtain gs where gs: "gs \<in> set (choices ?per)" "combine (c, ds) gs = Some x"
      unfolding apply_sync_def cd prod.case Let_def by (auto split: if_splits option.splits)
    have "\<exists>j p cons L. good L \<and> g \<in> set (lift_local j p cons L)" if "g \<in> set gs" for g
    proof -
      from that obtain i where i: "i < length gs" "g = gs ! i" by (metis in_set_conv_nth)
      with gs(1) have "g \<in> set (?per ! i)" "i < length ds" unfolding choices_all2 list_all2_conv_all_nth by auto
      then obtain gs' where "map_of gens (ds ! i) = Some gs'" "g \<in> set gs'" by (cases "map_of gens (ds ! i)") auto
      thus ?thesis using gen by (blast dest: map_of_SomeD)
    qed
    moreover have "e_pattern (snd x) = Recv c (g_key (hd gs))"
      using gs(2) unfolding combine_eq Let_def by (auto split: option.splits prod.splits)
    ultimately show ?thesis using combined_finds[of gs c ds "fst x" "snd x"] gs(2) by simp
  qed
  ultimately have "?fine (snd x)" if "x \<in> set (?plain @ concat (map (apply_sync gens) syncs))" for x using that by (simp only: set_append set_concat set_map Un_iff UN_iff) blast
  hence "?fine (avoid_capture sts (finish sts x))" if "x \<in> set (?plain @ concat (map (apply_sync gens) syncs))" for x
    using avoid_finds[OF finish_finds[of "snd x" sts "fst x"]] avoid_pattern_exprs[of "finish sts x" sts] that by (simp add: finish_def Let_def split_def)
  with e show ?thesis unfolding es set_map image_image by blast
qed

lemma still_finds: "e_moves e = [] \<Longrightarrow> finds e" by (simp add: finds_def moved_def)

(* 内側から持ち上げた後の、promote_core に渡す promote の局所の図は、もとの局所の図を flatten したものである。 *)
lemma inner_model:
  assumes "(i, q) \<in> set (map (\<lambda>(i, p, r). (i, with_model p (case r of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None))) (map (\<lambda>(i, p). (i, p, map_option flatten (p_model p))) ps))"
    and "p_model q = Some L'"
  obtains p L where "(i, p) \<in> set ps" "p_model p = Some L" "flatten L = Ok L'"
proof -
  from assms(1) obtain p where p: "(i, p) \<in> set ps" "q = with_model p (case map_option flatten (p_model p) of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None)" by auto
  from assms(2) show thesis unfolding p(2) with_model_def by (auto split: option.splits result.splits intro: that[OF p(1)])
qed

lemma flatten_good: "drawn L \<Longrightarrow> flatten L = Ok L' \<Longrightarrow> good L'"
proof (induction arbitrary: L' rule: drawn.induct)
  case (1 es sts chs ss ts ps sy)
  let ?ps = "map (\<lambda>(i, p, r). (i, with_model p (case r of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None))) (map (\<lambda>(i, p). (i, p, map_option flatten (p_model p))) ps)"
  from 1(5) obtain pl sts' chs' es' where core: "promote_core sts chs pl ?ps sy = Ok (sts', chs', es')" and L': "L' = Local sts' chs' ss (es @ es') ts [] []"
    unfolding flatten.simps Let_def by (auto split: list.splits result.splits)
  have "good L''" if "(i, q) \<in> set ?ps" "p_model q = Some L''" for i q L'' using inner_model[OF that] 1(4) by metis
  note f = core_finds[OF this core]
  show ?case unfolding good_def L' using 1(1,2) f still_finds by (auto simp: local_patterns_def)
qed

(* 手で書いた図に promote を適用した図の辺は、どれも、e_moves のとおりにインスタンスを動かす。 *)
theorem promote_finds:
  assumes M: "\<forall>e \<in> set (m_edges M). e_moves e = []" and ps: "\<And>i p L. (i, p) \<in> set (m_promotes M) \<Longrightarrow> p_model p = Some L \<Longrightarrow> drawn L"
    and ok: "promote M = Ok N" and e: "e \<in> set (m_edges N)"
  shows "finds e"
proof -
  let ?ps = "map (\<lambda>(i, p, r). (i, with_model p (case r of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None))) (map (\<lambda>(i, p). (i, p, map_option flatten (p_model p))) (m_promotes M))"
  from ok obtain sts chs es where core: "promote_core (m_states M) (m_channels M) (event_names M) ?ps (m_syncs M) = Ok (sts, chs, es)" and N: "m_edges N = m_edges M @ es"
    unfolding promote_def Let_def by (auto split: list.splits result.splits)
  have "good L'" if "(i, q) \<in> set ?ps" "p_model q = Some L'" for i q L' using inner_model[OF that] ps flatten_good by metis
  thus ?thesis using core_finds[OF _ core] e M still_finds unfolding N by auto
qed

section \<open>並行合成・隠蔽・改名\<close>

(* 並行合成は、一方の図のイベントパターンの式を、他方の図の辺が動かすインスタンスのキーの式に代入しうる。
   図の辺は finds を満たし、イベントパターンの式の値は、事後の状態変数の値によらない。 *)
definition sound :: "model \<Rightarrow> bool" where
  "sound M \<longleftrightarrow> (\<forall>e \<in> set (m_edges M). finds e \<and> (\<forall>t \<in> set (pattern_exprs (e_pattern e)). steady t))"

lemma drawn_sound:
  assumes "\<forall>e \<in> set (m_edges M). e_moves e = [] \<and> (\<forall>t \<in> set (pattern_exprs (e_pattern e)). unposted t)" shows "sound M"
  using assms still_finds unposted_steady unfolding sound_def by blast

theorem promote_sound_moves:
  assumes M: "\<forall>e \<in> set (m_edges M). e_moves e = [] \<and> (\<forall>t \<in> set (pattern_exprs (e_pattern e)). unposted t)"
    and ps: "\<And>i p L. (i, p) \<in> set (m_promotes M) \<Longrightarrow> p_model p = Some L \<Longrightarrow> drawn L" and ok: "promote M = Ok N"
  shows "sound N"
proof -
  let ?ps = "map (\<lambda>(i, p, r). (i, with_model p (case r of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None))) (map (\<lambda>(i, p). (i, p, map_option flatten (p_model p))) (m_promotes M))"
  from ok obtain sts chs es where core: "promote_core (m_states M) (m_channels M) (event_names M) ?ps (m_syncs M) = Ok (sts, chs, es)" and N: "m_edges N = m_edges M @ es"
    unfolding promote_def Let_def by (auto split: list.splits result.splits)
  have "good L'" if "(i, q) \<in> set ?ps" "p_model q = Some L'" for i q L' using inner_model[OF that] ps flatten_good by metis
  note f = core_finds[OF this core]
  have "sound M" by (rule drawn_sound[OF M])
  thus ?thesis unfolding sound_def N using f by auto
qed

(* 接尾辞を付けた式の値は、接尾辞を除いた名前の値のもとでの、もとの式の値である。 *)
definition strip :: "string \<Rightarrow> 'v env \<Rightarrow> 'v env" where "strip x m = (\<lambda>n. m (n @ x))"

lemma strip_value: "denotes (rename x e) m r s = denotes e (strip x m) (strip x r) (strip x s)"
  unfolding strip_def by (rule value_suffix) simp_all

lemma steady_rename: "steady t \<Longrightarrow> steady (rename x t)" unfolding steady_def strip_value by blast

lemma side_value: "is_true (denotes (side x vs p) m r s) \<longleftrightarrow> is_true (denotes p (strip x m) (strip x r) (strip x s))"
  unfolding side_def renamevars strip_value ..

lemma moved_rename: "moved vs (strip x m) (strip x r) (map_option (strip x) y) \<Longrightarrow> moved (rename_moves x vs) m r y"
proof -
  have f: "found ((d @ x, k) # p) q r = found ((d, k) # p) q (strip x r)" for d k p q r by (simp add: strip_def)
  have "found (place m r z (v\<lparr>mv_path := (case mv_path v of [] \<Rightarrow> [] | (d, k) # ps \<Rightarrow> (d @ x, k) # ps)\<rparr>)) q r' = found (place (strip x m) (strip x r) (strip x z) w) q (strip x r')"
    if v: "v = w\<lparr>mv_path := map (\<lambda>(d, k). (d, rename x k)) (mv_path w)\<rparr>" for v w z q r'
  proof (cases "mv_path w")
    case (Cons a ps)
    obtain d k where a: "a = (d, k)" by (cases a)
    show ?thesis unfolding v place_def Cons a by (simp add: f[simplified] strip_value comp_def split_def del: found.simps(2)) (simp add: strip_def comp_def split_def)
  qed (simp add: v place_def)
  thus "moved vs (strip x m) (strip x r) (map_option (strip x) y) \<Longrightarrow> moved (rename_moves x vs) m r y"
    unfolding moved_def rename_moves_def map_moves_def by auto
qed

lemma finds_rename:
  assumes a: "finds a" and g: "is_true (denotes (rename x (e_guard a)) m r s)"
    and p: "\<And>r'. y = Some r' \<Longrightarrow> is_true (denotes (side x vs (e_post a)) m r r')"
  shows "moved (rename_moves x (e_moves a)) m r y"
  by (rule moved_rename, rule a[unfolded finds_def, rule_format, OF g[unfolded strip_value]]) (use p in \<open>auto simp: side_value\<close>)

lemma sync_edge_sound:
  assumes a: "finds a" "\<forall>t \<in> set (pattern_exprs (e_pattern a)). steady t" and b: "finds b" "\<forall>t \<in> set (pattern_exprs (e_pattern b)). steady t"
    and e: "sync_edge sl sr a b = Some e"
  shows "finds e \<and> (\<forall>t \<in> set (pattern_exprs (e_pattern e)). steady t)"
proof -
  from e obtain ev gs \<sigma>a \<sigma>b where u: "unify (rename_pattern ''_1'' (e_pattern a)) (rename_pattern ''_2'' (e_pattern b)) = Some (ev, gs, \<sigma>a, \<sigma>b)"
    unfolding sync_edge_def by (auto split: option.splits)
  have s: "\<forall>t \<in> set (pattern_exprs (rename_pattern ''_1'' (e_pattern a)) @ pattern_exprs (rename_pattern ''_2'' (e_pattern b))). steady t"
    using a(2) b(2) by (auto simp: rename_pattern_def pattern_exprs_map steady_rename)
  note \<sigma> = unify_steady[OF u s]
  have ab: "\<forall>(y, t) \<in> set \<sigma>a. steady t" "\<forall>(y, t) \<in> set \<sigma>b. steady t" using \<sigma> by blast+
  have "finds e" unfolding finds_def
  proof (intro allI impI)
    fix m r s x assume g: "is_true (denotes (e_guard e) m r s)" and p: "\<forall>r'. x = Some r' \<longrightarrow> is_true (denotes (e_post e) m r r')"
    have "moved (rename_moves ''_1'' (e_moves a)) (given \<sigma>a m r) r x"
      by (rule finds_rename[OF a(1), where vs = "state_vars sl (e_dst a)"])
         (use g p e u in \<open>auto simp: sync_edge_def conj_def conj conjoin given_value[OF ab(1)] given_value[OF ab(2)]\<close>)
    moreover have "moved (rename_moves ''_2'' (e_moves b)) (given \<sigma>b m r) r x"
      by (rule finds_rename[OF b(1), where vs = "state_vars sr (e_dst b)"])
         (use g p e u in \<open>auto simp: sync_edge_def conj_def conj conjoin given_value[OF ab(1)] given_value[OF ab(2)]\<close>)
    ultimately have "moved (map_moves (substs \<sigma>a) (rename_moves ''_1'' (e_moves a))) m r x" "moved (map_moves (substs \<sigma>b) (rename_moves ''_2'' (e_moves b))) m r x"
      unfolding moved_substs[OF ab(1)] moved_substs[OF ab(2)] .
    thus "moved (e_moves e) m r x" using e u unfolding moved_def by (auto simp: sync_edge_def)
  qed
  moreover have "e_pattern e = ev" using e u by (auto simp: sync_edge_def)
  ultimately show ?thesis using \<sigma> by blast
qed

lemma left_edge_sound: "finds a \<Longrightarrow> \<forall>t \<in> set (pattern_exprs (e_pattern a)). steady t \<Longrightarrow> finds (left_edge sl a q) \<and> (\<forall>t \<in> set (pattern_exprs (e_pattern (left_edge sl a q))). steady t)"
  unfolding finds_def[of "left_edge sl a q"] unfolding left_edge_def
  by (auto simp: conjoin rename_pattern_def pattern_exprs_map steady_rename intro: finds_rename)

lemma right_edge_sound: "finds b \<Longrightarrow> \<forall>t \<in> set (pattern_exprs (e_pattern b)). steady t \<Longrightarrow> finds (right_edge sr q b) \<and> (\<forall>t \<in> set (pattern_exprs (e_pattern (right_edge sr q b))). steady t)"
  unfolding finds_def[of "right_edge sr q b"] unfolding right_edge_def
  by (auto simp: conjoin rename_pattern_def pattern_exprs_map steady_rename intro: finds_rename)

lemma avoid_steady: "\<forall>t \<in> set (pattern_exprs (e_pattern e)). steady t \<Longrightarrow> \<forall>t \<in> set (pattern_exprs (e_pattern (avoid_capture sts e))). steady t"
  unfolding avoid_capture_def Let_def by (auto simp: pattern_exprs_map steady_recv intro!: steady_substs split: list.split)

theorem parallel_sound_moves:
  assumes "sound L" "sound R" "parallel S L R = Ok N" shows "sound N"
proof -
  let ?P = "product S L R"
  have N: "m_edges N = map (avoid_capture (m_states ?P)) (m_edges ?P)" using assms(3) unfolding parallel_def Let_def by (auto split: if_splits)
  have "finds e \<and> (\<forall>t \<in> set (pattern_exprs (e_pattern e)). steady t)" if "e \<in> set (m_edges ?P)" for e
  proof -
    from that consider a b where "a \<in> set (m_edges L)" "b \<in> set (m_edges R)" "sync_edge (m_states L) (m_states R) a b = Some e"
      | a q where "a \<in> set (m_edges L)" "e = left_edge (m_states L) a q" | q b where "b \<in> set (m_edges R)" "e = right_edge (m_states R) q b"
      unfolding product_def by (auto split: option.splits if_splits)
    thus ?thesis
    proof cases
      case 1 show ?thesis by (rule sync_edge_sound[OF _ _ _ _ 1(3)]) (use assms(1,2) 1(1,2) in \<open>auto simp: sound_def\<close>)
    next
      case 2 show ?thesis unfolding 2(2) by (rule left_edge_sound) (use assms(1) 2(1) in \<open>auto simp: sound_def\<close>)
    next
      case 3 show ?thesis unfolding 3(2) by (rule right_edge_sound) (use assms(2) 3(1) in \<open>auto simp: sound_def\<close>)
    qed
  qed
  hence "finds (avoid_capture sts e) \<and> (\<forall>t \<in> set (pattern_exprs (e_pattern (avoid_capture sts e))). steady t)" if "e \<in> set (m_edges ?P)" for e sts
    using avoid_finds avoid_steady that by blast
  thus ?thesis unfolding sound_def N by simp
qed

lemma same_sound:
  assumes "sound M" "m_edges N = map (\<lambda>e. e\<lparr>e_pattern := f (e_pattern e)\<rparr>) (m_edges M)" "\<And>ev. pattern_exprs (f ev) = pattern_exprs ev" shows "sound N"
  using assms(1) unfolding sound_def assms(2) by (auto simp: assms(3) finds_def)

theorem hide_sound_moves: "sound M \<Longrightarrow> hide H M = Ok N \<Longrightarrow> sound N"
  by (rule same_sound[of M N "hide_pattern H"]) (auto simp: hide_def hide_pattern_def split: if_splits option.split)

theorem rename_sound_moves: "sound M \<Longrightarrow> rename_events R M = Ok N \<Longrightarrow> sound N"
proof (rule same_sound[of M N "rename_event R"])
  show "pattern_exprs (rename_event R ev) = pattern_exprs ev" for ev by (induction R ev rule: rename_event.induct) simp_all
qed (auto simp: rename_events_def Let_def split: if_splits)

section \<open>モデルの条件 moves_src と moves_dst\<close>

(* dv は、辞書の値の組とレコードを、局所の状態の ID と、レコードのメンバーの値をもつ局所の状態変数の値として読む。 *)
definition reads_dicts :: "('v \<Rightarrow> 'v \<Rightarrow> (state_id \<times> 'v env) option) \<Rightarrow> bool" where
  "reads_dicts dv \<longleftrightarrow> (\<forall>D k. lookup D k = None \<longrightarrow> dv D k = None) \<and>
     (\<forall>D k q u. lookup D k = Some (pair (state_value q) u) \<longrightarrow> (\<exists>\<rho>. dv D k = Some (q, \<rho>) \<and> (\<forall>n v. \<rho> n = Some v \<longrightarrow> v = field u n)))"

lemma found_instance:
  assumes dv: "reads_dicts dv" and f: "found p y r" and r: "\<And>n v. \<rho> n = Some v \<Longrightarrow> r n = Some v" and h: "holds_dicts dv p \<rho>"
  shows "map_option fst (ir_model_instances.instance_at dv p \<rho>) = y"
  using f r h
proof (induction p arbitrary: r \<rho>)
  case (Cons a p)
  obtain d k where a: "a = (d, k)" by (cases a)
  from Cons.prems(3) obtain D where D: "\<rho> d = Some D" "p \<noteq> [] \<Longrightarrow> \<forall>q u. dv D k = Some (q, u) \<longrightarrow> holds_dicts dv p u" unfolding a by auto
  have rd: "r d = Some D" by (rule Cons.prems(2)[OF D(1)])
  show ?case
  proof (cases "p = []")
    case True
    show ?thesis
    proof (cases y)
      case None
      hence "lookup D k = None" using Cons.prems(1) rd True unfolding a by simp
      hence "dv D k = None" using dv unfolding reads_dicts_def by blast
      thus ?thesis unfolding a True None by (simp add: ir_model_instances.instance_at.simps D(1))
    next
      case (Some q)
      then obtain u where "lookup D k = Some (pair (state_value q) u)" using Cons.prems(1) rd True unfolding a by auto
      then obtain \<rho>' where "dv D k = Some (q, \<rho>')" using dv unfolding reads_dicts_def by blast
      thus ?thesis unfolding a True Some by (simp add: ir_model_instances.instance_at.simps D(1))
    qed
  next
    case False
    from Cons.prems(1) obtain q u where u: "lookup D k = Some (pair (state_value q) u)" "found p y (\<lambda>n. Some (field u n))" using rd False unfolding a by auto
    from u(1) dv obtain \<rho>' where p: "dv D k = Some (q, \<rho>')" "\<forall>n v. \<rho>' n = Some v \<longrightarrow> v = field u n" unfolding reads_dicts_def by blast
    have "map_option fst (ir_model_instances.instance_at dv p \<rho>') = y"
      by (rule Cons.IH[OF u(2)]) (use p D(2)[OF False] in auto)
    thus ?thesis unfolding a using False by (simp add: ir_model_instances.instance_at.simps D(1) p(1))
  qed
qed simp

(* 演算が作る図の辺について、動かすインスタンスの局所の状態は、遷移の前と後で、e_moves のいうとおりである（model_instances の moves_src と moves_dst）。 *)
theorem sound_instances:
  assumes M: "sound M" and dv: "reads_dicts dv" and i: "i \<in> set (m_edges M)" and v: "v \<in> set (e_moves i)" and g: "guard_holds (e_guard i) m r"
  defines "p \<equiv> map (\<lambda>(d, \<kappa>). (d, denotes_value \<kappa> m r)) (mv_path v)"
  shows "holds_dicts dv p r \<Longrightarrow> map_option fst (ir_model_instances.instance_at dv p r) = mv_src v"
    and "denotes_post (e_post i) m r r' \<Longrightarrow> holds_dicts dv p r' \<Longrightarrow> map_option fst (ir_model_instances.instance_at dv p r') = mv_dst v"
proof -
  have p: "p = place m r Map.empty v" unfolding p_def place_def ..
  have f: "moved (e_moves i) m r x" if "\<And>r'. x = Some r' \<Longrightarrow> denotes_post (e_post i) m r r'" for x
    using M i g that unfolding sound_def finds_def guard_value post_value by blast
  show "holds_dicts dv p r \<Longrightarrow> map_option fst (ir_model_instances.instance_at dv p r) = mv_src v"
    by (rule found_instance[OF dv, where r = r]) (use f[of None] v in \<open>auto simp: moved_def p\<close>)
  show "denotes_post (e_post i) m r r' \<Longrightarrow> holds_dicts dv p r' \<Longrightarrow> map_option fst (ir_model_instances.instance_at dv p r') = mv_dst v"
    by (rule found_instance[OF dv, where r = r']) (use f[of "Some r'"] v in \<open>auto simp: moved_def p\<close>)
qed

end

end
