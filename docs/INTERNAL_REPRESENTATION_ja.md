# 内部表現

内部表現は、CSDF ツールが図から作り、合成の演算を施し、glue の emit に渡すモデルの表現である。


## 型

```typescript
type ModelVersion = string; // セマンティックバージョニング（例："1.2.0"）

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
           | {"type": "TAU"; "original": Event | undefined} // 隠蔽した辺の元のイベント。図に書かれた tau は original をもたない
           | {"type": "TICK"}
           | {"type": "CHAN"; "name": ChannelID; "literal": Repr<string>}
           | {"type": "RECV"; "name": ChannelID; "free_ident": Repr<string>}
           | {"type": "SEND"; "name": ChannelID; "expr": Repr<string>} // 送る値の式。事前の状態変数と DEFS の定数だけを読む

type Hints = { // ユーザーが宣言したヒント。ツールは正しさを確かめない
  "reads": StateVarName[] | undefined; // ガードと事後条件が読む事前の状態変数。宣言がなければ undefined
  "writes": StateVarName[] | undefined; // 事後条件が書く事後の状態変数。宣言がなければ undefined
};

type EdgeEphemeralID = string; // 1回のビルドの中だけで辺を指す一時的な ID

type Edge = {
    "type": "EDGE";
    "id": EdgeEphemeralID;
    "src": StateID;
    "dst": StateID;
    "event": Event;
    "guard": Repr<string>;
    "post": Repr<string>;
    "hints": Hints;
};

type StartEdge = {
    "type": "START_EDGE";
    "id": EdgeEphemeralID;
    "dst": StateID;
    "post": Repr<string>;
};

type EndEdge = {
    "type": "END_EDGE";
    "id": EdgeEphemeralID;
    "src": StateID;
    "event": {"type": "TICK"};
};

type LocalStartEdge = { // 局所の図のインスタンスを作る辺
    "type": "LOCAL_START_EDGE";
    "id": EdgeEphemeralID;
    "dst": StateID;
    "event": Event;
    "guard": Repr<string>;
    "post": Repr<string>;
};

type LocalEndEdge = { // 局所の図のインスタンスを消す辺
    "type": "LOCAL_END_EDGE";
    "id": EdgeEphemeralID;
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


## 辺の名前

辺の名前は、スコープの経路（その辺を囲む `<<promote>>` の複合状態の状態 ID を外側から順に並べたもの）と、書かれた形（遷移元・ラベル・遷移先）の組である。
2つの辺の名前は、スコープの経路が要素ごとに字句として一致し、書かれた形が字句として一致するとき等しい。

辺の一時的な ID（`EdgeEphemeralID`）は、ツールが1回のビルドの中で辺ごとに振る不透明な値である。
名前に Ephemeral を含めるのは、ビルドをまたいで同じ辺を指す保証がないことを示すためである。
モデルの構成要素が受ける辺（`edge`）は辺の ID である。
辺の ID はビルドの外に出さない。
ビルドの外（JSON、差分テストでの表現どうしの対応づけ、witness）では、辺を辺の名前で指す。


## 合成

並行合成・Promotion・隠蔽は、CSDF ツールが内部表現の上で行う演算である。
emit は、合成し終わった内部表現から1つのモデルを生成する。
したがって、各言語の glue は合成の処理をもたない。
emit したモデルどうしをユーザーがその言語の上で合成してもよいが、ツールはその手段を与えない。

複数のモデルを合成する演算（並行合成、Promotion）の入力のモデルでは、同じ名前のチャネルのチャネルパラメータは同じ型でなければならず、同じ名前の型は同じ型でなければならない。

### 並行合成

並行合成は、同期する2本の辺を1本の辺にする。
その辺のイベントは、2つの辺の束縛する前のイベントを単一化したものである。
イベントに状態変数は現れないので、単一化は状態によらず内部表現の上で済む。
単一化で受信の引数 `x` が送る値 `v` と結び付いたとき、CSDF ツールはガードと事後条件の IST の `x` を名前で `v` のリテラルに置き換える。
その辺のガードは2つの辺のガードの連言、事後条件は2つの辺の事後条件の連言である。
CSDF ツールは連言を IST の上で作り、glue の render で各表現の文字列にする。
合成してできた辺の名前は、合成後の辺の書かれた形（render した遷移元・ラベル・遷移先）とスコープの経路の組である。
合成した状態の状態 ID は2つの状態 ID を `__` でつないだもの（例：`idle__c0`）、表示の名前は2つの表示の名前の組（例：`(Idle, C0)`）である。
CSDF ツールは、左のモデルの状態変数の名前に `_1`、右のモデルの状態変数の名前に `_2` を機械的に付ける。
ドライバーはその辺のイベントを、ほかの辺と同じく組み込みの束縛で束縛する：

| 左 | 右 | 束縛したイベント |
|:--:|:--:|:----------------:|
| `c?x` | `c!v`・`c.v` | `c.v`（入力子は使わない） |
| `c!v`・`c.v` | `c!w`・`c.w` | `v = w` のときの `c.v` |
| `c?x` | `c?y` | その並行合成の入力子 `input_c` が返す値 `v` ごとの `c.v` |
| チャネルパラメータをもたない `c` | チャネルパラメータをもたない `c` | `c` |

片側が送るとき入力子を使わないので、送る値が間引かれていても同期できる。


### Promotion

Promotion とは、1つのインスタンスの図（局所の図）から、インスタンスの辞書をもつ図（大局の図）を作る合成である。
同じ種類のインスタンスが多数ある系（例：会員証ごとの会員、入荷ごとの入荷記録）を、1つのインスタンスの図として読みやすく書くために用いる。
`constrain` をもたない Promotion の意味は Z の free promotion に従い、`constrain` をもつ Promotion の意味は Z の constrained promotion に従う。


#### 記法

```plantuml
@startuml RECEIPTS
' CSDF-LANG isabelle

state "Running" as running {
  state "receipts" as runningReceipts <<promote>> {
    !include local/RECEIPT.puml
  }
}
running : isabelle: receipts ; (ReceiptId, Receipt) map
runningReceipts : isabelle: receipt_id ; ReceiptId ; Receipt

[*] --> running : isabelle: receipts' = Map.empty
@enduml
```

Promotion は `<<promote>>` のステレオタイプをもつ複合状態として、親の状態の中に書く。
タイトルはインスタンスを保持する状態変数（辞書）の名前である。
ID の引数名・ID の型・インスタンスの型は、`<<promote>>` の複合状態の説明の行に書く（`<別名> : <表現>: <ID> ; <Key> ; <Item>`）。
`<Item>` は局所の状態変数のレコードの型であり、ユーザーが DEFS で定義する。
CSDF ツールは `<Item>` が DEFS にある前提で、辞書の要素の型を局所の状態 ID と `<Item>` の組とする。
親の状態は辞書を `Dict(<Key>, 局所の状態 ID * <Item>)` に相当する型の状態変数として宣言する。
本体は局所の図を指す1つの `!include` である。
`!include` はすべての局所の図を1つの名前空間に取り込むため、状態 ID は1つの大局の図の中で一意でなければならない。

Promotion は入れ子にできる。
すなわち、局所の図がさらに `<<promote>>` の複合状態をもってよい。

1つの辞書を複数の状態で動かすときは、それぞれの状態に `<<promote>>` の複合状態を書く。
`!include` をもつのはそのうち1つだけであり、ほかは本体をもたない。
同じファイルを2度 `!include` すると、PlantUML が状態 ID の衝突した2つの箱を1つにまとめてしまうからである。


#### 局所の図

局所の図の `[*]` は、そのインスタンスが存在しないことを表す。
`[*] --> S : e ; g ; p` はインスタンスを作る辺であり、`S --> [*] : e ; g` はインスタンスを消す辺である。
どちらもイベントとガードをもち、インスタンスを作る辺は事後条件ももつ。
インスタンスを作る辺は複数あってよい。
インスタンスを作る辺は、その ID のインスタンスがすでに存在するとき拒否する。
インスタンスを作る辺以外の局所の図の辺は、その ID のインスタンスが存在しないとき拒否する。
インスタンスが存在しない状態を普通の状態として書くと、普通の状態であるという錯覚を与えるため、`[*]` で書く。

構文解析器は、イベントをもつ開始の辺・終端の辺と、もたないものの両方をどの図でも受け付ける。
`<<promote>>` の複合状態の本体の図は局所の図であり、それ以外の図は局所の図でない。
これは本体を `!include` で書いたか、展開して直接書いたかによらない。
局所の図でイベントをもたない開始の辺・終端の辺、局所の図でない図でイベントをもつ開始の辺・終端の辺は拒否する。


#### 大局の図

大局の図のすべての状態は、大局の図のすべての辞書を状態変数としてもつ。
これは、大局の図がどの状態にあってもインスタンスは存在し続けるからである。
ある辞書の `<<promote>>` の複合状態をもたない状態では、その辞書のインスタンスは凍結される。
凍結されたインスタンスのイベント（内部イベントを含む）は拒否され、インスタンスは局所の状態と値を保つ。

大局の図には、局所の図から生成される辺のほかに、手で書いた辺（例：動作モードを切り替える辺）を書ける。

大局の図のガード・事後条件・`constrain` は、インスタンスの状態変数と、インスタンスがいる局所の状態を読める。
インスタンスがいる局所の状態は、IST の `At`（[`INNER_SYNTAX_TREE_ja.md`](INNER_SYNTAX_TREE_ja.md)）で読む。
いくつかの状態のどれかにいることは、`At` の選言で書く。


#### イベント

局所の図でチャネルパラメータの型が `V` のイベントは、大局の図ではチャネルパラメータの型が `tuple K V` になる（`K` はインスタンスの ID の型）。
局所の図でチャネルパラメータをもたないイベントは、大局の図ではチャネルパラメータの型が `K` になる。
局所の図の `tau` は、大局の図でも `tau` である。
その original は、チャネルパラメータの型が `K` のイベント `tau` であり、どのインスタンスが動いたかをもつ（トレースには現れない）。
局所の図のガード・事後条件は、CSDF ツールが IST の上で大局の図の言葉に書き換え（例：局所の `amount` を、ID が `k` のインスタンスの `amount` にする）、glue の render で各表現の文字列にする。


#### sync


`sync` は、複数の辞書のインスタンスが1つのイベントを一緒に取ることを表す。

```plantuml
note as sync1
  sync python: LOG : receipts(receipt_id), cycles(base_date)
  sync go: LOG : receipts(receiptID), cycles(baseDate)
end note
```

`sync e : m₁(p₁), m₂(p₂)` は、各辞書が `e` について生成する辺を組み合わせて1本の辺にする。
組み合わせた辺のイベントは、各辞書の生成する辺のチャネルパラメータ（`K` または `tuple K V`）を `sync` に書いた順に並べ、右に入れ子にした `tuple` をチャネルパラメータとする（例：`tuple (tuple K₁ V₁) K₂`）。
`sync` に書いた辞書がそのイベントについて生成する辺は、組み合わせた辺だけである。
`tau` は `sync` できない。


#### constrain

`constrain` は、生成される辺のガードに条件を加える。
局所の図からは見えない条件（例：別の辞書のインスタンスについての条件）はここに書く。

```plantuml
note bottom of runningReceipts
  constrain RECEIVE?r ; r の数量は1箱あたりの個数の倍数である
end note
```

`constrain e?q ; c` は、チャネル名と値の向きが `e?q` と一致するすべての生成される辺のガードに `c` を連言で加える。
`q` は生成される辺のチャネルパラメータ（`K` または `tuple K V`）を束縛する。
手で書いた辺には加えない。
注記を付けた複合状態は描画のためのものであり、対象を絞り込まない。

#### 辺の名前

局所の図の辺の名前のスコープの経路には、その辺を囲む Promotion の題が外側から順に並ぶ（[辺の名前](#辺の名前)を参照）。


### 隠蔽

隠蔽は、指定したイベントの辺を τ の辺に置き換える。
置き換えた τ の辺のイベントは、`TAU` の `original` に元のイベントをもつ。
`original` は、隠蔽後も束縛する（入力子を引く）ため、およびデバッグ時の情報を増やすためにあり、トレースには現れない。
