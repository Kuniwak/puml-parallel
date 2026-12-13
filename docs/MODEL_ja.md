# モデル

モデルとは、イベント・ガード・事後条件の3つ組のラベルをもつ状態遷移モデルである。
状態遷移モデルには、有界モデル検査・アニメーション用の有限モードと、定理証明用の無限モードがある。

モデルは次の要素から構成され、各プログラミング言語処理系を使ってユーザーがコンパイルし、ドライバーと組み合わせて利用する（型パラメータは model 側で決めない型の意味。`'s` は状態、`'t` は型、`'v` は値）：

| 構成要素 | 説明                                                                                             | 有限モード                               | 無限モード                                | 健全性条件                                            |
|:--------:|:------------------------------------------------------------------------------------------------:|:----------------------------------------:|:-----------------------------------------:|:-----------------------------------------------------:|
| 初期化子 | 初期状態を与える関数。有限モードではサンプリングしてよい。                                       | `init_finite: 's list`                   | `init_infinite: 's set`                   | `set init_finite ⊆ init_infinite`                    |
| 遷移子   | 遷移関係を与える関数。有限モードではサンプリングしてよい。                                       | `trans_finite: 's => (event * 's) list`  | `trans_infinite: 's => (event * 's) set`  | `∀s. set (trans_finite s) ⊆ trans_infinite s`       |
| 入力子   | チャネルの受信パラメータを与える関数。有限モードではサンプリングしてよい。                       | `input_finite: 's => channel => 'v list` | `input_infinite: 's => channel => 'v set` | `∀s c. set (input_finite s c) ⊆ input_infinite s c` |
| 値列挙子 | 事後条件を充足する状態変数が非決定的なときに仮定する値集合。有限モードではサンプリングしてよい。 | `values_finite: 't => 'v list`           | `values_infinite: 't => 'v set`           | `∀t. set (values_finite t) ⊆ values_infinite t`     |

健全性条件は、無限モードを扱える処理系（典型的には定理証明支援系）で実際に証明できる必要がある。
また、健全性条件から、いずれの構成要素も純粋かつ例外フリーであることが要求される。
CSDFコンパイラとユーザーは健全性条件を満たすように構成要素を定義しなければならない。
もし健全でない構成要素があった場合のモデルの振る舞いは未定義である。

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
           | {"type": "TAU"; "original": Event | undefined} // 図に書かれた tau は original をもたない
           | {"type": "TICK"}
           | {"type": "CHAN"; "name": ChannelID; "literal": Repr<string>}
           | {"type": "RECV"; "name": ChannelID; "free_ident": Repr<string>}
           | {"type": "SEND"; "name": ChannelID; "bound_ident": Repr<string>}

type Edge = {
    "type": "EDGE";
    "src": StateID;
    "dst": StateID;
    "event": Event;
    "guard": Repr<string>;
    "post": Repr<string>;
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

type CSDFText = string;

type Promote = {
  "parent": StateID; // promote の状態を囲む状態
  "dict": StateVarName; // 要素を保持する辞書の状態変数
  "id_param": Repr<string>; // 要素の ID を書く引数の名前
  "id_type": Repr<string>;
  "item_type": Repr<string>;
  "model": Model | undefined; // 局所の図のモデル。!include をもたない promote の状態では undefined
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
```


## ユーザー拡張ファイル（DEFS）

ユーザー拡張ファイルとは、ユーザー定義型およびユーザー定義定数（関数を含む）を提供するファイルである。
このファイルはユーザーによって定義される（ツールは雛形を提供してもよい）。
次の要求はすべてユーザー拡張ファイルによって応える：

* モデル上の状態変数の型でユーザー定義型を参照したい
* ガードや事後条件、遷移関数でユーザー定義定数を参照したい
* 入力子を定義したい
* 値列挙子を定義したい


## 型

状態とイベントの型（状態ごとにどの状態変数をもつか、図にどのイベントがあり、チャネルがどの型の値を運ぶか）は図から生成され、生成コードに含まれる。
チャネルが運ぶ値の型は図の note で宣言する。
状態変数や値の型そのものは図に書かれた型名を参照するだけで、生成しない。
参照先は DEFS のユーザー定義型、言語の組み込み型、または CSDF の組み込み型（`Tup` など）である。
生成された型をどう表現するかは glue が決める。


## イベント

1つのイベントが運ぶ値は高々1つである（Hoare の CSP に従う）。
送受信の混在（CSPm の `c?x!y`）はサポートしない。
これは次の文法規則で言語ごとに異なるリテラルが入りうるので、なるべく単純な規則でリテラルを切り出して glue の構文解析に任せられるようにするため。

```
Event ::= tau | Event名 | チャネル名.リテラル | チャネル名?識別子 | チャネル名!束縛名
```

`tau` は内部イベントであり、値を運ばない。
内部選択やタイムアウトは `tau` の辺で書く。

複数の値を運びたいときは、`Tup` などの CSDF 組み込み型で1つの値にまとめる。

値を運ばない `c` はイベントと呼ぶ。
チャネルと呼ぶのは `c.x`・`c!x`・`c?y` のときだけである。

リテラルは対象言語のリテラルである。
したがってたとえば `c.1` と `c."1"` は多くの言語で異なる。

`?` は受信なので自由変数だけをとる。
その値域は入力子が与える。
ガードと事後条件は受信した値を読める（`{ s −c.v→ s' | v ∈ inputs(s, c) ∧ G[x:=v] ∧ R[x:=v] }`）。
したがって `c?$x` は glue が拒否する。
受信値を `$x` に制限したいときは `c!$x` と書く。

`!` は、DEFS の定数、事前状態変数 `$x`、事後状態変数 `$x'`といった束縛された変数だけをとる。
`c!$x'` は、値については外部選択、事後状態については内部選択である：`{ s −c.v→ s' | G ∧ R ∧ v = s'.x }`
内部選択にしたい場合は τ の辺の後に `c!$x` と書く。


## 辺の名前

辺の名前は、スコープの経路（その辺を囲む promotion の題と入れ子の状態を外側から順に並べたもの）と、書かれた形（遷移元・ラベル・遷移先）の組である。
辺を番号や出現順で名付けてはならない。
ファイルの書き換えで辺が増減するたびに名前が変わり、どこかに書かれた名前が取り違えられても気づけないからである。


## 意味論

モデルの意味は CSP 安定失敗意味論によって定める。


## コンビネータ

モデルにはいくつかのコンビネーターを定義する。


| 構成要素 | 並行合成     | Promotion         | 隠蔽         |
|:--------:|:------------:|:-----------------:|:------------:|
| 初期化子 | `join_init`  | `promote_init`    |              |
| 遷移子   | `join_trans` | `promote_trans`   | `hide_trans` |
| 入力子   |              | `promote_input`   |              |
| 値列挙子 |              |                   |              |

| コンビネータ    | 型   | 意味 |
|:---------------:|:----:|:----:|
| `join_init`     | TODO | TODO |
| `join_trans`    | TODO | TODO |
| `promote_init`  | TODO | TODO |
| `promote_trans` | TODO | TODO |
| `promote_input` | TODO | TODO |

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
