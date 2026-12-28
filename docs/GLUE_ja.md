# 言語グルー

言語グルーとは、CSDF の各ツール群に特定の言語処理系の機能を付与する実行可能ファイルである。
CSDF のツールが言語固有の処理をしたいとき、ツール側で処理せずグルーを呼び出して処理させる。
これによって、新たな言語の対応をグルーに逃し CSDF のツールを単純に保てる。


## 名前

言語グルーは `csdfglue-<lang>[-<variant>]` という名前をもつ（variant は後述）実行可能ファイル。

CSDF ツールは variant なしで言語名から言語グルーを PATH 上で探す。
ユーザーは、CSDF ツールの引数 `-glue` と `-glue-tsv`（[`COMMAND_LINE_ja.md`](COMMAND_LINE_ja.md#言語グルーの指定)）で、言語名ごとに、起動する言語グルーのコマンドを上書きできる。
それにより、ユーザーは公式に未サポートの言語のグルーを足したり、言語グルーの variant を指定したり、コマンドライン引数を足したりできる。


## 通信

言語グルーとツールは標準入出力で JSON Lines により通信する。
ツールは1行に1つのリクエストを送信し、言語グルーは1リクエストにつき1行に1つのレスポンスを返す。
ツールは、まだ1つもリクエストを送っていないときか、前のリクエストのレスポンスを受信したあとにだけ、リクエストを送信する。

言語グルーのプロセスの起動タイミングおよび生存期間は実装依存とする。


## DEFS の指定

グルーメソッドのうち [DEFS](DEFS_ja.md) を読むのは、parse と lint だけである。
parse が DEFS を読むのは、利用者が DEFS で構文を宣言できる言語があるからである（例：Lean の `notation`）。
DEFS を読む言語グルーは、DEFS のパスを、起動の引数 `-defs` で受け取る（例：`csdfglue-lean -defs Defs.lean`）。
利用者は、CSDF ツールの引数 `-glue` と `-glue-tsv` のコマンドに、`-defs` を書く。
CSDF ツールは、言語グルーを CSDF ツールの cwd で起動するので、相対パスは、CSDF ツールの cwd から計算される。
`-defs` のファイルを読めないとき、parse と lint はエラーを返す。
DEFS のパスをリクエストに書かないのは、CSDF ツールが、言語ごとに違う DEFS を受け取る引数をもたずに済むようにするためである。


## Variant

`csdfglue-*-noprover` は定理証明支援系の起動をしない代わりに、高速に emit および render をサポートする言語グルーである。
定理証明支援系はユーザー定義演算子を宣言できることが多いため、parse や lint のための構文解析にユーザーによる追加の手続きが必要になることが多い（例：Lean の lake build による .olean 生成）。
追加の手続きにより正確な parse および lint ができるようになるが、その過程で任意コードの実行が可能で不安全になりえ、かつ遅いという欠点がある。

任意の定理証明支援系 `X` について、`csdfglue-X` と `csdfglue-X-noprover` がそれぞれあるなら、それぞれの emit および render の結果は byte-to-byte で一致する必要がある。


## 辞書のキーの型

言語グルーは、組み込み型 `dict 'k 'v` の `'k` と、Promotion の辞書のキー（promote の `id_type`）に許す型を定め、言語グルーの文書に書く。
この型を、言語グルーのキーの型という。
言語グルーは、キーの型を、その言語のハッシュ表か順序付きの写像（例：二分探索木）がキーとして保持できる型から選ぶ。
これは、辞書の値をキーで引く操作が、辞書の大きさに比例する時間をとらないようにするためである。
キーの型でない型を辞書のキーにもつ内部表現を emit したとき、emit はエラーを返さず、生成したモデルのビルドが失敗する（[emit](#emit) のモデルの条件4）。
emit がキーの型を検査しないのは、言語の型の名前が言語の型のどれを指すかを、言語処理系でなければ決められないからである。


## 値の等しさ

言語グルーは、モデルの値の等しさを、その言語の比較演算子か比較関数を1つ選んで定め、言語グルーの文書に書く（例：Python では `==`、Go では `reflect.DeepEqual`）。
値の等しさは、状態変数とフィールドの型の値について、次の条件をすべて満たす。

1. 値の等しさは、同値関係である。
2. 2つの `tuple 'a 'b` の値は、1つ目の値どうしと2つ目の値どうしがそれぞれ等しいとき、またそのときに限り等しい。
3. 2つの `dict 'k 'v` の値は、キーの集合が等しく、等しいキーに対応する値どうしが等しいとき、またそのときに限り等しい。
   キーを追加した順は、辞書の等しさに影響しない。

条件1により、自分自身と等しくない値（例：浮動小数点数の NaN）は、状態変数とフィールドの値にできない。
条件2と条件3により、2つの値が同じメモリアドレスにあるか否かの比較は、値の等しさにできない。

ドライバーは、値の等しさを使って状態とイベントを比べる。
書き手は、ガードと事後条件に、その言語の比較演算子や比較関数をそのまま書く。
図の合成が式に加える組み込み関数 [`eq`](BUILTIN_ja.md#組み込み関数) の適用を、render は、値の等しさを使う式として書く（例：Python では `a == b`）。


## 識別子の綴り

言語グルーは、IST の識別子（[`INNER_SYNTAX_TREE_ja.md`](INNER_SYNTAX_TREE_ja.md) の `Ident`）を表現に書く文字列を、識別子の種類と `name` から決める関数として定め、言語グルーの文書に書く。
この文字列を、識別子の綴りという（例：Isabelle の glue の綴りは、名前が `n` の受信変数と事前の状態変数では `n` であり、事後の状態変数では `n'` である）。
綴りは識別子の種類と `name` だけから決まるので、parse が読んだ識別子と、ツールが名前を変えたか生成した識別子は、同じ規則で書かれる。
parse は綴りのとおりに書かれた識別子だけを `Ident` に読み、render はどの `Ident` も綴りで書く。
したがって、parse した文字列を render すると、元の文字列になる。


## 式の意味

emit をもつ言語グルーは、render が書く式に、IST の意味を与える。
すなわち、emit が無限モードのモデルに書く式の意味関数（[`MODEL_ja.md`](MODEL_ja.md#内部表現のモデル) の理論の `denotes_` で始まる引数）に対して、次の理論の `glue_meaning` を満たす IST の意味関数がある。
図の合成は、IST の識別子を別の識別子か式に置き換え、組み込み関数の適用を加える。
この条件により、合成した図の式の意味は、元の図の式の意味から定まる。
有限モードの式の意味と無限モードの式の意味との関係は、[`MODEL_ja.md`](MODEL_ja.md#内部表現のモデル) が定める。
自然言語の式は意味が1つに定まらないので、この条件は自然言語のグルーに課さない。

`glue_meaning` は、emit が render する式の範囲を `legible` で定め、その範囲の式だけに条件を課す。
`legible` は、式が次の4つをすべて満たすことを表す。

- 式の `opaque` は、[parse](#parse) が返す `opaque` か、その `Ident` の部品を別の IST に置き換えたものである。
  `parsed` は、値が変数の名前によらない式（[ドライバーの事前条件](DRIVER_ja.md#ドライバーの事前条件)の条件4）について parse が返す、`opaque` の部品の並びの集合であり、`shapes` は、式の `opaque` の部品の並びの集合である。
- 式が現れる場所の受信変数と状態変数の名前は、図の文法規則の `name`（[`SYNTAX_ja.md`](SYNTAX_ja.md#文法規則)）から導出できる（`is_name`）。
- 式は、その場所の[文字列が指しうる名前](INTERNAL_REPRESENTATION_ja.md#文字列が指しうる名前)の変数だけを指す（`scoped`）。
- 式に[名前の捕獲](INTERNAL_REPRESENTATION_ja.md#名前の捕獲)がない（`capture_free`）。

元の図の式がこの範囲にあるとき、図の合成は、合成した図の式もこの範囲にあることを保証する。

```isabelle
theory Glue_Spec imports IR_Ops_Spec Model_Of_IR_Spec begin

(* IST の意味関数 denotes と、その条件。
   denotes は、受信変数の値 m、事前の状態変数の値 r、事後の状態変数の値 r' を受けて、式の値を返す。
   ガードと事後条件は、is_true が真とする値をもつとき、またそのときに限り成り立つ。
   denotes_type は型の値の集合を与える。
   pair a b は a と b の組、state_value i は状態 ID i の値、field u n はレコード u のメンバー n の値、
   lookup d k は辞書 d がキー k にもつ値である（d が k をもたないとき None）。
   型 'v の = は、言語グルーが定める値の等しさを表す。すなわち、'v の1つの要素は、互いに等しい値の集合（同値類）を表す。 *)
locale ist_denotation =
  fixes denotes      :: "ist ⇒ 'v env ⇒ 'v env ⇒ 'v env ⇒ 'v"
    and is_true      :: "'v ⇒ bool"
    and denotes_type :: "ty ⇒ 'v set"
    and pair         :: "'v ⇒ 'v ⇒ 'v"
    and state_value  :: "state_id ⇒ 'v"
    and field        :: "'v ⇒ string ⇒ 'v"
    and lookup       :: "'v ⇒ 'v ⇒ 'v option"
  (* 識別子の値は、m・r・r' がその名前に与える値である。 *)
  assumes recv_var: "denotes (RecvVar n) m r r' = the (m n)"
    and pre_var:  "denotes (PreVar n) m r r' = the (r n)"
    and post_var: "denotes (PostVar n) m r r' = the (r' n)"
    (* 式の識別子を置き換えた式の値は、識別子の値を、置き換える式の値にしたときの、もとの式の値である。
       式に現れない識別子の値は、式の値に影響しない。 *)
    and replace:  "(⋀n c. (NRecv, n, c) ∈ set (names e) ⟹ denotes (f (RecvVar n)) m r r' = the (s n)) ⟹
                   (⋀n c. (NPre, n, c) ∈ set (names e) ⟹ denotes (f (PreVar n)) m r r' = the (q n)) ⟹
                   (⋀n c. (NPost, n, c) ∈ set (names e) ⟹ denotes (f (PostVar n)) m r r' = the (q' n)) ⟹
                   denotes (map_ident f e) m r r' = denotes e s q q'"
    (* 組み込み型と組み込み関数の意味は、BUILTIN_ja.md が定めるものである。 *)
    and tuple_type: "denotes_type (TyTuple t1 t2) = {pair u v |u v. u ∈ denotes_type t1 ∧ v ∈ denotes_type t2}"
    and dict_type:  "lookup ` denotes_type (TyDict t1 t2) = {D. finite (dom D) ∧ dom D ⊆ denotes_type t1 ∧ ran D ⊆ denotes_type t2}"
    and state_value: "inj state_value"
    and member:     "denotes (Member e n) m r r' = field (denotes e m r r') n"
    and subscript:  "lookup (denotes d m r r') (denotes k m r r') = Some v ⟹ denotes (Subscript d k) m r r' = v"
    and fst:        "denotes e m r r' = pair u v ⟹ denotes (Fst e) m r r' = u"
    and snd:        "denotes e m r r' = pair u v ⟹ denotes (Snd e) m r r' = v"
    and tuple:      "denotes (Tuple a b) m r r' = pair (denotes a m r r') (denotes b m r r')"
    and conj:       "is_true (denotes (Conj gs) m r r') ⟷ (∀g ∈ set gs. is_true (denotes g m r r'))"
    and equal:      "is_true (denotes (Equal a b) m r r') ⟷ denotes a m r r' = denotes b m r r'"
    and implies:    "is_true (denotes (Implies a b) m r r') ⟷ (is_true (denotes a m r r') ⟶ is_true (denotes b m r r'))"
    and at_local:   "is_true (denotes (AtLocal d k i) m r r') ⟷ (∃v. lookup (denotes d m r r') (denotes k m r r') = Some (pair (state_value i) v))"
    and absent:     "is_true (denotes (Absent d k) m r r') ⟷ lookup (denotes d m r r') (denotes k m r r') = None"
    and conjoin:    "is_true (denotes (Conjoin ps) m r r') ⟷ (∀p ∈ set ps. is_true (denotes p m r r'))"
    and renamevars: "is_true (denotes (RenameVars p vs) m r r') ⟷ is_true (denotes p m r r')"
    and keepvars:   "is_true (denotes (KeepVars x a b) m r r') ⟷ denotes a m r r' = denotes b m r r'"
    and putvars:    "is_true (denotes (PutVars x a b k i p) m r r') ⟷
                       (∃u. lookup (denotes a m r r') (denotes k m r r') = Some (pair (state_value i) u)) ∧
                       (∀j. j ≠ denotes k m r r' ⟶ lookup (denotes a m r r') j = lookup (denotes b m r r') j) ∧ is_true (denotes p m r r')"
    and removevars: "is_true (denotes (RemoveVars x a b k) m r r') ⟷ lookup (denotes a m r r') (denotes k m r r') = None ∧
                       (∀j. j ≠ denotes k m r r' ⟶ lookup (denotes a m r r') j = lookup (denotes b m r r') j)"

(* 受信変数 xs と状態変数 vs を読める場所の式 e に、名前の捕獲がないとき真。
   どの名前も束縛変数に捕獲されず、どの変数も定数と組み込み関数を捕獲せず、どの受信変数も事前の状態変数を捕獲しない。 *)
definition capture_free :: "string list ⇒ var_name list ⇒ ist ⇒ bool" where
  "capture_free xs vs e ⟷ set (xs @ vs) ∩ set builtin_names = {} ∧
     (∀(k, n, c) ∈ set (names e). ¬ c ∧ (k = NConst ⟶ n ∉ set (xs @ vs)) ∧ (k = NPre ⟶ n ∉ set xs))"

(* 式 e が指す受信変数・事前の状態変数・事後の状態変数は、それぞれ xs・vs・ws のどれかである
   （INTERNAL_REPRESENTATION_ja.md の、文字列が指しうる名前）。 *)
definition scoped :: "string list ⇒ var_name list ⇒ var_name list ⇒ ist ⇒ bool" where
  "scoped xs vs ws e ⟷ (∀n c. ((NRecv, n, c) ∈ set (names e) ⟶ n ∈ set xs) ∧ ((NPre, n, c) ∈ set (names e) ⟶ n ∈ set vs) ∧
                               ((NPost, n, c) ∈ set (names e) ⟶ n ∈ set ws))"

(* 文字列 n が図の名前（SYNTAX_ja.md の文法規則 name）であるとき真。 *)
definition name_char :: "char ⇒ bool" where
  "name_char c ⟷ (let k = of_char c :: nat in 48 ≤ k ∧ k ≤ 57 ∨ 65 ≤ k ∧ k ≤ 90 ∨ 97 ≤ k ∧ k ≤ 122 ∨ k = 95)"

definition is_name :: "string ⇒ bool" where
  "is_name n ⟷ n ≠ [] ∧ 57 < (of_char (hd n) :: nat) ∧ (∀c ∈ set n. name_char c)"

(* 式 e の Opaque ごとの部品の並びの集合。識別子などの式の部品の位置は、空の連言で埋めて区別しない。
   図の合成は、Opaque の式の部品だけを置き換えるので、合成した図の式の並びは、元の図の式の並びのどれかである。 *)
fun hole :: "part ⇒ part" where
  "hole (Sub e) = Sub (Conj [])"
| "hole p = p"

fun shapes :: "ist ⇒ part list set" and part_shapes :: "part ⇒ part list set" where
  "shapes (Opaque ps) = insert (map hole ps) (⋃p ∈ set ps. part_shapes p)"
| "shapes (Conj gs) = (⋃g ∈ set gs. shapes g)"
| "shapes (RecvVar n) = {}"
| "shapes (PreVar n) = {}"
| "shapes (PostVar n) = {}"
| "shapes (Member e n) = shapes e"
| "shapes (Subscript a b) = shapes a ∪ shapes b"
| "shapes (Fst e) = shapes e"
| "shapes (Snd e) = shapes e"
| "shapes (Tuple a b) = shapes a ∪ shapes b"
| "shapes (AtLocal a b i) = shapes a ∪ shapes b"
| "shapes (Equal a b) = shapes a ∪ shapes b"
| "shapes (Implies a b) = shapes a ∪ shapes b"
| "shapes (Absent a b) = shapes a ∪ shapes b"
| "shapes (Conjoin ps) = (⋃p ∈ set ps. shapes p)"
| "shapes (RenameVars p vs) = shapes p"
| "shapes (KeepVars x a b) = shapes a ∪ shapes b"
| "shapes (PutVars x a b k i p) = shapes a ∪ shapes b ∪ shapes k ∪ shapes p"
| "shapes (RemoveVars x a b k) = shapes a ∪ shapes b ∪ shapes k"
| "part_shapes (Sub e) = shapes e"
| "part_shapes (Text s) = {}"
| "part_shapes (ConstText s n) = {}"
| "part_shapes (BoundText s n) = {}"

(* 式 e は、受信変数 xs・事前の状態変数 vs・事後の状態変数 ws を読める場所にあり、emit が render する式である。
   parsed は、値が変数の名前によらない式について parse が返す、IST の Opaque の部品の並びの集合である。
   e は parsed の並びだけからなり、どの変数の名前も図の名前であり、e は読める変数だけを読み、e に名前の捕獲がない。 *)
definition legible :: "part list set ⇒ string list ⇒ var_name list ⇒ var_name list ⇒ ist ⇒ bool" where
  "legible parsed xs vs ws e ⟷ shapes e ⊆ parsed ∧ (∀n ∈ set (xs @ vs @ ws). is_name n) ∧ scoped xs vs ws e ∧ capture_free xs (vs @ ws) e"

(* 言語グルーの条件：emit がモデルに書く式の意味関数（text_ で始まる引数）は、emit が render した式に、IST の意味を与える。
   'exp は言語の式の型である。値の式とガードは、事後の状態変数を読まない。 *)
locale glue_meaning = ist_denotation denotes is_true denotes_type pair state_value field lookup
  for denotes :: "ist ⇒ 'v env ⇒ 'v env ⇒ 'v env ⇒ 'v" and is_true denotes_type pair state_value field lookup +
  fixes render     :: "ist ⇒ 'exp"
    and text_value :: "'exp ⇒ 'v env ⇒ 'v env ⇒ 'v"
    and text_guard :: "'exp ⇒ 'v env ⇒ 'v env ⇒ bool"
    and text_post  :: "'exp ⇒ 'v env ⇒ 'v env ⇒ 'v env ⇒ bool"
    and parsed     :: "part list set"
  assumes render_value: "legible parsed xs vs [] e ⟹ dom m = set xs ⟹ dom r = set vs ⟹ text_value (render e) m r = denotes e m r Map.empty"
    and render_guard: "legible parsed xs vs [] g ⟹ dom m = set xs ⟹ dom r = set vs ⟹ text_guard (render g) m r = is_true (denotes g m r Map.empty)"
    and render_post:  "legible parsed xs vs ws p ⟹ dom m = set xs ⟹ dom r = set vs ⟹ dom r' = set ws ⟹
                       text_post (render p) m r r' = is_true (denotes p m r r')"

end
```


## グルーメソッド

言語グルーの機能はグルーメソッドによって提供される。
グルーメソッドは次の通りである：

| メソッド | 説明                                 |
|:--------:|:------------------------------------:|
| hello    | グルーのメタデータを返す             |
| emit     | その言語の形式でモデルを出力する。   |
| parse    | その言語を IST で構文解析する。      |
| render   | IST をその言語で文字列化する。       |
| lint     | 図とユーザー拡張ファイルを検査する。 |
| hints    | 辺のヒントを計算する。               |

グルーメソッドは、起動の引数とファイルシステムを環境として、外形的に純粋でなければならない。
内部は純粋である必要はない。
たとえばレスポンスをキャッシュすることは構わない。

それぞれの言語グルーごとのメソッドの対応を次に示す：

| 言語グルー                   | hello | emit                                      | parse | render | lint | hints |
|:----------------------------:|:-----:|:-----------------------------------------:|:-----:|:------:|:----:|:-----:|
| `csdfglue-en`                | v     | （将来的には LLM API を使って対応したい） | v     | v      |      |       |
| `csdfglue-ja`                | v     | （将来的には LLM API を使って対応したい） | v     | v      |      |       |
| `csdfglue-python`            | v     | v                                         | v     | v      | v    | v     |
| `csdfglue-go`                | v     | v                                         | v     | v      | v    | v     |
| `csdfglue-isabelle`          | v     | v                                         | v     | v      | v    |       |
| `csdfglue-lean`              | v     | v                                         | v     | v      | v    |       |
| `csdfglue-isabelle-noprover` | v     | v                                         |       | v      |      |       |
| `csdfglue-lean-noprover`     | v     | v                                         |       | v      |      |       |

有限モードのモデルを emit する言語グルーは、hints をサポートする。
ヒントを使うドライバーが、有限モードのモデルを読み込むからである。

もし言語グルーがグルーメソッドを実行するための処理の過程で、ユーザー定義の任意のコードを実行可能な場合、ユーザーの安全の確保のために言語グルーは明示的に `CSDF_UNSAFE_ALLOW_EVAL=1` を環境変数に指定しない限り実行を拒否する（未指定時を含む `1` 以外の値のときは無効とみなす）。
言語グルーの設定に、特定の言語グルーにだけ効く環境変数は使わない。
そのような環境変数は、別の言語グルーを指定したときにも効いたと利用者に錯覚させるからである。
`CSDF_UNSAFE_ALLOW_EVAL` はどの言語グルーにも同じ意味で効くので、この錯覚を生まない。
実行を拒否した場合に、安全なフォールバックをおこなうか、全体としてエラーとするかは言語グルーの実装依存とする。
コマンドライン引数ではなく環境変数にした理由は、ツールの起動都度の指定が面倒だからである。


### メソッドの記述形式

メソッドは[事前条件と事後条件（DbC）](GLOSSARY_ja.md#事前条件と事後条件dbc)で仕様を記述する。
どのグルーメソッドも事前条件は真である。
したがって、グルーメソッドはどの入力についても停止し、事後条件（DbC）を満たさなければならない。
エラーを返すことも事後条件（DbC）の一部であり、エラーを返す入力でもグルーメソッドは停止する。
そこで事後条件（DbC）だけを「出力」に記述する。


### 共通の定義

#### メソッド名

```typescript
type Method = "HELLO" | "EMIT" | "PARSE" | "RENDER" | "LINT" | "HINTS";
```


#### エラーレスポンス

言語グルーはエラーを返すときがある。
どのグルーメソッドも、リクエストの `protocol` に言語グルーが対応しないとき、エラーを返す。
エラーレスポンスは次のように表現する：

```typescript
type ErrorResponse = {
  "protocol": 4;
  "error": string;
};
```

エラーメッセージはどんなときも比較してはならない（テストであっても）。
これはエラーメッセージの自由度を保つためである。

CSDF ツールは言語グルーからエラーメッセージを受け取った場合、握りつぶさず必ずユーザーに表示する。


### hello

hello は各グルーのメタデータを返す。


#### 入力

```typescript
type HelloRequest = {
  "method": "HELLO";
  "protocol": 4;
};
```

#### 出力

もし protocol が glue のサポートしているバージョンであれば、

```typescript
type HelloResponse = {
  "protocol": 4;
  "glue_name": string; // グルーの名前。バイナリ名が "csdfglue-X" であれば "X"。
  "glue_version": string; // グルーのバージョン。
  "supported_methods": Method[]; // サポートしているグルーメソッドの配列。順序は任意。
  "supported_lang": string; // サポートしている言語名。
};
```

それ以外はエラーレスポンスを返す。


### emit

emit は、1つ以上の内部表現と、それぞれの出力する表現の番号を受け取り、各言語で解釈可能なモデルとメタデータ（内部表現の正規形と使った表現の番号）を内部表現ごとにコード生成し、それらのモデルが共有する可視イベントの型を1つコード生成する。

emit は DEFS を読まない。
emit が生成したファイルは、言語グルーが言語グルーの文書に定めた名前のモジュールとして、DEFS を参照する（例：Python の `defs`）。
利用者は、その名前で参照できる場所に DEFS を置いて、モデルをビルドする。
DEFS に書く定義をもたない利用者は、空の DEFS を置く。
したがって、DEFS を変えた利用者は、emit をやり直さずにビルドし直せばよい。

言語グルーは emit したモデルのビルド方法（これには Lean の elaborate を含む）を知ってはならない。
emit したモデルのビルドおよびドライバーのリンクはユーザーの責務である。
これによって言語グルーと言語処理系を疎に保ちつつ、ユーザーは好きな言語処理系やビルドオプションでビルドが可能になる。


#### 入力

```typescript
type EmitRequest = {
  "method": "EMIT";
  "protocol": 4;
  "out_dir": string; // ファイルを書き出すディレクトリへのパス。相対パスの場合は CSDF ツールの cwd から計算される。
  "models": EmitModel[]; // コンパイルしたいモデル。1つ以上。
};

type EmitModel = {
  "ir": IR; // モデルの内部表現。
  "lang_index": number; // 出力する表現の番号。IR の langs の添字（0 始まり）。
};
```

モデルの名前は、次のように決まる。

1. `ir` が `name` をもつとき、モデルの名前は `name` である。
2. `ir` が `name` をもたず、`models` の要素が1つのとき、モデルの名前は `Model` である。
3. `ir` が `name` をもたず、`models` の要素が2つ以上のとき、モデルの名前は、`Model` の後に、`models` の中の位置（1 始まり）の十進数を続けた文字列である（例：2番目の要素では `Model2`）。


#### 出力

emit は、次のエラーの条件のいずれかに当たるときに限り、エラーを返す。

1. リクエストの `protocol` に言語グルーが対応しない。
2. `models` が空である。
3. 出力の書き出しが失敗する（入出力のエラー）。
4. `models` のどれかの要素が、次のどれかに当たる。
    1. `lang_index` が `ir` の `langs` の添字の範囲外である。
    2. `ir` の `langs` の `lang_index` 番目の言語を、言語グルーが扱わない。
    3. `ir` の `version` のメジャーバージョンに、言語グルーが対応しない。
    4. `ir` が、その `version` の内部表現の型か[不変条件](INTERNAL_REPRESENTATION_ja.md#不変条件)を満たさない。
    5. `ir` の `promotes` か `syncs` が空でない。
5. `models` の2つの要素のモデルの名前が、または1つの要素のモデルの名前と、言語グルーが可視イベントの型か DEFS のモジュールに付ける名前が、英字の大文字と小文字を区別しないとき等しい。
6. 同じ名前のチャネルが `models` の2つの要素にあり、その2つのフィールドの型の、`lang_index` 番目の表現が異なる。
7. `models` のどれかの要素のチャネルの名前が、`models` のどれかの要素（同じ要素を含む）の、フィールドをもたないイベントの名前に等しい。フィールドをもたないイベントの名前とは、辺のイベントパターンとその `original` のうち `type` が `EVENT` のものの `name` である。

エラーの条件4の5は、emit が合成し終わった内部表現からモデルを生成し、言語グルーが合成の処理をもたないからである（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#合成)）。
エラーの条件5が大文字と小文字を区別しないのは、大文字と小文字だけが異なるファイル名を同じファイルとして扱うファイルシステムがあるからである。
エラーの条件6と条件7は、`models` のモデルが1つの可視イベントの型を共有し、可視イベントの型の1つの名前が、フィールドをもたない1つのイベントか1つのチャネルを指すからである。

エラーを返さないとき、emit は、`out_dir` とその親のディレクトリのうちないものを作り、ファイルを `out_dir` のディレクトリの下に書き出し、次のレスポンスを返す。

```typescript
type EmitResponse = {
  "protocol": 4;
  "files": string[]; // 書き出したファイルの out_dir からの相対パス。順序は辞書順でソートする。
};
```

書き出したファイルは、可視イベントの型を1つと、`models` の要素ごとのモデルをもつ。
可視イベントの型の値は、`models` のどれかの要素の、フィールドをもたないイベントの名前（エラーの条件7）ごとのイベントと、`channels` のチャネルごとの、`field_type` の `lang_index` 番目の表現の型の値をフィールドの値とするイベントである。
`models` の各要素のモデルの構成要素（[`MODEL_ja.md`](MODEL_ja.md)）とメタデータは、その要素の `ir` とその `lang_index` 番目の表現について、次のモデルの条件を満たす。

1. 有限モードを与えるモデルは [`MODEL_ja.md`](MODEL_ja.md#内部表現のモデル) の理論の `model_finite_steps_of_ir` と `model_finite_vars_of_ir` を、無限モードを与えるモデルは `model_infinite_steps_of_ir` と `model_vars_of_ir` を満たす。
   理論の引数 `M` は、`ir` の `Repr` を `lang_index` 番目の文字列に置き換えたものである。
2. `models` のどれかの要素が受信するチャネルの入力子が DEFS にないとき、その要素の有限モードのモデルのビルドが失敗する。
3. モデルは、内部表現の `version`、`ir` の[正規形](INTERNAL_REPRESENTATION_ja.md#等しさと正規形)、および `lang_index` を埋め込んでもつ。
4. `ir` の状態変数かフィールドの型に現れる `DICT` の `key` の型が、`lang_index` 番目の表現の型として、言語グルーの[キーの型](#辞書のキーの型)でないとき、モデルのビルドが失敗する。
5. 置換子は、[`DEFS_ja.md`](DEFS_ja.md#対称判定子) の対称変換の集合の要素からなるリストを返す。
6. 書き出したファイルは、可視イベントとその `VisibleEvent`（[`DRIVER_JSON_ja.md`](DRIVER_JSON_ja.md)）の JSON を互いに写す関数と、モデルの状態と、状態 ID と状態変数の名前ごとの値の JSON の組を互いに写す関数をもつ。
   これらの関数は、フィールドの値と状態変数の値を、それぞれに宣言した型の serialize と deserialize（[`DEFS_ja.md`](DEFS_ja.md#serialize-と-deserialize)）で写す。
7. ガード・事後条件・送る式の中の受信変数と状態変数の名前は、DEFS に同じ名前の定義があるときも、その変数を指す（例：DEFS が定数 `i_1` を定義するとき、Isabelle の `definition` の左辺の `i_1` と `case` のパターンの `i_1` は定数を指し、`λi_1. …` の `i_1` は変数を指す）。

モデルの名前・状態 ID・イベントの名前・チャネルの名前が、言語の識別子として使えないか、DEFS か言語が定義する名前に等しいとき、書き出したファイルのビルドは失敗してよい。
すなわち、ビルドが成功したとき、モデルはモデルの条件を満たす。
利用者は、ビルドが失敗したとき、図の名前を変えるか、DEFS の名前をモジュールの名前で修飾して書く（例：Isabelle の `Defs.Gold`）。
モデルの状態 ID が、可視イベントの型のイベントかチャネルの名前か、ほかのモデルの状態 ID に等しいことは、ビルドの失敗の理由にならない。

書き出すファイル・型・関数の名前は、言語グルーがモデルの名前から決め、言語グルーの文書に書く。

エラーを返さないとき、emit は、`files` のパスにすでにあるファイルを、書き出したファイルで置き換え、`out_dir` の下の、`files` のパスでないファイルを変えない。


### parse

parse は各言語の表現から IST へ変換する。
parse は、表現に書かれた[識別子の綴り](#識別子の綴り)を、その種類と名前の `Ident` に読む（例：Isabelle の `n'` は、`name` が `n` の `POST_STATE_VAR` になる）。
parse は、構文解析する文字列ごとに、その文字列が指しうる受信変数・事前の状態変数・事後の状態変数の名前を受け取る。
文字列だけからは、識別子がそれらのどれを指すか、またはどれも指さないかが決まらないからである。

#### 入力

```typescript
type ParseRequest = {
  "method": "PARSE";
  "protocol": 4;
  "texts": ParseText[];
};

type ParseText = {
  "text": string; // 構文解析する文字列（ガード・事後条件・イベントパターンのフィールドの `.`・`?`・`!` の後ろの文字列など）。内部表現に書かれたまま。
  "recv_vars": string[]; // text が指しうる受信変数の名前
  "pre_state_vars": StateVarName[]; // text が指しうる事前の状態変数の名前
  "post_state_vars": StateVarName[]; // text が指しうる事後の状態変数の名前
};
```


#### 出力

parse が受け付ける文字列は各言語の構文解析器によって決まるので、この文書はそれを述語 `valid lang s`（表現 `lang` で文字列 `s` が構文として正しいとき真）として扱い、中身を定めない。
parse は、`texts` の各要素の `text` の文字列 `s` について、`valid lang s` が真のとき `{"ok": true; "ist": ...}` を返し、偽のとき `{"ok": false; ...}` を返す。

`{"ok": true; "ist": ...}` の `ist` の `Ident` は、`text` の中で、要素の `recv_vars`・`pre_state_vars`・`post_state_vars` の名前を指す出現のちょうど全体である。
`recv_vars` の名前を指す出現は `RECV_VAR` の、`pre_state_vars` の名前を指す出現は `PRE_STATE_VAR` の、`post_state_vars` の名前を指す出現は `POST_STATE_VAR` の `Ident` になる（例：`pre_state_vars` と `post_state_vars` が `n` をもつとき、Isabelle の `n' = n + 1` では、`n'` が事後の状態変数 `n` を指し、`n` が事前の状態変数 `n` を指す）。
同じ名前が `recv_vars` と `pre_state_vars` の両方にあるとき、その名前を指す出現は `RECV_VAR` になる。
出現が名前を指すか否かは各言語の構文で決まるので、この文書はそれを `valid lang s` と同じく述語として扱い、中身を定めない（例：文字列リテラルの中の名前はどの名前も指さない）。
名前を指さない出現は、`Ident` にならない。
名前を指さない出現のうち、いずれかの変数の[綴り](#識別子の綴り)と同じ文字列であるものは、定数を指すとき `OPAQUE_CONST` の、束縛変数の束縛か参照であるとき `OPAQUE_BOUND` の部品になり、その `name` は、その文字列を綴りとする変数の名前である（例：`recv_vars` が `x` をもつとき、Python の `any(k > x for k in range(LIMIT))` では、`k` の2つの出現が `OPAQUE_BOUND` に、`any`・`range`・`LIMIT` が `OPAQUE_CONST` になる）。
ここでいう変数は、リクエストが指定する変数に限らず、図の文法規則の `name`（[`SYNTAX_ja.md`](SYNTAX_ja.md#文法規則)）から導出できる任意の名前の変数である（例：`LIMIT` という名前の変数が図になくても、定数 `LIMIT` は `OPAQUE_CONST` になる）。
変数の綴りと同じ文字列であっても、定数も束縛変数も指さない出現（例：メンバーの名前、文字列リテラルの中の名前、予約語）は、`OPAQUE_TEXT` の部品の文字列の一部になる。
構文だけでは定数を指すか否かが決まらない出現は、`OPAQUE_CONST` の部品にする（例：Go の `T{n: 3}` の `n` は、`T` が構造体の型ならフィールドの名前であり、マップの型なら定数である）。
残りの文字列は、`OPAQUE_TEXT` の部品になる。
空の文字列は、どの言語でも構文として正しい。
parse は、空の文字列を、[文字列が指しうる名前](INTERNAL_REPRESENTATION_ja.md#文字列が指しうる名前)の節が定める IST にする。

成功したら、

```typescript
type ParseResult = {"ok": true; "ist": IST}
                 | {"ok": false; "message": string};

type ParseResponse = {
  "protocol": 4;
  "results": ParseResult[]; // texts と同じ順に並べる
};
```

エラーレスポンスのメッセージと同様に、構文エラーのエラーメッセージも比較してはならない。

それ以外はエラーレスポンスを返す。


### render

render は IST から各言語の表現へ変換する。
render は、`Ident` を、その種類と `name` の[識別子の綴り](#識別子の綴り)で書く（例：Isabelle の glue は、事後の状態変数 `n_1` を `n_1'` と書く）。

#### 入力

```typescript
type RenderRequest = {
  "method": "RENDER";
  "protocol": 4;
  "ists": IST[];
};
```


#### 出力

render は、リクエストの `protocol` に言語グルーが対応しないときに限り、エラーを返す。

成功したら、

```typescript
type Part = {"type": "PART_TEXT"; "text": string}
          | {"type": "PART_CHAN_PARAM"; "text": string}
          | {"type": "PART_PRE_VAR"; "text": string}
          | {"type": "PART_POST_VAR"; "text": string};

type RenderResult = {"parts": Part[]};

type RenderResponse = {
  "protocol": 4;
  "results": RenderResult[]; // ists と同じ順に並べる
};
```

それ以外はエラーレスポンスを返す。


### lint

lint は各言語の表現を簡易的に静的検査する。
lint がどこまで検査するか（構文解析をするか否か）は各言語グルーの自由である。

#### 入力

```typescript
type LintRequest = {
  "method": "LINT";
  "protocol": 4;
  "ir": IR; // 検査したいモデルの内部表現。
  "lang_index": number; // 検査する表現の番号。IR の langs の添字（0 始まり）。
};
```


#### 出力

lint が報告する内容は言語処理系によって違うので、この文書は定めない。

```typescript
type Severity = "ERROR" // 確実に誤りである。
              | "WARN" // 書き手の意図とおそらく違う。
              | "HINT" // 疑わしいが、意図どおりでありうる。
              | "STYLE_PROBLEM"; // 意味ではなく書き方だけの問題。

type LintResponse = {
  "protocol": 4;
  "diagnostics": Diagnostic[]; // 見つけた問題。なければ空。順序は任意。
};

// scope は、対象を囲む promote の状態の ID を外側から順に並べたもの。最も外側の図では空
type Location = LocationTarget
              | {"type": "LOC_ANNOTATION"; "target": LocationTarget; "name": string} // target に付く ' CSDF-* 行。name は CSDF- に続く名前
              | {"type": "LOC_GLOBAL_ANNOTATION"; "name": string}; // 特定の対象に付かない ' CSDF-* 行（例：CSDF-LANG）。name は CSDF- に続く名前

type LocationTarget = {"type": "LOC_EDGE"; "scope": StateID[]; "src": StateID; "dst": StateID; "lang": Lang | undefined; "pattern": string; "guard": string; "post": string}
                    | {"type": "LOC_START_EDGE"; "scope": StateID[]; "dst": StateID; "lang": Lang | undefined; "post": string}
                    | {"type": "LOC_END_EDGE"; "scope": StateID[]; "src": StateID}
                    | {"type": "LOC_STATE_VAR"; "scope": StateID[]; "state": StateID; "var_name": StateVarName}
                    | {"type": "LOC_DEFS"; "path": string};

type Diagnostic = {
  "message": string;
  "severity": Severity;
  "at": Location;
};
```


### hints

hints は、辺のガード・送る式・事後条件から、[辺のヒント](ANNOTATION_ja.md#csdf-hint-reads-と-csdf-hint-writes)を計算する。

#### 入力

```typescript
type HintsRequest = {
  "method": "HINTS";
  "protocol": 4;
  "edges": HintsEdge[];
};

type HintsEdge = {
  "recv_vars": string[]; // 辺のイベントパターンの受信変数の名前
  "src_vars": StateVarName[]; // 遷移元の状態の状態変数の名前
  "dst_vars": StateVarName[]; // 遷移先の状態の状態変数の名前
  "guard": string; // ガード。内部表現に書かれたまま
  "send": string; // 送る式。内部表現に書かれたまま。送る式のない辺では空の文字列
  "post": string; // 有限モードの事後条件。内部表現に書かれたまま
};
```


#### 出力

hints は、リクエストの `protocol` に言語グルーが対応しないときに限り、エラーを返す。

それ以外のとき、次のレスポンスを返す。

```typescript
type HintsResponse = {
  "protocol": 4;
  "results": Hints[]; // edges と同じ順に並べる。Hints は INTERNAL_REPRESENTATION_ja.md の型
};
```

`results` の各要素は、次の条件を満たす。

1. `reads` の名前は、どれも `src_vars` にある。
2. `writes` の名前は、どれも `src_vars` か `dst_vars` にある。
3. `reads` と `writes` の組は、対応する `edges` の要素のガード・送る式・事後条件をもつ辺について、DEFS の定義によらず、ヒントの条件を満たす。

hints は、文字列が構文として正しくないときや、文字列から、辺が読み書きする状態変数が分からないとき（例：事後条件が DEFS の関数の呼び出しであるとき）、[すべての状態変数のヒント](INTERNAL_REPRESENTATION_ja.md#辺のヒント)を返せばよい。
この文書は、言語グルーがヒントの状態変数をどこまで絞るかを定めない。
