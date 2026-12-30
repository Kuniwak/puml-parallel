# 差分テストドライバーの JSON

[差分テストドライバー](DRIVER_ja.md#差分テストドライバー)へのリクエストと、そのレスポンスの形式を定める。
リクエストとレスポンスは1行に1つの JSON である。
ドライバーは、リクエストを標準入力から読むたびに、そのレスポンスを標準出力に書き出してから、次のリクエストを読む。
ハーネスが、レスポンスを読んでから次のリクエストを決めるからである。


## リクエストとレスポンスの対応

ドライバーは、モードごとに次の図のとおりに、読んだリクエストにレスポンスを1つ返す。

有限モードのドライバーは次の図に従う。

```plantuml
@startuml difftest_finite
' CSDF-LANG isabelle
state "リクエスト待ち" as waiting
state "モデルの識別を返す" as answering_model
answering_model : isabelle: result ; tuple mode (tuple string nat)
state "状態のリストを返す" as answering_states
answering_states : isabelle: result ; 's list
state "辺のリストを返す" as answering_edges
answering_edges : isabelle: result ; (state_id × edge_name × state_id option) list
state "イベントのリストを返す" as answering_events
answering_events : isabelle: result ; 'a event list
state "真偽値を返す" as answering_holds
answering_holds : isabelle: result ; bool
state "葉の真偽値を返す" as answering_leaves
answering_leaves : isabelle: result ; leaves
state "エラーを返す" as answering_error
answering_error : isabelle: result ; string
state "終わった" as finished

note as channels
  channel isabelle: req_events : tuple edge_name 's
  channel isabelle: req_is_event : tuple edge_name (tuple 's ('a event))
  channel isabelle: req_guard : tuple edge_name (tuple 's ('a event))
  channel isabelle: req_leaves : tuple edge_name (tuple 's ('a event))
  channel isabelle: req_trans : tuple edge_name (tuple 's ('a event))
  channel isabelle: req_rejected : ('s, 'a) finite_request option
  channel isabelle: res_model : tuple mode (tuple string nat)
  channel isabelle: res_states : 's list
  channel isabelle: res_edges : (state_id × edge_name × state_id option) list
  channel isabelle: res_events : 'a event list
  channel isabelle: res_holds : bool
  channel isabelle: res_leaves : leaves
  channel isabelle: res_error : string
end note

[*] --> waiting
waiting --> answering_model : isabelle: req_model ; True ; result' = (Finite, embedded_ir, embedded_lang_index)
waiting --> answering_states : isabelle: req_init ; True ; result' = init_finite
waiting --> answering_edges : isabelle: req_edges ; True ; result' = named_edges
waiting --> answering_events : isabelle: req_events?r ; fst r ∈ edge_names ; result' = events_finite (edge_named (fst r)) (snd r)
waiting --> answering_holds : isabelle: req_is_event?r ; fst r ∈ edge_names ; result' = is_event (edge_named (fst r)) (fst (snd r)) (snd (snd r))
waiting --> answering_holds : isabelle: req_guard?r ; fst r ∈ edge_names ; result' = guard_finite (edge_named (fst r)) (fst (snd r)) (snd (snd r))
waiting --> answering_leaves : isabelle: req_leaves?r ; fst r ∈ edge_names ; result' = leaves_finite (edge_named (fst r)) (fst (snd r)) (snd (snd r))
waiting --> answering_states : isabelle: req_trans?r ; fst r ∈ edge_names ; result' = trans_finite (edge_named (fst r)) (fst (snd r)) (snd (snd r))
waiting --> answering_error : isabelle: req_rejected?l ; finite_rejected_line l ; result' ∈ UNIV
answering_model --> waiting : isabelle: res_model!result
answering_states --> waiting : isabelle: res_states!result
answering_edges --> waiting : isabelle: res_edges!result
answering_events --> waiting : isabelle: res_events!result
answering_holds --> waiting : isabelle: res_holds!result
answering_leaves --> waiting : isabelle: res_leaves!result
answering_error --> waiting : isabelle: res_error!result

waiting --> finished : isabelle: eof
finished --> [*]
@enduml
```

無限モードのドライバーは次の図に従う。

```plantuml
@startuml difftest_infinite
' CSDF-LANG isabelle
state "リクエスト待ち" as waiting
state "モデルの識別を返す" as answering_model
answering_model : isabelle: result ; tuple mode (tuple string nat)
state "辺のリストを返す" as answering_edges
answering_edges : isabelle: result ; (state_id × edge_name × state_id option) list
state "真偽値を返す" as answering_holds
answering_holds : isabelle: result ; bool
state "エラーを返す" as answering_error
answering_error : isabelle: result ; string
state "終わった" as finished

note as channels
  channel isabelle: req_init : 's
  channel isabelle: req_is_event : tuple edge_name (tuple 's ('a event))
  channel isabelle: req_guard : tuple edge_name (tuple 's ('a event))
  channel isabelle: req_trans : tuple edge_name (tuple 's (tuple ('a event) 's))
  channel isabelle: req_rejected : ('s, 'a) infinite_request option
  channel isabelle: res_model : tuple mode (tuple string nat)
  channel isabelle: res_edges : (state_id × edge_name × state_id option) list
  channel isabelle: res_holds : bool
  channel isabelle: res_error : string
end note

[*] --> waiting
waiting --> answering_model : isabelle: req_model ; True ; result' = (Infinite, embedded_ir, embedded_lang_index)
waiting --> answering_holds : isabelle: req_init?s ; True ; result' = init_infinite s
waiting --> answering_edges : isabelle: req_edges ; True ; result' = named_edges
waiting --> answering_holds : isabelle: req_is_event?r ; fst r ∈ edge_names ; result' = is_event (edge_named (fst r)) (fst (snd r)) (snd (snd r))
waiting --> answering_holds : isabelle: req_guard?r ; fst r ∈ edge_names ; result' = guard_infinite (edge_named (fst r)) (fst (snd r)) (snd (snd r))
waiting --> answering_holds : isabelle: req_trans?r ; fst r ∈ edge_names ; result' = trans_infinite (edge_named (fst r)) (fst (snd r)) (fst (snd (snd r))) (snd (snd (snd r)))
waiting --> answering_error : isabelle: req_rejected?l ; infinite_rejected_line l ; result' ∈ UNIV
answering_model --> waiting : isabelle: res_model!result
answering_edges --> waiting : isabelle: res_edges!result
answering_holds --> waiting : isabelle: res_holds!result
answering_error --> waiting : isabelle: res_error!result

waiting --> finished : isabelle: eof
finished --> [*]
@enduml
```

図のイベントは、次の JSON の1行を読むことか書くことを表す。

- `req_rejected` を除く `req_` で始まるイベントは、残りの名前を大文字にした `method` をもち、[エラーを返すリクエスト](#エラーを返すリクエスト)でないリクエストを読むことを表す。
- `req_rejected` は、エラーを返すリクエストの行を読むことを表す。
- `res_` で始まるイベントは、同じ名前をコメントにもつ `Response` の形のレスポンスを書くことを表す。

`eof` は、標準入力を読み終えることを表す。

図の式は Isabelle の式であり、理論 [`validation/common/infinite/Model_Spec.thy`](validation/common/infinite/Model_Spec.thy) の[モデルの構成要素](MODEL_ja.md)と、理論 [`validation/common/infinite/Difftest_Spec.thy`](validation/common/infinite/Difftest_Spec.thy) の次の型と関数を使う。

- `named_edges` は、辺列挙子が返すリストの各組（遷移元の状態 ID・辺の ID・遷移先の状態 ID）の辺の ID を、その辺の名前に置き換えたリストである。
- `edge_names` は辺列挙子の辺の名前の集合であり、`edge_named n` は、`edge_names` の要素 `n` を名前にもつ辺である。
- `embedded_ir` と `embedded_lang_index` は、モデルに埋め込んだ内部表現の正規形と表現の番号である。
- `finite_rejected_line l` は、行 `l` が有限モードで[エラーを返すリクエスト](#エラーを返すリクエスト)であることを表し、`infinite_rejected_line l` は、`l` が無限モードでそうであることを表す。

イベントの値 `r` は、辺の名前・事前状態・イベント・事後状態のうちリクエストがもつものを、この順に並べた組である。
`result' ∈ UNIV` は値を定めないことを表す。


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

`method` は、`MODEL` を除き、リクエストに応える構成要素の理論の名前（[`MODEL_ja.md`](MODEL_ja.md) の表）から `_finite`・`_infinite` を除いて大文字にした名前である。
`edge` は、辺の名前の文字列（辺命名子が返す文字列）である。
ドライバーは、`states`・`edges`・`events`・`leaves` を、構成要素が返すリストの順に並べる。
`State`・`VisibleEvent`・`PlainEvent`・`ChannelEvent`・`ErrorResponse` は [DRIVER_JSON_ja.md](DRIVER_JSON_ja.md) で定める。


## エラーを返すリクエスト

ドライバーは、次のいずれかに当たるリクエストに `ErrorResponse` を返す。

1. `Request` の形でないリクエスト（知らないバージョン番号か知らないフィールドをもつリクエストを含む）。
2. 自身のモードのものでないリクエスト。
3. `edge` の名前の辺がないリクエスト。

リクエストの `edge`・`state`・`event`・`post_state` が、それを渡す構成要素の事前条件（[`MODEL_ja.md`](MODEL_ja.md) の表）を満たすことはドライバーの事前条件である。
