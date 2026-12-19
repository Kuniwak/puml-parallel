theory Model_Spec imports Main begin

(* 状態 ID：図で状態に付けた別名（state "Running" as running の running）。表示の名前ではない。 *)
type_synonym state_id = string
(* 状態変数の名前。 *)
type_synonym var_name = string
(* 辺の名前（INTERNAL_REPRESENTATION_ja.md#辺の名前）。ビルドをまたいで1本の辺を指す。 *)
type_synonym edge_name = string

(* イベントパターン（辺のラベルに書く形）。'n は名前（イベント・チャネルの名前）の型、'v は値（フィールドの値・状態変数の値）の型である。 *)
datatype ('n, 'v) event_pattern =
    PTau "('n, 'v) event_pattern option"  (* tau：Some に元のイベントパターン（original）をもつ *)
  | PTick                                 (* ✓ *)
  | PSig 'n                               (* フィールドをもたない c *)
  | PVal 'n 'v                            (* c.リテラル：'v はリテラルが表す値 *)
  | PSend 'n                              (* c!式：送信フィールドの値は送信式評価子が与える *)
  | PRecv 'n                              (* c?識別子：受信フィールド *)

(* イベント（FDR の Event）：イベントパターンのフィールドに値を与えたもの。 *)
datatype ('n, 'v) event =
    ETau "('n, 'v) event option"  (* tau：Some に元のイベントをもつ *)
  | ETick                         (* ✓ *)
  | ESig 'n                       (* フィールドをもたない c *)
  | EVal 'n 'v                    (* c.v *)

(* 内部イベント：ETau のイベントは、元のイベントによらず内部イベントである。 *)
fun internal :: "('n, 'v) event \<Rightarrow> bool" where
  "internal (ETau _) = True"
| "internal _ = False"

(* イベントパターンが c!式 をもつか：送信式評価子の値を束縛に使うのは、このイベントパターンの辺だけである。 *)
fun has_send :: "('n, 'v) event_pattern \<Rightarrow> bool" where
  "has_send (PSend c) = True"
| "has_send (PTau (Some e)) = has_send e"
| "has_send _ = False"

(* 有限モードのイベントパターンのイベント：送る値 send と入力子 inp から、イベントパターンが表すイベントのうち有限モードで試すもののリストを返す。
   c!式 は send に、c?識別子 は入力子が並べる値に束縛する。 *)
fun pattern_events_finite :: "'v \<Rightarrow> ('n \<Rightarrow> 'v list) \<Rightarrow> ('n, 'v) event_pattern \<Rightarrow> ('n, 'v) event list" where
  "pattern_events_finite send inp (PTau None) = [ETau None]"
| "pattern_events_finite send inp (PTau (Some e)) = map (\<lambda>b. ETau (Some b)) (pattern_events_finite send inp e)"
| "pattern_events_finite send inp PTick = [ETick]"
| "pattern_events_finite send inp (PSig c) = [ESig c]"
| "pattern_events_finite send inp (PVal c x) = [EVal c x]"
| "pattern_events_finite send inp (PSend c) = [EVal c send]"
| "pattern_events_finite send inp (PRecv c) = map (EVal c) (inp c)"

(* 無限モードのイベントパターンのイベント：b がイベントパターンの表すイベントのどれかであるとき真を返す。
   受信の値は、その型のすべての値である。 *)
fun pattern_events_infinite :: "'v \<Rightarrow> ('n, 'v) event_pattern \<Rightarrow> ('n, 'v) event \<Rightarrow> bool" where
  "pattern_events_infinite send (PTau None) b \<longleftrightarrow> b = ETau None"
| "pattern_events_infinite send (PTau (Some e)) b \<longleftrightarrow> (\<exists>b'. b = ETau (Some b') \<and> pattern_events_infinite send e b')"
| "pattern_events_infinite send PTick b \<longleftrightarrow> b = ETick"
| "pattern_events_infinite send (PSig c) b \<longleftrightarrow> b = ESig c"
| "pattern_events_infinite send (PVal c x) b \<longleftrightarrow> b = EVal c x"
| "pattern_events_infinite send (PSend c) b \<longleftrightarrow> b = EVal c send"
| "pattern_events_infinite send (PRecv c) b \<longleftrightarrow> (\<exists>x. b = EVal c x)"

(* ガードの論理結合子の構文木。葉 Leaf i は、ガード解析子が返すリストの i 番目を指す。 *)
datatype gtree = Leaf nat | And "gtree list" | Or "gtree list" | Not gtree

(* 構文木の葉の番号を、左から順に並べたリスト。 *)
fun leaf_ids :: "gtree \<Rightarrow> nat list" where
  "leaf_ids (Leaf i) = [i]"
| "leaf_ids (And ts) = concat (map leaf_ids ts)"
| "leaf_ids (Or ts) = concat (map leaf_ids ts)"
| "leaf_ids (Not t) = leaf_ids t"

(* 葉の真偽値のリストを、構文木に従って結合した真偽値。 *)
fun evaluate :: "gtree \<Rightarrow> bool list \<Rightarrow> bool" where
  "evaluate (Leaf i) ls = ls ! i"
| "evaluate (And ts) ls = (\<forall>t \<in> set ts. evaluate t ls)"
| "evaluate (Or ts) ls = (\<exists>t \<in> set ts. evaluate t ls)"
| "evaluate (Not t) ls = (\<not> evaluate t ls)"

(* モードによらない構成要素：図の構造。's は図の状態の型（glue が与える）、
   'e は辺の一時的な ID（EdgeEphemeralID）の型で、1回のビルドの中で1本の辺を指す。
   開始の辺 start_edge は辺列挙子の辺でない。この理論は、命名子を除く構成要素に、辺列挙子の辺についてだけ条件を課す。 *)
locale model_struct =
  fixes state_id   :: "'s \<Rightarrow> state_id"                                    (* 状態 ID 子 *)
    and edges      :: "(state_id \<times> 'e \<times> state_id option) list"           (* 辺列挙子 *)
    and start_edge :: "'e"                                                  (* 開始の辺 *)
    and name       :: "'e \<Rightarrow> edge_name"                                   (* 命名子 *)
    and pattern    :: "'e \<Rightarrow> ('n, 'v) event_pattern"                        (* パターン子 *)
    and guard_tree :: "'e \<Rightarrow> gtree"                                       (* ガード構造子 *)
    and reads      :: "'e \<Rightarrow> var_name list option"                        (* 辺のヒント *)
    and writes     :: "'e \<Rightarrow> var_name list option"                        (* 辺のヒント *)
  assumes edges_distinct: "distinct (map (\<lambda>(_, e, _). e) edges)"
    and start_not_edge:   "(p, start_edge, q) \<notin> set edges"
    and names_distinct:   "distinct (name start_edge # map (\<lambda>(_, e, _). name e) edges)"
    and end_is_tick:      "(p, e, q) \<in> set edges \<Longrightarrow> (q = None) = (pattern e = PTick)"

(* 有限モードの構成要素。 *)
locale model_finite = model_struct +
  fixes init_finite       :: "'s list"                                          (* 初期化子 *)
    and send_finite       :: "'e \<Rightarrow> 's \<Rightarrow> 'v"                                 (* 送信式評価子 *)
    and input_finite      :: "'n \<Rightarrow> 'v list"                                  (* 入力子 *)
    and guard_finite      :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) event \<Rightarrow> bool"         (* ガード評価子 *)
    and leaves_finite     :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) event \<Rightarrow> bool list"    (* ガード解析子 *)
    and trans_finite      :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) event \<Rightarrow> 's list"      (* 遷移子 *)
  assumes leaves_numbered:  "(p, e, q) \<in> set edges \<Longrightarrow> leaf_ids (guard_tree e) = [0..<length (leaves_finite e s b)]"
    and leaves_sound:     "(p, e, q) \<in> set edges \<Longrightarrow> guard_finite e s b = evaluate (guard_tree e) (leaves_finite e s b)"
    and trans_finite_lands:
      "(p, e, Some t) \<in> set edges \<Longrightarrow> state_id s = p \<Longrightarrow> guard_finite e s b \<Longrightarrow> s' \<in> set (trans_finite e s b) \<Longrightarrow> state_id s' = t"

(* 無限モードの構成要素。無限モードの入力子はその型のすべての値を受け付ける述語なので、ここには現れない。 *)
locale model_infinite = model_struct +
  fixes init_infinite       :: "'s \<Rightarrow> bool"                                     (* 初期化子 *)
    and send_infinite       :: "'e \<Rightarrow> 's \<Rightarrow> 'v"                               (* 送信式評価子 *)
    and guard_infinite      :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) event \<Rightarrow> bool"       (* ガード評価子 *)
    and trans_infinite      :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) event \<Rightarrow> 's \<Rightarrow> bool"  (* 遷移子 *)
  assumes trans_infinite_lands:
      "(p, e, Some t) \<in> set edges \<Longrightarrow> state_id s = p \<Longrightarrow> guard_infinite e s b \<Longrightarrow> trans_infinite e s b s' \<Longrightarrow> state_id s' = t"

(* 両モードを与えるモデル：有限モードは無限モードの標本である。 *)
locale model =
  model_finite state_id edges start_edge name pattern guard_tree reads writes
    init_finite send_finite input_finite guard_finite leaves_finite trans_finite +
  model_infinite state_id edges start_edge name pattern guard_tree reads writes
    init_infinite send_infinite guard_infinite trans_infinite
  for state_id edges start_edge name pattern guard_tree reads writes
    init_finite send_finite input_finite guard_finite leaves_finite trans_finite
    init_infinite send_infinite guard_infinite trans_infinite +
  assumes init_sound:  "s \<in> set init_finite \<Longrightarrow> init_infinite s"
    and send_sound:    "(p, e, q) \<in> set edges \<Longrightarrow> has_send (pattern e) \<Longrightarrow> send_finite e s = send_infinite e s"
    and guard_sound:   "(p, e, q) \<in> set edges \<Longrightarrow> guard_finite e s b = guard_infinite e s b"
    and trans_sound:   "(p, e, Some t) \<in> set edges \<Longrightarrow> guard_finite e s b \<Longrightarrow> s' \<in> set (trans_finite e s b) \<Longrightarrow> trans_infinite e s b s'"

(* 辺のヒントの意味：有限モードのモデルが辺のヒントについて満たす条件。宣言のない辺には何も課さない。
   var は、状態と状態変数の名前から、その状態変数の値を返し、状態変数でない名前には None を返す。
   2つの状態は、状態 ID とすべての状態変数の値が等しいとき等しい（var_determines）。
   writes：遷移で writes にない状態変数の値は変わらない。
   reads：reads の状態変数の値が等しい、同じ状態の2つの事前状態では、同じイベントについて、
   ガードの値、送る値、事後状態の書き換える状態変数（writes の宣言がなければすべての状態変数）の値の組の集合が等しい。 *)
locale model_hints = model_finite +
  fixes var :: "'s \<Rightarrow> var_name \<Rightarrow> 'v option"
  assumes var_determines: "state_id s1 = state_id s2 \<Longrightarrow> var s1 = var s2 \<Longrightarrow> s1 = s2"
    and writes_sound:
      "(p, e, Some t) \<in> set edges \<Longrightarrow> guard_finite e s b \<Longrightarrow> writes e = Some ws \<Longrightarrow> s' \<in> set (trans_finite e s b) \<Longrightarrow> x \<notin> set ws \<Longrightarrow> var s' x = var s x"
    and reads_sound:
      "(p, e, q) \<in> set edges \<Longrightarrow> reads e = Some rs \<Longrightarrow> state_id s1 = state_id s2 \<Longrightarrow> (\<forall>x \<in> set rs. var s1 x = var s2 x) \<Longrightarrow>
       guard_finite e s1 b = guard_finite e s2 b \<and>
       (has_send (pattern e) \<longrightarrow> send_finite e s1 = send_finite e s2) \<and>
       (q \<noteq> None \<and> guard_finite e s1 b \<longrightarrow>
         (\<lambda>s' x. if (case writes e of Some ws \<Rightarrow> x \<in> set ws | None \<Rightarrow> True) then var s' x else None)
           ` set (trans_finite e s1 b) =
         (\<lambda>s' x. if (case writes e of Some ws \<Rightarrow> x \<in> set ws | None \<Rightarrow> True) then var s' x else None)
           ` set (trans_finite e s2 b))"

(* イベントのフィールドの値に、値の置換 \<pi> を施す。 *)
fun perm_event :: "('v \<Rightarrow> 'v) \<Rightarrow> ('n, 'v) event \<Rightarrow> ('n, 'v) event" where
  "perm_event \<pi> (ETau None) = ETau None"
| "perm_event \<pi> (ETau (Some b)) = ETau (Some (perm_event \<pi> b))"
| "perm_event \<pi> ETick = ETick"
| "perm_event \<pi> (ESig c) = ESig c"
| "perm_event \<pi> (EVal c v) = EVal c (\<pi> v)"

(* 値の上の関係 is_sym が許す置換：値の全単射であって、各値を is_sym が真を返す値に移すもの。 *)
definition admissible :: "('v \<Rightarrow> 'v \<Rightarrow> bool) \<Rightarrow> ('v \<Rightarrow> 'v) \<Rightarrow> bool" where
  "admissible is_sym \<pi> \<longleftrightarrow> bij \<pi> \<and> (\<forall>v. is_sym v (\<pi> v))"

(* 対称性：有限モードのモデルが、値の上の同値関係 is_sym と、状態の値に置換を施す perm について満たす条件。
   is_sym が許すどの置換も、初期状態・入力子・送る値・ガード・遷移を保つ。 *)
locale model_symmetry = model_finite +
  fixes is_sym :: "'v \<Rightarrow> 'v \<Rightarrow> bool"
    and perm :: "('v \<Rightarrow> 'v) \<Rightarrow> 's \<Rightarrow> 's"
  assumes sym_equiv: "equivp is_sym"
    and perm_id: "perm id s = s"
    and perm_comp: "perm (\<pi> \<circ> \<sigma>) s = perm \<pi> (perm \<sigma> s)"
    and perm_state_id: "admissible is_sym \<pi> \<Longrightarrow> state_id (perm \<pi> s) = state_id s"
    and init_perm: "admissible is_sym \<pi> \<Longrightarrow> s \<in> set init_finite \<longleftrightarrow> perm \<pi> s \<in> set init_finite"
    and input_perm: "admissible is_sym \<pi> \<Longrightarrow> v \<in> set (input_finite c) \<longleftrightarrow> \<pi> v \<in> set (input_finite c)"
    and send_perm: "admissible is_sym \<pi> \<Longrightarrow> (p, e, q) \<in> set edges \<Longrightarrow> has_send (pattern e) \<Longrightarrow>
       send_finite e (perm \<pi> s) = \<pi> (send_finite e s)"
    and guard_perm: "admissible is_sym \<pi> \<Longrightarrow> (p, e, q) \<in> set edges \<Longrightarrow> guard_finite e (perm \<pi> s) (perm_event \<pi> b) = guard_finite e s b"
    and trans_perm: "admissible is_sym \<pi> \<Longrightarrow> (p, e, Some t) \<in> set edges \<Longrightarrow> guard_finite e s b \<Longrightarrow>
       s' \<in> set (trans_finite e s b) \<longleftrightarrow> perm \<pi> s' \<in> set (trans_finite e (perm \<pi> s) (perm_event \<pi> b))"

(* 有限モードで試すイベントは、イベントパターンが表すイベントである。 *)
lemma pattern_events_finite_infinite: "b \<in> set (pattern_events_finite send inp e) \<Longrightarrow> pattern_events_infinite send e b"
  by (induct send inp e arbitrary: b rule: pattern_events_finite.induct) auto

end
