# 内部構文木（IST）

内部構文木（Inner Syntax Tree; IST）とは、ツールが図を合成するときに生成する述語を表す構文木である。
ツールは IST を言語グルーの render に渡し、その言語の表現に文字列化させる。
ツールは言語固有の表現に依存しない。

```typescript
type IST = Opaque | Conjunction | Ident | MemberAccess | Subscript | Fst | Snd | Tuple | At | Equal | Implies | Absent |
           Product | Relabel | Keep | Put | Remove;

type Opaque = {"type": "OPAQUE"; "parts": OpaquePart[]};
type OpaquePart = {"type": "OPAQUE_TEXT"; "text": string} | IST;
type Conjunction = {"type": "CONJUNCTION"; "operands": IST[]};
type Ident = {"type": "CHANNEL_PARAM"; "name": string; "notation": string} |
             {"type": "PRE_STATE_VAR"; "name": string; "notation": string} |
             {"type": "POST_STATE_VAR"; "name": string; "notation": string};
// name はツールが識別子を扱う名前、notation は glue がそれを表現に書く表記である
// glue は name を notation で読み書きしてよい（例：Perl や自然言語の glue は状態変数 x を $x と書く）
type MemberAccess = {"type": "MEMBER_ACCESS"; "expr": IST; "member_name": string};
type Subscript = {"type": "SUBSCRIPT"; "expr": IST; "index": IST};
type Fst = {"type": "FST"; "expr": IST}; // fst expr
type Snd = {"type": "SND"; "expr": IST}; // snd expr
type Tuple = {"type": "TUPLE"; "fst": IST; "snd": IST}; // tuple fst snd
type At = {"type": "AT"; "dict": IST; "key": IST; "state": StateID}; // at dict key state
type Equal = {"type": "EQUAL"; "lhs": IST; "rhs": IST}; // eq lhs rhs
type Implies = {"type": "IMPLIES"; "premise": IST; "conclusion": IST}; // implies premise conclusion
type Absent = {"type": "ABSENT"; "dict": IST; "key": IST}; // absent dict key
type Product = {"type": "PRODUCT"; "operands": IST[]}; // product operands
type Relabel = {"type": "RELABEL"; "post": IST; "names": [string, string][]}; // relabel post names
type Keep = {"type": "KEEP"; "var_name": string; "post": IST; "pre": IST}; // keep var_name post pre
type Put = {"type": "PUT"; "var_name": string; "post": IST; "pre": IST; "key": IST; "state": StateID; "local_post": IST};
// put var_name post pre key state local_post
type Remove = {"type": "REMOVE"; "var_name": string; "post": IST; "pre": IST; "key": IST}; // remove var_name post pre key
```

| 種類            | 型             | parse | render | 意味                                                             |
|:---------------:|:--------------:|:-----:|:------:|:----------------------------------------------------------------:|
| `opaque`        | `Opaque`       | v     | v      | 不透明述語。ツールは識別子以外の中身を読まない。                 |
| `conjunction`   | `Conjunction`  | v     | v      | 連言。                                                           |
| `ident`         | `Ident`        | v     | v      | 識別子。チャネルパラメータまたは事前・事後の状態変数のいずれか。 |
| `member_access` | `MemberAccess` |       | v      | メンバーアクセス。                                               |
| `subscript`     | `Subscript`    |       | v      | 添字アクセス。                                                   |
| `fst`           | `Fst`          |       | v      | [組み込み関数](BUILTIN_ja.md#組み込み関数) `fst` の適用。          |
| `snd`           | `Snd`          |       | v      | 組み込み関数 `snd` の適用。                                      |
| `tuple`         | `Tuple`        |       | v      | 組み込み関数 `tuple` の適用。                                    |
| `at`            | `At`           |       | v      | 組み込み関数 `at` の適用。                                       |
| `equal`         | `Equal`        |       | v      | 組み込み関数 `eq` の適用。                                       |
| `implies`       | `Implies`      |       | v      | 組み込み関数 `implies` の適用。                                  |
| `absent`        | `Absent`       |       | v      | 組み込み関数 `absent` の適用。                                   |
| `product`       | `Product`      |       | v      | 組み込み関数 `product` の適用。                                  |
| `relabel`       | `Relabel`      |       | v      | 組み込み関数 `relabel` の適用。                                  |
| `keep`          | `Keep`         |       | v      | 組み込み関数 `keep` の適用。                                     |
| `put`           | `Put`          |       | v      | 組み込み関数 `put` の適用。                                      |
| `remove`        | `Remove`       |       | v      | 組み込み関数 `remove` の適用。                                   |

parse が返す IST は、最上位の連言だけを解析する。
すなわち、parse が返すのは `opaque` か、`opaque` を被演算子とする `conjunction` である。
被演算子の中の連言は解析せず `opaque` のままにする。
`opaque` の中では、parse のリクエストが与える名前を指す識別子だけを切り出し、`Ident` の部品にする（[`GLUE_ja.md`](GLUE_ja.md#parse)。例：事前と事後の状態変数の名前に `n` が与えられたとき、`n' = n + 1` は `n'`・` = `・`n`・` + 1` の4つの部品になる）。
それ以外の種類はツールが合成のときに生成し、render だけが受け取る。

合成のとき、ツールは `opaque` の `Ident` の部品を別の IST に置き換えてよい（例：Promotion で局所の変数をインスタンスの変数に置き換える）。
`relabel`・`keep`・`put`・`remove` の `var_name` と `names` は状態変数の名前の文字列であり、`Ident` でない。
したがって、ツールは `Ident` を置き換えるとき、これらの名前を変えない。
render は、子の節や部品と周りの結合の強さがずれないように括弧を補う。
`opaque` の部品の文字列は、図に書かれた表現のまま render に渡す。
render は `opaque` の部品の文字列を書き換えない。

なお、`opaque` の内部に連言やメンバーアクセスなどが隠れうる。
そのため、`parse` → `render` の round-trip はバイト列として一致するが、`render` → `parse` の round-trip は構文木として一致しないことがある（不透明だった部分が構文解析されうるし、透明だった部分が不透明になりうる）。
ただし、どちらの round-trip でも、各言語における表示的意味論の表示があるなら（英語/日本語は一意に定まらないのでその限りではない）その表示は変わらない。

自然言語のグルー（`csdfglue-ja`・`csdfglue-en`）の render は、ツールが生成した節と書き手が書いた文字列とを読み手が見分けられるように、次の表の節と名前だけを括弧で囲む。
括弧は両言語で共通である。

| 括弧            | render が囲むもの                                                                                                                         |
|:---------------:|:-----------------------------------------------------------------------------------------------------------------------------------------:|
| `{\|` と `\|}` | `at`・`equal`・`implies`・`absent`・`product`・`relabel`・`keep`・`put`・`remove` の節と、`opaque` の部品である `member_access`・`subscript`・`fst`・`snd`・`tuple` の節 |
| `[\|` と `\|]` | `conjunction` の被演算子である `opaque` と、`{\|` と `\|}` で囲む節の子である `opaque`                                                   |
| `(\|` と `\|)` | `conjunction` の被演算子である `conjunction` と、`{\|` と `\|}` で囲む節の子である `conjunction`                                         |
| `<\|` と `\|>` | `{\|` と `\|}` で囲む節の名前（`at`・`put` の `state`、`relabel` の `names`、`keep`・`put`・`remove` の `var_name`、`member_access` の `member_name`） |

`{|` と `|}` の中身は、囲む節の意味を述べるその言語の句であり、句の言い回しは自然言語のグルーが決める。
`{|` と `|}` で囲む節の子である `member_access`・`subscript`・`fst`・`snd`・`tuple` の節は、その句の一部である。
render は、`conjunction` の被演算子を連言の語でつないで書く。
連言の語は、`ja` では `かつ`、`en` では `and` であり、render は連言の語の前後に半角空白を1つずつ置く。

自然言語のグルーの parse は、`[|` と `|]` で囲んだ2つ以上の文字列を連言の語でつないだ文字列を、囲んだ各文字列の `opaque` を被演算子とする `conjunction` に解析する。
`[|` と `|]` は入れ子になりうるので、`[|` を閉じる `|]` は、その間の `[|` と `|]` の数が等しくなる最初の `|]` である。
parse は、それ以外の文字列を1つの `opaque` に解析する。
これにより、parse は、render が書いた `opaque` の `conjunction` を同じ `conjunction` に読む（各 `opaque` の部品が `ident` と括弧を含まない文字列であるとき）。
