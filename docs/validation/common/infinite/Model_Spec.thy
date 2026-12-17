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
