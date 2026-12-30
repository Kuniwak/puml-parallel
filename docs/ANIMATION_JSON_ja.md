# アニメーションドライバーの JSON

[アニメーションドライバー](DRIVER_ja.md#アニメーションドライバー)へのリクエストと、そのレスポンスの形式を定める。
クライアントは、接続にリクエストを1行に1つの JSON で書く。
ドライバーは、各リクエストへのレスポンスをリクエストの順に、同じ接続に1行に1つの JSON で書く。


## リクエストとレスポンスの対応

ドライバーは、次の図のとおりに、受け取ったリクエストにレスポンスを1つ返す。

```plantuml
@startuml animation_protocol
' CSDF-LANG isabelle
state "リクエスト待ち" as listening {
  state "sessions" as listening_sessions <<promote>> {
    state "初期状態の選択" as selecting_initial_state
    state "イベントの選択" as selecting_event
    selecting_event : isabelle: run ; ('s, 'edge_id, 'a) edge_run
    state "事後状態の選択" as selecting_post_state
    selecting_post_state : isabelle: run ; ('s, 'edge_id, 'a) edge_run
    selecting_post_state : isabelle: chosen ; ('edge_id, 'a) edge_event
    state "✓ の後" as ended
    ended : isabelle: run ; ('s, 'edge_id, 'a) edge_run

    state "初期状態の候補を返す" as answering_initial_state
    state "イベントの候補を返す" as answering_event
    answering_event : isabelle: run ; ('s, 'edge_id, 'a) edge_run
    answering_event : isabelle: cs ; ('edge_id, 'a) edge_event list
    state "事後状態の候補を返す" as answering_post_state
    answering_post_state : isabelle: run ; ('s, 'edge_id, 'a) edge_run
    answering_post_state : isabelle: chosen ; ('edge_id, 'a) edge_event
    state "✓ の後であることを返す" as answering_ended
    answering_ended : isabelle: run ; ('s, 'edge_id, 'a) edge_run
    state "終えたことを返す" as answering_closed

    note as session_channels
      channel isabelle: req_show_event : 'a event
      channel isabelle: req_choose_initial_state : nat
      channel isabelle: req_choose_event : nat
      channel isabelle: req_enter_event : tuple ('a event) nat
      channel isabelle: req_choose_post_state : nat
      channel isabelle: res_initial_state_selection : 's list
      channel isabelle: res_event_selection : tuple (('s, 'edge_id, 'a) edge_run) (('edge_id, 'a) edge_event list)
      channel isabelle: res_post_state_selection : tuple (('s, 'edge_id, 'a) edge_run) (tuple (('edge_id, 'a) edge_event) ('s list))
      channel isabelle: res_ended : ('s, 'edge_id, 'a) edge_run
    end note

    [*] --> answering_initial_state : isabelle: req_new
    answering_initial_state --> selecting_initial_state : isabelle: res_initial_state_selection!init_finite
    answering_event --> selecting_event : isabelle: res_event_selection!(run, cs) ; True ; run' = run
    answering_post_state --> selecting_post_state : isabelle: res_post_state_selection!(run, chosen, post_state_choices run chosen) ; True ; run' = run ∧ chosen' = chosen
    answering_ended --> ended : isabelle: res_ended!run ; True ; run' = run

    selecting_initial_state --> answering_event : isabelle: req_choose_initial_state?n ; n < length init_finite ; run' = (init_finite ! n, []) ∧ cs' = event_choices (init_finite ! n, [])
    selecting_event --> answering_post_state : isabelle: req_choose_event?n ; n < length (event_choices run) ∧ snd (event_choices run ! n) ≠ Tick ; run' = run ∧ chosen' = event_choices run ! n
    selecting_event --> answering_ended : isabelle: req_choose_event?n ; n < length (event_choices run) ∧ snd (event_choices run ! n) = Tick ; run' = run
    selecting_event --> answering_post_state : isabelle: req_enter_event?r ; snd r < length (entered_event_choices run (fst r)) ∧ fst r ≠ Tick ; run' = run ∧ chosen' = entered_event_choices run (fst r) ! snd r
    selecting_event --> answering_ended : isabelle: req_enter_event?r ; snd r < length (entered_event_choices run (fst r)) ∧ fst r = Tick ; run' = run
    selecting_post_state --> answering_event : isabelle: req_choose_post_state?n ; n < length (post_state_choices run chosen) ; run' = append_transition run chosen (post_state_choices run chosen ! n) ∧ cs' = event_choices (append_transition run chosen (post_state_choices run chosen ! n))

    selecting_event --> answering_initial_state : isabelle: req_back ; snd run = []
    selecting_event --> answering_post_state : isabelle: req_back ; snd run ≠ [] ; run' = undo_transition run ∧ chosen' = last_edge_event run
    selecting_post_state --> answering_event : isabelle: req_back ; True ; run' = run ∧ cs' = event_choices run
    ended --> answering_event : isabelle: req_back ; True ; run' = run ∧ cs' = event_choices run

    selecting_initial_state --> answering_initial_state : isabelle: req_show
    selecting_event --> answering_event : isabelle: req_show ; True ; run' = run ∧ cs' = event_choices run
    selecting_event --> answering_event : isabelle: req_show_event?b ; True ; run' = run ∧ cs' = entered_event_choices run b
    selecting_post_state --> answering_post_state : isabelle: req_show ; True ; run' = run ∧ chosen' = chosen
    ended --> answering_ended : isabelle: req_show ; True ; run' = run

    selecting_initial_state --> answering_closed : isabelle: req_close
    selecting_event --> answering_closed : isabelle: req_close
    selecting_post_state --> answering_closed : isabelle: req_close
    ended --> answering_closed : isabelle: req_close
    answering_closed --> [*] : isabelle: res_closed
  }
}
listening : isabelle: sessions ; dict session_id (tuple state_id (('s, 'edge_id, 'a) answered_session))
listening_sessions : isabelle: id ; session_id ; ('s, 'edge_id, 'a) answered_session
state "セッションの ID を返す" as answering_sessions
answering_sessions : isabelle: sessions ; dict session_id (tuple state_id (('s, 'edge_id, 'a) answered_session))
state "エラーを返す" as answering_error
answering_error : isabelle: sessions ; dict session_id (tuple state_id (('s, 'edge_id, 'a) answered_session))

note as channels
  channel isabelle: req_rejected : 'a event request option
  channel isabelle: res_sessions : session_id list
  channel isabelle: res_error : string
end note

[*] --> listening : isabelle: sessions' = Map.empty
listening --> answering_sessions : isabelle: req_list ; none_answering sessions ; sessions' = sessions
answering_sessions --> listening : isabelle: res_sessions?ks ; distinct ks ∧ set ks = dom sessions ; sessions' = sessions
listening --> answering_error : isabelle: req_rejected?l ; none_answering sessions ∧ rejected_line sessions l ; sessions' = sessions
answering_error --> listening : isabelle: res_error?reason ; True ; sessions' = sessions

note bottom of listening_sessions
  constrain isabelle: req_new ; none_answering sessions
  constrain isabelle: req_show ; none_answering sessions
  constrain isabelle: req_show_event?r ; none_answering sessions
  constrain isabelle: req_choose_initial_state?r ; none_answering sessions
  constrain isabelle: req_choose_event?r ; none_answering sessions
  constrain isabelle: req_enter_event?r ; none_answering sessions
  constrain isabelle: req_choose_post_state?r ; none_answering sessions
  constrain isabelle: req_back ; none_answering sessions
  constrain isabelle: req_close ; none_answering sessions
end note
@enduml
```

図のイベントは、次の JSON の1行を読むことか書くことを表す。

- `req_rejected` を除く `req_` で始まるイベントは、残りの名前を大文字にした `method` をもち、[エラーを返すリクエスト](#エラーを返すリクエスト)でないリクエストを読むことを表す。
- `req_rejected` は、エラーを返すリクエストの行を読むことを表す。
- `res_` で始まるイベントはレスポンスを書くことを表す。そのレスポンスの型は、[型](#型)の節でイベントの名前をコメントに書いた型である。

図の `id` は、リクエストが対象にするセッションの ID であり、`req_new` では、ドライバーが作るセッションの ID である。
図の式は Isabelle の式であり、理論 [`validation/common/infinite/Animation_Spec.thy`](validation/common/infinite/Animation_Spec.thy) の型と関数を使う。
辺付きの実行 `run`、候補のリストを返す関数、実行を変える関数は [`DRIVER_ja.md`](DRIVER_ja.md#アニメーションドライバーの状態遷移モデル) で説明する。
候補の番号は候補のリストの添字（0 始まり）である。
`none_answering sessions` は、`answering_` で始まる状態のセッションがないことを表す。
`rejected_line sessions l` は、行 `l` が[エラーを返すリクエスト](#エラーを返すリクエスト)であることを表す。

ユーザーは、イベント列挙子が返さないイベント（例：入力子が与えない値のイベント）を `ENTER_EVENT` で選べる。
`ENTER_EVENT` が番号をとるのは同じイベントを起こす辺が2本以上ありうるからである。


## 型

リクエストは次の型 `Request` の値であり、レスポンスは次の型 `Response` の値である。

```typescript
type Request = {"version": 1; "method": "NEW"}
             | {"version": 1; "method": "LIST"}
             | {"version": 1; "method": "SHOW"; "session": SessionID | undefined}
             | {"version": 1; "method": "SHOW_EVENT"; "session": SessionID | undefined; "event": VisibleEvent}
             | {"version": 1; "method": "CHOOSE_INITIAL_STATE"; "session": SessionID | undefined; "choice": number} // choice は候補の番号。
             | {"version": 1; "method": "CHOOSE_EVENT"; "session": SessionID | undefined; "choice": number} // choice は event_choices の番号。
             | {"version": 1; "method": "ENTER_EVENT"; "session": SessionID | undefined; "event": VisibleEvent; "choice": number} // choice は、event についての entered_event_choices の番号。
             | {"version": 1; "method": "CHOOSE_POST_STATE"; "session": SessionID | undefined; "choice": number}
             | {"version": 1; "method": "BACK"; "session": SessionID | undefined}
             | {"version": 1; "method": "CLOSE"; "session": SessionID | undefined};

type Response = View
              | {"version": 1; "sessions": SessionID[]} // res_sessions。セッションを作った順に並べる。
              | {"version": 1; "closed": SessionID} // res_closed。終えたセッション。
              | ErrorResponse; // res_error。

type SessionID = string; // ASCII の英数字からなる。

type View = {
  "version": 1;
  "session": SessionID;
  "events": VisibleEvent[];
} & (InitialStateSelection | EventSelection | PostStateSelection | Ended);

type InitialStateSelection = { // res_initial_state_selection。
  "phase": "SELECTING_INITIAL_STATE";
  "choices": State[];
};

type EventSelection = { // res_event_selection。
  "phase": "SELECTING_EVENT";
  "state": State;
  "choices": EdgeEvent[];
};

type PostStateSelection = { // res_post_state_selection。
  "phase": "SELECTING_POST_STATE";
  "state": State;
  "chosen": EdgeEvent;
  "choices": State[];
};

type Ended = { // res_ended。
  "phase": "ENDED";
  "state": State;
  "choices": [];
};

type EdgeEvent = {
  "edge": string; // 辺の名前の文字列。辺命名子が返す。
  "event": VisibleEvent | null; // 内部イベントでは null。
};
```

`VisibleEvent`・`State`・`ErrorResponse` は [DRIVER_JSON_ja.md](DRIVER_JSON_ja.md) で定める。
`View` のフィールドは、図のイベントの値から次のように決まる。

- `session` は、リクエストが対象にしたセッションの ID である。
- `events` はセッションのトレース（`trace_of_run run`。`res_ended` では、その末尾に ✓ を加える）である。
- `state` は `run` の最後の状態（`last_state run`）である。
- `chosen` は、状態変数 `chosen` の辺の名前とイベントをもつ `EdgeEvent` である。
- `choices` は候補のリストである。`res_ended` では空である。

ドライバーがセッションを1つだけもつとき、`session` のないリクエストは、そのセッションへのリクエストである。


## エラーを返すリクエスト

ドライバーは、次のどちらかに当たるリクエストに `ErrorResponse` を返す。

1. `Request` の形でないリクエスト（知らないバージョン番号か知らないフィールドをもつリクエストを含む）。
2. [図](#リクエストとレスポンスの対応)のどの遷移でも読めないリクエスト（例：`session` のセッションがないリクエスト、セッションが1つでないときの `session` のないリクエスト、`choice` の番号の候補がないリクエスト）。
