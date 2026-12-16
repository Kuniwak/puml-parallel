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

## 例を書いて見つかった、仕様が決めていないこと

1. 並行合成した状態の状態 ID と表示の名前。例では `idle__c0` と `(Idle, C0)` にした。
2. 並行合成した2つのモデルに同じ名前の状態変数があるときの扱い。
3. `c?x` と `c!3` を単一化した辺のガードと事後条件の `x`。単一化した辺のイベント `c!3` は `x` を束縛しないので、例では `x` を `3` に置き換えた。IST の `Ident` の置き換えとして仕様に書く必要がある。
4. 局所の図の `tau` を Promotion したイベントの名前。例では `tau@receipts` にしたが、`@` は名前に使えない。
5. 辞書の要素の表し方。例では、要素を「局所の状態 ID と局所の状態変数のレコード」の組にしたが、`<<promote>>` の宣言はインスタンスの型（`Receipt`）をユーザーが書く。両者の関係が決まっていない。
6. 局所の図の辺のガード・事後条件を大局の図の言葉に書き換える規則（例：局所の `amount` を `amount (snd (the (receipts k)))` にする）。glue の render が担うのか、CSDF ツールが IST の上で行うのかが決まっていない。
