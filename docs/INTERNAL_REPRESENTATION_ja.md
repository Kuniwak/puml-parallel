# 内部表現

内部表現は、CSDF ツールが図から作り、合成の演算を行い、言語グルーの emit に渡す、図の表現である。


## 型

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
  "id_param": Repr<string>; // 要素の ID を書く引数の名前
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

### 不変条件

内部表現は、型に加えて次の不変条件を満たす。
次の条件の内部表現は、型 `IR` の値と、その `promotes` が入れ子にもつ局所の内部表現（`LocalIR`）のどれかであり、辺は、内部表現の `start_edge`・`start_edges`・`edges`・`end_edges` の要素である。

1. `langs` は空でなく、`Repr` の値は、`langs` と同じ数の要素をもつ。
2. `parent` をもつ状態は、同じ内部表現の `promotes` の状態 ID の状態である。
3. `promotes` の状態 ID は、同じ内部表現の `states` の状態 ID である。辺の `src` と `dst`、および promote の `parent` は、同じ内部表現の `states` の状態 ID のうち、`promotes` の状態 ID でないものである。
4. `promotes` の状態 ID の状態は、`name` が promote の `dict` に等しく、`parent` が promote の `parent` に等しく、`vars` が空である。
5. すべての内部表現の辺の名前は互いに異なり、辺の一時的な ID も互いに異なる。
6. `IRName`・`StateID`・`StateVarName`・`EventID`・`ChannelID`・`DictName` の文字列は、図の文法規則の `name`（[`SYNTAX_ja.md`](SYNTAX_ja.md#文法規則)）から導出でき、`EventID`・`ChannelID`・`DictName` の文字列は `tau` でない。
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

事前の状態変数は、共通の `vars` である。
共通の `vars` は、`constrains` をもつ promote と `dict` が同じすべての promote の `parent` の状態が、どれも `vars` にもつ `name` である。
constrain は辞書を動かすすべての状態で辞書の辺に掛かるからである（[合成](#合成)の関数 `dict_constrains`）。
`guard` の中の `id_param` は、その promote の `dict` のインスタンスのうち、constrain が掛かる辺が動かすもののキーを指す（[合成](#合成)の関数 `constrain_guard`）。
`arg` と `id_param` が同じ名前のとき、`guard` のその名前は `arg` を指す。
その `constrains` をもつ promote の `id_param` が、同時に動くほかの promote の `id_param` と同じ名前のとき、`guard` のその名前は、その `constrains` をもつ promote のキーを指す。
`guard` が参照する名前が、`arg` ともその `constrains` をもつ promote の `id_param` とも異なり、かつ同時に動くほかの2つ以上の promote の `id_param` であるとき、Promotion はエラーを返す（[合成](#合成)の関数 `constrain_key_unclear`）。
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
したがって、各言語の言語グルーは合成の処理をもたない。

各演算の仕様は、Isabelle の[理論](GLOSSARY_ja.md#理論の表記) [`validation/common/infinite/IR_Ops_Spec.thy`](validation/common/infinite/IR_Ops_Spec.thy) の関数そのものである。
すなわち、各演算の事前条件は真であり、事後条件は「出力は関数の値に等しい」である。
関数の値の辺は、辺の一時的な ID の代わりに辺の名前をもつ（ID と名前の対応は[辺の名前](#辺の名前)で定める）。
関数は1つの表現について書いてあり、CSDF ツールは表現ごとに同じ関数を適用する。
関数が `Err` を返す入力では、CSDF ツールはエラーを返す。
同期するイベントの名前と隠すイベントの名前は、関数 `pattern_name` が返す名前であり、`pattern_name` は τ と ✓ のイベントパターンに名前を返さない。
したがって、`parallel_all` は、同期集合によらず、τ の辺を片側だけで動かし、✓ を両側で同期させ（`ir_ends`）、`hide` は、隠蔽集合によらず、τ の辺と終端の辺を変えない。
同期集合か隠蔽集合の文字列が、どの入力の図でもフィールドをもたないイベントの名前でもチャネルの名前でもないとき、`parallel_all` と `hide` はエラーを返す（`fieldless_and_channel_names`）。
文字列 `tau` と `✓` もこの規則に従う。
たとえば、図の `name` は `✓` を含まないので、csdfir が図から作った内部表現について、`✓` を同期集合か隠蔽集合に含む `parallel_all` と `hide`（csdfirparallel の `-sync` と csdfirhide の `-events`）はエラーを返す。
同じく、イベントパターンの名前とチャネルは `tau` でないので（[`SYNTAX_ja.md`](SYNTAX_ja.md#構文の条件) の条件1）、`tau` を含む `parallel_all` と `hide` はエラーを返す。

改名（`rename`）は、CSP の改名 `P[[a <- b]]` のうち、どの名前にも新しい名前をただ1つ与えるものである。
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

演算の関数は、理論 [`validation/common/infinite/IR_Spec.thy`](validation/common/infinite/IR_Spec.thy) の内部表現の型に対して定める。
型 `ist` は IST（[`INNER_SYNTAX_TREE_ja.md`](INNER_SYNTAX_TREE_ja.md)）であり、`ty` はフィールドと状態変数の型である。
`ist` の値は文字列を構文解析した構文木であり、式を評価した値でない。
たとえば、`Send c v` の `v` は送る値の式の構文木であり、送る値は、emit したモデルが辺と事前状態ごとにその式を評価して求める（[`MODEL_ja.md`](MODEL_ja.md)）。

並行合成の同期は CSP の一般化並行合成に従い、同期集合にない名前のイベントパターンの辺では片側の図だけが動き、合成した図は、両側の図がどちらも終端できるときに限り終端する（分散終端）。
並行合成は、左右の図の受信変数と状態変数に接尾辞 `_1`・`_2` を付けて分ける（`add_suffix`）。
Promotion の sync は、組み合わせる i 番目の辺の受信変数に、大局の値を受信する識別子 `k` を含む接尾辞 `_k_i` を付けて分ける（`lift_synced_edges`）。
したがって、合成した辺の式の中で、元の各図の式の識別子は、ほかの図の変数を指さない。
演算は、生成した辺の事後条件を組み込み関数 `conjoin`・`renamevars`・`keepvars`・`putvars`・`removevars`（[`BUILTIN_ja.md`](BUILTIN_ja.md#組み込み関数)）で組み立てる。
`renamevars` は、有限モードの事後条件が返す状態変数の名前を、合成した図の状態変数の名前に改める。
有限モードの事後条件は状態変数の名前を `Ident` でなく文字列として書くので、`add_suffix` はその名前を改めないからである。
`parallel_left_edge`・`parallel_right_edge` は他方の図の状態変数に、`keep_vars_except_dicts` は親の状態の辞書でない状態変数に、`keepvars` を加える。
片側の図の事後条件は、無限モードでは他方の図の状態変数を書かず（書かない事後の状態変数の値は [`MODEL_ja.md`](MODEL_ja.md#意味論) が定める）、有限モードでは他方の図の状態変数の値を返さないからである。
`make_liftable_edge` は、局所の図の事後条件を `putvars` で辞書のキーのインスタンスに施し、インスタンスを消す辺の事後条件を `removevars` にする。

Promotion は、局所の図のイベントパターンを、promote の ID の引数名 `k` に大局の値を受信するイベントパターンに持ち上げる（`lift_pattern`）。
局所の値とは、局所の図のイベントのフィールドの値である。
大局の値とは、局所の図のイベントパターンがフィールドをもつときキーと局所の値の組（組み込み型 `tuple`）であり、フィールドをもたないときキーである。
キーの式は、局所の図のイベントパターンがフィールドをもつとき `Fst k` であり、フィールドをもたないとき `k` である（`lift_key`）。
局所の図の式のインスタンスの式とは、式の事前の状態変数 `x` を `Member (Snd (Subscript (PreVar d) κ)) x` に、事後の状態変数 `x` を `Member (Snd (Subscript (PostVar d) κ)) x` に置き換えた式である（`localize d κ`。`d` は辞書の名前、`κ` はキーの式である）。
すなわち、インスタンスの式は、インスタンスの状態変数 `x` を、辞書をキーの式で引いた値（局所の状態 ID と `<Item>` の組）の2つ目の値のメンバー `x` として読む。
持ち上げた辺のガードと事後条件は、局所の図のガードと事後条件のインスタンスの式を含む。
局所の値は `Snd k` であり、持ち上げた辺は、局所の図のイベントパターンに応じて次の表のガードと受信変数の置き換えを加える（`lift_field`）。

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
辞書の名前が、大局の図のチャネルの名前か、局所の図のチャネルかイベントの名前に等しいとき、Promotion はエラーを返す（`promote`）。
同じく、持ち上げたイベントパターンのチャネルの名前が、大局の図のフィールドをもたないイベント（隠したイベントを含む）の名前に等しいとき、Promotion はエラーを返す。
入れ子の Promotion は、内側の Promotion が持ち上げたイベントパターンを同じ規則でもう一度持ち上げるので、外側のキー `k₁` と内側のキー `k₂` の大局の値は `(k₁, (k₂, v))` である。
`constrain` をもたない Promotion は、仕様記述言語 Z の free promotion に、`constrain` をもつ Promotion は Z の constrained promotion に従う（J. Woodcock・J. Davies『Using Z』の Promotion の章）。
演算は、生成した辺の[ヒント](#辺のヒント) `reads`・`writes` を、元の辺のヒントから計算する（`parallel_sync_edge`・`parallel_left_edge`・`parallel_right_edge`・`make_liftable_edge`・`lift_synced_edges`）。
元の辺のヒントが[ヒントの条件](ANNOTATION_ja.md#csdf-hint-reads-と-csdf-hint-writes)を満たすとき、計算したヒントも、生成した辺についてのヒントの条件を満たす。


### 名前の捕獲

名前の捕獲とは、render が書いた名前が、IST の表すものと違うものを指すことである。
合成は識別子の名前を改め、受信変数を式に置き換えるので、元の図では別の式にあった名前や、改めた名前が1つの式に混在し、名前の捕獲が起こりうる。
たとえば、左の図のガード `n < n_1`（`n` は状態変数、`n_1` は DEFS の定数）の `n` を `n_1` に改めると、`n_1 < n_1` になり、定数 `n_1` が状態変数 `n_1` に捕獲される。
局所の図のガード `all(q[i] > 0 for i in range(3))` の状態変数 `q` を、promote の ID の引数名 `i` で辞書 `d` を引く式に置き換えると、置き換えた式の `i` が、`for` が束縛する `i` に捕獲される。

並行合成と Promotion は、生成した辺ごとに、名前の捕獲を次のように防ぐ。

- 受信変数（promote の ID の引数名を含む）が関わる捕獲では、受信変数 `x` の名前を、`x_1`・`x_2`・… のうち、その辺で使われていない最初の名前に改める（`avoid_capture`）。
  使われている名前とは、辺の式に現れる変数・定数・束縛変数の名前、遷移元と遷移先の状態がもつ状態変数の名前、および組み込み関数の名前である。
- 受信変数が関わらない捕獲では、すなわち、状態変数または定数が束縛変数に捕獲されるときと、定数または組み込み関数が状態変数に捕獲されるときは、エラーを返す（`unavoidable_capture`）。

受信変数の有効範囲はその辺の中に限られるので、改めても図の意味は変わらない。
状態変数の名前はユーザーが反例などで読み、定数の名前は DEFS が定めるので、合成はこれらの名前を改めない。
並行合成は、開始の辺の事後条件にも `unavoidable_capture` の検査をする。


### Promotion の記法

Promotion とは、1つのインスタンスの図（局所の図）から、インスタンスの辞書をもつ図（大局の図）を作る合成である。
同じ種類のインスタンスが多数あるシステム（例：会員証ごとの会員、入荷ごとの入荷記録）を、1つのインスタンスの図として読みやすく書くために用いる。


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

Promotion は `<<promote>>` のステレオタイプをもつ複合状態として、親の状態の中に書く。
タイトルはインスタンスを保持する状態変数（辞書）の名前である。
ID の引数名・ID の型・インスタンスの型は、`<<promote>>` の複合状態の説明の行に書く（`<別名> : <表現の名前>: <ID> ; <Key> ; <Item>`）。
`<Key>` は、言語グルーのキーの型である（[`GLUE_ja.md`](GLUE_ja.md#辞書のキーの型)）。
`<Item>` は局所の状態変数のレコードの型であり、ユーザーが DEFS で定義する。
CSDF ツールは `<Item>` が DEFS にある前提で、辞書の要素の型を局所の状態 ID と `<Item>` の組とする。
親の状態は、辞書を、組み込み型 `dict <Key> (tuple <局所の状態 ID の型> <Item>)`（[`BUILTIN_ja.md`](BUILTIN_ja.md)）の状態変数として宣言する。
局所の状態 ID の型は、`isabelle` の表現では `state_id` である。
Promotion が作る辺は、この型の辞書を扱う組み込み関数で辞書を読み書きするので、親の状態は、辞書をほかの型（例：Isabelle の `map` や、ユーザーが DEFS で定義した型）の状態変数として宣言できない。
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

`sync lang: e : m₁, m₂` は、それを書いた図の内部表現の `ir_syncs`（局所の図では `l_syncs`）の要素 `(e, [m₁, m₂])` になる。
sync は、組み合わせる局所の図のイベントパターンを単一化し、その結果を `m₂`・`m₁` の順に持ち上げる（`lift_synced_edges`）。
したがって、組み合わせた辺は、遷移元の状態で `m₁` を動かす promote の ID の引数名に、`m₁` のキー `k₁`・`m₂` のキー `k₂`・局所の値 `v` の入れ子の組 `(k₁, (k₂, v))` を受信し、局所の値がなければ `(k₁, k₂)` を受信する。

#### constrain

```plantuml
note bottom of runningReceipts
  constrain ja: RECEIVE?r ; r の数量は1箱あたりの個数の倍数である
end note
```

`constrain lang: e?q ; c` と `constrain lang: e!q ; c` は、どちらも内部表現の `p_constrains` の要素 `(CBind e q, c)` になる。
`constrain lang: e.v ; c`・`constrain lang: e ; c`・`constrain lang: tau ; c` は、それぞれ `(CLit e v, c)`・`(CEvent e, c)`・`(CTau, c)` になる。
constrain がイベントを許すかどうかは、イベント・キー・事前の状態変数の値だけで決まり、辺が受信・送信・リテラルのどの形でそのイベントを表すかによらない（`constrain_guard`）。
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
