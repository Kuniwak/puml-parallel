# 差分テストドライバーの JSON

[差分テストドライバー](DRIVER_ja.md#差分テストドライバー)へのリクエストと、そのレスポンスの形式を定める。
リクエストとレスポンスは1行に1つの JSON である。
ドライバーは、リクエストを標準入力から読むたびに、そのレスポンスを標準出力に書き出してから、次のリクエストを読む。
ハーネスが、レスポンスを読んでから次のリクエストを決めるからである。

```typescript
type Request = {"version": 1; "method": "MODEL"}
             | {"version": 1; "method": "INIT"} // 有限モードのみ。
             | {"version": 1; "method": "INIT"; "post_state": State} // 無限モードのみ。
             | {"version": 1; "method": "EDGES"}
             | {"version": 1; "method": "EVENTS"; "edge": string; "state": State} // 有限モードのみ。
             | {"version": 1; "method": "IS_EVENT"; "edge": string; "state": State; "event": Event}
             | {"version": 1; "method": "GUARD"; "edge": string; "state": State; "event": Event}
             | {"version": 1; "method": "LEAVES"; "edge": string; "state": State; "event": Event} // 有限モードのみ。
             | {"version": 1; "method": "TRANS"; "edge": string; "state": State; "event": Event} // 有限モードのみ。
             | {"version": 1; "method": "TRANS"; "edge": string; "state": State; "event": Event; "post_state": State}; // 無限モードのみ。

type Response = {"version": 1; "mode": "FINITE" | "INFINITE"; "ir": string; "lang_index": number} // MODEL へのレスポンス。ir は内部表現の正規形、lang_index は表現の番号。
              | {"version": 1; "states": State[]} // 有限モードの INIT・TRANS へのレスポンス。
              | {"version": 1; "edges": {"src": StateID; "edge": string; "dst": StateID | null}[]} // EDGES へのレスポンス。dst は、終端の辺では null。
              | {"version": 1; "events": Event[]} // EVENTS へのレスポンス。
              | {"version": 1; "holds": boolean} // IS_EVENT・GUARD と、無限モードの INIT・TRANS へのレスポンス。
              | {"version": 1; "leaves": (boolean | null)[]} // LEAVES へのレスポンス。[不明な葉](MODEL_ja.md#不明な葉)は null。
              | ErrorResponse;

type Event = VisibleEvent
           | {"type": "TAU"; "original": PlainEvent | ChannelEvent | undefined}; // 内部イベント。original は元のイベント。
```

`method` は、`MODEL` を除き、リクエストに応える構成要素の理論の名前（[`MODEL_ja.md`](MODEL_ja.md) の表）から、`_finite`・`_infinite` を除いて大文字にした名前である。
`edge` は、辺の名前の文字列（辺命名子が返す文字列）である。
ドライバーは、`states`・`edges`・`events`・`leaves` を、構成要素が返すリストの順に並べる。
`State`・`VisibleEvent`・`PlainEvent`・`ChannelEvent`・`ErrorResponse` は [DRIVER_JSON_ja.md](DRIVER_JSON_ja.md) で定める。

ドライバーは、次のいずれかに当たるリクエストに、`ErrorResponse` を返す。

1. `Request` の形でないリクエスト（知らないバージョン番号か知らないフィールドをもつリクエストを含む）。
2. 自身のモードのものでないリクエスト。
3. `edge` の名前の辺がないリクエスト。

リクエストの `edge`・`state`・`event`・`post_state` が、それを渡す構成要素の事前条件（[`MODEL_ja.md`](MODEL_ja.md) の表）を満たすことは、ドライバーの事前条件である。
