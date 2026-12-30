# アニメーションドライバーの JSON

[アニメーションドライバー](DRIVER_ja.md#アニメーションドライバー)へのリクエストと、そのレスポンスの形式を定める。
クライアントは、接続にリクエストを1行に1つの JSON で書く。
ドライバーは、各リクエストへのレスポンスをリクエストの順に、同じ接続に1行に1つの JSON で書く。


## リクエストとレスポンスの対応

ドライバーは、次の図のとおりに、受け取ったリクエストにレスポンスを1つ返す。

```plantuml
@startuml animation_protocol
' CSDF-LANG ja
state "リクエスト待ち" as listening {
  state "sessions" as listening_sessions <<promote>> {
    state "初期状態の選択" as selecting_initial_state
    state "イベントの選択" as selecting_event
    selecting_event : ja: run ; 辺付きの実行
    state "事後状態の選択" as selecting_post_state
    selecting_post_state : ja: run ; 辺付きの実行
    selecting_post_state : ja: chosen ; 選んだ辺とイベントの組
    state "✓ の後" as ended
    ended : ja: run ; 辺付きの実行

    state "初期状態の候補を返す" as answering_initial_state
    state "イベントの候補を返す" as answering_event
    answering_event : ja: run ; 辺付きの実行
    answering_event : ja: cs ; 候補のリスト
    state "事後状態の候補を返す" as answering_post_state
    answering_post_state : ja: run ; 辺付きの実行
    answering_post_state : ja: chosen ; 選んだ辺とイベントの組
    state "✓ の後であることを返す" as answering_ended
    answering_ended : ja: run ; 辺付きの実行
    state "終えたことを返す" as answering_closed

    note as session_channels
      channel ja: req_show_event : SHOW_EVENT のリクエスト
      channel ja: req_choose_initial_state : CHOOSE_INITIAL_STATE のリクエスト
      channel ja: req_choose_event : CHOOSE_EVENT のリクエスト
      channel ja: req_choose_post_state : CHOOSE_POST_STATE のリクエスト
      channel ja: res_initial_state_selection : 候補のリスト
      channel ja: res_event_selection : 辺付きの実行と候補のリストの組
      channel ja: res_post_state_selection : 辺付きの実行と選んだ組と候補のリストの組
      channel ja: res_ended : 辺付きの実行
    end note

    [*] --> answering_initial_state : ja: req_new
    answering_initial_state --> selecting_initial_state : ja: res_initial_state_selection!initial_states
    answering_event --> selecting_event : ja: res_event_selection!(run, cs) ; 真 ; run' = run
    answering_post_state --> selecting_post_state : ja: res_post_state_selection!(run, chosen, post_states(run, chosen)) ; 真 ; run' = run であり、chosen' = chosen である
    answering_ended --> ended : ja: res_ended!run ; 真 ; run' = run

    selecting_initial_state --> answering_event : ja: req_choose_initial_state?r ; r.choice は initial_states の添字である ; run' = [initial_states[r.choice]] であり、cs' = edge_events(run', undefined) である
    selecting_event --> answering_post_state : ja: req_choose_event?r ; r.choice は edge_events(run, r.event) の添字であり、edge_events(run, r.event)[r.choice] のイベントは ✓ でない ; run' = run であり、chosen' = edge_events(run, r.event)[r.choice] である
    selecting_event --> answering_ended : ja: req_choose_event?r ; r.choice は edge_events(run, r.event) の添字であり、edge_events(run, r.event)[r.choice] のイベントは ✓ である ; run' = run
    selecting_post_state --> answering_event : ja: req_choose_post_state?r ; r.choice は post_states(run, chosen) の添字である ; run' は run の末尾に chosen と post_states(run, chosen)[r.choice] を順に加えた列であり、cs' = edge_events(run', undefined) である

    selecting_event --> answering_initial_state : ja: req_back ; run の長さは1である
    selecting_event --> answering_post_state : ja: req_back ; run の長さは3以上である ; run' は run から最後の2つの要素を除いた列であり、chosen' は run の最後から2番目の要素である
    selecting_post_state --> answering_event : ja: req_back ; 真 ; run' = run であり、cs' = edge_events(run, undefined) である
    ended --> answering_event : ja: req_back ; 真 ; run' = run であり、cs' = edge_events(run, undefined) である

    selecting_initial_state --> answering_initial_state : ja: req_show
    selecting_event --> answering_event : ja: req_show ; 真 ; run' = run であり、cs' = edge_events(run, undefined) である
    selecting_event --> answering_event : ja: req_show_event?r ; 真 ; run' = run であり、cs' = edge_events(run, r.event) である
    selecting_post_state --> answering_post_state : ja: req_show ; 真 ; run' = run であり、chosen' = chosen である
    ended --> answering_ended : ja: req_show ; 真 ; run' = run

    selecting_initial_state --> answering_closed : ja: req_close
    selecting_event --> answering_closed : ja: req_close
    selecting_post_state --> answering_closed : ja: req_close
    ended --> answering_closed : ja: req_close
    answering_closed --> [*] : ja: res_closed
  }
}
listening : ja: sessions ; dict (SessionID) (tuple (状態の ID) (セッションの状態変数の値))
listening_sessions : ja: id ; SessionID ; セッションの状態変数の値
state "セッションの ID を返す" as answering_sessions
answering_sessions : ja: sessions ; dict (SessionID) (tuple (状態の ID) (セッションの状態変数の値))
state "エラーを返す" as answering_error
answering_error : ja: sessions ; dict (SessionID) (tuple (状態の ID) (セッションの状態変数の値))

note as channels
  channel ja: req_rejected : エラーを返すリクエストの行
  channel ja: res_sessions : SessionID のリスト
  channel ja: res_error : 文字列
end note

[*] --> listening : ja: sessions' は空の辞書である
listening --> answering_sessions : ja: req_list ; レスポンスを待つセッションがない ; sessions' = sessions
answering_sessions --> listening : ja: res_sessions?l ; l は sessions のすべてのキーを重複なく並べたリストである ; sessions' = sessions
listening --> answering_error : ja: req_rejected?l ; レスポンスを待つセッションがない ; sessions' = sessions
answering_error --> listening : ja: res_error?reason ; 真 ; sessions' = sessions

note bottom of listening_sessions
  constrain ja: req_new ; レスポンスを待つセッションがない
  constrain ja: req_show ; レスポンスを待つセッションがない
  constrain ja: req_show_event?r ; レスポンスを待つセッションがない
  constrain ja: req_choose_initial_state?r ; レスポンスを待つセッションがない
  constrain ja: req_choose_event?r ; レスポンスを待つセッションがない
  constrain ja: req_choose_post_state?r ; レスポンスを待つセッションがない
  constrain ja: req_back ; レスポンスを待つセッションがない
  constrain ja: req_close ; レスポンスを待つセッションがない
end note
@enduml
```

図のイベントは、次の JSON の1行を読むことか書くことを表す。

- `req_rejected` を除く `req_` で始まるイベントは、残りの名前を大文字にした `method` をもち、[エラーを返すリクエスト](#エラーを返すリクエスト)でないリクエストを読むことを表す。
- `req_rejected` は、エラーを返すリクエストの行を読むことを表す。
- `res_` で始まるイベントはレスポンスを書くことを表す。そのレスポンスの型は、[型](#型)の節でイベントの名前をコメントに書いた型である。

図の `id` は、リクエストが対象にするセッションの ID であり、`req_new` では、ドライバーが作るセッションの ID である。
辺付きの実行とセッションのトレースは [`DRIVER_ja.md`](DRIVER_ja.md#アニメーションドライバーの状態遷移モデル) が定める。
レスポンスを待つセッションとは、`answering_` で始まる状態のセッションである。
候補のリストは次の3つであり、候補の番号はそのリストの添字（0 始まり）である。

1. `initial_states` は初期化子が返すリストである。
2. `edge_events(run, event)` は、`run` の最後の状態から出る辺と、その辺のイベントの組のうち、ガードが真であるもののリストである。
   `event` が `undefined` のとき、辺のイベントはイベント列挙子が返すイベントである。組は辺列挙子のリストの辺の順に並べ、辺が同じ組どうしはイベント列挙子のリストの順に並べる。
   `event` が `undefined` でないとき、辺のイベントは `event` が表すイベントだけである。イベント判定子が偽を返す辺の組はリストに含めない。イベント列挙子がそのイベントを返すか否かは問わない。組は辺列挙子のリストの辺の順に並べる。
3. `post_states(run, chosen)` は、`run` の最後の状態と `chosen` の辺とイベントについて遷移子が返すリストである。

したがって、ユーザーは、イベント列挙子が返さないイベント（例：入力子が与えない値のイベント）も `CHOOSE_EVENT` の `event` で選べる。


## 型

リクエストは次の型 `Request` の値であり、レスポンスは次の型 `Response` の値である。

```typescript
type Request = {"version": 1; "method": "NEW"}
             | {"version": 1; "method": "LIST"}
             | {"version": 1; "method": "SHOW"; "session": SessionID | undefined}
             | {"version": 1; "method": "SHOW_EVENT"; "session": SessionID | undefined; "event": VisibleEvent}
             | {"version": 1; "method": "CHOOSE_INITIAL_STATE"; "session": SessionID | undefined; "choice": number} // choice は候補の番号。
             | {"version": 1; "method": "CHOOSE_EVENT"; "session": SessionID | undefined; "event": VisibleEvent | undefined; "choice": number}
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
- `events` はセッションのトレースである。
- `state` は `run` の最後の状態である。
- `chosen` は、状態変数 `chosen` の辺の名前とイベントをもつ `EdgeEvent` である。
- `choices` は候補のリストである。`res_ended` では空である。

ドライバーがセッションを1つだけもつとき、`session` のないリクエストは、そのセッションへのリクエストである。


## エラーを返すリクエスト

ドライバーは、次のどちらかに当たるリクエストに `ErrorResponse` を返す。

1. `Request` の形でないリクエスト（知らないバージョン番号か知らないフィールドをもつリクエストを含む）。
2. [図](#リクエストとレスポンスの対応)のどの遷移でも読めないリクエスト（例：`session` のセッションがないリクエスト、セッションが1つでないときの `session` のないリクエスト、`choice` の番号の候補がないリクエスト）。
