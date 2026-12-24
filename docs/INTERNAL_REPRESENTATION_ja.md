# 内部表現

内部表現は、CSDF ツールが図から作り、合成の演算を行い、glue の emit に渡すモデルの表現である。


## 型

```typescript
type ModelVersion = string; // セマンティックバージョニング（例："1.2.0"）

type Lang = string;
type Repr<T> = T[]; // Model の langs と同じ順に、表現ごとの値を並べる

type ModelName = string; // モデルの題名

type StateID = string;

type StateVarName = string;

type DictName = string; // 辞書の名前：<<promote>> の複合状態のタイトルに書いた名前

type StateVar = {"name": StateVarName; "type": Ty};

type State = {
  "name": string;
  "parent": StateID | undefined; // promote の状態では、それを囲む状態。ほかの状態では undefined
  "vars": StateVar[]; // 図に宣言した順。演算が作る状態では演算の関数が並べた順（例：並行合成の積の状態では、左の被演算子の状態変数が右より前）
};

type EventID = string;

type ChannelID = string;

type Ty = {"type": "NAME"; "name": Repr<string>} // 言語の型の名前
        | {"type": "TUPLE"; "fst": Ty; "snd": Ty} // 組み込み型 tuple
        | {"type": "DICT"; "key": Ty; "value": Ty}; // 組み込み型 dict。key は言語グルーのキーの型（GLUE_ja.md）

type Channel = {
  "name": ChannelID;
  "field_type": Ty;
};

type EventPattern = VisiblePattern
           | {"type": "TAU"; "original": VisiblePattern | undefined}; // 隠蔽した辺と、Promotion が局所の tau から生成した辺、および図に tau( ) で書いた辺の元のイベントパターン

type VisiblePattern = {"type": "EVENT"; "name": EventID}
           | {"type": "CHAN"; "name": ChannelID; "literal": Repr<string>}
           | {"type": "RECV"; "name": ChannelID; "free_ident": Repr<string>}
           | {"type": "SEND"; "name": ChannelID; "expr": Repr<string>}; // 送る値の式

type DeclaredHints = { // 図の CSDF-HINT-READS・CSDF-HINT-WRITES の宣言
  "reads": StateVarName[] | undefined; // 宣言がなければ undefined
  "writes": StateVarName[] | undefined; // 宣言がなければ undefined
};

type Hints = {"reads": StateVarName[]; "writes": StateVarName[]}; // 辺のヒント

type EdgeEphemeralID = string; // 1回のビルドの中だけで辺を指す一時的な ID

type EdgeName = {"type": "WRITTEN"; "scope": StateID[]; "src": string; "labels": string[]; "dst": string} // 図に書いた辺
              | {"type": "GENERALISED_PARALLEL_SYNC"; "left": EdgeName; "right": EdgeName} // 並行合成で同期した左の辺と右の辺
              | {"type": "GENERALISED_PARALLEL_LEFT"; "left": EdgeName; "right_state": StateID} // 並行合成で、右の状態で単独で動く左の辺
              | {"type": "GENERALISED_PARALLEL_RIGHT"; "left_state": StateID; "right": EdgeName} // 並行合成で、左の状態で単独で動く右の辺
              | {"type": "PROMOTION_LIFTED"; "promote": StateID; "local": EdgeName} // Promotion で、promote の状態の辞書に持ち上げた局所の辺
              | {"type": "PROMOTION_SYNC"; "edges": EdgeName[]}; // Promotion の sync で組み合わせた辺。sync に書いた順

type Move = { // 辺が動かすインスタンス1つ（「辺が動かすインスタンス」の節）
    "path": {"dict": DictName; "key": Repr<string>}[]; // インスタンスを保持する辞書とキーの式。外側の辞書から順
    "src": StateID | undefined; // 遷移の前のインスタンスの局所の状態。インスタンスを作る辺では undefined
    "dst": StateID | undefined; // 遷移の後のインスタンスの局所の状態。インスタンスを消す辺では undefined
};

type Edge = {
    "type": "EDGE";
    "id": EdgeEphemeralID;
    "name": EdgeName;
    "src": StateID;
    "dst": StateID;
    "pattern": EventPattern;
    "guard": Repr<string>;
    "post": Repr<string>;
    "declared_hints": DeclaredHints;
    "hints": Repr<Hints>;
    "moves": Move[]; // Promotion が生成した辺でないとき空
};

type StartEdge = {
    "type": "START_EDGE";
    "id": EdgeEphemeralID;
    "name": EdgeName;
    "dst": StateID;
    "post": Repr<string>;
};

type EndEdge = {
    "type": "END_EDGE";
    "id": EdgeEphemeralID;
    "name": EdgeName;
    "src": StateID;
    "pattern": {"type": "TICK"};
};

type LocalStartEdge = { // 局所の図のインスタンスを作る辺
    "type": "LOCAL_START_EDGE";
    "id": EdgeEphemeralID;
    "name": EdgeName;
    "dst": StateID;
    "pattern": EventPattern;
    "guard": Repr<string>;
    "post": Repr<string>;
};

type LocalEndEdge = { // 局所の図のインスタンスを消す辺
    "type": "LOCAL_END_EDGE";
    "id": EdgeEphemeralID;
    "name": EdgeName;
    "src": StateID;
    "pattern": EventPattern;
    "guard": Repr<string>;
};

type CSDFText = string;

type Constrain = {"form": "RECV" | "SEND" | "CHAN"; "name": ChannelID; "arg": Repr<string>; "guard": Repr<string>}
               | {"form": "EVENT"; "name": EventID; "guard": Repr<string>}
               | {"form": "TAU"; "guard": Repr<string>};

type Promote = {
  "parent": StateID; // promote の状態を囲む状態
  "dict": DictName; // 辞書の名前。親の状態は、同じ名前の状態変数に要素を保持する
  "id_param": Repr<string>; // 要素の ID を書く引数の名前
  "id_type": Ty;
  "item_type": Ty;
  "model": LocalModel | undefined; // 局所モデル。本体をもたない promote の状態では undefined
  "constrains": Constrain[]; // 書かれた順
};

type Sync = {"channel": ChannelID; "dicts": DictName[]}; // dicts は書かれた順

type Model = {
  "version": ModelVersion;
  "name": ModelName | undefined; // 題名がなければ undefined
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
  "syncs": Sync[]; // 書かれた順

  "raw": CSDFText;
};

type LocalModel = { // 局所モデル：Promotion の局所の図（promote の状態の本体の図）のモデル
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
  "syncs": Sync[]; // 書かれた順
};
```

### 不変条件

内部表現は、型に加えて次の不変条件を満たす。
次の条件のモデルは、内部表現の `Model` と、その `promotes` が入れ子にもつ局所モデル（`LocalModel`）のどれかであり、辺は、モデルの `start_edge`・`start_edges`・`edges`・`end_edges` の要素である。

1. `langs` は空でなく、`Repr` の値は、`langs` と同じ数の要素をもつ。
2. `parent` をもつ状態は、同じモデルの `promotes` の状態 ID の状態である。
3. `promotes` の状態 ID は、同じモデルの `states` の状態 ID である。辺の `src` と `dst`、および promote の `parent` は、同じモデルの `states` の状態 ID のうち、`promotes` の状態 ID でないものである。
4. `promotes` の状態 ID の状態は、`name` が promote の `dict` に等しく、`parent` が promote の `parent` に等しく、`vars` が空である。
5. すべてのモデルの辺の名前は互いに異なり、辺の一時的な ID も互いに異なる。
6. `ModelName`・`StateID`・`StateVarName`・`EventID`・`ChannelID`・`DictName` の文字列は、図の文法規則の `name`（[`SYNTAX_ja.md`](SYNTAX_ja.md#文法規則)）から導出でき、`EventID`・`ChannelID`・`DictName` の文字列は `tau` でない。
7. `channels` の各値の `name` は、そのキーに等しい。辺のイベントパターンとその `original` のうち、`type` が `CHAN`・`RECV`・`SEND` のものの `name` は、同じモデルの `channels` のキーであり、辺のイベントパターンとその `original` のうち、`type` が `EVENT` のものの `name` は、同じモデルの `channels` のキーでない。
8. 1つの状態の `vars` の `name` は互いに異なる。
9. promote の `parent` の状態は、promote の `dict` に等しい `name` の状態変数をもち、`parent` が同じ promote の `dict` は互いに異なる。
10. `Model` の `end_edges` の `src` は互いに異なり、`edges` の `src` でも promote の `parent` でもない。
11. 辺の `moves` の要素の `path` は空でなく、`path` の先頭の `dict` は、辺の `src` の状態と `dst` の状態の両方の `vars` の `name` である。

条件2は、図の状態の宣言の本体が `<<promote>>` の複合状態だけを宣言するからである（[`SYNTAX_ja.md`](SYNTAX_ja.md#意味解析) の条件6）。
条件4は、promote とその状態が図の1つの `<<promote>>` の複合状態（`promoteDecl`）に対応し、`promoteDecl` が辞書の名前を状態の名前として書き、状態変数を宣言しないからである（[`SYNTAX_ja.md`](SYNTAX_ja.md#文法規則)）。
条件3が `promotes` の状態 ID を除くのは、Promotion が promote の状態を取り除くからである。
条件5は、ビルドの外では辺を辺の名前で指し、ビルドの中では辺の一時的な ID で指すからである（[辺の名前](#辺の名前)）。
条件7・8・9・10は、それぞれ、図が満たす意味解析の条件14・13・15・1に対応する（[`SYNTAX_ja.md`](SYNTAX_ja.md#意味解析)）。
演算（[合成](#合成)）が不変条件を満たす内部表現から作る内部表現は、不変条件を満たす。

### 等しさと正規形

内部表現の正規形とは、すべての表現の値を含む内部表現の JSON の [RFC 8785](https://www.rfc-editor.org/rfc/rfc8785) の正規形の文字列である。
2つの内部表現は、正規形が文字列として等しいとき、またそのときに限り等しい。
正規形は、内部表現そのものをもたない場所で内部表現が等しいかを比べるために、モデルに埋め込む（[`GLUE_ja.md`](GLUE_ja.md#emit)）。

### 文字列が指しうる名前

内部表現の文字列が指しうる名前は、受信変数・事前の状態変数・事後の状態変数であり、文字列の場所とモード（[`MODEL_ja.md`](MODEL_ja.md#意味論)）で次の表のように決まる。
`v` は、その場所の文字列がその列の名前を指しうることを表す。
表の行は、[合成](#合成)の理論の型の引数 `'t` の位置の文字列のすべてである。
DEFS の定数はどの文字列も指しうるので、表に含めない。

| 構文要素                                  | 受信変数 | 事前の状態変数 | 事後の状態変数（無限モード） | 事後の状態変数（有限モード） |
|:-----------------------------------------:|:--------:|:--------------:|:----------------------------:|:----------------------------:|
| `Edge` の `guard`                         | v        | v              |                              |                              |
| `LocalStartEdge` の `guard`               | v        |                |                              |                              |
| `LocalEndEdge` の `guard`                 | v        | v              |                              |                              |
| `Edge` の `post`                          | v        | v              | v                            |                              |
| `StartEdge` の `post`                     |          |                | v                            |                              |
| `LocalStartEdge` の `post`                | v        |                | v                            |                              |
| `moves` の `key`                          | v        | v              |                              |                              |
| `SEND` の `expr`                          |          | v              |                              |                              |
| `CHAN` の `literal`                       |          |                |                              |                              |
| `constrains` の `guard`                   | v        | v              |                              |                              |
| `form` が `CHAN` の `constrains` の `arg` |          |                |                              |                              |

有限モードの事後条件は、事前状態と受信変数の値を受けて事後状態のリストを返す式なので（[`MODEL_ja.md`](MODEL_ja.md#意味論)）、どの事後の状態変数も指さない。
`form` が `CHAN` の `constrains` の `arg` は、`constrain lang: e.v ; c` のリテラル `v`（[constrain](#constrain) の `CLit e v`）である。

`constrains` の `guard` を除く文字列について、表の名前は次のとおりである。
受信変数は、文字列をもつ辺のイベントパターンの受信変数である（[`MODEL_ja.md`](MODEL_ja.md)）。
事前の状態変数は、文字列をもつ辺の遷移元の状態の `vars` の `name` であり、事後の状態変数は、遷移先の状態の `vars` の `name` である。
状態は、辺と同じ `Model` または局所モデルの状態である。
遷移元の状態 ID をもたない辺（`StartEdge`・`LocalStartEdge`）の文字列は、事前の状態変数を指さない。
イベントパターンの受信変数は、次の表のとおりである（[合成](#合成)の関数 `recv_vars_of`）。

| イベントパターン       | 受信変数                                             |
|:----------------------:|:----------------------------------------------------:|
| `RECV`                 | `free_ident`                                         |
| `TAU`                  | `original` の受信変数（`original` があるとき）       |
| ほかのイベントパターン | なし                                                 |

`constrains` の `guard` について、表の名前は次のとおりである。
受信変数は、`form` が `RECV`・`SEND` のときの `arg` と、次の promote の `id_param` である。

- その `constrains` をもつ promote
- 同時に動く promote、すなわち、その `constrains` をもつ promote と `parent` が同じ promote のうち、constrain のイベントを組み合わせる sync が、両方の promote の `dict` を `dicts` に含むもの

事前の状態変数は、共通の `vars` である。
共通の `vars` は、`constrains` をもつ promote と `dict` が同じすべての promote の `parent` の状態が、どれも `vars` にもつ `name` である。
constrain は辞書を動かすすべての状態で辞書の辺に掛かるからである（[合成](#合成)の関数 `dict_constrains`）。
`guard` の中の `id_param` は、その promote の `dict` のインスタンスのうち、constrain が掛かる辺が動かすもののキーを指す（[合成](#合成)の関数 `constrain_guard`）。
`arg` と `id_param` が同じ名前のとき、`guard` のその名前は `arg` を指す。
その `constrains` をもつ promote の `id_param` が、同時に動くほかの promote の `id_param` と同じ名前のとき、`guard` のその名前は、その `constrains` をもつ promote のキーを指す。
`guard` が参照する名前が、`arg` ともその `constrains` をもつ promote の `id_param` とも異なり、かつ同時に動くほかの2つ以上の promote の `id_param` であるとき、Promotion はエラーを返す（[合成](#合成)の関数 `key_unclear`）。
表現 `i` の文字列は、`free_ident`・`arg`・`id_param` の `i` 番目の名前を指しうる。
空の文字列は、表の事後の状態変数（無限モード）の列が空の場所では真（`Conj []`）である。
その列に `v` がある場所では、空の文字列は、その列の事後の状態変数のうち事前の状態変数にもある名前 `x` ごとの `keepvars x x' x` を並べた `Conjoin` である（[合成](#合成)の関数 `keep_var`）。
したがって、事後条件を省略した辺は、遷移元の状態と遷移先の状態の両方にある状態変数を変えず、遷移先の状態にしかない状態変数に値を与えない。
値を与えない事後の状態変数の値は、[`MODEL_ja.md`](MODEL_ja.md#意味論) が定める。


## 辺のヒント

`hints` は、表現ごとの辺のヒント（[`ANNOTATION_ja.md`](ANNOTATION_ja.md#csdf-hint-reads-と-csdf-hint-writes)）である。
ヒントを表現ごとにもつのは、ガードと事後条件の書き方が言語によって違い、言語グルーが計算するヒントも違うからである。
`declared_hints` は、図に書いたヒントの宣言であり、どの表現にも共通である。

宣言によるヒントの上書きとは、`declared_hints` と辺のヒント `h` から、次の `reads` と `writes` の組を作ることである。

1. `reads` は、`declared_hints` が `reads` をもつとき、その `reads` であり、もたないとき `h` の `reads` である。
2. `writes` は、`declared_hints` が `writes` をもつとき、`h` の `writes` のうちその `writes` にあるものを、`h` の順に並べたものであり、もたないとき `h` の `writes` である。

宣言と `h` がどちらもヒントの条件を満たすとき、上書きした組もヒントの条件を満たす。
条件2で、宣言の `writes` をそのまま使わず、`h` の `writes` との共通部分を使うのは、`h` の `reads` が、`h` の `writes` にない状態変数の事後の値を決めるとは限らないからである（例：`h` の `reads` が空、`writes` が `n` で、宣言の `writes` が `n m` である辺が `m` を変えないとき、`m` の事後の値は `m` の事前の値で決まるので、空の `reads` では決まらない）。

すべての状態変数のヒントとは、`reads` が遷移元の状態のすべての状態変数であり、`writes` が遷移先の状態のすべての状態変数と、遷移元の状態にだけある状態変数を、この順に並べたものである。
すべての状態変数のヒントは、どの辺についてもヒントの条件を満たす。
csdfir が図から作る辺の `hints` は、どの表現でも、すべての状態変数のヒントを宣言で上書きしたものである。
csdfirhints は、`hints` を、言語グルーが計算したヒントを宣言で上書きしたものに置き換える（[`IR_COMMANDS_ja.md`](IR_COMMANDS_ja.md#csdfirhints)）。

合成の演算が作る辺の `hints` は、[合成](#合成)の関数の値の `e_reads` と `e_writes` である。
演算は、辺の名前が `WRITTEN` である辺の `declared_hints` を変えず、演算が生成した辺（辺の名前が `WRITTEN` でない辺）の `declared_hints` の `reads` と `writes` を `undefined` にする。
演算が生成した辺は、図に書いた宣言をもたないからである。


## 辺が動かすインスタンス

辺がインスタンスを動かすとは、辺の遷移が、Promotion のインスタンスを作るか、消すか、局所の図の辺に従って遷移させることである。
`moves` は、辺が動かすインスタンスを並べたものである。
Promotion は、promote の状態と局所の図を内部表現から取り除く。
Promotion の後の内部表現では、辞書である状態変数の名前も、辺が動かすインスタンスも、`moves` から分かる。
したがって、ドライバーは、大局の図を、局所の図のインスタンスの集まりとして扱える。

`moves` の1つの要素は、辺が動かすインスタンス1つについて、次のことを表す。

1. `path` の先頭の `dict` は、辞書である、大局の図の状態変数の名前である。`path` の2番目以降の要素の `dict` は、入れ子の Promotion の辞書である、1つ前の要素が指すインスタンスの状態変数の名前である。
2. `key` は、辺のイベントの値と遷移の前の状態変数の値から、インスタンスのキーを求める式である。
3. `src` と `dst` は、遷移の前と後のインスタンスの局所の状態の ID である。

例えば、`receipts` のキー `k` のインスタンスを作る辺 `arrive?k` の `moves` は、1つの要素 `{"path": [{"dict": "receipts", "key": ["fst k"]}], "src": undefined, "dst": "pending"}` をもつ。
この辺を、状態変数 `n` を `arrive!(n, 10)` で送信する図の辺と並行合成すると、合成した辺は受信変数をもたず、`key` は、送る式を受信変数 `k` に代入した `fst (n_2, 10)` になる（`n_2` は、`n` に接尾辞を付けた名前である）。

`moves` は次のように決まる。

1. 図に書いた辺の `moves` は空である。
2. Promotion が持ち上げた辺の `moves` の最初の要素は、局所の辺が動かすインスタンスを表す。2番目以降の要素は、局所の辺の `moves` の各要素の `path` の先頭に、その辞書とキーを加えたものである（`lift_one`）。
3. Promotion の sync で組み合わせた辺の `moves` は、組み合わせた辺の `moves` を、sync に書いた順に並べたものである（`combine`）。
4. 並行合成が作る辺の `moves` は、左の辺の `moves` と右の辺の `moves` をこの順に並べ、`path` の先頭の `dict` と `key` の識別子に、左右の図の接尾辞を付けたものである（`rename_moves`）。
5. 隠蔽と改名は、`moves` を変えない。


## 辺の名前

辺の名前（`EdgeName`）は、ビルドをまたいで1本の辺を指す値である。
図に書いた辺の名前（`WRITTEN`）は、スコープの経路（`scope`）と書かれた形（`src`・`labels`・`dst`）からなる。
スコープの経路は、その辺を囲む `<<promote>>` の複合状態の状態 ID を外側から順に並べたものである。
書かれた形の `src` は図に書いた遷移元の状態 ID（開始の辺では `[*]`）、`dst` は図に書いた遷移先の状態 ID（終端の辺では `[*]`）であり、`labels` は表現ごとのラベルを宣言の順に並べたもの（ラベルのない辺では空）である。
合成の演算が生成した辺の名前は、演算の関数（[合成](#合成)）が元の辺の名前から作る。
辺の名前の文字列とは、`EdgeName` の JSON の RFC 8785 の正規形の文字列である。
2つの辺の名前は、辺の名前の文字列が等しいとき、またそのときに限り等しい。
モデルの辺命名子が返す辺の名前は、辺の名前の文字列である。

辺の一時的な ID（`EdgeEphemeralID`）は、ツールが1回のビルドの中で辺の名前に一対一に振る不透明な値である。
名前に Ephemeral を含めるのは、ビルドをまたいで同じ辺を指す保証がないことを示すためである。
モデルの構成要素が受ける辺（`edge`）は辺の ID である。
辺の ID はビルドの外に出さない。
ビルドの外（JSON、差分テストでの表現どうしの対応づけ、ドライバーが書く辺の列。例：有界モデル検査ドライバーの `edges`）では、辺を辺の名前で指す。


## 合成

並行合成・Promotion・隠蔽・改名は、CSDF ツールが内部表現の上で行う演算である。
emit は、合成し終わった内部表現から1つのモデルを生成する。
したがって、各言語の glue は合成の処理をもたない。

各演算の仕様は、下の Isabelle の[理論](GLOSSARY_ja.md#理論の表記)の関数そのものである。
すなわち、各演算の事前条件は真であり、事後条件は「出力は関数の値に等しい」である。
関数の値の辺は、辺の一時的な ID の代わりに辺の名前をもつ（ID と名前の対応は[辺の名前](#辺の名前)で定める）。
関数は1つの表現について書いてあり、CSDF ツールは表現ごとに同じ関数を適用する。
関数が `Err` を返す入力では、CSDF ツールはエラーを返す。
同期するイベントの名前と隠すイベントの名前は、関数 `pattern_name` が返す名前であり、`pattern_name` は τ と ✓ のイベントパターンに名前を返さない。
したがって、`parallels` は、同期の集合によらず、τ の辺を片側だけで動かし、✓ を両側で同期させ（`m_ends`）、`hide` は、隠蔽の集合によらず、τ の辺と終端の辺を変えない。
同期の集合か隠蔽の集合の文字列が、どの入力の図でもフィールドをもたないイベントの名前でもチャネルの名前でもないとき、`parallels` と `hide` はエラーを返す（`known_names`）。
文字列 `tau` と `✓` もこの規則に従う。
例えば、図の `name` は `✓` を含まないので、csdfir が図から作った内部表現について、`✓` を同期の集合か隠蔽の集合に含む `parallels` と `hide`（csdfirparallel の `-sync` と csdfirhide の `-events`）はエラーを返す。
同じく、イベントパターンの名前とチャネルは `tau` でないので（[`SYNTAX_ja.md`](SYNTAX_ja.md#構文の条件) の条件1）、`tau` を含む `parallels` と `hide` はエラーを返す。

改名（`rename_events`）は、CSP の改名 `P[[a <- b]]` のうち、どの名前にも新しい名前をただ1つ与えるものである。
改名は、イベントの名前とチャネルの名前を、隠したイベントの名前も含めて変える。
改名は、すべての組を一斉に施すので、組 `a`・`b` と組 `b`・`a` は2つの名前を入れ替える。
改名は、2つのイベントを1つの名前に、または型が等しい2つのチャネルを1つの名前に変えてもよい。
このとき、2つのイベント（チャネル）は1つのイベント（チャネル）になる。
改名は、改名した図で、1つの名前がイベントとチャネルの両方を指すとき、または型が異なる2つのチャネルを指すとき、エラーを返す。
改名は、`hide` と同じく、辺の名前を変えない。

複数の図を合成する演算（並行合成・Promotion）では、すべての図のチャネルの名前と、フィールドをもたないイベント（隠したイベントを含む）の名前は1つの名前空間にある。
すなわち、異なる図の同じ名前は同じチャネル（イベント）を指す。
同じく、すべての図の型の名前は1つの型空間にあり、異なる図の同じ名前の型は同じ値の集合をもつ。
すべての図の DEFS の定数の名前は1つの名前空間にあり、異なる図の同じ名前の定数は等しい値をもつ（合成した図は1つの DEFS を共有する。[`DEFS_ja.md`](DEFS_ja.md)）。

演算の関数は、内部表現の次の型の上で定める。
型 `ist` は IST（[`INNER_SYNTAX_TREE_ja.md`](INNER_SYNTAX_TREE_ja.md)）であり、`ty` はフィールドと状態変数の型である。
`ist` の値は文字列を構文解析した構文木であり、式を評価した値でない。
例えば、`Send c v` の `v` は送る値の式の構文木であり、送る値は、emit したモデルが辺と事前状態ごとにその式を評価して求める（[`MODEL_ja.md`](MODEL_ja.md)）。

```isabelle
theory IR_Spec imports Main begin

(* 内部表現の型。1つの表現（Repr の1つの添字）について書く。演算は表現ごとに同じ関数で行う。
   型の引数 't は、ガード・事後条件・リテラル・送る値の式・constrain の値の位置の型である。
   演算は 't を IST（ist）にした内部表現の上で定め、表現の文字列の内部表現は 't を string にしたものである。 *)
type_synonym state_id = string
type_synonym var_name = string
type_synonym chan_name = string
(* 辞書の名前：<<promote>> の複合状態のタイトルに書いた名前。
   Promotion の時点では、辞書の名前は、親の状態がインスタンスを保持する状態変数の名前でもある。 *)
type_synonym dict_name = string

(* フィールドの型と状態変数の型。TyTuple は組み込み型 tuple、TyDict は組み込み型 dict である。 *)
datatype ty = TyName string | TyTuple ty ty | TyDict ty ty

(* 内部構文木（INNER_SYNTAX_TREE_ja.md）。Ident は識別子の種類と名前である。 *)
datatype ist =
    Opaque "part list"
  | Conj "ist list"
  | RecvVar string
  | PreVar string
  | PostVar string
  | Member ist string
  | Subscript ist ist
  | Fst ist                                      (* 組み込み関数 fst の適用 *)
  | Snd ist                                      (* 組み込み関数 snd の適用 *)
  | Tuple ist ist                                (* 組み込み関数 tuple の適用：2つの値の組 *)
  | AtLocal ist ist state_id                     (* 組み込み関数 atlocal の適用：辞書、キー、局所の状態 *)
  | Equal ist ist                                (* 組み込み関数 eq の適用 *)
  | Implies ist ist                              (* 組み込み関数 implies の適用：含意 *)
  | Absent ist ist                               (* 組み込み関数 absent の適用：辞書、キー *)
  | Conjoin "ist list"                           (* 組み込み関数 conjoin の適用：事後条件の連言 *)
  | RenameVars ist "(var_name × var_name) list"  (* 組み込み関数 renamevars の適用：事後条件、状態変数の改名 *)
  | KeepVars var_name ist ist                    (* 組み込み関数 keepvars の適用：状態変数の名前、事後の値、事前の値 *)
  | PutVars var_name ist ist ist state_id ist    (* 組み込み関数 putvars の適用：辞書の名前、事後の辞書、事前の辞書、キー、局所の状態、局所の事後条件 *)
  | RemoveVars var_name ist ist ist              (* 組み込み関数 removevars の適用：辞書の名前、事後の辞書、事前の辞書、キー *)
and part =
    Text string
  | ConstText string string                      (* 定数の出現：表現の文字列、同じ綴りの変数の名前 *)
  | BoundText string string                      (* 束縛変数の出現：表現の文字列、同じ綴りの変数の名前 *)
  | Sub ist

datatype 't event_pattern_t =
    EvName chan_name                 (* EVENT *)
  | Tau "'t event_pattern_t option"  (* TAU：original *)
  | Tick
  | Chan chan_name 't      (* CHAN：リテラル *)
  | Recv chan_name string  (* RECV：束縛する識別子 *)
  | Send chan_name 't      (* SEND：送る値の式 *)
type_synonym event_pattern = "ist event_pattern_t"

record state =
  st_name :: string
  st_parent :: "state_id option"
  st_vars :: "(var_name × ty) list"

(* 辺の名前（EdgeName）。 *)
datatype edge_name =
    Written "state_id list" string "string list" string  (* WRITTEN：scope、src、labels、dst *)
  | GeneralisedParallelSync edge_name edge_name          (* GENERALISED_PARALLEL_SYNC：left、right *)
  | GeneralisedParallelLeft edge_name state_id           (* GENERALISED_PARALLEL_LEFT：left、right_state *)
  | GeneralisedParallelRight state_id edge_name          (* GENERALISED_PARALLEL_RIGHT：left_state、right *)
  | PromotionLifted state_id edge_name                   (* PROMOTION_LIFTED：promote、local *)
  | PromotionSync "edge_name list"                       (* PROMOTION_SYNC：edges *)

(* 辺が動かすインスタンス1つ。mv_path は、インスタンスを保持する辞書とキーの式の組を、外側の辞書から順に並べたものである。
   mv_src と mv_dst は、辺の遷移の前と後のインスタンスの局所の状態であり、インスタンスがないとき None である。 *)
record 't move_t =
  mv_path :: "(dict_name × 't) list"
  mv_src :: "state_id option"
  mv_dst :: "state_id option"
type_synonym move = "ist move_t"

record 't edge_t =
  e_name :: edge_name
  e_src :: state_id
  e_dst :: state_id
  e_pattern :: "'t event_pattern_t"
  e_guard :: 't
  e_post :: 't
  e_reads :: "var_name list"   (* この表現のヒントの reads *)
  e_writes :: "var_name list"  (* この表現のヒントの writes *)
  e_moves :: "'t move_t list"  (* 動かすインスタンス。Promotion が生成した辺でないとき空 *)
type_synonym edge = "ist edge_t"

record 't start_edge_t =
  s_name :: edge_name
  s_dst :: state_id
  s_post :: 't
type_synonym start_edge = "ist start_edge_t"

record end_edge =
  t_name :: edge_name
  t_src :: state_id

record 't local_start_edge_t =
  ls_name :: edge_name
  ls_dst :: state_id
  ls_pattern :: "'t event_pattern_t"
  ls_guard :: 't
  ls_post :: 't
type_synonym local_start_edge = "ist local_start_edge_t"

record 't local_end_edge_t =
  le_name :: edge_name
  le_src :: state_id
  le_pattern :: "'t event_pattern_t"
  le_guard :: 't
type_synonym local_end_edge = "ist local_end_edge_t"

(* sync：チャネル名と、組み合わせる辞書の名前を書かれた順に並べたもの。 *)
type_synonym sync = "chan_name × dict_name list"

(* constrain の対象：書かれた形ごとに、局所の図の辺のイベントパターンと照合する。 *)
datatype 't constrain_form_t = CRecv chan_name string | CSend chan_name string | CLit chan_name 't | CEvent chan_name | CTau
type_synonym constrain_form = "ist constrain_form_t"

datatype 't local_model_t = Local
  (l_states: "(state_id × state) list")
  (l_channels: "(chan_name × ty) list")
  (l_starts: "'t local_start_edge_t list")
  (l_edges: "'t edge_t list")
  (l_ends: "'t local_end_edge_t list")
  (l_promotes: "(state_id × 't promote_t) list")
  (l_syncs: "sync list")
and 't promote_t = Promote
  (p_parent: state_id)
  (p_dict: dict_name)
  (p_id_param: string)
  (p_id_type: ty)
  (p_item_type: ty)
  (p_model: "'t local_model_t option")
  (p_constrains: "('t constrain_form_t × 't) list")
type_synonym local_model = "ist local_model_t"
type_synonym promote = "ist promote_t"

record 't model_t =
  m_states :: "(state_id × state) list"
  m_channels :: "(chan_name × ty) list"
  m_start :: "'t start_edge_t"
  m_edges :: "'t edge_t list"
  m_ends :: "end_edge list"
  m_promotes :: "(state_id × 't promote_t) list"
  m_syncs :: "sync list"
type_synonym model = "ist model_t"

(* 演算の結果：合成したモデルか、エラーの理由。 *)
datatype 'a result = Ok 'a | Err string

end
```

演算の関数は次のとおりである。

```isabelle
theory IR_Ops_Spec imports IR_Spec begin

(* 演算の仕様は関数そのものである。
   事前条件は真であり、事後条件は「出力はこの関数の値に等しい」である。
   関数の値の辺は、辺の一時的な ID の代わりに辺の名前をもつ。 *)

section ‹IST の書き換え›

(* IST の識別子（受信変数と事前・事後の状態変数）のそれぞれを、f が返す IST に置き換える。
   事後条件の組み込み関数がもつ状態変数の名前は識別子でないので変えない。 *)
fun map_ident :: "(ist ⇒ ist) ⇒ ist ⇒ ist" and map_ident_part :: "(ist ⇒ ist) ⇒ part ⇒ part" where
  "map_ident f (Opaque ps) = Opaque (map (map_ident_part f) ps)"
| "map_ident f (Conj gs) = Conj (map (map_ident f) gs)"
| "map_ident f (RecvVar n) = f (RecvVar n)"
| "map_ident f (PreVar n) = f (PreVar n)"
| "map_ident f (PostVar n) = f (PostVar n)"
| "map_ident f (Member e m) = Member (map_ident f e) m"
| "map_ident f (Subscript e i) = Subscript (map_ident f e) (map_ident f i)"
| "map_ident f (Fst e) = Fst (map_ident f e)"
| "map_ident f (Snd e) = Snd (map_ident f e)"
| "map_ident f (Tuple a b) = Tuple (map_ident f a) (map_ident f b)"
| "map_ident f (AtLocal d k s) = AtLocal (map_ident f d) (map_ident f k) s"
| "map_ident f (Equal a b) = Equal (map_ident f a) (map_ident f b)"
| "map_ident f (Implies a b) = Implies (map_ident f a) (map_ident f b)"
| "map_ident f (Absent d k) = Absent (map_ident f d) (map_ident f k)"
| "map_ident f (Conjoin ps) = Conjoin (map (map_ident f) ps)"
| "map_ident f (RenameVars p m) = RenameVars (map_ident f p) m"
| "map_ident f (KeepVars v a b) = KeepVars v (map_ident f a) (map_ident f b)"
| "map_ident f (PutVars d a b k s p) = PutVars d (map_ident f a) (map_ident f b) (map_ident f k) s (map_ident f p)"
| "map_ident f (RemoveVars d a b k) = RemoveVars d (map_ident f a) (map_ident f b) (map_ident f k)"
| "map_ident_part f (Text s) = Text s"
| "map_ident_part f (ConstText t n) = ConstText t n"
| "map_ident_part f (BoundText t n) = BoundText t n"
| "map_ident_part f (Sub e) = Sub (map_ident f e)"

(* イベントパターンの中の式を ex で、受信する識別子を bd で置き換える。 *)
fun map_pattern :: "(ist ⇒ ist) ⇒ (string ⇒ string) ⇒ event_pattern ⇒ event_pattern" where
  "map_pattern ex bd (Tau (Some e)) = Tau (Some (map_pattern ex bd e))"
| "map_pattern ex bd (Chan c l) = Chan c (ex l)"
| "map_pattern ex bd (Recv c x) = Recv c (bd x)"
| "map_pattern ex bd (Send c v) = Send c (ex v)"
| "map_pattern ex bd e = e"

(* 状態変数と受信変数の名前に接尾辞を付ける。並行合成は2つの図の識別子をこれで分ける。 *)
definition rename :: "string ⇒ ist ⇒ ist" where
  "rename x = map_ident (λi. case i of RecvVar n ⇒ RecvVar (n @ x)
                                      | PreVar n ⇒ PreVar (n @ x) | PostVar n ⇒ PostVar (n @ x))"

(* 受信変数の名前に接尾辞を付ける。状態変数は変えない。sync は組み合わせる辺の識別子をこれで分ける。 *)
definition rename_recv_vars :: "string ⇒ ist ⇒ ist" where
  "rename_recv_vars x = map_ident (λi. case i of RecvVar n ⇒ RecvVar (n @ x) | _ ⇒ i)"

(* 受信変数を、σ がその名前に与える IST に同時に置き換える。 *)
definition substs :: "(string × ist) list ⇒ ist ⇒ ist" where
  "substs σ = map_ident (λi. case i of RecvVar m ⇒ (case map_of σ m of Some t ⇒ t | None ⇒ i) | _ ⇒ i)"

(* 置き換え σ の後に置き換え τ を施す置き換え。 *)
definition then_substs :: "(string × ist) list ⇒ (string × ist) list ⇒ (string × ist) list" where
  "then_substs σ τ = map (λ(n, t). (n, substs τ t)) σ @ τ"

(* イベントパターンの中の式の受信変数を置き換える。受信する識別子は変えない。 *)
definition substs_pattern :: "(string × ist) list ⇒ event_pattern ⇒ event_pattern" where
  "substs_pattern σ = map_pattern (substs σ) id"

definition rename_pattern :: "string ⇒ event_pattern ⇒ event_pattern" where
  "rename_pattern x = map_pattern (rename x) (λn. n @ x)"

definition rename_recv_vars_pattern :: "string ⇒ event_pattern ⇒ event_pattern" where
  "rename_recv_vars_pattern x = map_pattern (rename_recv_vars x) (λn. n @ x)"

(* イベントパターンの受信変数：受信する識別子。 *)
fun recv_vars_of :: "event_pattern ⇒ string list" where
  "recv_vars_of (Tau (Some e)) = recv_vars_of e"
| "recv_vars_of (Recv c x) = [x]"
| "recv_vars_of e = []"

(* 自然数の10進の表記。 *)
fun digits :: "nat ⇒ string" where
  "digits n = (if n < 10 then [char_of (48 + n)] else digits (n div 10) @ [char_of (48 + n mod 10)])"

(* 状態変数 v が事前の値を保つ事後条件。 *)
definition keep_var :: "var_name ⇒ ist" where
  "keep_var v = KeepVars v (PostVar v) (PreVar v)"

(* 状態 ID の状態の状態変数の名前。 *)
definition state_vars :: "(state_id × state) list ⇒ state_id ⇒ var_name list" where
  "state_vars sts i = (case map_of sts i of Some st ⇒ map fst (st_vars st) | None ⇒ [])"

definition conj :: "ist list ⇒ ist" where
  "conj gs = Conj gs"

section ‹並行合成›

(* イベントパターンの名前：同期の判定に使う。tau と ✓ は名前をもたない。 *)
fun pattern_name :: "event_pattern ⇒ chan_name option" where
  "pattern_name (EvName n) = Some n"
| "pattern_name (Chan c _) = Some c"
| "pattern_name (Recv c _) = Some c"
| "pattern_name (Send c _) = Some c"
| "pattern_name _ = None"

(* イベントパターンのフィールドの .・!・? の後ろ（リテラル・式・識別子）の IST。 *)
fun pattern_value :: "event_pattern ⇒ ist option" where
  "pattern_value (Chan c l) = Some l"
| "pattern_value (Send c v) = Some v"
| "pattern_value (Recv c x) = Some (RecvVar x)"
| "pattern_value _ = None"

(* 同期する2つのイベントパターンの単一化。結果は、イベントパターン、加えるガード、左右の受信変数の置き換えである。
   2つのイベントパターンが束縛する識別子は互いに異なるとする（呼び出す側が接尾辞で分ける）。 *)
fun unify :: "event_pattern ⇒ event_pattern ⇒ (event_pattern × ist list × (string × ist) list × (string × ist) list) option" where
  "unify (EvName a) (EvName b) = (if a = b then Some (EvName a, [], [], []) else None)"
| "unify (Chan c l) (Chan d m) = (if c = d then Some (Chan c l, [Equal l m], [], []) else None)"
| "unify (Chan c l) (Send d v) = (if c = d then Some (Chan c l, [Equal l v], [], []) else None)"
| "unify (Send c v) (Chan d l) = (if c = d then Some (Chan d l, [Equal v l], [], []) else None)"
| "unify (Send c v) (Send d w) = (if c = d then Some (Send c v, [Equal v w], [], []) else None)"
| "unify (Recv c x) (Chan d l) = (if c = d then Some (Chan d l, [], [(x, l)], []) else None)"
| "unify (Chan c l) (Recv d y) = (if c = d then Some (Chan c l, [], [], [(y, l)])  else None)"
| "unify (Recv c x) (Send d v) = (if c = d then Some (Send d v, [], [(x, v)], []) else None)"
| "unify (Send c v) (Recv d y) = (if c = d then Some (Send c v, [], [], [(y, v)]) else None)"
| "unify (Recv c x) (Recv d y) = (if c = d then Some (Recv c x, [], [], [(y, RecvVar x)]) else None)"
| "unify _ _ = None"

(* 状態 ID の _ を _u に置き換える。結果は __ を含まない。 *)
fun esc :: "string ⇒ string" where
  "esc [] = []"
| "esc (c # s) = (if c = CHR ''_'' then CHR ''_'' # CHR ''u'' # esc s else c # esc s)"

(* 2つの状態 ID から、積の状態の状態 ID を作る。__ は2つの ID の区切りにだけ現れるので、異なる組からは異なる ID ができる。 *)
definition pair_id :: "string ⇒ string ⇒ string" where
  "pair_id a b = esc a @ ''__'' @ esc b"

definition pair_state :: "state ⇒ state ⇒ state" where
  "pair_state a b = ⦇st_name = ''('' @ st_name a @ '', '' @ st_name b @ '')'', st_parent = None,
     st_vars = map (λ(v, t). (v @ ''_1'', t)) (st_vars a) @ map (λ(v, t). (v @ ''_2'', t)) (st_vars b)⦈"

definition rename_hint :: "string ⇒ var_name list ⇒ var_name list" where
  "rename_hint x h = map (λv. v @ x) h"

(* 辺が動かすインスタンスのキーの式を、f が返す式に置き換える。 *)
definition map_moves :: "(ist ⇒ ist) ⇒ move list ⇒ move list" where
  "map_moves f vs = map (λv. v⦇mv_path := map (λ(d, k). (d, f k)) (mv_path v)⦈) vs"

(* 並行合成の一方の図の辺が動かすインスタンスについて、キーの式の識別子と、最も外側の辞書の名前に接尾辞 x を付ける。
   内側の辞書は、状態変数でなくインスタンスのメンバーなので、名前を変えない。 *)
definition rename_moves :: "string ⇒ move list ⇒ move list" where
  "rename_moves x vs = map (λv. v⦇mv_path := (case mv_path v of [] ⇒ [] | (d, k) # ps ⇒ (d @ x, k) # ps)⦈) (map_moves (rename x) vs)"

(* 並行合成の一方の図の事後条件：識別子に接尾辞 x を付け、事後状態の状態変数 vs を積の状態の状態変数に改名する。 *)
definition side :: "string ⇒ var_name list ⇒ ist ⇒ ist" where
  "side x vs p = RenameVars (rename x p) [(v, v @ x). v ← vs]"

(* 同期する2本の辺から1本の辺を作る。sl と sr は左右の図の状態である。 *)
definition sync_edge :: "(state_id × state) list ⇒ (state_id × state) list ⇒ edge ⇒ edge ⇒ edge option" where
  "sync_edge sl sr a b = (case unify (rename_pattern ''_1'' (e_pattern a)) (rename_pattern ''_2'' (e_pattern b)) of
     None ⇒ None
   | Some (ev, extra, σa, σb) ⇒ Some ⦇e_name = GeneralisedParallelSync (e_name a) (e_name b),
       e_src = pair_id (e_src a) (e_src b), e_dst = pair_id (e_dst a) (e_dst b), e_pattern = ev,
       e_guard = conj ([substs σa (rename ''_1'' (e_guard a)), substs σb (rename ''_2'' (e_guard b))] @ extra),
       e_post = Conjoin [substs σa (side ''_1'' (state_vars sl (e_dst a)) (e_post a)),
                         substs σb (side ''_2'' (state_vars sr (e_dst b)) (e_post b))],
       e_reads = rename_hint ''_1'' (e_reads a) @ rename_hint ''_2'' (e_reads b),
       e_writes = rename_hint ''_1'' (e_writes a) @ rename_hint ''_2'' (e_writes b),
       e_moves = map_moves (substs σa) (rename_moves ''_1'' (e_moves a)) @ map_moves (substs σb) (rename_moves ''_2'' (e_moves b))⦈)"

(* 同期しない左の辺：右の各状態で動き、右の状態変数は変えない。 *)
definition left_edge :: "(state_id × state) list ⇒ edge ⇒ state_id × state ⇒ edge" where
  "left_edge sl a r = ⦇e_name = GeneralisedParallelLeft (e_name a) (fst r),
       e_src = pair_id (e_src a) (fst r), e_dst = pair_id (e_dst a) (fst r),
       e_pattern = rename_pattern ''_1'' (e_pattern a),
       e_guard = rename ''_1'' (e_guard a),
       e_post = Conjoin (side ''_1'' (state_vars sl (e_dst a)) (e_post a) # map (λ(v, _). keep_var (v @ ''_2'')) (st_vars (snd r))),
       e_reads = rename_hint ''_1'' (e_reads a), e_writes = rename_hint ''_1'' (e_writes a),
       e_moves = rename_moves ''_1'' (e_moves a)⦈"

definition right_edge :: "(state_id × state) list ⇒ state_id × state ⇒ edge ⇒ edge" where
  "right_edge sr l b = ⦇e_name = GeneralisedParallelRight (fst l) (e_name b),
       e_src = pair_id (fst l) (e_src b), e_dst = pair_id (fst l) (e_dst b),
       e_pattern = rename_pattern ''_2'' (e_pattern b),
       e_guard = rename ''_2'' (e_guard b),
       e_post = Conjoin (map (λ(v, _). keep_var (v @ ''_1'')) (st_vars (snd l)) @ [side ''_2'' (state_vars sr (e_dst b)) (e_post b)]),
       e_reads = rename_hint ''_2'' (e_reads b), e_writes = rename_hint ''_2'' (e_writes b),
       e_moves = rename_moves ''_2'' (e_moves b)⦈"

definition synced :: "chan_name list ⇒ edge ⇒ bool" where
  "synced S e ⟷ (case pattern_name (e_pattern e) of Some n ⇒ n ∈ set S | None ⇒ False)"

(* 同じ名前のチャネルの型が等しいとき真：並行合成と Promotion は、偽のとき Err を返す。 *)
definition channels_agree :: "(chan_name × ty) list ⇒ (chan_name × ty) list ⇒ bool" where
  "channels_agree cs ds ⟷ (∀(c, t) ∈ set cs. ∀(d, u) ∈ set ds. c = d ⟶ t = u)"

definition merge_channels :: "(chan_name × ty) list ⇒ (chan_name × ty) list ⇒ (chan_name × ty) list" where
  "merge_channels cs ds = cs @ filter (λ(d, _). d ∉ fst ` set cs) ds"

(* イベントパターンのうち、フィールドをもたないイベントパターンの名前。 *)
definition names_of :: "event_pattern list ⇒ chan_name list" where
  "names_of evs = concat (map (λev. case ev of EvName n ⇒ [n] | _ ⇒ []) evs)"

(* 図の辺のイベントパターンのうち、フィールドをもたないイベントパターンの名前。 *)
definition plain_names :: "model ⇒ chan_name list" where
  "plain_names m = names_of (map e_pattern (m_edges m))"

(* tau の元のイベントパターンをたどった、イベントパターンの中身。 *)
fun inner_pattern :: "event_pattern ⇒ event_pattern" where
  "inner_pattern (Tau (Some e)) = inner_pattern e"
| "inner_pattern e = e"

(* 図の辺のイベントパターンとその元のイベントパターンのうち、フィールドをもたないイベントパターンの名前。 *)
definition event_names :: "model ⇒ chan_name list" where
  "event_names m = names_of (map (inner_pattern ∘ e_pattern) (m_edges m))"

(* 同期集合と隠蔽集合の名前を照合する、図の名前：フィールドをもたないイベントパターンの名前と、チャネルの名前。 *)
definition known_names :: "model ⇒ chan_name list" where
  "known_names m = plain_names m @ map fst (m_channels m)"

(* 一方の図のフィールドをもたないイベントパターン（元のイベントパターンを含む）と、他方の図のチャネルとが、名前を共有するとき真。
   同期するか否かによらない。合成した図で、1つの名前がイベントパターンとチャネルの両方を指すからである。 *)
definition names_clash :: "model ⇒ model ⇒ bool" where
  "names_clash L R ⟷ (∃n ∈ set (event_names L). n ∈ fst ` set (m_channels R)) ∨
                         (∃n ∈ set (event_names R). n ∈ fst ` set (m_channels L))"

section ‹名前の捕獲›

(* IST に現れる名前の種類：受信変数、事前の状態変数、事後の状態変数、定数、束縛変数。 *)
datatype name_kind = NRecv | NPre | NPost | NConst | NBound

(* IST に現れる名前の、種類と、名前と、それを囲む式が同じ名前の束縛変数をもつか否か。
   3つ目が真の名前を render が書くと、書いた名前は、囲む式の束縛変数を指しうる。 *)
fun names :: "ist ⇒ (name_kind × string × bool) list"
  and part_names :: "string list ⇒ part ⇒ (name_kind × string × bool) list" where
  "names (Opaque ps) = concat (map (part_names (concat (map (λp. case p of BoundText t n ⇒ [n] | _ ⇒ []) ps))) ps)"
| "names (Conj gs) = concat (map names gs)"
| "names (RecvVar n) = [(NRecv, n, False)]"
| "names (PreVar n) = [(NPre, n, False)]"
| "names (PostVar n) = [(NPost, n, False)]"
| "names (Member e m) = names e"
| "names (Subscript e i) = names e @ names i"
| "names (Fst e) = names e"
| "names (Snd e) = names e"
| "names (Tuple a b) = names a @ names b"
| "names (AtLocal d k s) = names d @ names k"
| "names (Equal a b) = names a @ names b"
| "names (Implies a b) = names a @ names b"
| "names (Absent d k) = names d @ names k"
| "names (Conjoin ps) = concat (map names ps)"
| "names (RenameVars p m) = names p"
| "names (KeepVars v a b) = names a @ names b"
| "names (PutVars d a b k s p) = names a @ names b @ names k @ names p"
| "names (RemoveVars d a b k) = names a @ names b @ names k"
| "part_names B (Text s) = []"
| "part_names B (ConstText t n) = [(NConst, n, False)]"
| "part_names B (BoundText t n) = [(NBound, n, False)]"
| "part_names B (Sub e) = map (λ(k, n, c). (k, n, c ∨ n ∈ set B)) (names e)"

(* 組み込み関数の名前。 *)
definition builtin_names :: "string list" where
  "builtin_names = [''fst'', ''snd'', ''tuple'', ''atlocal'', ''eq'', ''implies'', ''absent'',
                    ''conjoin'', ''renamevars'', ''keepvars'', ''putvars'', ''removevars'']"

(* 状態変数 vs を読める場所の式に現れる名前 us に、改名できない名前どうしの捕獲があるとき真：
   状態変数か定数が束縛変数に捕獲されるか、定数か組み込み関数が状態変数に捕獲される。 *)
definition captured :: "var_name list ⇒ (name_kind × string × bool) list ⇒ bool" where
  "captured vs us ⟷ list_ex (λ(k, n, c). k ≠ NRecv ∧ c ∨ k = NConst ∧ n ∈ set vs) us ∨ list_ex (λv. v ∈ set builtin_names) vs"

(* 辺の式に現れる名前と、辺の式が読める状態変数。 *)
definition edge_names :: "edge ⇒ (name_kind × string × bool) list" where
  "edge_names e = names (e_guard e) @ names (e_post e) @ (case pattern_value (inner_pattern (e_pattern e)) of Some v ⇒ names v | None ⇒ [])"

definition edge_vars :: "(state_id × state) list ⇒ edge ⇒ var_name list" where
  "edge_vars sts e = state_vars sts (e_src e) @ state_vars sts (e_dst e)"

(* used にない名前：x_1, x_2, … のうち最初のもの。候補は used の長さより1つ多いので、必ず見つかる。 *)
definition fresh :: "string list ⇒ string ⇒ string" where
  "fresh used x = hd (filter (λy. y ∉ set used) (map (λi. x @ ''_'' @ digits i) [1..<length used + 2]))"

(* 辺の受信変数が、定数か組み込み関数か事前の状態変数を捕獲するか、束縛変数に捕獲されるとき、受信変数を、辺で使われていない名前に改める。 *)
definition avoid_capture :: "(state_id × state) list ⇒ edge ⇒ edge" where
  "avoid_capture sts e = (case recv_vars_of (e_pattern e) of [] ⇒ e | x # _ ⇒
     let us = edge_names e in
     if x ∉ set builtin_names ∧ ¬ list_ex (λ(k, n, c). n = x ∧ (k = NConst ∨ k = NPre ∨ c)) us then e
     else let y = fresh (builtin_names @ map (λ(k, n, c). n) us @ edge_vars sts e) x;
              s = substs [(x, RecvVar y)] in
       e⦇e_pattern := map_pattern s (λ_. y) (e_pattern e), e_guard := s (e_guard e), e_post := s (e_post e),
         e_moves := map_moves s (e_moves e)⦈)"

section ‹並行合成した図›

(* 2つの図の並行合成の、名前の捕獲を避ける前の図。 *)
definition product :: "chan_name list ⇒ model ⇒ model ⇒ model" where
  "product S L R = ⦇m_states = [(pair_id (fst a) (fst b), pair_state (snd a) (snd b)). a ← m_states L, b ← m_states R],
    m_channels = merge_channels (m_channels L) (m_channels R),
    m_start = ⦇s_name = GeneralisedParallelSync (s_name (m_start L)) (s_name (m_start R)),
      s_dst = pair_id (s_dst (m_start L)) (s_dst (m_start R)),
      s_post = Conjoin [side ''_1'' (state_vars (m_states L) (s_dst (m_start L))) (s_post (m_start L)),
                        side ''_2'' (state_vars (m_states R) (s_dst (m_start R))) (s_post (m_start R))]⦈,
    m_edges = [e. a ← m_edges L, b ← m_edges R, synced S a, synced S b, e ← (case sync_edge (m_states L) (m_states R) a b of Some e ⇒ [e] | None ⇒ [])]
      @ [left_edge (m_states L) a r. a ← m_edges L, ¬ synced S a, r ← m_states R]
      @ [right_edge (m_states R) l b. l ← m_states L, b ← m_edges R, ¬ synced S b],
    m_ends = [⦇t_name = GeneralisedParallelSync (t_name a) (t_name b), t_src = pair_id (t_src a) (t_src b)⦈. a ← m_ends L, b ← m_ends R],
    m_promotes = [],
    m_syncs = m_syncs L @ m_syncs R⦈"

definition parallel :: "chan_name list ⇒ model ⇒ model ⇒ model result" where
  "parallel S L R = (
     let P = product S L R in
     if m_promotes L ≠ [] ∨ m_promotes R ≠ [] then Err ''Promotion before parallel composition''
     else if ¬ channels_agree (m_channels L) (m_channels R) then Err ''channel type mismatch''
     else if names_clash L R then Err ''an event and a channel share a name''
     else if (∃a ∈ set (m_edges L). ∃b ∈ set (m_edges R). synced S a ∧ synced S b ∧
                pattern_name (e_pattern a) = pattern_name (e_pattern b) ∧ unify (e_pattern a) (e_pattern b) = None)
       then Err ''an event and a channel share a name''
     else if captured (state_vars (m_states P) (s_dst (m_start P))) (names (s_post (m_start P))) ∨
             list_ex (λe. captured (edge_vars (m_states P) e) (edge_names e)) (m_edges P)
       then Err ''a name is captured''
     else Ok (P⦇m_edges := map (avoid_capture (m_states P)) (m_edges P)⦈))"

(* 1つ以上の図の並行合成：同じ同期集合で左から順に畳み込む。
   parallels は、同期集合のどれかの名前が、どの図の known_names にもないとき、Err を返す。畳み込む途中の2つの図が名前をもたなくてもよい。 *)
fun parallel_fold :: "chan_name list ⇒ model ⇒ model list ⇒ model result" where
  "parallel_fold S m [] = Ok m"
| "parallel_fold S m (r # rs) = (case parallel S m r of Ok m' ⇒ parallel_fold S m' rs | Err e ⇒ Err e)"

definition parallels :: "chan_name list ⇒ model ⇒ model list ⇒ model result" where
  "parallels S m rs = (if list_ex (λn. ¬ list_ex (λx. n ∈ set (known_names x)) (m # rs)) S
     then Err ''a synced name is neither an event nor a channel'' else parallel_fold S m rs)"

section ‹隠蔽›

definition hide_pattern :: "chan_name list ⇒ event_pattern ⇒ event_pattern" where
  "hide_pattern H e = (case pattern_name e of Some n ⇒ if n ∈ set H then Tau (Some e) else e | None ⇒ e)"

definition hide :: "chan_name list ⇒ model ⇒ model result" where
  "hide H m = (if m_promotes m ≠ [] then Err ''Promotion before hiding''
     else if ¬ list_all (λn. n ∈ set (known_names m)) H then Err ''a hidden name is neither an event nor a channel''
     else Ok (m⦇m_edges := map (λe. e⦇e_pattern := hide_pattern H (e_pattern e)⦈) (m_edges m)⦈))"

section ‹改名›

(* 図の構文の name であり、tau でない文字列。 *)
definition is_name :: "string ⇒ bool" where
  "is_name n ⟷ (let letters = ''abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ_'' in
     n ≠ [] ∧ hd n ∈ set letters ∧ set n ⊆ set (letters @ ''0123456789'') ∧ n ≠ ''tau'')"

(* 古い名前と新しい名前の組のリスト R による、名前 n の新しい名前。R が古い名前としてもたない名前は変わらない。 *)
definition new_name :: "(chan_name × chan_name) list ⇒ chan_name ⇒ chan_name" where
  "new_name R n = (case map_of R n of Some n' ⇒ n' | None ⇒ n)"

fun rename_event :: "(chan_name × chan_name) list ⇒ event_pattern ⇒ event_pattern" where
  "rename_event R (EvName n) = EvName (new_name R n)"
| "rename_event R (Chan c l) = Chan (new_name R c) l"
| "rename_event R (Recv c x) = Recv (new_name R c) x"
| "rename_event R (Send c v) = Send (new_name R c) v"
| "rename_event R (Tau (Some e)) = Tau (Some (rename_event R e))"
| "rename_event R e = e"

(* イベントとチャネルの名前を、R の組のとおりに一斉に変える。 *)
definition rename_events :: "(chan_name × chan_name) list ⇒ model ⇒ model result" where
  "rename_events R m = (
     let chs = remdups (map (λ(c, t). (new_name R c, t)) (m_channels m));
         m' = m⦇m_channels := chs, m_edges := map (λe. e⦇e_pattern := rename_event R (e_pattern e)⦈) (m_edges m)⦈ in
     if m_promotes m ≠ [] then Err ''Promotion before renaming''
     else if ¬ distinct (map fst R) then Err ''a name is renamed twice''
     else if ¬ list_all (λ(a, b). a ∈ set (event_names m) ∪ fst ` set (m_channels m)) R
       then Err ''a renamed name is neither an event nor a channel''
     else if ¬ list_all (λ(a, b). is_name b) R then Err ''a new name is not a name''
     else if ¬ channels_agree chs chs then Err ''channel type mismatch''
     else if list_ex (λn. n ∈ fst ` set chs) (event_names m') then Err ''an event and a channel share a name''
     else Ok m')"

section ‹Promotion›

(* 局所の図の式の状態変数 x を、辞書 d をキーの式 k で引いた値の2つ目の値（インスタンスの状態変数のレコード）のメンバー x に置き換える。
   置き換えた式を、局所の図の式のインスタンスの式という。 *)
definition localize :: "var_name ⇒ ist ⇒ ist ⇒ ist" where
  "localize d k = map_ident (λi. case i of PreVar n ⇒ Member (Snd (Subscript (PreVar d) k)) n
                                         | PostVar n ⇒ Member (Snd (Subscript (PostVar d) k)) n | _ ⇒ i)"

(* 局所の図のイベントパターンの式を、辞書 d のキー k のインスタンスの式にする。 *)
definition localize_pattern :: "var_name ⇒ ist ⇒ event_pattern ⇒ event_pattern" where
  "localize_pattern d k = map_pattern (localize d k) id"

(* 辞書 d のキー k のインスタンスを、局所の状態 s と、局所の事後条件 p の事後状態にする事後条件。 *)
definition put_inst :: "var_name ⇒ ist ⇒ state_id ⇒ ist ⇒ ist" where
  "put_inst d k s p = PutVars d (PostVar d) (PreVar d) k s (localize d k p)"

(* 辞書 d のキー k のインスタンスを消す事後条件。 *)
definition remove_inst :: "var_name ⇒ ist ⇒ ist" where
  "remove_inst d k = RemoveVars d (PostVar d) (PreVar d) k"

(* 局所の図のイベントパターンを、辞書 d の大局の図のイベントパターンにする。持ち上げたイベントパターンは、識別子 k に大局の値を受信する。
   チャネルは、局所の図のイベントパターンの名前であり、元のイベントパターンをもたない tau では辞書の名前である。
   局所で隠蔽したイベントパターンは、元のイベントパターンを持ち上げたものを元のイベントパターンにもつ tau になる。
   局所の図は ✓ をもたない（promote_core がエラーにする）。 *)
fun lift_pattern :: "dict_name ⇒ string ⇒ event_pattern ⇒ event_pattern" where
  "lift_pattern d k (Tau None) = Tau (Some (Recv d k))"
| "lift_pattern d k (Tau (Some e)) = Tau (Some (lift_pattern d k e))"
| "lift_pattern d k e = (case pattern_name e of Some c ⇒ Recv c k | None ⇒ e)"

(* 大局の値 w からキーを読む式。局所の図のイベントパターン e が値をもつとき、大局の値はキーと局所の値の組であり、もたないとき、大局の値はキーである。 *)
definition lift_key :: "ist ⇒ event_pattern ⇒ ist" where
  "lift_key w e = (if pattern_value (inner_pattern e) = None then w else Fst w)"

(* 大局の値 w の第2要素から局所の値を読む、局所の受信変数の置き換えと加えるガード。
   局所の受信変数は第2要素に置き換わり、送る値とリテラルは第2要素に等しいというガードになる。loc は局所の式をインスタンスの式にする。 *)
fun lift_value :: "(ist ⇒ ist) ⇒ ist ⇒ event_pattern ⇒ (string × ist) list × ist list" where
  "lift_value loc w (Tau (Some e)) = lift_value loc w e"
| "lift_value loc w (Recv c x) = ([(x, Snd w)], [])"
| "lift_value loc w (Send c v) = ([], [Equal (Snd w) (loc v)])"
| "lift_value loc w (Chan c l) = ([], [Equal (Snd w) (loc l)])"
| "lift_value loc w e = ([], [])"

(* constrain の照合：局所の図のイベントパターン e に constrain (f, g) が掛かるとき、持ち上げた辺に加えるガードを返す。
   ? と ! はチャネルと向きで照合し、識別子を受信した値または送る値に置き換える。
   リテラルはチャネルで照合し、辺の値がリテラルに等しいときに限り g を課す。loc は局所の式をインスタンスの式にする。
   値をもたないイベントパターンの名前はその名前のイベントパターンに、tau は内部イベントに照合する。
   κ は、ガードが読める promote の ID の引数名を、それぞれの辞書のキーの式に置き換える。
   ? と ! の識別子の置き換えと同時に施すので、識別子が ID の引数名に等しいとき、ガードのその名前は識別子を指す。 *)
fun constrain_guard :: "(ist ⇒ ist) ⇒ (string × ist) list ⇒ constrain_form ⇒ ist ⇒ event_pattern ⇒ ist option" where
  "constrain_guard loc κ (CRecv c q) g (Recv d x) = (if c = d then Some (substs ((q, loc (RecvVar x)) # κ) g) else None)"
| "constrain_guard loc κ (CSend c q) g (Send d v) = (if c = d then Some (substs ((q, loc v) # κ) g) else None)"
| "constrain_guard loc κ (CLit c l) g e = (case (pattern_name e, pattern_value e) of
     (Some d, Some w) ⇒ if c = d then Some (Implies (Equal (loc w) l) (substs κ g)) else None | _ ⇒ None)"
| "constrain_guard loc κ (CEvent c) g (EvName d) = (if c = d then Some (substs κ g) else None)"
| "constrain_guard loc κ CTau g (Tau t) = Some (substs κ g)"
| "constrain_guard loc κ f g e = None"

(* constrain の形 f が照合するイベントの名前と、f が値に付ける識別子。tau は、名前をもたない。 *)
fun form_name :: "constrain_form ⇒ chan_name option" where
  "form_name (CRecv c q) = Some c"
| "form_name (CSend c q) = Some c"
| "form_name (CLit c l) = Some c"
| "form_name (CEvent c) = Some c"
| "form_name CTau = None"

fun form_arg :: "constrain_form ⇒ string list" where
  "form_arg (CRecv c q) = [q]"
| "form_arg (CSend c q) = [q]"
| "form_arg f = []"

(* 辞書ごとの ID の引数名 xs を、辞書ごとのキー ks に対応させる。ks にキーが含まれない辞書の引数名は除く。 *)
definition key_names :: "(dict_name × string) list ⇒ (dict_name × 'k) list ⇒ (string × 'k) list" where
  "key_names xs ks = concat [(case map_of ks d of Some k ⇒ [(x, k)] | None ⇒ []). (d, x) ← xs]"

(* Promotion で生成する辺の、持ち上げる前の形。 *)
record gen_edge =
  g_local :: event_pattern  (* 局所の図のイベントパターン *)
  g_key :: string           (* 大局の値を受信する識別子：promote の ID の引数名 *)
  g_dict :: var_name        (* 書き換える辞書の状態変数 *)
  g_src :: state_id         (* 親の状態 *)
  g_at :: "(dict_name × ist) list ⇒ ist ⇒ (string × ist) list ⇒ ist list ⇒ edge"
    (* 同時に動かす辞書ごとのキーの式、この辺のキーの式、局所の受信変数の置き換え、加えるガードから辺を作る関数。
       辺のイベントパターンは局所の図のイベントパターンであり、辺はフレーム（変えない状態変数）を加える前の形である *)

(* 局所の図の辺の1本を、持ち上げる前の形にする。cons は dict_constrains が返す辞書の constrain である。
   pre はキーの式を受けて局所の状態についての条件を、post はキーの式と局所の受信変数の置き換えを受けて事後条件を返す。
   g_at は、局所の式の受信変数を置き換えてから、局所の式をインスタンスの式にする。
   keeps は、局所の辺がインスタンスの局所の状態も局所の状態変数も変えないとき真である。
   ms は、局所の辺が動かすインスタンスであり、mv_path が空のものは、辞書 d のインスタンスそのものである。
   ヒント：持ち上げた辺は、辞書 d と、掛かる constrain のガードに現れる事前の状態変数を読み、keeps でないとき辞書 d を書く。 *)
definition lift_one :: "state_id ⇒ promote ⇒ (string × (dict_name × string) list × constrain_form × ist) list ⇒ edge_name ⇒ event_pattern ⇒ ist
    ⇒ (ist ⇒ ist) ⇒ (ist ⇒ (string × ist) list ⇒ ist) ⇒ bool ⇒ move list ⇒ gen_edge" where
  "lift_one j p cons n ev g pre post keeps ms = (
     let d = p_dict p;
         at = (λks κ σ gs.
           let loc = (λt. localize d κ (substs σ t));
               cs = concat [(case constrain_guard loc ((a, κ) # key_names xs ks) f c ev of Some c' ⇒ [c'] | None ⇒ []). (a, xs, f, c) ← cons] in
           ⦇e_name = PromotionLifted j n, e_src = p_parent p, e_dst = p_parent p, e_pattern = ev,
            e_guard = conj ([pre κ, loc g] @ gs @ cs),
            e_post = post κ σ,
            e_reads = d # [v. c ← cs, (k, v, _) ← names c, k = NPre], e_writes = (if keeps then [] else [d]),
            e_moves = map (λv. v⦇mv_path := (d, κ) # mv_path v⦈) (map_moves loc ms)⦈) in
     ⦇g_local = ev, g_key = p_id_param p, g_dict = d, g_src = p_parent p, g_at = at⦈)"

(* sync で組み合わせない辺を持ち上げる。持ち上げた辺は識別子 g_key に大局の値を受信し、キーと局所の値をそこから読む。 *)
definition lift_plain :: "gen_edge ⇒ edge" where
  "lift_plain g = (
     let w = RecvVar (g_key g); e = g_local g; κ = lift_key w e in
     (case lift_value (localize (g_dict g) κ) w e of
       (σ, gs) ⇒ (g_at g [] κ σ gs)⦇e_pattern := lift_pattern (g_dict g) (g_key g) e⦈))"

(* promote の状態 j の辞書に、局所の図 L の辺を持ち上げる前の形にする。cons は辞書の constrain である。 *)
definition lift_local :: "state_id ⇒ promote ⇒ (string × (dict_name × string) list × constrain_form × ist) list ⇒ local_model ⇒ gen_edge list" where
  "lift_local j p cons L = (let d = p_dict p in
     [lift_one j p cons (ls_name s) (ls_pattern s) (ls_guard s)
        (λk. Absent (PreVar d) k) (λk σ. put_inst d k (ls_dst s) (substs σ (ls_post s))) False [⦇mv_path = [], mv_src = None, mv_dst = Some (ls_dst s)⦈]. s ← l_starts L]
   @ [lift_one j p cons (e_name e) (e_pattern e) (e_guard e)
        (λk. AtLocal (PreVar d) k (e_src e)) (λk σ. put_inst d k (e_dst e) (substs σ (e_post e)))
        (e_src e = e_dst e ∧ e_writes e = []) (⦇mv_path = [], mv_src = Some (e_src e), mv_dst = Some (e_dst e)⦈ # e_moves e). e ← l_edges L]
   @ [lift_one j p cons (le_name e) (le_pattern e) (le_guard e)
        (λk. AtLocal (PreVar d) k (le_src e)) (λk σ. remove_inst d k) False [⦇mv_path = [], mv_src = Some (le_src e), mv_dst = None⦈]. e ← l_ends L])"

(* 局所の図の辺のイベントパターン。 *)
definition local_patterns :: "local_model ⇒ event_pattern list" where
  "local_patterns L = map ls_pattern (l_starts L) @ map e_pattern (l_edges L) @ map le_pattern (l_ends L)"

(* sync：局所の図のイベントパターンを右から順に単一化する。結果は、イベントパターン、加えるガード、イベントパターンごとの受信変数の置き換えである。 *)
fun unify_all :: "event_pattern list ⇒ (event_pattern × ist list × (string × ist) list list) option" where
  "unify_all [] = None"
| "unify_all [e] = Some (e, [], [[]])"
| "unify_all (e # es) = (case unify_all es of
     None ⇒ None
   | Some (u, gs, σs) ⇒ (case unify e u of
       None ⇒ None
     | Some (u', gs', σa, σb) ⇒ Some (u', gs' @ map (substs σb) gs, σa # map (λσ. then_substs σ σb) σs)))"

(* 値 w に Snd を i 回施した式。 *)
fun snds :: "nat ⇒ ist ⇒ ist" where
  "snds 0 w = w"
| "snds (Suc i) w = snds i (Snd w)"

(* sync (c, ds) に書いた順に辞書ごとに1本ずつ選んだ辺を、1本の辺にする。
   組み合わせた辺は、最初の辺の識別子 g_key、すなわち sync に書いた最初の辞書の promote の ID の引数名に大局の値を受信する。
   大局の値は、sync に書いた順のキーを外側から並べ、局所の値を最も内側に置いた入れ子の組 (k₁, (k₂, v)) であり、局所の値がなければ (k₁, k₂) である。
   i 番目の辺の局所の受信変数には、g_key の名前と i からなる接尾辞 _k_i（k は g_key の名前）を付け、辺どうしの識別子を分ける。
   接尾辞を付けた名前は k より長いので、k に等しくならない。
   局所の図のイベントパターンを単一化した結果の受信変数は、大局の値の最も内側の値に置き換わる。
   結果は、書き換える辞書と辺である。 *)
definition combine :: "sync ⇒ gen_edge list ⇒ (var_name list × edge) option" where
  "combine s gs = (case s of (c, ds) ⇒
     let n = length gs; q = g_key (hd gs); w = RecvVar q;
         xs = map (λi. ''_'' @ q @ ''_'' @ digits i) [1..<Suc n];
         keys = [(if Suc i < n then Fst (snds i w) else lift_key (snds i w) (g_local g)). (i, g) ← zip [0..<n] gs];
         ks = zip (map g_dict gs) keys;
         es = [g_at g ks κ [(y, RecvVar (y @ x)). y ← recv_vars_of (g_local g)] []. (g, κ, x) ← zip gs (zip keys xs)] in
     (case unify_all [localize_pattern (g_dict g) κ (rename_recv_vars_pattern x (g_local g)). (g, κ, x) ← zip gs (zip keys xs)] of
       None ⇒ None
     | Some (u, extra, σs) ⇒ (case lift_value id (snds (n - 1) w) u of
       (τ, lgs) ⇒ Some (map g_dict gs, ⦇e_name = PromotionSync (map e_name es), e_src = e_src (hd es), e_dst = e_dst (hd es),
         e_pattern = Recv c q,
         e_guard = conj ([substs (then_substs σ τ) (e_guard e). (σ, e) ← zip σs es] @ extra @ lgs),
         e_post = Conjoin [substs (then_substs σ τ) (e_post e). (σ, e) ← zip σs es],
         e_reads = concat (map e_reads es), e_writes = concat (map e_writes es),
         e_moves = concat [map_moves (substs (then_substs σ τ)) (e_moves e). (σ, e) ← zip σs es]⦈))))"

fun choices :: "'a list list ⇒ 'a list list" where
  "choices [] = [[]]"
| "choices (xs # xss) = [x # ys. x ← xs, ys ← choices xss]"

(* 組み合わせるのは、同じ親の状態の辺どうしである。 *)
definition apply_sync :: "(dict_name × gen_edge list) list ⇒ sync ⇒ (var_name list × edge) list" where
  "apply_sync gens s = (case s of (c, ds) ⇒
     let per = [filter (λg. pattern_name (g_local g) = Some c) (case map_of gens d of Some gs ⇒ gs | None ⇒ []). d ← ds] in
     concat [(case combine s gs of Some r ⇒ [r] | None ⇒ []).
               gs ← choices per, list_all (λg. g_src g = g_src (hd gs)) gs])"

(* 親の状態の状態変数のうち、書き換える辞書でないものは変えない。 *)
definition finish :: "(state_id × state) list ⇒ var_name list × edge ⇒ edge" where
  "finish sts r = (case r of (ds, e) ⇒
     let ks = map keep_var (filter (λv. v ∉ set ds) (state_vars sts (e_src e))) in
     e⦇e_post := (case e_post e of Conjoin fs ⇒ Conjoin (fs @ ks) | f ⇒ Conjoin (f # ks))⦈)"

(* 辞書の局所の図：その辞書の promote の状態のうち、局所の図をもつただ1つのもののモデル。 *)
definition dict_model :: "(state_id × promote) list ⇒ dict_name ⇒ local_model option" where
  "dict_model ps d = (case concat [(case p_model p of Some L ⇒ [L] | None ⇒ []). (i, p) ← ps, p_dict p = d] of
     [L] ⇒ Some L | ls ⇒ None)"

(* promote p と同じ親の状態で動くほかの辞書と、それを動かす promote の ID の引数名。 *)
definition other_keys :: "(state_id × promote) list ⇒ promote ⇒ (dict_name × string) list" where
  "other_keys ps p = [(p_dict q, p_id_param q). (j, q) ← ps, p_parent q = p_parent p, p_dict q ≠ p_dict p]"

(* 辞書の constrain：その辞書のすべての promote の状態に付けた constrain と、その promote の ID の引数名、ほかの辞書の ID の引数名。
   constrain は、注記を付けた promote の状態でなく辞書に掛かる。 *)
definition dict_constrains :: "(state_id × promote) list ⇒ dict_name ⇒ (string × (dict_name × string) list × constrain_form × ist) list" where
  "dict_constrains ps d = concat [map (λ(f, g). (p_id_param p, other_keys ps p, f, g)) (p_constrains p). (i, p) ← ps, p_dict p = d]"

(* 辞書 d の constrain のガード g が、同時に動くほかの2つの辞書に共通の ID の引数名を参照する。その名前からは、どちらの辞書のキーを指すかが定まらない。
   d の ID の引数名 a は、ほかの辞書の引数名と同じでも、d のキーを指す。 *)
definition key_unclear :: "sync list ⇒ dict_name ⇒ string × (dict_name × string) list × constrain_form × ist ⇒ bool" where
  "key_unclear syncs d h = (case h of (a, xs, f, g) ⇒
     let ys = concat [[x. (d', x) ← xs, d' ∈ set ds]. (c, ds) ← syncs, form_name f = Some c ∧ d ∈ set ds] in
     list_ex (λ(k, x, _). k = NRecv ∧ x ∉ set (a # form_arg f) ∧ 1 < length (filter ((=) x) ys)) (names g))"

(* 辞書のキーの型：その辞書の promote の状態の ID の型。 *)
definition dict_key_ty :: "(state_id × promote) list ⇒ dict_name ⇒ ty" where
  "dict_key_ty ps d = (case [p_id_type p. (i, p) ← ps, p_dict p = d] of t # ts ⇒ t | [] ⇒ TyName [])"

(* 局所の図のイベントパターン e を辞書 d に持ち上げたイベントパターンのチャネルと、その型（大局の値の型）。t はキーの型、cs は局所の図のチャネルである。
   局所のフィールドの型が V のとき、大局の値の型は tuple t V であり、局所のフィールドがないとき、大局の値の型は t である。 *)
fun lift_channel :: "dict_name ⇒ ty ⇒ (chan_name × ty) list ⇒ event_pattern ⇒ (chan_name × ty) list" where
  "lift_channel d t cs (Tau None) = [(d, t)]"
| "lift_channel d t cs (Tau (Some e)) = lift_channel d t cs e"
| "lift_channel d t cs e = (case pattern_name e of None ⇒ []
     | Some n ⇒ [(n, case map_of cs n of Some v ⇒ TyTuple t v | None ⇒ t)])"

(* 辞書 d の局所の図から持ち上げる辺のチャネル。in_sync が真を返す名前のイベントパターンは sync で組み合わせるので、ここに含めない。 *)
definition dict_channels :: "(state_id × promote) list ⇒ (chan_name ⇒ bool) ⇒ dict_name ⇒ (chan_name × ty) list" where
  "dict_channels ps in_sync d = (case dict_model ps d of None ⇒ [] | Some L ⇒
     remdups (concat [lift_channel d (dict_key_ty ps d) (l_channels L) ev.
                        ev ← local_patterns L, case pattern_name ev of Some c ⇒ ¬ in_sync c | None ⇒ True]))"

(* sync したイベントパターンのチャネル：sync に書いた順に、外側からキーの型と組にする。 *)
definition sync_channel :: "(state_id × promote) list ⇒ sync ⇒ chan_name × ty" where
  "sync_channel ps s = (case s of (c, ds) ⇒
     let ks = map (dict_key_ty ps) ds;
         v = (case ds of d # _ ⇒ (case dict_model ps d of Some L ⇒ map_of (l_channels L) c | None ⇒ None) | [] ⇒ None) in
     (c, case v of Some t ⇒ foldr TyTuple ks t | None ⇒ foldr TyTuple (butlast ks) (last ks)))"

(* sync が組み合わせる辺がないか、組み合わせた辺が意味をもたないときの理由。promote_core はそれを Err で返す。 *)
definition sync_error :: "(state_id × promote) list ⇒ sync list ⇒ string option" where
  "sync_error ps syncs = (
     let dicts = remdups (map (p_dict ∘ snd) ps);
         has = (λd c. case dict_model ps d of Some L ⇒ c ∈ set (concat (map (λev. case pattern_name ev of Some n ⇒ [n] | None ⇒ []) (local_patterns L))) | None ⇒ False);
         local_ty = (λd c. case dict_model ps d of Some L ⇒ map_of (l_channels L) c | None ⇒ None);
         parents = (λd. [p_parent p. (i, p) ← ps, p_dict p = d]) in
     if list_ex (λ(c, ds). c = ''tau'') syncs then Some ''tau cannot be synced''
     else if list_ex (λ(c, ds). ds = []) syncs then Some ''a sync needs a dictionary''
     else if ¬ distinct (map fst syncs) then Some ''two syncs of one event''
     else if list_ex (λ(c, ds). ¬ distinct ds) syncs then Some ''a sync names one dictionary twice''
     else if list_ex (λ(c, ds). list_ex (λd. d ∉ set dicts) ds) syncs then Some ''a sync names an unknown dictionary''
     else if list_ex (λ(c, ds). list_ex (λd. ¬ has d c) ds) syncs then Some ''a sync names an event a local diagram lacks''
     else if list_ex (λ(c, ds). ¬ (∀d ∈ set ds. ∀d' ∈ set ds. local_ty d c = local_ty d' c)) syncs
       then Some ''channel type clash in a sync''
     else if list_ex (λ(c, ds). ¬ list_ex (λj. ∀d ∈ set ds. j ∈ set (parents d)) (parents (hd ds))) syncs
       then Some ''the dictionaries of a sync never move in one state''
     else None)"

(* Promotion の本体：状態、チャネル、フィールドをもたないイベントパターン（元のイベントパターンを含む）の名前 pl、promote、sync を受けて、promote の状態を除いた状態、チャネル、生成した辺を返す。 *)
definition promote_core :: "(state_id × state) list ⇒ (chan_name × ty) list ⇒ chan_name list ⇒ (state_id × promote) list ⇒ sync list
    ⇒ ((state_id × state) list × (chan_name × ty) list × edge list) result" where
  "promote_core sts chs pl ps syncs = (
     let dicts = remdups (map (p_dict ∘ snd) ps);
         synced_by = (λd c. ∃(c', ds) ∈ set syncs. c' = c ∧ d ∈ set ds);
         local_names = (λL. map fst (l_channels L) @ concat (map (λev. case pattern_name (inner_pattern ev) of Some n ⇒ [n] | None ⇒ []) (local_patterns L))) in
     if list_ex (λd. dict_model ps d = None) dicts then Err ''a dictionary needs exactly one local diagram''
     else if list_ex (λ(i, p). list_ex (λ(j, q). p_dict q = p_dict p ∧ p_id_type q ≠ p_id_type p) ps) ps
       then Err ''the blocks of a dictionary disagree on the key type''
     else if list_ex (λ(i, p). list_ex (λ(j, q). p_dict q = p_dict p ∧ p_item_type q ≠ p_item_type p) ps) ps
       then Err ''the blocks of a dictionary disagree on the item type''
     else if list_ex (λd. case dict_model ps d of Some L ⇒ Tick ∈ set (local_patterns L) | None ⇒ False) dicts
       then Err ''a local diagram has no tick''
     else if list_ex (λd. d ∈ fst ` set chs ∨ list_ex (λd'. case dict_model ps d' of Some L ⇒ d ∈ set (local_names L) | None ⇒ False) dicts) dicts
       then Err ''a dictionary and a channel share a name''
     else (case sync_error ps syncs of Some e ⇒ Err e | None ⇒
     let chans = concat [dict_channels ps (synced_by d) d. d ← dicts] @ map (sync_channel ps) syncs in
     if list_ex (λd. list_ex (λ(a, xs, f, g). ¬ list_ex (λev. constrain_guard id [] f g ev ≠ None)
                    (case dict_model ps d of Some L ⇒ local_patterns L | None ⇒ [])) (dict_constrains ps d)) dicts
       then Err ''a constrain matches no edge''
     else if list_ex (λd. list_ex (key_unclear syncs d) (dict_constrains ps d)) dicts
       then Err ''a constrain reads a key that two other dictionaries name alike''
     else if ¬ (∀(c, t) ∈ set chans. ∀(c', t') ∈ set chans. c = c' ⟶ t = t')
       then Err ''channel type clash between promotions''
     else if ¬ channels_agree chs chans then Err ''channel type clash with the enclosing diagram''
     else if list_ex (λn. n ∈ fst ` set chans) pl then Err ''an event and a channel share a name''
     else let
         gens = map (λd. (d, concat [lift_local i p (dict_constrains ps d) L. (i, p) ← ps, p_dict p = d,
                                         L ← (case dict_model ps d of Some L ⇒ [L] | None ⇒ [])])) dicts;
         plain = [([g_dict g], lift_plain g). (d, gs) ← gens, g ← gs,
                    case pattern_name (g_local g) of Some c ⇒ ¬ synced_by d c | None ⇒ True];
         combined = concat (map (apply_sync gens) syncs);
         es = map (finish sts) (plain @ combined) in
       if list_ex (λe. captured (edge_vars sts e) (edge_names e)) es then Err ''a name is captured''
       else Ok (filter (λ(i, s). i ∉ fst ` set ps) sts, merge_channels chs (remdups chans),
         map (avoid_capture sts) es)))"

definition with_model :: "promote ⇒ local_model option ⇒ promote" where
  "with_model p L = Promote (p_parent p) (p_dict p) (p_id_param p) (p_id_type p) (p_item_type p) L (p_constrains p)"

lemma inner_smaller:
  "(i, p) ∈ set ps ⟹ p_model p = Some L ⟹ size L < Suc (n + size_list (size_prod (λx. 0) size) ps)"
proof -
  assume m: "(i, p) ∈ set ps" and l: "p_model p = Some L"
  from l have "size L < size p" by (cases p) auto
  also have "size p ≤ size_prod (λx. 0) size (i, p)" by simp
  also from m have "… ≤ size_list (size_prod (λx. 0) size) ps" by (rule size_list_estimation') simp
  finally show ?thesis by simp
qed

(* 入れ子の Promotion：内側の局所の図から順に持ち上げ、promote と sync をもたない局所の図にする。
   内側の Promotion が Err を返すとき、最初の Err を返す。 *)
function (sequential) flatten :: "local_model ⇒ local_model result" where
  "flatten (Local sts chs ss es ts ps sy) = (
     let inner = map (λ(i, p). (i, p, map_option flatten (p_model p))) ps in
     (case [e. (i, p, Some (Err e)) ← inner] of e # _ ⇒ Err e | [] ⇒
     let ps' = map (λ(i, p, r). (i, with_model p (case r of Some (Ok L) ⇒ Some L | _ ⇒ None))) inner in
     (case promote_core sts chs (names_of (map inner_pattern (local_patterns (Local sts chs ss es ts ps sy)))) ps' sy of
       Err e ⇒ Err e
     | Ok (sts', chs', es') ⇒ Ok (Local sts' chs' ss (es @ es') ts [] []))))"
  by pat_completeness auto
termination
  by (relation "measure size") (auto intro: inner_smaller)

(* 1つの図の中で同じ名前の辞書は、複数の状態で動かす1つの辞書である。 *)
definition promote :: "model ⇒ model result" where
  "promote m = (
     let ps = m_promotes m;
         inner = map (λ(i, p). (i, p, map_option flatten (p_model p))) ps in
     (case [e. (i, p, Some (Err e)) ← inner] of e # _ ⇒ Err e | [] ⇒
     let ps' = map (λ(i, p, r). (i, with_model p (case r of Some (Ok L) ⇒ Some L | _ ⇒ None))) inner in
     (case promote_core (m_states m) (m_channels m) (event_names m) ps' (m_syncs m) of
       Err e ⇒ Err e
     | Ok (sts, chs, es) ⇒ Ok (m⦇m_states := sts, m_channels := chs, m_edges := m_edges m @ es,
                                   m_promotes := [], m_syncs := []⦈))))"

end
```

並行合成の同期は CSP の一般化並行合成に従い、同期の集合にない名前のイベントパターンの辺は片側だけが動き、終端は両側が終端するときに限る（分散終端）。
並行合成は、左右の図の受信変数と状態変数に接尾辞 `_1`・`_2` を付けて分ける（`rename`）。
Promotion の sync は、組み合わせる i 番目の辺の受信変数に、大局の値を受信する識別子 `k` を含む接尾辞 `_k_i` を付けて分ける（`combine`）。
これにより、各図の式は、その図のキーと受信の識別子だけを読む。
演算は、生成した辺の事後条件を組み込み関数 `conjoin`・`renamevars`・`keepvars`・`putvars`・`removevars`（[`BUILTIN_ja.md`](BUILTIN_ja.md#組み込み関数)）で組み立てる。
`renamevars` は、有限モードの事後条件が返す状態変数の名前を、合成した図の状態変数の名前に改める。
有限モードの事後条件は状態変数の名前を `Ident` でなく文字列として書くので、`rename` はその名前を改めないからである。
`left_edge`・`right_edge` は他方の図の状態変数に、`finish` は親の状態の辞書でない状態変数に、`keepvars` を加える。
片側の図の事後条件は、無限モードでは他方の図の状態変数を書かず（書かない事後の状態変数の値は [`MODEL_ja.md`](MODEL_ja.md#意味論) が定める）、有限モードでは他方の図の状態変数の値を返さないからである。
`lift_one` は、局所の図の事後条件を `putvars` で辞書のキーのインスタンスに施し、インスタンスを消す辺の事後条件を `removevars` にする。

Promotion は、局所の図のイベントパターンを、promote の ID の引数名 `k` に大局の値を受信するイベントパターンに持ち上げる（`lift_pattern`）。
局所の値とは、局所の図のイベントのフィールドの値である。
大局の値とは、局所の図のイベントパターンがフィールドをもつときキーと局所の値の組（組み込み型 `tuple`）であり、フィールドをもたないときキーである。
キーの式は、局所の図のイベントパターンがフィールドをもつとき `Fst k` であり、フィールドをもたないとき `k` である（`lift_key`）。
局所の図の式のインスタンスの式とは、式の事前の状態変数 `x` を `Member (Snd (Subscript (PreVar d) κ)) x` に、事後の状態変数 `x` を `Member (Snd (Subscript (PostVar d) κ)) x` に置き換えた式である（`localize d κ`。`d` は辞書の名前、`κ` はキーの式である）。
すなわち、インスタンスの式は、インスタンスの状態変数 `x` を、辞書をキーの式で引いた値（局所の状態 ID と `<Item>` の組）の2つ目の値のメンバー `x` として読む。
持ち上げた辺のガードと事後条件は、局所の図のガードと事後条件のインスタンスの式を含む。
局所の値は `Snd k` であり、持ち上げた辺は、局所の図のイベントパターンに応じて次の表のガードと受信変数の置き換えを加える（`lift_value`）。

| 局所の図のイベントパターン             | 持ち上げたイベントパターン                               | 加えるガードと受信変数の置き換え |
|:--------------------------------------:|:--------------------------------------------------------:|:--------------------------------:|
| `c`                                    | `c?k`                                                    | なし |
| `c?x`                                  | `c?k`                                                    | `x` を `Snd k` に置き換える |
| `c!e`                                  | `c?k`                                                    | ガード `Snd k = e'`（`e'` は `e` のインスタンスの式） |
| `c.l`                                  | `c?k`                                                    | ガード `Snd k = l` |
| 元のイベントパターンをもたない `tau`   | 辞書の名前 `d` のチャネルの `d?k` を元のイベントパターンにもつ `tau` | なし |
| 元のイベントパターン `o` をもつ `tau`  | `o` を持ち上げたものを元のイベントパターンにもつ `tau`   | `o` と同じ |

持ち上げたイベントパターンのチャネルの型は、大局の値の型である（`lift_channel`）。
したがって、辞書の名前のチャネルの型はキーの型である。
辞書の名前が、大局の図のチャネルの名前か、局所の図のチャネルかイベントの名前に等しいとき、Promotion はエラーを返す（`promote_core`）。
同じく、持ち上げたイベントパターンのチャネルの名前が、大局の図のフィールドをもたないイベント（隠したイベントを含む）の名前に等しいとき、Promotion はエラーを返す。
入れ子の Promotion は、内側の Promotion が持ち上げたイベントパターンを同じ規則でもう一度持ち上げるので、外側のキー `k₁` と内側のキー `k₂` の大局の値は `(k₁, (k₂, v))` である。
`constrain` をもたない Promotion は Z の free promotion に、`constrain` をもつ Promotion は Z の constrained promotion に従う。
演算は、生成した辺の `reads`・`writes` を元の辺の宣言から導く（`sync_edge`・`left_edge`・`right_edge`・`lift_one`・`combine`）。
元の辺の宣言が [`ANNOTATION_ja.md`](ANNOTATION_ja.md#csdf-hint-reads-と-csdf-hint-writes) の意味で正しければ、導いた宣言も正しい。



### 名前の捕獲

名前の捕獲とは、render が書いた名前が、IST の表すものと違うものを指すことである。
合成は識別子の名前を改め、受信変数を式に置き換えるので、元の図では別の式にあった名前や、改めた名前が1つの式に混在し、名前の捕獲が起こりうる。
例えば、左の図のガード `n < n_1`（`n` は状態変数、`n_1` は DEFS の定数）の `n` を `n_1` に改めると、`n_1 < n_1` になり、定数 `n_1` が状態変数 `n_1` に捕獲される。
局所の図のガード `all(q[i] > 0 for i in range(3))` の状態変数 `q` を、promote の ID の引数名 `i` で辞書 `d` を引く式に置き換えると、置き換えた式の `i` が、`for` が束縛する `i` に捕獲される。

並行合成と Promotion は、生成した辺ごとに、名前の捕獲を次のように防ぐ。

- 受信変数（promote の ID の引数名を含む）が関わる捕獲では、受信変数 `x` の名前を、`x_1`・`x_2`・… のうち、その辺で使われていない最初の名前に改める（`avoid_capture`）。
  使われている名前とは、辺の式に現れる変数・定数・束縛変数の名前、遷移元と遷移先の状態がもつ状態変数の名前、および組み込み関数の名前である。
- 受信変数が関わらない捕獲では、すなわち、状態変数または定数が束縛変数に捕獲されるときと、定数または組み込み関数が状態変数に捕獲されるときは、エラーを返す（`captured`）。

受信変数の有効範囲はその辺の中に限られるので、改めても図の意味は変わらない。
状態変数の名前は利用者が反例などで読み、定数の名前は DEFS が定めるので、合成はこれらの名前を改めない。
並行合成は、開始の辺の事後条件にも `captured` の検査をする。


### Promotion の記法

Promotion とは、1つのインスタンスの図（局所の図）から、インスタンスの辞書をもつ図（大局の図）を作る合成である。
同じ種類のインスタンスが多数ある系（例：会員証ごとの会員、入荷ごとの入荷記録）を、1つのインスタンスの図として読みやすく書くために用いる。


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
ID の引数名・ID の型・インスタンスの型は、`<<promote>>` の複合状態の説明の行に書く（`<別名> : <表現の名前>: <ID> ; <Key> ; <Item>`）。
`<Key>` は、言語グルーのキーの型である（[`GLUE_ja.md`](GLUE_ja.md#辞書のキーの型)）。
`<Item>` は局所の状態変数のレコードの型であり、ユーザーが DEFS で定義する。
CSDF ツールは `<Item>` が DEFS にある前提で、辞書の要素の型を局所の状態 ID と `<Item>` の組とする。
親の状態は辞書を `Dict(<Key>, 局所の状態 ID * <Item>)` に相当する型の状態変数として宣言する。
本体は、局所の図を指す1つの `!include` か、局所の図を展開して直接書いたものである（[`SYNTAX_ja.md`](SYNTAX_ja.md) の `promoteDecl`）。
どちらの本体も局所の図を大局の図と1つの名前空間に置くため、csdfir は、状態 ID が大局の図と局所の図を通じて一意でない図にエラーを返す（[`SYNTAX_ja.md`](SYNTAX_ja.md#意味解析) の条件9）。

Promotion は入れ子にできる。
すなわち、局所の図がさらに `<<promote>>` の複合状態をもってよい。

1つの辞書を複数の状態で動かすときは、それぞれの状態に `<<promote>>` の複合状態を書く。
本体をもつのはそのうち1つだけであり、ほかは本体をもたない。
同じ局所の図を2度書くと、PlantUML が状態 ID の衝突した2つの箱を1つにまとめてしまうからである。

#### 局所の図

局所の図の `[*]` は、そのインスタンスが存在しないことを表す。
`[*] --> S : lang: e ; g ; p` はインスタンスを作る辺であり、`S --> [*] : lang: e ; g` はインスタンスを消す辺である。
インスタンスが存在しない状態を普通の状態として書くと、普通の状態であるという錯覚を与えるため、`[*]` で書く。

どの図でどちらの形の開始の辺・終端の辺を書けるかは、[`SYNTAX_ja.md`](SYNTAX_ja.md) の意味解析で定める。

#### 大局の図

大局の図には、局所の図から生成される辺のほかに、手で書いた辺（例：動作モードを切り替える辺）を書ける。
大局の図のガードと事後条件は、親の状態の状態変数として辞書を読める（[文字列が指しうる名前](#文字列が指しうる名前)）。
ガードと事後条件は、辞書の要素（局所の状態 ID と `<Item>` の組）からインスタンスの状態変数を読み、組み込み関数 `atlocal` でインスタンスがいる局所の状態を読む（[`BUILTIN_ja.md`](BUILTIN_ja.md)）。
`constrain` のガードは、共通の `vars` に含まれる辞書を、辞書全体として読める（[文字列が指しうる名前](#文字列が指しうる名前)）。

#### sync

```plantuml
note as sync1
  sync python: LOG : receipts, cycles
  sync go: LOG : receipts, cycles
end note
```

`sync lang: e : m₁, m₂` は、それを書いた図の内部表現の `m_syncs`（局所の図では `l_syncs`）の要素 `(e, [m₁, m₂])` になる。
sync は、組み合わせる局所の図のイベントパターンを単一化し、その結果を `m₂`・`m₁` の順に持ち上げる（`combine`）。
したがって、組み合わせた辺は、遷移元の状態で `m₁` を動かす promote の ID の引数名に、`m₁` のキー `k₁`・`m₂` のキー `k₂`・局所の値 `v` の入れ子の組 `(k₁, (k₂, v))` を受信し、局所の値がなければ `(k₁, k₂)` を受信する。

#### constrain

```plantuml
note bottom of runningReceipts
  constrain ja: RECEIVE?r ; r の数量は1箱あたりの個数の倍数である
end note
```

`constrain lang: e?q ; c`・`constrain lang: e!q ; c`・`constrain lang: e.v ; c`・`constrain lang: e ; c`・`constrain lang: tau ; c` は、それぞれ内部表現の `p_constrains` の要素 `(CRecv e q, c)`・`(CSend e q, c)`・`(CLit e v, c)`・`(CEvent e, c)`・`(CTau, c)` になる。
constrain は、注記を付けた `<<promote>>` の複合状態の辞書に掛かる（`dict_constrains`）。
すなわち、constrain は、その辞書の局所の図から生成したすべての辺に、大局の図のどの状態でも掛かる。
注記を付ける複合状態は辞書を指すためのものであり、constrain が掛かる大局の図の状態を絞り込まない。

sync が組み合わせるイベントの constrain のガードは、組み合わせるすべての辞書のキーを、promote の ID の引数名で参照できる。
次の constrain は、キー `k` の入荷伝票を、その入荷日 `d` の棚卸しだけに記録する。
`cycles` を動かす promote の ID の引数名は `d` である。

```plantuml
note as sync1
  sync python: LOG : receipts, cycles
end note
note bottom of runningReceipts
  constrain python: LOG?q ; RECEIVED_ON[k] == d
end note
```
