# 図の記法

CSDF は PlantUML の状態図の文法の厳密な部分集合である。
すなわち、CSDF として受理されるなら、PlantUML として受理されなければならない。
文法規則は、PlantUML が受け付けない記述（例：状態名の中の `\"`）を導出しない。


## 文法規則

```abnf
diagram       = "@startuml" [SP diagramName] LF representationsLine diagramBody "@enduml" LF
diagramName   = 1*unicode_char
diagramBody   = *(stateDecl / promoteDecl / channelsDecl / annotationLine / ignoreRegion) 1*(startEdgeDecl / localStartEdgeDecl) *(edgeDecl / endEdgeDecl / localEndEdgeDecl / syncNote / constrainNote / annotationLine / ignoreRegion)

stateDecl     = "state" SP stateName SP "as" SP stateID [SP "{" LF *(stateDecl / promoteDecl / edgeDecl / endEdgeDecl / localEndEdgeDecl / annotationLine / ignoreRegion) "}"] LF *stateVarDecl
stateVarDecl  = stateID ":" lang ":" var ";" type LF
stateName     = DQUOTE 1*(unicode_char_except_dquote_and_backslash / "\\") DQUOTE

promoteDecl   = "state" SP DQUOTE var DQUOTE SP "as" SP stateID SP "<<promote>>" [SP "{" LF ("!include" SP path LF / diagramBody) "}"] LF *promoteParamDecl
promoteParamDecl = stateID ":" lang ":" var ";" type ";" type LF ; ID の引数名、ID の型、インスタンスの型

channelsDecl  = "note" SP "as" SP name LF 1*(channelDecl LF) "end" SP "note" LF
channelDecl   = "channel" SP lang ":" channel [":" type]

syncNote      = "note" SP "as" SP name LF 1*(syncDecl LF) "end" SP "note" LF
syncDecl      = "sync" SP lang ":" channel ":" syncArg *("," syncArg)
syncArg       = var "(" var ")" ; 辞書（ID の引数名）
constrainNote = "note" SP ("left" / "right" / "top" / "bottom") SP "of" SP stateID LF 1*(constrainDecl LF) "end" SP "note" LF
constrainDecl = "constrain" SP lang ":" eventPattern ";" guard

representationsLine = "'" SP "CSDF-LANG" 1*(SP name) LF
annotationLine = "'" SP "CSDF-" name *unicode_char LF ; name は LANG・IGNORE-BEGIN・IGNORE-END 以外であり、名前と引数は ANNOTATION_ja.md で定める
ignoreRegion  = ignoreBegin *ignoreLine ignoreEnd
ignoreBegin   = "'" SP "CSDF-IGNORE-BEGIN" LF
ignoreEnd     = "'" SP "CSDF-IGNORE-END" LF
ignoreLine    = *unicode_char LF ; ignoreEnd に当たらない行

startEdgeDecl = "[*]" SP "-->" SP stateID [":" lang ":" post] LF
edgeDecl      = stateID SP "-->" SP stateID ":" lang ":" eventPattern [";" guard [";" post]] LF
lang          = name
endEdgeDecl   = stateID SP "-->" SP "[*]" LF
localStartEdgeDecl = "[*]" SP "-->" SP stateID ":" lang ":" eventPattern [";" guard [";" post]] LF
localEndEdgeDecl   = stateID SP "-->" SP "[*]" ":" lang ":" eventPattern [";" guard] LF

eventPattern  = "tau" / "tau(" visiblePattern ")" / visiblePattern ; tau は内部イベント。tau( ) の中は元のイベントパターン
visiblePattern = name / channel ("." / "?" / "!") opaque ; name と channel に tau は使えない。"?" opaque は受信フィールド、"!" opaque は送信フィールド
opaque        = 1*unicode_char_except_semicolon_and_separator ; 値は省略できない
guard         = *textElement
post          = *textElement
textElement   = unicode_char_except_semicolon

type          = builtinType / typeName
builtinType   = ("tuple" / "dict") SP typeOperand SP typeOperand ; 組み込み型（BUILTIN_ja.md）
typeOperand   = "(" type ")" / 1*unicode_char_except_semicolon_space_and_parens
typeName      = 1*unicode_char_except_semicolon ; builtinType に当たらない文字列。言語の型の名前

stateID = name
var     = name
channel = name
name    = 1*(unicode_letter / unicode_digit / "_") ; 数字で始まらない
```

図は、`CSDF-LANG` の行（`representationsLine`）に1つ以上の表現の言語名を並べて、表現をその順に宣言する（[`ANNOTATION_ja.md`](ANNOTATION_ja.md#csdf-lang)）。
表現の名前とは、その表現の言語名である。
図は、1つの辺を表現ごとに1本ずつ、ラベルの先頭に表現の名前と `:`（文法規則の `lang ":"`）を付けて書く。
同じ辺の表現は、宣言した表現の順に連続して書く。
開始の辺、状態変数の宣言、promote の引数の宣言、`channel`・`sync`・`constrain` の宣言も同様である。
表現の数によらず表現の名前を書くので、ラベルのどこまでが表現の名前かは、`CSDF-LANG` の行によらず文法規則だけで決まる。
`.`・`?`・`!` の後ろは構文解析器にとって不透明であり、その解釈は glue が担う。
イベントパターン（`visiblePattern`）が不透明な部分（`opaque`）を高々1つもつのは、言語ごとに異なるリテラルや式を単純な規則で切り出し、glue の構文解析に任せるためである（モデルのイベントパターンのフィールドが高々1つであることは [`MODEL_ja.md`](MODEL_ja.md#イベント) が定める）。
`tau(` で始まるイベントパターンの元のイベントパターンは、`tau(` の後から、イベントパターンの最後の `)` の前までである。
元のイベントパターンをもつ `tau` は内部イベントであり、ガードと事後条件は元のイベントパターンが束縛する識別子を読める（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#文字列が指しうる名前)）。

辺の書かれた形とは、遷移元・ラベル・遷移先の組である。
書かれた形のラベルは、すべての表現のラベルを宣言の順に並べた組である。
意味解析の条件8は、辺を内容で一意にする。
辺の一意性は lint などで使う。

空白とコメント（`'` の行コメント、`/' … '/` のブロックコメント）は PlantUML と同じに扱う。
`~` は PlantUML と同じに扱う。

終端の辺 `s --> [*]` は ✓ の辺であり、ラベルをもたない。
イベントパターンとガードをもつ開始の辺（`localStartEdgeDecl`）と終端の辺（`localEndEdgeDecl`）は、局所の図のインスタンスを作る辺と消す辺である（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md)）。
`<<promote>>` の複合状態の本体は、局所の図のファイルを取り込む `!include` の行か、局所の図の宣言を展開して直接書いた `diagramBody` である。
展開して書いた局所の図（`diagramBody`）は `CSDF-LANG` の行をもたない。
展開して書いた局所の図の辺と各宣言は、囲む図の `CSDF-LANG` が宣言した表現ごとに、囲む図の辺と各宣言と同じく表現の名前を付けて書く（意味解析の条件2）。
アノテーションの行（`annotationLine`）の名前は `LANG`・`IGNORE-BEGIN`・`IGNORE-END` 以外の名前であり、名前と引数は [`ANNOTATION_ja.md`](ANNOTATION_ja.md) で定める。
すなわち、`CSDF-LANG` は、`diagramBody` の前の `representationsLine` にだけ書く。
これにより、構文解析器は、`diagramBody` を読む前に図の表現を知り、ラベルの表現の名前が宣言の順に並ぶかを検査できる。
無視する領域（`ignoreRegion`）は、最初に現れる `CSDF-IGNORE-END` の行で閉じる。
構文解析器は、無視する領域の行を読まない（[`ANNOTATION_ja.md`](ANNOTATION_ja.md#csdf-ignore-begin-と-csdf-ignore-end)）。


## 構文の条件

構文解析は、文法規則の `diagram` から導出できる図が次の条件を満たすかを検査する。

1. 1つの辺または宣言の、表現ごとに書いた行は連続し、遷移元と遷移先が同じであり、表現の名前が `CSDF-LANG` の宣言の順に並ぶ。
2. 同じ状態変数の宣言の表現ごとに書いた行どうしで、状態変数の名前が等しい。

構文エラーとは、図が文法規則の `diagram` から導出できないか、構文の条件1・2のどちらかを満たさないことである。
条件2は、表現ごとに異なるのが型だけだからである。


## 意味解析

意味解析は、構文エラーでない図が次の条件を満たすかを検査する。

1. 局所の図でない図では、終端の辺が出る状態からほかの辺は出ない。
2. 各辺・開始の辺・状態変数の宣言・promote の引数の宣言・`channel`・`sync`・`constrain` の宣言が、図の `CSDF-LANG`（展開して書いた局所の図では、囲む図の `CSDF-LANG`）で宣言したすべての表現の定義をもつ。
3. 局所の図の開始の辺と終端の辺はイベントパターンをもち、局所の図でない図の開始の辺と終端の辺はイベントパターンをもたない。
4. 局所の図でない図は、開始の辺をちょうど1本もつ。
5. `<<promote>>` の複合状態（`promoteDecl`）は、状態の宣言（`stateDecl`）の中にある。
6. 状態の宣言（`stateDecl`）の本体が宣言する状態は、`<<promote>>` の複合状態（`promoteDecl`）だけである。
7. 同じ宣言の型（`type`）の表現どうしで、`typeName` を除いた形が等しい。
8. 同じスコープの2本の辺の書かれた形は、字句として異なる。
9. 図と、それが `!include` で取り込むか展開して書いた局所の図の状態 ID は、互いに異なる。

局所の図とは `<<promote>>` の複合状態の本体の図であり、本体を `!include` で書いたか展開して直接書いたかによらない。
条件1により、✓ を受け付ける状態は ✓ 以外を安定状態で拒否する。
条件5は、Promotion が `<<promote>>` の複合状態を囲む状態を親の状態とするためである（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#promotion-の記法)）。
ほかのイベントパターンの辺と並べて終了を選ばせたいときは、`tau` の辺で終了だけの状態に移る（例：`idle --> idle_term : en: tau` と `idle_term --> [*]`）。
条件6により、本体をもつ状態の宣言は、`<<promote>>` の複合状態を囲む状態（親の状態）だけになる。
条件7は、内部表現の型（`Ty`）が組み込み型の形をすべての表現で1つにもち、表現ごとに異なるのは言語の型の名前だけだからである（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#型)）。
条件6が状態の中に状態を宣言した図を拒むのは、CSDF の状態が UML の状態機械の階層の意味（複合状態から出る辺が中のすべての状態から出る、など）をもたず、その意味を期待して書いた図を別の意味で受け付けないためである。

条件9は、局所の図が大局の図と1つの名前空間に状態を置くからである（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#promotion-の記法)）。

`csdflint` は、構文エラーの箇所と、意味解析の条件を満たさない箇所を報告する。
意味解析を要するコマンド（内部表現を作るコマンド [csdfir](IR_COMMANDS_ja.md#csdfir)）は、構文エラーの図と、条件を満たさない図にエラーを返す。
`csdfparse` は意味解析をしない。


## データ構造

```typescript
// 具象構文木（CST）。ガード・事後条件・イベントパターンのフィールドの値は構文解析せず文字列のまま持つ。
type CST = {
  "name": string | undefined;
  "langs": string[]; // CSDF-LANG で宣言した表現の名前。宣言の順
  "decls": Decl[]; // 書かれた順
};

type Decl = StateDecl | PromoteDecl | ChannelsDecl | StartEdgeDecl | LocalStartEdgeDecl | EdgeDecl | EndEdgeDecl | LocalEndEdgeDecl | SyncNote | ConstrainNote;

type StateDecl = {
  "type": "STATE";
  "line": number;
  "id": string;
  "name": string;
  "vars": {"lang": string; "name": string; "type": string}[]; // 書かれた順
  "children": Decl[]; // 入れ子の宣言。書かれた順
};

type PromoteDecl = {
  "type": "PROMOTE";
  "line": number;
  "id": string;
  "dict": string;
  "params": {"lang": string; "id_param": string; "id_type": string; "item_type": string}[]; // 書かれた順
  "include": string | undefined; // 本体の !include のパス。本体を展開して書いた宣言と本体のない宣言では undefined
  "decls": Decl[] | undefined; // 展開して書いた本体の宣言。書かれた順。本体が !include の宣言と本体のない宣言では undefined
};

type ChannelsDecl = {
  "type": "CHANNELS";
  "line": number;
  "id": string;
  "channels": {"lang": string; "name": string; "type": string | undefined}[]; // 書かれた順
};

type StartEdgeDecl = {
  "type": "START_EDGE";
  "line": number;
  "dst": string;
  "lang": string | undefined; // ラベル先頭の表現の名前。ラベルのない開始の辺では undefined
  "post": string | undefined; // ラベルのない開始の辺では undefined
};

type LocalStartEdgeDecl = { // イベントパターンをもつ開始の辺（localStartEdgeDecl）
  "type": "LOCAL_START_EDGE";
  "line": number;
  "dst": string;
  "lang": string; // ラベル先頭の表現の名前
  "pattern": EventPatternDecl;
  "guard": string | undefined;
  "post": string | undefined;
};

type EdgeDecl = {
  "type": "EDGE";
  "line": number;
  "src": string;
  "dst": string;
  "lang": string; // ラベル先頭の表現の名前
  "pattern": EventPatternDecl;
  "guard": string | undefined;
  "post": string | undefined;
};

type EventPatternDecl = {"type": "TAU"; "original": EventPatternDecl | undefined} // original は tau( ) の中の元のイベントパターン
                      | {"type": "EVENT"; "name": string}
                      | {"type": "CHAN" | "RECV" | "SEND"; "name": string; "value": string}; // value は不透明

type SyncNote = {
  "type": "SYNC";
  "line": number;
  "id": string;
  "syncs": {"lang": string; "channel": string; "args": {"dict": string; "id_param": string}[]}[]; // 書かれた順
};

type ConstrainNote = {
  "type": "CONSTRAIN";
  "line": number;
  "target": string; // 注記を付けた状態の ID
  "constrains": {"lang": string; "pattern": EventPatternDecl; "guard": string}[]; // 書かれた順
};

type EndEdgeDecl = {
  "type": "END_EDGE";
  "line": number;
  "src": string;
};

type LocalEndEdgeDecl = { // イベントパターンをもつ終端の辺（localEndEdgeDecl）
  "type": "LOCAL_END_EDGE";
  "line": number;
  "src": string;
  "lang": string; // ラベル先頭の表現の名前
  "pattern": EventPatternDecl;
  "guard": string | undefined;
};
```
