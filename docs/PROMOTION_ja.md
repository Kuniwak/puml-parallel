# Promotion

> この文書の英語版は [`PROMOTION.md`](PROMOTION.md) である。どちらかを変えたら、もう一方も合わせて変えること。

Promotion とは、1つのインスタンスの図（局所の図）から、インスタンスの辞書をもつ図（大局の図）を作る合成である。
同じ種類のインスタンスが多数ある系（例：会員証ごとの会員、入荷ごとの入荷記録）を、1つのインスタンスの図として読みやすく書くために用いる。
Promotion の意味は Z の free promotion に従う。
Promotion はモデルのコンビネーター `promote_init`・`promote_trans`・`promote_input` で実現する（[`MODEL_ja.md`](MODEL_ja.md#コンビネータ) を参照）。


## 記法

```plantuml
@startuml RECEIPTS
' CSDF-LANG python go

state "Running" as running {
  state "receipts" as runningReceipts <<promote>> {
    !include local/RECEIPT.puml
  }
}
running : python: receipts ; dict[ReceiptId, Receipt]
running : go: receipts ; csdfbuiltin.Dict[ReceiptId, Receipt]
runningReceipts : python: receipt_id ; ReceiptId ; Receipt
runningReceipts : go: receiptID ; ReceiptId ; Receipt

[*] --> running : python: receipts = {}
[*] --> running : go: receipts = csdfbuiltin.Dict[ReceiptId, Receipt]{}
@enduml
```

Promotion は `<<promote>>` のステレオタイプをもつ複合状態として、親の状態の中に書く。
タイトルはインスタンスを保持する状態変数（辞書）の名前である。
ID の引数名・ID の型・インスタンスの型は、`<<promote>>` の複合状態の説明の行に書く（`<別名> : <表現>: <ID> ; <Key> ; <Item>`）。
親の状態は辞書を `Dict(<Key>, <Item>)` に相当する型の状態変数として宣言する。
本体は局所の図を指す1つの `!include` である。
`!include` はすべての局所の図を1つの名前空間に取り込むため、状態 ID は1つの大局の図の中で一意でなければならない。

Promotion は入れ子にできる。
すなわち、局所の図がさらに `<<promote>>` の複合状態をもってよい。

1つの辞書を複数の状態で動かすときは、それぞれの状態に `<<promote>>` の複合状態を書く。
`!include` をもつのはそのうち1つだけであり、ほかは本体をもたない。
同じファイルを2度 `!include` すると、PlantUML が状態 ID の衝突した2つの箱を1つにまとめてしまうからである。


## 局所の図

局所の図の `[*]` は、そのインスタンスが存在しないことを表す。
`[*] --> S : e ; g ; p` はインスタンスを作る辺であり、`S --> [*] : e ; g` はインスタンスを消す辺である。
どちらもイベントとガードをもち、インスタンスを作る辺は事後条件ももつ。
インスタンスを作る辺は複数あってよい。
インスタンスを作る辺は、その ID のインスタンスがすでに存在するとき拒否する。
インスタンスが存在しない状態を普通の状態として書くと、普通の状態であるという錯覚を与えるため、`[*]` で書く。

構文解析器は、イベントをもつ開始の辺・終端の辺と、もたないものの両方をどの図でも受け付ける。
図が局所の図か否かは、Promotion の `!include` で取り込まれたか否かで決まる。
局所の図でイベントをもたない開始の辺・終端の辺、局所の図でない図でイベントをもつ開始の辺・終端の辺は拒否する。


## 大局の図

インスタンスはどのモードでも存在するため、すべての状態はすべての辞書をもつ。
辞書をもつが `<<promote>>` の複合状態をもたない状態では、その辞書のインスタンスは凍結される。
凍結されたインスタンスのイベント（内部イベントを含む）は拒否され、インスタンスは局所の状態と値を保つ。

大局の図には、局所の図から生成される辺のほかに、手で書いた辺（例：動作モードを切り替える辺）を書ける。

大局の図のガード・事後条件・`constrain` は、インスタンスの状態変数と、インスタンスがいる局所の状態を読める。
インスタンスがいる局所の状態は `At` で読む（例：Go なら `csdfbuiltin.At(...)`）。
いくつかの状態のどれかにいることは、`At` の選言で書く。


## イベント

局所の図で値 `V` を運ぶイベントは、大局の図では `tuple K V` を運ぶ（`K` はインスタンスの ID の型）。
局所の図で値を運ばないイベントは、大局の図では `K` を運ぶ。
局所の図の `tau` は、大局の図では、original にどの Promotion の `tau` かをもつ `tau` になる。
動いたインスタンスの ID は、局所の図のイベントと同じく original が運ぶ（トレースには現れない）。


## sync


`sync` は、複数の辞書のインスタンスが1つのイベントを一緒に取ることを表す。

```plantuml
note as sync1
  sync python: LOG : receipts(receipt_id), cycles(base_date)
  sync go: LOG : receipts(receiptID), cycles(baseDate)
end note
```

`sync e : m₁(p₁), m₂(p₂)` は、各辞書が `e` について生成する辺を組み合わせて1本の辺にする。
組み合わせた辺のイベントは、各辞書の生成する辺が運ぶ値（`K` または `tuple K V`）を `sync` に書いた順に並べ、右に入れ子にした `tuple` として運ぶ（例：`tuple (tuple K₁ V₁) K₂`）。
`sync` に書いた辞書がそのイベントについて生成する辺は、組み合わせた辺だけである。
`tau` は `sync` できない。


## constrain

`constrain` は、生成される辺のガードに条件を加える。
局所の図からは見えない条件（例：別の辞書のインスタンスについての条件）はここに書く。

```plantuml
note bottom of runningReceipts
  constrain RECEIVE?r ; r の数量は1箱あたりの個数の倍数である
end note
```

`constrain e?q ; c` は、チャネル名と値の向きが `e?q` と一致するすべての生成される辺のガードに `c` を連言で加える。
`q` は生成される辺が運ぶ値（`K` または `tuple K V`）を束縛する。
手で書いた辺には加えない。
注記を付けた複合状態は描画のためのものであり、対象を絞り込まない。

## 辺の名前

局所の図の辺の名前のスコープの経路には、その辺を囲む Promotion の題が外側から順に並ぶ（[`MODEL_ja.md`](MODEL_ja.md) の辺の名前を参照）。
