# 合成木

合成木とは、複数の図を並行合成と隠蔽によって1つのモデルに合成する式を表す JSON である。
合成の意味は CSP のインターフェース並行合成と隠蔽に従う。

```json
{
  "op": "HIDE",
  "events": [{"type": "CHANNEL", "name": "a"}, {"type": "EVENT", "name": "b"}],
  "proc": {
    "op": "INTERFACE_PARALLEL",
    "sync": [{"type": "CHANNEL", "name": "a"}],
    "procs": [
      {"op": "REFER", "path": "path/to/A.puml"},
      {"op": "REFER", "path": "path/to/B.puml"}
    ]
  }
}
```


## 型

```typescript
type Proc = Refer | Hide | InterfaceParallel;

type EventSetElem = {"type": "EVENT"; "name": EventID} // 値を運ばないイベント e
                  | {"type": "CHANNEL"; "name": ChannelID}; // チャネル c のすべてのイベント {|c|}

type Refer = {
  "op": "REFER";
  "path": string; // 図のファイルへのパス。相対パスの場合は合成木のファイルのディレクトリから計算される。
};

type Hide = {
  "op": "HIDE";
  "events": EventSetElem[]; // 隠蔽するイベントの集合。
  "proc": Proc;
};

type InterfaceParallel = {
  "op": "INTERFACE_PARALLEL";
  "sync": EventSetElem[]; // 同期するイベントの集合。
  "procs": Proc[]; // 1つ以上。
  "defs": string | undefined; // 同期し両側が受信するチャネルの入力子を定義する DEFS へのパス。相対パスの場合は合成木のファイルのディレクトリから計算される。
};
```

`REFER` は図を参照する。
パスは空であってはならない。
合成木を標準入力から読む場合、相対パスはカレントディレクトリから計算される。

`HIDE` は `P \ A` である（`A` は `events` の要素の和集合）。
`A` に含まれるイベントの辺は `tau` の辺になる。

`INTERFACE_PARALLEL` は `P [| A |] Q` である（`A` は `sync` の要素の和集合）。
プロセスが1つなら、合成の結果はそのプロセス自身である。
プロセスが3つ以上なら、同じ同期集合で左から順に畳み込む。
`defs` は、`sync` のチャネルのうち2つ以上の子が受信するものの入力子を定義する（[`MODEL_ja.md`](MODEL_ja.md) の DEFS）。

`events` と `sync` の名前は、子のプロセスのイベントとチャネルに照合する（Promotion の局所の図のイベントは大局の図ではチャネルである）。
どの子のプロセスにも現れない名前と、種類の食い違う名前（`EVENT` と書いた名前がチャネルであるなど）はエラーにする。

合成木のそれぞれの式は、モデルのコンビネーター（[`MODEL_ja.md`](MODEL_ja.md) のコンビネーター）に対応する。

| 式                   | コンビネーター                |
|:--------------------:|:-----------------------------:|
| `HIDE`               | `hide_trans`                  |
| `INTERFACE_PARALLEL` | `join_init`、`join_trans`     |
