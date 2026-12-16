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

## 例を書いて見つかったこと

例を書いて見つかった未決の点（並行合成した状態の ID と名前、状態変数の名前の衝突、単一化した受信の引数の置き換え、局所の `tau` の名前、辞書の要素の型、局所のガード・事後条件の書き換え）は、[`../INTERNAL_REPRESENTATION_ja.md`](../INTERNAL_REPRESENTATION_ja.md#合成) で決めた。
