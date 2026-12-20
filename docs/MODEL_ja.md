# モデル

モデルとは、イベントパターン・ガード・事後条件の3つ組のラベルをもつ状態遷移モデルである。
状態遷移モデルには、有界モデル検査・アニメーション用の有限モードと、定理証明用の無限モードがある。

可視イベントパターンとは、フィールドをもたない `c`、`c.リテラル`、`c!式`、`c?識別子` のことである。
イベントパターンは、可視イベントパターン、`tau`、可視イベントパターンを元のイベントパターンとしてもつ `tau`、✓ のどれかである。

`c.リテラル`・`c!式`・`c?識別子` の `c` をチャネル、`.リテラル`・`!式`・`?識別子` をフィールドと呼び、`?識別子` を受信フィールド、`!式` を送信フィールドと呼ぶ。
可視イベントとは、フィールドをもたない `c` と `c.値` のことである。
イベントは、可視イベント、`tau`、可視イベントを元のイベントとしてもつ `tau`、✓ のどれかであり、下の理論の型 `event` の値である。
イベント `c.v` の `v` を、そのフィールドの値と呼ぶ。

イベントパターンが表すイベントを、次の表で定める。

| イベントパターン | 表すイベント |
|:---:|:---:|
| フィールドをもたない `c` | `c` |
| `c.リテラル` | `v` をリテラルの値とする `c.v` |
| `c!式` | `v` を、事前状態での式の値とする `c.v` |
| `c?識別子` | チャネル `c` のフィールドの型のすべての値 `v` についての `c.v` |
| `tau` | `tau` |
| 可視イベントパターン `e` を元のイベントパターンとしてもつ `tau` | `e` が表す可視イベントを元のイベントとしてもつ `tau` |
| ✓ | ✓ |

受信変数とは、受信フィールド `?識別子` の識別子である。
ガードと事後条件は、受信変数で、その受信フィールドの値を読む。

モデルは次の構成要素からなり、ユーザーが各言語の処理系でコンパイルし、ドライバーと組み合わせて利用する。
構成要素は、[事前条件と事後条件（DbC）](GLOSSARY_ja.md#事前条件と事後条件dbc)で定める。
表の「理論の名前」は、下の理論で構成要素を表す名前であり、`_finite` は有限モードの構成要素、`_infinite` は無限モードの構成要素である。
ほかの構成要素はモードによらず、両モードを与えるモデルの2つのモードは、それらを共有する。
無限モードはイベント列挙子とガード解析子をもたない。
表の型は下の理論の型であり、`'s` は状態の型、`'e` は辺の一時的な ID の型、`'a` は可視イベントの型である。
表の `e` は辺、`s` は事前状態、`b` はイベント、`s'` は事後状態である。
状態 ID は図で状態に付けた別名（`state "Running" as running` の `running`）である。
状態とは、状態 ID と、状態変数の名前からその値への部分写像の組であり、モデルの中では言語グルーが与える状態の型の値で表す。
表の「辺」は、1回のビルドの中で1本の辺を指す辺の一時的な ID であり、辺の名前は、ビルドをまたいで1本の辺を指す値である（[辺の名前](INTERNAL_REPRESENTATION_ja.md#辺の名前)）。
辺列挙子の辺とは、辺列挙子のリストの組の辺である。
状態 `s` から出る辺とは、辺列挙子のリストの組のうち、遷移元が `s` の状態 ID である組の辺である。
`e` の `s` でのイベントとは、イベント判定子が `e`・`s`・`b` について真を返すイベント `b` である。

| 構成要素 | 理論の名前 | 有限モードの型 | 有限モードの事前条件 | 有限モードの事後条件（DbC） | 無限モードの型 | 無限モードの事前条件 | 無限モードの事後条件（DbC） |
|:---:|:---:|:---:|:---:|:---:|:---:|:---:|:---:|
| 状態 ID 子 | `state_id` | `'s ⇒ state_id` | 真 | `s` の状態 ID を返す。 | `'s ⇒ state_id` | 真 | 有限モードと同じ |
| 辺列挙子 | `edges` | `(state_id × 'e × state_id option) list` | 真 | 開始の辺を除く辺ごとに、遷移元の状態 ID・辺・遷移先の状態 ID（終端の辺では `None`）の組を1つもち、ほかの組をもたないリストである。 | `(state_id × 'e × state_id option) list` | 真 | 有限モードと同じ |
| 開始の辺 | `start_edge` | `'e` | 真 | 開始の辺の一時的な ID である。 | `'e` | 真 | 有限モードと同じ |
| 命名子 | `name` | `'e ⇒ edge_name` | `e` は開始の辺か辺列挙子の辺である。 | `e` の辺の名前を返す。開始の辺と辺列挙子の辺の名前は互いに異なる。 | `'e ⇒ edge_name` | `e` は開始の辺か辺列挙子の辺である。 | 有限モードと同じ |
| イベント判定子 | `is_event` | `'e ⇒ 's ⇒ 'a event ⇒ bool` | `e` は `s` から出る辺である。 | `b` が、事前状態 `s` で `e` のイベントパターンが表すイベントであるとき真を、それ以外のとき偽を返す。 | `'e ⇒ 's ⇒ 'a event ⇒ bool` | `e` は `s` から出る辺である。 | 有限モードと同じ |
| ガード構造子 | `guard_tree` | `'e ⇒ gtree` | `e` は辺列挙子の辺である。 | `e` のガードの[構文木](#ガードの構文木)を返す。葉の番号は、構文木の左から順に 0, 1, 2, … である。 | `'e ⇒ gtree` | `e` は辺列挙子の辺である。 | `e` のガードの[構文木](#ガードの構文木)を返す。 |
| 辺のヒント | `reads`・`writes` | `'e ⇒ var_name list option` | `e` は辺列挙子の辺である。 | `e` の `reads`・`writes` の宣言の状態変数の名前のリストを `Some` に入れて返し、宣言のない辺について `None` を返す。`writes` は、遷移で値が変わりうる状態変数のリストであり、`reads` は、その値だけで、ガードの値・送る値・事後状態の `writes` の状態変数（`writes` の宣言のない辺では、すべての状態変数）の値が決まる事前の状態変数のリストである（[`ANNOTATION_ja.md`](ANNOTATION_ja.md#csdf-hint-reads-と-csdf-hint-writes)）。 | `'e ⇒ var_name list option` | `e` は辺列挙子の辺である。 | 有限モードと同じ |
| 初期化子 | `init_finite`・`init_infinite` | `'s list` | 真 | 初期状態のリストである。両モードを与えるモデルでは、リストのどの状態についても、無限モードの初期化子は真を返す。 | `'s ⇒ bool` | 真 | `s` が初期状態であるとき真を、それ以外のとき偽を返す。 |
| イベント列挙子 | `events_finite` | `'e ⇒ 's ⇒ 'a event list` | `e` は `s` から出る辺である。 | `e` の `s` でのイベントのうち、有限モードで試すもののリストを返す。`e` のイベントパターンか元のイベントパターンが受信フィールド `c?識別子` をもつとき、チャネル `c` の[入力子](DEFS_ja.md)のリストの値 `v` ごとに、`v` をフィールドの値とするイベントを1つずつ、入力子のリストの順に並べる。それ以外のとき、`e` の `s` でのただ1つのイベントを並べる。 | — | — | — |
| ガード評価子 | `guard_finite`・`guard_infinite` | `'e ⇒ 's ⇒ 'a event ⇒ bool` | `e` は `s` から出る辺であり、`b` は `e` の `s` でのイベントである。 | 事前状態 `s` とイベント `b` についての `e` のガードの真偽値を返す。この真偽値は、ガード解析子が返す葉の真偽値を、ガード構造子が返す構文木で結合した値（理論の `evaluate`）に等しい。両モードを与えるモデルでは、無限モードのガード評価子が返す真偽値に等しい。 | `'e ⇒ 's ⇒ 'a event ⇒ bool` | `e` は `s` から出る辺であり、`b` は `e` の `s` でのイベントである。 | 事前状態 `s` とイベント `b` についての `e` のガードの真偽値を返す。 |
| ガード解析子 | `leaves_finite` | `'e ⇒ 's ⇒ 'a event ⇒ bool list` | `e` は `s` から出る辺であり、`b` は `e` の `s` でのイベントである。 | 事前状態 `s` とイベント `b` についての、ガード構造子の構文木の葉の真偽値を、葉の番号の順に並べたリストを返す。 | — | — | — |
| 遷移子 | `trans_finite`・`trans_infinite` | `'e ⇒ 's ⇒ 'a event ⇒ 's list` | `e` は `s` から出る、終端の辺でない辺であり、`b` は `e` の `s` でのイベントであり、有限モードのガード評価子は `e`・`s`・`b` について真を返す。 | `e` の事後条件が事前状態 `s` とイベント `b` について許す事後状態のリストを返す。リストのどの状態の状態 ID も `e` の遷移先の状態 ID である。両モードを与えるモデルでは、リストのどの状態についても、無限モードの遷移子は真を返す。 | `'e ⇒ 's ⇒ 'a event ⇒ 's ⇒ bool` | `e` は `s` から出る、終端の辺でない辺であり、`b` は `e` の `s` でのイベントであり、無限モードのガード評価子は `e`・`s`・`b` について真を返す。 | `s'` が、`e` の事後条件が事前状態 `s` とイベント `b` について許す事後状態であるとき真を、それ以外のとき偽を返す。真を返す `s'` の状態 ID は `e` の遷移先の状態 ID である。 |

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

(* イベント（FDR の Event）。'a は可視イベントの型であり、図のイベントとチャネルごとに1つの構成子をもち、
   チャネルの構成子の引数は、図が宣言したそのチャネルのフィールドの型の値である。 *)
datatype 'a event =
    Visible 'a        (* 可視イベント *)
  | Tau "'a option"   (* 内部イベント：Some に元のイベント（隠す前の可視イベント）をもつ *)
  | Tick              (* ✓ *)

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
   開始の辺 start_edge は辺列挙子の辺でない。この理論は、命名子を除く構成要素に、辺列挙子の辺についてだけ条件を課す。
   (state_id s, e, q) \<in> set edges は、e が状態 s から出る辺であることを表す。 *)
locale model_struct =
  fixes state_id   :: "'s \<Rightarrow> state_id"                                    (* 状態 ID 子 *)
    and edges      :: "(state_id \<times> 'e \<times> state_id option) list"           (* 辺列挙子 *)
    and start_edge :: "'e"                                                  (* 開始の辺 *)
    and name       :: "'e \<Rightarrow> edge_name"                                   (* 命名子 *)
    and is_event   :: "'e \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"                    (* イベント判定子 *)
    and guard_tree :: "'e \<Rightarrow> gtree"                                       (* ガード構造子 *)
    and reads      :: "'e \<Rightarrow> var_name list option"                        (* 辺のヒント *)
    and writes     :: "'e \<Rightarrow> var_name list option"                        (* 辺のヒント *)
  assumes edges_distinct: "distinct (map (\<lambda>(_, e, _). e) edges)"
    and start_not_edge:   "(p, start_edge, q) \<notin> set edges"
    and names_distinct:   "distinct (name start_edge # map (\<lambda>(_, e, _). name e) edges)"
    and end_event:        "(state_id s, e, None) \<in> set edges \<Longrightarrow> is_event e s b \<longleftrightarrow> b = Tick"
    and edge_event:       "(state_id s, e, Some t) \<in> set edges \<Longrightarrow> \<not> is_event e s Tick"

(* 有限モードの構成要素。 *)
locale model_finite = model_struct state_id edges start_edge name is_event guard_tree reads writes
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'e \<times> state_id option) list" and start_edge name
    and is_event :: "'e \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and guard_tree reads writes +
  fixes init_finite       :: "'s list"                                (* 初期化子 *)
    and events_finite     :: "'e \<Rightarrow> 's \<Rightarrow> 'a event list"             (* イベント列挙子 *)
    and guard_finite      :: "'e \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"          (* ガード評価子 *)
    and leaves_finite     :: "'e \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool list"     (* ガード解析子 *)
    and trans_finite      :: "'e \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's list"       (* 遷移子 *)
  assumes events_sound:   "(state_id s, e, q) \<in> set edges \<Longrightarrow> b \<in> set (events_finite e s) \<Longrightarrow> is_event e s b"
    and leaves_numbered:  "(state_id s, e, q) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> leaf_ids (guard_tree e) = [0..<length (leaves_finite e s b)]"
    and leaves_sound:     "(state_id s, e, q) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_finite e s b = evaluate (guard_tree e) (leaves_finite e s b)"
    and trans_finite_lands:
      "(state_id s, e, Some t) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_finite e s b \<Longrightarrow> s' \<in> set (trans_finite e s b) \<Longrightarrow> state_id s' = t"

(* 無限モードの構成要素。無限モードで試すイベントは、イベント判定子が真を返すすべてのイベントである。 *)
locale model_infinite = model_struct state_id edges start_edge name is_event guard_tree reads writes
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'e \<times> state_id option) list" and start_edge name
    and is_event :: "'e \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and guard_tree reads writes +
  fixes init_infinite       :: "'s \<Rightarrow> bool"                           (* 初期化子 *)
    and guard_infinite      :: "'e \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"        (* ガード評価子 *)
    and trans_infinite      :: "'e \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's \<Rightarrow> bool"  (* 遷移子 *)
  assumes trans_infinite_lands:
      "(state_id s, e, Some t) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_infinite e s b \<Longrightarrow> trans_infinite e s b s' \<Longrightarrow> state_id s' = t"

(* 両モードを与えるモデル：有限モードは無限モードの標本である。 *)
locale model =
  model_finite state_id edges start_edge name is_event guard_tree reads writes
    init_finite events_finite guard_finite leaves_finite trans_finite +
  model_infinite state_id edges start_edge name is_event guard_tree reads writes
    init_infinite guard_infinite trans_infinite
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'e \<times> state_id option) list" and start_edge name
    and is_event :: "'e \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and guard_tree reads writes
    init_finite events_finite guard_finite leaves_finite trans_finite
    init_infinite guard_infinite trans_infinite +
  assumes init_sound:  "s \<in> set init_finite \<Longrightarrow> init_infinite s"
    and guard_sound:   "(state_id s, e, q) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_finite e s b = guard_infinite e s b"
    and trans_sound:   "(state_id s, e, Some t) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_finite e s b \<Longrightarrow>
       s' \<in> set (trans_finite e s b) \<Longrightarrow> trans_infinite e s b s'"

(* 辺のヒントの意味：有限モードのモデルが辺のヒントについて満たす条件。宣言のない辺には何も課さない。
   same x s1 s2 は、2つの状態の状態変数 x の値が等しい（どちらの状態も x をもたないときを含む）ことを表す。
   状態変数ごとに型が違うので、値を返す関数でなく、値の等しさの述語で述べる。
   2つの状態は、状態 ID とすべての状態変数の値が等しいとき等しい（same_determines）。
   writes：遷移で writes にない状態変数の値は変わらない。
   reads：reads の状態変数の値が等しい、同じ状態の2つの事前状態では、その辺のイベントとガードの値が等しく、
   一方の事後状態ごとに、書き換える状態変数（writes の宣言がなければすべての状態変数）の値が等しい事後状態が他方にある。 *)
locale model_hints = model_finite state_id edges start_edge name is_event guard_tree reads writes
    init_finite events_finite guard_finite leaves_finite trans_finite
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'e \<times> state_id option) list" and start_edge name
    and is_event :: "'e \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and guard_tree reads writes
    init_finite events_finite guard_finite leaves_finite trans_finite +
  fixes same :: "var_name \<Rightarrow> 's \<Rightarrow> 's \<Rightarrow> bool"
  assumes same_equiv: "equivp (same x)"
    and same_determines: "state_id s1 = state_id s2 \<Longrightarrow> (\<And>x. same x s1 s2) \<Longrightarrow> s1 = s2"
    and writes_sound:
      "(state_id s, e, Some t) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_finite e s b \<Longrightarrow> writes e = Some ws \<Longrightarrow>
       s' \<in> set (trans_finite e s b) \<Longrightarrow> x \<notin> set ws \<Longrightarrow> same x s s'"
    and reads_events:
      "(state_id s1, e, q) \<in> set edges \<Longrightarrow> state_id s1 = state_id s2 \<Longrightarrow> reads e = Some rs \<Longrightarrow> (\<And>x. x \<in> set rs \<Longrightarrow> same x s1 s2) \<Longrightarrow>
       is_event e s1 = is_event e s2 \<and> set (events_finite e s1) = set (events_finite e s2)"
    and reads_guard:
      "(state_id s1, e, q) \<in> set edges \<Longrightarrow> state_id s1 = state_id s2 \<Longrightarrow> reads e = Some rs \<Longrightarrow> (\<And>x. x \<in> set rs \<Longrightarrow> same x s1 s2) \<Longrightarrow>
       is_event e s1 b \<Longrightarrow> guard_finite e s1 b = guard_finite e s2 b"
    and reads_trans:
      "(state_id s1, e, Some t) \<in> set edges \<Longrightarrow> state_id s1 = state_id s2 \<Longrightarrow> reads e = Some rs \<Longrightarrow> (\<And>x. x \<in> set rs \<Longrightarrow> same x s1 s2) \<Longrightarrow>
       is_event e s1 b \<Longrightarrow> guard_finite e s1 b \<Longrightarrow> s1' \<in> set (trans_finite e s1 b) \<Longrightarrow>
       \<exists>s2' \<in> set (trans_finite e s2 b). \<forall>x. (case writes e of Some ws \<Rightarrow> x \<in> set ws | None \<Rightarrow> True) \<longrightarrow> same x s1' s2'"

(* 対称性：有限モードのモデルが、対称変換の集合 syms について満たす条件。
   対称変換は、状態の写像 f と可視イベントの写像 g の組 (f, g) であり、イベントには map_event g を施す。
   状態変数とフィールドの型が違っても、対称変換は状態と可視イベントの型だけで表せる。
   どの対称変換も、状態 ID・初期状態・試すイベント・ガード・遷移を保つ。
   置換子 perms_finite は、状態を移すのに使ってよい対称変換のリストを返す。 *)
locale model_symmetry = model_finite state_id edges start_edge name is_event guard_tree reads writes
    init_finite events_finite guard_finite leaves_finite trans_finite
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'e \<times> state_id option) list" and start_edge name
    and is_event :: "'e \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and guard_tree reads writes
    init_finite events_finite guard_finite leaves_finite trans_finite +
  fixes syms :: "(('s \<Rightarrow> 's) \<times> ('a \<Rightarrow> 'a)) set"
    and perms_finite :: "'s \<Rightarrow> (('s \<Rightarrow> 's) \<times> ('a \<Rightarrow> 'a)) list"         (* 置換子 *)
  assumes syms_id:     "(id, id) \<in> syms"
    and syms_comp:     "(f, g) \<in> syms \<Longrightarrow> (f', g') \<in> syms \<Longrightarrow> (f \<circ> f', g \<circ> g') \<in> syms"
    and syms_inv:      "(f, g) \<in> syms \<Longrightarrow> \<exists>(f', g') \<in> syms. f' \<circ> f = id \<and> f \<circ> f' = id \<and> g' \<circ> g = id \<and> g \<circ> g' = id"
    and perms_sound:   "set (perms_finite s) \<subseteq> syms"
    and state_id_perm: "(f, g) \<in> syms \<Longrightarrow> state_id (f s) = state_id s"
    and init_perm:     "(f, g) \<in> syms \<Longrightarrow> f ` set init_finite = set init_finite"
    and events_perm:   "(f, g) \<in> syms \<Longrightarrow> (state_id s, e, q) \<in> set edges \<Longrightarrow>
       set (events_finite e (f s)) = map_event g ` set (events_finite e s)"
    and guard_perm:    "(f, g) \<in> syms \<Longrightarrow> (state_id s, e, q) \<in> set edges \<Longrightarrow> b \<in> set (events_finite e s) \<Longrightarrow>
       guard_finite e (f s) (map_event g b) = guard_finite e s b"
    and trans_perm:    "(f, g) \<in> syms \<Longrightarrow> (state_id s, e, Some t) \<in> set edges \<Longrightarrow> b \<in> set (events_finite e s) \<Longrightarrow> guard_finite e s b \<Longrightarrow>
       set (trans_finite e (f s) (map_event g b)) = f ` set (trans_finite e s b)"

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
`model_hints` の `same` は、2つの状態の1つの状態変数の値が等しいか否かの述語であり、理論がヒントの意味を述べるためだけに固定する。

対称変換とは、状態の写像と可視イベントの写像の組であって、モデルの振る舞いを変えないものである。
対称変換をイベントに施すとは、可視イベントの写像を、可視イベントと、`tau` の元のイベントに施すことである（理論の `map_event`）。
理論の `model_symmetry` は、対称変換の集合 `syms` と置換子 `perms_finite` について、有限モードの構成要素が満たす条件である。
置換子は、状態 `s` から、`s` を移すのに使ってよい対称変換のリストを返す構成要素であり、emit が DEFS の対称判定子から作る（[`DEFS_ja.md`](DEFS_ja.md#対称判定子)）。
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
有限モードで試す受信の値は、入力子のリストの値だけである。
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
2つの可視イベントは、名前が文字列として等しく、どちらもフィールドをもたないかフィールドの値が等しいとき等しい。
2つの `tau` は、どちらも元のイベントをもたないか、どちらも元のイベントをもち、元のイベントが等しいとき等しい。
2つの ✓ はいつも等しい。
可視イベント・`tau`・✓ は、互いに等しくない。


## 意味論

モデルの意味は、次の遷移をもつラベル付き遷移システムの CSP 安定失敗意味論によって定める。
モデルは、次の条件をすべて満たす辺 `e` があるとき、またそのときに限り、遷移 `s −b→ s'` をもつ。

* `e` は `s` から出る、終端の辺でない辺である。
* 有限モードでは `b` はイベント列挙子が `e`・`s` について返すリストの要素であり、無限モードでは `b` は `e` の `s` でのイベントである。
* ガード評価子は `e`・`s`・`b` について真を返す。
* 有限モードでは `s'` は遷移子が `e`・`s`・`b` について返すリストの要素であり、無限モードでは遷移子は `e`・`s`・`b`・`s'` について真を返す。

モデルは、`s` から出る終端の辺 `e` があり、ガード評価子が `e`・`s`・✓ について真を返すとき、またそのときに限り、状態 `s` で ✓ を起こす。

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
