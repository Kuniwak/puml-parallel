# モデル

モデルとは、イベントパターン・ガード・事後条件の3つ組のラベルをもつ状態遷移モデルである。
状態遷移モデルには、有界モデル検査・アニメーション用の有限モードと、定理証明用の無限モードがある。

可視イベントパターンとは、フィールドをもたない `c`、`c.リテラル`、`c!式`、`c?識別子` のことである。
イベントパターンは、可視イベントパターン、`tau`、可視イベントパターンを元のイベントパターンとしてもつ `tau`、✓ のどれかである。

`c.リテラル`・`c!式`・`c?識別子` の `c` をチャネル、`.リテラル`・`!式`・`?識別子` をフィールドと呼び、`?識別子` を受信フィールド、`!式` を送信フィールドと呼ぶ。
可視イベントとは、フィールドをもたない `c` と `c.値` のことである。
イベントは、可視イベント、`tau`、可視イベントを元のイベントとしてもつ `tau`、✓ のどれかであり、[意味論](#意味論)の理論の型 `event` の値である。
イベント `c.v` の `v` を、そのフィールドの値と呼ぶ。

イベントパターンが表すイベントは、[内部表現のモデル](#内部表現のモデル)の理論の `denotes_event_pattern` が定める。
例えば、`c?x` は、チャネル `c` のフィールドの型のすべての値 `v` についての `c.v` を表し、入力子の値に限らない。

受信変数とは、受信フィールド `?識別子` の識別子である。
ガードと事後条件は、受信変数で、その受信フィールドの値を読む。

モデルは次の構成要素からなり、ユーザーが各言語の処理系でコンパイルし、ドライバーと組み合わせて利用する。
`_finite` は有限モードの構成要素、`_infinite` は無限モードの構成要素の名前である。
ほかの構成要素はモードによらず、両モードを与えるモデルの2つのモードは、それらを共有する。
表の「有限モードの型」と「無限モードの型」の列の `—` は、そのモードのモデルがその構成要素をもたないことを表す。
表の型は[健全性条件](#健全性条件)の理論の型であり、`'s` は状態の型、`'edge_id` は辺の一時的な ID の型、`'a` は可視イベントの型、`'v` は状態変数の値と辞書のキーと辞書の要素をまとめた型である。
状態 ID は図で状態に付けた別名（`state "Running" as running` の `running`）である。
状態とは、状態 ID と、状態変数の名前からその値への部分写像の組であり、モデルの中では言語グルーが与える状態の型の値で表す。
辺の一時的な ID（表の「辺の ID」）は、1回のビルドの中で1本の辺を指す値であり、辺の名前は、ビルドをまたいで1本の辺を指す値である（[辺の名前](INTERNAL_REPRESENTATION_ja.md#辺の名前)）。
状態 `s` から出る辺とは、辺列挙子のリストの組のうち、遷移元が `s` の状態 ID である組の辺である。
`e` の `s` でのイベントとは、イベント判定子が `e`・`s`・`b` について真を返すイベント `b` である。

表の「説明」は構成要素の役割の要約である。
関数である構成要素の[事前条件と事後条件（DbC）](GLOSSARY_ja.md#事前条件と事後条件dbc)は、[内部表現のモデル](#内部表現のモデル)の理論の、表の「事前条件」と「事後条件（DbC）」の名前の定義が定める。
値である構成要素（辺列挙子・開始の辺・有限モードの初期化子）は入力をもたないので、事前条件と事後条件（DbC）をもたない。
値である構成要素が満たす条件は、同じ理論の、表の「値の健全性条件」の名前の定義が定める。

| 構成要素 | 理論の名前 | 有限モードの型 | 無限モードの型 | 説明 | 事前条件 | 事後条件（DbC） | 値の健全性条件 |
|:---:|:---:|:---:|:---:|:---:|:---:|:---:|:---:|
| 状態 ID 子 | `state_id` | `'s ⇒ state_id` | `'s ⇒ state_id` | 状態の状態 ID を返す。 | `pre_state_id` | `post_state_id` | — |
| 辺列挙子 | `edges` | `(state_id × 'edge_id × state_id option) list` | `(state_id × 'edge_id × state_id option) list` | 開始の辺でない辺ごとの、遷移元の状態 ID・辺の ID・遷移先の状態 ID（終端の辺では `None`）の組のリストである。 | — | — | `sound_edges` |
| 開始の辺 | `start_edge` | `'edge_id` | `'edge_id` | 開始の辺の ID である。 | — | — | `sound_start_edge` |
| 辺命名子 | `edge_name` | `'edge_id ⇒ edge_name` | `'edge_id ⇒ edge_name` | 辺の名前を返す。 | `pre_edge_name` | `post_edge_name` | — |
| イベント判定子 | `is_event` | `'edge_id ⇒ 's ⇒ 'a event ⇒ bool` | `'edge_id ⇒ 's ⇒ 'a event ⇒ bool` | イベントが、事前状態で辺のイベントパターンが表すイベントであるか否かを返す。 | `pre_is_event` | `post_is_event` | — |
| 変数取得子 | `var_of` | `'s ⇒ var_name ⇒ 'v option` | `'s ⇒ var_name ⇒ 'v option` | 状態の状態変数の値を返す。状態がその状態変数をもたないときは `None` を返す。 | `pre_var_of` | `post_var_of` | — |
| 辞書取得子 | `dict_of` | `'v ⇒ ('v ⇒ 'v option) option` | `'v ⇒ ('v ⇒ 'v option) option` | 辞書の値について、キーから要素への部分写像を返す。ほかの値については `None` を返す。 | `pre_dict_of` | `post_dict_of` | — |
| 局所状態 ID 子 | `local_id` | `'v ⇒ state_id option` | `'v ⇒ state_id option` | Promotion の辞書の要素の、局所の状態の ID を返す。ほかの値については `None` を返す。 | `pre_local_id` | `post_local_id` | — |
| 変数列挙子 | `vars_finite` | `'s ⇒ var_name list` | — | 状態がもつ状態変数の名前のリストを返す。 | `pre_vars_finite` | `post_vars_finite` | — |
| キー列挙子 | `keys_finite` | `'v ⇒ 'v list` | — | 辞書のキーのリストを返す。 | `pre_keys_finite` | `post_keys_finite` | — |
| 要素設定子 | `put_entry_finite` | `var_name ⇒ 'v ⇒ 'v option ⇒ 's ⇒ 's option` | — | 状態変数の辞書の、1つのキーの要素だけを、与えた値に替えた状態（`None` を与えたときは、要素を除いた状態）を返す。そのような状態がないときは `None` を返す。 | `pre_put_entry_finite` | `post_put_entry_finite` | — |
| ガード構造子 | `guard_tree_finite` | `'edge_id ⇒ gtree` | — | 辺の[ガードの構文木](#ガードの構文木)の葉の式を、左から順に 0, 1, 2, … の番号に替えた木を返す。 | `pre_guard_tree_finite` | `post_guard_tree_finite` | — |
| 辺のヒント | `reads_finite`・`writes_finite` | `'edge_id ⇒ var_name list` | — | 内部表現がもつ[辺のヒント](INTERNAL_REPRESENTATION_ja.md#辺のヒント)の `reads` と `writes` の状態変数の名前のリストを返す。 | `pre_reads_finite`・`pre_writes_finite` | `post_reads_finite`・`post_writes_finite` | — |
| 初期化子 | `init_finite`・`init_infinite` | `'s list` | `'s ⇒ bool` | 有限モードでは初期状態のリストであり、無限モードでは状態が初期状態であるか否かを返す。 | `pre_init_infinite` | `post_init_infinite` | `sound_init_finite` |
| イベント列挙子 | `events_finite` | `'edge_id ⇒ 's ⇒ 'a event list` | — | 事前状態での辺のイベントのうち、有限モードで試すもののリストを返す。受信フィールドをもつ辺では、チャネルの[入力子](DEFS_ja.md)の値 `v` ごとに、`v` を受信するイベントを1つずつ、同じ順に並べる。ほかの辺では、ただ1つのイベントを返す。 | `pre_events_finite` | `post_events_finite` | — |
| ガード評価子 | `guard_finite`・`guard_infinite` | `'edge_id ⇒ 's ⇒ 'a event ⇒ bool` | `'edge_id ⇒ 's ⇒ 'a event ⇒ bool` | 事前状態とイベントについての、辺のガードの真偽値を返す。 | `pre_guard` | `post_guard` | — |
| ガード解析子 | `leaves_finite` | `'edge_id ⇒ 's ⇒ 'a event ⇒ bool list` | — | 事前状態とイベントについての、ガードの構文木の葉の真偽値を、葉の番号の順に並べたリストを返す。 | `pre_leaves_finite` | `post_leaves_finite` | — |
| 遷移子 | `trans_finite`・`trans_infinite` | `'edge_id ⇒ 's ⇒ 'a event ⇒ 's list` | `'edge_id ⇒ 's ⇒ 'a event ⇒ 's ⇒ bool` | 有限モードでは、辺の事後条件が事前状態とイベントについて許す事後状態のリストを返し、無限モードでは、状態がそのような事後状態であるか否かを返す。 | `pre_trans_finite`・`pre_trans_infinite` | `post_trans_finite`・`post_trans_infinite` | — |
| 置換子 | `perms_finite` | `'s ⇒ (('s ⇒ 's) × ('a ⇒ 'a)) list` | — | 状態を移すのに使ってよい[対称変換](#状態空間の削減のための情報)のリストを返す。 | 状態のすべての状態変数が、その状態変数に宣言した型の値をもつ。 | 返すリストの要素は、DEFS が定める[対称変換の集合](DEFS_ja.md#対称判定子)の要素である。 | — |


## 健全性条件

健全性条件とは、ドライバーがモデルに求める条件である。
構成要素の型と健全性条件を、Isabelle の理論として次に定める。
`model_base` はモードによらない構成要素、`model_finite` は有限モード、`model_infinite` は無限モード、`model_both` は両モードを与えるモデルである。
モデルは、有限モードだけ、無限モードだけ、または両モードを与える。
有限モードを与えるモデルは `model_finite` を、無限モードを与えるモデルは `model_infinite` を、両モードを与えるモデルは `model_both` を満たさなければならない。
`model_finite` は、モードによらない構成要素の条件と、遷移の条件 `model_finite_steps`、辺のヒントの条件 `model_finite_hints`、対称変換の条件 `model_finite_symmetry`、状態変数の列挙と置き換えの条件 `model_finite_vars` を合わせた条件である。
したがって、[ヒントの条件](ANNOTATION_ja.md#csdf-hint-reads-と-csdf-hint-writes)を満たさない宣言をもつ図のモデルは、`model_finite` を満たさない。
イベントの型 `event`、遷移の型 `step`、および到達可能な状態 `lts_reach` は、[意味論](#意味論)の理論 `LTS_Spec` が定める。
この理論は [`validation/common/infinite/Model_Spec.thy`](validation/common/infinite/Model_Spec.thy) の[表記](GLOSSARY_ja.md#理論の表記)であり、Isabelle でビルドできる。

```isabelle
theory Model_Spec imports LTS_Spec begin

(* 状態 ID：図で状態に付けた別名（state "Running" as running の running）。表示の名前ではない。 *)
type_synonym state_id = string
(* 状態変数の名前。 *)
type_synonym var_name = string
(* 辺の名前（INTERNAL_REPRESENTATION_ja.md#辺の名前）。ビルドをまたいで1本の辺を指す。 *)
type_synonym edge_name = string

(* 葉の型を 'l とする構文木。節 Op f ts は、オペランドの構文木のリスト ts をもつ論理結合子の適用であり、
   f はオペランドの真偽値のリストから論理結合子の値を返す。 *)
datatype 'l tree = Leaf 'l | Op "bool list ⇒ bool" "'l tree list"

(* ガードの構文木。葉 Leaf i は、ガード解析子が返すリストの i 番目を指す。 *)
type_synonym gtree = "nat tree"

(* 構文木の葉を、左から順に並べたリスト。 *)
fun leaves_of :: "'l tree ⇒ 'l list" where
  "leaves_of (Leaf l) = [l]"
| "leaves_of (Op f ts) = concat (map leaves_of ts)"

(* ガードの構文木の意味関数：葉 l の真偽値を v l とするときの、構文木の真偽値。 *)
fun denotes_guard_tree :: "'l tree ⇒ ('l ⇒ bool) ⇒ bool" where
  "denotes_guard_tree (Leaf l) v = v l"
| "denotes_guard_tree (Op f ts) v = f (map (λt. denotes_guard_tree t v) ts)"

(* 図の構造：モードによらない構成要素のうち、辺とイベントについてのもの。's は図の状態の型（glue が与える）、
   'edge_id は辺の一時的な ID（EdgeEphemeralID）の型で、1回のビルドの中で1本の辺を指す。
   開始の辺 start_edge は辺列挙子の辺でない。この理論は、辺命名子を除く構成要素に、辺列挙子の辺についてだけ条件を課す。
   (state_id s, e, q) ∈ set edges は、e が状態 s から出る辺であることを表す。
   辺と状態を受ける構成要素が、s から出ない辺 e と s について返す値は定めない。
   states は、すべての状態変数が、その状態変数に宣言した型の値をもつ状態の集合であり、この理論が条件を述べるためだけに固定する。
   状態変数の値から式の値を求める構成要素（is_event など）が、states の要素でない状態（例：未束縛の事後状態）について返す値は定めない。 *)
locale model_structure =
  fixes state_id   :: "'s ⇒ state_id"                                 (* 状態 ID 子 *)
    and edges      :: "(state_id × 'edge_id × state_id option) list"  (* 辺列挙子 *)
    and start_edge :: "'edge_id"                                      (* 開始の辺 *)
    and edge_name  :: "'edge_id ⇒ edge_name"                          (* 辺命名子 *)
    and is_event   :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool"               (* イベント判定子 *)
    and states     :: "'s set"
  assumes edges_distinct: "distinct (map (λ(_, e, _). e) edges)"
    and start_not_edge:   "(p, start_edge, q) ∉ set edges"
    and names_distinct:   "distinct (edge_name start_edge # map (λ(_, e, _). edge_name e) edges)"
    and end_event:        "s ∈ states ⟹ (state_id s, e, None) ∈ set edges ⟹ is_event e s b ⟷ b = Tick"
    and edge_event:       "s ∈ states ⟹ (state_id s, e, Some t) ∈ set edges ⟹ ¬ is_event e s Tick"

(* 状態変数の読み取り：モードによらない構成要素のうち、状態変数の値についてのもの。
   'v は、状態変数の値と、辞書のキーと、辞書の要素をまとめた型である（glue が与える）。
   状態は、状態 ID と状態変数の値で決まり、辞書は、キーから要素への部分写像で決まる。 *)
locale model_vars =
  fixes state_id :: "'s ⇒ state_id"
    and var_of   :: "'s ⇒ var_name ⇒ 'v option"      (* 変数取得子 *)
    and dict_of  :: "'v ⇒ ('v ⇒ 'v option) option"   (* 辞書取得子 *)
    and local_id :: "'v ⇒ state_id option"           (* 局所状態 ID 子 *)
  assumes vars_determine: "state_id s1 = state_id s2 ⟹ var_of s1 = var_of s2 ⟹ s1 = s2"
    and dicts_determine:  "dict_of d1 = Some f ⟹ dict_of d2 = Some f ⟹ d1 = d2"
begin

(* 状態 s2 は、状態 s1 の状態変数 x の辞書の、キー k の要素だけを y に替えた状態である。y が None のとき、キー k の要素を除いた状態である。 *)
definition with_entry :: "var_name ⇒ 'v ⇒ 'v option ⇒ 's ⇒ 's ⇒ bool" where
  "with_entry x k y s1 s2 ⟷ state_id s2 = state_id s1 ∧ (∀x'. x' ≠ x ⟶ var_of s2 x' = var_of s1 x') ∧
     (∃d1 d2 f. var_of s1 x = Some d1 ∧ dict_of d1 = Some f ∧ var_of s2 x = Some d2 ∧ dict_of d2 = Some (f(k := y)))"

end

(* モードによらない構成要素。 *)
locale model_base = model_structure state_id edges start_edge edge_name is_event states + model_vars state_id var_of dict_of local_id
  for state_id :: "'s ⇒ state_id" and edges :: "(state_id × 'edge_id × state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool" and states :: "'s set"
    and var_of :: "'s ⇒ var_name ⇒ 'v option" and dict_of local_id

(* 有限モードの遷移。 *)
locale model_finite_steps = model_structure state_id edges start_edge edge_name is_event states
  for state_id :: "'s ⇒ state_id" and edges :: "(state_id × 'edge_id × state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool" and states :: "'s set" +
  fixes guard_tree_finite :: "'edge_id ⇒ gtree"                      (* ガード構造子 *)
    and init_finite       :: "'s list"                               (* 初期化子 *)
    and events_finite     :: "'edge_id ⇒ 's ⇒ 'a event list"         (* イベント列挙子 *)
    and guard_finite      :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool"       (* ガード評価子 *)
    and leaves_finite     :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool list"  (* ガード解析子 *)
    and trans_finite      :: "'edge_id ⇒ 's ⇒ 'a event ⇒ 's list"    (* 遷移子 *)
  assumes events_sound:   "s ∈ states ⟹ (state_id s, e, q) ∈ set edges ⟹ b ∈ set (events_finite e s) ⟹ is_event e s b"
    and leaves_numbered:  "s ∈ states ⟹ (state_id s, e, q) ∈ set edges ⟹ is_event e s b ⟹ leaves_of (guard_tree_finite e) = [0..<length (leaves_finite e s b)]"
    and leaves_sound:     "s ∈ states ⟹ (state_id s, e, q) ∈ set edges ⟹ is_event e s b ⟹ guard_finite e s b = denotes_guard_tree (guard_tree_finite e) ((!) (leaves_finite e s b))"
    and trans_finite_lands:
      "s ∈ states ⟹ (state_id s, e, Some t) ∈ set edges ⟹ is_event e s b ⟹ guard_finite e s b ⟹ s' ∈ set (trans_finite e s b) ⟹ state_id s' = t"

(* 有限モードの状態変数の列挙と置き換え。 *)
locale model_finite_vars = model_vars state_id var_of dict_of local_id
  for state_id :: "'s ⇒ state_id" and var_of :: "'s ⇒ var_name ⇒ 'v option" and dict_of local_id +
  fixes vars_finite      :: "'s ⇒ var_name list"                          (* 変数列挙子 *)
    and keys_finite      :: "'v ⇒ 'v list"                                (* キー列挙子 *)
    and put_entry_finite :: "var_name ⇒ 'v ⇒ 'v option ⇒ 's ⇒ 's option"  (* 要素設定子 *)
  assumes vars_all:    "distinct (vars_finite s) ∧ set (vars_finite s) = dom (var_of s)"
    and keys_all:      "dict_of d = Some f ⟹ distinct (keys_finite d) ∧ set (keys_finite d) = dom f"
    and put_entry_iff: "put_entry_finite x k y s = Some s' ⟷ with_entry x k y s s'"

(* 辺のヒント。開始の辺には何も課さない。
   writes_finite：遷移で writes_finite にない状態変数の値は変わらない。
   reads_finite：reads_finite の状態変数の値が等しい、同じ状態の2つの事前状態では、その辺のイベント、ガードの値、ガードの葉の真偽値が等しく、
   事後状態のリストに現れる、writes_finite の状態変数の値の並びの集合が等しい。 *)
locale model_finite_hints = model_finite_steps state_id edges start_edge edge_name is_event states
    guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite
  for state_id :: "'s ⇒ state_id" and edges :: "(state_id × 'edge_id × state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool" and states :: "'s set"
    and guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite +
  fixes var_of        :: "'s ⇒ var_name ⇒ 'v option"
    and reads_finite  :: "'edge_id ⇒ var_name list"
    and writes_finite :: "'edge_id ⇒ var_name list"
  assumes writes_sound:
      "s ∈ states ⟹ (state_id s, e, Some t) ∈ set edges ⟹ is_event e s b ⟹ guard_finite e s b ⟹
       s' ∈ set (trans_finite e s b) ⟹ x ∉ set (writes_finite e) ⟹ var_of s x = var_of s' x"
    and reads_events:
      "s1 ∈ states ⟹ s2 ∈ states ⟹ (state_id s1, e, q) ∈ set edges ⟹ state_id s1 = state_id s2 ⟹ (⋀x. x ∈ set (reads_finite e) ⟹ var_of s1 x = var_of s2 x) ⟹
       is_event e s1 = is_event e s2 ∧ set (events_finite e s1) = set (events_finite e s2)"
    and reads_guard:
      "s1 ∈ states ⟹ s2 ∈ states ⟹ (state_id s1, e, q) ∈ set edges ⟹ state_id s1 = state_id s2 ⟹ (⋀x. x ∈ set (reads_finite e) ⟹ var_of s1 x = var_of s2 x) ⟹
       is_event e s1 b ⟹ guard_finite e s1 b = guard_finite e s2 b"
    and reads_leaves:
      "s1 ∈ states ⟹ s2 ∈ states ⟹ (state_id s1, e, q) ∈ set edges ⟹ state_id s1 = state_id s2 ⟹ (⋀x. x ∈ set (reads_finite e) ⟹ var_of s1 x = var_of s2 x) ⟹
       is_event e s1 b ⟹ leaves_finite e s1 b = leaves_finite e s2 b"
    and reads_trans:
      "s1 ∈ states ⟹ s2 ∈ states ⟹ (state_id s1, e, Some t) ∈ set edges ⟹ state_id s1 = state_id s2 ⟹ (⋀x. x ∈ set (reads_finite e) ⟹ var_of s1 x = var_of s2 x) ⟹
       is_event e s1 b ⟹ guard_finite e s1 b ⟹
       (λs'. map (var_of s') (writes_finite e)) ` set (trans_finite e s1 b) = (λs'. map (var_of s') (writes_finite e)) ` set (trans_finite e s2 b)"

(* 対称性：対称変換の集合 syms についての条件。
   対称変換は、状態の写像 f と可視イベントの写像 g の組 (f, g) であり、イベントには map_event g を施す。
   状態変数とフィールドの型が違っても、対称変換は状態と可視イベントの型だけで表せる。
   どの対称変換も、状態 ID・初期状態・試すイベント・ガード・遷移を保つ。
   置換子 perms_finite は、状態を移すのに使ってよい対称変換のリストを返す。
   syms は、この理論が条件を述べるためだけに固定する。 *)
locale model_finite_symmetry = model_finite_steps state_id edges start_edge edge_name is_event states
    guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite
  for state_id :: "'s ⇒ state_id" and edges :: "(state_id × 'edge_id × state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool" and states :: "'s set"
    and guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite +
  fixes syms         :: "(('s ⇒ 's) × ('a ⇒ 'a)) set"
    and perms_finite :: "'s ⇒ (('s ⇒ 's) × ('a ⇒ 'a)) list"         (* 置換子 *)
  assumes syms_id:     "(id, id) ∈ syms"
    and syms_comp:     "(f, g) ∈ syms ⟹ (f', g') ∈ syms ⟹ (f ∘ f', g ∘ g') ∈ syms"
    and syms_inv:      "(f, g) ∈ syms ⟹ bij f ∧ bij g ∧ (inv f, inv g) ∈ syms"
    and perms_sound:   "s ∈ states ⟹ set (perms_finite s) ⊆ syms"
    and state_id_perm: "(f, g) ∈ syms ⟹ s ∈ states ⟹ f s ∈ states ∧ state_id (f s) = state_id s"
    and init_perm:     "(f, g) ∈ syms ⟹ f ` set init_finite = set init_finite"
    and events_perm:   "(f, g) ∈ syms ⟹ s ∈ states ⟹ (state_id s, e, q) ∈ set edges ⟹
       set (events_finite e (f s)) = map_event g ` set (events_finite e s)"
    and guard_perm:    "(f, g) ∈ syms ⟹ s ∈ states ⟹ (state_id s, e, q) ∈ set edges ⟹ b ∈ set (events_finite e s) ⟹
       guard_finite e (f s) (map_event g b) = guard_finite e s b"
    and trans_perm:    "(f, g) ∈ syms ⟹ s ∈ states ⟹ (state_id s, e, Some t) ∈ set edges ⟹ b ∈ set (events_finite e s) ⟹ guard_finite e s b ⟹
       set (trans_finite e (f s) (map_event g b)) = f ` set (trans_finite e s b)"

(* 有限モードのモデル。 *)
locale model_finite = model_base state_id edges start_edge edge_name is_event states var_of dict_of local_id +
  model_finite_hints state_id edges start_edge edge_name is_event states
    guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite var_of reads_finite writes_finite +
  model_finite_symmetry state_id edges start_edge edge_name is_event states
    guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite syms perms_finite +
  model_finite_vars state_id var_of dict_of local_id vars_finite keys_finite put_entry_finite
  for state_id :: "'s ⇒ state_id" and edges :: "(state_id × 'edge_id × state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool" and states :: "'s set" and var_of :: "'s ⇒ var_name ⇒ 'v option" and dict_of local_id
    and guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite
    and reads_finite writes_finite syms perms_finite vars_finite keys_finite put_entry_finite

(* 無限モードの構成要素が定める遷移：状態 s から、s から出て遷移先をもつ辺のイベント b により、状態 s' に遷移する。 *)
definition step_of :: "('s ⇒ state_id) ⇒ (state_id × 'edge_id × state_id option) list ⇒ ('edge_id ⇒ 's ⇒ 'a event ⇒ bool) ⇒
    ('edge_id ⇒ 's ⇒ 'a event ⇒ bool) ⇒ ('edge_id ⇒ 's ⇒ 'a event ⇒ 's ⇒ bool) ⇒ ('s, 'a) step" where
  "step_of state_id edges is_event guard tr s b s' ⟷
     (∃e t. (state_id s, e, Some t) ∈ set edges ∧ is_event e s b ∧ guard e s b ∧ tr e s b s')"

(* 無限モードの遷移。無限モードをもつモデルでは、states は状態の型のすべての値の集合 UNIV である。無限モードで試すイベントは、イベント判定子が真を返すすべてのイベントである。 *)
locale model_infinite_steps = model_structure state_id edges start_edge edge_name is_event UNIV
  for state_id :: "'s ⇒ state_id" and edges :: "(state_id × 'edge_id × state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool" +
  fixes init_infinite  :: "'s ⇒ bool"                             (* 初期化子 *)
    and guard_infinite :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool"       (* ガード評価子 *)
    and trans_infinite :: "'edge_id ⇒ 's ⇒ 'a event ⇒ 's ⇒ bool"  (* 遷移子 *)
  assumes trans_infinite_lands:
      "(state_id s, e, Some t) ∈ set edges ⟹ is_event e s b ⟹ guard_infinite e s b ⟹ trans_infinite e s b s' ⟹ state_id s' = t"

context model_infinite_steps begin

abbreviation step :: "('s, 'a) step" where "step ≡ step_of state_id edges is_event guard_infinite trans_infinite"
abbreviation reach :: "'s ⇒ bool" where "reach ≡ lts_reach init_infinite step"

end

(* 無限モードのモデル。 *)
locale model_infinite = model_base state_id edges start_edge edge_name is_event UNIV var_of dict_of local_id +
  model_infinite_steps state_id edges start_edge edge_name is_event init_infinite guard_infinite trans_infinite
  for state_id :: "'s ⇒ state_id" and edges :: "(state_id × 'edge_id × state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool" and var_of :: "'s ⇒ var_name ⇒ 'v option" and dict_of local_id
    and init_infinite guard_infinite trans_infinite

(* 両モードの遷移：有限モードは無限モードの標本である。
   この理論は、ガードと遷移の条件を、無限モードで到達可能な状態に対してのみ課す。 *)
locale model_both_steps =
  model_finite_steps state_id edges start_edge edge_name is_event UNIV
    guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite +
  model_infinite_steps state_id edges start_edge edge_name is_event init_infinite guard_infinite trans_infinite
  for state_id :: "'s ⇒ state_id" and edges :: "(state_id × 'edge_id × state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool"
    and guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite
    and init_infinite guard_infinite trans_infinite +
  assumes init_sound:  "s ∈ set init_finite ⟹ init_infinite s"
    and guard_sound:   "reach s ⟹ (state_id s, e, q) ∈ set edges ⟹ is_event e s b ⟹ guard_finite e s b = guard_infinite e s b"
    and trans_sound:   "reach s ⟹ (state_id s, e, Some t) ∈ set edges ⟹ is_event e s b ⟹ guard_finite e s b ⟹
       s' ∈ set (trans_finite e s b) ⟹ trans_infinite e s b s'"

(* 両モードを与えるモデル。 *)
locale model_both =
  model_finite state_id edges start_edge edge_name is_event UNIV var_of dict_of local_id
    guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite
    reads_finite writes_finite syms perms_finite vars_finite keys_finite put_entry_finite +
  model_infinite state_id edges start_edge edge_name is_event var_of dict_of local_id init_infinite guard_infinite trans_infinite +
  model_both_steps state_id edges start_edge edge_name is_event
    guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite init_infinite guard_infinite trans_infinite
  for state_id :: "'s ⇒ state_id" and edges :: "(state_id × 'edge_id × state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool" and var_of :: "'s ⇒ var_name ⇒ 'v option" and dict_of local_id
    and guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite
    and reads_finite writes_finite syms perms_finite vars_finite keys_finite put_entry_finite
    and init_infinite guard_infinite trans_infinite

end
```

モデルは、構成要素のほかに、emit が埋め込む内部表現の `version`・内部表現の正規形・表現の番号をもつ（[`GLUE_ja.md`](GLUE_ja.md#emit)）。

健全性条件は、無限モードを扱える処理系（典型的には定理証明支援系）で実際に証明できる必要がある。
また、健全性条件から、関数であるどの構成要素も、事前条件を満たす入力について純粋かつ例外フリーであることが要求される。
emit とユーザーは、健全性条件を満たす構成要素を定義する。
構成要素が健全性条件を満たすことは、ドライバーの事前条件である（[`DRIVER_ja.md`](DRIVER_ja.md#ドライバーの事前条件)）。

事後状態の値の選び方は事後条件の式が定め、[値列挙子](DEFS_ja.md#値列挙子)を使ってもよい。

`model_both` を満たすモデルでは、有限モードで見つけた安全性の違反は無限モードでも違反である（[`validation/common/infinite/Model_Proofs.thy`](validation/common/infinite/Model_Proofs.thy) が証明する）。
一方、有限モードで見つけたデッドロックや活性の違反は、サンプリングで間引いた値のために偽陽性でありうる。
これは許容する（見つけた違反の原因を調べればすぐわかるため）。


## 内部表現のモデル

内部表現のモデルとは、emit が内部表現の1つの表現 `M` から生成するモデルである。
内部表現のモデルが満たす条件を、関数である構成要素については事前条件と事後条件（DbC）として、値である構成要素については値の健全性条件として、Isabelle の理論で次に定める。
有限モードを与える内部表現のモデルは `model_finite_steps_of_ir` と `model_finite_vars_of_ir` を、無限モードを与える内部表現のモデルは `model_infinite_steps_of_ir` と `model_vars_of_ir` を、両モードを与える内部表現のモデルはこれらと `model_both_steps_of_ir` を満たす。
これらを満たし、[辺のヒントと対称変換](#状態空間の削減のための情報)が `model_finite_hints` と `model_finite_symmetry` を満たす有限モードのモデルは、`model_finite` を満たす（[`validation/common/infinite/Model_Of_IR_Proofs.thy`](validation/common/infinite/Model_Of_IR_Proofs.thy) の `model_finite_of_ir_sound` が証明する）。
無限モードのモデルが `model_infinite` を満たすことと、両モードのモデルが両モードの遷移の条件 `model_both_steps` を満たすことも、同じ理論が証明する。

式とは、表現の文字列を、その言語の構文解析で読んだものである。
空の文字列を読んだ式は、空の文字列の IST（[文字列が指しうる名前](INTERNAL_REPRESENTATION_ja.md#文字列が指しうる名前)）が表す式である。
理論は、式の型を型の引数 `'exp` とし、式の中身を定めない。

意味関数とは、式・型・イベントパターンのどれかを受け、変数を指しうるものではその変数の値も受けて、それが表す値を返す関数である。
意味関数の名前は `denotes_` で始まり、`denotes_` の後ろは、何の意味関数であるかを表す。
式の意味関数の値は、対象言語が、受けた変数の値のもとで式を評価した値である。
式が指しうる変数は、[文字列が指しうる名前](INTERNAL_REPRESENTATION_ja.md#文字列が指しうる名前)の表が定める。
次の表の `m` は受信変数の値、`r` は事前の状態変数の値、`r'` は事後の状態変数の値である。

理論の引数は次のとおりである。
理論は引数の型だけを書き、引数の値は「定めるもの」の列のものが定める。

| 引数 | 意味 | 定めるもの |
|:---:|:---:|:---:|
| `M` | 型 `IR` の値の `Repr` の位置を、1つの表現の文字列を読んだ式に替えたものである。 | 図 |
| `denotes_type t` | 型 `t`（[型](#型)）の値の集合である。 | 対象言語と DEFS |
| `denotes_literal l` | リテラル `l` の値である。 | 対象言語 |
| `denotes_send x r` | 送る式 `x` の値である。 | 対象言語と DEFS |
| `denotes_leaf l m r` | [ガードの構文木](#ガードの構文木)の葉の式 `l` の真偽値である。 | 対象言語と DEFS |
| `denotes_post_finite p m r` | 有限モードの事後条件 `p` の値のリストの状態ごとの、状態変数の値を、リストの順に並べたものである。 | 対象言語と DEFS |
| `denotes_post_infinite p m r r'` | 無限モードの事後条件 `p` の真偽値である。 | 対象言語と DEFS |
| `tree_of g` | ガード `g` の[構文木](#ガードの構文木)である。 | 対象言語 |
| `name_text n` | 辺の名前 `n` の文字列（[辺の名前](INTERNAL_REPRESENTATION_ja.md#辺の名前)）である。 | CSDF |
| `input c` | チャネル `c` の[入力子](DEFS_ja.md)である。 | DEFS |
| `state_view s` | 状態の型の値 `s` が表す、状態 ID と状態変数の値の組である。 | 言語グルー |
| `event_view a` | 可視イベントの型の値 `a` が表す、名前とフィールドの値の組である。 | 言語グルー |
| `edge_of e` | 辺の一時的な ID `e` が指す辺である。 | 言語グルー |

emit したモデルが条件を満たすとは、条件を満たす `state_view`・`event_view`・`edge_of` があることである。
型の引数 `'v` は、型の違う値をまとめて指すための理論の型であり、言語グルーは、状態変数とフィールドの値を宣言した型の値のまま扱ってよい。

この理論は [`validation/common/infinite/Model_Of_IR_Spec.thy`](validation/common/infinite/Model_Of_IR_Spec.thy) の[表記](GLOSSARY_ja.md#理論の表記)であり、Isabelle でビルドできる。
理論が使う内部表現の型は、[合成](INTERNAL_REPRESENTATION_ja.md#合成)の理論 `IR_Spec` が定める。

```isabelle
theory Model_Of_IR_Spec imports IR_Spec Model_Spec begin

(* 変数の名前からその値への部分写像。'v は、型の違う値をまとめて指す、理論のための型である。 *)
type_synonym 'v env = "string ⇒ 'v option"

(* 内部表現の1本の辺：開始の辺、開始の辺でも終端の辺でもない辺、終端の辺のどれか。 *)
datatype 'exp ir_edge = StartE "'exp start_edge_t" | EdgeE "'exp edge_t" | EndE end_edge

(* 辺の、遷移元の状態 ID、遷移先の状態 ID、名前、イベントパターン、ヒント。 *)
primrec src_of :: "'exp ir_edge ⇒ state_id option" where
  "src_of (StartE i) = None" | "src_of (EdgeE i) = Some (e_src i)" | "src_of (EndE i) = Some (t_src i)"
primrec dst_of :: "'exp ir_edge ⇒ state_id option" where
  "dst_of (StartE i) = Some (s_dst i)" | "dst_of (EdgeE i) = Some (e_dst i)" | "dst_of (EndE i) = None"
primrec ir_name_of :: "'exp ir_edge ⇒ IR_Spec.edge_name" where
  "ir_name_of (StartE i) = s_name i" | "ir_name_of (EdgeE i) = e_name i" | "ir_name_of (EndE i) = t_name i"
primrec pattern_of :: "'exp ir_edge ⇒ 'exp event_pattern_t" where
  "pattern_of (StartE i) = event_pattern_t.Tau None" | "pattern_of (EdgeE i) = e_pattern i" | "pattern_of (EndE i) = event_pattern_t.Tick"
primrec reads_of :: "'exp ir_edge ⇒ var_name list" where
  "reads_of (StartE i) = []" | "reads_of (EdgeE i) = e_reads i" | "reads_of (EndE i) = []"
primrec writes_of :: "'exp ir_edge ⇒ var_name list" where
  "writes_of (StartE i) = []" | "writes_of (EdgeE i) = e_writes i" | "writes_of (EndE i) = []"

(* イベントパターンとその元のイベントパターンのうち、フィールドをもたないものの名前の集合。 *)
fun plain_of :: "'exp event_pattern_t ⇒ chan_name set" where
  "plain_of (EvName c) = {c}"
| "plain_of (event_pattern_t.Tau (Some p)) = plain_of p"
| "plain_of _ = {}"

(* イベントパターンかその元のイベントパターンが受信フィールドをもつとき、そのチャネルと受信変数。 *)
fun recv_of :: "'exp event_pattern_t ⇒ (chan_name × string) option" where
  "recv_of (Recv c x) = Some (c, x)"
| "recv_of (event_pattern_t.Tau (Some p)) = recv_of p"
| "recv_of _ = None"

(* 内部表現の1つの表現 M と、M の言語と、言語グルーが選ぶデータの表し方。
   'exp は M の言語の式の型、denotes_ で始まる引数は意味関数であり、state_view・event_view・edge_of は言語グルーが選ぶ。 *)
locale ir_model_base =
  fixes M               :: "'exp ir_t"                      (* 内部表現の1つの表現 *)
    and denotes_type    :: "ty ⇒ 'v set"                    (* 型の意味関数：型の値の集合 *)
    and denotes_literal :: "'exp ⇒ 'v"                      (* リテラルの意味関数 *)
    and denotes_send    :: "'exp ⇒ 'v env ⇒ 'v"             (* 送る式の意味関数：事前の状態変数の値を受ける *)
    and denotes_leaf    :: "'exp ⇒ 'v env ⇒ 'v env ⇒ bool"  (* 葉の式の意味関数：受信変数と事前の状態変数の値を受ける *)
    and tree_of         :: "'exp ⇒ 'exp tree"               (* ガードの式の、論理結合子で分けた構文木 *)
    and name_text       :: "IR_Spec.edge_name ⇒ edge_name"  (* 辺の名前の文字列 *)
    and state_view      :: "'s ⇒ state_id × 'v env"         (* 状態が表す、状態 ID と状態変数の値 *)
    and event_view      :: "'a ⇒ chan_name × 'v option"     (* 可視イベントが表す、名前とフィールドの値 *)
    and edge_of         :: "'edge_id ⇒ 'exp ir_edge"        (* 辺の一時的な ID が指す辺 *)
begin

(* 状態 s の、状態変数の値。 *)
abbreviation vars :: "'s ⇒ 'v env" where "vars s ≡ snd (state_view s)"

(* 状態空間：M の状態宣言ごとの、状態 ID と、宣言した状態変数のすべてに宣言した型の値を与える写像の組。 *)
definition StateSpace :: "(state_id × 'v env) set" where
  "StateSpace = {(q, r). ∃st. (q, st) ∈ set (ir_states M) ∧ dom r = fst ` set (st_vars st) ∧
                         (∀(x, t) ∈ set (st_vars st). ∃v ∈ denotes_type t. r x = Some v)}"

(* 状態の型の値のうち、StateSpace の要素を表すものの集合。未束縛の事後状態は、この集合の要素でない。 *)
definition States :: "'s set" where "States = {s. state_view s ∈ StateSpace}"

(* M の可視イベントの全体（CSPm の Events）：フィールドをもたないイベントの名前と、チャネルの名前とフィールドの型の値の組。 *)
definition Events :: "(chan_name × 'v option) set" where
  "Events = {(c, None) |c. ∃i ∈ set (ir_edges M). c ∈ plain_of (e_pattern i)} ∪
            {(c, Some v) |c v. ∃t. (c, t) ∈ set (ir_channels M) ∧ v ∈ denotes_type t}"

(* 開始の辺でない辺の集合。 *)
definition Edges :: "'exp ir_edge set" where "Edges = EdgeE ` set (ir_edges M) ∪ EndE ` set (ir_ends M)"

(* イベントパターンの意味関数：イベントパターンと事前の状態変数の値から、それが表すイベントと受信変数の値の組の集合を決める。
   この集合のイベントは、可視イベントを、名前とフィールドの値の組で書く。 *)
fun denotes_event_pattern :: "'exp event_pattern_t ⇒ 'v env ⇒ ((chan_name × 'v option) event × 'v env) set" where
  "denotes_event_pattern (EvName c) r = {(Visible (c, None), Map.empty)}"
| "denotes_event_pattern (Chan c l) r = {(Visible (c, Some (denotes_literal l)), Map.empty)}"
| "denotes_event_pattern (Send c x) r = {(Visible (c, Some (denotes_send x r)), Map.empty)}"
| "denotes_event_pattern (Recv c x) r = {(Visible (c, Some v), [x ↦ v]) |v. ∃t. (c, t) ∈ set (ir_channels M) ∧ v ∈ denotes_type t}"
| "denotes_event_pattern (event_pattern_t.Tau None) r = {(event.Tau None, Map.empty)}"
| "denotes_event_pattern (event_pattern_t.Tau (Some p)) r = {(event.Tau (Some a), m) |a m. (Visible a, m) ∈ denotes_event_pattern p r}"
| "denotes_event_pattern event_pattern_t.Tick r = {(event.Tick, Map.empty)}"

(* e は状態 s から出る辺である。 *)
definition outgoing :: "'edge_id ⇒ 's ⇒ bool" where
  "outgoing e s ⟷ edge_of e ∈ Edges ∧ src_of (edge_of e) = Some (fst (state_view s))"
(* b は e の s でのイベントであり、そのとき受信変数の値は m である。
   map_event event_view b は、b の可視イベントを、それが表す名前とフィールドの値の組で書いたイベントである。 *)
definition occurs :: "'edge_id ⇒ 's ⇒ 'a event ⇒ 'v env ⇒ bool" where
  "occurs e s b m ⟷ (map_event event_view b, m) ∈ denotes_event_pattern (pattern_of (edge_of e)) (vars s)"
(* b は e の s でのイベントである。
   例えば、イベントパターンが vend の辺では vend だけが、c?x の辺ではチャネル c の型のすべての値 v についての c.v がイベントであり、DEFS の入力子によらない。 *)
definition event_at :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool" where "event_at e s b ⟷ (∃m. occurs e s b m)"
(* 辺のガードの、葉の式を葉とする構文木。終端の辺のガードは空である。 *)
definition guard_of :: "'edge_id ⇒ 'exp tree" where
  "guard_of e = (case edge_of e of EdgeE i ⇒ tree_of (e_guard i) | _ ⇒ Op (list_all id) [])"
(* 受信変数の値が m であるときの、e の s でのガードの真偽値。 *)
definition holds :: "'edge_id ⇒ 's ⇒ 'v env ⇒ bool" where
  "holds e s m ⟷ denotes_guard_tree (guard_of e) (λl. denotes_leaf l m (vars s))"

(* 状態 ID 子 *)
definition pre_state_id :: "'s ⇒ bool" where "pre_state_id s ⟷ True"
definition post_state_id :: "'s ⇒ state_id ⇒ bool" where "post_state_id s y ⟷ y = fst (state_view s)"

(* 辺列挙子 *)
definition sound_edges :: "(state_id × 'edge_id × state_id option) list ⇒ bool" where
  "sound_edges y ⟷ distinct (map (λ(_, e, _). edge_of e) y) ∧
                   (λ(p, e, q). (Some p, edge_of e, q)) ` set y = (λi. (src_of i, i, dst_of i)) ` Edges"

(* 開始の辺 *)
definition sound_start_edge :: "'edge_id ⇒ bool" where "sound_start_edge y ⟷ edge_of y = StartE (ir_start M)"

(* 辺命名子 *)
definition pre_edge_name :: "'edge_id ⇒ bool" where "pre_edge_name e ⟷ edge_of e ∈ insert (StartE (ir_start M)) Edges"
definition post_edge_name :: "'edge_id ⇒ edge_name ⇒ bool" where "post_edge_name e y ⟷ y = name_text (ir_name_of (edge_of e))"

(* イベント判定子 *)
definition pre_is_event :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool" where "pre_is_event e s b ⟷ s ∈ States ∧ outgoing e s"
definition post_is_event :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool ⇒ bool" where "post_is_event e s b y ⟷ y = event_at e s b"

(* ガード評価子：両モードに共通である。
   事前条件の event_at e s b は、e のイベントでない b を除く（例：イベントパターンが vend の辺では coin.3 を除く）。 *)
definition pre_guard :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool" where "pre_guard e s b ⟷ s ∈ States ∧ outgoing e s ∧ event_at e s b"
definition post_guard :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool ⇒ bool" where
  "post_guard e s b y ⟷ (∀m. occurs e s b m ⟶ y = holds e s m)"

(* s は States の要素であり、e は s から出る、終端の辺でない辺であり、b は、e のガードが真である、e の s でのイベントである。 *)
definition enabled :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool" where
  "enabled e s b ⟷ s ∈ States ∧ outgoing e s ∧ dst_of (edge_of e) ≠ None ∧ (∃m. occurs e s b m ∧ holds e s m)"

end

(* 有限モードの構成要素の事前条件と事後条件（DbC）と、値の健全性条件。 *)
locale ir_model_finite = ir_model_base M denotes_type denotes_literal denotes_send denotes_leaf tree_of name_text state_view event_view edge_of
  for M :: "'exp ir_t" and denotes_type :: "ty ⇒ 'v set" and denotes_literal denotes_send denotes_leaf tree_of name_text
    and state_view :: "'s ⇒ state_id × 'v env" and event_view :: "'a ⇒ chan_name × 'v option" and edge_of :: "'edge_id ⇒ 'exp ir_edge" +
  fixes denotes_post_finite :: "'exp ⇒ 'v env ⇒ 'v env ⇒ 'v env list"  (* 有限モードの事後条件の意味関数：受信変数と事前の状態変数の値を受け、事後の状態変数の値のリストを返す *)
    and input               :: "chan_name ⇒ 'v list"                   (* DEFS の入力子 *)
begin

(* ガード構造子：y は、ガードの構文木の葉の式を、左から順に 0, 1, 2, … の番号に替えた木である。
   すなわち、y の葉の番号 i を i 番目の葉の式に替えた木は、論理結合子も含めて、ガードの構文木に等しい。 *)
definition pre_guard_tree_finite :: "'edge_id ⇒ bool" where "pre_guard_tree_finite e ⟷ edge_of e ∈ Edges"
definition post_guard_tree_finite :: "'edge_id ⇒ gtree ⇒ bool" where
  "post_guard_tree_finite e y ⟷ leaves_of y = [0..<length (leaves_of (guard_of e))] ∧
                                map_tree (λi. leaves_of (guard_of e) ! i) y = guard_of e"

(* 辺のヒント *)
definition pre_reads_finite :: "'edge_id ⇒ bool" where "pre_reads_finite e ⟷ edge_of e ∈ Edges"
definition post_reads_finite :: "'edge_id ⇒ var_name list ⇒ bool" where "post_reads_finite e y ⟷ y = reads_of (edge_of e)"
definition pre_writes_finite :: "'edge_id ⇒ bool" where "pre_writes_finite e ⟷ edge_of e ∈ Edges"
definition post_writes_finite :: "'edge_id ⇒ var_name list ⇒ bool" where "post_writes_finite e y ⟷ y = writes_of (edge_of e)"

(* 初期化子 *)
definition sound_init_finite :: "'s list ⇒ bool" where
  "sound_init_finite y ⟷ map state_view y = map (Pair (s_dst (ir_start M))) (denotes_post_finite (s_post (ir_start M)) Map.empty Map.empty)"

(* イベント列挙子 *)
definition pre_events_finite :: "'edge_id ⇒ 's ⇒ bool" where "pre_events_finite e s ⟷ s ∈ States ∧ outgoing e s"
definition post_events_finite :: "'edge_id ⇒ 's ⇒ 'a event list ⇒ bool" where
  "post_events_finite e s y ⟷ (case recv_of (pattern_of (edge_of e)) of
       Some (c, x) ⇒ list_all2 (λv b. occurs e s b [x ↦ v]) (input c) y
     | None ⇒ (∃b. y = [b] ∧ occurs e s b Map.empty))"

(* ガード解析子 *)
definition pre_leaves_finite :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool" where "pre_leaves_finite e s b ⟷ s ∈ States ∧ outgoing e s ∧ event_at e s b"
definition post_leaves_finite :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool list ⇒ bool" where
  "post_leaves_finite e s b y ⟷ (∀m. occurs e s b m ⟶ y = map (λl. denotes_leaf l m (vars s)) (leaves_of (guard_of e)))"

(* 遷移子 *)
definition pre_trans_finite :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool" where "pre_trans_finite e s b ⟷ enabled e s b"
definition post_trans_finite :: "'edge_id ⇒ 's ⇒ 'a event ⇒ 's list ⇒ bool" where
  "post_trans_finite e s b y ⟷ (∀i m. edge_of e = EdgeE i ⟶ occurs e s b m ⟶
     map state_view y = map (Pair (e_dst i)) (denotes_post_finite (e_post i) m (vars s)))"

end

(* 無限モードの構成要素の事前条件と事後条件（DbC）。 *)
locale ir_model_infinite = ir_model_base M denotes_type denotes_literal denotes_send denotes_leaf tree_of name_text state_view event_view edge_of
  for M :: "'exp ir_t" and denotes_type :: "ty ⇒ 'v set" and denotes_literal denotes_send denotes_leaf tree_of name_text
    and state_view :: "'s ⇒ state_id × 'v env" and event_view :: "'a ⇒ chan_name × 'v option" and edge_of :: "'edge_id ⇒ 'exp ir_edge" +
  fixes denotes_post_infinite :: "'exp ⇒ 'v env ⇒ 'v env ⇒ 'v env ⇒ bool"  (* 無限モードの事後条件の意味関数：受信変数・事前の状態変数・事後の状態変数の値を受ける *)
begin

(* 初期化子 *)
definition pre_init_infinite :: "'s ⇒ bool" where "pre_init_infinite s ⟷ True"
definition post_init_infinite :: "'s ⇒ bool ⇒ bool" where
  "post_init_infinite s y ⟷ y = (fst (state_view s) = s_dst (ir_start M) ∧ denotes_post_infinite (s_post (ir_start M)) Map.empty Map.empty (vars s))"

(* 遷移子 *)
definition pre_trans_infinite :: "'edge_id ⇒ 's ⇒ 'a event ⇒ 's ⇒ bool" where "pre_trans_infinite e s b s' ⟷ enabled e s b"
definition post_trans_infinite :: "'edge_id ⇒ 's ⇒ 'a event ⇒ 's ⇒ bool ⇒ bool" where
  "post_trans_infinite e s b s' y ⟷ (∀i m. edge_of e = EdgeE i ⟶ occurs e s b m ⟶
     y = (fst (state_view s') = e_dst i ∧ denotes_post_infinite (e_post i) m (vars s) (vars s')))"

end

(* 内部表現 M から生成したモデルの、図の構造。 *)
locale model_structure_of_ir = ir_model_base M denotes_type denotes_literal denotes_send denotes_leaf tree_of name_text state_view event_view edge_of
  for M :: "'exp ir_t" and denotes_type :: "ty ⇒ 'v set" and denotes_literal denotes_send denotes_leaf tree_of name_text
    and state_view :: "'s ⇒ state_id × 'v env" and event_view :: "'a ⇒ chan_name × 'v option" and edge_of :: "'edge_id ⇒ 'exp ir_edge" +
  fixes state_id   :: "'s ⇒ state_id"
    and edges      :: "(state_id × 'edge_id × state_id option) list"
    and start_edge :: "'edge_id"
    and edge_name  :: "'edge_id ⇒ edge_name"
    and is_event   :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool"
  assumes ir_names:   "distinct (map name_text (s_name (ir_start M) # map e_name (ir_edges M) @ map t_name (ir_ends M)))"
    and ir_no_tick:   "i ∈ set (ir_edges M) ⟹ e_pattern i ≠ event_pattern_t.Tick"
    and state_view_ok:   "inj state_view" "StateSpace ⊆ range state_view"
    and event_view_ok:   "inj event_view" "Events ⊆ range event_view"
    and state_id_ok:  "pre_state_id s ⟹ post_state_id s (state_id s)"
    and edges_ok:     "sound_edges edges"
    and start_ok:     "sound_start_edge start_edge"
    and name_ok:      "pre_edge_name e ⟹ post_edge_name e (edge_name e)"
    and is_event_ok:  "pre_is_event e s b ⟹ post_is_event e s b (is_event e s b)"

(* 内部表現 M から生成した有限モードのモデルの、遷移と辺のヒント。 *)
locale model_finite_steps_of_ir = model_structure_of_ir M denotes_type denotes_literal denotes_send denotes_leaf tree_of name_text state_view event_view edge_of
    state_id edges start_edge edge_name is_event +
  ir_model_finite M denotes_type denotes_literal denotes_send denotes_leaf tree_of name_text state_view event_view edge_of denotes_post_finite input
  for M :: "'exp ir_t" and denotes_type :: "ty ⇒ 'v set" and denotes_literal denotes_send denotes_leaf tree_of name_text
    and state_view :: "'s ⇒ state_id × 'v env" and event_view :: "'a ⇒ chan_name × 'v option" and edge_of :: "'edge_id ⇒ 'exp ir_edge"
    and state_id edges start_edge edge_name is_event denotes_post_finite input +
  fixes guard_tree_finite :: "'edge_id ⇒ gtree"
    and reads_finite      :: "'edge_id ⇒ var_name list"
    and writes_finite     :: "'edge_id ⇒ var_name list"
    and init_finite       :: "'s list"
    and events_finite     :: "'edge_id ⇒ 's ⇒ 'a event list"
    and guard_finite      :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool"
    and leaves_finite     :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool list"
    and trans_finite      :: "'edge_id ⇒ 's ⇒ 'a event ⇒ 's list"
  assumes tree_ok:    "pre_guard_tree_finite e ⟹ post_guard_tree_finite e (guard_tree_finite e)"
    and reads_ok:   "pre_reads_finite e ⟹ post_reads_finite e (reads_finite e)"
    and writes_ok:  "pre_writes_finite e ⟹ post_writes_finite e (writes_finite e)"
    and init_ok:    "sound_init_finite init_finite"
    and events_ok:  "pre_events_finite e s ⟹ post_events_finite e s (events_finite e s)"
    and guard_ok:   "pre_guard e s b ⟹ post_guard e s b (guard_finite e s b)"
    and leaves_ok:  "pre_leaves_finite e s b ⟹ post_leaves_finite e s b (leaves_finite e s b)"
    and trans_ok:   "pre_trans_finite e s b ⟹ post_trans_finite e s b (trans_finite e s b)"

(* 内部表現 M から生成した無限モードのモデルの、遷移。 *)
locale model_infinite_steps_of_ir = model_structure_of_ir M denotes_type denotes_literal denotes_send denotes_leaf tree_of name_text state_view event_view edge_of
    state_id edges start_edge edge_name is_event +
  ir_model_infinite M denotes_type denotes_literal denotes_send denotes_leaf tree_of name_text state_view event_view edge_of denotes_post_infinite
  for M :: "'exp ir_t" and denotes_type :: "ty ⇒ 'v set" and denotes_literal denotes_send denotes_leaf tree_of name_text
    and state_view :: "'s ⇒ state_id × 'v env" and event_view :: "'a ⇒ chan_name × 'v option" and edge_of :: "'edge_id ⇒ 'exp ir_edge"
    and state_id edges start_edge edge_name is_event denotes_post_infinite +
  fixes init_infinite  :: "'s ⇒ bool"
    and guard_infinite :: "'edge_id ⇒ 's ⇒ 'a event ⇒ bool"
    and trans_infinite :: "'edge_id ⇒ 's ⇒ 'a event ⇒ 's ⇒ bool"
  assumes state_view_onto: "range state_view = StateSpace"
    and init_ok:    "pre_init_infinite s ⟹ post_init_infinite s (init_infinite s)"
    and guard_ok:   "pre_guard e s b ⟹ post_guard e s b (guard_infinite e s b)"
    and trans_ok:   "pre_trans_infinite e s b s' ⟹ post_trans_infinite e s b s' (trans_infinite e s b s')"

(* 内部表現 M から生成し、両モードを与えるモデルの、遷移。両モードは、モードによらない構成要素を共有する。
   有限モードの事後条件の意味関数が返すリストの各要素 r' について、無限モードの事後条件の意味関数は r' に対して真を返す。
   この理論は、この条件を次の2つに対してのみ課す：開始の辺の事後条件（init_post_sound）と、
   無限モードで到達可能な状態から出る辺の、ガードを真とするイベントに対する事後条件（trans_post_sound）。 *)
locale model_both_steps_of_ir =
  fin: model_finite_steps_of_ir M denotes_type denotes_literal denotes_send denotes_leaf tree_of name_text state_view event_view edge_of
    state_id edges start_edge edge_name is_event denotes_post_finite input
    guard_tree_finite reads_finite writes_finite init_finite events_finite guard_finite leaves_finite trans_finite +
  inf: model_infinite_steps_of_ir M denotes_type denotes_literal denotes_send denotes_leaf tree_of name_text state_view event_view edge_of
    state_id edges start_edge edge_name is_event denotes_post_infinite init_infinite guard_infinite trans_infinite
  for M :: "'exp ir_t" and denotes_type :: "ty ⇒ 'v set" and denotes_literal denotes_send denotes_leaf tree_of name_text
    and state_view :: "'s ⇒ state_id × 'v env" and event_view :: "'a ⇒ chan_name × 'v option" and edge_of :: "'edge_id ⇒ 'exp ir_edge"
    and state_id edges start_edge edge_name is_event denotes_post_finite input
    guard_tree_finite reads_finite writes_finite init_finite events_finite guard_finite leaves_finite trans_finite
    denotes_post_infinite init_infinite guard_infinite trans_infinite +
  assumes init_post_sound: "r' ∈ set (denotes_post_finite (s_post (ir_start M)) Map.empty Map.empty) ⟹
       denotes_post_infinite (s_post (ir_start M)) Map.empty Map.empty r'"
    and trans_post_sound: "lts_reach init_infinite (step_of state_id edges is_event guard_infinite trans_infinite) s ⟹
       fin.outgoing e s ⟹ fin.occurs e s b m ⟹ fin.holds e s m ⟹ edge_of e = EdgeE i ⟹
       r' ∈ set (denotes_post_finite (e_post i) m (fin.vars s)) ⟹ denotes_post_infinite (e_post i) m (fin.vars s) r'"

(* 状態変数の構成要素の事前条件と事後条件（DbC）。
   dict_view は、組み込み型 dict の値が表す、キーから要素への部分写像であり、dict の値でない値では None である。
   local_view は、Promotion の辞書の要素である、局所の状態 ID と局所の状態変数のレコードの組の、局所の状態 ID であり、ほかの値では None である。
   value_view は、状態変数の値と辞書のキーと要素をまとめた型 'w の値が表す値である。 *)
locale ir_model_vars =
  fixes state_view :: "'s ⇒ state_id × 'v env"
    and dict_view  :: "'v ⇒ ('v ⇒ 'v option) option"
    and local_view :: "'v ⇒ state_id option"
    and value_view :: "'w ⇒ 'v"
begin

(* t2 は、状態 ID と状態変数の値の組 t1 の、状態変数 x の辞書の、キー k の要素だけを y に替えたものである。 *)
definition entry_put :: "var_name ⇒ 'v ⇒ 'v option ⇒ state_id × 'v env ⇒ state_id × 'v env ⇒ bool" where
  "entry_put x k y t1 t2 ⟷ (∃d1 d2 f. snd t1 x = Some d1 ∧ dict_view d1 = Some f ∧ dict_view d2 = Some (f(k := y)) ∧ t2 = (fst t1, (snd t1)(x ↦ d2)))"

(* 変数取得子 *)
definition pre_var_of :: "'s ⇒ var_name ⇒ bool" where "pre_var_of s x ⟷ True"
definition post_var_of :: "'s ⇒ var_name ⇒ 'w option ⇒ bool" where "post_var_of s x y ⟷ map_option value_view y = snd (state_view s) x"

(* 辞書取得子 *)
definition pre_dict_of :: "'w ⇒ bool" where "pre_dict_of d ⟷ True"
definition post_dict_of :: "'w ⇒ ('w ⇒ 'w option) option ⇒ bool" where
  "post_dict_of d y ⟷ (case dict_view (value_view d) of None ⇒ y = None
     | Some f ⇒ ∃g. y = Some g ∧ (∀k. map_option value_view (g k) = f (value_view k)) ∧ dom f ⊆ range value_view)"

(* 局所状態 ID 子 *)
definition pre_local_id :: "'w ⇒ bool" where "pre_local_id v ⟷ True"
definition post_local_id :: "'w ⇒ state_id option ⇒ bool" where "post_local_id v y ⟷ y = local_view (value_view v)"

(* 変数列挙子 *)
definition pre_vars_finite :: "'s ⇒ bool" where "pre_vars_finite s ⟷ True"
definition post_vars_finite :: "'s ⇒ var_name list ⇒ bool" where "post_vars_finite s y ⟷ distinct y ∧ set y = dom (snd (state_view s))"

(* キー列挙子 *)
definition pre_keys_finite :: "'w ⇒ bool" where "pre_keys_finite d ⟷ dict_view (value_view d) ≠ None"
definition post_keys_finite :: "'w ⇒ 'w list ⇒ bool" where
  "post_keys_finite d y ⟷ distinct y ∧ (∀f. dict_view (value_view d) = Some f ⟶ value_view ` set y = dom f)"

(* 要素設定子 *)
definition pre_put_entry_finite :: "var_name ⇒ 'w ⇒ 'w option ⇒ 's ⇒ bool" where "pre_put_entry_finite x k y s ⟷ True"
definition post_put_entry_finite :: "var_name ⇒ 'w ⇒ 'w option ⇒ 's ⇒ 's option ⇒ bool" where
  "post_put_entry_finite x k y s r ⟷
     (∀s'. r = Some s' ⟷ entry_put x (value_view k) (map_option value_view y) (state_view s) (state_view s'))"

end

(* 内部表現から生成したモデルの、状態変数の読み取り。 *)
locale model_vars_of_ir = ir_model_vars state_view dict_view local_view value_view
  for state_view :: "'s ⇒ state_id × 'v env" and dict_view local_view and value_view :: "'w ⇒ 'v" +
  fixes var_of   :: "'s ⇒ var_name ⇒ 'w option"
    and dict_of  :: "'w ⇒ ('w ⇒ 'w option) option"
    and local_id :: "'w ⇒ state_id option"
  assumes view_ok:     "inj state_view" "inj value_view"
    and dict_view_ok:  "dict_view d1 = Some f ⟹ dict_view d2 = Some f ⟹ d1 = d2"
    and var_of_ok:     "pre_var_of s x ⟹ post_var_of s x (var_of s x)"
    and dict_of_ok:    "pre_dict_of d ⟹ post_dict_of d (dict_of d)"
    and local_id_ok:   "pre_local_id v ⟹ post_local_id v (local_id v)"

(* 内部表現から生成した有限モードのモデルの、状態変数の列挙と置き換え。 *)
locale model_finite_vars_of_ir = model_vars_of_ir state_view dict_view local_view value_view var_of dict_of local_id
  for state_view :: "'s ⇒ state_id × 'v env" and dict_view local_view and value_view :: "'w ⇒ 'v" and var_of dict_of local_id +
  fixes vars_finite      :: "'s ⇒ var_name list"
    and keys_finite      :: "'w ⇒ 'w list"
    and put_entry_finite :: "var_name ⇒ 'w ⇒ 'w option ⇒ 's ⇒ 's option"
  assumes vars_ok:      "pre_vars_finite s ⟹ post_vars_finite s (vars_finite s)"
    and keys_ok:      "pre_keys_finite d ⟹ post_keys_finite d (keys_finite d)"
    and put_entry_ok: "pre_put_entry_finite x k y s ⟹ post_put_entry_finite x k y s (put_entry_finite x k y s)"

end
```


## ガードの構文木

論理結合子とは、ガードの言語の演算子か CSDF の[組み込み関数](BUILTIN_ja.md#組み込み関数)のうち、どのオペランド（引数）の型も結果の型も真偽値であるものである（例：Python の `and`・`or`・`not`、真偽値どうしの `==`・`!=`、組み込み関数 `implies`）。
ガードの構文木（理論の `tree_of` の値）は、次の規則で定まる、式を葉とする木である。
ガード構造子が返す構文木（理論の `gtree`）は、ガードの構文木の葉の式を、左から順に 0, 1, 2, … の番号に替えた木である。

* ガードの文字列が空であるとき、構文木は、オペランドをもたない論理積の節である。
* 式が論理結合子の適用であるとき、式の構文木は節 `Op f ts` である。
  `ts` は、オペランドの式の構文木を左から順に並べたリストである。
  `f` は、オペランドの真偽値のリストから、適用の値を返す関数である。
* ほかの式の構文木は、その式の葉である（例：`x > 0`、DEFS の関数の適用、真偽値の状態変数）。


## 状態変数と辞書の読み書き

辞書とは、[組み込み型](BUILTIN_ja.md) `dict` の値である。
辞書の要素とは、辞書の中でキーに対応する値である。
[Promotion](INTERNAL_REPRESENTATION_ja.md#promotion-の記法) の辞書の要素は、局所の状態の ID と、局所の状態変数のレコードの組である。

ドライバーは、図の型を知らずに、変数取得子・辞書取得子・局所状態 ID 子で状態の中の値を読む。
有限モードのモデルでは、ドライバーは、変数列挙子とキー列挙子で状態変数とキーを列挙し、要素設定子で辞書の要素を1つ置き換えた状態を作る。
無限モードのモデルが列挙子をもたないのは、無限モードの辞書（例：Isabelle の `map`）から、キーのリストを計算できないからである。

要素設定子が `None` を返すのは、状態変数の値が辞書でないとき、またはキーか要素の型がその辞書のキーか要素の型と一致しないときである。
ただし、要素を除く操作では、キーの型が一致しないときも、要素設定子は元の状態を返す。
辞書はそのキーの要素をもたないので、要素を除いた状態は元の状態に等しいからである。

入れ子の Promotion の内側の辞書は、外側の辞書の要素の、レコードの一部である。
辞書取得子・キー列挙子・要素設定子は、外側の辞書の要素を1つの値として扱う。


## 状態空間の削減のための情報

辺のヒント（`reads`・`writes`）は [`ANNOTATION_ja.md`](ANNOTATION_ja.md#csdf-hint-reads-と-csdf-hint-writes) で定める。
有限モードのモデルは、開始の辺でない辺のヒントを構成要素 `reads_finite`・`writes_finite` で与える。
理論の `model_finite_hints` は、ヒントの条件を有限モードの構成要素についての条件として書いたものである。

対称変換とは、状態の写像と可視イベントの写像の組であって、モデルの振る舞いを変えないものである。
対称変換をイベントに施すとは、可視イベントの写像を、可視イベントと、`tau` の元のイベントに施すことである（理論の `map_event`）。
理論の `model_finite_symmetry` は、対称変換の集合 `syms` と置換子 `perms_finite` について、有限モードの構成要素が満たす条件である。
emit は、置換子を DEFS の対称判定子から作る。
対称変換の集合 `syms` は [`DEFS_ja.md`](DEFS_ja.md#対称判定子) で定める。


## 型

状態の型と可視イベントの型は、図から生成され、生成コードに含まれる。
状態の型は、状態ごとにどの状態変数をもつかを表し、モデルごとに異なる型である。
可視イベントの型は、イベントとチャネルごとに、その名前とフィールドの型を表し、一度に emit したモデルが共有する1つの型である（[`GLUE_ja.md`](GLUE_ja.md#emit)）。
可視イベントの型を共有するのは、2つのモデルのトレースと失敗を、イベントを読み替えずに比べるためである。
状態変数の値とフィールドの値は、それぞれに宣言した型の値である。
フィールドの型は図の note で宣言する。
状態変数とフィールドの型そのものは図に書かれた型名を参照するだけで、生成しない。
参照先は DEFS のユーザー定義型、言語の組み込み型、または CSDF の[組み込み型](BUILTIN_ja.md)である。
生成された型をどう表現するかは glue が決める。
型の検査は言語処理系に任せる。
図と DEFS の型が合わないとき、モデル単体またはドライバーと組み合わせたビルドが失敗する。


## イベント

1つのイベントパターンのフィールドは高々1つである（Hoare の CSP に従う）。
イベントパターンの文法は [SYNTAX_ja.md](SYNTAX_ja.md) の `eventPattern` が定める。

`tau` は、元のイベントによらず内部イベントであり、フィールドをもたない。
内部選択やタイムアウトは `tau` の辺で書く。

フィールドの値に複数の値を入れたいときは、ユーザーはそれらを1つの値にまとめる型（[組み込み型](BUILTIN_ja.md) `tuple` や DEFS のユーザー定義型）を使う。

リテラルは対象言語のリテラルである（例：`c.1` と `c."1"` は、多くの言語で異なるリテラルである）。

受信フィールド `?` は自由変数だけをとる。
その値域はチャネルのフィールドの型のすべての値である。
有限モードで試す受信の値は、入力子の値だけである。
受信できる値の制限は、その辺のガードに書く。
受信変数の名前が、遷移元の状態の状態変数の名前に等しい辺について、ガードと事後条件の値は定めない。
受信値を状態変数 `x` の値に制限したいときは `c!x` と書く。

送信フィールド `!` の式（例：`c!x`、`c!(x + 1)`）が指しうる名前は、[文字列が指しうる名前](INTERNAL_REPRESENTATION_ja.md#文字列が指しうる名前)の表の `SEND` の `expr` の行が定める。
事後状態の値を送りたいときは、次のどちらかで書く。
値を外部選択にしたいときは `c?v` と書き、事後条件に `x' = v` を書く（`{ s −c.v→ s' | G ∧ R ∧ s'.x = v }`）。
値を内部選択にしたいときは、τ の辺で `x'` を決め、その後の辺に `c!x` と書く。


## 同値判定

比較が起きる概念の等しさをここで定める。

2つの値は、言語グルーが定める[値の等しさ](GLUE_ja.md#値の等しさ)で等しいとき等しい。
2つの状態は、同じ状態 ID をもち、すべての状態変数の値が等しいとき等しい。
2つの可視イベントは、名前が文字列として等しく、どちらもフィールドをもたないかフィールドの値が等しいとき等しい。
2つの `tau` は、どちらも元のイベントをもたないか、どちらも元のイベントをもち、元のイベントが等しいとき等しい。
2つの ✓ はいつも等しい。
可視イベント・`tau`・✓ は、互いに等しくない。


## 意味論

モデルの意味は、次の遷移をもつラベル付き遷移システム（LTS）の CSP 安定失敗意味論によって定める。
モデルは、次の条件をすべて満たす辺 `e` があるとき、またそのときに限り、遷移 `s −b→ s'` をもつ。

* `e` は `s` から出る、終端の辺でない辺である。
* 有限モードでは `b` はイベント列挙子が `e`・`s` について返すリストの要素であり、無限モードでは `b` は `e` の `s` でのイベントである。
* ガード評価子は `e`・`s`・`b` について真を返す。
* 有限モードでは `s'` は遷移子が `e`・`s`・`b` について返すリストの要素であり、無限モードでは遷移子は `e`・`s`・`b`・`s'` について真を返す。

モデルは、`s` から出る終端の辺 `e` があり、ガード評価子が `e`・`s`・✓ について真を返すとき、またそのときに限り、状態 `s` で ✓ を起こす。

LTS の到達可能な状態・トレース・安定失敗を、Isabelle の理論として次に定める。
モデルの到達可能な状態・トレース・安定失敗は、この理論の `init` をモデルの初期状態の条件、`step` をモデルの遷移、`term` をモデルが ✓ を起こす状態の条件としたものである。
この理論は [`validation/common/infinite/LTS_Spec.thy`](validation/common/infinite/LTS_Spec.thy) の[表記](GLOSSARY_ja.md#理論の表記)であり、Isabelle でビルドできる。

```isabelle
(* ラベル付き遷移システム（LTS）：状態の型 's と、初期状態の条件 init、遷移 step、✓ を起こす状態の条件 term からなる。
   この理論は、LTS の到達可能な状態・トレース・安定失敗を定める。 *)
theory LTS_Spec imports Main begin

(* イベント（FDR の Event）。'a は可視イベントの型であり、図のイベントとチャネルごとに1つの構成子をもち、
   チャネルの構成子の引数は、図が宣言したそのチャネルのフィールドの型の値である。 *)
datatype 'a event =
    Visible 'a       (* 可視イベント *)
  | Tau "'a option"  (* 内部イベント：Some に元のイベント（隠す前の可視イベント）をもつ *)
  | Tick             (* ✓ *)

(* 遷移の型：step s b s' は、状態 s からイベント b により状態 s' に遷移することを表す。 *)
type_synonym ('s, 'a) step = "'s ⇒ 'a event ⇒ 's ⇒ bool"

(* 到達可能な状態：init を満たす状態から、step による0回以上の遷移で到達できる状態。 *)
inductive lts_reach :: "('s ⇒ bool) ⇒ ('s, 'a) step ⇒ 's ⇒ bool" for init step where
  start: "init s ⟹ lts_reach init step s"
| succ:  "lts_reach init step s ⟹ step s b s' ⟹ lts_reach init step s'"

(* 可視イベントの列による遷移：lts_after step s t s' は、状態 s から、可視イベントの列 t を起こして状態 s' に至ることを表す。
   内部イベントは、列に現れない。 *)
inductive lts_after :: "('s, 'a) step ⇒ 's ⇒ 'a event list ⇒ 's ⇒ bool" for step where
  nil: "lts_after step s [] s"
| tau: "step s (Tau x) s' ⟹ lts_after step s' t s'' ⟹ lts_after step s t s''"
| vis: "step s (Visible a) s' ⟹ lts_after step s' t s'' ⟹ lts_after step s (Visible a # t) s''"

(* トレース：初期状態から起こせる可視イベントの列。その列を経て至る状態が ✓ を起こす場合は、列の末尾に ✓ を加えた列もトレースである。 *)
definition lts_traces :: "('s ⇒ bool) ⇒ ('s, 'a) step ⇒ ('s ⇒ bool) ⇒ 'a event list set" where
  "lts_traces init step term = {t. ∃s0 s. init s0 ∧ lts_after step s0 t s}
     ∪ {t @ [Tick] | t. ∃s0 s. init s0 ∧ lts_after step s0 t s ∧ term s}"

(* 安定な状態：内部イベントの遷移をもたない状態。 *)
definition lts_stable :: "('s, 'a) step ⇒ 's ⇒ bool" where
  "lts_stable step s ⟷ ¬ (∃x s'. step s (Tau x) s')"

(* 状態が拒否する集合：安定な状態 s は、s が起こさないイベントだけからなる集合 X を拒否する。X は内部イベントを含まない。 *)
definition lts_refuses :: "('s, 'a) step ⇒ ('s ⇒ bool) ⇒ 's ⇒ 'a event set ⇒ bool" where
  "lts_refuses step term s X ⟷ lts_stable step s ∧ (∀x. Tau x ∉ X)
     ∧ (Tick ∈ X ⟶ ¬ term s)
     ∧ (∀a. Visible a ∈ X ⟶ ¬ (∃s'. step s (Visible a) s'))"

(* 安定失敗：トレースと、内部イベントを含まない集合 X の組。次の3種類がある。
   1. トレースと、そのトレースを経て至る安定な状態が拒否する X の組。
   2. トレースと、✓ を含まない X の組。ただし、そのトレースを経て至る状態が ✓ を起こす場合に限る。
   3. ✓ で終わるトレースと、任意の X の組。 *)
definition lts_failures :: "('s ⇒ bool) ⇒ ('s, 'a) step ⇒ ('s ⇒ bool) ⇒ ('a event list × 'a event set) set" where
  "lts_failures init step term =
     {(t, X). ∃s0 s. init s0 ∧ lts_after step s0 t s ∧ lts_refuses step term s X}
   ∪ {(t, X). ∃s0 s. init s0 ∧ lts_after step s0 t s ∧ term s ∧ Tick ∉ X ∧ (∀x. Tau x ∉ X)}
   ∪ {(t @ [Tick], X) | t X. ∃s0 s. init s0 ∧ lts_after step s0 t s ∧ term s ∧ (∀x. Tau x ∉ X)}"

end
```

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
