# ドライバーの JSON に共通の型

2つ以上のドライバーの入出力に現れる、イベント・状態・トレース・失敗・ステップの列・エラーの JSON の形式を定める。
1つのドライバーの入出力だけに現れる形式は、そのドライバーの文書が定める。
`Trace`・`Failure`・`StepSequence` は1行に1つの JSON である。

```typescript
type VisibleEvent = PlainEvent | ChannelEvent | Tick;
type PlainEvent = {"type": "EVENT"; "name": EventID}; // フィールドをもたないイベント。
type ChannelEvent = {"type": "CHANNEL"; "name": ChannelID; "value": unknown}; // フィールドをもつイベント。value はモデル上の値を JSON に serialize したもの。
type Tick = {"type": "TICK"}; // ✓。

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
  "steps": Step[]; // ステップの列。✓ の発火はあるとすれば最後の要素。
};

type Step = {"method": "PERFORM"; "event": VisibleEvent} // イベントの発火。
          | {"method": "OBSERVE"}; // 安定性と拒否集合の観測。

type ErrorResponse = {
  "version": 1;
  "error": string; // 入力の1行に応えられない理由。
};
```

`EventID`・`ChannelID`・`StateID` は [`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md) で定める。
イベント `c.v`・`c?x`・`c!n` は、どれも通信した値の JSON `v` を使って `{"type": "CHANNEL", "name": "c", "value": v}` と書く。
Promotion が生成したチャネル `c` のイベントの値は大局の値（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#合成)）なので、キー `k` と局所の値 `v` の組の大局の値のイベントは `{"type": "CHANNEL", "name": "c", "value": [k, v]}` と書く（[`BUILTIN_ja.md`](BUILTIN_ja.md#組み込み型の-json)）。
`refusals` は ✓ を含んでもよい。

ステップの列を読むドライバーにトレースを与えるユーザーは、次のように、トレースのイベントを発火のステップに変える。

```sh
jq -c '{version, steps: [.events[] | {method: "PERFORM", event: .}]}' traces.jsonl > steps.jsonl
```
