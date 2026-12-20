# アニメーションドライバーの JSON

[アニメーションドライバー](DRIVER_ja.md#アニメーションドライバー)への要求と、その応答の形式を定める。
クライアントは、接続に要求を1行に1つの JSON で書く。
ドライバーは、各要求への応答を、要求の順に、同じ接続に1行に1つの JSON で書く。

```typescript
type Request = {"version": 1; "op": "new"}
             | {"version": 1; "op": "list"}
             | {"version": 1; "op": "show"; "session"?: SessionID; "event"?: VisibleEvent}
             | {"version": 1; "op": "choose"; "session"?: SessionID; "event"?: VisibleEvent; "choice": number} // choice は候補の番号。
             | {"version": 1; "op": "back"; "session"?: SessionID}
             | {"version": 1; "op": "close"; "session"?: SessionID};

type Reply = View // new・show・choose・back への応答。要求を処理した後のセッションを表す。
           | {"version": 1; "sessions": SessionID[]} // list への応答。セッションを作った順に並べる。
           | {"version": 1; "closed": SessionID} // close への応答。終えたセッション。
           | {"version": 1; "error": string}; // 要求を処理しなかった理由。

type SessionID = string; // ASCII の英数字からなる。

type View = {
  "version": 1;
  "session": SessionID;
  "events": VisibleEvent[]; // 事後状態まで選んだ可視イベントと、選んだ ✓ の列。
} & (InitialStateSelection | EventSelection | PostStateSelection | Ended);

type InitialStateSelection = {
  "phase": "selecting_initial_state";
  "choices": State[];
};

type EventSelection = {
  "phase": "selecting_event";
  "state": State; // 今の状態。
  "choices": EdgeEvent[];
};

type PostStateSelection = {
  "phase": "selecting_post_state";
  "state": State; // 今の状態（選んだイベントの事前状態）。
  "chosen": EdgeEvent; // 選んだ辺とイベント。
  "choices": State[];
};

type Ended = {
  "phase": "ended";
  "state": State; // ✓ が起きた状態。
  "choices": [];
};

type EdgeEvent = {
  "edge": string; // 辺の名前（命名子が返す文字列）。
  "event": VisibleEvent | null; // 内部イベントでは null。
};

type State = {
  "state_id": StateID;
  "vars": {[name: string]: unknown}; // 状態変数の名前ごとの、値を serialize した JSON。
};
```

`VisibleEvent` は [GUARD_JUDGE_JSON_ja.md](GUARD_JUDGE_JSON_ja.md) で定める。
`phase` は、[状態遷移モデル](DRIVER_ja.md#アニメーションドライバーの状態遷移モデル)のセッションの状態の ID である。
`choices` は、セッションの候補を次の順に並べたものであり、候補の番号は `choices` の添字（0 始まり）である。

1. 初期状態の候補は、初期化子のリストの順に並べる。
2. 辺とイベントの候補は、辺列挙子のリストの辺の順に、同じ辺の候補をイベント列挙子のリストの順に並べる。
3. 事後状態の候補は、遷移子のリストの順に並べる。

`event` のない要求について、イベントの候補は、イベント列挙子が返すイベントの組だけである。
`event` をもつ要求について、イベントの候補は、`event` のイベントの組だけである。
利用者は、入力子の与えない値のイベントを、`event` で選ぶ。

ドライバーがセッションを1つだけもつとき、`session` のない要求は、そのセッションへの要求である。

ドライバーは、状態遷移モデルが起こせない要求のほか、次のいずれかに当たる要求に、`error` を応答する。

1. `Request` の形でない要求（知らないバージョン番号か知らないフィールドをもつ要求を含む）。
2. `session` のセッションがない要求と、ドライバーのセッションが1つでないときの `session` のない要求。
3. `phase` が `selecting_event` でないセッションへの、`event` をもつ要求。
4. `choice` の番号の候補がない要求。
