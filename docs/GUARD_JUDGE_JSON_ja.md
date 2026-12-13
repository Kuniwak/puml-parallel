# ガード網羅判定ドライバーのトレース JSON

ガード網羅判定ドライバーに与えるトレースの形式を定める。
1つのファイルは1つのトレースである。

```typescript
type Trace = {
  "version": 1; // この形式のバージョン番号。
  "steps": Step[]; // トレースのイベントを順に並べた配列。空のトレースは空の配列。
};

type Step = EventStep | ChannelStep | EndStep;
type EventStep = {"event": EventID}; // 値を運ばないイベント。
type ChannelStep = {"channel": ChannelID; "value": object}; // チャンネル。value はモデル上の値を JSON に serialize したもの。
type EndStep = {"end": true}; // ✓。あるとすれば最後の要素。
```

イベント `c.v`・`c?x`・`c!n` は、どれも通信した値 `v` を使って `{"channel": "c", "value": v}` と書く。
ドライバーは知らないバージョン番号と知らないィールドを拒否する。
