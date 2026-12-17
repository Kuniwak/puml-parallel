# 用語集

CSDF ツールの文書に出現する一般的でない用語の意味を定義する。
文書を横断して何度も出現し、定義を都度説明すると冗長になる場合はここに加筆すること。


## CSDF ツール

puml-parallel が提供する CLI ツールの総称。


## IST

Inner Syntax Tree のこと。[`INNER_SYNTAX_TREE_ja.md`](INNER_SYNTAX_TREE_ja.md) を参照。


## モデル

CSDF で扱うイベント・ガード・事後条件の3つ組をラベルとするラベル付き状態遷移モデルのこと。[`MODEL_ja.md`](MODEL_ja.md) を参照。


## 内部表現のコマンド

内部表現を作り、合成の演算を施し、図に書き出し、言語グルーの emit に渡す CSDF ツール。[`IR_COMMANDS_ja.md`](IR_COMMANDS_ja.md) を参照。


## ドライバー

モデルを入力とし、さまざまな機能を付与するコンポーネント。
典型的にはモデルとリンクしてビルドされることで、モデルに必要なインターフェースを付与する。[`DRIVER_ja.md`](DRIVER_ja.md) を参照。


## 言語グルー

CSDF ツールに特定の言語の機能を付与する CLI ツールの総称。[`GLUE_ja.md`](GLUE_ja.md) を参照。


## 言語名

プログラミング言語や自然言語の名前。
図中では `CSDF-LANG` で宣言する。
ASCII の英小文字と数字だけで表記する。

プログラミング言語の名前はその言語の名前とする。
名前にバージョンを含ませてもよい（e.g. `python3`）。

自然言語の名前は[ISO 639-1:2002](https://en.wikipedia.org/wiki/ISO_639-1)の2文字コードとする。


## ユーザー拡張ファイル（DEFS）

ユーザー定義型およびユーザー定義定数（関数を含む）を提供するファイル。
詳細は [`DEFS_ja.md`](DEFS_ja.md) を参照。


## 組み込み

CSDF がすべての言語で提供する型と関数。[`BUILTIN_ja.md`](BUILTIN_ja.md) を参照。
