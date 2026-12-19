# ガード網羅判定ドライバーの JSON

ガード網羅判定ドライバーに与えるトレースと、その判定の形式を定める。
トレースと判定は1行に1つの JSON である。

```typescript
type Trace = {
  "version": 1; // この形式のバージョン番号。
  "events": VisibleEvent[]; // トレース（可視イベントの列）。空のトレースは空の配列。✓ はあるとすれば最後の要素。
};

type VisibleEvent = PlainEvent | ChannelEvent | Tick;
type PlainEvent = {"event": EventID}; // フィールドをもたないイベント。
type ChannelEvent = {"channel": ChannelID; "value": unknown}; // フィールドをもつイベント。value はモデル上の値を JSON に serialize したもの。
type Tick = {"end": true}; // ✓。

type Judgement = {
  "version": 1;
  "edges": EdgeJudgement[]; // 判定の評価の集合の辺ごとに1つ。edge の文字列の順に並べる。
} | {
  "version": 1;
  "unmatched": true; // トレースに合う辺の列がない。
} | {
  "version": 1;
  "unreadable": string; // トレースを読めない理由。
};

type EdgeJudgement = {
  "edge": string; // 辺の名前（命名子が返す文字列）。
  "evaluations": Evaluation[]; // 判定の評価の集合のこの辺の評価。順序は意味をもたない。
};

type Evaluation = {
  "leaves": boolean[]; // ガードの葉の真偽値のリスト。葉の番号の順に並べる。
  "guard": boolean; // ガードの真偽値。
};
```

イベント `c.v`・`c?x`・`c!n` は、どれも通信した値の JSON `v` を使って `{"channel": "c", "value": v}` と書く。
Promotion が生成したチャネル `c` のイベントの値は大局の値（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#合成)）なので、キー `k` と局所の値 `v` の組の大局の値のイベントは `{"channel": "c", "value": [k, v]}` と書く（[`BUILTIN_ja.md`](BUILTIN_ja.md#組み込み型の-json)）。
ドライバーは、知らないバージョン番号か知らないフィールドをもつトレースに、`unreadable` の判定を返す。
