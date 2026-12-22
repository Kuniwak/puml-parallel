(* 内部表現の演算（IR_Ops_Spec）の正しさ（CSP_Proofs の証明の方針の層2）：
   演算の結果の遷移系は、演算の対象の遷移系に、対応する CSP の演算子を施したものである。
   遷移系は、内部表現から直接定めた無限モードのもの（Model_Of_IR_Proofs の ir_step）である。
   内部表現から生成したモデルの遷移系は、これと強双模倣なので（ir_bisimilar）、生成したモデルについても同じことが成り立つ。

   演算は、IST を式の位置にもつ内部表現の上で定めてある。したがって、この理論の意味関数は、IST の意味を決める：
   IST を言語グルーの unparse が文字列にし、その文字列を言語が読んだ式の意味である。 *)
theory IR_Ops_Proofs imports IR_Ops_Spec Model_Of_IR_Proofs begin

(* 名前 n をもつ可視イベント（名前とフィールドの値の組）の集合。 *)
definition named :: "chan_name list \<Rightarrow> (chan_name \<times> 'v option) set" where "named H = {a. fst a \<in> set H}"

(* 名前の改名による、可視イベントの写像。 *)
definition new_event :: "(chan_name \<times> chan_name) list \<Rightarrow> chan_name \<times> 'v option \<Rightarrow> chan_name \<times> 'v option" where
  "new_event R a = (new_name R (fst a), snd a)"

(* 状態空間は、状態の宣言だけで決まる。 *)
lemma states_cong: "m_states M = m_states M' \<Longrightarrow> ir_model_base.StateSpace M D = ir_model_base.StateSpace M' D"
  by (simp add: ir_model_base.StateSpace_def)

(* イベントパターンが表すイベントは、チャネルの宣言だけで決まる。 *)
lemma events_cong:
  "m_channels M = m_channels M' \<Longrightarrow>
   ir_model_base.denotes_event_pattern M D l s p r = ir_model_base.denotes_event_pattern M' D l s p r"
proof (induction p)
  case (Tau o') thus ?case by (cases o') (simp_all add: ir_model_base.denotes_event_pattern.simps)
qed (simp_all add: ir_model_base.denotes_event_pattern.simps)

(* 演算の対象は、IST を式の位置にもつ内部表現である。 *)
locale ist_meaning = ir_meaning denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post
  for denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal :: "ist \<Rightarrow> 'v" and denotes_send denotes_leaf tree_of denotes_post
begin

lemma tau_events:
  "(c, m) \<in> events_of M (event_pattern_t.Tau (Some p)) r \<longleftrightarrow> (\<exists>a. c = event.Tau (Some a) \<and> (Visible a, m) \<in> events_of M p r)"
  by (auto simp: ir_model_base.denotes_event_pattern.simps)

lemma recv_events:
  "(c, m) \<in> events_of M (Recv d x) r \<longleftrightarrow>
   (\<exists>v. c = Visible (d, Some v) \<and> m = [x \<mapsto> v] \<and> (\<exists>t. (d, t) \<in> set (m_channels M) \<and> v \<in> denotes_type t))"
  by (auto simp: ir_model_base.denotes_event_pattern.simps)

section \<open>生成したモデル\<close>

(* M' の遷移系が、M の遷移系のイベントを f で書き換えたものであるとき、M' から生成したモデルと、M から生成したモデルのイベントを
   f で書き換えたものは、強双模倣である。イベントは、その名前とフィールドの値の組で比べる。 *)
lemma models_relabel:
  assumes A: "model_infinite_of_ir M denotes_type denotes_literal denotes_send denotes_leaf tree_of nt sv ev eo si es se en ie denotes_post ii gi ti"
    and B: "model_infinite_of_ir M' denotes_type denotes_literal denotes_send denotes_leaf tree_of nt' sv' ev' eo' si' es' se' en' ie' denotes_post ii' gi' ti'"
    and ty: "ir_typed M" "ir_typed M'"
    and op: "ir_init M' = ir_init M" "ir_step M' = lts_relabel f (ir_step M)" "ir_term M' = ir_term M"
  shows "lts_bisimilar ii' (lts_relabel (map_event ev') (step_of si' es' ie' gi' ti')) (model_infinite.terminates si' es' gi')
                       ii (lts_relabel f (lts_relabel (map_event ev) (step_of si es ie gi ti))) (model_infinite.terminates si es gi)"
proof (rule bisimilar_trans)
  show "lts_bisimilar ii' (lts_relabel (map_event ev') (step_of si' es' ie' gi' ti')) (model_infinite.terminates si' es' gi')
          (ir_init M) (lts_relabel f (ir_step M)) (ir_term M)"
    using model_infinite_of_ir.ir_bisimilar[OF B ty(2)] unfolding op .
  show "lts_bisimilar (ir_init M) (lts_relabel f (ir_step M)) (ir_term M)
          ii (lts_relabel f (lts_relabel (map_event ev) (step_of si es ie gi ti))) (model_infinite.terminates si es gi)"
    by (rule bisimilar_sym[OF relabel_cong[OF model_infinite_of_ir.ir_bisimilar[OF A ty(1)]]])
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
        (\<exists>v. c = hide_event (named H) (Visible (d, Some v)) \<and> m = [x \<mapsto> v] \<and> (\<exists>t. (d, t) \<in> set (m_channels M) \<and> v \<in> denotes_type t))"
    by (auto simp: ir_model_base.denotes_event_pattern.simps simp del: hide_event.simps)
  thus ?thesis unfolding Recv by (auto simp: hide_pattern_def named_def ir_model_base.denotes_event_pattern.simps)
qed (auto simp: hide_pattern_def named_def ir_model_base.denotes_event_pattern.simps)

(* 隠蔽した内部表現の遷移系は、もとの遷移系の隠蔽である。 *)
theorem hide_correct:
  assumes "hide H M = Ok M'"
  shows "ir_init M' = ir_init M" "ir_step M' = lts_hide (named H) (ir_step M)" "ir_term M' = ir_term M"
proof -
  let ?h = "\<lambda>e. e\<lparr>e_pattern := hide_pattern H (e_pattern e)\<rparr>"
  have M': "M' = M\<lparr>m_edges := map ?h (m_edges M)\<rparr>" using assms unfolding hide_def by (auto split: if_splits)
  have S: "states_of M' = states_of M" by (rule states_cong) (simp add: M')
  have E: "events_of M' p r = events_of M p r" for p r by (rule events_cong) (simp add: M')
  show "ir_init M' = ir_init M" by (intro ext) (simp add: ir_init_def S, simp add: M')
  show "ir_term M' = ir_term M" by (intro ext) (simp add: ir_term_def M')
  show "ir_step M' = lts_hide (named H) (ir_step M)"
  proof (intro ext iffI)
    fix t c t' assume "ir_step M' t c t'"
    then obtain i m where i: "i \<in> set (m_edges M)" "t' \<in> states_of M" "e_src i = fst t" "e_dst i = fst t'"
      "(c, m) \<in> events_of M (hide_pattern H (e_pattern i)) (snd t)" "guard_holds (e_guard i) m (snd t)" "denotes_post (e_post i) m (snd t) (snd t')"
      unfolding ir_step_def S E by (auto simp: M')
    from i(5)[unfolded hide_events] obtain b where "c = hide_event (named H) b" "(b, m) \<in> events_of M (e_pattern i) (snd t)" by blast
    thus "lts_hide (named H) (ir_step M) t c t'" unfolding lts_relabel_def ir_step_def using i by blast
  next
    fix t c t' assume "lts_hide (named H) (ir_step M) t c t'"
    then obtain b i m where c: "c = hide_event (named H) b" and i: "i \<in> set (m_edges M)" "t' \<in> states_of M" "e_src i = fst t" "e_dst i = fst t'"
      "(b, m) \<in> events_of M (e_pattern i) (snd t)" "guard_holds (e_guard i) m (snd t)" "denotes_post (e_post i) m (snd t) (snd t')"
      unfolding lts_relabel_def ir_step_def by blast
    have "(c, m) \<in> events_of M (hide_pattern H (e_pattern i)) (snd t)" unfolding hide_events using c i(5) by blast
    moreover have "?h i \<in> set (m_edges M')" using i(1) by (simp add: M')
    ultimately show "ir_step M' t c t'" unfolding ir_step_def S E using i(2-4,6,7) by (intro conjI bexI[of _ "?h i"] exI[of _ m]) simp_all
  qed
qed

section \<open>改名\<close>

(* 受信フィールドをもつイベントパターンのチャネルは、宣言されている（INTERNAL_REPRESENTATION_ja.md の不変条件7）。 *)
definition receives_declared :: "model \<Rightarrow> bool" where
  "receives_declared M \<longleftrightarrow> (\<forall>i \<in> set (m_edges M). \<forall>c x. recv_of (e_pattern i) = Some (c, x) \<longrightarrow> c \<in> fst ` set (m_channels M))"

lemma rename_events_of:
  assumes ch: "\<And>c v. c \<in> fst ` set (m_channels M) \<Longrightarrow>
      (\<exists>t. (new_name R c, t) \<in> set (m_channels M') \<and> v \<in> denotes_type t) \<longleftrightarrow> (\<exists>t. (c, t) \<in> set (m_channels M) \<and> v \<in> denotes_type t)"
    and d: "\<And>c x. recv_of p = Some (c, x) \<Longrightarrow> c \<in> fst ` set (m_channels M)"
  shows "(c, m) \<in> events_of M' (rename_event R p) r \<longleftrightarrow> (\<exists>b. c = map_event (new_event R) b \<and> (b, m) \<in> events_of M p r)"
  using d
proof (induction p arbitrary: c)
  case (Tau o')
  show ?case
  proof (cases o')
    case None thus ?thesis by (auto simp: ir_model_base.denotes_event_pattern.simps)
  next
    case (Some q)
    have IH: "(c, m) \<in> events_of M' (rename_event R q) r \<longleftrightarrow> (\<exists>b. c = map_event (new_event R) b \<and> (b, m) \<in> events_of M q r)" for c
      using Tau.IH[of q] Tau.prems Some by simp
    have v: "(Visible a, m) \<in> events_of M' (rename_event R q) r \<longleftrightarrow> (\<exists>a'. a = new_event R a' \<and> (Visible a', m) \<in> events_of M q r)" for a
    proof -
      have "Visible a = map_event (new_event R) b \<longleftrightarrow> (\<exists>a'. b = Visible a' \<and> a = new_event R a')" for b by (cases b) auto
      thus ?thesis unfolding IH by simp blast
    qed
    have "(\<exists>b. c = map_event (new_event R) b \<and> (\<exists>a. b = event.Tau (Some a) \<and> (Visible a, m) \<in> events_of M q r)) \<longleftrightarrow>
          (\<exists>a. c = map_event (new_event R) (event.Tau (Some a)) \<and> (Visible a, m) \<in> events_of M q r)" by blast
    also have "\<dots> \<longleftrightarrow> (\<exists>a. c = event.Tau (Some a) \<and> (\<exists>a'. a = new_event R a' \<and> (Visible a', m) \<in> events_of M q r))"
      by (simp del: split_paired_Ex) blast
    finally show ?thesis unfolding Some rename_event.simps tau_events v by (rule sym)
  qed
next
  case (Recv d x)
  have "d \<in> fst ` set (m_channels M)" using Recv by simp
  hence "(c, m) \<in> events_of M' (rename_event R (Recv d x)) r \<longleftrightarrow>
      (\<exists>v. c = Visible (new_name R d, Some v) \<and> m = [x \<mapsto> v] \<and> (\<exists>t. (d, t) \<in> set (m_channels M) \<and> v \<in> denotes_type t))"
    unfolding rename_event.simps recv_events by (simp only: ch)
  moreover have "map_event (new_event R) (Visible (d, Some v)) = Visible (new_name R d, Some v)" for v by (simp add: new_event_def)
  ultimately show ?case unfolding recv_events by metis
qed (auto simp: ir_model_base.denotes_event_pattern.simps new_event_def)

(* 改名した内部表現の遷移系は、もとの遷移系の改名である。 *)
theorem rename_correct:
  assumes ok: "rename_events R M = Ok M'" and rd: "receives_declared M"
  shows "ir_init M' = ir_init M" "ir_step M' = lts_rename (new_event R) (ir_step M)" "ir_term M' = ir_term M"
proof -
  let ?h = "\<lambda>e. e\<lparr>e_pattern := rename_event R (e_pattern e)\<rparr>"
  let ?C = "remdups (map (\<lambda>(c, t). (new_name R c, t)) (m_channels M))"
  have M': "M' = M\<lparr>m_channels := ?C, m_edges := map ?h (m_edges M)\<rparr>" and ag: "channels_agree ?C ?C"
    using ok unfolding rename_events_def Let_def by (auto split: if_splits)
  have S: "states_of M' = states_of M" by (rule states_cong) (simp add: M')
  have ch: "(\<exists>t. (new_name R c, t) \<in> set (m_channels M') \<and> v \<in> denotes_type t) \<longleftrightarrow> (\<exists>t. (c, t) \<in> set (m_channels M) \<and> v \<in> denotes_type t)"
    if "c \<in> fst ` set (m_channels M)" for c v
  proof -
    from that obtain u where u: "(c, u) \<in> set (m_channels M)" by auto
    have in_C: "(new_name R d, t) \<in> set ?C" if "(d, t) \<in> set (m_channels M)" for d t using that by force
    have same: "t = u" if "(new_name R c, t) \<in> set ?C" for t
      using ag that in_C[OF u] unfolding channels_agree_def by fast
    have C: "m_channels M' = ?C" by (simp add: M')
    show ?thesis unfolding C using same in_C u by blast
  qed
  have E: "(c, m) \<in> events_of M' (rename_event R (e_pattern i)) r \<longleftrightarrow> (\<exists>b. c = map_event (new_event R) b \<and> (b, m) \<in> events_of M (e_pattern i) r)"
    if "i \<in> set (m_edges M)" for i c m r
    using rename_events_of[of M R M', OF ch] rd that unfolding receives_declared_def by blast
  show "ir_init M' = ir_init M" by (intro ext) (simp add: ir_init_def S, simp add: M')
  show "ir_term M' = ir_term M" by (intro ext) (simp add: ir_term_def M')
  show "ir_step M' = lts_rename (new_event R) (ir_step M)"
  proof (intro ext iffI)
    fix t c t' assume "ir_step M' t c t'"
    then obtain i m where i: "i \<in> set (m_edges M)" "t' \<in> states_of M" "e_src i = fst t" "e_dst i = fst t'"
      "(c, m) \<in> events_of M' (rename_event R (e_pattern i)) (snd t)" "guard_holds (e_guard i) m (snd t)" "denotes_post (e_post i) m (snd t) (snd t')"
      unfolding ir_step_def S by (auto simp: M')
    from i(5)[unfolded E[OF i(1)]] obtain b where "c = map_event (new_event R) b" "(b, m) \<in> events_of M (e_pattern i) (snd t)" by blast
    thus "lts_rename (new_event R) (ir_step M) t c t'" unfolding lts_relabel_def ir_step_def using i by blast
  next
    fix t c t' assume "lts_rename (new_event R) (ir_step M) t c t'"
    then obtain b i m where c: "c = map_event (new_event R) b" and i: "i \<in> set (m_edges M)" "t' \<in> states_of M" "e_src i = fst t" "e_dst i = fst t'"
      "(b, m) \<in> events_of M (e_pattern i) (snd t)" "guard_holds (e_guard i) m (snd t)" "denotes_post (e_post i) m (snd t) (snd t')"
      unfolding lts_relabel_def ir_step_def by blast
    have "(c, m) \<in> events_of M' (rename_event R (e_pattern i)) (snd t)" unfolding E[OF i(1)] using c i(5) by blast
    moreover have "?h i \<in> set (m_edges M')" using i(1) by (simp add: M')
    ultimately show "ir_step M' t c t'" unfolding ir_step_def S using i(2-4,6,7) by (intro conjI bexI[of _ "?h i"] exI[of _ m]) simp_all
  qed
qed

end

section \<open>並行合成の状態\<close>

(* 状態 ID の組から作る状態 ID は、異なる組に対して異なる。 *)
lemma esc_split: "esc a @ ''__'' @ x = esc a' @ ''__'' @ y \<Longrightarrow> a = a' \<and> x = y"
proof (induction a arbitrary: a')
  case Nil thus ?case by (cases a') (auto split: if_splits)
next
  case (Cons c s) thus ?case by (cases a') (auto split: if_splits)
qed

lemma esc_inj: "esc a = esc b \<Longrightarrow> a = b"
  using esc_split[of a "[]" b "[]"] by simp

lemma pair_id_inj: "pair_id a b = pair_id a' b' \<longleftrightarrow> a = a' \<and> b = b'"
  unfolding pair_id_def using esc_split esc_inj by blast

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
  "pair_of s = (pair_id (fst (fst s)) (fst (snd s)), join (snd (fst s)) (snd (snd s)))"

lemma pair_of_inj: "pair_of s = pair_of t \<longleftrightarrow> s = t"
  by (cases s; cases t) (auto simp: pair_of_def pair_id_inj join_inj)

section \<open>並行合成\<close>

(* 並行合成の正しさのために、言語グルーに求める、IST の意味の条件。組み込み関数の条件は BUILTIN_ja.md の定義による。
   改名と置換の条件（_rename・_substs）は、名前の捕獲があると成り立たない：
   OPAQUE の部品の文字列が、新しい名前と同じ名前の定数か束縛変数をもつとき、書き換えた式の意味は変わる。
   例：n を n_1 に改名すると、DEFS の定数 n_1 と比べる n < n_1 は n_1 < n_1 になる。
   したがって、この理論の結果は、名前の捕獲がない内部表現についてのものである。捕獲を誰が防ぐかは、仕様で未定である。
   denotes_value は、値の式の意味関数であり、受信変数と事前の状態変数の値を受ける。 *)
locale ist_builtin = ist_meaning denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post
  for denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of denotes_post +
  fixes denotes_value :: "ist \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v"
  assumes literal_value: "denotes_literal l = denotes_value l Map.empty Map.empty"
    and send_value: "denotes_send e r = denotes_value e Map.empty r"
    and recv_value: "m x = Some u \<Longrightarrow> denotes_value (RecvVar x) m r = u"
    (* 組み込み関数。 *)
    and guard_conj:   "guard_holds (Conj gs) m r \<longleftrightarrow> (\<forall>g \<in> set gs. guard_holds g m r)"
    and guard_equal:  "guard_holds (Equal e f) m r \<longleftrightarrow> denotes_value e m r = denotes_value f m r"
    and post_conjoin: "denotes_post (Conjoin ps) m r r' \<longleftrightarrow> (\<forall>p \<in> set ps. denotes_post p m r r')"
    and post_renamevars: "denotes_post (RenameVars p vs) m r r' \<longleftrightarrow> denotes_post p m r r'"
    and post_keep:    "denotes_post (keep_var v) m r r' \<longleftrightarrow> r' v = r v"
    (* 識別子に接尾辞を付けた式の値は、付ける前の名前で引いた値による、もとの式の値である。 *)
    and value_rename: "(\<And>n. m' (n @ x) = m n) \<Longrightarrow> (\<And>n. r' (n @ x) = r n) \<Longrightarrow> denotes_value (rename x e) m' r' = denotes_value e m r"
    and guard_rename: "(\<And>n. m' (n @ x) = m n) \<Longrightarrow> (\<And>n. r' (n @ x) = r n) \<Longrightarrow> guard_holds (rename x g) m' r' = guard_holds g m r"
    and post_rename:  "(\<And>n. m' (n @ x) = m n) \<Longrightarrow> (\<And>n. r' (n @ x) = r n) \<Longrightarrow> (\<And>n. s' (n @ x) = s n) \<Longrightarrow>
                       denotes_post (rename x p) m' r' s' = denotes_post p m r s"
    (* 受信変数を置き換えた式の値は、受信変数の値を、置き換える式の値にしたときの、もとの式の値である。 *)
    and guard_substs: "guard_holds (substs \<sigma> g) m r = guard_holds g (\<lambda>n. case map_of \<sigma> n of Some t \<Rightarrow> Some (denotes_value t m r) | None \<Rightarrow> m n) r"
    and post_substs:  "denotes_post (substs \<sigma> p) m r r' = denotes_post p (\<lambda>n. case map_of \<sigma> n of Some t \<Rightarrow> Some (denotes_value t m r) | None \<Rightarrow> m n) r r'"
begin

(* チャネルのリテラルの値は、状態変数の値によらない。 *)
definition literals_constant :: "model \<Rightarrow> bool" where
  "literals_constant M \<longleftrightarrow> (\<forall>i \<in> set (m_edges M). \<forall>c l r. e_pattern i = Chan c l \<longrightarrow> denotes_value l Map.empty r = denotes_literal l)"

lemma simple_events:
  "(c, m) \<in> events_of M (EvName d) r \<longleftrightarrow> c = Visible (d, None) \<and> m = Map.empty"
  "(c, m) \<in> events_of M (Chan d l) r \<longleftrightarrow> c = Visible (d, Some (denotes_literal l)) \<and> m = Map.empty"
  "(c, m) \<in> events_of M (Send d x) r \<longleftrightarrow> c = Visible (d, Some (denotes_send x r)) \<and> m = Map.empty"
  "(c, m) \<in> events_of M (event_pattern_t.Tau None) r \<longleftrightarrow> c = event.Tau None \<and> m = Map.empty"
  "(c, m) \<in> events_of M event_pattern_t.Tick r \<longleftrightarrow> c = event.Tick \<and> m = Map.empty"
  by (auto simp: ir_model_base.denotes_event_pattern.simps)

lemma rename_literal: "denotes_literal (rename x l) = denotes_literal l"
  unfolding literal_value by (rule value_rename) simp_all

lemma rename_send: "(\<And>n. r' (n @ x) = r n) \<Longrightarrow> denotes_send (rename x e) r' = denotes_send e r"
  unfolding send_value by (rule value_rename) simp_all

lemma map_pattern_tau: "map_pattern ex bd (event_pattern_t.Tau o') = event_pattern_t.Tau (map_option (map_pattern ex bd) o')"
  by (cases o') simp_all

(* 接尾辞を付けたイベントパターンは、同じイベントを表し、受信変数の名前に接尾辞を付ける。 *)
lemma rename_pattern_events:
  assumes r: "\<And>n. r' (n @ x) = r n"
    and ch: "\<And>d y v. recv_of p = Some (d, y) \<Longrightarrow>
      (\<exists>t. (d, t) \<in> set (m_channels M') \<and> v \<in> denotes_type t) \<longleftrightarrow> (\<exists>t. (d, t) \<in> set (m_channels M) \<and> v \<in> denotes_type t)"
  shows "(\<exists>m'. (c, m') \<in> events_of M' (rename_pattern x p) r' \<and> Q (\<lambda>n. m' (n @ x))) \<longleftrightarrow> (\<exists>m. (c, m) \<in> events_of M p r \<and> Q m)"
  using ch
proof (induction p arbitrary: c)
  case (Tau o')
  show ?case
  proof (cases o')
    case None thus ?thesis by (simp add: rename_pattern_def simple_events)
  next
    case (Some q)
    have IH: "(\<exists>m'. (c, m') \<in> events_of M' (rename_pattern x q) r' \<and> Q (\<lambda>n. m' (n @ x))) \<longleftrightarrow> (\<exists>m. (c, m) \<in> events_of M q r \<and> Q m)" for c
      by (rule Tau.IH) (use Some Tau.prems in simp_all)
    have p: "rename_pattern x (event_pattern_t.Tau (Some q)) = event_pattern_t.Tau (Some (rename_pattern x q))" by (simp add: rename_pattern_def)
    have "(\<exists>m'. (c, m') \<in> events_of M' (event_pattern_t.Tau (Some (rename_pattern x q))) r' \<and> Q (\<lambda>n. m' (n @ x))) \<longleftrightarrow>
          (\<exists>a. c = event.Tau (Some a) \<and> (\<exists>m'. (Visible a, m') \<in> events_of M' (rename_pattern x q) r' \<and> Q (\<lambda>n. m' (n @ x))))"
      unfolding tau_events by blast
    also have "\<dots> \<longleftrightarrow> (\<exists>m. (c, m) \<in> events_of M (event_pattern_t.Tau (Some q)) r \<and> Q m)" unfolding IH tau_events by blast
    finally show ?thesis unfolding Some p .
  qed
next
  case (Recv d y)
  have e: "(\<lambda>n. [y @ x \<mapsto> v] (n @ x)) = [y \<mapsto> v]" for v by (rule ext) simp
  have "(\<exists>t. (d, t) \<in> set (m_channels M') \<and> v \<in> denotes_type t) \<longleftrightarrow> (\<exists>t. (d, t) \<in> set (m_channels M) \<and> v \<in> denotes_type t)" for v
    by (rule Recv) simp
  note h = this
  have p: "rename_pattern x (Recv d y) = Recv d (y @ x)" by (simp add: rename_pattern_def)
  show ?case unfolding p recv_events h by (metis e)
next
  case (Send d e)
  have p: "rename_pattern x (Send d e) = Send d (rename x e)" by (simp add: rename_pattern_def)
  show ?case unfolding p simple_events rename_send[of r' x r, OF r] by simp
next
  case (Chan d l)
  have p: "rename_pattern x (Chan d l) = Chan d (rename x l)" by (simp add: rename_pattern_def)
  show ?case unfolding p simple_events rename_literal by simp
qed (simp_all add: rename_pattern_def simple_events)

(* 値の決まったフィールドをもつイベントパターン（リテラルか、送る式）が表すイベント。 *)
lemma fixed_pattern:
  assumes p: "p = Chan d e \<or> p = Send d e" and r: "\<And>n. r' (n @ x) = r n"
    and k: "p = Chan d e \<longrightarrow> denotes_value e Map.empty r = denotes_literal e"
  shows "(c, m) \<in> events_of M p r \<longleftrightarrow> c = Visible (d, Some (denotes_value e Map.empty r)) \<and> m = Map.empty"
    and "(c, m) \<in> events_of M' (rename_pattern x p) r' \<longleftrightarrow> c = Visible (d, Some (denotes_value e Map.empty r)) \<and> m = Map.empty"
    and "denotes_value (rename x e) Map.empty r' = denotes_value e Map.empty r"
proof -
  show v: "denotes_value (rename x e) Map.empty r' = denotes_value e Map.empty r" by (rule value_rename) (simp_all add: r)
  show "(c, m) \<in> events_of M p r \<longleftrightarrow> c = Visible (d, Some (denotes_value e Map.empty r)) \<and> m = Map.empty"
    using p k by (auto simp: simple_events send_value)
  show "(c, m) \<in> events_of M' (rename_pattern x p) r' \<longleftrightarrow> c = Visible (d, Some (denotes_value e Map.empty r)) \<and> m = Map.empty"
    using p k v by (auto simp: rename_pattern_def simple_events rename_literal send_value)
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
  assumes u: "unify (rename_pattern ''_1'' pa) (rename_pattern ''_2'' pb) = Some (ev, extra, \<sigma>a, \<sigma>b)"
    and ka: "\<And>d l. pa = Chan d l \<Longrightarrow> denotes_value l Map.empty r1 = denotes_literal l"
    and kb: "\<And>d l. pb = Chan d l \<Longrightarrow> denotes_value l Map.empty r2 = denotes_literal l"
    and ca: "\<And>d y v. recv_of pa = Some (d, y) \<Longrightarrow> (\<exists>t. (d, t) \<in> set (m_channels L) \<and> v \<in> denotes_type t) \<longleftrightarrow> T d v"
    and cb: "\<And>d y v. recv_of pb = Some (d, y) \<Longrightarrow> (\<exists>t. (d, t) \<in> set (m_channels R) \<and> v \<in> denotes_type t) \<longleftrightarrow> T d v"
    and cp: "\<And>d v. (\<exists>t. (d, t) \<in> set (m_channels P) \<and> v \<in> denotes_type t) \<longleftrightarrow> T d v"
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
    using u by (cases pa; cases pb) (auto simp: rename_pattern_def map_pattern_tau split: if_splits)
  thus ?thesis
  proof cases
    case ev
    with u have "ev = EvName d" "extra = []" "\<sigma>a = []" "\<sigma>b = []" by (simp_all add: rename_pattern_def)
    thus ?thesis unfolding ev by (simp add: simple_events sub_nil)
  next
    case ff
    note fa = fixed_pattern[of pa d e "?r" "''_1''" r1, OF ff(1) join_1 ka']
    note fb = fixed_pattern[of pb d f "?r" "''_2''" r2, OF ff(2) join_2 kb']
    from u ff have s: "extra = [Equal (rename ''_1'' e) (rename ''_2'' f)]" "\<sigma>a = []" "\<sigma>b = []"
      and "ev = rename_pattern ''_1'' pa \<or> ev = rename_pattern ''_2'' pb"
      by (auto simp: rename_pattern_def)
    from this(4) show ?thesis
    proof
      assume e: "ev = rename_pattern ''_1'' pa" show ?thesis unfolding s e using fa fb by (auto simp: sub_nil guard_equal)
    next
      assume e: "ev = rename_pattern ''_2'' pb" show ?thesis unfolding s e using fa fb by (auto simp: sub_nil guard_equal)
    qed
  next
    case rf
    note fb = fixed_pattern[of pb d f "?r" "''_2''" r2, OF rf(2) join_2 kb']
    from u rf have s: "ev = rename_pattern ''_2'' pb" "extra = []" "\<sigma>a = [(x @ ''_1'', rename ''_2'' f)]" "\<sigma>b = []"
      by (auto simp: rename_pattern_def)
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
    from u fr have s: "ev = rename_pattern ''_1'' pa" "extra = []" "\<sigma>a = []" "\<sigma>b = [(y @ ''_2'', rename ''_1'' e)]"
      by (auto simp: rename_pattern_def)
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
      by (simp_all add: rename_pattern_def)
    have ea: "(\<lambda>n. sub [] [x @ ''_1'' \<mapsto> v] ?r (n @ ''_1'')) = [x \<mapsto> v]" for v by (rule ext) (simp add: sub_def)
    have eb: "(\<lambda>n. sub [(y @ ''_2'', RecvVar (x @ ''_1''))] [x @ ''_1'' \<mapsto> v] ?r (n @ ''_2'')) = [y \<mapsto> v]" for v
      by (rule ext) (simp add: sub_def recv_value)
    have T: "(\<exists>t. (d, t) \<in> set (m_channels L) \<and> v \<in> denotes_type t) \<longleftrightarrow> T d v"
            "(\<exists>t. (d, t) \<in> set (m_channels R) \<and> v \<in> denotes_type t) \<longleftrightarrow> T d v" for v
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
lemma unify_rename: "unify (rename_pattern x p) (rename_pattern y q) = None \<longleftrightarrow> unify p q = None"
  by (cases p; cases q) (simp_all add: rename_pattern_def map_pattern_tau)

(* イベントパターンの名前は、それが表す可視イベントの名前である。 *)
lemma event_name: "(Visible a, m) \<in> events_of M p r \<Longrightarrow> pattern_name p = Some (fst a)"
proof (cases p)
  case (Tau o') assume "(Visible a, m) \<in> events_of M p r" thus ?thesis unfolding Tau by (cases o') (simp_all add: simple_events tau_events)
qed (auto simp: simple_events recv_events)

lemma name_event: "pattern_name p = Some n \<Longrightarrow> (c, m) \<in> events_of M p r \<Longrightarrow> \<exists>w. c = Visible (n, w)"
  by (cases p) (auto simp: simple_events recv_events)

lemma synced_event: "(c, m) \<in> events_of M (e_pattern e) r \<Longrightarrow> synced S e \<longleftrightarrow> (\<exists>a. c = Visible a \<and> a \<in> named S)"
  using event_name name_event unfolding synced_def named_def by (cases "pattern_name (e_pattern e)") fastforce+

(* 辺 i は、状態 t からイベント c により状態 t' に遷移する。 *)
definition fires :: "model \<Rightarrow> edge \<Rightarrow> state_id \<times> 'v env \<Rightarrow> (chan_name \<times> 'v option) event \<Rightarrow> state_id \<times> 'v env \<Rightarrow> bool" where
  "fires M i t c t' \<longleftrightarrow> e_src i = fst t \<and> e_dst i = fst t' \<and>
     (\<exists>m. (c, m) \<in> events_of M (e_pattern i) (snd t) \<and> guard_holds (e_guard i) m (snd t) \<and> denotes_post (e_post i) m (snd t) (snd t'))"

lemma step_fires: "ir_step M t c t' \<longleftrightarrow> t' \<in> states_of M \<and> (\<exists>i \<in> set (m_edges M). fires M i t c t')"
  unfolding ir_step_def fires_def by blast

lemma fires_synced: "fires M i t c t' \<Longrightarrow> synced S i \<longleftrightarrow> (\<exists>a. c = Visible a \<and> a \<in> named S)"
  unfolding fires_def using synced_event by blast

(* 接尾辞を付けた事後条件。 *)
lemma side_post:
  "denotes_post (side ''_1'' vs p) m (join r1 r2) (join r1' r2') = denotes_post p (\<lambda>n. m (n @ ''_1'')) r1 r1'"
  "denotes_post (side ''_2'' vs p) m (join r1 r2) (join r1' r2') = denotes_post p (\<lambda>n. m (n @ ''_2'')) r2 r2'"
  unfolding side_def post_renamevars by (rule post_rename; simp add: join_1 join_2)+

lemma suffix_guard:
  "guard_holds (rename ''_1'' g) m (join r1 r2) = guard_holds g (\<lambda>n. m (n @ ''_1'')) r1"
  "guard_holds (rename ''_2'' g) m (join r1 r2) = guard_holds g (\<lambda>n. m (n @ ''_2'')) r2"
  by (rule guard_rename; simp add: join_1 join_2)+

lemma substs_sub:
  "guard_holds (substs \<sigma> g) m r = guard_holds g (sub \<sigma> m r) r"
  "denotes_post (substs \<sigma> q) m r r' = denotes_post q (sub \<sigma> m r) r r'"
  unfolding guard_substs post_substs sub_def by simp_all

end

(* 並行合成の2つの対象と結果。対象は、内部表現の不変条件のうち、状態 ID が互いに異なることと、受信するチャネルが宣言されていることを満たす。
   リテラルと送る式の値はチャネルの型の値であり、リテラルの値は状態変数の値によらない。 *)
locale ist_parallel = ist_builtin denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post denotes_value
  for denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of denotes_post denotes_value +
  fixes S :: "chan_name list" and L R P :: model
  assumes ok: "parallel S L R = Ok P"
    and ids: "distinct (map fst (m_states L))" "distinct (map fst (m_states R))"
    and declared: "receives_declared L" "receives_declared R"
    and typed: "ir_typed L" "ir_typed R"
    and literals: "literals_constant L" "literals_constant R"
begin

lemma P_def:
  "m_states P = [(pair_id (fst a) (fst b), pair_state (snd a) (snd b)). a \<leftarrow> m_states L, b \<leftarrow> m_states R]"
  "m_channels P = merge_channels (m_channels L) (m_channels R)"
  "s_dst (m_start P) = pair_id (s_dst (m_start L)) (s_dst (m_start R))"
  "s_post (m_start P) = Conjoin [side ''_1'' (state_vars (m_states L) (s_dst (m_start L))) (s_post (m_start L)),
                                 side ''_2'' (state_vars (m_states R) (s_dst (m_start R))) (s_post (m_start R))]"
  "m_edges P = [e. a \<leftarrow> m_edges L, b \<leftarrow> m_edges R, synced S a, synced S b, e \<leftarrow> (case sync_edge (m_states L) (m_states R) a b of Some e \<Rightarrow> [e] | None \<Rightarrow> [])]
         @ [left_edge (m_states L) a r. a \<leftarrow> m_edges L, \<not> synced S a, r \<leftarrow> m_states R]
         @ [right_edge (m_states R) l b. l \<leftarrow> m_states L, b \<leftarrow> m_edges R, \<not> synced S b]"
  "m_ends P = [\<lparr>t_name = GeneralisedParallelSync (t_name a) (t_name b), t_src = pair_id (t_src a) (t_src b)\<rparr>. a \<leftarrow> m_ends L, b \<leftarrow> m_ends R]"
  and agree: "channels_agree (m_channels L) (m_channels R)"
  and unifiable: "\<And>a b. a \<in> set (m_edges L) \<Longrightarrow> b \<in> set (m_edges R) \<Longrightarrow> synced S a \<Longrightarrow> synced S b \<Longrightarrow>
        pattern_name (e_pattern a) = pattern_name (e_pattern b) \<Longrightarrow> unify (e_pattern a) (e_pattern b) \<noteq> None"
  using ok unfolding parallel_def Let_def by (auto split: if_splits)

(* v は、合成したモデルのチャネル d の型の値である。 *)
definition T :: "chan_name \<Rightarrow> 'v \<Rightarrow> bool" where
  "T d v \<longleftrightarrow> (\<exists>t. (d, t) \<in> set (m_channels P) \<and> v \<in> denotes_type t)"

lemma T_left: "d \<in> fst ` set (m_channels L) \<Longrightarrow> (\<exists>t. (d, t) \<in> set (m_channels L) \<and> v \<in> denotes_type t) \<longleftrightarrow> T d v"
  unfolding T_def P_def(2) merge_channels_def by auto

lemma T_right: "d \<in> fst ` set (m_channels R) \<Longrightarrow> (\<exists>t. (d, t) \<in> set (m_channels R) \<and> v \<in> denotes_type t) \<longleftrightarrow> T d v"
proof (cases "d \<in> fst ` set (m_channels L)")
  case True
  assume d: "d \<in> fst ` set (m_channels R)"
  from True obtain t where t: "(d, t) \<in> set (m_channels L)" by auto
  from d obtain u where u: "(d, u) \<in> set (m_channels R)" by auto
  have R: "u' = t" if "(d, u') \<in> set (m_channels R)" for u' using agree t that unfolding channels_agree_def by fast
  have L: "t' = u" if "(d, t') \<in> set (m_channels L)" for t' using agree u that unfolding channels_agree_def by fast
  have "u = t" by (rule R[OF u])
  have "(\<exists>t. (d, t) \<in> set (m_channels R) \<and> v \<in> denotes_type t) \<longleftrightarrow> v \<in> denotes_type t" using R u by blast
  moreover have "(\<exists>t. (d, t) \<in> set (m_channels L) \<and> v \<in> denotes_type t) \<longleftrightarrow> v \<in> denotes_type t" using L t \<open>u = t\<close> by blast
  ultimately show ?thesis using T_left[OF True] by simp
next
  case False
  hence "(d, t) \<in> set (m_channels P) \<longleftrightarrow> (d, t) \<in> set (m_channels R)" for t
    unfolding P_def(2) merge_channels_def by force
  thus ?thesis unfolding T_def by simp
qed

(* 状態が表すイベントのフィールドの値は、チャネルの型の値である。 *)
lemma T_typed:
  assumes ty: "ir_typed M" and M: "\<And>d v. d \<in> fst ` set (m_channels M) \<Longrightarrow> (\<exists>t. (d, t) \<in> set (m_channels M) \<and> v \<in> denotes_type t) \<longleftrightarrow> T d v"
    and i: "i \<in> set (m_edges M)" "e_src i = fst t" "t \<in> states_of M" and e: "(Visible (d, Some v), m) \<in> events_of M (e_pattern i) (snd t)"
  shows "T d v"
proof -
  have "(e_src i, snd t) \<in> states_of M" using i(2,3) by simp
  with ty i(1) e have "set_event (Visible (d, Some v)) \<subseteq> ir_model_base.Events M denotes_type" unfolding ir_typed_def by blast
  hence "\<exists>t. (d, t) \<in> set (m_channels M) \<and> v \<in> denotes_type t" unfolding ir_model_base.Events_def by auto
  moreover from this have "d \<in> fst ` set (m_channels M)" by force
  ultimately show ?thesis using M by blast
qed

lemma states_pair: "t \<in> states_of P \<longleftrightarrow> (\<exists>s. t = pair_of s \<and> fst s \<in> states_of L \<and> snd s \<in> states_of R)"
proof
  assume "t \<in> states_of P"
  then obtain a b where a: "a \<in> set (m_states L)" and b: "b \<in> set (m_states R)"
    and t: "fst t = pair_id (fst a) (fst b)"
    and d: "dom (snd t) = fst ` set (st_vars (pair_state (snd a) (snd b)))"
    and v: "\<And>x u. (x, u) \<in> set (st_vars (pair_state (snd a) (snd b))) \<Longrightarrow> \<exists>v \<in> denotes_type u. snd t x = Some v"
    unfolding ir_model_base.StateSpace_def P_def(1) by fastforce
  let ?r1 = "\<lambda>n. snd t (n @ ''_1'')" and ?r2 = "\<lambda>n. snd t (n @ ''_2'')"
  have dom: "snd t n \<noteq> None \<longleftrightarrow> (\<exists>k \<in> fst ` set (st_vars (snd a)). n = k @ ''_1'') \<or> (\<exists>k \<in> fst ` set (st_vars (snd b)). n = k @ ''_2'')" for n
  proof -
    have "snd t n \<noteq> None \<longleftrightarrow> n \<in> fst ` set (st_vars (pair_state (snd a) (snd b)))" unfolding d[symmetric] by blast
    thus ?thesis unfolding pair_state_def by force
  qed
  have j: "snd t = join ?r1 ?r2" by (rule join_split) (use dom in blast)
  have "(fst a, ?r1) \<in> states_of L"
    unfolding ir_model_base.StateSpace_def mem_Collect_eq prod.case
  proof (intro exI[of _ "snd a"] conjI ballI)
    show "(fst a, snd a) \<in> set (m_states L)" using a by simp
    show "dom ?r1 = fst ` set (st_vars (snd a))" using dom by (auto simp: dom_def)
    fix y assume y: "y \<in> set (st_vars (snd a))"
    obtain x u where xu: "y = (x, u)" by (cases y)
    have "(x @ ''_1'', u) \<in> set (st_vars (pair_state (snd a) (snd b)))" using y unfolding xu pair_state_def by force
    from v[OF this] show "case y of (x, u) \<Rightarrow> \<exists>v \<in> denotes_type u. ?r1 x = Some v" unfolding xu by simp
  qed
  moreover have "(fst b, ?r2) \<in> states_of R"
    unfolding ir_model_base.StateSpace_def mem_Collect_eq prod.case
  proof (intro exI[of _ "snd b"] conjI ballI)
    show "(fst b, snd b) \<in> set (m_states R)" using b by simp
    show "dom ?r2 = fst ` set (st_vars (snd b))" using dom by (auto simp: dom_def)
    fix y assume y: "y \<in> set (st_vars (snd b))"
    obtain x u where xu: "y = (x, u)" by (cases y)
    have "(x @ ''_2'', u) \<in> set (st_vars (pair_state (snd a) (snd b)))" using y unfolding xu pair_state_def by force
    from v[OF this] show "case y of (x, u) \<Rightarrow> \<exists>v \<in> denotes_type u. ?r2 x = Some v" unfolding xu by simp
  qed
  moreover have "t = pair_of ((fst a, ?r1), (fst b, ?r2))" using t j by (simp add: pair_of_def prod_eq_iff)
  ultimately show "\<exists>s. t = pair_of s \<and> fst s \<in> states_of L \<and> snd s \<in> states_of R" by force
next
  assume "\<exists>s. t = pair_of s \<and> fst s \<in> states_of L \<and> snd s \<in> states_of R"
  then obtain q1 r1 q2 r2 where t: "t = pair_of ((q1, r1), (q2, r2))" and "(q1, r1) \<in> states_of L" "(q2, r2) \<in> states_of R" by auto
  hence L: "(q1, r1) \<in> states_of L" and R: "(q2, r2) \<in> states_of R" by simp_all
  have X: "\<exists>st. (q, st) \<in> set (m_states M) \<and> dom f = fst ` set (st_vars st) \<and> (\<forall>x u. (x, u) \<in> set (st_vars st) \<longrightarrow> (\<exists>v \<in> denotes_type u. f x = Some v))"
    if "(q, f) \<in> states_of M" for q f and M :: model using that unfolding ir_model_base.StateSpace_def by auto
  from X[OF L] obtain a where a: "(q1, a) \<in> set (m_states L)" "dom r1 = fst ` set (st_vars a)" "\<And>x u. (x, u) \<in> set (st_vars a) \<Longrightarrow> \<exists>v \<in> denotes_type u. r1 x = Some v" by blast
  from X[OF R] obtain b where b: "(q2, b) \<in> set (m_states R)" "dom r2 = fst ` set (st_vars b)" "\<And>x u. (x, u) \<in> set (st_vars b) \<Longrightarrow> \<exists>v \<in> denotes_type u. r2 x = Some v" by blast
  have "(pair_id q1 q2, pair_state a b) \<in> set (m_states P)" unfolding P_def(1) using a(1) b(1) by force
  moreover have "dom (join r1 r2) = fst ` set (st_vars (pair_state a b))"
  proof (intro set_eqI)
    fix n
    have "join r1 r2 n \<noteq> None \<longleftrightarrow> (\<exists>k \<in> dom r1. n = k @ ''_1'') \<or> (\<exists>k \<in> dom r2. n = k @ ''_2'')"
    proof -
      consider k where "n = k @ ''_1''" | k where "n = k @ ''_2''" | "\<And>k. n \<noteq> k @ ''_1''" "\<And>k. n \<noteq> k @ ''_2''" by blast
      thus ?thesis by cases (auto simp: join_1 join_2 join_other)
    qed
    thus "n \<in> dom (join r1 r2) \<longleftrightarrow> n \<in> fst ` set (st_vars (pair_state a b))" unfolding a(2) b(2) pair_state_def by force
  qed
  moreover have "\<forall>(x, u) \<in> set (st_vars (pair_state a b)). \<exists>v \<in> denotes_type u. join r1 r2 x = Some v"
    using a(3) b(3) by (auto simp: pair_state_def join_1 join_2)
  ultimately show "t \<in> states_of P" unfolding t pair_of_def ir_model_base.StateSpace_def by auto
qed

(* 同じ状態 ID の状態は、宣言したすべての状態変数の値が等しいとき等しい。 *)
lemma same_state:
  assumes d: "distinct (map fst (m_states M))" and st: "(q, st) \<in> set (m_states M)" and s: "(q, r) \<in> states_of M" "(q, r') \<in> states_of M"
    and k: "\<And>v. v \<in> fst ` set (st_vars st) \<Longrightarrow> r' v = r v"
  shows "r' = r"
proof
  fix n
  have u: "st' = st" if "(q, st') \<in> set (m_states M)" for st' using d st that by (metis eq_key_imp_eq_value)
  have D: "dom f = fst ` set (st_vars st)" if "(q, f) \<in> states_of M" for f
  proof -
    from that obtain st' where "(q, st') \<in> set (m_states M)" "dom f = fst ` set (st_vars st')"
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

lemma left_fires:
  assumes a: "a \<in> set (m_edges L)" and q: "(q, st) \<in> set (m_states R)" and s: "snd s \<in> states_of R" "snd s' \<in> states_of R"
  shows "fires P (left_edge (m_states L) a (q, st)) (pair_of s) c (pair_of s') \<longleftrightarrow> fires L a (fst s) c (fst s') \<and> fst (snd s) = q \<and> snd s' = snd s"
proof -
  obtain q1 r1 q2 r2 where s1: "s = ((q1, r1), (q2, r2))" by (cases s) auto
  obtain q1' r1' q2' r2' where s2: "s' = ((q1', r1'), (q2', r2'))" by (cases s') auto
  have keep: "(\<forall>p \<in> set (map (\<lambda>(v, _). keep_var (v @ ''_2'')) (st_vars st)). denotes_post p m (join r1 r2) (join r1' r2')) \<longleftrightarrow> (\<forall>v \<in> fst ` set (st_vars st). r2' v = r2 v)" for m
    by (auto simp: post_keep join_2)
  have rd: "recv_of (e_pattern a) = Some (d, y) \<Longrightarrow> (\<exists>t. (d, t) \<in> set (m_channels P) \<and> v \<in> denotes_type t) \<longleftrightarrow> (\<exists>t. (d, t) \<in> set (m_channels L) \<and> v \<in> denotes_type t)" for d y v
    using declared(1) a T_left[of d v] unfolding receives_declared_def T_def by blast
  have ev: "(\<exists>m'. (c, m') \<in> events_of P (rename_pattern ''_1'' (e_pattern a)) (join r1 r2) \<and> Q (\<lambda>n. m' (n @ ''_1''))) \<longleftrightarrow> (\<exists>m. (c, m) \<in> events_of L (e_pattern a) r1 \<and> Q m)" for Q
    by (rule rename_pattern_events) (simp_all add: join_1 rd)
  have "fires P (left_edge (m_states L) a (q, st)) (pair_of s) c (pair_of s') \<longleftrightarrow>
      (e_src a = q1 \<and> q = q2) \<and> (e_dst a = q1' \<and> q = q2') \<and>
      (\<exists>m. (c, m) \<in> events_of L (e_pattern a) r1 \<and> (guard_holds (e_guard a) m r1 \<and> denotes_post (e_post a) m r1 r1')) \<and> (\<forall>v \<in> fst ` set (st_vars st). r2' v = r2 v)"
    unfolding ev[symmetric] by (auto simp: fires_def left_edge_def pair_of_def s1 s2 pair_id_inj suffix_guard side_post post_conjoin keep[simplified])
  moreover have "(q = q2 \<and> q = q2' \<and> (\<forall>v \<in> fst ` set (st_vars st). r2' v = r2 v)) \<longleftrightarrow> q2 = q \<and> (q2', r2') = (q2, r2)"
    using same_state[OF ids(2) q, of r2 r2'] s unfolding s1 s2 by auto
  ultimately show ?thesis unfolding fires_def s1 s2 by auto
qed

lemma right_fires:
  assumes b: "b \<in> set (m_edges R)" and q: "(q, st) \<in> set (m_states L)" and s: "fst s \<in> states_of L" "fst s' \<in> states_of L"
  shows "fires P (right_edge (m_states R) (q, st) b) (pair_of s) c (pair_of s') \<longleftrightarrow> fires R b (snd s) c (snd s') \<and> fst (fst s) = q \<and> fst s' = fst s"
proof -
  obtain q1 r1 q2 r2 where s1: "s = ((q1, r1), (q2, r2))" by (cases s) auto
  obtain q1' r1' q2' r2' where s2: "s' = ((q1', r1'), (q2', r2'))" by (cases s') auto
  have keep: "(\<forall>p \<in> set (map (\<lambda>(v, _). keep_var (v @ ''_1'')) (st_vars st)). denotes_post p m (join r1 r2) (join r1' r2')) \<longleftrightarrow> (\<forall>v \<in> fst ` set (st_vars st). r1' v = r1 v)" for m
    by (auto simp: post_keep join_1)
  have rd: "recv_of (e_pattern b) = Some (d, y) \<Longrightarrow> (\<exists>t. (d, t) \<in> set (m_channels P) \<and> v \<in> denotes_type t) \<longleftrightarrow> (\<exists>t. (d, t) \<in> set (m_channels R) \<and> v \<in> denotes_type t)" for d y v
    using declared(2) b T_right[of d v] unfolding receives_declared_def T_def by blast
  have ev: "(\<exists>m'. (c, m') \<in> events_of P (rename_pattern ''_2'' (e_pattern b)) (join r1 r2) \<and> Q (\<lambda>n. m' (n @ ''_2''))) \<longleftrightarrow> (\<exists>m. (c, m) \<in> events_of R (e_pattern b) r2 \<and> Q m)" for Q
    by (rule rename_pattern_events) (simp_all add: join_2 rd)
  have "fires P (right_edge (m_states R) (q, st) b) (pair_of s) c (pair_of s') \<longleftrightarrow>
      (e_src b = q2 \<and> q = q1) \<and> (e_dst b = q2' \<and> q = q1') \<and>
      (\<exists>m. (c, m) \<in> events_of R (e_pattern b) r2 \<and> (guard_holds (e_guard b) m r2 \<and> denotes_post (e_post b) m r2 r2')) \<and> (\<forall>v \<in> fst ` set (st_vars st). r1' v = r1 v)"
    unfolding ev[symmetric] by (auto simp: fires_def right_edge_def pair_of_def s1 s2 pair_id_inj suffix_guard side_post post_conjoin keep[simplified])
  moreover have "(q = q1 \<and> q = q1' \<and> (\<forall>v \<in> fst ` set (st_vars st). r1' v = r1 v)) \<longleftrightarrow> q1 = q \<and> (q1', r1') = (q1, r1)"
    using same_state[OF ids(1) q, of r1 r1'] s unfolding s1 s2 by auto
  ultimately show ?thesis unfolding fires_def s1 s2 by auto
qed

lemma sync_fires:
  assumes a: "a \<in> set (m_edges L)" and b: "b \<in> set (m_edges R)" and i: "sync_edge (m_states L) (m_states R) a b = Some i"
    and s: "fst s \<in> states_of L" "snd s \<in> states_of R"
  shows "fires P i (pair_of s) c (pair_of s') \<longleftrightarrow> fires L a (fst s) c (fst s') \<and> fires R b (snd s) c (snd s')"
proof -
  obtain q1 r1 q2 r2 where s1: "s = ((q1, r1), (q2, r2))" by (cases s) auto
  obtain q1' r1' q2' r2' where s2: "s' = ((q1', r1'), (q2', r2'))" by (cases s') auto
  let ?r = "join r1 r2" and ?r' = "join r1' r2'"
  from i obtain ev extra \<sigma>a \<sigma>b where u: "unify (rename_pattern ''_1'' (e_pattern a)) (rename_pattern ''_2'' (e_pattern b)) = Some (ev, extra, \<sigma>a, \<sigma>b)"
    unfolding sync_edge_def by (auto split: option.splits)
  have I: "e_src i = pair_id (e_src a) (e_src b)" "e_dst i = pair_id (e_dst a) (e_dst b)" "e_pattern i = ev"
    "e_guard i = Conj ([substs \<sigma>a (rename ''_1'' (e_guard a)), substs \<sigma>b (rename ''_2'' (e_guard b))] @ extra)"
    "e_post i = Conjoin [substs \<sigma>a (side ''_1'' (state_vars (m_states L) (e_dst a)) (e_post a)),
                         substs \<sigma>b (side ''_2'' (state_vars (m_states R) (e_dst b)) (e_post b))]"
    using i unfolding sync_edge_def u conj_def by auto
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
      show "(\<exists>t. (d, t) \<in> set (m_channels L) \<and> v \<in> denotes_type t) \<longleftrightarrow> T d v" if "recv_of (e_pattern a) = Some (d, y)" for d y v
        using declared(1) a that T_left[of d v] unfolding receives_declared_def by blast
      show "(\<exists>t. (d, t) \<in> set (m_channels R) \<and> v \<in> denotes_type t) \<longleftrightarrow> T d v" if "recv_of (e_pattern b) = Some (d, y)" for d y v
        using declared(2) b that T_right[of d v] unfolding receives_declared_def by blast
      show "(\<exists>t. (d, t) \<in> set (m_channels P) \<and> v \<in> denotes_type t) \<longleftrightarrow> T d v" for d v unfolding T_def ..
      show "T d v" if "(Visible (d, Some v), m) \<in> events_of L (e_pattern a) r1" for d v m
        by (rule T_typed[OF typed(1) T_left a, of "fst s"]) (use src s that s1 in simp_all)
      show "T d v" if "(Visible (d, Some v), m) \<in> events_of R (e_pattern b) r2" for d v m
        by (rule T_typed[OF typed(2) T_right b, of "snd s"]) (use src s that s1 in simp_all)
    qed
    have "fires P i (pair_of s) c (pair_of s') \<longleftrightarrow> (e_dst a = q1' \<and> e_dst b = q2') \<and>
        (\<exists>m. (c, m) \<in> events_of P ev ?r \<and> (\<forall>g \<in> set extra. guard_holds g m ?r) \<and>
              ?A (\<lambda>n. sub \<sigma>a m ?r (n @ ''_1'')) \<and> ?B (\<lambda>n. sub \<sigma>b m ?r (n @ ''_2'')))"
      unfolding fires_def I s1 s2 pair_of_def using src
      by (auto simp: pair_id_inj guard_conj post_conjoin substs_sub suffix_guard side_post)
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
  "i \<in> set (m_edges P) \<longleftrightarrow>
     (\<exists>a \<in> set (m_edges L). \<exists>b \<in> set (m_edges R). synced S a \<and> synced S b \<and> sync_edge (m_states L) (m_states R) a b = Some i)
   \<or> (\<exists>a \<in> set (m_edges L). \<exists>r \<in> set (m_states R). \<not> synced S a \<and> i = left_edge (m_states L) a r)
   \<or> (\<exists>b \<in> set (m_edges R). \<exists>l \<in> set (m_states L). \<not> synced S b \<and> i = right_edge (m_states R) l b)"
  unfolding P_def(5) set_append Un_iff mem_synced mem_left mem_right by blast

(* 積の状態の遷移は、並行合成の遷移である。 *)
lemma par_step:
  assumes s: "fst s \<in> states_of L" "snd s \<in> states_of R" and s': "fst s' \<in> states_of L" "snd s' \<in> states_of R"
  shows "ir_step P (pair_of s) c (pair_of s') \<longleftrightarrow> lts_par (named S) (ir_step L) (ir_step R) s c s'"
proof -
  have P: "pair_of s' \<in> states_of P" unfolding states_pair using s' by blast
  have in_R: "\<exists>st. (fst (snd s), st) \<in> set (m_states R)" using s(2) unfolding ir_model_base.StateSpace_def by auto
  have in_L: "\<exists>st. (fst (fst s), st) \<in> set (m_states L)" using s(1) unfolding ir_model_base.StateSpace_def by auto
  show ?thesis
  proof
    assume "ir_step P (pair_of s) c (pair_of s')"
    then obtain i where i: "i \<in> set (m_edges P)" and f: "fires P i (pair_of s) c (pair_of s')" unfolding step_fires by blast
    from i[unfolded edges_P] show "lts_par (named S) (ir_step L) (ir_step R) s c s'"
    proof (elim disjE bexE conjE)
      fix a b assume a: "a \<in> set (m_edges L)" "b \<in> set (m_edges R)" "synced S a" and e: "sync_edge (m_states L) (m_states R) a b = Some i"
      from f have g: "fires L a (fst s) c (fst s')" "fires R b (snd s) c (snd s')" unfolding sync_fires[OF a(1,2) e s] by simp_all
      from fires_synced[OF g(1), of S] a(3) obtain x where "c = Visible x" "x \<in> named S" by blast
      moreover have "ir_step L (fst s) c (fst s')" "ir_step R (snd s) c (snd s')" unfolding step_fires using g a s' by blast+
      ultimately show ?thesis unfolding lts_par_def by blast
    next
      fix a r assume a: "a \<in> set (m_edges L)" "r \<in> set (m_states R)" "\<not> synced S a" and i: "i = left_edge (m_states L) a r"
      from f have g: "fires L a (fst s) c (fst s')" "snd s' = snd s"
        unfolding i using left_fires[of a "fst r" "snd r" s s' c] a s s' by simp_all
      from fires_synced[OF g(1), of S] a(3) have "\<forall>x. c = Visible x \<longrightarrow> x \<notin> named S" by blast
      moreover have "ir_step L (fst s) c (fst s')" unfolding step_fires using g a s' by blast
      ultimately show ?thesis unfolding lts_par_def using g(2) by blast
    next
      fix b l assume b: "b \<in> set (m_edges R)" "l \<in> set (m_states L)" "\<not> synced S b" and i: "i = right_edge (m_states R) l b"
      from f have g: "fires R b (snd s) c (snd s')" "fst s' = fst s"
        unfolding i using right_fires[of b "fst l" "snd l" s s' c] b s s' by simp_all
      from fires_synced[OF g(1), of S] b(3) have "\<forall>x. c = Visible x \<longrightarrow> x \<notin> named S" by blast
      moreover have "ir_step R (snd s) c (snd s')" unfolding step_fires using g b s' by blast
      ultimately show ?thesis unfolding lts_par_def using g(2) by blast
    qed
  next
    assume "lts_par (named S) (ir_step L) (ir_step R) s c s'"
    then consider (sync) x where "c = Visible x" "x \<in> named S" "ir_step L (fst s) c (fst s')" "ir_step R (snd s) c (snd s')"
      | (left) "\<forall>x. c = Visible x \<longrightarrow> x \<notin> named S" "ir_step L (fst s) c (fst s')" "snd s' = snd s"
      | (right) "\<forall>x. c = Visible x \<longrightarrow> x \<notin> named S" "ir_step R (snd s) c (snd s')" "fst s' = fst s"
      unfolding lts_par_def by blast
    then obtain i where "i \<in> set (m_edges P)" "fires P i (pair_of s) c (pair_of s')"
    proof cases
      case sync
      from sync(3,4) obtain a b where a: "a \<in> set (m_edges L)" "b \<in> set (m_edges R)" and f: "fires L a (fst s) c (fst s')" "fires R b (snd s) c (snd s')"
        unfolding step_fires by blast
      have sy: "synced S a" "synced S b" using fires_synced[OF f(1), of S] fires_synced[OF f(2), of S] sync(1,2) by blast+
      have "pattern_name (e_pattern a) = pattern_name (e_pattern b)" using f event_name unfolding fires_def sync(1) by metis
      from unifiable[OF a sy this] have "unify (rename_pattern ''_1'' (e_pattern a)) (rename_pattern ''_2'' (e_pattern b)) \<noteq> None" unfolding unify_rename .
      then obtain i where i: "sync_edge (m_states L) (m_states R) a b = Some i" unfolding sync_edge_def by (auto split: option.splits)
      have "i \<in> set (m_edges P)" unfolding edges_P using a sy i by blast
      moreover have "fires P i (pair_of s) c (pair_of s')" unfolding sync_fires[OF a i s] using f by blast
      ultimately show ?thesis by (rule that)
    next
      case left
      from left(2) obtain a where a: "a \<in> set (m_edges L)" and f: "fires L a (fst s) c (fst s')" unfolding step_fires by blast
      from in_R obtain st where st: "(fst (snd s), st) \<in> set (m_states R)" by blast
      have "\<not> synced S a" using fires_synced[OF f, of S] left(1) by blast
      hence "left_edge (m_states L) a (fst (snd s), st) \<in> set (m_edges P)" unfolding edges_P using a st by blast
      moreover have "fires P (left_edge (m_states L) a (fst (snd s), st)) (pair_of s) c (pair_of s')"
        unfolding left_fires[OF a st s(2) s'(2)] using f left(3) by simp
      ultimately show ?thesis by (rule that)
    next
      case right
      from right(2) obtain b where b: "b \<in> set (m_edges R)" and f: "fires R b (snd s) c (snd s')" unfolding step_fires by blast
      from in_L obtain st where st: "(fst (fst s), st) \<in> set (m_states L)" by blast
      have "\<not> synced S b" using fires_synced[OF f, of S] right(1) by blast
      hence "right_edge (m_states R) (fst (fst s), st) b \<in> set (m_edges P)" unfolding edges_P using b st by blast
      moreover have "fires P (right_edge (m_states R) (fst (fst s), st) b) (pair_of s) c (pair_of s')"
        unfolding right_fires[OF b st s(1) s'(1)] using f right(3) by simp
      ultimately show ?thesis by (rule that)
    qed
    thus "ir_step P (pair_of s) c (pair_of s')" unfolding step_fires using P by blast
  qed
qed

lemma par_init: "ir_init P (pair_of s) \<and> fst s \<in> states_of L \<and> snd s \<in> states_of R \<longleftrightarrow> lts_both (ir_init L) (ir_init R) s"
proof -
  obtain q1 r1 q2 r2 where s1: "s = ((q1, r1), (q2, r2))" by (cases s) auto
  have e: "denotes_post (side ''_1'' vs p) Map.empty Map.empty (join r1 r2) = denotes_post p Map.empty Map.empty r1"
          "denotes_post (side ''_2'' vs p) Map.empty Map.empty (join r1 r2) = denotes_post p Map.empty Map.empty r2" for vs p
    unfolding side_def post_renamevars by (rule post_rename; simp add: join_1 join_2)+
  have "pair_of s \<in> states_of P" if "fst s \<in> states_of L" "snd s \<in> states_of R" using that states_pair by blast
  thus ?thesis unfolding ir_init_def lts_both_def P_def(3,4) by (auto simp: s1 pair_of_def pair_id_inj post_conjoin e)
qed

lemma par_term: "ir_term P (pair_of s) \<longleftrightarrow> lts_both (ir_term L) (ir_term R) s"
  unfolding ir_term_def lts_both_def P_def(6) pair_of_def by (auto simp: pair_id_inj)

(* 並行合成した内部表現の遷移系は、2つの遷移系の並行合成と、強双模倣である。 *)
theorem parallel_correct:
  "lts_bisimilar (ir_init P) (ir_step P) (ir_term P)
     (lts_both (ir_init L) (ir_init R)) (lts_par (named S) (ir_step L) (ir_step R)) (lts_both (ir_term L) (ir_term R))"
proof -
  let ?in = "\<lambda>s. fst s \<in> states_of L \<and> snd s \<in> states_of R"
  let ?R = "\<lambda>t s. t = pair_of s \<and> ?in s"
  have "lts_bisim ?R (ir_step P) (ir_term P) (lts_par (named S) (ir_step L) (ir_step R)) (lts_both (ir_term L) (ir_term R))"
  proof (rule bisimI)
    fix t s c t' assume r: "?R t s" and st: "ir_step P t c t'"
    from st obtain s' where s': "t' = pair_of s'" "?in s'" unfolding step_fires states_pair by blast
    have "lts_par (named S) (ir_step L) (ir_step R) s c s'" using par_step[of s s' c] r s' st by blast
    with s' show "\<exists>s'. lts_par (named S) (ir_step L) (ir_step R) s c s' \<and> ?R t' s'" by blast
  next
    fix t s c s' assume r: "?R t s" and st: "lts_par (named S) (ir_step L) (ir_step R) s c s'"
    have s': "?in s'" using st r unfolding lts_par_def step_fires by auto
    have "ir_step P t c (pair_of s')" using par_step[of s s' c] r s' st by blast
    with s' show "\<exists>t'. ir_step P t c t' \<and> ?R t' s'" by blast
  next
    fix t s assume "?R t s" thus "ir_term P t = lts_both (ir_term L) (ir_term R) s" using par_term by blast
  qed
  moreover have "\<exists>s. lts_both (ir_init L) (ir_init R) s \<and> ?R t s" if t: "ir_init P t" for t
  proof -
    from t obtain s where "t = pair_of s" "?in s" unfolding ir_init_def states_pair by blast
    thus ?thesis using par_init[of s] t by blast
  qed
  moreover have "\<exists>t. ir_init P t \<and> ?R t s" if "lts_both (ir_init L) (ir_init R) s" for s using par_init[of s] that by blast
  ultimately show ?thesis unfolding lts_bisimilar_def by (intro exI[of _ ?R] conjI allI impI) blast+
qed

end

end
