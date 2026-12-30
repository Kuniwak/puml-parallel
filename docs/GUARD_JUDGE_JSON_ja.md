# ガード網羅判定ドライバーの JSON

[ガード網羅判定ドライバー](DRIVER_ja.md#ガード網羅判定ドライバー)の判定の形式を定める。
ドライバーに与えるステップの列は [DRIVER_JSON_ja.md](DRIVER_JSON_ja.md) の `StepSequence` であり、`ErrorResponse` も同じ文書が定める。
ステップの列と判定は1行に1つの JSON である。
葉の文字列と不明な葉は、それぞれ [`MODEL_ja.md` の「健全性条件」](MODEL_ja.md#健全性条件)と[「不明な葉」](MODEL_ja.md#不明な葉)が定める。

```typescript
type Judgement = {
  "version": 1;
  "edges": EdgeJudgement[] | null; // 辺列挙子の辺ごとに1つ。edge の文字列の順に並べる。ステップの列に合う辺の列がないとき null。
} | ErrorResponse; // ステップの列を読めないとき。

type EdgeJudgement = {
  "edge": string; // 辺の名前（辺命名子が返す文字列）。
  "leaf_texts": string[]; // この辺のガードの葉の文字列。葉の番号の順に並べる。
  "evaluations": Evaluation[]; // 判定の評価の集合のこの辺の評価。順序は意味をもたない。評価がないとき、空のリスト。
};

type Evaluation = {
  "leaves": (boolean | null)[]; // ガードの葉の真偽値のリスト。葉の番号の順に並べる。不明な葉は null。
  "guard": boolean; // ガードの真偽値。
};
```

ドライバーは、知らないバージョン番号か知らないフィールドをもつステップの列に、`ErrorResponse` を返す。
