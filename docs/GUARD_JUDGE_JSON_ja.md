# ガード網羅判定ドライバーの JSON

[ガード網羅判定ドライバー](DRIVER_ja.md#ガード網羅判定ドライバー)の判定の形式を定める。
ドライバーに与えるステップの列は [DRIVER_JSON_ja.md](DRIVER_JSON_ja.md) の `StepSequence` である。
ステップの列と判定は1行に1つの JSON である。

```typescript
type Judgement = {
  "version": 1;
  "edges": EdgeJudgement[]; // 判定の評価の集合の辺ごとに1つ。edge の文字列の順に並べる。
} | {
  "version": 1;
  "unmatched": true; // ステップの列に合う辺の列がない。
} | {
  "version": 1;
  "unreadable": string; // ステップの列を読めない理由。
};

type EdgeJudgement = {
  "edge": string; // 辺の名前（命名子が返す文字列）。
  "evaluations": Evaluation[]; // 判定の評価の集合のこの辺の評価。順序は意味をもたない。
};

type Evaluation = {
  "leaves": boolean[]; // ガードの葉の真偽値のリスト。葉の番号の順に並べる。
  "guard": boolean; // ガードの真偽値。
};
```

ドライバーは、知らないバージョン番号か知らないフィールドをもつステップの列に、`unreadable` の判定を返す。
