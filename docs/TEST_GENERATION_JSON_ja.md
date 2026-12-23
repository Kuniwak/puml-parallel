# テスト生成ドライバーの JSON

[テスト生成ドライバー](DRIVER_ja.md#テスト生成ドライバー)が標準エラー出力に書く、網羅の報告の形式を定める。
報告は1行の JSON である。
ドライバーが読み書きするステップの列は、[DRIVER_JSON_ja.md](DRIVER_JSON_ja.md) の `StepSequence` である。

```typescript
type CoverageReport = {
  "version": 1;
  "items": ItemReport[]; // すべての項目。辺列挙子の辺の順に、辺ごとに、辺の項目、葉の項目を葉の番号の順に並べる。
};

type ItemReport = {"type": "EDGE"; "edge": string; "status": Status} // 辺の項目。edge は辺の名前（辺命名子が返す文字列）。
                | {"type": "LEAF"; "edge": string; "leaf": number; "status": Status}; // 葉の項目。leaf は辺のガードの葉の番号。

type Status = "COVERED" | "MAY_BE_COVERED"
            | "LEFT_BY_MAX_STEPS" | "LEFT_BY_OBJECTIVE"
            | "UNREACHABLE" | "UNKNOWN";
```

項目と `Status` の値の意味は、[`DRIVER_ja.md`](DRIVER_ja.md#網羅の報告) が定める。
