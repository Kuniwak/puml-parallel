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
