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
    Tau "('c, 'v) event option"  (* tau：隠蔽した辺では Some に元のイベント（original）をもつ *)
  | Tick                         (* ✓ *)
  | Sig 'c                       (* チャネルパラメータをもたない c *)
  | Lit 'c 'v                    (* c.リテラル：'v はリテラルの値 *)
  | Send 'c                      (* c!式：送る値は送信値子が与える *)
  | Recv 'c                      (* c?識別子 *)

(* 値を束縛したイベント。 *)
datatype ('c, 'v) bound_event =
    BTau "('c, 'v) bound_event option"  (* tau：隠蔽した辺では Some に元のイベントを束縛したものをもつ *)
  | BTick                               (* ✓ *)
  | BSig 'c                             (* チャネルパラメータをもたない c *)
  | BVal 'c 'v                          (* c.v *)

(* 有限モードの束縛：送信値 v と入力子から、束縛したイベントのリストを返す。 *)
fun bind :: "'v \<Rightarrow> ('c \<Rightarrow> 'v list) \<Rightarrow> ('c, 'v) event \<Rightarrow> ('c, 'v) bound_event list" where
  "bind v inp (Tau None) = [BTau None]"
| "bind v inp (Tau (Some e)) = map (\<lambda>b. BTau (Some b)) (bind v inp e)"
| "bind v inp Tick = [BTick]"
| "bind v inp (Sig c) = [BSig c]"
| "bind v inp (Lit c x) = [BVal c x]"
| "bind v inp (Send c) = [BVal c v]"
| "bind v inp (Recv c) = map (BVal c) (inp c)"

(* 無限モードの束縛：受信の値はチャネルの型のすべての値である。 *)
fun binds :: "'v \<Rightarrow> ('c, 'v) event \<Rightarrow> ('c, 'v) bound_event \<Rightarrow> bool" where
  "binds v (Tau None) b \<longleftrightarrow> b = BTau None"
| "binds v (Tau (Some e)) b \<longleftrightarrow> (\<exists>b'. b = BTau (Some b') \<and> binds v e b')"
| "binds v Tick b \<longleftrightarrow> b = BTick"
| "binds v (Sig c) b \<longleftrightarrow> b = BSig c"
| "binds v (Lit c x) b \<longleftrightarrow> b = BVal c x"
| "binds v (Send c) b \<longleftrightarrow> b = BVal c v"
| "binds v (Recv c) b \<longleftrightarrow> (\<exists>x. b = BVal c x)"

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

(* モードによらない構成要素：図の構造。's は図の状態の型（glue が与える）、
   'e は辺の一時的な ID（EdgeEphemeralID）の型で、1回のビルドの中で1本の辺を指す。 *)
locale model_struct =
  fixes states     :: "state_id list"                                    (* 状態列挙子 *)
    and decl       :: "state_id \<Rightarrow> (var_name \<times> type_name) list"            (* 状態宣言子 *)
    and state_id   :: "'s \<Rightarrow> state_id"                                    (* 状態 ID 子 *)
    (* 辺列挙子：遷移元・辺・遷移先の組をすべて並べる。終端の辺の遷移先は None である。 *)
    and edges      :: "(state_id \<times> 'e \<times> state_id option) list"
    (* ラベル子：辺の名前と、値を束縛する前のイベント。 *)
    and label      :: "'e \<Rightarrow> edge_name \<times> ('c, 'v) event"
    and guard_tree :: "'e \<Rightarrow> gtree"                                       (* ガード構造子 *)
    (* 状態の直列化子：状態変数の値を、状態宣言子の順に DEFS の serialize で JSON にしたもの。 *)
    and ser_state  :: "'s \<Rightarrow> json list"
    (* チャネルパラメータの直列化子：チャネルパラメータがあればその JSON の1要素、なければ空。 *)
    and ser_param  :: "('c, 'v) bound_event \<Rightarrow> json list"
  assumes edges_distinct: "distinct (map (\<lambda>(_, e, _). e) edges)"
    and names_distinct:   "distinct (map (\<lambda>(_, e, _). fst (label e)) edges)"
    and end_is_tick:      "(p, e, q) \<in> set edges \<Longrightarrow> (q = None) = (snd (label e) = Tick)"
    and src_declared:     "(p, e, q) \<in> set edges \<Longrightarrow> p \<in> set states"
    and dst_declared:     "(p, e, Some d) \<in> set edges \<Longrightarrow> d \<in> set states"

(* 有限モードの構成要素。 *)
locale model_finite = model_struct +
  fixes init_finite       :: "'s list"                                          (* 初期化子 *)
    (* 送信値子：c!式 の辺と事前状態から、式の値を返す。それ以外の辺の値は束縛に使わない。 *)
    and send_finite       :: "'e \<Rightarrow> 's \<Rightarrow> 'v"
    (* 入力子：チャネルで試す受信の値。事前状態によらない。 *)
    and input_finite      :: "'c \<Rightarrow> 'v list"
    and guard_finite      :: "'e \<Rightarrow> 's \<Rightarrow> ('c, 'v) bound_event \<Rightarrow> bool"         (* ガード評価子 *)
    (* 構造ガード評価子：ガード評価子を、状態とチャネルパラメータの JSON で評価する。 *)
    and guard_json_finite :: "'e \<Rightarrow> json list \<Rightarrow> bool"
    and leaves_finite     :: "'e \<Rightarrow> 's \<Rightarrow> ('c, 'v) bound_event \<Rightarrow> bool list"    (* ガード解析子 *)
    and trans_finite      :: "'e \<Rightarrow> 's \<Rightarrow> ('c, 'v) bound_event \<Rightarrow> 's list"      (* 遷移子 *)
  assumes init_finite_declared: "s \<in> set init_finite \<Longrightarrow> state_id s \<in> set states"
    and leaves_numbered:  "leaf_ids (guard_tree e) = [0..<length (leaves_finite e s b)]"
    and leaves_sound:     "guard_finite e s b = evaluate (guard_tree e) (leaves_finite e s b)"
    and guard_json_finite_sound:
      "b \<in> set (bind (send_finite e s) input_finite (snd (label e))) \<Longrightarrow>
       guard_json_finite e (ser_state s @ ser_param b) = guard_finite e s b"
    and trans_finite_lands:
      "(p, e, Some q) \<in> set edges \<Longrightarrow> state_id s = p \<Longrightarrow> s' \<in> set (trans_finite e s b) \<Longrightarrow> state_id s' = q"

(* 無限モードの構成要素。無限モードの入力子はチャネルの型のすべての値を受け付ける述語なので、ここには現れない。 *)
locale model_infinite = model_struct +
  fixes init_infinite       :: "'s \<Rightarrow> bool"
    and send_infinite       :: "'e \<Rightarrow> 's \<Rightarrow> 'v"
    and guard_infinite      :: "'e \<Rightarrow> 's \<Rightarrow> ('c, 'v) bound_event \<Rightarrow> bool"
    and guard_json_infinite :: "'e \<Rightarrow> json list \<Rightarrow> bool"
    and trans_infinite      :: "'e \<Rightarrow> 's \<Rightarrow> ('c, 'v) bound_event \<Rightarrow> 's \<Rightarrow> bool"
  assumes init_infinite_declared: "init_infinite s \<Longrightarrow> state_id s \<in> set states"
    and guard_json_infinite_sound:
      "binds (send_infinite e s) (snd (label e)) b \<Longrightarrow>
       guard_json_infinite e (ser_state s @ ser_param b) = guard_infinite e s b"
    and trans_infinite_lands:
      "(p, e, Some q) \<in> set edges \<Longrightarrow> state_id s = p \<Longrightarrow> trans_infinite e s b s' \<Longrightarrow> state_id s' = q"

(* 両モードを与えるモデル：有限モードは無限モードの標本である。 *)
locale model =
  model_finite states decl state_id edges label guard_tree ser_state ser_param
    init_finite send_finite input_finite guard_finite guard_json_finite leaves_finite trans_finite +
  model_infinite states decl state_id edges label guard_tree ser_state ser_param
    init_infinite send_infinite guard_infinite guard_json_infinite trans_infinite
  for states decl state_id edges label guard_tree ser_state ser_param
    init_finite send_finite input_finite guard_finite guard_json_finite leaves_finite trans_finite
    init_infinite send_infinite guard_infinite guard_json_infinite trans_infinite +
  assumes init_sound:  "s \<in> set init_finite \<Longrightarrow> init_infinite s"
    and send_sound:    "send_finite e s = send_infinite e s"
    and guard_sound:   "guard_finite e s b = guard_infinite e s b"
    and trans_sound:   "s' \<in> set (trans_finite e s b) \<Longrightarrow> trans_infinite e s b s'"

(* 有限モードの束縛は無限モードの束縛に含まれる。 *)
lemma bind_binds: "b \<in> set (bind v inp e) \<Longrightarrow> binds v e b"
  by (induct v inp e arbitrary: b rule: bind.induct) auto

(* 葉の番号がすべて 0 の構文木は、葉が2つ以上あるとき leaves_numbered を満たさない。 *)
lemma "leaf_ids (And [Leaf 0, Leaf 0]) \<noteq> [0..<2]"
  by (simp add: upt_rec)

end
