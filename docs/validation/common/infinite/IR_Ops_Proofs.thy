(* 内部表現の演算（IR_Ops_Spec）の正しさ（CSP_Proofs の証明の方針の層2）：
   演算の結果の遷移系は、演算の対象の遷移系に、対応する CSP の演算子を施したものである。
   遷移系は、内部表現から直接定めた無限モードのもの（Model_Of_IR_Proofs の denotes_step）である。
   内部表現から生成したモデルの遷移系は、これと強双模倣なので（ir_bisimilar）、生成したモデルについても同じことが成り立つ。

   演算は、IST を式の位置にもつ内部表現の上で定めてある。したがって、この理論の意味関数は、IST の意味を決める：
   IST に名前の捕獲がないとき、それは、言語グルーの render が書いた式の意味に等しい（Glue_Spec の glue_meaning）。
   したがって、IST の内部表現の遷移系と、各 IST を render した内部表現の遷移系は、強双模倣である（Glue_Proofs の render_correct）。 *)
theory IR_Ops_Proofs imports Glue_Spec IR_Ops_Spec Model_Of_IR_Proofs begin

(* 名前 n をもつ可視イベント（名前とフィールドの値の組）の集合。 *)
definition named :: "chan_name list \<Rightarrow> (chan_name \<times> 'v option) set" where "named H = {a. fst a \<in> set H}"

(* 名前の改名による、可視イベントの写像。 *)
definition new_event :: "(chan_name \<times> chan_name) list \<Rightarrow> chan_name \<times> 'v option \<Rightarrow> chan_name \<times> 'v option" where
  "new_event R a = (rename_name R (fst a), snd a)"

(* 状態空間は、状態の宣言だけで決まる。 *)
lemma states_cong: "ir_states M = ir_states M' \<Longrightarrow> ir_model_base.StateSpace M D = ir_model_base.StateSpace M' D"
  by (simp add: ir_model_base.StateSpace_def)

(* イベントパターンが表すイベントは、チャネルの宣言だけで決まる。 *)
lemma events_cong:
  "ir_channels M = ir_channels M' \<Longrightarrow>
   ir_model_base.denotes_event_pattern M D l s p r = ir_model_base.denotes_event_pattern M' D l s p r"
proof (induction p)
  case (Tau o') thus ?case by (cases o') (simp_all add: ir_model_base.denotes_event_pattern.simps)
qed (simp_all add: ir_model_base.denotes_event_pattern.simps)

(* イベントパターンの式が指す変数は、遷移元の状態の状態変数 vs であり、リテラルは変数を指さない。 *)
definition pattern_scoped :: "var_name list \<Rightarrow> event_pattern \<Rightarrow> bool" where
  "pattern_scoped vs ev \<longleftrightarrow> (case inner_pattern ev of Send c e \<Rightarrow> scoped [] vs [] e | Chan c l \<Rightarrow> scoped [] [] [] l | _ \<Rightarrow> True)"

(* 演算の対象は、IST を式の位置にもつ内部表現である。 *)
locale ist_meaning = ir_meaning denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post
  for denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal :: "ist \<Rightarrow> 'v" and denotes_send denotes_leaf tree_of denotes_post
begin

lemma tau_events:
  "(c, m) \<in> events_of M (event_pattern_t.Tau (Some p)) r \<longleftrightarrow> (\<exists>a. c = event.Tau (Some a) \<and> (Visible a, m) \<in> events_of M p r)"
  by (auto simp: ir_model_base.denotes_event_pattern.simps)

lemma recv_events:
  "(c, m) \<in> events_of M (Recv d x) r \<longleftrightarrow>
   (\<exists>v. c = Visible (d, Some v) \<and> m = [x \<mapsto> v] \<and> (\<exists>t. (d, t) \<in> set (ir_channels M) \<and> v \<in> denotes_type t))"
  by (auto simp: ir_model_base.denotes_event_pattern.simps)

section \<open>生成したモデル\<close>

(* M' の遷移系が、M の遷移系のイベントを f で書き換えたものであるとき、M' から生成したモデルと、M から生成したモデルのイベントを
   f で書き換えたものは、強双模倣である。イベントは、その名前とフィールドの値の組で比べる。 *)
lemma models_relabel:
  assumes A: "model_infinite_steps_of_ir M denotes_type denotes_literal denotes_send denotes_leaf tree_of nt sv ev eo si es se en ie denotes_post ii gi ti"
    and B: "model_infinite_steps_of_ir M' denotes_type denotes_literal denotes_send denotes_leaf tree_of nt' sv' ev' eo' si' es' se' en' ie' denotes_post ii' gi' ti'"
    and ty: "ir_typed M" "ir_typed M'"
    and op: "denotes_init M' = denotes_init M" "denotes_step M' = lts_relabel f (denotes_step M)" "denotes_term M' = denotes_term M"
  shows "lts_bisimilar ii' (lts_relabel (map_event ev') (step_of si' es' ie' gi' ti')) (model_infinite_steps.terminates si' es' gi')
                       ii (lts_relabel f (lts_relabel (map_event ev) (step_of si es ie gi ti))) (model_infinite_steps.terminates si es gi)"
proof (rule bisimilar_trans)
  show "lts_bisimilar ii' (lts_relabel (map_event ev') (step_of si' es' ie' gi' ti')) (model_infinite_steps.terminates si' es' gi')
          (denotes_init M) (lts_relabel f (denotes_step M)) (denotes_term M)"
    using model_infinite_steps_of_ir.ir_bisimilar[OF B ty(2)] unfolding op .
  show "lts_bisimilar (denotes_init M) (lts_relabel f (denotes_step M)) (denotes_term M)
          ii (lts_relabel f (lts_relabel (map_event ev) (step_of si es ie gi ti))) (model_infinite_steps.terminates si es gi)"
    by (rule bisimilar_sym[OF relabel_cong[OF model_infinite_steps_of_ir.ir_bisimilar[OF A ty(1)]]])
qed

section \<open>隠蔽\<close>

lemma hide_events:
  "(c, m) \<in> events_of M (hide_pattern H p) r \<longleftrightarrow> (\<exists>b. c = hide_event (named H) b \<and> (b, m) \<in> events_of M p r)"
proof (cases p)
  case (Tau o')
  have "hide_event (named H) b = b" if "(b, m) \<in> events_of M (event_pattern_t.Tau o') r" for b m
    using that by (cases o') (auto simp: ir_model_base.denotes_event_pattern.simps)
  hence "(\<exists>b. c = hide_event (named H) b \<and> (b, m) \<in> events_of M (event_pattern_t.Tau o') r) \<longleftrightarrow> (c, m) \<in> events_of M (event_pattern_t.Tau o') r" by metis
  thus ?thesis unfolding Tau by (simp add: hide_pattern_def)
next
  case (Recv d x)
  have "(\<exists>b. c = hide_event (named H) b \<and> (b, m) \<in> events_of M (Recv d x) r) \<longleftrightarrow>
        (\<exists>v. c = hide_event (named H) (Visible (d, Some v)) \<and> m = [x \<mapsto> v] \<and> (\<exists>t. (d, t) \<in> set (ir_channels M) \<and> v \<in> denotes_type t))"
    by (auto simp: ir_model_base.denotes_event_pattern.simps simp del: hide_event.simps)
  thus ?thesis unfolding Recv by (auto simp: hide_pattern_def named_def ir_model_base.denotes_event_pattern.simps)
qed (auto simp: hide_pattern_def named_def ir_model_base.denotes_event_pattern.simps)

(* 隠蔽した内部表現の遷移系は、もとの遷移系の隠蔽である。 *)
theorem hide_correct:
  assumes "hide H M = Ok M'"
  shows "denotes_init M' = denotes_init M" "denotes_step M' = lts_hide (named H) (denotes_step M)" "denotes_term M' = denotes_term M"
proof -
  let ?h = "\<lambda>e. e\<lparr>e_pattern := hide_pattern H (e_pattern e)\<rparr>"
  have M': "M' = M\<lparr>ir_edges := map ?h (ir_edges M)\<rparr>" using assms unfolding hide_def by (auto split: if_splits)
  have S: "states_of M' = states_of M" by (rule states_cong) (simp add: M')
  have E: "events_of M' p r = events_of M p r" for p r by (rule events_cong) (simp add: M')
  show "denotes_init M' = denotes_init M" by (intro ext) (simp add: denotes_init_def S, simp add: M')
  show "denotes_term M' = denotes_term M" by (intro ext) (simp add: denotes_term_def M')
  show "denotes_step M' = lts_hide (named H) (denotes_step M)"
  proof (intro ext iffI)
    fix t c t' assume "denotes_step M' t c t'"
    then obtain i m where i: "i \<in> set (ir_edges M)" "t' \<in> states_of M" "e_src i = fst t" "e_dst i = fst t'"
      "(c, m) \<in> events_of M (hide_pattern H (e_pattern i)) (snd t)" "guard_holds (e_guard i) m (snd t)" "denotes_post (e_post i) m (snd t) (snd t')"
      unfolding denotes_step_def S E by (auto simp: M')
    from i(5)[unfolded hide_events] obtain b where "c = hide_event (named H) b" "(b, m) \<in> events_of M (e_pattern i) (snd t)" by blast
    thus "lts_hide (named H) (denotes_step M) t c t'" unfolding lts_relabel_def denotes_step_def using i by blast
  next
    fix t c t' assume "lts_hide (named H) (denotes_step M) t c t'"
    then obtain b i m where c: "c = hide_event (named H) b" and i: "i \<in> set (ir_edges M)" "t' \<in> states_of M" "e_src i = fst t" "e_dst i = fst t'"
      "(b, m) \<in> events_of M (e_pattern i) (snd t)" "guard_holds (e_guard i) m (snd t)" "denotes_post (e_post i) m (snd t) (snd t')"
      unfolding lts_relabel_def denotes_step_def by blast
    have "(c, m) \<in> events_of M (hide_pattern H (e_pattern i)) (snd t)" unfolding hide_events using c i(5) by blast
    moreover have "?h i \<in> set (ir_edges M')" using i(1) by (simp add: M')
    ultimately show "denotes_step M' t c t'" unfolding denotes_step_def S E using i(2-4,6,7) by (intro conjI bexI[of _ "?h i"] exI[of _ m]) simp_all
  qed
qed

section \<open>改名\<close>

(* 受信フィールドをもつイベントパターンのチャネルは、宣言されている（IR_ja.md の不変条件7）。 *)
definition receives_declared :: "ir \<Rightarrow> bool" where
  "receives_declared M \<longleftrightarrow> (\<forall>i \<in> set (ir_edges M). \<forall>c x. recv_of (e_pattern i) = Some (c, x) \<longrightarrow> c \<in> fst ` set (ir_channels M))"

lemma rename_of:
  assumes ch: "\<And>c v. c \<in> fst ` set (ir_channels M) \<Longrightarrow>
      (\<exists>t. (rename_name R c, t) \<in> set (ir_channels M') \<and> v \<in> denotes_type t) \<longleftrightarrow> (\<exists>t. (c, t) \<in> set (ir_channels M) \<and> v \<in> denotes_type t)"
    and d: "\<And>c x. recv_of p = Some (c, x) \<Longrightarrow> c \<in> fst ` set (ir_channels M)"
  shows "(c, m) \<in> events_of M' (rename_pattern R p) r \<longleftrightarrow> (\<exists>b. c = map_event (new_event R) b \<and> (b, m) \<in> events_of M p r)"
  using d
proof (induction p arbitrary: c)
  case (Tau o')
  show ?case
  proof (cases o')
    case None thus ?thesis by (auto simp: ir_model_base.denotes_event_pattern.simps)
  next
    case (Some q)
    have IH: "(c, m) \<in> events_of M' (rename_pattern R q) r \<longleftrightarrow> (\<exists>b. c = map_event (new_event R) b \<and> (b, m) \<in> events_of M q r)" for c
      using Tau.IH[of q] Tau.prems Some by simp
    have v: "(Visible a, m) \<in> events_of M' (rename_pattern R q) r \<longleftrightarrow> (\<exists>a'. a = new_event R a' \<and> (Visible a', m) \<in> events_of M q r)" for a
    proof -
      have "Visible a = map_event (new_event R) b \<longleftrightarrow> (\<exists>a'. b = Visible a' \<and> a = new_event R a')" for b by (cases b) auto
      thus ?thesis unfolding IH by simp blast
    qed
    have "(\<exists>b. c = map_event (new_event R) b \<and> (\<exists>a. b = event.Tau (Some a) \<and> (Visible a, m) \<in> events_of M q r)) \<longleftrightarrow>
          (\<exists>a. c = map_event (new_event R) (event.Tau (Some a)) \<and> (Visible a, m) \<in> events_of M q r)" by blast
    also have "\<dots> \<longleftrightarrow> (\<exists>a. c = event.Tau (Some a) \<and> (\<exists>a'. a = new_event R a' \<and> (Visible a', m) \<in> events_of M q r))"
      by (simp del: split_paired_Ex) blast
    finally show ?thesis unfolding Some rename_pattern.simps tau_events v by (rule sym)
  qed
next
  case (Recv d x)
  have "d \<in> fst ` set (ir_channels M)" using Recv by simp
  hence "(c, m) \<in> events_of M' (rename_pattern R (Recv d x)) r \<longleftrightarrow>
      (\<exists>v. c = Visible (rename_name R d, Some v) \<and> m = [x \<mapsto> v] \<and> (\<exists>t. (d, t) \<in> set (ir_channels M) \<and> v \<in> denotes_type t))"
    unfolding rename_pattern.simps recv_events by (simp only: ch)
  moreover have "map_event (new_event R) (Visible (d, Some v)) = Visible (rename_name R d, Some v)" for v by (simp add: new_event_def)
  ultimately show ?case unfolding recv_events by metis
qed (auto simp: ir_model_base.denotes_event_pattern.simps new_event_def)

(* 改名した内部表現の遷移系は、もとの遷移系の改名である。 *)
theorem rename_correct:
  assumes ok: "rename R M = Ok M'" and rd: "receives_declared M"
  shows "denotes_init M' = denotes_init M" "denotes_step M' = lts_rename (new_event R) (denotes_step M)" "denotes_term M' = denotes_term M"
proof -
  let ?h = "\<lambda>e. e\<lparr>e_pattern := rename_pattern R (e_pattern e)\<rparr>"
  let ?C = "remdups (map (\<lambda>(c, t). (rename_name R c, t)) (ir_channels M))"
  have M': "M' = M\<lparr>ir_channels := ?C, ir_edges := map ?h (ir_edges M)\<rparr>" and ag: "common_channels_have_same_type ?C ?C"
    using ok unfolding rename_def Let_def by (auto split: if_splits)
  have S: "states_of M' = states_of M" by (rule states_cong) (simp add: M')
  have ch: "(\<exists>t. (rename_name R c, t) \<in> set (ir_channels M') \<and> v \<in> denotes_type t) \<longleftrightarrow> (\<exists>t. (c, t) \<in> set (ir_channels M) \<and> v \<in> denotes_type t)"
    if "c \<in> fst ` set (ir_channels M)" for c v
  proof -
    from that obtain u where u: "(c, u) \<in> set (ir_channels M)" by auto
    have in_C: "(rename_name R d, t) \<in> set ?C" if "(d, t) \<in> set (ir_channels M)" for d t using that by force
    have same: "t = u" if "(rename_name R c, t) \<in> set ?C" for t
      using ag that in_C[OF u] unfolding common_channels_have_same_type_def by fast
    have C: "ir_channels M' = ?C" by (simp add: M')
    show ?thesis unfolding C using same in_C u by blast
  qed
  have E: "(c, m) \<in> events_of M' (rename_pattern R (e_pattern i)) r \<longleftrightarrow> (\<exists>b. c = map_event (new_event R) b \<and> (b, m) \<in> events_of M (e_pattern i) r)"
    if "i \<in> set (ir_edges M)" for i c m r
    using rename_of[of M R M', OF ch] rd that unfolding receives_declared_def by blast
  show "denotes_init M' = denotes_init M" by (intro ext) (simp add: denotes_init_def S, simp add: M')
  show "denotes_term M' = denotes_term M" by (intro ext) (simp add: denotes_term_def M')
  show "denotes_step M' = lts_rename (new_event R) (denotes_step M)"
  proof (intro ext iffI)
    fix t c t' assume "denotes_step M' t c t'"
    then obtain i m where i: "i \<in> set (ir_edges M)" "t' \<in> states_of M" "e_src i = fst t" "e_dst i = fst t'"
      "(c, m) \<in> events_of M' (rename_pattern R (e_pattern i)) (snd t)" "guard_holds (e_guard i) m (snd t)" "denotes_post (e_post i) m (snd t) (snd t')"
      unfolding denotes_step_def S by (auto simp: M')
    from i(5)[unfolded E[OF i(1)]] obtain b where "c = map_event (new_event R) b" "(b, m) \<in> events_of M (e_pattern i) (snd t)" by blast
    thus "lts_rename (new_event R) (denotes_step M) t c t'" unfolding lts_relabel_def denotes_step_def using i by blast
  next
    fix t c t' assume "lts_rename (new_event R) (denotes_step M) t c t'"
    then obtain b i m where c: "c = map_event (new_event R) b" and i: "i \<in> set (ir_edges M)" "t' \<in> states_of M" "e_src i = fst t" "e_dst i = fst t'"
      "(b, m) \<in> events_of M (e_pattern i) (snd t)" "guard_holds (e_guard i) m (snd t)" "denotes_post (e_post i) m (snd t) (snd t')"
      unfolding lts_relabel_def denotes_step_def by blast
    have "(c, m) \<in> events_of M' (rename_pattern R (e_pattern i)) (snd t)" unfolding E[OF i(1)] using c i(5) by blast
    moreover have "?h i \<in> set (ir_edges M')" using i(1) by (simp add: M')
    ultimately show "denotes_step M' t c t'" unfolding denotes_step_def S using i(2-4,6,7) by (intro conjI bexI[of _ "?h i"] exI[of _ m]) simp_all
  qed
qed

end

section \<open>並行合成の状態\<close>

(* 状態 ID の組から作る状態 ID は、異なる組に対して異なる。 *)
lemma esc_split: "parallel_escape_state_id a @ ''__'' @ x = parallel_escape_state_id a' @ ''__'' @ y \<Longrightarrow> a = a' \<and> x = y"
proof (induction a arbitrary: a')
  case Nil thus ?case by (cases a') (auto split: if_splits)
next
  case (Cons c s) thus ?case by (cases a') (auto split: if_splits)
qed

lemma esc_inj: "parallel_escape_state_id a = parallel_escape_state_id b \<Longrightarrow> a = b"
  using esc_split[of a "[]" b "[]"] by simp

lemma pair_id_inj: "parallel_state_id a b = parallel_state_id a' b' \<longleftrightarrow> a = a' \<and> b = b'"
  unfolding parallel_state_id_def using esc_split esc_inj by blast

(* 左右の状態変数の値から作る、積の状態の状態変数の値。 *)
definition join :: "'v env \<Rightarrow> 'v env \<Rightarrow> 'v env" where
  "join r1 r2 n = (if \<exists>k. n = k @ ''_1'' then r1 (butlast (butlast n)) else if \<exists>k. n = k @ ''_2'' then r2 (butlast (butlast n)) else None)"

lemma join_1: "join r1 r2 (n @ ''_1'') = r1 n" by (simp add: join_def butlast_append)
lemma join_2: "join r1 r2 (n @ ''_2'') = r2 n" by (simp add: join_def butlast_append)
lemma join_other: "(\<And>k. n \<noteq> k @ ''_1'') \<Longrightarrow> (\<And>k. n \<noteq> k @ ''_2'') \<Longrightarrow> join r1 r2 n = None" by (simp add: join_def)

lemma join_split:
  assumes "\<And>n. r n \<noteq> None \<Longrightarrow> (\<exists>k. n = k @ ''_1'') \<or> (\<exists>k. n = k @ ''_2'')"
  shows "r = join (\<lambda>n. r (n @ ''_1'')) (\<lambda>n. r (n @ ''_2''))"
proof
  fix n
  consider k where "n = k @ ''_1''" | k where "n = k @ ''_2''" | "\<And>k. n \<noteq> k @ ''_1''" "\<And>k. n \<noteq> k @ ''_2''" by blast
  thus "r n = join (\<lambda>n. r (n @ ''_1'')) (\<lambda>n. r (n @ ''_2'')) n"
  proof cases
    case 3 thus ?thesis using assms[of n] join_other[of n] by metis
  qed (simp_all add: join_1 join_2)
qed

lemma join_inj: "join r1 r2 = join r1' r2' \<longleftrightarrow> r1 = r1' \<and> r2 = r2'"
proof
  assume e: "join r1 r2 = join r1' r2'"
  have "r1 n = r1' n \<and> r2 n = r2' n" for n
    using fun_cong[OF e, of "n @ ''_1''"] fun_cong[OF e, of "n @ ''_2''"] by (simp add: join_1 join_2)
  thus "r1 = r1' \<and> r2 = r2'" by blast
qed simp

(* 左右の状態の組に対応する、積の状態。 *)
definition pair_of :: "(state_id \<times> 'v env) \<times> (state_id \<times> 'v env) \<Rightarrow> state_id \<times> 'v env" where
  "pair_of s = (parallel_state_id (fst (fst s)) (fst (snd s)), join (snd (fst s)) (snd (snd s)))"

lemma pair_of_inj: "pair_of s = pair_of t \<longleftrightarrow> s = t"
  by (cases s; cases t) (auto simp: pair_of_def pair_id_inj join_inj)

section \<open>並行合成\<close>

(* map_ident は、識別子を変えない置き換えのとき、式を変えない。 *)
lemma map_ident_id: "map_ident (\<lambda>i. i) e = e" "map_ident_part (\<lambda>i. i) p = p"
  by (induction e and p) (simp_all add: map_idI)

(* IST の意味関数の条件は Glue_Spec の ist_denotation である。内部表現の式の意味は、どれも denotes が与える。 *)
locale ist_builtin = ist_meaning denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post +
  ist_denotation denotes is_true denotes_type pair state_value member_value lookup
  for denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of denotes_post
    and denotes is_true pair state_value member_value lookup +
  assumes literal_value: "denotes_literal l = denotes l Map.empty Map.empty Map.empty"
    and send_value: "denotes_send e r = denotes e Map.empty r Map.empty"
    and guard_value: "ir_meaning.guard_holds denotes_leaf tree_of g m r = is_true (denotes g m r Map.empty)"
    and post_value: "denotes_post p m r r' = is_true (denotes p m r r')"
begin

abbreviation denotes_value :: "ist \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v" where "denotes_value e m r \<equiv> denotes e m r Map.empty"

lemma recv_value: "m x = Some u \<Longrightarrow> denotes_value (RecvVar x) m r = u" by (simp add: recv_var)
lemma guard_conj: "guard_holds (Conj gs) m r \<longleftrightarrow> (\<forall>g \<in> set gs. guard_holds g m r)" by (simp add: guard_value conj)
lemma guard_equal: "guard_holds (Equal e f) m r \<longleftrightarrow> denotes_value e m r = denotes_value f m r" by (simp add: guard_value equal)
lemma post_conjoin: "denotes_post (Conjoin ps) m r r' \<longleftrightarrow> (\<forall>p \<in> set ps. denotes_post p m r r')" by (simp add: post_value conjoin)
lemma post_renamevars: "denotes_post (RenameVars p vs) m r r' \<longleftrightarrow> denotes_post p m r r'" by (simp add: post_value renamevars)
lemma post_keep: "v \<in> dom r \<Longrightarrow> v \<in> dom r' \<Longrightarrow> denotes_post (keep_var v) m r r' \<longleftrightarrow> r' v = r v"
  by (auto simp: post_value keep_var_def keepvars pre_var post_var)

(* 識別子の名前に接尾辞 x を付けた式の値は、もとの名前にもとの値を与えたときの、もとの式の値である。 *)
lemma value_suffix: "(\<And>n. m' (n @ x) = m n) \<Longrightarrow> (\<And>n. r' (n @ x) = r n) \<Longrightarrow> (\<And>n. s' (n @ x) = s n) \<Longrightarrow>
    denotes (add_suffix x e) m' r' s' = denotes e m r s"
  unfolding add_suffix_def by (rule replace) (simp_all add: recv_var pre_var post_var)
lemma value_add_suffix: "(\<And>n. m' (n @ x) = m n) \<Longrightarrow> (\<And>n. r' (n @ x) = r n) \<Longrightarrow> denotes_value (add_suffix x e) m' r' = denotes_value e m r"
  by (rule value_suffix) simp_all
lemma guard_add_suffix: "(\<And>n. m' (n @ x) = m n) \<Longrightarrow> (\<And>n. r' (n @ x) = r n) \<Longrightarrow> guard_holds (add_suffix x g) m' r' = guard_holds g m r"
  unfolding guard_value by (subst value_add_suffix[of m' x m r' r]) simp_all
lemma post_add_suffix: "(\<And>n. m' (n @ x) = m n) \<Longrightarrow> (\<And>n. r' (n @ x) = r n) \<Longrightarrow> (\<And>n. s' (n @ x) = s n) \<Longrightarrow>
    denotes_post (add_suffix x p) m' r' s' = denotes_post p m r s"
  unfolding post_value by (subst value_suffix[of m' x m r' r s' s]) simp_all

(* 式の値は、式に現れない識別子の値によらない。 *)
lemma value_frame:
  assumes "\<And>n c. (NRecv, n, c) \<in> set (names_in_ist e) \<Longrightarrow> m n = m' n" "\<And>n c. (NPre, n, c) \<in> set (names_in_ist e) \<Longrightarrow> r n = r' n"
    "\<And>n c. (NPost, n, c) \<in> set (names_in_ist e) \<Longrightarrow> s n = s' n"
  shows "denotes e m r s = denotes e m' r' s'"
proof -
  have "denotes (map_ident (\<lambda>i. i) e) m r s = denotes e m' r' s'"
    by (rule replace) (simp_all add: recv_var pre_var post_var assms)
  thus ?thesis unfolding map_ident_id .
qed
lemma guard_frame: "(\<And>n c. (NRecv, n, c) \<in> set (names_in_ist g) \<Longrightarrow> m n = m' n) \<Longrightarrow> guard_holds g m r = guard_holds g m' r"
  unfolding guard_value by (subst value_frame[of g m m' r r Map.empty Map.empty]) simp_all
lemma post_frame: "(\<And>n c. (NRecv, n, c) \<in> set (names_in_ist p) \<Longrightarrow> m n = m' n) \<Longrightarrow> denotes_post p m r r' = denotes_post p m' r r'"
  unfolding post_value by (subst value_frame[of p m m' r r r' r']) simp_all

(* 受信変数を式に置き換えた式の値は、受信変数の値を、置き換える式の値にしたときの、もとの式の値である。
   置き換える式は、事後の状態変数を読まない。 *)
lemma value_substs:
  assumes "\<And>y t. (y, t) \<in> set \<sigma> \<Longrightarrow> denotes t m r s = denotes_value t m r"
  shows "denotes (subst_recv_vars \<sigma> e) m r s = denotes e (\<lambda>n. case map_of \<sigma> n of Some t \<Rightarrow> Some (denotes_value t m r) | None \<Rightarrow> m n) r s"
  unfolding subst_recv_vars_def by (rule replace) (auto simp: recv_var pre_var post_var assms[OF map_of_SomeD] split: option.split)
lemma guard_substs: "guard_holds (subst_recv_vars \<sigma> g) m r = guard_holds g (\<lambda>n. case map_of \<sigma> n of Some t \<Rightarrow> Some (denotes_value t m r) | None \<Rightarrow> m n) r"
  unfolding guard_value by (subst value_substs) simp_all
lemma post_substs:
  assumes "\<And>y t n c. (y, t) \<in> set \<sigma> \<Longrightarrow> (NPost, n, c) \<notin> set (names_in_ist t)"
  shows "denotes_post (subst_recv_vars \<sigma> p) m r r' = denotes_post p (\<lambda>n. case map_of \<sigma> n of Some t \<Rightarrow> Some (denotes_value t m r) | None \<Rightarrow> m n) r r'"
proof -
  have "denotes t m r r' = denotes_value t m r" if "(y, t) \<in> set \<sigma>" for y t by (rule value_frame) (use assms[OF that] in auto)
  thus ?thesis unfolding post_value by (subst value_substs) simp_all
qed

(* チャネルのリテラルの値は、状態変数の値によらない。 *)
definition literals_constant :: "ir \<Rightarrow> bool" where
  "literals_constant M \<longleftrightarrow> (\<forall>i \<in> set (ir_edges M). \<forall>c l r. e_pattern i = Chan c l \<longrightarrow> denotes_value l Map.empty r = denotes_literal l)"

lemma simple_events:
  "(c, m) \<in> events_of M (EvName d) r \<longleftrightarrow> c = Visible (d, None) \<and> m = Map.empty"
  "(c, m) \<in> events_of M (Chan d l) r \<longleftrightarrow> c = Visible (d, Some (denotes_literal l)) \<and> m = Map.empty"
  "(c, m) \<in> events_of M (Send d x) r \<longleftrightarrow> c = Visible (d, Some (denotes_send x r)) \<and> m = Map.empty"
  "(c, m) \<in> events_of M (event_pattern_t.Tau None) r \<longleftrightarrow> c = event.Tau None \<and> m = Map.empty"
  "(c, m) \<in> events_of M event_pattern_t.Tick r \<longleftrightarrow> c = event.Tick \<and> m = Map.empty"
  by (auto simp: ir_model_base.denotes_event_pattern.simps)

lemma add_suffix_literal: "denotes_literal (add_suffix x l) = denotes_literal l"
  unfolding literal_value by (rule value_add_suffix) simp_all

lemma add_suffix_send: "(\<And>n. r' (n @ x) = r n) \<Longrightarrow> denotes_send (add_suffix x e) r' = denotes_send e r"
  unfolding send_value by (rule value_add_suffix) simp_all

lemma map_pattern_tau: "map_pattern ex bd (event_pattern_t.Tau o') = event_pattern_t.Tau (map_option (map_pattern ex bd) o')"
  by (cases o') simp_all

(* 接尾辞を付けたイベントパターンは、同じイベントを表し、受信変数の名前に接尾辞を付ける。 *)
lemma add_suffix_to_pattern_events:
  assumes r: "\<And>n. r' (n @ x) = r n"
    and ch: "\<And>d y v. recv_of p = Some (d, y) \<Longrightarrow>
      (\<exists>t. (d, t) \<in> set (ir_channels M') \<and> v \<in> denotes_type t) \<longleftrightarrow> (\<exists>t. (d, t) \<in> set (ir_channels M) \<and> v \<in> denotes_type t)"
  shows "(\<exists>m'. (c, m') \<in> events_of M' (add_suffix_to_pattern x p) r' \<and> Q (\<lambda>n. m' (n @ x))) \<longleftrightarrow> (\<exists>m. (c, m) \<in> events_of M p r \<and> Q m)"
  using ch
proof (induction p arbitrary: c)
  case (Tau o')
  show ?case
  proof (cases o')
    case None thus ?thesis by (simp add: add_suffix_to_pattern_def simple_events)
  next
    case (Some q)
    have IH: "(\<exists>m'. (c, m') \<in> events_of M' (add_suffix_to_pattern x q) r' \<and> Q (\<lambda>n. m' (n @ x))) \<longleftrightarrow> (\<exists>m. (c, m) \<in> events_of M q r \<and> Q m)" for c
      by (rule Tau.IH) (use Some Tau.prems in simp_all)
    have p: "add_suffix_to_pattern x (event_pattern_t.Tau (Some q)) = event_pattern_t.Tau (Some (add_suffix_to_pattern x q))" by (simp add: add_suffix_to_pattern_def)
    have "(\<exists>m'. (c, m') \<in> events_of M' (event_pattern_t.Tau (Some (add_suffix_to_pattern x q))) r' \<and> Q (\<lambda>n. m' (n @ x))) \<longleftrightarrow>
          (\<exists>a. c = event.Tau (Some a) \<and> (\<exists>m'. (Visible a, m') \<in> events_of M' (add_suffix_to_pattern x q) r' \<and> Q (\<lambda>n. m' (n @ x))))"
      unfolding tau_events by blast
    also have "\<dots> \<longleftrightarrow> (\<exists>m. (c, m) \<in> events_of M (event_pattern_t.Tau (Some q)) r \<and> Q m)" unfolding IH tau_events by blast
    finally show ?thesis unfolding Some p .
  qed
next
  case (Recv d y)
  have e: "(\<lambda>n. [y @ x \<mapsto> v] (n @ x)) = [y \<mapsto> v]" for v by (rule ext) simp
  have "(\<exists>t. (d, t) \<in> set (ir_channels M') \<and> v \<in> denotes_type t) \<longleftrightarrow> (\<exists>t. (d, t) \<in> set (ir_channels M) \<and> v \<in> denotes_type t)" for v
    by (rule Recv) simp
  note h = this
  have p: "add_suffix_to_pattern x (Recv d y) = Recv d (y @ x)" by (simp add: add_suffix_to_pattern_def)
  show ?case unfolding p recv_events h by (metis e)
next
  case (Send d e)
  have p: "add_suffix_to_pattern x (Send d e) = Send d (add_suffix x e)" by (simp add: add_suffix_to_pattern_def)
  show ?case unfolding p simple_events add_suffix_send[of r' x r, OF r] by simp
next
  case (Chan d l)
  have p: "add_suffix_to_pattern x (Chan d l) = Chan d (add_suffix x l)" by (simp add: add_suffix_to_pattern_def)
  show ?case unfolding p simple_events add_suffix_literal by simp
qed (simp_all add: add_suffix_to_pattern_def simple_events)

(* 値の決まったフィールドをもつイベントパターン（リテラルか、送る式）が表すイベント。 *)
lemma fixed_pattern:
  assumes p: "p = Chan d e \<or> p = Send d e" and r: "\<And>n. r' (n @ x) = r n"
    and k: "p = Chan d e \<longrightarrow> denotes_value e Map.empty r = denotes_literal e"
  shows "(c, m) \<in> events_of M p r \<longleftrightarrow> c = Visible (d, Some (denotes_value e Map.empty r)) \<and> m = Map.empty"
    and "(c, m) \<in> events_of M' (add_suffix_to_pattern x p) r' \<longleftrightarrow> c = Visible (d, Some (denotes_value e Map.empty r)) \<and> m = Map.empty"
    and "denotes_value (add_suffix x e) Map.empty r' = denotes_value e Map.empty r"
proof -
  show v: "denotes_value (add_suffix x e) Map.empty r' = denotes_value e Map.empty r" by (rule value_add_suffix) (simp_all add: r)
  show "(c, m) \<in> events_of M p r \<longleftrightarrow> c = Visible (d, Some (denotes_value e Map.empty r)) \<and> m = Map.empty"
    using p k by (auto simp: simple_events send_value)
  show "(c, m) \<in> events_of M' (add_suffix_to_pattern x p) r' \<longleftrightarrow> c = Visible (d, Some (denotes_value e Map.empty r)) \<and> m = Map.empty"
    using p k v by (auto simp: add_suffix_to_pattern_def simple_events add_suffix_literal send_value)
qed

(* 受信変数を置き換えた後の、受信変数の値。 *)
definition sub :: "(string \<times> ist) list \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env" where
  "sub \<sigma> m r n = (case map_of \<sigma> n of Some t \<Rightarrow> Some (denotes_value t m r) | None \<Rightarrow> m n)"

lemma sub_nil: "(\<lambda>n. sub [] m r (n @ x)) = (\<lambda>n. m (n @ x))" by (simp add: sub_def)
lemma sub_one: "(\<lambda>n. sub [(y @ x, t)] Map.empty r (n @ x)) = [y \<mapsto> denotes_value t Map.empty r]"
  by (rule ext) (simp add: sub_def)
lemma empty_suffix: "(\<lambda>n. (Map.empty :: 'v env) (n @ x)) = Map.empty" by simp

lemma ex_pair:
  assumes "\<And>m1 m2. X m1 \<and> Y m2 \<longleftrightarrow> C \<and> m1 = a \<and> m2 = b"
  shows "(\<exists>m1 m2. X m1 \<and> Y m2 \<and> A m1 \<and> B m2) \<longleftrightarrow> C \<and> A a \<and> B b"
proof -
  have "(\<exists>m1 m2. X m1 \<and> Y m2 \<and> A m1 \<and> B m2) \<longleftrightarrow> (\<exists>m1 m2. (X m1 \<and> Y m2) \<and> A m1 \<and> B m2)" by simp
  also have "\<dots> \<longleftrightarrow> C \<and> A a \<and> B b" unfolding assms by auto
  finally show ?thesis .
qed

(* 単一化したイベントパターンは、両側が共に表すイベントを表す。T d v は、v がチャネル d の型の値であることを表す。 *)
lemma unify_events:
  assumes u: "unify_patterns (add_suffix_to_pattern ''_1'' pa) (add_suffix_to_pattern ''_2'' pb) = Some (ev, extra, \<sigma>a, \<sigma>b)"
    and ka: "\<And>d l. pa = Chan d l \<Longrightarrow> denotes_value l Map.empty r1 = denotes_literal l"
    and kb: "\<And>d l. pb = Chan d l \<Longrightarrow> denotes_value l Map.empty r2 = denotes_literal l"
    and ca: "\<And>d y v. recv_of pa = Some (d, y) \<Longrightarrow> (\<exists>t. (d, t) \<in> set (ir_channels L) \<and> v \<in> denotes_type t) \<longleftrightarrow> T d v"
    and cb: "\<And>d y v. recv_of pb = Some (d, y) \<Longrightarrow> (\<exists>t. (d, t) \<in> set (ir_channels R) \<and> v \<in> denotes_type t) \<longleftrightarrow> T d v"
    and cp: "\<And>d v. (\<exists>t. (d, t) \<in> set (ir_channels P) \<and> v \<in> denotes_type t) \<longleftrightarrow> T d v"
    and ta: "\<And>d v m. (Visible (d, Some v), m) \<in> events_of L pa r1 \<Longrightarrow> T d v"
    and tb: "\<And>d v m. (Visible (d, Some v), m) \<in> events_of R pb r2 \<Longrightarrow> T d v"
  shows "(\<exists>m. (c, m) \<in> events_of P ev (join r1 r2) \<and> (\<forall>g \<in> set extra. guard_holds g m (join r1 r2)) \<and>
              A (\<lambda>n. sub \<sigma>a m (join r1 r2) (n @ ''_1'')) \<and> B (\<lambda>n. sub \<sigma>b m (join r1 r2) (n @ ''_2''))) \<longleftrightarrow>
         (\<exists>m1 m2. (c, m1) \<in> events_of L pa r1 \<and> (c, m2) \<in> events_of R pb r2 \<and> A m1 \<and> B m2)"
proof -
  let ?r = "join r1 r2"
  have ka': "pa = Chan d l \<longrightarrow> denotes_value l Map.empty r1 = denotes_literal l" for d l using ka by blast
  have kb': "pb = Chan d l \<longrightarrow> denotes_value l Map.empty r2 = denotes_literal l" for d l using kb by blast
  consider (ev) d where "pa = EvName d" "pb = EvName d"
    | (ff) d e f where "pa = Chan d e \<or> pa = Send d e" "pb = Chan d f \<or> pb = Send d f"
    | (rf) d x f where "pa = Recv d x" "pb = Chan d f \<or> pb = Send d f"
    | (fr) d e y where "pa = Chan d e \<or> pa = Send d e" "pb = Recv d y"
    | (rr) d x y where "pa = Recv d x" "pb = Recv d y"
    using u by (cases pa; cases pb) (auto simp: add_suffix_to_pattern_def map_pattern_tau split: if_splits)
  thus ?thesis
  proof cases
    case ev
    with u have "ev = EvName d" "extra = []" "\<sigma>a = []" "\<sigma>b = []" by (simp_all add: add_suffix_to_pattern_def)
    thus ?thesis unfolding ev by (simp add: simple_events sub_nil)
  next
    case ff
    note fa = fixed_pattern[of pa d e "?r" "''_1''" r1, OF ff(1) join_1 ka']
    note fb = fixed_pattern[of pb d f "?r" "''_2''" r2, OF ff(2) join_2 kb']
    from u ff have s: "extra = [Equal (add_suffix ''_1'' e) (add_suffix ''_2'' f)]" "\<sigma>a = []" "\<sigma>b = []"
      and "ev = add_suffix_to_pattern ''_1'' pa \<or> ev = add_suffix_to_pattern ''_2'' pb"
      by (auto simp: add_suffix_to_pattern_def)
    from this(4) show ?thesis
    proof
      assume e: "ev = add_suffix_to_pattern ''_1'' pa" show ?thesis unfolding s e using fa fb by (auto simp: sub_nil guard_equal)
    next
      assume e: "ev = add_suffix_to_pattern ''_2'' pb" show ?thesis unfolding s e using fa fb by (auto simp: sub_nil guard_equal)
    qed
  next
    case rf
    note fb = fixed_pattern[of pb d f "?r" "''_2''" r2, OF rf(2) join_2 kb']
    from u rf have s: "ev = add_suffix_to_pattern ''_2'' pb" "extra = []" "\<sigma>a = [(x @ ''_1'', add_suffix ''_2'' f)]" "\<sigma>b = []"
      by (auto simp: add_suffix_to_pattern_def)
    let ?v = "denotes_value f Map.empty r2"
    have "T d ?v" using tb[of d ?v Map.empty] fb(1) by blast
    hence L: "(c, m1) \<in> events_of L pa r1 \<and> c = Visible (d, Some ?v) \<longleftrightarrow> c = Visible (d, Some ?v) \<and> m1 = [x \<mapsto> ?v]" for m1
      using ca[of d x] unfolding rf(1) recv_events by auto
    have "(\<exists>m1 m2. (c, m1) \<in> events_of L pa r1 \<and> (c, m2) \<in> events_of R pb r2 \<and> A m1 \<and> B m2) \<longleftrightarrow>
          c = Visible (d, Some ?v) \<and> A [x \<mapsto> ?v] \<and> B Map.empty"
    proof -
      have "(c, m1) \<in> events_of L pa r1 \<and> (c, m2) \<in> events_of R pb r2 \<longleftrightarrow> c = Visible (d, Some ?v) \<and> m1 = [x \<mapsto> ?v] \<and> m2 = Map.empty" for m1 m2
        unfolding fb(1) using L[of m1] by argo
      thus ?thesis by (rule ex_pair)
    qed
    moreover have "(\<exists>m. (c, m) \<in> events_of P ev ?r \<and> (\<forall>g \<in> set extra. guard_holds g m ?r) \<and>
              A (\<lambda>n. sub \<sigma>a m ?r (n @ ''_1'')) \<and> B (\<lambda>n. sub \<sigma>b m ?r (n @ ''_2''))) \<longleftrightarrow>
          c = Visible (d, Some ?v) \<and> A [x \<mapsto> ?v] \<and> B Map.empty"
      unfolding s fb(2) by (simp add: sub_nil sub_one fb(3))
    ultimately show ?thesis by simp
  next
    case fr
    note fa = fixed_pattern[of pa d e "?r" "''_1''" r1, OF fr(1) join_1 ka']
    from u fr have s: "ev = add_suffix_to_pattern ''_1'' pa" "extra = []" "\<sigma>a = []" "\<sigma>b = [(y @ ''_2'', add_suffix ''_1'' e)]"
      by (auto simp: add_suffix_to_pattern_def)
    let ?v = "denotes_value e Map.empty r1"
    have "T d ?v" using ta[of d ?v Map.empty] fa(1) by blast
    hence R: "(c, m2) \<in> events_of R pb r2 \<and> c = Visible (d, Some ?v) \<longleftrightarrow> c = Visible (d, Some ?v) \<and> m2 = [y \<mapsto> ?v]" for m2
      using cb[of d y] unfolding fr(2) recv_events by auto
    have "(\<exists>m1 m2. (c, m1) \<in> events_of L pa r1 \<and> (c, m2) \<in> events_of R pb r2 \<and> A m1 \<and> B m2) \<longleftrightarrow>
          c = Visible (d, Some ?v) \<and> A Map.empty \<and> B [y \<mapsto> ?v]"
    proof -
      have "(c, m1) \<in> events_of L pa r1 \<and> (c, m2) \<in> events_of R pb r2 \<longleftrightarrow> c = Visible (d, Some ?v) \<and> m1 = Map.empty \<and> m2 = [y \<mapsto> ?v]" for m1 m2
        unfolding fa(1) using R[of m2] by argo
      thus ?thesis by (rule ex_pair)
    qed
    moreover have "(\<exists>m. (c, m) \<in> events_of P ev ?r \<and> (\<forall>g \<in> set extra. guard_holds g m ?r) \<and>
              A (\<lambda>n. sub \<sigma>a m ?r (n @ ''_1'')) \<and> B (\<lambda>n. sub \<sigma>b m ?r (n @ ''_2''))) \<longleftrightarrow>
          c = Visible (d, Some ?v) \<and> A Map.empty \<and> B [y \<mapsto> ?v]"
      unfolding s fa(2) by (simp add: sub_nil sub_one fa(3))
    ultimately show ?thesis by simp
  next
    case rr
    from u rr have s: "ev = Recv d (x @ ''_1'')" "extra = []" "\<sigma>a = []" "\<sigma>b = [(y @ ''_2'', RecvVar (x @ ''_1''))]"
      by (simp_all add: add_suffix_to_pattern_def)
    have ea: "(\<lambda>n. sub [] [x @ ''_1'' \<mapsto> v] ?r (n @ ''_1'')) = [x \<mapsto> v]" for v by (rule ext) (simp add: sub_def)
    have eb: "(\<lambda>n. sub [(y @ ''_2'', RecvVar (x @ ''_1''))] [x @ ''_1'' \<mapsto> v] ?r (n @ ''_2'')) = [y \<mapsto> v]" for v
      by (rule ext) (simp add: sub_def recv_value)
    have T: "(\<exists>t. (d, t) \<in> set (ir_channels L) \<and> v \<in> denotes_type t) \<longleftrightarrow> T d v"
            "(\<exists>t. (d, t) \<in> set (ir_channels R) \<and> v \<in> denotes_type t) \<longleftrightarrow> T d v" for v
      using ca[of d x v] cb[of d y v] rr by simp_all
    have "(\<exists>m1 m2. (c, m1) \<in> events_of L pa r1 \<and> (c, m2) \<in> events_of R pb r2 \<and> A m1 \<and> B m2) \<longleftrightarrow>
          (\<exists>v. c = Visible (d, Some v) \<and> T d v \<and> A [x \<mapsto> v] \<and> B [y \<mapsto> v])"
      unfolding rr recv_events T by auto
    moreover have "(\<exists>m. (c, m) \<in> events_of P ev ?r \<and> (\<forall>g \<in> set extra. guard_holds g m ?r) \<and>
              A (\<lambda>n. sub \<sigma>a m ?r (n @ ''_1'')) \<and> B (\<lambda>n. sub \<sigma>b m ?r (n @ ''_2''))) \<longleftrightarrow>
          (\<exists>v. c = Visible (d, Some v) \<and> T d v \<and> A [x \<mapsto> v] \<and> B [y \<mapsto> v])"
      unfolding s recv_events cp by (auto simp: ea eb)
    ultimately show ?thesis by simp
  qed
qed

(* 接尾辞を付けるか否かによらず、単一化できるかどうかは同じである。 *)
lemma unify_add_suffix: "unify_patterns (add_suffix_to_pattern x p) (add_suffix_to_pattern y q) = None \<longleftrightarrow> unify_patterns p q = None"
  by (cases p; cases q) (simp_all add: add_suffix_to_pattern_def map_pattern_tau)

(* イベントパターンの名前は、それが表す可視イベントの名前である。 *)
lemma event_name: "(Visible a, m) \<in> events_of M p r \<Longrightarrow> pattern_name p = Some (fst a)"
proof (cases p)
  case (Tau o') assume "(Visible a, m) \<in> events_of M p r" thus ?thesis unfolding Tau by (cases o') (simp_all add: simple_events tau_events)
qed (auto simp: simple_events recv_events)

lemma name_event: "pattern_name p = Some n \<Longrightarrow> (c, m) \<in> events_of M p r \<Longrightarrow> \<exists>w. c = Visible (n, w)"
  by (cases p) (auto simp: simple_events recv_events)

lemma synced_event: "(c, m) \<in> events_of M (e_pattern e) r \<Longrightarrow> parallel_synced S e \<longleftrightarrow> (\<exists>a. c = Visible a \<and> a \<in> named S)"
  using event_name name_event unfolding parallel_synced_def named_def by (cases "pattern_name (e_pattern e)") fastforce+

(* 辺 i は、状態 t からイベント c により状態 t' に遷移する。 *)
definition fires :: "ir \<Rightarrow> edge \<Rightarrow> state_id \<times> 'v env \<Rightarrow> (chan_name \<times> 'v option) event \<Rightarrow> state_id \<times> 'v env \<Rightarrow> bool" where
  "fires M i t c t' \<longleftrightarrow> e_src i = fst t \<and> e_dst i = fst t' \<and>
     (\<exists>m. (c, m) \<in> events_of M (e_pattern i) (snd t) \<and> guard_holds (e_guard i) m (snd t) \<and> denotes_post (e_post i) m (snd t) (snd t'))"

lemma step_fires: "denotes_step M t c t' \<longleftrightarrow> t' \<in> states_of M \<and> (\<exists>i \<in> set (ir_edges M). fires M i t c t')"
  unfolding denotes_step_def fires_def by blast

lemma fires_synced: "fires M i t c t' \<Longrightarrow> parallel_synced S i \<longleftrightarrow> (\<exists>a. c = Visible a \<and> a \<in> named S)"
  unfolding fires_def using synced_event by blast

(* 接尾辞を付けた事後条件。 *)
lemma side_post:
  "denotes_post (parallel_operand_post ''_1'' vs p) m (join r1 r2) (join r1' r2') = denotes_post p (\<lambda>n. m (n @ ''_1'')) r1 r1'"
  "denotes_post (parallel_operand_post ''_2'' vs p) m (join r1 r2) (join r1' r2') = denotes_post p (\<lambda>n. m (n @ ''_2'')) r2 r2'"
  unfolding parallel_operand_post_def post_renamevars by (rule post_add_suffix; simp add: join_1 join_2)+

lemma suffix_guard:
  "guard_holds (add_suffix ''_1'' g) m (join r1 r2) = guard_holds g (\<lambda>n. m (n @ ''_1'')) r1"
  "guard_holds (add_suffix ''_2'' g) m (join r1 r2) = guard_holds g (\<lambda>n. m (n @ ''_2'')) r2"
  by (rule guard_add_suffix; simp add: join_1 join_2)+

(* 事後の状態変数が、どの式にも現れない。 *)
definition no_post :: "ist list \<Rightarrow> bool" where
  "no_post ts \<longleftrightarrow> (\<forall>t \<in> set ts. \<forall>n c. (NPost, n, c) \<notin> set (names_in_ist t))"

lemma sub_kinds: "fst ` set (names_in_part B (Sub e)) = fst ` set (names_in_ist e)"
  by (simp add: image_image case_prod_beta)

lemma names_add_suffix:
  "NPost \<in> fst ` set (names_in_ist (add_suffix x e)) \<longleftrightarrow> NPost \<in> fst ` set (names_in_ist e)"
  "NPost \<in> fst ` set (names_in_part B (map_ident_part (\<lambda>i. case i of RecvVar n \<Rightarrow> RecvVar (n @ x)
      | PreVar n \<Rightarrow> PreVar (n @ x) | PostVar n \<Rightarrow> PostVar (n @ x)) p)) \<longleftrightarrow> NPost \<in> fst ` set (names_in_part B' p)"
  unfolding add_suffix_def
proof (induction e and p arbitrary: and B B')
  case (Sub e) thus ?case unfolding map_ident_part.simps sub_kinds .
next
  case (Opaque ps)
  have "NPost \<in> fst ` set (names_in_part B (map_ident_part (\<lambda>i. case i of RecvVar n \<Rightarrow> RecvVar (n @ x)
      | PreVar n \<Rightarrow> PreVar (n @ x) | PostVar n \<Rightarrow> PostVar (n @ x)) p)) \<longleftrightarrow> NPost \<in> fst ` set (names_in_part B' p)" if "p \<in> set ps" for p B B'
    by (rule Opaque.IH[OF that])
  thus ?case by (simp only: map_ident.simps names_in_ist.simps set_concat set_map image_UN image_image UN_iff bex_simps) blast
qed (simp_all only: map_ident.simps map_ident_part.simps names_in_ist.simps names_in_part.simps set_concat set_map set_append image_Un image_UN image_image Un_iff UN_iff, simp_all)

lemma no_post_add_suffix: "no_post [e] \<Longrightarrow> no_post [add_suffix x e]"
  unfolding no_post_def using names_add_suffix(1)[of x e] by force

(* 単一化の置き換えの式は、他方のイベントパターンの式であり、事後の状態変数を読まない。 *)
lemma unify_no_post:
  assumes "unify_patterns (add_suffix_to_pattern x p) (add_suffix_to_pattern y q) = Some (ev, extra, \<sigma>, \<tau>)"
    and "\<And>v. pattern_field p = Some v \<Longrightarrow> no_post [v]" "\<And>v. pattern_field q = Some v \<Longrightarrow> no_post [v]"
  shows "no_post (map snd \<sigma>) \<and> no_post (map snd \<tau>)"
proof -
  have n: "no_post []" "no_post [RecvVar z]" for z by (simp_all add: no_post_def)
  show ?thesis using assms by (cases p; cases q) (auto simp: add_suffix_to_pattern_def map_pattern_tau n no_post_add_suffix split: if_splits)
qed

lemma substs_sub:
  "guard_holds (subst_recv_vars \<sigma> g) m r = guard_holds g (sub \<sigma> m r) r"
  "no_post (map snd \<sigma>) \<Longrightarrow> denotes_post (subst_recv_vars \<sigma> q) m r r' = denotes_post q (sub \<sigma> m r) r r'"
proof -
  show "guard_holds (subst_recv_vars \<sigma> g) m r = guard_holds g (sub \<sigma> m r) r" unfolding guard_substs sub_def ..
  assume "no_post (map snd \<sigma>)"
  hence "(NPost, n, c) \<notin> set (names_in_ist t)" if "(y, t) \<in> set \<sigma>" for y t n c using that unfolding no_post_def by force
  thus "denotes_post (subst_recv_vars \<sigma> q) m r r' = denotes_post q (sub \<sigma> m r) r r'" unfolding sub_def by (rule post_substs)
qed

section \<open>名前の捕獲を避ける改名\<close>

(* digits の等式は、引数の大小を決められない項では、書き換えが止まらない。 *)
declare digits.simps [simp del]

lemma digits_value: "foldl (\<lambda>a c. a * 10 + (of_char c - 48)) 0 (digits n) = (n :: nat)"
proof (induction n rule: digits.induct)
  case (1 n) show ?case
  proof (cases "n < 10")
    case True thus ?thesis by (subst digits.simps) simp
  next
    case False with 1 show ?thesis by (subst digits.simps) simp
  qed
qed

lemma digits_inj: "digits m = digits n \<Longrightarrow> m = n" using digits_value by metis

lemma fresh_some: "filter (\<lambda>y. y \<notin> set used) (map (\<lambda>i. x @ ''_'' @ digits i) [1..<length used + 2]) \<noteq> []"
proof -
  let ?f = "\<lambda>i. x @ ''_'' @ digits i" and ?I = "[1..<length used + 2]"
  have inj: "inj_on ?f (set ?I)" by (rule inj_onI) (simp add: digits_inj)
  have "card (?f ` set ?I) = card (set ?I)" by (rule card_image[OF inj])
  also have "\<dots> = length used + 1" by (simp only: set_upt card_atLeastLessThan)
  finally have "card (?f ` set ?I) = length used + 1" .
  moreover have "card (set used) \<le> length used" by (rule card_length)
  ultimately have "\<not> ?f ` set ?I \<subseteq> set used" using card_mono[OF finite_set, of "?f ` set ?I" used] by linarith
  thus ?thesis by (auto simp: filter_empty_conv)
qed

lemma fresh_new: "fresh_name used x \<notin> set used"
  using hd_in_set[OF fresh_some[of used x]] unfolding fresh_name_def[symmetric] set_filter by blast

(* 受信変数 x を y に改めた式の名前 u は、もとの式の名前の集合 A の、x でない名前か、y である。y が捕獲されるのは、もとの式が y を束縛するときに限る。 *)
definition renamed_name :: "string \<Rightarrow> string \<Rightarrow> (name_kind \<times> string \<times> bool) set \<Rightarrow> name_kind \<times> string \<times> bool \<Rightarrow> bool" where
  "renamed_name x y A u \<longleftrightarrow> u \<in> A \<and> \<not> (fst u = NRecv \<and> fst (snd u) = x) \<or>
     fst u = NRecv \<and> fst (snd u) = y \<and> (snd (snd u) \<longrightarrow> (\<exists>c. (NBound, y, c) \<in> A))"

lemma renamed_name_Un: "renamed_name x y (A \<union> B) u \<longleftrightarrow> renamed_name x y A u \<or> renamed_name x y B u"
  unfolding renamed_name_def by blast

lemma renamed_name_mono: "renamed_name x y A u \<Longrightarrow> A \<subseteq> B \<Longrightarrow> renamed_name x y B u"
  unfolding renamed_name_def by blast

abbreviation renamer :: "string \<Rightarrow> string \<Rightarrow> ist \<Rightarrow> ist" where
  "renamer x y \<equiv> \<lambda>i. case i of RecvVar m \<Rightarrow> (case map_of [(x, RecvVar y)] m of Some t \<Rightarrow> t | None \<Rightarrow> i) | _ \<Rightarrow> i"

lemma names_renamed:
  "\<forall>u \<in> set (names_in_ist (map_ident (renamer x y) e)). renamed_name x y (set (names_in_ist e)) u"
  "\<forall>u \<in> set (names_in_part B (map_ident_part (renamer x y) p)). renamed_name x y (set (names_in_part B p) \<union> {(NBound, n, False) |n. n \<in> set B}) u"
proof (induction e and p arbitrary: and B)
  case (Opaque ps)
  let ?B = "\<lambda>ps. concat (map (\<lambda>p. case p of BoundText t n \<Rightarrow> [n] | _ \<Rightarrow> []) ps)"
  have B: "?B (map (map_ident_part (renamer x y)) ps) = ?B ps" by (induction ps) (auto split: part.split)
  have bound: "{(NBound, n, False) |n. n \<in> set (?B ps)} \<subseteq> set (names_in_ist (Opaque ps))"
  proof clarify
    fix n assume "n \<in> set (?B ps)"
    then obtain t where "BoundText t n \<in> set ps" by (auto split: part.splits)
    thus "(NBound, n, False) \<in> set (names_in_ist (Opaque ps))" by force
  qed
  show ?case
  proof
    fix u assume "u \<in> set (names_in_ist (map_ident (renamer x y) (Opaque ps)))"
    then obtain p where p: "p \<in> set ps" "u \<in> set (names_in_part (?B ps) (map_ident_part (renamer x y) p))"
      unfolding map_ident.simps names_in_ist.simps B by auto
    have "set (names_in_part (?B ps) p) \<subseteq> set (names_in_ist (Opaque ps))" using p(1) by auto
    with bound have "set (names_in_part (?B ps) p) \<union> {(NBound, n, False) |n. n \<in> set (?B ps)} \<subseteq> set (names_in_ist (Opaque ps))" by (rule Un_least[rotated])
    thus "renamed_name x y (set (names_in_ist (Opaque ps))) u" by (rule renamed_name_mono[OF bspec[OF Opaque.IH[OF p(1), of "?B ps"] p(2)]])
  qed
next
  case (Conj gs)
  show ?case
  proof
    fix u assume "u \<in> set (names_in_ist (map_ident (renamer x y) (Conj gs)))"
    then obtain g where g: "g \<in> set gs" "u \<in> set (names_in_ist (map_ident (renamer x y) g))" by auto
    show "renamed_name x y (set (names_in_ist (Conj gs))) u" by (rule renamed_name_mono[OF bspec[OF Conj.IH[OF g(1)] g(2)]]) (use g(1) in auto)
  qed
next
  case (Conjoin gs)
  show ?case
  proof
    fix u assume "u \<in> set (names_in_ist (map_ident (renamer x y) (Conjoin gs)))"
    then obtain g where g: "g \<in> set gs" "u \<in> set (names_in_ist (map_ident (renamer x y) g))" by auto
    show "renamed_name x y (set (names_in_ist (Conjoin gs))) u" by (rule renamed_name_mono[OF bspec[OF Conjoin.IH[OF g(1)] g(2)]]) (use g(1) in auto)
  qed
next
  case (Sub e)
  show ?case
  proof
    fix u assume "u \<in> set (names_in_part B (map_ident_part (renamer x y) (Sub e)))"
    then obtain k n c where u: "u = (k, n, c \<or> n \<in> set B)" and i: "(k, n, c) \<in> set (names_in_ist (map_ident (renamer x y) e))" by auto
    have "(k, n, c) \<in> set (names_in_ist e) \<Longrightarrow> u \<in> set (names_in_part B (Sub e))" unfolding u by force
    moreover have "(NBound, y, d) \<in> set (names_in_ist e) \<Longrightarrow> (NBound, y, d \<or> y \<in> set B) \<in> set (names_in_part B (Sub e))" for d by force
    ultimately have up: "(k, n, c) \<in> set (names_in_ist e) \<Longrightarrow> u \<in> set (names_in_part B (Sub e))"
      "\<And>d. (NBound, y, d) \<in> set (names_in_ist e) \<Longrightarrow> (NBound, y, d \<or> y \<in> set B) \<in> set (names_in_part B (Sub e))" by blast+
    from bspec[OF Sub.IH i] consider "(k, n, c) \<in> set (names_in_ist e)" "\<not> (k = NRecv \<and> n = x)"
      | "k = NRecv" "n = y" "c \<longrightarrow> (\<exists>d. (NBound, y, d) \<in> set (names_in_ist e))" unfolding renamed_name_def fst_conv snd_conv by blast
    thus "renamed_name x y (set (names_in_part B (Sub e)) \<union> {(NBound, n, False) |n. n \<in> set B}) u"
    proof cases
      case 1 thus ?thesis unfolding renamed_name_def u fst_conv snd_conv using up(1)[unfolded u] by blast
    next
      case 2
      have "\<exists>d. (NBound, y, d) \<in> set (names_in_part B (Sub e)) \<union> {(NBound, n, False) |n. n \<in> set B}" if "c \<or> y \<in> set B"
        using that 2(3) up(2) by blast
      thus ?thesis unfolding renamed_name_def u fst_conv snd_conv using 2(1,2) by blast
    qed
  qed
next
  case (RecvVar m) show ?case by (simp add: renamed_name_def)
qed (simp_all add: renamed_name_Un ball_Un, simp_all add: renamed_name_def)

lemma recv_single: "recv_vars_of p = x # xs \<Longrightarrow> xs = []" by (induction p rule: recv_vars_of.induct) auto

(* 検査に通り、捕獲を避けた辺の式には、名前の捕獲がない。辺の式が読む受信変数は、その辺のイベントパターンの受信変数だけである。 *)
theorem avoid_capture_free:
  assumes c: "\<not> unavoidable_capture (edge_state_vars sts e) (names_in_edge e)"
    and scoped: "\<And>n c. (NRecv, n, c) \<in> set (names_in_edge e) \<Longrightarrow> n \<in> set (recv_vars_of (e_pattern e))"
    and g: "g = e_guard (avoid_recv_var_capture sts e) \<or> g = e_post (avoid_recv_var_capture sts e)"
  shows "capture_free (recv_vars_of (e_pattern (avoid_recv_var_capture sts e))) (edge_state_vars sts e) g"
proof -
  have vs: "set (edge_state_vars sts e) \<inter> set builtin_names = {}"
    and nc: "(k, n, c) \<in> set (names_in_edge e) \<Longrightarrow> (c \<longrightarrow> k = NRecv) \<and> (k = NConst \<longrightarrow> n \<notin> set (edge_state_vars sts e))" for k n c
    using c unfolding unavoidable_capture_def list_ex_iff by blast+
  have sub: "set (names_in_ist (e_guard e)) \<subseteq> set (names_in_edge e)" "set (names_in_ist (e_post e)) \<subseteq> set (names_in_edge e)" unfolding names_in_edge_def by auto
  show ?thesis
  proof (cases "recv_vars_of (e_pattern e)")
    case Nil
    have a: "avoid_recv_var_capture sts e = e" unfolding avoid_recv_var_capture_def Nil by simp
    have "u \<in> set (names_in_ist g) \<Longrightarrow> u \<in> set (names_in_edge e)" for u using g sub unfolding a by blast
    thus ?thesis unfolding capture_free_def a Nil using vs nc scoped[unfolded Nil] by fastforce
  next
    case (Cons x xs)
    have xs: "xs = []" using recv_single[OF Cons] .
    let ?hit = "x \<in> set builtin_names \<or> list_ex (\<lambda>(k, n, c). n = x \<and> (k = NConst \<or> k = NPre \<or> c)) (names_in_edge e)"
    show ?thesis
    proof (cases ?hit)
      case False
      hence a: "avoid_recv_var_capture sts e = e" unfolding avoid_recv_var_capture_def Cons by (simp add: Let_def)
      have s: "u \<in> set (names_in_ist g) \<Longrightarrow> u \<in> set (names_in_edge e)" for u using g sub unfolding a by blast
      have x: "x \<notin> set builtin_names" "(k, x, c) \<in> set (names_in_edge e) \<Longrightarrow> k \<noteq> NConst \<and> k \<noteq> NPre \<and> \<not> c" for k c
        using False unfolding list_ex_iff by blast+
      have n: "(NRecv, n, c) \<in> set (names_in_edge e) \<Longrightarrow> n = x" for n c using scoped[of n c] unfolding Cons xs by simp
      show ?thesis unfolding capture_free_def a Cons xs
      proof (intro conjI ballI)
        show "set ([x] @ edge_state_vars sts e) \<inter> set builtin_names = {}" using vs x(1) by auto
        fix u assume u: "u \<in> set (names_in_ist g)" obtain k n c where k: "u = (k, n, c)" by (cases u) auto
        have m: "(k, n, c) \<in> set (names_in_edge e)" using s u k by blast
        show "case u of (k, n, c) \<Rightarrow> \<not> c \<and> (k = NConst \<longrightarrow> n \<notin> set ([x] @ edge_state_vars sts e)) \<and> (k = NPre \<longrightarrow> n \<notin> set [x])"
          unfolding k prod.case using m nc[OF m] x(2) n by auto
      qed
    next
      case True
      define used where "used = builtin_names @ map (\<lambda>(k, n, c). n) (names_in_edge e) @ edge_state_vars sts e"
      define y where "y = fresh_name used x"
      have y: "y \<notin> set used" unfolding y_def by (rule fresh_new)
      hence y': "y \<notin> set builtin_names" "y \<notin> set (edge_state_vars sts e)" "(k, y, c) \<notin> set (names_in_edge e)" for k c unfolding used_def by force+
      let ?s = "subst_recv_vars [(x, RecvVar y)]"
      have a: "avoid_recv_var_capture sts e = e\<lparr>e_pattern := map_pattern ?s (\<lambda>_. y) (e_pattern e), e_guard := ?s (e_guard e), e_post := ?s (e_post e)\<rparr>"
        using True unfolding avoid_recv_var_capture_def y_def used_def Cons by (simp add: Let_def, blast)
      have p: "recv_vars_of (map_pattern ?s (\<lambda>_. y) q) = map (\<lambda>_. y) (recv_vars_of q)" for q :: event_pattern
        by (induction q rule: recv_vars_of.induct) simp_all
      have rv: "recv_vars_of (e_pattern (avoid_recv_var_capture sts e)) = [y]" unfolding a by (simp add: p Cons xs)
      obtain h where h: "g = ?s h" "set (names_in_ist h) \<subseteq> set (names_in_edge e)" using g sub unfolding a by auto
      show ?thesis unfolding capture_free_def rv
      proof (intro conjI ballI)
        show "set ([y] @ edge_state_vars sts e) \<inter> set builtin_names = {}" using vs y' by auto
        fix u assume u: "u \<in> set (names_in_ist g)" obtain k n c where k: "u = (k, n, c)" by (cases u) auto
        from bspec[OF names_renamed(1)[of x y h], of "(k, n, c)"] u consider
            "(k, n, c) \<in> set (names_in_ist h)" "\<not> (k = NRecv \<and> n = x)" | "k = NRecv" "n = y" "c \<longrightarrow> (\<exists>c'. (NBound, y, c') \<in> set (names_in_ist h))"
          unfolding h(1) k subst_recv_vars_def renamed_name_def by auto
        thus "case u of (k, n, c) \<Rightarrow> \<not> c \<and> (k = NConst \<longrightarrow> n \<notin> set ([y] @ edge_state_vars sts e)) \<and> (k = NPre \<longrightarrow> n \<notin> set [y])"
        proof cases
          case 1
          have m: "(k, n, c) \<in> set (names_in_edge e)" using 1(1) h(2) by blast
          have "k \<noteq> NRecv" using scoped[of n c] m 1(2) unfolding Cons xs by auto
          moreover have "n \<noteq> y" using y'(3)[of k c] m by blast
          ultimately show ?thesis unfolding k prod.case using nc[OF m] by auto
        next
          case 2 thus ?thesis unfolding k prod.case using y'(3) h(2) by auto
        qed
      qed
    qed
  qed
qed

lemma recv_env: "recv_vars_of p = x # xs \<Longrightarrow> (c, m) \<in> events_of M p r \<Longrightarrow> \<exists>v. m = [x \<mapsto> v]"
proof (induction p arbitrary: c)
  case (Tau o') thus ?case by (cases o') (auto simp: tau_events)
qed (auto simp: recv_events)

lemma recv_renamed: "recv_vars_of p = x # xs \<Longrightarrow>
  (c, m) \<in> events_of M (map_pattern f (\<lambda>_. y) p) r \<longleftrightarrow> (\<exists>v. m = [y \<mapsto> v] \<and> (c, [x \<mapsto> v]) \<in> events_of M p r)"
proof (induction p arbitrary: c)
  case (Tau o')
  then obtain q where q: "o' = Some q" "recv_vars_of q = x # xs" by (cases o') auto
  with Tau.IH[of q] show ?case by (simp add: tau_events) blast
next
  case (Recv d z)
  have e: "[x \<mapsto> v] = [x \<mapsto> w] \<longleftrightarrow> v = w" for v w :: 'v by (metis fun_upd_same option.inject)
  from Recv have z: "z = x" by simp
  show ?case unfolding z map_pattern.simps recv_events e by blast
qed simp_all

(* 受信変数 x を、式に現れない名前 y に改めても、式の値は変わらない。 *)
lemma renamed_env:
  assumes "\<And>c. (NRecv, y, c) \<notin> set us" "(NRecv, n, c) \<in> set us"
  shows "(case map_of [(x, RecvVar y)] n of Some t \<Rightarrow> Some (denotes_value t [y \<mapsto> v] r) | None \<Rightarrow> [y \<mapsto> v] n) = [x \<mapsto> v] n"
  using assms by (auto simp: recv_value)

lemma avoid_ends: "e_src (avoid_recv_var_capture sts e) = e_src e" "e_dst (avoid_recv_var_capture sts e) = e_dst e"
  unfolding avoid_recv_var_capture_def by (simp_all add: Let_def split: list.splits)

(* 名前の捕獲を避ける改名は、辺の遷移を変えない。 *)
lemma avoid_events:
  "(\<exists>m. (b, m) \<in> events_of M (e_pattern (avoid_recv_var_capture sts e)) r \<and> guard_holds (e_guard (avoid_recv_var_capture sts e)) m r \<and> denotes_post (e_post (avoid_recv_var_capture sts e)) m r r')
   \<longleftrightarrow> (\<exists>m. (b, m) \<in> events_of M (e_pattern e) r \<and> guard_holds (e_guard e) m r \<and> denotes_post (e_post e) m r r')"
proof (cases "avoid_recv_var_capture sts e = e")
  case False
  then obtain x xs where x: "recv_vars_of (e_pattern e) = x # xs" unfolding avoid_recv_var_capture_def by (cases "recv_vars_of (e_pattern e)") auto
  define y where "y = fresh_name (builtin_names @ map (\<lambda>(k, n, c). n) (names_in_edge e) @ edge_state_vars sts e) x"
  let ?s = "subst_recv_vars [(x, RecvVar y)]"
  have a: "avoid_recv_var_capture sts e = e\<lparr>e_pattern := map_pattern ?s (\<lambda>_. y) (e_pattern e), e_guard := ?s (e_guard e), e_post := ?s (e_post e)\<rparr>"
    using False x unfolding avoid_recv_var_capture_def y_def by (simp add: Let_def split: if_splits)
  have f: "e_pattern (avoid_recv_var_capture sts e) = map_pattern ?s (\<lambda>_. y) (e_pattern e)" "e_guard (avoid_recv_var_capture sts e) = ?s (e_guard e)"
    "e_post (avoid_recv_var_capture sts e) = ?s (e_post e)" unfolding a by simp_all
  have "y \<notin> (\<lambda>(k, n, c). n) ` set (names_in_edge e)" using fresh_new[of "builtin_names @ map (\<lambda>(k, n, c). n) (names_in_edge e) @ edge_state_vars sts e" x] unfolding y_def by simp
  hence "(NRecv, y, c) \<notin> set (names_in_edge e)" for c by force
  hence g: "\<And>c. (NRecv, y, c) \<notin> set (names_in_ist (e_guard e))" and p: "\<And>c. (NRecv, y, c) \<notin> set (names_in_ist (e_post e))" unfolding names_in_edge_def by auto
  have G: "guard_holds (?s (e_guard e)) [y \<mapsto> v] r = guard_holds (e_guard e) [x \<mapsto> v] r" for v
    unfolding guard_substs by (rule guard_frame) (rule renamed_env[OF g])
  have P: "denotes_post (?s (e_post e)) [y \<mapsto> v] r r' = denotes_post (e_post e) [x \<mapsto> v] r r'" for v
  proof -
    have "denotes_post (?s (e_post e)) [y \<mapsto> v] r r' = denotes_post (e_post e)
        (\<lambda>n. case map_of [(x, RecvVar y)] n of Some t \<Rightarrow> Some (denotes_value t [y \<mapsto> v] r) | None \<Rightarrow> [y \<mapsto> v] n) r r'"
      by (rule post_substs) auto
    also have "\<dots> = denotes_post (e_post e) [x \<mapsto> v] r r'" by (rule post_frame) (rule renamed_env[OF p])
    finally show ?thesis .
  qed
  let ?ok = "\<lambda>v. (b, [x \<mapsto> v]) \<in> events_of M (e_pattern e) r \<and> guard_holds (e_guard e) [x \<mapsto> v] r \<and> denotes_post (e_post e) [x \<mapsto> v] r r'"
  have "(\<exists>m. (b, m) \<in> events_of M (e_pattern (avoid_recv_var_capture sts e)) r \<and> guard_holds (e_guard (avoid_recv_var_capture sts e)) m r \<and> denotes_post (e_post (avoid_recv_var_capture sts e)) m r r')
        \<longleftrightarrow> (\<exists>v. ?ok v)" unfolding f recv_renamed[OF x] by (metis G P)
  also have "(\<exists>v. ?ok v) \<longleftrightarrow> (\<exists>m. (b, m) \<in> events_of M (e_pattern e) r \<and> guard_holds (e_guard e) m r \<and> denotes_post (e_post e) m r r')"
    using recv_env[OF x] by metis
  finally show ?thesis .
qed simp

(* 名前の捕獲を避けた内部表現の遷移系は、避ける前の内部表現の遷移系と等しい。 *)
lemma avoid_capture_correct:
  assumes N: "N = M\<lparr>ir_edges := map (avoid_recv_var_capture sts) (ir_edges M)\<rparr>"
  shows "denotes_init N = denotes_init M" "denotes_step N = denotes_step M" "denotes_term N = denotes_term M"
proof -
  have s: "states_of N = states_of M" unfolding ir_model_base.StateSpace_def N by simp
  have e: "events_of N = events_of M" by (intro ext events_cong) (simp add: N)
  show "denotes_init N = denotes_init M" "denotes_term N = denotes_term M" unfolding fun_eq_iff denotes_init_def denotes_term_def s by (simp_all add: N)
  show "denotes_step N = denotes_step M"
    unfolding fun_eq_iff denotes_step_def s e by (simp add: N avoid_ends avoid_events)
qed

end

(* 並行合成の2つの対象と結果。対象は、内部表現の不変条件のうち、状態 ID が互いに異なることと、受信するチャネルが宣言されていることを満たす。
   リテラルと送る式の値はチャネルの型の値であり、リテラルの値は状態変数の値によらない。
   リテラルと送る式は、事後の状態変数を読まない（IR_ja.md の、文字列が指しうる名前）。
   仮定を満たす図の例は、IR_Parallel_Examples が与える。 *)
locale ist_parallel = ist_builtin denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post
    denotes is_true pair state_value member_value lookup
  for denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of denotes_post
    and denotes is_true pair state_value member_value lookup +
  fixes S :: "chan_name list" and L R P Q :: ir
  assumes parallel_unsafe: "P = parallel_unsafe S L R"
    and ok: "parallel S L R = Ok Q"
    and ids: "distinct (map fst (ir_states L))" "distinct (map fst (ir_states R))"
    and declared: "receives_declared L" "receives_declared R"
    and typed: "ir_typed L" "ir_typed R"
    and literals: "literals_constant L" "literals_constant R"
    and values_pre: "\<And>i v. i \<in> set (ir_edges L) \<union> set (ir_edges R) \<Longrightarrow> pattern_field (e_pattern i) = Some v \<Longrightarrow> no_post [v]"
begin

lemma P_def:
  "ir_states P = [(parallel_state_id (fst a) (fst b), parallel_state (snd a) (snd b)). a \<leftarrow> ir_states L, b \<leftarrow> ir_states R]"
  "ir_channels P = merge_channels (ir_channels L) (ir_channels R)"
  "s_dst (ir_start P) = parallel_state_id (s_dst (ir_start L)) (s_dst (ir_start R))"
  "s_post (ir_start P) = Conjoin [parallel_operand_post ''_1'' (state_vars (ir_states L) (s_dst (ir_start L))) (s_post (ir_start L)),
                                 parallel_operand_post ''_2'' (state_vars (ir_states R) (s_dst (ir_start R))) (s_post (ir_start R))]"
  "ir_edges P = [e. a \<leftarrow> ir_edges L, b \<leftarrow> ir_edges R, parallel_synced S a, parallel_synced S b, e \<leftarrow> (case parallel_sync_edge (ir_states L) (ir_states R) a b of Some e \<Rightarrow> [e] | None \<Rightarrow> [])]
         @ [parallel_left_edge (ir_states L) a r. a \<leftarrow> ir_edges L, \<not> parallel_synced S a, r \<leftarrow> ir_states R]
         @ [parallel_right_edge (ir_states R) l b. l \<leftarrow> ir_states L, b \<leftarrow> ir_edges R, \<not> parallel_synced S b]"
  "ir_ends P = [\<lparr>t_name = GeneralisedParallelSync (t_name a) (t_name b), t_src = parallel_state_id (t_src a) (t_src b)\<rparr>. a \<leftarrow> ir_ends L, b \<leftarrow> ir_ends R]"
  unfolding parallel_unsafe parallel_unsafe_def by simp_all

lemma accepted:
  "common_channels_have_same_type (ir_channels L) (ir_channels R)"
  "\<not> (\<exists>a \<in> set (ir_edges L). \<exists>b \<in> set (ir_edges R). parallel_synced S a \<and> parallel_synced S b \<and>
        pattern_name (e_pattern a) = pattern_name (e_pattern b) \<and> unify_patterns (e_pattern a) (e_pattern b) = None)"
  "Ok Q = Ok (P\<lparr>ir_edges := map (avoid_recv_var_capture (ir_states P)) (ir_edges P)\<rparr>)"
  using ok[symmetric] unfolding parallel_def Let_def parallel_unsafe[symmetric] by (simp_all only: split: if_split_asm) simp_all

lemmas agree = accepted(1)
lemma unifiable: "a \<in> set (ir_edges L) \<Longrightarrow> b \<in> set (ir_edges R) \<Longrightarrow> parallel_synced S a \<Longrightarrow> parallel_synced S b \<Longrightarrow>
    pattern_name (e_pattern a) = pattern_name (e_pattern b) \<Longrightarrow> unify_patterns (e_pattern a) (e_pattern b) \<noteq> None"
  using accepted(2) by metis
lemma Q_def: "Q = P\<lparr>ir_edges := map (avoid_recv_var_capture (ir_states P)) (ir_edges P)\<rparr>" using accepted(3) by (simp only: result.inject)

(* v は、合成した内部表現のチャネル d の型の値である。 *)
definition T :: "chan_name \<Rightarrow> 'v \<Rightarrow> bool" where
  "T d v \<longleftrightarrow> (\<exists>t. (d, t) \<in> set (ir_channels P) \<and> v \<in> denotes_type t)"

lemma T_left: "d \<in> fst ` set (ir_channels L) \<Longrightarrow> (\<exists>t. (d, t) \<in> set (ir_channels L) \<and> v \<in> denotes_type t) \<longleftrightarrow> T d v"
  unfolding T_def P_def(2) merge_channels_def by auto

lemma T_right: "d \<in> fst ` set (ir_channels R) \<Longrightarrow> (\<exists>t. (d, t) \<in> set (ir_channels R) \<and> v \<in> denotes_type t) \<longleftrightarrow> T d v"
proof (cases "d \<in> fst ` set (ir_channels L)")
  case True
  assume d: "d \<in> fst ` set (ir_channels R)"
  from True obtain t where t: "(d, t) \<in> set (ir_channels L)" by auto
  from d obtain u where u: "(d, u) \<in> set (ir_channels R)" by auto
  have R: "u' = t" if "(d, u') \<in> set (ir_channels R)" for u' using agree t that unfolding common_channels_have_same_type_def by fast
  have L: "t' = u" if "(d, t') \<in> set (ir_channels L)" for t' using agree u that unfolding common_channels_have_same_type_def by fast
  have "u = t" by (rule R[OF u])
  have "(\<exists>t. (d, t) \<in> set (ir_channels R) \<and> v \<in> denotes_type t) \<longleftrightarrow> v \<in> denotes_type t" using R u by blast
  moreover have "(\<exists>t. (d, t) \<in> set (ir_channels L) \<and> v \<in> denotes_type t) \<longleftrightarrow> v \<in> denotes_type t" using L t \<open>u = t\<close> by blast
  ultimately show ?thesis using T_left[OF True] by simp
next
  case False
  hence "(d, t) \<in> set (ir_channels P) \<longleftrightarrow> (d, t) \<in> set (ir_channels R)" for t
    unfolding P_def(2) merge_channels_def by force
  thus ?thesis unfolding T_def by simp
qed

(* 状態が表すイベントのフィールドの値は、チャネルの型の値である。 *)
lemma T_typed:
  assumes ty: "ir_typed M" and M: "\<And>d v. d \<in> fst ` set (ir_channels M) \<Longrightarrow> (\<exists>t. (d, t) \<in> set (ir_channels M) \<and> v \<in> denotes_type t) \<longleftrightarrow> T d v"
    and i: "i \<in> set (ir_edges M)" "e_src i = fst t" "t \<in> states_of M" and e: "(Visible (d, Some v), m) \<in> events_of M (e_pattern i) (snd t)"
  shows "T d v"
proof -
  have "(e_src i, snd t) \<in> states_of M" using i(2,3) by simp
  with ty i(1) e have "set_event (Visible (d, Some v)) \<subseteq> ir_model_base.Events M denotes_type" unfolding ir_typed_def by blast
  hence "\<exists>t. (d, t) \<in> set (ir_channels M) \<and> v \<in> denotes_type t" unfolding ir_model_base.Events_def by auto
  moreover from this have "d \<in> fst ` set (ir_channels M)" by force
  ultimately show ?thesis using M by blast
qed

lemma states_pair: "t \<in> states_of P \<longleftrightarrow> (\<exists>s. t = pair_of s \<and> fst s \<in> states_of L \<and> snd s \<in> states_of R)"
proof
  assume "t \<in> states_of P"
  then obtain a b where a: "a \<in> set (ir_states L)" and b: "b \<in> set (ir_states R)"
    and t: "fst t = parallel_state_id (fst a) (fst b)"
    and d: "dom (snd t) = fst ` set (st_vars (parallel_state (snd a) (snd b)))"
    and v: "\<And>x u. (x, u) \<in> set (st_vars (parallel_state (snd a) (snd b))) \<Longrightarrow> \<exists>v \<in> denotes_type u. snd t x = Some v"
    unfolding ir_model_base.StateSpace_def P_def(1) by fastforce
  let ?r1 = "\<lambda>n. snd t (n @ ''_1'')" and ?r2 = "\<lambda>n. snd t (n @ ''_2'')"
  have dom: "snd t n \<noteq> None \<longleftrightarrow> (\<exists>k \<in> fst ` set (st_vars (snd a)). n = k @ ''_1'') \<or> (\<exists>k \<in> fst ` set (st_vars (snd b)). n = k @ ''_2'')" for n
  proof -
    have "snd t n \<noteq> None \<longleftrightarrow> n \<in> fst ` set (st_vars (parallel_state (snd a) (snd b)))" unfolding d[symmetric] by blast
    thus ?thesis unfolding parallel_state_def by force
  qed
  have j: "snd t = join ?r1 ?r2" by (rule join_split) (use dom in \<open>metis (no_types, lifting)\<close>)
  have "(fst a, ?r1) \<in> states_of L"
    unfolding ir_model_base.StateSpace_def mem_Collect_eq prod.case
  proof (intro exI[of _ "snd a"] conjI ballI)
    show "(fst a, snd a) \<in> set (ir_states L)" using a by simp
    show "dom ?r1 = fst ` set (st_vars (snd a))" using dom by (auto simp: dom_def)
    fix y assume y: "y \<in> set (st_vars (snd a))"
    obtain x u where xu: "y = (x, u)" by (cases y)
    have "(x @ ''_1'', u) \<in> set (st_vars (parallel_state (snd a) (snd b)))" using y unfolding xu parallel_state_def by force
    from v[OF this] show "case y of (x, u) \<Rightarrow> \<exists>v \<in> denotes_type u. ?r1 x = Some v" unfolding xu by simp
  qed
  moreover have "(fst b, ?r2) \<in> states_of R"
    unfolding ir_model_base.StateSpace_def mem_Collect_eq prod.case
  proof (intro exI[of _ "snd b"] conjI ballI)
    show "(fst b, snd b) \<in> set (ir_states R)" using b by simp
    show "dom ?r2 = fst ` set (st_vars (snd b))" using dom by (auto simp: dom_def)
    fix y assume y: "y \<in> set (st_vars (snd b))"
    obtain x u where xu: "y = (x, u)" by (cases y)
    have "(x @ ''_2'', u) \<in> set (st_vars (parallel_state (snd a) (snd b)))" using y unfolding xu parallel_state_def by force
    from v[OF this] show "case y of (x, u) \<Rightarrow> \<exists>v \<in> denotes_type u. ?r2 x = Some v" unfolding xu by simp
  qed
  moreover have "t = pair_of ((fst a, ?r1), (fst b, ?r2))" using t j by (simp add: pair_of_def prod_eq_iff)
  ultimately show "\<exists>s. t = pair_of s \<and> fst s \<in> states_of L \<and> snd s \<in> states_of R" by force
next
  assume "\<exists>s. t = pair_of s \<and> fst s \<in> states_of L \<and> snd s \<in> states_of R"
  then obtain q1 r1 q2 r2 where t: "t = pair_of ((q1, r1), (q2, r2))" and "(q1, r1) \<in> states_of L" "(q2, r2) \<in> states_of R" by auto
  hence L: "(q1, r1) \<in> states_of L" and R: "(q2, r2) \<in> states_of R" by simp_all
  have X: "\<exists>st. (q, st) \<in> set (ir_states M) \<and> dom f = fst ` set (st_vars st) \<and> (\<forall>x u. (x, u) \<in> set (st_vars st) \<longrightarrow> (\<exists>v \<in> denotes_type u. f x = Some v))"
    if "(q, f) \<in> states_of M" for q f and M :: ir using that unfolding ir_model_base.StateSpace_def by auto
  from X[OF L] obtain a where a: "(q1, a) \<in> set (ir_states L)" "dom r1 = fst ` set (st_vars a)" "\<And>x u. (x, u) \<in> set (st_vars a) \<Longrightarrow> \<exists>v \<in> denotes_type u. r1 x = Some v" by blast
  from X[OF R] obtain b where b: "(q2, b) \<in> set (ir_states R)" "dom r2 = fst ` set (st_vars b)" "\<And>x u. (x, u) \<in> set (st_vars b) \<Longrightarrow> \<exists>v \<in> denotes_type u. r2 x = Some v" by blast
  have "(parallel_state_id q1 q2, parallel_state a b) \<in> set (ir_states P)" unfolding P_def(1) using a(1) b(1) by force
  moreover have "dom (join r1 r2) = fst ` set (st_vars (parallel_state a b))"
  proof (intro set_eqI)
    fix n
    have "join r1 r2 n \<noteq> None \<longleftrightarrow> (\<exists>k \<in> dom r1. n = k @ ''_1'') \<or> (\<exists>k \<in> dom r2. n = k @ ''_2'')"
    proof -
      consider k where "n = k @ ''_1''" | k where "n = k @ ''_2''" | "\<And>k. n \<noteq> k @ ''_1''" "\<And>k. n \<noteq> k @ ''_2''" by blast
      thus ?thesis by cases (auto simp: join_1 join_2 join_other)
    qed
    thus "n \<in> dom (join r1 r2) \<longleftrightarrow> n \<in> fst ` set (st_vars (parallel_state a b))" unfolding a(2) b(2) parallel_state_def by force
  qed
  moreover have "\<forall>(x, u) \<in> set (st_vars (parallel_state a b)). \<exists>v \<in> denotes_type u. join r1 r2 x = Some v"
    using a(3) b(3) by (auto simp: parallel_state_def join_1 join_2)
  ultimately show "t \<in> states_of P" unfolding t pair_of_def ir_model_base.StateSpace_def by auto
qed

(* 同じ状態 ID の状態は、宣言したすべての状態変数の値が等しいとき等しい。 *)
lemma same_state:
  assumes d: "distinct (map fst (ir_states M))" and st: "(q, st) \<in> set (ir_states M)" and s: "(q, r) \<in> states_of M" "(q, r') \<in> states_of M"
    and k: "\<And>v. v \<in> fst ` set (st_vars st) \<Longrightarrow> r' v = r v"
  shows "r' = r"
proof
  fix n
  have u: "st' = st" if "(q, st') \<in> set (ir_states M)" for st' using d st that by (metis eq_key_imp_eq_value)
  have D: "dom f = fst ` set (st_vars st)" if "(q, f) \<in> states_of M" for f
  proof -
    from that obtain st' where "(q, st') \<in> set (ir_states M)" "dom f = fst ` set (st_vars st')"
      unfolding ir_model_base.StateSpace_def by auto
    thus ?thesis using u by simp
  qed
  from D[OF s(1)] D[OF s(2)]
  have d: "n \<in> dom r \<longleftrightarrow> n \<in> fst ` set (st_vars st)" "n \<in> dom r' \<longleftrightarrow> n \<in> fst ` set (st_vars st)" by simp_all
  show "r' n = r n"
  proof (cases "n \<in> fst ` set (st_vars st)")
    case False thus ?thesis using d by (simp add: domIff)
  qed (rule k)
qed

lemma state_dom:
  assumes "distinct (map fst (ir_states M))" "(q, st) \<in> set (ir_states M)" "(q, r) \<in> states_of M"
  shows "dom r = fst ` set (st_vars st)"
proof -
  from assms(3) obtain st' where "(q, st') \<in> set (ir_states M)" "dom r = fst ` set (st_vars st')"
    unfolding ir_model_base.StateSpace_def by auto
  thus ?thesis using assms(1,2) by (metis eq_key_imp_eq_value)
qed

lemma left_fires:
  assumes a: "a \<in> set (ir_edges L)" and q: "(q, st) \<in> set (ir_states R)" and s: "snd s \<in> states_of R" "snd s' \<in> states_of R"
  shows "fires P (parallel_left_edge (ir_states L) a (q, st)) (pair_of s) c (pair_of s') \<longleftrightarrow> fires L a (fst s) c (fst s') \<and> fst (snd s) = q \<and> snd s' = snd s"
proof -
  obtain q1 r1 q2 r2 where s1: "s = ((q1, r1), (q2, r2))" by (cases s) auto
  obtain q1' r1' q2' r2' where s2: "s' = ((q1', r1'), (q2', r2'))" by (cases s') auto
  have keep: "(\<forall>p \<in> set (map (\<lambda>(v, _). keep_var (v @ ''_2'')) (st_vars st)). denotes_post p m (join r1 r2) (join r1' r2')) \<longleftrightarrow> (\<forall>v \<in> fst ` set (st_vars st). r2' v = r2 v)"
    if "q = q2" "q = q2'" for m
  proof -
    have "denotes_post (keep_var (v @ ''_2'')) m (join r1 r2) (join r1' r2') \<longleftrightarrow> r2' v = r2 v" if v: "v \<in> fst ` set (st_vars st)" for v
    proof -
      have "v \<in> dom r2" "v \<in> dom r2'"
        using state_dom[OF ids(2) q] s v \<open>q = q2\<close> \<open>q = q2'\<close> unfolding s1 s2 by auto
      thus ?thesis by (subst post_keep) (auto simp: join_2)
    qed
    thus ?thesis by (simp add: case_prod_beta cong: ball_cong)
  qed
  have rd: "recv_of (e_pattern a) = Some (d, y) \<Longrightarrow> (\<exists>t. (d, t) \<in> set (ir_channels P) \<and> v \<in> denotes_type t) \<longleftrightarrow> (\<exists>t. (d, t) \<in> set (ir_channels L) \<and> v \<in> denotes_type t)" for d y v
    using declared(1) a T_left[of d v] unfolding receives_declared_def T_def by blast
  have ev: "(\<exists>m'. (c, m') \<in> events_of P (add_suffix_to_pattern ''_1'' (e_pattern a)) (join r1 r2) \<and> Q (\<lambda>n. m' (n @ ''_1''))) \<longleftrightarrow> (\<exists>m. (c, m) \<in> events_of L (e_pattern a) r1 \<and> Q m)" for Q
    by (rule add_suffix_to_pattern_events) (simp_all add: join_1 rd)
  show ?thesis
  proof (cases "q = q2 \<and> q = q2'")
    case False thus ?thesis unfolding fires_def s1 s2 pair_of_def parallel_left_edge_def by (auto simp: pair_id_inj)
  next
    case same: True
    have "fires P (parallel_left_edge (ir_states L) a (q, st)) (pair_of s) c (pair_of s') \<longleftrightarrow>
        (e_src a = q1 \<and> q = q2) \<and> (e_dst a = q1' \<and> q = q2') \<and>
        (\<exists>m. (c, m) \<in> events_of L (e_pattern a) r1 \<and> (guard_holds (e_guard a) m r1 \<and> denotes_post (e_post a) m r1 r1')) \<and> (\<forall>v \<in> fst ` set (st_vars st). r2' v = r2 v)"
      unfolding ev[symmetric] by (auto simp: fires_def parallel_left_edge_def pair_of_def s1 s2 pair_id_inj suffix_guard side_post post_conjoin keep[OF conjunct1[OF same] conjunct2[OF same], simplified])
    moreover have "(q = q2 \<and> q = q2' \<and> (\<forall>v \<in> fst ` set (st_vars st). r2' v = r2 v)) \<longleftrightarrow> q2 = q \<and> (q2', r2') = (q2, r2)"
      using same_state[OF ids(2) q, of r2 r2'] s unfolding s1 s2 by auto
    ultimately show ?thesis unfolding fires_def s1 s2 by auto
  qed
qed

lemma right_fires:
  assumes b: "b \<in> set (ir_edges R)" and q: "(q, st) \<in> set (ir_states L)" and s: "fst s \<in> states_of L" "fst s' \<in> states_of L"
  shows "fires P (parallel_right_edge (ir_states R) (q, st) b) (pair_of s) c (pair_of s') \<longleftrightarrow> fires R b (snd s) c (snd s') \<and> fst (fst s) = q \<and> fst s' = fst s"
proof -
  obtain q1 r1 q2 r2 where s1: "s = ((q1, r1), (q2, r2))" by (cases s) auto
  obtain q1' r1' q2' r2' where s2: "s' = ((q1', r1'), (q2', r2'))" by (cases s') auto
  have keep: "(\<forall>p \<in> set (map (\<lambda>(v, _). keep_var (v @ ''_1'')) (st_vars st)). denotes_post p m (join r1 r2) (join r1' r2')) \<longleftrightarrow> (\<forall>v \<in> fst ` set (st_vars st). r1' v = r1 v)"
    if "q = q1" "q = q1'" for m
  proof -
    have "denotes_post (keep_var (v @ ''_1'')) m (join r1 r2) (join r1' r2') \<longleftrightarrow> r1' v = r1 v" if v: "v \<in> fst ` set (st_vars st)" for v
    proof -
      have "v \<in> dom r1" "v \<in> dom r1'"
        using state_dom[OF ids(1) q] s v \<open>q = q1\<close> \<open>q = q1'\<close> unfolding s1 s2 by auto
      thus ?thesis by (subst post_keep) (auto simp: join_1)
    qed
    thus ?thesis by (simp add: case_prod_beta cong: ball_cong)
  qed
  have rd: "recv_of (e_pattern b) = Some (d, y) \<Longrightarrow> (\<exists>t. (d, t) \<in> set (ir_channels P) \<and> v \<in> denotes_type t) \<longleftrightarrow> (\<exists>t. (d, t) \<in> set (ir_channels R) \<and> v \<in> denotes_type t)" for d y v
    using declared(2) b T_right[of d v] unfolding receives_declared_def T_def by blast
  have ev: "(\<exists>m'. (c, m') \<in> events_of P (add_suffix_to_pattern ''_2'' (e_pattern b)) (join r1 r2) \<and> Q (\<lambda>n. m' (n @ ''_2''))) \<longleftrightarrow> (\<exists>m. (c, m) \<in> events_of R (e_pattern b) r2 \<and> Q m)" for Q
    by (rule add_suffix_to_pattern_events) (simp_all add: join_2 rd)
  show ?thesis
  proof (cases "q = q1 \<and> q = q1'")
    case False thus ?thesis unfolding fires_def s1 s2 pair_of_def parallel_right_edge_def by (auto simp: pair_id_inj)
  next
    case same: True
    have "fires P (parallel_right_edge (ir_states R) (q, st) b) (pair_of s) c (pair_of s') \<longleftrightarrow>
        (e_src b = q2 \<and> q = q1) \<and> (e_dst b = q2' \<and> q = q1') \<and>
        (\<exists>m. (c, m) \<in> events_of R (e_pattern b) r2 \<and> (guard_holds (e_guard b) m r2 \<and> denotes_post (e_post b) m r2 r2')) \<and> (\<forall>v \<in> fst ` set (st_vars st). r1' v = r1 v)"
      unfolding ev[symmetric] by (auto simp: fires_def parallel_right_edge_def pair_of_def s1 s2 pair_id_inj suffix_guard side_post post_conjoin keep[OF conjunct1[OF same] conjunct2[OF same], simplified])
    moreover have "(q = q1 \<and> q = q1' \<and> (\<forall>v \<in> fst ` set (st_vars st). r1' v = r1 v)) \<longleftrightarrow> q1 = q \<and> (q1', r1') = (q1, r1)"
      using same_state[OF ids(1) q, of r1 r1'] s unfolding s1 s2 by auto
    ultimately show ?thesis unfolding fires_def s1 s2 by auto
  qed
qed

lemma sync_fires:
  assumes a: "a \<in> set (ir_edges L)" and b: "b \<in> set (ir_edges R)" and i: "parallel_sync_edge (ir_states L) (ir_states R) a b = Some i"
    and s: "fst s \<in> states_of L" "snd s \<in> states_of R"
  shows "fires P i (pair_of s) c (pair_of s') \<longleftrightarrow> fires L a (fst s) c (fst s') \<and> fires R b (snd s) c (snd s')"
proof -
  obtain q1 r1 q2 r2 where s1: "s = ((q1, r1), (q2, r2))" by (cases s) auto
  obtain q1' r1' q2' r2' where s2: "s' = ((q1', r1'), (q2', r2'))" by (cases s') auto
  let ?r = "join r1 r2" and ?r' = "join r1' r2'"
  from i obtain ev extra \<sigma>a \<sigma>b where u: "unify_patterns (add_suffix_to_pattern ''_1'' (e_pattern a)) (add_suffix_to_pattern ''_2'' (e_pattern b)) = Some (ev, extra, \<sigma>a, \<sigma>b)"
    unfolding parallel_sync_edge_def by (auto split: option.splits)
  have I: "e_src i = parallel_state_id (e_src a) (e_src b)" "e_dst i = parallel_state_id (e_dst a) (e_dst b)" "e_pattern i = ev"
    "e_guard i = Conj ([subst_recv_vars \<sigma>a (add_suffix ''_1'' (e_guard a)), subst_recv_vars \<sigma>b (add_suffix ''_2'' (e_guard b))] @ extra)"
    "e_post i = Conjoin [subst_recv_vars \<sigma>a (parallel_operand_post ''_1'' (state_vars (ir_states L) (e_dst a)) (e_post a)),
                         subst_recv_vars \<sigma>b (parallel_operand_post ''_2'' (state_vars (ir_states R) (e_dst b)) (e_post b))]"
    using i unfolding parallel_sync_edge_def u by auto
  have np: "no_post (map snd \<sigma>a)" "no_post (map snd \<sigma>b)" using unify_no_post[OF u] values_pre a b by auto
  show ?thesis
  proof (cases "e_src a = q1 \<and> e_src b = q2")
    case False thus ?thesis unfolding fires_def I s1 s2 pair_of_def by (auto simp: pair_id_inj)
  next
    case src: True
    let ?A = "\<lambda>m1. guard_holds (e_guard a) m1 r1 \<and> denotes_post (e_post a) m1 r1 r1'"
    let ?B = "\<lambda>m2. guard_holds (e_guard b) m2 r2 \<and> denotes_post (e_post b) m2 r2 r2'"
    have main: "(\<exists>m. (c, m) \<in> events_of P ev ?r \<and> (\<forall>g \<in> set extra. guard_holds g m ?r) \<and>
              ?A (\<lambda>n. sub \<sigma>a m ?r (n @ ''_1'')) \<and> ?B (\<lambda>n. sub \<sigma>b m ?r (n @ ''_2''))) \<longleftrightarrow>
         (\<exists>m1 m2. (c, m1) \<in> events_of L (e_pattern a) r1 \<and> (c, m2) \<in> events_of R (e_pattern b) r2 \<and> ?A m1 \<and> ?B m2)"
    proof (rule unify_events[OF u, where T = T])
      show "denotes_value l Map.empty r1 = denotes_literal l" if "e_pattern a = Chan d l" for d l
        using literals(1) a that unfolding literals_constant_def by blast
      show "denotes_value l Map.empty r2 = denotes_literal l" if "e_pattern b = Chan d l" for d l
        using literals(2) b that unfolding literals_constant_def by blast
      show "(\<exists>t. (d, t) \<in> set (ir_channels L) \<and> v \<in> denotes_type t) \<longleftrightarrow> T d v" if "recv_of (e_pattern a) = Some (d, y)" for d y v
        using declared(1) a that T_left[of d v] unfolding receives_declared_def by blast
      show "(\<exists>t. (d, t) \<in> set (ir_channels R) \<and> v \<in> denotes_type t) \<longleftrightarrow> T d v" if "recv_of (e_pattern b) = Some (d, y)" for d y v
        using declared(2) b that T_right[of d v] unfolding receives_declared_def by blast
      show "(\<exists>t. (d, t) \<in> set (ir_channels P) \<and> v \<in> denotes_type t) \<longleftrightarrow> T d v" for d v unfolding T_def ..
      show "T d v" if "(Visible (d, Some v), m) \<in> events_of L (e_pattern a) r1" for d v m
        by (rule T_typed[OF typed(1) T_left a, of "fst s"]) (use src s that s1 in simp_all)
      show "T d v" if "(Visible (d, Some v), m) \<in> events_of R (e_pattern b) r2" for d v m
        by (rule T_typed[OF typed(2) T_right b, of "snd s"]) (use src s that s1 in simp_all)
    qed
    have "fires P i (pair_of s) c (pair_of s') \<longleftrightarrow> (e_dst a = q1' \<and> e_dst b = q2') \<and>
        (\<exists>m. (c, m) \<in> events_of P ev ?r \<and> (\<forall>g \<in> set extra. guard_holds g m ?r) \<and>
              ?A (\<lambda>n. sub \<sigma>a m ?r (n @ ''_1'')) \<and> ?B (\<lambda>n. sub \<sigma>b m ?r (n @ ''_2'')))"
      unfolding fires_def I s1 s2 pair_of_def using src
      by (auto simp: pair_id_inj guard_conj post_conjoin substs_sub(1) substs_sub(2)[OF np(1)] substs_sub(2)[OF np(2)] suffix_guard side_post)
    also have "\<dots> \<longleftrightarrow> fires L a (fst s) c (fst s') \<and> fires R b (snd s) c (snd s')"
      unfolding main using src by (auto simp: fires_def s1 s2)
    finally show ?thesis .
  qed
qed

lemma mem_synced:
  "i \<in> set [e. a \<leftarrow> A, b \<leftarrow> B, p a, q b, e \<leftarrow> (case f a b of Some e \<Rightarrow> [e] | None \<Rightarrow> [])] \<longleftrightarrow>
   (\<exists>a \<in> set A. \<exists>b \<in> set B. p a \<and> q b \<and> f a b = Some i)"
proof -
  have "i \<in> set (case y of Some e \<Rightarrow> [e] | None \<Rightarrow> []) \<longleftrightarrow> y = Some i" for y by (cases y) auto
  thus ?thesis by auto
qed

lemma mem_left: "i \<in> set [g a r. a \<leftarrow> A, \<not> p a, r \<leftarrow> C] \<longleftrightarrow> (\<exists>a \<in> set A. \<exists>r \<in> set C. \<not> p a \<and> i = g a r)" by auto

lemma mem_right: "i \<in> set [h l b. l \<leftarrow> C, b \<leftarrow> B, \<not> q b] \<longleftrightarrow> (\<exists>b \<in> set B. \<exists>l \<in> set C. \<not> q b \<and> i = h l b)" by auto

lemma edges_P:
  "i \<in> set (ir_edges P) \<longleftrightarrow>
     (\<exists>a \<in> set (ir_edges L). \<exists>b \<in> set (ir_edges R). parallel_synced S a \<and> parallel_synced S b \<and> parallel_sync_edge (ir_states L) (ir_states R) a b = Some i)
   \<or> (\<exists>a \<in> set (ir_edges L). \<exists>r \<in> set (ir_states R). \<not> parallel_synced S a \<and> i = parallel_left_edge (ir_states L) a r)
   \<or> (\<exists>b \<in> set (ir_edges R). \<exists>l \<in> set (ir_states L). \<not> parallel_synced S b \<and> i = parallel_right_edge (ir_states R) l b)"
  unfolding P_def(5) set_append Un_iff mem_synced mem_left mem_right by blast

(* 積の状態の遷移は、並行合成の遷移である。 *)
lemma par_step:
  assumes s: "fst s \<in> states_of L" "snd s \<in> states_of R" and s': "fst s' \<in> states_of L" "snd s' \<in> states_of R"
  shows "denotes_step P (pair_of s) c (pair_of s') \<longleftrightarrow> lts_par (named S) (denotes_step L) (denotes_step R) s c s'"
proof -
  have P: "pair_of s' \<in> states_of P" unfolding states_pair using s' by blast
  have in_R: "\<exists>st. (fst (snd s), st) \<in> set (ir_states R)" using s(2) unfolding ir_model_base.StateSpace_def by auto
  have in_L: "\<exists>st. (fst (fst s), st) \<in> set (ir_states L)" using s(1) unfolding ir_model_base.StateSpace_def by auto
  show ?thesis
  proof
    assume "denotes_step P (pair_of s) c (pair_of s')"
    then obtain i where i: "i \<in> set (ir_edges P)" and f: "fires P i (pair_of s) c (pair_of s')" unfolding step_fires by blast
    from i[unfolded edges_P] show "lts_par (named S) (denotes_step L) (denotes_step R) s c s'"
    proof (elim disjE bexE conjE)
      fix a b assume a: "a \<in> set (ir_edges L)" "b \<in> set (ir_edges R)" "parallel_synced S a" and e: "parallel_sync_edge (ir_states L) (ir_states R) a b = Some i"
      from f have g: "fires L a (fst s) c (fst s')" "fires R b (snd s) c (snd s')" unfolding sync_fires[OF a(1,2) e s] by simp_all
      from fires_synced[OF g(1), of S] a(3) obtain x where "c = Visible x" "x \<in> named S" by blast
      moreover have "denotes_step L (fst s) c (fst s')" "denotes_step R (snd s) c (snd s')" unfolding step_fires using g a s' by blast+
      ultimately show ?thesis unfolding lts_par_def by blast
    next
      fix a r assume a: "a \<in> set (ir_edges L)" "r \<in> set (ir_states R)" "\<not> parallel_synced S a" and i: "i = parallel_left_edge (ir_states L) a r"
      from f have g: "fires L a (fst s) c (fst s')" "snd s' = snd s"
        unfolding i using left_fires[of a "fst r" "snd r" s s' c] a s s' by simp_all
      from fires_synced[OF g(1), of S] a(3) have "\<forall>x. c = Visible x \<longrightarrow> x \<notin> named S" by blast
      moreover have "denotes_step L (fst s) c (fst s')" unfolding step_fires using g a s' by blast
      ultimately show ?thesis unfolding lts_par_def using g(2) by blast
    next
      fix b l assume b: "b \<in> set (ir_edges R)" "l \<in> set (ir_states L)" "\<not> parallel_synced S b" and i: "i = parallel_right_edge (ir_states R) l b"
      from f have g: "fires R b (snd s) c (snd s')" "fst s' = fst s"
        unfolding i using right_fires[of b "fst l" "snd l" s s' c] b s s' by simp_all
      from fires_synced[OF g(1), of S] b(3) have "\<forall>x. c = Visible x \<longrightarrow> x \<notin> named S" by blast
      moreover have "denotes_step R (snd s) c (snd s')" unfolding step_fires using g b s' by blast
      ultimately show ?thesis unfolding lts_par_def using g(2) by blast
    qed
  next
    assume "lts_par (named S) (denotes_step L) (denotes_step R) s c s'"
    then consider (sync) x where "c = Visible x" "x \<in> named S" "denotes_step L (fst s) c (fst s')" "denotes_step R (snd s) c (snd s')"
      | (left) "\<forall>x. c = Visible x \<longrightarrow> x \<notin> named S" "denotes_step L (fst s) c (fst s')" "snd s' = snd s"
      | (right) "\<forall>x. c = Visible x \<longrightarrow> x \<notin> named S" "denotes_step R (snd s) c (snd s')" "fst s' = fst s"
      unfolding lts_par_def by blast
    then obtain i where "i \<in> set (ir_edges P)" "fires P i (pair_of s) c (pair_of s')"
    proof cases
      case sync
      from sync(3,4) obtain a b where a: "a \<in> set (ir_edges L)" "b \<in> set (ir_edges R)" and f: "fires L a (fst s) c (fst s')" "fires R b (snd s) c (snd s')"
        unfolding step_fires by blast
      have sy: "parallel_synced S a" "parallel_synced S b" using fires_synced[OF f(1), of S] fires_synced[OF f(2), of S] sync(1,2) by blast+
      have "pattern_name (e_pattern a) = pattern_name (e_pattern b)" using f event_name unfolding fires_def sync(1) by metis
      from unifiable[OF a sy this] have "unify_patterns (add_suffix_to_pattern ''_1'' (e_pattern a)) (add_suffix_to_pattern ''_2'' (e_pattern b)) \<noteq> None" unfolding unify_add_suffix .
      then obtain i where i: "parallel_sync_edge (ir_states L) (ir_states R) a b = Some i" unfolding parallel_sync_edge_def by (auto split: option.splits)
      have "i \<in> set (ir_edges P)" unfolding edges_P using a sy i by blast
      moreover have "fires P i (pair_of s) c (pair_of s')" unfolding sync_fires[OF a i s] using f by blast
      ultimately show ?thesis by (rule that)
    next
      case left
      from left(2) obtain a where a: "a \<in> set (ir_edges L)" and f: "fires L a (fst s) c (fst s')" unfolding step_fires by blast
      from in_R obtain st where st: "(fst (snd s), st) \<in> set (ir_states R)" by blast
      have "\<not> parallel_synced S a" using fires_synced[OF f, of S] left(1) by blast
      hence "parallel_left_edge (ir_states L) a (fst (snd s), st) \<in> set (ir_edges P)" unfolding edges_P using a st by blast
      moreover have "fires P (parallel_left_edge (ir_states L) a (fst (snd s), st)) (pair_of s) c (pair_of s')"
        unfolding left_fires[OF a st s(2) s'(2)] using f left(3) by simp
      ultimately show ?thesis by (rule that)
    next
      case right
      from right(2) obtain b where b: "b \<in> set (ir_edges R)" and f: "fires R b (snd s) c (snd s')" unfolding step_fires by blast
      from in_L obtain st where st: "(fst (fst s), st) \<in> set (ir_states L)" by blast
      have "\<not> parallel_synced S b" using fires_synced[OF f, of S] right(1) by blast
      hence "parallel_right_edge (ir_states R) (fst (fst s), st) b \<in> set (ir_edges P)" unfolding edges_P using b st by blast
      moreover have "fires P (parallel_right_edge (ir_states R) (fst (fst s), st) b) (pair_of s) c (pair_of s')"
        unfolding right_fires[OF b st s(1) s'(1)] using f right(3) by simp
      ultimately show ?thesis by (rule that)
    qed
    thus "denotes_step P (pair_of s) c (pair_of s')" unfolding step_fires using P by blast
  qed
qed

lemma par_init: "denotes_init P (pair_of s) \<and> fst s \<in> states_of L \<and> snd s \<in> states_of R \<longleftrightarrow> lts_both (denotes_init L) (denotes_init R) s"
proof -
  obtain q1 r1 q2 r2 where s1: "s = ((q1, r1), (q2, r2))" by (cases s) auto
  have e: "denotes_post (parallel_operand_post ''_1'' vs p) Map.empty Map.empty (join r1 r2) = denotes_post p Map.empty Map.empty r1"
          "denotes_post (parallel_operand_post ''_2'' vs p) Map.empty Map.empty (join r1 r2) = denotes_post p Map.empty Map.empty r2" for vs p
    unfolding parallel_operand_post_def post_renamevars by (rule post_add_suffix; simp add: join_1 join_2)+
  have "pair_of s \<in> states_of P" if "fst s \<in> states_of L" "snd s \<in> states_of R" using that states_pair by blast
  thus ?thesis unfolding denotes_init_def lts_both_def P_def(3,4) by (auto simp: s1 pair_of_def pair_id_inj post_conjoin e)
qed

lemma par_term: "denotes_term P (pair_of s) \<longleftrightarrow> lts_both (denotes_term L) (denotes_term R) s"
  unfolding denotes_term_def lts_both_def P_def(6) pair_of_def by (auto simp: pair_id_inj)

lemma parallel_unsafe_correct:
  "lts_bisimilar (denotes_init P) (denotes_step P) (denotes_term P)
     (lts_both (denotes_init L) (denotes_init R)) (lts_par (named S) (denotes_step L) (denotes_step R)) (lts_both (denotes_term L) (denotes_term R))"
proof -
  let ?in = "\<lambda>s. fst s \<in> states_of L \<and> snd s \<in> states_of R"
  let ?R = "\<lambda>t s. t = pair_of s \<and> ?in s"
  have "lts_bisim ?R (denotes_step P) (denotes_term P) (lts_par (named S) (denotes_step L) (denotes_step R)) (lts_both (denotes_term L) (denotes_term R))"
  proof (rule bisimI)
    fix t s c t' assume r: "?R t s" and st: "denotes_step P t c t'"
    from st obtain s' where s': "t' = pair_of s'" "?in s'" unfolding step_fires states_pair by blast
    have "lts_par (named S) (denotes_step L) (denotes_step R) s c s'" using par_step[of s s' c] r s' st by blast
    with s' show "\<exists>s'. lts_par (named S) (denotes_step L) (denotes_step R) s c s' \<and> ?R t' s'" by blast
  next
    fix t s c s' assume r: "?R t s" and st: "lts_par (named S) (denotes_step L) (denotes_step R) s c s'"
    have s': "?in s'" using st r unfolding lts_par_def step_fires by auto
    have "denotes_step P t c (pair_of s')" using par_step[of s s' c] r s' st by blast
    with s' show "\<exists>t'. denotes_step P t c t' \<and> ?R t' s'" by blast
  next
    fix t s assume "?R t s" thus "denotes_term P t = lts_both (denotes_term L) (denotes_term R) s" using par_term by blast
  qed
  moreover have "\<exists>s. lts_both (denotes_init L) (denotes_init R) s \<and> ?R t s" if t: "denotes_init P t" for t
  proof -
    from t obtain s where "t = pair_of s" "?in s" unfolding denotes_init_def states_pair by blast
    thus ?thesis using par_init[of s] t by blast
  qed
  moreover have "\<exists>t. denotes_init P t \<and> ?R t s" if "lts_both (denotes_init L) (denotes_init R) s" for s using par_init[of s] that by blast
  ultimately show ?thesis unfolding lts_bisimilar_def by (intro exI[of _ ?R] conjI allI impI) blast+
qed

(* 並行合成した内部表現の遷移系は、2つの遷移系の並行合成と、強双模倣である。 *)
theorem parallel_correct:
  "lts_bisimilar (denotes_init Q) (denotes_step Q) (denotes_term Q)
     (lts_both (denotes_init L) (denotes_init R)) (lts_par (named S) (denotes_step L) (denotes_step R)) (lts_both (denotes_term L) (denotes_term R))"
  unfolding avoid_capture_correct[OF Q_def] by (rule parallel_unsafe_correct)

(* 並行合成した内部表現のトレースと安定失敗は、不変条件10を満たす2つの内部表現の、FDR の並行合成のものと等しい。 *)
theorem parallel_traces_fdr:
  "lts_traces (denotes_init Q) (denotes_step Q) (denotes_term Q)
     = lts_traces (fdr_init (denotes_init L) (denotes_init R)) (fdr_par (named S) (denotes_step L) (denotes_term L) (denotes_step R) (denotes_term R)) fdr_term"
  unfolding bisimilar_traces[OF parallel_correct] by (rule par_traces_fdr)

theorem parallel_failures_fdr:
  assumes "ends_apart L" "ends_apart R"
  shows "lts_failures (denotes_init Q) (denotes_step Q) (denotes_term Q)
     = lts_failures (fdr_init (denotes_init L) (denotes_init R)) (fdr_par (named S) (denotes_step L) (denotes_term L) (denotes_step R) (denotes_term R)) fdr_term"
  unfolding bisimilar_failures[OF parallel_correct] by (rule par_failures_fdr[OF ir_ends_alone[OF assms(1)] ir_ends_alone[OF assms(2)]])

end

end
