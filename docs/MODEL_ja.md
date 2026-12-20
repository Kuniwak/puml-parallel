# モデル

モデルとは、イベントパターン・ガード・事後条件の3つ組のラベルをもつ状態遷移モデルである。
状態遷移モデルには、有界モデル検査・アニメーション用の有限モードと、定理証明用の無限モードがある。

可視イベントパターンとは、フィールドをもたない `c`、`c.リテラル`、`c!式`、`c?識別子` のことである。
イベントパターンは、可視イベントパターン、`tau`、可視イベントパターンを元のイベントパターンとしてもつ `tau`、✓ のどれかである。

`c.リテラル`・`c!式`・`c?識別子` の `c` をチャネル、`.リテラル`・`!式`・`?識別子` をフィールドと呼び、`?識別子` を受信フィールド、`!式` を送信フィールドと呼ぶ。
可視イベントとは、フィールドをもたない `c` と `c.値` のことである。
イベントは、可視イベント、`tau`、可視イベントを元のイベントとしてもつ `tau`、✓ のどれかであり、下の理論の型 `event` の値である。
イベント `c.v` の `v` を、そのフィールドの値と呼ぶ。

イベントパターンが表すイベントは、[内部表現のモデル](#内部表現のモデル)の理論の `denotes` が定める。
例えば、`c?x` は、チャネル `c` のフィールドの型のすべての値 `v` についての `c.v` を表し、入力子のリストの値に限らない。

受信変数とは、受信フィールド `?識別子` の識別子である。
ガードと事後条件は、受信変数で、その受信フィールドの値を読む。

モデルは次の構成要素からなり、ユーザーが各言語の処理系でコンパイルし、ドライバーと組み合わせて利用する。
`_finite` は有限モードの構成要素、`_infinite` は無限モードの構成要素の名前である。
ほかの構成要素はモードによらず、両モードを与えるモデルの2つのモードは、それらを共有する。
無限モードはイベント列挙子とガード解析子をもたない（表では `—` と書く）。
表の型は[健全性条件](#健全性条件)の理論の型であり、`'s` は状態の型、`'edge_id` は辺の一時的な ID の型、`'a` は可視イベントの型である。
状態 ID は図で状態に付けた別名（`state "Running" as running` の `running`）である。
状態とは、状態 ID と、状態変数の名前からその値への部分写像の組であり、モデルの中では言語グルーが与える状態の型の値で表す。
辺の一時的な ID（表の「辺の ID」）は、1回のビルドの中で1本の辺を指す値であり、辺の名前は、ビルドをまたいで1本の辺を指す値である（[辺の名前](INTERNAL_REPRESENTATION_ja.md#辺の名前)）。
状態 `s` から出る辺とは、辺列挙子のリストの組のうち、遷移元が `s` の状態 ID である組の辺である。
`e` の `s` でのイベントとは、イベント判定子が `e`・`s`・`b` について真を返すイベント `b` である。

表の「説明」は構成要素の役割の要約である。
構成要素の[事前条件と事後条件（DbC）](GLOSSARY_ja.md#事前条件と事後条件dbc)は、[内部表現のモデル](#内部表現のモデル)の理論の、表の「事前条件」と「事後条件（DbC）」の名前の定義が定める。
関数でない構成要素は事前条件をもたない。

| 構成要素 | 理論の名前 | 有限モードの型 | 無限モードの型 | 説明 | 事前条件 | 事後条件（DbC） |
|:---:|:---:|:---:|:---:|:---:|:---:|:---:|
| 状態 ID 子 | `state_id` | `'s ⇒ state_id` | `'s ⇒ state_id` | 状態の状態 ID を返す。 | `pre_state_id` | `post_state_id` |
| 辺列挙子 | `edges` | `(state_id × 'edge_id × state_id option) list` | `(state_id × 'edge_id × state_id option) list` | 開始の辺でない辺ごとの、遷移元の状態 ID・辺の ID・遷移先の状態 ID（終端の辺では `None`）の組のリストである。 | — | `post_edges` |
| 開始の辺 | `start_edge` | `'edge_id` | `'edge_id` | 開始の辺の ID である。 | — | `post_start_edge` |
| 命名子 | `name` | `'edge_id ⇒ edge_name` | `'edge_id ⇒ edge_name` | 辺の名前を返す。 | `pre_name` | `post_name` |
| イベント判定子 | `is_event` | `'edge_id ⇒ 's ⇒ 'a event ⇒ bool` | `'edge_id ⇒ 's ⇒ 'a event ⇒ bool` | イベントが、事前状態で辺のイベントパターンが表すイベントであるか否かを返す。 | `pre_is_event` | `post_is_event` |
| ガード構造子 | `guard_tree` | `'edge_id ⇒ gtree` | `'edge_id ⇒ gtree` | 辺のガードの[構文木](#ガードの構文木)を返す。有限モードでは、葉の番号は左から順に 0, 1, 2, … である。 | `pre_guard_tree` | `post_guard_tree`、有限モードではさらに `post_guard_tree_finite` |
| 辺のヒント | `reads`・`writes` | `'edge_id ⇒ var_name list option` | `'edge_id ⇒ var_name list option` | 辺のヒント（[`ANNOTATION_ja.md`](ANNOTATION_ja.md#csdf-hint-reads-と-csdf-hint-writes)）の宣言の状態変数の名前のリストを返し、宣言のない辺について `None` を返す。 | `pre_hints` | `post_reads`・`post_writes` |
| 初期化子 | `init_finite`・`init_infinite` | `'s list` | `'s ⇒ bool` | 有限モードでは初期状態のリストであり、無限モードでは状態が初期状態であるか否かを返す。 | 有限モードは —、無限モードは `pre_init_infinite` | `post_init_finite`・`post_init_infinite` |
| イベント列挙子 | `events_finite` | `'edge_id ⇒ 's ⇒ 'a event list` | — | 事前状態での辺のイベントのうち、有限モードで試すもののリストを返す。受信するイベントは、[入力子](DEFS_ja.md)のリストの値の順に並べる。 | `pre_events_finite` | `post_events_finite` |
| ガード評価子 | `guard_finite`・`guard_infinite` | `'edge_id ⇒ 's ⇒ 'a event ⇒ bool` | `'edge_id ⇒ 's ⇒ 'a event ⇒ bool` | 事前状態とイベントについての、辺のガードの真偽値を返す。 | `pre_guard` | `post_guard` |
| ガード解析子 | `leaves_finite` | `'edge_id ⇒ 's ⇒ 'a event ⇒ bool list` | — | 事前状態とイベントについての、ガードの構文木の葉の真偽値を、葉の番号の順に並べたリストを返す。 | `pre_guard` | `post_leaves_finite` |
| 遷移子 | `trans_finite`・`trans_infinite` | `'edge_id ⇒ 's ⇒ 'a event ⇒ 's list` | `'edge_id ⇒ 's ⇒ 'a event ⇒ 's ⇒ bool` | 有限モードでは、辺の事後条件が事前状態とイベントについて許す事後状態のリストを返し、無限モードでは、状態がそのような事後状態であるか否かを返す。 | `pre_trans` | `post_trans_finite`・`post_trans_infinite` |


## 健全性条件

健全性条件とは、ドライバーがモデルに求める条件である。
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

(* 葉の型を 'l とする構文木。節 Op f ts は、オペランドの構文木のリスト ts をもつ論理結合子の適用であり、
   f はオペランドの真偽値のリストから論理結合子の値を返す。 *)
datatype 'l tree = Leaf 'l | Op "bool list \<Rightarrow> bool" "'l tree list"

(* ガードの構文木。葉 Leaf i は、ガード解析子が返すリストの i 番目を指す。 *)
type_synonym gtree = "nat tree"

(* 構文木の葉を、左から順に並べたリスト。 *)
fun leaves_of :: "'l tree \<Rightarrow> 'l list" where
  "leaves_of (Leaf l) = [l]"
| "leaves_of (Op f ts) = concat (map leaves_of ts)"

(* 葉 l の真偽値を v l とするときの、構文木の真偽値。 *)
fun evaluate :: "('l \<Rightarrow> bool) \<Rightarrow> 'l tree \<Rightarrow> bool" where
  "evaluate v (Leaf l) = v l"
| "evaluate v (Op f ts) = f (map (evaluate v) ts)"

(* モードによらない構成要素：図の構造。's は図の状態の型（glue が与える）、
   'edge_id は辺の一時的な ID（EdgeEphemeralID）の型で、1回のビルドの中で1本の辺を指す。
   開始の辺 start_edge は辺列挙子の辺でない。この理論は、命名子を除く構成要素に、辺列挙子の辺についてだけ条件を課す。
   (state_id s, e, q) \<in> set edges は、e が状態 s から出る辺であることを表す。 *)
locale model_struct =
  fixes state_id   :: "'s \<Rightarrow> state_id"                                    (* 状態 ID 子 *)
    and edges      :: "(state_id \<times> 'edge_id \<times> state_id option) list"           (* 辺列挙子 *)
    and start_edge :: "'edge_id"                                                  (* 開始の辺 *)
    and name       :: "'edge_id \<Rightarrow> edge_name"                                   (* 命名子 *)
    and is_event   :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"                    (* イベント判定子 *)
    and guard_tree :: "'edge_id \<Rightarrow> gtree"                                       (* ガード構造子 *)
    and reads      :: "'edge_id \<Rightarrow> var_name list option"                        (* 辺のヒント *)
    and writes     :: "'edge_id \<Rightarrow> var_name list option"                        (* 辺のヒント *)
  assumes edges_distinct: "distinct (map (\<lambda>(_, e, _). e) edges)"
    and start_not_edge:   "(p, start_edge, q) \<notin> set edges"
    and names_distinct:   "distinct (name start_edge # map (\<lambda>(_, e, _). name e) edges)"
    and end_event:        "(state_id s, e, None) \<in> set edges \<Longrightarrow> is_event e s b \<longleftrightarrow> b = Tick"
    and edge_event:       "(state_id s, e, Some t) \<in> set edges \<Longrightarrow> \<not> is_event e s Tick"

(* 有限モードの構成要素。 *)
locale model_finite = model_struct state_id edges start_edge name is_event guard_tree reads writes
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and guard_tree reads writes +
  fixes init_finite       :: "'s list"                                (* 初期化子 *)
    and events_finite     :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event list"             (* イベント列挙子 *)
    and guard_finite      :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"          (* ガード評価子 *)
    and leaves_finite     :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool list"     (* ガード解析子 *)
    and trans_finite      :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's list"       (* 遷移子 *)
  assumes events_sound:   "(state_id s, e, q) \<in> set edges \<Longrightarrow> b \<in> set (events_finite e s) \<Longrightarrow> is_event e s b"
    and leaves_numbered:  "(state_id s, e, q) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> leaves_of (guard_tree e) = [0..<length (leaves_finite e s b)]"
    and leaves_sound:     "(state_id s, e, q) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_finite e s b = evaluate ((!) (leaves_finite e s b)) (guard_tree e)"
    and trans_finite_lands:
      "(state_id s, e, Some t) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_finite e s b \<Longrightarrow> s' \<in> set (trans_finite e s b) \<Longrightarrow> state_id s' = t"

(* 無限モードの構成要素。無限モードで試すイベントは、イベント判定子が真を返すすべてのイベントである。 *)
locale model_infinite = model_struct state_id edges start_edge name is_event guard_tree reads writes
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and guard_tree reads writes +
  fixes init_infinite       :: "'s \<Rightarrow> bool"                           (* 初期化子 *)
    and guard_infinite      :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"        (* ガード評価子 *)
    and trans_infinite      :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's \<Rightarrow> bool"  (* 遷移子 *)
  assumes trans_infinite_lands:
      "(state_id s, e, Some t) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_infinite e s b \<Longrightarrow> trans_infinite e s b s' \<Longrightarrow> state_id s' = t"

(* 両モードを与えるモデル：有限モードは無限モードの標本である。 *)
locale model =
  model_finite state_id edges start_edge name is_event guard_tree reads writes
    init_finite events_finite guard_finite leaves_finite trans_finite +
  model_infinite state_id edges start_edge name is_event guard_tree reads writes
    init_infinite guard_infinite trans_infinite
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and guard_tree reads writes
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
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and guard_tree reads writes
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
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and guard_tree reads writes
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


## 内部表現のモデル

内部表現のモデルとは、emit が内部表現の1つの表現 `M` から生成するモデルである。
内部表現のモデルが満たす条件を、構成要素ごとの事前条件と事後条件（DbC）として、Isabelle の理論で次に定める。
有限モードを与える内部表現のモデルは `model_finite_of_ir` を、無限モードを与える内部表現のモデルは `model_infinite_of_ir` を満たす。
`model_finite_of_ir` を満たすモデルは `model_finite` を満たし、`model_infinite_of_ir` を満たすモデルは `model_infinite` を満たす（[`validation/common/infinite/Model_Of_IR.thy`](validation/common/infinite/Model_Of_IR.thy) の証明）。

理論の次の引数は、内部表現・表現の言語・DEFS の意味である。
この意味は対象言語が定めるので、理論は引数の型だけを書く。

| 引数 | 意味 |
|:---:|:---:|
| `M` | 内部表現の `Model` であり、`Repr` の位置に1つの表現の文字列をもつ。 |
| `vals t` | 型 `t`（[型](#型)）の値の集合である。 |
| `expr x m r` | リテラルか送る式の文字列 `x` の値である。 |
| `cond l m r` | [ガードの構文木](#ガードの構文木)の葉の式 `l` の真偽値である。 |
| `parts g` | ガードの文字列 `g` の[構文木](#ガードの構文木)である。 |
| `posts p m r` | 有限モードの事後条件の文字列 `p` の値のリストの状態ごとの、状態変数の値を、リストの順に並べたものである。 |
| `post p m r r'` | 無限モードの事後条件の文字列 `p` の真偽値である。 |
| `name_text n` | 辺の名前 `n` の文字列（[辺の名前](INTERNAL_REPRESENTATION_ja.md#辺の名前)）である。 |
| `input c` | DEFS のチャネル `c` の[入力子](DEFS_ja.md)のリストである。 |

文字列の値は、[文字列が指しうる名前](INTERNAL_REPRESENTATION_ja.md#文字列が指しうる名前)の表の受信変数に `m` の値、事前の状態変数に `r` の値、事後の状態変数に `r'` の値を与えて、その言語の式として評価した値である。

引数 `StateView`・`EventView`・`EdgeOf` は、言語グルーが選ぶデータの表し方であり、状態の型・可視イベントの型・辺の一時的な ID の型の値が何を表すかを定める。
emit したモデルが条件を満たすとは、条件を満たす `StateView`・`EventView`・`EdgeOf` があることである。
型の引数 `'v` は、型の違う値をまとめて指すための理論の型であり、言語グルーは、状態変数とフィールドの値を宣言した型の値のまま扱ってよい。

この理論は [`validation/common/infinite/Model_Of_IR_Spec.thy`](validation/common/infinite/Model_Of_IR_Spec.thy) と同じであり、Isabelle でビルドできる。
理論が使う内部表現の型は、[合成](INTERNAL_REPRESENTATION_ja.md#合成)の理論 `IR_Spec` が定める。

```isabelle
theory Model_Of_IR_Spec imports IR_Spec Model_Spec begin

(* 変数の名前からその値への部分写像。'v は、型の違う値をまとめて指す、理論のための型である。 *)
type_synonym 'v env = "string \<Rightarrow> 'v option"

(* 内部表現の1本の辺：開始の辺、開始の辺でも終端の辺でもない辺、終端の辺のどれか。 *)
datatype 't ir_edge = StartE "'t start_edge_t" | EdgeE "'t edge_t" | EndE end_edge

(* 辺の、遷移元の状態 ID、遷移先の状態 ID、名前、イベントパターン、ヒント。 *)
primrec src_of :: "'t ir_edge \<Rightarrow> state_id option" where
  "src_of (StartE i) = None" | "src_of (EdgeE i) = Some (e_src i)" | "src_of (EndE i) = Some (t_src i)"
primrec dst_of :: "'t ir_edge \<Rightarrow> state_id option" where
  "dst_of (StartE i) = Some (s_dst i)" | "dst_of (EdgeE i) = Some (e_dst i)" | "dst_of (EndE i) = None"
primrec ir_name_of :: "'t ir_edge \<Rightarrow> IR_Spec.edge_name" where
  "ir_name_of (StartE i) = s_name i" | "ir_name_of (EdgeE i) = e_name i" | "ir_name_of (EndE i) = t_name i"
primrec pattern_of :: "'t ir_edge \<Rightarrow> 't event_pattern_t" where
  "pattern_of (StartE i) = event_pattern_t.Tau None" | "pattern_of (EdgeE i) = e_pattern i" | "pattern_of (EndE i) = event_pattern_t.Tick"
primrec reads_of :: "'t ir_edge \<Rightarrow> var_name list option" where
  "reads_of (StartE i) = None" | "reads_of (EdgeE i) = e_reads i" | "reads_of (EndE i) = None"
primrec writes_of :: "'t ir_edge \<Rightarrow> var_name list option" where
  "writes_of (StartE i) = None" | "writes_of (EdgeE i) = e_writes i" | "writes_of (EndE i) = None"

(* イベントパターンとその元のイベントパターンのうち、フィールドをもたないものの名前の集合。 *)
fun plain_of :: "'t event_pattern_t \<Rightarrow> chan_name set" where
  "plain_of (EvName c) = {c}"
| "plain_of (event_pattern_t.Tau (Some p)) = plain_of p"
| "plain_of _ = {}"

(* イベントパターンかその元のイベントパターンが受信フィールドをもつとき、そのチャネルと受信変数。 *)
fun recv_of :: "'t event_pattern_t \<Rightarrow> (chan_name \<times> string) option" where
  "recv_of (Recv c x) = Some (c, x)"
| "recv_of (event_pattern_t.Tau (Some p)) = recv_of p"
| "recv_of _ = None"

(* 2つの構文木の、葉を除いた形が等しい。 *)
definition same_shape :: "'a tree \<Rightarrow> 'b tree \<Rightarrow> bool" where
  "same_shape T U \<longleftrightarrow> map_tree (\<lambda>_. ()) T = map_tree (\<lambda>_. ()) U"

(* 内部表現の1つの表現 M と、M の言語と、言語グルーが選ぶデータの表し方。
   vals・expr・cond・parts は M の言語の意味であり、StateView・EventView・EdgeOf は言語グルーが選ぶ。 *)
locale ir_model =
  fixes M         :: "'t model_t"                              (* 内部表現の1つの表現 *)
    and vals      :: "ty \<Rightarrow> 'v set"                           (* 型の値の集合 *)
    and expr      :: "'t \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v"          (* 受信変数の値と事前の状態変数の値についての、リテラルか送る式の値 *)
    and cond      :: "'t \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> bool"        (* 同じく、ガードの構文木の葉の式の値 *)
    and parts     :: "'t \<Rightarrow> 't tree"                         (* ガードの文字列の、葉の式を葉とする構文木 *)
    and name_text :: "IR_Spec.edge_name \<Rightarrow> edge_name"        (* 辺の名前の文字列 *)
    and StateView :: "'s \<Rightarrow> state_id \<times> 'v env"             (* 状態が表す、状態 ID と状態変数の値 *)
    and EventView :: "'a \<Rightarrow> chan_name \<times> 'v option"         (* 可視イベントが表す、名前とフィールドの値 *)
    and EdgeOf    :: "'edge_id \<Rightarrow> 't ir_edge"                (* 辺の一時的な ID が指す辺 *)
begin

(* 状態 s の、状態変数の値。 *)
abbreviation vars :: "'s \<Rightarrow> 'v env" where "vars s \<equiv> snd (StateView s)"

(* M の状態が表すもの：M の状態 ID と、その状態のすべての状態変数の、宣言した型の値。 *)
definition StateViews :: "(state_id \<times> 'v env) set" where
  "StateViews = {(q, r). \<exists>st. (q, st) \<in> set (m_states M) \<and> dom r = fst ` set (st_vars st) \<and>
                              (\<forall>(x, t) \<in> set (st_vars st). \<exists>v \<in> vals t. r x = Some v)}"

(* M の可視イベントが表すもの：フィールドをもたないイベントの名前と、チャネルの名前とフィールドの型の値の組。 *)
definition EventViews :: "(chan_name \<times> 'v option) set" where
  "EventViews = {(c, None) |c. \<exists>i \<in> set (m_edges M). c \<in> plain_of (e_pattern i)} \<union>
                {(c, Some v) |c v. \<exists>t. (c, t) \<in> set (m_channels M) \<and> v \<in> vals t}"

(* 開始の辺でない辺の集合。 *)
definition Edges :: "'t ir_edge set" where "Edges = EdgeE ` set (m_edges M) \<union> EndE ` set (m_ends M)"

(* denotes p r b m：イベントパターン p は、事前の状態変数の値 r について、イベント b を表し、そのとき受信変数の値は m である。 *)
fun denotes :: "'t event_pattern_t \<Rightarrow> 'v env \<Rightarrow> 'a event \<Rightarrow> 'v env \<Rightarrow> bool" where
  "denotes (EvName c) r b m \<longleftrightarrow> m = Map.empty \<and> (\<exists>a. b = Visible a \<and> EventView a = (c, None))"
| "denotes (Chan c l) r b m \<longleftrightarrow> m = Map.empty \<and> (\<exists>a. b = Visible a \<and> EventView a = (c, Some (expr l Map.empty Map.empty)))"
| "denotes (Send c x) r b m \<longleftrightarrow> m = Map.empty \<and> (\<exists>a. b = Visible a \<and> EventView a = (c, Some (expr x Map.empty r)))"
| "denotes (Recv c x) r b m \<longleftrightarrow> (\<exists>a t v. (c, t) \<in> set (m_channels M) \<and> v \<in> vals t \<and>
     b = Visible a \<and> EventView a = (c, Some v) \<and> m = [x \<mapsto> v])"
| "denotes (event_pattern_t.Tau None) r b m \<longleftrightarrow> m = Map.empty \<and> b = event.Tau None"
| "denotes (event_pattern_t.Tau (Some p)) r b m \<longleftrightarrow> (\<exists>a. b = event.Tau (Some a) \<and> denotes p r (Visible a) m)"
| "denotes event_pattern_t.Tick r b m \<longleftrightarrow> m = Map.empty \<and> b = event.Tick"

(* e は状態 s から出る辺である。 *)
definition outgoing :: "'edge_id \<Rightarrow> 's \<Rightarrow> bool" where
  "outgoing e s \<longleftrightarrow> EdgeOf e \<in> Edges \<and> src_of (EdgeOf e) = Some (fst (StateView s))"
(* b は e の s でのイベントであり、そのとき受信変数の値は m である。 *)
definition occurs :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 'v env \<Rightarrow> bool" where
  "occurs e s b m \<longleftrightarrow> denotes (pattern_of (EdgeOf e)) (vars s) b m"
(* 辺のガードの、葉の式を葉とする構文木。終端の辺のガードは空である。 *)
definition guard_of :: "'edge_id \<Rightarrow> 't tree" where
  "guard_of e = (case EdgeOf e of EdgeE i \<Rightarrow> parts (e_guard i) | _ \<Rightarrow> Op (list_all id) [])"
(* 受信変数の値が m であるときの、e の s でのガードの真偽値。 *)
definition holds :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'v env \<Rightarrow> bool" where
  "holds e s m \<longleftrightarrow> evaluate (\<lambda>l. cond l m (vars s)) (guard_of e)"

(* 状態 ID 子 *)
definition pre_state_id :: "'s \<Rightarrow> bool" where "pre_state_id s \<longleftrightarrow> True"
definition post_state_id :: "'s \<Rightarrow> state_id \<Rightarrow> bool" where "post_state_id s y \<longleftrightarrow> y = fst (StateView s)"

(* 辺列挙子 *)
definition post_edges :: "(state_id \<times> 'edge_id \<times> state_id option) list \<Rightarrow> bool" where
  "post_edges y \<longleftrightarrow> distinct (map (\<lambda>(_, e, _). EdgeOf e) y) \<and>
                   (\<lambda>(p, e, q). (Some p, EdgeOf e, q)) ` set y = (\<lambda>i. (src_of i, i, dst_of i)) ` Edges"

(* 開始の辺 *)
definition post_start_edge :: "'edge_id \<Rightarrow> bool" where "post_start_edge y \<longleftrightarrow> EdgeOf y = StartE (m_start M)"

(* 命名子 *)
definition pre_name :: "'edge_id \<Rightarrow> bool" where "pre_name e \<longleftrightarrow> EdgeOf e \<in> insert (StartE (m_start M)) Edges"
definition post_name :: "'edge_id \<Rightarrow> edge_name \<Rightarrow> bool" where "post_name e y \<longleftrightarrow> y = name_text (ir_name_of (EdgeOf e))"

(* イベント判定子 *)
definition pre_is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" where "pre_is_event e s b \<longleftrightarrow> outgoing e s"
definition post_is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool \<Rightarrow> bool" where "post_is_event e s b y \<longleftrightarrow> y = (\<exists>m. occurs e s b m)"

(* ガード構造子 *)
definition pre_guard_tree :: "'edge_id \<Rightarrow> bool" where "pre_guard_tree e \<longleftrightarrow> EdgeOf e \<in> Edges"
definition post_guard_tree :: "'edge_id \<Rightarrow> gtree \<Rightarrow> bool" where "post_guard_tree e y \<longleftrightarrow> same_shape y (guard_of e)"
(* 有限モードを与えるモデルのガード構造子は、さらに次を満たす。 *)
definition post_guard_tree_finite :: "'edge_id \<Rightarrow> gtree \<Rightarrow> bool" where
  "post_guard_tree_finite e y \<longleftrightarrow> leaves_of y = [0..<length (leaves_of (guard_of e))]"

(* 辺のヒント *)
definition pre_hints :: "'edge_id \<Rightarrow> bool" where "pre_hints e \<longleftrightarrow> EdgeOf e \<in> Edges"
definition post_reads :: "'edge_id \<Rightarrow> var_name list option \<Rightarrow> bool" where "post_reads e y \<longleftrightarrow> y = reads_of (EdgeOf e)"
definition post_writes :: "'edge_id \<Rightarrow> var_name list option \<Rightarrow> bool" where "post_writes e y \<longleftrightarrow> y = writes_of (EdgeOf e)"

(* ガード評価子：両モードに共通である。 *)
definition pre_guard :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" where "pre_guard e s b \<longleftrightarrow> outgoing e s \<and> (\<exists>m. occurs e s b m)"
definition post_guard :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool \<Rightarrow> bool" where
  "post_guard e s b y \<longleftrightarrow> (\<forall>m. occurs e s b m \<longrightarrow> y = holds e s m)"

(* 遷移子の事前条件：両モードに共通である。 *)
definition pre_trans :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" where
  "pre_trans e s b \<longleftrightarrow> outgoing e s \<and> dst_of (EdgeOf e) \<noteq> None \<and> (\<exists>m. occurs e s b m \<and> holds e s m)"

end

(* 有限モードの構成要素の事前条件と事後条件（DbC）。 *)
locale ir_model_finite = ir_model M vals expr cond parts name_text StateView EventView EdgeOf
  for M :: "'t model_t" and vals :: "ty \<Rightarrow> 'v set" and expr cond parts name_text
    and StateView :: "'s \<Rightarrow> state_id \<times> 'v env" and EventView :: "'a \<Rightarrow> chan_name \<times> 'v option" and EdgeOf :: "'edge_id \<Rightarrow> 't ir_edge" +
  fixes posts :: "'t \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env list"   (* 受信変数の値と事前の状態変数の値についての、有限モードの事後条件の値：事後の状態変数の値のリスト *)
    and input :: "chan_name \<Rightarrow> 'v list"                  (* DEFS の入力子 *)
begin

(* 初期化子 *)
definition post_init_finite :: "'s list \<Rightarrow> bool" where
  "post_init_finite y \<longleftrightarrow> map StateView y = map (Pair (s_dst (m_start M))) (posts (s_post (m_start M)) Map.empty Map.empty)"

(* イベント列挙子 *)
definition pre_events_finite :: "'edge_id \<Rightarrow> 's \<Rightarrow> bool" where "pre_events_finite e s \<longleftrightarrow> outgoing e s"
definition post_events_finite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event list \<Rightarrow> bool" where
  "post_events_finite e s y \<longleftrightarrow> (case recv_of (pattern_of (EdgeOf e)) of
       Some (c, x) \<Rightarrow> list_all2 (\<lambda>v b. occurs e s b [x \<mapsto> v]) (input c) y
     | None \<Rightarrow> (\<exists>b. y = [b] \<and> occurs e s b Map.empty))"

(* ガード解析子：事前条件はガード評価子と同じである。 *)
definition post_leaves_finite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool list \<Rightarrow> bool" where
  "post_leaves_finite e s b y \<longleftrightarrow> (\<forall>m. occurs e s b m \<longrightarrow> y = map (\<lambda>l. cond l m (vars s)) (leaves_of (guard_of e)))"

(* 遷移子 *)
definition post_trans_finite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's list \<Rightarrow> bool" where
  "post_trans_finite e s b y \<longleftrightarrow> (\<forall>i m. EdgeOf e = EdgeE i \<longrightarrow> occurs e s b m \<longrightarrow>
     map StateView y = map (Pair (e_dst i)) (posts (e_post i) m (vars s)))"

end

(* 無限モードの構成要素の事前条件と事後条件（DbC）。 *)
locale ir_model_infinite = ir_model M vals expr cond parts name_text StateView EventView EdgeOf
  for M :: "'t model_t" and vals :: "ty \<Rightarrow> 'v set" and expr cond parts name_text
    and StateView :: "'s \<Rightarrow> state_id \<times> 'v env" and EventView :: "'a \<Rightarrow> chan_name \<times> 'v option" and EdgeOf :: "'edge_id \<Rightarrow> 't ir_edge" +
  fixes post :: "'t \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> bool"   (* 受信変数の値・事前の状態変数の値・事後の状態変数の値についての、無限モードの事後条件の値 *)
begin

(* 初期化子 *)
definition pre_init_infinite :: "'s \<Rightarrow> bool" where "pre_init_infinite s \<longleftrightarrow> True"
definition post_init_infinite :: "'s \<Rightarrow> bool \<Rightarrow> bool" where
  "post_init_infinite s y \<longleftrightarrow> y = (fst (StateView s) = s_dst (m_start M) \<and> post (s_post (m_start M)) Map.empty Map.empty (vars s))"

(* 遷移子 *)
definition post_trans_infinite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's \<Rightarrow> bool \<Rightarrow> bool" where
  "post_trans_infinite e s b s' y \<longleftrightarrow> (\<forall>i m. EdgeOf e = EdgeE i \<longrightarrow> occurs e s b m \<longrightarrow>
     y = (fst (StateView s') = e_dst i \<and> post (e_post i) m (vars s) (vars s')))"

end

(* 内部表現 M から生成したモデルの、モードによらない構成要素。 *)
locale model_struct_of_ir = ir_model M vals expr cond parts name_text StateView EventView EdgeOf
  for M :: "'t model_t" and vals :: "ty \<Rightarrow> 'v set" and expr cond parts name_text
    and StateView :: "'s \<Rightarrow> state_id \<times> 'v env" and EventView :: "'a \<Rightarrow> chan_name \<times> 'v option" and EdgeOf :: "'edge_id \<Rightarrow> 't ir_edge" +
  fixes state_id   :: "'s \<Rightarrow> state_id"
    and edges      :: "(state_id \<times> 'edge_id \<times> state_id option) list"
    and start_edge :: "'edge_id"
    and name       :: "'edge_id \<Rightarrow> edge_name"
    and is_event   :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"
    and guard_tree :: "'edge_id \<Rightarrow> gtree"
    and reads      :: "'edge_id \<Rightarrow> var_name list option"
    and writes     :: "'edge_id \<Rightarrow> var_name list option"
  assumes ir_names:   "distinct (map name_text (s_name (m_start M) # map e_name (m_edges M) @ map t_name (m_ends M)))"
    and ir_no_tick:   "i \<in> set (m_edges M) \<Longrightarrow> e_pattern i \<noteq> event_pattern_t.Tick"
    and state_view:   "inj StateView" "StateViews \<subseteq> range StateView"
    and event_view:   "inj EventView" "EventViews \<subseteq> range EventView"
    and state_id_ok:  "pre_state_id s \<Longrightarrow> post_state_id s (state_id s)"
    and edges_ok:     "post_edges edges"
    and start_ok:     "post_start_edge start_edge"
    and name_ok:      "pre_name e \<Longrightarrow> post_name e (name e)"
    and is_event_ok:  "pre_is_event e s b \<Longrightarrow> post_is_event e s b (is_event e s b)"
    and tree_ok:      "pre_guard_tree e \<Longrightarrow> post_guard_tree e (guard_tree e)"
    and reads_ok:     "pre_hints e \<Longrightarrow> post_reads e (reads e)"
    and writes_ok:    "pre_hints e \<Longrightarrow> post_writes e (writes e)"

(* 内部表現 M から生成した有限モードのモデル。 *)
locale model_finite_of_ir = model_struct_of_ir M vals expr cond parts name_text StateView EventView EdgeOf
    state_id edges start_edge name is_event guard_tree reads writes + ir_model_finite M vals expr cond parts name_text StateView EventView EdgeOf posts input
  for M :: "'t model_t" and vals :: "ty \<Rightarrow> 'v set" and expr cond parts name_text
    and StateView :: "'s \<Rightarrow> state_id \<times> 'v env" and EventView :: "'a \<Rightarrow> chan_name \<times> 'v option" and EdgeOf :: "'edge_id \<Rightarrow> 't ir_edge"
    and state_id edges start_edge name is_event guard_tree reads writes posts input +
  fixes init_finite   :: "'s list"
    and events_finite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event list"
    and guard_finite  :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"
    and leaves_finite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool list"
    and trans_finite  :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's list"
  assumes numbers_ok: "pre_guard_tree e \<Longrightarrow> post_guard_tree_finite e (guard_tree e)"
    and init_ok:    "post_init_finite init_finite"
    and events_ok:  "pre_events_finite e s \<Longrightarrow> post_events_finite e s (events_finite e s)"
    and guard_ok:   "pre_guard e s b \<Longrightarrow> post_guard e s b (guard_finite e s b)"
    and leaves_ok:  "pre_guard e s b \<Longrightarrow> post_leaves_finite e s b (leaves_finite e s b)"
    and trans_ok:   "pre_trans e s b \<Longrightarrow> post_trans_finite e s b (trans_finite e s b)"

(* 内部表現 M から生成した無限モードのモデル。 *)
locale model_infinite_of_ir = model_struct_of_ir M vals expr cond parts name_text StateView EventView EdgeOf
    state_id edges start_edge name is_event guard_tree reads writes + ir_model_infinite M vals expr cond parts name_text StateView EventView EdgeOf post
  for M :: "'t model_t" and vals :: "ty \<Rightarrow> 'v set" and expr cond parts name_text
    and StateView :: "'s \<Rightarrow> state_id \<times> 'v env" and EventView :: "'a \<Rightarrow> chan_name \<times> 'v option" and EdgeOf :: "'edge_id \<Rightarrow> 't ir_edge"
    and state_id edges start_edge name is_event guard_tree reads writes post +
  fixes init_infinite  :: "'s \<Rightarrow> bool"
    and guard_infinite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"
    and trans_infinite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's \<Rightarrow> bool"
  assumes state_view_onto: "range StateView = StateViews"
    and init_ok:    "pre_init_infinite s \<Longrightarrow> post_init_infinite s (init_infinite s)"
    and guard_ok:   "pre_guard e s b \<Longrightarrow> post_guard e s b (guard_infinite e s b)"
    and trans_ok:   "pre_trans e s b \<Longrightarrow> post_trans_infinite e s b s' (trans_infinite e s b s')"

end
```


## ガードの構文木

論理結合子とは、ガードの言語の演算子か CSDF の[組み込み関数](BUILTIN_ja.md#組み込み関数)のうち、どのオペランド（引数）の型も結果の型も真偽値であるものである（例：Python の `and`・`or`・`not`、真偽値どうしの `==`・`!=`、組み込み関数 `implies`）。
ガードの構文木（理論の `parts` の値）は、次の規則で定まる、式を葉とする木である。
ガード構造子が返す構文木（理論の `gtree`）は、式の代わりに番号を葉とする、同じ形の木である。

* ガードが空の文字列であるとき、構文木は、オペランドをもたない論理積の節である。
* 式が論理結合子の適用であるとき、式の構文木は節 `Op f ts` である。
  `ts` は、オペランドの式の構文木を左から順に並べたリストである。
  `f` は、オペランドの真偽値のリストから、適用の値を返す関数である。
* ほかの式の構文木は、その式の葉である（例：`x > 0`、DEFS の関数の適用、真偽値の状態変数）。


## 状態空間の削減のための情報

辺のヒント（`reads`・`writes`）は [`ANNOTATION_ja.md`](ANNOTATION_ja.md#csdf-hint-reads-と-csdf-hint-writes) で定める。
モデルは、辺のヒントを構成要素 `reads`・`writes` で与える。
理論の `model_hints` は、ヒントの意味を有限モードの構成要素についての条件として書いたものである。
`model_hints` の `same` は、2つの状態の1つの状態変数の値が等しいか否かの述語であり、理論がヒントの意味を述べるためだけに固定する。
内部表現のモデルでは、`same x s1 s2` は `snd (StateView s1) x = snd (StateView s2) x` である。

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
