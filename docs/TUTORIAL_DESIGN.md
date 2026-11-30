# csdfreplweb チュートリアル：計画と設計

状態：§5 の 1〜10 は実装済み、11（本文）は未着手。§8 に、実装で決めたことを書く。

## 0. 目的と読者

- 読者：仕様の定義の理解が曖昧で、形式仕様に不慣れなエンジニア。
- 手本：A Tour of Go。左に説明、右に動く状態遷移図があり、「次へ」「前へ」で進む。
- 意味論：CSP の安定失敗モデル。トレース集合と失敗集合で仕様を定める。

## 1. 全体の形

作るものは三つの層に分かれる。

1. **csdfreplweb の UI 部品化**（徹底的なリファクタリング）
   - app.js を、1 ページに何個でも置ける部品にする。
   - 部品は外部 API を持つ。
2. **csdfreplweb への振る舞いの追加**
   - 外から、コントロールを隠す・遷移を選ぶ・強調する・スクロールする・表示形式を切り替える。
   - 図 pane に表示形式を三つ持たせる：図（PlantUML SVG）、ソース（.puml）、遷移表。
   - どれもチュートリアル専用ではなく、csdfreplweb 単体でも使える一般の機能にする。
3. **チュートリアル殻**（新規）
   - シナリオ JSON と Markdown を読み、説明 pane と部品を並べた 1 枚の HTML を出力する。
   - エンジン（wasm）はページに 1 つだけ載せ、図ごとに別セッションを開く。エンジンはもとから複数セッションを扱える。

```
scenario.json ──┐
steps/*.md ─────┼─> csdftutorial ──> tutorial.html（ブラウザだけで動く）
diagrams/*.puml ┘   ├ Markdown → HTML（goldmark、生成時）
                    ├ 図ごとに SVG・highlights・遷移表を作る（csdfreplweb と同じ Go コード）
                    └ 部品の JS とエンジンを 1 つずつ同梱する
```

## 2. csdfreplweb の作り直し

### 2.1 構造変更：部品化（振る舞いは変えない）

現状：

- app.js は 2,164 行の即時関数である。
- `document.getElementById` で固定の DOM ID を引き、状態はモジュール全体で 1 つしかない。
- `window.csdfrepl = { app, render }` だけを外に出している。

目標：

- `createRepl({ root, config, transport })` で、何個でも部品を作れる。
  - DOM はすべて `root` の中で引く。ID ではなく `data-part` 属性で引く。
  - 状態はインスタンスごとの閉包に持つ。
  - 言語はページ全体で共有してよい。
- transport は外から渡す。wasm の読み込みはページに 1 回だけ行い、各部品は同じ transport の上で自分のセッションを持つ。
- ファイルを責務ごとに分ける。

| ファイル | 責務 |
|---|---|
| `i18n.js` | 言語の選択、`t` |
| `transport.js` | wasm と Python の読み込み |
| `session.js` | 状態と操作（choose、enterValues、jump、back など）。DOM に依存しない |
| `controls.js` | 操作 pane |
| `history.js` | 履歴 pane |
| `drawing.js` | SVG の印付け、駒、ズームとスクロール |
| `editors.js` | 値の入力エディタ |
| `repl.js` | 上の部品を組み合わせる `createRepl` |
| `main.js` | 単体の csdfreplweb ページの起動 |

ファイルの形：

- 各ファイルは共有の名前空間に登録する通常のスクリプトにする。Node で読み込んだときは `module.exports` でも公開する。
- これでバンドラなしにページへ順に埋め込める。
- 同じファイルを Node（node:test と jsdom）からも読める。

進め方：

- 1 コミットにつき 1 つのリファクタリングにする。
- 各段階で、既存の Go テストと、新しく足す JS テスト（§6）が通ることを確かめる。
- 外から見える振る舞い（単体ページの見た目と操作）は変えない。
- 安全網として、最初に現状の振る舞いを固定する特性テスト（jsdom）を書いてから切り分ける。

### 2.2 振る舞いの追加

| 機能 | 内容 |
|---|---|
| 準備完了 | `repl.ready`（Promise） |
| 変化の通知 | `repl.on("changed", cb)`。中身は view・trace・history |
| 操作 | `choose({event, src, dst})`、`enterValues(values)`、`back()`、`toStart()`、`reset()`、`replay(path)`（`.path.json` と同じ形） |
| UI の表示制御 | 履歴・保存・言語・ズーム・タブ・操作 pane を、個別に隠す・無効にする。`repl.setUI({hide: [...], disable: [...]})` |
| 外部からの強調 | `repl.emphasize({states, edges, lines})` と `repl.clearEmphasis()`。実行時の印（current、choosable など）とは別のクラス `csdf-emphasis` を使う |
| フォーカス | `repl.focus({states, edges, lines})`。図では中央に寄せ、ソースでは行へ、遷移表ではセルへスクロールする |
| 表示形式 | `repl.setView("diagram" | "source" | "table")`。図 pane のタブとして利用者も切り替えられる |

**ソース表示**

- .puml を行番号付きで表示する。
- 現在の状態の行と選べる辺の行を、SVG と同じ意味の印で塗る。
- 状態の行番号は `core.Diagram` が持つので、config に `lines` を足す。
- promotion の局所図は、`!include` したファイルのソースも表示する。

**遷移表表示**

- 生成時に Go の `csdf/transtable` で作り、config に入れる。
- 現在の状態の行と、受理（行き先）と拒否（`×`）のセルを示す。
- 遷移表は到達可能な tau 循環を持つ図を拒否する（livelock の例など）。その図では表タブを出さず、理由を一行添える。
- 条件の綴りは `-expr-mode natural` を既定にする。

## 3. チュートリアル殻

### 3.1 シナリオ JSON

```json
{
  "title": { "ja": "CSDF で仕様を読む", "en": "Reading specs in CSDF" },
  "source_lang": "ja",
  "diagrams": { "vm0": "diagrams/vending_no_vars.puml" },
  "chapters": [
    {
      "title": "状態機械",
      "steps": [
        {
          "text": { "ja": "steps/ja/01-01-what-is-a-state.md" },
          "diagram": "vm0",
          "view": "diagram",
          "ui": { "hide": ["history", "save"] },
          "actions": [
            { "op": "choose", "event": "insert", "src": "idle" }
          ],
          "emphasis": { "states": ["idle"], "edges": [{ "src": "idle", "event": "insert" }] },
          "focus": { "states": ["idle"] }
        }
      ]
    }
  ]
}
```

言語：

- `text` と `title` は言語ごとに書ける。
- 表示言語の文章がなければ en を使う。en もなければ `source_lang`（原文の言語）を使う。
- 原文は日本語で書き、英語版は日本語版から翻訳して作る。最初は en を空にしておく。
- 殻自身の UI 文言（前へ・次へ・目次）は、csdfreplweb と同じ messages の仕組みで en/ja を持つ。

### 3.2 step の意味：宣言的

step は「その step に入ったときの部品の状態」を宣言する。

- 「次へ」「前へ」：同じ `diagram` が続く範囲の先頭 step から当該 step までの `actions` を、リセットしたセッションへ順に流す。
- 「前へ」に逆操作は要らない。
- 学習者が途中で自由に触っても、step を移れば必ず同じ状態に揃う。
- `emphasis`、`focus`、`ui`、`view` は step ごとに上書きされ、前の step から引き継がない。

命令的な形（next/prev それぞれに command を書く）は採らない。prev 側に逆操作が要り、学習者が触った後に状態がずれるからである。

### 3.3 生成時の検査

csdfreplweb の `-prose` と同じく、誤りは場所を挙げて拒否する。

- `.md` と図が存在するか
- `diagram` 名が定義されているか
- emphasis・focus の状態 ID と辺が存在し、一意か
- actions を流しきれるか：Go 側の `animation` セッションで実際に replay して確かめる

### 3.4 Markdown

- 生成時に goldmark で HTML にする。go.mod への依存追加を許容する。
- 生 HTML は通さない（goldmark の既定）。
- Markdown は人が校正する正本として、別ファイルに置く。
- 本文から部品を操作するリンク（例：`[この状態](#csdf:state=idle)` を押すと強調する）は Phase 2 に回す。

### 3.5 レイアウト

- 左に説明 pane、右に部品を置く。
- 下部に「前へ／次へ」、進捗、章の目次を置く。
- 現在位置は URL の `#chapter-step` に保存する。

## 4. シナリオ（章立て）

意味論の導入順を、章の順に合わせる。

| 章 | 主題 | 図の候補 | 導入する概念 |
|---|---|---|---|
| 1 | 状態変数なしの状態機械 | 新規：変数なしの小さな自販機 | 状態、イベント、遷移、**トレース**（イベント列の集合）、デッドロック |
| 2 | 状態変数で状態を畳む | 1 章の図を、コイン枚数などで畳んだ版 | 状態変数、guard と post、「1 つの箱が多数の状態を表す」。遷移表で、畳む前と後の対応を見る |
| 3 | promotion | `examples/promote/OPENCLOSE.puml` から `MEMBERS.puml` へ | 1 entry に注目した局所図、写像、駒の読み方、ブロック表示 |
| 4 | tau による非決定性 | 新規：外部選択版と内部選択版の対比 | tau、安定状態、**拒否集合**と**失敗集合**。トレースが同じでも失敗集合が違う例 |
| 5 | livelock-free の証明 | `examples/livelock.puml` を発展させた図 | 発散（livelock）、`csdflivelockfree`、証明責務。安定失敗モデルで十分な理由 |
| 6 | グラフベース E2E テスト | 1・2 章の自販機 | トレース集合の補集合（起きてはならない：安全性）、失敗集合の補集合（拒んではならない：活性）。遷移表の `×` と `csdftracechk` |

章順の理由：

- 4 章で失敗集合を導入しておかないと、6 章の「失敗集合の補集合」を読めない。
- 5 章を 6 章の前に置く。安定失敗モデルは発散を見ない。仕様が livelock-free なら、失敗発散モデルと安定失敗モデルの判定は一致する。e2ebok のアルゴリズムも、仕様と実装が livelock-free であることを前提にしている。

6 章の補集合の言い換え：

- トレース側：`p ∈ traces` かつ `p⌢⟨e⟩ ∉ traces` となる `p⌢⟨e⟩` が「起きてはならない」テストケースになる。
- 失敗側：`(p, X) ∉ failures` とは、「p の後のどの安定状態も、X のどれかを受け付ける」ことである。だから X を拒む実装は誤り、という「受け付けなければならない」テストケースになる。

5・6 章で使うツールの扱い：

- 5・6 章の主役は CLI（`csdflivelockfree`、`csdftracechk`）で、ブラウザ内では実行できない。
- step では出力例を Markdown に載せ、部品は該当箇所の強調と遷移表に使う。

## 5. 実装の順序（コミット単位の目安）

1. JS テスト基盤：`package.json`、node:test と jsdom、CI ジョブ。今の単体ページを固定する特性テストも書く。
2. 構造変更：app.js を §2.1 のファイルへ順に切り分ける（1 リファクタリング 1 コミット）。
3. 構造変更：`createRepl` によるインスタンス化。DOM を root の中で引き、状態を閉包へ移す。
4. 振る舞い：`ready`、`on("changed")`。
5. 振る舞い：操作系（choose、values、back、reset、replay）。
6. 振る舞い：UI の表示制御。
7. 振る舞い：外部からの強調とフォーカス。
8. 振る舞い：ソース表示（config に lines を足す）。
9. 振る舞い：遷移表表示（config に遷移表を足す）。
10. 新規：チュートリアル殻（シナリオの読み込みと検査、goldmark、HTML 出力）。
11. コンテンツ：1 章から順に、図と Markdown を足す。

## 6. テスト

- Go 側：config、シナリオの検査、ページ出力を、既存の `page_test.go` の流儀で検査する。
- JS 側：
  - node:test と jsdom で、`session.js`（DOM なし）と、DOM を伴う部品をテストする。
  - transport は偽物を渡す。偽物は proto の応答を返す。
  - エンジンは別途 Go 側の `proto` のテストで担保されている。
- CI：`.github/workflows/test.yaml` に Node のジョブを足す。
- 実ブラウザでの確認（Playwright MCP や WebDriver BiDi）は最終確認だけに使う。サンドボックスの緩和が要るので、必要になった時点で依頼する。それまでは `node:test` と `node:assert`（と jsdom）で済ませる。

## 7. 決定事項と未決の論点

決定事項：

- text form は .puml ソースと遷移表の両方を持たせる。
- 埋め込みはやめる。app.js を部品化し、エンジンは 1 つを共有する。
- Markdown は生成時に Go で変換する（goldmark を依存に追加）。
- JS は node:test と jsdom でテストする。

- step は宣言形にする（§3.2）。
- 言語は step ごとに指定でき、表示言語 → en → 原文言語の順に探す。日本語版を先に作り、英語版はそこから翻訳する。
- 殻は新コマンド `tools/csdftutorial` にし、他のツールと同じ流儀で作る（options、help、csdfhelp への登録）。
- 完成したチュートリアルは GitHub Pages で公開する（`build.sh` に生成を足す）。

未決の論点：

- 1 章と 4 章の新規の図の具体的な中身。コンテンツに着手するときに決める。

## 8. 実装で決めたこと

§2〜§3 の案から変えた点と、案になかった点を記録する。

- **JS のファイルの分け方**：§2.1 の表に加えて、`targets.js`（状態と辺の指定の解決）と `views.js`（ソースと遷移表）を足した。各部品は `ctx` を通して互いを呼ぶ。
- **ID の扱い**：アニメータの部品は ID を持たず、`data-part` で引く（`assets/animator.html.tmpl`）。1 ページに複数のアニメータを置けるようにするためである。
- **外部 API**：`createRepl` が返すオブジェクトは次のものを持つ。
  - 待ち合わせと通知：`ready`、`on("changed")`、`view()`
  - 操作：`enter`、`choose`、`back`、`toStart`、`reset`
  - 表示の制御：`setUI`、`emphasize`、`focus`、`setView`
  - postMessage は使わない（埋め込みをやめたため）。
- **`choose` の指定**：イベントは、書かれたとおり（`insert?coin`）でもチャネル名（`insert`）でもよい。同じイベントの遷移が複数あるときは `dst` で区別する。`src` を与えたときは、アニメータがその状態にいなければ拒否する。
- **辺の指定**：`emphasize` と `focus` では、辺を `{src, event, dst}` で指定する。局所辺は、これに `map` を加えて指定する。解決には config の `index`（`replweb.IndexOf`）を使う。
- **遷移表**：`csdftranstable -conditions enabling` と同じ表を、自然言語表記で config に入れる（`replweb.TableOf`）。到達可能な tau 循環がある図では表を作らず、その理由を表示する。
- **ソース**：`replweb.SourceOf` で、状態の宣言行と変数行を求める。promotion の局所図では、ファイルごとに family と局所辺の行も求める。
- **step の「行」**：同じ章の中で、同じ図が続く範囲を一つの行とする。章をまたいだら、同じ図でも新しい行として扱う。
- **検査の分担**：シナリオの構造（未知のフィールド・図・view・op・言語、読めない本文、原文言語の欠け）は、生成時に Go で検査する。actions・emphasis・focus・ui の中身はアニメータが検査し、失敗した step の本文にその理由を出す。リポジトリのチュートリアルについては、`npm test` が全 step を表示して検査する。こうして、解決規則を JS と Go に二重に書かずに済ませた。
- **言語**：本文は、表示言語、en、`source_lang` の順に探す。
- **既存の不具合**：`logic.Rename` がリテラルを扱えずに panic していた。遷移表を作る過程でこれに当たったので、修正した。
