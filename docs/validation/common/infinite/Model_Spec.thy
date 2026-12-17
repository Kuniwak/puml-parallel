theory Model_Spec imports Main begin

(* 状態 ID：図で状態に付けた別名（state "Running" as running の running）。表示の名前ではない。 *)
type_synonym state_id = string
(* 状態変数の名前と、状態変数の型の名前。 *)
type_synonym var_name = string
type_synonym type_name = string
(* 辺の名前（INTERNAL_REPRESENTATION_ja.md#辺の名前）。ビルドをまたいで1本の辺を指す。 *)
type_synonym edge_name = string

(* 値を束縛する前のイベント。'n は名前（イベント・チャネル・辞書の名前）の型、'v はチャネルパラメータの型である。 *)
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
  | BInst 'v "('n, 'v) bound_event"     (* キー k のインスタンスの、局所の図のイベントを束縛したもの *)

(* 内部イベント：最も外側の構成子が BTau の束縛したイベントは、中身によらず内部イベントである。 *)
fun internal :: "('n, 'v) bound_event \<Rightarrow> bool" where
  "internal (BTau _) = True"
| "internal _ = False"

(* 有限モードの束縛：送信値 v、キー列挙子 keys、入力子 inp から、束縛したイベントのリストを返す。
   v は、それまでに束縛したキーのリスト（外側のインスタンスのキーが先）から送る値を返す。
   インスタンスのイベントは、キーを辞書のキー列挙子の値に束縛し、局所の図のイベントをその形で束縛する。 *)
fun bind :: "('v list \<Rightarrow> 'v) \<Rightarrow> ('n \<Rightarrow> 'v list) \<Rightarrow> ('n \<Rightarrow> 'v list) \<Rightarrow> ('n, 'v) event \<Rightarrow> ('n, 'v) bound_event list" where
  "bind v keys inp (Tau None) = [BTau None]"
| "bind v keys inp (Tau (Some e)) = map (\<lambda>b. BTau (Some b)) (bind v keys inp e)"
| "bind v keys inp Tick = [BTick]"
| "bind v keys inp (Sig c) = [BSig c]"
| "bind v keys inp (Lit c x) = [BVal c x]"
| "bind v keys inp (Send c) = [BVal c (v [])]"
| "bind v keys inp (Recv c) = map (BVal c) (inp c)"
| "bind v keys inp (Inst d e) = concat (map (\<lambda>k. map (BInst k) (bind (\<lambda>ks. v (k # ks)) keys inp e)) (keys d))"

(* 無限モードの束縛：受信の値とキーは、その型のすべての値である。 *)
fun binds :: "('v list \<Rightarrow> 'v) \<Rightarrow> ('n, 'v) event \<Rightarrow> ('n, 'v) bound_event \<Rightarrow> bool" where
  "binds v (Tau None) b \<longleftrightarrow> b = BTau None"
| "binds v (Tau (Some e)) b \<longleftrightarrow> (\<exists>b'. b = BTau (Some b') \<and> binds v e b')"
| "binds v Tick b \<longleftrightarrow> b = BTick"
| "binds v (Sig c) b \<longleftrightarrow> b = BSig c"
| "binds v (Lit c x) b \<longleftrightarrow> b = BVal c x"
| "binds v (Send c) b \<longleftrightarrow> b = BVal c (v [])"
| "binds v (Recv c) b \<longleftrightarrow> (\<exists>x. b = BVal c x)"
| "binds v (Inst d e) b \<longleftrightarrow> (\<exists>k b'. b = BInst k b' \<and> binds (\<lambda>ks. v (k # ks)) e b')"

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
    and label      :: "'e \<Rightarrow> edge_name \<times> ('n, 'v) event"
    and guard_tree :: "'e \<Rightarrow> gtree"                                       (* ガード構造子 *)
    (* 状態の直列化子：状態変数の値を、状態宣言子の順に DEFS の serialize で JSON にしたもの。 *)
    and ser_state  :: "'s \<Rightarrow> json list"
    (* チャネルパラメータの直列化子：束縛したイベントのチャネルパラメータを1つにつき JSON の1要素として並べる。
       インスタンスのイベントでは外側のインスタンスのキーから順に並べ、局所の図のイベントのチャネルパラメータを最後に置く。 *)
    and ser_param  :: "('n, 'v) bound_event \<Rightarrow> json list"
    (* 辺のヒント（ANNOTATION_ja.md#csdf-hint-reads-と-csdf-hint-writes）：reads と writes。None は宣言がないことを表す。 *)
    and reads      :: "'e \<Rightarrow> var_name list option"
    and writes     :: "'e \<Rightarrow> var_name list option"
  assumes edges_distinct: "distinct (map (\<lambda>(_, e, _). e) edges)"
    and names_distinct:   "distinct (map (\<lambda>(_, e, _). fst (label e)) edges)"
    and end_is_tick:      "(p, e, q) \<in> set edges \<Longrightarrow> (q = None) = (snd (label e) = Tick)"
    and src_declared:     "(p, e, q) \<in> set edges \<Longrightarrow> p \<in> set states"
    and dst_declared:     "(p, e, Some d) \<in> set edges \<Longrightarrow> d \<in> set states"
    (* 隠蔽した辺の束縛したイベントのチャネルパラメータは、元のイベントのチャネルパラメータである。
       隠蔽はガードを変えず、ガードは元のイベントが束縛したチャネルパラメータを読むので、構造ガード評価子はそれを JSON から読む。 *)
    and ser_param_hidden: "ser_param (BTau (Some b)) = ser_param b"

(* 有限モードの構成要素。 *)
locale model_finite = model_struct +
  fixes init_finite       :: "'s list"                                          (* 初期化子 *)
    (* 送信値子：c!式 の辺と事前状態と束縛したキーのリスト（外側のインスタンスのキーが先）から、式の値を返す。
       それ以外の辺の値は束縛に使わない。 *)
    and send_finite       :: "'e \<Rightarrow> 's \<Rightarrow> 'v list \<Rightarrow> 'v"
    (* キー列挙子：辞書の名前から、インスタンスのイベントのキーとして試す値を返す。事前状態によらない。 *)
    and keys_finite       :: "'n \<Rightarrow> 'v list"
    (* 入力子：チャネルで試す受信の値。事前状態によらない。 *)
    and input_finite      :: "'n \<Rightarrow> 'v list"
    and guard_finite      :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) bound_event \<Rightarrow> bool"         (* ガード評価子 *)
    (* 構造ガード評価子：ガード評価子を、状態とチャネルパラメータの JSON で評価する。 *)
    and guard_json_finite :: "'e \<Rightarrow> json list \<Rightarrow> bool"
    and leaves_finite     :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) bound_event \<Rightarrow> bool list"    (* ガード解析子 *)
    and trans_finite      :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) bound_event \<Rightarrow> 's list"      (* 遷移子 *)
  assumes init_finite_declared: "s \<in> set init_finite \<Longrightarrow> state_id s \<in> set states"
    and leaves_numbered:  "leaf_ids (guard_tree e) = [0..<length (leaves_finite e s b)]"
    and leaves_sound:     "guard_finite e s b = evaluate (guard_tree e) (leaves_finite e s b)"
    and guard_json_finite_sound:
      "b \<in> set (bind (send_finite e s) keys_finite input_finite (snd (label e))) \<Longrightarrow>
       guard_json_finite e (ser_state s @ ser_param b) = guard_finite e s b"
    and trans_finite_lands:
      "(p, e, Some q) \<in> set edges \<Longrightarrow> state_id s = p \<Longrightarrow> s' \<in> set (trans_finite e s b) \<Longrightarrow> state_id s' = q"

(* 無限モードの構成要素。無限モードの入力子とキー列挙子はその型のすべての値を受け付ける述語なので、ここには現れない。 *)
locale model_infinite = model_struct +
  fixes init_infinite       :: "'s \<Rightarrow> bool"
    and send_infinite       :: "'e \<Rightarrow> 's \<Rightarrow> 'v list \<Rightarrow> 'v"
    and guard_infinite      :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) bound_event \<Rightarrow> bool"
    and guard_json_infinite :: "'e \<Rightarrow> json list \<Rightarrow> bool"
    and trans_infinite      :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) bound_event \<Rightarrow> 's \<Rightarrow> bool"
  assumes init_infinite_declared: "init_infinite s \<Longrightarrow> state_id s \<in> set states"
    and guard_json_infinite_sound:
      "binds (send_infinite e s) (snd (label e)) b \<Longrightarrow>
       guard_json_infinite e (ser_state s @ ser_param b) = guard_infinite e s b"
    and trans_infinite_lands:
      "(p, e, Some q) \<in> set edges \<Longrightarrow> state_id s = p \<Longrightarrow> trans_infinite e s b s' \<Longrightarrow> state_id s' = q"

(* 両モードを与えるモデル：有限モードは無限モードの標本である。 *)
locale model =
  model_finite states decl state_id edges label guard_tree ser_state ser_param reads writes
    init_finite send_finite keys_finite input_finite guard_finite guard_json_finite leaves_finite trans_finite +
  model_infinite states decl state_id edges label guard_tree ser_state ser_param reads writes
    init_infinite send_infinite guard_infinite guard_json_infinite trans_infinite
  for states decl state_id edges label guard_tree ser_state ser_param reads writes
    init_finite send_finite keys_finite input_finite guard_finite guard_json_finite leaves_finite trans_finite
    init_infinite send_infinite guard_infinite guard_json_infinite trans_infinite +
  assumes init_sound:  "s \<in> set init_finite \<Longrightarrow> init_infinite s"
    and send_sound:    "send_finite e s ks = send_infinite e s ks"
    and guard_sound:   "guard_finite e s b = guard_infinite e s b"
    and trans_sound:   "s' \<in> set (trans_finite e s b) \<Longrightarrow> trans_infinite e s b s'"

(* 状態 s の状態変数 x の値の JSON。状態の直列化子は、状態宣言子の順に状態変数の値を並べる。 *)
definition var_json :: "(state_id \<Rightarrow> (var_name \<times> type_name) list) \<Rightarrow> ('s \<Rightarrow> state_id) \<Rightarrow> ('s \<Rightarrow> json list) \<Rightarrow> 's \<Rightarrow> var_name \<Rightarrow> json option" where
  "var_json decl sid ser s x = map_of (zip (map fst (decl (sid s))) (ser s)) x"

(* 辺のヒントの意味：有界モデル検査ドライバーは、有限モードのモデルがこれを満たすと仮定して状態空間を削減する。
   ユーザーがこれを保証し、ツールは確かめない。宣言のない辺には何も課さない。
   writes：遷移で writes にない状態変数の値は変わらない。
   reads：reads の状態変数の値が等しい、同じ状態の2つの事前状態では、同じ束縛したイベントについて、
   ガードの値、送る値、事後状態の書き換える状態変数（writes の宣言がなければすべての状態変数）の値の組の集合が等しい。 *)
locale model_hints = model_finite +
  assumes writes_sound:
      "writes e = Some ws \<Longrightarrow> s' \<in> set (trans_finite e s b) \<Longrightarrow> x \<notin> set ws \<Longrightarrow>
       var_json decl state_id ser_state s' x = var_json decl state_id ser_state s x"
    and reads_sound:
      "reads e = Some rs \<Longrightarrow> state_id s1 = state_id s2 \<Longrightarrow>
       (\<forall>x \<in> set rs. var_json decl state_id ser_state s1 x = var_json decl state_id ser_state s2 x) \<Longrightarrow>
       guard_finite e s1 b = guard_finite e s2 b \<and> send_finite e s1 ks = send_finite e s2 ks \<and>
       (\<lambda>s'. map (var_json decl state_id ser_state s') (case writes e of Some ws \<Rightarrow> ws | None \<Rightarrow> map fst (decl (state_id s'))))
         ` set (trans_finite e s1 b) =
       (\<lambda>s'. map (var_json decl state_id ser_state s') (case writes e of Some ws \<Rightarrow> ws | None \<Rightarrow> map fst (decl (state_id s'))))
         ` set (trans_finite e s2 b)"

(* 有限モードの束縛は無限モードの束縛に含まれる。 *)
lemma bind_binds: "b \<in> set (bind v keys inp e) \<Longrightarrow> binds v e b"
  by (induct v keys inp e arbitrary: b rule: bind.induct) auto

end
