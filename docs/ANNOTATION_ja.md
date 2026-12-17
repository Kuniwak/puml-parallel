# アノテーション

アノテーションとは、図に書く `' CSDF-<名前>` で始まる行である。
PlantUML にとっては行コメントなので、描画されない。

描画が不要な情報のみをアノテーションで記述し、描画が必要な情報は note で記述する（例：チャネルの型情報。状態の型と同様に明示している）。

特定の対象に付かないアノテーションと、対象に付くアノテーションがある。
対象に付くアノテーションは、対象の宣言の直前に書く。

| アノテーション | 対象 | 意味                                       |
|:--------------:|:----:|:------------------------------------------:|
| `CSDF-LANG`    | なし | 言語名を宣言する                           |
| `CSDF-HINT-READS`  | 辺 | 辺が読む事前の状態変数を宣言する |
| `CSDF-HINT-WRITES` | 辺 | 辺が書く事後の状態変数を宣言する |
| `CSDF-LINT-DISABLE` | 辺 | CSDF ツールの lint の規則を止める |


## CSDF-LANG

```plantuml
' CSDF-LANG en python python
```

`CSDF-LANG` は図の表現を宣言順に並べる。
同じ言語を複数宣言してもよい。
`CSDF-LANG` が宣言されていない図は、暗黙に `en` ただ1つが指定されたものとして扱う。


## CSDF-HINT-READS と CSDF-HINT-WRITES

```plantuml
' CSDF-LANG python isabelle
' CSDF-HINT-READS n m
' CSDF-HINT-WRITES n
idle --> idle : python: inc ; n < m ; [{"n": n + 1, "m": m}]
idle --> idle : isabelle: inc ; n < m ; n' = n + 1
```

有限モードの表現（`python`）の事後条件は事後状態のリストを返し、無限モードの表現（`isabelle`）の事後条件は事後状態についての述語である。
事後状態をどう書くかは glue の規約による（この例の Python の glue は状態を状態変数の辞書で表す）。

状態変数の名前を空白で区切って並べる。
状態変数の名前は言語に依存しないため、表現ごとには書かない。
空の集合は名前を並べずに書く（例：`' CSDF-HINT-WRITES`）。


## CSDF-LINT-DISABLE

```plantuml
' CSDF-LINT-DISABLE self-transition-repeatable 再送は繰り返してよい
idle --> idle : retry
```

CSDF ツールの lint の規則を、直後の1本の辺についてだけ止める。
規則名の後の行の残りは理由であり、必ず書く。
理由はどのツールも解釈しない。
連続する複数の行は、それぞれ1つの規則を止め、すべてその直後の辺に掛かる。
図全体に掛ける書き方はない。
規則名がない行、理由がない行、直後に辺がない行、同じ連続の中で規則名が重なる行は、lint がエラーにする。

CSDF ツールの lint の規則は、言語に依存しない次のものである（言語に依存する検査は glue の lint が担う）：

| 規則 | 重大度 | 報告するもの |
|:----:|:------:|:------------:|
| `syntax-error` | ERROR | 構文解析器が拒否した図の、拒否した行 |
| `self-transition-repeatable` | HINT | `tau` 以外のイベントの自己遷移。ガードが真である限り繰り返し起こりうる。 |
| `post-leaves-variable-free` | HINT | 無限モードの表現の事後条件が、遷移先の状態変数 `v` を `v'` として一度も書かない辺。遷移後の `v` は型の任意の値をとりうる。 |
| `unused-lint-disable` | WARN | 止めた規則がその辺で何も報告しない `CSDF-LINT-DISABLE` の行。この規則は止められない。 |
