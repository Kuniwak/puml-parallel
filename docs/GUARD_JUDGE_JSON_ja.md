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

イベント `c.v`・`c?x`・`c!n` は、どれも通信した値 `v` を使って `{"channel": "c", "value": v}` と書く。
ドライバーは知らないバージョン番号と知らないフィールドを拒否する。
