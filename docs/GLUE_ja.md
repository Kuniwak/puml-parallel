# 言語グルー

言語グルーとは、CSDF の各ツール群に特定の言語処理系の機能を付与する実行可能ファイルである。
CSDF のツールが言語固有の処理をしたいとき、ツール側で処理せずグルーを呼び出して処理させる。
これによって、新たな言語の対応をグルーに逃し CSDF のツールを単純に保てる。

言語グルーは `csdfglue-<lang>` という名前をもつ。
`<lang>` は `CSDF-REPRESENTATIONS` で宣言する表現の名前である。
ツールは表現の名前から言語グルーを PATH 上で探す。
ツールのオプションで、表現の名前ごとに別のコマンドを指定してもよい。

`csdfglue-*-noprover` は定理証明支援系の起動をしない代わりに、高速に emit および render をサポートする言語グルーである。
定理証明支援系はユーザー定義演算子を宣言できることが多いため、parse や lint のための構文解析にユーザーによる追加の手続きが必要になることが多い（例：Lean の lake build による .olean 生成）。
追加の手続きにより正確な parse および lint ができるようになるが、その過程で任意コードの実行が可能で不安全になりえ、かつ遅いという欠点がある。

任意の定理証明支援系 `X` について、`csdfglue-X` と `csdfglue-X-noprover` がそれぞれあるなら、それぞれの emit および render の結果は byte-to-byte で一致する必要がある。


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
実行を拒否した場合に、安全なフォールバックをおこなうか、全体としてエラーとするかは言語グルーの実装依存とする。
コマンドライン引数ではなく環境変数にした理由は、ツールの起動都度の指定が面倒だからである。


### hello

hello は各グルーのメタデータを返す。

#### 入力

```json
{
  "method": "hello";
  "protocol": 4;
}
```

#### 出力

もし protocol が glue のサポートしているバージョンであれば、

```json
{
  "protocol": 4; 
  "glue_name": string; // グルーの名前。バイナリ名が "csdf-X" であれば "X"。
  "glue_version": string; // グルーのバージョン。
  "supported_methods": []method; // サポートしているグルーメソッドの配列。順序は任意。
  "supported_lang": string; // サポートしている言語名。
}
```

それ以外は、

```json
{
  "protocol": 4;
  "error": string; // エラーメッセージ。
}
```

### emit

emit は図の原文と出力する表現の番号を受け取り、各言語で解釈可能なモデルとメタデータ（原文と使った表現の番号）をコード生成する。

言語グルーは emit するモデルの場所やユーザー拡張ファイルの場所を知ってもよい（知らなくてもよい）。

言語グルーは emit したモデルのビルド方法（これには Lean の elaborate を含む）を知ってはならない。
emit したモデルのビルドおよびドライバーのリンクはユーザーの責務である。
これによって言語グルーと言語処理系を疎に保ちつつ、ユーザーは好きな言語処理系やビルドオプションでビルドが可能になる。


#### 入力

```json
type EmitRequest = {
  "method": "emit";
  "protocol": 4;
  "defs": string | undefined; // ユーザー拡張ファイルへのパス。相対パスの場合は CSDF ツールの cwd から計算される。
  "out_dir": string; // 出力先ディレクトリへのパス。相対パスの場合は CSDF ツールの cwd から計算される。
  "model": Model; // model
};
```

#### 出力

もし protocol が glue のサポートしているバージョンであれば、

```json
type EmitResponse = {
  "protocol": 4; 
  "glue_name": string; // グルーの名前。バイナリ名が "csdf-X" であれば "X"。
  "glue_version": string; // グルーのバージョン。
  "supported_methods": []method; // サポートしているグルーメソッドの配列。順序は任意。
  "supported_lang": string; // サポートしている言語名。
};
```

それ以外は、

```json
type EmitResponseError {
  "protocol": 4;
  "error": string; // エラーメッセージ。
}
```


### parse と render

parse と render はそれぞれ IST と各言語の表現を変換する。

parse と render が扱う IST は [`INNER_SYNTAX_TREE_ja.md`](INNER_SYNTAX_TREE_ja.md) で定める。


### lint

lint は各言語の表現を簡易的に静的検査する。
lint がどこまで検査するか（構文解析をするか否か）は各言語グルーの自由である。
