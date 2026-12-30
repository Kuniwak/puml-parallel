# アノテーション

アノテーションとは、図に書く `' CSDF-<名前>` で始まる行である。
PlantUML にとっては行コメントなので、描画されない。

描画が不要な情報のみをアノテーションで記述し、描画が必要な情報は note で記述する（例：チャネルの型情報。状態の型と同様に明示している）。

特定の対象に付かないアノテーションと、対象に付くアノテーションがある。
対象に付くアノテーションは、アノテーションの行を飛ばした直後の行の宣言に付く。

| アノテーション | 対象 | 意味                                       |
|:--------------:|:----:|:------------------------------------------:|
| `CSDF-LANG`    | なし | 言語名を宣言する                           |
| `CSDF-HINT-READS`  | 辺 | 辺が読む事前の状態変数を宣言する |
| `CSDF-HINT-WRITES` | 辺 | 辺が書く事後の状態変数を宣言する |
| `CSDF-LINT-DISABLE` | 辺 | CSDF ツールの lint の規則を止める |
| `CSDF-IGNORE-BEGIN`・`CSDF-IGNORE-END` | なし | 囲んだ行を CSDF ツールの入力から除く |


## CSDF-LANG

`CSDF-LANG` は、図の1つ以上の表現の言語名を、表現の順に並べて宣言するアノテーションである。

```plantuml
' CSDF-LANG en python python
```

どの図も、`CSDF-LANG` を図の宣言より前の行（[`SYNTAX_ja.md`](SYNTAX_ja.md#文法規則) の `representationsLine`）に1行だけ書く。
同じ言語を複数宣言してもよい。
図の表現の言語名を与えるのは `CSDF-LANG` だけである（[`IR_COMMANDS_ja.md`](IR_COMMANDS_ja.md#csdfir)）。


## CSDF-HINT-READS と CSDF-HINT-WRITES

`CSDF-HINT-READS` と `CSDF-HINT-WRITES` は、直後の辺の[ヒント](IR_ja.md#辺のヒント) `reads`・`writes` を、ユーザーが宣言するアノテーションである。

```plantuml
' CSDF-LANG python isabelle
' CSDF-HINT-READS n m
' CSDF-HINT-WRITES n
idle --> idle : python: inc ; n < m ; [{"n": n + 1, "m": m}]
idle --> idle : isabelle: inc ; n < m ; n' = n + 1
```

有限モードの表現（`python`）の事後条件は事後状態のリストを返し、無限モードの表現（`isabelle`）の事後条件は事後状態についての述語である。
事後状態をどう書くかは言語グルーの規約による（この例の Python の言語グルーは状態を状態変数の辞書で表す）。

状態変数の名前を空白で区切って並べる。
状態変数の名前は言語に依存しないため、表現ごとには書かない。
空の集合は名前を並べずに書く（例：`' CSDF-HINT-WRITES`）。

`writes` は、次を満たす状態変数の集合である：その辺のどの遷移でも、`writes` にない状態変数の事後の値は事前の値に等しい。
`reads` は、次を満たす状態変数の集合である：`reads` の状態変数の値が等しい2つの事前状態では、同じイベントについて、ガードの値、ガードの葉（[`MODEL_ja.md`](MODEL_ja.md#ガードの構文木)）の真偽値、送る値、遷移先の状態の `writes` の状態変数の値の組の集合が、それぞれ等しい。
ここで値・状態・イベントの等しさは [`MODEL_ja.md`](MODEL_ja.md#同値判定) の同値判定である。
たとえば、事後条件に `x' = x` とだけ書いた状態変数 `x` は、`reads` にも `writes` にも入れなくてよい。
辺に `writes` の宣言がないとき、`reads` の条件の `writes` は、遷移元の状態の状態変数と遷移先の状態の状態変数をすべて合わせたものである。

辺のヒントとは、この2つの条件（ヒントの条件）を満たす `reads` と `writes` の組である。
有限モードの言語グルーは、辺のヒントを、ガード・送る値の式・事後条件から計算する（[`GLUE_ja.md`](GLUE_ja.md#hints)）。
ユーザーは、言語グルーが計算するヒントより少ない状態変数で足りると分かっている辺に、`CSDF-HINT-READS` か `CSDF-HINT-WRITES` を書く。
`reads` と `writes` の宣言は、一方だけを書いてもよい。
ツールは、宣言と言語グルーの計算結果から、内部表現のヒントを決める（[`IR_ja.md`](IR_ja.md#辺のヒント)）。

有界モデル検査ドライバーは、ヒントを探索の削減に用い、テスト生成ドライバーは、網羅できない項目を見つけるのに用いる（[`DRIVER_ja.md`](DRIVER_ja.md)）。
ヒントの条件は、有限モードのモデルの[健全性条件](MODEL_ja.md#健全性条件)の一部である。
したがって、誤った宣言をもつ図のモデルを読み込むことは、どのドライバーでも[事前条件](DRIVER_ja.md#ドライバーの事前条件)の違反である。


## CSDF-IGNORE-BEGIN と CSDF-IGNORE-END

`CSDF-IGNORE-BEGIN` と `CSDF-IGNORE-END` は、CSDF ツールが無視する行の範囲を囲むアノテーションである。

```plantuml
' CSDF-IGNORE-BEGIN
note "描画だけのための注記" as N1
left to right direction
' CSDF-IGNORE-END
```

`CSDF-IGNORE-BEGIN` の行から次の `CSDF-IGNORE-END` の行までを、無視する領域という（[`SYNTAX_ja.md`](SYNTAX_ja.md#文法規則) の `ignoreRegion`）。
CSDF ツールの結果は、無視する領域の行の内容によらない。
PlantUML は、無視する領域の行を他の行と同じく描画する。
したがって、図は、描画だけのための行（CSDF の文法が受け付けない PlantUML の記述を含む）を無視する領域に書ける。


## CSDF-LINT-DISABLE

`CSDF-LINT-DISABLE` は、CSDF ツールの lint の規則の1つを、直後の1本の辺についてだけ止めるアノテーションである。

```plantuml
' CSDF-LINT-DISABLE self-transition-repeatable 再送は繰り返してよい
idle --> idle : ja: retry
```

規則名の後の行の残りは理由であり、必ず書く。
理由はどのツールも解釈しない。
連続する複数の行は、それぞれ1つの規則を止め、すべてその直後の辺に掛かる。
図全体に掛ける書き方はない。
規則名がない行、理由がない行、直後に辺がない行、同じ連続の中で規則名が重なる行は、lint がエラーにする。

CSDF ツールの lint の規則は、次の表の規則であり、どれも言語に依存しない（言語に依存する検査は言語グルーの lint が担う）。

| 規則 | 重大度 | 報告するもの |
|:----:|:------:|:------------:|
| `syntax-error` | ERROR | 構文解析器が拒否した図の、拒否した行 |
| `self-transition-repeatable` | HINT | `tau` 以外のイベントパターンの自己遷移。ガードが真である限り繰り返し起こりうる。 |
| `post-leaves-variable-free` | HINT | 無限モードの表現の事後条件が、遷移先の状態変数 `v` を `v'` として一度も書かない辺（遷移後の `v` の値は [`MODEL_ja.md`](MODEL_ja.md#意味論) が定める）。 |
| `unused-lint-disable` | WARN | 止めた規則がその辺で何も報告しない `CSDF-LINT-DISABLE` の行。この規則は止められない。 |
