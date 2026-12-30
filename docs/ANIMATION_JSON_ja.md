# アニメーションドライバーの JSON

[アニメーションドライバー](DRIVER_ja.md#アニメーションドライバー)へのリクエストと、そのレスポンスの形式を定める。
クライアントは、接続にリクエストを1行に1つの JSON で書く。
ドライバーは、各リクエストへのレスポンスを、リクエストの順に、同じ接続に1行に1つの JSON で書く。


## リクエストとレスポンスの対応

ドライバーは、次の図のとおりに、受け取ったリクエストにレスポンスを1つ返す。

```plantuml
@startuml animation_protocol
' CSDF-LANG ja
state "リクエスト待ち" as listening {
  state "sessions" as listening_sessions <<promote>> {
    state "リクエスト待ちのセッション" as idle
    idle : ja: view ; View
    state "View を返す" as answering_view
    answering_view : ja: view ; View
    state "終えたことを返す" as answering_closed

    note as session_channels
      channel ja: req_show : SHOW のリクエスト
      channel ja: req_choose : CHOOSE のリクエスト
      channel ja: res_view : View
    end note

    [*] --> answering_view : ja: req_new ; 真 ; view' は、作ったセッションの View である
    idle --> answering_view : ja: req_show?r ; 真 ; view' は、r を処理した後のセッションの View である
    idle --> answering_view : ja: req_choose?r ; 真 ; view' は、r を処理した後のセッションの View である
    idle --> answering_view : ja: req_back ; 真 ; view' は、req_back を処理した後のセッションの View である
    answering_view --> idle : ja: res_view!view ; 真 ; view' = view

    idle --> answering_closed : ja: req_close
    answering_closed --> [*] : ja: res_closed
  }
}
listening : ja: sessions ; dict (SessionID) (tuple (状態の ID) (セッションの View))
listening_sessions : ja: id ; SessionID ; セッションの View
state "セッションの ID を返す" as answering_sessions
answering_sessions : ja: sessions ; dict (SessionID) (tuple (状態の ID) (セッションの View))
state "エラーを返す" as answering_error
answering_error : ja: sessions ; dict (SessionID) (tuple (状態の ID) (セッションの View))
answering_error : ja: reason ; エラーの理由

note as channels
  channel ja: req_rejected : エラーを返すリクエストの行
  channel ja: res_sessions : SessionID のリスト
  channel ja: res_error : エラーの理由
end note

[*] --> listening : ja: sessions' は空の辞書である
listening --> answering_sessions : ja: req_list ; レスポンスを待つセッションがない ; sessions' = sessions
answering_sessions --> listening : ja: res_sessions!sessions のキーをセッションを作った順に並べたリスト ; 真 ; sessions' = sessions
listening --> answering_error : ja: req_rejected?l ; レスポンスを待つセッションがない ; sessions' = sessions であり、reason' は l に応えられない理由である
answering_error --> listening : ja: res_error!reason ; 真 ; sessions' = sessions

note bottom of listening_sessions
  constrain ja: req_new ; レスポンスを待つセッションがない
  constrain ja: req_show?r ; レスポンスを待つセッションがない
  constrain ja: req_choose?r ; レスポンスを待つセッションがない
  constrain ja: req_back ; レスポンスを待つセッションがない
  constrain ja: req_close ; レスポンスを待つセッションがない
end note
@enduml
```

図のイベントは、次の JSON の1行を読むことか書くことを表す。

- `req_rejected` を除く `req_` で始まるイベントは、残りの名前を大文字にした `method` をもち、[エラーを返すリクエスト](#エラーを返すリクエスト)でないリクエストを読むことを表す。
- `req_rejected` は、エラーを返すリクエストの行を読むことを表す。
- `res_` で始まるイベントは、同じ名前をコメントにもつ `Response` の形のレスポンスを書くことを表す。

図の `id` は、リクエストが対象にするセッションの ID であり、`req_new` では、ドライバーが作るセッションの ID である。
セッションの View の内容は、[状態遷移モデル](DRIVER_ja.md#アニメーションドライバーの状態遷移モデル)が定める。


## 型

リクエストは次の型 `Request` の値であり、レスポンスは次の型 `Response` の値である。

```typescript
type Request = {"version": 1; "method": "NEW"}
             | {"version": 1; "method": "LIST"}
             | {"version": 1; "method": "SHOW"; "session": SessionID | undefined; "event": VisibleEvent | undefined}
             | {"version": 1; "method": "CHOOSE"; "session": SessionID | undefined; "event": VisibleEvent | undefined; "choice": number} // choice は候補の番号。
             | {"version": 1; "method": "BACK"; "session": SessionID | undefined}
             | {"version": 1; "method": "CLOSE"; "session": SessionID | undefined};

type Response = View // res_view。リクエストを処理した後のセッションを表す。
              | {"version": 1; "sessions": SessionID[]} // res_sessions。セッションを作った順に並べる。
              | {"version": 1; "closed": SessionID} // res_closed。終えたセッション。
              | ErrorResponse; // res_error。

type SessionID = string; // ASCII の英数字からなる。

type View = {
  "version": 1;
  "session": SessionID;
  "events": VisibleEvent[]; // 事後状態まで選んだ可視イベントと、選んだ ✓ の列。
} & (InitialStateSelection | EventSelection | PostStateSelection | Ended);

type InitialStateSelection = {
  "phase": "SELECTING_INITIAL_STATE";
  "choices": State[];
};

type EventSelection = {
  "phase": "SELECTING_EVENT";
  "state": State; // 今の状態。
  "choices": EdgeEvent[];
};

type PostStateSelection = {
  "phase": "SELECTING_POST_STATE";
  "state": State; // 今の状態（選んだイベントの事前状態）。
  "chosen": EdgeEvent; // 選んだ辺とイベント。
  "choices": State[];
};

type Ended = {
  "phase": "ENDED";
  "state": State; // ✓ が起きた状態。
  "choices": [];
};

type EdgeEvent = {
  "edge": string; // 辺の名前の文字列。辺命名子が返す。
  "event": VisibleEvent | null; // 内部イベントでは null。
};
```

`VisibleEvent`・`State`・`ErrorResponse` は [DRIVER_JSON_ja.md](DRIVER_JSON_ja.md) で定める。
`phase` は、[状態遷移モデル](DRIVER_ja.md#アニメーションドライバーの状態遷移モデル)のセッションの状態の ID を大文字にしたものであり、`method` は、そのモデルのイベントの名前を大文字にしたものである。
`choices` は、セッションの候補を次の順に並べたものであり、候補の番号は `choices` の添字（0 始まり）である。

1. 初期状態の候補は、初期化子のリストの順に並べる。
2. 辺とイベントの候補は、辺列挙子のリストの辺の順に、同じ辺の候補をイベント列挙子のリストの順に並べる。
3. 事後状態の候補は、遷移子のリストの順に並べる。

`phase` が `SELECTING_EVENT` のセッションの候補は、辺とイベントの組であり、リクエストが `event` をもつか否かによって次のように決まる。

- `event` をもたない `SHOW`・`CHOOSE`・`BACK` では、候補は、辺と、イベント列挙子がその辺について返し、かつその辺のガードが真であるイベントの組である。
- `event` をもつ `SHOW`・`CHOOSE` では、候補は、`event` が表すイベントが今の状態での辺のイベントであり、かつガードが真である辺と、そのイベントの組である。イベント列挙子がそのイベントを返すか否かは問わない。

したがって、ユーザーは、入力子の与えない値のイベントも、`event` で選べる。

ドライバーがセッションを1つだけもつとき、`session` のないリクエストは、そのセッションへのリクエストである。


## エラーを返すリクエスト

ドライバーは、状態遷移モデルが起こせないリクエストのほか、次のいずれかに当たるリクエストに、`ErrorResponse` を返す。

1. `Request` の形でないリクエスト（知らないバージョン番号か知らないフィールドをもつリクエストを含む）。
2. `session` のセッションがないリクエストと、ドライバーのセッションが1つでないときの `session` のないリクエスト。
3. `phase` が `SELECTING_EVENT` でないセッションへの、`event` をもつリクエスト。
4. `choice` の番号の候補がないリクエスト。
