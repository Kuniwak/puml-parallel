# 言語グルー

言語グルーとは、CSDF の各ツール群に特定の言語処理系の機能を付与する実行可能ファイルである。
CSDF のツールが言語固有の処理をしたいとき、ツール側で処理せずグルーを呼び出して処理させる。
これによって、新たな言語の対応をグルーに逃し CSDF のツールを単純に保てる。


## 名前

言語グルーは `csdfglue-<lang>[-<variant>]` という名前をもつ（variant は後述）実行可能ファイル。

CSDF ツールは variant なしで言語名から言語グルーを PATH 上で探す。
CSDF ツールのコマンドライン引数 `-evaluator "<lang>=<CMD> [<ARG>...]"` で言語名を指定して起動する言語グルーのコマンドを上書きできる。
それにより、ユーザーは公式に未サポートの言語のグルーを足したり、言語グルーの variant を指定したり、コマンドライン引数を足したりできる。


## 通信

言語グルーとツールは標準入出力で JSON Lines により通信する。
ツールは1行に1つのリクエストを送信し、言語グルーは1リクエストにつき1行に1つのレスポンスを返す。
ツールは、まだ1つもリクエストを送っていないときか、前のリクエストのレスポンスを受信したあとにだけ、リクエストを送信する。

言語グルーのプロセスの起動タイミングおよび生存期間は実装依存とする。


## Variant

`csdfglue-*-noprover` は定理証明支援系の起動をしない代わりに、高速に emit および render をサポートする言語グルーである。
定理証明支援系はユーザー定義演算子を宣言できることが多いため、parse や lint のための構文解析にユーザーによる追加の手続きが必要になることが多い（例：Lean の lake build による .olean 生成）。
追加の手続きにより正確な parse および lint ができるようになるが、その過程で任意コードの実行が可能で不安全になりえ、かつ遅いという欠点がある。

任意の定理証明支援系 `X` について、`csdfglue-X` と `csdfglue-X-noprover` がそれぞれあるなら、それぞれの emit および render の結果は byte-to-byte で一致する必要がある。


## 辞書のキーの型

言語グルーは、組み込み型 `dict 'k 'v` の `'k` と、Promotion の辞書のキー（promote の `id_type`）に許す型を定め、言語グルーの文書に書く。
この型を、言語グルーのキーの型という。
言語グルーは、キーの型を、その言語のハッシュ表か順序付きの写像（例：二分探索木）がキーとして保持できる型から選ぶ。
これは、辞書の値をキーで引く操作が、辞書の大きさに比例する時間をとらないようにするためである。
キーの型でない型を辞書のキーにもつ内部表現を emit したとき、emit はエラーを返さず、生成したモデルのビルドが失敗する（[emit](#emit) のモデルの条件12）。
emit がキーの型を検査しないのは、言語の型の名前が言語の型のどれを指すかを、言語処理系でなければ決められないからである。


## 識別子の綴り

言語グルーは、IST の識別子（[`INNER_SYNTAX_TREE_ja.md`](INNER_SYNTAX_TREE_ja.md) の `Ident`）を表現に書く文字列を、識別子の種類と `name` から決める関数として定め、言語グルーの文書に書く。
この文字列を、識別子の綴りという（例：Isabelle の glue の綴りは、名前が `n` のチャネルパラメータと事前の状態変数では `n` であり、事後の状態変数では `n'` である）。
綴りは識別子の種類と `name` だけから決まるので、parse が読んだ識別子と、ツールが名前を変えたか生成した識別子は、同じ規則で書かれる。
parse は綴りのとおりに書かれた識別子だけを `Ident` に読み、render はどの `Ident` も綴りで書く。
したがって、parse した文字列を render すると、元の文字列になる。


## グルーメソッド

言語グルーの機能はグルーメソッドによって提供される。
グルーメソッドは次の通りである：

| メソッド | 説明                                 |
|:--------:|:------------------------------------:|
| hello    | グルーのメタデータを返す             |
| emit     | その言語の形式でモデルを出力する。   |
| parse    | その言語を IST で構文解析する。      |
| render   | IST をその言語で文字列化する。       |
| lint     | 図とユーザー拡張ファイルを検査する。 |

グルーメソッドはファイルシステムを環境として外形的に純粋でなければならない。
内部は純粋である必要はない。
たとえばレスポンスをキャッシュすることは構わない。

それぞれの言語グルーごとのメソッドの対応を次に示す：

| 言語グルー                   | hello | emit                                      | parse | render | lint |
|:----------------------------:|:-----:|:-----------------------------------------:|:-----:|:------:|:----:|
| `csdfglue-en`                | v     | （将来的には LLM API を使って対応したい） | v     | v      |      |
| `csdfglue-ja`                | v     | （将来的には LLM API を使って対応したい） | v     | v      |      |
| `csdfglue-python`            | v     | v                                         | v     | v      | v    |
| `csdfglue-go`                | v     | v                                         | v     | v      | v    |
| `csdfglue-isabelle`          | v     | v                                         | v     | v      | v    |
| `csdfglue-lean`              | v     | v                                         | v     | v      | v    |
| `csdfglue-isabelle-noprover` | v     | v                                         |       | v      |      |
| `csdfglue-lean-noprover`     | v     | v                                         |       | v      |      |

もし言語グルーがグルーメソッドを実行するための処理の過程で、ユーザー定義の任意のコードを実行可能な場合、ユーザーの安全の確保のために言語グルーは明示的に `CSDF_UNSAFE_ALLOW_EVAL=1` を環境変数に指定しない限り実行を拒否する（未指定時を含む `1` 以外の値のときは無効とみなす）。
言語グルーの設定に、特定の言語グルーにだけ効く環境変数は使わない。
そのような環境変数は、別の言語グルーを指定したときにも効いたと利用者に錯覚させるからである。
`CSDF_UNSAFE_ALLOW_EVAL` はどの言語グルーにも同じ意味で効くので、この錯覚を生まない。
実行を拒否した場合に、安全なフォールバックをおこなうか、全体としてエラーとするかは言語グルーの実装依存とする。
コマンドライン引数ではなく環境変数にした理由は、ツールの起動都度の指定が面倒だからである。


### メソッドの記述形式

メソッドは[事前条件と事後条件（DbC）](GLOSSARY_ja.md#事前条件と事後条件dbc)で仕様を記述する。
どのグルーメソッドも事前条件は真である。
したがって、グルーメソッドはどの入力についても停止し、事後条件（DbC）を満たさなければならない。
エラーを返すことも事後条件（DbC）の一部であり、エラーを返す入力でもグルーメソッドは停止する。
そこで事後条件（DbC）だけを「出力」に記述する。


### 共通の定義

#### メソッド名

```typescript
type Method = "HELLO" | "EMIT" | "PARSE" | "RENDER" | "LINT";
```


#### エラーレスポンス

言語グルーはエラーを返すときがある。
どのグルーメソッドも、リクエストの `protocol` に言語グルーが対応しないとき、エラーを返す。
エラーレスポンスは次のように表現する：

```typescript
type ErrorResponse = {
  "protocol": 4;
  "error": string;
};
```

エラーメッセージはどんなときも比較してはならない（テストであっても）。
これはエラーメッセージの自由度を保つためである。

CSDF ツールは言語グルーからエラーメッセージを受け取った場合、握りつぶさず必ずユーザーに表示する。


### hello

hello は各グルーのメタデータを返す。


#### 入力

```typescript
type HelloRequest = {
  "method": "HELLO";
  "protocol": 4;
};
```

#### 出力

もし protocol が glue のサポートしているバージョンであれば、

```typescript
type HelloResponse = {
  "protocol": 4;
  "glue_name": string; // グルーの名前。バイナリ名が "csdfglue-X" であれば "X"。
  "glue_version": string; // グルーのバージョン。
  "supported_methods": Method[]; // サポートしているグルーメソッドの配列。順序は任意。
  "supported_lang": string; // サポートしている言語名。
};
```

それ以外はエラーレスポンスを返す。


### emit

emit は内部表現と出力する表現の番号を受け取り、各言語で解釈可能なモデルとメタデータ（内部表現の指紋と使った表現の番号）をコード生成する。

言語グルーは emit するモデルの場所やユーザー拡張ファイルの場所を知ってもよい（知らなくてもよい）。

言語グルーは emit したモデルのビルド方法（これには Lean の elaborate を含む）を知ってはならない。
emit したモデルのビルドおよびドライバーのリンクはユーザーの責務である。
これによって言語グルーと言語処理系を疎に保ちつつ、ユーザーは好きな言語処理系やビルドオプションでビルドが可能になる。


#### 入力

```typescript
type EmitRequest = {
  "method": "EMIT";
  "protocol": 4;
  "defs": string | undefined; // ユーザー拡張ファイルへのパス。相対パスの場合は CSDF ツールの cwd から計算される。DEFS がない場合は省略可能。
  "out_dir": string; // ファイルを書き出すディレクトリへのパス。相対パスの場合は CSDF ツールの cwd から計算される。
  "lang_index": number; // 出力する表現の番号。Model の langs の添字（0 始まり）。
  "model": Model; // コンパイルしたいモデルの内部表現。
};
```


#### 出力

emit は、次のエラーの条件のいずれかに当たるときに限り、エラーを返す。

1. リクエストの `protocol` に言語グルーが対応しない。
2. `lang_index` が `model` の `langs` の添字の範囲外である。
3. `model` の `langs` の `lang_index` 番目の言語を、言語グルーが扱わない。
4. `model` の `version` のメジャーバージョンに、言語グルーが対応しない。
5. `defs` が与えられ、そのファイルが存在しないか読めない。
6. `model` が、その `version` の内部表現の型か[不変条件](INTERNAL_REPRESENTATION_ja.md#不変条件)を満たさない。
7. `out_dir` のパスに、空のディレクトリ以外のもの（ファイル、または空でないディレクトリ）がある。
8. 出力の書き出しが失敗する（入出力のエラー）。
9. `model` の辺の `RECV` の `free_ident` の `lang_index` 番目の名前が、辺の遷移元の状態の状態変数の名前である（[`MODEL_ja.md`](MODEL_ja.md#イベント)）。

エラーの条件9は、そのような辺のガードと事後条件の文字列では、名前が受信した値と状態変数のどちらを指すかが決まらず、下のモデルの条件9と条件10の文字列の値が決まらないからである。

エラーを返さないとき、emit は、`out_dir` とその親のディレクトリのうちないものを作り、ファイルを `out_dir` のディレクトリの下に書き出し、次のレスポンスを返す。

```typescript
type EmitResponse = {
  "protocol": 4;
  "files": string[]; // 書き出したファイルの out_dir からの相対パス。順序は辞書順でソートする。
};
```

書き出したファイルのモデルの構成要素（[`MODEL_ja.md`](MODEL_ja.md)）とメタデータは、`model` とその `lang_index` 番目の表現について、次のモデルの条件を満たす。
以下で、辺とは `model` の `edges` と `end_edges` の要素であり、文字列とは辺や開始の辺の `Repr` の `lang_index` 番目の文字列である。
文字列の値とは、[文字列が指しうる名前](INTERNAL_REPRESENTATION_ja.md#文字列が指しうる名前)の表の名前に、事前状態の状態変数の値・イベントの値・事後状態の状態変数の値を与えた、その言語の式の値である。

1. 状態の状態 ID は、`model` の `states` の状態 ID であり、状態は、その状態 ID の状態の `vars` の状態変数の値をもつ。
2. 辺列挙子は、辺ごとに、`src`・辺の一時的な ID・`dst`（終端の辺では `None`）の組を1つもち、ほかの組をもたない。
3. ラベル子は、辺の一時的な ID から、辺の名前（[辺の名前](INTERNAL_REPRESENTATION_ja.md#辺の名前)）と、辺の `pattern` を次のように写したイベントパターンの組を返す：`TAU` を `PTau`（`original` があるとき `Some` にその写像）、`TICK` を `PTick`、`EVENT` を `PSig`、`CHAN` を `literal` の文字列の値の `PLit`、`SEND` を `PSend`、`RECV` を `PRecv`、`INST` を `dict` と `pattern` の写像の `PInst`。
4. ガード構造子は、辺の `guard` の文字列を、その言語の論理積・論理和・否定で分けた構文木を返し、それ以外の部分式を葉とする。
5. 辺のヒント `reads`・`writes` は、辺の `reads`・`writes` である。
6. 初期化子が返す初期状態は、状態 ID が `start_edge` の `dst` であり、`start_edge` の `post` の文字列の値が許す状態である。
7. 送信値子は、イベントパターンが `SEND` を含む辺について、`expr` の文字列の値を返す。
8. 入力子とキー列挙子は、DEFS の入力子とキー列挙子（[`DEFS_ja.md`](DEFS_ja.md)）であり、受信するチャネルの入力子か Promotion の辞書のキー列挙子が DEFS にないとき、モデルのビルドが失敗する。
9. ガード評価子とガード解析子は、`guard` の文字列の値と、その葉の値を返す。
10. 遷移子が返す事後状態は、状態 ID が辺の `dst` であり、`post` の文字列の値が許す状態である。
11. モデルは、内部表現の `version`、`model` の[指紋](INTERNAL_REPRESENTATION_ja.md#等しさと指紋)、および `lang_index` を埋め込んでもつ。
12. `model` の状態変数かチャネルパラメータの型に現れる `DICT` の `key` の型か、インスタンスのイベントパターンのキーの型（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#合成) の関数 `model_keys`）が、`lang_index` 番目の表現の型として、言語グルーの[キーの型](#辞書のキーの型)でないとき、モデルのビルドが失敗する。
13. DEFS が対称判定子をもつとき、モデルは、状態とイベントに置換を施す置換子（[`DEFS_ja.md`](DEFS_ja.md#対称判定子)）をもつ。

モデルの条件6と条件10の「許す」は、有限モードでは事後条件の値のリストが与える状態であり、無限モードでは事後条件の述語が真を返す状態である（[`MODEL_ja.md`](MODEL_ja.md#意味論)）。
生成する関数の名前は言語グルーが決め、ユーザーは書かない。

エラーの条件7により、emit が成功した後の `out_dir` の下のファイルは、レスポンスの `files` のファイルだけである。


### parse

parse は各言語の表現から IST へ変換する。
parse は、表現に書かれた[識別子の綴り](#識別子の綴り)を、その種類と名前の `Ident` に読む（例：Isabelle の `n'` は、`name` が `n` の `POST_STATE_VAR` になる）。
parse は、構文解析する文字列ごとに、その文字列が指しうるチャネルパラメータ・事前の状態変数・事後の状態変数の名前を受け取る。
文字列だけからは、識別子がそれらのどれを指すか、またはどれも指さないかが決まらないからである。

#### 入力

```typescript
type ParseRequest = {
  "method": "PARSE";
  "protocol": 4;
  "defs": string | undefined; // ユーザー拡張ファイルへのパス。相対パスの場合は CSDF ツールの cwd から計算される。DEFS がない場合は省略可能。
  "texts": ParseText[];
};

type ParseText = {
  "text": string; // 構文解析する文字列（ガード・事後条件・イベントパターンのフィールドの値など）。内部表現に書かれたまま。
  "channel_params": string[]; // text が指しうるチャネルパラメータの名前
  "pre_state_vars": StateVarName[]; // text が指しうる事前の状態変数の名前
  "post_state_vars": StateVarName[]; // text が指しうる事後の状態変数の名前
};
```


#### 出力

parse が受け付ける文字列は各言語の構文解析器によって決まるので、この文書はそれを述語 `valid lang s`（表現 `lang` で文字列 `s` が構文として正しいとき真）として扱い、中身を定めない。
parse は、`texts` の各要素の `text` の文字列 `s` について、`valid lang s` が真のとき `{"ok": true; "ist": ...}` を返し、偽のとき `{"ok": false; ...}` を返す。

`{"ok": true; "ist": ...}` の `ist` の `Ident` は、`text` の中で、要素の `channel_params`・`pre_state_vars`・`post_state_vars` の名前を指す出現のちょうど全体である。
`channel_params` の名前を指す出現は `CHANNEL_PARAM` の、`pre_state_vars` の名前を指す出現は `PRE_STATE_VAR` の、`post_state_vars` の名前を指す出現は `POST_STATE_VAR` の `Ident` になる（例：`pre_state_vars` と `post_state_vars` が `n` をもつとき、Isabelle の `n' = n + 1` では、`n'` が事後の状態変数 `n` を指し、`n` が事前の状態変数 `n` を指す）。
同じ名前が `channel_params` と `pre_state_vars` の両方にあるとき、その名前を指す出現は `CHANNEL_PARAM` になる。
出現が名前を指すか否かは各言語の構文で決まるので、この文書はそれを `valid lang s` と同じく述語として扱い、中身を定めない（例：文字列リテラルの中の名前はどの名前も指さない）。
名前を指さない出現は、`Ident` にならず、`OPAQUE_TEXT` の部品の文字列の一部になる。
空の文字列は、どの言語でも構文として正しい。
parse は、空の文字列を、[文字列が指しうる名前](INTERNAL_REPRESENTATION_ja.md#文字列が指しうる名前)の節が定める IST にする。

成功したら、

```typescript
type ParseResult = {"ok": true; "ist": IST}
                 | {"ok": false; "message": string};

type ParseResponse = {
  "protocol": 4;
  "results": ParseResult[]; // texts と同じ順に並べる
};
```

エラーレスポンスのメッセージと同様に、構文エラーのエラーメッセージも比較してはならない。

それ以外はエラーレスポンスを返す。


### render

render は IST から各言語の表現へ変換する。
render は、`Ident` を、その種類と `name` の[識別子の綴り](#識別子の綴り)で書く（例：Isabelle の glue は、事後の状態変数 `n_1` を `n_1'` と書く）。

#### 入力

```typescript
type RenderRequest = {
  "method": "RENDER";
  "protocol": 4;
  "ists": IST[];
};
```


#### 出力

render は、リクエストの `protocol` に言語グルーが対応しないときに限り、エラーを返す。

成功したら、

```typescript
type Part = {"type": "PART_TEXT"; "text": string}
          | {"type": "PART_CHAN_PARAM"; "text": string}
          | {"type": "PART_PRE_VAR"; "text": string}
          | {"type": "PART_POST_VAR"; "text": string};

type RenderResult = {"parts": Part[]};

type RenderResponse = {
  "protocol": 4;
  "results": RenderResult[]; // ists と同じ順に並べる
};
```

それ以外はエラーレスポンスを返す。


### lint

lint は各言語の表現を簡易的に静的検査する。
lint がどこまで検査するか（構文解析をするか否か）は各言語グルーの自由である。

#### 入力

```typescript
type LintRequest = {
  "method": "LINT";
  "protocol": 4;
  "defs": string | undefined; // ユーザー拡張ファイルへのパス。相対パスの場合は CSDF ツールの cwd から計算される。DEFS がない場合は省略可能。
  "model": Model; // 検査したいモデルの内部表現。
  "lang_index": number; // 検査する表現の番号。Model の langs の添字（0 始まり）。
};
```


#### 出力

lint が報告する内容は言語処理系によって違うので、この文書は定めない。

```typescript
type Severity = "ERROR" // 確実に誤りである。
              | "WARN" // 書き手の意図とおそらく違う。
              | "HINT" // 疑わしいが、意図どおりでありうる。
              | "STYLE_PROBLEM" // 意味ではなく書き方だけの問題。

type LintResponse = {
  "protocol": 4;
  "diagnostics": Diagnostic[]; // 見つけた問題。なければ空。順序は任意。
};

// scope は、対象を囲む promote の状態の ID を外側から順に並べたもの。最も外側の図では空
type Location = LocationTarget
              | {"type": "LOC_ANNOTATION"; "target": LocationTarget; "name": string} // target に付く ' CSDF-* 行。name は CSDF- に続く名前
              | {"type": "LOC_GLOBAL_ANNOTATION"; "name": string}; // 特定の対象に付かない ' CSDF-* 行（例：CSDF-LANG）。name は CSDF- に続く名前

type LocationTarget = {"type": "LOC_EDGE"; "scope": StateID[]; "src": StateID; "dst": StateID; "lang": Lang | undefined; "pattern": string; "guard": string; "post": string}
                    | {"type": "LOC_START_EDGE"; "scope": StateID[]; "dst": StateID; "lang": Lang | undefined; "post": string}
                    | {"type": "LOC_END_EDGE"; "scope": StateID[]; "src": StateID}
                    | {"type": "LOC_STATE_VAR"; "scope": StateID[]; "state": StateID; "var_name": StateVarName}
                    | {"type": "LOC_DEFS"; "path": string} 

type Diagnostic = {
  "message": string;
  "severity": Severity;
  "at": Location;
};
```
