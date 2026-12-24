theory Model_Of_IR_Spec imports IR_Spec Model_Spec begin

(* 変数の名前からその値への部分写像。'v は、型の違う値をまとめて指す、理論のための型である。 *)
type_synonym 'v env = "string \<Rightarrow> 'v option"

(* 内部表現の1本の辺：開始の辺、開始の辺でも終端の辺でもない辺、終端の辺のどれか。 *)
datatype 'exp ir_edge = StartE "'exp start_edge_t" | EdgeE "'exp edge_t" | EndE end_edge

(* 辺の、遷移元の状態 ID、遷移先の状態 ID、名前、イベントパターン、ヒント。 *)
primrec src_of :: "'exp ir_edge \<Rightarrow> state_id option" where
  "src_of (StartE i) = None" | "src_of (EdgeE i) = Some (e_src i)" | "src_of (EndE i) = Some (t_src i)"
primrec dst_of :: "'exp ir_edge \<Rightarrow> state_id option" where
  "dst_of (StartE i) = Some (s_dst i)" | "dst_of (EdgeE i) = Some (e_dst i)" | "dst_of (EndE i) = None"
primrec ir_name_of :: "'exp ir_edge \<Rightarrow> IR_Spec.edge_name" where
  "ir_name_of (StartE i) = s_name i" | "ir_name_of (EdgeE i) = e_name i" | "ir_name_of (EndE i) = t_name i"
primrec pattern_of :: "'exp ir_edge \<Rightarrow> 'exp event_pattern_t" where
  "pattern_of (StartE i) = event_pattern_t.Tau None" | "pattern_of (EdgeE i) = e_pattern i" | "pattern_of (EndE i) = event_pattern_t.Tick"
primrec reads_of :: "'exp ir_edge \<Rightarrow> var_name list" where
  "reads_of (StartE i) = []" | "reads_of (EdgeE i) = e_reads i" | "reads_of (EndE i) = []"
primrec writes_of :: "'exp ir_edge \<Rightarrow> var_name list" where
  "writes_of (StartE i) = []" | "writes_of (EdgeE i) = e_writes i" | "writes_of (EndE i) = []"

(* イベントパターンとその元のイベントパターンのうち、フィールドをもたないものの名前の集合。 *)
fun plain_of :: "'exp event_pattern_t \<Rightarrow> chan_name set" where
  "plain_of (EvName c) = {c}"
| "plain_of (event_pattern_t.Tau (Some p)) = plain_of p"
| "plain_of _ = {}"

(* イベントパターンかその元のイベントパターンが受信フィールドをもつとき、そのチャネルと受信変数。 *)
fun recv_of :: "'exp event_pattern_t \<Rightarrow> (chan_name \<times> string) option" where
  "recv_of (Recv c x) = Some (c, x)"
| "recv_of (event_pattern_t.Tau (Some p)) = recv_of p"
| "recv_of _ = None"

(* 内部表現の1つの表現 M と、M の言語と、言語グルーが選ぶデータの表し方。
   'exp は M の言語の式の型、denotes_ で始まる引数は意味関数であり、state_view・event_view・edge_of は言語グルーが選ぶ。 *)
locale ir_model_base =
  fixes M               :: "'exp model_t"                   (* 内部表現の1つの表現 *)
    and denotes_type    :: "ty \<Rightarrow> 'v set"                    (* 型の意味関数：型の値の集合 *)
    and denotes_literal :: "'exp \<Rightarrow> 'v"                      (* リテラルの意味関数 *)
    and denotes_send    :: "'exp \<Rightarrow> 'v env \<Rightarrow> 'v"             (* 送る式の意味関数：事前の状態変数の値を受ける *)
    and denotes_leaf    :: "'exp \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> bool"  (* 葉の式の意味関数：受信変数と事前の状態変数の値を受ける *)
    and tree_of         :: "'exp \<Rightarrow> 'exp tree"               (* ガードの式の、論理結合子で分けた構文木 *)
    and name_text       :: "IR_Spec.edge_name \<Rightarrow> edge_name"  (* 辺の名前の文字列 *)
    and state_view      :: "'s \<Rightarrow> state_id \<times> 'v env"         (* 状態が表す、状態 ID と状態変数の値 *)
    and event_view      :: "'a \<Rightarrow> chan_name \<times> 'v option"     (* 可視イベントが表す、名前とフィールドの値 *)
    and edge_of         :: "'edge_id \<Rightarrow> 'exp ir_edge"        (* 辺の一時的な ID が指す辺 *)
begin

(* 状態 s の、状態変数の値。 *)
abbreviation vars :: "'s \<Rightarrow> 'v env" where "vars s \<equiv> snd (state_view s)"

(* 状態空間：M の状態宣言ごとの、状態 ID と、宣言した状態変数のすべてに宣言した型の値を与える写像の組。 *)
definition StateSpace :: "(state_id \<times> 'v env) set" where
  "StateSpace = {(q, r). \<exists>st. (q, st) \<in> set (m_states M) \<and> dom r = fst ` set (st_vars st) \<and>
                         (\<forall>(x, t) \<in> set (st_vars st). \<exists>v \<in> denotes_type t. r x = Some v)}"

(* M の可視イベントの全体（CSPm の Events）：フィールドをもたないイベントの名前と、チャネルの名前とフィールドの型の値の組。 *)
definition Events :: "(chan_name \<times> 'v option) set" where
  "Events = {(c, None) |c. \<exists>i \<in> set (m_edges M). c \<in> plain_of (e_pattern i)} \<union>
            {(c, Some v) |c v. \<exists>t. (c, t) \<in> set (m_channels M) \<and> v \<in> denotes_type t}"

(* 開始の辺でない辺の集合。 *)
definition Edges :: "'exp ir_edge set" where "Edges = EdgeE ` set (m_edges M) \<union> EndE ` set (m_ends M)"

(* イベントパターンの意味関数：イベントパターンと事前の状態変数の値から、それが表すイベントと受信変数の値の組の集合を決める。
   この集合のイベントは、可視イベントを、名前とフィールドの値の組で書く。 *)
fun denotes_event_pattern :: "'exp event_pattern_t \<Rightarrow> 'v env \<Rightarrow> ((chan_name \<times> 'v option) event \<times> 'v env) set" where
  "denotes_event_pattern (EvName c) r = {(Visible (c, None), Map.empty)}"
| "denotes_event_pattern (Chan c l) r = {(Visible (c, Some (denotes_literal l)), Map.empty)}"
| "denotes_event_pattern (Send c x) r = {(Visible (c, Some (denotes_send x r)), Map.empty)}"
| "denotes_event_pattern (Recv c x) r = {(Visible (c, Some v), [x \<mapsto> v]) |v. \<exists>t. (c, t) \<in> set (m_channels M) \<and> v \<in> denotes_type t}"
| "denotes_event_pattern (event_pattern_t.Tau None) r = {(event.Tau None, Map.empty)}"
| "denotes_event_pattern (event_pattern_t.Tau (Some p)) r = {(event.Tau (Some a), m) |a m. (Visible a, m) \<in> denotes_event_pattern p r}"
| "denotes_event_pattern event_pattern_t.Tick r = {(event.Tick, Map.empty)}"

(* e は状態 s から出る辺である。 *)
definition outgoing :: "'edge_id \<Rightarrow> 's \<Rightarrow> bool" where
  "outgoing e s \<longleftrightarrow> edge_of e \<in> Edges \<and> src_of (edge_of e) = Some (fst (state_view s))"
(* b は e の s でのイベントであり、そのとき受信変数の値は m である。
   map_event event_view b は、b の可視イベントを、それが表す名前とフィールドの値の組で書いたイベントである。 *)
definition occurs :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 'v env \<Rightarrow> bool" where
  "occurs e s b m \<longleftrightarrow> (map_event event_view b, m) \<in> denotes_event_pattern (pattern_of (edge_of e)) (vars s)"
(* 辺のガードの、葉の式を葉とする構文木。終端の辺のガードは空である。 *)
definition guard_of :: "'edge_id \<Rightarrow> 'exp tree" where
  "guard_of e = (case edge_of e of EdgeE i \<Rightarrow> tree_of (e_guard i) | _ \<Rightarrow> Op (list_all id) [])"
(* 受信変数の値が m であるときの、e の s でのガードの真偽値。 *)
definition holds :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'v env \<Rightarrow> bool" where
  "holds e s m \<longleftrightarrow> evaluate (\<lambda>l. denotes_leaf l m (vars s)) (guard_of e)"

(* 状態 ID 子 *)
definition pre_state_id :: "'s \<Rightarrow> bool" where "pre_state_id s \<longleftrightarrow> True"
definition post_state_id :: "'s \<Rightarrow> state_id \<Rightarrow> bool" where "post_state_id s y \<longleftrightarrow> y = fst (state_view s)"

(* 辺列挙子 *)
definition post_edges :: "(state_id \<times> 'edge_id \<times> state_id option) list \<Rightarrow> bool" where
  "post_edges y \<longleftrightarrow> distinct (map (\<lambda>(_, e, _). edge_of e) y) \<and>
                   (\<lambda>(p, e, q). (Some p, edge_of e, q)) ` set y = (\<lambda>i. (src_of i, i, dst_of i)) ` Edges"

(* 開始の辺 *)
definition post_start_edge :: "'edge_id \<Rightarrow> bool" where "post_start_edge y \<longleftrightarrow> edge_of y = StartE (m_start M)"

(* 辺命名子 *)
definition pre_edge_name :: "'edge_id \<Rightarrow> bool" where "pre_edge_name e \<longleftrightarrow> edge_of e \<in> insert (StartE (m_start M)) Edges"
definition post_edge_name :: "'edge_id \<Rightarrow> edge_name \<Rightarrow> bool" where "post_edge_name e y \<longleftrightarrow> y = name_text (ir_name_of (edge_of e))"

(* イベント判定子 *)
definition pre_is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" where "pre_is_event e s b \<longleftrightarrow> outgoing e s"
definition post_is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool \<Rightarrow> bool" where "post_is_event e s b y \<longleftrightarrow> y = (\<exists>m. occurs e s b m)"

(* ガード評価子：両モードに共通である。 *)
definition pre_guard :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" where "pre_guard e s b \<longleftrightarrow> outgoing e s \<and> (\<exists>m. occurs e s b m)"
definition post_guard :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool \<Rightarrow> bool" where
  "post_guard e s b y \<longleftrightarrow> (\<forall>m. occurs e s b m \<longrightarrow> y = holds e s m)"

(* 遷移子の事前条件：両モードに共通である。 *)
definition pre_trans :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" where
  "pre_trans e s b \<longleftrightarrow> outgoing e s \<and> dst_of (edge_of e) \<noteq> None \<and> (\<exists>m. occurs e s b m \<and> holds e s m)"

end

(* 有限モードの構成要素の事前条件と事後条件（DbC）。 *)
locale ir_model_finite = ir_model_base M denotes_type denotes_literal denotes_send denotes_leaf tree_of name_text state_view event_view edge_of
  for M :: "'exp model_t" and denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of name_text
    and state_view :: "'s \<Rightarrow> state_id \<times> 'v env" and event_view :: "'a \<Rightarrow> chan_name \<times> 'v option" and edge_of :: "'edge_id \<Rightarrow> 'exp ir_edge" +
  fixes denotes_post_finite :: "'exp \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env list"  (* 有限モードの事後条件の意味関数：受信変数と事前の状態変数の値を受け、事後の状態変数の値のリストを返す *)
    and input               :: "chan_name \<Rightarrow> 'v list"                   (* DEFS の入力子 *)
begin

(* ガード構造子：y は、ガードの構文木の葉の式を、左から順に 0, 1, 2, \<dots> の番号に替えた木である。
   すなわち、y の葉の番号 i を i 番目の葉の式に替えた木は、論理結合子も含めて、ガードの構文木に等しい。 *)
definition pre_guard_tree_finite :: "'edge_id \<Rightarrow> bool" where "pre_guard_tree_finite e \<longleftrightarrow> edge_of e \<in> Edges"
definition post_guard_tree_finite :: "'edge_id \<Rightarrow> gtree \<Rightarrow> bool" where
  "post_guard_tree_finite e y \<longleftrightarrow> leaves_of y = [0..<length (leaves_of (guard_of e))] \<and>
                                map_tree (\<lambda>i. leaves_of (guard_of e) ! i) y = guard_of e"

(* 辺のヒント *)
definition pre_hints_finite :: "'edge_id \<Rightarrow> bool" where "pre_hints_finite e \<longleftrightarrow> edge_of e \<in> Edges \<and> (\<forall>i. edge_of e \<noteq> StartE i)"
definition post_reads_finite :: "'edge_id \<Rightarrow> var_name list \<Rightarrow> bool" where "post_reads_finite e y \<longleftrightarrow> y = reads_of (edge_of e)"
definition post_writes_finite :: "'edge_id \<Rightarrow> var_name list \<Rightarrow> bool" where "post_writes_finite e y \<longleftrightarrow> y = writes_of (edge_of e)"

(* 初期化子 *)
definition post_init_finite :: "'s list \<Rightarrow> bool" where
  "post_init_finite y \<longleftrightarrow> map state_view y = map (Pair (s_dst (m_start M))) (denotes_post_finite (s_post (m_start M)) Map.empty Map.empty)"

(* イベント列挙子 *)
definition pre_events_finite :: "'edge_id \<Rightarrow> 's \<Rightarrow> bool" where "pre_events_finite e s \<longleftrightarrow> outgoing e s"
definition post_events_finite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event list \<Rightarrow> bool" where
  "post_events_finite e s y \<longleftrightarrow> (case recv_of (pattern_of (edge_of e)) of
       Some (c, x) \<Rightarrow> list_all2 (\<lambda>v b. occurs e s b [x \<mapsto> v]) (input c) y
     | None \<Rightarrow> (\<exists>b. y = [b] \<and> occurs e s b Map.empty))"

(* ガード解析子：事前条件はガード評価子と同じである。 *)
definition post_leaves_finite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool list \<Rightarrow> bool" where
  "post_leaves_finite e s b y \<longleftrightarrow> (\<forall>m. occurs e s b m \<longrightarrow> y = map (\<lambda>l. denotes_leaf l m (vars s)) (leaves_of (guard_of e)))"

(* 遷移子 *)
definition post_trans_finite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's list \<Rightarrow> bool" where
  "post_trans_finite e s b y \<longleftrightarrow> (\<forall>i m. edge_of e = EdgeE i \<longrightarrow> occurs e s b m \<longrightarrow>
     map state_view y = map (Pair (e_dst i)) (denotes_post_finite (e_post i) m (vars s)))"

end

(* 無限モードの構成要素の事前条件と事後条件（DbC）。 *)
locale ir_model_infinite = ir_model_base M denotes_type denotes_literal denotes_send denotes_leaf tree_of name_text state_view event_view edge_of
  for M :: "'exp model_t" and denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of name_text
    and state_view :: "'s \<Rightarrow> state_id \<times> 'v env" and event_view :: "'a \<Rightarrow> chan_name \<times> 'v option" and edge_of :: "'edge_id \<Rightarrow> 'exp ir_edge" +
  fixes denotes_post_infinite :: "'exp \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> bool"  (* 無限モードの事後条件の意味関数：受信変数・事前の状態変数・事後の状態変数の値を受ける *)
begin

(* 初期化子 *)
definition pre_init_infinite :: "'s \<Rightarrow> bool" where "pre_init_infinite s \<longleftrightarrow> True"
definition post_init_infinite :: "'s \<Rightarrow> bool \<Rightarrow> bool" where
  "post_init_infinite s y \<longleftrightarrow> y = (fst (state_view s) = s_dst (m_start M) \<and> denotes_post_infinite (s_post (m_start M)) Map.empty Map.empty (vars s))"

(* 遷移子 *)
definition post_trans_infinite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's \<Rightarrow> bool \<Rightarrow> bool" where
  "post_trans_infinite e s b s' y \<longleftrightarrow> (\<forall>i m. edge_of e = EdgeE i \<longrightarrow> occurs e s b m \<longrightarrow>
     y = (fst (state_view s') = e_dst i \<and> denotes_post_infinite (e_post i) m (vars s) (vars s')))"

end

(* 内部表現 M から生成したモデルの、モードによらない構成要素。 *)
locale model_base_of_ir = ir_model_base M denotes_type denotes_literal denotes_send denotes_leaf tree_of name_text state_view event_view edge_of
  for M :: "'exp model_t" and denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of name_text
    and state_view :: "'s \<Rightarrow> state_id \<times> 'v env" and event_view :: "'a \<Rightarrow> chan_name \<times> 'v option" and edge_of :: "'edge_id \<Rightarrow> 'exp ir_edge" +
  fixes state_id   :: "'s \<Rightarrow> state_id"
    and edges      :: "(state_id \<times> 'edge_id \<times> state_id option) list"
    and start_edge :: "'edge_id"
    and edge_name  :: "'edge_id \<Rightarrow> edge_name"
    and is_event   :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"
  assumes ir_names:   "distinct (map name_text (s_name (m_start M) # map e_name (m_edges M) @ map t_name (m_ends M)))"
    and ir_no_tick:   "i \<in> set (m_edges M) \<Longrightarrow> e_pattern i \<noteq> event_pattern_t.Tick"
    and state_view_ok:   "inj state_view" "StateSpace \<subseteq> range state_view"
    and event_view_ok:   "inj event_view" "Events \<subseteq> range event_view"
    and state_id_ok:  "pre_state_id s \<Longrightarrow> post_state_id s (state_id s)"
    and edges_ok:     "post_edges edges"
    and start_ok:     "post_start_edge start_edge"
    and name_ok:      "pre_edge_name e \<Longrightarrow> post_edge_name e (edge_name e)"
    and is_event_ok:  "pre_is_event e s b \<Longrightarrow> post_is_event e s b (is_event e s b)"

(* 内部表現 M から生成した有限モードのモデル。 *)
locale model_finite_of_ir = model_base_of_ir M denotes_type denotes_literal denotes_send denotes_leaf tree_of name_text state_view event_view edge_of
    state_id edges start_edge edge_name is_event +
  ir_model_finite M denotes_type denotes_literal denotes_send denotes_leaf tree_of name_text state_view event_view edge_of denotes_post_finite input
  for M :: "'exp model_t" and denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of name_text
    and state_view :: "'s \<Rightarrow> state_id \<times> 'v env" and event_view :: "'a \<Rightarrow> chan_name \<times> 'v option" and edge_of :: "'edge_id \<Rightarrow> 'exp ir_edge"
    and state_id edges start_edge edge_name is_event denotes_post_finite input +
  fixes guard_tree_finite :: "'edge_id \<Rightarrow> gtree"
    and reads_finite      :: "'edge_id \<Rightarrow> var_name list"
    and writes_finite     :: "'edge_id \<Rightarrow> var_name list"
    and init_finite       :: "'s list"
    and events_finite     :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event list"
    and guard_finite      :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"
    and leaves_finite     :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool list"
    and trans_finite      :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's list"
  assumes tree_ok:    "pre_guard_tree_finite e \<Longrightarrow> post_guard_tree_finite e (guard_tree_finite e)"
    and reads_ok:   "pre_hints_finite e \<Longrightarrow> post_reads_finite e (reads_finite e)"
    and writes_ok:  "pre_hints_finite e \<Longrightarrow> post_writes_finite e (writes_finite e)"
    and init_ok:    "post_init_finite init_finite"
    and events_ok:  "pre_events_finite e s \<Longrightarrow> post_events_finite e s (events_finite e s)"
    and guard_ok:   "pre_guard e s b \<Longrightarrow> post_guard e s b (guard_finite e s b)"
    and leaves_ok:  "pre_guard e s b \<Longrightarrow> post_leaves_finite e s b (leaves_finite e s b)"
    and trans_ok:   "pre_trans e s b \<Longrightarrow> post_trans_finite e s b (trans_finite e s b)"

(* インスタンスの操作の事前条件と事後条件（DbC）。 *)
locale ir_model_instances = ir_model_base M denotes_type denotes_literal denotes_send denotes_leaf tree_of name_text state_view event_view edge_of
  for M :: "'exp model_t" and denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of name_text
    and state_view :: "'s \<Rightarrow> state_id \<times> 'v env" and event_view :: "'a \<Rightarrow> chan_name \<times> 'v option" and edge_of :: "'edge_id \<Rightarrow> 'exp ir_edge" +
  fixes denotes_key :: "'exp \<Rightarrow> 'v env \<Rightarrow> 'v"                       (* キーの式の意味関数：受信変数の値を受ける *)
    and dict_view   :: "'v \<Rightarrow> 'v \<Rightarrow> (state_id \<times> 'v env) option"     (* 辞書の値が、キーごとにもつインスタンス *)
    and key_view    :: "'key \<Rightarrow> 'v"                                (* キーが表す値 *)
    and local_view  :: "'local \<Rightarrow> 'v env"                          (* 局所の状態変数の値 *)
begin

(* 辺が動かすインスタンスを並べたもの。 *)
definition moves_of :: "'edge_id \<Rightarrow> 'exp move_t list" where "moves_of e = (case edge_of e of EdgeE i \<Rightarrow> e_moves i | _ \<Rightarrow> [])"
(* インスタンスを保持する辞書の名前を、外側の辞書から順に並べたものの全体。 *)
definition DictPaths :: "var_name list set" where "DictPaths = {map fst (mv_path v) |v. \<exists>i \<in> set (m_edges M). v \<in> set (e_moves i)}"
(* 場所のキーを、キーが表す値に替えたもの。 *)
abbreviation path_view :: "'key inst_path \<Rightarrow> 'v inst_path" where "path_view p \<equiv> map (\<lambda>(d, k). (d, key_view k)) p"

(* 状態変数の値 r の中の、場所 p のインスタンス。 *)
fun instance_at :: "'v inst_path \<Rightarrow> 'v env \<Rightarrow> (state_id \<times> 'v env) option" where
  "instance_at [] r = None"
| "instance_at ((d, k) # p) r = (case r d of None \<Rightarrow> None | Some D \<Rightarrow>
     if p = [] then dict_view D k else case dict_view D k of None \<Rightarrow> None | Some (q, u) \<Rightarrow> instance_at p u)"

(* 状態変数の値 r' は、r の場所 p のインスタンスだけを y に替えたものである。y が None のとき、p のインスタンスを除いたものである。 *)
fun put_at :: "'v inst_path \<Rightarrow> (state_id \<times> 'v env) option \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> bool" where
  "put_at [] y r r' \<longleftrightarrow> False"
| "put_at ((d, k) # p) y r r' \<longleftrightarrow> (\<exists>D D'. r d = Some D \<and> r' = r(d \<mapsto> D') \<and> (\<forall>j. j \<noteq> k \<longrightarrow> dict_view D' j = dict_view D j) \<and>
     (if p = [] then dict_view D' k = y
      else \<exists>q u u'. dict_view D k = Some (q, u) \<and> dict_view D' k = Some (q, u') \<and> put_at p y u u'))"

(* インスタンス列挙子 *)
definition pre_instances_finite :: "'s \<Rightarrow> bool" where "pre_instances_finite s \<longleftrightarrow> True"
definition post_instances_finite :: "'s \<Rightarrow> ('key inst_path \<times> state_id \<times> 'local) list \<Rightarrow> bool" where
  "post_instances_finite s y \<longleftrightarrow> distinct (map fst y) \<and>
     (\<lambda>(p, q, l). (path_view p, q, local_view l)) ` set y = {(p, x). map fst p \<in> DictPaths \<and> instance_at p (vars s) = Some x}"

(* インスタンス設定子 *)
definition pre_put_instance_finite :: "'key inst_path \<Rightarrow> (state_id \<times> 'local) option \<Rightarrow> 's \<Rightarrow> bool" where
  "pre_put_instance_finite p y s \<longleftrightarrow> map fst p \<in> DictPaths \<and>
     (\<exists>r'. (fst (state_view s), r') \<in> StateSpace \<and> put_at (path_view p) (map_option (map_prod id local_view) y) (vars s) r')"
definition post_put_instance_finite :: "'key inst_path \<Rightarrow> (state_id \<times> 'local) option \<Rightarrow> 's \<Rightarrow> 's \<Rightarrow> bool" where
  "post_put_instance_finite p y s s' \<longleftrightarrow> fst (state_view s') = fst (state_view s) \<and>
     put_at (path_view p) (map_option (map_prod id local_view) y) (vars s) (vars s')"

(* 移動列挙子 *)
definition pre_moves_finite :: "'edge_id \<Rightarrow> 'a event \<Rightarrow> bool" where "pre_moves_finite e b \<longleftrightarrow> (\<exists>s m. outgoing e s \<and> occurs e s b m)"
definition post_moves_finite :: "'edge_id \<Rightarrow> 'a event \<Rightarrow> ('key inst_path \<times> state_id option \<times> state_id option) list \<Rightarrow> bool" where
  "post_moves_finite e b y \<longleftrightarrow> (\<forall>s m. outgoing e s \<longrightarrow> occurs e s b m \<longrightarrow>
     map (\<lambda>(p, q, q'). (path_view p, q, q')) y =
     map (\<lambda>v. (map (\<lambda>(d, k). (d, denotes_key k m)) (mv_path v), mv_src v, mv_dst v)) (moves_of e))"

end

(* 内部表現 M から生成した有限モードのモデルの、インスタンスの操作。 *)
locale model_instances_of_ir = ir_model_instances M denotes_type denotes_literal denotes_send denotes_leaf tree_of name_text state_view event_view edge_of
    denotes_key dict_view key_view local_view
  for M :: "'exp model_t" and denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of name_text
    and state_view :: "'s \<Rightarrow> state_id \<times> 'v env" and event_view :: "'a \<Rightarrow> chan_name \<times> 'v option" and edge_of :: "'edge_id \<Rightarrow> 'exp ir_edge"
    and denotes_key dict_view and key_view :: "'key \<Rightarrow> 'v" and local_view :: "'local \<Rightarrow> 'v env" +
  fixes instances_finite    :: "'s \<Rightarrow> ('key inst_path \<times> state_id \<times> 'local) list"
    and put_instance_finite :: "'key inst_path \<Rightarrow> (state_id \<times> 'local) option \<Rightarrow> 's \<Rightarrow> 's"
    and moves_finite        :: "'edge_id \<Rightarrow> 'a event \<Rightarrow> ('key inst_path \<times> state_id option \<times> state_id option) list"
  assumes key_view_ok:   "inj key_view"
    and local_view_ok: "inj local_view"
    and instances_ok:  "pre_instances_finite s \<Longrightarrow> post_instances_finite s (instances_finite s)"
    and put_ok:        "pre_put_instance_finite p y s \<Longrightarrow> post_put_instance_finite p y s (put_instance_finite p y s)"
    and moves_ok:      "pre_moves_finite e b \<Longrightarrow> post_moves_finite e b (moves_finite e b)"

(* 内部表現 M から生成した無限モードのモデル。 *)
locale model_infinite_of_ir = model_base_of_ir M denotes_type denotes_literal denotes_send denotes_leaf tree_of name_text state_view event_view edge_of
    state_id edges start_edge edge_name is_event +
  ir_model_infinite M denotes_type denotes_literal denotes_send denotes_leaf tree_of name_text state_view event_view edge_of denotes_post_infinite
  for M :: "'exp model_t" and denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of name_text
    and state_view :: "'s \<Rightarrow> state_id \<times> 'v env" and event_view :: "'a \<Rightarrow> chan_name \<times> 'v option" and edge_of :: "'edge_id \<Rightarrow> 'exp ir_edge"
    and state_id edges start_edge edge_name is_event denotes_post_infinite +
  fixes init_infinite  :: "'s \<Rightarrow> bool"
    and guard_infinite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"
    and trans_infinite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's \<Rightarrow> bool"
  assumes state_view_onto: "range state_view = StateSpace"
    and init_ok:    "pre_init_infinite s \<Longrightarrow> post_init_infinite s (init_infinite s)"
    and guard_ok:   "pre_guard e s b \<Longrightarrow> post_guard e s b (guard_infinite e s b)"
    and trans_ok:   "pre_trans e s b \<Longrightarrow> post_trans_infinite e s b s' (trans_infinite e s b s')"

(* 内部表現 M から生成し、両モードを与えるモデル。両モードは、モードによらない構成要素を共有する。
   有限モードの事後条件の意味関数が返すリストの各要素 r' について、無限モードの事後条件の意味関数は r' に対して真を返す。
   この理論は、この条件を次の2つに対してのみ課す：開始の辺の事後条件（init_post_sound）と、
   無限モードで到達可能な状態から出る辺の、ガードを真とするイベントに対する事後条件（trans_post_sound）。 *)
locale model_both_of_ir =
  fin: model_finite_of_ir M denotes_type denotes_literal denotes_send denotes_leaf tree_of name_text state_view event_view edge_of
    state_id edges start_edge edge_name is_event denotes_post_finite input
    guard_tree_finite reads_finite writes_finite init_finite events_finite guard_finite leaves_finite trans_finite +
  inf: model_infinite_of_ir M denotes_type denotes_literal denotes_send denotes_leaf tree_of name_text state_view event_view edge_of
    state_id edges start_edge edge_name is_event denotes_post_infinite init_infinite guard_infinite trans_infinite
  for M :: "'exp model_t" and denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of name_text
    and state_view :: "'s \<Rightarrow> state_id \<times> 'v env" and event_view :: "'a \<Rightarrow> chan_name \<times> 'v option" and edge_of :: "'edge_id \<Rightarrow> 'exp ir_edge"
    and state_id edges start_edge edge_name is_event denotes_post_finite input
    guard_tree_finite reads_finite writes_finite init_finite events_finite guard_finite leaves_finite trans_finite
    denotes_post_infinite init_infinite guard_infinite trans_infinite +
  assumes init_post_sound: "r' \<in> set (denotes_post_finite (s_post (m_start M)) Map.empty Map.empty) \<Longrightarrow>
       denotes_post_infinite (s_post (m_start M)) Map.empty Map.empty r'"
    and trans_post_sound: "lts_reach init_infinite (step_of state_id edges is_event guard_infinite trans_infinite) s \<Longrightarrow>
       fin.outgoing e s \<Longrightarrow> fin.occurs e s b m \<Longrightarrow> fin.holds e s m \<Longrightarrow> edge_of e = EdgeE i \<Longrightarrow>
       r' \<in> set (denotes_post_finite (e_post i) m (fin.vars s)) \<Longrightarrow> denotes_post_infinite (e_post i) m (fin.vars s) r'"

end
