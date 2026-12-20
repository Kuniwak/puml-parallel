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

type Hints = { // ANNOTATION_ja.md の CSDF-HINT-READS・CSDF-HINT-WRITES
  "reads": StateVarName[] | undefined; // 宣言がなければ undefined
  "writes": StateVarName[] | undefined; // 宣言がなければ undefined
};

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
    "hints": Hints;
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
受信変数は、`form` が `RECV`・`SEND` のときの `arg` と、`id_param` である。
事前の状態変数は、共通の `vars` である。
共通の `vars` は、`constrains` をもつ promote と `dict` が同じすべての promote の `parent` の状態が、どれも `vars` にもつ `name` である。
constrain は辞書を動かすすべての状態で辞書の辺に掛かるからである（[合成](#合成)の関数 `dict_constrains`）。
`constrains` の `guard` の `id_param` は、その `constrains` をもつ promote の `id_param` であり、constrain が掛かる辺のキーを指す（[合成](#合成)の関数 `constrain_guard`）。
`arg` と `id_param` が同じ名前のとき、`guard` のその名前は `arg` を指す。
表現 `i` の文字列は、`free_ident`・`arg`・`id_param` の `i` 番目の名前を指しうる。
空の文字列は、表の事後の状態変数（無限モード）の列が空の場所では真（`Conj []`）である。
その列に `v` がある場所では、空の文字列は、その列の事後の状態変数のうち事前の状態変数にもある名前 `x` ごとの `keepvars x x' x` を並べた `Conjoin` である（[合成](#合成)の関数 `keep_var`）。
したがって、事後条件を省略した辺は、遷移元の状態と遷移先の状態の両方にある状態変数を変えず、遷移先の状態にしかない状態変数に値を与えない。
値を与えない事後の状態変数の値は、[`MODEL_ja.md`](MODEL_ja.md#意味論) が定める。


## 辺の名前

辺の名前（`EdgeName`）は、ビルドをまたいで1本の辺を指す値である。
図に書いた辺の名前（`WRITTEN`）は、スコープの経路（`scope`）と書かれた形（`src`・`labels`・`dst`）からなる。
スコープの経路は、その辺を囲む `<<promote>>` の複合状態の状態 ID を外側から順に並べたものである。
書かれた形の `src` は図に書いた遷移元の状態 ID（開始の辺では `[*]`）、`dst` は図に書いた遷移先の状態 ID（終端の辺では `[*]`）であり、`labels` は表現ごとのラベルを宣言の順に並べたもの（ラベルのない辺では空）である。
合成の演算が生成した辺の名前は、演算の関数（[合成](#合成)）が元の辺の名前から作る。
辺の名前の文字列とは、`EdgeName` の JSON の RFC 8785 の正規形の文字列である。
2つの辺の名前は、辺の名前の文字列が等しいとき、またそのときに限り等しい。
モデルの命名子が返す辺の名前は、辺の名前の文字列である。

辺の一時的な ID（`EdgeEphemeralID`）は、ツールが1回のビルドの中で辺の名前に一対一に振る不透明な値である。
名前に Ephemeral を含めるのは、ビルドをまたいで同じ辺を指す保証がないことを示すためである。
モデルの構成要素が受ける辺（`edge`）は辺の ID である。
辺の ID はビルドの外に出さない。
ビルドの外（JSON、差分テストでの表現どうしの対応づけ、ドライバーが書く辺の列。例：有界モデル検査ドライバーの `edges`）では、辺を辺の名前で指す。


## 合成

並行合成・Promotion・隠蔽・改名は、CSDF ツールが内部表現の上で行う演算である。
emit は、合成し終わった内部表現から1つのモデルを生成する。
したがって、各言語の glue は合成の処理をもたない。

各演算の仕様は、下の Isabelle の関数そのものである。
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
  | Fst ist                         (* 組み込み関数 fst の適用 *)
  | Snd ist                         (* 組み込み関数 snd の適用 *)
  | Tuple ist ist                   (* 組み込み関数 tuple の適用：2つの値の組 *)
  | AtLocal ist ist state_id        (* 組み込み関数 atlocal の適用：辞書、キー、局所の状態 *)
  | Equal ist ist                   (* 組み込み関数 eq の適用 *)
  | Implies ist ist                 (* 組み込み関数 implies の適用：含意 *)
  | Absent ist ist                  (* 組み込み関数 absent の適用：辞書、キー *)
  | Conjoin "ist list"              (* 組み込み関数 conjoin の適用：事後条件の連言 *)
  | RenameVars ist "(var_name \<times> var_name) list"  (* 組み込み関数 renamevars の適用：事後条件、状態変数の改名 *)
  | KeepVars var_name ist ist           (* 組み込み関数 keepvars の適用：状態変数の名前、事後の値、事前の値 *)
  | PutVars var_name ist ist ist state_id ist  (* 組み込み関数 putvars の適用：辞書の名前、事後の辞書、事前の辞書、キー、局所の状態、局所の事後条件 *)
  | RemoveVars var_name ist ist ist     (* 組み込み関数 removevars の適用：辞書の名前、事後の辞書、事前の辞書、キー *)
and part = Text string | Sub ist

datatype 't event_pattern_t =
    EvName chan_name                 (* EVENT *)
  | Tau "'t event_pattern_t option"          (* TAU：original *)
  | Tick
  | Chan chan_name 't                (* CHAN：リテラル *)
  | Recv chan_name string            (* RECV：束縛する識別子 *)
  | Send chan_name 't                (* SEND：送る値の式 *)
type_synonym event_pattern = "ist event_pattern_t"

record state =
  st_name :: string
  st_parent :: "state_id option"
  st_vars :: "(var_name \<times> ty) list"

(* 辺の名前（EdgeName）。 *)
datatype edge_name =
    Written "state_id list" string "string list" string  (* WRITTEN：scope、src、labels、dst *)
  | GeneralisedParallelSync edge_name edge_name          (* GENERALISED_PARALLEL_SYNC：left、right *)
  | GeneralisedParallelLeft edge_name state_id           (* GENERALISED_PARALLEL_LEFT：left、right_state *)
  | GeneralisedParallelRight state_id edge_name          (* GENERALISED_PARALLEL_RIGHT：left_state、right *)
  | PromotionLifted state_id edge_name                   (* PROMOTION_LIFTED：promote、local *)
  | PromotionSync "edge_name list"                       (* PROMOTION_SYNC：edges *)

record 't edge_t =
  e_name :: edge_name
  e_src :: state_id
  e_dst :: state_id
  e_pattern :: "'t event_pattern_t"
  e_guard :: 't
  e_post :: 't
  e_reads :: "var_name list option"
  e_writes :: "var_name list option"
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
type_synonym sync = "chan_name \<times> dict_name list"

(* constrain の対象：書かれた形ごとに、局所の図の辺のイベントパターンと照合する。 *)
datatype 't constrain_form_t = CRecv chan_name string | CSend chan_name string | CLit chan_name 't | CEvent chan_name | CTau
type_synonym constrain_form = "ist constrain_form_t"

datatype 't local_model_t = Local
  (l_states: "(state_id \<times> state) list")
  (l_channels: "(chan_name \<times> ty) list")
  (l_starts: "'t local_start_edge_t list")
  (l_edges: "'t edge_t list")
  (l_ends: "'t local_end_edge_t list")
  (l_promotes: "(state_id \<times> 't promote_t) list")
  (l_syncs: "sync list")
and 't promote_t = Promote
  (p_parent: state_id)
  (p_dict: dict_name)
  (p_id_param: string)
  (p_id_type: ty)
  (p_item_type: ty)
  (p_model: "'t local_model_t option")
  (p_constrains: "('t constrain_form_t \<times> 't) list")
type_synonym local_model = "ist local_model_t"
type_synonym promote = "ist promote_t"

record 't model_t =
  m_states :: "(state_id \<times> state) list"
  m_channels :: "(chan_name \<times> ty) list"
  m_start :: "'t start_edge_t"
  m_edges :: "'t edge_t list"
  m_ends :: "end_edge list"
  m_promotes :: "(state_id \<times> 't promote_t) list"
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

section \<open>IST の書き換え\<close>

(* IST の識別子（受信変数と事前・事後の状態変数）のそれぞれを、f が返す IST に置き換える。
   事後条件の組み込み関数がもつ状態変数の名前は識別子でないので変えない。 *)
fun map_ident :: "(ist \<Rightarrow> ist) \<Rightarrow> ist \<Rightarrow> ist" and map_ident_part :: "(ist \<Rightarrow> ist) \<Rightarrow> part \<Rightarrow> part" where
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
| "map_ident_part f (Sub e) = Sub (map_ident f e)"

(* イベントパターンの中の式を ex で、受信する識別子を bd で置き換える。 *)
fun map_pattern :: "(ist \<Rightarrow> ist) \<Rightarrow> (string \<Rightarrow> string) \<Rightarrow> event_pattern \<Rightarrow> event_pattern" where
  "map_pattern ex bd (Tau (Some e)) = Tau (Some (map_pattern ex bd e))"
| "map_pattern ex bd (Chan c l) = Chan c (ex l)"
| "map_pattern ex bd (Recv c x) = Recv c (bd x)"
| "map_pattern ex bd (Send c v) = Send c (ex v)"
| "map_pattern ex bd e = e"

(* 状態変数と受信変数の名前に接尾辞を付ける。並行合成は2つの図の識別子をこれで分ける。 *)
definition rename :: "string \<Rightarrow> ist \<Rightarrow> ist" where
  "rename x = map_ident (\<lambda>i. case i of RecvVar n \<Rightarrow> RecvVar (n @ x)
                                      | PreVar n \<Rightarrow> PreVar (n @ x) | PostVar n \<Rightarrow> PostVar (n @ x))"

(* 受信変数の名前に接尾辞を付ける。状態変数は変えない。sync は組み合わせる辺の識別子をこれで分ける。 *)
definition rename_recv_vars :: "string \<Rightarrow> ist \<Rightarrow> ist" where
  "rename_recv_vars x = map_ident (\<lambda>i. case i of RecvVar n \<Rightarrow> RecvVar (n @ x) | _ \<Rightarrow> i)"

(* 受信変数を、σ がその名前に与える IST に同時に置き換える。 *)
definition substs :: "(string \<times> ist) list \<Rightarrow> ist \<Rightarrow> ist" where
  "substs \<sigma> = map_ident (\<lambda>i. case i of RecvVar m \<Rightarrow> (case map_of \<sigma> m of Some t \<Rightarrow> t | None \<Rightarrow> i) | _ \<Rightarrow> i)"

(* 置き換え σ の後に置き換え τ を施す置き換え。 *)
definition then_substs :: "(string \<times> ist) list \<Rightarrow> (string \<times> ist) list \<Rightarrow> (string \<times> ist) list" where
  "then_substs \<sigma> \<tau> = map (\<lambda>(n, t). (n, substs \<tau> t)) \<sigma> @ \<tau>"

(* イベントパターンの中の式の受信変数を置き換える。受信する識別子は変えない。 *)
definition substs_pattern :: "(string \<times> ist) list \<Rightarrow> event_pattern \<Rightarrow> event_pattern" where
  "substs_pattern \<sigma> = map_pattern (substs \<sigma>) id"

definition rename_pattern :: "string \<Rightarrow> event_pattern \<Rightarrow> event_pattern" where
  "rename_pattern x = map_pattern (rename x) (\<lambda>n. n @ x)"

definition rename_recv_vars_pattern :: "string \<Rightarrow> event_pattern \<Rightarrow> event_pattern" where
  "rename_recv_vars_pattern x = map_pattern (rename_recv_vars x) (\<lambda>n. n @ x)"

(* イベントパターンの受信変数：受信する識別子。 *)
fun recv_vars_of :: "event_pattern \<Rightarrow> string list" where
  "recv_vars_of (Tau (Some e)) = recv_vars_of e"
| "recv_vars_of (Recv c x) = [x]"
| "recv_vars_of e = []"

(* 自然数の10進の表記。 *)
fun digits :: "nat \<Rightarrow> string" where
  "digits n = (if n < 10 then [char_of (48 + n)] else digits (n div 10) @ [char_of (48 + n mod 10)])"

(* 状態変数 v が事前の値を保つ事後条件。 *)
definition keep_var :: "var_name \<Rightarrow> ist" where
  "keep_var v = KeepVars v (PostVar v) (PreVar v)"

(* 状態 ID の状態の状態変数の名前。 *)
definition state_vars :: "(state_id \<times> state) list \<Rightarrow> state_id \<Rightarrow> var_name list" where
  "state_vars sts i = (case map_of sts i of Some st \<Rightarrow> map fst (st_vars st) | None \<Rightarrow> [])"

definition conj :: "ist list \<Rightarrow> ist" where
  "conj gs = Conj gs"

section \<open>並行合成\<close>

(* イベントパターンの名前：同期の判定に使う。tau と ✓ は名前をもたない。 *)
fun pattern_name :: "event_pattern \<Rightarrow> chan_name option" where
  "pattern_name (EvName n) = Some n"
| "pattern_name (Chan c _) = Some c"
| "pattern_name (Recv c _) = Some c"
| "pattern_name (Send c _) = Some c"
| "pattern_name _ = None"

(* イベントパターンのフィールドの .・!・? の後ろ（リテラル・式・識別子）の IST。 *)
fun pattern_value :: "event_pattern \<Rightarrow> ist option" where
  "pattern_value (Chan c l) = Some l"
| "pattern_value (Send c v) = Some v"
| "pattern_value (Recv c x) = Some (RecvVar x)"
| "pattern_value _ = None"

(* 同期する2つのイベントパターンの単一化。結果は、イベントパターン、加えるガード、左右の受信変数の置き換えである。
   2つのイベントパターンが束縛する識別子は互いに異なるとする（呼び出す側が接尾辞で分ける）。 *)
fun unify :: "event_pattern \<Rightarrow> event_pattern \<Rightarrow> (event_pattern \<times> ist list \<times> (string \<times> ist) list \<times> (string \<times> ist) list) option" where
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
fun esc :: "string \<Rightarrow> string" where
  "esc [] = []"
| "esc (c # s) = (if c = CHR ''_'' then CHR ''_'' # CHR ''u'' # esc s else c # esc s)"

(* 2つの状態 ID から、積の状態の状態 ID を作る。__ は2つの ID の区切りにだけ現れるので、異なる組からは異なる ID ができる。 *)
definition pair_id :: "string \<Rightarrow> string \<Rightarrow> string" where
  "pair_id a b = esc a @ ''__'' @ esc b"

definition pair_state :: "state \<Rightarrow> state \<Rightarrow> state" where
  "pair_state a b = \<lparr>st_name = ''('' @ st_name a @ '', '' @ st_name b @ '')'', st_parent = None,
     st_vars = map (\<lambda>(v, t). (v @ ''_1'', t)) (st_vars a) @ map (\<lambda>(v, t). (v @ ''_2'', t)) (st_vars b)\<rparr>"

(* 2つのヒントの和。どちらかが宣言をもたなければ、和も宣言をもたない。 *)
definition hints_join :: "'a list option \<Rightarrow> 'a list option \<Rightarrow> 'a list option" where
  "hints_join a b = (case (a, b) of (Some x, Some y) \<Rightarrow> Some (x @ y) | _ \<Rightarrow> None)"

definition rename_hint :: "string \<Rightarrow> var_name list option \<Rightarrow> var_name list option" where
  "rename_hint x h = map_option (map (\<lambda>v. v @ x)) h"

(* 辺が書く状態変数：writes の宣言、宣言がなければ遷移先の状態のすべての状態変数（MODEL_ja.md の model_hints）。
   並行合成は、生成した辺の writes をこれで導く。宣言のない writes をそのまま写すと、reads が比べる状態変数に、
   keep_var が事前の値に保つ他方の図の状態変数が加わり、宣言が model_hints を満たさなくなるからである。 *)
definition writes_of :: "(state_id \<times> state) list \<Rightarrow> edge \<Rightarrow> var_name list" where
  "writes_of sts e = (case e_writes e of Some ws \<Rightarrow> ws | None \<Rightarrow> state_vars sts (e_dst e))"

(* 並行合成の一方の図の事後条件：識別子に接尾辞 x を付け、事後状態の状態変数 vs を積の状態の状態変数に改名する。 *)
definition side :: "string \<Rightarrow> var_name list \<Rightarrow> ist \<Rightarrow> ist" where
  "side x vs p = RenameVars (rename x p) [(v, v @ x). v \<leftarrow> vs]"

(* 同期する2本の辺から1本の辺を作る。sl と sr は左右の図の状態である。 *)
definition sync_edge :: "(state_id \<times> state) list \<Rightarrow> (state_id \<times> state) list \<Rightarrow> edge \<Rightarrow> edge \<Rightarrow> edge option" where
  "sync_edge sl sr a b = (case unify (rename_pattern ''_1'' (e_pattern a)) (rename_pattern ''_2'' (e_pattern b)) of
     None \<Rightarrow> None
   | Some (ev, extra, \<sigma>a, \<sigma>b) \<Rightarrow> Some \<lparr>e_name = GeneralisedParallelSync (e_name a) (e_name b),
       e_src = pair_id (e_src a) (e_src b), e_dst = pair_id (e_dst a) (e_dst b), e_pattern = ev,
       e_guard = conj ([substs \<sigma>a (rename ''_1'' (e_guard a)), substs \<sigma>b (rename ''_2'' (e_guard b))] @ extra),
       e_post = Conjoin [substs \<sigma>a (side ''_1'' (state_vars sl (e_dst a)) (e_post a)),
                         substs \<sigma>b (side ''_2'' (state_vars sr (e_dst b)) (e_post b))],
       e_reads = hints_join (rename_hint ''_1'' (e_reads a)) (rename_hint ''_2'' (e_reads b)),
       e_writes = Some (map (\<lambda>v. v @ ''_1'') (writes_of sl a) @ map (\<lambda>v. v @ ''_2'') (writes_of sr b))\<rparr>)"

(* 同期しない左の辺：右の各状態で動き、右の状態変数は変えない。 *)
definition left_edge :: "(state_id \<times> state) list \<Rightarrow> edge \<Rightarrow> state_id \<times> state \<Rightarrow> edge" where
  "left_edge sl a r = \<lparr>e_name = GeneralisedParallelLeft (e_name a) (fst r),
       e_src = pair_id (e_src a) (fst r), e_dst = pair_id (e_dst a) (fst r),
       e_pattern = rename_pattern ''_1'' (e_pattern a),
       e_guard = rename ''_1'' (e_guard a),
       e_post = Conjoin (side ''_1'' (state_vars sl (e_dst a)) (e_post a) # map (\<lambda>(v, _). keep_var (v @ ''_2'')) (st_vars (snd r))),
       e_reads = rename_hint ''_1'' (e_reads a), e_writes = Some (map (\<lambda>v. v @ ''_1'') (writes_of sl a))\<rparr>"

definition right_edge :: "(state_id \<times> state) list \<Rightarrow> state_id \<times> state \<Rightarrow> edge \<Rightarrow> edge" where
  "right_edge sr l b = \<lparr>e_name = GeneralisedParallelRight (fst l) (e_name b),
       e_src = pair_id (fst l) (e_src b), e_dst = pair_id (fst l) (e_dst b),
       e_pattern = rename_pattern ''_2'' (e_pattern b),
       e_guard = rename ''_2'' (e_guard b),
       e_post = Conjoin (map (\<lambda>(v, _). keep_var (v @ ''_1'')) (st_vars (snd l)) @ [side ''_2'' (state_vars sr (e_dst b)) (e_post b)]),
       e_reads = rename_hint ''_2'' (e_reads b), e_writes = Some (map (\<lambda>v. v @ ''_2'') (writes_of sr b))\<rparr>"

definition synced :: "chan_name list \<Rightarrow> edge \<Rightarrow> bool" where
  "synced S e \<longleftrightarrow> (case pattern_name (e_pattern e) of Some n \<Rightarrow> n \<in> set S | None \<Rightarrow> False)"

(* 同じ名前のチャネルの型が等しいとき真：並行合成と Promotion は、偽のとき Err を返す。 *)
definition channels_agree :: "(chan_name \<times> ty) list \<Rightarrow> (chan_name \<times> ty) list \<Rightarrow> bool" where
  "channels_agree cs ds \<longleftrightarrow> (\<forall>(c, t) \<in> set cs. \<forall>(d, u) \<in> set ds. c = d \<longrightarrow> t = u)"

definition merge_channels :: "(chan_name \<times> ty) list \<Rightarrow> (chan_name \<times> ty) list \<Rightarrow> (chan_name \<times> ty) list" where
  "merge_channels cs ds = cs @ filter (\<lambda>(d, _). d \<notin> fst ` set cs) ds"

(* イベントパターンのうち、フィールドをもたないイベントパターンの名前。 *)
definition names_of :: "event_pattern list \<Rightarrow> chan_name list" where
  "names_of evs = concat (map (\<lambda>ev. case ev of EvName n \<Rightarrow> [n] | _ \<Rightarrow> []) evs)"

(* 図の辺のイベントパターンのうち、フィールドをもたないイベントパターンの名前。 *)
definition plain_names :: "model \<Rightarrow> chan_name list" where
  "plain_names m = names_of (map e_pattern (m_edges m))"

(* tau の元のイベントパターンをたどった、イベントパターンの中身。 *)
fun inner_pattern :: "event_pattern \<Rightarrow> event_pattern" where
  "inner_pattern (Tau (Some e)) = inner_pattern e"
| "inner_pattern e = e"

(* 図の辺のイベントパターンとその元のイベントパターンのうち、フィールドをもたないイベントパターンの名前。 *)
definition event_names :: "model \<Rightarrow> chan_name list" where
  "event_names m = names_of (map (inner_pattern \<circ> e_pattern) (m_edges m))"

(* 同期集合と隠蔽集合の名前を照合する、図の名前：フィールドをもたないイベントパターンの名前と、チャネルの名前。 *)
definition known_names :: "model \<Rightarrow> chan_name list" where
  "known_names m = plain_names m @ map fst (m_channels m)"

(* 一方の図のフィールドをもたないイベントパターン（元のイベントパターンを含む）と、他方の図のチャネルとが、名前を共有するとき真。
   同期するか否かによらない。合成した図で、1つの名前がイベントパターンとチャネルの両方を指すからである。 *)
definition names_clash :: "model \<Rightarrow> model \<Rightarrow> bool" where
  "names_clash L R \<longleftrightarrow> (\<exists>n \<in> set (event_names L). n \<in> fst ` set (m_channels R)) \<or>
                         (\<exists>n \<in> set (event_names R). n \<in> fst ` set (m_channels L))"

definition parallel :: "chan_name list \<Rightarrow> model \<Rightarrow> model \<Rightarrow> model result" where
  "parallel S L R = (
     let sts = [(pair_id (fst a) (fst b), pair_state (snd a) (snd b)). a \<leftarrow> m_states L, b \<leftarrow> m_states R] in
     if m_promotes L \<noteq> [] \<or> m_promotes R \<noteq> [] then Err ''Promotion before parallel composition''
     else if \<not> channels_agree (m_channels L) (m_channels R) then Err ''channel type mismatch''
     else if names_clash L R then Err ''an event and a channel share a name''
     else if (\<exists>a \<in> set (m_edges L). \<exists>b \<in> set (m_edges R). synced S a \<and> synced S b \<and>
                pattern_name (e_pattern a) = pattern_name (e_pattern b) \<and> unify (e_pattern a) (e_pattern b) = None)
       then Err ''an event and a channel share a name''
     else Ok \<lparr>m_states = sts,
       m_channels = merge_channels (m_channels L) (m_channels R),
       m_start = \<lparr>s_name = GeneralisedParallelSync (s_name (m_start L)) (s_name (m_start R)),
         s_dst = pair_id (s_dst (m_start L)) (s_dst (m_start R)),
         s_post = Conjoin [side ''_1'' (state_vars (m_states L) (s_dst (m_start L))) (s_post (m_start L)),
                           side ''_2'' (state_vars (m_states R) (s_dst (m_start R))) (s_post (m_start R))]\<rparr>,
       m_edges = [e. a \<leftarrow> m_edges L, b \<leftarrow> m_edges R, synced S a, synced S b, e \<leftarrow> (case sync_edge (m_states L) (m_states R) a b of Some e \<Rightarrow> [e] | None \<Rightarrow> [])]
         @ [left_edge (m_states L) a r. a \<leftarrow> m_edges L, \<not> synced S a, r \<leftarrow> m_states R]
         @ [right_edge (m_states R) l b. l \<leftarrow> m_states L, b \<leftarrow> m_edges R, \<not> synced S b],
       m_ends = [\<lparr>t_name = GeneralisedParallelSync (t_name a) (t_name b), t_src = pair_id (t_src a) (t_src b)\<rparr>. a \<leftarrow> m_ends L, b \<leftarrow> m_ends R],
       m_promotes = [],
       m_syncs = m_syncs L @ m_syncs R\<rparr>)"

(* 1つ以上の図の並行合成：同じ同期集合で左から順に畳み込む。
   parallels は、同期集合のどれかの名前が、どの図の known_names にもないとき、Err を返す。畳み込む途中の2つの図が名前をもたなくてもよい。 *)
fun parallel_fold :: "chan_name list \<Rightarrow> model \<Rightarrow> model list \<Rightarrow> model result" where
  "parallel_fold S m [] = Ok m"
| "parallel_fold S m (r # rs) = (case parallel S m r of Ok m' \<Rightarrow> parallel_fold S m' rs | Err e \<Rightarrow> Err e)"

definition parallels :: "chan_name list \<Rightarrow> model \<Rightarrow> model list \<Rightarrow> model result" where
  "parallels S m rs = (if list_ex (\<lambda>n. \<not> list_ex (\<lambda>x. n \<in> set (known_names x)) (m # rs)) S
     then Err ''a synced name is neither an event nor a channel'' else parallel_fold S m rs)"

section \<open>隠蔽\<close>

definition hide_pattern :: "chan_name list \<Rightarrow> event_pattern \<Rightarrow> event_pattern" where
  "hide_pattern H e = (case pattern_name e of Some n \<Rightarrow> if n \<in> set H then Tau (Some e) else e | None \<Rightarrow> e)"

definition hide :: "chan_name list \<Rightarrow> model \<Rightarrow> model result" where
  "hide H m = (if m_promotes m \<noteq> [] then Err ''Promotion before hiding''
     else if \<not> list_all (\<lambda>n. n \<in> set (known_names m)) H then Err ''a hidden name is neither an event nor a channel''
     else Ok (m\<lparr>m_edges := map (\<lambda>e. e\<lparr>e_pattern := hide_pattern H (e_pattern e)\<rparr>) (m_edges m)\<rparr>))"

section \<open>改名\<close>

(* 図の構文の name であり、tau でない文字列。 *)
definition is_name :: "string \<Rightarrow> bool" where
  "is_name n \<longleftrightarrow> (let letters = ''abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ_'' in
     n \<noteq> [] \<and> hd n \<in> set letters \<and> set n \<subseteq> set (letters @ ''0123456789'') \<and> n \<noteq> ''tau'')"

(* 古い名前と新しい名前の組のリスト R による、名前 n の新しい名前。R が古い名前としてもたない名前は変わらない。 *)
definition new_name :: "(chan_name \<times> chan_name) list \<Rightarrow> chan_name \<Rightarrow> chan_name" where
  "new_name R n = (case map_of R n of Some n' \<Rightarrow> n' | None \<Rightarrow> n)"

fun rename_event :: "(chan_name \<times> chan_name) list \<Rightarrow> event_pattern \<Rightarrow> event_pattern" where
  "rename_event R (EvName n) = EvName (new_name R n)"
| "rename_event R (Chan c l) = Chan (new_name R c) l"
| "rename_event R (Recv c x) = Recv (new_name R c) x"
| "rename_event R (Send c v) = Send (new_name R c) v"
| "rename_event R (Tau (Some e)) = Tau (Some (rename_event R e))"
| "rename_event R e = e"

(* イベントとチャネルの名前を、R の組のとおりに一斉に変える。 *)
definition rename_events :: "(chan_name \<times> chan_name) list \<Rightarrow> model \<Rightarrow> model result" where
  "rename_events R m = (
     let chs = remdups (map (\<lambda>(c, t). (new_name R c, t)) (m_channels m));
         m' = m\<lparr>m_channels := chs, m_edges := map (\<lambda>e. e\<lparr>e_pattern := rename_event R (e_pattern e)\<rparr>) (m_edges m)\<rparr> in
     if m_promotes m \<noteq> [] then Err ''Promotion before renaming''
     else if \<not> distinct (map fst R) then Err ''a name is renamed twice''
     else if \<not> list_all (\<lambda>(a, b). a \<in> set (event_names m) \<union> fst ` set (m_channels m)) R
       then Err ''a renamed name is neither an event nor a channel''
     else if \<not> list_all (\<lambda>(a, b). is_name b) R then Err ''a new name is not a name''
     else if \<not> channels_agree chs chs then Err ''channel type mismatch''
     else if list_ex (\<lambda>n. n \<in> fst ` set chs) (event_names m') then Err ''an event and a channel share a name''
     else Ok m')"

section \<open>Promotion\<close>

(* 局所の図の式の状態変数 x を、辞書 d をキーの式 k で引いた値の2つ目の値（インスタンスの状態変数のレコード）のメンバー x に置き換える。
   置き換えた式を、局所の図の式のインスタンスの式という。 *)
definition localize :: "var_name \<Rightarrow> ist \<Rightarrow> ist \<Rightarrow> ist" where
  "localize d k = map_ident (\<lambda>i. case i of PreVar n \<Rightarrow> Member (Snd (Subscript (PreVar d) k)) n
                                         | PostVar n \<Rightarrow> Member (Snd (Subscript (PostVar d) k)) n | _ \<Rightarrow> i)"

(* 局所の図のイベントパターンの式を、辞書 d のキー k のインスタンスの式にする。 *)
definition localize_pattern :: "var_name \<Rightarrow> ist \<Rightarrow> event_pattern \<Rightarrow> event_pattern" where
  "localize_pattern d k = map_pattern (localize d k) id"

(* 辞書 d のキー k のインスタンスを、局所の状態 s と、局所の事後条件 p の事後状態にする事後条件。 *)
definition put_inst :: "var_name \<Rightarrow> ist \<Rightarrow> state_id \<Rightarrow> ist \<Rightarrow> ist" where
  "put_inst d k s p = PutVars d (PostVar d) (PreVar d) k s (localize d k p)"

(* 辞書 d のキー k のインスタンスを消す事後条件。 *)
definition remove_inst :: "var_name \<Rightarrow> ist \<Rightarrow> ist" where
  "remove_inst d k = RemoveVars d (PostVar d) (PreVar d) k"

(* 局所の図のイベントパターンを、辞書 d の大局の図のイベントパターンにする。持ち上げたイベントパターンは、識別子 k に大局の値を受信する。
   チャネルは、局所の図のイベントパターンの名前であり、元のイベントパターンをもたない tau では辞書の名前である。
   局所で隠蔽したイベントパターンは、元のイベントパターンを持ち上げたものを元のイベントパターンにもつ tau になる。
   局所の図は ✓ をもたない（promote_core がエラーにする）。 *)
fun lift_pattern :: "dict_name \<Rightarrow> string \<Rightarrow> event_pattern \<Rightarrow> event_pattern" where
  "lift_pattern d k (Tau None) = Tau (Some (Recv d k))"
| "lift_pattern d k (Tau (Some e)) = Tau (Some (lift_pattern d k e))"
| "lift_pattern d k e = (case pattern_name e of Some c \<Rightarrow> Recv c k | None \<Rightarrow> e)"

(* 大局の値 w からキーを読む式。局所の図のイベントパターン e が値をもつとき、大局の値はキーと局所の値の組であり、もたないとき、大局の値はキーである。 *)
definition lift_key :: "ist \<Rightarrow> event_pattern \<Rightarrow> ist" where
  "lift_key w e = (if pattern_value (inner_pattern e) = None then w else Fst w)"

(* 大局の値 w の第2要素から局所の値を読む、局所の受信変数の置き換えと加えるガード。
   局所の受信変数は第2要素に置き換わり、送る値とリテラルは第2要素に等しいというガードになる。loc は局所の式をインスタンスの式にする。 *)
fun lift_value :: "(ist \<Rightarrow> ist) \<Rightarrow> ist \<Rightarrow> event_pattern \<Rightarrow> (string \<times> ist) list \<times> ist list" where
  "lift_value loc w (Tau (Some e)) = lift_value loc w e"
| "lift_value loc w (Recv c x) = ([(x, Snd w)], [])"
| "lift_value loc w (Send c v) = ([], [Equal (Snd w) (loc v)])"
| "lift_value loc w (Chan c l) = ([], [Equal (Snd w) (loc l)])"
| "lift_value loc w e = ([], [])"

(* constrain の照合：局所の図のイベントパターン e に constrain (f, g) が掛かるとき、持ち上げた辺に加えるガードを返す。
   ? と ! はチャネルと向きで照合し、識別子を受信した値または送る値に置き換える。
   リテラルはチャネルで照合し、辺の値がリテラルに等しいときに限り g を課す。loc は局所の式をインスタンスの式にする。
   値をもたないイベントパターンの名前はその名前のイベントパターンに、tau は内部イベントに照合する。
   \<kappa> は、constrain を付けた promote の ID の引数名を持ち上げた辺のキーに置き換える。
   ? と ! の識別子の置き換えと同時に施すので、識別子が ID の引数名に等しいとき、ガードのその名前は識別子を指す。 *)
fun constrain_guard :: "(ist \<Rightarrow> ist) \<Rightarrow> (string \<times> ist) list \<Rightarrow> constrain_form \<Rightarrow> ist \<Rightarrow> event_pattern \<Rightarrow> ist option" where
  "constrain_guard loc \<kappa> (CRecv c q) g (Recv d x) = (if c = d then Some (substs ((q, loc (RecvVar x)) # \<kappa>) g) else None)"
| "constrain_guard loc \<kappa> (CSend c q) g (Send d v) = (if c = d then Some (substs ((q, loc v) # \<kappa>) g) else None)"
| "constrain_guard loc \<kappa> (CLit c l) g e = (case (pattern_name e, pattern_value e) of
     (Some d, Some w) \<Rightarrow> if c = d then Some (Implies (Equal (loc w) l) (substs \<kappa> g)) else None | _ \<Rightarrow> None)"
| "constrain_guard loc \<kappa> (CEvent c) g (EvName d) = (if c = d then Some (substs \<kappa> g) else None)"
| "constrain_guard loc \<kappa> CTau g (Tau t) = Some (substs \<kappa> g)"
| "constrain_guard loc \<kappa> f g e = None"

(* Promotion で生成する辺の、持ち上げる前の形。 *)
record gen_edge =
  g_local :: event_pattern       (* 局所の図のイベントパターン *)
  g_key :: string                (* 大局の値を受信する識別子：promote の ID の引数名 *)
  g_dict :: var_name             (* 書き換える辞書の状態変数 *)
  g_src :: state_id              (* 親の状態 *)
  g_at :: "ist \<Rightarrow> (string \<times> ist) list \<Rightarrow> ist list \<Rightarrow> edge"
    (* キーの式、局所の受信変数の置き換え、加えるガードから辺を作る関数。
       辺のイベントパターンは局所の図のイベントパターンであり、辺はフレーム（変えない状態変数）を加える前の形である *)

(* 局所の図の辺の1本を、持ち上げる前の形にする。cons は辞書の constrain と、それを付けた promote の ID の引数名である。
   pre はキーの式を受けて局所の状態についての条件を、post はキーの式と局所の受信変数の置き換えを受けて事後条件を返す。
   g_at は、局所の式の受信変数を置き換えてから、局所の式をインスタンスの式にする。
   keeps は、局所の辺がインスタンスの局所の状態も局所の状態変数も変えないとき真である。
   ヒント：持ち上げた辺のガードと事後条件は辞書 d だけを読み、辞書 d は keeps のときに限り変わらない。
   constrain のガードはほかの状態変数も読みうるので、constrain が掛かる辺の reads は宣言をもたない。 *)
definition lift_one :: "state_id \<Rightarrow> promote \<Rightarrow> (string \<times> constrain_form \<times> ist) list \<Rightarrow> edge_name \<Rightarrow> event_pattern \<Rightarrow> ist
    \<Rightarrow> (ist \<Rightarrow> ist) \<Rightarrow> (ist \<Rightarrow> (string \<times> ist) list \<Rightarrow> ist) \<Rightarrow> bool \<Rightarrow> gen_edge" where
  "lift_one j p cons n ev g pre post keeps = (
     let d = p_dict p;
         at = (\<lambda>\<kappa> \<sigma> gs.
           let loc = (\<lambda>t. localize d \<kappa> (substs \<sigma> t));
               cs = concat [(case constrain_guard loc [(a, \<kappa>)] f c ev of Some c' \<Rightarrow> [c'] | None \<Rightarrow> []). (a, f, c) \<leftarrow> cons] in
           \<lparr>e_name = PromotionLifted j n, e_src = p_parent p, e_dst = p_parent p, e_pattern = ev,
            e_guard = conj ([pre \<kappa>, loc g] @ gs @ cs),
            e_post = post \<kappa> \<sigma>,
            e_reads = (if cs = [] then Some [d] else None), e_writes = Some (if keeps then [] else [d])\<rparr>) in
     \<lparr>g_local = ev, g_key = p_id_param p, g_dict = d, g_src = p_parent p, g_at = at\<rparr>)"

(* sync で組み合わせない辺を持ち上げる。持ち上げた辺は識別子 g_key に大局の値を受信し、キーと局所の値をそこから読む。 *)
definition lift_plain :: "gen_edge \<Rightarrow> edge" where
  "lift_plain g = (
     let w = RecvVar (g_key g); e = g_local g; \<kappa> = lift_key w e in
     (case lift_value (localize (g_dict g) \<kappa>) w e of
       (\<sigma>, gs) \<Rightarrow> (g_at g \<kappa> \<sigma> gs)\<lparr>e_pattern := lift_pattern (g_dict g) (g_key g) e\<rparr>))"

(* promote の状態 j の辞書に、局所の図 L の辺を持ち上げる前の形にする。cons は辞書の constrain である。 *)
definition lift_local :: "state_id \<Rightarrow> promote \<Rightarrow> (string \<times> constrain_form \<times> ist) list \<Rightarrow> local_model \<Rightarrow> gen_edge list" where
  "lift_local j p cons L = (let d = p_dict p in
     [lift_one j p cons (ls_name s) (ls_pattern s) (ls_guard s)
        (\<lambda>k. Absent (PreVar d) k) (\<lambda>k \<sigma>. put_inst d k (ls_dst s) (substs \<sigma> (ls_post s))) False. s \<leftarrow> l_starts L]
   @ [lift_one j p cons (e_name e) (e_pattern e) (e_guard e)
        (\<lambda>k. AtLocal (PreVar d) k (e_src e)) (\<lambda>k \<sigma>. put_inst d k (e_dst e) (substs \<sigma> (e_post e)))
        (e_src e = e_dst e \<and> e_writes e = Some []). e \<leftarrow> l_edges L]
   @ [lift_one j p cons (le_name e) (le_pattern e) (le_guard e)
        (\<lambda>k. AtLocal (PreVar d) k (le_src e)) (\<lambda>k \<sigma>. remove_inst d k) False. e \<leftarrow> l_ends L])"

(* 局所の図の辺のイベントパターン。 *)
definition local_patterns :: "local_model \<Rightarrow> event_pattern list" where
  "local_patterns L = map ls_pattern (l_starts L) @ map e_pattern (l_edges L) @ map le_pattern (l_ends L)"

(* sync：局所の図のイベントパターンを右から順に単一化する。結果は、イベントパターン、加えるガード、イベントパターンごとの受信変数の置き換えである。 *)
fun unify_all :: "event_pattern list \<Rightarrow> (event_pattern \<times> ist list \<times> (string \<times> ist) list list) option" where
  "unify_all [] = None"
| "unify_all [e] = Some (e, [], [[]])"
| "unify_all (e # es) = (case unify_all es of
     None \<Rightarrow> None
   | Some (u, gs, \<sigma>s) \<Rightarrow> (case unify e u of
       None \<Rightarrow> None
     | Some (u', gs', \<sigma>a, \<sigma>b) \<Rightarrow> Some (u', gs' @ map (substs \<sigma>b) gs, \<sigma>a # map (\<lambda>\<sigma>. then_substs \<sigma> \<sigma>b) \<sigma>s)))"

(* 値 w に Snd を i 回施した式。 *)
fun snds :: "nat \<Rightarrow> ist \<Rightarrow> ist" where
  "snds 0 w = w"
| "snds (Suc i) w = snds i (Snd w)"

(* sync (c, ds) に書いた順に辞書ごとに1本ずつ選んだ辺を、1本の辺にする。
   組み合わせた辺は、最初の辺の識別子 g_key、すなわち sync に書いた最初の辞書の promote の ID の引数名に大局の値を受信する。
   大局の値は、sync に書いた順のキーを外側から並べ、局所の値を最も内側に置いた入れ子の組 (k₁, (k₂, v)) であり、局所の値がなければ (k₁, k₂) である。
   i 番目の辺の局所の受信変数には接尾辞 _i を付け、辺どうしの識別子を分ける。
   局所の図のイベントパターンを単一化した結果の受信変数は、大局の値の最も内側の値に置き換わる。
   結果は、書き換える辞書と辺である。 *)
definition combine :: "sync \<Rightarrow> gen_edge list \<Rightarrow> (var_name list \<times> edge) option" where
  "combine s gs = (case s of (c, ds) \<Rightarrow>
     let n = length gs; q = g_key (hd gs); w = RecvVar q;
         xs = map (\<lambda>i. ''_'' @ digits i) [1..<Suc n];
         keys = [(if Suc i < n then Fst (snds i w) else lift_key (snds i w) (g_local g)). (i, g) \<leftarrow> zip [0..<n] gs];
         es = [g_at g \<kappa> [(y, RecvVar (y @ x)). y \<leftarrow> recv_vars_of (g_local g)] []. (g, \<kappa>, x) \<leftarrow> zip gs (zip keys xs)] in
     (case unify_all [localize_pattern (g_dict g) \<kappa> (rename_recv_vars_pattern x (g_local g)). (g, \<kappa>, x) \<leftarrow> zip gs (zip keys xs)] of
       None \<Rightarrow> None
     | Some (u, extra, \<sigma>s) \<Rightarrow> (case lift_value id (snds (n - 1) w) u of
       (\<tau>, lgs) \<Rightarrow> Some (map g_dict gs, \<lparr>e_name = PromotionSync (map e_name es), e_src = e_src (hd es), e_dst = e_dst (hd es),
         e_pattern = Recv c q,
         e_guard = conj ([substs (then_substs \<sigma> \<tau>) (e_guard e). (\<sigma>, e) \<leftarrow> zip \<sigma>s es] @ extra @ lgs),
         e_post = Conjoin [substs (then_substs \<sigma> \<tau>) (e_post e). (\<sigma>, e) \<leftarrow> zip \<sigma>s es],
         e_reads = foldr hints_join (map e_reads es) (Some []),
         e_writes = foldr hints_join (map e_writes es) (Some [])\<rparr>))))"

fun choices :: "'a list list \<Rightarrow> 'a list list" where
  "choices [] = [[]]"
| "choices (xs # xss) = [x # ys. x \<leftarrow> xs, ys \<leftarrow> choices xss]"

(* 組み合わせるのは、同じ親の状態の辺どうしである。 *)
definition apply_sync :: "(dict_name \<times> gen_edge list) list \<Rightarrow> sync \<Rightarrow> (var_name list \<times> edge) list" where
  "apply_sync gens s = (case s of (c, ds) \<Rightarrow>
     let per = [filter (\<lambda>g. pattern_name (g_local g) = Some c) (case map_of gens d of Some gs \<Rightarrow> gs | None \<Rightarrow> []). d \<leftarrow> ds] in
     concat [(case combine s gs of Some r \<Rightarrow> [r] | None \<Rightarrow> []).
               gs \<leftarrow> choices per, list_all (\<lambda>g. g_src g = g_src (hd gs)) gs])"

(* 親の状態の状態変数のうち、書き換える辞書でないものは変えない。 *)
definition finish :: "(state_id \<times> state) list \<Rightarrow> var_name list \<times> edge \<Rightarrow> edge" where
  "finish sts r = (case r of (ds, e) \<Rightarrow>
     let ks = map keep_var (filter (\<lambda>v. v \<notin> set ds) (state_vars sts (e_src e))) in
     e\<lparr>e_post := (case e_post e of Conjoin fs \<Rightarrow> Conjoin (fs @ ks) | f \<Rightarrow> Conjoin (f # ks))\<rparr>)"

(* 辞書の局所の図：その辞書の promote の状態のうち、局所の図をもつただ1つのもののモデル。 *)
definition dict_model :: "(state_id \<times> promote) list \<Rightarrow> dict_name \<Rightarrow> local_model option" where
  "dict_model ps d = (case concat [(case p_model p of Some L \<Rightarrow> [L] | None \<Rightarrow> []). (i, p) \<leftarrow> ps, p_dict p = d] of
     [L] \<Rightarrow> Some L | ls \<Rightarrow> None)"

(* 辞書の constrain：その辞書のすべての promote の状態に付けた constrain と、その promote の ID の引数名。
   constrain は、注記を付けた promote の状態でなく辞書に掛かる。 *)
definition dict_constrains :: "(state_id \<times> promote) list \<Rightarrow> dict_name \<Rightarrow> (string \<times> constrain_form \<times> ist) list" where
  "dict_constrains ps d = concat [map (\<lambda>(f, g). (p_id_param p, f, g)) (p_constrains p). (i, p) \<leftarrow> ps, p_dict p = d]"

(* 辞書のキーの型：その辞書の promote の状態の ID の型。 *)
definition dict_key_ty :: "(state_id \<times> promote) list \<Rightarrow> dict_name \<Rightarrow> ty" where
  "dict_key_ty ps d = (case [p_id_type p. (i, p) \<leftarrow> ps, p_dict p = d] of t # ts \<Rightarrow> t | [] \<Rightarrow> TyName [])"

(* 局所の図のイベントパターン e を辞書 d に持ち上げたイベントパターンのチャネルと、その型（大局の値の型）。t はキーの型、cs は局所の図のチャネルである。
   局所のフィールドの型が V のとき、大局の値の型は tuple t V であり、局所のフィールドがないとき、大局の値の型は t である。 *)
fun lift_channel :: "dict_name \<Rightarrow> ty \<Rightarrow> (chan_name \<times> ty) list \<Rightarrow> event_pattern \<Rightarrow> (chan_name \<times> ty) list" where
  "lift_channel d t cs (Tau None) = [(d, t)]"
| "lift_channel d t cs (Tau (Some e)) = lift_channel d t cs e"
| "lift_channel d t cs e = (case pattern_name e of None \<Rightarrow> []
     | Some n \<Rightarrow> [(n, case map_of cs n of Some v \<Rightarrow> TyTuple t v | None \<Rightarrow> t)])"

(* 辞書 d の局所の図から持ち上げる辺のチャネル。in_sync が真を返す名前のイベントパターンは sync で組み合わせるので、ここに含めない。 *)
definition dict_channels :: "(state_id \<times> promote) list \<Rightarrow> (chan_name \<Rightarrow> bool) \<Rightarrow> dict_name \<Rightarrow> (chan_name \<times> ty) list" where
  "dict_channels ps in_sync d = (case dict_model ps d of None \<Rightarrow> [] | Some L \<Rightarrow>
     remdups (concat [lift_channel d (dict_key_ty ps d) (l_channels L) ev.
                        ev \<leftarrow> local_patterns L, case pattern_name ev of Some c \<Rightarrow> \<not> in_sync c | None \<Rightarrow> True]))"

(* sync したイベントパターンのチャネル：sync に書いた順に、外側からキーの型と組にする。 *)
definition sync_channel :: "(state_id \<times> promote) list \<Rightarrow> sync \<Rightarrow> chan_name \<times> ty" where
  "sync_channel ps s = (case s of (c, ds) \<Rightarrow>
     let ks = map (dict_key_ty ps) ds;
         v = (case ds of d # _ \<Rightarrow> (case dict_model ps d of Some L \<Rightarrow> map_of (l_channels L) c | None \<Rightarrow> None) | [] \<Rightarrow> None) in
     (c, case v of Some t \<Rightarrow> foldr TyTuple ks t | None \<Rightarrow> foldr TyTuple (butlast ks) (last ks)))"

(* sync が組み合わせる辺がないか、組み合わせた辺が意味をもたないときの理由。promote_core はそれを Err で返す。 *)
definition sync_error :: "(state_id \<times> promote) list \<Rightarrow> sync list \<Rightarrow> string option" where
  "sync_error ps syncs = (
     let dicts = remdups (map (p_dict \<circ> snd) ps);
         has = (\<lambda>d c. case dict_model ps d of Some L \<Rightarrow> c \<in> set (concat (map (\<lambda>ev. case pattern_name ev of Some n \<Rightarrow> [n] | None \<Rightarrow> []) (local_patterns L))) | None \<Rightarrow> False);
         local_ty = (\<lambda>d c. case dict_model ps d of Some L \<Rightarrow> map_of (l_channels L) c | None \<Rightarrow> None);
         parents = (\<lambda>d. [p_parent p. (i, p) \<leftarrow> ps, p_dict p = d]) in
     if list_ex (\<lambda>(c, ds). c = ''tau'') syncs then Some ''tau cannot be synced''
     else if list_ex (\<lambda>(c, ds). ds = []) syncs then Some ''a sync needs a dictionary''
     else if \<not> distinct (map fst syncs) then Some ''two syncs of one event''
     else if list_ex (\<lambda>(c, ds). \<not> distinct ds) syncs then Some ''a sync names one dictionary twice''
     else if list_ex (\<lambda>(c, ds). list_ex (\<lambda>d. d \<notin> set dicts) ds) syncs then Some ''a sync names an unknown dictionary''
     else if list_ex (\<lambda>(c, ds). list_ex (\<lambda>d. \<not> has d c) ds) syncs then Some ''a sync names an event a local diagram lacks''
     else if list_ex (\<lambda>(c, ds). \<not> (\<forall>d \<in> set ds. \<forall>d' \<in> set ds. local_ty d c = local_ty d' c)) syncs
       then Some ''channel type clash in a sync''
     else if list_ex (\<lambda>(c, ds). \<not> list_ex (\<lambda>j. \<forall>d \<in> set ds. j \<in> set (parents d)) (parents (hd ds))) syncs
       then Some ''the dictionaries of a sync never move in one state''
     else None)"

(* Promotion の本体：状態、チャネル、フィールドをもたないイベントパターン（元のイベントパターンを含む）の名前 pl、promote、sync を受けて、promote の状態を除いた状態、チャネル、生成した辺を返す。 *)
definition promote_core :: "(state_id \<times> state) list \<Rightarrow> (chan_name \<times> ty) list \<Rightarrow> chan_name list \<Rightarrow> (state_id \<times> promote) list \<Rightarrow> sync list
    \<Rightarrow> ((state_id \<times> state) list \<times> (chan_name \<times> ty) list \<times> edge list) result" where
  "promote_core sts chs pl ps syncs = (
     let dicts = remdups (map (p_dict \<circ> snd) ps);
         synced_by = (\<lambda>d c. \<exists>(c', ds) \<in> set syncs. c' = c \<and> d \<in> set ds);
         names = (\<lambda>L. map fst (l_channels L) @ concat (map (\<lambda>ev. case pattern_name (inner_pattern ev) of Some n \<Rightarrow> [n] | None \<Rightarrow> []) (local_patterns L))) in
     if list_ex (\<lambda>d. dict_model ps d = None) dicts then Err ''a dictionary needs exactly one local diagram''
     else if list_ex (\<lambda>(i, p). list_ex (\<lambda>(j, q). p_dict q = p_dict p \<and> p_id_type q \<noteq> p_id_type p) ps) ps
       then Err ''the blocks of a dictionary disagree on the key type''
     else if list_ex (\<lambda>(i, p). list_ex (\<lambda>(j, q). p_dict q = p_dict p \<and> p_item_type q \<noteq> p_item_type p) ps) ps
       then Err ''the blocks of a dictionary disagree on the item type''
     else if list_ex (\<lambda>d. case dict_model ps d of Some L \<Rightarrow> Tick \<in> set (local_patterns L) | None \<Rightarrow> False) dicts
       then Err ''a local diagram has no tick''
     else if list_ex (\<lambda>d. d \<in> fst ` set chs \<or> list_ex (\<lambda>d'. case dict_model ps d' of Some L \<Rightarrow> d \<in> set (names L) | None \<Rightarrow> False) dicts) dicts
       then Err ''a dictionary and a channel share a name''
     else (case sync_error ps syncs of Some e \<Rightarrow> Err e | None \<Rightarrow>
     let chans = concat [dict_channels ps (synced_by d) d. d \<leftarrow> dicts] @ map (sync_channel ps) syncs in
     if list_ex (\<lambda>d. list_ex (\<lambda>(a, f, g). \<not> list_ex (\<lambda>ev. constrain_guard id [] f g ev \<noteq> None)
                    (case dict_model ps d of Some L \<Rightarrow> local_patterns L | None \<Rightarrow> [])) (dict_constrains ps d)) dicts
       then Err ''a constrain matches no edge''
     else if \<not> (\<forall>(c, t) \<in> set chans. \<forall>(c', t') \<in> set chans. c = c' \<longrightarrow> t = t')
       then Err ''channel type clash between promotions''
     else if \<not> channels_agree chs chans then Err ''channel type clash with the enclosing diagram''
     else if list_ex (\<lambda>n. n \<in> fst ` set chans) pl then Err ''an event and a channel share a name''
     else let
         gens = map (\<lambda>d. (d, concat [lift_local i p (dict_constrains ps d) L. (i, p) \<leftarrow> ps, p_dict p = d,
                                         L \<leftarrow> (case dict_model ps d of Some L \<Rightarrow> [L] | None \<Rightarrow> [])])) dicts;
         plain = [([g_dict g], lift_plain g). (d, gs) \<leftarrow> gens, g \<leftarrow> gs,
                    case pattern_name (g_local g) of Some c \<Rightarrow> \<not> synced_by d c | None \<Rightarrow> True];
         combined = concat (map (apply_sync gens) syncs) in
       Ok (filter (\<lambda>(i, s). i \<notin> fst ` set ps) sts, merge_channels chs (remdups chans),
         map (finish sts) (plain @ combined))))"

definition with_model :: "promote \<Rightarrow> local_model option \<Rightarrow> promote" where
  "with_model p L = Promote (p_parent p) (p_dict p) (p_id_param p) (p_id_type p) (p_item_type p) L (p_constrains p)"

lemma inner_smaller:
  "(i, p) \<in> set ps \<Longrightarrow> p_model p = Some L \<Longrightarrow> size L < Suc (n + size_list (size_prod (\<lambda>x. 0) size) ps)"
proof -
  assume m: "(i, p) \<in> set ps" and l: "p_model p = Some L"
  from l have "size L < size p" by (cases p) auto
  also have "size p \<le> size_prod (\<lambda>x. 0) size (i, p)" by simp
  also from m have "\<dots> \<le> size_list (size_prod (\<lambda>x. 0) size) ps" by (rule size_list_estimation') simp
  finally show ?thesis by simp
qed

(* 入れ子の Promotion：内側の局所の図から順に持ち上げ、promote と sync をもたない局所の図にする。
   内側の Promotion が Err を返すとき、最初の Err を返す。 *)
function (sequential) flatten :: "local_model \<Rightarrow> local_model result" where
  "flatten (Local sts chs ss es ts ps sy) = (
     let inner = map (\<lambda>(i, p). (i, p, map_option flatten (p_model p))) ps in
     (case [e. (i, p, Some (Err e)) \<leftarrow> inner] of e # _ \<Rightarrow> Err e | [] \<Rightarrow>
     let ps' = map (\<lambda>(i, p, r). (i, with_model p (case r of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None))) inner in
     (case promote_core sts chs (names_of (map inner_pattern (local_patterns (Local sts chs ss es ts ps sy)))) ps' sy of
       Err e \<Rightarrow> Err e
     | Ok (sts', chs', es') \<Rightarrow> Ok (Local sts' chs' ss (es @ es') ts [] []))))"
  by pat_completeness auto
termination
  by (relation "measure size") (auto intro: inner_smaller)

(* 1つの図の中で同じ名前の辞書は、複数の状態で動かす1つの辞書である。 *)
definition promote :: "model \<Rightarrow> model result" where
  "promote m = (
     let ps = m_promotes m;
         inner = map (\<lambda>(i, p). (i, p, map_option flatten (p_model p))) ps in
     (case [e. (i, p, Some (Err e)) \<leftarrow> inner] of e # _ \<Rightarrow> Err e | [] \<Rightarrow>
     let ps' = map (\<lambda>(i, p, r). (i, with_model p (case r of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None))) inner in
     (case promote_core (m_states m) (m_channels m) (event_names m) ps' (m_syncs m) of
       Err e \<Rightarrow> Err e
     | Ok (sts, chs, es) \<Rightarrow> Ok (m\<lparr>m_states := sts, m_channels := chs, m_edges := m_edges m @ es,
                                   m_promotes := [], m_syncs := []\<rparr>))))"

end
```

並行合成の同期は CSP の一般化並行合成に従い、同期の集合にない名前のイベントパターンの辺は片側だけが動き、終端は両側が終端するときに限る（分散終端）。
並行合成は、左右の図の受信変数と状態変数に接尾辞 `_1`・`_2` を付けて分ける（`rename`）。
Promotion の sync は、組み合わせる i 番目の辺の受信変数に接尾辞 `_i` を付けて分ける（`combine`）。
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
