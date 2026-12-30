# 言語グルー

言語グルーとは、CSDF の各ツール群に特定の言語処理系の機能を付与する実行可能ファイルである。
CSDF ツールは、言語固有の処理を自身で行わず、言語グルーに任せる。
したがって、CSDF が対応する言語を増やすときに、CSDF ツールを変えなくてよい。


## 名前

言語グルーの実行可能ファイルの名前は、`csdfglue-<lang>` か `csdfglue-<lang>-<variant>` である。
`<lang>` は[言語名](GLOSSARY_ja.md#言語名)であり、`<variant>` は、同じ言語の言語グルーどうしを区別する名前である（例：[`noprover`](#variant)）。

CSDF ツールは、言語名 `<lang>` の言語グルーとして、`<variant>` のない名前 `csdfglue-<lang>` の実行可能ファイルを、PATH 上で探す。
ユーザーは、CSDF ツールの引数 `-glue` と `-glue-tsv`（[`COMMAND_LINE_ja.md`](COMMAND_LINE_ja.md#言語グルーの指定)）で、言語名ごとに、起動する言語グルーのコマンドを上書きできる。
したがって、ユーザーは、CSDF が提供しない言語グルーや、名前に `<variant>` を含む言語グルーを使ったり、言語グルーに引数を与えたりできる。


## 通信

言語グルーとツールは標準入出力で JSON Lines により通信する。
ツールは1行に1つのリクエストを送信し、言語グルーは1リクエストにつき1行に1つのレスポンスを返す。
ツールは、まだ1つもリクエストを送っていないときか、前のリクエストのレスポンスを受信したあとにだけ、リクエストを送信する。

言語グルーのプロセスの起動タイミングおよび生存期間は実装依存とする。


## DEFS の指定

ユーザーは、[DEFS](DEFS_ja.md) のパスを、言語グルーの起動の引数 `-defs` で指定する。
グルーメソッドのうち DEFS を読むのは、parse と lint だけである。
parse が DEFS を読むのは、ユーザーが DEFS で構文を宣言できる言語があるからである（例：Lean の `notation`）。
DEFS を読む言語グルーは、DEFS のパスを、起動の引数 `-defs` で受け取る（例：`csdfglue-lean -defs Defs.lean`）。
ユーザーは、CSDF ツールの引数 `-glue` と `-glue-tsv` のコマンドに、`-defs` を書く。
CSDF ツールは、言語グルーを CSDF ツールの cwd で起動するので、相対パスは、CSDF ツールの cwd から計算される。
`-defs` のファイルを読めないとき、parse と lint はエラーを返す。
DEFS のパスをリクエストに書かないのは、CSDF ツールが、言語ごとに違う DEFS を受け取る引数をもたずに済むようにするためである。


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
キーの型でない型を辞書のキーにもつ内部表現を emit したとき、emit はエラーを返さず、生成したモデルのビルドが失敗する（[emit](#emit) のモデルの条件4）。
emit がキーの型を検査しないのは、言語の型の名前が言語の型のどれを指すかを、言語処理系でなければ決められないからである。


## 値の等しさ

言語グルーは、モデルの値の等しさを、その言語の比較演算子か比較関数を1つ選んで定め、言語グルーの文書に書く（例：Python では `==`、Go では `reflect.DeepEqual`）。
値の等しさは、状態変数とフィールドの型の値について、次の条件をすべて満たす。

1. 値の等しさは、同値関係である。
2. 2つの `tuple 'a 'b` の値は、1つ目の値どうしと2つ目の値どうしがそれぞれ等しいとき、またそのときに限り等しい。
3. 2つの `dict 'k 'v` の値は、キーの集合が等しく、等しいキーに対応する値どうしが等しいとき、またそのときに限り等しい。
   キーを追加した順は、辞書の等しさに影響しない。

条件1により、自分自身と等しくない値（例：浮動小数点数の NaN）は、状態変数とフィールドの値にできない。
条件2と条件3により、2つの値が同じメモリアドレスにあるか否かの比較は、値の等しさにできない。

ドライバーは、値の等しさを使って状態とイベントを比べる。
ユーザーは、ガードと事後条件に、その言語の比較演算子や比較関数をそのまま書く。
図の合成が式に加える組み込み関数 [`eq`](BUILTIN_ja.md#組み込み関数) の適用を、render は、値の等しさを使う式として書く（例：Python では `a == b`）。


## 識別子の綴り

言語グルーは、IST の識別子（[`INNER_SYNTAX_TREE_ja.md`](INNER_SYNTAX_TREE_ja.md) の `Ident`）を表現に書く文字列を、識別子の種類と `name` から決める関数として定め、言語グルーの文書に書く。
この文字列を、識別子の綴りという（例：Isabelle の言語グルーの綴りは、名前が `n` の受信変数と事前の状態変数では `n` であり、事後の状態変数では `n'` である）。
綴りは識別子の種類と `name` だけから決まるので、parse が読んだ識別子と、ツールが名前を変えたか生成した識別子は、同じ規則で書かれる。
parse は綴りのとおりに書かれた識別子だけを `Ident` に読み、render はどの `Ident` も綴りで書く。
したがって、parse した文字列を render すると、元の文字列になる。


## 式の意味

emit をもつ言語グルーは、render が書く式に、IST の意味を与える。
すなわち、emit が無限モードのモデルに書く式の意味関数（[`MODEL_ja.md`](MODEL_ja.md#内部表現のモデル) の理論の `denotes_` で始まる引数）に対して、Isabelle の[理論](GLOSSARY_ja.md#理論の表記) [`validation/common/infinite/Glue_Spec.thy`](validation/common/infinite/Glue_Spec.thy) の `glue_meaning` を満たす IST の意味関数がある。
図の合成は、IST の識別子を別の識別子か式に置き換え、組み込み関数の適用を加える。
この条件により、合成した図の式の意味は、元の図の式の意味から定まる。
emit が有限モードのモデルに書く式の意味関数に対しても、この理論の `glue_meaning_finite` を満たす IST の意味関数がある。
したがって、emit が書いた事後条件が返す事後状態のリストは、IST が表す事後状態のリストに等しい（例：`x' = 1` と `y' = 2` の両方を表す IST から、`x' = 1` だけを書いてはならない）。
有限モードのモデルだけを書く言語グルーでは、`glue_meaning_finite` の引数 `text_post`（無限モードの事後条件の意味関数）を、IST の意味から定める。この関数はモデルには現れない。
有限モードの式の意味と無限モードの式の意味との関係は、[`MODEL_ja.md`](MODEL_ja.md#内部表現のモデル) が定める。
自然言語の式は意味が1つに定まらないので、この条件は自然言語のグルーに課さない。

`glue_meaning` は、emit が render する式の範囲を `renderable` で定め、その範囲の式だけに条件を課す。
`renderable` は、式が次の4つをすべて満たすことを表す。

- 式の `opaque` は、[parse](#parse) が返す `opaque` か、その `Ident` の部品を別の IST に置き換えたものである。
  `parsed` は、値が変数の名前によらない式（[ドライバーの事前条件](DRIVER_ja.md#ドライバーの事前条件)の条件4）について parse が返す、`opaque` の部品の並びの集合であり、`opaque_shapes` は、式の `opaque` の部品の並びの集合である。
- 式が現れる場所の受信変数と状態変数の名前は、図の文法規則の `name`（[`SYNTAX_ja.md`](SYNTAX_ja.md#文法規則)）から導出できる（`is_diagram_name`）。
- 式は、その場所の[文字列が指しうる名前](IR_ja.md#文字列が指しうる名前)の変数だけを指す（`scoped`）。
- 式に[名前の捕獲](IR_ja.md#名前の捕獲)がない（`capture_free`）。

元の図の式がこの範囲にあるとき、図の合成は、合成した図の式もこの範囲にあることを保証する。


## グルーメソッド

言語グルーの機能はグルーメソッドによって提供される。
グルーメソッドは、次の表のメソッドである。

| メソッド | 説明                                 |
|:--------:|:------------------------------------:|
| hello    | 言語グルーのメタデータを返す             |
| emit     | その言語の形式でモデルを出力する。   |
| parse    | その言語を IST で構文解析する。      |
| render   | IST をその言語で文字列化する。       |
| lint     | 図とユーザー拡張ファイルを検査する。 |
| hints    | 辺のヒントを計算する。               |

グルーメソッドは、起動の引数とファイルシステムを環境として、外形的に純粋でなければならない。
内部は純粋である必要はない。
たとえばレスポンスをキャッシュすることは構わない。

次の表の `v` は、言語グルーがそのグルーメソッドをサポートすることを表す。

| 言語グルー                   | hello | emit                                      | parse | render | lint | hints |
|:----------------------------:|:-----:|:-----------------------------------------:|:-----:|:------:|:----:|:-----:|
| `csdfglue-en`                | v     | （将来的には LLM API を使って対応したい） | v     | v      |      |       |
| `csdfglue-ja`                | v     | （将来的には LLM API を使って対応したい） | v     | v      |      |       |
| `csdfglue-python`            | v     | v                                         | v     | v      | v    | v     |
| `csdfglue-go`                | v     | v                                         | v     | v      | v    | v     |
| `csdfglue-isabelle`          | v     | v                                         | v     | v      | v    |       |
| `csdfglue-lean`              | v     | v                                         | v     | v      | v    |       |
| `csdfglue-isabelle-noprover` | v     | v                                         |       | v      |      |       |
| `csdfglue-lean-noprover`     | v     | v                                         |       | v      |      |       |

有限モードのモデルを emit する言語グルーは、hints をサポートする。
ヒントを使うドライバーが、有限モードのモデルを読み込むからである。

グルーメソッドの処理の中で、ユーザーが書いた任意のコードを実行しうる言語グルーは、環境変数 `CSDF_UNSAFE_ALLOW_EVAL` の値が `1` でないとき（この環境変数が未設定のときを含む）、そのコードの実行を拒否する。
これは、ユーザーが気づかないうちに、危険なコードが実行されるのを防ぐためである。
言語グルーの設定に、特定の言語グルーにだけ効く環境変数は使わない。
そのような環境変数は、別の言語グルーを指定したときにも効いたとユーザーに錯覚させるからである。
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

この節は、2つ以上のグルーメソッドが使う型を定める。

#### メソッド名

メソッド名は、グルーメソッドを指す文字列であり、リクエストの `method` の値である。

```typescript
type Method = "HELLO" | "EMIT" | "PARSE" | "RENDER" | "LINT" | "HINTS";
```


#### エラーレスポンス

エラーレスポンスは、グルーメソッドがエラーを返すときのレスポンスである。
どのグルーメソッドも、リクエストの `protocol` に言語グルーが対応しないとき、エラーを返す。
エラーレスポンスの形式は、次の `ErrorResponse` である。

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

hello は各言語グルーのメタデータを返す。


#### 入力

hello のリクエストは、次の型 `HelloRequest` の値である。

```typescript
type HelloRequest = {
  "method": "HELLO";
  "protocol": 4;
};
```

#### 出力

エラーを返さないとき、hello は、次のレスポンスを返す。

```typescript
type HelloResponse = {
  "protocol": 4;
  "glue_name": string; // 言語グルーの名前。バイナリ名が "csdfglue-X" であれば "X"。
  "glue_version": string; // 言語グルーのバージョン。
  "supported_methods": Method[]; // サポートしているグルーメソッドの配列。順序は任意。
  "supported_lang": string; // サポートしている言語名。
};
```


### emit

emit は、1つ以上の内部表現と、それぞれの出力する表現の番号を受け取り、各言語で解釈可能なモデルとメタデータ（内部表現の正規形、使った表現の番号、葉の文字列のリストなど）を内部表現ごとにコード生成し、それらのモデルが共有する可視イベントの型を1つコード生成する。

emit の結果は、DEFS の有無と内容によらない。
emit が生成したファイルは、言語グルーが言語グルーの文書に定めた名前のモジュールとして、DEFS を参照する（例：Python の `defs`）。
ユーザーは、その名前で参照できる場所に DEFS を置いて、モデルをビルドする。
DEFS に書く定義をもたないユーザーは、空の DEFS を置く。
したがって、DEFS を変えたユーザーは、emit をやり直さずにビルドし直せばよい。

言語グルーは emit したモデルのビルド方法（これには Lean の elaborate を含む）を知ってはならない。
emit したモデルのビルドおよびドライバーのリンクはユーザーの責務である。
これによって言語グルーと言語処理系を疎に保ちつつ、ユーザーは好きな言語処理系やビルドオプションでビルドが可能になる。


#### 入力

emit のリクエストは、次の型 `EmitRequest` の値である。

```typescript
type EmitRequest = {
  "method": "EMIT";
  "protocol": 4;
  "out_dir": string; // ファイルを書き出すディレクトリへのパス。相対パスの場合は CSDF ツールの cwd から計算される。
  "models": EmitModel[]; // コンパイルしたいモデル。1つ以上。
};

type EmitModel = {
  "ir": IR; // モデルの内部表現。
  "lang_index": number; // 出力する表現の番号。IR の langs の添字（0 始まり）。
};
```

モデルの名前は、次のように決まる。

1. `ir` が `name` をもつとき、モデルの名前は `name` である。
2. `ir` が `name` をもたず、`models` の要素が1つのとき、モデルの名前は `Model` である。
3. `ir` が `name` をもたず、`models` の要素が2つ以上のとき、モデルの名前は、`Model` の後に、`models` の中の位置（1 始まり）の十進数を続けた文字列である（例：2番目の要素では `Model2`）。


#### 出力

emit は、次のエラーの条件のいずれかに当たるときに限り、エラーを返す。

1. リクエストの `protocol` に言語グルーが対応しない。
2. `models` が空である。
3. 出力の書き出しが失敗する（入出力のエラー）。
4. `models` のどれかの要素が、次のどれかに当たる。
    1. `lang_index` が `ir` の `langs` の添字の範囲外である。
    2. `ir` の `langs` の `lang_index` 番目の言語を、言語グルーが扱わない。
    3. `ir` の `version` のメジャーバージョンに、言語グルーが対応しない。
    4. `ir` が、その `version` の内部表現の型か[不変条件](IR_ja.md#不変条件)を満たさない。
    5. `ir` の `promotes` か `syncs` が空でない。
5. `models` の2つの要素のモデルの名前が、または1つの要素のモデルの名前と、言語グルーが可視イベントの型か DEFS のモジュールに付ける名前が、英字の大文字と小文字を区別しないとき等しい。
6. 同じ名前のチャネルが `models` の2つの要素にあり、その2つのフィールドの型の、`lang_index` 番目の表現が異なる。
7. `models` のどれかの要素のチャネルの名前が、`models` のどれかの要素（同じ要素を含む）の、フィールドをもたないイベントの名前に等しい。フィールドをもたないイベントの名前とは、辺のイベントパターンとその `original` のうち `type` が `EVENT` のものの `name` である。

エラーの条件4の5は、emit が合成し終わった内部表現からモデルを生成し、言語グルーが合成の処理をもたないからである（[`IR_ja.md`](IR_ja.md#合成)）。
エラーの条件5が大文字と小文字を区別しないのは、大文字と小文字だけが異なるファイル名を同じファイルとして扱うファイルシステムがあるからである。
エラーの条件6と条件7は、`models` のモデルが1つの可視イベントの型を共有し、可視イベントの型の1つの名前が、フィールドをもたない1つのイベントか1つのチャネルを指すからである。

エラーを返さないとき、emit は、`out_dir` とその親のディレクトリのうちないものを作り、ファイルを `out_dir` のディレクトリの下に書き出し、次のレスポンスを返す。

```typescript
type EmitResponse = {
  "protocol": 4;
  "files": string[]; // 書き出したファイルの out_dir からの相対パス。順序は辞書順でソートする。
};
```

書き出したファイルは、可視イベントの型を1つと、`models` の要素ごとのモデルをもつ。
可視イベントの型の値は、`models` のどれかの要素の、フィールドをもたないイベントの名前（エラーの条件7）ごとのイベントと、`channels` のチャネルごとの、`field_type` の `lang_index` 番目の表現の型の値をフィールドの値とするイベントである。
`models` の各要素のモデルの構成要素（[`MODEL_ja.md`](MODEL_ja.md)）とメタデータは、その要素の `ir` とその `lang_index` 番目の表現について、次のモデルの条件を満たす。

1. 有限モードを与えるモデルは [`MODEL_ja.md`](MODEL_ja.md#内部表現のモデル) の理論の `model_finite_steps_of_ir` と `model_finite_vars_of_ir` を、無限モードを与えるモデルは `model_infinite_steps_of_ir` と `model_vars_of_ir` を満たす。
   理論の引数 `M` は、`ir` の `Repr` を `lang_index` 番目の文字列に置き換えたものである。
   ただし、イベントパターンの `literal` と `expr` は、次の手順で作る文字列に置き換える：文字列を parse し、得た IST をチャネルの型の `typed`（[`INNER_SYNTAX_TREE_ja.md`](INNER_SYNTAX_TREE_ja.md)）で包み、render する。
   同じ文字列の式でも、チャネルの型が違えば値が違うことがあるからである（例：Isabelle の `1 - 2`）。
2. `models` のどれかの要素が受信するチャネルの入力子が DEFS にないとき、その要素の有限モードのモデルのビルドが失敗する。
3. モデルは、内部表現の `version`、`ir` の[正規形](IR_ja.md#等しさと正規形)、`lang_index`、および辺ごとの[葉の文字列のリスト](MODEL_ja.md#健全性条件)を埋め込んでもつ。
4. `ir` の状態変数かフィールドの型に現れる `DICT` の `key` の型が、`lang_index` 番目の表現の型として、言語グルーの[キーの型](#辞書のキーの型)でないとき、モデルのビルドが失敗する。
5. 置換子は、[`DEFS_ja.md`](DEFS_ja.md#対称判定子) の対称変換の集合の要素からなるリストを返す。
6. 書き出したファイルは、可視イベントとその `VisibleEvent`（[`DRIVER_JSON_ja.md`](DRIVER_JSON_ja.md)）の JSON を互いに写す関数と、モデルの状態と、状態 ID と状態変数の名前ごとの値の JSON の組を互いに写す関数をもつ。
   これらの関数は、フィールドの値と状態変数の値を、それぞれに宣言した型の serialize と deserialize（[`DEFS_ja.md`](DEFS_ja.md#serialize-と-deserialize)）で写す。
7. ガード・事後条件・送る値の式の中の受信変数と状態変数の名前は、DEFS に同じ名前の定義があるときも、その変数を指す（例：DEFS が定数 `i_1` を定義するとき、Isabelle の `definition` の左辺の `i_1` と `case` のパターンの `i_1` は定数を指し、`λi_1. …` の `i_1` は変数を指す）。
8. 有限モードの事後条件の中の[状態の構成子](BUILTIN_ja.md#状態の構成子)の名前は、DEFS に同じ名前の定義があるときも、構成子を指す。
9. 有限モードの事後条件が返すリストの要素が、遷移先の状態の状態変数のどれかの値をもたないか、ほかの変数の値をもつとき、モデルのビルドが失敗するか、その事後条件を評価した遷移子か初期化子が、値を返さずに言語処理系を異常終了させる。
   異常終了のメッセージは、辺または遷移先の状態と、値をもたない状態変数の名前を含む。

モデルの条件9の誤りのうち、どれをモデルのビルドか言語の型検査で検出するかは、言語グルーが定め、言語グルーの文書に書く。
たとえば、Python の言語グルーは、図の状態ごとに名前付きタプルの型を書き、合成していない図の事後条件の構成子をその型の構成子にし、遷移子に型注釈を付ける。
これにより、`[idle(n=n + 1)]` の `m` の書き忘れは、Pyright などの型検査器でも検出できる。
合成した図の事後条件では、組み込み関数が部分写像を組み合わせて事後状態を作るので、書き忘れは実行時に検出される。

モデルの名前・状態 ID・イベントの名前・チャネルの名前が、言語の識別子として使えないか、DEFS か言語が定義する名前に等しいとき、書き出したファイルのビルドは失敗してよい。
すなわち、ビルドが成功したとき、モデルはモデルの条件を満たす。
ユーザーは、ビルドが失敗したとき、図の名前を変えるか、DEFS の名前をモジュールの名前で修飾して書く（例：Isabelle の `Defs.Gold`）。
モデルの状態 ID が、可視イベントの型のイベントかチャネルの名前か、ほかのモデルの状態 ID に等しいことは、ビルドの失敗の理由にならない。

書き出すファイル・型・関数の名前は、言語グルーがモデルの名前から決め、言語グルーの文書に書く。

エラーを返さないとき、emit は、`files` のパスにすでにあるファイルを、書き出したファイルで置き換え、`out_dir` の下の、`files` のパスでないファイルを変えない。


### parse

parse は各言語の表現から IST へ変換する。
parse は、表現に書かれた[識別子の綴り](#識別子の綴り)を、その種類と名前の `Ident` に読む（例：Isabelle の `n'` は、`name` が `n` の `POST_STATE_VAR` になる）。
parse は、構文解析する文字列ごとに、その文字列が指しうる受信変数・事前の状態変数・事後の状態変数の名前を受け取る。
文字列だけからは、識別子がそれらのどれを指すか、またはどれも指さないかが決まらないからである。

#### 入力

parse のリクエストは、次の型 `ParseRequest` の値である。

```typescript
type ParseRequest = {
  "method": "PARSE";
  "protocol": 4;
  "texts": ParseText[];
};

type ParseText = {
  "text": string; // 構文解析する文字列（ガード・事後条件・イベントパターンのフィールドの `.`・`?`・`!` の後ろの文字列など）。内部表現に書かれたまま。
  "recv_vars": string[]; // text が指しうる受信変数の名前
  "pre_state_vars": StateVarName[]; // text が指しうる事前の状態変数の名前
  "post_state_vars": StateVarName[]; // text が指しうる事後の状態変数の名前
  "dst_state": StateID | undefined; // text が事後条件のとき、その辺の遷移先の状態 ID。ほかの文字列では undefined
};
```


#### 出力

parse が受け付ける文字列は各言語の構文解析器によって決まるので、この文書はそれを述語 `valid lang s`（表現 `lang` で文字列 `s` が構文として正しいとき真）として扱い、中身を定めない。
parse は、`texts` の各要素の `text` の文字列 `s` について、`valid lang s` が真のとき `{"ok": true; "ist": ...}` を返し、偽のとき `{"ok": false; ...}` を返す。

`{"ok": true; "ist": ...}` の `ist` の `Ident` は、`text` の中で、要素の `recv_vars`・`pre_state_vars`・`post_state_vars` の名前を指す出現のちょうど全体である。
`recv_vars` の名前を指す出現は `RECV_VAR` の、`pre_state_vars` の名前を指す出現は `PRE_STATE_VAR` の、`post_state_vars` の名前を指す出現は `POST_STATE_VAR` の `Ident` になる（例：`pre_state_vars` と `post_state_vars` が `n` をもつとき、Isabelle の `n' = n + 1` では、`n'` が事後の状態変数 `n` を指し、`n` が事前の状態変数 `n` を指す）。
同じ名前が `recv_vars` と `pre_state_vars` の両方にあるとき、その名前を指す出現は `RECV_VAR` になる。
出現が名前を指すか否かは各言語の構文で決まるので、この文書はそれを `valid lang s` と同じく述語として扱い、中身を定めない（例：文字列リテラルの中の名前はどの名前も指さない）。
名前を指さない出現は、`Ident` にならない。
名前を指さない出現のうち、いずれかの変数の[綴り](#識別子の綴り)と同じ文字列であるものは、定数を指すとき `OPAQUE_CONST` の、束縛変数の束縛か参照であるとき `OPAQUE_BOUND` の部品になり、その `name` は、その文字列を綴りとする変数の名前である（例：`recv_vars` が `x` をもつとき、Python の `any(k > x for k in range(LIMIT))` では、`k` の2つの出現が `OPAQUE_BOUND` に、`any`・`range`・`LIMIT` が `OPAQUE_CONST` になる）。
ここでいう変数は、リクエストが指定する変数に限らず、図の文法規則の `name`（[`SYNTAX_ja.md`](SYNTAX_ja.md#文法規則)）から導出できる任意の名前の変数である（例：`LIMIT` という名前の変数が図になくても、定数 `LIMIT` は `OPAQUE_CONST` になる）。
変数の綴りと同じ文字列であっても、定数も束縛変数も指さない出現（例：メンバーの名前、文字列リテラルの中の名前、予約語）は、`OPAQUE_TEXT` の部品の文字列の一部になる。
有限モードの言語グルーは、`dst_state` があるとき、名前を指さず束縛変数でもない出現のうち、`dst_state` の文字列か `poststate` であり、メンバーの名前でないものを、[状態の構成子](BUILTIN_ja.md#状態の構成子)の出現とし、`OPAQUE_CONSTRUCTOR` の部品にする。
その `state` は、`dst_state` の文字列の出現では `dst_state` であり、`poststate` の出現では `undefined` である。
構成子の引数に書いた状態変数の名前は、`OPAQUE_TEXT` の部品の文字列の一部になる（例：`pre_state_vars` が `n` をもち、`dst_state` が `idle` のとき、Python の `[idle(n=n + 1)]` では、1つ目の `n` は `OPAQUE_TEXT` の一部に、2つ目の `n` は `PRE_STATE_VAR` になる）。
無限モードの言語グルーと自然言語のグルーが返す IST は、`dst_state` によらない。
構文だけでは定数を指すか否かが決まらない出現は、`OPAQUE_CONST` の部品にする（例：Go の `T{n: 3}` の `n` は、`T` が構造体の型ならフィールドの名前であり、マップの型なら定数である）。
残りの文字列は、`OPAQUE_TEXT` の部品になる。
空の文字列は、どの言語でも構文として正しい。
parse は、空の文字列を、[文字列が指しうる名前](IR_ja.md#文字列が指しうる名前)の節が定める IST にする。

エラーを返さないとき、parse は、次のレスポンスを返す。

```typescript
type ParseResult = {"ok": true; "ist": IST}
                 | {"ok": false; "message": string};

type ParseResponse = {
  "protocol": 4;
  "results": ParseResult[]; // texts と同じ順に並べる
};
```

エラーレスポンスのメッセージと同様に、構文エラーのエラーメッセージも比較してはならない。


### render

render は IST から各言語の表現へ変換する。
render は、`Ident` を、その種類と `name` の[識別子の綴り](#識別子の綴り)で書く（例：Isabelle の言語グルーは、事後の状態変数 `n_1` を `n_1'` と書く）。
render は、`typed` を、値の型が `value_type` に決まる式として書く（例：Isabelle の言語グルーは、`1 - 2` に型 `int` を付けた `typed` を `(1 - 2 :: int)` と書く）。
式の値が文脈の型に左右されない言語の言語グルーと、自然言語のグルーは、`typed` の `expr` だけを書く（例：Python の言語グルーは、同じ `typed` を `(1 - 2)` と書く）。

#### 入力

render のリクエストは、次の型 `RenderRequest` の値である。

```typescript
type RenderRequest = {
  "method": "RENDER";
  "protocol": 4;
  "ists": IST[];
};
```


#### 出力

render は、リクエストの `protocol` に言語グルーが対応しないときに限り、エラーを返す。

エラーを返さないとき、render は、次のレスポンスを返す。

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


### lint

lint は各言語の表現を簡易的に静的検査する。
lint がどこまで検査するか（構文解析をするか否か）は各言語グルーの自由である。

#### 入力

lint のリクエストは、次の型 `LintRequest` の値である。

```typescript
type LintRequest = {
  "method": "LINT";
  "protocol": 4;
  "ir": IR; // 検査したいモデルの内部表現。
  "lang_index": number; // 検査する表現の番号。IR の langs の添字（0 始まり）。
};
```


#### 出力

lint が報告する内容は言語処理系によって違うので、この文書は定めない。

```typescript
type Severity = "ERROR" // 確実に誤りである。
              | "WARN" // ユーザーの意図とおそらく違う。
              | "HINT" // 疑わしいが、意図どおりでありうる。
              | "STYLE_PROBLEM"; // 意味ではなく書き方だけの問題。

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
                    | {"type": "LOC_DEFS"; "path": string};

type Diagnostic = {
  "message": string;
  "severity": Severity;
  "at": Location;
};
```


### hints

hints は、辺のガード・送る値の式・事後条件から、[辺のヒント](ANNOTATION_ja.md#csdf-hint-reads-と-csdf-hint-writes)を計算する。

#### 入力

hints のリクエストは、次の型 `HintsRequest` の値である。

```typescript
type HintsRequest = {
  "method": "HINTS";
  "protocol": 4;
  "edges": HintsEdge[];
};

type HintsEdge = {
  "recv_vars": string[]; // 辺のイベントパターンの受信変数の名前
  "src_vars": StateVarName[]; // 遷移元の状態の状態変数の名前
  "dst_vars": StateVarName[]; // 遷移先の状態の状態変数の名前
  "dst_state": StateID; // 遷移先の状態 ID。事後条件の中の状態の構成子の名前である
  "guard": string; // ガード。内部表現に書かれたまま
  "send": string; // 送る値の式。内部表現に書かれたまま。送る値の式のない辺では空の文字列
  "post": string; // 有限モードの事後条件。内部表現に書かれたまま
};
```


#### 出力

hints は、リクエストの `protocol` に言語グルーが対応しないときに限り、エラーを返す。

エラーを返さないとき、hints は、次のレスポンスを返す。

```typescript
type HintsResponse = {
  "protocol": 4;
  "results": Hints[]; // edges と同じ順に並べる。Hints は IR_ja.md の型
};
```

`results` の各要素は、次の条件を満たす。

1. `reads` の名前は、どれも `src_vars` にある。
2. `writes` の名前は、どれも `src_vars` か `dst_vars` にある。
3. `reads` と `writes` の組は、対応する `edges` の要素のガード・送る値の式・事後条件をもつ辺について、DEFS の定義によらず、ヒントの条件を満たす。

hints は、文字列が構文として正しくないときや、文字列から、辺が読み書きする状態変数が分からないとき（例：事後条件が DEFS の関数の呼び出しであるとき）、[すべての状態変数のヒント](IR_ja.md#辺のヒント)を返せばよい。
この文書は、言語グルーがヒントの状態変数をどこまで絞るかを定めない。
