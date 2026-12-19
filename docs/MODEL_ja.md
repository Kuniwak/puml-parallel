# モデル

モデルとは、イベントパターン・ガード・事後条件の3つ組のラベルをもつ状態遷移モデルである。
状態遷移モデルには、有界モデル検査・アニメーション用の有限モードと、定理証明用の無限モードがある。

イベントパターンは、次の3つの規則で作られるものだけであり、下の理論の `event_pattern` の値である。

1. `tau`、✓、フィールドをもたない `c`、`c.リテラル`、`c!式`、`c?識別子` は、イベントパターンである。
2. `e` がイベントパターンであるとき、`e` を元のイベントパターンとしてもつ `tau` は、イベントパターンである。
3. `d` が辞書の名前であり、`e` がイベントパターンであるとき、`d` と `e` の組は、イベントパターンである。

規則3のイベントパターンをインスタンスのイベントパターンと呼び、`e` をその局所の図のイベントパターンと呼ぶ。
規則1と規則2のイベントパターンは辺のラベルに書き、インスタンスのイベントパターンは [Promotion](INTERNAL_REPRESENTATION_ja.md#promotion-の記法) が生成する。
`c.リテラル`・`c!式`・`c?識別子` の `c` をチャネル、`.リテラル`・`!式`・`?識別子` をフィールドと呼び、`?識別子` を受信フィールド、`!式` を送信フィールドと呼ぶ。
イベントは、次の3つの規則で作られるものだけであり、下の理論の `event` の値である。

1. `tau`、✓、フィールドをもたない `c`、`c.値` は、イベントである。
2. `b` がイベントであるとき、`b` を元のイベントとしてもつ `tau` は、イベントである。
3. `k` が値であり、`b` がイベントであるとき、`k` と `b` の組は、イベントである。

規則3のイベントをキー `k` のインスタンスのイベントと呼ぶ。
イベントパターンが表すイベントとは、イベントパターンの受信フィールド・送信フィールド・インスタンスのキーに値を与えたイベントであり、下の理論の `pattern_events_finite` と `pattern_events_infinite` が定める。
イベント `c.v` の `v` を、そのフィールドの値と呼ぶ。
受信変数とは、イベントパターンがイベントの値に束縛する識別子であり、受信フィールド `?識別子` の識別子と、インスタンスのイベントパターンのキーの識別子である。
ガードと事後条件と送信フィールドの式は、受信変数でそのイベントのフィールドの値とキーを読む。

モデルは次の構成要素からなり、ユーザーが各言語の処理系でコンパイルし、ドライバーと組み合わせて利用する。
表の「理論の名前」は、下の理論で構成要素を表す名前であり、`_finite` は有限モードの構成要素、`_infinite` は無限モードの構成要素である。
状態 ID は図で状態に付けた別名（`state "Running" as running` の `running`）である。
状態宣言とは、状態 ID と、状態変数の名前から状態変数の型への部分写像の組である。
状態とは、状態 ID と、状態変数の名前からその値への部分写像の組であり、モデルの中では言語グルーが与える状態の型の値で表す。
表の「辺」は、1回のビルドの中で1本の辺を指す辺の一時的な ID であり、辺の名前は、ビルドをまたいで1本の辺を指す値である（[辺の名前](INTERNAL_REPRESENTATION_ja.md#辺の名前)）。
束縛とは、ドライバーがイベントパターンからイベントを作ることである。

| 構成要素                     | 理論の名前                                 | 定義 |
|:----------------------------:|:------------------------------------------:|:----:|
| 状態 ID 子                   | `state_id`                                 | 状態から、その状態の状態 ID を返す関数。 |
| 辺列挙子                     | `edges`                                    | 遷移元の状態 ID・辺・遷移先の状態 ID の組をすべて並べたリスト。終端の辺の遷移先は `None` である。 |
| ラベル子                     | `label`                                    | 辺から、辺の名前と、イベントパターンの組を返す関数。 |
| ガード構造子                 | `guard_tree`                               | 辺から、ガードの論理結合子の構文木を返す関数。 |
| 辺のヒント                   | `reads`・`writes`                          | 辺から、辺が読む事前の状態変数と書く事後の状態変数の名前のリストを返す関数。宣言のない辺には `None` を返す（[`ANNOTATION_ja.md`](ANNOTATION_ja.md#csdf-hint-reads-と-csdf-hint-writes)）。 |
| 初期化子                     | `init_finite`・`init_infinite`             | 有限モードでは初期状態のリスト、無限モードでは状態が初期状態であるか否かを返す述語。 |
| 送信値子                     | `send_finite`・`send_infinite`             | 辺・事前状態・束縛したキーのリスト（外側のインスタンスのキーが先）から、辺のイベントパターンがもつ送信フィールド `!式` の式の値（送る値）を返す関数。イベントパターンが送信フィールドをもたない辺について返す値は束縛に使わない。 |
| キー列挙子                   | `keys_finite`                              | 辞書の名前から、インスタンスのイベントパターンのキーとして試す値のリストを返す関数。事前状態によらない。 |
| 入力子                       | `input_finite`                             | チャネルから、受信の値として試す値のリストを返す関数。事前状態によらない。 |
| ガード評価子                 | `guard_finite`・`guard_infinite`           | 辺・事前状態・イベントから、ガードの真偽値を返す関数。 |
| ガード解析子                 | `leaves_finite`                            | 辺・事前状態・イベントから、ガード構造子の構文木の葉の真偽値を葉の番号の順に並べたリストを返す関数。 |
| 遷移子                       | `trans_finite`・`trans_infinite`           | 辺・事前状態・イベントから、有限モードでは事後状態のリストを返す関数、無限モードでは状態が事後状態であるか否かを返す述語。 |

構成要素の型と健全性条件を、Isabelle の理論として次に定める。
`model_struct` はモードによらない構成要素、`model_finite` は有限モード、`model_infinite` は無限モード、`model` は両モードを与えるモデルである。
モデルは、有限モードだけ、無限モードだけ、または両モードを与える。
有限モードを与えるモデルは `model_finite` を、無限モードを与えるモデルは `model_infinite` を、両モードを与えるモデルは `model` を満たさなければならない。
この理論は [`validation/common/infinite/Model_Spec.thy`](validation/common/infinite/Model_Spec.thy) と同じであり、Isabelle でビルドできる。

```isabelle
theory Model_Spec imports Main begin

(* 状態 ID：図で状態に付けた別名（state "Running" as running の running）。表示の名前ではない。 *)
type_synonym state_id = string
(* 状態変数の名前。 *)
type_synonym var_name = string
(* 辺の名前（INTERNAL_REPRESENTATION_ja.md#辺の名前）。ビルドをまたいで1本の辺を指す。 *)
type_synonym edge_name = string

(* イベントパターン（辺のラベルに書く形）。'n は名前（イベント・チャネル・辞書の名前）の型、'v は値（フィールドの値・キー・状態変数の値）の型である。 *)
datatype ('n, 'v) event_pattern =
    PTau "('n, 'v) event_pattern option"  (* tau：Some に元のイベントパターン（original）をもつ *)
  | PTick                                 (* ✓ *)
  | PSig 'n                               (* フィールドをもたない c *)
  | PLit 'n 'v                            (* c.リテラル：'v はリテラルの値 *)
  | PSend 'n                              (* c!式：送信フィールドの値は送信値子が与える *)
  | PRecv 'n                              (* c?識別子：受信フィールド *)
  | PInst 'n "('n, 'v) event_pattern"     (* 辞書 d のインスタンスのイベントパターン：d は辞書の名前、2つ目は局所の図のイベントパターンである *)

(* イベント（FDR の Event）：イベントパターンのフィールドとキーに値を与えたもの。 *)
datatype ('n, 'v) event =
    Tau "('n, 'v) event option"  (* tau：Some に元のイベントをもつ *)
  | Tick                         (* ✓ *)
  | Sig 'n                       (* フィールドをもたない c *)
  | Val 'n 'v                    (* c.v *)
  | Inst 'v "('n, 'v) event"     (* キー k のインスタンスの、局所の図のイベント。
                                    そのフィールドの値は、局所の図のイベントが値 v をもつとき組 (k, v)、もたないとき k である *)

(* 内部イベント：最も外側の構成子が Tau のイベントは、中身によらず内部イベントである。 *)
fun internal :: "('n, 'v) event \<Rightarrow> bool" where
  "internal (Tau _) = True"
| "internal _ = False"

(* イベントパターンが c!式 をもつか：送信値子の値を束縛に使うのは、このイベントパターンの辺だけである。 *)
fun has_send :: "('n, 'v) event_pattern \<Rightarrow> bool" where
  "has_send (PSend c) = True"
| "has_send (PTau (Some e)) = has_send e"
| "has_send (PInst d e) = has_send e"
| "has_send _ = False"

(* 有限モードのイベントパターンのイベント：送信値の関数 send、キー列挙子 keys、入力子 inp、それまでに束縛したキーのリスト ks
   （外側のインスタンスのキーが先）から、イベントパターンが表すイベントのうち有限モードで試すもののリストを返す。
   c!式 は、send が ks から返す値に束縛する。
   インスタンスのイベントパターンは、キーを辞書のキー列挙子の値 k に束縛し、局所の図のイベントパターンを ks @ [k] で束縛する。 *)
fun pattern_events_finite :: "('v list \<Rightarrow> 'v) \<Rightarrow> ('n \<Rightarrow> 'v list) \<Rightarrow> ('n \<Rightarrow> 'v list) \<Rightarrow> 'v list \<Rightarrow> ('n, 'v) event_pattern \<Rightarrow> ('n, 'v) event list" where
  "pattern_events_finite send keys inp ks (PTau None) = [Tau None]"
| "pattern_events_finite send keys inp ks (PTau (Some e)) = map (\<lambda>b. Tau (Some b)) (pattern_events_finite send keys inp ks e)"
| "pattern_events_finite send keys inp ks PTick = [Tick]"
| "pattern_events_finite send keys inp ks (PSig c) = [Sig c]"
| "pattern_events_finite send keys inp ks (PLit c x) = [Val c x]"
| "pattern_events_finite send keys inp ks (PSend c) = [Val c (send ks)]"
| "pattern_events_finite send keys inp ks (PRecv c) = map (Val c) (inp c)"
| "pattern_events_finite send keys inp ks (PInst d e) = concat (map (\<lambda>k. map (Inst k) (pattern_events_finite send keys inp (ks @ [k]) e)) (keys d))"

(* 無限モードのイベントパターンのイベント：b がイベントパターンの表すイベントのどれかであるとき真を返す。
   受信の値とキーは、その型のすべての値である。 *)
fun pattern_events_infinite :: "('v list \<Rightarrow> 'v) \<Rightarrow> 'v list \<Rightarrow> ('n, 'v) event_pattern \<Rightarrow> ('n, 'v) event \<Rightarrow> bool" where
  "pattern_events_infinite send ks (PTau None) b \<longleftrightarrow> b = Tau None"
| "pattern_events_infinite send ks (PTau (Some e)) b \<longleftrightarrow> (\<exists>b'. b = Tau (Some b') \<and> pattern_events_infinite send ks e b')"
| "pattern_events_infinite send ks PTick b \<longleftrightarrow> b = Tick"
| "pattern_events_infinite send ks (PSig c) b \<longleftrightarrow> b = Sig c"
| "pattern_events_infinite send ks (PLit c x) b \<longleftrightarrow> b = Val c x"
| "pattern_events_infinite send ks (PSend c) b \<longleftrightarrow> b = Val c (send ks)"
| "pattern_events_infinite send ks (PRecv c) b \<longleftrightarrow> (\<exists>x. b = Val c x)"
| "pattern_events_infinite send ks (PInst d e) b \<longleftrightarrow> (\<exists>k b'. b = Inst k b' \<and> pattern_events_infinite send (ks @ [k]) e b')"

(* ガードの論理結合子の構文木。葉 Leaf i は、ガード解析子が返すリストの i 番目を指す。 *)
datatype gtree = Leaf nat | And "gtree list" | Or "gtree list" | Not gtree

(* 構文木の葉の番号を、左から順に並べたリスト。 *)
fun leaf_ids :: "gtree \<Rightarrow> nat list" where
  "leaf_ids (Leaf i) = [i]"
| "leaf_ids (And ts) = concat (map leaf_ids ts)"
| "leaf_ids (Or ts) = concat (map leaf_ids ts)"
| "leaf_ids (Not t) = leaf_ids t"

(* 葉の真偽値のリストを、構文木に従って結合した真偽値。 *)
fun evaluate :: "gtree \<Rightarrow> bool list \<Rightarrow> bool" where
  "evaluate (Leaf i) ls = ls ! i"
| "evaluate (And ts) ls = (\<forall>t \<in> set ts. evaluate t ls)"
| "evaluate (Or ts) ls = (\<exists>t \<in> set ts. evaluate t ls)"
| "evaluate (Not t) ls = (\<not> evaluate t ls)"

(* モードによらない構成要素：図の構造。's は図の状態の型（glue が与える）、
   'e は辺の一時的な ID（EdgeEphemeralID）の型で、1回のビルドの中で1本の辺を指す。 *)
locale model_struct =
  fixes state_id   :: "'s \<Rightarrow> state_id"                                    (* 状態 ID 子 *)
    and edges      :: "(state_id \<times> 'e \<times> state_id option) list"           (* 辺列挙子 *)
    and label      :: "'e \<Rightarrow> edge_name \<times> ('n, 'v) event_pattern"                (* ラベル子 *)
    and guard_tree :: "'e \<Rightarrow> gtree"                                       (* ガード構造子 *)
    and reads      :: "'e \<Rightarrow> var_name list option"                        (* 辺のヒント *)
    and writes     :: "'e \<Rightarrow> var_name list option"                        (* 辺のヒント *)
  assumes edges_distinct: "distinct (map (\<lambda>(_, e, _). e) edges)"
    and names_distinct:   "distinct (map (\<lambda>(_, e, _). fst (label e)) edges)"
    and end_is_tick:      "(p, e, q) \<in> set edges \<Longrightarrow> (q = None) = (snd (label e) = PTick)"

(* 有限モードの構成要素。 *)
locale model_finite = model_struct +
  fixes init_finite       :: "'s list"                                          (* 初期化子 *)
    and send_finite       :: "'e \<Rightarrow> 's \<Rightarrow> 'v list \<Rightarrow> 'v"                         (* 送信値子 *)
    and keys_finite       :: "'n \<Rightarrow> 'v list"                                  (* キー列挙子 *)
    and input_finite      :: "'n \<Rightarrow> 'v list"                                  (* 入力子 *)
    and guard_finite      :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) event \<Rightarrow> bool"         (* ガード評価子 *)
    and leaves_finite     :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) event \<Rightarrow> bool list"    (* ガード解析子 *)
    and trans_finite      :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) event \<Rightarrow> 's list"      (* 遷移子 *)
  assumes leaves_numbered:  "leaf_ids (guard_tree e) = [0..<length (leaves_finite e s b)]"
    and leaves_sound:     "guard_finite e s b = evaluate (guard_tree e) (leaves_finite e s b)"
    and trans_finite_lands:
      "(p, e, Some q) \<in> set edges \<Longrightarrow> state_id s = p \<Longrightarrow> s' \<in> set (trans_finite e s b) \<Longrightarrow> state_id s' = q"

(* 無限モードの構成要素。無限モードの入力子とキー列挙子はその型のすべての値を受け付ける述語なので、ここには現れない。 *)
locale model_infinite = model_struct +
  fixes init_infinite       :: "'s \<Rightarrow> bool"                                     (* 初期化子 *)
    and send_infinite       :: "'e \<Rightarrow> 's \<Rightarrow> 'v list \<Rightarrow> 'v"                       (* 送信値子 *)
    and guard_infinite      :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) event \<Rightarrow> bool"       (* ガード評価子 *)
    and trans_infinite      :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) event \<Rightarrow> 's \<Rightarrow> bool"  (* 遷移子 *)
  assumes trans_infinite_lands:
      "(p, e, Some q) \<in> set edges \<Longrightarrow> state_id s = p \<Longrightarrow> trans_infinite e s b s' \<Longrightarrow> state_id s' = q"

(* 両モードを与えるモデル：有限モードは無限モードの標本である。 *)
locale model =
  model_finite state_id edges label guard_tree reads writes
    init_finite send_finite keys_finite input_finite guard_finite leaves_finite trans_finite +
  model_infinite state_id edges label guard_tree reads writes
    init_infinite send_infinite guard_infinite trans_infinite
  for state_id edges label guard_tree reads writes
    init_finite send_finite keys_finite input_finite guard_finite leaves_finite trans_finite
    init_infinite send_infinite guard_infinite trans_infinite +
  assumes init_sound:  "s \<in> set init_finite \<Longrightarrow> init_infinite s"
    and send_sound:    "(p, e, q) \<in> set edges \<Longrightarrow> has_send (snd (label e)) \<Longrightarrow> send_finite e s ks = send_infinite e s ks"
    and guard_sound:   "guard_finite e s b = guard_infinite e s b"
    and trans_sound:   "s' \<in> set (trans_finite e s b) \<Longrightarrow> trans_infinite e s b s'"

(* 辺のヒントの意味：有限モードのモデルが辺のヒントについて満たす条件。宣言のない辺には何も課さない。
   var は、状態と状態変数の名前から、その状態変数の値を返し、状態変数でない名前には None を返す。
   2つの状態は、状態 ID とすべての状態変数の値が等しいとき等しい（var_determines）。
   writes：遷移で writes にない状態変数の値は変わらない。
   reads：reads の状態変数の値が等しい、同じ状態の2つの事前状態では、同じイベントについて、
   ガードの値、送る値、事後状態の書き換える状態変数（writes の宣言がなければすべての状態変数）の値の組の集合が等しい。 *)
locale model_hints = model_finite +
  fixes var :: "'s \<Rightarrow> var_name \<Rightarrow> 'v option"
  assumes var_determines: "state_id s1 = state_id s2 \<Longrightarrow> var s1 = var s2 \<Longrightarrow> s1 = s2"
    and writes_sound:
      "writes e = Some ws \<Longrightarrow> s' \<in> set (trans_finite e s b) \<Longrightarrow> x \<notin> set ws \<Longrightarrow> var s' x = var s x"
    and reads_sound:
      "reads e = Some rs \<Longrightarrow> state_id s1 = state_id s2 \<Longrightarrow> (\<forall>x \<in> set rs. var s1 x = var s2 x) \<Longrightarrow>
       guard_finite e s1 b = guard_finite e s2 b \<and> send_finite e s1 ks = send_finite e s2 ks \<and>
       (\<lambda>s' x. if (case writes e of Some ws \<Rightarrow> x \<in> set ws | None \<Rightarrow> True) then var s' x else None)
         ` set (trans_finite e s1 b) =
       (\<lambda>s' x. if (case writes e of Some ws \<Rightarrow> x \<in> set ws | None \<Rightarrow> True) then var s' x else None)
         ` set (trans_finite e s2 b)"

(* イベントのフィールドの値とキーに、値の置換 \<pi> を施す。 *)
fun perm_event :: "('v \<Rightarrow> 'v) \<Rightarrow> ('n, 'v) event \<Rightarrow> ('n, 'v) event" where
  "perm_event \<pi> (Tau None) = Tau None"
| "perm_event \<pi> (Tau (Some b)) = Tau (Some (perm_event \<pi> b))"
| "perm_event \<pi> Tick = Tick"
| "perm_event \<pi> (Sig c) = Sig c"
| "perm_event \<pi> (Val c v) = Val c (\<pi> v)"
| "perm_event \<pi> (Inst k b) = Inst (\<pi> k) (perm_event \<pi> b)"

(* 値の上の関係 is_sym が許す置換：値の全単射であって、各値を is_sym が真を返す値に移すもの。 *)
definition admissible :: "('v \<Rightarrow> 'v \<Rightarrow> bool) \<Rightarrow> ('v \<Rightarrow> 'v) \<Rightarrow> bool" where
  "admissible is_sym \<pi> \<longleftrightarrow> bij \<pi> \<and> (\<forall>v. is_sym v (\<pi> v))"

(* 対称性：有限モードのモデルが、値の上の同値関係 is_sym と、状態の値に置換を施す perm について満たす条件。
   is_sym が許すどの置換も、初期状態・入力子・キー列挙子・送る値・ガード・遷移を保つ。 *)
locale model_symmetry = model_finite +
  fixes is_sym :: "'v \<Rightarrow> 'v \<Rightarrow> bool"
    and perm :: "('v \<Rightarrow> 'v) \<Rightarrow> 's \<Rightarrow> 's"
  assumes sym_equiv: "equivp is_sym"
    and perm_id: "perm id s = s"
    and perm_comp: "perm (\<pi> \<circ> \<sigma>) s = perm \<pi> (perm \<sigma> s)"
    and perm_state_id: "admissible is_sym \<pi> \<Longrightarrow> state_id (perm \<pi> s) = state_id s"
    and init_perm: "admissible is_sym \<pi> \<Longrightarrow> s \<in> set init_finite \<longleftrightarrow> perm \<pi> s \<in> set init_finite"
    and input_perm: "admissible is_sym \<pi> \<Longrightarrow> v \<in> set (input_finite c) \<longleftrightarrow> \<pi> v \<in> set (input_finite c)"
    and keys_perm: "admissible is_sym \<pi> \<Longrightarrow> k \<in> set (keys_finite d) \<longleftrightarrow> \<pi> k \<in> set (keys_finite d)"
    and send_perm: "admissible is_sym \<pi> \<Longrightarrow> (p, e, q) \<in> set edges \<Longrightarrow> has_send (snd (label e)) \<Longrightarrow>
       send_finite e (perm \<pi> s) (map \<pi> ks) = \<pi> (send_finite e s ks)"
    and guard_perm: "admissible is_sym \<pi> \<Longrightarrow> guard_finite e (perm \<pi> s) (perm_event \<pi> b) = guard_finite e s b"
    and trans_perm: "admissible is_sym \<pi> \<Longrightarrow>
       s' \<in> set (trans_finite e s b) \<longleftrightarrow> perm \<pi> s' \<in> set (trans_finite e (perm \<pi> s) (perm_event \<pi> b))"

(* 有限モードで試すイベントは、イベントパターンが表すイベントである。 *)
lemma pattern_events_finite_infinite: "b \<in> set (pattern_events_finite send keys inp ks e) \<Longrightarrow> pattern_events_infinite send ks e b"
  by (induct send keys inp ks e arbitrary: b rule: pattern_events_finite.induct) auto

end
```

モデルは、構成要素のほかに、emit が埋め込む内部表現の `version`・内部表現の正規形・表現の番号をもつ（[`GLUE_ja.md`](GLUE_ja.md#emit)）。

モデルは部品を与えるだけであり、部品の組み立てはドライバーが行う。
束縛は、有限モードでは理論の `pattern_events_finite`、無限モードでは `pattern_events_infinite` が定める。
ドライバーは、辺 `e` のイベントパターンを事前状態 `s` で束縛するとき、送信値子を `e` と `s` に適用した関数（`send_finite e s` または `send_infinite e s`）を `send` として、空のリストを `ks` として、`pattern_events_finite` または `pattern_events_infinite` に与える。
`pattern_events_finite` と `pattern_events_infinite` は、インスタンスのイベントパターンのキー `k` を束縛するたびに `ks` の末尾に `k` を加え、`c!式` を `send ks` に束縛する（`Val c (send ks)`）。
束縛はイベントパターンの形と送信値子とキー列挙子と入力子で決まるので、ユーザーは書かず、ドライバーの固定のライブラリが組み込みで与える。
隠蔽した辺の `tau` は元のイベントパターンをもつので、ドライバーは元のイベントパターンの形で束縛し、ガードと事後条件は受信した値を読める。
Promotion が局所の図の `tau` から生成する `tau` は元のイベントパターンとしてインスタンスのイベントパターンをもつので、ドライバーはキーを束縛し、ガードと事後条件はどのインスタンスの `tau` であるかを読める。
インスタンスが送る値はインスタンスごとに異なるので、送信値子は束縛したキーのリストを受ける。
事前状態はすべてのインスタンスの状態をもつので、送信値子は、キーのリストでどのインスタンスが送るかを知る。
インスタンスの送信フィールドのイベントパターンは、キーを受信し値を送る1つのイベントパターンであり、フィールドが1つのイベントパターンではキーと値の組の受信とガードで書けない。
有限モードでは、組の受信は入力子の値だけを試し、入力子はインスタンスが送る値を返すとは限らないからである。

送信値子は辺・事前状態・束縛したキーのリストだけを受け、キー列挙子と入力子は事前状態を受けない。
したがって、束縛は辺と事前状態だけで決まり、ドライバーは遷移子を呼ぶ前に束縛を済ませる。
イベントパターンは状態によらず辺だけで決まる。

状態 ID 子・辺列挙子・ラベル子・ガード構造子・辺のヒントは、モードによらず同じ値を返すので、両モードで同じものを使う。

ドライバーは、ガード評価子が真を返す辺とイベントについてだけ遷移子を呼ぶ。
✓ の後に状態はないので、ドライバーは ✓ について遷移子を呼ばない。

健全性条件は、無限モードを扱える処理系（典型的には定理証明支援系）で実際に証明できる必要がある。
また、健全性条件から、いずれの構成要素も純粋かつ例外フリーであることが要求される。
emit とユーザーは、健全性条件を満たす構成要素を定義する。
構成要素が健全性条件を満たすことは、ドライバーの事前条件である（[`DRIVER_ja.md`](DRIVER_ja.md#ドライバーの事前条件)）。

事後状態の値の選び方は事後条件の式が定め、[値列挙子](DEFS_ja.md#値列挙子)を使ってもよい。

有限モードで見つけた安全性の違反は無限モードでも違反である。
一方、有限モードで見つけたデッドロックや活性の違反は、サンプリングで間引いた値のために偽陽性でありうる。
これは許容する（見つけた違反の原因を調べればすぐわかるため）。


## 状態空間の削減のための情報

辺のヒント（`reads`・`writes`）は [`ANNOTATION_ja.md`](ANNOTATION_ja.md#csdf-hint-reads-と-csdf-hint-writes) で定める。
モデルは、辺のヒントを構成要素 `reads`・`writes` で与える。
理論の `model_hints` は、ヒントの意味を有限モードの構成要素についての条件として書いたものである。
`model_hints` の `var` は状態から状態変数の値を返す関数であり、理論がヒントの意味を述べるためだけに固定する。

理論の `model_symmetry` は、値の上の同値関係 `is_sym` と、状態の値に置換を施す `perm` について、有限モードの構成要素が満たす条件である。
DEFS の対称判定子と置換子がこの `is_sym` と `perm` に当たることは、[`DEFS_ja.md`](DEFS_ja.md#対称判定子) が定める。


## 型

状態とイベントの型（状態ごとにどの状態変数をもつか、図にどのイベントパターンがあり、チャネルのフィールドがどの型か）は図から生成され、生成コードに含まれる。
フィールドの型は図の note で宣言する。
状態変数や値の型そのものは図に書かれた型名を参照するだけで、生成しない。
参照先は DEFS のユーザー定義型、言語の組み込み型、または CSDF の[組み込み型](BUILTIN_ja.md)である。
生成された型をどう表現するかは glue が決める。
型の検査は言語処理系に任せる。
図と DEFS の型が合わないとき、モデル単体またはドライバーと組み合わせたビルドが失敗する。


## イベント

インスタンスのイベントパターンを含め、1つのイベントパターンのフィールドは高々1つである（Hoare の CSP に従う）。
イベントパターンの文法は [SYNTAX_ja.md](SYNTAX_ja.md) の `eventPattern` が定める。
インスタンスのイベントの値は、局所の図のイベントが値をもつときキーとその値の組（組み込み型 `tuple`）であり、もたないときキーである。

`tau` は内部イベントであり、フィールドをもたない。
最も外側が `tau` のイベントは、元のイベントによらず内部イベントである（理論の `internal`）。
内部選択やタイムアウトは `tau` の辺で書く。

フィールドの値に複数の値を入れたいときは、ユーザーはそれらを1つの値にまとめる型（[組み込み型](BUILTIN_ja.md) `tuple` や DEFS のユーザー定義型）を使う。

リテラルは対象言語のリテラルである。
したがってたとえば `c.1` と `c."1"` は多くの言語で異なる。

受信フィールド `?` は自由変数だけをとる。
その値域はチャネルの型のすべての値である。
有限モードでは、ドライバーは入力子が返す値だけを受信した値として束縛する。
同様に、ドライバーはキー列挙子が返す値だけをインスタンスのイベントパターンのキーとして束縛する。
受信できる値の制限は、その辺のガードに書く。
ガードと事後条件は受信した値を読める（`{ s −c.v→ s' | v ∈ inputs(s, c) ∧ G[x:=v] ∧ R[x:=v] }`）。
したがって、遷移元の状態の状態変数の名前を `?` の識別子にした `c?x` の辺をもつ内部表現に、emit はエラーを返す（[`GLUE_ja.md`](GLUE_ja.md#emit)）。
受信値を状態変数 `x` の値に制限したいときは `c!x` と書く。

送信フィールド `!` の式（例：`c!x`、`c!(x + 1)`）が指しうる名前は、[文字列が指しうる名前](INTERNAL_REPRESENTATION_ja.md#文字列が指しうる名前)の表の `SEND` の `expr` の行が定める。
`!` の式の値は、辺・事前状態・束縛したキーのリストを受ける送信値子が返す。
したがって、辺・事前状態・束縛したキーのリストが同じ2つの遷移は、事後状態によらず同じ値を送る。
事後状態の値を送りたいときは、次のどちらかで書く。
値を外部選択にしたいときは `c?v` と書き、事後条件に `x' = v` を書く（`{ s −c.v→ s' | v ∈ inputs(s, c) ∧ G ∧ R ∧ s'.x = v }`）。
値を内部選択にしたいときは、τ の辺で `x'` を決め、その後の辺に `c!x` と書く。


## 同値判定

比較が起きる概念の等しさをここで定める。

2つの値は、言語の構造的な等しさ（deep equal）で等しいとき等しい。
2つの状態は、同じ状態 ID をもち、すべての状態変数の値が等しいとき等しい。
2つのイベントは、型 `event` の値として同じ構成子をもち、構成子の引数が等しいとき等しい（名前は文字列として比べ、値とキーは値として比べる）。


## 意味論

モデルの意味は CSP 安定失敗意味論によって定める。

有限モードの事後条件は、事前状態と受信変数の値を受け、事後状態のリストを返すその言語の式である。
事後条件が空のリストを返すとき、その辺による遷移はない。
有限モードの事後条件が返すリストの状態のうち、遷移先の状態の状態変数のどれかの値をもたない状態を、未束縛の事後状態という。
ドライバーが未束縛の事後状態に出会ったときの振る舞いは、[`DRIVER_ja.md`](DRIVER_ja.md) が定める。
無限モードの事後条件は、事前状態・受信変数の値・事後状態についての述語である。

無限モードの事後条件が書かない事後の状態変数は、任意の値をとる。
したがって、ユーザーは、図に書いた辺で変わらない状態変数を、その辺の事後条件に書く。


## 言語ごとのサポート

言語ごとに、次のモードをサポートする：

| 言語     | 有限モード               | 無限モード |
|:--------:|:------------------------:|:----------:|
| 英語     |                          |            |
| 日本語   |                          |            |
| Python   | v                        |            |
| Go       | v                        |            |
| Isabelle | （将来的には実装したい） | v          |
| Lean     | （将来的には実装したい） | v          |
