theory Model_Spec imports Main begin

(* 状態 ID：図で状態に付けた別名（state "Running" as running の running）。表示の名前ではない。 *)
type_synonym state_id = string
(* 状態変数の名前と、状態変数の型の名前。 *)
type_synonym var_name = string
type_synonym type_name = string
(* 辺の名前（INTERNAL_REPRESENTATION_ja.md#辺の名前）。ビルドをまたいで1本の辺を指す。 *)
type_synonym edge_name = string

(* 値を束縛する前のイベント。'c はチャネルの型、'v はチャネルパラメータの型である。 *)
datatype ('c, 'v) event =
    Tau             (* tau *)
  | Tick            (* ✓ *)
  | Sig 'c          (* チャネルパラメータをもたない c *)
  | Lit 'c 'v       (* c.リテラル：'v はリテラルの値 *)
  | Send 'c string  (* c!束縛名：束縛名は DEFS の定数か事前の状態変数の名前 *)
  | Recv 'c         (* c?識別子 *)

(* 値を束縛したイベント。 *)
datatype ('c, 'v) bound_event =
    BTau            (* tau *)
  | BTick           (* ✓ *)
  | BSig 'c         (* チャネルパラメータをもたない c *)
  | BVal 'c 'v      (* c.v *)

(* JSON の値。 *)
datatype json = JNull | JBool bool | JNum int | JStr string
  | JArr "json list" | JObj "(string \<times> json) list"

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

(* モデルの構成要素と健全性条件。's は図の状態の型（glue が与える）、
   'e は辺の一時的な ID（EdgeEphemeralID）の型で、1回のビルドの中で1本の辺を指す。
   _finite は有限モード、_infinite は無限モードの構成要素であり、接尾辞のないものは両モードで同じである。
   無限モードの入力子はチャネルの型のすべての値を受け付ける述語なので、ここには現れない。 *)
locale model =
  fixes init_finite         :: "'s list"                                          (* 初期化子 *)
    and init_infinite       :: "'s \<Rightarrow> bool"
    and states              :: "state_id list"                                    (* 状態列挙子 *)
    and decl                :: "state_id \<Rightarrow> (var_name \<times> type_name) list"            (* 状態宣言子 *)
    and state_id            :: "'s \<Rightarrow> state_id"                                    (* 状態 ID 子 *)
    (* 辺列挙子：遷移元・辺・遷移先の組をすべて並べる。終端の辺の遷移先は None である。 *)
    and edges               :: "(state_id \<times> 'e \<times> state_id option) list"
    (* ラベル子：辺の名前と、値を束縛する前のイベント。終端の辺のイベントは Tick である。 *)
    and label               :: "'e \<Rightarrow> edge_name \<times> ('c, 'v) event"
    (* 送信値子：c!束縛名 の辺と事前状態から、束縛名の値を返す。それ以外の辺では使わない。 *)
    and send_finite         :: "'e \<Rightarrow> 's \<Rightarrow> 'v"
    and send_infinite       :: "'e \<Rightarrow> 's \<Rightarrow> 'v"
    (* 入力子：チャネルで試す受信の値。事前状態によらない。 *)
    and input_finite        :: "'c \<Rightarrow> 'v list"
    and guard_finite        :: "'e \<Rightarrow> 's \<Rightarrow> ('c, 'v) bound_event \<Rightarrow> bool"         (* ガード評価子 *)
    and guard_infinite      :: "'e \<Rightarrow> 's \<Rightarrow> ('c, 'v) bound_event \<Rightarrow> bool"
    (* 構造ガード評価子：値は、遷移元の状態宣言子の順の状態変数の値、続いてチャネルパラメータである。
       事前条件：各値が対応する型の DEFS の deserialize で値になる。 *)
    and guard_json_finite   :: "'e \<Rightarrow> json list \<Rightarrow> bool"
    and guard_json_infinite :: "'e \<Rightarrow> json list \<Rightarrow> bool"
    and guard_tree          :: "'e \<Rightarrow> gtree"                                       (* ガード構造子 *)
    and leaves_finite       :: "'e \<Rightarrow> 's \<Rightarrow> ('c, 'v) bound_event \<Rightarrow> bool list"    (* ガード解析子 *)
    and trans_finite        :: "'e \<Rightarrow> 's \<Rightarrow> ('c, 'v) bound_event \<Rightarrow> 's list"      (* 遷移子 *)
    and trans_infinite      :: "'e \<Rightarrow> 's \<Rightarrow> ('c, 'v) bound_event \<Rightarrow> 's \<Rightarrow> bool"
  assumes init_sound:   "s \<in> set init_finite \<Longrightarrow> init_infinite s"
    and send_sound:     "send_finite e s = send_infinite e s"
    and guard_sound:    "guard_finite e s b = guard_infinite e s b"
    and guard_json_sound: "guard_json_finite e js = guard_json_infinite e js"
    and leaves_numbered: "leaf_ids (guard_tree e) = [0..<length (leaves_finite e s b)]"
    and leaves_sound:   "guard_finite e s b = evaluate (guard_tree e) (leaves_finite e s b)"
    and trans_sound:    "s' \<in> set (trans_finite e s b) \<Longrightarrow> trans_infinite e s b s'"

(* 葉の番号がすべて 0 の構文木は、葉が2つ以上あるとき leaves_numbered を満たさない。 *)
lemma "leaf_ids (And [Leaf 0, Leaf 0]) \<noteq> [0..<2]"
  by (simp add: upt_rec)

end
