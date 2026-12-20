# ドライバーの JSON に共通の型

2つ以上のドライバーの入出力に現れる、イベント・状態・トレース・失敗・ステップの列の JSON の形式を定める。
1つのドライバーの入出力だけに現れる形式は、そのドライバーの文書が定める。
`Trace`・`Failure`・`StepSequence` は1行に1つの JSON である。

```typescript
type VisibleEvent = PlainEvent | ChannelEvent | Tick;
type PlainEvent = {"event": EventID}; // フィールドをもたないイベント。
type ChannelEvent = {"channel": ChannelID; "value": unknown}; // フィールドをもつイベント。value はモデル上の値を JSON に serialize したもの。
type Tick = {"end": true}; // ✓。

type State = {
  "state_id": StateID;
  "vars": {[name: string]: unknown}; // 状態変数の名前ごとの、値を serialize した JSON。
};

type Trace = {
  "version": 1; // この形式のバージョン番号。
  "events": VisibleEvent[]; // トレース（可視イベントの列）。空のトレースは空の配列。✓ はあるとすれば最後の要素。
};

type Failure = {
  "version": 1;
  "events": VisibleEvent[]; // トレース（可視イベントの列）。
  "refusals": VisibleEvent[]; // そのトレースの後の安定状態が拒否した可視イベントの集合。順序は意味をもたない。
};

type StepSequence = {
  "version": 1;
  "events": (VisibleEvent | Observation)[]; // ステップの列。Trace は、観測を含まない StepSequence である。✓ はあるとすれば最後の要素。
};

type Observation = {"observe": true}; // 安定性と拒否集合の観測。
```

`EventID`・`ChannelID`・`StateID` は [`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md) で定める。
イベント `c.v`・`c?x`・`c!n` は、どれも通信した値の JSON `v` を使って `{"channel": "c", "value": v}` と書く。
Promotion が生成したチャネル `c` のイベントの値は大局の値（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#合成)）なので、キー `k` と局所の値 `v` の組の大局の値のイベントは `{"channel": "c", "value": [k, v]}` と書く（[`BUILTIN_ja.md`](BUILTIN_ja.md#組み込み型の-json)）。
`refusals` に ✓ を含めるときは `{"end": true}` と書く。
