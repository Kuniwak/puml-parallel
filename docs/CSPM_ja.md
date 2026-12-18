# CSPm のコマンド

CSPm は、FDR が読む機械可読な CSP である。
CSPm のコマンドとは、CSPm のスクリプトを読む csdfcspmparse と csdfcspmir である。
csdfcspmparse はスクリプトの構文木を書き、csdfcspmir はスクリプトのプロセスの[内部表現](INTERNAL_REPRESENTATION_ja.md)を書く。
コマンドの記述形式は [`IR_COMMANDS_ja.md`](IR_COMMANDS_ja.md#コマンドの記述形式) と同じである。

```sh
csdfcspmparse vending_machine.csp
csdfcspmir -langs isabelle -process SYS vending_machine.csp | csdfir -format csdf > SYS.puml
csdfcspmir -langs isabelle -process 'COUNT(3)' counter.csp | csdfir -format csdf > COUNT3.puml
csdfcspmir -langs isabelle,python -int-type int,int -process BUF buffer.csp | csdfir -format csdf > BUF.puml
```


## 文法

どちらのコマンドも、CSPm の断片を読む。
断片は次の文法規則の `script` である。

```abnf
script     = *decl
decl       = "channel" name *("," name) [":" "{" expr ".." expr "}"] ; 型をもつチャネル。型は整数の範囲
           / name ["(" name *("," name) ")"] "=" expr ; プロセス・イベントの集合・値の定義。括弧の中は引数
           / "assert" expr ("[T=" / "[F=" / "[FD=") expr
expr       = "STOP" / "SKIP" / name / "(" expr ")"
           / name "(" expr *("," expr) ")"      ; 引数をもつ定義の適用
           / name [field] "->" expr             ; 接頭
           / expr "&" expr                      ; ガード
           / expr "[]" expr / expr "|~|" expr / expr ";" expr
           / expr "[|" expr "|]" expr           ; 一般化並行合成
           / expr "[" expr "||" expr "]" expr   ; アルファベット並行合成
           / expr "|||" expr / expr "\" expr
           / expr "[[" name "<-" name *("," name "<-" name) "]]"
           / "{" [name *("," name)] "}" / "{|" name *("," name) "|}"
           / number / "true" / "false"
           / "-" expr / expr ("*" / "/" / "%") expr / expr ("+" / "-") expr
           / expr ("==" / "!=" / "<" / "<=" / ">" / ">=") expr
           / "not" expr / expr "and" expr / expr "or" expr
           / "if" expr "then" expr "else" expr
field      = "!" value / "?" name / "$" name  ; 送信フィールド・受信フィールド・非決定的受信フィールド
value      = number / "true" / "false" / name / name "(" expr *("," expr) ")" / "(" expr ")"
name       = ALPHA *(ALPHA / DIGIT / "_") *"'" ; if・then・else・not・and・or・true・false 以外
number     = 1*DIGIT
```

コメントは、`--` から行末まで、および `{-` から `-}` までである。
空白とコメントは字句の区切りであり、意味をもたない。
式は、どの演算子も続けられない位置で終わる。

演算子の結合の強さと結合性は、強い順に次の表のとおりである。
表は、[FDR の手引きの Binding Strength](https://cocotec.io/fdr/manual/cspm/syntax.html) の表から、断片がもつ演算子を同じ順に抜き出したものである。
FDR の表にない演算子のうち、適用は括弧と同じ行に、単項の `-` は `*` のすぐ上の行に置く。
フィールドは表の演算子でなく、送信フィールドの式は文法規則の `value` である（例：`c!x + 1 -> P` は構文エラーであり、`c!(x + 1) -> P` と書く）。
結合性が「なし」の演算子を括弧なしに2つ続けた式は、構文エラーである（例：`a < b < c`、`P [| X |] Q [| Y |] R`）。

| 演算子                                   | 結合性 |
|:----------------------------------------:|:------:|
| 括弧 `(e)`・適用 `name(…)`・`[[ <- ]]`   | 後置   |
| 単項の `-`                               | 前置   |
| `*`・`/`・`%`                            | 左     |
| `+`・`-`                                 | 左     |
| `<`・`<=`・`>`・`>=`・`==`・`!=`         | なし   |
| `not`                                    | 前置   |
| `and`                                    | 左     |
| `or`                                     | 左     |
| `&`・`->`                                | 右     |
| `;`                                      | 左     |
| `[]`                                     | 左     |
| `\|~\|`                                  | 左     |
| `[\| \|]`・`[ \|\| ]`                    | なし   |
| `\|\|\|`                                 | 左     |
| `\`                                      | 左     |
| `if then else`                           | 前置   |

`if then else` は最も弱いので、`else` の式は右へ最も長く続く（例：`if b then P else Q [] R` は `if b then P else (Q [] R)` である）。

文法規則の `script` に当たらない入力は構文エラーである。
したがって、`.` のフィールド（`c.1 -> P`）、2つ以上のフィールド（`c?x!y`）、整数の範囲でないチャネルの型（`channel c : Bool`）、集合の中のフィールドをもつイベント（`{c.1}`）、および上の規則にない CSPm の関数型言語の部分（`let`・列・集合の内包・ラムダ式・パターンによる定義）は構文エラーである。


## csdfcspmparse

csdfcspmparse は、スクリプトを読み、その構文木を JSON で書く。


### 入力

csdfcspmparse は、CSPm のスクリプトを読む。


### 出力

csdfcspmparse は、スクリプトが構文エラーのとき、エラーを返す。
それ以外のとき、csdfcspmparse は、次の型 `Script` の JSON を書く。

```typescript
type Script = {"decls": Decl[]}; // 書かれた順

type Ident = {"line": number; "col": number; "name": string}; // 行と列は 1 始まりであり、列は符号位置で数える

type Decl = {"type": "CHANNEL"; "line": number; "col": number; "names": Ident[]; "range": {"low": Expr; "high": Expr} | undefined} // range は型 {low..high}
          | {"type": "DEFINITION"; "line": number; "col": number; "name": Ident; "params": Ident[]; "body": Expr} // params は書かれた順であり、括弧のないとき空
          | {"type": "ASSERT"; "line": number; "col": number; "spec": Expr; "model": "T" | "F" | "FD"; "impl": Expr};

type Expr = {"line": number; "col": number} & (
    {"type": "STOP"} | {"type": "SKIP"}
  | {"type": "NAME"; "name": string}
  | {"type": "PAREN"; "expr": Expr}
  | {"type": "APPLY"; "name": Ident; "args": Expr[]} // 書かれた順
  | {"type": "GUARD"; "cond": Expr; "proc": Expr}
  | {"type": "IF"; "cond": Expr; "then": Expr; "else": Expr}
  | {"type": "INT"; "value": number} | {"type": "BOOL"; "value": boolean}
  | {"type": "NEG" | "NOT"; "expr": Expr}
  | {"type": "ADD" | "SUB" | "MUL" | "DIV" | "MOD" | "EQ" | "NE" | "LT" | "LE" | "GT" | "GE" | "AND" | "OR"; "left": Expr; "right": Expr}
  | {"type": "PREFIX"; "event": Ident; "field": Field | undefined; "proc": Expr}
  | {"type": "EXTERNAL_CHOICE" | "INTERNAL_CHOICE" | "SEQUENTIAL" | "INTERLEAVE"; "left": Expr; "right": Expr}
  | {"type": "GEN_PARALLEL"; "left": Expr; "sync": Expr; "right": Expr}
  | {"type": "ALPHA_PARALLEL"; "left": Expr; "alpha_left": Expr; "alpha_right": Expr; "right": Expr}
  | {"type": "HIDE"; "proc": Expr; "set": Expr}
  | {"type": "RENAME"; "proc": Expr; "pairs": {"from": Ident; "to": Ident}[]} // 書かれた順
  | {"type": "SET"; "closure": boolean; "events": Ident[]}); // closure は {| |} のとき true

type Field = {"type": "SEND"; "expr": Expr} | {"type": "RECEIVE" | "NONDET_RECEIVE"; "name": Ident};
```

`line` と `col` は、宣言と式の最初の字句の位置である。
csdfcspmparse は、名前を解決せず、式がプロセスかイベントの集合かを判定せず、`assert` を検査しない。


## csdfcspmir

csdfcspmir は、スクリプトの1つのプロセスを CSP の操作的意味論で探索し、その状態遷移を内部表現で書く。
csdfcspmir は、次のことに用いる。

- 安全性（起きてはならないイベントの列）と活性（拒んではならないイベント）の性質を CSPm で短く書き、図がその性質を詳細化で満たすかを、図にした性質と図を比べて検査する（[`DRIVER_ja.md`](DRIVER_ja.md#トレース詳細化証明課題ドライバー)、[`DRIVER_ja.md`](DRIVER_ja.md#安定失敗詳細化証明課題ドライバー)）。
- 文献のプロセスの図を作る。


### 入力

csdfcspmir は、CSPm のスクリプトを読む。
引数 `-process` は、探索するプロセスの式であり、`name` か、`name "(" expr *("," expr) ")"`（例：`COUNT(3)`）である。
`-process` の式の引数は、名前を含まない式である。
引数 `-langs` は、出力の内部表現の `langs` にする言語名のリストであり、言語名をコンマで区切って並べる。
引数 `-int-type` は、`-langs` の各言語で CSPm の `Int` を表す型の名前のリストであり、`-langs` の言語名と同じ順に名前をコンマで区切って並べる。
引数 `-max-states` は、状態の数の上限であり、与えないとき 10000 である。


### 出力

csdfcspmir は、次のエラーの条件のいずれかに当たるとき、エラーを返す。

1. スクリプトが構文エラーである。
2. スクリプトが、`-process` の名前を定義しないか、`-process` の式が文法に当たらないか名前を含む引数をもつ。
3. 探索が、定義のない名前、イベントの集合の定義の名前、またはイベントの集合の式を、プロセスとして展開する。
4. 探索が、イベントを起こさずに名前の展開を続け、同じ項に戻るか、続けた展開の回数が `-max-states` を超える（ガードのない再帰。例：`P = P [] a -> STOP`、`C(n) = C(n + 1)`）。
5. スクリプトのチャネルの名前が、`tau` であるか、`'` を含むか、図の `name`（[`SYNTAX_ja.md`](SYNTAX_ja.md#文法規則)）でない。
6. 探索が到達する状態の数が `-max-states` を超える。
7. `-langs` が与えられないか、空である。
8. 適用の引数の数が、定義の引数の数と異なる。
9. 探索が評価する式の値の型が、その位置の型と異なる（例：`&` の左や `if` の条件が真偽値でない、算術の被演算子が整数でない、適用の引数が整数か真偽値でない、フィールドのない接頭の名前が型をもたないチャネルでない、フィールドのある接頭の名前が型をもつチャネルでない、送信フィールドの値がチャネルの型の外にある、`{ }` の名前が型をもたないチャネルでない、`{| |}` の名前がチャネルでない、改名の2つの名前の一方が型をもつチャネルであり他方がそうでない、改名したイベントの値が改名先のチャネルの型の外にある）。
10. 探索が、0 で割るか、0 で剰余をとる。
11. 探索が評価する整数（途中の値と数の字句を含む）が、FDR の `Int` の範囲（-2147483647 以上 2147483647 以下）の外にある。
12. チャネルの型 `{e1..e2}` の `e1` の値が `e2` の値より大きい。
13. 出力が `CHAN` のイベントパターンの辺をもち、`-int-type` の名前の数が `-langs` の言語名の数と異なるか、`-int-type` が与えられない。

エラーの条件5は、内部表現のイベントの名前が図に書ける名前であり、`tau` が内部イベントだからである。
エラーの条件11の範囲は、[FDR の手引きの型の説明](https://cocotec.io/fdr/manual/cspm/types.html)が `Int` に定める範囲（-2³¹+1 以上 2³¹-1 以下）である。
FDR の手引きは範囲の外の整数の振る舞いを定めないので、csdfcspmir はそれを誤りとし、出力がその振る舞いによらないようにする。
エラーの条件10も、FDR の手引きが 0 で割ったときの振る舞いを定めないからである。

それ以外のとき、csdfcspmir は、次の出力の条件を満たす内部表現の JSON を書く。
探索は、Roscoe の *The Theory and Practice of Concurrency* の CSP の操作的意味論の発火規則に従い、状態はプロセスの項である。
探索は、FDR と同じく、引数・算術・比較・論理演算・ガード・`if` を、項を展開するときに評価する。
名前の項（`P` と `P(3)`）は展開せずに状態にし、その遷移は名前を展開した項の遷移である。
名前の展開は、その定義の本体の引数に、適用の引数の値を代入した項である。
チャネルの型 `{e1..e2}` は、`e1` の値以上 `e2` の値以下の整数の集合である。
型をもつチャネル `c` のイベントは、型の値 `v` ごとの `c.v` であり、型をもたないチャネル `c` のイベントは `c` である。
`c!e -> P` は `c.v -> P` である（`v` は `e` の値）。
`c?x -> P` は、型の値を小さい順に `v₁`・…・`vₙ` とするとき、`(c.v₁ -> P₁) [] … [] (c.vₙ -> Pₙ)` を左から結合したものであり、`Pᵢ` は `P` の `x` に `vᵢ` を代入した項である。
`c$x -> P` は、`[]` を `|~|` に代えて同様である。
`{| c |}` は、`c` のイベントの集合である。
改名 `[[c <- d]]` は、`c` を `d` に、`c.v` を `d.v` に写す。
引数と受信フィールドの名前は、同じ名前のチャネルと定義を隠す。
`b & P` は、`b` が真のとき `P` であり、偽のとき `STOP` である。
`e1 / e2` は商を負の無限大の方へ丸めた整数であり（FDR の手引きと同じ）、`e1 % e2` は `e1 - (e1 / e2) * e2` である。
`if b then P else Q` は、`b` が真のとき `P` であり、偽のとき `Q` であり、選ばない式を評価しない。
`and` と `or` は、両方の被演算子を評価する（例：`false and 1 / 0 == 0` はエラーの条件10に当たる）。
FDR の手引きは `and` と `or` が右の被演算子を評価するかを定めないので、csdfcspmir は両方を評価し、出力がそれによらないようにする。
したがって、状態の項は値の式を含まず、引数には値だけが現れる（例：`COUNT(2)`）。
引数を状態変数とガードと事後条件の文字列に訳さないのは、それらの文字列が `-langs` の言語ごとの式であり、言語によらない式が内部表現にないからである。

1. `langs` は `-langs` の言語名を並べた順のリストである。
2. 状態は、`-process` の式の項から、出力の条件6〜8の辺を出力の条件9の順に幅優先で辿って到達する項であり、到達した順に状態 ID `s0`・`s1`・…をもつ。
3. 状態の `name` は、その項を CSPm で、演算子に要る括弧だけを付けて書き、引数の整数を10進数で、真偽値を `true`・`false` で、イベント `c.v` を `c.` と `v` の10進数で、終了したプロセス Ω を `✓` で書いた文字列である（例：`COUNT(3)`、`✓ ||| a -> SKIP`、`c.0 -> P(0) [] c.1 -> P(1)`）。
4. 状態は状態変数をもたない。
5. `start_edge` の `dst` は `s0` である。
6. 項の可視のイベント `a` による遷移は、イベントパターン `{"type": "EVENT", "name": a}` の辺であり、イベント `c.v` による遷移は、各言語の `literal` が `v` の10進数の字句であるイベントパターン `{"type": "CHAN", "name": c, "literal": …}` の辺であり、τ による遷移は、元のイベントパターンをもたない `TAU` のイベントパターンの辺である。
   遷移元・ラベル・遷移先の項が等しい遷移は、1本の辺である。
7. ほかの遷移をもたない項の ✓ による遷移は、その項の状態の終端の辺である。
8. ほかの遷移をもつ項の ✓ による遷移は、`SKIP` の項の状態への τ の辺と、`SKIP` の項の状態の終端の辺である。
9. 1つの状態から出る辺は、可視のイベントの辺・τ の辺・終端の辺の順に並ぶ。
   可視のイベントの辺はイベントの名前の順に、名前の等しいイベントの辺は値の小さい順に、同じイベントと τ の辺は遷移先の状態の `name` の順に並ぶ。
   文字列の順は、符号位置の辞書順である。
10. ガードと事後条件の `Repr` の文字列は空の文字列であり、辺はヒントをもたない。
11. `channels` は、辺の `CHAN` のイベントパターンのチャネルを名前の順に並べたものであり、その型は、`-int-type` の名前を各言語の名前とする `NAME` である。
    `promotes` と `syncs` は空であり、`raw` は空の文字列である。
12. 辺の名前は、出力を `csdfir -format csdf` で書いた図を csdfir が読んで作る辺の名前に等しい。

出力の条件7と条件8は、図の終端の辺が出る状態からほかの辺は出ないからである（[`SYNTAX_ja.md`](SYNTAX_ja.md#意味解析) の条件1）。
出力のモデルは、`-process` のプロセスと同じトレースと安定失敗をもつ。
出力の条件10の空の文字列は、ガードでは真であり、状態変数のない状態の事後条件では真である（[`INTERNAL_REPRESENTATION_ja.md`](INTERNAL_REPRESENTATION_ja.md#文字列が指しうる名前)）。
したがって、出力は、`-int-type` の型が `Int` の値を10進数の字句で書く言語であれば、どの言語の表現でも同じ意味をもつ。
