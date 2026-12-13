# 図の記法

CSDF は PlantUML の状態図の文法の厳密な部分集合である。
すなわち、CSDF として受理されるなら、PlantUML として受理されなければならない。
PlantUML が受け付けない記述（例：状態名の中の `\"`）は CSDF でも構文エラーである。


## 文法規則

```abnf
diagram       = "@startuml" [SP diagramName] LF [representationsLine] *(stateDecl / promoteDecl / channelsDecl) startEdgeDecl *(edgeDecl / endEdgeDecl) "@enduml" LF
diagramName   = 1*unicode_char

stateDecl     = "state" SP stateName SP "as" SP stateID [SP "{" LF *(stateDecl / promoteDecl / edgeDecl / endEdgeDecl) "}"] LF *stateVarDecl
stateVarDecl  = stateID ":" var ";" type LF
stateName     = DQUOTE 1*(unicode_char_except_dquote_and_backslash / "\\") DQUOTE

promoteDecl   = "state" SP DQUOTE promoteTitle DQUOTE SP "as" SP stateID SP "<<promote>>" [SP "{" LF "!include" SP path LF "}"] LF
promoteTitle  = var ":" "Dict(" id ":" type "," type ")"

channelsDecl  = "note" SP "as" SP name LF 1*(channelDecl LF) "end" SP "note" LF
channelDecl   = "channel" SP channel [":" type]

representationsLine = "'" SP "CSDF-LANG" 2*(SP name) LF

startEdgeDecl = "[*]" SP "-->" SP stateID [":" [representation ":"] post] LF
edgeDecl      = stateID SP "-->" SP stateID ":" [representation ":"] event [";" guard [";" post]] LF
representation = name
endEdgeDecl   = stateID SP "-->" SP "[*]" LF

event         = "tau" / name / channel ("." / "?" / "!") opaque ; tau は内部イベント。name と channel に tau は使えない
opaque        = *unicode_char_except_semicolon_and_separator
guard         = *textElement
post          = *textElement
textElement   = unicode_char_except_semicolon

stateID = name
var     = name
channel = name
name    = 1*(unicode_letter / unicode_digit / "_") ; 数字で始まらない
```

`CSDF-LANG` を宣言した図では、1つの辺を表現ごとに1本ずつ、ラベルの先頭に表現の名前を付けて書く。
同じ辺の表現は、宣言した表現の順に連続して書く。
連続した宣言は、遷移元と遷移先が同じで、表現の名前が宣言の順に並んでいなければならない。
欠落や順序の誤り、遷移元・遷移先の不一致は構文エラーである。
開始の辺も同様である。
宣言のない図では表現の名前を書けない。
`.`・`?`・`!` の後ろは構文解析器にとって不透明であり、その解釈は glue が担う。

空白とコメント（`'` の行コメント、`/' … '/` のブロックコメント）は PlantUML と同じに扱う。
`~` は PlantUML と同じに扱う。


## データ構造

```typescript
// 具象構文木（CST）。ガード・事後条件・イベントの値は構文解析せず文字列のまま持つ。
type CST = {
  "name": string | undefined;
  "langs": string[] | undefined; // CSDF-LANG の宣言。宣言のない図では undefined
  "decls": Decl[]; // 書かれた順
};

type Decl = StateDecl | PromoteDecl | ChannelsDecl | StartEdgeDecl | EdgeDecl | EndEdgeDecl;

type StateDecl = {
  "type": "STATE";
  "line": number;
  "id": string;
  "name": string;
  "vars": {"name": string; "type": string}[];
  "children": Decl[]; // 入れ子の宣言。書かれた順
};

type PromoteDecl = {
  "type": "PROMOTE";
  "line": number;
  "id": string;
  "dict": string;
  "id_param": string;
  "id_type": string;
  "item_type": string;
  "include": string | undefined;
};

type ChannelsDecl = {
  "type": "CHANNELS";
  "line": number;
  "id": string;
  "channels": {"name": string; "type": string | undefined}[];
};

type StartEdgeDecl = {
  "type": "START_EDGE";
  "line": number;
  "dst": string;
  "lang": string | undefined; // ラベル先頭の表現の名前
  "post": string | undefined;
};

type EdgeDecl = {
  "type": "EDGE";
  "line": number;
  "src": string;
  "dst": string;
  "lang": string | undefined; // ラベル先頭の表現の名前
  "event": EventDecl;
  "guard": string | undefined;
  "post": string | undefined;
};

type EventDecl = {"type": "TAU"}
               | {"type": "EVENT"; "name": string}
               | {"type": "CHAN" | "RECV" | "SEND"; "name": string; "value": string}; // value は不透明

type EndEdgeDecl = {
  "type": "END_EDGE";
  "line": number;
  "src": string;
};
```
