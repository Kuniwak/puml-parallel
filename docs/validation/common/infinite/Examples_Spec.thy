(* The coin box and the customer of ../finite/examples.py, given as every part of
   MODEL_ja.md (Model_Spec), and proved to meet its soundness conditions by interpretation. *)
theory Examples_Spec imports Model_Spec begin

datatype chan = Coin | Vend

(* The coin box. *)
datatype loc = Idle | Done
datatype edge = ECoin | EVend | ERefund | EEnd
type_synonym state = "loc \<times> nat"

definition cb_init_finite :: "state list" where "cb_init_finite = [(Idle, 0)]"
definition cb_init_infinite :: "state \<Rightarrow> bool" where "cb_init_infinite s \<longleftrightarrow> s = (Idle, 0)"

fun cb_state_id :: "state \<Rightarrow> state_id" where
  "cb_state_id (Idle, _) = ''idle''" | "cb_state_id (Done, _) = ''done''"

definition cb_edges :: "(state_id \<times> edge \<times> state_id option) list" where
  "cb_edges = [(''idle'', ECoin, Some ''idle''), (''idle'', EVend, Some ''done''),
               (''idle'', ERefund, Some ''idle''), (''done'', EEnd, None)]"

fun cb_label :: "edge \<Rightarrow> edge_name \<times> (chan, nat) event" where
  "cb_label ECoin = (''idle --> idle : coin?x ; x > 0 and n + x <= 3 ; n' = n + x'', Recv Coin)"
| "cb_label EVend = (''idle --> done : vend ; n >= 2 ; n' = n - 2'', Sig Vend)"
| "cb_label ERefund = (''idle --> idle : tau ; n == 3 ; n' = 0'', Tau None)"
| "cb_label EEnd = (''done --> [*]'', Tick)"

fun cb_input :: "chan \<Rightarrow> nat list" where "cb_input Coin = [1, 2]" | "cb_input Vend = []"

(* The guard analyser: one value per leaf, the same number for every state and event. *)
fun cb_leaves :: "edge \<Rightarrow> state \<Rightarrow> (chan, nat) bound_event \<Rightarrow> bool list" where
  "cb_leaves ECoin (_, n) (BVal Coin x) = [0 < x, n + x \<le> 3]"
| "cb_leaves ECoin _ _ = [False, False]"
| "cb_leaves EVend (_, n) _ = [2 \<le> n]"
| "cb_leaves ERefund (_, n) _ = [n = 3]"
| "cb_leaves EEnd _ _ = []"

fun cb_tree :: "edge \<Rightarrow> gtree" where
  "cb_tree ECoin = And [Leaf 0, Leaf 1]" | "cb_tree EVend = Leaf 0"
| "cb_tree ERefund = Leaf 0" | "cb_tree EEnd = And []"

fun cb_guard :: "edge \<Rightarrow> state \<Rightarrow> (chan, nat) bound_event \<Rightarrow> bool" where
  "cb_guard ECoin (_, n) (BVal Coin x) \<longleftrightarrow> 0 < x \<and> n + x \<le> 3"
| "cb_guard ECoin _ _ \<longleftrightarrow> False"
| "cb_guard EVend (_, n) _ \<longleftrightarrow> 2 \<le> n"
| "cb_guard ERefund (_, n) _ \<longleftrightarrow> n = 3"
| "cb_guard EEnd _ _ \<longleftrightarrow> True"

fun de_nat :: "json \<Rightarrow> nat option" where
  "de_nat (JNum i) = (if 0 \<le> i then Some (nat i) else None)" | "de_nat _ = None"

fun cb_guard_json :: "edge \<Rightarrow> json list \<Rightarrow> bool" where
  "cb_guard_json ECoin [jn, jx] \<longleftrightarrow>
     (case (de_nat jn, de_nat jx) of (Some n, Some x) \<Rightarrow> 0 < x \<and> n + x \<le> 3 | _ \<Rightarrow> False)"
| "cb_guard_json EVend [jn] \<longleftrightarrow> (case de_nat jn of Some n \<Rightarrow> 2 \<le> n | None \<Rightarrow> False)"
| "cb_guard_json ERefund [jn] \<longleftrightarrow> (case de_nat jn of Some n \<Rightarrow> n = 3 | None \<Rightarrow> False)"
| "cb_guard_json EEnd [_] \<longleftrightarrow> True"
| "cb_guard_json _ _ \<longleftrightarrow> False"

fun cb_trans_finite :: "edge \<Rightarrow> state \<Rightarrow> (chan, nat) bound_event \<Rightarrow> state list" where
  "cb_trans_finite ECoin (_, n) (BVal Coin x) = [(Idle, n + x)]"
| "cb_trans_finite EVend (_, n) _ = [(Done, n - 2)]"
| "cb_trans_finite ERefund _ _ = [(Idle, 0)]"
| "cb_trans_finite _ _ _ = []"

fun cb_trans_infinite :: "edge \<Rightarrow> state \<Rightarrow> (chan, nat) bound_event \<Rightarrow> state \<Rightarrow> bool" where
  "cb_trans_infinite ECoin (_, n) (BVal Coin x) s' \<longleftrightarrow> s' = (Idle, n + x)"
| "cb_trans_infinite EVend (_, n) _ s' \<longleftrightarrow> s' = (Done, n - 2)"
| "cb_trans_infinite ERefund _ _ s' \<longleftrightarrow> s' = (Idle, 0)"
| "cb_trans_infinite _ _ _ _ \<longleftrightarrow> False"

lemma cb_leaves_length:
  "length (cb_leaves e s b) = (case e of ECoin \<Rightarrow> 2 | EVend \<Rightarrow> 1 | ERefund \<Rightarrow> 1 | EEnd \<Rightarrow> 0)"
  by (induct e s b rule: cb_leaves.induct) auto

(* 辺のヒント：どの辺も n だけを読み、n だけを書き換える。終端の辺は何も書き換えない。 *)
fun cb_reads :: "edge \<Rightarrow> var_name list option" where "cb_reads _ = Some [''n'']"
fun cb_writes :: "edge \<Rightarrow> var_name list option" where
  "cb_writes EEnd = Some []" | "cb_writes _ = Some [''n'']"

fun cb_ser :: "state \<Rightarrow> json list" where "cb_ser (_, n) = [JNum (int n)]"
fun cb_ser_param :: "(chan, nat) bound_event \<Rightarrow> json list" where
  "cb_ser_param (BVal _ x) = [JNum (int x)]" | "cb_ser_param (BTau (Some b)) = cb_ser_param b" | "cb_ser_param _ = []"

lemma cb_guard_json_ok:
  "binds v ks (snd (cb_label e)) b \<Longrightarrow> cb_guard_json e (cb_ser s @ cb_ser_param b) = cb_guard e s b"
  by (cases s; cases e) auto

lemma cb_lands_finite:
  "(p, e, Some q) \<in> set cb_edges \<Longrightarrow> cb_state_id s = p \<Longrightarrow> s' \<in> set (cb_trans_finite e s b) \<Longrightarrow> cb_state_id s' = q"
  by (induct e s b rule: cb_trans_finite.induct) (auto simp: cb_edges_def)

lemma cb_lands_infinite:
  "(p, e, Some q) \<in> set cb_edges \<Longrightarrow> cb_state_id s = p \<Longrightarrow> cb_trans_infinite e s b s' \<Longrightarrow> cb_state_id s' = q"
  by (induct e s b s' rule: cb_trans_infinite.induct) (auto simp: cb_edges_def)

interpretation coin_box: model
  "[''idle'', ''done'']" "\<lambda>_. [(''n'', ''nat'')]" cb_state_id cb_edges cb_label cb_tree cb_ser cb_ser_param
  cb_reads cb_writes
  cb_init_finite "\<lambda>_ _ _. 0" "\<lambda>_. []" cb_input cb_guard cb_guard_json cb_leaves cb_trans_finite
  cb_init_infinite "\<lambda>_ _ _. 0" cb_guard cb_guard_json cb_trans_infinite
proof unfold_locales
  fix e s b show "leaf_ids (cb_tree e) = [0..<length (cb_leaves e s b)]"
    by (cases e) (simp_all add: cb_leaves_length upt_rec)
next
  fix e s b show "cb_guard e s b = evaluate (cb_tree e) (cb_leaves e s b)"
    by (induct e s b rule: cb_leaves.induct) auto
next
  fix e s b s' assume "s' \<in> set (cb_trans_finite e s b)" then show "cb_trans_infinite e s b s'"
    by (induct e s b rule: cb_trans_finite.induct) auto
next
  fix e s b assume "b \<in> set (bind (\<lambda>_. 0) (\<lambda>_. []) cb_input [] (snd (cb_label e)))"
  then show "cb_guard_json e (cb_ser s @ cb_ser_param b) = cb_guard e s b"
    by (rule cb_guard_json_ok[OF bind_binds])
next
  fix e s b assume "binds (\<lambda>_. 0) [] (snd (cb_label e)) b"
  then show "cb_guard_json e (cb_ser s @ cb_ser_param b) = cb_guard e s b"
    by (rule cb_guard_json_ok)
qed (auto simp: cb_edges_def cb_init_finite_def cb_init_infinite_def
         intro: cb_lands_finite cb_lands_infinite)

(* A counterexample: a ser_param that gives a hidden event no channel parameters breaks ser_param_hidden. Hiding coin
   would leave the guard of the coin edge, which reads x, without x in the JSON. *)
fun cb_ser_param_bare :: "(chan, nat) bound_event \<Rightarrow> json list" where
  "cb_ser_param_bare (BVal _ x) = [JNum (int x)]" | "cb_ser_param_bare _ = []"
lemma "cb_ser_param_bare (BTau (Some (BVal Coin 1))) \<noteq> cb_ser_param_bare (BVal Coin 1)"
  by simp

(* A counterexample: an end edge labelled with a visible event breaks end_is_tick. *)
lemma "\<not> model_struct [''idle'', ''done''] cb_edges
         (\<lambda>e. if e = EEnd then (''done --> [*]'', Sig Vend :: (chan, nat) event) else cb_label e) cb_ser_param"
  by (auto simp: model_struct_def cb_edges_def)

(* A counterexample: a structural guard that ignores its arguments breaks guard_json_finite_sound. *)
lemma "\<not> (\<forall>e s b. b \<in> set (bind (\<lambda>_. 0 :: nat) (\<lambda>_. []) cb_input [] (snd (cb_label e))) \<longrightarrow>
         (\<lambda>_ _. True) e (cb_ser s @ cb_ser_param b) = cb_guard e s b)"
proof -
  have "BVal Coin 1 \<in> set (bind (\<lambda>_. 0 :: nat) (\<lambda>_. []) cb_input [] (snd (cb_label ECoin)))" by simp
  moreover have "\<not> cb_guard ECoin (Idle, 3) (BVal Coin 1)" by simp
  ultimately show ?thesis by (metis append_Cons)
qed

(* A counterexample: a post-state outside the edge's destination breaks trans_finite_lands. *)
lemma "\<not> (\<forall>p e q s b s'. (p, e, Some q) \<in> set cb_edges \<longrightarrow> cb_state_id s = p \<longrightarrow>
         s' \<in> set ((\<lambda>_ _ _. [(Done, 0)]) e s b) \<longrightarrow> cb_state_id s' = q)"
proof -
  have "(''idle'', ECoin, Some ''idle'') \<in> set cb_edges" by (simp add: cb_edges_def)
  moreover have "cb_state_id (Idle, 0) = ''idle''" "cb_state_id (Done, 0) \<noteq> ''idle''" by simp_all
  ultimately show ?thesis by (metis list.set_intros(1))
qed

(* A counterexample: numbering both leaves of the coin edge 0 breaks leaves_numbered,
   so a model with that tree is not an interpretation. *)
lemma "leaf_ids (And [Leaf 0, Leaf 0]) \<noteq> [0..<length (cb_leaves ECoin s b)]"
  by (simp add: cb_leaves_length upt_rec)

(* A counterexample: a finite post-state the infinite predicate does not allow breaks trans_sound. *)
lemma "\<not> cb_trans_infinite ECoin (Idle, 0) (BVal Coin 1) (Idle, 2)"
  by simp


(* The customer: C0 --coin!three--> C1 --vend--> C2 --> [*], with the DEFS constant three = 3.
   It sends, so it uses the send-value part. *)
datatype cloc = C0 | C1 | C2
datatype cedge = KCoin | KVend | KEnd

fun cu_state_id :: "cloc \<Rightarrow> state_id" where
  "cu_state_id C0 = ''c0''" | "cu_state_id C1 = ''c1''" | "cu_state_id C2 = ''c2''"

fun cu_label :: "cedge \<Rightarrow> edge_name \<times> (chan, nat) event" where
  "cu_label KCoin = (''c0 --> c1 : coin!three'', Send Coin)"
| "cu_label KVend = (''c1 --> c2 : vend'', Sig Vend)"
| "cu_label KEnd = (''c2 --> [*]'', Tick)"

fun cu_send :: "cedge \<Rightarrow> cloc \<Rightarrow> nat list \<Rightarrow> nat" where "cu_send KCoin _ _ = 3" | "cu_send _ _ _ = 0"

fun cu_trans_finite :: "cedge \<Rightarrow> cloc \<Rightarrow> (chan, nat) bound_event \<Rightarrow> cloc list" where
  "cu_trans_finite KCoin _ _ = [C1]" | "cu_trans_finite KVend _ _ = [C2]" | "cu_trans_finite KEnd _ _ = []"

fun cu_trans_infinite :: "cedge \<Rightarrow> cloc \<Rightarrow> (chan, nat) bound_event \<Rightarrow> cloc \<Rightarrow> bool" where
  "cu_trans_infinite KCoin _ _ s' \<longleftrightarrow> s' = C1"
| "cu_trans_infinite KVend _ _ s' \<longleftrightarrow> s' = C2"
| "cu_trans_infinite KEnd _ _ _ \<longleftrightarrow> False"

interpretation customer: model
  "[''c0'', ''c1'', ''c2'']" "\<lambda>_. []" cu_state_id
  "[(''c0'', KCoin, Some ''c1''), (''c1'', KVend, Some ''c2''), (''c2'', KEnd, None)]"
  cu_label "\<lambda>_. And []" "\<lambda>_. []" "\<lambda>_. []" "\<lambda>_. None" "\<lambda>_. None"
  "[C0]" cu_send "\<lambda>_. []" "\<lambda>_. []" "\<lambda>_ _ _. True" "\<lambda>_ _. True" "\<lambda>_ _ _. []" cu_trans_finite
  "\<lambda>s. s = C0" cu_send "\<lambda>_ _ _. True" "\<lambda>_ _. True" cu_trans_infinite
proof unfold_locales
  fix e s b s' assume "s' \<in> set (cu_trans_finite e s b)" then show "cu_trans_infinite e s b s'"
    by (cases e) auto
qed (auto split: cedge.splits elim: cu_trans_infinite.elims)


(* 辺のヒント：コインボックスのヒントは model_hints を満たす。 *)
abbreviation cb_var :: "state \<Rightarrow> var_name \<Rightarrow> json option" where
  "cb_var \<equiv> var_json (\<lambda>_. [(''n'', ''nat'')]) cb_state_id cb_ser"

lemma cb_reads_same:
  "cb_reads e = Some rs \<Longrightarrow> cb_state_id s1 = cb_state_id s2 \<Longrightarrow> (\<forall>x \<in> set rs. cb_var s1 x = cb_var s2 x) \<Longrightarrow> s1 = s2"
  by (cases s1; cases s2; rename_tac l1 n1 l2 n2; case_tac l1; case_tac l2) (auto simp: var_json_def)

interpretation coin_box_hints: model_hints
  "[''idle'', ''done'']" "\<lambda>_. [(''n'', ''nat'')]" cb_state_id cb_edges cb_label cb_tree cb_ser cb_ser_param
  cb_reads cb_writes
  cb_init_finite "\<lambda>_ _ _. 0" "\<lambda>_. []" cb_input cb_guard cb_guard_json cb_leaves cb_trans_finite
proof unfold_locales
  fix e ws s' s b x assume "cb_writes e = Some ws" "s' \<in> set (cb_trans_finite e s b)" "x \<notin> set ws"
  then show "cb_var s' x = cb_var s x"
    by (induct e s b rule: cb_trans_finite.induct) (auto simp: var_json_def)
next
  fix e rs s1 s2 b ks assume "cb_reads e = Some rs" "cb_state_id s1 = cb_state_id s2"
    "\<forall>x \<in> set rs. cb_var s1 x = cb_var s2 x"
  then have "s1 = s2" by (rule cb_reads_same)
  then show "cb_guard e s1 b = cb_guard e s2 b \<and> (\<lambda>_ _ _. 0) e s1 ks = (\<lambda>_ _ _. 0::nat) e s2 ks \<and>
       (\<lambda>s'. map (cb_var s') (case cb_writes e of Some ws \<Rightarrow> ws | None \<Rightarrow> map fst [(''n'', ''nat'')]))
         ` set (cb_trans_finite e s1 b) =
       (\<lambda>s'. map (cb_var s') (case cb_writes e of Some ws \<Rightarrow> ws | None \<Rightarrow> map fst [(''n'', ''nat'')]))
         ` set (cb_trans_finite e s2 b)" by simp
qed

(* 反例：書き換える状態変数を writes から漏らすと writes_sound を破る（vend は n を書き換える）。 *)
lemma "\<not> (\<forall>s s' b x. s' \<in> set (cb_trans_finite EVend s b) \<longrightarrow> x \<notin> set [] \<longrightarrow> cb_var s' x = cb_var s x)"
proof -
  have "(Done, 0) \<in> set (cb_trans_finite EVend (Idle, 2) (BSig Vend))" by simp
  moreover have "cb_var (Done, 0) ''n'' \<noteq> cb_var (Idle, 2) ''n''" by (simp add: var_json_def)
  ultimately show ?thesis by (metis empty_iff list.set(1))
qed

(* 反例：読む状態変数を reads から漏らすと reads_sound を破る（vend のガードは n を読む）。 *)
lemma "\<not> (\<forall>s1 s2 b. cb_state_id s1 = cb_state_id s2 \<longrightarrow> (\<forall>x \<in> set []. cb_var s1 x = cb_var s2 x) \<longrightarrow>
         cb_guard EVend s1 b = cb_guard EVend s2 b)"
proof -
  have "cb_state_id (Idle, 2) = cb_state_id (Idle, 0)" "cb_guard EVend (Idle, 2) (BSig Vend) \<noteq> cb_guard EVend (Idle, 0) (BSig Vend)"
    by simp_all
  then show ?thesis by (metis empty_iff list.set(1))
qed


(* インスタンスのイベントの束縛：辞書 rs のキー列挙子は [1, 2] であり、送る値はインスタンスのキーの10倍である。 *)
definition rs_keys :: "string \<Rightarrow> nat list" where "rs_keys d = (if d = ''rs'' then [1, 2] else [])"

(* 局所の送信は、キー列挙子のキーごとに、入力子によらずそのインスタンスの送る値だけに束縛する。 *)
lemma "bind (\<lambda>ks. 10 * hd ks) rs_keys (\<lambda>_. []) [] (Inst ''rs'' (Send ''accept'')) =
         [BInst 1 (BVal ''accept'' 10), BInst 2 (BVal ''accept'' 20)]"
  by (simp add: rs_keys_def)

(* 反例：送信を (キー, 値) の受信として入力子で標本化すると、入力子にない値を束縛しない。
   入力子が空なら、局所の送信のどの値も束縛しない。 *)
lemma "bind (\<lambda>ks. 10 * hd ks) rs_keys (\<lambda>_. []) [] (Recv ''accept'') = []"
  by simp

(* 反例：キー列挙子にないキーは、有限モードでは束縛せず、無限モードでは束縛する。 *)
lemma "BInst 3 (BVal ''accept'' 30) \<notin> set (bind (\<lambda>ks. 10 * hd ks) rs_keys (\<lambda>_. []) [] (Inst ''rs'' (Send ''accept'')))"
      "binds (\<lambda>ks. 10 * hd ks) [] (Inst ''rs'' (Send ''accept'')) (BInst (3 :: nat) (BVal ''accept'' 30))"
  by (simp_all add: rs_keys_def)

(* 入れ子のインスタンス：外側のキーから束縛し、局所の受信は入力子の値に、局所の送信は外側から順のキーのリストで決まる値に束縛する。 *)
lemma "bind (\<lambda>_. 0) (\<lambda>d. if d = ''rs'' then [1, 2] else [7 :: nat]) (\<lambda>_. [5]) [] (Inst ''rs'' (Inst ''xs'' (Recv ''c''))) =
         [BInst 1 (BInst 7 (BVal ''c'' 5)), BInst 2 (BInst 7 (BVal ''c'' 5))]"
      "bind (\<lambda>ks. 10 * ks ! 0 + ks ! 1) (\<lambda>d. if d = ''rs'' then [1, 2] else [7 :: nat]) (\<lambda>_. []) [] (Inst ''rs'' (Inst ''xs'' (Send ''c''))) =
         [BInst 1 (BInst 7 (BVal ''c'' 17)), BInst 2 (BInst 7 (BVal ''c'' 27))]"
  by simp_all

(* 反例：キーのリストを内側のキーから順に並べると、キー 1・7 のインスタンスは 71 を送る。
   bind と binds は外側から順のキーのリスト [1, 7] を送信値子に渡すので、71 を束縛しない。 *)
lemma "BInst 1 (BInst 7 (BVal ''c'' 71)) \<notin>
         set (bind (\<lambda>ks. 10 * ks ! 0 + ks ! 1) (\<lambda>d. if d = ''rs'' then [1, 2] else [7 :: nat]) (\<lambda>_. []) [] (Inst ''rs'' (Inst ''xs'' (Send ''c''))))"
      "\<not> binds (\<lambda>ks. 10 * ks ! 0 + ks ! 1) [] (Inst ''rs'' (Inst ''xs'' (Send ''c''))) (BInst (1 :: nat) (BInst 7 (BVal ''c'' 71)))"
  by simp_all

(* インスタンスの tau（Tau の中のインスタンスのイベント）は内部イベントである。 *)
lemma "map internal (bind (\<lambda>_. 0) rs_keys (\<lambda>_. []) [] (Tau (Some (Inst ''rs'' (Tau None))))) = [True, True]"
  by (simp add: rs_keys_def)

(* 反例：Tau で包まないインスタンスのイベントは、局所のイベントが tau でも内部イベントでない。 *)
lemma "\<not> internal (BInst (1 :: nat) (BTau None :: (string, nat) bound_event))"
  by simp

end
