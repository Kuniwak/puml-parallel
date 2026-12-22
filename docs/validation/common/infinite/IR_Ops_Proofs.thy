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

end
