(* 内部表現の promote_all（IR_Ops_Spec）の正しさ（CSP_Proofs の証明の方針の層2）：
   promote_all が作る図の遷移は、もとの図の遷移か、辞書の1つのキーのインスタンスが起こす局所の図の遷移である（promote_all_step）。
   後者は、局所の図の遷移系に Promotion_Proofs の演算子を施したものの遷移であり（promote_all_sound）、
   逆に、その演算子の遷移のうち、キーが型の値で、constrain が許すものは、どれも大局の図で起こせる（promote_all_complete）。

   対象は、1つの辞書を1つの親の状態で動かし、sync をもたず、局所の図が promote をもたない Promotion である。
   sync をもつ図と、いくつもの親の状態で動かす辞書は IR_Promotion_Sync_Proofs が、入れ子の promote_all は IR_Promotion_Nested_Proofs が扱う。
   仮定を満たす図の例は、IR_Promotion_Examples が与える。 *)
theory IR_Promotion_Proofs imports IR_Ops_Proofs Promotion_Proofs begin

lemma map_ident_comp:
  "map_ident f (map_ident g e) = map_ident (\<lambda>i. map_ident f (g i)) e"
  "map_ident_part f (map_ident_part g p) = map_ident_part (\<lambda>i. map_ident f (g i)) p"
  by (induction e and p) simp_all

(* promote と sync をもたない局所の図は、平らである。 *)
lemma promote_all_local_flat: "l_promotes L = [] \<Longrightarrow> l_syncs L = [] \<Longrightarrow> promote_all_local L = Ok L"
  by (cases L) (simp add: promote_def sync_error_def common_channels_have_same_type_def merge_channels_def Let_def list_ex_iff)

section \<open>持ち上げたイベント\<close>

(* 局所の図の辺のイベントパターン：✓ でなく、元のイベントパターンは名前をもつ。 *)
definition proper :: "event_pattern \<Rightarrow> bool" where
  "proper ev \<longleftrightarrow> ev \<noteq> event_pattern_t.Tick \<and> (\<forall>q. ev = event_pattern_t.Tau (Some q) \<longrightarrow> pattern_name q \<noteq> None)"

(* イベントパターンが、フィールドの値 vo（フィールドがないとき None）のときに表すイベント。 *)
fun shape :: "event_pattern \<Rightarrow> 'v option \<Rightarrow> (chan_name \<times> 'v option) event" where
  "shape (event_pattern_t.Tau None) vo = event.Tau None"
| "shape (event_pattern_t.Tau (Some q)) vo = event.Tau (Some (the (pattern_name q), vo))"
| "shape q vo = Visible (the (pattern_name q), vo)"

(* sync は局所のイベントパターンを名前で選ぶ。w は、sync が選ばない名前の条件である。
   apart はイベントパターンが、apart_event はイベントが、sync に選ばれないことを表す。tau に名前はないので、sync は tau を選ばない。 *)
definition apart :: "(chan_name \<Rightarrow> bool) \<Rightarrow> event_pattern \<Rightarrow> bool" where
  "apart w ev \<longleftrightarrow> (case pattern_name ev of Some c \<Rightarrow> w c | None \<Rightarrow> True)"

fun apart_event :: "(chan_name \<Rightarrow> bool) \<Rightarrow> (chan_name \<times> 'v option) event \<Rightarrow> bool" where
  "apart_event w (Visible (c, vo)) \<longleftrightarrow> w c"
| "apart_event w (event.Tau x) \<longleftrightarrow> True"
| "apart_event w event.Tick \<longleftrightarrow> True"

lemma apart_all: "apart (\<lambda>_. True) ev" "apart_event (\<lambda>_. True) a"
  by (simp_all add: apart_def split: option.split) (cases "(\<lambda>_ :: chan_name. True, a)" rule: apart_event.cases; simp)

(* イベントパターンのフィールドの値が vo のときの、受信変数の値。 *)
definition received :: "event_pattern \<Rightarrow> 'v option \<Rightarrow> 'v env" where
  "received ev vo = (case inner_pattern ev of Recv c x \<Rightarrow> [x \<mapsto> the vo] | _ \<Rightarrow> Map.empty)"

(* 局所の図の状態とチャネルをもつ内部表現。局所の図の状態空間とイベントを定める。 *)
definition diagram :: "local_ir \<Rightarrow> ir" where
  "diagram L = \<lparr>ir_states = l_states L, ir_channels = l_channels L, ir_start = \<lparr>s_name = Written [] [] [] [], s_dst = [], s_post = Conjoin []\<rparr>,
                ir_edges = l_edges L, ir_ends = [], ir_promotes = [], ir_syncs = []\<rparr>"

(* 型が食い違わない宣言を合わせると、合わせた宣言は、加えたチャネルにその型だけを与える。 *)
lemma merged_channel:
  assumes "common_channels_have_same_type A CH" "\<forall>(c, t) \<in> set CH. \<forall>(c', t') \<in> set CH. c = c' \<longrightarrow> t = t'" and m: "(n, T) \<in> set CH"
  shows "(n, t) \<in> set (merge_channels A CH) \<longleftrightarrow> t = T"
proof -
  have a: "t = T" if "(n, t) \<in> set A" for t using assms(1) that m unfolding common_channels_have_same_type_def by fast
  have b: "t = T" if "(n, t) \<in> set CH" for t using assms(2) that m by fast
  show ?thesis
  proof
    assume "(n, t) \<in> set (merge_channels A CH)" thus "t = T" using a b unfolding merge_channels_def by auto
  next
    assume t: "t = T"
    show "(n, t) \<in> set (merge_channels A CH)"
    proof (cases "n \<in> fst ` set A")
      case True
      then obtain t' where "(n, t') \<in> set A" by auto
      with a t show ?thesis unfolding merge_channels_def by auto
    next
      case False with m t show ?thesis unfolding merge_channels_def by auto
    qed
  qed
qed

context ist_builtin begin

(* もとの図のチャネルにほかのチャネルを加えても、もとの図の辺のイベントパターンが表すイベントは変わらない。 *)
lemma hand_events:
  assumes d: "receives_declared M" and i: "i \<in> set (ir_edges M)" and N: "ir_channels N = merge_channels (ir_channels M) CH"
  shows "events_of N (e_pattern i) r = events_of M (e_pattern i) r"
proof -
  have t: "(c, t) \<in> set (ir_channels N) \<longleftrightarrow> (c, t) \<in> set (ir_channels M)" if "c \<in> fst ` set (ir_channels M)" for c t
    using that unfolding N merge_channels_def by auto
  have "events_of N ev r = events_of M ev r" if "\<And>c x. recv_of ev = Some (c, x) \<Longrightarrow> c \<in> fst ` set (ir_channels M)" for ev
    using that
  proof (induction ev)
    case (Tau o') thus ?case by (cases o') (simp_all add: ir_model_base.denotes_event_pattern.simps)
  next
    case (Recv c x)
    have "c \<in> fst ` set (ir_channels M)" by (rule Recv) simp
    thus ?case by (simp add: ir_model_base.denotes_event_pattern.simps t)
  qed (simp_all add: ir_model_base.denotes_event_pattern.simps)
  thus ?thesis using d i unfolding receives_declared_def by blast
qed


(* 値 v は、チャネル c の型の値である。cs はチャネルの宣言である。 *)
definition carries :: "(chan_name \<times> ty) list \<Rightarrow> chan_name \<Rightarrow> 'v \<Rightarrow> bool" where
  "carries cs c v \<longleftrightarrow> (\<exists>t. (c, t) \<in> set cs \<and> v \<in> denotes_type t)"

(* vo は、イベントパターンのフィールドの型の値である。フィールドがないとき None である。 *)
definition fits :: "(chan_name \<times> ty) list \<Rightarrow> event_pattern \<Rightarrow> 'v option \<Rightarrow> bool" where
  "fits cs ev vo \<longleftrightarrow> (if pattern_field (inner_pattern ev) = None then vo = None
                       else \<exists>v. vo = Some v \<and> carries cs (the (pattern_name (inner_pattern ev))) v)"

(* vo は、リテラルか送る式の値である。r は事前の状態変数の値である。 *)
definition sent :: "event_pattern \<Rightarrow> 'v env \<Rightarrow> 'v option \<Rightarrow> bool" where
  "sent ev r vo \<longleftrightarrow> (case inner_pattern ev of Chan c l \<Rightarrow> vo = Some (denotes_literal l) | Send c e \<Rightarrow> vo = Some (denotes_send e r) | _ \<Rightarrow> True)"

lemma pattern_events:
  assumes p: "proper ev" and ty: "\<And>vo. sent ev r vo \<Longrightarrow> pattern_field (inner_pattern ev) \<noteq> None \<Longrightarrow> recv_vars_of ev = [] \<Longrightarrow> fits (ir_channels M) ev vo"
  shows "(a, m) \<in> events_of M ev r \<longleftrightarrow> (\<exists>vo. fits (ir_channels M) ev vo \<and> sent ev r vo \<and> a = shape ev vo \<and> m = received ev vo)"
proof -
  have core: "(Visible b, m) \<in> events_of M q r \<longleftrightarrow> (\<exists>vo. fits (ir_channels M) q vo \<and> sent q r vo \<and> b = (the (pattern_name q), vo) \<and> m = received q vo)"
    if n: "pattern_name q \<noteq> None" and ty: "\<And>vo. sent q r vo \<Longrightarrow> pattern_field (inner_pattern q) \<noteq> None \<Longrightarrow> recv_vars_of q = [] \<Longrightarrow> fits (ir_channels M) q vo" for q b
  proof (cases q)
    case (Chan c l)
    have "fits (ir_channels M) q (Some (denotes_literal l))" by (rule ty) (simp_all add: Chan sent_def)
    thus ?thesis unfolding Chan by (auto simp: simple_events sent_def received_def)
  next
    case (Send c e)
    have "fits (ir_channels M) q (Some (denotes_send e r))" by (rule ty) (simp_all add: Send sent_def)
    thus ?thesis unfolding Send by (auto simp: simple_events sent_def received_def)
  next
    case (Recv c x)
    show ?thesis unfolding Recv by (auto simp: recv_events fits_def carries_def sent_def received_def)
  qed (use n in \<open>auto simp: simple_events fits_def sent_def received_def\<close>)
  show ?thesis
  proof (cases ev)
    case (Tau o')
    show ?thesis
    proof (cases o')
      case None show ?thesis unfolding Tau None by (auto simp: simple_events fits_def sent_def received_def)
    next
      case (Some q)
      have s: "fits cs ev = fits cs q" "sent ev = sent q" "received ev = received q" for cs
        unfolding Tau Some by (intro ext; simp add: fits_def sent_def received_def)+
      have n: "pattern_name q \<noteq> None" using p unfolding Tau Some proper_def by blast
      have i: "inner_pattern ev = inner_pattern q" "recv_vars_of ev = recv_vars_of q" unfolding Tau Some by simp_all
      have ty': "fits (ir_channels M) q vo" if "sent q r vo" "pattern_field (inner_pattern q) \<noteq> None" "recv_vars_of q = []" for vo
        using ty[of vo] that by (simp add: s i)
      have e: "shape ev vo = event.Tau (Some (the (pattern_name q), vo))" for vo unfolding Tau Some by simp
      have "(a, m) \<in> events_of M ev r \<longleftrightarrow> (\<exists>b. a = event.Tau (Some b) \<and> (Visible b, m) \<in> events_of M q r)" unfolding Tau Some by (rule tau_events)
      also have "\<dots> \<longleftrightarrow> (\<exists>vo. fits (ir_channels M) q vo \<and> sent q r vo \<and> a = event.Tau (Some (the (pattern_name q), vo)) \<and> m = received q vo)"
      proof -
        have c: "(Visible b, m) \<in> events_of M q r \<longleftrightarrow> (\<exists>vo. fits (ir_channels M) q vo \<and> sent q r vo \<and> b = (the (pattern_name q), vo) \<and> m = received q vo)" for b
          by (rule core[OF n ty'])
        show ?thesis unfolding c by blast
      qed
      finally show ?thesis unfolding s e .
    qed
  next
    case Tick thus ?thesis using p by (simp add: proper_def)
  next
    case (EvName c)
    show ?thesis unfolding EvName by (auto simp: simple_events fits_def sent_def received_def)
  next
    case (Chan c l)
    have n: "pattern_name ev \<noteq> None" by (simp add: Chan)
    show ?thesis using core[OF n ty] unfolding Chan by (cases a) (auto simp: simple_events)
  next
    case (Recv c x)
    have n: "pattern_name ev \<noteq> None" by (simp add: Recv)
    show ?thesis using core[OF n ty] unfolding Recv by (cases a) (auto simp: recv_events)
  next
    case (Send c e)
    have n: "pattern_name ev \<noteq> None" by (simp add: Send)
    show ?thesis using core[OF n ty] unfolding Send by (cases a) (auto simp: simple_events)
  qed
qed

(* 大局の値：キー k と、局所のフィールドの値の組。局所のフィールドがないとき、キーである。 *)
definition global_value :: "'v \<Rightarrow> 'v option \<Rightarrow> 'v" where
  "global_value k vo = (case vo of None \<Rightarrow> k | Some v \<Rightarrow> pair k v)"

(* キー k の局所のイベントを、辞書 d の大局のイベントにする。元のイベントをもたない内部イベントは、辞書の名前とキーを元のイベントにもつ。 *)
fun lift_event :: "dict_name \<Rightarrow> 'v \<Rightarrow> (chan_name \<times> 'v option) event \<Rightarrow> (chan_name \<times> 'v option) event" where
  "lift_event d k (Visible (c, vo)) = Visible (c, Some (global_value k vo))"
| "lift_event d k (event.Tau (Some (c, vo))) = event.Tau (Some (c, Some (global_value k vo)))"
| "lift_event d k (event.Tau None) = event.Tau (Some (d, Some k))"
| "lift_event d k event.Tick = event.Tick"

(* 持ち上げたイベントパターンのチャネル。 *)
definition lift_name :: "dict_name \<Rightarrow> event_pattern \<Rightarrow> chan_name" where
  "lift_name d ev = (case pattern_name (inner_pattern ev) of Some c \<Rightarrow> c | None \<Rightarrow> d)"

(* 持ち上げたイベントパターンが表すイベントは、キーと局所のイベントの組のすべてである。
   K はキーの全体、cs は局所の図のチャネルの宣言である。 *)
lemma lifted_events:
  assumes p: "proper ev" and ch: "\<And>w. carries (ir_channels N) (lift_name d ev) w \<longleftrightarrow> (\<exists>k \<in> K. \<exists>vo. fits cs ev vo \<and> w = global_value k vo)"
  shows "(c, m) \<in> events_of N (lift_pattern d x ev) r \<longleftrightarrow>
         (\<exists>k \<in> K. \<exists>vo. fits cs ev vo \<and> c = lift_event d k (shape ev vo) \<and> m = [x \<mapsto> global_value k vo])"
proof -
  have R: "(c, m) \<in> events_of N (Recv (lift_name d ev) x) r \<longleftrightarrow>
      (\<exists>k \<in> K. \<exists>vo. fits cs ev vo \<and> c = Visible (lift_name d ev, Some (global_value k vo)) \<and> m = [x \<mapsto> global_value k vo])" for c
    unfolding recv_events ch[unfolded carries_def] by blast
  show ?thesis
  proof (cases ev)
    case (Tau o')
    show ?thesis
    proof (cases o')
      case None
      have f: "fits cs ev vo \<longleftrightarrow> vo = None" for vo unfolding Tau None by (simp add: fits_def)
      have l: "lift_name d ev = d" unfolding Tau None by (simp add: lift_name_def)
      show ?thesis using R[unfolded f l] unfolding Tau None by (auto simp: tau_events global_value_def fits_def)
    next
      case (Some q)
      have n: "pattern_name q \<noteq> None" using p unfolding Tau Some proper_def by blast
      hence q: "inner_pattern q = q" "lift_pattern d x q = Recv (the (pattern_name q)) x" by (cases q; simp)+
      have l: "lift_name d ev = the (pattern_name q)" using n unfolding Tau Some by (auto simp: lift_name_def q)
      have e: "lift_pattern d x ev = event_pattern_t.Tau (Some (Recv (the (pattern_name q)) x))"
        "shape ev vo = event.Tau (Some (the (pattern_name q), vo))" for vo unfolding Tau Some by (simp_all add: q)
      show ?thesis unfolding e tau_events R[unfolded l] by auto
    qed
  next
    case Tick thus ?thesis using p by (simp add: proper_def)
  qed (use R in \<open>simp_all add: lift_name_def\<close>)
qed

section \<open>持ち上げた式の値\<close>

(* 大局の値から読んだキーは k である。 *)
lemma lift_key_value:
  assumes "fits cs ev vo"
  shows "denotes (lift_key (RecvVar x) ev) [x \<mapsto> global_value k vo] r s = k"
proof (cases "pattern_field (inner_pattern ev) = None")
  case True thus ?thesis using assms by (simp add: lift_key_def fits_def global_value_def recv_var)
next
  case False
  then obtain v where v: "vo = Some v" using assms by (auto simp: fits_def)
  have "denotes (RecvVar x) [x \<mapsto> global_value k vo] r s = pair k v" by (simp add: recv_var v global_value_def)
  from fst[OF this] show ?thesis unfolding lift_key_def if_not_P[OF False] .
qed

(* 大局の値から読んだ局所の値は v である。 *)
lemma lift_field_value: "denotes (Snd (RecvVar x)) [x \<mapsto> global_value k (Some v)] r s = v"
  by (rule snd[of _ _ _ _ k]) (simp add: recv_var global_value_def)

lemma inner_no_tau: "inner_pattern ev \<noteq> event_pattern_t.Tau (Some q)" by (induction ev rule: inner_pattern.induct) simp_all

lemma lift_field_inner: "lift_field loc w ev = lift_field loc w (inner_pattern ev)"
  by (induction ev rule: inner_pattern.induct) simp_all

(* 受信変数の値が m であるとき、式 \<kappa> の値はキー k であり、置き換え \<sigma> は、局所の図のイベントパターン ev の受信変数を、値が局所の値 vo の式に置き換える。
   局所の図の式は、置き換えた後に、辞書 d のインスタンスの式にする。 *)
definition reads :: "dict_name \<Rightarrow> ist \<Rightarrow> (string \<times> ist) list \<Rightarrow> event_pattern \<Rightarrow> 'v env \<Rightarrow> 'v \<Rightarrow> 'v option \<Rightarrow> bool" where
  "reads d \<kappa> \<sigma> ev m k vo \<longleftrightarrow> (\<forall>r s. denotes \<kappa> m r s = k) \<and> (\<forall>y \<in> set (recv_vars_of ev). \<exists>t. map_of \<sigma> y = Some t \<and> (\<forall>r s. denotes (localize d \<kappa> t) m r s = the vo))"

lemma reads_key: "reads d \<kappa> \<sigma> ev m k vo \<Longrightarrow> denotes \<kappa> m r s = k" unfolding reads_def by blast

(* sync のない辺は、キーと局所の値を、受信変数 x の大局の値から読む。 *)
lemma plain_reads:
  assumes f: "fits cs ev vo"
  shows "reads d (lift_key (RecvVar x) ev) (fst (lift_field loc (RecvVar x) ev)) ev [x \<mapsto> global_value k vo] k vo"
proof -
  have "\<exists>t. map_of (fst (lift_field loc (RecvVar x) ev)) y = Some t \<and> (\<forall>r s. denotes (localize d (lift_key (RecvVar x) ev) t) [x \<mapsto> global_value k vo] r s = the vo)"
    if y: "y \<in> set (recv_vars_of ev)" for y
  proof -
    have rv: "recv_vars_of ev = recv_vars_of (inner_pattern ev)" by (induction ev rule: inner_pattern.induct) simp_all
    from y obtain c' where i: "inner_pattern ev = Recv c' y" unfolding rv using inner_no_tau[of ev]
      by (cases "inner_pattern ev" rule: recv_vars_of.cases) auto
    then obtain v where v: "vo = Some v" using f by (auto simp: fits_def)
    have "fst (lift_field loc (RecvVar x) ev) = [(y, Snd (RecvVar x))]" unfolding lift_field_inner[of loc _ ev] i by simp
    thus ?thesis by (simp add: v lift_field_value localize_def)
  qed
  thus ?thesis unfolding reads_def using lift_key_value[OF f] by blast
qed

(* 辞書 D のキー k のインスタンスのメンバーが、名前の集合 A の上で r と等しい値をもつ。 *)
definition holds_inst :: "'v \<Rightarrow> 'v \<Rightarrow> 'v env \<Rightarrow> string set \<Rightarrow> bool" where
  "holds_inst D k r A \<longleftrightarrow> (\<forall>n \<in> A. \<exists>q u. lookup D k = Some (pair q u) \<and> member_value u n = the (r n))"

lemma member_denotes:
  assumes "lookup (denotes e m r s) (denotes \<kappa> m r s) = Some (pair q u)"
  shows "denotes (Member (Snd (Subscript e \<kappa>)) n) m r s = member_value u n"
  unfolding member snd[OF subscript[OF assms]] ..

(* インスタンスの式の値は、インスタンスの状態変数の値と、局所の受信変数の値のもとでの、局所の図の式の値である。 *)
lemma instance_value:
  assumes R: "reads d \<kappa> \<sigma> ev m k vo" and s: "scoped (recv_vars_of ev) vs ws e"
    and pre: "holds_inst (the (r d)) k \<rho> (set vs)" and post: "holds_inst (the (r' d)) k \<rho>' (set ws)"
  shows "denotes (localize d \<kappa> (subst_recv_vars \<sigma> e)) m r r' = denotes e (received ev vo) \<rho> \<rho>'"
  unfolding localize_def subst_recv_vars_def map_ident_comp
proof (rule replace, goal_cases)
  case (1 n c)
  hence n: "n \<in> set (recv_vars_of ev)" using s unfolding scoped_def by blast
  then obtain t where t: "map_of \<sigma> n = Some t" "\<And>r s. denotes (localize d \<kappa> t) m r s = the vo" using R unfolding reads_def by blast
  have rv: "recv_vars_of ev = recv_vars_of (inner_pattern ev)" by (induction ev rule: inner_pattern.induct) simp_all
  from n obtain c' where i: "inner_pattern ev = Recv c' n" unfolding rv using inner_no_tau[of ev]
    by (cases "inner_pattern ev" rule: recv_vars_of.cases) auto
  thus ?case by (simp add: i received_def t[unfolded localize_def])
next
  case (2 n c)
  hence "n \<in> set vs" using s unfolding scoped_def by blast
  with pre obtain q u where u: "lookup (the (r d)) k = Some (pair q u)" "member_value u n = the (\<rho> n)" unfolding holds_inst_def by blast
  have "denotes (Member (Snd (Subscript (PreVar d) \<kappa>)) n) m r r' = member_value u n" by (rule member_denotes) (simp add: pre_var reads_key[OF R] u(1))
  thus ?case by (simp add: u(2))
next
  case (3 n c)
  hence "n \<in> set ws" using s unfolding scoped_def by blast
  with post obtain q u where u: "lookup (the (r' d)) k = Some (pair q u)" "member_value u n = the (\<rho>' n)" unfolding holds_inst_def by blast
  have "denotes (Member (Snd (Subscript (PostVar d) \<kappa>)) n) m r r' = member_value u n" by (rule member_denotes) (simp add: post_var reads_key[OF R] u(1))
  thus ?case by (simp add: u(2))
qed

lemma pair_inj: "pair a b = pair a' b' \<longleftrightarrow> a = a' \<and> b = b'"
proof
  assume e: "pair a b = pair a' b'"
  let ?m = "[[] \<mapsto> pair a b]"
  have v: "denotes (RecvVar []) ?m Map.empty Map.empty = pair a b" by (simp add: recv_var)
  show "a = a' \<and> b = b'" using fst[OF v] fst[OF v[unfolded e]] snd[OF v] snd[OF v[unfolded e]] by (simp add: e)
qed simp

lemma substs_nil: "subst_recv_vars [] e = e"
proof -
  have i: "(\<lambda>i. case i of RecvVar m \<Rightarrow> (case map_of [] m of Some t \<Rightarrow> t | None \<Rightarrow> i) | _ \<Rightarrow> i) = (\<lambda>i. i)"
    by (rule ext) (simp split: ist.split)
  show ?thesis unfolding subst_recv_vars_def i by (rule map_ident_id)
qed

section \<open>constrain の意味\<close>

(* constrain (f, g) が、ガードが読める ID の引数名ごとのキー M、大局の事前の状態変数の値 r のもとで、
   イベントパターン ev の局所の図の辺が、フィールドの値 vo のイベントで遷移することを許すとき真。 *)
fun allows :: "'v env \<Rightarrow> 'v env \<Rightarrow> constrain_form \<Rightarrow> ist \<Rightarrow> event_pattern \<Rightarrow> 'v option \<Rightarrow> bool" where
  "allows M r (CBind c q) g ev vo \<longleftrightarrow> (pattern_name ev = Some c \<longrightarrow> vo \<noteq> None \<longrightarrow> guard_holds g (M(q \<mapsto> the vo)) r)"
| "allows M r (CLit c l) g ev vo \<longleftrightarrow> (pattern_name ev = Some c \<longrightarrow> vo = Some (denotes_literal l) \<longrightarrow> guard_holds g M r)"
| "allows M r (CEvent c) g (EvName d) vo \<longleftrightarrow> (c = d \<longrightarrow> guard_holds g M r)"
| "allows M r CTau g (event_pattern_t.Tau o') vo \<longleftrightarrow> guard_holds g M r"
| "allows M r f g ev vo \<longleftrightarrow> True"

(* constrain (f, g) の g が指す受信変数は、f の識別子と、ID の引数名 xs である。リテラルは、変数を指さない。 *)
definition constrain_scoped :: "string list \<Rightarrow> var_name list \<Rightarrow> constrain_form \<times> ist \<Rightarrow> bool" where
  "constrain_scoped xs vs h \<longleftrightarrow> (case h of (f, g) \<Rightarrow>
     scoped (constrain_arg f @ xs) vs [] g \<and> (\<forall>c l. f = CLit c l \<longrightarrow> scoped [] [] [] l))"

(* 受信変数の値 m のもとで、辞書ごとのキーの式 os は、辞書ごとのキー ks を読み、ID の引数名 ys はどれも ks のキーを指す。
   xs は、辞書ごとの ID の引数名である。 *)
definition knows :: "(dict_name \<times> string) list \<Rightarrow> string list \<Rightarrow> (dict_name \<times> 'v) list \<Rightarrow> (dict_name \<times> ist) list \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> bool" where
  "knows xs ys ks os m r \<longleftrightarrow> (\<forall>y. map_of (dict_keys_by_id_param xs ks) y = map_option (\<lambda>t. denotes_value t m r) (map_of (dict_keys_by_id_param xs os) y)) \<and>
     set ys \<subseteq> dom (map_of (dict_keys_by_id_param xs ks))"

lemma dict_keys_by_id_param_nil [simp]: "dict_keys_by_id_param xs [] = []" by (induction xs) (simp_all add: dict_keys_by_id_param_def)

lemma knows_nil: "knows xs [] [] [] m r" by (simp add: knows_def)

(* 辞書の constrain の列 cons のどれについても、そのガードが読める ID の引数名は、辞書ごとのキー ks のキーを指す。
   cons は dict_constrains が返す列であり、ok ys は、辞書ごとの ID の引数名 ys のうち、ガードが読めるものである。 *)
definition knows_all :: "(string \<times> (dict_name \<times> string) list \<times> constrain_form \<times> ist) list \<Rightarrow> ((dict_name \<times> string) list \<Rightarrow> string list) \<Rightarrow>
    (dict_name \<times> 'v) list \<Rightarrow> (dict_name \<times> ist) list \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> bool" where
  "knows_all cons ok ks os m r \<longleftrightarrow> (\<forall>(a, ys, h) \<in> set cons. knows ys (ok ys) ks os m r)"

lemma closed_value: "scoped [] [] [] l \<Longrightarrow> denotes l m r s = denotes_literal l"
  unfolding literal_value by (rule value_frame) (auto simp: scoped_def)

lemma constrain_guard_allows:
  fixes d :: dict_name and \<kappa> :: ist and \<sigma> :: "(string \<times> ist) list"
  defines "loc \<equiv> \<lambda>t. localize d \<kappa> (subst_recv_vars \<sigma> t)"
  assumes R: "reads d \<kappa> \<sigma> ev m k vo" and f: "fits cs ev vo" and st: "sent ev \<rho> vo" and ps: "pattern_scoped vs ev" and pre: "holds_inst (the (r d)) k \<rho> (set vs)"
    and M: "\<And>y. M y = map_option (\<lambda>t. denotes_value t m r) (map_of \<omega> y)"
    and sc: "constrain_name h = pattern_name ev \<Longrightarrow> constrain_scoped xs ws (h, g)" and xs: "set xs \<subseteq> dom M"
  shows "(case constrain_guard loc \<omega> h g ev of None \<Rightarrow> True | Some g' \<Rightarrow> guard_holds g' m r) \<longleftrightarrow> allows M r h g ev vo"
proof (cases "constrain_name h = pattern_name ev")
  case False
  thus ?thesis by (cases h; cases ev) (auto split: option.split)
next
  case True
  note sc = sc[OF True]
  have w: "\<exists>t. map_of \<omega> y = Some t \<and> M y = Some (denotes_value t m r)" if "y \<in> set xs" for y using subsetD[OF xs that] M[of y] by (cases "map_of \<omega> y") auto
  have key: "guard_holds (subst_recv_vars \<omega> g) m r = guard_holds g M r" if "scoped xs ws [] g"
    unfolding guard_substs by (rule guard_frame) (use that w in \<open>fastforce simp: scoped_def\<close>)
  have two: "guard_holds (subst_recv_vars ((q, t) # \<omega>) g) m r = guard_holds g (M(q \<mapsto> v)) r"
    if "scoped (q # xs) ws [] g" "denotes_value t m r = v" for q t v
    unfolding guard_substs by (rule guard_frame) (use that w in \<open>fastforce simp: scoped_def\<close>)
  have loc: "denotes_value (loc t) m r = denotes t (received ev vo) \<rho> Map.empty" if "scoped (recv_vars_of ev) vs [] t" for t
    unfolding loc_def by (rule instance_value[where r = r and ws = "[]", OF R that pre]) (simp add: holds_inst_def)
  have val: "denotes_value (loc w) m r = the vo \<and> vo \<noteq> None" if w: "pattern_field ev = Some w" for w
  proof (cases ev)
    case (Recv c z)
    have "denotes_value (loc w) m r = denotes w (received ev vo) \<rho> Map.empty" by (rule loc) (use w in \<open>auto simp: Recv scoped_def\<close>)
    thus ?thesis using w f by (auto simp: Recv received_def recv_var fits_def)
  next
    case (Send c e)
    have "denotes_value (loc w) m r = denotes w (received ev vo) \<rho> Map.empty" by (rule loc) (use w ps in \<open>simp add: Send pattern_scoped_def\<close>)
    thus ?thesis using w st by (auto simp: Send received_def sent_def send_value)
  next
    case (Chan c l)
    have s: "scoped [] [] [] l" using ps by (simp add: Chan pattern_scoped_def)
    have "denotes_value (loc w) m r = denotes w (received ev vo) \<rho> Map.empty" by (rule loc) (use w s in \<open>simp add: Chan scoped_def\<close>)
    thus ?thesis using w st closed_value[OF s] by (auto simp: Chan received_def sent_def)
  qed (use w in simp_all)
  show ?thesis
  proof (cases h)
    case (CLit c l)
    have g: "scoped xs ws [] g" and l: "scoped [] [] [] l" using sc by (simp_all add: CLit constrain_scoped_def)
    show ?thesis
    proof (cases "pattern_field ev")
      case None
      thus ?thesis unfolding CLit using f by (cases ev) (auto simp: fits_def)
    next
      case (Some w)
      obtain v where v: "vo = Some v" using val[OF Some] by blast
      have e: "guard_holds (Implies (Equal (loc w) l) (subst_recv_vars \<omega> g)) m r \<longleftrightarrow> (v = denotes_literal l \<longrightarrow> guard_holds g M r)"
        unfolding guard_value implies equal closed_value[OF l] using val[OF Some] key[OF g] by (simp add: v guard_value)
      show ?thesis unfolding CLit using Some e by (auto simp: v split: option.split)
    qed
  next
    case (CBind c q)
    have g: "scoped (q # xs) ws [] g" using sc by (simp add: CBind constrain_scoped_def)
    show ?thesis
    proof (cases "pattern_field ev")
      case None
      thus ?thesis unfolding CBind using f by (cases ev) (auto simp: fits_def)
    next
      case (Some w)
      show ?thesis unfolding CBind using Some val[OF Some] two[OF g, of "loc w" "the vo"] by (auto split: option.split)
    qed
  next
    case (CEvent c)
    have g: "scoped xs ws [] g" using sc by (simp add: CEvent constrain_scoped_def)
    show ?thesis unfolding CEvent using key[OF g] by (cases ev) auto
  next
    case CTau
    have g: "scoped xs ws [] g" using sc by (simp add: CTau constrain_scoped_def)
    show ?thesis unfolding CTau using key[OF g] by (cases ev) auto
  qed
qed

section \<open>持ち上げた辺\<close>

(* 局所の図の辺1本を持ち上げ、親の状態のほかの状態変数を変えないとした辺（promote が作る、sync のない辺）。 *)
definition lifted :: "(state_id \<times> state) list \<Rightarrow> liftable_edge \<Rightarrow> edge" where
  "lifted sts g = keep_vars_except_dicts sts ([g_dict g], lift_unsynced_edge g)"

lemma keep_vars_except_dicts_post:
  assumes "set (state_vars sts (e_src e)) \<subseteq> dom r" "set (state_vars sts (e_src e)) \<subseteq> dom r'"
  shows "denotes_post (e_post (keep_vars_except_dicts sts (ds, e))) m r r' \<longleftrightarrow>
         denotes_post (e_post e) m r r' \<and> (\<forall>v \<in> set (state_vars sts (e_src e)) - set ds. r' v = r v)"
proof -
  let ?ks = "map keep_var (filter (\<lambda>v. v \<notin> set ds) (state_vars sts (e_src e)))"
  have k: "(\<forall>q \<in> set ?ks. denotes_post q m r r') \<longleftrightarrow> (\<forall>v \<in> set (state_vars sts (e_src e)) - set ds. r' v = r v)"
    using assms by (auto simp: post_keep subset_iff)
  have "denotes_post (e_post (keep_vars_except_dicts sts (ds, e))) m r r' \<longleftrightarrow> denotes_post (e_post e) m r r' \<and> (\<forall>q \<in> set ?ks. denotes_post q m r r')"
    unfolding keep_vars_except_dicts_def Let_def by (simp add: post_conjoin ball_Un split: ist.split)
  thus ?thesis unfolding k .
qed

(* make_liftable_edge が作る辺の遷移：キー k と、局所のフィールドの値 vo ごとの遷移である。 *)
lemma lifted_fires:
  fixes p :: promote and ev :: event_pattern
  defines "d \<equiv> p_dict p" and "x \<equiv> p_id_param p"
  defines "\<kappa> \<equiv> lift_key (RecvVar x) ev"
  defines "\<sigma> \<equiv> fst (lift_field (localize d \<kappa>) (RecvVar x) ev)" and "gs \<equiv> snd (lift_field (localize d \<kappa>) (RecvVar x) ev)"
  defines "loc \<equiv> \<lambda>t. localize d \<kappa> (subst_recv_vars \<sigma> t)"
  assumes P: "proper ev" and ch: "\<And>w. carries (ir_channels N) (lift_name d ev) w \<longleftrightarrow> (\<exists>k \<in> K. \<exists>vo. fits cs ev vo \<and> w = global_value k vo)"
    and D: "set (state_vars sts (p_parent p)) \<subseteq> dom r" "set (state_vars sts (p_parent p)) \<subseteq> dom r'"
  shows "fires N (lifted sts (make_liftable_edge j p cons n ev gd pre post keeps)) (q, r) c (q', r') \<longleftrightarrow> q = p_parent p \<and> q' = p_parent p \<and>
    (\<exists>k \<in> K. \<exists>vo. fits cs ev vo \<and> c = lift_event d k (shape ev vo) \<and>
       guard_holds (pre \<kappa>) [x \<mapsto> global_value k vo] r \<and> guard_holds (loc gd) [x \<mapsto> global_value k vo] r \<and>
       (\<forall>g \<in> set gs. guard_holds g [x \<mapsto> global_value k vo] r) \<and>
       (\<forall>(a, ys, f, g) \<in> set cons. case constrain_guard loc [(a, \<kappa>)] f g ev of None \<Rightarrow> True | Some g' \<Rightarrow> guard_holds g' [x \<mapsto> global_value k vo] r) \<and>
       denotes_post (post \<kappa> \<sigma>) [x \<mapsto> global_value k vo] r r' \<and> (\<forall>v \<in> set (state_vars sts (p_parent p)) - {d}. r' v = r v))"
proof -
  let ?g = "make_liftable_edge j p cons n ev gd pre post keeps"
  let ?cs = "concat [(case constrain_guard loc [(a, \<kappa>)] f c ev of Some c' \<Rightarrow> [c'] | None \<Rightarrow> []). (a, ys, f, c) \<leftarrow> cons]"
  have g: "g_pattern ?g = ev" "g_id_param ?g = x" "g_dict ?g = d" unfolding make_liftable_edge_def Let_def d_def x_def by simp_all
  have l: "lift_field (localize d \<kappa>) (RecvVar x) ev = (\<sigma>, gs)" unfolding \<sigma>_def gs_def by simp
  have e: "e_src (lift_unsynced_edge ?g) = p_parent p" "e_dst (lift_unsynced_edge ?g) = p_parent p" "e_pattern (lift_unsynced_edge ?g) = lift_pattern d x ev"
    "e_guard (lift_unsynced_edge ?g) = Conj ([pre \<kappa>, loc gd] @ gs @ ?cs)" "e_post (lift_unsynced_edge ?g) = post \<kappa> \<sigma>"
    unfolding lift_unsynced_edge_def Let_def g \<kappa>_def[symmetric] l prod.case unfolding make_liftable_edge_def Let_def loc_def d_def by (simp_all add: )
  have f: "e_src (lifted sts ?g) = p_parent p" "e_dst (lifted sts ?g) = p_parent p" "e_pattern (lifted sts ?g) = lift_pattern d x ev"
    "e_guard (lifted sts ?g) = Conj ([pre \<kappa>, loc gd] @ gs @ ?cs)"
    unfolding lifted_def keep_vars_except_dicts_def Let_def by (simp_all add: e)
  have c: "(\<forall>g \<in> set ?cs. guard_holds g m r) \<longleftrightarrow>
      (\<forall>(a, ys, f, g) \<in> set cons. case constrain_guard loc [(a, \<kappa>)] f g ev of None \<Rightarrow> True | Some g' \<Rightarrow> guard_holds g' m r)" for m
    by (simp add: case_prod_beta split: option.split) (metis option.exhaust)
  have po: "denotes_post (e_post (lifted sts ?g)) m r r' \<longleftrightarrow> denotes_post (post \<kappa> \<sigma>) m r r' \<and> (\<forall>v \<in> set (state_vars sts (p_parent p)) - {d}. r' v = r v)" for m
    unfolding lifted_def g using keep_vars_except_dicts_post[of sts "lift_unsynced_edge ?g" r r' "[d]" m] D unfolding e by simp
  show ?thesis unfolding fires_def f po guard_conj set_append ball_Un c fst_conv snd_conv lifted_events[OF P ch] by auto
qed

(* 送信式の値とリテラルについて加えるガードは、局所のフィールドの値が、送信式の値かリテラルであることを表す。 *)
lemma sent_guards:
  assumes f: "fits cs ev vo" and ps: "pattern_scoped vs ev" and pre: "holds_inst (the (r d)) k \<rho> (set vs)"
  shows "(\<forall>g \<in> set (snd (lift_field (localize d (lift_key (RecvVar x) ev)) (RecvVar x) ev)). guard_holds g [x \<mapsto> global_value k vo] r) \<longleftrightarrow> sent ev \<rho> vo"
proof -
  let ?loc = "localize d (lift_key (RecvVar x) ev)"
  have v: "denotes (?loc e) [x \<mapsto> global_value k vo] r Map.empty = denotes e Map.empty \<rho> Map.empty"
    if i: "\<And>c y. inner_pattern ev \<noteq> Recv c y" "lift_field ?loc (RecvVar x) ev = ([], [Equal (Snd (RecvVar x)) (?loc e)])" and s: "scoped [] vs [] e" for e
  proof -
    have s': "scoped (recv_vars_of ev) vs [] e" using s by (auto simp: scoped_def)
    have "received ev vo = Map.empty" using i(1) by (simp add: received_def split: event_pattern_t.split)
    moreover have "holds_inst (the (Map.empty d)) k Map.empty (set [])" by (simp add: holds_inst_def)
    ultimately show ?thesis using instance_value[where r = r and r' = Map.empty, OF plain_reads[OF f, where loc = ?loc and x = x] s' pre] by (simp add: i(2) substs_nil)
  qed
  show ?thesis
  proof (cases "inner_pattern ev")
    case (Send c e)
    obtain u where u: "vo = Some u" using f by (auto simp: fits_def Send)
    have l: "lift_field ?loc (RecvVar x) ev = ([], [Equal (Snd (RecvVar x)) (?loc e)])" unfolding lift_field_inner[of _ _ ev] Send by simp
    have s: "scoped [] vs [] e" using ps by (simp add: pattern_scoped_def Send)
    show ?thesis unfolding l using v[OF _ l s] by (simp add: Send guard_equal sent_def u lift_field_value send_value)
  next
    case (Chan c e)
    obtain u where u: "vo = Some u" using f by (auto simp: fits_def Chan)
    have l: "lift_field ?loc (RecvVar x) ev = ([], [Equal (Snd (RecvVar x)) (?loc e)])" unfolding lift_field_inner[of _ _ ev] Chan by simp
    have c: "scoped [] [] [] e" using ps by (simp add: pattern_scoped_def Chan)
    hence s: "scoped [] vs [] e" by (auto simp: scoped_def)
    show ?thesis unfolding l using v[OF _ l s] by (simp add: Chan guard_equal sent_def u lift_field_value closed_value[OF c])
  next
    case (Tau o') thus ?thesis using inner_no_tau[of ev] by (cases o') (simp_all add: lift_field_inner[of _ _ ev] sent_def)
  qed (simp_all add: lift_field_inner[of _ _ ev] sent_def)
qed

section \<open>局所の図の遷移系\<close>

(* イベントのフィールドの値。 *)
fun field_of :: "(chan_name \<times> 'v option) event \<Rightarrow> 'v option" where
  "field_of (Visible (c, vo)) = vo"
| "field_of (event.Tau (Some (c, vo))) = vo"
| "field_of _ = None"

(* 局所の図 L の遷移。None は、インスタンスが存在しない状態（[*]）である。
   C ev a は、イベントパターン ev の辺がイベント a で遷移することを許すとき真であり、constrain を表す。 *)
fun local_step :: "local_ir \<Rightarrow> (event_pattern \<Rightarrow> 'v option \<Rightarrow> bool) \<Rightarrow> ((state_id \<times> 'v env) option, chan_name \<times> 'v option) step" where
  "local_step L C None a (Some s') \<longleftrightarrow> s' \<in> states_of (diagram L) \<and> (\<exists>i \<in> set (l_starts L). \<exists>m. ls_dst i = fst s' \<and>
     (a, m) \<in> events_of (diagram L) (ls_pattern i) Map.empty \<and> C (ls_pattern i) (field_of a) \<and>
     guard_holds (ls_guard i) m Map.empty \<and> denotes_post (ls_post i) m Map.empty (snd s'))"
| "local_step L C (Some s) a (Some s') \<longleftrightarrow> s' \<in> states_of (diagram L) \<and> (\<exists>i \<in> set (l_edges L). \<exists>m. e_src i = fst s \<and> e_dst i = fst s' \<and>
     (a, m) \<in> events_of (diagram L) (e_pattern i) (snd s) \<and> C (e_pattern i) (field_of a) \<and>
     guard_holds (e_guard i) m (snd s) \<and> denotes_post (e_post i) m (snd s) (snd s'))"
| "local_step L C (Some s) a None \<longleftrightarrow> (\<exists>i \<in> set (l_ends L). \<exists>m. le_src i = fst s \<and>
     (a, m) \<in> events_of (diagram L) (le_pattern i) (snd s) \<and> C (le_pattern i) (field_of a) \<and> guard_holds (le_guard i) m (snd s))"
| "local_step L C None a None \<longleftrightarrow> False"

(* constrain がないとき、局所の状態から局所の状態への遷移は、局所の図の内部表現の遷移である。 *)
lemma local_step_diagram: "local_step L (\<lambda>_ _. True) (Some s) a (Some s') \<longleftrightarrow> denotes_step (diagram L) s a s'"
  unfolding local_step.simps denotes_step_def by (simp add: diagram_def)

(* constrain は、局所の図の遷移を減らすだけである。 *)
lemma local_step_mono: "local_step L C g a g' \<Longrightarrow> local_step L (\<lambda>_ _. True) g a g'"
  by (cases g; cases g') auto

lemma field_of_shape: "fits cs ev vo \<Longrightarrow> field_of (shape ev vo) = vo"
  by (cases "(ev, vo)" rule: shape.cases) (auto simp: fits_def)

(* constrain (f, g) が、イベント a を許すとき真。w は、ガードが読める ID の引数名ごとのキー（allows の M）である。 *)
fun allows_event :: "'v env \<Rightarrow> 'v env \<Rightarrow> constrain_form \<Rightarrow> ist \<Rightarrow> (chan_name \<times> 'v option) event \<Rightarrow> bool" where
  "allows_event w r (CBind c q) g (Visible (d, Some v)) \<longleftrightarrow> (c = d \<longrightarrow> guard_holds g (w(q \<mapsto> v)) r)"
| "allows_event w r (CLit c l) g (Visible (d, Some v)) \<longleftrightarrow> (c = d \<longrightarrow> v = denotes_literal l \<longrightarrow> guard_holds g w r)"
| "allows_event w r (CEvent c) g (Visible (d, None)) \<longleftrightarrow> (c = d \<longrightarrow> guard_holds g w r)"
| "allows_event w r CTau g (event.Tau x) \<longleftrightarrow> guard_holds g w r"
| "allows_event w r f g a \<longleftrightarrow> True"

lemma allows_by_event:
  assumes "(a, m) \<in> events_of D ev u"
  shows "allows w r f g ev (field_of a) \<longleftrightarrow> allows_event w r f g a"
proof (cases ev)
  case (Tau o') thus ?thesis using assms by (cases o'; cases f) (auto simp: tau_events simple_events)
qed (use assms in \<open>cases f; auto simp: simple_events recv_events\<close>)+

lemma local_step_event:
  assumes "\<And>ev m u. (a, m) \<in> events_of (diagram L') ev u \<Longrightarrow> P ev (field_of a) \<longleftrightarrow> c"
  shows "local_step L' P g a g' \<longleftrightarrow> c \<and> local_step L' (\<lambda>_ _. True) g a g'"
proof (cases g)
  case None thus ?thesis by (cases g') (use assms in \<open>simp, simp only: local_step.simps, blast\<close>)
next
  case (Some s) thus ?thesis by (cases g') (use assms in \<open>simp only: local_step.simps, blast\<close>)+
qed

section \<open>辞書のインスタンス\<close>

(* レコード u が与える、局所の状態 q の状態変数の値。 *)
definition inst_vars :: "local_ir \<Rightarrow> state_id \<Rightarrow> 'v \<Rightarrow> 'v env" where
  "inst_vars L q u = (\<lambda>n. if n \<in> set (state_vars (l_states L) q) then Some (member_value u n) else None)"

(* 辞書 D のキー k のインスタンスの、局所の状態。 *)
definition inst :: "local_ir \<Rightarrow> 'v \<Rightarrow> 'v \<Rightarrow> (state_id \<times> 'v env) option" where
  "inst L D k = map_option (\<lambda>w. let q = (THE q. \<exists>u. w = pair (state_value q) u) in (q, inst_vars L q (THE u. \<exists>a. w = pair a u))) (lookup D k)"

lemma inst_some: "lookup D k = Some (pair (state_value q) u) \<Longrightarrow> inst L D k = Some (q, inst_vars L q u)"
proof -
  have "(THE q'. \<exists>u'. pair (state_value q) u = pair (state_value q') u') = q"
    by (rule the_equality) (auto simp: pair_inj inj_eq[OF state_value])
  moreover have "(THE u'. \<exists>a. pair (state_value q) u = pair a u') = u" by (rule the_equality) (auto simp: pair_inj)
  moreover assume "lookup D k = Some (pair (state_value q) u)"
  ultimately show ?thesis by (simp add: inst_def)
qed

lemma inst_none: "inst L D k = None \<longleftrightarrow> lookup D k = None" by (simp add: inst_def)

lemma inst_holds: "lookup D k = Some (pair (state_value q) u) \<Longrightarrow> holds_inst D k (inst_vars L q u) (set (state_vars (l_states L) q))"
  by (auto simp: holds_inst_def inst_vars_def)

end

(* 辞書 p_dict p と、その局所の図 L についての仮定。us は、大局の図の親の状態の状態変数の名前である。
   cons は、辞書の constrain の列（dict_constrains が返す列）である。constrain (a, ys, f, g) の a は、それを書いた promote の ID の引数名、
   ys は、その promote と同じ親の状態で動くほかの辞書の ID の引数名であり、oks ys n は、ys のうち、名前が n のイベントの constrain が読めるものである。 *)
locale ist_local = ist_builtin denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post
    denotes is_true pair state_value member_value lookup
  for denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of denotes_post
    and denotes is_true pair state_value member_value lookup +
  fixes p :: promote and L :: local_ir and Q I :: ty and us :: "var_name list"
    and cons :: "(string \<times> (dict_name \<times> string) list \<times> constrain_form \<times> ist) list" and oks :: "(dict_name \<times> string) list \<Rightarrow> chan_name option \<Rightarrow> string list"
  assumes state_ids: "state_value ` fst ` set (l_states L) \<subseteq> denotes_type Q" "denotes_type Q \<subseteq> range state_value"
    and items: "\<And>q. q \<in> fst ` set (l_states L) \<Longrightarrow> inst_vars L q ` denotes_type I = {\<rho>. (q, \<rho>) \<in> states_of (diagram L)}"
    and channels: "distinct (map fst (l_channels L))"
      "\<And>ev c. ev \<in> set (local_patterns L) \<Longrightarrow> pattern_name (inner_pattern ev) = Some c \<Longrightarrow>
         pattern_field (inner_pattern ev) \<noteq> None \<longleftrightarrow> c \<in> fst ` set (l_channels L)"
    and patterns: "\<And>ev. ev \<in> set (local_patterns L) \<Longrightarrow> proper ev"
    and starts: "\<And>i. i \<in> set (l_starts L) \<Longrightarrow> ls_dst i \<in> fst ` set (l_states L) \<and> pattern_scoped [] (ls_pattern i) \<and>
         scoped (recv_vars_of (ls_pattern i)) [] [] (ls_guard i) \<and>
         scoped (recv_vars_of (ls_pattern i)) [] (state_vars (l_states L) (ls_dst i)) (ls_post i) \<and>
         (\<forall>vo. sent (ls_pattern i) Map.empty vo \<longrightarrow> pattern_field (inner_pattern (ls_pattern i)) \<noteq> None \<longrightarrow>
            recv_vars_of (ls_pattern i) = [] \<longrightarrow> fits (l_channels L) (ls_pattern i) vo)"
    and edges: "\<And>i. i \<in> set (l_edges L) \<Longrightarrow> e_src i \<in> fst ` set (l_states L) \<and> e_dst i \<in> fst ` set (l_states L) \<and>
         pattern_scoped (state_vars (l_states L) (e_src i)) (e_pattern i) \<and>
         scoped (recv_vars_of (e_pattern i)) (state_vars (l_states L) (e_src i)) [] (e_guard i) \<and>
         scoped (recv_vars_of (e_pattern i)) (state_vars (l_states L) (e_src i)) (state_vars (l_states L) (e_dst i)) (e_post i) \<and>
         (\<forall>\<rho> vo. (e_src i, \<rho>) \<in> states_of (diagram L) \<longrightarrow> sent (e_pattern i) \<rho> vo \<longrightarrow> pattern_field (inner_pattern (e_pattern i)) \<noteq> None \<longrightarrow>
            recv_vars_of (e_pattern i) = [] \<longrightarrow> fits (l_channels L) (e_pattern i) vo)"
    and ends: "\<And>i. i \<in> set (l_ends L) \<Longrightarrow> le_src i \<in> fst ` set (l_states L) \<and>
         pattern_scoped (state_vars (l_states L) (le_src i)) (le_pattern i) \<and>
         scoped (recv_vars_of (le_pattern i)) (state_vars (l_states L) (le_src i)) [] (le_guard i) \<and>
         (\<forall>\<rho> vo. (le_src i, \<rho>) \<in> states_of (diagram L) \<longrightarrow> sent (le_pattern i) \<rho> vo \<longrightarrow> pattern_field (inner_pattern (le_pattern i)) \<noteq> None \<longrightarrow>
            recv_vars_of (le_pattern i) = [] \<longrightarrow> fits (l_channels L) (le_pattern i) vo)"
    and restrict: "\<And>a ys f g. (a, ys, f, g) \<in> set cons \<Longrightarrow> constrain_scoped (a # oks ys (constrain_name f)) us (f, g)"
begin

abbreviation "d \<equiv> p_dict p"
abbreviation "x \<equiv> p_id_param p"
abbreviation "K \<equiv> denotes_type (p_id_type p)"
abbreviation "cs \<equiv> l_channels L"

(* 辞書の constrain が、辞書ごとのキーが ks のとき、キー k のインスタンスの遷移を許す条件。 *)
definition permits :: "(dict_name \<times> 'v) list \<Rightarrow> 'v env \<Rightarrow> 'v \<Rightarrow> event_pattern \<Rightarrow> 'v option \<Rightarrow> bool" where
  "permits ks r k ev vo \<longleftrightarrow> (\<forall>(a, ys, f, g) \<in> set cons. allows ((map_of (dict_keys_by_id_param ys ks))(a \<mapsto> k)) r f g ev vo)"

(* 辞書の値の、キー k の値は、局所の状態 ID とレコードの組である。 *)
lemma dict_entry:
  assumes "D \<in> denotes_type (TyDict (p_id_type p) (TyTuple Q I))" "lookup D k = Some w"
  obtains q u where "w = pair (state_value q) u" "u \<in> denotes_type I" "k \<in> K"
proof -
  have D: "dom (lookup D) \<subseteq> K" "ran (lookup D) \<subseteq> denotes_type (TyTuple Q I)" using assms(1) dict_type[of "p_id_type p" "TyTuple Q I"] by blast+
  from D(2) assms(2) obtain a u where a: "w = pair a u" "a \<in> denotes_type Q" "u \<in> denotes_type I" unfolding tuple_type by (auto simp: ran_def)
  then obtain q where "a = state_value q" using state_ids(2) by blast
  with a D(1) assms(2) that show ?thesis by blast
qed

(* 局所の状態 q のレコードが与える状態変数の値は、局所の図の状態である。 *)
lemma entry_state: "q \<in> fst ` set (l_states L) \<Longrightarrow> u \<in> denotes_type I \<Longrightarrow> (q, inst_vars L q u) \<in> states_of (diagram L)"
  using items by blast

(* 辞書の値のキー k のインスタンスを、局所の図のどの状態にも、[*] にも置き換えられる。 *)
lemma replace_entry:
  assumes D: "D \<in> denotes_type (TyDict (p_id_type p) (TyTuple Q I))" and k: "k \<in> K" and g: "\<And>s. g = Some s \<Longrightarrow> s \<in> states_of (diagram L)"
  shows "\<exists>D' \<in> denotes_type (TyDict (p_id_type p) (TyTuple Q I)). (\<forall>i. i \<noteq> k \<longrightarrow> lookup D' i = lookup D i) \<and> inst L D' k = g"
proof -
  let ?T = "TyDict (p_id_type p) (TyTuple Q I)"
  note mD = imageI[OF D, of lookup, unfolded dict_type]
  have lD: "finite (dom (lookup D))" "dom (lookup D) \<subseteq> K" "ran (lookup D) \<subseteq> denotes_type (TyTuple Q I)"
    using mD unfolding mem_Collect_eq by simp_all
  have "\<exists>w. (g = None \<longrightarrow> w = None) \<and> (\<forall>s. g = Some s \<longrightarrow> (\<exists>u \<in> denotes_type I. w = Some (pair (state_value (fst s)) u) \<and> inst_vars L (fst s) u = snd s) \<and> state_value (fst s) \<in> denotes_type Q)"
  proof (cases g)
    case (Some s)
    obtain q \<rho> where s: "s = (q, \<rho>)" by (cases s)
    from g[OF Some] have st: "(q, \<rho>) \<in> states_of (diagram L)" unfolding s .
    have "\<exists>z. (q, z) \<in> set (ir_states (diagram L))" using st unfolding ir_model_base.StateSpace_def mem_Collect_eq prod.case by (elim exE conjE) (rule exI)
    then obtain z where z: "(q, z) \<in> set (l_states L)" unfolding diagram_def by auto
    have q: "q \<in> fst ` set (l_states L)" using imageI[OF z, of fst] by simp
    have "\<rho> \<in> inst_vars L q ` denotes_type I" unfolding items[OF q] by (rule CollectI) (rule st)
    then obtain u where u: "\<rho> = inst_vars L q u" "u \<in> denotes_type I" by (rule imageE)
    have "state_value q \<in> denotes_type Q" using q state_ids(1) by blast
    thus ?thesis unfolding Some s using u by (intro exI[of _ "Some (pair (state_value q) u)"]) auto
  qed simp
  then obtain w where w: "g = None \<Longrightarrow> w = None" "\<And>s. g = Some s \<Longrightarrow> (\<exists>u \<in> denotes_type I. w = Some (pair (state_value (fst s)) u) \<and> inst_vars L (fst s) u = snd s) \<and> state_value (fst s) \<in> denotes_type Q"
    by blast
  have wt: "v \<in> denotes_type (TyTuple Q I)" if "w = Some v" for v using w that unfolding tuple_type by (cases g) auto
  let ?m = "(lookup D)(k := w)"
  have "finite (dom ?m)" by (rule finite_subset[of _ "insert k (dom (lookup D))"]) (use lD(1) in \<open>auto split: if_splits\<close>)
  moreover have "dom ?m \<subseteq> K" using lD(2) k by (auto split: if_splits)
  moreover have "ran ?m \<subseteq> denotes_type (TyTuple Q I)" using lD(3) wt by (auto simp: ran_def split: if_splits)
  ultimately have "?m \<in> lookup ` denotes_type ?T" unfolding dict_type by blast
  then obtain D' where D': "D' \<in> denotes_type ?T" "lookup D' = ?m" by (metis imageE)
  have "inst L D' k = g"
  proof (cases g)
    case None thus ?thesis using w(1) D'(2) by (simp add: inst_none)
  next
    case (Some s)
    with w(2) obtain u where "w = Some (pair (state_value (fst s)) u)" "inst_vars L (fst s) u = snd s" by blast
    thus ?thesis unfolding Some using inst_some[of D' k "fst s" u] D'(2) by simp
  qed
  thus ?thesis using D' by (intro bexI[of _ D']) simp_all
qed

(* 局所の図の辺から作るガードは、局所の値が、局所の図の辺が表すイベントの値であるとき、局所の図のガードと constrain である。 *)
lemma local_guards:
  fixes \<kappa> :: ist and \<sigma> :: "(string \<times> ist) list"
  defines "loc \<equiv> \<lambda>t. localize d \<kappa> (subst_recv_vars \<sigma> t)"
  assumes K: "knows_all cons (\<lambda>ys. oks ys (pattern_name ev)) ks os m r"
    and R: "reads d \<kappa> \<sigma> ev m k vo" and f: "fits cs ev vo" and st: "sent ev \<rho> vo"
    and pre: "holds_inst (the (r d)) k \<rho> (set vs)" and ps: "pattern_scoped vs ev" and g: "scoped (recv_vars_of ev) vs [] gd"
  shows "guard_holds (loc gd) m r \<longleftrightarrow> guard_holds gd (received ev vo) \<rho>"
    "(\<forall>(a, ys, f, g) \<in> set cons. case constrain_guard loc ((a, \<kappa>) # dict_keys_by_id_param ys os) f g ev of None \<Rightarrow> True | Some g' \<Rightarrow> guard_holds g' m r) \<longleftrightarrow> permits ks r k ev vo"
proof -
  show "guard_holds (loc gd) m r \<longleftrightarrow> guard_holds gd (received ev vo) \<rho>" unfolding guard_value loc_def
    by (subst instance_value[where r = r and ws = "[]" and \<rho>' = Map.empty, OF R g pre]) (simp_all add: holds_inst_def)
  have "(case constrain_guard loc ((a, \<kappa>) # dict_keys_by_id_param ys os) h g ev of None \<Rightarrow> True | Some g' \<Rightarrow> guard_holds g' m r) \<longleftrightarrow>
      allows ((map_of (dict_keys_by_id_param ys ks))(a \<mapsto> k)) r h g ev vo"
    if c: "(a, ys, h, g) \<in> set cons" for a ys h g
  proof -
    let ?M = "(map_of (dict_keys_by_id_param ys ks))(a \<mapsto> k)"
    have K': "knows ys (oks ys (pattern_name ev)) ks os m r" using K c unfolding knows_all_def by blast
    have M: "?M y = map_option (\<lambda>t. denotes_value t m r) (map_of ((a, \<kappa>) # dict_keys_by_id_param ys os) y)" for y
      using K' reads_key[OF R] unfolding knows_def by simp
    have s: "set (a # oks ys (pattern_name ev)) \<subseteq> dom ?M" using K' unfolding knows_def by auto
    show ?thesis unfolding loc_def
    proof (rule constrain_guard_allows[where r = r and M = ?M and \<omega> = "(a, \<kappa>) # dict_keys_by_id_param ys os", OF R f st ps pre M _ s])
      assume "constrain_name h = pattern_name ev"
      thus "constrain_scoped (a # oks ys (pattern_name ev)) us (h, g)" using restrict[OF c] by simp
    qed
  qed
  thus "(\<forall>(a, ys, f, g) \<in> set cons. case constrain_guard loc ((a, \<kappa>) # dict_keys_by_id_param ys os) f g ev of None \<Rightarrow> True | Some g' \<Rightarrow> guard_holds g' m r) \<longleftrightarrow> permits ks r k ev vo"
    unfolding permits_def by blast
qed

(* 持ち上げた事後条件 put_inst は、キー k のインスタンスだけを、局所の事後条件を満たす局所の状態 q' に移す。 *)
lemma put_post:
  assumes R: "reads d \<kappa> \<sigma> ev m k vo" and pre: "holds_inst (the (r d)) k \<rho> (set vs)" and s: "scoped (recv_vars_of ev) vs (state_vars (l_states L) q') ps"
  shows "denotes_post (put_inst d \<kappa> q' (subst_recv_vars \<sigma> ps)) m r r' \<longleftrightarrow>
    (\<exists>u. lookup (the (r' d)) k = Some (pair (state_value q') u) \<and> denotes_post ps (received ev vo) \<rho> (inst_vars L q' u)) \<and>
    (\<forall>i. i \<noteq> k \<longrightarrow> lookup (the (r' d)) i = lookup (the (r d)) i)"
proof -
  have v: "is_true (denotes (localize d \<kappa> (subst_recv_vars \<sigma> ps)) m r r') \<longleftrightarrow> denotes_post ps (received ev vo) \<rho> (inst_vars L q' u)"
    if "lookup (the (r' d)) k = Some (pair (state_value q') u)" for u
    unfolding post_value by (subst instance_value[where r = r and r' = r', OF R s pre inst_holds[OF that, of L]]) (rule refl)
  show ?thesis unfolding put_inst_def post_value putvars reads_key[OF R] pre_var post_var using v unfolding post_value by blast
qed

lemma remove_post:
  assumes R: "reads d \<kappa> \<sigma> ev m k vo"
  shows "denotes_post (remove_inst d \<kappa>) m r r' \<longleftrightarrow>
    lookup (the (r' d)) k = None \<and> (\<forall>i. i \<noteq> k \<longrightarrow> lookup (the (r' d)) i = lookup (the (r d)) i)"
  unfolding remove_inst_def post_value removevars reads_key[OF R] pre_var post_var ..

section \<open>局所の図の遷移と、大局の図のイベント\<close>

lemma event_tick: "(event.Tick, m) \<in> events_of A ev r \<Longrightarrow> ev = event_pattern_t.Tick"
proof (cases ev)
  case (Tau o') assume "(event.Tick, m) \<in> events_of A ev r" thus ?thesis unfolding Tau by (cases o') (simp_all add: simple_events tau_events)
qed (simp_all add: simple_events recv_events)

lemma shape_not_tick: "proper ev \<Longrightarrow> shape ev vo \<noteq> event.Tick" by (cases "(ev, vo)" rule: shape.cases) auto

(* 局所の図のイベントについての量化を、フィールドの値についての量化にする。 *)
lemma local_events:
  assumes "ev \<in> set (local_patterns L)"
    and "\<And>vo. sent ev \<rho> vo \<Longrightarrow> pattern_field (inner_pattern ev) \<noteq> None \<Longrightarrow> recv_vars_of ev = [] \<Longrightarrow> fits cs ev vo"
  shows "(\<exists>a m. (a, m) \<in> events_of (diagram L) ev \<rho> \<and> A a m (field_of a)) \<longleftrightarrow> (\<exists>vo. fits cs ev vo \<and> sent ev \<rho> vo \<and> A (shape ev vo) (received ev vo) vo)"
proof -
  have c: "ir_channels (diagram L) = cs" by (simp add: diagram_def)
  have e: "(a, m) \<in> events_of (diagram L) ev \<rho> \<longleftrightarrow> (\<exists>vo. fits cs ev vo \<and> sent ev \<rho> vo \<and> a = shape ev vo \<and> m = received ev vo)" for a m
    using pattern_events[OF patterns[OF assms(1)], of \<rho> "diagram L"] assms(2) unfolding c by blast
  show ?thesis unfolding e using field_of_shape by metis
qed

(* イベントパターン ev とガード g をもつ、キー k の局所の図の辺が、条件 A を満たす局所のイベントで遷移でき、受信変数の値が事後の条件 B を満たす。 *)
definition acts :: "(dict_name \<times> 'v) list \<Rightarrow> 'v env \<Rightarrow> 'v \<Rightarrow> event_pattern \<Rightarrow> 'v env \<Rightarrow> ist \<Rightarrow> ((chan_name \<times> 'v option) event \<Rightarrow> bool) \<Rightarrow> ('v env \<Rightarrow> bool) \<Rightarrow> bool" where
  "acts ks r k ev \<rho> g A B \<longleftrightarrow> (\<exists>a m. (a, m) \<in> events_of (diagram L) ev \<rho> \<and> A a \<and> permits ks r k ev (field_of a) \<and> guard_holds g m \<rho> \<and> B m)"

lemma acts_fits:
  assumes "ev \<in> set (local_patterns L)"
    and "\<And>vo. sent ev \<rho> vo \<Longrightarrow> pattern_field (inner_pattern ev) \<noteq> None \<Longrightarrow> recv_vars_of ev = [] \<Longrightarrow> fits cs ev vo"
  shows "acts ks r k ev \<rho> g A B \<longleftrightarrow> (\<exists>vo. fits cs ev vo \<and> sent ev \<rho> vo \<and> A (shape ev vo) \<and> permits ks r k ev vo \<and>
           guard_holds g (received ev vo) \<rho> \<and> B (received ev vo))"
  unfolding acts_def by (rule local_events[OF assms, where A = "\<lambda>a m vo. A a \<and> permits ks r k ev vo \<and> guard_holds g m \<rho> \<and> B m"])

lemma acts_apart: "proper ev \<Longrightarrow> acts ks r k ev \<rho> g (\<lambda>a. apart_event w a \<and> A a) B \<longleftrightarrow> apart w ev \<and> acts ks r k ev \<rho> g A B"
proof -
  assume p: "proper ev"
  have "apart_event w a \<longleftrightarrow> apart w ev" if "(a, m) \<in> events_of (diagram L) ev \<rho>" for a m
  proof (cases ev)
    case (Tau o')
    from that show ?thesis unfolding Tau by (cases o') (auto simp: ir_model_base.denotes_event_pattern.simps apart_def)
  qed (use that p in \<open>auto simp: ir_model_base.denotes_event_pattern.simps apart_def proper_def\<close>)
  thus ?thesis unfolding acts_def by blast
qed

lemma keeps_all: "dom r = V \<Longrightarrow> dom r' = V \<Longrightarrow> (\<forall>v \<in> V - {d}. r' v = r v) \<longleftrightarrow> (\<forall>v. v \<noteq> d \<longrightarrow> r' v = r v)"
  by (metis DiffE DiffI domIff insertCI singletonD)

(* 局所のイベントパターン ev を持ち上げたイベントのチャネルの型：キーの型か、キーの型と局所のフィールドの型の組である。 *)
definition lifted_type :: "event_pattern \<Rightarrow> ty" where
  "lifted_type ev = (case pattern_name (inner_pattern ev) of None \<Rightarrow> p_id_type p
     | Some c \<Rightarrow> (case map_of cs c of Some v \<Rightarrow> TyTuple (p_id_type p) v | None \<Rightarrow> p_id_type p))"

lemma lift_channel_type:
  assumes ev: "ev \<in> set (local_patterns L)"
  shows "lift_channel d (p_id_type p) cs ev = [(lift_name d ev, lifted_type ev)]"
proof (cases ev)
  case (Tau o')
  show ?thesis
  proof (cases o')
    case (Some q)
    hence "pattern_name q \<noteq> None" using patterns[OF ev] unfolding Tau proper_def by blast
    thus ?thesis unfolding Tau Some by (cases q) (simp_all add: lift_name_def lifted_type_def)
  qed (simp add: Tau lift_name_def lifted_type_def)
qed (use patterns[OF ev] in \<open>simp_all add: lift_name_def lifted_type_def proper_def\<close>)

(* その型の値は、大局の値のすべてである。 *)
lemma lifted_type_values:
  assumes ev: "ev \<in> set (local_patterns L)" and h: "\<And>t. (lift_name d ev, t) \<in> set CHS \<longleftrightarrow> t = lifted_type ev"
  shows "carries CHS (lift_name d ev) w \<longleftrightarrow> (\<exists>k \<in> K. \<exists>vo. fits cs ev vo \<and> w = global_value k vo)"
proof -
  have c: "carries CHS (lift_name d ev) w \<longleftrightarrow> w \<in> denotes_type (lifted_type ev)" unfolding carries_def h by (simp only: simp_thms)
  show ?thesis
  proof (cases "pattern_field (inner_pattern ev)")
    case None
    have "lifted_type ev = p_id_type p"
    proof (cases "pattern_name (inner_pattern ev)")
      case (Some c)
      with channels(2)[OF ev Some] None have "map_of cs c = None" by (simp add: map_of_eq_None_iff)
      thus ?thesis by (simp add: Some lifted_type_def)
    qed (simp add: lifted_type_def)
    thus ?thesis unfolding c using None by (auto simp: fits_def global_value_def)
  next
    case (Some v)
    then obtain n where n: "pattern_name (inner_pattern ev) = Some n" by (cases "inner_pattern ev") simp_all
    with channels(2)[OF ev n] Some obtain t where t: "(n, t) \<in> set cs" by auto
    hence mo: "map_of cs n = Some t" using channels(1) by simp
    have "carries cs n u \<longleftrightarrow> u \<in> denotes_type t" for u unfolding carries_def using t mo channels(1) by (metis map_of_is_SomeI option.inject)
    hence "(\<exists>vo. fits cs ev vo \<and> w = global_value k vo) \<longleftrightarrow> (\<exists>u. u \<in> denotes_type t \<and> w = pair k u)" for k
      unfolding fits_def using Some by (auto simp: n global_value_def)
    moreover have "w \<in> denotes_type (lifted_type ev) \<longleftrightarrow> (\<exists>k u. w = pair k u \<and> k \<in> K \<and> u \<in> denotes_type t)" by (simp add: lifted_type_def n mo tuple_type)
    ultimately show ?thesis unfolding c by blast
  qed
qed

(* キー k のほかのインスタンスと、辞書のほかの状態変数は変わらない。 *)
definition frame :: "'v env \<Rightarrow> 'v env \<Rightarrow> 'v \<Rightarrow> bool" where
  "frame r r' k \<longleftrightarrow> (\<forall>i. i \<noteq> k \<longrightarrow> lookup (the (r' d)) i = lookup (the (r d)) i) \<and> (\<forall>v. v \<noteq> d \<longrightarrow> r' v = r v)"

(* 親の状態の状態変数の値 r がもつ、キーごとのインスタンスの局所の状態：Promotion の演算子の、大局の状態。 *)
definition instances :: "'v env \<Rightarrow> 'v \<Rightarrow> (state_id \<times> 'v env) option" where
  "instances r = inst L (the (r d))"

(* Promotion の演算子のイベント（キーと局所のイベントの組）を、大局の図のイベントにする。 *)
definition named_event :: "'v \<times> (chan_name \<times> 'v option) option \<Rightarrow> chan_name \<times> 'v option" where
  "named_event e = (case e of (k, None) \<Rightarrow> (d, Some k) | (k, Some (c, vo)) \<Rightarrow> (c, Some (global_value k vo)))"

lemma lift_at_key: "lift_event d k a = map_event named_event (at_key k a)"
  by (cases "(d, k, a)" rule: lift_event.cases) (simp_all add: named_event_def)

lemma instances_frame: "frame r r' k \<Longrightarrow> i \<noteq> k \<Longrightarrow> instances r' i = instances r i"
  unfolding frame_def instances_def inst_def by simp

section \<open>インスタンスの遷移\<close>

(* 大局の事前と事後の状態変数の値 r と r' は、辞書の値 D と D' をもつ。 *)
context
  fixes r r' :: "'v env" and D D' :: 'v
  assumes D: "r d = Some D" "D \<in> denotes_type (TyDict (p_id_type p) (TyTuple Q I))"
    and D': "r' d = Some D'" "D' \<in> denotes_type (TyDict (p_id_type p) (TyTuple Q I))"
begin

(* キー k のインスタンスの状態変数の値。インスタンスがないとき、どの状態変数の値も与えない。 *)
definition now :: "'v \<Rightarrow> 'v env" where "now k = (case inst L D k of None \<Rightarrow> Map.empty | Some s \<Rightarrow> snd s)"

lemma absent_key: "denotes_value \<kappa> m r = k \<Longrightarrow> guard_holds (Absent (PreVar d) \<kappa>) m r \<longleftrightarrow> lookup D k = None"
  unfolding guard_value absent by (simp add: pre_var D(1))

lemma local_key: "denotes_value \<kappa> m r = k \<Longrightarrow> guard_holds (AtLocal (PreVar d) \<kappa> q) m r \<longleftrightarrow> (\<exists>u. lookup D k = Some (pair (state_value q) u))"
  unfolding guard_value at_local by (simp add: pre_var D(1))

lemma now_absent: "lookup D k = None \<Longrightarrow> now k = Map.empty" by (simp add: now_def inst_none[THEN iffD2])
lemma now_local: "lookup D k = Some (pair (state_value q) u) \<Longrightarrow> now k = inst_vars L q u" by (simp add: now_def inst_some)

lemma now_state: "\<exists>u. lookup D k = Some (pair (state_value q) u) \<Longrightarrow> q \<in> fst ` set (l_states L) \<Longrightarrow> (q, now k) \<in> states_of (diagram L)"
  using dict_entry[OF D(2)] now_local entry_state by (metis pair_inj)

lemma now_holds: "\<exists>u. lookup D k = Some (pair (state_value q) u) \<Longrightarrow> holds_inst (the (r d)) k (now k) (set (state_vars (l_states L) q))"
  using inst_holds now_local by (auto simp: D(1))

(* インスタンスは、局所の図の遷移1つで動く。 *)
definition moves :: "'v \<Rightarrow> state_id \<Rightarrow> ist \<Rightarrow> 'v env \<Rightarrow> bool" where
  "moves k q' ps m \<longleftrightarrow> (\<exists>u. lookup D' k = Some (pair (state_value q') u) \<and> denotes_post ps m (now k) (inst_vars L q' u)) \<and>
                         (\<forall>i. i \<noteq> k \<longrightarrow> lookup D' i = lookup D i)"

(* 条件 A を満たすイベントを起こすキー k の局所の遷移は、局所の図の辺のどれか1本が起こす。 *)
lemma local_moves:
  "(\<exists>a. a \<noteq> event.Tick \<and> A a \<and> local_step L (permits ks r k) (inst L D k) a (inst L D' k) \<and> (\<forall>i. i \<noteq> k \<longrightarrow> lookup D' i = lookup D i)) \<longleftrightarrow>
   k \<in> K \<and> ((\<exists>i \<in> set (l_starts L). lookup D k = None \<and> acts ks r k (ls_pattern i) (now k) (ls_guard i) A (moves k (ls_dst i) (ls_post i))) \<or>
     (\<exists>i \<in> set (l_edges L). (\<exists>u. lookup D k = Some (pair (state_value (e_src i)) u)) \<and> acts ks r k (e_pattern i) (now k) (e_guard i) A (moves k (e_dst i) (e_post i))) \<or>
     (\<exists>i \<in> set (l_ends L). (\<exists>u. lookup D k = Some (pair (state_value (le_src i)) u)) \<and>
        acts ks r k (le_pattern i) (now k) (le_guard i) A (\<lambda>m. lookup D' k = None \<and> (\<forall>i. i \<noteq> k \<longrightarrow> lookup D' i = lookup D i))))"
proof -
  have nt: "a \<noteq> event.Tick" if "(a, m) \<in> events_of (diagram L) ev \<rho>" "ev \<in> set (local_patterns L)" for a m ev \<rho>
    using that event_tick patterns unfolding proper_def by blast
  have lp: "\<And>i. i \<in> set (l_starts L) \<Longrightarrow> ls_pattern i \<in> set (local_patterns L)" "\<And>i. i \<in> set (l_edges L) \<Longrightarrow> e_pattern i \<in> set (local_patterns L)"
    "\<And>i. i \<in> set (l_ends L) \<Longrightarrow> le_pattern i \<in> set (local_patterns L)" by (simp_all add: local_patterns_def)
  have sv: "state_value a = state_value b \<longleftrightarrow> a = b" for a b by (rule inj_eq[OF state_value])
  show ?thesis
  proof (cases "lookup D k")
    case None
    note N = this inst_none[THEN iffD2, OF this] now_absent[OF this]
    show ?thesis
    proof (cases "lookup D' k")
      case None
      show ?thesis unfolding N inst_none[THEN iffD2, OF None] acts_def moves_def None by simp
    next
      case (Some w)
      obtain s u where w: "w = pair (state_value s) u" and u: "u \<in> denotes_type I" and k: "k \<in> K" by (rule dict_entry[OF D'(2) Some])
      note S = Some[unfolded w] inst_some[OF Some[unfolded w]]
      have st: "i \<in> set (l_starts L) \<Longrightarrow> ls_dst i = s \<Longrightarrow> (s, inst_vars L s u) \<in> states_of (diagram L)" for i using starts entry_state[OF _ u] by blast
      show ?thesis unfolding N S acts_def moves_def local_step.simps fst_conv snd_conv
        using k st nt lp(1) by (auto simp: pair_inj sv) blast+
    qed
  next
    case (Some w)
    obtain s u where w: "w = pair (state_value s) u" and k: "k \<in> K" by (rule dict_entry[OF D(2) Some])
    note N = Some[unfolded w] inst_some[OF Some[unfolded w]] now_local[OF Some[unfolded w]]
    show ?thesis
    proof (cases "lookup D' k")
      case None
      show ?thesis unfolding N inst_none[THEN iffD2, OF None] acts_def moves_def None local_step.simps fst_conv snd_conv
        using k nt lp(3) by (auto simp: pair_inj sv) blast+
    next
      case (Some w')
      obtain s' u' where w': "w' = pair (state_value s') u'" and u': "u' \<in> denotes_type I" by (rule dict_entry[OF D'(2) Some])
      note S = Some[unfolded w'] inst_some[OF Some[unfolded w']]
      have st: "i \<in> set (l_edges L) \<Longrightarrow> e_dst i = s' \<Longrightarrow> (s', inst_vars L s' u') \<in> states_of (diagram L)" for i using edges entry_state[OF _ u'] by blast
      show ?thesis unfolding N S acts_def moves_def local_step.simps fst_conv snd_conv
        using k st nt lp(2) by (auto simp: pair_inj sv) blast+
    qed
  qed
qed

end

end

section \<open>持ち上げた辺の遷移\<close>

(* 局所の図を持ち上げた辺のうち、sync が選ばないものを、状態 sts をもつ大局の図 N の辺とする。w は、sync が選ばない名前の条件である。
   carried は、持ち上げたイベントのチャネルが、大局の値のすべてを値にもつことを述べる。
   alone は、sync が選ばないイベントの constrain が、ほかの辞書のキーを読まないことを述べる。 *)
locale ist_dict = ist_local denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post
    denotes is_true pair state_value member_value lookup p L Q I us cons oks
  for denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of denotes_post
    and denotes is_true pair state_value member_value lookup and p L Q I us cons oks +
  fixes N :: ir and sts :: "(state_id \<times> state) list" and j :: state_id and w :: "chan_name \<Rightarrow> bool"
  assumes carried: "ev \<in> set (local_patterns L) \<Longrightarrow> apart w ev \<Longrightarrow>
    carries (ir_channels N) (lift_name d ev) u \<longleftrightarrow> (\<exists>k \<in> K. \<exists>vo. fits cs ev vo \<and> u = global_value k vo)"
    and alone: "ev \<in> set (local_patterns L) \<Longrightarrow> apart w ev \<Longrightarrow> (a, ys, h) \<in> set cons \<Longrightarrow> oks ys (pattern_name ev) = []"
begin

abbreviation "gens \<equiv> liftable_edges j p cons L"

(* 局所の遷移元の条件 PRE と状態変数の値 \<rho>、事後条件 POST で書いた、持ち上げた辺の遷移。 *)
lemma lifted_local:
  fixes ev :: event_pattern and r r' :: "'v env"
  defines "\<kappa> \<equiv> lift_key (RecvVar x) ev"
  assumes ev: "ev \<in> set (local_patterns L)" "apart w ev"
    and dom: "dom r = set (state_vars sts (p_parent p))" "dom r' = set (state_vars sts (p_parent p))"
    and pre: "\<And>k vo. fits cs ev vo \<Longrightarrow> guard_holds (pre \<kappa>) [x \<mapsto> global_value k vo] r \<longleftrightarrow> PRE k"
    and inst: "\<And>k. PRE k \<Longrightarrow> holds_inst (the (r d)) k (\<rho> k) (set vs)"
    and ps: "pattern_scoped vs ev" and g: "scoped (recv_vars_of ev) vs [] gd"
    and post: "\<And>k vo. fits cs ev vo \<Longrightarrow> PRE k \<Longrightarrow>
      denotes_post (post \<kappa> (fst (lift_field (localize d \<kappa>) (RecvVar x) ev))) [x \<mapsto> global_value k vo] r r' \<longleftrightarrow> POST k (received ev vo)"
    and ty: "\<And>k vo. PRE k \<Longrightarrow> sent ev (\<rho> k) vo \<Longrightarrow> pattern_field (inner_pattern ev) \<noteq> None \<Longrightarrow> recv_vars_of ev = [] \<Longrightarrow> fits cs ev vo"
  shows "fires N (lifted sts (make_liftable_edge j p cons n ev gd pre post keeps)) (q, r) c (q', r') \<longleftrightarrow>
    q = p_parent p \<and> q' = p_parent p \<and> (\<exists>k \<in> K. (\<forall>v. v \<noteq> d \<longrightarrow> r' v = r v) \<and> PRE k \<and> acts [] r k ev (\<rho> k) gd (\<lambda>a. c = lift_event d k a) (POST k))"
proof -
  have one: "(\<exists>vo. fits cs ev vo \<and> c = lift_event d k (shape ev vo) \<and>
       guard_holds (pre \<kappa>) [x \<mapsto> global_value k vo] r \<and> guard_holds (localize d \<kappa> (subst_recv_vars (fst (lift_field (localize d \<kappa>) (RecvVar x) ev)) gd)) [x \<mapsto> global_value k vo] r \<and>
       (\<forall>g \<in> set (snd (lift_field (localize d \<kappa>) (RecvVar x) ev)). guard_holds g [x \<mapsto> global_value k vo] r) \<and>
       (\<forall>(a, ys, f, g) \<in> set cons. case constrain_guard (\<lambda>t. localize d \<kappa> (subst_recv_vars (fst (lift_field (localize d \<kappa>) (RecvVar x) ev)) t)) [(a, \<kappa>)] f g ev of
          None \<Rightarrow> True | Some g' \<Rightarrow> guard_holds g' [x \<mapsto> global_value k vo] r) \<and>
       denotes_post (post \<kappa> (fst (lift_field (localize d \<kappa>) (RecvVar x) ev))) [x \<mapsto> global_value k vo] r r' \<and> KEEP) \<longleftrightarrow>
     KEEP \<and> PRE k \<and> acts [] r k ev (\<rho> k) gd (\<lambda>a. c = lift_event d k a) (POST k)" (is "(\<exists>vo. ?F vo \<and> ?C vo \<and> ?P vo \<and> ?G vo \<and> ?S vo \<and> ?R vo \<and> ?T vo \<and> KEEP) \<longleftrightarrow> _") for k KEEP
  proof (cases "PRE k")
    case False thus ?thesis using pre by blast
  next
    case True
    have a: "acts [] r k ev (\<rho> k) gd (\<lambda>a. c = lift_event d k a) (POST k) \<longleftrightarrow> (\<exists>vo. ?F vo \<and> sent ev (\<rho> k) vo \<and> ?C vo \<and> permits [] r k ev vo \<and>
        guard_holds gd (received ev vo) (\<rho> k) \<and> POST k (received ev vo))" by (rule acts_fits[OF ev(1) ty[OF True]])
    have l: "?G vo \<and> ?S vo \<and> ?R vo \<longleftrightarrow> sent ev (\<rho> k) vo \<and> permits [] r k ev vo \<and> guard_holds gd (received ev vo) (\<rho> k)" if "?F vo" for vo
    proof -
      note R = plain_reads[OF that, of d x "localize d \<kappa>" k, folded \<kappa>_def]
      have s: "?S vo \<longleftrightarrow> sent ev (\<rho> k) vo" unfolding \<kappa>_def by (rule sent_guards[where r = r and d = d, OF that ps inst[OF True]])
      show ?thesis
      proof (cases "sent ev (\<rho> k) vo")
        case t: True
        have K: "knows_all cons (\<lambda>ys. oks ys (pattern_name ev)) [] [] [x \<mapsto> global_value k vo] r"
          unfolding knows_all_def using alone[OF ev] knows_nil by auto
        show ?thesis unfolding local_guards[where r = r, OF K R that t inst[OF True] ps g, unfolded dict_keys_by_id_param_nil] s by blast
      qed (simp add: s)
    qed
    have "?F vo \<and> ?C vo \<and> ?P vo \<and> ?G vo \<and> ?S vo \<and> ?R vo \<and> ?T vo \<and> KEEP \<longleftrightarrow>
        KEEP \<and> ?F vo \<and> sent ev (\<rho> k) vo \<and> ?C vo \<and> permits [] r k ev vo \<and> guard_holds gd (received ev vo) (\<rho> k) \<and> POST k (received ev vo)" for vo
      using l[of vo] pre[of vo k] post[of vo k] True by argo
    thus ?thesis unfolding a using True by simp
  qed
  show ?thesis
    unfolding lifted_fires[OF patterns[OF ev(1)] carried[OF ev] equalityD2[OF dom(1)] equalityD2[OF dom(2)]] keeps_all[OF dom] \<kappa>_def[symmetric] one ..
qed

context
  fixes r r' :: "'v env" and D D' :: 'v
  assumes dom: "dom r = set (state_vars sts (p_parent p))" "dom r' = set (state_vars sts (p_parent p))"
    and D: "r d = Some D" "D \<in> denotes_type (TyDict (p_id_type p) (TyTuple Q I))"
    and D': "r' d = Some D'" "D' \<in> denotes_type (TyDict (p_id_type p) (TyTuple Q I))"
begin

(* 固定した D と D' についての、インスタンスの遷移の補題。 *)
lemmas here =
  absent_key[where r = r and r' = r' and D = D and D' = D', OF D D']
  local_key[where r = r and r' = r' and D = D and D' = D', OF D D']
  now_absent[where r = r and r' = r' and D = D and D' = D', OF D D']
  now_state[where r = r and r' = r' and D = D and D' = D', OF D D']
  now_holds[where r = r and r' = r' and D = D and D' = D', OF D D']
  moves_def[where r = r and r' = r' and D = D and D' = D', OF D D']
  local_moves[where r = r and r' = r' and D = D and D' = D', OF D D']

lemma start_fires:
  assumes i: "i \<in> set (l_starts L)" and n: "apart w (ls_pattern i)"
  shows "fires N (lifted sts (make_liftable_edge j p cons (ls_name i) (ls_pattern i) (ls_guard i)
      (\<lambda>k. Absent (PreVar d) k) (\<lambda>k \<sigma>. put_inst d k (ls_dst i) (subst_recv_vars \<sigma> (ls_post i))) False)) (q, r) c (q', r') \<longleftrightarrow>
    q = p_parent p \<and> q' = p_parent p \<and> (\<exists>k \<in> K. (\<forall>v. v \<noteq> d \<longrightarrow> r' v = r v) \<and> lookup D k = None \<and>
      acts [] r k (ls_pattern i) (now D k) (ls_guard i) (\<lambda>a. c = lift_event d k a) (moves D D' k (ls_dst i) (ls_post i)))"
proof (rule lifted_local[where vs = "[]", OF _ n dom])
  note w = starts[OF i]
  show "ls_pattern i \<in> set (local_patterns L)" using i by (simp add: local_patterns_def)
  show "guard_holds (Absent (PreVar d) (lift_key (RecvVar x) (ls_pattern i))) [x \<mapsto> global_value k vo] r \<longleftrightarrow> lookup D k = None"
    if "fits cs (ls_pattern i) vo" for k vo by (rule here(1)[OF lift_key_value[OF that]])
  show pre: "holds_inst (the (r d)) k (now D k) (set [])" for k by (simp add: holds_inst_def)
  show "pattern_scoped [] (ls_pattern i)" "scoped (recv_vars_of (ls_pattern i)) [] [] (ls_guard i)" using w by blast+
  have s: "scoped (recv_vars_of (ls_pattern i)) [] (state_vars (l_states L) (ls_dst i)) (ls_post i)" using w by blast
  show "denotes_post (put_inst d (lift_key (RecvVar x) (ls_pattern i)) (ls_dst i) (subst_recv_vars (fst (lift_field (localize d (lift_key (RecvVar x) (ls_pattern i))) (RecvVar x) (ls_pattern i))) (ls_post i)))
      [x \<mapsto> global_value k vo] r r' \<longleftrightarrow> moves D D' k (ls_dst i) (ls_post i) (received (ls_pattern i) vo)" if "fits cs (ls_pattern i) vo" for k vo
    unfolding put_post[where r = r and r' = r', OF plain_reads[OF that] pre s] here(6) D(1) D'(1) option.sel ..
  show "fits cs (ls_pattern i) vo" if "lookup D k = None" "sent (ls_pattern i) (now D k) vo" "pattern_field (inner_pattern (ls_pattern i)) \<noteq> None"
    "recv_vars_of (ls_pattern i) = []" for k vo using w that(2-) unfolding here(3)[OF that(1)] by blast
qed

lemma edge_fires:
  assumes i: "i \<in> set (l_edges L)" and n: "apart w (e_pattern i)"
  shows "fires N (lifted sts (make_liftable_edge j p cons (e_name i) (e_pattern i) (e_guard i)
      (\<lambda>k. AtLocal (PreVar d) k (e_src i)) (\<lambda>k \<sigma>. put_inst d k (e_dst i) (subst_recv_vars \<sigma> (e_post i))) keeps)) (q, r) c (q', r') \<longleftrightarrow>
    q = p_parent p \<and> q' = p_parent p \<and> (\<exists>k \<in> K. (\<forall>v. v \<noteq> d \<longrightarrow> r' v = r v) \<and> (\<exists>u. lookup D k = Some (pair (state_value (e_src i)) u)) \<and>
      acts [] r k (e_pattern i) (now D k) (e_guard i) (\<lambda>a. c = lift_event d k a) (moves D D' k (e_dst i) (e_post i)))"
proof (rule lifted_local[where vs = "state_vars (l_states L) (e_src i)", OF _ n dom])
  note w = edges[OF i]
  show "e_pattern i \<in> set (local_patterns L)" using i by (simp add: local_patterns_def)
  show "guard_holds (AtLocal (PreVar d) (lift_key (RecvVar x) (e_pattern i)) (e_src i)) [x \<mapsto> global_value k vo] r \<longleftrightarrow>
      (\<exists>u. lookup D k = Some (pair (state_value (e_src i)) u))" if "fits cs (e_pattern i) vo" for k vo by (rule here(2)[OF lift_key_value[OF that]])
  show pre: "holds_inst (the (r d)) k (now D k) (set (state_vars (l_states L) (e_src i)))" if "\<exists>u. lookup D k = Some (pair (state_value (e_src i)) u)" for k
    by (rule here(5)[OF that])
  show "pattern_scoped (state_vars (l_states L) (e_src i)) (e_pattern i)"
    "scoped (recv_vars_of (e_pattern i)) (state_vars (l_states L) (e_src i)) [] (e_guard i)" using w by blast+
  have s: "scoped (recv_vars_of (e_pattern i)) (state_vars (l_states L) (e_src i)) (state_vars (l_states L) (e_dst i)) (e_post i)" using w by blast
  show "denotes_post (put_inst d (lift_key (RecvVar x) (e_pattern i)) (e_dst i) (subst_recv_vars (fst (lift_field (localize d (lift_key (RecvVar x) (e_pattern i))) (RecvVar x) (e_pattern i))) (e_post i)))
      [x \<mapsto> global_value k vo] r r' \<longleftrightarrow> moves D D' k (e_dst i) (e_post i) (received (e_pattern i) vo)"
    if "fits cs (e_pattern i) vo" "\<exists>u. lookup D k = Some (pair (state_value (e_src i)) u)" for k vo
    unfolding put_post[where r = r and r' = r', OF plain_reads[OF that(1)] pre[OF that(2)] s] here(6) D(1) D'(1) option.sel ..
  show "fits cs (e_pattern i) vo" if "\<exists>u. lookup D k = Some (pair (state_value (e_src i)) u)" "sent (e_pattern i) (now D k) vo"
    "pattern_field (inner_pattern (e_pattern i)) \<noteq> None" "recv_vars_of (e_pattern i) = []" for k vo
    using w that(2-) here(4)[OF that(1)] by blast
qed

lemma end_fires:
  assumes i: "i \<in> set (l_ends L)" and n: "apart w (le_pattern i)"
  shows "fires N (lifted sts (make_liftable_edge j p cons (le_name i) (le_pattern i) (le_guard i)
      (\<lambda>k. AtLocal (PreVar d) k (le_src i)) (\<lambda>k \<sigma>. remove_inst d k) False)) (q, r) c (q', r') \<longleftrightarrow>
    q = p_parent p \<and> q' = p_parent p \<and> (\<exists>k \<in> K. (\<forall>v. v \<noteq> d \<longrightarrow> r' v = r v) \<and> (\<exists>u. lookup D k = Some (pair (state_value (le_src i)) u)) \<and>
      acts [] r k (le_pattern i) (now D k) (le_guard i) (\<lambda>a. c = lift_event d k a) (\<lambda>m. lookup D' k = None \<and> (\<forall>i. i \<noteq> k \<longrightarrow> lookup D' i = lookup D i)))"
proof (rule lifted_local[where vs = "state_vars (l_states L) (le_src i)", OF _ n dom])
  note w = ends[OF i]
  show "le_pattern i \<in> set (local_patterns L)" using i by (simp add: local_patterns_def)
  show "guard_holds (AtLocal (PreVar d) (lift_key (RecvVar x) (le_pattern i)) (le_src i)) [x \<mapsto> global_value k vo] r \<longleftrightarrow>
      (\<exists>u. lookup D k = Some (pair (state_value (le_src i)) u))" if "fits cs (le_pattern i) vo" for k vo by (rule here(2)[OF lift_key_value[OF that]])
  show "holds_inst (the (r d)) k (now D k) (set (state_vars (l_states L) (le_src i)))" if "\<exists>u. lookup D k = Some (pair (state_value (le_src i)) u)" for k
    by (rule here(5)[OF that])
  show "pattern_scoped (state_vars (l_states L) (le_src i)) (le_pattern i)"
    "scoped (recv_vars_of (le_pattern i)) (state_vars (l_states L) (le_src i)) [] (le_guard i)" using w by blast+
  show "denotes_post (remove_inst d (lift_key (RecvVar x) (le_pattern i))) [x \<mapsto> global_value k vo] r r' \<longleftrightarrow>
      lookup D' k = None \<and> (\<forall>i. i \<noteq> k \<longrightarrow> lookup D' i = lookup D i)" if "fits cs (le_pattern i) vo" for k vo
    unfolding remove_post[OF plain_reads[OF that]] D(1) D'(1) option.sel ..
  show "fits cs (le_pattern i) vo" if "\<exists>u. lookup D k = Some (pair (state_value (le_src i)) u)" "sent (le_pattern i) (now D k) vo"
    "pattern_field (inner_pattern (le_pattern i)) \<noteq> None" "recv_vars_of (le_pattern i) = []" for k vo
    using w that(2-) here(4)[OF that(1)] by blast
qed

lemma gens_fire:
  "(\<exists>g \<in> set gens. apart w (g_pattern g) \<and> fires N (lifted sts g) (q, r) c (q', r')) \<longleftrightarrow>
   q = p_parent p \<and> q' = p_parent p \<and> (\<exists>k a. a \<noteq> event.Tick \<and> apart_event w a \<and> c = lift_event d k a \<and>
     local_step L (permits [] r k) (inst L D k) a (inst L D' k) \<and> (\<forall>i. i \<noteq> k \<longrightarrow> lookup D' i = lookup D i) \<and> (\<forall>v. v \<noteq> d \<longrightarrow> r' v = r v))"
proof -
  let ?F = "\<lambda>g. apart w (g_pattern g) \<and> fires N (lifted sts g) (q, r) c (q', r')"
  let ?s = "\<lambda>i. make_liftable_edge j p cons (ls_name i) (ls_pattern i) (ls_guard i) (\<lambda>k. Absent (PreVar d) k) (\<lambda>k \<sigma>. put_inst d k (ls_dst i) (subst_recv_vars \<sigma> (ls_post i))) False"
  let ?e = "\<lambda>i. make_liftable_edge j p cons (e_name i) (e_pattern i) (e_guard i) (\<lambda>k. AtLocal (PreVar d) k (e_src i)) (\<lambda>k \<sigma>. put_inst d k (e_dst i) (subst_recv_vars \<sigma> (e_post i))) (e_src i = e_dst i \<and> e_writes i = [])"
  let ?n = "\<lambda>i. make_liftable_edge j p cons (le_name i) (le_pattern i) (le_guard i) (\<lambda>k. AtLocal (PreVar d) k (le_src i)) (\<lambda>k \<sigma>. remove_inst d k) False"
  have loc: "g_pattern (?s i) = ls_pattern i" "g_pattern (?e i') = e_pattern i'" "g_pattern (?n i'') = le_pattern i''" for i i' i'' by (simp_all add: make_liftable_edge_def Let_def)
  have pr: "i \<in> set (l_starts L) \<Longrightarrow> proper (ls_pattern i)" "i' \<in> set (l_edges L) \<Longrightarrow> proper (e_pattern i')" "i'' \<in> set (l_ends L) \<Longrightarrow> proper (le_pattern i'')" for i i' i''
    by (rule patterns, simp add: local_patterns_def)+
  let ?A = "\<lambda>k a. apart_event w a \<and> c = lift_event d k a"
  have F: "i \<in> set (l_starts L) \<Longrightarrow> ?F (?s i) \<longleftrightarrow> q = p_parent p \<and> q' = p_parent p \<and> (\<exists>k \<in> K. (\<forall>v. v \<noteq> d \<longrightarrow> r' v = r v) \<and> lookup D k = None \<and>
        acts [] r k (ls_pattern i) (now D k) (ls_guard i) (?A k) (moves D D' k (ls_dst i) (ls_post i)))"
    "i' \<in> set (l_edges L) \<Longrightarrow> ?F (?e i') \<longleftrightarrow> q = p_parent p \<and> q' = p_parent p \<and> (\<exists>k \<in> K. (\<forall>v. v \<noteq> d \<longrightarrow> r' v = r v) \<and> (\<exists>u. lookup D k = Some (pair (state_value (e_src i')) u)) \<and>
        acts [] r k (e_pattern i') (now D k) (e_guard i') (?A k) (moves D D' k (e_dst i') (e_post i')))"
    "i'' \<in> set (l_ends L) \<Longrightarrow> ?F (?n i'') \<longleftrightarrow> q = p_parent p \<and> q' = p_parent p \<and> (\<exists>k \<in> K. (\<forall>v. v \<noteq> d \<longrightarrow> r' v = r v) \<and> (\<exists>u. lookup D k = Some (pair (state_value (le_src i'')) u)) \<and>
        acts [] r k (le_pattern i'') (now D k) (le_guard i'') (?A k) (\<lambda>m. lookup D' k = None \<and> (\<forall>i. i \<noteq> k \<longrightarrow> lookup D' i = lookup D i)))" for i i' i''
    subgoal unfolding loc acts_apart[OF pr(1)] by (cases "apart w (ls_pattern i)", simp only: start_fires simp_thms, simp)
    subgoal unfolding loc acts_apart[OF pr(2)] by (cases "apart w (e_pattern i')", simp only: edge_fires simp_thms, simp)
    subgoal unfolding loc acts_apart[OF pr(3)] by (cases "apart w (le_pattern i'')", simp only: end_fires simp_thms, simp)
    done
  have pull: "(\<exists>i \<in> X. A \<and> A' \<and> (\<exists>k \<in> K. V \<and> P k \<and> R i k)) \<or> (\<exists>i \<in> Y. A \<and> A' \<and> (\<exists>k \<in> K. V \<and> P' i k \<and> R' i k)) \<or> (\<exists>i \<in> Z. A \<and> A' \<and> (\<exists>k \<in> K. V \<and> P'' i k \<and> R'' i k)) \<longleftrightarrow>
      A \<and> A' \<and> (\<exists>k. V \<and> (k \<in> K \<and> ((\<exists>i \<in> X. P k \<and> R i k) \<or> (\<exists>i \<in> Y. P' i k \<and> R' i k) \<or> (\<exists>i \<in> Z. P'' i k \<and> R'' i k))))"
    for X :: "'x set" and Y :: "'y set" and Z :: "'z set" and A A' V P P' P'' R R' R'' by blast
  have "(\<exists>g \<in> set gens. ?F g) \<longleftrightarrow> (\<exists>i \<in> set (l_starts L). ?F (?s i)) \<or> (\<exists>i \<in> set (l_edges L). ?F (?e i)) \<or> (\<exists>i \<in> set (l_ends L). ?F (?n i))"
    unfolding liftable_edges_def Let_def by (simp only: set_append set_map bex_Un bex_simps(7))
  also have "\<dots> \<longleftrightarrow> q = p_parent p \<and> q' = p_parent p \<and> (\<exists>k. (\<forall>v. v \<noteq> d \<longrightarrow> r' v = r v) \<and>
      (\<exists>a. a \<noteq> event.Tick \<and> ?A k a \<and> local_step L (permits [] r k) (inst L D k) a (inst L D' k) \<and> (\<forall>i. i \<noteq> k \<longrightarrow> lookup D' i = lookup D i)))"
    unfolding here(7) 
    by (rule trans[OF _ pull], rule arg_cong2[where f = "(\<or>)"], rule bex_cong[OF refl], erule F(1), rule arg_cong2[where f = "(\<or>)"], rule bex_cong[OF refl], erule F(2), rule bex_cong[OF refl], erule F(3))
  also have "\<dots> \<longleftrightarrow> q = p_parent p \<and> q' = p_parent p \<and> (\<exists>k a. a \<noteq> event.Tick \<and> apart_event w a \<and> c = lift_event d k a \<and>
     local_step L (permits [] r k) (inst L D k) a (inst L D' k) \<and> (\<forall>i. i \<noteq> k \<longrightarrow> lookup D' i = lookup D i) \<and> (\<forall>v. v \<noteq> d \<longrightarrow> r' v = r v))" by blast
  finally show ?thesis .
qed

end

end

(* 対象の Promotion と、その結果 N：図 M は、親の状態の辞書を動かす1つの promote p をもち、sync をもたない。局所の図 L は promote をもたない。
   仮定は、内部表現の不変条件と、文字列が指しうる名前と、イベントパターンの値がチャネルの型の値であることである。
   辞書の型は、局所の状態 ID の型 Q とレコードの型 I の組を値にもつ。I の値は、局所の状態のどの状態変数の値も表せる。 *)
locale ist_promote = ist_local denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post
    denotes is_true pair state_value member_value lookup p L Q I "map fst (st_vars st0)" "map (\<lambda>(f, g). (p_id_param p, [], f, g)) (p_constrains p)" "\<lambda>_ _. []"
  for denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of denotes_post
    and denotes is_true pair state_value member_value lookup and p L Q I st0 +
  fixes M N :: ir and j :: state_id
  assumes ok: "promote_all M = Ok N"
    and one: "ir_promotes M = [(j, p)]" "ir_syncs M = []" "p_ir p = Some L" "l_promotes L = []" "l_syncs L = []"
    and ids: "distinct (map fst (ir_states M))" "p_parent p \<noteq> j" "(p_parent p, st0) \<in> set (ir_states M)" "distinct (map fst (l_states L))"
    and vars0: "distinct (map fst (st_vars st0))" "(p_dict p, TyDict (p_id_type p) (TyTuple Q I)) \<in> set (st_vars st0)"
    and hand: "receives_declared M"
begin

abbreviation "cons \<equiv> map (\<lambda>(f, g). (x, [] :: (dict_name \<times> string) list, f, g)) (p_constrains p)"

lemma flat: "promote_all_local L = Ok L"
  by (rule promote_all_local_flat[OF one(4,5)])

lemma parent_state: "map_of (ir_states M) (p_parent p) = Some st0" "state_vars (ir_states M) (p_parent p) = map fst (st_vars st0)"
  using ids(1,3) by (simp_all add: state_vars_def)

(* 親の状態の状態変数の値は、辞書の値をもつ。 *)
lemma parent_vars:
  assumes "(p_parent p, r) \<in> states_of N" and s: "set (ir_states N) \<subseteq> set (ir_states M)"
  shows "dom r = set (state_vars (ir_states M) (p_parent p))"
    "\<exists>D. r d = Some D \<and> D \<in> denotes_type (TyDict (p_id_type p) (TyTuple Q I))"
proof -
  from assms(1) obtain st where st: "(p_parent p, st) \<in> set (ir_states N)" "dom r = fst ` set (st_vars st)"
    "\<forall>(y, t) \<in> set (st_vars st). \<exists>v \<in> denotes_type t. r y = Some v" unfolding ir_model_base.StateSpace_def by auto
  have "st = st0" using st(1) s ids(1,3) by (metis map_of_is_SomeI option.inject subsetD)
  with st vars0(2) show "dom r = set (state_vars (ir_states M) (p_parent p))"
    "\<exists>D. r d = Some D \<and> D \<in> denotes_type (TyDict (p_id_type p) (TyTuple Q I))" unfolding parent_state by auto
qed

section \<open>promote_all の結果\<close>

lemma result:
  "ir_states N = filter (\<lambda>(i, s). i \<noteq> j) (ir_states M)"
  "ir_edges N = ir_edges M @ map (avoid_recv_var_capture (ir_states M) \<circ> lifted (ir_states M)) (liftable_edges j p cons L)"
  "ir_start N = ir_start M" "ir_ends N = ir_ends M"
  "\<exists>CH. ir_channels N = merge_channels (ir_channels M) CH \<and> common_channels_have_same_type (ir_channels M) CH \<and> (\<forall>(c, t) \<in> set CH. \<forall>(c', t') \<in> set CH. c = c' \<longrightarrow> t = t') \<and>
        set CH = (\<Union>ev \<in> set (local_patterns L). set (lift_channel d (p_id_type p) cs ev))"
proof -
  let ?ps = "[(j, p)]"
  let ?CH = "dict_unsynced_channels ?ps (\<lambda>c. False) d"
  have w: "promote_with_local_ir p (Some L) = p" using one(3) by (cases p) (simp add: promote_with_local_ir_def)
  have dm: "dict_local_ir ?ps d = Some L" by (simp add: dict_local_ir_def one(3))
  have dc: "dict_constrains ?ps d = cons" by (simp add: dict_constrains_def other_dict_id_params_def)
  have pl: "concat (map (\<lambda>g. if case pattern_name (g_pattern g) of None \<Rightarrow> True | Some c \<Rightarrow> \<not> (\<exists>(c', ds) \<in> set []. c' = c \<and> d \<in> set ds) then [f g] else []) gs) = map f gs"
    for f :: "liftable_edge \<Rightarrow> 'z" and gs by (induction gs) (simp_all split: option.split)
  from ok obtain sts chs es where core: "promote (ir_states M) (ir_channels M) (original_fieldless_names M) ?ps [] = Ok (sts, chs, es)"
    and N: "N = M\<lparr>ir_states := sts, ir_channels := chs, ir_edges := ir_edges M @ es, ir_promotes := [], ir_syncs := []\<rparr>"
    unfolding promote_all_def by (auto simp: one flat w Let_def split: result.splits)
  have "sts = filter (\<lambda>(i, s). i \<noteq> j) (ir_states M) \<and> chs = merge_channels (ir_channels M) (remdups ?CH) \<and>
        es = map (avoid_recv_var_capture (ir_states M)) (map (keep_vars_except_dicts (ir_states M)) (map (\<lambda>g. ([g_dict g], lift_unsynced_edge g)) (liftable_edges j p cons L))) \<and>
        common_channels_have_same_type (ir_channels M) ?CH \<and> (\<forall>(c, t) \<in> set ?CH. \<forall>(c', t') \<in> set ?CH. c = c' \<longrightarrow> t = t')"
    using core unfolding promote_def Let_def
    by (simp add: dm dc one(3) sync_error_def pl split: if_split_asm)
  note f = this
  have e: "map (avoid_recv_var_capture (ir_states M)) (map (keep_vars_except_dicts (ir_states M)) (map (\<lambda>g. ([g_dict g], lift_unsynced_edge g)) (liftable_edges j p cons L))) =
      map (avoid_recv_var_capture (ir_states M) \<circ> lifted (ir_states M)) (liftable_edges j p cons L)" by (simp add: lifted_def)
  show "ir_states N = filter (\<lambda>(i, s). i \<noteq> j) (ir_states M)" "ir_start N = ir_start M" "ir_ends N = ir_ends M"
    "ir_edges N = ir_edges M @ map (avoid_recv_var_capture (ir_states M) \<circ> lifted (ir_states M)) (liftable_edges j p cons L)"
    using f unfolding N e by simp_all
  have "set ?CH = (\<Union>ev \<in> set (local_patterns L). set (lift_channel d (p_id_type p) cs ev))"
    unfolding dict_unsynced_channels_def dm by (auto simp: dict_key_ty_def split: option.splits)
  thus "\<exists>CH. ir_channels N = merge_channels (ir_channels M) CH \<and> common_channels_have_same_type (ir_channels M) CH \<and> (\<forall>(c, t) \<in> set CH. \<forall>(c', t') \<in> set CH. c = c' \<longrightarrow> t = t') \<and>
        set CH = (\<Union>ev \<in> set (local_patterns L). set (lift_channel d (p_id_type p) cs ev))"
    using f unfolding N by (intro exI[of _ "remdups ?CH"]) (simp add: common_channels_have_same_type_def)
qed

(* 持ち上げたイベントパターンのチャネルの型の値は、大局の値のすべてである。 *)
lemma lifted_channel:
  assumes ev: "ev \<in> set (local_patterns L)"
  shows "carries (ir_channels N) (lift_name d ev) u \<longleftrightarrow> (\<exists>k \<in> K. \<exists>vo. fits cs ev vo \<and> u = global_value k vo)"
proof -
  from result(5) obtain CH where CH: "ir_channels N = merge_channels (ir_channels M) CH" "common_channels_have_same_type (ir_channels M) CH"
    "\<forall>(c, t) \<in> set CH. \<forall>(c', t') \<in> set CH. c = c' \<longrightarrow> t = t'"
    "set CH = (\<Union>ev \<in> set (local_patterns L). set (lift_channel d (p_id_type p) cs ev))" by blast
  have m: "(lift_name d ev, lifted_type ev) \<in> set CH" unfolding CH(4) by (rule UN_I[OF ev]) (simp add: lift_channel_type[OF ev])
  show ?thesis by (rule lifted_type_values[OF ev]) (unfold CH(1), rule merged_channel[OF CH(2,3) m])
qed

sublocale ist_dict denotes_type denotes_literal denotes_send denotes_leaf tree_of denotes_post
    denotes is_true pair state_value member_value lookup p L Q I "map fst (st_vars st0)" cons "\<lambda>_ _. []" N "ir_states M" j "\<lambda>_. True"
  by unfold_locales (rule lifted_channel, assumption, rule refl)

section \<open>主定理\<close>

(* promote_all が作る図の遷移は、もとの図の遷移か、辞書の1つのキーのインスタンスが起こす、局所の図の遷移である。
   後者は、親の状態で起こり、キー k の局所のイベント a を大局のイベントとし、constrain が許すものに限る。 *)
theorem promote_all_step:
  assumes t: "(q, r) \<in> states_of N" "(q', r') \<in> states_of N"
  shows "denotes_step N (q, r) c (q', r') \<longleftrightarrow> denotes_step M (q, r) c (q', r') \<or>
    q = p_parent p \<and> q' = p_parent p \<and> (\<exists>k a. a \<noteq> event.Tick \<and> c = lift_event d k a \<and> frame r r' k \<and>
      local_step L (permits [] r k) (inst L (the (r d)) k) a (inst L (the (r' d)) k))"
proof -
  have sub: "set (ir_states N) \<subseteq> set (ir_states M)" unfolding result(1) by auto
  have "states_of N \<subseteq> states_of M" unfolding ir_model_base.StateSpace_def using sub by blast
  hence t': "(q', r') \<in> states_of M" using t(2) by blast
  have av: "fires N (avoid_recv_var_capture sts e) s c s' = fires N e s c s'" for sts e s s' unfolding fires_def avoid_ends avoid_events ..
  from result(5) obtain CH where ch: "ir_channels N = merge_channels (ir_channels M) CH" by blast
  have h: "fires N i s c s' = fires M i s c s'" if "i \<in> set (ir_edges M)" for i s s' unfolding fires_def hand_events[OF hand that ch] ..
  have "denotes_step N (q, r) c (q', r') \<longleftrightarrow> (\<exists>i \<in> set (ir_edges M). fires M i (q, r) c (q', r')) \<or> (\<exists>g \<in> set gens. fires N (lifted (ir_states M) g) (q, r) c (q', r'))"
    unfolding step_fires result(2) using t(2) h by (simp add: bex_Un av)
  also have "(\<exists>i \<in> set (ir_edges M). fires M i (q, r) c (q', r')) \<longleftrightarrow> denotes_step M (q, r) c (q', r')" unfolding step_fires using t' by blast
  also have "(\<exists>g \<in> set gens. fires N (lifted (ir_states M) g) (q, r) c (q', r')) \<longleftrightarrow>
    q = p_parent p \<and> q' = p_parent p \<and> (\<exists>k a. a \<noteq> event.Tick \<and> c = lift_event d k a \<and> frame r r' k \<and>
      local_step L (permits [] r k) (inst L (the (r d)) k) a (inst L (the (r' d)) k))"
  proof (cases "q = p_parent p \<and> q' = p_parent p")
    case True
    from parent_vars(1)[OF _ sub] t True have d: "dom r = set (state_vars (ir_states M) (p_parent p))" "dom r' = set (state_vars (ir_states M) (p_parent p))" by blast+
    from parent_vars(2)[OF _ sub] t True obtain D D' where D: "r d = Some D" "D \<in> denotes_type (TyDict (p_id_type p) (TyTuple Q I))"
      "r' d = Some D'" "D' \<in> denotes_type (TyDict (p_id_type p) (TyTuple Q I))" by blast
    show ?thesis using gens_fire[OF d D] unfolding frame_def D(1,3) option.sel by (simp add: apart_all) blast
  next
    case False
    have "e_src (lifted (ir_states M) g) = p_parent p \<and> e_dst (lifted (ir_states M) g) = p_parent p" if "g \<in> set gens" for g
      using that by (auto simp: lifted_def keep_vars_except_dicts_def lift_unsynced_edge_def liftable_edges_def make_liftable_edge_def Let_def split: prod.split)
    hence "\<not> fires N (lifted (ir_states M) g) (q, r) c (q', r')" if "g \<in> set gens" for g using that False unfolding fires_def by auto
    thus ?thesis using False by blast
  qed
  finally show ?thesis .
qed

lemma promote_all_init_term: "denotes_term N = denotes_term M" "ir_start N = ir_start M"
  using result(3,4) unfolding fun_eq_iff denotes_term_def by simp_all

section \<open>Promotion の演算子との対応\<close>

(* 健全性：promote_all が加えた遷移は、Promotion の演算子の遷移である。 *)
theorem promote_all_sound:
  assumes "(q, r) \<in> states_of N" "(q', r') \<in> states_of N" "denotes_step N (q, r) c (q', r')" "\<not> denotes_step M (q, r) c (q', r')"
  shows "\<exists>b. c = map_event named_event b \<and> lts_promote (local_step L (\<lambda>_ _. True)) (instances r) b (instances r')"
proof -
  from promote_all_step[OF assms(1,2), of c] assms(3,4) obtain k a where k: "a \<noteq> event.Tick" "c = lift_event d k a" "frame r r' k"
    "local_step L (permits [] r k) (instances r k) a (instances r' k)" unfolding instances_def by blast
  have "lts_promote (local_step L (\<lambda>_ _. True)) (instances r) (at_key k a) (instances r')"
    unfolding lts_promote_def using k(1) local_step_mono[OF k(4)] instances_frame[OF k(3)] by blast
  thus ?thesis using k(2) unfolding lift_at_key by blast
qed

(* 辞書のキー k のインスタンスを、局所の図のどの状態にも、[*] にも置き換えられる。 *)
lemma replace_instance:
  assumes t: "(p_parent p, r) \<in> states_of N" and k: "k \<in> K" and g: "\<And>s. g = Some s \<Longrightarrow> s \<in> states_of (diagram L)"
  shows "\<exists>r'. (p_parent p, r') \<in> states_of N \<and> frame r r' k \<and> instances r' = (instances r)(k := g)"
proof -
  have sub: "set (ir_states N) \<subseteq> set (ir_states M)" unfolding result(1) by auto
  let ?T = "TyDict (p_id_type p) (TyTuple Q I)"
  from parent_vars(2)[OF t sub] obtain D where D: "r d = Some D" "D \<in> denotes_type ?T" by blast
  from replace_entry[OF D(2) k g] obtain D' where D': "D' \<in> denotes_type ?T" "\<And>i. i \<noteq> k \<Longrightarrow> lookup D' i = lookup D i" "inst L D' k = g" by blast
  let ?r = "r(d \<mapsto> D')"
  have f: "frame r ?r k" unfolding frame_def by (simp add: D(1) D'(2))
  have "instances ?r k = g" unfolding instances_def using D'(3) by simp
  hence "instances ?r = (instances r)(k := g)" using instances_frame[OF f] by (intro ext) simp
  moreover have "(p_parent p, ?r) \<in> states_of N"
  proof -
    from t obtain st where st: "(p_parent p, st) \<in> set (ir_states N)" "dom r = fst ` set (st_vars st)"
      "\<forall>(y, t) \<in> set (st_vars st). \<exists>v \<in> denotes_type t. r y = Some v" unfolding ir_model_base.StateSpace_def by auto
    have e: "st = st0" using st(1) sub ids(1,3) by (metis map_of_is_SomeI option.inject subsetD)
    have dt: "t = ?T" if "(d, t) \<in> set (st_vars st0)" for t using that vars0 by (metis map_of_is_SomeI option.inject)
    have "\<exists>v \<in> denotes_type t. ?r y = Some v" if "(y, t) \<in> set (st_vars st)" for y t
    proof (cases "y = d")
      case True thus ?thesis using dt that D'(1) unfolding e by simp
    next
      case False thus ?thesis using st(3) that by auto
    qed
    moreover have "dom ?r = fst ` set (st_vars st)" using st(2) D(1) by auto
    ultimately show ?thesis unfolding ir_model_base.StateSpace_def using st(1) by blast
  qed
  ultimately show ?thesis using f by blast
qed

(* 完全性：型の値であるどのキーについても、constrain が許す局所の図の遷移は、大局の図で起こせる。 *)
theorem promote_all_complete:
  assumes t: "(p_parent p, r) \<in> states_of N" and k: "k \<in> K" and a: "a \<noteq> event.Tick"
    and st: "local_step L (permits [] r k) (instances r k) a g"
  shows "\<exists>r'. (p_parent p, r') \<in> states_of N \<and> instances r' = (instances r)(k := g) \<and>
              denotes_step N (p_parent p, r) (map_event named_event (at_key k a)) (p_parent p, r')"
proof -
  have "s \<in> states_of (diagram L)" if "g = Some s" for s using st unfolding that by (cases "instances r k") simp_all
  from replace_instance[OF t k this] obtain r' where r': "(p_parent p, r') \<in> states_of N" "frame r r' k" "instances r' = (instances r)(k := g)" by blast
  have "local_step L (permits [] r k) (inst L (the (r d)) k) a (inst L (the (r' d)) k)" using st r'(3) unfolding instances_def by (metis fun_upd_same)
  hence "denotes_step N (p_parent p, r) (lift_event d k a) (p_parent p, r')" using promote_all_step[OF t r'(1)] a r'(2) by blast
  thus ?thesis using r' unfolding lift_at_key by blast
qed

(* constrain の代数的性質。constrain が許すか否かは、局所の図の辺のイベントパターンの形によらず、辺が表すイベント a だけで決まる。
   したがって、promote_all が加える遷移は、constrain がないときの遷移のうち、イベント・キー・大局の状態変数の値についての条件を満たすものである。 *)

(* 辞書のすべての constrain が、キー k のインスタンスのイベント a を許すとき真。 *)
definition permits_event :: "'v env \<Rightarrow> 'v \<Rightarrow> (chan_name \<times> 'v option) event \<Rightarrow> bool" where
  "permits_event r k a \<longleftrightarrow> (\<forall>(a', ys, f, g) \<in> set cons. allows_event ((map_of (dict_keys_by_id_param ys []))(a' \<mapsto> k)) r f g a)"

lemma permits_by_event: "(a, m) \<in> events_of D ev u \<Longrightarrow> permits [] r k ev (field_of a) \<longleftrightarrow> permits_event r k a"
  unfolding permits_def permits_event_def by (simp add: allows_by_event)

theorem promote_all_constrained:
  assumes t: "(q, r) \<in> states_of N" "(q', r') \<in> states_of N"
  shows "denotes_step N (q, r) c (q', r') \<longleftrightarrow> denotes_step M (q, r) c (q', r') \<or>
    q = p_parent p \<and> q' = p_parent p \<and> (\<exists>k a. a \<noteq> event.Tick \<and> c = lift_event d k a \<and> frame r r' k \<and>
      permits_event r k a \<and> local_step L (\<lambda>_ _. True) (instances r k) a (instances r' k))"
proof -
  have "local_step L (permits [] r k) g a g' \<longleftrightarrow> permits_event r k a \<and> local_step L (\<lambda>_ _. True) g a g'" for k a g g'
    by (rule local_step_event) (rule permits_by_event)
  thus ?thesis unfolding promote_all_step[OF t] instances_def by simp
qed

(* すべてのイベントを許す constrain は、constrain がないことと同じである。ガードがつねに真の constrain は、すべてのイベントを許す。 *)
corollary promote_all_true:
  assumes t: "(q, r) \<in> states_of N" "(q', r') \<in> states_of N" and g: "\<And>a ys f g m. (a, ys, f, g) \<in> set cons \<Longrightarrow> guard_holds g m r"
  shows "denotes_step N (q, r) c (q', r') \<longleftrightarrow> denotes_step M (q, r) c (q', r') \<or>
    q = p_parent p \<and> q' = p_parent p \<and> (\<exists>k a. a \<noteq> event.Tick \<and> c = lift_event d k a \<and> frame r r' k \<and>
      local_step L (\<lambda>_ _. True) (instances r k) a (instances r' k))"
proof -
  have "allows_event m r f g a" if "\<And>m. guard_holds g m r" for m f g a using that by (cases "(m, r, f, g, a)" rule: allows_event.cases) simp_all
  hence "permits_event r k a" for k a unfolding permits_event_def using g by blast
  thus ?thesis unfolding promote_all_constrained[OF t] by simp
qed

(* どのイベントも許さない constrain があるとき、promote_all は、もとの図に遷移を加えない。 *)
corollary promote_all_false:
  assumes t: "(q, r) \<in> states_of N" "(q', r') \<in> states_of N"
    and f: "\<And>k a s s'. local_step L (\<lambda>_ _. True) s a s' \<Longrightarrow> \<not> permits_event r k a"
  shows "denotes_step N (q, r) c (q', r') \<longleftrightarrow> denotes_step M (q, r) c (q', r')"
  unfolding promote_all_constrained[OF t] using f by blast

(* ガードがつねに偽の CBind は、そのチャネルのどのイベントも許さない。 *)
lemma never_permits: "(a, ys, CBind c q, g) \<in> set cons \<Longrightarrow> (\<And>m. \<not> guard_holds g m r) \<Longrightarrow> \<not> permits_event r k (Visible (c, Some v))"
  unfolding permits_event_def by fastforce

(* constrain のない Promotion では、Promotion の演算子の遷移は、どれも大局の図で起こせる。 *)
corollary promote_all_complete_free:
  assumes "p_constrains p = []" "(p_parent p, r) \<in> states_of N" "k \<in> K" "a \<noteq> event.Tick"
    and st: "lts_promote (local_step L (\<lambda>_ _. True)) (instances r) (at_key k a) G"
  shows "\<exists>r'. (p_parent p, r') \<in> states_of N \<and> instances r' = G \<and>
              denotes_step N (p_parent p, r) (map_event named_event (at_key k a)) (p_parent p, r')"
proof -
  have c: "permits [] r k = (\<lambda>_ _. True)" unfolding permits_def unfolding assms(1) by (intro ext) simp
  note f = promote_frame[OF st assms(4)]
  have "G = (instances r)(k := G k)" by (rule ext) (simp add: f(2))
  thus ?thesis using promote_all_complete[OF assms(2-4), of "G k"] f(1) unfolding c by metis
qed

end

end
