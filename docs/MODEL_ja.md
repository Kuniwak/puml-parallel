# モデル

モデルとは、イベント・ガード・事後条件の3つ組のラベルをもつ状態遷移モデルである。
状態遷移モデルには、有界モデル検査・アニメーション用の有限モードと、定理証明用の無限モードがある。

モデルは次の構成要素からなり、ユーザーが各言語の処理系でコンパイルし、ドライバーと組み合わせて利用する。

構成要素の型と健全性条件を、Isabelle の理論として次に定める。
`model_struct` はモードによらない構成要素、`model_finite` は有限モード、`model_infinite` は無限モード、`model` は両モードを与えるモデルである。
モデルは、有限モードだけ、無限モードだけ、または両モードを与える。
有限モードを与えるモデルは `model_finite` を、無限モードを与えるモデルは `model_infinite` を、両モードを与えるモデルは `model` を満たさなければならない。
この理論は [`validation/common/infinite/Model_Spec.thy`](validation/common/infinite/Model_Spec.thy) と同じであり、Isabelle でビルドできる。

```isabelle
theory Model_Spec imports Main begin

(* 状態 ID：図で状態に付けた別名（state "Running" as running の running）。表示の名前ではない。 *)
type_synonym state_id = string
(* 状態変数の名前と、状態変数の型の名前。 *)
type_synonym var_name = string
type_synonym type_name = string
(* 辺の名前（INTERNAL_REPRESENTATION_ja.md#辺の名前）。ビルドをまたいで1本の辺を指す。 *)
type_synonym edge_name = string

(* 値を束縛する前のイベント。'c はチャネルの型、'v はチャネルパラメータの型である。 *)
datatype ('c, 'v) event =
    Tau "('c, 'v) event option"  (* tau：隠蔽した辺では Some に元のイベント（original）をもつ *)
  | Tick                         (* ✓ *)
  | Sig 'c                       (* チャネルパラメータをもたない c *)
  | Lit 'c 'v                    (* c.リテラル：'v はリテラルの値 *)
  | Send 'c                      (* c!式：送る値は送信値子が与える *)
  | Recv 'c                      (* c?識別子 *)

(* 値を束縛したイベント。 *)
datatype ('c, 'v) bound_event =
    BTau "('c, 'v) bound_event option"  (* tau：隠蔽した辺では Some に元のイベントを束縛したものをもつ *)
  | BTick                               (* ✓ *)
  | BSig 'c                             (* チャネルパラメータをもたない c *)
  | BVal 'c 'v                          (* c.v *)

(* 有限モードの束縛：送信値 v と入力子から、束縛したイベントのリストを返す。 *)
fun bind :: "'v \<Rightarrow> ('c \<Rightarrow> 'v list) \<Rightarrow> ('c, 'v) event \<Rightarrow> ('c, 'v) bound_event list" where
  "bind v inp (Tau None) = [BTau None]"
| "bind v inp (Tau (Some e)) = map (\<lambda>b. BTau (Some b)) (bind v inp e)"
| "bind v inp Tick = [BTick]"
| "bind v inp (Sig c) = [BSig c]"
| "bind v inp (Lit c x) = [BVal c x]"
| "bind v inp (Send c) = [BVal c v]"
| "bind v inp (Recv c) = map (BVal c) (inp c)"

(* 無限モードの束縛：受信の値はチャネルの型のすべての値である。 *)
fun binds :: "'v \<Rightarrow> ('c, 'v) event \<Rightarrow> ('c, 'v) bound_event \<Rightarrow> bool" where
  "binds v (Tau None) b \<longleftrightarrow> b = BTau None"
| "binds v (Tau (Some e)) b \<longleftrightarrow> (\<exists>b'. b = BTau (Some b') \<and> binds v e b')"
| "binds v Tick b \<longleftrightarrow> b = BTick"
| "binds v (Sig c) b \<longleftrightarrow> b = BSig c"
| "binds v (Lit c x) b \<longleftrightarrow> b = BVal c x"
| "binds v (Send c) b \<longleftrightarrow> b = BVal c v"
| "binds v (Recv c) b \<longleftrightarrow> (\<exists>x. b = BVal c x)"

(* JSON の値。 *)
datatype json = JNull | JBool bool | JNum int | JStr string
  | JArr "json list" | JObj "(string \<times> json) list"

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
   'e は辺の一時的な ID（EdgeEphemeralID）の型で、1回のビルドの中で1本の辺を指す。 *)
locale model_struct =
  fixes states     :: "state_id list"                                    (* 状態列挙子 *)
    and decl       :: "state_id \<Rightarrow> (var_name \<times> type_name) list"            (* 状態宣言子 *)
    and state_id   :: "'s \<Rightarrow> state_id"                                    (* 状態 ID 子 *)
    (* 辺列挙子：遷移元・辺・遷移先の組をすべて並べる。終端の辺の遷移先は None である。 *)
    and edges      :: "(state_id \<times> 'e \<times> state_id option) list"
    (* ラベル子：辺の名前と、値を束縛する前のイベント。 *)
    and label      :: "'e \<Rightarrow> edge_name \<times> ('c, 'v) event"
    and guard_tree :: "'e \<Rightarrow> gtree"                                       (* ガード構造子 *)
    (* 状態の直列化子：状態変数の値を、状態宣言子の順に DEFS の serialize で JSON にしたもの。 *)
    and ser_state  :: "'s \<Rightarrow> json list"
    (* チャネルパラメータの直列化子：チャネルパラメータがあればその JSON の1要素、なければ空。 *)
    and ser_param  :: "('c, 'v) bound_event \<Rightarrow> json list"
  assumes edges_distinct: "distinct (map (\<lambda>(_, e, _). e) edges)"
    and names_distinct:   "distinct (map (\<lambda>(_, e, _). fst (label e)) edges)"
    and end_is_tick:      "(p, e, q) \<in> set edges \<Longrightarrow> (q = None) = (snd (label e) = Tick)"
    and src_declared:     "(p, e, q) \<in> set edges \<Longrightarrow> p \<in> set states"
    and dst_declared:     "(p, e, Some d) \<in> set edges \<Longrightarrow> d \<in> set states"

(* 有限モードの構成要素。 *)
locale model_finite = model_struct +
  fixes init_finite       :: "'s list"                                          (* 初期化子 *)
    (* 送信値子：c!式 の辺と事前状態から、式の値を返す。それ以外の辺の値は束縛に使わない。 *)
    and send_finite       :: "'e \<Rightarrow> 's \<Rightarrow> 'v"
    (* 入力子：チャネルで試す受信の値。事前状態によらない。 *)
    and input_finite      :: "'c \<Rightarrow> 'v list"
    and guard_finite      :: "'e \<Rightarrow> 's \<Rightarrow> ('c, 'v) bound_event \<Rightarrow> bool"         (* ガード評価子 *)
    (* 構造ガード評価子：ガード評価子を、状態とチャネルパラメータの JSON で評価する。 *)
    and guard_json_finite :: "'e \<Rightarrow> json list \<Rightarrow> bool"
    and leaves_finite     :: "'e \<Rightarrow> 's \<Rightarrow> ('c, 'v) bound_event \<Rightarrow> bool list"    (* ガード解析子 *)
    and trans_finite      :: "'e \<Rightarrow> 's \<Rightarrow> ('c, 'v) bound_event \<Rightarrow> 's list"      (* 遷移子 *)
  assumes init_finite_declared: "s \<in> set init_finite \<Longrightarrow> state_id s \<in> set states"
    and leaves_numbered:  "leaf_ids (guard_tree e) = [0..<length (leaves_finite e s b)]"
    and leaves_sound:     "guard_finite e s b = evaluate (guard_tree e) (leaves_finite e s b)"
    and guard_json_finite_sound:
      "b \<in> set (bind (send_finite e s) input_finite (snd (label e))) \<Longrightarrow>
       guard_json_finite e (ser_state s @ ser_param b) = guard_finite e s b"
    and trans_finite_lands:
      "(p, e, Some q) \<in> set edges \<Longrightarrow> state_id s = p \<Longrightarrow> s' \<in> set (trans_finite e s b) \<Longrightarrow> state_id s' = q"

(* 無限モードの構成要素。無限モードの入力子はチャネルの型のすべての値を受け付ける述語なので、ここには現れない。 *)
locale model_infinite = model_struct +
  fixes init_infinite       :: "'s \<Rightarrow> bool"
    and send_infinite       :: "'e \<Rightarrow> 's \<Rightarrow> 'v"
    and guard_infinite      :: "'e \<Rightarrow> 's \<Rightarrow> ('c, 'v) bound_event \<Rightarrow> bool"
    and guard_json_infinite :: "'e \<Rightarrow> json list \<Rightarrow> bool"
    and trans_infinite      :: "'e \<Rightarrow> 's \<Rightarrow> ('c, 'v) bound_event \<Rightarrow> 's \<Rightarrow> bool"
  assumes init_infinite_declared: "init_infinite s \<Longrightarrow> state_id s \<in> set states"
    and guard_json_infinite_sound:
      "binds (send_infinite e s) (snd (label e)) b \<Longrightarrow>
       guard_json_infinite e (ser_state s @ ser_param b) = guard_infinite e s b"
    and trans_infinite_lands:
      "(p, e, Some q) \<in> set edges \<Longrightarrow> state_id s = p \<Longrightarrow> trans_infinite e s b s' \<Longrightarrow> state_id s' = q"

(* 両モードを与えるモデル：有限モードは無限モードの標本である。 *)
locale model =
  model_finite states decl state_id edges label guard_tree ser_state ser_param
    init_finite send_finite input_finite guard_finite guard_json_finite leaves_finite trans_finite +
  model_infinite states decl state_id edges label guard_tree ser_state ser_param
    init_infinite send_infinite guard_infinite guard_json_infinite trans_infinite
  for states decl state_id edges label guard_tree ser_state ser_param
    init_finite send_finite input_finite guard_finite guard_json_finite leaves_finite trans_finite
    init_infinite send_infinite guard_infinite guard_json_infinite trans_infinite +
  assumes init_sound:  "s \<in> set init_finite \<Longrightarrow> init_infinite s"
    and send_sound:    "send_finite e s = send_infinite e s"
    and guard_sound:   "guard_finite e s b = guard_infinite e s b"
    and trans_sound:   "s' \<in> set (trans_finite e s b) \<Longrightarrow> trans_infinite e s b s'"

(* 有限モードの束縛は無限モードの束縛に含まれる。 *)
lemma bind_binds: "b \<in> set (bind v inp e) \<Longrightarrow> binds v e b"
  by (induct v inp e arbitrary: b rule: bind.induct) auto

(* 葉の番号がすべて 0 の構文木は、葉が2つ以上あるとき leaves_numbered を満たさない。 *)
lemma "leaf_ids (And [Leaf 0, Leaf 0]) \<noteq> [0..<2]"
  by (simp add: upt_rec)

end
```

モデルは部品を与えるだけであり、部品の組み立てはドライバーが行う。
モデルは内部表現の `version` を埋め込む。
ドライバーと固定のライブラリは、メジャーバージョンが対応しないモデルを起動時に拒否する。
ドライバーは、ラベル子が返す値を束縛していないイベントから、束縛したイベントを作る。
これを束縛と呼ぶ。
束縛は、有限モードでは理論の `bind`、無限モードでは `binds` が定める。
束縛はイベントの形と送信値子と入力子で決まるので、ユーザーは書かず、ドライバーの固定のライブラリが組み込みで与える。
隠蔽した辺の `tau` は元のイベントをもつので、ドライバーは元のイベントの形で束縛し、ガードと事後条件は受信した値を読める。

イベントのチャネルパラメータに事後の状態変数は書けない。
したがって、束縛は事前状態だけで決まり、ドライバーは遷移子を呼ぶ前に束縛を済ませる。
束縛前のイベントは状態によらず辺だけで決まる。

状態列挙子・状態宣言子・状態 ID 子・辺列挙子・ラベル子は図の構造を与え、ユーザーは図の構造を扱う処理をこれらで書ける。
モードによらず同じ値を返すので、両モードで同じものを使う。
glue は辺ごとのガードを関数として生成し、構造ガード評価子はそれらを呼ぶ。
生成する関数の名前は glue が決め、ユーザーは書かない。
ユーザーは辺を辺列挙子・ラベル子から値として得る。

ドライバーは、ガード評価子が真を返す辺と束縛したイベントについてだけ遷移子を呼ぶ。
✓ の後に状態はないので、ドライバーは ✓ のイベントについて遷移子を呼ばない。

健全性条件は、無限モードを扱える処理系（典型的には定理証明支援系）で実際に証明できる必要がある。
また、健全性条件から、いずれの構成要素も純粋かつ例外フリーであることが要求される。
CSDFコンパイラとユーザーは健全性条件を満たすように構成要素を定義しなければならない。
もし健全でない構成要素があった場合のモデルの振る舞いは未定義である。

事後状態の値の選び方は事後条件の式が定め、[値列挙子](DEFS_ja.md#値列挙子)を使ってもよい。

有限モードで見つけた安全性の違反は無限モードでも違反である。
一方、有限モードで見つけたデッドロックや活性の違反は、サンプリングで間引いた値のために偽陽性でありうる。
これは許容する（見つけた違反の原因を調べればすぐわかるため）。


## 状態空間の削減のための情報

辺のヒントの `reads` と `writes` は、有界モデル検査ドライバーが状態空間を削減する（半順序削減、影響の錐）ために用いる。
`reads` は、ガードと事後条件が読む事前の状態変数である。
`writes` は、事後条件が書く事後の状態変数である。

`reads` と `writes` は、ユーザーが辺のアノテーション `CSDF-HINT-READS`・`CSDF-HINT-WRITES` で宣言する。
ツールはガードや事後条件から `reads` と `writes` を求めず、宣言が正しいかも確かめない。
宣言の誤りはユーザーの責任であり、誤った宣言のもとでの削減の結果は保証しない。
宣言のない辺があるとき、ドライバーはそれを要する削減を行わない。
対称性による削減に用いる対称な型は、DEFS で宣言する。


## 型

状態とイベントの型（状態ごとにどの状態変数をもつか、図にどのイベントがあり、チャネルパラメータがどの型か）は図から生成され、生成コードに含まれる。
チャネルパラメータの型は図の note で宣言する。
状態変数や値の型そのものは図に書かれた型名を参照するだけで、生成しない。
参照先は DEFS のユーザー定義型、言語の組み込み型、または CSDF の[組み込み型](BUILTIN_ja.md)である。
生成された型をどう表現するかは glue が決める。
型の検査は言語処理系に任せる。
図と DEFS の型が合わないとき、モデル単体またはドライバーと組み合わせたビルドが失敗する。


## イベント

1つのイベントのチャネルパラメータは高々1つである（Hoare の CSP に従う）。
送受信の混在（CSPm の `c?x!y`）はサポートしない。
これは次の文法規則で言語ごとに異なるリテラルが入りうるので、なるべく単純な規則でリテラルを切り出して glue の構文解析に任せられるようにするため。

```
Event ::= tau | Event名 | チャネル名.リテラル | チャネル名?識別子 | チャネル名!式
```

`tau` は内部イベントであり、チャネルパラメータをもたない。
内部選択やタイムアウトは `tau` の辺で書く。

チャネルパラメータに複数の値を入れたいときは、ユーザーは[組み込み型](BUILTIN_ja.md) `tuple` で1つの値にまとめる。

チャネルパラメータをもたない `c` はイベントと呼ぶ。
チャネルと呼ぶのは `c.リテラル`・`c!式`・`c?識別子` のときだけである。

リテラルは対象言語のリテラルである。
したがってたとえば `c.1` と `c."1"` は多くの言語で異なる。

`?` は受信なので自由変数だけをとる。
その値域はチャネルの型のすべての値である。
有限モードでは、ドライバーは入力子が返す値だけを受信した値として束縛する。
受信できる値の制限は、その辺のガードに書く。
入力子をチャネルごとに分けるのは、同じ型でもチャネルによって試したい値が違うからである（例：チャネルパラメータが金額のチャネルと数量のチャネル）。
ガードと事後条件は受信した値を読める（`{ s −c.v→ s' | v ∈ inputs(s, c) ∧ G[x:=v] ∧ R[x:=v] }`）。
したがって状態変数の名前を `?` の識別子にした `c?x` は glue が拒否する。
受信値を状態変数 `x` の値に制限したいときは `c!x` と書く。

ツールは識別子を名前（IST の `Ident` の `name`）で扱う。
glue は、その名前を言語の表記（`Ident` の `notation`）で読み書きしてよい（例：Perl や自然言語の glue は状態変数 `x` を `$x` と書く）。

`!` は、DEFS の定数と事前の状態変数だけを読む式をとる（例：`c!x`、`c!(x + 1)`）。
`!` の式は事後の状態変数を読まない。
`!` のチャネルパラメータの値は事前状態だけで決まり、事後状態によらない。
事後状態の値を送りたいときは、次のどちらかで書く。
値を外部選択にしたいときは `c?v` と書き、事後条件に `x' = v` を書く（`{ s −c.v→ s' | v ∈ inputs(s, c) ∧ G ∧ R ∧ s'.x = v }`）。
値を内部選択にしたいときは、τ の辺で `x'` を決め、その後の辺に `c!x` と書く。


## 同値判定

比較が起きる概念の等しさをここで定める。

2つの値は、言語の構造的な等しさ（deep equal）で等しいとき等しい。
2つの状態は、同じ状態 ID をもち、すべての状態変数の値が等しいとき等しい。
2つのイベントは、イベント名が等しく、チャネルならチャネルパラメータも等しいとき等しい。
2つの辺の名前は、スコープの経路が要素ごとに字句として一致し、書かれた形（遷移元・ラベル・遷移先）が字句として一致するとき等しい。
複数のモデルを合成する演算では、すべてのモデルのチャネルの名前とイベントの名前は1つの名前空間にある。
すなわち、異なるモデルの同じ名前は同じチャネル（イベント）を指す。


## 意味論

モデルの意味は CSP 安定失敗意味論によって定める。

有限モードの事後条件は、事前状態と辺のイベントのチャネルパラメータを受け、事後状態のリストを返すその言語の式である。
事後条件が空のリストを返すとき、その辺による遷移はない。
無限モードの事後条件は、事前状態・辺のイベントのチャネルパラメータ・事後状態についての述語である。

無限モードの事後条件が書かない事後の状態変数は、任意の値をとる。
ツールは「変わらない」という条件を補わない。
変わらない変数は、ユーザーが事後条件に都度書く。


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
