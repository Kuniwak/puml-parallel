# 差分テストドライバーの JSON

[差分テストドライバー](DRIVER_ja.md#差分テストドライバー)へのリクエストと、そのレスポンスの形式を定める。
リクエストとレスポンスは1行に1つの JSON である。
ドライバーは、リクエストを標準入力から読むたびに、そのレスポンスを標準出力に書き出してから、次のリクエストを読む。
ハーネスが、レスポンスを読んでから次のリクエストを決めるからである。


## リクエストとレスポンスの対応

ドライバーは、モードごとに次の図のとおりに、読んだリクエストにレスポンスを1つ返す。

有限モードのドライバーは、次の図に従う。

```plantuml
@startuml difftest_finite
' CSDF-LANG ja
state "リクエスト待ち" as waiting
state "モデルの識別を返す" as answering_model
answering_model : ja: result ; モードと内部表現の正規形と表現の番号の組
state "状態のリストを返す" as answering_states
answering_states : ja: result ; State のリスト
state "辺のリストを返す" as answering_edges
answering_edges : ja: result ; 辺のリスト
state "イベントのリストを返す" as answering_events
answering_events : ja: result ; Event のリスト
state "真偽値を返す" as answering_holds
answering_holds : ja: result ; 真偽値
state "葉の真偽値を返す" as answering_leaves
answering_leaves : ja: result ; 真偽値か null のリスト
state "エラーを返す" as answering_error
answering_error : ja: result ; エラーの理由
state "終わった" as finished

note as channels
  channel ja: req_events : EVENTS のリクエスト
  channel ja: req_is_event : IS_EVENT のリクエスト
  channel ja: req_guard : GUARD のリクエスト
  channel ja: req_leaves : LEAVES のリクエスト
  channel ja: req_trans : TRANS のリクエスト
  channel ja: req_rejected : エラーを返すリクエストの行
  channel ja: res_model : モードと内部表現の正規形と表現の番号の組
  channel ja: res_states : State のリスト
  channel ja: res_edges : 辺のリスト
  channel ja: res_events : Event のリスト
  channel ja: res_holds : 真偽値
  channel ja: res_leaves : 真偽値か null のリスト
  channel ja: res_error : エラーの理由
end note

[*] --> waiting
waiting --> answering_model : ja: req_model ; 真 ; result' は、ドライバーのモードと、モデルに埋め込んだ内部表現の正規形と表現の番号の組である
waiting --> answering_states : ja: req_init ; 真 ; result' は、初期化子のリストである
waiting --> answering_edges : ja: req_edges ; 真 ; result' は、辺列挙子が返すリストである
waiting --> answering_events : ja: req_events?r ; 真 ; result' は、r の辺と事前状態についてイベント列挙子が返すリストである
waiting --> answering_holds : ja: req_is_event?r ; 真 ; result' は、r の辺と事前状態とイベントについてイベント判定子が返す真偽値である
waiting --> answering_holds : ja: req_guard?r ; 真 ; result' は、r の辺と事前状態とイベントについてガード評価子が返す真偽値である
waiting --> answering_leaves : ja: req_leaves?r ; 真 ; result' は、r の辺と事前状態とイベントについてガード解析子が返すリストである
waiting --> answering_states : ja: req_trans?r ; 真 ; result' は、r の辺と事前状態とイベントについて遷移子が返すリストである
waiting --> answering_error : ja: req_rejected?l ; 真 ; result' は、l に応えられない理由である
answering_model --> waiting : ja: res_model!result
answering_states --> waiting : ja: res_states!result
answering_edges --> waiting : ja: res_edges!result
answering_events --> waiting : ja: res_events!result
answering_holds --> waiting : ja: res_holds!result
answering_leaves --> waiting : ja: res_leaves!result
answering_error --> waiting : ja: res_error!result

waiting --> finished : ja: eof
finished --> [*]
@enduml
```

無限モードのドライバーは、次の図に従う。

```plantuml
@startuml difftest_infinite
' CSDF-LANG ja
state "リクエスト待ち" as waiting
state "モデルの識別を返す" as answering_model
answering_model : ja: result ; モードと内部表現の正規形と表現の番号の組
state "辺のリストを返す" as answering_edges
answering_edges : ja: result ; 辺のリスト
state "真偽値を返す" as answering_holds
answering_holds : ja: result ; 真偽値
state "エラーを返す" as answering_error
answering_error : ja: result ; エラーの理由
state "終わった" as finished

note as channels
  channel ja: req_init : INIT のリクエスト
  channel ja: req_is_event : IS_EVENT のリクエスト
  channel ja: req_guard : GUARD のリクエスト
  channel ja: req_trans : TRANS のリクエスト
  channel ja: req_rejected : エラーを返すリクエストの行
  channel ja: res_model : モードと内部表現の正規形と表現の番号の組
  channel ja: res_edges : 辺のリスト
  channel ja: res_holds : 真偽値
  channel ja: res_error : エラーの理由
end note

[*] --> waiting
waiting --> answering_model : ja: req_model ; 真 ; result' は、ドライバーのモードと、モデルに埋め込んだ内部表現の正規形と表現の番号の組である
waiting --> answering_holds : ja: req_init?r ; 真 ; result' は、r の状態について初期化子が返す真偽値である
waiting --> answering_edges : ja: req_edges ; 真 ; result' は、辺列挙子が返すリストである
waiting --> answering_holds : ja: req_is_event?r ; 真 ; result' は、r の辺と事前状態とイベントについてイベント判定子が返す真偽値である
waiting --> answering_holds : ja: req_guard?r ; 真 ; result' は、r の辺と事前状態とイベントについてガード評価子が返す真偽値である
waiting --> answering_holds : ja: req_trans?r ; 真 ; result' は、r の辺と事前状態とイベントと事後状態について遷移子が返す真偽値である
waiting --> answering_error : ja: req_rejected?l ; 真 ; result' は、l に応えられない理由である
answering_model --> waiting : ja: res_model!result
answering_edges --> waiting : ja: res_edges!result
answering_holds --> waiting : ja: res_holds!result
answering_error --> waiting : ja: res_error!result

waiting --> finished : ja: eof
finished --> [*]
@enduml
```

図のイベントは、次の JSON の1行を読むことか書くことを表す。

- `req_rejected` を除く `req_` で始まるイベントは、残りの名前を大文字にした `method` をもち、[エラーを返すリクエスト](#エラーを返すリクエスト)でないリクエストを読むことを表す。
- `req_rejected` は、エラーを返すリクエストの行を読むことを表す。
- `res_` で始まるイベントは、同じ名前をコメントにもつ `Response` の形のレスポンスを書くことを表す。

`eof` は、標準入力を読み終えることを表す。


## 型

リクエストは次の型 `Request` の値であり、レスポンスは次の型 `Response` の値である。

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

type Response = {"version": 1; "mode": "FINITE" | "INFINITE"; "ir": string; "lang_index": number} // res_model。ir は内部表現の正規形、lang_index は表現の番号。
              | {"version": 1; "states": State[]} // res_states。
              | {"version": 1; "edges": {"src": StateID; "edge": string; "dst": StateID | null}[]} // res_edges。dst は、終端の辺では null。
              | {"version": 1; "events": Event[]} // res_events。
              | {"version": 1; "holds": boolean} // res_holds。
              | {"version": 1; "leaves": (boolean | null)[]} // res_leaves。[不明な葉](MODEL_ja.md#不明な葉)は null。
              | ErrorResponse; // res_error。

type Event = VisibleEvent
           | {"type": "TAU"; "original": PlainEvent | ChannelEvent | undefined}; // 内部イベント。original は元のイベント。
```

`method` は、`MODEL` を除き、リクエストに応える構成要素の理論の名前（[`MODEL_ja.md`](MODEL_ja.md) の表）から、`_finite`・`_infinite` を除いて大文字にした名前である。
`edge` は、辺の名前の文字列（辺命名子が返す文字列）である。
ドライバーは、`states`・`edges`・`events`・`leaves` を、構成要素が返すリストの順に並べる。
`State`・`VisibleEvent`・`PlainEvent`・`ChannelEvent`・`ErrorResponse` は [DRIVER_JSON_ja.md](DRIVER_JSON_ja.md) で定める。


## エラーを返すリクエスト

ドライバーは、次のいずれかに当たるリクエストに、`ErrorResponse` を返す。

1. `Request` の形でないリクエスト（知らないバージョン番号か知らないフィールドをもつリクエストを含む）。
2. 自身のモードのものでないリクエスト。
3. `edge` の名前の辺がないリクエスト。

リクエストの `edge`・`state`・`event`・`post_state` が、それを渡す構成要素の事前条件（[`MODEL_ja.md`](MODEL_ja.md) の表）を満たすことは、ドライバーの事前条件である。
