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
    selecting_event : ja: path ; 道筋
    state "事後状態の選択" as selecting_post_state
    selecting_post_state : ja: path ; 道筋
    state "✓ の後" as ended
    ended : ja: path ; 道筋

    state "初期状態の候補を返す" as answering_initial_state
    state "イベントの候補を返す" as answering_event
    answering_event : ja: path ; 道筋
    answering_event : ja: cs ; 候補のリスト
    state "事後状態の候補を返す" as answering_post_state
    answering_post_state : ja: path ; 道筋
    state "✓ の後であることを返す" as answering_ended
    answering_ended : ja: path ; 道筋
    state "終えたことを返す" as answering_closed

    note as session_channels
      channel ja: req_show : SHOW のリクエスト
      channel ja: req_choose : CHOOSE のリクエスト
      channel ja: res_initial_state_selection : 道筋と候補のリストの組
      channel ja: res_event_selection : 道筋と候補のリストの組
      channel ja: res_post_state_selection : 道筋と候補のリストの組
      channel ja: res_ended : 道筋と候補のリストの組
    end note

    [*] --> answering_initial_state : ja: req_new
    answering_initial_state --> selecting_initial_state : ja: res_initial_state_selection!([], choices([], undefined))
    answering_event --> selecting_event : ja: res_event_selection!(path, cs) ; 真 ; path' = path
    answering_post_state --> selecting_post_state : ja: res_post_state_selection!(path, choices(path, undefined)) ; 真 ; path' = path
    answering_ended --> ended : ja: res_ended!(path, []) ; 真 ; path' = path

    selecting_initial_state --> answering_event : ja: req_choose?r ; r.event は undefined であり、r.choice は choices([], undefined) の添字である ; path' = [choices([], undefined)[r.choice]] であり、cs' = choices(path', undefined) である
    selecting_event --> answering_post_state : ja: req_choose?r ; r.choice は choices(path, r.event) の添字であり、choices(path, r.event)[r.choice] のイベントは ✓ でない ; path' は path の末尾に choices(path, r.event)[r.choice] を加えた列である
    selecting_event --> answering_ended : ja: req_choose?r ; r.choice は choices(path, r.event) の添字であり、choices(path, r.event)[r.choice] のイベントは ✓ である ; path' は path の末尾に choices(path, r.event)[r.choice] を加えた列である
    selecting_post_state --> answering_event : ja: req_choose?r ; r.event は undefined であり、r.choice は choices(path, undefined) の添字である ; path' は path の末尾に choices(path, undefined)[r.choice] を加えた列であり、cs' = choices(path', undefined) である

    selecting_event --> answering_initial_state : ja: req_back ; path の長さは1である
    selecting_event --> answering_post_state : ja: req_back ; path の長さは2以上である ; path' は path から最後の要素を除いた列である
    selecting_post_state --> answering_event : ja: req_back ; 真 ; path' は path から最後の要素を除いた列であり、cs' = choices(path', undefined) である
    ended --> answering_event : ja: req_back ; 真 ; path' は path から最後の要素を除いた列であり、cs' = choices(path', undefined) である

    selecting_initial_state --> answering_initial_state : ja: req_show?r ; r.event は undefined である
    selecting_event --> answering_event : ja: req_show?r ; 真 ; path' = path であり、cs' = choices(path, r.event) である
    selecting_post_state --> answering_post_state : ja: req_show?r ; r.event は undefined である ; path' = path
    ended --> answering_ended : ja: req_show?r ; r.event は undefined である ; path' = path

    selecting_initial_state --> answering_closed : ja: req_close
    selecting_event --> answering_closed : ja: req_close
    selecting_post_state --> answering_closed : ja: req_close
    ended --> answering_closed : ja: req_close
    answering_closed --> [*] : ja: res_closed
  }
}
listening : ja: sessions ; dict (SessionID) (tuple (状態の ID) (道筋と候補のリスト))
listening_sessions : ja: id ; SessionID ; 道筋と候補のリスト
state "セッションの ID を返す" as answering_sessions
answering_sessions : ja: sessions ; dict (SessionID) (tuple (状態の ID) (道筋と候補のリスト))
state "エラーを返す" as answering_error
answering_error : ja: sessions ; dict (SessionID) (tuple (状態の ID) (道筋と候補のリスト))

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
- `res_` で始まるイベントはレスポンスを書くことを表す。そのレスポンスの型は、[型](#型)の節でイベントの名前をコメントに書いた型である。

図の `id` は、リクエストが対象にするセッションの ID であり、`req_new` では、ドライバーが作るセッションの ID である。
道筋は、[状態遷移モデル](DRIVER_ja.md#アニメーションドライバーの状態遷移モデル)が定める。
レスポンスを待つセッションとは、`answering_` で始まる状態のセッションである。
`choices(path, event)` は道筋 `path` の後の候補のリストである。候補の番号は、このリストの添字（0 始まり）である。

1. `path` が空のとき、初期化子が返すリストである。
2. `path` の最後が状態であり、`event` が `undefined` のとき、最後の状態から出る辺と、その辺についてイベント列挙子が返すイベントの組のうち、ガードが真であるもののリストである。組は辺列挙子のリストの辺の順に並べ、辺が同じ組どうしはイベント列挙子のリストの順に並べる。
3. `path` の最後が状態であり、`event` が `undefined` でないとき、最後の状態から出る辺と、`event` が表すイベントの組のうち、そのイベントがその状態での辺のイベントであり、かつガードが真であるもののリストである。組は辺列挙子のリストの辺の順に並べる。イベント列挙子がそのイベントを返すか否かは問わない。
4. `path` の最後が辺とイベントの組であるとき、その辺とイベントについて遷移子が返すリストである。

したがって、ユーザーは、入力子が与えない値のイベントも `event` で選べる。


## 型

リクエストは次の型 `Request` の値であり、レスポンスは次の型 `Response` の値である。

```typescript
type Request = {"version": 1; "method": "NEW"}
             | {"version": 1; "method": "LIST"}
             | {"version": 1; "method": "SHOW"; "session": SessionID | undefined; "event": VisibleEvent | undefined}
             | {"version": 1; "method": "CHOOSE"; "session": SessionID | undefined; "event": VisibleEvent | undefined; "choice": number} // choice は候補の番号。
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
`View` のフィールドは、道筋 `path` と候補のリスト `cs` の組（図のイベントの値）から次のように決まる。

- `session` は、リクエストが対象にしたセッションの ID である。
- `events` は、`path` にある辺とイベントの組のうち、直後に状態がある組と ✓ の組からイベントを取り出し、内部イベントを除いて `path` の順に並べたものである。
- `state` は、`path` の最後の状態である。
- `chosen` は、`path` の最後にある、辺とイベントの組である。
- `choices` は、`cs` を順に並べたものである。

ドライバーがセッションを1つだけもつとき、`session` のないリクエストは、そのセッションへのリクエストである。


## エラーを返すリクエスト

ドライバーは、次のどちらかに当たるリクエストに `ErrorResponse` を返す。

1. `Request` の形でないリクエスト（知らないバージョン番号か知らないフィールドをもつリクエストを含む）。
2. [図](#リクエストとレスポンスの対応)のどの遷移でも読めないリクエスト（例：`session` のセッションがないリクエスト、セッションが1つでないときの `session` のないリクエスト、`choice` の番号の候補がないリクエスト）。
