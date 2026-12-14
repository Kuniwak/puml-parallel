# モデル

モデルとは、イベント・ガード・事後条件の3つ組のラベルをもつ状態遷移モデルである。
状態遷移モデルには、有界モデル検査・アニメーション用の有限モードと、定理証明用の無限モードがある。

モデルは次の要素から構成され、各プログラミング言語処理系を使ってユーザーがコンパイルし、ドライバーと組み合わせて利用する（`'s` は図の状態の型であり、glue が与える（例：状態ごとに生成した型の直和）。`P_c` はチャネル `c` が運ぶ値の型、`T` は型、`'v` は辺のイベントが運ぶ値の型である。入力子と値列挙子は、チャネルごと・型ごとの関数の族である）：


| 構成要素 | 説明                                                                                             | 有限モード                               | 無限モード                                | 健全性条件                                            |
|:--------:|:------------------------------------------------------------------------------------------------:|:----------------------------------------:|:-----------------------------------------:|:-----------------------------------------------------:|
| 初期化子 | 初期状態を与える関数。                                                                           | `init_finite: 's list`                   | `init_infinite: 's set`                   | `set init_finite ⊆ init_infinite`                    |
| 遷移子   | 遷移関係を与える関数。                                                                           | `trans_finite: 's => (event * 's) list`  | `trans_infinite: 's => (event * 's) set`  | `∀s. set (trans_finite s) ⊆ trans_infinite s`       |
| 終了判定 | 状態から ✓ を取れるか（終端の辺が出るか）を与える関数。✓ の後に状態はないので、✓ は遷移子ではなくこの関数で表す。 | `term_finite: 's => bool` | `term_infinite: 's => bool` | `∀s. term_finite s = term_infinite s` |
| 入力子   | チャネルの受信パラメータを与える関数。有限モードではサンプリングしてよい。                       | `input_finite_c: 's => P_c list` | `input_infinite_c: 's => P_c set` | `∀s. set (input_finite_c s) ⊆ input_infinite_c s` |
| 値列挙子 | 事後条件を充足する状態変数が非決定的なときに仮定する値集合。有限モードではサンプリングしてよい。 | `values_finite_T: T list`           | `values_infinite_T: T set`           | `set values_finite_T ⊆ values_infinite_T`     |
| 辺のガード | 辺ごとのガードの値を与える関数。 | `guard_finite: edge => 's => 'v => bool` | `guard_infinite: edge => 's => 'v => bool` | `∀e s v. guard_finite e s v = guard_infinite e s v` |
| ガードの葉 | 辺ごとのガードの論理結合子の構文木の葉の値を与える関数。 | `leaves_finite: edge => 's => 'v => bool list` |  |  |
| 辺の事後条件 | 辺ごとの事後状態を与える関数。 | `post_finite: edge => 's => 'v => 's list` | `post_infinite: edge => 's => 'v => 's set` | `∀e s v. set (post_finite e s v) ⊆ post_infinite e s v` |

`'v` は辺のイベントが運ぶ値である。
遷移子は、辺のガード・辺の事後条件・入力子・値列挙子から組み立てたものと一致しなければならない。
すなわち、`s` から出る辺 `e` と `e` が運びうる値 `v` のうちガードが真であるものについて、事後状態 `s'` ごとに `e` のイベントと `s'` の組を並べたものが遷移子の結果である。
ガードの値は、ガードの葉の値を構文木に従って結合した値と一致しなければならない。

健全性条件は、無限モードを扱える処理系（典型的には定理証明支援系）で実際に証明できる必要がある。
また、健全性条件から、いずれの構成要素も純粋かつ例外フリーであることが要求される。
CSDFコンパイラとユーザーは健全性条件を満たすように構成要素を定義しなければならない。
もし健全でない構成要素があった場合のモデルの振る舞いは未定義である。

有限モードのサンプリングは入力子と値列挙子だけで行う。
すなわち、入力子と値列挙子が無限モードと同じ値を返すなら、有限モードの初期化子と遷移子は無限モードと同じ意味を与えなければならない。
入力子と値列挙子は、初期化子と遷移子が値を選ぶときにだけ呼ぶ。
ガードや事後条件から入力子や値列挙子を呼んだときのモデルの振る舞いは未定義である。

有限モードで見つけた安全性の違反は無限モードでも違反である。
一方、有限モードで見つけたデッドロックや活性の違反は、サンプリングで間引いた値のために偽陽性でありうる。
これは許容する（見つけた違反の原因を調べればすぐわかるため）。
並行合成で送る値が受信する側のサンプリングした値に含まれず同期できないことによるデッドロックも、この偽陽性に含まれる。

有限の述語モード（POST-MODE）は廃止し、有限モードと無限モードに統一する。


## 内部表現

```typescript
type ModelVersion = number;

type Lang = string;
type Repr<T> = T[]; // Model の langs と同じ順に、表現ごとの値を並べる

type StateID = string;

type StateVarName = string;

type State = {
  "name": string;
  "parent": StateID | undefined; // 囲む状態。最も外側の状態では undefined
  "vars": { [name in StateVarName]: Repr<string> };
};

type EventID = string;

type ChannelID = string;

type Channel = {
  "name": ChannelID;
  "param_type": Repr<string>;
};

type Event = {"type": "EVENT"; "name": EventID}
           | {"type": "TAU"; "original": Event | PromotedTau | undefined} // 図に書かれた tau は original をもたない
           | {"type": "TICK"}
           | {"type": "CHAN"; "name": ChannelID; "literal": Repr<string>}
           | {"type": "RECV"; "name": ChannelID; "free_ident": Repr<string>}
           | {"type": "SEND"; "name": ChannelID; "bound_ident": Repr<string>}

type PromotedTau = { // Promotion で局所の図の tau から生じた tau。どの Promotion のどのインスタンスが動いたかを残す
  "type": "PROMOTED_TAU";
  "promote": StateID; // promote の状態
  "original": Event; // 局所の図の tau
};

type Hints = { // ユーザーが宣言したヒント。ツールは正しさを確かめない
  "reads": StateVarName[] | undefined; // ガードと事後条件が読む事前の状態変数。宣言がなければ undefined
  "writes": StateVarName[] | undefined; // 事後条件が書く事後の状態変数。宣言がなければ undefined
};

type Edge = {
    "type": "EDGE";
    "src": StateID;
    "dst": StateID;
    "event": Event;
    "guard": Repr<string>;
    "post": Repr<string>;
    "hints": Hints;
};

type StartEdge = {
    "type": "START_EDGE";
    "dst": StateID;
    "post": Repr<string>;
};

type EndEdge = {
    "type": "END_EDGE";
    "src": StateID;
    "event": {"type": "TICK"};
};

type LocalStartEdge = { // 局所の図のインスタンスを作る辺
    "type": "LOCAL_START_EDGE";
    "dst": StateID;
    "event": Event;
    "guard": Repr<string>;
    "post": Repr<string>;
};

type LocalEndEdge = { // 局所の図のインスタンスを消す辺
    "type": "LOCAL_END_EDGE";
    "src": StateID;
    "event": Event;
    "guard": Repr<string>;
};

type CSDFText = string;

type Promote = {
  "parent": StateID; // promote の状態を囲む状態
  "dict": StateVarName; // 要素を保持する辞書の状態変数
  "id_param": Repr<string>; // 要素の ID を書く引数の名前
  "id_type": Repr<string>;
  "item_type": Repr<string>;
  "model": LocalModel | undefined; // 局所の図のモデル。!include をもたない promote の状態では undefined
};

type Model = {
  "version": ModelVersion;
  "langs": Lang[];
  "states": {
    [id in StateID]: State;
  };
  "channels": {
    [id in ChannelID]: Channel;
  };

  "start_edge": StartEdge;
  "edges": Edge[];
  "end_edges": EndEdge[];

  "promotes": {
    [id in StateID]: Promote; // promote の状態の ID ごと
  };

  "raw": CSDFText;
};

type LocalModel = { // Promotion の !include で取り込まれた局所の図のモデル
  "states": {
    [id in StateID]: State;
  };
  "channels": {
    [id in ChannelID]: Channel;
  };
  "start_edges": LocalStartEdge[];
  "edges": Edge[];
  "end_edges": LocalEndEdge[];
  "promotes": {
    [id in StateID]: Promote;
  };
};
```


## 状態空間の削減のための情報

辺のヒントの `reads` と `writes` は、有界モデル検査ドライバーが状態空間を削減する（半順序削減、影響の錐）ために用いる。
`reads` は、ガードと事後条件が読む事前の状態変数である。
`writes` は、事後条件が書く事後の状態変数である。

`reads` と `writes` は、ユーザーが辺のアノテーション `CSDF-HINT-READS`・`CSDF-HINT-WRITES` で宣言する。
ツールはガードや事後条件から `reads` と `writes` を求めず、宣言が正しいかも確かめない。
宣言の誤りはユーザーの責任であり、誤った宣言のもとでの削減の結果は保証しない。
宣言のない辺があるとき、ドライバーはそれを要する削減を行わない。
対称性による削減に用いる対称な型は、DEFS で宣言する。


## ユーザー拡張ファイル（DEFS）

ユーザー拡張ファイルとは、ユーザー定義型およびユーザー定義定数（関数を含む）を提供するファイルである。
このファイルはユーザーによって定義される（ツールは雛形を提供してもよい）。
次の要求はすべてユーザー拡張ファイルによって応える：

* モデル上の状態変数の型でユーザー定義型を参照したい
* ガードや事後条件、遷移関数でユーザー定義定数を参照したい
* 入力子を定義したい
* 値列挙子を定義したい
* モデル上の値を JSON に serialize したい
* JSON をモデル上の値に deserialize したい
* 有界モデル検査で検査する性質（モニター）を定義したい

局所の図の DEFS は、大局の図の DEFS とは別の名前空間に置く。
局所の図と大局の図に同じ名前のチャネルや型があっても、DEFS の定義は衝突しない。
名前空間の表し方（例：Go のパッケージ、Python のモジュール）は言語グルーが定める。

ツールや言語グルーは、DEFS の定義を名前で参照する。
名前はチャネル名や型名に接頭辞を付けて決まる（`<c>` はチャネル名、`<T>` は型名をそのまま書く）：
接頭辞にするのは、チャネル名や型名の先頭の文字を言語の規則（先頭に使えない文字や、Go の公開・非公開の区別）から切り離すためである。

| 定義       | Python                 | Go                          |
|:----------:|:----------------------:|:---------------------------:|
| 入力子     | `input_<c>`            | `Input<c>`                  |
| 値列挙子   | `values_<T>`           | `Values<T>`                 |
| serialize  | `to_json_<T>`          | `ToJSON<T>`                 |
| deserialize | `from_json_<T>`       | `FromJSON<T>`               |

定理証明支援系の言語の規約は、その言語グルーが定める。

入力子は、図の受信するチャネルごとにユーザーが DEFS に定義する。
入力子が DEFS にないとき、emit するどの言語でもビルドが失敗する。
CSDF の組み込み型と、JSON の値の型に対応する言語の型（真偽値・整数・浮動小数点数・文字列・配列・null）の値列挙子・serialize・deserialize は emit が生成する。
JSON の number は整数と浮動小数点数を区別しないので、deserialize は宣言した型に従って読む。
ユーザーは DEFS に同じ名前の定義を書いて上書きできる。

serialize と deserialize は次を満たさなければならない。
任意の値 `v` について、`v` を serialize して deserialize した値は `v` と等しい。
JSON として等しい2つの JSON を deserialize した値は等しい。
ここで値の等しさは言語の構造的な等しさ（deep equal）であり、JSON の等しさはオブジェクトのキーの順序を問わない構造的な等しさである。


## 型

状態とイベントの型（状態ごとにどの状態変数をもつか、図にどのイベントがあり、チャネルがどの型の値を運ぶか）は図から生成され、生成コードに含まれる。
チャネルが運ぶ値の型は図の note で宣言する。
状態変数や値の型そのものは図に書かれた型名を参照するだけで、生成しない。
参照先は DEFS のユーザー定義型、言語の組み込み型、または CSDF の組み込み型（`tuple` など）である。
生成された型をどう表現するかは glue が決める。
型の検査は言語処理系に任せる。
図と DEFS の型が合わないとき、モデル単体またはドライバーと組み合わせたビルドが失敗する。


## イベント

1つのイベントが運ぶ値は高々1つである（Hoare の CSP に従う）。
送受信の混在（CSPm の `c?x!y`）はサポートしない。
これは次の文法規則で言語ごとに異なるリテラルが入りうるので、なるべく単純な規則でリテラルを切り出して glue の構文解析に任せられるようにするため。

```
Event ::= tau | Event名 | チャネル名.リテラル | チャネル名?識別子 | チャネル名!束縛名
```

`tau` は内部イベントであり、値を運ばない。
内部選択やタイムアウトは `tau` の辺で書く。

複数の値を運びたいときは、`tuple` などの CSDF 組み込み型で1つの値にまとめる。

値を運ばない `c` はイベントと呼ぶ。
チャネルと呼ぶのは `c.x`・`c!x`・`c?y` のときだけである。

リテラルは対象言語のリテラルである。
したがってたとえば `c.1` と `c."1"` は多くの言語で異なる。

`?` は受信なので自由変数だけをとる。
その値域は入力子が与える。
ガードと事後条件は受信した値を読める（`{ s −c.v→ s' | v ∈ inputs(s, c) ∧ G[x:=v] ∧ R[x:=v] }`）。
したがって状態変数の名前を `?` の識別子にした `c?x` は glue が拒否する。
受信値を状態変数 `x` の値に制限したいときは `c!x` と書く。

ツールは識別子を名前（IST の `Ident` の `name`）で扱う。
glue は、その名前を言語の表記（`Ident` の `notation`）で読み書きしてよい（例：Perl や自然言語の glue は状態変数 `x` を `$x` と書く）。

`!` は、DEFS の定数、事前状態変数 `x`、事後状態変数 `x'` といった束縛された変数だけをとる。
`c!x'` は、値については外部選択、事後状態については内部選択である：`{ s −c.v→ s' | G ∧ R ∧ v = s'.x }`
内部選択にしたい場合は τ の辺の後に `c!x` と書く。


2つのモデルのイベントは、イベント名（チャネルならチャネル名と運ぶ値）が等しいとき同じイベントとみなす。
2つのモデルを比べるとき、同じ名前のチャネルが運ぶ値の型は同じ型でなければならない。


## 辺の名前

辺の名前は、スコープの経路（その辺を囲む promotion の題と入れ子の状態を外側から順に並べたもの）と、書かれた形（遷移元・ラベル・遷移先）の組である。
辺を番号や出現順で名付けてはならない。
ファイルの書き換えで辺が増減するたびに名前が変わり、どこかに書かれた名前が取り違えられても気づけないからである。


## 意味論

モデルの意味は CSP 安定失敗意味論によって定める。

有限モードの事後条件は、事前状態と辺のイベントが運ぶ値を受け、事後状態のリストを返すその言語の式である。
空のリストを返すとき、その辺は取られない。
無限モードの事後条件は、事前状態・辺のイベントが運ぶ値・事後状態についての述語である。

無限モードの事後条件が書かない事後の状態変数は、任意の値をとる。
ツールは「変わらない」という条件を補わない。
変わらない変数は、ユーザーが事後条件に都度書く。


## コンビネータ

モデルにはいくつかのコンビネーターを定義する。


| 構成要素 | 並行合成     | Promotion         | 隠蔽         |
|:--------:|:------------:|:-----------------:|:------------:|
| 初期化子 | `join_init`  | `promote_init`    |              |
| 遷移子   | `join_trans` | `promote_trans`   | `hide_trans` |
| 入力子   | `join_input` | `promote_input`, `sync_input` | （元のまま） |
| 値列挙子 |              |                   |              |

型は有限モードで書く（無限モードは `list` を `set` に置き換える）。
`'a`・`'b` は合成する両側の状態の型、`'g` は大局の図の状態の型、`'l` は局所の図の状態の型、`'k` は辞書の ID の型、`'k ⇀ 'l` は ID から局所の状態への辞書、`'p` は Promotion したモデルの状態の型である。
3つ以上の辞書の `sync_input` は、2つの場合を右に入れ子にして得る。

| コンビネータ    | 型   | 意味 |
|:---------------:|:----:|:----:|
| `join_init`     | `'a list => 'b list => ('a * 'b) list` | 両側の初期状態の組すべてを返す。 |
| `join_trans`    | `event set => ('a => (event * 'a) list) => ('b => (event * 'b) list) => ('a * 'b) => (event * ('a * 'b)) list` | CSP の一般化並行合成に従う遷移子。同期するイベントの集合は合成木が与える。 |
| `join_input`    | `('a => P_c list) => ('b => P_c list) => ('a * 'b) => P_c list` | 合成したモデルの入力子。同期するイベントが運ぶ値は両側が共有する1つの値であり、入力子が返す要素そのものである。同期するチャネルで両側が受信するときは、両側の入力子がともに返す値を返す。片側が送信するときは、送る値を受信する側の入力子が返すときだけ同期する。両側が送信するときは、送る値が等しいときだけ同期する。同期しないチャネルでは、そのチャネルをもつ側の入力子の結果を返す。 |
| `promote_init`  | `'g list => ('g * ('k ⇀ 'l)) list` | 大局の図の初期化子。 |
| `promote_trans` | `('g => (event * 'g) list) => ('l => (event * 'l) list) => ('g * ('k ⇀ 'l)) => (event * ('g * ('k ⇀ 'l))) list` | 大局の図の辺と、各インスタンスの局所の図の辺から [`PROMOTION_ja.md`](PROMOTION_ja.md) の規則で生成される辺を合わせた遷移子。 |
| `promote_input` | `('l => P_c list) => 'k list => ('g * ('k ⇀ 'l)) => tuple 'k P_c list` | 1つの辞書の入力子。受信なら `tuple K V`、イベントなら `K` の値を返す。`K` は、インスタンスを作る辺では値列挙子 `values_<id_type>` の値を、それ以外の辺では辞書にある ID を動く。 |
| `sync_input`    | `('p => 'a list) => ('p => 'b list) => 'p => tuple 'a 'b list` | sync で合成した辺の入力子。各辞書の `promote_input` の結果を sync に書いた順に直積し、右に入れ子にした `tuple` の値を返す。 |
| `hide_trans`    | `event set => ('s => (event * 's) list) => 's => (event * 's) list` | 指定したイベントを τ に置き換え、τ の original に元のイベントを残す。入力子は変えず、元のチャネルで引く。 |

隠蔽は、指定したイベントを τ に置き換える。
ただし τ は元のイベントを覚えている。
これは隠蔽後も事後条件を計算する（入力子を引く）ため、およびデバッグ時の情報を増やすためであり、トレースには現れない。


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
