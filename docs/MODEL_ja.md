# モデル

モデルとは、イベントパターン・ガード・事後条件の3つ組のラベルをもつ状態遷移モデルである。
状態遷移モデルには、有界モデル検査・アニメーション用の有限モードと、定理証明用の無限モードがある。

イベントパターンの集合は、次の2つの規則に従って要素を含む集合のうち最小のもの（この帰納的な定義の最小不動点）であり、下の理論の `event_pattern` の値の集合に等しい。

1. `tau`、✓、フィールドをもたない `c`、`c.リテラル`、`c!式`、`c?識別子` は、イベントパターンである。
2. `e` がイベントパターンであるとき、`e` を元のイベントパターンとしてもつ `tau` は、イベントパターンである。

`c.リテラル`・`c!式`・`c?識別子` の `c` をチャネル、`.リテラル`・`!式`・`?識別子` をフィールドと呼び、`?識別子` を受信フィールド、`!式` を送信フィールドと呼ぶ。
イベントの集合は、次の2つの規則に従って要素を含む集合のうち最小のもの（この帰納的な定義の最小不動点）であり、下の理論の `event` の値の集合に等しい。

1. `tau`、✓、フィールドをもたない `c`、`c.値` は、イベントである。
2. `b` がイベントであるとき、`b` を元のイベントとしてもつ `tau` は、イベントである。

イベントパターンが表すイベントとは、イベントパターンの受信フィールドと送信フィールドに値を与えたイベントであり、下の理論の `pattern_events_finite` と `pattern_events_infinite` が定める。
イベント `c.v` の `v` を、そのフィールドの値と呼ぶ。
受信変数とは、受信フィールド `?識別子` の識別子である。
ガードと事後条件は、受信変数で、その受信フィールドの値を読む。

モデルは次の構成要素からなり、ユーザーが各言語の処理系でコンパイルし、ドライバーと組み合わせて利用する。
構成要素は、[事前条件と事後条件（DbC）](GLOSSARY_ja.md#事前条件と事後条件dbc)で定める。
表の「理論の名前」は、下の理論で構成要素を表す名前であり、`_finite` は有限モードの構成要素、`_infinite` は無限モードの構成要素である。
ほかの構成要素はモードによらず、両モードを与えるモデルの2つのモードは、それらを共有する。
無限モードは入力子とガード解析子をもたない。
表の型は下の理論の型であり、`'s` は状態の型、`'e` は辺の一時的な ID の型、`'n` は名前の型、`'v` は値の型である。
表の `e` は辺、`s` は事前状態、`b` はイベント、`c` はチャネル、`s'` は事後状態である。
状態 ID は図で状態に付けた別名（`state "Running" as running` の `running`）である。
状態とは、状態 ID と、状態変数の名前からその値への部分写像の組であり、モデルの中では言語グルーが与える状態の型の値で表す。
表の「辺」は、1回のビルドの中で1本の辺を指す辺の一時的な ID であり、辺の名前は、ビルドをまたいで1本の辺を指す値である（[辺の名前](INTERNAL_REPRESENTATION_ja.md#辺の名前)）。
辺列挙子の辺とは、辺列挙子のリストの組の辺である。

| 構成要素 | 理論の名前 | 有限モードの型 | 有限モードの事前条件 | 有限モードの事後条件（DbC） | 無限モードの型 | 無限モードの事前条件 | 無限モードの事後条件（DbC） |
|:---:|:---:|:---:|:---:|:---:|:---:|:---:|:---:|
| 状態 ID 子 | `state_id` | `'s ⇒ state_id` | 真 | `s` の状態 ID を返す。 | `'s ⇒ state_id` | 真 | 有限モードと同じ |
| 辺列挙子 | `edges` | `(state_id × 'e × state_id option) list` | 真 | 開始の辺を除く辺ごとに、遷移元の状態 ID・辺・遷移先の状態 ID（終端の辺では `None`）の組を1つもち、ほかの組をもたないリストである。 | `(state_id × 'e × state_id option) list` | 真 | 有限モードと同じ |
| 開始の辺 | `start_edge` | `'e` | 真 | 開始の辺の一時的な ID である。 | `'e` | 真 | 有限モードと同じ |
| 命名子 | `name` | `'e ⇒ edge_name` | `e` は開始の辺か辺列挙子の辺である。 | `e` の辺の名前を返す。開始の辺と辺列挙子の辺の名前は互いに異なる。 | `'e ⇒ edge_name` | `e` は開始の辺か辺列挙子の辺である。 | 有限モードと同じ |
| パターン子 | `pattern` | `'e ⇒ ('n, 'v) event_pattern` | `e` は辺列挙子の辺である。 | `e` のイベントパターンを返す。終端の辺について `PTick` を返し、ほかの辺について `PTick` でないイベントパターンを返す。 | `'e ⇒ ('n, 'v) event_pattern` | `e` は辺列挙子の辺である。 | 有限モードと同じ |
| ガード構造子 | `guard_tree` | `'e ⇒ gtree` | `e` は辺列挙子の辺である。 | `e` のガードの[構文木](#ガードの構文木)を返す。葉の番号は、構文木の左から順に 0, 1, 2, … である。 | `'e ⇒ gtree` | `e` は辺列挙子の辺である。 | `e` のガードの[構文木](#ガードの構文木)を返す。 |
| 辺のヒント | `reads`・`writes` | `'e ⇒ var_name list option` | `e` は辺列挙子の辺である。 | `e` の `reads`・`writes` の宣言の状態変数の名前のリストを `Some` に入れて返し、宣言のない辺について `None` を返す。`writes` は、遷移で値が変わりうる状態変数のリストであり、`reads` は、その値だけで、ガードの値・送る値・事後状態の `writes` の状態変数（`writes` の宣言のない辺では、すべての状態変数）の値が決まる事前の状態変数のリストである（[`ANNOTATION_ja.md`](ANNOTATION_ja.md#csdf-hint-reads-と-csdf-hint-writes)）。 | `'e ⇒ var_name list option` | `e` は辺列挙子の辺である。 | 有限モードと同じ |
| 初期化子 | `init_finite`・`init_infinite` | `'s list` | 真 | 初期状態のリストである。両モードを与えるモデルでは、リストのどの状態についても、無限モードの初期化子は真を返す。 | `'s ⇒ bool` | 真 | `s` が初期状態であるとき真を、それ以外のとき偽を返す。 |
| 送信式評価子 | `send_finite`・`send_infinite` | `'e ⇒ 's ⇒ 'v` | `e` は辺列挙子の辺であり、`e` のイベントパターンは送信フィールドをもつ（理論の `has_send`）。 | `e` の送信フィールド `!式` の式の、事前状態 `s` での値を返す。両モードを与えるモデルでは、無限モードの送信式評価子が返す値に等しい。 | `'e ⇒ 's ⇒ 'v` | `e` は辺列挙子の辺であり、`e` のイベントパターンは送信フィールドをもつ（理論の `has_send`）。 | `e` の送信フィールド `!式` の式の、事前状態 `s` での値を返す。 |
| 入力子 | `input_finite` | `'n ⇒ 'v list` | 真 | チャネル `c` について、受信の値として試す値のリストを返す。 | — | — | — |
| ガード評価子 | `guard_finite`・`guard_infinite` | `'e ⇒ 's ⇒ ('n, 'v) event ⇒ bool` | `e` は辺列挙子の辺である。 | 事前状態 `s` とイベント `b` についての `e` のガードの真偽値を返す。この真偽値は、ガード解析子が返す葉の真偽値を、ガード構造子が返す構文木で結合した値（理論の `evaluate`）に等しい。両モードを与えるモデルでは、無限モードのガード評価子が返す真偽値に等しい。 | `'e ⇒ 's ⇒ ('n, 'v) event ⇒ bool` | `e` は辺列挙子の辺である。 | 事前状態 `s` とイベント `b` についての `e` のガードの真偽値を返す。 |
| ガード解析子 | `leaves_finite` | `'e ⇒ 's ⇒ ('n, 'v) event ⇒ bool list` | `e` は辺列挙子の辺である。 | 事前状態 `s` とイベント `b` についての、ガード構造子の構文木の葉の真偽値を、葉の番号の順に並べたリストを返す。 | — | — | — |
| 遷移子 | `trans_finite`・`trans_infinite` | `'e ⇒ 's ⇒ ('n, 'v) event ⇒ 's list` | `e` は辺列挙子の辺であって終端の辺でなく、有限モードのガード評価子は `e`・`s`・`b` について真を返す。 | `e` の事後条件が事前状態 `s` とイベント `b` について許す事後状態のリストを返す。`s` の状態 ID が `e` の遷移元の状態 ID であるとき、リストのどの状態の状態 ID も `e` の遷移先の状態 ID である。両モードを与えるモデルでは、リストのどの状態についても、無限モードの遷移子は真を返す。 | `'e ⇒ 's ⇒ ('n, 'v) event ⇒ 's ⇒ bool` | `e` は辺列挙子の辺であって終端の辺でなく、無限モードのガード評価子は `e`・`s`・`b` について真を返す。 | `s'` が、`e` の事後条件が事前状態 `s` とイベント `b` について許す事後状態であるとき真を、それ以外のとき偽を返す。`s` の状態 ID が `e` の遷移元の状態 ID であるとき、真を返す `s'` の状態 ID は `e` の遷移先の状態 ID である。 |

構成要素の型と健全性条件を、Isabelle の理論として次に定める。
`model_struct` はモードによらない構成要素、`model_finite` は有限モード、`model_infinite` は無限モード、`model` は両モードを与えるモデルである。
モデルは、有限モードだけ、無限モードだけ、または両モードを与える。
有限モードを与えるモデルは `model_finite` を、無限モードを与えるモデルは `model_infinite` を、両モードを与えるモデルは `model` を満たさなければならない。
この理論は [`validation/common/infinite/Model_Spec.thy`](validation/common/infinite/Model_Spec.thy) と同じであり、Isabelle でビルドできる。

```isabelle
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

(* ガードの構文木。節 Op f ts は、オペランドの構文木のリスト ts をもつ論理結合子の適用であり、f はオペランドの真偽値のリストから論理結合子の値を返す。
   葉 Leaf i は、ガード解析子が返すリストの i 番目を指す。 *)
datatype gtree = Leaf nat | Op "bool list \<Rightarrow> bool" "gtree list"

(* 構文木の葉の番号を、左から順に並べたリスト。 *)
fun leaf_ids :: "gtree \<Rightarrow> nat list" where
  "leaf_ids (Leaf i) = [i]"
| "leaf_ids (Op f ts) = concat (map leaf_ids ts)"

(* 葉の真偽値のリストを、構文木に従って結合した真偽値。 *)
fun evaluate :: "gtree \<Rightarrow> bool list \<Rightarrow> bool" where
  "evaluate (Leaf i) ls = ls ! i"
| "evaluate (Op f ts) ls = f (map (\<lambda>t. evaluate t ls) ts)"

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
```

モデルは、構成要素のほかに、emit が埋め込む内部表現の `version`・内部表現の正規形・表現の番号をもつ（[`GLUE_ja.md`](GLUE_ja.md#emit)）。

健全性条件は、無限モードを扱える処理系（典型的には定理証明支援系）で実際に証明できる必要がある。
また、健全性条件から、いずれの構成要素も、事前条件を満たす入力について純粋かつ例外フリーであることが要求される。
emit とユーザーは、健全性条件を満たす構成要素を定義する。
構成要素が健全性条件を満たすことは、ドライバーの事前条件である（[`DRIVER_ja.md`](DRIVER_ja.md#ドライバーの事前条件)）。

事後状態の値の選び方は事後条件の式が定め、[値列挙子](DEFS_ja.md#値列挙子)を使ってもよい。

有限モードで見つけた安全性の違反は無限モードでも違反である。
一方、有限モードで見つけたデッドロックや活性の違反は、サンプリングで間引いた値のために偽陽性でありうる。
これは許容する（見つけた違反の原因を調べればすぐわかるため）。


## ガードの構文木

論理結合子とは、ガードの言語の演算子か CSDF の[組み込み関数](BUILTIN_ja.md#組み込み関数)のうち、どのオペランド（引数）の型も結果の型も真偽値であるものである（例：Python の `and`・`or`・`not`、真偽値どうしの `==`・`!=`、組み込み関数 `implies`）。
ガードの構文木（理論の `gtree`）は、次の規則で定まる木である。

* ガードが空の文字列であるとき、構文木は、オペランドをもたない論理積の節である。
* 式が論理結合子の適用であるとき、式の構文木は節 `Op f ts` である。
  `ts` は、オペランドの式の構文木を左から順に並べたリストである。
  `f` は、オペランドの真偽値のリストから、適用の値を返す関数である。
* ほかの式の構文木は、葉である（例：`x > 0`、DEFS の関数の適用、真偽値の状態変数）。


## 状態空間の削減のための情報

辺のヒント（`reads`・`writes`）は [`ANNOTATION_ja.md`](ANNOTATION_ja.md#csdf-hint-reads-と-csdf-hint-writes) で定める。
モデルは、辺のヒントを構成要素 `reads`・`writes` で与える。
理論の `model_hints` は、ヒントの意味を有限モードの構成要素についての条件として書いたものである。
`model_hints` の `var` は状態から状態変数の値を返す関数であり、理論がヒントの意味を述べるためだけに固定する。

理論の `model_symmetry` は、値の上の同値関係 `is_sym` と、状態の値に置換を施す `perm` について、有限モードの構成要素が満たす条件である。
DEFS の対称判定子と置換子がこの `is_sym` と `perm` に当たることは、[`DEFS_ja.md`](DEFS_ja.md#対称判定子) が定める。


## 型

状態とイベントの型（状態ごとにどの状態変数をもつか、図にどのイベントパターンがあり、チャネルのフィールドがどの型か）は図から生成され、生成コードに含まれる。
フィールドの型は図の note で宣言する。
状態変数や値の型そのものは図に書かれた型名を参照するだけで、生成しない。
参照先は DEFS のユーザー定義型、言語の組み込み型、または CSDF の[組み込み型](BUILTIN_ja.md)である。
生成された型をどう表現するかは glue が決める。
型の検査は言語処理系に任せる。
図と DEFS の型が合わないとき、モデル単体またはドライバーと組み合わせたビルドが失敗する。


## イベント

1つのイベントパターンのフィールドは高々1つである（Hoare の CSP に従う）。
イベントパターンの文法は [SYNTAX_ja.md](SYNTAX_ja.md) の `eventPattern` が定める。

`tau` は内部イベントであり、フィールドをもたない。
最も外側が `tau` のイベントは、元のイベントによらず内部イベントである（理論の `internal`）。
内部選択やタイムアウトは `tau` の辺で書く。

フィールドの値に複数の値を入れたいときは、ユーザーはそれらを1つの値にまとめる型（[組み込み型](BUILTIN_ja.md) `tuple` や DEFS のユーザー定義型）を使う。

リテラルは対象言語のリテラルである（例：`c.1` と `c."1"` は、多くの言語で異なるリテラルである）。

受信フィールド `?` は自由変数だけをとる。
その値域はチャネルの型のすべての値である。
有限モードでは、受信の値は、入力子が返す値だけである。
受信できる値の制限は、その辺のガードに書く。
受信変数の名前が、遷移元の状態の状態変数の名前に等しい辺について、ガードと事後条件の値は定めない。
受信値を状態変数 `x` の値に制限したいときは `c!x` と書く。

送信フィールド `!` の式（例：`c!x`、`c!(x + 1)`）が指しうる名前は、[文字列が指しうる名前](INTERNAL_REPRESENTATION_ja.md#文字列が指しうる名前)の表の `SEND` の `expr` の行が定める。
事後状態の値を送りたいときは、次のどちらかで書く。
値を外部選択にしたいときは `c?v` と書き、事後条件に `x' = v` を書く（`{ s −c.v→ s' | G ∧ R ∧ s'.x = v }`）。
値を内部選択にしたいときは、τ の辺で `x'` を決め、その後の辺に `c!x` と書く。


## 同値判定

比較が起きる概念の等しさをここで定める。

2つの値は、言語の構造的な等しさ（deep equal）で等しいとき等しい。
2つの状態は、同じ状態 ID をもち、すべての状態変数の値が等しいとき等しい。
イベントの種類は、理論の型 `event` の `ETau`・`ETick`・`ESig`・`EVal` の4つである。
2つのイベントは、種類が同じであり、種類ごとの次の条件を満たすとき等しい。

* `ETau`：どちらも元のイベントをもたないか、どちらも元のイベントをもち、元のイベントが等しい。
* `ETick`：2つの ✓ はいつも等しい。
* `ESig`：イベントの名前が文字列として等しい。
* `EVal`：チャネルの名前が文字列として等しく、フィールドの値が等しい。


## 意味論

モデルの意味は、次の遷移をもつラベル付き遷移システムの CSP 安定失敗意味論によって定める。
辺 `e` の、事前状態 `s` でのイベントとは、有限モードでは `pattern_events_finite (send_finite e s) input_finite (pattern e)` のリストの要素であり、無限モードでは `pattern_events_infinite (send_infinite e s) (pattern e)` が真を返すイベントである。
モデルは、次の条件をすべて満たす辺 `e` があるとき、またそのときに限り、遷移 `s −b→ s'` をもつ。

* 辺列挙子のリストに、`s` の状態 ID を遷移元とし、`e` を辺とし、`None` でない遷移先をもつ組がある。
* `b` は、`e` の事前状態 `s` でのイベントである。
* ガード評価子は `e`・`s`・`b` について真を返す。
* 有限モードでは `s'` は遷移子が `e`・`s`・`b` について返すリストの要素であり、無限モードでは遷移子は `e`・`s`・`b`・`s'` について真を返す。

モデルは、`s` の状態 ID を遷移元とする終端の辺 `e` があり、ガード評価子が `e`・`s`・✓ について真を返すとき、またそのときに限り、状態 `s` で ✓ を起こす。

有限モードの事後条件は、事前状態と受信変数の値を受け、事後状態のリストを返すその言語の式である。
有限モードの事後条件が返すリストの状態のうち、遷移先の状態の状態変数のどれかの値をもたない状態を、未束縛の事後状態という。
未束縛の事後状態への遷移の事後状態と、その後のモデルの振る舞いは定めない。
無限モードの事後条件は、事前状態・受信変数の値・事後状態についての述語である。

無限モードの事後条件が書かない事後の状態変数は、任意の値をとる。
したがって、ユーザーは、図に書いた辺で変わらない状態変数を、その辺の事後条件に書く。


## 言語ごとのサポート

言語ごとに、次のモードをサポートする：

| 言語     | 有限モード               | 無限モード |
|:--------:|:------------------------:|:----------:|
| 英語     |                          |            |
| 日本語   |                          |            |
| Python   | v                        |            |
| Go       | v                        |            |
| Isabelle | （将来的には実装したい） | v          |
| Lean     | （将来的には実装したい） | v          |
