# CSPm のコマンド

CSPm は、FDR が読む機械可読な CSP である。
CSPm のコマンドとは、CSPm のスクリプトを読む cspmparse と cspmcsdf である。
cspmparse はスクリプトの構文木を書き、cspmcsdf はスクリプトのプロセスの[内部表現](INTERNAL_REPRESENTATION_ja.md)を書く。
コマンドの記述形式は [`IR_COMMANDS_ja.md`](IR_COMMANDS_ja.md#コマンドの記述形式) と同じである。

```sh
cspmparse vending_machine.csp
cspmcsdf -langs isabelle -process SYS vending_machine.csp | csdfir -format csdf > SYS.puml
```


## 文法

どちらのコマンドも、CSPm のうち値をもたない断片を読む。
断片は次の文法規則の `script` である。

```abnf
script     = *decl
decl       = "channel" name *("," name)
           / name "=" expr                      ; プロセスまたはイベントの集合の定義
           / "assert" expr ("[T=" / "[F=" / "[FD=") expr
expr       = "STOP" / "SKIP" / name / "(" expr ")"
           / name "->" expr                     ; 接頭
           / expr "[]" expr / expr "|~|" expr / expr ";" expr
           / expr "[|" expr "|]" expr           ; インターフェース並行合成
           / expr "[" expr "||" expr "]" expr   ; アルファベット並行合成
           / expr "|||" expr / expr "\" expr
           / expr "[[" name "<-" name *("," name "<-" name) "]]"
           / "{" [name *("," name)] "}" / "{|" name *("," name) "|}"
name       = ALPHA *(ALPHA / DIGIT / "_") *"'"
```

コメントは、`--` から行末まで、および `{-` から `-}` までである。
空白とコメントは字句の区切りであり、意味をもたない。
式は、どの演算子も続けられない位置で終わる。

演算子の結合の強さと結合性は FDR と同じであり、強い順に次の表のとおりである。

| 演算子                    | 結合性                         |
|:-------------------------:|:------------------------------:|
| `[[ <- ]]`                | 後置                           |
| `->`                      | 右                             |
| `;`                       | 左                             |
| `[]`                      | 左                             |
| `\|~\|`                   | 左                             |
| `[\| \|]`・`[ \|\| ]`     | なし（2つ目は括弧で囲む）      |
| `\|\|\|`                  | 左                             |
| `\`                       | 左                             |

文法規則の `script` に当たらない入力は構文エラーである。
したがって、値をもつチャネル（`channel c : {0..1}`）、値をもつイベント（`c.1`）、プロセスの引数、および CSPm の関数型言語の部分（`if`・`let`・数・列）は構文エラーである。


## cspmparse

cspmparse は、スクリプトを読み、その構文木を JSON で書く。


### 入力

cspmparse は、CSPm のスクリプトを読む。


### 出力

cspmparse は、スクリプトが構文エラーのとき、エラーを返す。
それ以外のとき、cspmparse は、次の型 `Script` の JSON を書く。

```typescript
type Script = {"decls": Decl[]}; // 書かれた順

type Ident = {"line": number; "col": number; "name": string}; // 行と列は 1 始まりであり、列は符号位置で数える

type Decl = {"type": "CHANNEL"; "line": number; "col": number; "names": Ident[]}
          | {"type": "DEFINITION"; "line": number; "col": number; "name": Ident; "body": Expr}
          | {"type": "ASSERT"; "line": number; "col": number; "spec": Expr; "model": "T" | "F" | "FD"; "impl": Expr};

type Expr = {"line": number; "col": number} & (
    {"type": "STOP"} | {"type": "SKIP"}
  | {"type": "NAME"; "name": string}
  | {"type": "PAREN"; "expr": Expr}
  | {"type": "PREFIX"; "event": Ident; "proc": Expr}
  | {"type": "EXTERNAL_CHOICE" | "INTERNAL_CHOICE" | "SEQUENTIAL" | "INTERLEAVE"; "left": Expr; "right": Expr}
  | {"type": "GEN_PARALLEL"; "left": Expr; "sync": Expr; "right": Expr}
  | {"type": "ALPHA_PARALLEL"; "left": Expr; "alpha_left": Expr; "alpha_right": Expr; "right": Expr}
  | {"type": "HIDE"; "proc": Expr; "set": Expr}
  | {"type": "RENAME"; "proc": Expr; "pairs": {"from": Ident; "to": Ident}[]} // 書かれた順
  | {"type": "SET"; "closure": boolean; "events": Ident[]}); // closure は {| |} のとき true
```

`line` と `col` は、宣言と式の最初の字句の位置である。
cspmparse は、名前を解決せず、式がプロセスかイベントの集合かを判定せず、`assert` を検査しない。


## cspmcsdf

cspmcsdf は、スクリプトの1つのプロセスを CSP の操作的意味論で探索し、その状態遷移を内部表現で書く。
CSPm で書いた仕様を図と詳細化で比べることと、文献のプロセスの図を作ることに用いる。


### 入力

cspmcsdf は、CSPm のスクリプトを読む。
引数 `-process` は、探索するプロセスの名前である。
引数 `-langs` は、出力の内部表現の `langs` にする言語名のリストであり、言語名をコンマで区切って並べる。
引数 `-max-states` は、状態の数の上限であり、与えないとき 10000 である。


### 出力

cspmcsdf は、次のときエラーを返す。

1. スクリプトが構文エラーである。
2. スクリプトが、`-process` の名前を定義しない。
3. 探索が、定義のない名前、またはイベントの集合でない式をプロセスとして展開する。
4. 探索が、イベントを起こす前に自身に展開する名前（ガードのない再帰。例：`P = P [] a -> STOP`）を展開する。
5. スクリプトのチャネルの名前が、`tau` であるか、`'` を含むか、図の `name`（[`SYNTAX_ja.md`](SYNTAX_ja.md#文法規則)）でない。
6. 探索が到達する状態の数が `-max-states` を超える。
7. `-langs` が与えられないか、空である。

条件5は、内部表現のイベントの名前が図に書ける名前であり、`tau` が内部イベントだからである。

それ以外のとき、cspmcsdf は、次の内部表現の JSON を書く。
探索は、Roscoe の *The Theory and Practice of Concurrency* の CSP の操作的意味論の発火規則に従い、状態はプロセスの項である。

1. `langs` は `-langs` の言語名を並べた順のリストである。
2. 状態は、`-process` の名前の項から幅優先探索で到達する項であり、到達した順に状態 ID `s0`・`s1`・…をもつ。
3. 状態の `name` は、その項を CSPm で、演算子に要る括弧だけを付けて書いた文字列であり、`s0` の `name` は `-process` の名前である。
4. 状態は状態変数をもたない。
5. `start_edge` の `dst` は `s0` である。
6. 項の可視のイベント `a` による遷移は、イベント `{"type": "EVENT", "name": a}` の辺であり、τ による遷移は、元のイベントをもたない `TAU` のイベントの辺である。
7. ほかの遷移をもたない項の ✓ による遷移は、その項の状態の終端の辺である。
8. ほかの遷移をもつ項の ✓ による遷移は、`SKIP` の項の状態への τ の辺と、`SKIP` の項の状態の終端の辺である。
9. 1つの状態から出る辺は、可視のイベント・τ・✓ の順に、同じ種類では遷移先の状態の項の文字列の順に並ぶ。
10. どの `Repr` の文字列も空の文字列であり、辺はヒントをもたない。
11. `promotes` と `syncs` は空であり、`raw` は空の文字列である。
12. 辺の名前は、出力を `csdfir -format csdf` で書いた図を csdfir が読んで作る辺の名前に等しい。

条件7と条件8は、図の終端の辺が出る状態からほかの辺は出ないからである（[`SYNTAX_ja.md`](SYNTAX_ja.md#意味解析) の条件1）。
出力のモデルは、`-process` のプロセスと同じトレースと安定失敗をもつ。
条件10の空の文字列は、ガードでは真であり、状態変数のない状態の事後条件では真である（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#文字列が指しうる名前)）。
したがって、出力はどの言語の表現でも同じ意味をもち、`-langs` はどの言語名のリストでもよい。
