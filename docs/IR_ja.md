# 内部表現（IR）

内部表現（Internal Representation; IR）とは、図の状態・チャネル・辺・Promotion と、辺に書いたイベントパターン・ガード・事後条件を表す JSON の値である。
CSDF ツールは、図から内部表現を作り、内部表現に[合成](#合成)の演算を行い、合成した内部表現を言語グルーの emit に渡して[モデル](MODEL_ja.md)を得る。
この文書は、内部表現の型と、内部表現が満たす不変条件と、合成の演算の意味を定める。


## 型

内部表現は、次の型 `IR` の値である。

```typescript
type IRVersion = string; // セマンティックバージョニング（例："1.2.0"）

type Lang = string;
type Repr<T> = T[]; // IR の langs と同じ順に、表現ごとの値を並べる

type IRName = string; // 図の題名

type StateID = string;

type StateVarName = string;

type DictName = string; // 辞書の名前：<<promote>> の複合状態のタイトルに書いた名前

type StateVar = {"name": StateVarName; "type": Ty};

type State = {
  "name": string;
  "parent": StateID | undefined; // promote の状態では、それを囲む状態。ほかの状態では undefined
  "vars": StateVar[]; // 図に宣言した順。演算が作る状態では演算の関数が並べた順（例：並行合成の積の状態では、左のオペランドの状態変数が右より前）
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

type Constrain = {"form": "BIND" | "CHAN"; "name": ChannelID; "arg": Repr<string>; "guard": Repr<string>}
               | {"form": "EVENT"; "name": EventID; "guard": Repr<string>}
               | {"form": "TAU"; "guard": Repr<string>};

type Promote = {
  "parent": StateID; // promote の状態を囲む状態
  "dict": DictName; // 辞書の名前。親の状態は、同じ名前の状態変数に要素を保持する
  "id_param": Repr<string>; // ID の引数名：キーを指す識別子
  "id_type": Ty;
  "item_type": Ty;
  "ir": LocalIR | undefined; // 局所の内部表現。本体をもたない promote の状態では undefined
  "constrains": Constrain[]; // 書かれた順
};

type Sync = {"channel": ChannelID; "dicts": DictName[]}; // dicts は書かれた順

type IR = {
  "version": IRVersion;
  "name": IRName | undefined; // 題名がなければ undefined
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

type LocalIR = { // 局所の内部表現：Promotion の局所の図（promote の状態の本体の図）の内部表現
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

### 理論の型との対応

合成の演算を定める Isabelle の[理論](GLOSSARY_ja.md#理論の表記) [`validation/common/infinite/IR_Spec.thy`](validation/common/infinite/IR_Spec.thy) の型は、1つの表現だけをもつ内部表現を表す型である。
型の引数 `'t` は、`Repr<string>` のうち、ガード・事後条件・リテラル・送る値の式・constrain の値の位置の型である。
演算の理論では、`'t` は、文字列を構文解析した IST（[`INNER_SYNTAX_TREE_ja.md`](INNER_SYNTAX_TREE_ja.md)）の型 `ist` である。
ID または名前をキーにもつオブジェクト（例：`states`）は、理論では、キーと値の組のリストである。

| 内部表現の型                      | 理論の型                                     | 対応の説明                                                                                   |
|:---------------------------------:|:--------------------------------------------:|:--------------------------------------------------------------------------------------------:|
| `IR`                              | `'t ir_t`                                    | 理論の型は、`version`・`name`・`langs`・`raw` をもたない                                     |
| `LocalIR`                         | `'t local_ir_t`                              | フィールドは1対1に対応する                                                                  |
| `State`                           | `state`                                      | フィールドは1対1に対応する                                                                  |
| `Ty`                              | `ty`                                         | `NAME` は `TyName`、`TUPLE` は `TyTuple`、`DICT` は `TyDict` である                          |
| `EventPattern`                    | `'t event_pattern_t`                         | `EVENT` は `EvName`、`CHAN` は `Chan`、`RECV` は `Recv`、`SEND` は `Send`、`TAU` は `Tau`、終端の辺の `TICK` は `Tick` である |
| `Edge`                            | `'t edge_t`                                  | 理論の型は、`id` と `declared_hints` をもたず、`hints` の代わりに `e_reads` と `e_writes` をもつ |
| `StartEdge`・`EndEdge`            | `'t start_edge_t`・`end_edge`                | 理論の型は、`id` をもたない                                                                  |
| `LocalStartEdge`・`LocalEndEdge`  | `'t local_start_edge_t`・`'t local_end_edge_t` | 理論の型は、`id` をもたない                                                                |
| `EdgeName`                        | `edge_name`                                  | `WRITTEN` は `Written`、`PROMOTION_SYNC` は `PromotionSync` のように、`type` の値と構成子が対応する |
| `Promote`                         | `'t promote_t`                               | フィールドは1対1に対応する                                                                  |
| `Constrain`                       | `'t constrain_form_t` と `'t` の組           | `form` の `BIND` は `CBind`、`CHAN` は `CLit`、`EVENT` は `CEvent`、`TAU` は `CTau` である   |
| `Sync`                            | `sync`                                       | `channel` と `dicts` の組である                                                              |


### 不変条件

内部表現は、型に加えて次の不変条件を満たす。
次の条件の内部表現は、型 `IR` の値と、その `promotes` が入れ子にもつ局所の内部表現（`LocalIR`）のどれかであり、辺は、内部表現の `start_edge`・`start_edges`・`edges`・`end_edges` の要素である。

1. `langs` は空でなく、`Repr` の値は、`langs` と同じ数の要素をもつ。
2. `parent` をもつ状態は、同じ内部表現の `promotes` の状態 ID の状態である。
3. `promotes` の状態 ID は、同じ内部表現の `states` の状態 ID である。辺の `src` と `dst`、および promote の `parent` は、同じ内部表現の `states` の状態 ID のうち、`promotes` の状態 ID でないものである。
4. `promotes` の状態 ID の状態は、`name` が promote の `dict` に等しく、`parent` が promote の `parent` に等しく、`vars` が空である。
5. すべての内部表現の辺の名前は互いに異なり、辺の一時的な ID も互いに異なる。
6. `IRName`・`StateID`・`StateVarName`・`EventID`・`ChannelID`・`DictName` の文字列は、図の文法規則の `name`（[`SYNTAX_ja.md`](SYNTAX_ja.md#文法規則)）から導出でき、`EventID`・`ChannelID`・`DictName` の文字列は `tau` でも `tick` でもない。
7. `channels` の各値の `name` は、そのキーに等しい。辺のイベントパターンとその `original` のうち、`type` が `CHAN`・`RECV`・`SEND` のものの `name` は、同じ内部表現の `channels` のキーであり、辺のイベントパターンとその `original` のうち、`type` が `EVENT` のものの `name` は、同じ内部表現の `channels` のキーでない。
8. 1つの状態の `vars` の `name` は互いに異なる。
9. promote の `parent` の状態は、promote の `dict` に等しい `name` の状態変数をもつ。その状態変数の型は `DICT` であり、その `key` は promote の `id_type` に等しく、その `value` は `TUPLE` であり、`value` の `snd` は promote の `item_type` に等しい。`parent` が同じ promote の `dict` は互いに異なる。
10. 型 `IR` の値の `end_edges` の `src` は互いに異なり、`edges` の `src` でも promote の `parent` でもない。

条件2は、図の状態の宣言の本体が `<<promote>>` の複合状態だけを宣言するからである（[`SYNTAX_ja.md`](SYNTAX_ja.md#意味解析) の条件6）。
条件4は、promote とその状態が図の1つの `<<promote>>` の複合状態（`promoteDecl`）に対応し、`promoteDecl` が辞書の名前を状態の名前として書き、状態変数を宣言しないからである（[`SYNTAX_ja.md`](SYNTAX_ja.md#文法規則)）。
条件3が `promotes` の状態 ID を除くのは、Promotion が promote の状態を取り除くからである。
条件5は、ビルドの外では辺を辺の名前で指し、ビルドの中では辺の一時的な ID で指すからである（[辺の名前](#辺の名前)）。
条件7・8・9・10は、それぞれ、図が満たす意味解析の条件14・13・15・1に対応する（[`SYNTAX_ja.md`](SYNTAX_ja.md#意味解析)）。
条件9が `value` の `fst` に条件を課さないのは、局所の状態 ID の型の名前が、表現によって異なるからである。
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
有限モードの事後条件は、辺の遷移先の[状態の構成子](BUILTIN_ja.md#状態の構成子)も指しうる。

| 構文要素                                  | 受信変数 | 事前の状態変数 | 事後の状態変数（無限モード） | 事後の状態変数（有限モード） |
|:-----------------------------------------:|:--------:|:--------------:|:----------------------------:|:----------------------------:|
| `Edge` の `guard`                         | v        | v              |                              |                              |
| `LocalStartEdge` の `guard`               | v        |                |                              |                              |
| `LocalEndEdge` の `guard`                 | v        | v              |                              |                              |
| `Edge` の `post`                          | v        | v              | v                            |                              |
| `StartEdge` の `post`                     |          |                | v                            |                              |
| `LocalStartEdge` の `post`                | v        |                | v                            |                              |
| `SEND` の `expr`                          |          | v              |                              |                              |
| `CHAN` の `literal`                       |          |                |                              |                              |
| `constrains` の `guard`                   | v        | v              |                              |                              |
| `form` が `CHAN` の `constrains` の `arg` |          |                |                              |                              |

有限モードの事後条件は、事前状態と受信変数の値を受けて事後状態のリストを返す式なので（[`MODEL_ja.md`](MODEL_ja.md#意味論)）、どの事後の状態変数も指さない。
`form` が `CHAN` の `constrains` の `arg` は、`constrain lang: e.v ; c` のリテラル `v`（[constrain](#constrain) の `CLit e v`）である。

`constrains` の `guard` を除く文字列について、表の名前は次のとおりである。
受信変数は、文字列をもつ辺のイベントパターンの受信変数である（[`MODEL_ja.md`](MODEL_ja.md)）。
事前の状態変数は、文字列をもつ辺の遷移元の状態の `vars` の `name` であり、事後の状態変数は、遷移先の状態の `vars` の `name` である。
状態は、辺と同じ、型 `IR` の値または局所の内部表現の状態である。
遷移元の状態 ID をもたない辺（`StartEdge`・`LocalStartEdge`）の文字列は、事前の状態変数を指さない。
イベントパターンの受信変数は、次の表のとおりである（[合成](#合成)の関数 `recv_vars_of`）。

| イベントパターン       | 受信変数                                             |
|:----------------------:|:----------------------------------------------------:|
| `RECV`                 | `free_ident`                                         |
| `TAU`                  | `original` の受信変数（`original` があるとき）       |
| ほかのイベントパターン | なし                                                 |

`constrains` の `guard` について、表の名前は次のとおりである。
受信変数は、`form` が `BIND` のときの `arg` と、次の promote の `id_param` である。

- その `constrains` をもつ promote
- 同時に動く promote、すなわち、その `constrains` をもつ promote と `parent` が同じ promote のうち、constrain のイベントを組み合わせる sync が、両方の promote の `dict` を `dicts` に含むもの

事前の状態変数は、`constrains` をもつ promote と `dict` が同じすべての promote の `parent` の状態が、どれも `vars` にもつ `name` である。
constrain は辞書を動かすすべての状態で辞書の辺に掛かるからである（[constrain](#constrain)）。
`guard` の中の `id_param` は、その promote の `dict` のインスタンスのうち、constrain が掛かる辺が動かすもののキーを指す（[合成](#合成)の関数 `constrain_guard`）。
`arg` と `id_param` が同じ名前のとき、`guard` のその名前は `arg` を指す。
その `constrains` をもつ promote の `id_param` が、同時に動くほかの promote の `id_param` と同じ名前のとき、`guard` のその名前は、その `constrains` をもつ promote のキーを指す。
`guard` が参照する名前が、`arg` ともその `constrains` をもつ promote の `id_param` とも異なり、かつ同時に動くほかの2つ以上の promote の `id_param` であるとき、Promotion はエラーを返す（[合成](#合成)の関数 `constrain_key_unclear`）。
表現 `i` の文字列は、`free_ident`・`arg`・`id_param` の `i` 番目の名前を指しうる。
空の文字列は、表の事後の状態変数（無限モード）の列が空の場所では真（`Conj []`）である。
その列に `v` がある場所では、空の文字列は、その列の事後の状態変数のうち事前の状態変数にもある名前 `x` ごとの `keepvars x x' x` を並べた `Conjoin` である（[合成](#合成)の関数 `keep_var`）。
したがって、事後条件を省略した辺は、遷移元の状態と遷移先の状態の両方にある状態変数を変えず、遷移先の状態にしかない状態変数に値を与えない。
値を与えない事後の状態変数は、有限モードではエラーになり、無限モードでは任意の値をとる（[`MODEL_ja.md`](MODEL_ja.md#意味論)）。


## 辺のヒント

辺のヒントとは、辺のガード・送る値・事後の値を決める事前の状態変数 `reads` と、辺が値を変えうる状態変数 `writes` の組である。
[`ANNOTATION_ja.md`](ANNOTATION_ja.md#csdf-hint-reads-と-csdf-hint-writes) が、ヒントの条件を定める。

`hints` は、表現ごとの辺のヒントである。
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

合成とは、1つ以上の図の内部表現から、それらを組み合わせるか変換した1つの図の内部表現を作る演算である。
合成の演算は、次の4つである。

| 演算                          | 作る図                                                                         | 理論の関数     | コマンド         |
|:-----------------------------:|:------------------------------------------------------------------------------:|:--------------:|:----------------:|
| [Promotion](#promotion)       | 1つのインスタンスの図をもとに、多数のインスタンスを辞書で保持する図            | `promote_all`  | `csdfirpromote`  |
| [並行合成](#並行合成)         | 複数の図を並行に動かし、指定したイベントを、それらの図で同時に起こす図           | `parallel_all` | `csdfirparallel` |
| [隠蔽](#隠蔽)                 | 指定したイベントを内部イベントにした図                                           | `hide`         | `csdfirhide`     |
| [改名](#改名)                 | イベントとチャネルの名前を変えた図                                             | `rename`       | `csdfirrename`   |

並行合成・隠蔽・改名は、`promotes` が空でない内部表現に対してエラーを返すので、ユーザーは Promotion を先に行う。
emit は、合成した内部表現から1つのモデルを生成する。
このため、各言語の言語グルーは合成の処理をもたない。


### 演算の仕様

各演算の仕様は、Isabelle の[理論](GLOSSARY_ja.md#理論の表記) [`validation/common/infinite/IR_Ops_Spec.thy`](validation/common/infinite/IR_Ops_Spec.thy) の関数そのものである。
すなわち、各演算の事前条件は真であり、事後条件は決定的で「出力は関数の値に等しい」である。
この文書は、関数が作る図の意味を説明する。

理論の関数と CSDF ツールの出力は、次のように対応する。

- 関数は1つの表現を対象として定義してあり、CSDF ツールは表現ごとに同じ関数を適用する。
- 関数が `Err` を返す入力では、CSDF ツールはエラーを返す。
- 関数の値の辺は、辺の一時的な ID の代わりに辺の名前をもつ（ID と名前の対応は[辺の名前](#辺の名前)で定める）。
- 関数は、ガード・事後条件などの文字列の代わりに、文字列を構文解析した IST（[`INNER_SYNTAX_TREE_ja.md`](INNER_SYNTAX_TREE_ja.md)）を受け取る。
  IST は式の構文木であり、式を評価した値でない（例：`Send c v` の `v` は送る値の式の構文木であり、送る値は、emit したモデルが辺と事前状態ごとにその式を評価して求める）。

演算は、生成した辺の[ヒント](#辺のヒント) `reads`・`writes` を、元の辺のヒントから計算する。
元の辺のヒントが[ヒントの条件](ANNOTATION_ja.md#csdf-hint-reads-と-csdf-hint-writes)を満たすとき、計算したヒントも、生成した辺についてのヒントの条件を満たす。


### 異なる図の同じ名前

並行合成と Promotion が組み合わせる図の、チャネル・イベント・型・定数の名前は、すべての図に共通である。
すなわち、異なる図の同じ名前は、次のように同じものを指す。

- 名前が同じチャネルは、同じチャネルである。フィールドをもたないイベントも、隠したイベントを含めて、名前が同じとき同じイベントである。
- 1つの名前が、ある図ではチャネルを指し、別の図ではフィールドをもたないイベントを指す図の組は、合成できない。
- 名前が同じ型は、同じ値の集合をもつ。
- DEFS の、名前が同じ定数は、等しい値をもつ。合成した図は1つの DEFS を共有するからである（[`DEFS_ja.md`](DEFS_ja.md)）。

状態変数と受信変数の名前は、図ごとに別のものを指す。
並行合成と Promotion は、これらの名前を変えて、異なる図の状態変数と受信変数を区別する。


### イベントパターンの単一化

イベントパターンの単一化とは、2つのイベントパターンが同じイベントを表すための条件を、1つのイベントパターンと、加えるガードと、受信変数の置き換えとして求めることである（`unify_patterns`）。
並行合成と Promotion の [sync](#sync) は、2本の辺の遷移を同時に行う辺を作るときに、2本の辺のイベントパターンを単一化する。

次の表は、単一化の結果を定める。
種類の異なる2つのイベントパターンの結果は、左右を入れ替えても同じである。

| 左     | 右     | 単一化したイベントパターン | 加えるガード | 受信変数の置き換え     |
|:------:|:------:|:--------------------------:|:------------:|:----------------------:|
| `c`    | `c`    | `c`                        | なし         | なし                   |
| `c.l₁` | `c.l₂` | `c.l₁`                     | `l₁ = l₂`    | なし                   |
| `c.l`  | `c!e`  | `c.l`                      | `l = e`      | なし                   |
| `c!e₁` | `c!e₂` | `c!e₁`                     | `e₁ = e₂`    | なし                   |
| `c?x`  | `c.l`  | `c.l`                      | なし         | `x` を `l` に置き換える |
| `c?x`  | `c!e`  | `c!e`                      | なし         | `x` を `e` に置き換える |
| `c?x`  | `c?y`  | `c?x`                      | なし         | `y` を `x` に置き換える |

名前が異なる2つのイベントパターンと、フィールドの有無が異なる2つのイベントパターンは、同じイベントを表さないので、単一化できない。


### 並行合成

並行合成とは、2つの図（左の図と右の図）を並行に動かし、指定した名前のイベントを両方の図で同時に起こす図を作る演算である。
イベントを両方の図で同時に起こすことを同期といい、同期するイベントとチャネルの名前の集合を同期集合という。
並行合成は、CSP の一般化並行合成 `P [| A |] Q` に従う。
3つ以上の図の並行合成は、同じ同期集合を使って、左から順に2つずつ合成したものである（`parallel_all`）。
1つの図の並行合成は、その図である。

合成した図は、次の要素をもつ。

- 状態は、左の図の状態と右の図の状態のすべての組である。この組を、積の状態という。
- 積の状態の状態変数は、左の状態の状態変数の名前に `_1` を付けたものと、右の状態の状態変数の名前に `_2` を付けたものである。受信変数の名前にも、同じ接尾辞を付ける。
- 開始の辺は1本であり、左の開始の辺と右の開始の辺の両方の事後条件をもつ。
- 終端の辺は、左の終端の辺と右の終端の辺の組ごとに1本である。このため、合成した図は、両方の図が終端できるときに限り終端する（分散終端）。
- ほかの辺は、次の表の3種類である。

| 辺                                 | 元になる辺と状態                                                                         | 発火する条件                                                       | 状態変数の変化                                           |
|:----------------------------------:|:----------------------------------------------------------------------------------------:|:------------------------------------------------------------------:|:--------------------------------------------------------:|
| 同期する辺（`parallel_sync_edge`） | イベントパターンの名前が同期集合に含まれる、左の辺と右の辺の組のうち、[単一化](#イベントパターンの単一化)できるもの | 2本の辺のガードと、単一化が加えるガードがすべて真である            | 両方の辺の事後条件に従う                                 |
| 左だけの辺（`parallel_left_edge`） | イベントパターンの名前が同期集合に含まれない左の辺と、右の図の状態の組                         | 左の辺のガードが真である                                           | 左の辺の事後条件に従い、右の図の状態と状態変数は変わらない |
| 右だけの辺（`parallel_right_edge`）| 左の図の状態と、イベントパターンの名前が同期集合に含まれない右の辺の組                         | 右の辺のガードが真である                                           | 右の辺の事後条件に従い、左の図の状態と状態変数は変わらない |

内部イベントの辺（元のイベントパターンをもつものを含む）は、同期集合によらず、片方の図だけを動かす。
関数 `pattern_name` は、`tau` のイベントパターンに対して名前を返さないからである。

並行合成は、次のときエラーを返す。

1. どちらかの図の `promotes` が空でない。
2. 両方の図がもつ同じ名前のチャネルの型が異なる。
3. 1つの名前が、一方の図では、フィールドをもたないイベント（隠したイベントを含む）を指し、他方の図では、チャネルを指す。
4. 同期集合の要素のどれかが、どの入力の図でも、フィールドをもたないイベント（隠したイベントを除く）の名前でもチャネルの名前でもない。
   `tau` と `✓` はどちらの名前にもならないので、これらを含む同期集合に対してもエラーを返す。
5. 合成した辺に、避けられない[名前の捕獲](#名前の捕獲)が起こる。

合成した辺の事後条件は、組み込み関数（[`BUILTIN_ja.md`](BUILTIN_ja.md#組み込み関数)）で次のように組み立てる。

- `conjoin` は、左右の図の事後条件を1つの事後条件にする。
- `renamevars` は、有限モードの事後条件が返す状態変数の名前に、接尾辞 `_1`・`_2` を付ける。
  有限モードの事後条件は、[状態の構成子](BUILTIN_ja.md#状態の構成子)に与える状態変数の名前を `Ident` でなく文字列として書くので、識別子に接尾辞を付ける関数 `add_suffix` は、その名前を変えないからである。
- `keepvars` は、片方の図だけを動かす辺で、他方の図の状態変数が変わらないことを表す。
  片方の図の事後条件は、他方の図の状態変数の事後の値を定めないからである。


### 隠蔽

隠蔽とは、指定した名前のイベントを内部イベントにした図を作る演算である。
隠すイベントとチャネルの名前の集合を、隠蔽集合という。
隠蔽は、CSP の隠蔽 `P \ A` に従う。

隠蔽は、名前が隠蔽集合に含まれるイベントパターンを、それを元のイベントパターンにもつ `tau` に替える（`hide_pattern`）。
隠蔽は、図のほかの要素を変えない。
`tau` の辺と終端の辺は、隠蔽集合によらず変わらない。

隠蔽は、次のときエラーを返す。

1. 図の `promotes` が空でない。
2. 隠蔽集合の要素のどれかが、図の、フィールドをもたないイベント（隠したイベントを除く）の名前でもチャネルの名前でもない。
   `tau` と `✓` を含む隠蔽集合に対してもエラーを返す。


### 改名

改名とは、イベントとチャネルの名前を、指定した古い名前と新しい名前の組に従って変えた図を作る演算である。
改名は、CSP の改名 `P[[a <- b]]` のうち、どの名前にも新しい名前をただ1つ与えるものに従う。

改名は、すべての組を同時に適用する。
たとえば、組 `a`・`b` と組 `b`・`a` は、2つの名前を入れ替える。
改名は、隠したイベントの名前も変え、辺の名前は変えない。
改名は、2つのイベントを1つの名前に、または型が等しい2つのチャネルを1つの名前に変えてもよい。
このとき、2つのイベント（チャネル）は1つのイベント（チャネル）になる。

改名は、次のときエラーを返す。

1. 図の `promotes` が空でない。
2. 2つの組の古い名前が等しい。
3. 古い名前が、図の、フィールドをもたないイベント（隠したイベントを含む）の名前でもチャネルの名前でもない。
4. 新しい名前が、イベントの名前にできない文字列である（`rename_valid_name`。[`SYNTAX_ja.md`](SYNTAX_ja.md#構文の条件) の条件1）。
5. 改名した図で、1つの名前が、型が異なる2つのチャネルを指す。
6. 改名した図で、1つの名前が、フィールドをもたないイベントとチャネルの両方を指す。


### Promotion

Promotion とは、1つのインスタンスの振る舞いを書いた図から、多数のインスタンスを辞書で保持する図を作る演算である。
1つのインスタンスの図を局所の図といい、インスタンスの辞書をもつ図を大局の図という。
辞書は、インスタンスを区別する値（キー）を、そのインスタンスの局所の状態 ID と局所の状態変数の値の組に写す。

Promotion は、同じ種類のインスタンスが多数あるシステム（例：会員証ごとの会員、入荷ごとの入荷伝票）を、1つのインスタンスの図として読みやすく書くために用いる。
Promotion は、仕様記述言語 Z の promotion に従う（J. Woodcock・J. Davies『Using Z』の Promotion の章）。
[constrain](#constrain) をもたない Promotion は Z の free promotion に、constrain をもつ Promotion は Z の constrained promotion に当たる。

Promotion は、局所の図の辺ごとに、1つのインスタンスだけを遷移させる大局の図の辺を作る（[持ち上げ](#持ち上げ)）。
2つ以上の辞書のインスタンスを1つのイベントで同時に遷移させたいユーザーは [sync](#sync) を、インスタンスのイベントに大局の図の条件を加えたいユーザーは [constrain](#constrain) を書く。


#### Promotion の記法

ユーザーは、Promotion を、親の状態の中の、`<<promote>>` のステレオタイプをもつ複合状態として書く。

```plantuml
@startuml RECEIPTS
' CSDF-LANG isabelle
state "Running" as running {
  state "receipts" as runningReceipts <<promote>> {
    !include local/RECEIPT.puml
  }
}
running : isabelle: receipts ; dict ReceiptId (tuple state_id Receipt)
runningReceipts : isabelle: receipt_id ; ReceiptId ; Receipt

[*] --> running : isabelle: receipts' = Map.empty
@enduml
```

- タイトル（例：`receipts`）は、インスタンスを保持する辞書の名前であり、親の状態の状態変数の名前である。
- 本体は、局所の図を指す1つの `!include` か、局所の図を展開して直接書いたものである（[`SYNTAX_ja.md`](SYNTAX_ja.md#文法規則) の `promoteDecl`）。
- 説明の行 `<別名> : <表現の名前>: <ID> ; <Key> ; <Item>` は、キーを指す識別子（ID の引数名）と、キーの型と、局所の状態変数のレコードの型を書く。
  `<Key>` は、言語グルーのキーの型である（[`GLUE_ja.md`](GLUE_ja.md#辞書のキーの型)）。
  `<Item>` は、ユーザーが DEFS で定義する。

親の状態は、辞書を、組み込み型 `dict <Key> (tuple <局所の状態 ID の型> <Item>)`（[`BUILTIN_ja.md`](BUILTIN_ja.md)）の状態変数として宣言する。
局所の状態 ID の型は、`isabelle` の表現では `state_id` である。
Promotion が作る辺は、この型の辞書を扱う組み込み関数で辞書を読み書きするので、親の状態は、辞書をほかの型（例：Isabelle の `map` や、ユーザーが DEFS で定義した型）の状態変数として宣言できない。

局所の図の状態 ID は、大局の図の状態 ID と異ならなければならない（[`SYNTAX_ja.md`](SYNTAX_ja.md#意味解析) の条件9）。
PlantUML は、`!include` で取り込んだ局所の図も、大局の図と同じ名前空間で描画するからである。

1つの辞書を複数の親の状態で動かすとき、ユーザーは、それぞれの親の状態の中に、同じタイトルの `<<promote>>` の複合状態を書き、そのうち1つだけに本体を書く。
同じ局所の図を2度書くと、PlantUML が状態 ID の衝突した2つの箱を1つにまとめてしまうからである。


#### 局所の図

局所の図は、1つのインスタンスの状態遷移を書いた図である。
局所の図の `[*]` は、そのインスタンスが存在しないことを表す。
`[*] --> S : lang: e ; g ; p` はインスタンスを作る辺であり、`S --> [*] : lang: e ; g` はインスタンスを消す辺である。
インスタンスが存在しない状態を普通の状態として書くと、インスタンスが存在するように読めるので、`[*]` で書く。

局所の図のガードと事後条件は、そのインスタンスの状態変数を読めるが、大局の図の状態変数とほかのインスタンスの状態変数は読めない。

どの図でどちらの形の開始の辺・終端の辺を書けるかは、[`SYNTAX_ja.md`](SYNTAX_ja.md#意味解析) の意味解析で定める。


#### 大局の図

大局の図は、インスタンスの辞書を状態変数にもつ図である。
大局の図には、Promotion が局所の図から作る辺のほかに、ユーザーが書いた辺（例：動作モードを切り替える辺）を書ける。
大局の図のガードと事後条件は、辞書を、親の状態の状態変数として読める（[文字列が指しうる名前](#文字列が指しうる名前)）。
ガードと事後条件は、辞書の値の組からインスタンスの状態変数を読み、組み込み関数 `atlocal` で、インスタンスがどの局所の状態にあるかを調べる（[`BUILTIN_ja.md`](BUILTIN_ja.md#組み込み関数)）。


#### 持ち上げ

Promotion は、局所の図の1本の辺から、辞書の1つのインスタンスがその辺の遷移をする、大局の図の辺を作る。
この操作を持ち上げといい、作った辺を持ち上げた辺という。

持ち上げた辺の遷移元と遷移先は、どちらも親の状態である。
辞書を動かす親の状態が複数あるとき、Promotion は、局所の図の辺を親の状態ごとに1本ずつ持ち上げる。
次の表は、キー `k` のインスタンスについての、持ち上げた辺を定める。

| 局所の図の辺                 | 発火する条件                                                             | 辞書の変化                                                       |
|:----------------------------:|:------------------------------------------------------------------------:|:----------------------------------------------------------------:|
| インスタンスを作る辺 `[*] --> S` | 辞書がキー `k` をもたず、局所の図の辺のガードが真である                | キー `k` に、状態 ID `S` と、事後条件に従う状態変数の値を加える  |
| `S --> T`                    | インスタンスが状態 `S` にあり、局所の図の辺のガードが真である            | インスタンスを、状態 ID `T` と、事後条件に従う状態変数の値に替える |
| インスタンスを消す辺 `S --> [*]` | インスタンスが状態 `S` にあり、局所の図の辺のガードが真である          | 辞書からキー `k` を除く                                          |

持ち上げた辺は、辞書のほかのインスタンスと、親の状態のほかの状態変数を変えない（`keep_vars_except_dicts`）。

持ち上げた辺のイベントは、どのインスタンスの遷移かを区別するために、キーをフィールドの値に含む。
局所の図のイベントのフィールドの値を局所の値といい、持ち上げた辺のイベントのフィールドの値を大局の値という。
次の表は、キー `k` のインスタンスが起こすイベントを定める。

| 局所の図のイベント                 | 持ち上げた辺のイベント                             |
|:----------------------------------:|:--------------------------------------------------:|
| 局所の値 `v` をもつ `c.v`          | 大局の値 `(k, v)` をもつ `c.(k, v)`                |
| フィールドをもたない `c`           | 大局の値 `k` をもつ `c.k`                          |
| 元のイベントをもたない `tau`       | `d.k` を元のイベントにもつ `tau`（`d` は辞書の名前） |
| 元のイベント `o` をもつ `tau`      | `o` を持ち上げたイベントを元のイベントにもつ `tau` |

##### 持ち上げた辺の式

持ち上げた辺は、ID の引数名に大局の値を受信し、キーと局所の値をその識別子から読む。
次の表は、ID の引数名を `k` としたときの、持ち上げたイベントパターン（`lift_pattern`）と、キーの式（`lift_key`）と、局所の図の辺のガードのほかに加えるガードと受信変数の置き換え（`lift_field`）を定める。

| 局所の図のイベントパターン             | 持ち上げたイベントパターン                               | キーの式 | 加えるガードと受信変数の置き換え                      |
|:--------------------------------------:|:--------------------------------------------------------:|:--------:|:-----------------------------------------------------:|
| `c`                                    | `c?k`                                                    | `k`      | なし                                                  |
| `c?x`                                  | `c?k`                                                    | `Fst k`  | `x` を `Snd k` に置き換える                           |
| `c!e`                                  | `c?k`                                                    | `Fst k`  | ガード `Snd k = e'`（`e'` は `e` のインスタンスの式） |
| `c.l`                                  | `c?k`                                                    | `Fst k`  | ガード `Snd k = l`                                    |
| 元のイベントパターンをもたない `tau`   | `d?k` を元のイベントパターンにもつ `tau`                 | `k`      | なし                                                  |
| 元のイベントパターン `o` をもつ `tau`  | `o` を持ち上げたものを元のイベントパターンにもつ `tau`   | `o` と同じ | `o` と同じ                                          |

インスタンスの式とは、局所の図の式の状態変数 `x` を、辞書をキーの式で引いた値の2つ目の値のメンバー `x` に置き換えた式である（`localize`）。
すなわち、`d` を辞書の名前、`κ` をキーの式とすると、事前の状態変数 `x` は `Member (Snd (Subscript (PreVar d) κ)) x` に、事後の状態変数 `x` は `Member (Snd (Subscript (PostVar d) κ)) x` に置き換わる。
持ち上げた辺のガードと事後条件は、局所の図のガードと事後条件のインスタンスの式を含む。
事後条件は、組み込み関数 `putvars` でインスタンスを加えるか替え、`removevars` でインスタンスを消す。

持ち上げたイベントパターンのチャネルの型は、大局の値の型である（`lift_channel`）。
辞書の名前のチャネル（`d?k` の `d`）の型は、キーの型である。


#### sync

sync は、複数の辞書のインスタンスが1つずつ参加し、1つのイベントで同時に遷移することを表す宣言である。
次の sync は、イベント `LOG` で、辞書 `receipts` の1つの入荷伝票と、辞書 `cycles` の1つの棚卸しが、同時に遷移することを表す。

```plantuml
note as sync1
  sync python: LOG : receipts, cycles
  sync go: LOG : receipts, cycles
end note
```

sync がないとき、Promotion は、2つの局所の図の `LOG` の辺を別々に持ち上げるので、1つの `LOG` のイベントは、入荷伝票か棚卸しの一方だけを遷移させる。
sync があるとき、Promotion は、`LOG` の辺を別々には持ち上げず、2つの局所の図から `LOG` の辺を1本ずつ選んだ組ごとに、両方のインスタンスを遷移させる1本の辺を作る。
このため、入荷伝票か棚卸しの一方だけが `LOG` で遷移することはない。

一般に、`sync lang: e : m₁, …, mₙ` は、`e` の名前のイベントパターンをもつ辺を、辞書 `m₁`・…・`mₙ` の局所の図から1本ずつ選んだ組ごとに、1本の辺を作る（`lift_all_synced_edges`・`lift_synced_edges`）。
この辺を、組み合わせた辺という。
キー `k₁`・…・`kₙ` のインスタンスについての、組み合わせた辺は、次の性質をもつ。

- 辺は、選んだ辺のそれぞれを持ち上げた辺の発火する条件がすべて成り立ち、かつ、選んだ辺の局所の値がすべて等しいときに限り発火する。
  局所の値が等しいという条件は、選んだ辺のイベントパターンの[単一化](#イベントパターンの単一化)で求める（`unify_all_patterns`）。
- 辺は、`n` 個のインスタンスを、それぞれの選んだ辺の事後条件に従って同時に変える。
- 辺のイベントの大局の値は、`sync` に書いた順のキーと、等しい局所の値 `v` の、入れ子の組 `(k₁, (…, (kₙ, v)))` である。局所の値がないとき、大局の値は `(k₁, (…, kₙ))` である。
  たとえば、上の `LOG` の大局の値は、入荷伝票のキー `k₁` と、棚卸しのキー `k₂` と、局所の値 `v` の組 `(k₁, (k₂, v))` である。

キーどうしは、等しくなくてよい。
許すキーの組み合わせを制限したいユーザーは、[constrain](#constrain) を書く。

Promotion は、`m₁`・…・`mₙ` をすべて動かす親の状態にだけ、組み合わせた辺を作る。
一部の辞書だけを動かす親の状態では、その辞書のインスタンスは `e` のイベントを起こせない。

sync は、内部表現では `syncs` の要素 `{"channel": e, "dicts": [m₁, …, mₙ]}` であり、理論では `ir_syncs`（局所の図では `l_syncs`）の要素 `(e, [m₁, …, mₙ])` である。
組み合わせた辺は、`m₁` の promote の ID の引数名 `k` に大局の値を受信する。
Promotion は、`i` 番目に選んだ辺の受信変数の名前に接尾辞 `_k_i` を付けて、ほかの辺の受信変数と区別する。

Promotion は、sync について、次のときエラーを返す（`sync_error`）。

1. `e` が `tau` である。
2. sync に辞書を1つも書いていない。
3. 1つの図の2つの sync が、同じ `e` をもつ。
4. 1つの sync に、同じ辞書を2回書いている。
5. sync に書いた名前の辞書がない。
6. sync に書いた辞書の局所の図に、`e` の名前のイベントパターンをもつ辺がない。
7. sync に書いた2つの辞書の局所の図で、`e` のフィールドの型またはフィールドの有無が異なる。
8. sync に書いた辞書をすべて動かす親の状態がない。


#### constrain

constrain は、辞書のインスタンスが起こすイベントに、大局の図の条件を加える宣言である。
条件が偽であるとき、そのイベントは起こらない。
局所の図は、大局の図の状態変数とほかの辞書を読めないので、それらを使う条件を constrain に書く。

ユーザーは、constrain を、`<<promote>>` の複合状態に付けた注記に、イベントパターンと条件を並べて書く。
次の constrain は、数量が1箱あたりの個数の倍数でない入荷伝票 `r` の `RECEIVE` が起こらないことを表す。

```plantuml
note bottom of runningReceipts
  constrain ja: RECEIVE?r ; r の数量は1箱あたりの個数の倍数である
end note
```

次の表は、イベントパターンごとに、条件 `c` を課すイベントを定める（`constrain_guard`）。
イベントは、局所の図のイベントである。

| 書き方                    | 条件 `c` を課すイベント                                | `c` が読める局所の値 | 内部表現の `form` | 理論の値     |
|:-------------------------:|:------------------------------------------------------:|:--------------------:|:-----------------:|:------------:|
| `constrain lang: e?q ; c`・`constrain lang: e!q ; c` | チャネル `e` のすべてのイベント | `q` が指す局所の値   | `BIND`            | `CBind e q`  |
| `constrain lang: e.v ; c` | チャネル `e` のイベントのうち、局所の値が `v` のもの   | なし                 | `CHAN`            | `CLit e v`   |
| `constrain lang: e ; c`   | フィールドをもたないイベント `e`                       | なし                 | `EVENT`           | `CEvent e`   |
| `constrain lang: tau ; c` | 内部イベント（隠したイベントを含む）                   | なし                 | `TAU`             | `CTau`       |

条件を課すイベントは、イベントだけで決まり、局所の図の辺が受信・送信・リテラルのどの形でそのイベントを表すかによらない。

条件 `c` は、局所の値のほかに、親の状態の状態変数と、ID の引数名が指すキーを読める（[文字列が指しうる名前](#文字列が指しうる名前)）。
sync が組み合わせるイベントの constrain の条件は、組み合わせるすべての辞書のキーを読める。
次の constrain は、キー `k` の入荷伝票を、その入荷日 `d` の棚卸しだけに記録することを表す（`k` は `receipts` の、`d` は `cycles` の promote の ID の引数名である）。

```plantuml
note as sync1
  sync python: LOG : receipts, cycles
end note
note bottom of runningReceipts
  constrain python: LOG?q ; RECEIVED_ON[k] == d
end note
```

constrain は、注記を付けた複合状態の辞書に掛かる（`dict_constrains`）。
すなわち、1つの辞書を複数の親の状態で動かすとき、constrain は、どの親の状態でも、その辞書のインスタンスのイベントに条件を課す。
注記を付ける複合状態は辞書を指すためのものであり、constrain が掛かる親の状態を絞り込まない。

Promotion は、constrain について、次のときエラーを返す。

1. constrain のイベントパターンに合うイベントパターンをもつ辺が、辞書の局所の図にない。
2. 条件が読む ID の引数名が、どの辞書のキーを指すかが定まらない（`constrain_key_unclear`。[文字列が指しうる名前](#文字列が指しうる名前)）。


#### 入れ子の Promotion

入れ子の Promotion とは、局所の図が `<<promote>>` の複合状態をもつ Promotion である。
Promotion は、最も内側の局所の図から順に、1段ずつ持ち上げる（`promote_all_local`・`promote_all`。1段分の Promotion は `promote`）。
内側の段で持ち上げたイベントを、外側の段でもう一度持ち上げるので、外側のキー `k₁` と、内側のキー `k₂` と、局所の値 `v` をもつイベントの大局の値は `(k₁, (k₂, v))` である。


#### Promotion のエラー

Promotion は、[sync](#sync) と [constrain](#constrain) のエラーのほかに、次のときエラーを返す（`promote`）。

1. 1つの辞書の `<<promote>>` の複合状態のうち、本体をもつものがちょうど1つでない。
2. 1つの辞書の `<<promote>>` の複合状態どうしで、キーの型または局所の状態変数のレコードの型が異なる。
3. 局所の図のイベントパターンに、✓ がある。
4. 辞書の名前が、大局の図のチャネルの名前か、局所の図のチャネルの名前か、局所の図のイベント（隠したイベントを含む）の名前に等しい。持ち上げた `tau` の元のイベントが、辞書の名前のチャネルをもつからである。
5. 持ち上げたイベントパターンのチャネルどうし、または持ち上げたイベントパターンのチャネルと大局の図のチャネルが、同じ名前と異なる型をもつ。
6. 持ち上げたイベントパターンのチャネルの名前が、大局の図の、フィールドをもたないイベント（隠したイベントを含む）の名前に等しい。
7. 持ち上げた辺に、避けられない[名前の捕獲](#名前の捕獲)が起こる。


### 名前の捕獲

名前の捕獲とは、合成した辺の文字列に書かれた名前が、元の図でその名前が指していたものと違うものを指すことである。
合成は、識別子の名前を変え、受信変数を式に置き換えるので、元の図では別の式にあった名前や、変えた名前が1つの式に混在し、名前の捕獲が起こりうる。
たとえば、左の図のガード `n < n_1`（`n` は状態変数、`n_1` は DEFS の定数）の `n` に、並行合成が接尾辞 `_1` を付けると、`n_1 < n_1` になり、定数 `n_1` が状態変数 `n_1` に捕獲される。
局所の図のガード `all(q[i] > 0 for i in range(3))` の状態変数 `q` を、Promotion が ID の引数名 `i` で辞書 `d` を引く式に置き換えると、置き換えた式の `i` が、`for` が束縛する `i` に捕獲される。

並行合成と Promotion は、生成した辺ごとに、名前の捕獲を次のように防ぐ。

- 受信変数（ID の引数名を含む）が関わる捕獲では、受信変数 `x` の名前を、`x_1`・`x_2`・… のうち、その辺で使われていない最初の名前に変える（`avoid_recv_var_capture`）。
  使われている名前とは、辺の式に現れる変数・定数・束縛変数の名前、遷移元と遷移先の状態がもつ状態変数の名前、および組み込み関数の名前である。
- 受信変数が関わらない捕獲を、避けられない名前の捕獲といい、これが起こるときはエラーを返す（`unavoidable_capture`）。
  避けられない名前の捕獲は、状態変数または定数が束縛変数に捕獲されるときと、定数または組み込み関数が状態変数に捕獲されるときに起こる。
  並行合成は、開始の辺の事後条件にもこの検査をする。

受信変数の名前だけを変えるのは、受信変数の有効範囲がその辺の中に限られ、名前を変えても図の意味が変わらないからである。
状態変数の名前は、ユーザーが反例などで読み、ほかの辺の式も使う。
定数の名前は、DEFS が定める。
このため、合成は、捕獲を避けるためにこれらの名前を変えることをせず、ユーザーに元の図か DEFS の名前を変えることを求める。

並行合成が接尾辞を付けた左の図の状態変数と右の図の状態変数は、名前の最後の文字が `1` と `2` で異なるので、互いに捕獲し合わない。
