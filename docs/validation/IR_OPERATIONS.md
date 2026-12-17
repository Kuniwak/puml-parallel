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

`common/infinite/IR_Ops_Examples.thy` は、`hide`・`parallel`・`promotion-single` の入力を Isabelle で書き、[`../INTERNAL_REPRESENTATION_ja.md`](../INTERNAL_REPRESENTATION_ja.md) の演算の関数に通して、出力の辺・イベント・チャネルがこの例の出力と一致することを確かめる。
同じ理論は、演算がエラーにする入力と、誤った実装がしうることの反例（同期しない辺を落とす、局所の図の sync を落とす、ヒントを誤る、生成した辺に同じ名前を付ける）も確かめる。
並行合成について、入力の辺の名前と状態 ID がそれぞれ異なれば出力の辺の名前と状態 ID も異なることを証明する。
JSON の出力の文字列は、IST を `isabelle` の glue で render したものである。
