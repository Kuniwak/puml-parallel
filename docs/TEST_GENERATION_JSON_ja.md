# テスト生成ドライバーの JSON

[テスト生成ドライバー](DRIVER_ja.md#テスト生成ドライバー)が標準エラー出力に書く、網羅の報告の形式を定める。
報告は1行の JSON である。
ドライバーが読み書きするステップの列は、[DRIVER_JSON_ja.md](DRIVER_JSON_ja.md) の `StepSequence` である。

```typescript
type CoverageReport = {
  "version": 1;
  "truncated": boolean; // 項目列挙子が、items の後にも項目を返すとき true。
  "items": ItemReport[]; // 項目列挙子が返す順に並べる。
};

type ItemReport = {
  "item": JSONValue; // 項目の serialize が返す値。
  "status": Status;
};

type Status = "COVERED" | "MAY_BE_COVERED" | "LEFT" | "UNREACHABLE" | "UNKNOWN";
```

項目と `Status` の値の意味は、[`DRIVER_ja.md`](DRIVER_ja.md#網羅の報告) が定める。
