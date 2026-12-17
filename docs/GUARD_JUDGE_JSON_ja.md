# ガード網羅判定ドライバーのトレース JSON

ガード網羅判定ドライバーに与えるトレースの形式を定める。
1つのファイルは1つのトレースである。

```typescript
type Trace = {
  "version": 1; // この形式のバージョン番号。
  "events": VisibleEvent[]; // トレース（可視イベントの列）。空のトレースは空の配列。✓ はあるとすれば最後の要素。
};

type VisibleEvent = PlainEvent | ChannelEvent | Tick;
type PlainEvent = {"event": EventID}; // チャネルパラメータをもたないイベント。
type ChannelEvent = {"channel": ChannelID; "value": unknown}; // チャネルパラメータをもつイベント。value はモデル上の値を JSON に serialize したもの。
type Tick = {"end": true}; // ✓。
```

イベント `c.v`・`c?x`・`c!n` は、どれも通信した値の JSON `v` を使って `{"channel": "c", "value": v}` と書く。
キー `k` のインスタンスのイベント（[`MODEL_ja.md`](MODEL_ja.md) の `BInst k b`）は、局所の図のイベント `b` のチャネル `c` を使って `{"channel": "c", "value": [k, v]}` と書く。
ここで `[k, v]` は、キーと `b` の通信した値の組（組み込み型 `tuple`）の JSON であり、`k` はキーの JSON、`v` は `b` の通信した値の JSON である（[`BUILTIN_ja.md`](BUILTIN_ja.md#組み込み型の-json)）。
`b` がチャネルパラメータをもたなければ、value は `k` である。
`b` がインスタンスのイベントであれば、`v` は `b` の value である（例：`[k, [k2, v]]`）。
ドライバーは、知らないバージョン番号か知らないフィールドをもつトレースについて、判定の代わりに、そのトレースを読めないことを返す。
