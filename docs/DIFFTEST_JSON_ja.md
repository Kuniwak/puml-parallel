# 差分テストドライバーの JSON

[差分テストドライバー](DRIVER_ja.md#差分テストドライバー)へのリクエストと、その応答の形式を定める。
リクエストと応答は1行に1つの JSON である。
ドライバーは、リクエストを標準入力から読むたびに、その応答を標準出力に書き出してから、次のリクエストを読む。
ハーネスが、応答を読んでから次のリクエストを決めるからである。

```typescript
type Request = {"version": 1; "op": "model"}
             | {"version": 1; "op": "init"} // 有限モードのみ。
             | {"version": 1; "op": "init"; "post_state": State} // 無限モードのみ。
             | {"version": 1; "op": "edges"}
             | {"version": 1; "op": "events"; "edge": EdgeName; "state": State} // 有限モードのみ。
             | {"version": 1; "op": "is_event"; "edge": EdgeName; "state": State; "event": Event}
             | {"version": 1; "op": "guard"; "edge": EdgeName; "state": State; "event": Event}
             | {"version": 1; "op": "leaves"; "edge": EdgeName; "state": State; "event": Event} // 有限モードのみ。
             | {"version": 1; "op": "trans"; "edge": EdgeName; "state": State; "event": Event} // 有限モードのみ。
             | {"version": 1; "op": "trans"; "edge": EdgeName; "state": State; "event": Event; "post_state": State}; // 無限モードのみ。

type Reply = {"version": 1; "mode": "finite" | "infinite"; "ir": string; "lang_index": number} // model への応答。ir は内部表現の正規形、lang_index は表現の番号。
           | {"version": 1; "states": State[]} // 有限モードの init・trans への応答。
           | {"version": 1; "edges": {"src": StateID; "edge": EdgeName; "dst": StateID | null}[]} // edges への応答。dst は、終端の辺では null。
           | {"version": 1; "events": Event[]} // events への応答。
           | {"version": 1; "holds": boolean} // is_event・guard と、無限モードの init・trans への応答。
           | {"version": 1; "leaves": boolean[]} // leaves への応答。
           | {"version": 1; "error": string}; // リクエストに応えられない理由。

type EdgeName = string; // 命名子が返す文字列。

type Event = VisibleEvent
           | {"tau": PlainEvent | ChannelEvent | null}; // 内部イベント。元のイベントをもつとき元のイベント、もたないとき null。
```

`op` は、`model` を除き、リクエストに応える構成要素の理論の名前（[`MODEL_ja.md`](MODEL_ja.md) の表）から、`_finite`・`_infinite` を除いた名前である。
ドライバーは、`states`・`edges`・`events`・`leaves` を、構成要素が返すリストの順に並べる。
`State` は [ANIMATION_JSON_ja.md](ANIMATION_JSON_ja.md) で、`VisibleEvent`・`PlainEvent`・`ChannelEvent` は [GUARD_JUDGE_JSON_ja.md](GUARD_JUDGE_JSON_ja.md) で定める。

ドライバーは、次のいずれかに当たるリクエストに、`error` を応答する。

1. `Request` の形でないリクエスト（知らないバージョン番号か知らないフィールドをもつリクエストを含む）。
2. 自身のモードのものでないリクエスト。
3. `edge` の名前の辺がないリクエスト。

リクエストの `edge`・`state`・`event`・`post_state` が、それを渡す構成要素の事前条件（[`MODEL_ja.md`](MODEL_ja.md) の表）を満たすことは、ドライバーの事前条件である。
