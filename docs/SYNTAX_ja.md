# 図の記法

CSDF は PlantUML の状態図の文法の厳密な部分集合である。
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

representationsLine = "'" SP "CSDF-REPRESENTATIONS" 2*(SP name) LF

startEdgeDecl = "[*]" SP "-->" SP stateID [":" [representation ":"] post] LF
edgeDecl      = stateID SP "-->" SP stateID ":" [representation ":"] event [";" guard [";" post]] LF
representation = name
endEdgeDecl   = stateID SP "-->" SP "[*]" LF

event         = name / channel ("." / "?" / "!") opaque
opaque        = *unicode_char_except_semicolon_and_separator
guard         = *textElement
post          = *textElement
textElement   = unicode_char_except_semicolon

stateID = name
var     = name
channel = name
name    = 1*(unicode_letter / unicode_digit / "_") ; 数字で始まらない
```

`CSDF-REPRESENTATIONS` を宣言した図では、1つの辺を表現ごとに1本ずつ、ラベルの先頭に表現の名前を付けて書く。
同じ辺の表現は、宣言した表現の順に連続して書く。
連続した宣言は、遷移元と遷移先が同じで、表現の名前が宣言の順に並んでいなければならない。
欠落や順序の誤り、遷移元・遷移先の不一致は構文エラーである。
開始の辺も同様である。
宣言のない図では表現の名前を書けない。
`.`・`?`・`!` の後ろは構文解析器にとって不透明であり、その解釈は glue が担う。

空白とコメント（`'` の行コメント、`/' … '/` のブロックコメント）は PlantUML と同じに扱う。
`~` は PlantUML と同じに扱う。


## データ構造

```go
type StateID string
type Var string

type Diagram struct {
	Name      string
	States    map[StateID]State
	Promotes  map[StateID]Promote
	StartEdge StartEdge
	Edges     []Edge
	EndEdges  []EndEdge
	Channels  []ChannelDecl
}

type ChannelDecl struct {
	Name string
	Type string // 値を運ばないとき空
}

type State struct {
	ID       StateID
	Name     string
	Vars     []StateVar
	Children []StateID
}

type StateVar struct {
	Name Var
	Type string
}

type Promote struct {
	ID      StateID
	Map     Var
	IDParam string
	IDType  string
	Item    string
	Include string
}

type StartEdge struct {
	Dst   StateID
	Posts []StartLabel // 表現ごと。宣言のない図では1つ
}

type StartLabel struct {
	Representation string // 宣言のない図では空
	Post           string
}

// Edge は辺のグループである。表現ごとに重ねて書いた宣言を1つにまとめる。
type Edge struct {
	Src    StateID
	Dst    StateID
	Labels []Label // 表現ごと。宣言のない図では1つ
}

type Label struct {
	Representation string // 宣言のない図では空
	Event          Event
	Guard          string
	Post           string
}

type EndEdge struct {
	Src StateID
}

type EventKind int

const (
	Plain   EventKind = iota // c
	Literal                  // c.lit
	Receive                  // c?x
	Send                     // c!n
)

type Event struct {
	Channel string
	Kind    EventKind
	Value   string // Plain のとき空
}
```
