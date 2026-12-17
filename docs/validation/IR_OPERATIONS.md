# 内部表現の演算の例

`hide`・`parallel`・`promotion-single`・`promotion-nested` は、内部表現の上の演算の入力（`input.json`）と出力（`output.json`）の例である。
内部表現の型は [`../INTERNAL_REPRESENTATION_ja.md`](../INTERNAL_REPRESENTATION_ja.md) に従う。
表現は `isabelle` の1つだけにした。

| 例 | 演算 | 入力 |
|:--:|:----:|:----:|
| `hide` | 隠蔽 | コインボックスと、隠すイベント `vend` |
| `parallel` | 並行合成 | コインボックスと客、同期するイベント `coin`・`vend` |
| `promotion-single` | Promotion | 入荷の局所の図（`tau` を含む）を1段 Promotion する大局の図 |
| `promotion-nested` | Promotion | 棚の局所の図がさらに箱の局所の図を Promotion する、2段の Promotion |

入力の JSON は、`operation` に演算の名前を、`hide` に隠すイベントを、`sync` に同期するイベントを、`operand`・`operands` に演算を施す内部表現をもつ。
JSON の式の文字列は、IST を `isabelle` の glue（`common/finite/glue.py`）で render したものである。

`common/finite/ir.py` は、[`../INTERNAL_REPRESENTATION_ja.md`](../INTERNAL_REPRESENTATION_ja.md) の演算の関数（`common/infinite/IR_Ops_Spec.thy`）を、同じ名前と同じ場合分けで Python に書き写したものである。
`common/finite/ir_examples.py` は、この例の入力を `ir.py` の値で書き、`ir.py` の演算の値を出力とする。
`python3 ir_examples.py` は、この例の `input.json`・`output.json` と、`common/infinite/IR_Ops_Generated.thy` を書く。
`IR_Ops_Generated.thy` は、Isabelle の演算の関数がこの例の入力に対して `ir.py` と同じ出力を返すことを確かめる。
`common/finite/test_ir_ops.py` は、これらのファイルが `ir_examples.py` の書くものと一致することを確かめる。
同じテストは、`input.json` を `glue.py` の `load_model` で内部表現に読み、それに `ir.py` の演算を施した値の JSON が `output.json` に等しいことも確かめる。
`common/finite/invariants.py` は、内部表現の JSON が破る[不変条件](../INTERNAL_REPRESENTATION_ja.md#不変条件)の番号を返す。
`common/finite/test_invariants.py` は、この例の入力と出力が不変条件を満たすことと、条件ごとにその条件だけを破る反例を確かめる。

`common/infinite/IR_Ops_Examples.thy` は、Isabelle で書いた入力を演算の関数に通して、出力の辺・イベント・チャネル・事後条件を確かめる。
同じ理論は、演算がエラーにする入力と、誤った実装がしうることの反例（同期しない辺を落とす、局所の図の sync を落とす、ヒントを誤る、生成した辺に同じ名前を付ける）も確かめる。
並行合成について、入力の辺の名前と状態 ID がそれぞれ異なれば出力の辺の名前と状態 ID も異なることを証明する。

`common/finite/test_ir_ops.py` は、Python の式をもつ内部表現を有限モードのモデル（`common/finite/model.py`）として読み、演算を3通りに確かめる。
1つ目に、到達する遷移の集合を比べる。
並行合成の出力は `common/finite/compose.py` がモデルの上で合成したものと、隠蔽の出力はモデルの上で隠蔽したものと、Promotion の出力は `common/finite/examples.py` の `receipts` と比べる。
2つ目に、合成した事後条件の有限モードの表現が、無限モードの表現が許す事後状態をちょうど列挙することを、状態変数の値の有限の範囲で確かめる。
その反例として、他方の図の状態変数の `keep` を欠く事後条件、`renamevars` を欠く事後条件、キー以外のインスタンスを事前の辞書に等しくしない `put` を確かめる。
3つ目に、オペランドの辺のヒントが [`../MODEL_ja.md`](../MODEL_ja.md#状態空間の削減のための情報) の `model_hints` を満たすとき、並行合成が導いたヒントもそれを満たすことを、状態変数の値の有限の範囲で確かめる。
その反例として、宣言のない `writes` をそのまま写したヒントを確かめる。
