# 内部表現

内部表現は、CSDF ツールが図から作り、合成の演算を施し、glue の emit に渡すモデルの表現である。


## 型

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

辺の名前は、スコープの経路（その辺を囲む promotion の題と入れ子の状態を外側から順に並べたもの）と、書かれた形（遷移元・ラベル・遷移先）の組である。
辺を番号や出現順で名付けてはならない。
ファイルの書き換えで辺が増減するたびに名前が変わり、どこかに書かれた名前が取り違えられても気づけないからである。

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

隠蔽は、指定したイベントの辺を τ の辺に置き換える。
ただし τ は元のイベントを覚えている。
これは隠蔽後も束縛する（入力子を引く）ため、およびデバッグ時の情報を増やすためであり、トレースには現れない。
