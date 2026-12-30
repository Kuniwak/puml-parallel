(* The bounded model checker's two reductions of the edges' hints (DRIVER_ja.md, PARTIAL_ORDER and IRRELEVANT_VARIABLES) keep
   the verdict: when a search that makes them ends without finding a violation of the monitor, no run of the model violates it.
   Of the monitor, the proof assumes the two conditions of DRIVER_ja.md on the state variables it reads (decided, reads_only).
   The other direction needs no proof: the search only takes transitions of the model, so a violation it finds is one.
   ../finite/por.py is an executable search of this form. *)
theory Reduction_Proofs imports Model_Proofs begin

section \<open>隣り合う等しい要素をまとめた列\<close>

(* 列の途中で、直前の要素に等しい要素を1つ加えても、まとめた列は変わらない。 *)
lemma remdups_adj_repeat: "xs \<noteq> [] \<Longrightarrow> remdups_adj (xs @ last xs # zs) = remdups_adj (xs @ zs)"
proof -
  assume "xs \<noteq> []"
  then obtain ys y where xs: "xs = ys @ [y]" by (cases xs rule: rev_cases) auto
  have "remdups_adj (ys @ y # y # zs) = remdups_adj (ys @ [y]) @ tl (remdups_adj (y # y # zs))" by (rule remdups_adj_append)
  also have "\<dots> = remdups_adj (ys @ y # zs)" by (simp add: remdups_adj_append[of ys y zs])
  finally show ?thesis unfolding xs by simp
qed

lemma remdups_adj_Cons_cong: "remdups_adj (b # u) = remdups_adj (b # u') \<Longrightarrow> remdups_adj (a # b # u) = remdups_adj (a # b # u')"
  by simp

lemma remdups_adj_prefix_cong: "remdups_adj (x # u) = remdups_adj (x # u') \<Longrightarrow> remdups_adj (ys @ x # u) = remdups_adj (ys @ x # u')"
  by (simp add: remdups_adj_append[of ys x u] remdups_adj_append[of ys x u'])

section \<open>モデルの実行\<close>

(* 遷移先とラベル（辺とイベント）の組の列。 *)
type_synonym ('edge_id, 'a, 's) path = "(('edge_id \<times> 'a event) \<times> 's) list"

(* 列 w を状態 s の後に加えた実行の、最後の状態。 *)
definition end_of :: "'s \<Rightarrow> ('edge_id, 'a, 's) path \<Rightarrow> 's" where
  "end_of s w = last (s # map snd w)"

lemma end_of_simps [simp]: "end_of s [] = s" "end_of s ((l, s') # w) = end_of s' w" "end_of s (u @ w) = end_of (end_of s u) w"
proof -
  show "end_of s [] = s" "end_of s ((l, s') # w) = end_of s' w" by (simp_all add: end_of_def)
  show "end_of s (u @ w) = end_of (end_of s u) w" by (induction u arbitrary: s) (auto simp: end_of_def)
qed

(* 列 w に現れる辺。 *)
abbreviation edges_in :: "('edge_id, 'a, 's) path \<Rightarrow> 'edge_id set" where "edges_in w \<equiv> (fst \<circ> fst) ` set w"

(* モニターの値：最後に返した真偽値と、補助の状態の値の組。feed は、列 w を読んだ後のモニターの値である。 *)
fun feed :: "('g \<Rightarrow> 'a event \<Rightarrow> 's \<Rightarrow> bool \<times> 'g) \<Rightarrow> bool \<times> 'g \<Rightarrow> ('edge_id, 'a, 's) path \<Rightarrow> bool \<times> 'g" where
  "feed upd m [] = m"
| "feed upd m (((e, b), s) # w) = feed upd (upd (snd m) b s) w"

lemma feed_append: "feed upd m (u @ w) = feed upd (feed upd m u) w"
  by (induction upd m u rule: feed.induct) auto

context model_finite_steps
begin

(* 辺とイベントの組 l による、有限モードの遷移。 *)
definition takes :: "'s \<Rightarrow> 'edge_id \<times> 'a event \<Rightarrow> 's \<Rightarrow> bool" where
  "takes s l s' \<longleftrightarrow> (\<exists>t. (state_id s, fst l, Some t) \<in> set edges \<and> snd l \<in> set (events_finite (fst l) s)
     \<and> guard_finite (fst l) s (snd l) \<and> s' \<in> set (trans_finite (fst l) s (snd l)))"

fun run :: "'s \<Rightarrow> ('edge_id, 'a, 's) path \<Rightarrow> bool" where
  "run s [] \<longleftrightarrow> True"
| "run s ((l, s') # w) \<longleftrightarrow> takes s l s' \<and> run s' w"

lemma run_append: "run s (u @ w) \<longleftrightarrow> run s u \<and> run (end_of s u) w"
  by (induction s u rule: run.induct) auto

lemma takes_reach: "reach_finite s \<Longrightarrow> takes s l s' \<Longrightarrow> reach_finite s'"
  by (rule lts_reach.succ[where b = "snd l"]) (auto simp: takes_def step_finite_def)

lemma run_reach: "reach_finite s \<Longrightarrow> run s w \<Longrightarrow> reach_finite (end_of s w) \<and> snd ` set w \<subseteq> {s. reach_finite s}"
  by (induction s w rule: run.induct) (auto dest: takes_reach)

end

(* 状態変数の値を読み取れ、ヒントが正しい有限モードのモデル。到達する状態が状態変数のすべてについてその型の値をもつこと
   （DRIVER_ja.md のドライバーの事前条件3）を、到達する状態が states の要素であることとして仮定する。 *)
locale model_hinted =
  model_finite_hints state_id edges start_edge edge_name is_event states
    guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite var_of reads_finite writes_finite +
  model_vars state_id var_of dict_of local_id
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and states :: "'s set"
    and guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite
    and var_of :: "'s \<Rightarrow> var_name \<Rightarrow> 'v option" and reads_finite writes_finite and dict_of local_id +
  assumes bound: "reach_finite s \<Longrightarrow> s \<in> states"
begin

abbreviation R :: "'edge_id \<Rightarrow> var_name set" where "R e \<equiv> set (reads_finite e)"
abbreviation W :: "'edge_id \<Rightarrow> var_name set" where "W e \<equiv> set (writes_finite e)"

lemma run_states: "reach_finite s \<Longrightarrow> run s w \<Longrightarrow> snd ` set w \<subseteq> states"
  using run_reach bound by blast

lemma edge_unique: "(p, e, q) \<in> set edges \<Longrightarrow> (p', e, q') \<in> set edges \<Longrightarrow> p = p' \<and> q = q'"
proof -
  assume e: "(p, e, q) \<in> set edges" "(p', e, q') \<in> set edges"
  have "inj_on (\<lambda>(_, e, _). e) (set edges)" using edges_distinct by (simp add: distinct_map)
  from inj_onD[OF this _ e] show ?thesis by simp
qed

lemma takes_edge: "takes s (e, b) s' \<Longrightarrow> reach_finite s \<Longrightarrow> (state_id s, e, Some (state_id s')) \<in> set edges"
proof -
  assume h: "takes s (e, b) s'" and s: "reach_finite s"
  from h obtain t where o: "(state_id s, e, Some t) \<in> set edges" and b: "b \<in> set (events_finite e s)"
    and g: "guard_finite e s b" and s': "s' \<in> set (trans_finite e s b)" unfolding takes_def by auto
  show ?thesis using trans_finite_lands[OF bound[OF s] o events_sound[OF bound[OF s] o b] g s'] o by simp
qed

lemma takes_frame:
  assumes "takes s (e, b) s'" "reach_finite s" "x \<notin> W e"
  shows "var_of s' x = var_of s x"
proof -
  from assms(1) obtain t where o: "(state_id s, e, Some t) \<in> set edges" and b: "b \<in> set (events_finite e s)"
    and g: "guard_finite e s b" and s': "s' \<in> set (trans_finite e s b)" unfolding takes_def by auto
  have s: "s \<in> states" using assms(2) by (rule bound)
  show ?thesis using writes_sound[OF s o events_sound[OF s o b] g s' assms(3)] by simp
qed

(* 状態 ID と、集合 X の状態変数の値が等しい状態。 *)
definition same :: "var_name set \<Rightarrow> 's \<Rightarrow> 's \<Rightarrow> bool" where
  "same X s s' \<longleftrightarrow> state_id s = state_id s' \<and> (\<forall>x \<in> X. var_of s x = var_of s' x)"

lemma same_refl [simp]: "same X s s" by (simp add: same_def)
lemma same_sym: "same X s s' \<Longrightarrow> same X s' s" by (simp add: same_def)
lemma same_trans: "same X s s' \<Longrightarrow> same X s' s'' \<Longrightarrow> same X s s''" by (simp add: same_def)
lemma same_mono: "same X s s' \<Longrightarrow> Y \<subseteq> X \<Longrightarrow> same Y s s'" by (auto simp: same_def)

(* reads の値が等しい状態では、同じラベルの遷移があり、writes の値が等しい状態に至る。 *)
lemma takes_transfer:
  assumes h: "takes s (e, b) s'" and s: "reach_finite s" and t: "reach_finite t" and r: "same (R e) s t"
  shows "\<exists>t'. takes t (e, b) t' \<and> same (W e) s' t'"
proof -
  from h obtain q where o: "(state_id s, e, Some q) \<in> set edges" and b: "b \<in> set (events_finite e s)"
    and g: "guard_finite e s b" and s': "s' \<in> set (trans_finite e s b)" unfolding takes_def by auto
  note S = bound[OF s] and T = bound[OF t]
  from r have i: "state_id s = state_id t" and v: "\<And>x. x \<in> R e \<Longrightarrow> var_of s x = var_of t x" unfolding same_def by auto
  have ev: "is_event e s b" by (rule events_sound[OF S o b])
  have b': "b \<in> set (events_finite e t)" using reads_events[OF S T o i v] b by simp
  have g': "guard_finite e t b" using reads_guard[OF S T o i v ev] g by simp
  have "map (var_of s') (writes_finite e) \<in> (\<lambda>s'. map (var_of s') (writes_finite e)) ` set (trans_finite e t b)"
    using reads_trans[OF S T o i v ev g] s' by blast
  then obtain t' where t': "t' \<in> set (trans_finite e t b)" and w: "map (var_of s') (writes_finite e) = map (var_of t') (writes_finite e)" by auto
  have k: "takes t (e, b) t'" unfolding takes_def using o i b' g' t' by auto
  have "state_id s' = state_id t'"
    using edge_unique[OF takes_edge[OF h s] takes_edge[OF k t]] by simp
  with w k show ?thesis unfolding same_def by auto
qed

section \<open>独立な辺の入れ替え\<close>

(* どちらの辺も、他方が読む状態変数と書く状態変数を書かない。 *)
definition independent :: "'edge_id \<Rightarrow> 'edge_id \<Rightarrow> bool" where
  "independent e f \<longleftrightarrow> W e \<inter> (R f \<union> W f) = {} \<and> W f \<inter> (R e \<union> W e) = {}"

lemma shift_step:
  assumes i: "independent e f" and h: "takes p (f, b) p'" and p: "reach_finite p" and q: "reach_finite q" and s: "same (- W e) p q"
  shows "\<exists>q'. takes q (f, b) q' \<and> same (- W e) p' q' \<and> (\<forall>x \<in> W e. var_of q' x = var_of q x)"
proof -
  have "same (R f) p q" by (rule same_mono[OF s]) (use i in \<open>auto simp: independent_def\<close>)
  from takes_transfer[OF h p q this] obtain q' where k: "takes q (f, b) q'" and w: "same (W f) p' q'" by blast
  have "var_of p' x = var_of q' x" if "x \<notin> W e" for x
  proof (cases "x \<in> W f")
    case True thus ?thesis using w by (simp add: same_def)
  next
    case False thus ?thesis using takes_frame[OF h p False] takes_frame[OF k q False] s that by (simp add: same_def)
  qed
  moreover have "var_of q' x = var_of q x" if "x \<in> W e" for x
    by (rule takes_frame[OF k q]) (use i that in \<open>auto simp: independent_def\<close>)
  ultimately show ?thesis using k w by (auto simp: same_def)
qed

(* e と独立な辺だけの実行は、e の書く状態変数だけが異なる状態からも、同じラベルで起こせる。 *)
lemma shift_run:
  assumes "run p w" "reach_finite p" "reach_finite q" "same (- W e) p q" "\<forall>f \<in> edges_in w. independent e f"
  shows "\<exists>w'. run q w' \<and> length w' = length w \<and> same (- W e) (end_of p w) (end_of q w')
    \<and> (\<forall>x \<in> W e. var_of (end_of q w') x = var_of q x) \<and> list_all2 (\<lambda>a b. fst a = fst b \<and> same (- W e) (snd a) (snd b)) w w'"
  using assms
proof (induction w arbitrary: p q)
  case Nil thus ?case by (intro exI[of _ "[]"]) simp
next
  case (Cons a w)
  obtain f b p' where a: "a = ((f, b), p')" by (metis prod.collapse)
  have h: "takes p (f, b) p'" and r: "run p' w" and i: "independent e f" using Cons.prems(1,5) by (auto simp: a)
  from shift_step[OF i h Cons.prems(2-4)] obtain q' where q': "takes q (f, b) q'" "same (- W e) p' q'" "\<forall>x \<in> W e. var_of q' x = var_of q x" by blast
  have "\<forall>f \<in> edges_in w. independent e f" using Cons.prems(5) by auto
  from Cons.IH[OF r takes_reach[OF Cons.prems(2) h] takes_reach[OF Cons.prems(3) q'(1)] q'(2) this] obtain w' where
    "run q' w'" "length w' = length w" "same (- W e) (end_of p' w) (end_of q' w')" "\<forall>x \<in> W e. var_of (end_of q' w') x = var_of q' x"
    "list_all2 (\<lambda>a b. fst a = fst b \<and> same (- W e) (snd a) (snd b)) w w'" by blast
  thus ?case using q' by (intro exI[of _ "((f, b), q') # w'"]) (simp add: a)
qed

lemma run_frame:
  "run s w \<Longrightarrow> reach_finite s \<Longrightarrow> (\<And>f. f \<in> edges_in w \<Longrightarrow> x \<notin> W f) \<Longrightarrow> var_of (end_of s w) x = var_of s x"
proof (induction s w rule: run.induct)
  case (2 s l s' w)
  obtain f b where l: "l = (f, b)" by (cases l)
  have h: "takes s (f, b) s'" and r: "run s' w" using "2.prems"(1) by (simp_all add: l)
  have "var_of (end_of s' w) x = var_of s' x" using "2.IH"[OF r takes_reach[OF "2.prems"(2) h]] "2.prems"(3) by auto
  moreover have "var_of s' x = var_of s x" using takes_frame[OF h "2.prems"(2)] "2.prems"(3)[of f] by (simp add: l)
  ultimately show ?case by simp
qed simp

section \<open>モニターが見る値\<close>

(* モニターが読む状態変数の宣言 Mon について、状態 ID と Mon の状態変数の値の組。 *)
definition view :: "var_name list \<Rightarrow> 's \<Rightarrow> state_id \<times> 'v option list" where
  "view Mon s = (state_id s, map (var_of s) Mon)"

abbreviation views :: "var_name list \<Rightarrow> ('edge_id, 'a, 's) path \<Rightarrow> (state_id \<times> 'v option list) list" where
  "views Mon w \<equiv> map (\<lambda>a. view Mon (snd a)) w"

lemma view_same: "same X s s' \<Longrightarrow> set Mon \<subseteq> X \<Longrightarrow> view Mon s = view Mon s'"
  by (auto simp: view_def same_def)

lemma view_end: "view Mon (end_of s w) = last (view Mon s # views Mon w)"
  by (induction w arbitrary: s) (auto simp: end_of_def)

lemma views_shift:
  assumes "list_all2 (\<lambda>a b. fst a = fst b \<and> same X (snd a) (snd b)) w w'" "set Mon \<subseteq> X"
  shows "views Mon w = views Mon w'"
  using assms(1) by (induction rule: list_all2_induct) (auto intro: view_same[OF _ assms(2)])

(* e が自分の状態にとどまり、モニターが見る値を変えず、実行の中で e より前にある辺がどれも e と独立であるとき、
   e の遷移を先頭に移した実行があり、モニターが見る値の列は、隣り合う等しい値をまとめれば変わらない。 *)
lemma front:
  assumes w: "run t (u @ ((e, b), p') # z)" and t: "reach_finite t" and self: "(state_id t, e, Some (state_id t)) \<in> set edges"
    and inv: "W e \<inter> set Mon = {}" and i: "\<forall>f \<in> edges_in u. independent e f"
  shows "\<exists>q w'. takes t (e, b) q \<and> run q w' \<and> length w' = length u + length z
    \<and> remdups_adj (view Mon t # views Mon (u @ ((e, b), p') # z)) = remdups_adj (view Mon t # view Mon q # views Mon w')"
proof -
  let ?p = "end_of t u"
  have u: "run t u" and h: "takes ?p (e, b) p'" and z: "run p' z" using w by (simp_all add: run_append)
  have p: "reach_finite ?p" using run_reach[OF t u] by blast
  have ids: "state_id ?p = state_id t" "state_id p' = state_id t" using edge_unique[OF takes_edge[OF h p] self] by simp_all
  have M: "set Mon \<subseteq> - W e" using inv by blast
  have "var_of ?p x = var_of t x" if "x \<in> R e" for x
    by (rule run_frame[OF u t]) (use i that in \<open>auto simp: independent_def\<close>)
  hence "same (R e) ?p t" using ids by (simp add: same_def)
  from takes_transfer[OF h p t this] obtain q where q: "takes t (e, b) q" and qw: "same (W e) p' q" by blast
  have qr: "reach_finite q" by (rule takes_reach[OF t q])
  have tq: "same (- W e) t q" using takes_frame[OF q t] qw ids by (simp add: same_def)
  from shift_run[OF u t qr tq i] obtain u' where u': "run q u'" "length u' = length u" "same (- W e) ?p (end_of q u')"
    "\<forall>x \<in> W e. var_of (end_of q u') x = var_of q x" "list_all2 (\<lambda>a b. fst a = fst b \<and> same (- W e) (snd a) (snd b)) u u'" by blast
  have "var_of (end_of q u') x = var_of p' x" for x
  proof (cases "x \<in> W e")
    case True thus ?thesis using u'(4) qw by (simp add: same_def)
  next
    case False thus ?thesis using u'(3) takes_frame[OF h p False] by (simp add: same_def)
  qed
  hence e: "end_of q u' = p'" using u'(3) ids by (intro vars_determine ext) (simp_all add: same_def)
  have vq: "view Mon q = view Mon t" using view_same[OF tq M] by simp
  have vp: "view Mon p' = last (view Mon t # views Mon u)"
    unfolding view_end[symmetric] using takes_frame[OF h p] M ids by (auto simp: view_def)
  have "remdups_adj ((view Mon t # views Mon u) @ view Mon p' # views Mon z) = remdups_adj ((view Mon t # views Mon u) @ views Mon z)"
    unfolding vp by (rule remdups_adj_repeat) simp
  hence "remdups_adj (view Mon t # views Mon (u @ ((e, b), p') # z)) = remdups_adj (view Mon t # view Mon q # views Mon (u' @ z))"
    using views_shift[OF u'(5) M] by (simp add: vq)
  moreover have "run q (u' @ z)" using u'(1) z e by (simp add: run_append)
  ultimately show ?thesis using q u'(2) by (intro exI[of _ q] exI[of _ "u' @ z"]) simp
qed

section \<open>先に実行されうる辺\<close>

(* 状態 s から、e より先に実行されうる辺を集めた集合 B の条件。por.py の may_run_before が求める集合はこの条件を満たす。 *)
definition runs_before :: "'s \<Rightarrow> 'edge_id \<Rightarrow> 'edge_id set \<Rightarrow> bool" where
  "runs_before s e B \<longleftrightarrow>
     (\<forall>f b s'. takes s (f, b) s' \<longrightarrow> f \<noteq> e \<longrightarrow> f \<in> B)
   \<and> (\<forall>f p q g q'. f \<in> B \<longrightarrow> (p, f, Some q) \<in> set edges \<longrightarrow> p \<noteq> q \<longrightarrow> (q, g, q') \<in> set edges \<longrightarrow> g \<noteq> e \<longrightarrow> g \<in> B)
   \<and> (\<forall>f g p q. f \<in> B \<longrightarrow> W f \<inter> R g \<noteq> {} \<longrightarrow> (p, g, q) \<in> set edges \<longrightarrow> g \<noteq> e \<longrightarrow>
        (p = state_id s \<or> (\<exists>h \<in> B. \<exists>r. (r, h, Some p) \<in> set edges)) \<longrightarrow> g \<in> B)"

lemma runs_before_run:
  assumes B: "runs_before s e B" and s: "reach_finite s" and w: "run s w" and e: "e \<notin> edges_in w"
  shows "edges_in w \<subseteq> B"
proof -
  let ?here = "\<lambda>p. p = state_id s \<or> (\<exists>h \<in> B. \<exists>r. (r, h, Some p) \<in> set edges)"
  let ?I = "\<lambda>p. ?here (state_id p) \<and> (\<forall>g q. (state_id p, g, q) \<in> set edges \<longrightarrow> g \<noteq> e \<longrightarrow> g \<notin> B \<longrightarrow> same (R g) p s)"
  have "edges_in w \<subseteq> B" if "run p w" "reach_finite p" "?I p" "e \<notin> edges_in w" for p w
    using that
  proof (induction p w rule: run.induct)
    case (2 p l p' w)
    obtain f b where l: "l = (f, b)" by (cases l)
    have h: "takes p (f, b) p'" and r: "run p' w" and fe: "f \<noteq> e" using "2.prems"(1,4) by (auto simp: l)
    have o: "(state_id p, f, Some (state_id p')) \<in> set edges" by (rule takes_edge[OF h "2.prems"(2)])
    have f: "f \<in> B"
    proof (rule ccontr)
      assume n: "f \<notin> B"
      hence "same (R f) p s" using "2.prems"(3) o fe by blast
      from takes_transfer[OF h "2.prems"(2) s this] obtain s' where "takes s (f, b) s'" by blast
      thus False using B n fe unfolding runs_before_def by blast
    qed
    have here: "?here (state_id p')" using f o by blast
    have "same (R g) p' s" if g: "(state_id p', g, q) \<in> set edges" "g \<noteq> e" "g \<notin> B" for g q
    proof (cases "state_id p = state_id p'")
      case False
      thus ?thesis using B f o g unfolding runs_before_def by blast
    next
      case True
      have d: "W f \<inter> R g = {}" using B f g here unfolding runs_before_def by blast
      have "same (R g) p' p" using takes_frame[OF h "2.prems"(2)] d True by (auto simp: same_def)
      moreover have "same (R g) p s" using "2.prems"(3) g True by metis
      ultimately show ?thesis by (rule same_trans)
    qed
    hence "?I p'" using here by blast
    from "2.IH"[OF r takes_reach[OF "2.prems"(2) h] this] "2.prems"(4) have "edges_in w \<subseteq> B" by auto
    thus ?case using f by (simp add: l)
  qed simp
  thus ?thesis using w s e by simp
qed

end

section \<open>削減をした探索\<close>

(* モニターとその宣言 Mon、および削減をした探索。
   decided と reads_only は、DRIVER_ja.md のモニターが読む状態変数の宣言の条件である。
   decided は、次の条件である：モニターがモデルの実行について返す真偽値は、
   状態 ID と Mon の状態変数の値の組の列から隣り合う等しい組をまとめた列だけで決まる。
   reads_only は、モニターの更新子が返す値が、引数の状態については、その状態 ID と Mon の状態変数の値だけで決まることである。
   DRIVER_ja.md はこれをモニターの初期化子にも求めるが、証明には要らない。
   reads_only がないと、探索は反例を見逃しうる（../finite/test_por.py の反例）。
   nodes は、探索が記録した、状態とモニターの補助の状態の値の組の集合であり、order は記録した順の番号である。
   探索は、状態 ID と Rel の状態変数の値と補助の状態の値が等しい組のうち、1つだけを記録する（meets）。
   alone は、記録した組から、探索が1本の辺の遷移だけを調べるときのその辺である。 *)
locale reduced_search =
  model_hinted state_id edges start_edge edge_name is_event states
    guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite var_of reads_finite writes_finite dict_of local_id
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and states :: "'s set"
    and guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite
    and var_of :: "'s \<Rightarrow> var_name \<Rightarrow> 'v option" and reads_finite writes_finite and dict_of local_id +
  fixes minit :: "'s \<Rightarrow> bool \<times> 'g"                         (* モニターの初期化子 *)
    and upd   :: "'g \<Rightarrow> 'a event \<Rightarrow> 's \<Rightarrow> bool \<times> 'g"         (* モニターの更新子 *)
    and Mon   :: "var_name list"                          (* モニターが読む状態変数の宣言 *)
    and Rel   :: "var_name set"
    and nodes :: "('s \<times> 'g) set"
    and order :: "'s \<times> 'g \<Rightarrow> nat"
    and alone :: "'s \<times> 'g \<Rightarrow> 'edge_id option"
  assumes decided: "s \<in> set init_finite \<Longrightarrow> s' \<in> set init_finite \<Longrightarrow> run s w \<Longrightarrow> run s' w' \<Longrightarrow>
      remdups_adj (view Mon s # views Mon w) = remdups_adj (view Mon s' # views Mon w') \<Longrightarrow>
      fst (feed upd (minit s) w) = fst (feed upd (minit s') w')"
    and reads_only: "s \<in> states \<Longrightarrow> s' \<in> states \<Longrightarrow> view Mon s = view Mon s' \<Longrightarrow> upd g b s = upd g b s'"
    (* 関係する状態変数：モニターが読むものと、状態 ID か関係する状態変数を変えうる辺が読むもの。 *)
    and rel_mon: "set Mon \<subseteq> Rel"
    and rel_edges: "(p, e, Some q) \<in> set edges \<Longrightarrow> p \<noteq> q \<or> W e \<inter> Rel \<noteq> {} \<Longrightarrow> R e \<subseteq> Rel"
    (* 探索が終わり、記録した組の数が有限であること。 *)
    and finite_nodes: "finite nodes"
    (* 探索は、初期状態と、調べた遷移の遷移先とで、反例を見つけず、等しいとみなす組を記録した。 *)
    and starts: "s \<in> set init_finite \<Longrightarrow> fst (minit s) \<and> (\<exists>r. (r, snd (minit s)) \<in> nodes \<and> same Rel s r)"
    and meets: "(t, g) \<in> nodes \<Longrightarrow> takes t (e, b) t' \<Longrightarrow> alone (t, g) = None \<or> alone (t, g) = Some e \<Longrightarrow>
      fst (upd g b t') \<and> (\<exists>r. (r, snd (upd g b t')) \<in> nodes \<and> same Rel t' r
        \<and> (alone (t, g) = Some e \<longrightarrow> order (t, g) < order (r, snd (upd g b t'))))"
    (* 記録した組は、反例でないモデルの実行を読んで得たものである。 *)
    and nodes_run: "(t, g) \<in> nodes \<Longrightarrow> \<exists>s w. s \<in> set init_finite \<and> run s w \<and> end_of s w = t \<and> feed upd (minit s) w = (True, g)"
    (* 1本の辺だけを調べる条件。 *)
    and alone_ok: "(t, g) \<in> nodes \<Longrightarrow> alone (t, g) = Some e \<Longrightarrow>
      (\<exists>b q. takes t (e, b) q) \<and> (state_id t, e, Some (state_id t)) \<in> set edges \<and> W e \<inter> set Mon = {}
      \<and> (\<exists>B. runs_before t e B \<and> (\<forall>f \<in> B. independent e f))"
begin

lemma init_reach: "s \<in> set init_finite \<Longrightarrow> reach_finite s" by (rule lts_reach.start)

(* 反例でないモデルの実行のうち、状態 s に至り、補助の状態の値が g になるものがある。 *)
definition reached :: "'s \<Rightarrow> 'g \<Rightarrow> bool" where
  "reached s g \<longleftrightarrow> (\<exists>s0 h. s0 \<in> set init_finite \<and> run s0 h \<and> end_of s0 h = s \<and> feed upd (minit s0) h = (True, g))"

lemma nodes_reached: "(t, g) \<in> nodes \<Longrightarrow> reached t g"
  using nodes_run unfolding reached_def by blast

lemma reached_reach: "reached s g \<Longrightarrow> reach_finite s"
  unfolding reached_def using run_reach[OF init_reach] by blast

lemma reached_step:
  assumes "reached s g" "takes s (e, b) q" "fst (upd g b q)"
  shows "reached q (snd (upd g b q))"
proof -
  from assms(1) obtain s0 h where h: "s0 \<in> set init_finite" "run s0 h" "end_of s0 h = s" "feed upd (minit s0) h = (True, g)"
    unfolding reached_def by blast
  have "upd g b q = (True, snd (upd g b q))" using assms(3) by (metis prod.collapse)
  thus ?thesis unfolding reached_def using h assms(2)
    by (intro exI[of _ s0] exI[of _ "h @ [((e, b), q)]"]) (simp add: run_append feed_append)
qed

(* 同じ状態と補助の状態の値から読み進めたモニターの真偽値は、モニターが見る値だけで決まる。 *)
lemma continue:
  assumes n: "reached s g" and w: "run s w" "run s w'"
    and v: "remdups_adj (view Mon s # views Mon w) = remdups_adj (view Mon s # views Mon w')"
  shows "fst (feed upd (True, g) w) = fst (feed upd (True, g) w')"
proof -
  from n obtain s0 h where s: "s0 \<in> set init_finite" and h: "run s0 h" "end_of s0 h = s" "feed upd (minit s0) h = (True, g)"
    unfolding reached_def by blast
  obtain ys where ys: "view Mon s0 # views Mon h = ys @ [view Mon s]"
    using view_end[of Mon s0 h] h(2) by (metis append_butlast_last_id list.distinct(1))
  have "remdups_adj ((view Mon s0 # views Mon h) @ views Mon w) = remdups_adj ((view Mon s0 # views Mon h) @ views Mon w')"
    unfolding ys using remdups_adj_prefix_cong[OF v, of ys] by simp
  hence "fst (feed upd (minit s0) (h @ w)) = fst (feed upd (minit s0) (h @ w'))"
    using h(1,2) w by (intro decided[OF s s]) (simp_all add: run_append)
  thus ?thesis unfolding feed_append h(3) .
qed

(* 関係する状態変数だけを読む辺は、関係しない状態変数だけが異なる状態からも、同じラベルで起こせる。 *)
lemma relevant_step:
  assumes h: "takes s (e, b) s'" and s: "reach_finite s" and t: "reach_finite t" and m: "same Rel s t" and r: "R e \<subseteq> Rel"
  shows "\<exists>t'. takes t (e, b) t' \<and> same Rel s' t'"
proof -
  from takes_transfer[OF h s t same_mono[OF m r]] obtain t' where t': "takes t (e, b) t'" "same (W e) s' t'" by blast
  have "var_of s' x = var_of t' x" if "x \<in> Rel" for x
    using t'(2) takes_frame[OF h s, of x] takes_frame[OF t'(1) t, of x] m that by (cases "x \<in> W e") (auto simp: same_def)
  thus ?thesis using t' by (auto simp: same_def)
qed

lemma relevant_run:
  assumes "run s w" "reach_finite s" "reach_finite t" "same Rel s t" "\<forall>e \<in> edges_in w. R e \<subseteq> Rel"
  shows "\<exists>w'. run t w' \<and> list_all2 (\<lambda>a b. fst a = fst b \<and> same Rel (snd a) (snd b)) w w'"
  using assms
proof (induction w arbitrary: s t)
  case Nil thus ?case by (intro exI[of _ "[]"]) simp
next
  case (Cons a w)
  obtain e b s' where a: "a = ((e, b), s')" by (metis prod.collapse)
  have h: "takes s (e, b) s'" and r: "run s' w" and e: "R e \<subseteq> Rel" using Cons.prems(1,5) by (auto simp: a)
  from relevant_step[OF h Cons.prems(2-4) e] obtain t' where t': "takes t (e, b) t'" "same Rel s' t'" by blast
  have "\<forall>e \<in> edges_in w. R e \<subseteq> Rel" using Cons.prems(5) by auto
  from Cons.IH[OF r takes_reach[OF Cons.prems(2) h] takes_reach[OF Cons.prems(3) t'(1)] t'(2) this] obtain w' where
    "run t' w'" "list_all2 (\<lambda>a b. fst a = fst b \<and> same Rel (snd a) (snd b)) w w'" by blast
  thus ?case using t' by (intro exI[of _ "((e, b), t') # w'"]) (simp add: a)
qed

(* 更新子は、関係しない状態変数だけが異なる列を、同じ値に読み進める。 *)
lemma feed_same:
  assumes "list_all2 (\<lambda>a b. fst a = fst b \<and> same Rel (snd a) (snd b)) w w'" "snd ` set w \<subseteq> states" "snd ` set w' \<subseteq> states"
  shows "feed upd m w = feed upd m w'"
  using assms
proof (induction arbitrary: m rule: list_all2_induct)
  case (Cons a w a' w')
  obtain e b s where a: "a = ((e, b), s)" by (metis prod.collapse)
  obtain s' where a': "a' = ((e, b), s')" using Cons.hyps(1) by (metis a fst_conv prod.collapse)
  have "view Mon s = view Mon s'" using Cons.hyps(1) by (intro view_same[OF _ rel_mon]) (simp add: a a')
  hence "upd (snd m) b s = upd (snd m) b s'" using Cons.prems by (intro reads_only) (simp_all add: a a')
  thus ?case using Cons.IH Cons.prems by (simp add: a a')
qed simp

(* 関係しない状態変数だけが異なる状態からの実行は、モニターが見る値を変えずに、記録した状態からの、
   関係する状態変数だけを読む辺の実行に写せる。 *)
lemma project:
  assumes "run s w" "reach_finite s" "reach_finite t" "same Rel s t"
  shows "\<exists>w'. run t w' \<and> length w' \<le> length w \<and> (\<forall>e \<in> edges_in w'. R e \<subseteq> Rel)
    \<and> remdups_adj (view Mon t # views Mon w) = remdups_adj (view Mon t # views Mon w')"
  using assms
proof (induction w arbitrary: s t)
  case Nil thus ?case by (intro exI[of _ "[]"]) simp
next
  case (Cons a w)
  obtain e b s' where a: "a = ((e, b), s')" by (metis prod.collapse)
  have h: "takes s (e, b) s'" and r: "run s' w" using Cons.prems(1) by (simp_all add: a)
  have o: "(state_id s, e, Some (state_id s')) \<in> set edges" by (rule takes_edge[OF h Cons.prems(2)])
  note s' = takes_reach[OF Cons.prems(2) h]
  show ?case
  proof (cases "state_id s \<noteq> state_id s' \<or> W e \<inter> Rel \<noteq> {}")
    case True
    note e = rel_edges[OF o True]
    from relevant_step[OF h Cons.prems(2-4) e] obtain t' where t': "takes t (e, b) t'" and m: "same Rel s' t'" by blast
    from Cons.IH[OF r s' takes_reach[OF Cons.prems(3) t'] m] obtain w' where w': "run t' w'" "length w' \<le> length w"
      "\<forall>e \<in> edges_in w'. R e \<subseteq> Rel" "remdups_adj (view Mon t' # views Mon w) = remdups_adj (view Mon t' # views Mon w')" by blast
    have "view Mon s' = view Mon t'" by (rule view_same[OF m rel_mon])
    thus ?thesis using t' w' e remdups_adj_Cons_cong[OF w'(4), of "view Mon t"]
      by (intro exI[of _ "((e, b), t') # w'"]) (simp add: a del: remdups_adj.simps)
  next
    case False
    have "same Rel s' s" using False takes_frame[OF h Cons.prems(2)] by (auto simp: same_def)
    hence m: "same Rel s' t" by (rule same_trans[OF _ Cons.prems(4)])
    from Cons.IH[OF r s' Cons.prems(3) m] obtain w' where w': "run t w'" "length w' \<le> length w"
      "\<forall>e \<in> edges_in w'. R e \<subseteq> Rel" "remdups_adj (view Mon t # views Mon w) = remdups_adj (view Mon t # views Mon w')" by blast
    have "view Mon s' = view Mon t" by (rule view_same[OF m rel_mon])
    thus ?thesis using w' by (intro exI[of _ w']) (simp add: a)
  qed
qed

(* 記録した組から先の、どの実行も反例でない。実行の長さと、記録した順の番号の残りについての、辞書式の帰納法による。 *)
lemma no_violation_from:
  assumes "(t, g) \<in> nodes" "reached s g" "same Rel s t" "run s w" "length w \<le> n"
  shows "fst (feed upd (True, g) w)"
  using assms
proof (induction n arbitrary: t g s w)
  case 0 thus ?case by simp
next
  case (Suc n)
  define N where "N = Suc (Max (order ` nodes))"
  have N: "order x < N" if "x \<in> nodes" for x
    unfolding N_def using that finite_nodes by (simp add: less_Suc_eq_le)
  show ?case using Suc.prems
  proof (induction "N - order (t, g)" arbitrary: t g s w rule: less_induct)
    case less
    note node = less.prems(1)
    note tg = nodes_reached[OF node]
    note t = reached_reach[OF tg] and sr = reached_reach[OF less.prems(2)]
    from project[OF less.prems(4) sr t less.prems(3)] obtain w0 where w0: "run t w0" "length w0 \<le> length w"
      "\<forall>e \<in> edges_in w0. R e \<subseteq> Rel" "remdups_adj (view Mon t # views Mon w) = remdups_adj (view Mon t # views Mon w0)" by blast
    from relevant_run[OF w0(1) t sr same_sym[OF less.prems(3)] w0(3)] obtain w1 where w1: "run s w1"
      "list_all2 (\<lambda>a b. fst a = fst b \<and> same Rel (snd a) (snd b)) w0 w1" by blast
    have len: "length w0 \<le> Suc n" using w0(2) less.prems(5) by simp
    (* 記録した組から、探索が調べた遷移で始まる、短い実行は、反例でない。 *)
    have short: "fst (feed upd (True, g) (((e, b), q) # z))"
      if q: "takes t (e, b) q" "alone (t, g) = None \<or> alone (t, g) = Some e" and z: "run q z" "length z \<le> n" for e b q z
    proof -
      from meets[OF node q] obtain r where ok: "fst (upd g b q)" and r: "(r, snd (upd g b q)) \<in> nodes" "same Rel q r" by blast
      have "upd g b q = (True, snd (upd g b q))" using ok by (metis prod.collapse)
      moreover have "fst (feed upd (True, snd (upd g b q)) z)" by (rule Suc.IH[OF r(1) reached_step[OF tg q(1) ok] r(2) z])
      ultimately show ?thesis by simp
    qed
    have "fst (feed upd (True, g) w0)"
    proof (cases "alone (t, g)")
      case None
      show ?thesis
      proof (cases w0)
        case (Cons a z)
        obtain e b q where a: "a = ((e, b), q)" by (metis prod.collapse)
        show ?thesis unfolding Cons a by (rule short) (use w0(1) len None in \<open>simp_all add: Cons a\<close>)
      qed simp
    next
      case (Some e)
      from alone_ok[OF node Some] obtain b q B where q: "takes t (e, b) q" and self: "(state_id t, e, Some (state_id t)) \<in> set edges"
        and inv: "W e \<inter> set Mon = {}" and B: "runs_before t e B" "\<forall>f \<in> B. independent e f" by blast
      have before: "\<forall>f \<in> edges_in u. independent e f" if "run t u" "e \<notin> edges_in u" for u
        using runs_before_run[OF B(1) t that] B(2) by blast
      show ?thesis
      proof (cases "e \<in> edges_in w0")
        case True
        hence "\<exists>a \<in> set w0. fst (fst a) = e" by auto
        from split_list_first_prop[OF this] obtain u a z
          where s: "w0 = u @ a # z" "fst (fst a) = e" "\<forall>a \<in> set u. fst (fst a) \<noteq> e" by blast
        obtain c p' where a: "a = ((e, c), p')" using s(2) by (metis prod.collapse)
        have r: "run t (u @ ((e, c), p') # z)" using w0(1) by (simp add: s(1) a)
        have u: "\<forall>f \<in> edges_in u. independent e f" by (rule before) (use r s(3) in \<open>auto simp: run_append\<close>)
        from front[OF r t self inv u] obtain q' w' where q': "takes t (e, c) q'" "run q' w'" "length w' = length u + length z"
          "remdups_adj (view Mon t # views Mon w0) = remdups_adj (view Mon t # view Mon q' # views Mon w')"
          unfolding s(1) a by blast
        have "fst (feed upd (True, g) (((e, c), q') # w'))"
          by (rule short) (use q' len Some in \<open>simp_all add: s(1)\<close>)
        moreover have "fst (feed upd (True, g) w0) = fst (feed upd (True, g) (((e, c), q') # w'))"
          by (rule continue[OF tg w0(1)]) (use q' in simp_all)
        ultimately show ?thesis by simp
      next
        case False
        note qr = takes_reach[OF t q]
        have M: "set Mon \<subseteq> - W e" using inv by blast
        have "state_id q = state_id t" using edge_unique[OF takes_edge[OF q t] self] by simp
        hence tq: "same (- W e) t q" using takes_frame[OF q t] by (simp add: same_def)
        from shift_run[OF w0(1) t qr tq before[OF w0(1) False]] obtain w' where w': "run q w'" "length w' = length w0"
          "list_all2 (\<lambda>a b. fst a = fst b \<and> same (- W e) (snd a) (snd b)) w0 w'" by blast
        have v: "remdups_adj (view Mon t # views Mon w0) = remdups_adj (view Mon t # views Mon (((e, b), q) # w'))"
          using views_shift[OF w'(3) M] view_same[OF tq M] by simp
        from meets[OF node q] Some obtain r where ok: "fst (upd g b q)" and r: "(r, snd (upd g b q)) \<in> nodes" "same Rel q r"
          "order (t, g) < order (r, snd (upd g b q))" by blast
        have "N - order (r, snd (upd g b q)) < N - order (t, g)" using r(3) N[OF node] by simp
        from less.hyps[OF this r(1) reached_step[OF tg q ok] r(2) w'(1)] have "fst (feed upd (True, snd (upd g b q)) w')" using w'(2) len by simp
        moreover have "upd g b q = (True, snd (upd g b q))" using ok by (metis prod.collapse)
        ultimately have "fst (feed upd (True, g) (((e, b), q) # w'))" by simp
        moreover have "fst (feed upd (True, g) w0) = fst (feed upd (True, g) (((e, b), q) # w'))"
          by (rule continue[OF tg w0(1) _ v]) (use q w'(1) in simp)
        ultimately show ?thesis by simp
      qed
    qed
    moreover have "fst (feed upd (True, g) w) = fst (feed upd (True, g) w1)"
      by (rule continue[OF less.prems(2,4) w1(1)])
         (use w0(4) views_shift[OF w1(2) rel_mon] view_same[OF less.prems(3) rel_mon] in simp)
    moreover have "feed upd (True, g) w0 = feed upd (True, g) w1"
      by (rule feed_same[OF w1(2) run_states[OF t w0(1)] run_states[OF sr w1(1)]])
    ultimately show ?case by simp
  qed
qed

(* 削減をした探索が反例を見つけずに終わったとき、モデルのどの実行についても、モニターは真を返す。 *)
theorem reductions_keep_the_verdict:
  assumes s: "s \<in> set init_finite" and w: "run s w"
  shows "fst (feed upd (minit s) w)"
proof -
  from starts[OF s] obtain r where ok: "fst (minit s)" and r: "(r, snd (minit s)) \<in> nodes" "same Rel s r" by blast
  have m: "minit s = (True, snd (minit s))" using ok by (metis prod.collapse)
  hence "reached s (snd (minit s))" unfolding reached_def using s by (intro exI[of _ s] exI[of _ "[]"]) simp
  from no_violation_from[OF r(1) this r(2) w order_refl] have "fst (feed upd (True, snd (minit s)) w)" .
  with m show ?thesis by simp
qed

end

end
