# 内部表現のコマンド

内部表現のコマンドとは、内部表現（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md)）を作り、辺のヒントを計算し、合成の演算を行い、並べ替え、図に書き出し、名前を挙げ、状態遷移表を書き、人が読むラベルの図を書き、言語グルーの emit に渡す CSDF ツールである。
各コマンドは1つの仕事だけをし、ユーザーはパイプでコマンドを組み合わせる。

| コマンド           | 入力                 | 出力                  | 仕事                             |
|:------------------:|:--------------------:|:---------------------:|:--------------------------------:|
| `csdfir`           | 図・合成木・内部表現 | 内部表現または図      | 内部表現を作り、書く             |
| `csdfirhints`      | 内部表現             | 内部表現              | 言語グルーで辺のヒントを計算する |
| `csdfirpromote`    | 内部表現             | 内部表現              | Promotion を行う                 |
| `csdfirparallel`   | 1つ以上の内部表現    | 内部表現              | 並行合成を行う                   |
| `csdfirhide`       | 内部表現             | 内部表現              | 隠蔽を行う                       |
| `csdfirrename`     | 内部表現             | 内部表現              | イベントとチャネルを改名する     |
| `csdfirswitch`     | 内部表現             | 内部表現              | 表現を1つ選ぶ                    |
| `csdfirsort`       | 内部表現             | 内部表現              | 宣言を決まった順に並べる         |
| `csdfirevents`     | 1つ以上の内部表現    | 名前の行              | イベントとチャネルの名前を挙げる |
| `csdfirtranstable` | 内部表現             | TSV                   | 状態遷移表を書く                 |
| `csdfirdecorate`   | 内部表現             | 描くための図          | ラベルを人が読む形に書く         |
| `csdfiremit`       | 内部表現             | emit が書いたファイル | 言語グルーの emit に渡す         |

```sh
csdfir A.puml | csdfirhints | csdfirpromote > a.json
csdfir B.puml | csdfirhints | csdfirpromote > b.json
csdfirparallel -sync coin,vend a.json b.json | csdfirhide -events vend | csdfiremit -lang-index 0 -out-dir model
csdfirparallel -sync coin,vend a.json b.json | csdfir -out-format csdf > ab.puml
csdfir A.puml | csdfirpromote | csdfirhide -events log | csdfirrename -map log,a_log > a2.json
csdfir A.puml | csdfirsort | csdfir -out-format csdf
csdfir A.puml | csdfirdecorate -out-lang ja | plantuml -pipe -tsvg > A.svg
csdfirevents -only-common a.json b.json | csdfirparallel -sync-tsv - a.json b.json
```


## コマンドの記述形式

コマンドは、[`GLUE_ja.md`](GLUE_ja.md#メソッドの記述形式) のグルーメソッドと同じく、[事前条件と事後条件（DbC）](GLOSSARY_ja.md#事前条件と事後条件dbc)で仕様を記述する。
どのコマンドも事前条件は真であり、どの入力についても停止し、出力を書くかエラーを返す。
そこで事後条件（DbC）だけを「出力」に記述する。
引数の読み方と終了ステータスは、[`COMMAND_LINE_ja.md`](COMMAND_LINE_ja.md) が定める。

コマンドが読む入力は、ファイルの引数の内容である。
内部表現は、`INTERNAL_REPRESENTATION_ja.md` の型 `IR` の JSON である。
どのコマンドも、次のときエラーを返す。

1. 入力が読めない。
2. 入力の内部表現が、型 `IR` の JSON でないか、[不変条件](INTERNAL_REPRESENTATION_ja.md#不変条件)を満たさない。
3. 入力の内部表現の `version` のメジャーバージョンに、コマンドが対応しない。
4. 出力の書き出しが失敗する。

コマンドは、出力の内部表現の `version` に、コマンドが書く内部表現の版を書く。


### 表現の番号

表現の番号とは、内部表現の `langs` の添字（0 始まり）である。
引数 `-lang-index` をもつコマンドは、読んだどの内部表現についても、`-lang-index` の番号の表現を使う。
コマンドは、読んだどの内部表現も表現を1つだけもつとき、省略した `-lang-index` を 0 とする。
コマンドは、次のときエラーを返す。

1. `-lang-index` を省略し、読んだ内部表現のどれかが2つ以上の表現をもつ。
2. `-lang-index` の番号が、読んだ内部表現のどれかの `langs` の添字の範囲外である。

条件1は、`CSDF-LANG` の言語名の並びを変えたとき、コマンドが気づかれずに別の言語の表現を使うのを防ぐためである。
言語名の番号は `jq` で求まる（例：`jq '.langs | index("python")' a.json`）。


## csdfir

csdfir は、図・[合成木](COMPOSITION_TREE_ja.md)・内部表現のどれかを読み、その値の内部表現を JSON または図として書く。


### 入力

csdfir は、入力の最初の空白でない文字が `{` のとき入力を JSON として読み、それ以外のとき図として読む。
csdfir は、JSON がトップレベルに `op` をもつオブジェクトのとき合成木として読み、それ以外のとき内部表現として読む。
合成木の式はどれも `op` をもち、内部表現の型 `IR` は `op` をもたないからである。

引数 `-out-format` は出力の形式であり、`json` か `csdf` である。
`-out-format` を与えないとき、出力の形式は `json` である。

csdfir が読む図とは、入力の図、合成木が参照する図、およびそれらが `!include` で取り込む局所の図である。
csdfir は、図の表現の言語名を、図の `CSDF-LANG` だけから読み、言語名を与える引数をもたない（[`ANNOTATION_ja.md`](ANNOTATION_ja.md#csdf-lang)）。
これは、表現の言語名を図の1か所で与えるためである。


### 出力

csdfir は、`-out-format` が `json` と `csdf` のどちらでもないとき、エラーを返す。
それ以外のとき、csdfir は、入力の値の内部表現を `-out-format` の形式で書く。
入力の値は、入力が図・合成木・内部表現のどれであるかによって、次の節で定める。


#### 図の値

csdfir は、図を構文解析し、意味解析する（[`SYNTAX_ja.md`](SYNTAX_ja.md)）。
csdfir は、次のときエラーを返す。

1. 図が構文として正しくない。
2. 図が意味解析の条件を満たさない。
3. `!include` のファイルが読めない。
4. `!include` で取り込む局所の図の `langs` が、取り込む図の `langs` と異なる。

csdfir は、図の各宣言を、内部表現の対応する値にする。
`langs` は、図の `CSDF-LANG` が宣言した言語名を宣言の順に並べたものである。
状態の `vars` は、その状態の状態変数を図に宣言した順に並べたものである。
辺の名前は、図に書いた辺の名前（`WRITTEN`）である（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#辺の名前)）。
ガード・事後条件と、イベントパターンのフィールドの `.`・`?`・`!` の後ろの文字列（`literal`・`free_ident`・`expr`）は、表現ごとに図に書いた文字列のままである。
型（`type`）の値は、`builtinType` の `tuple` を `TUPLE` に、`dict` を `DICT` に、`typeName` を `NAME` にした `Ty` であり、`TUPLE` と `DICT` の2つの被演算子は `typeOperand` の値である。
括弧で囲んだ `typeOperand` の値はその中の `type` の値であり、括弧で囲まない `typeOperand` の値はその文字列を `name` とする `NAME` である。
図が省略したガードと事後条件は、空の文字列にする。
csdfir は、各宣言の k 番目の表現の定義を、内部表現の表現ごとの値（`Repr`）の k 番目にする。
展開して書いた局所の図の宣言でも、k 番目の表現は囲む図の `CSDF-LANG` の k 番目の表現である。
したがって、演算のコマンドは、局所の図の文字列を、囲む図の表現の言語のグルーで parse する（[演算のコマンド](#演算のコマンド)）。
`name` は、図の題名（`diagramName`）であり、題名のない図では `undefined` である。
csdfir は、局所の図の題名を内部表現に書かない。
`raw` は、csdfir が読んだ図の文字列である。
辺の `declared_hints` は、図の `CSDF-HINT-READS` と `CSDF-HINT-WRITES` の宣言であり、辺の `hints` は、[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#辺のヒント) が定める値である。


#### 合成木の値

csdfir は、合成木の式を内部表現の上で評価し、その値を書く。

| 式                     | 値                                                                |
|:----------------------:|:-----------------------------------------------------------------:|
| `REFER`                | 参照した図を csdfir で読んだ内部表現を csdfirhints に与え、その出力を csdfirpromote に与えた出力 |
| `HIDE`                 | `proc` の値と `events` の名前を csdfirhide に与えた出力           |
| `RENAME`               | `proc` の値と `map` の組を csdfirrename に与えた出力              |
| `GENERALISED_PARALLEL` | `procs` の値と `sync` の名前を csdfirparallel に与えた出力        |

したがって、合成木の値は、合成木と同じ形に内部表現のコマンドをつないだパイプラインの出力に等しい。
`REFER` が csdfirpromote を使うのは、並行合成・隠蔽・改名が、Promotion を行っていない内部表現をエラーにするからである（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#合成)）。
csdfir は、合成木が [`COMPOSITION_TREE_ja.md`](COMPOSITION_TREE_ja.md) のエラーの条件を満たすとき、またはどれかの式のコマンドがエラーを返すとき、エラーを返す。


#### 内部表現の値

内部表現の値は、入力の内部表現である。
したがって、`csdfir -out-format csdf` は内部表現を図に書き、`csdfir` は図・合成木・内部表現を内部表現の JSON に書く。


#### -out-format json

`-out-format json` の出力は、値の内部表現の JSON である。


#### -out-format csdf

`-out-format csdf` の出力は、値の内部表現を書いた図である。

csdfir は、`-out-format` が `csdf` のとき、値の内部表現が、`promotes` の局所の内部表現（`LocalIR`）の中を含めて、次のどれかをもつならば、エラーを返す。

1. 型（`Ty`）の `NAME` のうち、`name` のどれかの文字列を型（`type`）として読んだ値が、その文字列を `name` とする `NAME` でないもの。
2. `start_edges` が空の局所の内部表現、または、値の内部表現と局所の内部表現のうち、ほかのものの状態と同じ状態 ID の状態。
3. 図の1行の中に書けない文字列：改行文字（LF と CR）を含む `Repr<string>` の文字列、イベントパターンの空の `literal`・`free_ident`・`expr` の文字列、および、`stateName` の引用符の間の文字列として導出できない、状態の `name`。
4. `;` を含む、イベントパターンの `literal`・`free_ident`・`expr` の文字列と、`guard`・`post`・`arg` の文字列。

条件1は、図の記法が、組み込み型の形をもつ言語の型の名前を書く構文をもたないからである。
条件2は、意味解析の条件4と条件9による（[`SYNTAX_ja.md`](SYNTAX_ja.md#意味解析)）。
条件3と条件4は、図が文字列を図の1行に書き、ラベルのイベントパターン・ガード・事後条件を `;` で区切るからである（[`SYNTAX_ja.md`](SYNTAX_ja.md#文法規則) の `edgeDecl`・`constrainDecl`）。
条件3と条件4は図の記法だけの制約なので、内部表現の不変条件でない。

それ以外のとき、csdfir は、値の内部表現の各値を図の対応する宣言にする。
csdfir は、`name` があるとき、`name` を `@startuml` の行に題名として書き、`name` がないとき、題名を書かない。
csdfir は、`langs` の言語名を並べた `CSDF-LANG` の行を書く（[`ANNOTATION_ja.md`](ANNOTATION_ja.md#csdf-lang)）。
`parent` をもつ状態は、`parent` の状態の宣言の本体に書く。
状態の `vars` は、並べた順に状態変数の宣言に書く。
`promotes` の各 promote は、その状態 ID の `<<promote>>` の複合状態と、その直後の promote の引数の宣言に書く（[`SYNTAX_ja.md`](SYNTAX_ja.md#文法規則) の `promoteDecl`）。
`ir` をもつ promote の `<<promote>>` の複合状態は、本体に `ir` の局所の図を展開して書き、`ir` をもたない promote の `<<promote>>` の複合状態は本体をもたない。
`syncs` は `sync` の注記（`syncNote`）に書き、promote の `constrains` は、その `<<promote>>` の複合状態に付けた `constrain` の注記（`constrainNote`）に書く。
`form` が `BIND` の `constrains` は、イベントパターンを `?` で書く。
局所の内部表現の各値は、展開して書いた本体の中に同じく書く。
辺の `declared_hints` は、辺の前の `CSDF-HINT-READS` と `CSDF-HINT-WRITES` の行に書く（[`ANNOTATION_ja.md`](ANNOTATION_ja.md)）。
csdfir は、辺の `hints` を図に書かない。
言語グルーが計算したヒントを宣言として書くと、図のガードや事後条件を後から書き換えたとき、宣言が誤りになりうるからである。
表現ごとの値（`Repr`）は、表現ごとに内部表現の文字列のまま書く。
ただし、ラベルの末尾の空の文字列のガードと事後条件は、区切りの `;` とともに書かない（[`SYNTAX_ja.md`](SYNTAX_ja.md#文法規則) の `edgeDecl` などはそれらを省略できる）。
`post` がどの表現でも空の文字列である開始の辺は、ラベルを書かない。
csdfir は、状態・チャネル・辺・promote・sync の宣言を、内部表現の JSON に現れる順に書く。
csdfir は、1つの図の本体の中で、書いた形（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#辺の名前) の `src`・`labels`・`dst`）が同じ辺を、最初の1本だけ書く。
書いた形が同じ辺は同じ遷移をもつので、1本だけ書いても図の意味は変わらない。
1本だけ書くのは、2本とも書くと、csdfir が読んで作る2本の辺の名前が同じになるからである（例：`c?x ; x > 0` と `c?y ; y > 0` の2本の辺をもつ図と `c!1` の辺をもつ図を `c` で同期した合成は、どちらの辺からも `c!1 ; 1 > 0` の辺を作る）。

`-out-format csdf` で書いた図を csdfir が読んで作る内部表現は、元の内部表現から書いた形が同じ辺の2本目以降を除いたものと、辺の名前・辺の一時的な ID・`hints`・`raw` を除いて等しい。
辺の名前は、書き出した図に書いた辺の名前（`WRITTEN`）になる。
ガードと事後条件の文字列は元の文字列のままなので、合成の演算が生成した節は、演算のコマンドの出力と同じく、次の parse の結果の `opaque` の中身になる。


## 事後条件の理論

演算のコマンドと csdfirswitch の事後条件を、Isabelle の理論として次に定める。
理論は、内部表現の JSON を、`langs` と、表現ごとの文字列の内部表現（`text_ir`）のリストで表す。
`text_ir` は、[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#合成) の理論の内部表現の、IST の位置に表現の文字列をもつものである。
言語グルーの parse と render は、理論の locale `ir_commands` の引数である。
この理論は [`validation/common/infinite/IR_Commands_Spec.thy`](validation/common/infinite/IR_Commands_Spec.thy) の[表記](GLOSSARY_ja.md#理論の表記)であり、Isabelle でビルドできる。

```isabelle
theory IR_Commands_Spec imports IR_Ops_Spec begin

(* 表現の文字列の内部表現：ガード・事後条件・リテラル・送る値の式・constrain の値の位置に、その表現の文字列をもつ。 *)
type_synonym text_ir = "string ir_t"

(* 内部表現の JSON（型 IR）：言語名のリスト langs と、表現ごとの文字列の内部表現のリスト。
   表現 i の文字列の内部表現は、JSON の各 Repr の i 番目の要素からなる。
   JSON の version・name・辺の一時的な ID・declared_hints・raw は、ここに現れない。 *)
record json_ir =
  json_langs :: "string list"
  json_reprs :: "text_ir list"

(* csdfirswitch：番号 i の表現だけをもつ内部表現。言語グルーを使わない。 *)
definition csdfirswitch :: "nat ⇒ json_ir ⇒ json_ir result" where
  "csdfirswitch i M = (if i < length (json_langs M) then Ok ⦇json_langs = [json_langs M ! i], json_reprs = [json_reprs M ! i]⦈
     else Err ''the index is out of the representations'')"

(* 演算のコマンド。parse l は、言語 l のグルーの parse を、文字列の内部表現の各文字列に、
   文字列が指しうる名前（INTERNAL_REPRESENTATION_ja.md）を与えて施した内部表現を返し、
   どれかの文字列に {"ok": false} を返すとき None を返す。
   render l は、言語 l のグルーの render を、内部表現の各 IST に施した文字列の内部表現を返す。 *)
locale ir_commands =
  fixes parse  :: "string ⇒ text_ir ⇒ ir option"
    and render :: "string ⇒ ir ⇒ text_ir"
begin

(* 表現 i ごとに、各内部表現の表現 i の文字列の内部表現を言語 l で parse し、関数 f を施し、言語 l で render する。
   出力は、その値を表現の順に並べたものである。 *)
definition each_repr :: "(ir list ⇒ ir result) ⇒ string ⇒ text_ir list ⇒ text_ir option" where
  "each_repr f l ts = (case those (map (parse l) ts) of
     None ⇒ None
   | Some ms ⇒ (case f ms of Ok m ⇒ Some (render l m) | Err e ⇒ None))"

definition run :: "(ir list ⇒ ir result) ⇒ json_ir list ⇒ json_ir result" where
  "run f Ms = (case Ms of [] ⇒ Err ''no IR''
   | M # _ ⇒ if ∃N ∈ set Ms. json_langs N ≠ json_langs M then Err ''the IRs disagree on the langs''
     else (case those (map (λ(i, l). each_repr f l (map (λN. json_reprs N ! i) Ms)) (zip [0..<length (json_langs M)] (json_langs M))) of
       Some rs ⇒ Ok ⦇json_langs = json_langs M, json_reprs = rs⦈
     | None ⇒ Err ''a representation fails to parse, to compose or to render''))"

definition csdfirpromote :: "json_ir ⇒ json_ir result" where
  "csdfirpromote M = run (λms. promote (hd ms)) [M]"

definition csdfirhide :: "chan_name list ⇒ json_ir ⇒ json_ir result" where
  "csdfirhide H M = run (λms. hide H (hd ms)) [M]"

definition csdfirrename :: "(chan_name × chan_name) list ⇒ json_ir ⇒ json_ir result" where
  "csdfirrename R M = run (λms. rename_events R (hd ms)) [M]"

definition csdfirparallel :: "chan_name list ⇒ json_ir list ⇒ json_ir result" where
  "csdfirparallel S Ms = run (λms. parallels S (hd ms) (tl ms)) Ms"

end

end
```


## csdfirhints

csdfirhints は、内部表現の辺ごとに、言語グルーで辺のヒントを計算し、内部表現に書く。


### 入力

csdfirhints は、内部表現を読む。


### 出力

csdfirhints は、`langs` の言語のうち、言語グルーが hints をサポートする言語の表現ごとに、内部表現の `edges` の辺（`promotes` の局所の内部表現の中を含む）を、その言語グルーの hints（[`GLUE_ja.md`](GLUE_ja.md#hints)）に与える。
csdfirhints は、`langs` のどれかの言語のグルーが起動できないか、エラーを返すとき、エラーを返す。

それ以外のとき、出力の内部表現は、入力の内部表現の `hints` のうち、hints に与えた表現の値を、言語グルーの計算結果を宣言で上書きしたもの（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#辺のヒント)）に置き換えたものである。
hints をサポートしない言語グルーの表現の `hints` は、変えない。

ユーザーは、csdfirhints を合成の前に使う。
演算が生成した辺の事後条件は、組み込み関数（`putvars` など）を含み、言語グルーが、辺が読み書きする状態変数をそこから絞れるとは限らないからである。
演算は、生成した辺のヒントを、合成の前に計算したヒントから作る。
csdfirhints を使わないときも、宣言が正しければ、内部表現のヒントは正しい。
ただし、宣言のない辺のヒントはすべての状態変数を含むので、ドライバーは、探索する状態をほとんど減らせない。


## 演算のコマンド

演算のコマンドとは、内部表現に合成の演算を行う csdfirpromote・csdfirparallel・csdfirhide・csdfirrename である。


### 入力

| コマンド         | 入力              | 名前の列の引数                                          | 適用する関数                              |
|:----------------:|:-----------------:|:-------------------------------------------------------:|:-----------------------------------------:|
| `csdfirpromote`  | 内部表現          | なし                                                    | `promote`                                 |
| `csdfirparallel` | 1つ以上の内部表現 | `-sync`・`-sync-tsv`：同期するイベントの名前            | `parallels`（名前、内部表現を並べた順）   |
| `csdfirhide`     | 内部表現          | `-events`・`-events-tsv`：隠すイベントの名前            | `hide`（名前）                            |
| `csdfirrename`   | 内部表現          | `-map`・`-map-tsv`：古い名前（列 `from`）と新しい名前（列 `to`）の組 | `rename_events`（組を並べた順） |

[名前の列の引数](COMMAND_LINE_ja.md#名前の列の引数)の規約により、`-sync` と `-sync-tsv` を省略した csdfirparallel は何も同期せず、`-events` と `-events-tsv` を省略した csdfirhide は何も隠さず、`-map` と `-map-tsv` を省略した csdfirrename は何も変えない。


### 出力

演算のコマンドは、内部表現の表現ごとに、[文字列が指しうる名前](INTERNAL_REPRESENTATION_ja.md#文字列が指しうる名前)の表の文字列を、その表現の言語グルーの parse で IST にする。
演算のコマンドは、parse のリクエストの各文字列の `recv_vars`・`pre_state_vars`・`post_state_vars` を、表がその文字列に定める受信変数・事前の状態変数・事後の状態変数（無限モード）の名前にする（[`GLUE_ja.md`](GLUE_ja.md#parse)）。
有限モードの事後条件はどの事後の状態変数も指さないので、有限モードの言語グルーの parse が返す IST は `post_state_vars` によらない。
演算のコマンドは、関数の値の IST を、その表現の言語グルーの render で文字列にする。
演算のコマンドは、次のときエラーを返す。

1. `langs` のどれかの言語のグルーが、parse または render をサポートしない（[`GLUE_ja.md`](GLUE_ja.md#グルーメソッド)）。
2. 言語グルーがエラーを返す。
3. 理論のコマンドの関数（`csdfirpromote`・`csdfirparallel`・`csdfirhide`・`csdfirrename`）が `Err` を返す。例えば、`-sync` の名前がどの入力の内部表現にもないとき、`-events` の名前が入力の内部表現にないとき、`-map` の古い名前が入力の内部表現にないとき、改名できない[名前の捕獲](INTERNAL_REPRESENTATION_ja.md#名前の捕獲)があるときである。

それ以外のとき、出力の内部表現は、理論のコマンドの関数が返す `Ok` の値である。
出力の辺の `declared_hints` は、[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#辺のヒント) が定める値である。
出力の `raw` は空の文字列である。
演算の出力に対応する図の文字列はないからである。

出力の `name` は、入力の内部表現の `name` から次のように決まる。

1. 入力の内部表現が1つのとき、出力の `name` は、入力の `name` である。
2. 入力の内部表現が2つ以上あり、どの入力も `name` をもつとき、出力の `name` は、`parallel_` の後に、入力の `name` を並べた順に `_with_` で区切って並べた文字列である（例：`SPEC` と `ENV` の並行合成では `parallel_SPEC_with_ENV`）。
3. それ以外のとき、出力の `name` は `undefined` である。

演算のコマンドの出力のガードと事後条件は、関数が生成した IST の節を render が書いた文字列を含みうる。
次のコマンドはその文字列を parse するので、生成した節は parse の結果の `opaque` の中身になる（[`INNER_SYNTAX_TREE_ja.md`](INNER_SYNTAX_TREE_ja.md)）。


## csdfirswitch

csdfirswitch は、引数 `-lang-index` の[番号](#表現の番号)の表現だけをもつ内部表現を書く。


### 入力

csdfirswitch は、内部表現を読む。


### 出力

csdfirswitch は、理論の関数 `csdfirswitch` が `Err` を返すとき、エラーを返す。
それ以外のとき、出力の内部表現は、`csdfirswitch` が返す `Ok` の値であり、出力の `name` は入力の `name` であり、出力の `raw` は空の文字列である。
したがって、出力の辺の名前は入力の辺の名前のままである。
辺の名前を変えないのは、表現どうしの差分テスト（[`DRIVER_ja.md`](DRIVER_ja.md)）が、異なる表現から作ったモデルの辺を辺の名前で対応づけるからである。
出力の辺の `declared_hints` は、入力の辺の `declared_hints` である。


## csdfirsort

csdfirsort は、内部表現の宣言を決まった順に並べた内部表現を書く。
図の差分を、並べ方と書き方の違いによらずに見るために用いる（例：`csdfir A.puml | csdfirsort | csdfir -out-format csdf` を git の `textconv` にする）。


### 入力

csdfirsort は、内部表現を読む。


### 出力

csdfirsort の出力の内部表現は、入力の内部表現の、`promotes` の局所の内部表現の中を含めて、次の値を並べ替えたものである。

1. `states` と `promotes` は、状態 ID の順に並ぶ。
2. `channels` は、チャネルの名前の順に並ぶ。
3. `edges` は、`src`・`dst`・辺の名前の文字列の組の順に並ぶ。
4. `start_edges` は、`dst`・辺の名前の文字列の組の順に並び、`end_edges` は、`src`・辺の名前の文字列の組の順に並ぶ。
5. `syncs` は、`channel` の順に並ぶ。

辺の名前の文字列は、[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#辺の名前) が定める、モデルの辺命名子が返す文字列である。
文字列は[文字列の順](GLOSSARY_ja.md#文字列の順)で比べ、組は要素の順に辞書式に比べる。
内部表現とその局所の内部表現のすべての辺の名前は互いに異なるので（[不変条件](INTERNAL_REPRESENTATION_ja.md#不変条件)の条件5）、辺の順は1つに決まる。
状態の `vars`、promote の `constrains`、および sync の `dicts` は並べ替えない。
`vars` の順は積の状態の状態変数の順を決め（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#型)）、`dicts` の順は sync の意味を決めるからである。
出力の `name` と `raw` は、入力の `name` と `raw` である。


## csdfirevents

csdfirevents は、内部表現の辺のイベントパターンのうちフィールドをもたないイベントの名前とチャネルの名前を、見出し付きの TSV で書く。
書く TSV は、[名前の列の引数](COMMAND_LINE_ja.md#名前の列の引数)の `-sync-tsv`・`-events-tsv`・`-output-events-tsv` が受け取る TSV である。


### 入力

csdfirevents は、1つ以上の内部表現を読む。
引数 `-only-common` を与えたとき、csdfirevents はすべての内部表現がもつ名前だけを書く。


### 出力

内部表現の名前とは、内部表現とその局所の内部表現のどれかの辺のイベントパターンに、関数 `pattern_name`（[合成](INTERNAL_REPRESENTATION_ja.md#合成)）が返す名前である。
csdfirevents は、列 `event` だけをもつ[見出し付きの TSV](COMMAND_LINE_ja.md#見出し付きの-tsv) を標準出力に書く。
行は、`-only-common` を与えないときどれかの内部表現の名前を、与えたときすべての内部表現の名前を、[文字列の順](GLOSSARY_ja.md#文字列の順)に、重複なく、1行に1つ並べたものである。


## csdfirtranstable

csdfirtranstable は、内部表現の状態遷移表を TSV で書く。
状態遷移表は、状態ごとに、どのイベントパターンの辺がどのガードでどの状態に移るかを並べ、状態がどのイベントパターンの辺をもたないか（拒否するか）を見るのに用いる。
csdfirtranstable はガードを評価せず、到達する状態に絞らないので、どの言語の表現（自然言語の表現を含む）にも使える。


### 入力

csdfirtranstable は、内部表現を読む。
引数 `-lang-index` は[表現の番号](#表現の番号)である。
csdfirtranstable は、`promotes` が空でない内部表現にエラーを返す（Promotion を行ってから与える）。


### 出力

csdfirtranstable は、[RFC 4180](https://www.rfc-editor.org/rfc/rfc4180) の CSV の区切りをタブにした TSV を書く（改行・タブ・二重引用符を含むセルは二重引用符で囲み、中の二重引用符を2つ重ねる）。
1行目は見出しであり、列は、`state`（状態 ID）、`name`（状態の `name`）、イベントパターンの列、`✓` の列の順である。
イベントパターンの列は、`edges` の辺のイベントパターンを `-lang-index` 番目の表現で書いた文字列ごとに1つあり、その文字列を見出しとし、見出しの[文字列の順](GLOSSARY_ja.md#文字列の順)に並ぶ。
イベントパターンを書いた文字列は、`csdfir -out-format csdf` がラベルに書くイベントパターンの文字列である。
`✓` の列は、`end_edges` が空でないときだけある。
2行目以降は、`states` の状態ごとに `states` の順に1行である。
状態 `s` の行のイベントパターン `p` の列のセルは、遷移元の状態 ID が `s` でイベントパターンが `p` の辺ごとに、`[ガード] → 遷移先の状態 ID` の行を `edges` の順に改行で区切って並べたものである。
ガードは `-lang-index` 番目の表現の文字列であり、空のときは `[ガード] ` を書かない。
同じ行は1回だけ書く。
`✓` の列のセルは、遷移元の状態 ID が `s` の終端の辺があるとき `✓` であり、ないとき空である。
空のセルは、状態がその列のイベントパターンの辺をもたないことを表す。

## csdfirdecorate

csdfirdecorate は、内部表現の図の各辺のラベルを、イベント・条件・変化・保つ変数の行に分けて人が読む形にした図を書く。
出力のラベルは図の記法のラベルでないので、出力は描くためだけに用いる。


### 入力

csdfirdecorate は、内部表現を読む。
引数 `-lang-index` は[表現の番号](#表現の番号)である。
引数 `-out-lang` は見出しの自然言語の名前（[言語名](GLOSSARY_ja.md#言語名)）であり、与えないとき `en` である。
csdfirdecorate は、`promotes` が空でない内部表現にエラーを返す（Promotion を行ってから与える）。


### 出力

csdfirdecorate は、`-lang-index` の番号の表現の言語グルーの parse で、内部表現のガードと事後条件の文字列を IST にする。
csdfirdecorate は、parse のリクエストの各文字列の `recv_vars`・`pre_state_vars`・`post_state_vars` を、[演算のコマンド](#演算のコマンド)と同じく、[文字列が指しうる名前](INTERNAL_REPRESENTATION_ja.md#文字列が指しうる名前)の表がその文字列に定める名前にする。
csdfirdecorate は、次のときエラーを返す。

1. `-out-lang` が `en` と `ja` のどちらでもない。
2. 言語グルーが、parse または render をサポートしないか、エラーを返す。
3. parse が、どれかの文字列に `{"ok": false}` を返す。
4. 内部表現が、`-out-format csdf` のエラーの条件1から条件3のどれかに当たる。

条件4が `-out-format csdf` の条件4（`;` を含む文字列）を含まないのは、飾ったラベルが `;` でイベントパターン・ガード・事後条件を区切らないからである。
それ以外のとき、csdfirdecorate の出力は、`-lang-index` の番号の表現だけにした内部表現（csdfirswitch の出力）を `csdfir -out-format csdf` で書いた図の、各ラベルを飾ったラベルに替えたものである。
ここでラベルとは、辺・開始の辺・終端の辺の宣言の行の ` : ` の後の文字列であり、表現の名前を含む。
飾ったラベルは、次の行を、この順に PlantUML の改行 `\n` でつないだものである。

1. イベントの行：辺がイベントパターンをもつとき、イベントパターンを `csdfir -out-format csdf` がラベルに書く文字列。
2. 条件の行：ガードの IST の項ごとに1行であり、項を言語グルーの render で書いた文字列。
3. 変化の行：事後条件の IST の項のうち `keepvars` でない項ごとに1行であり、項を言語グルーの render で書いた文字列。
4. 保つ変数の行：事後条件の IST の項に `keepvars` があるとき1行であり、それらの `var_name` を項の順に `, ` で区切って並べた文字列。

IST の項とは、IST が `conjunction` か `conjoin` のときその被演算子であり、それ以外のとき IST 自身である。
各行は、`-out-lang` に応じた次の見出しで始まる。

| 行             | `en`      | `ja`         |
|:--------------:|:---------:|:------------:|
| イベントの行   | `event: ` | `イベント：` |
| 条件の行       | `if: `    | `条件：`     |
| 変化の行       | `then: `  | `変化：`     |
| 保つ変数の行   | `keeps: ` | `保つ：`     |

演算のコマンドが生成した節（`renamevars`・`putvars`・`removevars` など）は parse の結果の `opaque` の中身なので（[演算のコマンド](#演算のコマンド)）、その節は、その節を含む項の行に、render が書いた文字列のまま現れる。


## csdfiremit

csdfiremit は、引数 `-lang-index` の番号の表現の言語グルーを起動し（[`GLUE_ja.md`](GLUE_ja.md#名前)）、1つ以上の内部表現を emit に渡す。
2つのモデルを比べるドライバー（例：[トレース詳細化証明課題ドライバー](DRIVER_ja.md#トレース詳細化証明課題ドライバー)）に渡すモデルは、1回の csdfiremit で生成する。


### 入力

csdfiremit は、1つ以上の内部表現を読む。
引数 `-lang-index` は[表現の番号](#表現の番号)であり、読むすべての内部表現に共通である。
内部表現ごとに違う番号の表現を使うとき、ユーザーは、先に csdfirswitch で内部表現ごとに表現を1つ選ぶ。
csdfiremit は、内部表現を並べた順に、内部表現を `ir`、`-lang-index` の番号を `lang_index` とする emit のリクエストの `models` の要素を作る。
csdfiremit は、引数 `-out-dir` のパスを emit のリクエストの `out_dir` にする。


### 出力

csdfiremit は、次のときエラーを返す。

1. 言語グルーが起動できないか、emit をサポートしない。
2. emit がエラーを返す。
3. `-lang-index` の番号の表現の言語名が、すべての内部表現で等しくない。

条件3は、csdfiremit が、起動する1つの言語グルーを `-lang-index` の番号の表現の言語で決めるからである。
それ以外のとき、csdfiremit は、emit のレスポンスの `files` を1行に1つ標準出力に書く。
