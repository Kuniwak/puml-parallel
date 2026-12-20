# ガード網羅判定ドライバーの JSON

[ガード網羅判定ドライバー](DRIVER_ja.md#ガード網羅判定ドライバー)の判定の形式を定める。
ドライバーに与えるステップの列は [DRIVER_JSON_ja.md](DRIVER_JSON_ja.md) の `StepSequence` であり、`ErrorResponse` も同じ文書が定める。
ステップの列と判定は1行に1つの JSON である。

```typescript
type Judgement = {
  "version": 1;
  "edges": EdgeJudgement[] | null; // 判定の評価の集合の辺ごとに1つ。edge の文字列の順に並べる。ステップの列に合う辺の列がないとき null。
} | ErrorResponse; // ステップの列を読めないとき。

type EdgeJudgement = {
  "edge": string; // 辺の名前（辺命名子が返す文字列）。
  "evaluations": Evaluation[]; // 判定の評価の集合のこの辺の評価。順序は意味をもたない。
};

type Evaluation = {
  "leaves": boolean[]; // ガードの葉の真偽値のリスト。葉の番号の順に並べる。
  "guard": boolean; // ガードの真偽値。
};
```

ドライバーは、知らないバージョン番号か知らないフィールドをもつステップの列に、`ErrorResponse` を返す。
