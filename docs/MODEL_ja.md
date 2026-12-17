# モデル

モデルとは、イベント・ガード・事後条件の3つ組のラベルをもつ状態遷移モデルである。
状態遷移モデルには、有界モデル検査・アニメーション用の有限モードと、定理証明用の無限モードがある。

イベントは、`tau`、✓、チャネルパラメータをもたない `c`、`c.リテラル`・`c!式`・`c?識別子`、インスタンスのイベントのいずれかである。
このうち `c.リテラル`・`c!式`・`c?識別子` の `c` をチャネルと呼ぶ。
インスタンスのイベントとは、[Promotion](INTERNAL_REPRESENTATION_ja.md#promotion-の記法) の辞書のあるキーのインスタンスが局所の図のイベントを起こすことであり、Promotion が生成する。

モデルは次の構成要素からなり、ユーザーが各言語の処理系でコンパイルし、ドライバーと組み合わせて利用する。
表の「理論の名前」は、下の理論で構成要素を表す名前であり、`_finite` は有限モードの構成要素、`_infinite` は無限モードの構成要素である。
表の「状態」は言語グルーが与える状態の型の値であり、状態 ID は図で状態に付けた別名（`state "Running" as running` の `running`）である。
表の「辺」は、1回のビルドの中で1本の辺を指す辺の一時的な ID であり、辺の名前は、ビルドをまたいで1本の辺を指す値である（[辺の名前](INTERNAL_REPRESENTATION_ja.md#辺の名前)）。
束縛したイベントとは、イベントのチャネルパラメータとインスタンスのキーに値を与えたイベントである。
束縛とは、ドライバーがイベントから束縛したイベントを作ることである。

| 構成要素                     | 理論の名前                                 | 定義 |
|:----------------------------:|:------------------------------------------:|:----:|
| 状態 ID 子                   | `state_id`                                 | 状態から、その状態の状態 ID を返す関数。 |
| 辺列挙子                     | `edges`                                    | 遷移元の状態 ID・辺・遷移先の状態 ID の組をすべて並べたリスト。終端の辺の遷移先は `None` である。 |
| ラベル子                     | `label`                                    | 辺から、辺の名前と、値を束縛する前のイベントの組を返す関数。 |
| ガード構造子                 | `guard_tree`                               | 辺から、ガードの論理結合子の構文木を返す関数。 |
| 辺のヒント                   | `reads`・`writes`                          | 辺から、辺が読む事前の状態変数と書く事後の状態変数の名前のリストを返す関数。宣言のない辺には `None` を返す（[`ANNOTATION_ja.md`](ANNOTATION_ja.md#csdf-hint-reads-と-csdf-hint-writes)）。 |
| 初期化子                     | `init_finite`・`init_infinite`             | 有限モードでは初期状態のリスト、無限モードでは状態が初期状態であるか否かを返す述語。 |
| 送信値子                     | `send_finite`・`send_infinite`             | 辺・事前状態・束縛したキーのリスト（外側のインスタンスのキーが先）から、辺のイベントがもつ `c!式` の式の値（送る値）を返す関数。イベントが `c!式` をもたない辺について返す値は束縛に使わない。 |
| キー列挙子                   | `keys_finite`                              | 辞書の名前から、インスタンスのイベントのキーとして試す値のリストを返す関数。事前状態によらない。 |
| 入力子                       | `input_finite`                             | チャネルから、受信の値として試す値のリストを返す関数。事前状態によらない。 |
| ガード評価子                 | `guard_finite`・`guard_infinite`           | 辺・事前状態・束縛したイベントから、ガードの真偽値を返す関数。 |
| ガード解析子                 | `leaves_finite`                            | 辺・事前状態・束縛したイベントから、ガード構造子の構文木の葉の真偽値を葉の番号の順に並べたリストを返す関数。 |
| 遷移子                       | `trans_finite`・`trans_infinite`           | 辺・事前状態・束縛したイベントから、有限モードでは事後状態のリストを返す関数、無限モードでは状態が事後状態であるか否かを返す述語。 |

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

(* 値を束縛する前のイベント。'n は名前（イベント・チャネル・辞書の名前）の型、'v は値（チャネルパラメータ・キー・状態変数の値）の型である。 *)
datatype ('n, 'v) event =
    Tau "('n, 'v) event option"  (* tau：Some に元のイベント（original）をもつ *)
  | Tick                         (* ✓ *)
  | Sig 'n                       (* チャネルパラメータをもたない c *)
  | Lit 'n 'v                    (* c.リテラル：'v はリテラルの値 *)
  | Send 'n                      (* c!式：送る値は送信値子が与える *)
  | Recv 'n                      (* c?識別子 *)
  | Inst 'n "('n, 'v) event"     (* 辞書 d のインスタンスのイベント e：d は辞書の名前、e は局所の図のイベントである *)

(* 値を束縛したイベント。 *)
datatype ('n, 'v) bound_event =
    BTau "('n, 'v) bound_event option"  (* tau：Some に元のイベントを束縛したものをもつ *)
  | BTick                               (* ✓ *)
  | BSig 'n                             (* チャネルパラメータをもたない c *)
  | BVal 'n 'v                          (* c.v *)
  | BInst 'v "('n, 'v) bound_event"     (* キー k のインスタンスの、局所の図のイベントを束縛したもの。
                                           そのチャネルパラメータは、局所の図のイベントがチャネルパラメータ v をもつとき組 (k, v)、もたないとき k である *)

(* 内部イベント：最も外側の構成子が BTau の束縛したイベントは、中身によらず内部イベントである。 *)
fun internal :: "('n, 'v) bound_event \<Rightarrow> bool" where
  "internal (BTau _) = True"
| "internal _ = False"

(* イベントが c!式 をもつか：送信値子の値を束縛に使うのは、このイベントの辺だけである。 *)
fun has_send :: "('n, 'v) event \<Rightarrow> bool" where
  "has_send (Send c) = True"
| "has_send (Tau (Some e)) = has_send e"
| "has_send (Inst d e) = has_send e"
| "has_send _ = False"

(* 有限モードの束縛：送信値の関数 send、キー列挙子 keys、入力子 inp、それまでに束縛したキーのリスト ks
   （外側のインスタンスのキーが先）から、束縛したイベントのリストを返す。
   c!式 は、send が ks から返す値に束縛する。
   インスタンスのイベントは、キーを辞書のキー列挙子の値 k に束縛し、局所の図のイベントを ks @ [k] で束縛する。 *)
fun bind :: "('v list \<Rightarrow> 'v) \<Rightarrow> ('n \<Rightarrow> 'v list) \<Rightarrow> ('n \<Rightarrow> 'v list) \<Rightarrow> 'v list \<Rightarrow> ('n, 'v) event \<Rightarrow> ('n, 'v) bound_event list" where
  "bind send keys inp ks (Tau None) = [BTau None]"
| "bind send keys inp ks (Tau (Some e)) = map (\<lambda>b. BTau (Some b)) (bind send keys inp ks e)"
| "bind send keys inp ks Tick = [BTick]"
| "bind send keys inp ks (Sig c) = [BSig c]"
| "bind send keys inp ks (Lit c x) = [BVal c x]"
| "bind send keys inp ks (Send c) = [BVal c (send ks)]"
| "bind send keys inp ks (Recv c) = map (BVal c) (inp c)"
| "bind send keys inp ks (Inst d e) = concat (map (\<lambda>k. map (BInst k) (bind send keys inp (ks @ [k]) e)) (keys d))"

(* 無限モードの束縛：受信の値とキーは、その型のすべての値である。 *)
fun binds :: "('v list \<Rightarrow> 'v) \<Rightarrow> 'v list \<Rightarrow> ('n, 'v) event \<Rightarrow> ('n, 'v) bound_event \<Rightarrow> bool" where
  "binds send ks (Tau None) b \<longleftrightarrow> b = BTau None"
| "binds send ks (Tau (Some e)) b \<longleftrightarrow> (\<exists>b'. b = BTau (Some b') \<and> binds send ks e b')"
| "binds send ks Tick b \<longleftrightarrow> b = BTick"
| "binds send ks (Sig c) b \<longleftrightarrow> b = BSig c"
| "binds send ks (Lit c x) b \<longleftrightarrow> b = BVal c x"
| "binds send ks (Send c) b \<longleftrightarrow> b = BVal c (send ks)"
| "binds send ks (Recv c) b \<longleftrightarrow> (\<exists>x. b = BVal c x)"
| "binds send ks (Inst d e) b \<longleftrightarrow> (\<exists>k b'. b = BInst k b' \<and> binds send (ks @ [k]) e b')"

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
    and label      :: "'e \<Rightarrow> edge_name \<times> ('n, 'v) event"                (* ラベル子 *)
    and guard_tree :: "'e \<Rightarrow> gtree"                                       (* ガード構造子 *)
    and reads      :: "'e \<Rightarrow> var_name list option"                        (* 辺のヒント *)
    and writes     :: "'e \<Rightarrow> var_name list option"                        (* 辺のヒント *)
  assumes edges_distinct: "distinct (map (\<lambda>(_, e, _). e) edges)"
    and names_distinct:   "distinct (map (\<lambda>(_, e, _). fst (label e)) edges)"
    and end_is_tick:      "(p, e, q) \<in> set edges \<Longrightarrow> (q = None) = (snd (label e) = Tick)"

(* 有限モードの構成要素。 *)
locale model_finite = model_struct +
  fixes init_finite       :: "'s list"                                          (* 初期化子 *)
    and send_finite       :: "'e \<Rightarrow> 's \<Rightarrow> 'v list \<Rightarrow> 'v"                         (* 送信値子 *)
    and keys_finite       :: "'n \<Rightarrow> 'v list"                                  (* キー列挙子 *)
    and input_finite      :: "'n \<Rightarrow> 'v list"                                  (* 入力子 *)
    and guard_finite      :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) bound_event \<Rightarrow> bool"         (* ガード評価子 *)
    and leaves_finite     :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) bound_event \<Rightarrow> bool list"    (* ガード解析子 *)
    and trans_finite      :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) bound_event \<Rightarrow> 's list"      (* 遷移子 *)
  assumes leaves_numbered:  "leaf_ids (guard_tree e) = [0..<length (leaves_finite e s b)]"
    and leaves_sound:     "guard_finite e s b = evaluate (guard_tree e) (leaves_finite e s b)"
    and trans_finite_lands:
      "(p, e, Some q) \<in> set edges \<Longrightarrow> state_id s = p \<Longrightarrow> s' \<in> set (trans_finite e s b) \<Longrightarrow> state_id s' = q"

(* 無限モードの構成要素。無限モードの入力子とキー列挙子はその型のすべての値を受け付ける述語なので、ここには現れない。 *)
locale model_infinite = model_struct +
  fixes init_infinite       :: "'s \<Rightarrow> bool"                                     (* 初期化子 *)
    and send_infinite       :: "'e \<Rightarrow> 's \<Rightarrow> 'v list \<Rightarrow> 'v"                       (* 送信値子 *)
    and guard_infinite      :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) bound_event \<Rightarrow> bool"       (* ガード評価子 *)
    and trans_infinite      :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) bound_event \<Rightarrow> 's \<Rightarrow> bool"  (* 遷移子 *)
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

(* 辺のヒントの意味：有界モデル検査ドライバーは、有限モードのモデルがこれを満たすと仮定して状態空間を削減する。
   ユーザーがこれを保証し、ツールは確かめない。宣言のない辺には何も課さない。
   var は、状態と状態変数の名前から、その状態変数の値を返し、状態変数でない名前には None を返す。
   var は、この理論がヒントの意味を書くためだけに置く関数であり、モデルの構成要素ではない。
   2つの状態は、状態 ID とすべての状態変数の値が等しいとき等しい（var_determines）。
   writes：遷移で writes にない状態変数の値は変わらない。
   reads：reads の状態変数の値が等しい、同じ状態の2つの事前状態では、同じ束縛したイベントについて、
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

(* 束縛したイベントのチャネルパラメータとキーに、値の置換 \<pi> を施す。 *)
fun perm_bound :: "('v \<Rightarrow> 'v) \<Rightarrow> ('n, 'v) bound_event \<Rightarrow> ('n, 'v) bound_event" where
  "perm_bound \<pi> (BTau None) = BTau None"
| "perm_bound \<pi> (BTau (Some b)) = BTau (Some (perm_bound \<pi> b))"
| "perm_bound \<pi> BTick = BTick"
| "perm_bound \<pi> (BSig c) = BSig c"
| "perm_bound \<pi> (BVal c v) = BVal c (\<pi> v)"
| "perm_bound \<pi> (BInst k b) = BInst (\<pi> k) (perm_bound \<pi> b)"

(* 対称判定子 is_sym が許す置換：値の全単射であって、各値を is_sym が真を返す値に移すもの。
   対称な型でない値 v については、is_sym v w は v = w のときだけ真である。 *)
definition admissible :: "('v \<Rightarrow> 'v \<Rightarrow> bool) \<Rightarrow> ('v \<Rightarrow> 'v) \<Rightarrow> bool" where
  "admissible is_sym \<pi> \<longleftrightarrow> bij \<pi> \<and> (\<forall>v. is_sym v (\<pi> v))"

(* 対称判定子の意味：有界モデル検査ドライバーは、有限モードのモデルがこれを満たすと仮定して、
   置換で移り合う状態を1つの状態として訪問済みを記録する。ユーザーがこれを保証し、ツールは確かめない。
   is_sym は DEFS の対称判定子を値の上の1つの関係にまとめたものであり、perm は emit が生成する置換子である。
   モニターについての条件（置換を施したトレースに同じ判定を返す）は、モニターが理論の外にあるので DEFS_ja.md に文で書く。 *)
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
    and guard_perm: "admissible is_sym \<pi> \<Longrightarrow> guard_finite e (perm \<pi> s) (perm_bound \<pi> b) = guard_finite e s b"
    and trans_perm: "admissible is_sym \<pi> \<Longrightarrow>
       s' \<in> set (trans_finite e s b) \<longleftrightarrow> perm \<pi> s' \<in> set (trans_finite e (perm \<pi> s) (perm_bound \<pi> b))"

(* 有限モードの束縛は無限モードの束縛に含まれる。 *)
lemma bind_binds: "b \<in> set (bind send keys inp ks e) \<Longrightarrow> binds send ks e b"
  by (induct send keys inp ks e arbitrary: b rule: bind.induct) auto

end
```

モデルは、構成要素のほかに、emit が埋め込む内部表現の `version`・内部表現の同一性・表現の番号をもつ（[`GLUE_ja.md`](GLUE_ja.md#emit)）。

モデルは部品を与えるだけであり、部品の組み立てはドライバーが行う。
束縛は、有限モードでは理論の `bind`、無限モードでは `binds` が定める。
ドライバーは、辺 `e` のイベントを事前状態 `s` で束縛するとき、送信値子を `e` と `s` に適用した関数（`send_finite e s` または `send_infinite e s`）を `send` として、空のリストを `ks` として、`bind` または `binds` に与える。
`bind` と `binds` は、インスタンスのイベントのキー `k` を束縛するたびに `ks` の末尾に `k` を加え、`c!式` を `send ks` に束縛する（`BVal c (send ks)`）。
束縛はイベントの形と送信値子とキー列挙子と入力子で決まるので、ユーザーは書かず、ドライバーの固定のライブラリが組み込みで与える。
隠蔽した辺の `tau` は元のイベントをもつので、ドライバーは元のイベントの形で束縛し、ガードと事後条件は受信した値を読める。
Promotion が局所の図の `tau` から生成する `tau` は元のイベントとしてインスタンスのイベントをもつので、ドライバーはキーを束縛し、ガードと事後条件はどのインスタンスの `tau` であるかを読める。
インスタンスが送る値はインスタンスごとに異なるので、送信値子は束縛したキーのリストを受ける。

送信値子は辺・事前状態・束縛したキーのリストだけを受け、キー列挙子と入力子は事前状態を受けない。
したがって、束縛は辺と事前状態だけで決まり、ドライバーは遷移子を呼ぶ前に束縛を済ませる。
束縛前のイベントは状態によらず辺だけで決まる。

状態 ID 子・辺列挙子・ラベル子・ガード構造子・辺のヒントは、モードによらず同じ値を返すので、両モードで同じものを使う。

ドライバーは、ガード評価子が真を返す辺と束縛したイベントについてだけ遷移子を呼ぶ。
✓ の後に状態はないので、ドライバーは ✓ のイベントについて遷移子を呼ばない。

健全性条件は、無限モードを扱える処理系（典型的には定理証明支援系）で実際に証明できる必要がある。
また、健全性条件から、いずれの構成要素も純粋かつ例外フリーであることが要求される。
emit とユーザーは、健全性条件を満たす構成要素を定義する。
健全でない構成要素をもつモデルとリンクしたドライバーの出力は、ドライバーの節が定めるとおりとは限らない。

事後状態の値の選び方は事後条件の式が定め、[値列挙子](DEFS_ja.md#値列挙子)を使ってもよい。

有限モードで見つけた安全性の違反は無限モードでも違反である。
一方、有限モードで見つけたデッドロックや活性の違反は、サンプリングで間引いた値のために偽陽性でありうる。
これは許容する（見つけた違反の原因を調べればすぐわかるため）。


## 状態空間の削減のための情報

辺のヒント（`reads`・`writes`）は [`ANNOTATION_ja.md`](ANNOTATION_ja.md#csdf-hint-reads-と-csdf-hint-writes) で定める。
モデルは、辺のヒントを構成要素 `reads`・`writes` で与える。
理論の `model_hints` は、ヒントの意味を有限モードの構成要素についての条件として書いたものである。
`model_hints` の `var` は状態から状態変数の値を返す関数であり、理論がヒントの意味を述べるためだけに固定する。
`var` はモデルの構成要素ではなく、glue は `var` を生成しない。
有界モデル検査ドライバーは、モデルが `model_hints` を満たすと仮定して半順序削減を行う。

理論の `model_symmetry` は、[DEFS の対称判定子](DEFS_ja.md#対称判定子)の意味を有限モードの構成要素についての条件として書いたものである。
`model_symmetry` の `is_sym` は DEFS の対称判定子をすべての値の上の1つの関係にまとめたものであり、`perm` は emit が生成する置換子である。
`admissible is_sym π` を満たす `π` が、DEFS の置換である。
有界モデル検査ドライバーは、モデルが `model_symmetry` を満たすと仮定して、置換で移り合う状態を1つの状態として訪問済みを記録する。


## 型

状態とイベントの型（状態ごとにどの状態変数をもつか、図にどのイベントがあり、チャネルパラメータがどの型か）は図から生成され、生成コードに含まれる。
チャネルパラメータの型は図の note で宣言する。
状態変数や値の型そのものは図に書かれた型名を参照するだけで、生成しない。
参照先は DEFS のユーザー定義型、言語の組み込み型、または CSDF の[組み込み型](BUILTIN_ja.md)である。
生成された型をどう表現するかは glue が決める。
型の検査は言語処理系に任せる。
図と DEFS の型が合わないとき、モデル単体またはドライバーと組み合わせたビルドが失敗する。


## イベント

インスタンスのイベントを含め、1つのイベントのチャネルパラメータは高々1つである（Hoare の CSP に従う）。
送受信の混在（CSPm の `c?x!y`）はサポートしない。
イベントの文法は [SYNTAX_ja.md](SYNTAX_ja.md) の `event` が定める。
チャネルパラメータを高々1つにするのは、言語ごとに異なるリテラルや式を単純な規則で切り出し、glue の構文解析に任せるためである。
インスタンスのイベントのチャネルパラメータは、局所の図のイベントがチャネルパラメータをもつときキーとその値の組（組み込み型 `tuple`）であり、もたないときキーである。

`tau` は内部イベントであり、チャネルパラメータをもたない。
最も外側が `tau` のイベントは、元のイベントによらず内部イベントである（理論の `internal`）。
内部選択やタイムアウトは `tau` の辺で書く。

チャネルパラメータに複数の値を入れたいときは、ユーザーはそれらを1つの値にまとめる型（[組み込み型](BUILTIN_ja.md) `tuple` や DEFS のユーザー定義型）を使う。

リテラルは対象言語のリテラルである。
したがってたとえば `c.1` と `c."1"` は多くの言語で異なる。

`?` は受信なので自由変数だけをとる。
その値域はチャネルの型のすべての値である。
有限モードでは、ドライバーは入力子が返す値だけを受信した値として束縛する。
同様に、ドライバーはキー列挙子が返す値だけをインスタンスのイベントのキーとして束縛する。
受信できる値の制限は、その辺のガードに書く。
入力子をチャネルごとに分けるのは、同じ型でもチャネルによって試したい値が違うからである（例：チャネルパラメータが金額のチャネルと数量のチャネル）。
ガードと事後条件は受信した値を読める（`{ s −c.v→ s' | v ∈ inputs(s, c) ∧ G[x:=v] ∧ R[x:=v] }`）。
したがって、遷移元の状態の状態変数の名前を `?` の識別子にした `c?x` の辺をもつ内部表現に、emit はエラーを返す（[`GLUE_ja.md`](GLUE_ja.md#emit)）。
受信値を状態変数 `x` の値に制限したいときは `c!x` と書く。

`!` の式（例：`c!x`、`c!(x + 1)`）が指しうる名前は、[文字列が指しうる名前](INTERNAL_REPRESENTATION_ja.md#文字列が指しうる名前)の表の `SEND` の `expr` の行が定める。
`!` の式の値は、辺・事前状態・束縛したキーのリストを受ける送信値子が返す。
したがって、辺・事前状態・束縛したキーのリストが同じ2つの遷移は、事後状態によらず同じ値を送る。
事後状態の値を送りたいときは、次のどちらかで書く。
値を外部選択にしたいときは `c?v` と書き、事後条件に `x' = v` を書く（`{ s −c.v→ s' | v ∈ inputs(s, c) ∧ G ∧ R ∧ s'.x = v }`）。
値を内部選択にしたいときは、τ の辺で `x'` を決め、その後の辺に `c!x` と書く。


## 同値判定

比較が起きる概念の等しさをここで定める。

2つの値は、言語の構造的な等しさ（deep equal）で等しいとき等しい。
2つの状態は、同じ状態 ID をもち、すべての状態変数の値が等しいとき等しい。
2つのイベントは、イベント名が等しく、チャネルならチャネルパラメータも等しいとき等しい。


## 意味論

モデルの意味は CSP 安定失敗意味論によって定める。

有限モードの事後条件は、事前状態と辺のイベントのチャネルパラメータを受け、事後状態のリストを返すその言語の式である。
事後条件が空のリストを返すとき、その辺による遷移はない。
有限モードの事後条件が返すリストの状態のうち、遷移先の状態の状態変数のどれかの値をもたない状態を、未束縛の事後状態という。
ドライバーが未束縛の事後状態に出会ったときの振る舞いは、[`DRIVER_ja.md`](DRIVER_ja.md) が定める。
無限モードの事後条件は、事前状態・辺のイベントのチャネルパラメータ・事後状態についての述語である。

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
