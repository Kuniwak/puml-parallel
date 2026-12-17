# トレースバリデーションドライバーの JSON

トレースバリデーションドライバーに与える問い合わせと、その回答の形式を定める。
問い合わせと回答は1行に1つの JSON である。

```typescript
type Query = TraceQuery | FailureQuery;

type TraceQuery = {
  "version": 1;
  "type": "TRACE";
  "events": VisibleEvent[]; // 実装のトレース（可視イベントの列）。
};

type FailureQuery = {
  "version": 1;
  "type": "FAILURE";
  "events": VisibleEvent[]; // 実装のトレース（可視イベントの列）。
  "refusals": VisibleEvent[]; // そのトレースの後の安定状態で実装が拒否した可視イベントの集合。順序は意味をもたない。
};

type Answer = {
  "version": 1;
  "member": boolean; // TRACE ならモデルのトレース集合に、FAILURE ならモデルの失敗集合に含まれるか。
} | {
  "version": 1;
  "unreadable": string; // 問い合わせを読めない理由。
};
```

`VisibleEvent` は [GUARD_JUDGE_JSON_ja.md](GUARD_JUDGE_JSON_ja.md) で定める。
`refusals` に ✓ を含めるときは `{"end": true}` と書く。
ドライバーは、知らないバージョン番号か知らないフィールドをもつ問い合わせに、`unreadable` の回答を返す。
