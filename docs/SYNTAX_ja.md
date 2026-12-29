# 図の記法

CSDF は PlantUML の状態図の文法の厳密な部分集合である。
すなわち、CSDF として受理されるなら、PlantUML として受理されなければならない。
文法規則は、PlantUML が受け付けない記述（例：状態名の中の `\"`）を導出しない。


## 文法規則

```abnf
diagram       = "@startuml" [SP diagramName] LF representationsLine diagramBody "@enduml" LF
diagramName   = name ; 図の題名
diagramBody   = *(stateDecl / promoteDecl / channelsDecl / annotationLine / ignoreRegion) 1*(startEdgeDecl / localStartEdgeDecl) *(edgeDecl / endEdgeDecl / localEndEdgeDecl / syncNote / constrainNote / annotationLine / ignoreRegion)

stateDecl     = "state" SP stateName SP "as" SP stateID [SP "{" LF *(stateDecl / promoteDecl / edgeDecl / endEdgeDecl / localEndEdgeDecl / annotationLine / ignoreRegion) "}"] LF *stateVarDecl
stateVarDecl  = stateID ":" lang ":" var ";" type LF
stateName     = DQUOTE 1*(unicode_char_except_dquote_and_backslash / "\\") DQUOTE

promoteDecl   = "state" SP DQUOTE var DQUOTE SP "as" SP stateID SP "<<promote>>" [SP "{" LF ("!include" SP path LF / diagramBody) "}"] LF *promoteParamDecl
promoteParamDecl = stateID ":" lang ":" var ";" type ";" type LF ; ID の引数名、ID の型、インスタンスの型

channelsDecl  = "note" SP "as" SP name LF 1*(channelDecl LF) "end" SP "note" LF
channelDecl   = "channel" SP lang ":" channel ":" type

syncNote      = "note" SP "as" SP name LF 1*(syncDecl LF) "end" SP "note" LF
syncDecl      = "sync" SP lang ":" channel ":" var *("," var) ; 組み合わせる辞書
constrainNote = "note" SP ("left" / "right" / "top" / "bottom") SP "of" SP stateID LF 1*(constrainDecl LF) "end" SP "note" LF
constrainDecl = "constrain" SP lang ":" eventPattern ";" guard

representationsLine = "'" SP "CSDF-LANG" 1*(SP name) LF
annotationLine = "'" SP "CSDF-" annotationName [SP *unicode_char] LF ; 引数は ANNOTATION_ja.md で定める
annotationName = "HINT-READS" / "HINT-WRITES" / "LINT-DISABLE"
ignoreRegion  = ignoreBegin *ignoreLine ignoreEnd
ignoreBegin   = "'" SP "CSDF-IGNORE-BEGIN" LF
ignoreEnd     = "'" SP "CSDF-IGNORE-END" LF
ignoreLine    = *unicode_char LF

startEdgeDecl = "[*]" SP "-->" SP stateID [":" lang ":" post] LF
edgeDecl      = stateID SP "-->" SP stateID ":" lang ":" eventPattern [";" guard [";" post]] LF
lang          = name
endEdgeDecl   = stateID SP "-->" SP "[*]" LF
localStartEdgeDecl = "[*]" SP "-->" SP stateID ":" lang ":" eventPattern [";" guard [";" post]] LF
localEndEdgeDecl   = stateID SP "-->" SP "[*]" ":" lang ":" eventPattern [";" guard] LF

eventPattern  = "tau" / "tau(" visiblePattern ")" / visiblePattern ; tau は内部イベント。tau( ) の中は元のイベントパターン
visiblePattern = name / channel ("." / "?" / "!") opaque ; "?" opaque は受信フィールド、"!" opaque は送信フィールド
opaque        = 1*unicode_char_except_semicolon ; 値は省略できない
guard         = *textElement
post          = *textElement
textElement   = unicode_char_except_semicolon

type          = builtinType / typeName
builtinType   = ("tuple" / "dict") SP typeOperand SP typeOperand ; 組み込み型（BUILTIN_ja.md）
typeOperand   = "(" type ")" / 1*unicode_char_except_semicolon_space_and_parens
typeName      = 1*unicode_char_except_semicolon ; 言語の型の名前

stateID = name
var     = name
channel = name
name    = (ascii_letter / "_") *(ascii_letter / ascii_digit / "_") ; ID と名前
```

`ascii_letter` は `A` から `Z` までと `a` から `z` までの文字であり、`ascii_digit` は `0` から `9` までの文字である。
`name` を ASCII の文字に限るのは、識別子に使える文字が言語ごとに違うからである（例：Isabelle は漢字の識別子を受け付けない）。
漢字などの文字で状態を説明するとき、ユーザーは状態の表示名（`stateName`）に書く。
`unicode_char` の文字と、`unicode_char_except_` で始まる名前の文字は、LF でない Unicode の文字である。
`unicode_char_except_` で始まる名前の文字は、さらに、名前の `except_` の後に挙げた文字（`semicolon` は `;`、`dquote` は `"`、`backslash` は `\`、`space` は空白、`parens` は `(` と `)`）でない。

図は、`CSDF-LANG` の行（`representationsLine`）に1つ以上の表現の言語名を並べて、表現をその順に宣言する（[`ANNOTATION_ja.md`](ANNOTATION_ja.md#csdf-lang)）。
表現の名前とは、その表現の言語名である。
図は、1つの辺を表現ごとに1本ずつ、ラベルの先頭に表現の名前と `:`（文法規則の `lang ":"`）を付けて書く。
辺または宣言の、1つの表現について書いた1本を、その辺または宣言の表現という。
同じ辺の表現は、宣言した表現の順に連続して書く。
開始の辺、状態変数の宣言、promote の引数の宣言、`channel`・`sync`・`constrain` の宣言も同様である。
表現の数によらず表現の名前を書くので、ラベルのどこまでが表現の名前かは、`CSDF-LANG` の行によらず文法規則だけで決まる。
`.`・`?`・`!` の後ろは構文解析器にとって不透明であり、その解釈は言語グルーが担う。
イベントパターン（`visiblePattern`）が不透明な部分（`opaque`）を高々1つもつのは、言語ごとに異なるリテラルや式を単純な規則で切り出し、言語グルーの構文解析に任せるためである（モデルのイベントパターンのフィールドが高々1つであることは [`MODEL_ja.md`](MODEL_ja.md#イベント) が定める）。
`eventPattern` から導出する文字列は `;` と LF を含まないので、辺と `constrain` の宣言のイベントパターンは、表現の名前と `:` の後から始まり、その後の最初の `;` か行末の前で終わる。
したがって、`tau(` で始まるイベントパターンの元のイベントパターンは、`tau(` の後から、イベントパターンの最後の文字である `)` の前までであり、元のイベントパターンが `)` を含んでも1つに決まる（例：`tau(c!f(x))` の元のイベントパターンは `c!f(x)` である）。
元のイベントパターンをもつ `tau` は内部イベントであり、ガードと事後条件は元のイベントパターンが束縛する識別子を読める（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#文字列が指しうる名前)）。

辺の書かれた形とは、辺に書いた遷移元の状態 ID（開始の辺では `[*]`）・ラベル・遷移先の状態 ID（終端の辺では `[*]`）の組である。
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
アノテーションの行（`annotationLine`）の名前の意味と引数は [`ANNOTATION_ja.md`](ANNOTATION_ja.md) で定める。
`CSDF-LANG` は、`diagramBody` の前の `representationsLine` にだけ書く。
これにより、構文解析器は、`diagramBody` を読む前に図の表現を知り、ラベルの表現の名前が宣言の順に並ぶかを検査できる。
構文解析の結果は、無視する領域の行の内容によらない（[`ANNOTATION_ja.md`](ANNOTATION_ja.md#csdf-ignore-begin-と-csdf-ignore-end)）。


## 構文の条件

構文解析は、図を、次の条件を満たす文法規則の `diagram` からの導出で読む。

1. `visiblePattern` の `name` と `channel`、`channelDecl` の `channel`、および `promoteDecl` の `var` は `tau` でない。
2. `typeName` は、`builtinType` から導出できる文字列でない。
3. `ignoreLine` は、`ignoreEnd` から導出できる行でない。
4. `'` の行コメントは、`' CSDF-` で始まらない。
5. 1つの辺または宣言の表現は連続し、辺の表現どうしで遷移元の状態 ID と遷移先の状態 ID（開始の辺と終端の辺では `[*]`）が等しく、表現の名前が `CSDF-LANG` の宣言の順に並ぶ。
6. 同じ状態変数の宣言の表現どうしで状態変数の名前が等しく、同じ `channel` の宣言の表現どうしでチャネルの名前が等しい。
7. 同じ `sync` の宣言の表現どうしで、チャネルと辞書の並びが等しい。

構文エラーとは、図が条件1〜7を満たす導出をもたないことである。
条件1は、`tau` を内部イベントの名前として予約し、イベントパターン `tau` を `eventPattern` の1つ目の選択肢だけから導出するためである（例：`tau.1` と `tau?x` は構文エラーである）。
条件1が辞書の名前（`promoteDecl` の `var`）を含むのは、Promotion が辞書の名前のチャネルを作るからである（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#合成)）。
条件2は、`builtinType` から導出できる型を組み込み型として読むためである。
条件3は、無視する領域を最初に現れる `CSDF-IGNORE-END` の行で閉じるためである。
条件4により、`' CSDF-` で始まる行は、`representationsLine`・`annotationLine`・`ignoreBegin`・`ignoreEnd` のどれかであり、名前を書き誤った行と本体の中の `' CSDF-LANG` の行は構文エラーである。
条件6は、表現ごとに異なるのが型だけだからである。
条件7は、`sync` の宣言のチャネルと辞書がどちらも表現によらない名前だからである。


## 意味解析

意味解析は、構文エラーでない図が次の条件を満たすかを検査する。

1. 局所の図でない図の、終端の辺が出る状態からは、ほかの辺が出ず、その状態の宣言は `<<promote>>` の複合状態を囲まない。
2. 各辺・開始の辺・状態変数の宣言・promote の引数の宣言・`channel`・`sync`・`constrain` の宣言は、図の `CSDF-LANG`（展開して書いた局所の図では、囲む図の `CSDF-LANG`）が宣言したどの表現についても、その表現をもつ。
3. 局所の図の開始の辺と終端の辺はイベントパターンをもち、局所の図でない図の開始の辺と終端の辺はイベントパターンをもたない。
4. 局所の図でない図は、開始の辺をちょうど1本もち、局所の図は、開始の辺を1本以上もつ。
5. `<<promote>>` の複合状態（`promoteDecl`）は、状態の宣言（`stateDecl`）の中にある。
6. 状態の宣言（`stateDecl`）の本体が宣言する状態は、`<<promote>>` の複合状態（`promoteDecl`）だけである。
7. 同じ宣言の型（`type`）の表現どうしで、`typeName` を除いた形が等しい。
8. 同じスコープの2本の辺の書かれた形は、字句として異なる。
9. 図と、それが `!include` で取り込むか展開して書いた局所の図の状態 ID は、互いに異なる。
10. 辺の遷移元の状態 ID と遷移先の状態 ID、および状態変数の宣言の状態 ID は、辺または宣言を書いた図（局所の図の中ではその局所の図）が宣言した、`<<promote>>` の複合状態でない状態の ID である。
11. promote の引数の宣言の状態 ID と `constrain` の注記（`constrainNote`）の状態 ID は、同じ図の `<<promote>>` の複合状態の ID である。
12. `<<promote>>` の複合状態は、promote の引数の宣言をちょうど1つもつ。
13. 同じ状態の2つの状態変数の宣言の状態変数の名前は互いに異なり、同じ図の2つの `channel` の宣言のチャネルの名前は互いに異なる。
14. 辺のイベントパターンと元のイベントパターンがフィールドをもつとき、その辺を書いた図は、そのチャネルを `channel` で宣言する。辺のイベントパターンか元のイベントパターンがフィールドをもたないイベントであるとき、その辺を書いた図は、そのイベントの名前を `channel` で宣言しない。
15. `<<promote>>` の複合状態を囲む状態は、その複合状態の辞書の名前と同じ名前の状態変数を、組み込み型 `dict <ID の型> (tuple <局所の状態 ID の型> <インスタンスの型>)` で宣言する（`<ID の型>` と `<インスタンスの型>` は、その複合状態の promote の引数の宣言の型である）。同じ状態が囲む `<<promote>>` の複合状態の辞書の名前は、互いに異なる。

局所の図とは `<<promote>>` の複合状態の本体の図であり、本体を `!include` で書いたか展開して直接書いたかによらない。
条件1により、✓ を受け付ける状態は ✓ 以外を安定状態で拒否する。
条件1が `<<promote>>` の複合状態を囲む状態を含むのは、Promotion がその状態から出る辺を作るからである。
条件5は、Promotion が `<<promote>>` の複合状態を囲む状態を親の状態とするためである（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#promotion-の記法)）。
ほかのイベントパターンの辺と並べて終了を選ばせたいときは、`tau` の辺で終了だけの状態に移る（例：`idle --> idle_term : en: tau` と `idle_term --> [*]`）。
条件6により、本体をもつ状態の宣言は、`<<promote>>` の複合状態を囲む状態（親の状態）だけになる。
条件7は、内部表現の型（`Ty`）が組み込み型の形をすべての表現で1つにもち、表現ごとに異なるのは言語の型の名前だけだからである（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#型)）。
条件6が状態の中に状態を宣言した図を拒むのは、CSDF の状態が UML の状態機械の階層の意味（複合状態から出る辺が中のすべての状態から出る、など）をもたず、その意味を期待して書いた図を別の意味で受け付けないためである。

条件9は、局所の図が大局の図と1つの名前空間に状態を置くからである（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#promotion-の記法)）。
条件10〜12は、内部表現の辺と状態と promote が同じモデルの中で互いを指し、promote が ID の引数名・ID の型・インスタンスの型を1つずつもつからである（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#不変条件)）。
条件10が `<<promote>>` の複合状態を除くのは、Promotion がその状態を取り除くからである。
条件13は、状態変数とチャネルがどちらも名前ごとに1つの型をもつからである。
条件14の前半は、フィールドの型が `channel` の宣言だけから決まるからであり、後半は、1つの名前がイベントとチャネルの両方を指さないようにするためである。
条件15の前半は、Promotion が作る辺がその状態変数を読み書きするからであり、後半は、同じ局所の辺を同じ状態から2度作らないためである。
PlantUML は宣言のない状態を辺から作るが、CSDF は宣言のない状態を書き誤りとして拒む。

`csdflint` は、構文エラーの箇所と、意味解析の条件を満たさない箇所を報告する。
意味解析を要するコマンド（内部表現を作るコマンド [csdfir](IR_COMMANDS_ja.md#csdfir)）は、構文エラーの図と、条件を満たさない図にエラーを返す。
`csdfparse` は意味解析をしない。


## データ構造

```typescript
// 具象構文木（CST）。ガード・事後条件と、イベントパターンのフィールドの `.`・`?`・`!` の後ろの文字列は、構文解析せず文字列のまま持つ。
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
                      | {"type": "CHAN" | "RECV" | "SEND"; "name": string; "value": string}; // value はフィールドの `.`・`?`・`!` の後ろの文字列（リテラル・式・識別子）であり、不透明である

type SyncNote = {
  "type": "SYNC";
  "line": number;
  "id": string;
  "syncs": {"lang": string; "channel": string; "dicts": string[]}[]; // 書かれた順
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
