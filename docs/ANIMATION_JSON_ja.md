# アニメーションドライバーの JSON

[アニメーションドライバー](DRIVER_ja.md#アニメーションドライバー)へのリクエストと、そのレスポンスの形式を定める。
クライアントは、接続にリクエストを1行に1つの JSON で書く。
ドライバーは、各リクエストへのレスポンスを、リクエストの順に、同じ接続に1行に1つの JSON で書く。

```typescript
type Request = {"version": 1; "method": "NEW"}
             | {"version": 1; "method": "LIST"}
             | {"version": 1; "method": "SHOW"; "session": SessionID | undefined; "event": VisibleEvent | undefined}
             | {"version": 1; "method": "CHOOSE"; "session": SessionID | undefined; "event": VisibleEvent | undefined; "choice": number} // choice は候補の番号。
             | {"version": 1; "method": "BACK"; "session": SessionID | undefined}
             | {"version": 1; "method": "CLOSE"; "session": SessionID | undefined};

type Response = View // NEW・SHOW・CHOOSE・BACK へのレスポンス。リクエストを処理した後のセッションを表す。
              | {"version": 1; "sessions": SessionID[]} // LIST へのレスポンス。セッションを作った順に並べる。
              | {"version": 1; "closed": SessionID} // CLOSE へのレスポンス。終えたセッション。
              | ErrorResponse;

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

ドライバーは、状態遷移モデルが起こせないリクエストのほか、次のいずれかに当たるリクエストに、`ErrorResponse` を返す。

1. `Request` の形でないリクエスト（知らないバージョン番号か知らないフィールドをもつリクエストを含む）。
2. `session` のセッションがないリクエストと、ドライバーのセッションが1つでないときの `session` のないリクエスト。
3. `phase` が `SELECTING_EVENT` でないセッションへの、`event` をもつリクエスト。
4. `choice` の番号の候補がないリクエスト。
