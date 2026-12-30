# 内部構文木（IST）

内部構文木（Inner Syntax Tree; IST）とは、ツールが図を合成するときに生成する述語を表す構文木である。
ツールは IST を言語グルーの render に渡し、その言語の表現に文字列化させる。
ツールは言語固有の表現に依存しない。

```typescript
type IST = Opaque | Conjunction | Ident | MemberAccess | Subscript | Fst | Snd | Tuple | Typed | AtLocal | Eq | Implies | Absent |
           Conjoin | RenameVars | KeepVars | PutVars | RemoveVars;

type Opaque = {"type": "OPAQUE"; "parts": OpaquePart[]};
type OpaquePart = {"type": "OPAQUE_TEXT"; "text": string} |
                  {"type": "OPAQUE_CONST"; "text": string; "name": string} | // 定数の出現。text は表現の文字列、name は text を綴りとする変数の名前
                  {"type": "OPAQUE_BOUND"; "text": string; "name": string} | // 束縛変数の出現。text と name は OPAQUE_CONST と同じ
                  {"type": "OPAQUE_CONSTRUCTOR"; "state": StateID | undefined} | // 状態の構成子の出現。state は遷移先の状態 ID。undefined は構成子 poststate を表す
                  IST;
type Conjunction = {"type": "CONJUNCTION"; "operands": IST[]};
type Ident = {"type": "RECV_VAR"; "name": string} |
             {"type": "PRE_STATE_VAR"; "name": string} |
             {"type": "POST_STATE_VAR"; "name": string};
// name は表現に依存しない識別子の名前である。表現に書く綴りは、言語グルーが type と name から決める（GLUE_ja.md#識別子の綴り）
type MemberAccess = {"type": "MEMBER_ACCESS"; "expr": IST; "member_name": string};
type Subscript = {"type": "SUBSCRIPT"; "expr": IST; "index": IST};
type Fst = {"type": "FST"; "expr": IST}; // fst expr
type Snd = {"type": "SND"; "expr": IST}; // snd expr
type Tuple = {"type": "TUPLE"; "fst": IST; "snd": IST}; // tuple fst snd
type Typed = {"type": "TYPED"; "expr": IST; "value_type": ValueType}; // 式 expr に、その値の型 value_type を付けた式
type ValueType = {"type": "NAME"; "name": string} | // その表現の言語の型の名前
                 {"type": "TUPLE"; "fst": ValueType; "snd": ValueType} |
                 {"type": "DICT"; "key": ValueType; "value": ValueType};
type AtLocal = {"type": "ATLOCAL"; "dict": IST; "key": IST; "state": StateID}; // atlocal dict key state
type Eq = {"type": "EQ"; "lhs": IST; "rhs": IST}; // eq lhs rhs
type Implies = {"type": "IMPLIES"; "premise": IST; "conclusion": IST}; // implies premise conclusion
type Absent = {"type": "ABSENT"; "dict": IST; "key": IST}; // absent dict key
type Conjoin = {"type": "CONJOIN"; "operands": IST[]}; // conjoin operands
type RenameVars = {"type": "RENAMEVARS"; "post": IST; "names": [string, string][]}; // renamevars post names
type KeepVars = {"type": "KEEPVARS"; "var_name": string; "post": IST; "pre": IST}; // keepvars var_name post pre
type PutVars = {"type": "PUTVARS"; "var_name": string; "post": IST; "pre": IST; "key": IST; "state": StateID; "local_post": IST};
// putvars var_name post pre key state local_post
type RemoveVars = {"type": "REMOVEVARS"; "var_name": string; "post": IST; "pre": IST; "key": IST}; // removevars var_name post pre key
```

| 種類            | 型             | parse | render | 意味                                                             |
|:---------------:|:--------------:|:-----:|:------:|:----------------------------------------------------------------:|
| `opaque`        | `Opaque`       | v     | v      | 不透明述語。ツールは、識別子の部品を別の IST に、`OPAQUE_CONSTRUCTOR` の部品の `state` を `undefined` に置き換えてよく、ほかの部品を変えない。                 |
| `conjunction`   | `Conjunction`  | v     | v      | 連言。                                                           |
| `ident`         | `Ident`        | v     | v      | 識別子。受信変数または事前・事後の状態変数のいずれか。 |
| `member_access` | `MemberAccess` |       | v      | メンバーアクセス。                                               |
| `subscript`     | `Subscript`    |       | v      | 添字アクセス。                                                   |
| `fst`           | `Fst`          |       | v      | [組み込み関数](BUILTIN_ja.md#組み込み関数) `fst` の適用。          |
| `snd`           | `Snd`          |       | v      | 組み込み関数 `snd` の適用。                                      |
| `tuple`         | `Tuple`        |       | v      | 組み込み関数 `tuple` の適用。                                    |
| `typed`         | `Typed`        |       | v      | 値の型を付けた式。                                                |
| `atlocal`       | `AtLocal`      |       | v      | 組み込み関数 `atlocal` の適用。                                  |
| `eq`            | `Eq`           |       | v      | 組み込み関数 `eq` の適用。                                       |
| `implies`       | `Implies`      |       | v      | 組み込み関数 `implies` の適用。                                  |
| `absent`        | `Absent`       |       | v      | 組み込み関数 `absent` の適用。                                   |
| `conjoin`       | `Conjoin`      |       | v      | 組み込み関数 `conjoin` の適用。                                  |
| `renamevars`    | `RenameVars`   |       | v      | 組み込み関数 `renamevars` の適用。                               |
| `keepvars`      | `KeepVars`     |       | v      | 組み込み関数 `keepvars` の適用。                                 |
| `putvars`       | `PutVars`      |       | v      | 組み込み関数 `putvars` の適用。                                  |
| `removevars`    | `RemoveVars`   |       | v      | 組み込み関数 `removevars` の適用。                               |

parse が返す IST は、最上位の連言だけを解析する。
すなわち、空でない文字列について parse が返すのは `opaque` か、`opaque` をオペランドとする `conjunction` である。
空の文字列の IST は [`IR_ja.md`](IR_ja.md#文字列が指しうる名前) が定める。
オペランドの中の連言は解析せず `opaque` のままにする。
`opaque` の中では、parse のリクエストが与える名前を指す識別子だけを切り出し、`Ident` の部品にする（[`GLUE_ja.md`](GLUE_ja.md#parse)。例：事前と事後の状態変数の名前に `n` が与えられたとき、`n' = n + 1` は `n'`・` = `・`n`・` + 1` の4つの部品になる）。
parse は、名前を指さない出現のうち、いずれかの変数の[綴り](GLUE_ja.md#識別子の綴り)と同じ文字列であるものを、`OPAQUE_CONST` か `OPAQUE_BOUND` の部品にする。
この2つの部品は、図の合成が[名前の捕獲](IR_ja.md#名前の捕獲)を検査するためにあり、render は `text` をそのまま書く。
有限モードの言語グルーの parse は、[状態の構成子](BUILTIN_ja.md#状態の構成子)の出現を、`OPAQUE_CONSTRUCTOR` の部品にする。
render は、`OPAQUE_CONSTRUCTOR` の部品を、`state` があるとき `state` の文字列で、`undefined` のとき `poststate` で書く。
名前の捕獲の検査は、`OPAQUE_CONSTRUCTOR` の部品を、render が書く名前の定数の出現として扱う。
それ以外の種類はツールが合成のときに生成し、render だけが受け取る。
`typed` は、式の文字列だけでは式の値が決まらないことがある言語のためのものである。
たとえば、Isabelle の `1 - 2` の値は、型が `nat` のとき `0` であり、型が `int` のとき `-1` である。
図のリテラルと送る値の式の型は、チャネルの型である。
演算のコマンドは、合成の前に、リテラルと送る値の式をチャネルの型の `typed` で包む（[`IR_COMMANDS_ja.md`](IR_COMMANDS_ja.md#演算のコマンド)）。
したがって、合成した図では、ガードや事後条件に入ったこれらの式の値が、元の図での値と変わらない。
`typed` 以外の IST は、値の型をもたない。
有限モードの言語グルーの render と無限モードの言語グルーの render は、同じ IST をそれぞれのモードの式に書く。
組み込み関数のモードごとの型と、有限モードの render が書かない引数は、[`BUILTIN_ja.md`](BUILTIN_ja.md#組み込み関数) が定める。

合成のとき、ツールは `opaque` の `Ident` の部品を別の IST に置き換えてよい（例：Promotion で局所の変数をインスタンスの変数に置き換える）。
`renamevars`・`keepvars`・`putvars`・`removevars` の `var_name` と `names` は状態変数の名前の文字列であり、`Ident` でない。
したがって、ツールは `Ident` を置き換えるとき、これらの名前を変えない。
並行合成が状態変数の名前を改めるとき、ツールは一方の図の事後条件を `renamevars` で包み、包んだ事後条件の中のこれらの名前は改める前の名前のままである（[`IR_ja.md`](IR_ja.md#合成) の `parallel_operand_post`）。
入れ子の並行合成でも、各 `renamevars` は、その中の名前を1段ずつ改める。
render は、子の節や部品と周りの結合の強さがずれないように括弧を補う。
`opaque` の部品の文字列は、図に書かれた表現のまま render に渡す。
render は `opaque` の部品の文字列を書き換えない。

なお、`opaque` の内部に連言やメンバーアクセスなどが隠れうる。
そのため、`parse` → `render` の round-trip はバイト列として一致するが、`render` → `parse` の round-trip は構文木として一致しないことがある（不透明だった部分が構文解析されうるし、透明だった部分が不透明になりうる）。
ただし、どちらの round-trip でも、各言語における表示的意味論の表示があるなら（英語/日本語は一意に定まらないのでその限りではない）その表示は変わらない。

自然言語のグルー（`csdfglue-ja`・`csdfglue-en`）の render と parse の規則は、[`NATURAL_LANGUAGE_ja.md`](NATURAL_LANGUAGE_ja.md) で定める。
