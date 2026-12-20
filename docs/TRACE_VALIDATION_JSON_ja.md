# トレースバリデーションドライバーの JSON

トレースバリデーションドライバーに与える問い合わせと、その回答の形式を定める。
問い合わせと回答は1行に1つの JSON である。

```typescript
type Query = Trace | Failure; // refusals をもつ問い合わせが Failure である。

type Answer = {
  "version": 1;
  "member": boolean; // Trace ならモデルのトレース集合に、Failure ならモデルの失敗集合に含まれるか。
} | {
  "version": 1;
  "unreadable": string; // 問い合わせを読めない理由。
};
```

`Trace` と `Failure` は [DRIVER_JSON_ja.md](DRIVER_JSON_ja.md) で定める。
ドライバーは、知らないバージョン番号か知らないフィールドをもつ問い合わせに、`unreadable` の回答を返す。
