# 自然言語の表現

自然言語の表現とは、言語名が自然言語の名前（[`GLOSSARY_ja.md`](GLOSSARY_ja.md#言語名)）である表現であり、その言語グルーは自然言語のグルー（`csdfglue-ja`・`csdfglue-en`）である。
この文書は、自然言語のグルーの render と parse が IST（[`INNER_SYNTAX_TREE_ja.md`](INNER_SYNTAX_TREE_ja.md)）を書き読みする規則を定める。
自然言語の表現は、名前が `x` のチャネルパラメータと事前の状態変数を `$x` と、名前が `x` の事後の状態変数を `$x'` と綴る。
render は `notation` をもたない識別子をこの綴りで書き、parse はこの綴りを識別子に読む（[`GLUE_ja.md`](GLUE_ja.md#parse)）。


## render

自然言語のグルーの render は、ツールが生成した節と書き手が書いた文字列とを読み手が見分けられるように、次の表の節と名前だけを括弧で囲む。
括弧は両言語で共通である。

| 括弧            | render が囲むもの                                                                                                                         |
|:---------------:|:-----------------------------------------------------------------------------------------------------------------------------------------:|
| `{\|` と `\|}` | `atlocal`・`eq`・`implies`・`absent`・`conjoin`・`renamevars`・`keep`・`put`・`remove` の節と、`opaque` の部品である `member_access`・`subscript`・`fst`・`snd`・`tuple` の節 |
| `[\|` と `\|]` | `conjunction` の被演算子である `opaque` と、`{\|` と `\|}` で囲む節の子である `opaque`                                                   |
| `(\|` と `\|)` | `conjunction` の被演算子である `conjunction` と、`{\|` と `\|}` で囲む節の子である `conjunction`                                         |
| `<\|` と `\|>` | `{\|` と `\|}` で囲む節の名前（`atlocal`・`put` の `state`、`renamevars` の `names`、`keep`・`put`・`remove` の `var_name`、`member_access` の `member_name`） |

`{|` と `|}` の中身は、囲む節の意味を述べるその言語の句であり、句の言い回しは自然言語のグルーが決める。
`{|` と `|}` で囲む節の子である `member_access`・`subscript`・`fst`・`snd`・`tuple` の節は、その句の一部である。
render は、`conjunction` の被演算子を連言の語でつないで書く。
連言の語は、`ja` では `かつ`、`en` では `and` であり、render は連言の語の前後に半角空白を1つずつ置く。


## parse

自然言語のグルーの parse は、`[|` と `|]` で囲んだ2つ以上の文字列を連言の語でつないだ文字列を、囲んだ各文字列の `opaque` を被演算子とする `conjunction` に解析する。
`[|` と `|]` は入れ子になりうるので、`[|` を閉じる `|]` は、その間の `[|` と `|]` の数が等しくなる最初の `|]` である。
parse は、それ以外の文字列を1つの `opaque` に解析する。
これにより、parse は、render が書いた `opaque` の `conjunction` を同じ `conjunction` に読む（各 `opaque` の部品が `ident` と括弧を含まない文字列であるとき）。
