(* The coin box and the customer of ../finite/examples.py and a panel, given as every part of
   MODEL_ja.md (Model_Spec), and proved to meet its soundness conditions by interpretation; the meaning of the coin box; and counterexamples.
   The three share one type of visible events, and each has its own type of states. *)
theory Model_Examples imports Model_Proofs begin

(* What emit writes once for the models it is given: one constructor per event and channel, whose argument has the type
   the diagram declares for the channel's field. The fields of coin and lamp have different types. *)
datatype ev = coin nat | vend | lamp bool


(* The coin box. *)
datatype loc = Idle | Done
datatype edge = EStart | ECoin | EVend | ERefund | EEnd
type_synonym state = "loc \<times> nat"

definition cb_init_finite :: "state list" where "cb_init_finite = [(Idle, 0)]"
definition cb_init_infinite :: "state \<Rightarrow> bool" where "cb_init_infinite s \<longleftrightarrow> s = (Idle, 0)"

definition cb_state_id :: "state \<Rightarrow> state_id" where
  "cb_state_id s = (case fst s of Idle \<Rightarrow> ''idle'' | Done \<Rightarrow> ''done'')"

definition cb_edges :: "(state_id \<times> edge \<times> state_id option) list" where
  "cb_edges = [(''idle'', ECoin, Some ''idle''), (''idle'', EVend, Some ''done''),
               (''idle'', ERefund, Some ''idle''), (''done'', EEnd, None)]"

primrec cb_name :: "edge \<Rightarrow> edge_name" where
  "cb_name EStart = ''[*] --> idle : n' = 0''"
| "cb_name ECoin = ''idle --> idle : coin?x ; x > 0 and n + x <= 3 ; n' = n + x''"
| "cb_name EVend = ''idle --> done : vend ; n >= 2 ; n' = n - 2''"
| "cb_name ERefund = ''idle --> idle : tau ; n == 3 ; n' = 0''"
| "cb_name EEnd = ''done --> [*]''"

primrec cb_is_event :: "edge \<Rightarrow> state \<Rightarrow> ev event \<Rightarrow> bool" where
  "cb_is_event ECoin = (\<lambda>s b. \<exists>x. b = Visible (coin x))"
| "cb_is_event EVend = (\<lambda>s b. b = Visible vend)"
| "cb_is_event ERefund = (\<lambda>s b. b = Tau None)"
| "cb_is_event EEnd = (\<lambda>s b. b = Tick)"
| "cb_is_event EStart = (\<lambda>s b. True)"  (* 開始の辺はイベント判定子の事前条件を満たさないので、値は任意である。 *)

(* The input function of coin lists 1 and 2. *)
primrec cb_events :: "edge \<Rightarrow> state \<Rightarrow> ev event list" where
  "cb_events ECoin = (\<lambda>s. map (\<lambda>x. Visible (coin x)) [1, 2])"
| "cb_events EVend = (\<lambda>s. [Visible vend])"
| "cb_events ERefund = (\<lambda>s. [Tau None])"
| "cb_events EEnd = (\<lambda>s. [Tick])"
| "cb_events EStart = (\<lambda>s. [])"

(* The guard analyser: one value per leaf, the same number for every state and event of the edge. *)
primrec cb_leaves :: "edge \<Rightarrow> state \<Rightarrow> ev event \<Rightarrow> leaves" where
  "cb_leaves ECoin = (\<lambda>s b. case b of Visible (coin x) \<Rightarrow> [Some (0 < x), Some (snd s + x \<le> 3)] | _ \<Rightarrow> [])"
| "cb_leaves EVend = (\<lambda>s b. [Some (2 \<le> snd s)])"
| "cb_leaves ERefund = (\<lambda>s b. [Some (snd s = 3)])"
| "cb_leaves EEnd = (\<lambda>s b. [])"
| "cb_leaves EStart = (\<lambda>s b. [])"

primrec cb_tree :: "edge \<Rightarrow> gtree" where
  "cb_tree ECoin = Op (list_all id) [Leaf 0, Leaf 1]" | "cb_tree EVend = Leaf 0"
| "cb_tree ERefund = Leaf 0" | "cb_tree EEnd = Op (list_all id) []"
| "cb_tree EStart = Leaf 7"  (* 開始の辺はガード構造子の事前条件を満たさないので、葉の番号が leaves_numbered を満たさなくてもモデルである。 *)

primrec cb_guard :: "edge \<Rightarrow> state \<Rightarrow> ev event \<Rightarrow> bool" where
  "cb_guard ECoin = (\<lambda>s b. case b of Visible (coin x) \<Rightarrow> 0 < x \<and> snd s + x \<le> 3 | _ \<Rightarrow> False)"
| "cb_guard EVend = (\<lambda>s b. 2 \<le> snd s)"
| "cb_guard ERefund = (\<lambda>s b. snd s = 3)"
| "cb_guard EEnd = (\<lambda>s b. True)"
| "cb_guard EStart = (\<lambda>s b. True)"

primrec cb_trans_finite :: "edge \<Rightarrow> state \<Rightarrow> ev event \<Rightarrow> state list" where
  "cb_trans_finite ECoin = (\<lambda>s b. case b of Visible (coin x) \<Rightarrow> [(Idle, snd s + x)] | _ \<Rightarrow> [])"
| "cb_trans_finite EVend = (\<lambda>s b. [(Done, snd s - 2)])"
| "cb_trans_finite ERefund = (\<lambda>s b. [(Idle, 0)])"
| "cb_trans_finite EEnd = (\<lambda>s b. [])"
| "cb_trans_finite EStart = (\<lambda>s b. [])"

primrec cb_trans_infinite :: "edge \<Rightarrow> state \<Rightarrow> ev event \<Rightarrow> state \<Rightarrow> bool" where
  "cb_trans_infinite ECoin = (\<lambda>s b s'. case b of Visible (coin x) \<Rightarrow> s' = (Idle, snd s + x) | _ \<Rightarrow> False)"
| "cb_trans_infinite EVend = (\<lambda>s b s'. s' = (Done, snd s - 2))"
| "cb_trans_infinite ERefund = (\<lambda>s b s'. s' = (Idle, 0))"
| "cb_trans_infinite EEnd = (\<lambda>s b s'. False)"
| "cb_trans_infinite EStart = (\<lambda>s b s'. False)"

(* 辺のヒント：どの辺も n だけを読み、n だけを書き換える。終端の辺は何も読まず、何も書き換えない。 *)
definition cb_reads :: "edge \<Rightarrow> var_name list" where "cb_reads e = (if e = EEnd then [] else [''n''])"
definition cb_writes :: "edge \<Rightarrow> var_name list" where "cb_writes e = (if e = EEnd then [] else [''n''])"

(* The edges that leave each state. *)
lemma cb_out: "(cb_state_id s, e, q) \<in> set cb_edges \<longleftrightarrow>
    (fst s = Idle \<and> (e = ECoin \<and> q = Some ''idle'' \<or> e = EVend \<and> q = Some ''done'' \<or> e = ERefund \<and> q = Some ''idle'')) \<or>
    (fst s = Done \<and> e = EEnd \<and> q = None)"
  by (cases "fst s") (auto simp: cb_state_id_def cb_edges_def)

(* 状態変数の読み取り：コインボックスの状態変数は、自然数の値をもつ n だけである。辞書はない。 *)
definition cb_var_of :: "state \<Rightarrow> var_name \<Rightarrow> nat option" where "cb_var_of s = [''n'' \<mapsto> snd s]"

lemma cb_state: "cb_state_id s1 = cb_state_id s2 \<Longrightarrow> cb_var_of s1 ''n'' = cb_var_of s2 ''n'' \<Longrightarrow> s1 = s2"
  by (cases s1; cases s2) (auto simp: cb_state_id_def cb_var_of_def split: loc.splits)

lemma cb_reads_same:
  assumes "cb_state_id s1 = cb_state_id s2" "\<And>x. x \<in> set (cb_reads e) \<Longrightarrow> cb_var_of s1 x = cb_var_of s2 x"
  shows "e = EEnd \<or> s1 = s2"
proof (cases "e = EEnd")
  case False then have "cb_var_of s1 ''n'' = cb_var_of s2 ''n''" using assms(2)[of "''n''"] by (simp add: cb_reads_def)
  then show ?thesis using cb_state[OF assms(1)] by blast
qed simp

interpretation coin_box_steps: model_both_steps
  cb_state_id cb_edges EStart cb_name cb_is_event cb_tree
  cb_init_finite cb_events cb_guard cb_leaves cb_trans_finite
  cb_init_infinite cb_guard cb_trans_infinite
  by unfold_locales
     (unfold cb_out, auto simp: cb_edges_def cb_state_id_def cb_init_finite_def cb_init_infinite_def)

lemma cb_vars: "model_vars cb_state_id cb_var_of (\<lambda>_. None)"
  by unfold_locales (metis cb_state, simp)

lemma cb_hints: "model_finite_hints cb_state_id cb_edges EStart cb_name cb_is_event UNIV cb_tree
  cb_events cb_guard cb_leaves cb_trans_finite cb_var_of cb_reads cb_writes"
proof (intro model_finite_hints.intro[OF coin_box_steps.model_finite_steps_axioms] model_finite_hints_axioms.intro)
  fix s e t b s' x
  assume "(cb_state_id s, e, Some t) \<in> set cb_edges" "x \<notin> set (cb_writes e)"
  then show "cb_var_of s x = cb_var_of s' x" by (auto simp: cb_out cb_writes_def cb_var_of_def)
next
  fix s1 s2 e q
  assume a: "(cb_state_id s1, e, q) \<in> set cb_edges" "cb_state_id s1 = cb_state_id s2" "\<And>x. x \<in> set (cb_reads e) \<Longrightarrow> cb_var_of s1 x = cb_var_of s2 x"
  have "e = EEnd \<or> s1 = s2" using a(2,3) by (rule cb_reads_same)
  then show "cb_is_event e s1 = cb_is_event e s2 \<and> set (cb_events e s1) = set (cb_events e s2)" by auto
next
  fix s1 s2 e q b
  assume a: "(cb_state_id s1, e, q) \<in> set cb_edges" "cb_state_id s1 = cb_state_id s2" "\<And>x. x \<in> set (cb_reads e) \<Longrightarrow> cb_var_of s1 x = cb_var_of s2 x"
  have "e = EEnd \<or> s1 = s2" using a(2,3) by (rule cb_reads_same)
  then show "cb_guard e s1 b = cb_guard e s2 b" "cb_leaves e s1 b = cb_leaves e s2 b" by auto
next
  fix s1 s2 e t b
  assume a: "(cb_state_id s1, e, Some t) \<in> set cb_edges" "cb_state_id s1 = cb_state_id s2" "\<And>x. x \<in> set (cb_reads e) \<Longrightarrow> cb_var_of s1 x = cb_var_of s2 x"
  have "s1 = s2" using cb_reads_same[OF a(2,3)] a(1) by (auto simp: cb_out)
  then show "(\<lambda>s'. map (cb_var_of s') (cb_writes e)) ` set (cb_trans_finite e s1 b) = (\<lambda>s'. map (cb_var_of s') (cb_writes e)) ` set (cb_trans_finite e s2 b)" by simp
qed

(* コインボックスは対称判定子をもたないので、対称変換は恒等だけで、置換子は空のリストを返す。 *)
interpretation coin_box: model_both
  cb_state_id cb_edges EStart cb_name cb_is_event cb_var_of "\<lambda>_. None" "\<lambda>_. None"
  cb_tree cb_init_finite cb_events cb_guard cb_leaves cb_trans_finite
  cb_reads cb_writes "{(id, id)}" "\<lambda>_. []" "\<lambda>_. [''n'']" "\<lambda>_. []" "\<lambda>_ _ _ _. None"
  cb_init_infinite cb_guard cb_trans_infinite
  by (intro model_both.intro model_finite.intro model_infinite.intro model_base.intro
        coin_box_steps.model_structure_axioms coin_box_steps.model_infinite_steps_axioms coin_box_steps.model_both_steps_axioms
        cb_vars cb_hints no_symmetry[OF coin_box_steps.model_finite_steps_axioms] no_dicts[OF cb_vars])
     (auto simp: cb_var_of_def)

(* ガードと遷移子の事前条件：辺のイベントでないイベントについてガード評価子・ガード解析子・遷移子が何を返しても、
   また、ガードが偽のイベントと終端の辺の ✓ について有限モードの遷移子が何を返しても、モデルである。 *)
definition lx_guard :: "edge \<Rightarrow> state \<Rightarrow> ev event \<Rightarrow> bool" where
  "lx_guard e s b = (if cb_is_event e s b then cb_guard e s b else True)"
definition lx_leaves :: "edge \<Rightarrow> state \<Rightarrow> ev event \<Rightarrow> leaves" where
  "lx_leaves e s b = (if cb_is_event e s b then cb_leaves e s b else [Some True, Some False, Some True])"
definition lx_trans :: "edge \<Rightarrow> state \<Rightarrow> ev event \<Rightarrow> state list" where
  "lx_trans e s b = (if cb_is_event e s b \<and> cb_guard e s b \<and> e \<noteq> EEnd then cb_trans_finite e s b else [(Done, snd s + 1)])"

interpretation coin_box_lax: model_both_steps
  cb_state_id cb_edges EStart cb_name cb_is_event cb_tree
  cb_init_finite cb_events lx_guard lx_leaves lx_trans
  cb_init_infinite cb_guard cb_trans_infinite
  by unfold_locales
     (unfold cb_out lx_guard_def lx_leaves_def lx_trans_def,
      auto simp: cb_state_id_def cb_init_finite_def cb_init_infinite_def)

(* 反例：ガードが真で終端の辺でないときも遷移先でない状態を返す遷移子は、trans_finite_lands を破る。 *)
lemma "\<not> model_finite_steps cb_state_id cb_edges EStart cb_name cb_is_event UNIV cb_tree
         cb_events cb_guard cb_leaves (\<lambda>_ _ _. [(Done, 0)])"
proof
  assume "model_finite_steps cb_state_id cb_edges EStart cb_name cb_is_event UNIV cb_tree
         cb_events cb_guard cb_leaves (\<lambda>_ _ _. [(Done, 0)])"
  from model_finite_steps.trans_finite_lands[OF this, of "(Idle, 0)" ECoin "''idle''" "Visible (coin 1)" "(Done, 0)"]
  show False by (simp add: cb_out) (simp add: cb_state_id_def)
qed

(* 反例：vend の辺で coin.1 を試すイベント列挙子は events_sound を破る。 *)
lemma "\<not> model_finite_steps cb_state_id cb_edges EStart cb_name cb_is_event UNIV cb_tree
         (\<lambda>_ _. [Visible (coin 1)]) cb_guard cb_leaves cb_trans_finite"
proof
  assume "model_finite_steps cb_state_id cb_edges EStart cb_name cb_is_event UNIV cb_tree
         (\<lambda>_ _. [Visible (coin 1)]) cb_guard cb_leaves cb_trans_finite"
  from model_finite_steps.events_sound[OF this, of "(Idle, 0)" EVend "Some ''done''" "Visible (coin 1)"]
  show False by (simp add: cb_out)
qed

(* A counterexample: an end edge labelled with a visible event breaks end_event. *)
lemma "\<not> model_structure cb_state_id cb_edges EStart cb_name (\<lambda>e s b. if e = EEnd then b = Visible vend else cb_is_event e s b) UNIV"
proof
  assume "model_structure cb_state_id cb_edges EStart cb_name (\<lambda>e s b. if e = EEnd then b = Visible vend else cb_is_event e s b) UNIV"
  from model_structure.end_event[OF this, of "(Done, 0)" EEnd Tick] show False by (simp add: cb_out)
qed

(* 反例：終端の辺でない辺のイベントに ✓ を含めると edge_event を破る。 *)
lemma "\<not> model_structure cb_state_id cb_edges EStart cb_name (\<lambda>e s b. b = Tick \<or> cb_is_event e s b) UNIV"
proof
  assume "model_structure cb_state_id cb_edges EStart cb_name (\<lambda>e s b. b = Tick \<or> cb_is_event e s b) UNIV"
  from model_structure.edge_event[OF this, of "(Idle, 0)" EVend "''done''"] show False by (simp add: cb_out)
qed

(* 反例：開始の辺の名前が辺列挙子の辺の名前と等しければ names_distinct を破る。 *)
lemma "\<not> model_structure cb_state_id cb_edges EStart (\<lambda>e. if e = EStart then cb_name ECoin else cb_name e) cb_is_event UNIV"
proof
  assume "model_structure cb_state_id cb_edges EStart (\<lambda>e. if e = EStart then cb_name ECoin else cb_name e) cb_is_event UNIV"
  from model_structure.names_distinct[OF this] show False by (simp add: cb_edges_def)
qed

(* 反例：開始の辺が辺列挙子の辺であれば start_not_edge を破る。 *)
lemma "\<not> model_structure cb_state_id ((''idle'', EStart, Some ''idle'') # cb_edges) EStart cb_name cb_is_event UNIV"
proof
  assume "model_structure cb_state_id ((''idle'', EStart, Some ''idle'') # cb_edges) EStart cb_name cb_is_event UNIV"
  from model_structure.start_not_edge[OF this, of "''idle''" "Some ''idle''"] show False by simp
qed

(* A counterexample: numbering both leaves of the coin edge 0 breaks leaves_numbered,
   so a model with that tree is not an interpretation. *)
lemma "leaves_of (Op (list_all id) [Leaf 0, Leaf 0]) \<noteq> [0..<length (cb_leaves ECoin s (Visible (coin x)))]"
  by (simp add: upt_rec)

(* 不明な葉：左の葉が偽のとき右の葉を評価しない言語では、ガード解析子は右の葉を None とし、ガードの値はその葉によらない。
   反例：左の葉が真のときに右の葉を None とするガード解析子は、ガードの値を定めないので、leaves_sound を破る。 *)
lemma "v \<in> possible_leaf_values [Some a, if a then Some b else None] \<Longrightarrow> (a \<and> b) = denotes_guard_tree (Op (list_all id) [Leaf 0, Leaf 1]) v"
  by (auto split: if_splits)
lemma "\<exists>v v'. v \<in> possible_leaf_values [Some True, None] \<and> v' \<in> possible_leaf_values [Some True, None] \<and>
    denotes_guard_tree (Op (list_all id) [Leaf 0, Leaf 1]) v \<noteq> denotes_guard_tree (Op (list_all id) [Leaf 0, Leaf 1]) v'"
  by (intro exI[of _ "\<lambda>_. True"] exI[of _ "\<lambda>i. i = 0"]) simp

(* 論理積のほかの論理結合子の節：a ≠ b の値は、葉 a と b の真偽値から節の関数で決まる。 *)
lemma "denotes_guard_tree (Op (\<lambda>bs. bs ! 0 \<noteq> bs ! 1) [Leaf 0, Op (\<lambda>bs. \<not> bs ! 0) [Leaf 1]]) ((!) [a, b]) = (a \<noteq> (\<not> b))"
  by simp

(* A counterexample: a finite post-state the infinite predicate does not allow breaks trans_sound. *)
lemma "\<not> cb_trans_infinite ECoin (Idle, 0) (Visible (coin 1)) (Idle, 2)"
  by simp


(* The customer: C0 --coin!three--> C1 --vend--> C2 --> [*], with the DEFS constant three = 3.
   The event of its send is the one whose field is the value of the expression in the pre-state. *)
datatype cloc = C0 | C1 | C2
datatype cedge = KStart | KCoin | KVend | KEnd

primrec cu_state_id :: "cloc \<Rightarrow> state_id" where
  "cu_state_id C0 = ''c0''" | "cu_state_id C1 = ''c1''" | "cu_state_id C2 = ''c2''"

primrec cu_name :: "cedge \<Rightarrow> edge_name" where
  "cu_name KStart = ''[*] --> c0''" | "cu_name KCoin = ''c0 --> c1 : coin!three''" | "cu_name KVend = ''c1 --> c2 : vend''"
| "cu_name KEnd = ''c2 --> [*]''"

primrec cu_event :: "cedge \<Rightarrow> ev event" where
  "cu_event KStart = Tau None" | "cu_event KCoin = Visible (coin 3)" | "cu_event KVend = Visible vend" | "cu_event KEnd = Tick"

primrec cu_trans_finite :: "cedge \<Rightarrow> cloc \<Rightarrow> ev event \<Rightarrow> cloc list" where
  "cu_trans_finite KCoin = (\<lambda>_ _. [C1])" | "cu_trans_finite KVend = (\<lambda>_ _. [C2])" | "cu_trans_finite KEnd = (\<lambda>_ _. [])"
| "cu_trans_finite KStart = (\<lambda>_ _. [])"

interpretation customer_steps: model_both_steps
  cu_state_id "[(''c0'', KCoin, Some ''c1''), (''c1'', KVend, Some ''c2''), (''c2'', KEnd, None)]"
  KStart cu_name "\<lambda>e _ b. b = cu_event e" "\<lambda>_. Op (list_all id) []"
  "[C0]" "\<lambda>e _. [cu_event e]" "\<lambda>_ _ _. True" "\<lambda>_ _ _. []" cu_trans_finite
  "\<lambda>s. s = C0" "\<lambda>_ _ _. True" "\<lambda>e s b s'. s' \<in> set (cu_trans_finite e s b)"
  by unfold_locales auto

(* 客は状態変数をもたない。 *)
lemma cu_vars: "model_vars cu_state_id (\<lambda>_ _. None :: nat option) (\<lambda>_. None)"
proof
  fix s1 s2 assume "cu_state_id s1 = cu_state_id s2" then show "s1 = s2" by (cases s1; cases s2) simp_all
qed simp

interpretation customer: model_both
  cu_state_id "[(''c0'', KCoin, Some ''c1''), (''c1'', KVend, Some ''c2''), (''c2'', KEnd, None)]"
  KStart cu_name "\<lambda>e _ b. b = cu_event e" "\<lambda>_ _. None :: nat option" "\<lambda>_. None" "\<lambda>_. None"
  "\<lambda>_. Op (list_all id) []" "[C0]" "\<lambda>e _. [cu_event e]" "\<lambda>_ _ _. True" "\<lambda>_ _ _. []" cu_trans_finite
  "\<lambda>_. []" "\<lambda>_. []" "{(id, id)}" "\<lambda>_. []" "\<lambda>_. []" "\<lambda>_. []" "\<lambda>_ _ _ _. None"
  "\<lambda>s. s = C0" "\<lambda>_ _ _. True" "\<lambda>e s b s'. s' \<in> set (cu_trans_finite e s b)"
  by (intro model_both.intro model_finite.intro model_infinite.intro model_base.intro
        customer_steps.model_structure_axioms customer_steps.model_infinite_steps_axioms customer_steps.model_both_steps_axioms
        cu_vars all_vars_hints[OF customer_steps.model_finite_steps_axioms cu_vars]
        no_symmetry[OF customer_steps.model_finite_steps_axioms] no_dicts[OF cu_vars])
     auto


(* 型の異なる状態変数とチャネル：パネルの状態 Off は自然数 k を、状態 On は真偽値 d をもつ。
   Off --lamp?b ; b and k > 0 ; d' = b--> On --tau(coin?x) ; x > 0 and d ; k' = x--> Off。
   ガードと事後条件は、自然数と真偽値の演算をそのまま使い、値を共通の型に包まない。
   lamp の値に自然数を与える図（例：lamp.3）は、この理論では型が合わず、モデルとして書けない。 *)
datatype pstate = Off nat | On bool
datatype pedge = PStart | PLamp | PCoin

primrec pn_state_id :: "pstate \<Rightarrow> state_id" where "pn_state_id (Off _) = ''off''" | "pn_state_id (On _) = ''on''"

definition pn_edges :: "(state_id \<times> pedge \<times> state_id option) list" where
  "pn_edges = [(''off'', PLamp, Some ''on''), (''on'', PCoin, Some ''off'')]"

primrec pn_name :: "pedge \<Rightarrow> edge_name" where
  "pn_name PStart = ''[*] --> off : k' = 1''"
| "pn_name PLamp = ''off --> on : lamp?b ; b and k > 0 ; d' = b''"
| "pn_name PCoin = ''on --> off : tau(coin?x) ; x > 0 and d ; k' = x''"

definition pn_is_event :: "pedge \<Rightarrow> pstate \<Rightarrow> ev event \<Rightarrow> bool" where
  "pn_is_event e s b = (case e of PStart \<Rightarrow> False | PLamp \<Rightarrow> \<exists>v. b = Visible (lamp v) | PCoin \<Rightarrow> \<exists>x. b = Tau (Some (coin x)))"
definition pn_events :: "pedge \<Rightarrow> pstate \<Rightarrow> ev event list" where
  "pn_events e s = (case e of PStart \<Rightarrow> [] | PLamp \<Rightarrow> [Visible (lamp True), Visible (lamp False)] | PCoin \<Rightarrow> [Tau (Some (coin 1))])"
definition pn_tree :: "pedge \<Rightarrow> gtree" where "pn_tree e = Op (list_all id) [Leaf 0, Leaf 1]"

definition pn_leaves :: "pedge \<Rightarrow> pstate \<Rightarrow> ev event \<Rightarrow> leaves" where
  "pn_leaves e s b = (case (e, s, b) of (PLamp, Off k, Visible (lamp v)) \<Rightarrow> [Some v, Some (0 < k)] | (PCoin, On d, Tau (Some (coin x))) \<Rightarrow> [Some (0 < x), Some d] | _ \<Rightarrow> [])"
definition pn_guard :: "pedge \<Rightarrow> pstate \<Rightarrow> ev event \<Rightarrow> bool" where
  "pn_guard e s b = (case (e, s, b) of (PLamp, Off k, Visible (lamp v)) \<Rightarrow> v \<and> 0 < k | (PCoin, On d, Tau (Some (coin x))) \<Rightarrow> 0 < x \<and> d | _ \<Rightarrow> False)"
definition pn_trans :: "pedge \<Rightarrow> pstate \<Rightarrow> ev event \<Rightarrow> pstate list" where
  "pn_trans e s b = (case (e, b) of (PLamp, Visible (lamp v)) \<Rightarrow> [On v] | (PCoin, Tau (Some (coin x))) \<Rightarrow> [Off x] | _ \<Rightarrow> [])"

definition pn_reads :: "pedge \<Rightarrow> var_name list" where "pn_reads e = (if e = PLamp then [''k''] else if e = PCoin then [''d''] else [])"
definition pn_writes :: "pedge \<Rightarrow> var_name list" where "pn_writes e = (if e = PStart then [] else [''d'', ''k''])"

lemma pn_out: "(pn_state_id s, e, q) \<in> set pn_edges \<longleftrightarrow>
    (\<exists>k. s = Off k \<and> e = PLamp \<and> q = Some ''on'') \<or> (\<exists>d. s = On d \<and> e = PCoin \<and> q = Some ''off'')"
  by (cases s) (auto simp: pn_edges_def)

interpretation panel_steps: model_both_steps
  pn_state_id pn_edges PStart pn_name pn_is_event pn_tree
  "[Off 1]" pn_events pn_guard pn_leaves pn_trans
  "\<lambda>s. s = Off 1" pn_guard "\<lambda>e s b s'. s' \<in> set (pn_trans e s b)"
  by unfold_locales
     (unfold pn_out, auto simp: pn_edges_def pn_is_event_def pn_events_def pn_tree_def pn_leaves_def pn_guard_def pn_trans_def)

(* 状態変数の読み取り：状態変数の値の型は、状態変数の型ごとの構成子をもつ。 *)
datatype pvalue = PNat nat | PBool bool
primrec pn_var_of :: "pstate \<Rightarrow> var_name \<Rightarrow> pvalue option" where "pn_var_of (Off k) = [''k'' \<mapsto> PNat k]" | "pn_var_of (On d) = [''d'' \<mapsto> PBool d]"
primrec pn_vars :: "pstate \<Rightarrow> var_name list" where "pn_vars (Off _) = [''k'']" | "pn_vars (On _) = [''d'']"

lemma pn_model_vars: "model_vars pn_state_id pn_var_of (\<lambda>_. None)"
proof
  fix s1 s2 assume i: "pn_state_id s1 = pn_state_id s2" and v: "pn_var_of s1 = pn_var_of s2"
  have "pn_var_of s1 ''k'' = pn_var_of s2 ''k''" "pn_var_of s1 ''d'' = pn_var_of s2 ''d''" by (simp_all add: v)
  then show "s1 = s2" using i by (cases s1; cases s2) simp_all
qed simp

interpretation panel: model_both
  pn_state_id pn_edges PStart pn_name pn_is_event pn_var_of "\<lambda>_. None" "\<lambda>_. None"
  pn_tree "[Off 1]" pn_events pn_guard pn_leaves pn_trans
  pn_reads pn_writes "{(id, id)}" "\<lambda>_. []" pn_vars "\<lambda>_. []" "\<lambda>_ _ _ _. None"
  "\<lambda>s. s = Off 1" pn_guard "\<lambda>e s b s'. s' \<in> set (pn_trans e s b)"
proof (intro model_both.intro model_finite.intro model_infinite.intro model_base.intro
        panel_steps.model_structure_axioms panel_steps.model_infinite_steps_axioms panel_steps.model_both_steps_axioms
        pn_model_vars all_vars_hints[OF panel_steps.model_finite_steps_axioms pn_model_vars]
        no_symmetry[OF panel_steps.model_finite_steps_axioms] no_dicts[OF pn_model_vars])
  show "dom (pn_var_of s) \<subseteq> set (pn_reads e)" if "(pn_state_id s, e, q) \<in> set pn_edges" for s e q
    using that unfolding pn_out by (auto simp: pn_reads_def split: if_splits)
  show "dom (pn_var_of s) \<union> dom (pn_var_of s') \<subseteq> set (pn_writes e)" if "(pn_state_id s, e, Some t) \<in> set pn_edges" for s e t s'
    using that unfolding pn_out by (cases s') (auto simp: pn_writes_def split: if_splits)
  show "distinct (pn_vars s) \<and> set (pn_vars s) = dom (pn_var_of s)" for s by (cases s) simp_all
qed simp

(* Promotion が局所の tau から生成する辺と隠した辺：元のイベントをもつ内部イベントは、可視イベントでない。 *)
lemma "pn_is_event PCoin (On True) b \<Longrightarrow> \<exists>x. b = Tau (Some x)" "Tau (Some x) \<noteq> Visible x"
  by (auto simp: pn_is_event_def)


(* 反例：どの状態変数の値も返さない変数取得子は vars_determine を破る（n だけが違う2つの状態がある）。
   この条件がなければ、変数取得子をそう選ぶだけで writes_sound は何も課さない。 *)
lemma "\<not> model_vars cb_state_id (\<lambda>_ _. None) (\<lambda>_. None)"
proof
  assume "model_vars cb_state_id (\<lambda>_ _. None) (\<lambda>_. None)"
  from model_vars.vars_determine[OF this, of "(Idle, 0)" "(Idle, 1)"] show False by (simp add: cb_state_id_def)
qed

(* 反例：書き換える状態変数を writes から漏らすと writes_sound を破る（vend は n を書き換える）。 *)
lemma "(Done, 0) \<in> set (cb_trans_finite EVend (Idle, 2) (Visible vend)) \<and> ''n'' \<notin> set [] \<and> cb_var_of (Idle, 2) ''n'' \<noteq> cb_var_of (Done, 0) ''n''"
  by (simp add: cb_var_of_def)

(* 反例：読む状態変数を reads から漏らすと reads_guard を破る（vend のガードは n を読む）。 *)
lemma "cb_state_id (Idle, 2) = cb_state_id (Idle, 0) \<and> cb_guard EVend (Idle, 2) (Visible vend) \<noteq> cb_guard EVend (Idle, 0) (Visible vend)"
  by (simp add: cb_state_id_def)

(* 反例：ガードの値だけを決め、葉の真偽値を決めない reads は、reads_leaves を破る
   （ガード「0 < n または 真」の値は n によらないが、葉「0 < n」の真偽値は n で決まる）。 *)
definition or_true_leaves :: "state \<Rightarrow> leaves" where "or_true_leaves s = [Some (0 < snd s), Some True]"
lemma "(Some True \<in> set (or_true_leaves (Idle, 0))) = (Some True \<in> set (or_true_leaves (Idle, 1))) \<and> or_true_leaves (Idle, 0) \<noteq> or_true_leaves (Idle, 1)"
  by (simp add: or_true_leaves_def)

(* 反例：送る値の式が読む状態変数を reads から漏らすと reads_events を破る（coin!n のイベントは n で決まる）。 *)
definition cb_sends_n :: "state \<Rightarrow> ev event \<Rightarrow> bool" where "cb_sends_n s b \<longleftrightarrow> b = Visible (coin (snd s))"
lemma "cb_sends_n (Idle, 1) (Visible (coin 1)) \<and> \<not> cb_sends_n (Idle, 2) (Visible (coin 1))"
  by (simp add: cb_sends_n_def)


(* 辞書：棚は、2つの札のそれぞれについて、しまった品物を辞書 items に入れる。品物は局所の状態 ''low''・''high'' のどちらかにある。
   put?k は札 k の品物を ''low'' に入れ、lift?k はそれを ''high'' に移し、get?k は取り出す。 *)
datatype item = Low | High
type_synonym shelf = "item option \<times> item option"
datatype shev = put bool | lift bool | get bool
datatype shedge = HStart | HPut | HLift | HGet
datatype shvalue = Tag bool | Item item | Items "item option" "item option"

fun at :: "shelf \<Rightarrow> bool \<Rightarrow> item option" where "at (a, b) k = (if k then a else b)"
fun set_at :: "bool \<Rightarrow> item option \<Rightarrow> shelf \<Rightarrow> shelf" where "set_at k y (a, b) = (if k then (y, b) else (a, y))"

definition sh_edges :: "(state_id \<times> shedge \<times> state_id option) list" where
  "sh_edges = map (\<lambda>e. (''shelf'', e, Some ''shelf'')) [HPut, HLift, HGet]"
primrec sh_name :: "shedge \<Rightarrow> edge_name" where
  "sh_name HStart = ''start''" | "sh_name HPut = ''put''" | "sh_name HLift = ''lift''" | "sh_name HGet = ''get''"
primrec sh_event :: "shedge \<Rightarrow> bool \<Rightarrow> shev event" where
  "sh_event HStart k = Tau None" | "sh_event HPut k = Visible (put k)" | "sh_event HLift k = Visible (lift k)" | "sh_event HGet k = Visible (get k)"
definition sh_is_event :: "shedge \<Rightarrow> shelf \<Rightarrow> shev event \<Rightarrow> bool" where "sh_is_event e s b \<longleftrightarrow> e \<noteq> HStart \<and> (\<exists>k. b = sh_event e k)"
definition sh_events :: "shedge \<Rightarrow> shelf \<Rightarrow> shev event list" where "sh_events e s = (if e = HStart then [] else [sh_event e True, sh_event e False])"
fun sh_leaves :: "shedge \<Rightarrow> shelf \<Rightarrow> shev event \<Rightarrow> leaves" where
  "sh_leaves e s (Visible (put k)) = [Some (at s k = None)]" | "sh_leaves e s (Visible (lift k)) = [Some (at s k = Some Low)]"
| "sh_leaves e s (Visible (get k)) = [Some (at s k = Some High)]" | "sh_leaves e s _ = [Some False]"
definition sh_guard :: "shedge \<Rightarrow> shelf \<Rightarrow> shev event \<Rightarrow> bool" where "sh_guard e s b \<longleftrightarrow> hd (sh_leaves e s b) = Some True"
fun sh_trans :: "shedge \<Rightarrow> shelf \<Rightarrow> shev event \<Rightarrow> shelf list" where
  "sh_trans e s (Visible (put k)) = [set_at k (Some Low) s]" | "sh_trans e s (Visible (lift k)) = [set_at k (Some High) s]"
| "sh_trans e s (Visible (get k)) = [set_at k None s]" | "sh_trans e s _ = []"

definition sh_var_of :: "shelf \<Rightarrow> var_name \<Rightarrow> shvalue option" where "sh_var_of s = [''items'' \<mapsto> Items (fst s) (snd s)]"
fun sh_entry :: "item option \<Rightarrow> item option \<Rightarrow> shvalue \<Rightarrow> shvalue option" where
  "sh_entry a b (Tag k) = map_option Item (at (a, b) k)" | "sh_entry a b _ = None"
fun sh_dict_of :: "shvalue \<Rightarrow> (shvalue \<Rightarrow> shvalue option) option" where
  "sh_dict_of (Items a b) = Some (sh_entry a b)" | "sh_dict_of _ = None"
fun sh_local_id :: "shvalue \<Rightarrow> state_id option" where
  "sh_local_id (Item Low) = Some ''low''" | "sh_local_id (Item High) = Some ''high''" | "sh_local_id _ = None"
fun sh_keys :: "shvalue \<Rightarrow> shvalue list" where
  "sh_keys (Items a b) = (if a = None then [] else [Tag True]) @ (if b = None then [] else [Tag False])" | "sh_keys _ = []"
fun sh_put :: "var_name \<Rightarrow> shvalue \<Rightarrow> shvalue option \<Rightarrow> shelf \<Rightarrow> shelf option" where
  "sh_put x (Tag k) None s = (if x = ''items'' then Some (set_at k None s) else None)"
| "sh_put x (Tag k) (Some (Item i)) s = (if x = ''items'' then Some (set_at k (Some i) s) else None)"
| "sh_put x _ None s = (if x = ''items'' then Some s else None)"
| "sh_put _ _ _ _ = None"

lemma sh_entry_inj: "sh_entry a b = sh_entry c d \<longleftrightarrow> a = c \<and> b = d"
proof
  assume "sh_entry a b = sh_entry c d"
  then have "sh_entry a b (Tag True) = sh_entry c d (Tag True)" "sh_entry a b (Tag False) = sh_entry c d (Tag False)" by simp_all
  then show "a = c \<and> b = d" by (cases a; cases b; cases c; cases d) simp_all
qed simp

lemma sh_vars: "model_vars (\<lambda>_. ''shelf'') sh_var_of sh_dict_of"
proof
  fix s1 s2 assume "sh_var_of s1 = sh_var_of s2"
  then have "sh_var_of s1 ''items'' = sh_var_of s2 ''items''" by simp
  then show "s1 = s2" by (simp add: sh_var_of_def prod_eq_iff)
next
  fix d1 d2 f assume "sh_dict_of d1 = Some f" "sh_dict_of d2 = Some f"
  then show "d1 = d2" by (cases d1; cases d2) (auto simp: sh_entry_inj)
qed

(* 要素設定子は、辞書 items の1つの要素だけを替えた棚を返す。札でないキーには要素がないので、その要素を除いた棚は元の棚である。
   札でないキーの要素を置いた棚と、品物でない値を置いた棚はないので、None を返す。 *)
lemma sh_replaced: "sh_entry a' b' = (sh_entry a b)(k := y) \<longleftrightarrow> sh_put ''items'' k y (a, b) = Some (a', b')"
proof -
  have "sh_entry a' b' = (sh_entry a b)(k := y) \<longleftrightarrow> (\<forall>j. sh_entry a' b' j = ((sh_entry a b)(k := y)) j)" by (simp add: fun_eq_iff)
  also have "\<dots> \<longleftrightarrow> (\<forall>t. sh_entry a' b' (Tag t) = ((sh_entry a b)(k := y)) (Tag t)) \<and> (y = None \<or> (\<exists>t. k = Tag t))"
  proof (intro iffI conjI allI)
    assume h: "\<forall>j. sh_entry a' b' j = ((sh_entry a b)(k := y)) j"
    show "sh_entry a' b' (Tag t) = ((sh_entry a b)(k := y)) (Tag t)" for t using h by blast
    show "y = None \<or> (\<exists>t. k = Tag t)" using h[rule_format, of k] by (cases k) simp_all
  next
    fix j assume h: "(\<forall>t. sh_entry a' b' (Tag t) = ((sh_entry a b)(k := y)) (Tag t)) \<and> (y = None \<or> (\<exists>t. k = Tag t))"
    show "sh_entry a' b' j = ((sh_entry a b)(k := y)) j"
    proof (cases j)
      case (Tag t) then show ?thesis using h by blast
    qed (use h in auto)
  qed
  also have "\<dots> \<longleftrightarrow> sh_put ''items'' k y (a, b) = Some (a', b')"
  proof (cases k)
    case (Tag t)
    have m: "map_option Item u = map_option Item v \<longleftrightarrow> u = v" for u v by (cases u; cases v) simp_all
    show ?thesis
    proof (cases y)
      case None then show ?thesis unfolding Tag by (cases t) (auto simp: m all_bool_eq)
    next
      case (Some v) then show ?thesis unfolding Tag by (cases v; cases t) (auto simp: m all_bool_eq)
    qed
  next
    case (Item i)
    have m: "map_option Item u = map_option Item v \<longleftrightarrow> u = v" for u v by (cases u; cases v) simp_all
    show ?thesis unfolding Item by (cases y) (auto simp: m all_bool_eq)
  next
    case (Items c d)
    have m: "map_option Item u = map_option Item v \<longleftrightarrow> u = v" for u v by (cases u; cases v) simp_all
    show ?thesis unfolding Items by (cases y) (auto simp: m all_bool_eq)
  qed
  finally show ?thesis .
qed

lemma sh_put_other: "x \<noteq> ''items'' \<Longrightarrow> sh_put x k y s = None"
  by (cases k; cases y) (simp_all, (rename_tac v, case_tac v, simp_all)+)

lemma sh_finite_vars: "model_finite_vars (\<lambda>_. ''shelf'') sh_var_of sh_dict_of (\<lambda>_. [''items'']) sh_keys sh_put"
proof (intro model_finite_vars.intro[OF sh_vars] model_finite_vars_axioms.intro)
  show "distinct [''items''] \<and> set [''items''] = dom (sh_var_of s)" for s by (simp add: sh_var_of_def)
  show "distinct (sh_keys d) \<and> set (sh_keys d) = dom f" if "sh_dict_of d = Some f" for d f
  proof (cases d)
    case (Items a b)
    have "k \<in> dom (sh_entry a b) \<longleftrightarrow> k \<in> set (sh_keys d)" for k unfolding Items by (cases k) (auto split: if_splits)
    then have "set (sh_keys d) = dom (sh_entry a b)" by blast
    moreover have "f = sh_entry a b" "distinct (sh_keys d)" using that unfolding Items by simp_all
    ultimately show ?thesis by simp
  qed (use that in simp_all)
  show "sh_put x k y s = Some s' \<longleftrightarrow> model_vars.with_entry (\<lambda>_. ''shelf'') sh_var_of sh_dict_of x k y s s'" for x k y s s'
  proof (cases "x = ''items''")
    case True
    then show ?thesis unfolding model_vars.with_entry_def[OF sh_vars] using sh_replaced[of "fst s'" "snd s'" "fst s" "snd s" k y]
      by (auto simp: sh_var_of_def)
  next
    case False
    then show ?thesis unfolding model_vars.with_entry_def[OF sh_vars] sh_put_other[OF False] by (simp add: sh_var_of_def)
  qed
qed

(* 反例：ある札の品物を替えるときにもう一方の札の品物を除く要素設定子は、put_entry_iff を破る。 *)
lemma "\<not> model_vars.with_entry (\<lambda>_. ''shelf'') sh_var_of sh_dict_of ''items'' (Tag True) (Some (Item High)) (Some Low, Some Low) (Some High, None)"
  using sh_replaced[of "Some High" None "Some Low" "Some Low" "Tag True" "Some (Item High)"]
  by (simp add: model_vars.with_entry_def[OF sh_vars] sh_var_of_def)

(* 反例：替えた棚があるのに None を返す要素設定子は、put_entry_iff を破る。 *)
lemma "model_vars.with_entry (\<lambda>_. ''shelf'') sh_var_of sh_dict_of ''items'' (Tag True) (Some (Item High)) (Some Low, None) (Some High, None)"
  using sh_replaced[of "Some High" None "Some Low" None "Tag True" "Some (Item High)"]
  by (simp add: model_vars.with_entry_def[OF sh_vars] sh_var_of_def)

interpretation shelf_steps: model_finite_steps
  "\<lambda>_. ''shelf''" sh_edges HStart sh_name sh_is_event UNIV "\<lambda>_. Leaf 0" "[(None, None)]" sh_events sh_guard sh_leaves sh_trans
proof unfold_locales
  fix s e q b assume "(''shelf'', e, q) \<in> set sh_edges"
  then have e: "e \<noteq> HStart" by (auto simp: sh_edges_def)
  show "sh_is_event e s b" if "b \<in> set (sh_events e s)" using that e by (auto simp: sh_events_def sh_is_event_def)
  assume "sh_is_event e s b"
  then obtain k where "b = sh_event e k" by (auto simp: sh_is_event_def)
  then obtain x where l: "sh_leaves e s b = [Some x]" using e by (cases e) simp_all
  show "leaves_of (Leaf 0) = [0..<length (sh_leaves e s b)]" by (simp add: l)
  show "sh_guard e s b = denotes_guard_tree (Leaf 0) v" if "v \<in> possible_leaf_values (sh_leaves e s b)" for v using that by (simp add: l sh_guard_def)
qed (auto simp: sh_edges_def sh_is_event_def)

interpretation shelf: model_finite
  "\<lambda>_. ''shelf''" sh_edges HStart sh_name sh_is_event UNIV sh_var_of sh_dict_of sh_local_id
  "\<lambda>_. Leaf 0" "[(None, None)]" sh_events sh_guard sh_leaves sh_trans
  "\<lambda>_. [''items'']" "\<lambda>_. [''items'']" "{(id, id)}" "\<lambda>_. []" "\<lambda>_. [''items'']" sh_keys sh_put
  by (intro model_finite.intro model_base.intro shelf_steps.model_structure_axioms sh_vars sh_finite_vars
        all_vars_hints[OF shelf_steps.model_finite_steps_axioms sh_vars] no_symmetry[OF shelf_steps.model_finite_steps_axioms])
     (auto simp: sh_var_of_def)

(* 対称変換：対称判定子 is_sym が許す置換は、値の全単射であって、各値を is_sym が真を返す値に移すものである（DEFS_ja.md）。 *)
definition admissible :: "('v \<Rightarrow> 'v \<Rightarrow> bool) \<Rightarrow> ('v \<Rightarrow> 'v) \<Rightarrow> bool" where
  "admissible is_sym \<pi> \<longleftrightarrow> bij \<pi> \<and> (\<forall>v. is_sym v (\<pi> v))"

(* 対称判定子が同値関係であるとき、許される置換は、恒等・合成・逆について閉じている。 *)
lemma admissible_id: "equivp is_sym \<Longrightarrow> admissible is_sym id"
  by (simp add: admissible_def equivp_reflp)

lemma admissible_comp:
  assumes "equivp is_sym" "admissible is_sym \<pi>" "admissible is_sym \<sigma>"
  shows "admissible is_sym (\<pi> \<circ> \<sigma>)"
proof -
  have "is_sym v (\<sigma> v)" "is_sym (\<sigma> v) (\<pi> (\<sigma> v))" for v
    using assms(2,3) by (simp_all add: admissible_def)
  then have "is_sym v ((\<pi> \<circ> \<sigma>) v)" for v using equivp_transp[OF assms(1)] by (simp only: comp_apply) blast
  moreover have "bij (\<pi> \<circ> \<sigma>)" using assms(2,3) by (simp add: admissible_def bij_comp)
  ultimately show ?thesis by (simp add: admissible_def)
qed

lemma admissible_inv:
  assumes "equivp is_sym" "admissible is_sym \<pi>"
  shows "admissible is_sym (inv \<pi>)"
proof -
  have b: "bij \<pi>" using assms(2) by (simp add: admissible_def)
  have "is_sym v (inv \<pi> v)" for v
  proof -
    have "is_sym (inv \<pi> v) (\<pi> (inv \<pi> v))" using assms(2) by (simp add: admissible_def)
    then have "is_sym (inv \<pi> v) v" using b by (simp add: bij_is_surj surj_f_inv_f)
    then show ?thesis using equivp_symp[OF assms(1)] by blast
  qed
  then show ?thesis using b by (simp add: admissible_def bij_imp_bij_inv)
qed

(* ロックは保持者 0 と 1 を区別しないので、0 と 1 を同じ類にする対称判定子から作る対称変換について model_finite_symmetry を満たす。
   Free --take?x--> Held x --rel--> Free。入力子は 0 と 1 を並べる。チャネル count のフィールドは対称な型でない。 *)
datatype lev = take nat | rel | count bool
datatype lloc = Free | Held nat
datatype ledge = LStart | LTake | LRel

primrec lk_state_id :: "lloc \<Rightarrow> state_id" where "lk_state_id Free = ''free''" | "lk_state_id (Held _) = ''held''"

primrec lk_name :: "ledge \<Rightarrow> edge_name" where
  "lk_name LStart = ''[*] --> free''" | "lk_name LTake = ''free --> held : take?x ; ; h' = x''" | "lk_name LRel = ''held --> free : rel''"

definition lk_edges :: "(state_id \<times> ledge \<times> state_id option) list" where
  "lk_edges = [(''free'', LTake, Some ''held''), (''held'', LRel, Some ''free'')]"
definition lk_is_event :: "ledge \<Rightarrow> lloc \<Rightarrow> lev event \<Rightarrow> bool" where
  "lk_is_event e s b = (case e of LStart \<Rightarrow> False | LTake \<Rightarrow> \<exists>v. b = Visible (take v) | LRel \<Rightarrow> b = Visible rel)"
definition lk_events :: "ledge \<Rightarrow> lloc \<Rightarrow> lev event list" where
  "lk_events e s = (case e of LStart \<Rightarrow> [] | LTake \<Rightarrow> [Visible (take 0), Visible (take 1)] | LRel \<Rightarrow> [Visible rel])"
definition lk_trans :: "ledge \<Rightarrow> lloc \<Rightarrow> lev event \<Rightarrow> lloc list" where
  "lk_trans e s b = (case e of LStart \<Rightarrow> [] | LTake \<Rightarrow> (case b of Visible (take v) \<Rightarrow> [Held v] | _ \<Rightarrow> []) | LRel \<Rightarrow> [Free])"

definition lk_sym :: "nat \<Rightarrow> nat \<Rightarrow> bool" where "lk_sym v w \<longleftrightarrow> v = w \<or> (v < 2 \<and> w < 2)"
lemma lk_sym_equivp: "equivp lk_sym"
  by (rule equivpI) (auto simp: reflp_def symp_def transp_def lk_sym_def)

(* What emit makes of a permutation of the symmetric type: the maps on states and on visible events. *)
primrec lk_perm_state :: "(nat \<Rightarrow> nat) \<Rightarrow> lloc \<Rightarrow> lloc" where
  "lk_perm_state \<pi> Free = Free" | "lk_perm_state \<pi> (Held v) = Held (\<pi> v)"
primrec lk_perm_ev :: "(nat \<Rightarrow> nat) \<Rightarrow> lev \<Rightarrow> lev" where
  "lk_perm_ev \<pi> (take v) = take (\<pi> v)" | "lk_perm_ev \<pi> rel = rel" | "lk_perm_ev \<pi> (count n) = count n"

definition lk_syms :: "((lloc \<Rightarrow> lloc) \<times> (lev \<Rightarrow> lev)) set" where
  "lk_syms = {(lk_perm_state \<pi>, lk_perm_ev \<pi>) | \<pi>. admissible lk_sym \<pi>}"

lemma lk_perm_comp: "lk_perm_state (\<pi> \<circ> \<sigma>) = lk_perm_state \<pi> \<circ> lk_perm_state \<sigma>" "lk_perm_ev (\<pi> \<circ> \<sigma>) = lk_perm_ev \<pi> \<circ> lk_perm_ev \<sigma>"
proof -
  have "lk_perm_state (\<pi> \<circ> \<sigma>) s = lk_perm_state \<pi> (lk_perm_state \<sigma> s)" for s by (cases s) auto
  then show "lk_perm_state (\<pi> \<circ> \<sigma>) = lk_perm_state \<pi> \<circ> lk_perm_state \<sigma>" by auto
  have "lk_perm_ev (\<pi> \<circ> \<sigma>) x = lk_perm_ev \<pi> (lk_perm_ev \<sigma> x)" for x by (cases x) auto
  then show "lk_perm_ev (\<pi> \<circ> \<sigma>) = lk_perm_ev \<pi> \<circ> lk_perm_ev \<sigma>" by auto
qed
lemma lk_perm_id: "lk_perm_state id = id" "lk_perm_ev id = id"
proof -
  have "lk_perm_state id s = id s" for s by (cases s) auto then show "lk_perm_state id = id" by auto
  have "lk_perm_ev id x = id x" for x by (cases x) auto then show "lk_perm_ev id = id" by auto
qed

lemma lk_symsI: "admissible lk_sym \<pi> \<Longrightarrow> (lk_perm_state \<pi>, lk_perm_ev \<pi>) \<in> lk_syms"
  unfolding lk_syms_def by blast

definition swap01 :: "nat \<Rightarrow> nat" where "swap01 n = (if n = 0 then 1 else if n = 1 then 0 else n)"
definition swap12 :: "nat \<Rightarrow> nat" where "swap12 n = (if n = 1 then 2 else if n = 2 then 1 else n)"
lemma swap_bij: "bij swap01" "bij swap12"
proof -
  have "swap01 \<circ> swap01 = id" "swap12 \<circ> swap12 = id" by (simp_all add: fun_eq_iff swap01_def swap12_def)
  then show "bij swap01" "bij swap12" by (metis o_bij)+
qed
lemma lk_swap01: "admissible lk_sym swap01" using swap_bij by (simp add: admissible_def lk_sym_def swap01_def)

lemma lk_image: "admissible lk_sym \<pi> \<Longrightarrow> \<pi> ` {0, 1} = {0, 1}"
proof -
  assume a: "admissible lk_sym \<pi>"
  then have "\<pi> 0 < 2" "\<pi> 1 < 2" unfolding admissible_def lk_sym_def by (metis one_less_numeral_iff semiring_norm(76) zero_less_numeral)+
  moreover have "\<pi> 0 \<noteq> \<pi> 1" using a by (auto simp: admissible_def dest: bij_is_inj injD)
  ultimately show ?thesis by (auto simp: less_2_cases_iff)
qed

lemma lk_out: "(lk_state_id s, e, q) \<in> set lk_edges \<longleftrightarrow>
    (s = Free \<and> e = LTake \<and> q = Some ''held'') \<or> (\<exists>v. s = Held v \<and> e = LRel \<and> q = Some ''free'')"
  by (cases s) (auto simp: lk_edges_def)

interpretation lock: model_finite_symmetry
  lk_state_id lk_edges LStart lk_name lk_is_event UNIV "\<lambda>_. Op (list_all id) []"
  "[Free]" lk_events "\<lambda>_ _ _. True" "\<lambda>_ _ _. []" lk_trans
  lk_syms "\<lambda>_. [(lk_perm_state id, lk_perm_ev id), (lk_perm_state swap01, lk_perm_ev swap01)]"
proof unfold_locales
  show "(id, id) \<in> lk_syms" using lk_symsI[OF admissible_id[OF lk_sym_equivp]] unfolding lk_perm_id .
next
  fix f g f' g' assume "(f, g) \<in> lk_syms" "(f', g') \<in> lk_syms"
  then obtain \<pi> \<sigma> where p: "f = lk_perm_state \<pi>" "g = lk_perm_ev \<pi>" "f' = lk_perm_state \<sigma>" "g' = lk_perm_ev \<sigma>"
    "admissible lk_sym \<pi>" "admissible lk_sym \<sigma>" unfolding lk_syms_def by blast
  show "(f \<circ> f', g \<circ> g') \<in> lk_syms"
    unfolding p(1-4) lk_perm_comp[symmetric] by (rule lk_symsI[OF admissible_comp[OF lk_sym_equivp p(5,6)]])
next
  fix f g assume "(f, g) \<in> lk_syms"
  then obtain \<pi> where p: "f = lk_perm_state \<pi>" "g = lk_perm_ev \<pi>" "admissible lk_sym \<pi>" by (auto simp: lk_syms_def)
  have i: "inv \<pi> \<circ> \<pi> = id" "\<pi> \<circ> inv \<pi> = id" using p(3) by (simp_all add: admissible_def bij_is_inj bij_is_surj[THEN surj_iff[THEN iffD1]])
  have "(lk_perm_state (inv \<pi>), lk_perm_ev (inv \<pi>)) \<in> lk_syms" using admissible_inv[OF lk_sym_equivp p(3)] by (auto simp: lk_syms_def)
  moreover have c: "lk_perm_state (inv \<pi>) \<circ> f = id" "f \<circ> lk_perm_state (inv \<pi>) = id" "lk_perm_ev (inv \<pi>) \<circ> g = id" "g \<circ> lk_perm_ev (inv \<pi>) = id"
    unfolding p(1,2) lk_perm_comp[symmetric] i by (rule lk_perm_id)+
  ultimately show "bij f \<and> bij g \<and> (inv f, inv g) \<in> lk_syms"
    using o_bij[OF c(1,2)] o_bij[OF c(3,4)] inv_unique_comp[OF c(2,1)] inv_unique_comp[OF c(4,3)] by simp
next
  show "set [(lk_perm_state id, lk_perm_ev id), (lk_perm_state swap01, lk_perm_ev swap01)] \<subseteq> lk_syms"
    by (simp add: lk_symsI lk_swap01 admissible_id[OF lk_sym_equivp])
next
  fix f g s assume "(f, g) \<in> lk_syms" then show "f s \<in> UNIV \<and> lk_state_id (f s) = lk_state_id s" by (cases s) (auto simp: lk_syms_def)
next
  fix f g assume "(f, g) \<in> lk_syms" then show "f ` set [Free] = set [Free]" by (auto simp: lk_syms_def)
next
  fix f g s e q assume "(f, g) \<in> lk_syms" "(lk_state_id s, e, q) \<in> set lk_edges"
  then obtain \<pi> where p: "f = lk_perm_state \<pi>" "g = lk_perm_ev \<pi>" "admissible lk_sym \<pi>" by (auto simp: lk_syms_def)
  have "(\<lambda>v. Visible (take v)) ` {0, 1} = (\<lambda>v. Visible (take v)) ` (\<pi> ` {0, 1})" using lk_image[OF p(3)] by simp
  moreover have "map_event g ` set (lk_events e s) = (case e of LTake \<Rightarrow> (\<lambda>v. Visible (take v)) ` (\<pi> ` {0, 1}) | _ \<Rightarrow> set (lk_events e s))"
    using p(2) by (cases e) (simp_all add: lk_events_def)
  moreover have "set (lk_events e (f s)) = (case e of LTake \<Rightarrow> (\<lambda>v. Visible (take v)) ` {0, 1} | _ \<Rightarrow> set (lk_events e s))"
    by (cases e) (simp_all add: lk_events_def)
  ultimately show "set (lk_events e (f s)) = map_event g ` set (lk_events e s)" by (cases e) (simp_all only: ledge.case)
next
  fix f g s e t b assume "(f, g) \<in> lk_syms" "(lk_state_id s, e, Some t) \<in> set lk_edges" "b \<in> set (lk_events e s)"
  then show "set (lk_trans e (f s) (map_event g b)) = f ` set (lk_trans e s b)"
    by (auto simp: lk_syms_def lk_out lk_events_def lk_trans_def)
qed (auto simp: lk_edges_def lk_is_event_def lk_events_def lk_trans_def lk_out lk_state_id_def split: ledge.splits)

(* 反例：すべての値を1つの類にする対称判定子では、0 を 5 に移す置換が許され、入力子が並べる値を保たないので、events_perm を破る。 *)
definition swap05 :: "nat \<Rightarrow> nat" where "swap05 n = (if n = 0 then 5 else if n = 5 then 0 else n)"
lemma "admissible (\<lambda>_ _. True) swap05 \<and> Visible (take (swap05 0)) \<notin> set (lk_events LTake Free)"
proof -
  have "swap05 \<circ> swap05 = id" by (simp add: fun_eq_iff swap05_def)
  then have "bij swap05" by (metis o_bij)
  then show ?thesis by (simp add: admissible_def lk_events_def swap05_def)
qed

(* 反例：隣り合う値を真とする述語は推移的でなく同値関係でない。
   0 と 1 を入れ替える置換と 1 と 2 を入れ替える置換はそれぞれ許されるが、合成は 2 を 0 に移すので許されず、syms_comp を破る。 *)
definition near :: "nat \<Rightarrow> nat \<Rightarrow> bool" where "near v w \<longleftrightarrow> v \<le> w + 1 \<and> w \<le> v + 1"

lemma "\<not> equivp near \<and> admissible near swap01 \<and> admissible near swap12 \<and> \<not> admissible near (swap01 \<circ> swap12)"
proof -
  have "\<not> near 2 ((swap01 \<circ> swap12) 2)" by (simp add: near_def swap01_def swap12_def)
  moreover have "\<not> equivp near"
  proof
    assume "equivp near"
    moreover have "near 0 1" "near 1 2" "\<not> near 0 2" by (simp_all add: near_def)
    ultimately show False by (meson equivp_transp)
  qed
  moreover have "near v (swap01 v)" "near v (swap12 v)" for v by (simp_all add: near_def swap01_def swap12_def)
  ultimately show ?thesis using swap_bij by (auto simp: admissible_def)
qed

(* 反例：値をその類の外に移す置換（錠の 1 と 2 を入れ替える置換）は許されず、入力子が並べる値を保たない。 *)
lemma "\<not> admissible lk_sym swap12 \<and> Visible (take (swap12 1)) \<notin> set (lk_events LTake Free)"
proof -
  have "\<not> lk_sym 1 (swap12 1)" by (simp add: lk_sym_def swap12_def)
  then have "\<not> admissible lk_sym swap12" unfolding admissible_def by blast
  then show ?thesis by (simp add: lk_events_def swap12_def)
qed

(* 反例：コインボックスは n を区別するので、0 と 1 を入れ替える置換について trans_perm を破る。 *)
lemma "(Idle, 1) \<in> set (cb_trans_finite ECoin (Idle, 0) (Visible (coin 1))) \<and>
       (Idle, swap01 1) \<notin> set (cb_trans_finite ECoin (Idle, swap01 0) (Visible (coin (swap01 1))))"
  by (simp add: swap01_def)

(* states：残高に値のない状態（未束縛の事後状態）をもつ型でコインボックスを表したモデル。
   残高に値のない状態では、ガード解析子はガードの構文木の葉の数と違う長さのリストを返す。
   このモデルは、残高に値のある状態の集合を states として model_finite_steps を満たし、すべての状態の集合を states としては満たさない。 *)
type_synonym ostate = "loc \<times> nat option"
definition co_state_id :: "ostate \<Rightarrow> state_id" where "co_state_id s = cb_state_id (fst s, 0)"
definition at_balance :: "(state \<Rightarrow> 'x) \<Rightarrow> 'x \<Rightarrow> ostate \<Rightarrow> 'x" where
  "at_balance f y s = (case snd s of Some n \<Rightarrow> f (fst s, n) | None \<Rightarrow> y)"
abbreviation co_steps where "co_steps X \<equiv> model_finite_steps co_state_id cb_edges EStart cb_name (\<lambda>e s b. at_balance (\<lambda>s. cb_is_event e s b) True s) X cb_tree
  (\<lambda>e. at_balance (cb_events e) []) (\<lambda>e s b. at_balance (\<lambda>s. cb_guard e s b) True s) (\<lambda>e s b. at_balance (\<lambda>s. cb_leaves e s b) [] s)
  (\<lambda>e s b. at_balance (\<lambda>s. map (map_prod id Some) (cb_trans_finite e s b)) [] s)"

lemma "co_steps {s. snd s \<noteq> None}"
proof (intro model_finite_steps.intro model_structure.intro model_finite_steps_axioms.intro)
  show "distinct (map (\<lambda>(_, e, _). e) cb_edges)" by (rule coin_box_steps.edges_distinct)
  show "(p, EStart, q) \<notin> set cb_edges" for p q by (rule coin_box_steps.start_not_edge)
  show "distinct (cb_name EStart # map (\<lambda>(_, e, _). cb_name e) cb_edges)" by (rule coin_box_steps.names_distinct)
  fix s :: ostate and e b assume "s \<in> {s. snd s \<noteq> None}"
  then obtain l n where s: "s = (l, Some n)" by (cases s) auto
  have i: "co_state_id s = cb_state_id (l, n)" by (simp add: s co_state_id_def cb_state_id_def)
  have v: "at_balance f y s = f (l, n)" for f :: "state \<Rightarrow> 'x" and y by (simp add: s at_balance_def)
  { assume a: "(co_state_id s, e, None) \<in> set cb_edges"
    show "at_balance (\<lambda>s. cb_is_event e s b) True s = (b = Tick)" unfolding v by (rule coin_box_steps.end_event[OF UNIV_I a[unfolded i]]) }
  { fix t assume a: "(co_state_id s, e, Some t) \<in> set cb_edges"
    show "\<not> at_balance (\<lambda>s. cb_is_event e s Tick) True s" unfolding v by (rule coin_box_steps.edge_event[OF UNIV_I a[unfolded i]])
    fix s' assume h: "at_balance (\<lambda>s. cb_is_event e s b) True s" "at_balance (\<lambda>s. cb_guard e s b) True s"
      "s' \<in> set (at_balance (\<lambda>s. map (map_prod id Some) (cb_trans_finite e s b)) [] s)"
    from h(3)[unfolded v] obtain u where u: "u \<in> set (cb_trans_finite e (l, n) b)" "s' = map_prod id Some u" by auto
    show "co_state_id s' = t"
      using coin_box_steps.trans_finite_lands[OF UNIV_I a[unfolded i] h(1,2)[unfolded v] u(1)] by (simp add: u(2) co_state_id_def cb_state_id_def) }
  fix q assume a: "(co_state_id s, e, q) \<in> set cb_edges"
  show "at_balance (\<lambda>s. cb_is_event e s b) True s" if "b \<in> set (at_balance (cb_events e) [] s)"
    using that unfolding v by (rule coin_box_steps.events_sound[OF UNIV_I a[unfolded i]])
  assume h: "at_balance (\<lambda>s. cb_is_event e s b) True s"
  show "leaves_of (cb_tree e) = [0..<length (at_balance (\<lambda>s. cb_leaves e s b) [] s)]"
    unfolding v by (rule coin_box_steps.leaves_numbered[OF UNIV_I a[unfolded i] h[unfolded v]])
  show "at_balance (\<lambda>s. cb_guard e s b) True s = denotes_guard_tree (cb_tree e) w" if "w \<in> possible_leaf_values (at_balance (\<lambda>s. cb_leaves e s b) [] s)" for w
    unfolding v by (rule coin_box_steps.leaves_sound[OF UNIV_I a[unfolded i] h[unfolded v] that[unfolded v]])
qed

lemma "\<not> co_steps UNIV"
proof
  assume "co_steps UNIV"
  from model_finite_steps.leaves_numbered[OF this, of "(Idle, None)" EVend "Some ''done''" "Visible vend"]
  show False by (simp add: at_balance_def co_state_id_def cb_state_id_def cb_edges_def)
qed

section \<open>The meaning of the coin box\<close>

(* The coin box never holds more than 3. *)
lemma coin_box_bounded: "coin_box_steps.reach s \<Longrightarrow> snd s \<le> 3"
proof (erule lts_invariant[where I = "\<lambda>s. snd s \<le> 3", rotated 2])
  fix s assume "cb_init_infinite s" then show "snd s \<le> 3" by (simp add: cb_init_infinite_def)
next
  fix s b s' assume i: "snd s \<le> (3::nat)" and st: "coin_box_steps.step s b s'"
  then obtain e t where o: "(cb_state_id s, e, Some t) \<in> set cb_edges"
    and g: "cb_guard e s b" and tr: "cb_trans_infinite e s b s'"
    by (auto simp: step_of_def)
  from o have "e = ECoin \<or> e = EVend \<or> e = ERefund" by (auto simp: cb_out)
  then show "snd s' \<le> 3"
    using i g tr by (auto split: event.splits ev.splits)
qed

lemma coin_vend: "coin_box_steps.step (Idle, 0) (Visible (coin 2)) (Idle, 2)" "coin_box_steps.step (Idle, 2) (Visible vend) (Done, 0)"
  unfolding step_of_def
  by (rule exI[of _ ECoin], rule exI[of _ "''idle''"], simp add: cb_out)
     (rule exI[of _ EVend], rule exI[of _ "''done''"], simp add: cb_out)

lemma "[Visible (coin 2), Visible vend, Tick] \<in> coin_box_steps.traces"
proof -
  from coin_vend have a: "lts_after coin_box_steps.step (Idle, 0) [Visible (coin 2), Visible vend] (Done, 0)"
    by (blast intro: lts_after.vis lts_after.nil)
  have "coin_box_steps.terminates (Done, 0)"
    by (simp add: coin_box_steps.terminates_def cb_out)
  with a show ?thesis
    unfolding lts_traces_def by (auto simp: cb_init_infinite_def)
qed

(* The finite mode tries coin.2, so it finds the same trace. *)
lemma "[Visible (coin 2), Visible vend, Tick] \<in> coin_box_steps.traces_finite"
proof -
  have "coin_box_steps.step_finite (Idle, 0) (Visible (coin 2)) (Idle, 2)" "coin_box_steps.step_finite (Idle, 2) (Visible vend) (Done, 0)"
    unfolding coin_box_steps.step_finite_def
    by (rule exI[of _ ECoin], rule exI[of _ "''idle''"], simp add: cb_out)
       (rule exI[of _ EVend], rule exI[of _ "''done''"], simp add: cb_out)
  then have a: "lts_after coin_box_steps.step_finite (Idle, 0) [Visible (coin 2), Visible vend] (Done, 0)"
    by (blast intro: lts_after.vis lts_after.nil)
  have "coin_box_steps.terminates_finite (Done, 0)"
    by (simp add: coin_box_steps.terminates_finite_def cb_out)
  with a show ?thesis
    unfolding lts_traces_def by (auto simp: cb_init_finite_def)
qed

(* 反例：coin の辺で n' = n + x + 2 の状態を返す有限モードの遷移子は、trans_sound を破る。
   この遷移子は model_finite_steps を満たし、有限モードで (Idle, 4) に到達するが、無限モードでは (Idle, 4) に到達しない。 *)
primrec bad_trans :: "edge \<Rightarrow> state \<Rightarrow> ev event \<Rightarrow> state list" where
  "bad_trans ECoin = (\<lambda>s b. case b of Visible (coin x) \<Rightarrow> [(Idle, snd s + x + 2)] | _ \<Rightarrow> [])"
| "bad_trans EVend = cb_trans_finite EVend"
| "bad_trans ERefund = cb_trans_finite ERefund"
| "bad_trans EEnd = cb_trans_finite EEnd"
| "bad_trans EStart = cb_trans_finite EStart"

interpretation cb_bad: model_finite_steps
  cb_state_id cb_edges EStart cb_name cb_is_event UNIV cb_tree
  cb_init_finite cb_events cb_guard cb_leaves bad_trans
  by unfold_locales
     (unfold cb_out, auto simp: cb_edges_def cb_state_id_def cb_init_finite_def split: event.splits ev.splits)

lemma "cb_bad.reach_finite (Idle, 4) \<and> \<not> coin_box_steps.reach (Idle, 4)"
proof
  have "cb_bad.step_finite (Idle, 0) (Visible (coin 2)) (Idle, 4)"
    unfolding cb_bad.step_finite_def by (rule exI[of _ ECoin], rule exI[of _ "''idle''"], simp add: cb_out)
  moreover have "cb_bad.reach_finite (Idle, 0)" by (rule lts_reach.start) (simp add: cb_init_finite_def)
  ultimately show "cb_bad.reach_finite (Idle, 4)" by (blast intro: lts_reach.succ)
  show "\<not> coin_box_steps.reach (Idle, 4)"
    using coin_box_bounded by fastforce
qed

(* 到達しない状態だけの違いは許す：vend の辺で、n が3を超える状態からだけ n' = 0 とする有限モードの遷移子は、無限モードの遷移子と
   (Idle, 5) で食い違う。コインボックスは n が3を超える状態に到達しないので、この2つは両モードを与えるモデルである。 *)
definition far_trans :: "edge \<Rightarrow> state \<Rightarrow> ev event \<Rightarrow> state list" where
  "far_trans e s b = (if e = EVend \<and> 3 < snd s then [(Done, 0)] else cb_trans_finite e s b)"

lemma "(Done, 0) \<in> set (far_trans EVend (Idle, 5) (Visible vend)) \<and> \<not> cb_trans_infinite EVend (Idle, 5) (Visible vend) (Done, 0)"
  by (simp add: far_trans_def)

interpretation coin_box_far: model_both_steps
  cb_state_id cb_edges EStart cb_name cb_is_event cb_tree
  cb_init_finite cb_events cb_guard cb_leaves far_trans
  cb_init_infinite cb_guard cb_trans_infinite
proof unfold_locales
  fix s e t b s'
  assume o: "(cb_state_id s, e, Some t) \<in> set cb_edges" and i: "cb_is_event e s b" and g: "cb_guard e s b" and s': "s' \<in> set (far_trans e s b)"
  show "cb_state_id s' = t" using o i g s' unfolding cb_out far_trans_def by (auto simp: cb_state_id_def split: if_splits)
  assume r: "coin_box_steps.reach s"
  have "s' \<in> set (cb_trans_finite e s b)" using s' coin_box_bounded[OF r] by (simp add: far_trans_def split: if_splits)
  thus "cb_trans_infinite e s b s'" by (rule coin_box_steps.trans_sound[OF r o i g])
qed (rule coin_box_steps.events_sound coin_box_steps.leaves_numbered coin_box_steps.leaves_sound coin_box_steps.init_sound refl; assumption)+

end
