# ガード網羅判定ドライバーのトレース JSON

ガード網羅判定ドライバーに与えるトレースの形式を定める。
1つのファイルは1つのトレースである。

```typescript
type Trace = {
  "version": 1; // この形式のバージョン番号。
  "events": VisibleEvent[]; // トレース（可視イベントの列）。空のトレースは空の配列。✓ はあるとすれば最後の要素。
};

type VisibleEvent = PlainEvent | ChannelEvent | Tick;
type PlainEvent = {"event": EventID}; // フィールドをもたないイベント。
type ChannelEvent = {"channel": ChannelID; "value": unknown}; // フィールドをもつイベント。value はモデル上の値を JSON に serialize したもの。
type Tick = {"end": true}; // ✓。
```

イベント `c.v`・`c?x`・`c!n` は、どれも通信した値の JSON `v` を使って `{"channel": "c", "value": v}` と書く。
Promotion が生成したチャネル `c` のイベントの値は大局の値（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#合成)）なので、キー `k` と局所の値 `v` の組の大局の値のイベントは `{"channel": "c", "value": [k, v]}` と書く（[`BUILTIN_ja.md`](BUILTIN_ja.md#組み込み型の-json)）。
ドライバーは、知らないバージョン番号か知らないフィールドをもつトレースについて、判定の代わりに、そのトレースを読めないことを返す。
