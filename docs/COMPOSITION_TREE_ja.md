# 合成木

合成木とは、複数の図を並行合成・隠蔽・改名によって1つのモデルに合成する式を表す JSON である。
合成の意味は CSP の一般化並行合成・隠蔽・改名に従う。

```json
{
  "op": "HIDE",
  "events": ["a", "b"],
  "proc": {
    "op": "GENERALISED_PARALLEL",
    "sync": ["a"],
    "procs": [
      {"op": "REFER", "path": "path/to/A.puml"},
      {"op": "REFER", "path": "path/to/B.puml"}
    ]
  }
}
```


## 型

```typescript
type Proc = Refer | Hide | Rename | GeneralisedParallel;

type EventSetElem = EventID | ChannelID; // フィールドをもたないイベント e、またはチャネル c のすべてのイベント {|c|}

type Refer = {
  "op": "REFER";
  "path": string; // 図のファイルへのパス。相対パスの場合は合成木のファイルのディレクトリから計算される。
};

type Hide = {
  "op": "HIDE";
  "events": EventSetElem[]; // 隠蔽するイベントの集合。
  "proc": Proc;
};

type Rename = {
  "op": "RENAME";
  "map": {"from": EventID | ChannelID; "to": EventID | ChannelID}[]; // 古い名前と新しい名前の組。
  "proc": Proc;
};

type GeneralisedParallel = {
  "op": "GENERALISED_PARALLEL";
  "sync": EventSetElem[]; // 同期するイベントの集合。
  "procs": Proc[]; // 1つ以上。
};
```

`REFER` は図を参照する。
CSDF ツールは、パスが空の `REFER` をエラーにする。
合成木を標準入力から読む場合、相対パスはカレントディレクトリから計算される。

`HIDE` は `P \ A` である（`A` は `events` の要素の和集合）。
イベントパターンの名前が `A` に含まれる辺は `tau` の辺になる。

`RENAME` は `P[[a <- b, …]]` である（`a` と `b` は `map` の各組の `from` と `to`）。
`RENAME` は、`from` が子のプロセスのイベントの名前であればそのイベントを、チャネルの名前であればそのチャネルのすべてのイベントを改名する。
1つの図を別の名前で2度使うには、一方に `RENAME` を施す（例：2台の自動販売機を1つの図から作る）。

`GENERALISED_PARALLEL` は `P [| A |] Q` である（`A` は `sync` の要素の和集合）。
プロセスが1つなら、合成の結果はそのプロセス自身である。
プロセスが3つ以上なら、同じ同期集合で左から順に畳み込む。

`events` と `sync` の名前は、子のプロセスのフィールドをもたないイベントの名前とチャネルの名前に照合する（Promotion の局所の図のイベントパターンは、大局の図ではチャネルのイベントパターンである）。
名前がイベントとチャネルのどちらを指すかは、名前で決まる（並行合成は、1つの名前がイベントとチャネルの両方を指すことをエラーにする）。
`from` の名前は、これらの名前に加えて、子のプロセスの隠したイベントの名前に照合する。
どの子のプロセスにも現れない名前は、`HIDE`・`RENAME`・`GENERALISED_PARALLEL` が施す関数 `hide`・`rename_events`・`parallels` がエラーにする（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#合成)）。
したがって、合成木は、同じ名前を与えたコマンドのパイプライン（csdfirhide の `-events`、csdfirrename の `-map`、csdfirparallel の `-sync`）と同じ入力を受け付け、同じ値になる。

合成木の式は、CSDF ツールのモデルの内部表現の上で評価され、新たな内部表現を作る。
`HIDE`・`RENAME`・`GENERALISED_PARALLEL` の評価では、[演算のコマンド](IR_COMMANDS_ja.md#演算のコマンド)と同じく、リテラルと送る式にチャネルの型を付けた内部表現に、それぞれの関数を適用する。
glue はこれを emit する（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#合成) を参照）。
