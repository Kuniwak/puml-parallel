(* The coin box and the customer of ../finite/examples.py, given as every part of
   MODEL_ja.md (Model_Spec), and proved to meet its soundness conditions by interpretation. *)
theory Examples_Spec imports Model_Spec begin

datatype chan = Coin | Vend

(* The coin box. *)
datatype loc = Idle | Done
datatype edge = EStart | ECoin | EVend | ERefund | EEnd
type_synonym state = "loc \<times> nat"

definition cb_init_finite :: "state list" where "cb_init_finite = [(Idle, 0)]"
definition cb_init_infinite :: "state \<Rightarrow> bool" where "cb_init_infinite s \<longleftrightarrow> s = (Idle, 0)"

fun cb_state_id :: "state \<Rightarrow> state_id" where
  "cb_state_id (Idle, _) = ''idle''" | "cb_state_id (Done, _) = ''done''"

definition cb_edges :: "(state_id \<times> edge \<times> state_id option) list" where
  "cb_edges = [(''idle'', ECoin, Some ''idle''), (''idle'', EVend, Some ''done''),
               (''idle'', ERefund, Some ''idle''), (''done'', EEnd, None)]"

fun cb_name :: "edge \<Rightarrow> edge_name" where
  "cb_name EStart = ''[*] --> idle : n' = 0''"
| "cb_name ECoin = ''idle --> idle : coin?x ; x > 0 and n + x <= 3 ; n' = n + x''"
| "cb_name EVend = ''idle --> done : vend ; n >= 2 ; n' = n - 2''"
| "cb_name ERefund = ''idle --> idle : tau ; n == 3 ; n' = 0''"
| "cb_name EEnd = ''done --> [*]''"

fun cb_pattern :: "edge \<Rightarrow> (chan, nat) event_pattern" where
  "cb_pattern ECoin = PRecv Coin" | "cb_pattern EVend = PSig Vend"
| "cb_pattern ERefund = PTau None" | "cb_pattern EEnd = PTick"
| "cb_pattern EStart = PTau None"  (* 開始の辺はパターン子の事前条件を満たさないので、値は任意である。 *)

fun cb_input :: "chan \<Rightarrow> nat list" where "cb_input Coin = [1, 2]" | "cb_input Vend = []"

(* The guard analyser: one value per leaf, the same number for every state and event. *)
fun cb_leaves :: "edge \<Rightarrow> state \<Rightarrow> (chan, nat) event \<Rightarrow> bool list" where
  "cb_leaves ECoin (_, n) (EVal Coin x) = [0 < x, n + x \<le> 3]"
| "cb_leaves ECoin _ _ = [False, False]"
| "cb_leaves EVend (_, n) _ = [2 \<le> n]"
| "cb_leaves ERefund (_, n) _ = [n = 3]"
| "cb_leaves EEnd _ _ = []"
| "cb_leaves EStart _ _ = []"

fun cb_tree :: "edge \<Rightarrow> gtree" where
  "cb_tree ECoin = Op (list_all id) [Leaf 0, Leaf 1]" | "cb_tree EVend = Leaf 0"
| "cb_tree ERefund = Leaf 0" | "cb_tree EEnd = Op (list_all id) []"
| "cb_tree EStart = Leaf 7"  (* 開始の辺はガード構造子の事前条件を満たさないので、葉の番号が leaves_numbered を満たさなくてもモデルである。 *)

fun cb_guard :: "edge \<Rightarrow> state \<Rightarrow> (chan, nat) event \<Rightarrow> bool" where
  "cb_guard ECoin (_, n) (EVal Coin x) \<longleftrightarrow> 0 < x \<and> n + x \<le> 3"
| "cb_guard ECoin _ _ \<longleftrightarrow> False"
| "cb_guard EVend (_, n) _ \<longleftrightarrow> 2 \<le> n"
| "cb_guard ERefund (_, n) _ \<longleftrightarrow> n = 3"
| "cb_guard EEnd _ _ \<longleftrightarrow> True"
| "cb_guard EStart _ _ \<longleftrightarrow> True"

fun cb_trans_finite :: "edge \<Rightarrow> state \<Rightarrow> (chan, nat) event \<Rightarrow> state list" where
  "cb_trans_finite ECoin (_, n) (EVal Coin x) = [(Idle, n + x)]"
| "cb_trans_finite EVend (_, n) _ = [(Done, n - 2)]"
| "cb_trans_finite ERefund _ _ = [(Idle, 0)]"
| "cb_trans_finite _ _ _ = []"

fun cb_trans_infinite :: "edge \<Rightarrow> state \<Rightarrow> (chan, nat) event \<Rightarrow> state \<Rightarrow> bool" where
  "cb_trans_infinite ECoin (_, n) (EVal Coin x) s' \<longleftrightarrow> s' = (Idle, n + x)"
| "cb_trans_infinite EVend (_, n) _ s' \<longleftrightarrow> s' = (Done, n - 2)"
| "cb_trans_infinite ERefund _ _ s' \<longleftrightarrow> s' = (Idle, 0)"
| "cb_trans_infinite _ _ _ _ \<longleftrightarrow> False"

lemma cb_trans_sound: "s' \<in> set (cb_trans_finite e s b) \<Longrightarrow> cb_trans_infinite e s b s'"
  by (induct e s b rule: cb_trans_finite.induct) auto

lemma cb_leaves_length:
  "length (cb_leaves e s b) = (case e of ECoin \<Rightarrow> 2 | EVend \<Rightarrow> 1 | ERefund \<Rightarrow> 1 | EEnd \<Rightarrow> 0 | EStart \<Rightarrow> 0)"
  by (induct e s b rule: cb_leaves.induct) auto

(* 辺のヒント：どの辺も n だけを読み、n だけを書き換える。終端の辺は何も書き換えない。 *)
fun cb_reads :: "edge \<Rightarrow> var_name list option" where "cb_reads _ = Some [''n'']"
fun cb_writes :: "edge \<Rightarrow> var_name list option" where
  "cb_writes EEnd = Some []" | "cb_writes _ = Some [''n'']"

lemma cb_lands_finite:
  "(p, e, Some q) \<in> set cb_edges \<Longrightarrow> cb_state_id s = p \<Longrightarrow> s' \<in> set (cb_trans_finite e s b) \<Longrightarrow> cb_state_id s' = q"
  by (induct e s b rule: cb_trans_finite.induct) (auto simp: cb_edges_def)

lemma cb_lands_infinite:
  "(p, e, Some q) \<in> set cb_edges \<Longrightarrow> cb_state_id s = p \<Longrightarrow> cb_trans_infinite e s b s' \<Longrightarrow> cb_state_id s' = q"
  by (induct e s b s' rule: cb_trans_infinite.induct) (auto simp: cb_edges_def)

interpretation coin_box: model
  cb_state_id cb_edges EStart cb_name cb_pattern cb_tree cb_reads cb_writes
  cb_init_finite "\<lambda>_ _. 0" cb_input cb_guard cb_leaves cb_trans_finite
  cb_init_infinite "\<lambda>_ _. 0" cb_guard cb_trans_infinite
proof unfold_locales
  fix p e q s b assume "(p, e, q) \<in> set cb_edges"
  then have "e = ECoin \<or> e = EVend \<or> e = ERefund \<or> e = EEnd" by (auto simp: cb_edges_def)
  then show "leaf_ids (cb_tree e) = [0..<length (cb_leaves e s b)]"
    by (elim disjE) (simp_all add: cb_leaves_length upt_rec)
next
  fix p e q s b assume "(p, e, q) \<in> set cb_edges"
  then show "cb_guard e s b = evaluate (cb_tree e) (cb_leaves e s b)"
    by (induct e s b rule: cb_leaves.induct) (auto simp: cb_edges_def)
qed (auto simp: cb_edges_def cb_init_finite_def cb_init_infinite_def
         intro: cb_lands_finite cb_lands_infinite cb_trans_sound)

(* 遷移子の事前条件：ガードが偽のイベントと終端の辺の ✓ について有限モードの遷移子が何を返しても、モデルである。
   この遷移子は、そのとき、遷移先でない状態を返し、無限モードの遷移子が許さない事後状態を返す。 *)
definition lx_trans :: "edge \<Rightarrow> state \<Rightarrow> (chan, nat) event \<Rightarrow> state list" where
  "lx_trans e s b = (if cb_guard e s b \<and> e \<noteq> EEnd then cb_trans_finite e s b else [(Done, snd s + 1)])"

lemma lx_trans_applied: "(p, e, Some t) \<in> set cb_edges \<Longrightarrow> cb_guard e s b \<Longrightarrow> lx_trans e s b = cb_trans_finite e s b"
  by (auto simp: cb_edges_def lx_trans_def)

interpretation coin_box_lax: model
  cb_state_id cb_edges EStart cb_name cb_pattern cb_tree cb_reads cb_writes
  cb_init_finite "\<lambda>_ _. 0" cb_input cb_guard cb_leaves lx_trans
  cb_init_infinite "\<lambda>_ _. 0" cb_guard cb_trans_infinite
proof unfold_locales
  fix p e q s b assume "(p, e, q) \<in> set cb_edges"
  then have "e = ECoin \<or> e = EVend \<or> e = ERefund \<or> e = EEnd" by (auto simp: cb_edges_def)
  then show "leaf_ids (cb_tree e) = [0..<length (cb_leaves e s b)]"
    by (elim disjE) (simp_all add: cb_leaves_length upt_rec)
next
  fix p e q s b assume "(p, e, q) \<in> set cb_edges"
  then show "cb_guard e s b = evaluate (cb_tree e) (cb_leaves e s b)"
    by (induct e s b rule: cb_leaves.induct) (auto simp: cb_edges_def)
next
  fix p e t s b s' assume "(p, e, Some t) \<in> set cb_edges" "cb_state_id s = p" "cb_guard e s b" "s' \<in> set (lx_trans e s b)"
  then show "cb_state_id s' = t" by (simp add: lx_trans_applied) (rule cb_lands_finite)
next
  fix p e t s b s' assume "(p, e, Some t) \<in> set cb_edges" "cb_guard e s b" "s' \<in> set (lx_trans e s b)"
  then show "cb_trans_infinite e s b s'" by (simp add: lx_trans_applied cb_trans_sound)
qed (auto simp: cb_edges_def cb_init_finite_def cb_init_infinite_def intro: cb_lands_infinite)

(* 反例：ガードが真で終端の辺でないときも遷移先でない状態を返す遷移子は、trans_finite_lands を破る。 *)
lemma "\<not> (\<forall>p e t s b s'. (p, e, Some t) \<in> set cb_edges \<longrightarrow> cb_state_id s = p \<longrightarrow> cb_guard e s b \<longrightarrow>
         s' \<in> set ((\<lambda>_ _ _. [(Done, 0)]) e s b) \<longrightarrow> cb_state_id s' = t)"
proof -
  have "(''idle'', ECoin, Some ''idle'') \<in> set cb_edges" by (simp add: cb_edges_def)
  moreover have "cb_state_id (Idle, 0) = ''idle''" "cb_guard ECoin (Idle, 0) (EVal Coin 1)" "cb_state_id (Done, 0) \<noteq> ''idle''"
    by simp_all
  ultimately show ?thesis by (metis list.set_intros(1))
qed

(* A counterexample: an end edge labelled with a visible event breaks end_is_tick. *)
lemma "\<not> model_struct cb_edges EStart cb_name (\<lambda>e. if e = EEnd then PSig Vend :: (chan, nat) event_pattern else cb_pattern e)"
  by (auto simp: model_struct_def cb_edges_def)

(* 反例：開始の辺の名前が辺列挙子の辺の名前と等しければ names_distinct を破る。 *)
lemma "\<not> model_struct cb_edges EStart (\<lambda>e. if e = EStart then cb_name ECoin else cb_name e) cb_pattern"
proof
  assume "model_struct cb_edges EStart (\<lambda>e. if e = EStart then cb_name ECoin else cb_name e) cb_pattern"
  from model_struct.names_distinct[OF this] show False by (simp add: cb_edges_def)
qed

(* 反例：開始の辺が辺列挙子の辺であれば start_not_edge を破る。 *)
lemma "\<not> model_struct ((''idle'', EStart, Some ''idle'') # cb_edges) EStart cb_name cb_pattern"
proof
  assume "model_struct ((''idle'', EStart, Some ''idle'') # cb_edges) EStart cb_name cb_pattern"
  from model_struct.start_not_edge[OF this, of "''idle''" "Some ''idle''"] show False by simp
qed

(* A counterexample: numbering both leaves of the coin edge 0 breaks leaves_numbered,
   so a model with that tree is not an interpretation. *)
lemma "leaf_ids (Op (list_all id) [Leaf 0, Leaf 0]) \<noteq> [0..<length (cb_leaves ECoin s b)]"
  by (simp add: cb_leaves_length upt_rec)

(* 論理積のほかの論理結合子の節：a ≠ b の値は、葉 a と b の真偽値から節の関数で決まる。 *)
lemma "evaluate (Op (\<lambda>bs. bs ! 0 \<noteq> bs ! 1) [Leaf 0, Op (\<lambda>bs. \<not> bs ! 0) [Leaf 1]]) [a, b] = (a \<noteq> (\<not> b))"
  by simp

(* A counterexample: a finite post-state the infinite predicate does not allow breaks trans_sound. *)
lemma "\<not> cb_trans_infinite ECoin (Idle, 0) (EVal Coin 1) (Idle, 2)"
  by simp


(* The customer: C0 --coin!three--> C1 --vend--> C2 --> [*], with the DEFS constant three = 3.
   It sends, so it uses the send expression evaluator. *)
datatype cloc = C0 | C1 | C2
datatype cedge = KStart | KCoin | KVend | KEnd

fun cu_state_id :: "cloc \<Rightarrow> state_id" where
  "cu_state_id C0 = ''c0''" | "cu_state_id C1 = ''c1''" | "cu_state_id C2 = ''c2''"

fun cu_name :: "cedge \<Rightarrow> edge_name" where
  "cu_name KStart = ''[*] --> c0''" | "cu_name KCoin = ''c0 --> c1 : coin!three''" | "cu_name KVend = ''c1 --> c2 : vend''"
| "cu_name KEnd = ''c2 --> [*]''"

fun cu_pattern :: "cedge \<Rightarrow> (chan, nat) event_pattern" where
  "cu_pattern KStart = PTau None" | "cu_pattern KCoin = PSend Coin" | "cu_pattern KVend = PSig Vend" | "cu_pattern KEnd = PTick"

fun cu_send :: "cedge \<Rightarrow> cloc \<Rightarrow> nat" where "cu_send KCoin _ = 3" | "cu_send _ _ = 0"

fun cu_trans_finite :: "cedge \<Rightarrow> cloc \<Rightarrow> (chan, nat) event \<Rightarrow> cloc list" where
  "cu_trans_finite KCoin _ _ = [C1]" | "cu_trans_finite KVend _ _ = [C2]" | "cu_trans_finite KEnd _ _ = []"
| "cu_trans_finite KStart _ _ = []"

fun cu_trans_infinite :: "cedge \<Rightarrow> cloc \<Rightarrow> (chan, nat) event \<Rightarrow> cloc \<Rightarrow> bool" where
  "cu_trans_infinite KCoin _ _ s' \<longleftrightarrow> s' = C1"
| "cu_trans_infinite KVend _ _ s' \<longleftrightarrow> s' = C2"
| "cu_trans_infinite KEnd _ _ _ \<longleftrightarrow> False"
| "cu_trans_infinite KStart _ _ _ \<longleftrightarrow> False"

interpretation customer: model
  cu_state_id "[(''c0'', KCoin, Some ''c1''), (''c1'', KVend, Some ''c2''), (''c2'', KEnd, None)]"
  KStart cu_name cu_pattern "\<lambda>_. Op (list_all id) []" "\<lambda>_. None" "\<lambda>_. None"
  "[C0]" cu_send "\<lambda>_. []" "\<lambda>_ _ _. True" "\<lambda>_ _ _. []" cu_trans_finite
  "\<lambda>s. s = C0" cu_send "\<lambda>_ _ _. True" cu_trans_infinite
proof unfold_locales
  fix e s b s' assume "s' \<in> set (cu_trans_finite e s b)" then show "cu_trans_infinite e s b s'"
    by (cases e) auto
qed (auto split: cedge.splits elim: cu_trans_infinite.elims)

(* send_sound は c!式 をもつ辺だけに課す：c!式 をもたない vend の辺で両モードの送信式評価子が異なっても、モデルである。
   送信式評価子の値は c!式 の束縛にだけ使うので、ほかの辺の値は意味をもたない。 *)
fun cu_send_other :: "cedge \<Rightarrow> cloc \<Rightarrow> nat" where "cu_send_other KCoin _ = 3" | "cu_send_other _ _ = 7"

interpretation customer_other: model
  cu_state_id "[(''c0'', KCoin, Some ''c1''), (''c1'', KVend, Some ''c2''), (''c2'', KEnd, None)]"
  KStart cu_name cu_pattern "\<lambda>_. Op (list_all id) []" "\<lambda>_. None" "\<lambda>_. None"
  "[C0]" cu_send "\<lambda>_. []" "\<lambda>_ _ _. True" "\<lambda>_ _ _. []" cu_trans_finite
  "\<lambda>s. s = C0" cu_send_other "\<lambda>_ _ _. True" cu_trans_infinite
proof unfold_locales
  fix e s b s' assume "s' \<in> set (cu_trans_finite e s b)" then show "cu_trans_infinite e s b s'"
    by (cases e) auto
qed (auto split: cedge.splits elim: cu_trans_infinite.elims)

(* 反例：c!式 をもつ coin の辺で送信式評価子が異なれば send_sound を破る。 *)
lemma "\<not> (\<forall>p e q s. (p, e, q) \<in> set [(''c0'', KCoin, Some ''c1'')] \<longrightarrow> has_send (cu_pattern e) \<longrightarrow>
         cu_send e s = (\<lambda>_ _. 4::nat) e s)"
  by auto


(* 辺のヒント：コインボックスのヒントは model_hints を満たす。状態変数は n だけである。 *)
fun cb_var :: "state \<Rightarrow> var_name \<Rightarrow> nat option" where
  "cb_var (_, n) x = (if x = ''n'' then Some n else None)"

lemma cb_var_determines: "cb_state_id s1 = cb_state_id s2 \<Longrightarrow> cb_var s1 = cb_var s2 \<Longrightarrow> s1 = s2"
  by (cases s1; cases s2; rename_tac l1 n1 l2 n2; case_tac l1; case_tac l2) (auto dest: fun_cong[where x = "''n''"])

lemma cb_reads_same:
  "cb_reads e = Some rs \<Longrightarrow> cb_state_id s1 = cb_state_id s2 \<Longrightarrow> (\<forall>x \<in> set rs. cb_var s1 x = cb_var s2 x) \<Longrightarrow> s1 = s2"
  by (cases s1; cases s2; rename_tac l1 n1 l2 n2; case_tac l1; case_tac l2) auto

interpretation coin_box_hints: model_hints
  cb_state_id cb_edges EStart cb_name cb_pattern cb_tree cb_reads cb_writes
  cb_init_finite "\<lambda>_ _. 0" cb_input cb_guard cb_leaves cb_trans_finite cb_var
proof unfold_locales
  fix s1 s2 assume "cb_state_id s1 = cb_state_id s2" "cb_var s1 = cb_var s2"
  then show "s1 = s2" by (rule cb_var_determines)
next
  fix e ws s' s b x assume "cb_writes e = Some ws" "s' \<in> set (cb_trans_finite e s b)" "x \<notin> set ws"
  then show "cb_var s' x = cb_var s x"
    by (induct e s b rule: cb_trans_finite.induct) auto
next
  fix p e q rs s1 s2 b assume "cb_reads e = Some rs" "cb_state_id s1 = cb_state_id s2"
    "\<forall>x \<in> set rs. cb_var s1 x = cb_var s2 x"
  then have "s1 = s2" by (rule cb_reads_same)
  then show "cb_guard e s1 b = cb_guard e s2 b \<and>
       (has_send (cb_pattern e) \<longrightarrow> (\<lambda>_ _. 0) e s1 = (\<lambda>_ _. 0::nat) e s2) \<and>
       (q \<noteq> None \<and> cb_guard e s1 b \<longrightarrow>
         (\<lambda>s' x. if (case cb_writes e of Some ws \<Rightarrow> x \<in> set ws | None \<Rightarrow> True) then cb_var s' x else None)
           ` set (cb_trans_finite e s1 b) =
         (\<lambda>s' x. if (case cb_writes e of Some ws \<Rightarrow> x \<in> set ws | None \<Rightarrow> True) then cb_var s' x else None)
           ` set (cb_trans_finite e s2 b))" by simp
qed

(* 送信式評価子と遷移子の事前条件：c!式 をもたない辺の送る値と、ガードが偽のイベントと終端の辺の事後状態は、ヒントの条件を受けない。
   ✓ の辺は何も読まないと宣言してもよい。送る値は n を返し、遷移子は coin_box_lax の遷移子である。 *)
fun lx_reads :: "edge \<Rightarrow> var_name list option" where
  "lx_reads EEnd = Some []" | "lx_reads _ = Some [''n'']"

interpretation coin_box_lax_hints: model_hints
  cb_state_id cb_edges EStart cb_name cb_pattern cb_tree lx_reads cb_writes
  cb_init_finite "\<lambda>_ s. snd s" cb_input cb_guard cb_leaves lx_trans cb_var
proof unfold_locales
  fix s1 s2 assume "cb_state_id s1 = cb_state_id s2" "cb_var s1 = cb_var s2"
  then show "s1 = s2" by (rule cb_var_determines)
next
  fix p e t ws s' s b x assume "(p, e, Some t) \<in> set cb_edges" "cb_guard e s b" "cb_writes e = Some ws"
    "s' \<in> set (lx_trans e s b)" "x \<notin> set ws"
  then show "cb_var s' x = cb_var s x"
    by (simp add: lx_trans_applied) (induct e s b rule: cb_trans_finite.induct, auto)
next
  fix p e q rs s1 s2 b assume e: "(p, e, q) \<in> set cb_edges" and rs: "lx_reads e = Some rs"
    and same: "cb_state_id s1 = cb_state_id s2" "\<forall>x \<in> set rs. cb_var s1 x = cb_var s2 x"
  show "cb_guard e s1 b = cb_guard e s2 b \<and>
       (has_send (cb_pattern e) \<longrightarrow> (\<lambda>_ s. snd s) e s1 = (\<lambda>_ s. snd s) e s2) \<and>
       (q \<noteq> None \<and> cb_guard e s1 b \<longrightarrow>
         (\<lambda>s' x. if (case cb_writes e of Some ws \<Rightarrow> x \<in> set ws | None \<Rightarrow> True) then cb_var s' x else None)
           ` set (lx_trans e s1 b) =
         (\<lambda>s' x. if (case cb_writes e of Some ws \<Rightarrow> x \<in> set ws | None \<Rightarrow> True) then cb_var s' x else None)
           ` set (lx_trans e s2 b))"
  proof (cases "e = EEnd")
    case True
    then show ?thesis using e by (auto simp: cb_edges_def)
  next
    case False
    then have "cb_reads e = Some rs" using rs by (cases e) auto
    then have "s1 = s2" using same by (rule cb_reads_same)
    then show ?thesis by simp
  qed
qed

(* 反例：状態変数を1つも返さない var は var_determines を破る（n だけが違う2つの状態が同じ var をもつ）。
   この条件がなければ、var をそう選ぶだけで writes_sound と reads_sound は何も課さない。 *)
lemma "\<not> (\<forall>s1 s2. cb_state_id s1 = cb_state_id s2 \<longrightarrow> (\<lambda>_ _. None :: nat option) s1 = (\<lambda>_ _. None) s2 \<longrightarrow> s1 = s2)"
proof -
  have "cb_state_id (Idle, 0) = cb_state_id (Idle, 1)" "(Idle, 0) \<noteq> (Idle, (1::nat))" by simp_all
  then show ?thesis by blast
qed

(* 反例：書き換える状態変数を writes から漏らすと writes_sound を破る（vend は n を書き換える）。 *)
lemma "\<not> (\<forall>s s' b x. s' \<in> set (cb_trans_finite EVend s b) \<longrightarrow> x \<notin> set [] \<longrightarrow> cb_var s' x = cb_var s x)"
proof -
  have "(Done, 0) \<in> set (cb_trans_finite EVend (Idle, 2) (ESig Vend))" by simp
  moreover have "cb_var (Done, 0) ''n'' \<noteq> cb_var (Idle, 2) ''n''" by simp
  ultimately show ?thesis by (metis empty_iff list.set(1))
qed

(* 反例：読む状態変数を reads から漏らすと reads_sound を破る（vend のガードは n を読む）。 *)
lemma "\<not> (\<forall>s1 s2 b. cb_state_id s1 = cb_state_id s2 \<longrightarrow> (\<forall>x \<in> set []. cb_var s1 x = cb_var s2 x) \<longrightarrow>
         cb_guard EVend s1 b = cb_guard EVend s2 b)"
proof -
  have "cb_state_id (Idle, 2) = cb_state_id (Idle, 0)" "cb_guard EVend (Idle, 2) (ESig Vend) \<noteq> cb_guard EVend (Idle, 0) (ESig Vend)"
    by simp_all
  then show ?thesis by (metis empty_iff list.set(1))
qed


(* Promotion が局所の tau から生成する辺の束縛：元のイベントパターンの受信を入力子の値ごとに束縛し、どのイベントも内部イベントである。 *)
lemma "pattern_events_finite 0 (\<lambda>c. if c = ''rs'' then [1, 2 :: nat] else []) (PTau (Some (PRecv ''rs''))) =
         [ETau (Some (EVal ''rs'' 1)), ETau (Some (EVal ''rs'' 2))]"
      "map internal (pattern_events_finite 0 (\<lambda>c. if c = ''rs'' then [1, 2 :: nat] else []) (PTau (Some (PRecv ''rs'')))) = [True, True]"
  by simp_all

(* 反例：ETau で包まない受信のイベントは内部イベントでない。 *)
lemma "\<not> internal (EVal ''rs'' (1 :: nat))"
  by simp

(* 対称判定子：ロックは保持者 0 と 1 を区別しないので、0 と 1 を同じ類にする対称判定子について model_symmetry を満たす。
   Free --take?x--> Held x --rel--> Free。入力子は 0 と 1 を並べる。 *)
datatype lchan = Take | Rel
datatype lloc = Free | Held nat
datatype ledge = LStart | LTake | LRel

fun lk_state_id :: "lloc \<Rightarrow> state_id" where "lk_state_id Free = ''free''" | "lk_state_id (Held _) = ''held''"

fun lk_name :: "ledge \<Rightarrow> edge_name" where
  "lk_name LStart = ''[*] --> free''" | "lk_name LTake = ''free --> held : take?x ; ; h' = x''" | "lk_name LRel = ''held --> free : rel''"

fun lk_pattern :: "ledge \<Rightarrow> (lchan, nat) event_pattern" where
  "lk_pattern LStart = PTau None" | "lk_pattern LTake = PRecv Take" | "lk_pattern LRel = PSig Rel"

fun lk_input :: "lchan \<Rightarrow> nat list" where "lk_input Take = [0, 1]" | "lk_input Rel = []"

fun lk_trans :: "ledge \<Rightarrow> lloc \<Rightarrow> (lchan, nat) event \<Rightarrow> lloc list" where
  "lk_trans LTake Free (EVal Take v) = [Held v]"
| "lk_trans LRel (Held _) _ = [Free]"
| "lk_trans _ _ _ = []"

fun lk_perm :: "(nat \<Rightarrow> nat) \<Rightarrow> lloc \<Rightarrow> lloc" where
  "lk_perm \<pi> Free = Free" | "lk_perm \<pi> (Held v) = Held (\<pi> v)"

definition lk_sym :: "nat \<Rightarrow> nat \<Rightarrow> bool" where "lk_sym v w \<longleftrightarrow> v = w \<or> (v < 2 \<and> w < 2)"

lemma lk_admissible_input: "admissible lk_sym \<pi> \<Longrightarrow> v < 2 \<longleftrightarrow> \<pi> v < 2"
  unfolding admissible_def lk_sym_def by (metis not_less)

lemma lk_trans_iff: "s' \<in> set (lk_trans e s b) \<longleftrightarrow>
    (e = LTake \<and> s = Free \<and> (\<exists>v. b = EVal Take v \<and> s' = Held v)) \<or> (e = LRel \<and> (\<exists>w. s = Held w) \<and> s' = Free)"
  by (cases "(e, s, b)" rule: lk_trans.cases) auto

lemma perm_event_val: "perm_event \<pi> b = EVal c w \<longleftrightarrow> (\<exists>v. b = EVal c v \<and> w = \<pi> v)"
  by (cases "(\<pi>, b)" rule: perm_event.cases) auto

lemma lk_perm_free: "lk_perm \<pi> s = Free \<longleftrightarrow> s = Free" by (cases s) auto
lemma lk_perm_held: "lk_perm \<pi> s = Held w \<longleftrightarrow> (\<exists>v. s = Held v \<and> w = \<pi> v)" by (cases s) auto

interpretation lock: model_symmetry
  lk_state_id "[(''free'', LTake, Some ''held''), (''held'', LRel, Some ''free'')]" LStart lk_name lk_pattern "\<lambda>_. Op (list_all id) []"
  "\<lambda>_. None" "\<lambda>_. None"
  "[Free]" "\<lambda>_ _. 0" lk_input "\<lambda>_ _ _. True" "\<lambda>_ _ _. []" lk_trans lk_sym lk_perm
proof unfold_locales
  show "equivp lk_sym" by (rule equivpI) (auto simp: reflp_def symp_def transp_def lk_sym_def)
next
  fix s show "lk_perm id s = s" by (cases s) auto
next
  fix \<pi> \<sigma> s show "lk_perm (\<pi> \<circ> \<sigma>) s = lk_perm \<pi> (lk_perm \<sigma> s)" by (cases s) auto
next
  fix \<pi> s show "lk_state_id (lk_perm \<pi> s) = lk_state_id s" by (cases s) auto
next
  fix \<pi> s show "s \<in> set [Free] \<longleftrightarrow> lk_perm \<pi> s \<in> set [Free]" by (cases s) auto
next
  fix \<pi> v c assume "admissible lk_sym \<pi>"
  then show "v \<in> set (lk_input c) \<longleftrightarrow> \<pi> v \<in> set (lk_input c)"
    using lk_admissible_input[of \<pi>] by (cases c) (auto simp: less_2_cases_iff)
next
  fix \<pi> s' e s b assume "admissible lk_sym \<pi>"
  then have "inj \<pi>" by (simp add: admissible_def bij_is_inj)
  then show "s' \<in> set (lk_trans e s b) \<longleftrightarrow> lk_perm \<pi> s' \<in> set (lk_trans e (lk_perm \<pi> s) (perm_event \<pi> b))"
    by (auto simp: lk_trans_iff perm_event_val lk_perm_free lk_perm_held inj_eq)
next
  fix p e q s' s b assume "(p, e, Some q) \<in> set [(''free'', LTake, Some ''held''), (''held'', LRel, Some ''free'')]"
    "lk_state_id s = p" "s' \<in> set (lk_trans e s b)"
  then show "lk_state_id s' = q" by (auto simp: lk_trans_iff)
qed auto

(* 反例：0 と 1 を同じ類にしない対称判定子（すべての値を1つの類にする）では、0 を 5 に移す置換が入力子を閉じない。 *)
lemma "admissible (\<lambda>_ _. True) (\<lambda>n::nat. if n = 0 then 5 else if n = 5 then 0 else n) \<and>
       0 \<in> set (lk_input Take) \<and> (\<lambda>n::nat. if n = 0 then 5 else if n = 5 then 0 else n) 0 \<notin> set (lk_input Take)"
  unfolding admissible_def by (auto intro!: o_bij[where g = "\<lambda>n::nat. if n = 0 then 5 else if n = 5 then 0 else n"] simp: fun_eq_iff)

(* 対称判定子が同値関係であるとき、許される置換の合成は許される置換である（perm_comp が述べる合成）。 *)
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

(* 反例：隣り合う値を真とする述語は推移的でなく同値関係でない。
   0 と 1 を入れ替える置換と 1 と 2 を入れ替える置換はそれぞれ許されるが、合成は 2 を 0 に移すので許されない。 *)
definition near :: "nat \<Rightarrow> nat \<Rightarrow> bool" where "near v w \<longleftrightarrow> v \<le> w + 1 \<and> w \<le> v + 1"

definition swap01 :: "nat \<Rightarrow> nat" where "swap01 n = (if n = 0 then 1 else if n = 1 then 0 else n)"
definition swap12 :: "nat \<Rightarrow> nat" where "swap12 n = (if n = 1 then 2 else if n = 2 then 1 else n)"

lemma near_not_equivp: "\<not> equivp near"
proof
  assume "equivp near"
  moreover have "near 0 1" "near 1 2" "\<not> near 0 2" by (simp_all add: near_def)
  ultimately show False by (meson equivp_transp)
qed

lemma swap01_admissible: "admissible near swap01"
proof -
  have "swap01 \<circ> swap01 = id" by (simp add: fun_eq_iff swap01_def)
  then have "bij swap01" by (metis o_bij)
  moreover have "near v (swap01 v)" for v by (simp add: near_def swap01_def)
  ultimately show ?thesis by (simp add: admissible_def)
qed

lemma swap12_admissible: "admissible near swap12"
proof -
  have "swap12 \<circ> swap12 = id" by (simp add: fun_eq_iff swap12_def)
  then have "bij swap12" by (metis o_bij)
  moreover have "near v (swap12 v)" for v by (simp add: near_def swap12_def)
  ultimately show ?thesis by (simp add: admissible_def)
qed

lemma "\<not> equivp near \<and> admissible near swap01 \<and> admissible near swap12 \<and> \<not> admissible near (swap01 \<circ> swap12)"
proof -
  have "\<not> near 2 ((swap01 \<circ> swap12) 2)" by (simp add: near_def swap01_def swap12_def)
  then show ?thesis using near_not_equivp swap01_admissible swap12_admissible by (auto simp: admissible_def)
qed

(* 反例：値をその類の外に移す置換（錠の 1 と 2 を入れ替える置換）は許されず、入力子を閉じない。 *)
lemma "\<not> admissible lk_sym swap12 \<and> 1 \<in> set (lk_input Take) \<and> swap12 1 \<notin> set (lk_input Take)"
proof -
  have "\<not> lk_sym 1 (swap12 1)" by (simp add: lk_sym_def swap12_def)
  then have "\<not> admissible lk_sym swap12" by (auto simp: admissible_def)
  then show ?thesis by (simp add: swap12_def)
qed

(* 反例：コインボックスは n を区別するので、0 と 1 を入れ替える置換について trans_perm を破る。 *)
lemma "(Idle, 1) \<in> set (cb_trans_finite ECoin (Idle, 0) (EVal Coin 1)) \<and>
       (Idle, 0) \<notin> set (cb_trans_finite ECoin (Idle, 1) (perm_event (\<lambda>n::nat. if n = 0 then 1 else if n = 1 then 0 else n) (EVal Coin 1)))"
  by simp

end
