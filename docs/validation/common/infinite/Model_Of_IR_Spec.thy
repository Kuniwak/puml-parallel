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
primrec edge_name_of :: "'exp ir_edge \<Rightarrow> IR_Spec.edge_name" where
  "edge_name_of (StartE i) = s_name i" | "edge_name_of (EdgeE i) = e_name i" | "edge_name_of (EndE i) = t_name i"
primrec pattern_of :: "'exp ir_edge \<Rightarrow> 'exp event_pattern_t" where
  "pattern_of (StartE i) = event_pattern_t.Tau None" | "pattern_of (EdgeE i) = e_pattern i" | "pattern_of (EndE i) = event_pattern_t.Tick"
primrec reads_of :: "'exp ir_edge \<Rightarrow> var_name list" where
  "reads_of (StartE i) = []" | "reads_of (EdgeE i) = e_reads i" | "reads_of (EndE i) = []"
primrec writes_of :: "'exp ir_edge \<Rightarrow> var_name list" where
  "writes_of (StartE i) = []" | "writes_of (EdgeE i) = e_writes i" | "writes_of (EndE i) = []"

(* イベントパターンとその元のイベントパターンのうち、フィールドをもたないものの名前の集合。 *)
fun fieldless_names_of :: "'exp event_pattern_t \<Rightarrow> chan_name set" where
  "fieldless_names_of (EvName c) = {c}"
| "fieldless_names_of (event_pattern_t.Tau (Some p)) = fieldless_names_of p"
| "fieldless_names_of _ = {}"

(* イベントパターンかその元のイベントパターンが受信フィールドをもつとき、そのチャネルと受信変数。 *)
fun recv_of :: "'exp event_pattern_t \<Rightarrow> (chan_name \<times> string) option" where
  "recv_of (Recv c x) = Some (c, x)"
| "recv_of (event_pattern_t.Tau (Some p)) = recv_of p"
| "recv_of _ = None"

(* 内部表現の1つの表現 M と、M の言語と、言語グルーが選ぶデータの表し方。
   'exp は M の言語の式の型、denotes_ で始まる引数は意味関数であり、state_view・event_view・edge_of は言語グルーが選ぶ。 *)
locale ir_model_base =
  fixes M               :: "'exp ir_t"                      (* 内部表現の1つの表現 *)
    and denotes_type    :: "ty \<Rightarrow> 'v set"                    (* 型の意味関数：型の値の集合 *)
    and denotes_literal :: "'exp \<Rightarrow> 'v"                      (* リテラルの意味関数 *)
    and denotes_send    :: "'exp \<Rightarrow> 'v env \<Rightarrow> 'v"             (* 送る値の式の意味関数：事前の状態変数の値を受ける *)
    and denotes_leaf    :: "'exp \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> bool"  (* 葉の式の意味関数：受信変数と事前の状態変数の値を受ける *)
    and tree_of         :: "'exp \<Rightarrow> 'exp tree"               (* ガードの式の、論理結合子で分けた構文木 *)
    and edge_name_text  :: "IR_Spec.edge_name \<Rightarrow> edge_name"  (* 辺の名前の文字列 *)
    and state_view      :: "'s \<Rightarrow> state_id \<times> 'v env"         (* 状態が表す、状態 ID と状態変数の値 *)
    and event_view      :: "'a \<Rightarrow> chan_name \<times> 'v option"     (* 可視イベントが表す、名前とフィールドの値 *)
    and edge_of         :: "'edge_id \<Rightarrow> 'exp ir_edge"        (* 辺の一時的な ID が指す辺 *)
begin

(* 状態 s の、状態変数の値。 *)
abbreviation env_of :: "'s \<Rightarrow> 'v env" where "env_of s \<equiv> snd (state_view s)"

(* 状態空間：M の状態宣言ごとの、状態 ID と、宣言した状態変数のすべてに宣言した型の値を与える写像の組。 *)
definition StateSpace :: "(state_id \<times> 'v env) set" where
  "StateSpace = {(q, r). \<exists>st. (q, st) \<in> set (ir_states M) \<and> dom r = fst ` set (st_vars st) \<and>
                         (\<forall>(x, t) \<in> set (st_vars st). \<exists>v \<in> denotes_type t. r x = Some v)}"

(* 状態の型の値のうち、StateSpace の要素を表すものの集合。未束縛の事後状態は、この集合の要素でない。 *)
definition States :: "'s set" where "States = {s. state_view s \<in> StateSpace}"

(* M の可視イベントの全体（CSPm の Events）：フィールドをもたないイベントの名前と、チャネルの名前とフィールドの型の値の組。 *)
definition Events :: "(chan_name \<times> 'v option) set" where
  "Events = {(c, None) |c. \<exists>i \<in> set (ir_edges M). c \<in> fieldless_names_of (e_pattern i)} \<union>
            {(c, Some v) |c v. \<exists>t. (c, t) \<in> set (ir_channels M) \<and> v \<in> denotes_type t}"

(* 開始の辺でない辺の集合。 *)
definition Edges :: "'exp ir_edge set" where "Edges = EdgeE ` set (ir_edges M) \<union> EndE ` set (ir_ends M)"

(* イベントパターンの意味関数：イベントパターンと事前の状態変数の値から、それが表すイベントと受信変数の値の組の集合を決める。
   この集合のイベントは、可視イベントを、名前とフィールドの値の組で書く。 *)
fun denotes_event_pattern :: "'exp event_pattern_t \<Rightarrow> 'v env \<Rightarrow> ((chan_name \<times> 'v option) event \<times> 'v env) set" where
  "denotes_event_pattern (EvName c) r = {(Visible (c, None), Map.empty)}"
| "denotes_event_pattern (Chan c l) r = {(Visible (c, Some (denotes_literal l)), Map.empty)}"
| "denotes_event_pattern (Send c x) r = {(Visible (c, Some (denotes_send x r)), Map.empty)}"
| "denotes_event_pattern (Recv c x) r = {(Visible (c, Some v), [x \<mapsto> v]) |v. \<exists>t. (c, t) \<in> set (ir_channels M) \<and> v \<in> denotes_type t}"
| "denotes_event_pattern (event_pattern_t.Tau None) r = {(event.Tau None, Map.empty)}"
| "denotes_event_pattern (event_pattern_t.Tau (Some p)) r = {(event.Tau (Some a), m) |a m. (Visible a, m) \<in> denotes_event_pattern p r}"
| "denotes_event_pattern event_pattern_t.Tick r = {(event.Tick, Map.empty)}"

(* e は状態 s から出る辺である。 *)
definition outgoing :: "'edge_id \<Rightarrow> 's \<Rightarrow> bool" where
  "outgoing e s \<longleftrightarrow> edge_of e \<in> Edges \<and> src_of (edge_of e) = Some (fst (state_view s))"
(* b は e の s でのイベントであり、そのとき受信変数の値は m である。
   map_event event_view b は、b の可視イベントを、それが表す名前とフィールドの値の組で書いたイベントである。 *)
definition occurs :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 'v env \<Rightarrow> bool" where
  "occurs e s b m \<longleftrightarrow> (map_event event_view b, m) \<in> denotes_event_pattern (pattern_of (edge_of e)) (env_of s)"
(* b は e の s でのイベントである。
   たとえば、イベントパターンが vend の辺では vend だけが、c?x の辺ではチャネル c の型のすべての値 v についての c.v がイベントであり、DEFS の入力子によらない。 *)
definition event_at :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" where "event_at e s b \<longleftrightarrow> (\<exists>m. occurs e s b m)"
(* 辺のガードの、葉の式を葉とする構文木。終端の辺のガードは空である。 *)
definition guard_tree_of :: "'edge_id \<Rightarrow> 'exp tree" where
  "guard_tree_of e = (case edge_of e of EdgeE i \<Rightarrow> tree_of (e_guard i) | _ \<Rightarrow> Op (list_all id) [])"
(* 受信変数の値が m であるときの、e の s でのガードの真偽値。 *)
definition guard_true :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'v env \<Rightarrow> bool" where
  "guard_true e s m \<longleftrightarrow> denotes_guard_tree (guard_tree_of e) (\<lambda>l. denotes_leaf l m (env_of s))"

(* 状態 ID 子 *)
definition pre_state_id :: "'s \<Rightarrow> bool" where "pre_state_id s \<longleftrightarrow> True"
definition post_state_id :: "'s \<Rightarrow> state_id \<Rightarrow> bool" where "post_state_id s y \<longleftrightarrow> y = fst (state_view s)"

(* 辺列挙子 *)
definition sound_edges :: "(state_id \<times> 'edge_id \<times> state_id option) list \<Rightarrow> bool" where
  "sound_edges y \<longleftrightarrow> distinct (map (\<lambda>(_, e, _). edge_of e) y) \<and>
                   (\<lambda>(p, e, q). (Some p, edge_of e, q)) ` set y = (\<lambda>i. (src_of i, i, dst_of i)) ` Edges"

(* 開始の辺 *)
definition sound_start_edge :: "'edge_id \<Rightarrow> bool" where "sound_start_edge y \<longleftrightarrow> edge_of y = StartE (ir_start M)"

(* 辺命名子 *)
definition pre_edge_name :: "'edge_id \<Rightarrow> bool" where "pre_edge_name e \<longleftrightarrow> edge_of e \<in> insert (StartE (ir_start M)) Edges"
definition post_edge_name :: "'edge_id \<Rightarrow> edge_name \<Rightarrow> bool" where "post_edge_name e y \<longleftrightarrow> y = edge_name_text (edge_name_of (edge_of e))"

(* イベント判定子 *)
definition pre_is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" where "pre_is_event e s b \<longleftrightarrow> s \<in> States \<and> outgoing e s"
definition post_is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool \<Rightarrow> bool" where "post_is_event e s b y \<longleftrightarrow> y = event_at e s b"

(* ガード評価子：両モードに共通である。
   事前条件の event_at e s b は、e のイベントでない b を除く（例：イベントパターンが vend の辺では coin.3 を除く）。 *)
definition pre_guard :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" where "pre_guard e s b \<longleftrightarrow> s \<in> States \<and> outgoing e s \<and> event_at e s b"
definition post_guard :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool \<Rightarrow> bool" where
  "post_guard e s b y \<longleftrightarrow> (\<forall>m. occurs e s b m \<longrightarrow> y = guard_true e s m)"

(* s は States の要素であり、e は s から出る、終端の辺でない辺であり、b は、e のガードが真である、e の s でのイベントである。 *)
definition enabled :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" where
  "enabled e s b \<longleftrightarrow> s \<in> States \<and> outgoing e s \<and> dst_of (edge_of e) \<noteq> None \<and> (\<exists>m. occurs e s b m \<and> guard_true e s m)"

end

(* 有限モードの構成要素の事前条件と事後条件（DbC）と、値の健全性条件。 *)
locale ir_model_finite = ir_model_base M denotes_type denotes_literal denotes_send denotes_leaf tree_of edge_name_text state_view event_view edge_of
  for M :: "'exp ir_t" and denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of edge_name_text
    and state_view :: "'s \<Rightarrow> state_id \<times> 'v env" and event_view :: "'a \<Rightarrow> chan_name \<times> 'v option" and edge_of :: "'edge_id \<Rightarrow> 'exp ir_edge" +
  fixes denotes_post_finite :: "'exp \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env list"  (* 有限モードの事後条件の意味関数：受信変数と事前の状態変数の値を受け、事後の状態変数の値のリストを返す *)
    and input               :: "chan_name \<Rightarrow> 'v list"                   (* DEFS の入力子 *)
begin

(* ガード構造子：y は、ガードの構文木の葉の式を、左から順に 0, 1, 2, … の番号に替えた木である。
   すなわち、y の葉の番号 i を i 番目の葉の式に替えた木は、論理結合子も含めて、ガードの構文木に等しい。 *)
definition pre_guard_tree_finite :: "'edge_id \<Rightarrow> bool" where "pre_guard_tree_finite e \<longleftrightarrow> edge_of e \<in> Edges"
definition post_guard_tree_finite :: "'edge_id \<Rightarrow> gtree \<Rightarrow> bool" where
  "post_guard_tree_finite e y \<longleftrightarrow> leaves_of y = [0..<length (leaves_of (guard_tree_of e))] \<and>
                                map_tree (\<lambda>i. leaves_of (guard_tree_of e) ! i) y = guard_tree_of e"

(* 辺のヒント *)
definition pre_reads_finite :: "'edge_id \<Rightarrow> bool" where "pre_reads_finite e \<longleftrightarrow> edge_of e \<in> Edges"
definition post_reads_finite :: "'edge_id \<Rightarrow> var_name list \<Rightarrow> bool" where "post_reads_finite e y \<longleftrightarrow> y = reads_of (edge_of e)"
definition pre_writes_finite :: "'edge_id \<Rightarrow> bool" where "pre_writes_finite e \<longleftrightarrow> edge_of e \<in> Edges"
definition post_writes_finite :: "'edge_id \<Rightarrow> var_name list \<Rightarrow> bool" where "post_writes_finite e y \<longleftrightarrow> y = writes_of (edge_of e)"

(* 初期化子 *)
definition sound_init_finite :: "'s list \<Rightarrow> bool" where
  "sound_init_finite y \<longleftrightarrow> map state_view y = map (Pair (s_dst (ir_start M))) (denotes_post_finite (s_post (ir_start M)) Map.empty Map.empty)"

(* イベント列挙子 *)
definition pre_events_finite :: "'edge_id \<Rightarrow> 's \<Rightarrow> bool" where "pre_events_finite e s \<longleftrightarrow> s \<in> States \<and> outgoing e s"
definition post_events_finite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event list \<Rightarrow> bool" where
  "post_events_finite e s y \<longleftrightarrow> (case recv_of (pattern_of (edge_of e)) of
       Some (c, x) \<Rightarrow> list_all2 (\<lambda>v b. occurs e s b [x \<mapsto> v]) (input c) y
     | None \<Rightarrow> (\<exists>b. y = [b] \<and> occurs e s b Map.empty))"

(* ガード解析子：y は葉ごとの要素をもち、None でない要素は葉の真偽値である。ガードの真偽値は、None である葉の真偽値によらない。
   どの葉が None であるかは、対象言語の処理系が定める（MODEL_ja.md#不明な葉）。 *)
definition pre_leaves_finite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" where "pre_leaves_finite e s b \<longleftrightarrow> s \<in> States \<and> outgoing e s \<and> event_at e s b"
definition post_leaves_finite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> leaves \<Rightarrow> bool" where
  "post_leaves_finite e s b y \<longleftrightarrow> (\<forall>m. occurs e s b m \<longrightarrow>
     list_all2 (\<lambda>x l. x = None \<or> x = Some (denotes_leaf l m (env_of s))) y (leaves_of (guard_tree_of e)) \<and>
     (\<forall>t v. post_guard_tree_finite e t \<longrightarrow> v \<in> possible_leaf_values y \<longrightarrow> denotes_guard_tree t v = guard_true e s m))"

(* 遷移子 *)
definition pre_trans_finite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" where "pre_trans_finite e s b \<longleftrightarrow> enabled e s b"
definition post_trans_finite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's list \<Rightarrow> bool" where
  "post_trans_finite e s b y \<longleftrightarrow> (\<forall>i m. edge_of e = EdgeE i \<longrightarrow> occurs e s b m \<longrightarrow>
     map state_view y = map (Pair (e_dst i)) (denotes_post_finite (e_post i) m (env_of s)))"

end

(* 無限モードの構成要素の事前条件と事後条件（DbC）。 *)
locale ir_model_infinite = ir_model_base M denotes_type denotes_literal denotes_send denotes_leaf tree_of edge_name_text state_view event_view edge_of
  for M :: "'exp ir_t" and denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of edge_name_text
    and state_view :: "'s \<Rightarrow> state_id \<times> 'v env" and event_view :: "'a \<Rightarrow> chan_name \<times> 'v option" and edge_of :: "'edge_id \<Rightarrow> 'exp ir_edge" +
  fixes denotes_post_infinite :: "'exp \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> bool"  (* 無限モードの事後条件の意味関数：受信変数・事前の状態変数・事後の状態変数の値を受ける *)
begin

(* 初期化子 *)
definition pre_init_infinite :: "'s \<Rightarrow> bool" where "pre_init_infinite s \<longleftrightarrow> True"
definition post_init_infinite :: "'s \<Rightarrow> bool \<Rightarrow> bool" where
  "post_init_infinite s y \<longleftrightarrow> y = (fst (state_view s) = s_dst (ir_start M) \<and> denotes_post_infinite (s_post (ir_start M)) Map.empty Map.empty (env_of s))"

(* 遷移子 *)
definition pre_trans_infinite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's \<Rightarrow> bool" where "pre_trans_infinite e s b s' \<longleftrightarrow> enabled e s b"
definition post_trans_infinite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's \<Rightarrow> bool \<Rightarrow> bool" where
  "post_trans_infinite e s b s' y \<longleftrightarrow> (\<forall>i m. edge_of e = EdgeE i \<longrightarrow> occurs e s b m \<longrightarrow>
     y = (fst (state_view s') = e_dst i \<and> denotes_post_infinite (e_post i) m (env_of s) (env_of s')))"

end

(* 内部表現 M から生成したモデルの、図の構造。 *)
locale model_structure_of_ir = ir_model_base M denotes_type denotes_literal denotes_send denotes_leaf tree_of edge_name_text state_view event_view edge_of
  for M :: "'exp ir_t" and denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of edge_name_text
    and state_view :: "'s \<Rightarrow> state_id \<times> 'v env" and event_view :: "'a \<Rightarrow> chan_name \<times> 'v option" and edge_of :: "'edge_id \<Rightarrow> 'exp ir_edge" +
  fixes state_id   :: "'s \<Rightarrow> state_id"
    and edges      :: "(state_id \<times> 'edge_id \<times> state_id option) list"
    and start_edge :: "'edge_id"
    and edge_name  :: "'edge_id \<Rightarrow> edge_name"
    and is_event   :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"
  assumes ir_names:   "distinct (map edge_name_text (s_name (ir_start M) # map e_name (ir_edges M) @ map t_name (ir_ends M)))"
    and ir_no_tick:   "i \<in> set (ir_edges M) \<Longrightarrow> e_pattern i \<noteq> event_pattern_t.Tick"
    and state_view_ok:   "inj state_view" "StateSpace \<subseteq> range state_view"
    and event_view_ok:   "inj event_view" "Events \<subseteq> range event_view"
    and state_id_ok:  "pre_state_id s \<Longrightarrow> post_state_id s (state_id s)"
    and edges_ok:     "sound_edges edges"
    and start_ok:     "sound_start_edge start_edge"
    and name_ok:      "pre_edge_name e \<Longrightarrow> post_edge_name e (edge_name e)"
    and is_event_ok:  "pre_is_event e s b \<Longrightarrow> post_is_event e s b (is_event e s b)"

(* 内部表現 M から生成した有限モードのモデルの、遷移と辺のヒント。 *)
locale model_finite_steps_of_ir = model_structure_of_ir M denotes_type denotes_literal denotes_send denotes_leaf tree_of edge_name_text state_view event_view edge_of
    state_id edges start_edge edge_name is_event +
  ir_model_finite M denotes_type denotes_literal denotes_send denotes_leaf tree_of edge_name_text state_view event_view edge_of denotes_post_finite input
  for M :: "'exp ir_t" and denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of edge_name_text
    and state_view :: "'s \<Rightarrow> state_id \<times> 'v env" and event_view :: "'a \<Rightarrow> chan_name \<times> 'v option" and edge_of :: "'edge_id \<Rightarrow> 'exp ir_edge"
    and state_id edges start_edge edge_name is_event denotes_post_finite input +
  fixes guard_tree_finite :: "'edge_id \<Rightarrow> gtree"
    and reads_finite      :: "'edge_id \<Rightarrow> var_name list"
    and writes_finite     :: "'edge_id \<Rightarrow> var_name list"
    and init_finite       :: "'s list"
    and events_finite     :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event list"
    and guard_finite      :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"
    and leaves_finite     :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> leaves"
    and trans_finite      :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's list"
  assumes tree_ok:    "pre_guard_tree_finite e \<Longrightarrow> post_guard_tree_finite e (guard_tree_finite e)"
    and reads_ok:   "pre_reads_finite e \<Longrightarrow> post_reads_finite e (reads_finite e)"
    and writes_ok:  "pre_writes_finite e \<Longrightarrow> post_writes_finite e (writes_finite e)"
    and init_ok:    "sound_init_finite init_finite"
    and events_ok:  "pre_events_finite e s \<Longrightarrow> post_events_finite e s (events_finite e s)"
    and guard_ok:   "pre_guard e s b \<Longrightarrow> post_guard e s b (guard_finite e s b)"
    and leaves_ok:  "pre_leaves_finite e s b \<Longrightarrow> post_leaves_finite e s b (leaves_finite e s b)"
    and trans_ok:   "pre_trans_finite e s b \<Longrightarrow> post_trans_finite e s b (trans_finite e s b)"

(* 内部表現 M から生成した無限モードのモデルの、遷移。 *)
locale model_infinite_steps_of_ir = model_structure_of_ir M denotes_type denotes_literal denotes_send denotes_leaf tree_of edge_name_text state_view event_view edge_of
    state_id edges start_edge edge_name is_event +
  ir_model_infinite M denotes_type denotes_literal denotes_send denotes_leaf tree_of edge_name_text state_view event_view edge_of denotes_post_infinite
  for M :: "'exp ir_t" and denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of edge_name_text
    and state_view :: "'s \<Rightarrow> state_id \<times> 'v env" and event_view :: "'a \<Rightarrow> chan_name \<times> 'v option" and edge_of :: "'edge_id \<Rightarrow> 'exp ir_edge"
    and state_id edges start_edge edge_name is_event denotes_post_infinite +
  fixes init_infinite  :: "'s \<Rightarrow> bool"
    and guard_infinite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"
    and trans_infinite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's \<Rightarrow> bool"
  assumes state_view_onto: "range state_view = StateSpace"
    and init_ok:    "pre_init_infinite s \<Longrightarrow> post_init_infinite s (init_infinite s)"
    and guard_ok:   "pre_guard e s b \<Longrightarrow> post_guard e s b (guard_infinite e s b)"
    and trans_ok:   "pre_trans_infinite e s b s' \<Longrightarrow> post_trans_infinite e s b s' (trans_infinite e s b s')"

(* 内部表現 M から生成し、両モードを与えるモデルの、遷移。両モードは、モードによらない構成要素を共有する。
   有限モードの事後条件の意味関数が返すリストの各要素 r' について、無限モードの事後条件の意味関数は r' に対して真を返す。
   この理論は、この条件を次の2つに対してのみ課す：開始の辺の事後条件（init_post_sound）と、
   無限モードで到達可能な状態から出る辺の、ガードを真とするイベントに対する事後条件（trans_post_sound）。 *)
locale model_both_steps_of_ir =
  fin: model_finite_steps_of_ir M denotes_type denotes_literal denotes_send denotes_leaf tree_of edge_name_text state_view event_view edge_of
    state_id edges start_edge edge_name is_event denotes_post_finite input
    guard_tree_finite reads_finite writes_finite init_finite events_finite guard_finite leaves_finite trans_finite +
  inf: model_infinite_steps_of_ir M denotes_type denotes_literal denotes_send denotes_leaf tree_of edge_name_text state_view event_view edge_of
    state_id edges start_edge edge_name is_event denotes_post_infinite init_infinite guard_infinite trans_infinite
  for M :: "'exp ir_t" and denotes_type :: "ty \<Rightarrow> 'v set" and denotes_literal denotes_send denotes_leaf tree_of edge_name_text
    and state_view :: "'s \<Rightarrow> state_id \<times> 'v env" and event_view :: "'a \<Rightarrow> chan_name \<times> 'v option" and edge_of :: "'edge_id \<Rightarrow> 'exp ir_edge"
    and state_id edges start_edge edge_name is_event denotes_post_finite input
    guard_tree_finite reads_finite writes_finite init_finite events_finite guard_finite leaves_finite trans_finite
    denotes_post_infinite init_infinite guard_infinite trans_infinite +
  assumes init_post_sound: "r' \<in> set (denotes_post_finite (s_post (ir_start M)) Map.empty Map.empty) \<Longrightarrow>
       denotes_post_infinite (s_post (ir_start M)) Map.empty Map.empty r'"
    and trans_post_sound: "lts_reach init_infinite (step_of state_id edges is_event guard_infinite trans_infinite) s \<Longrightarrow>
       fin.outgoing e s \<Longrightarrow> fin.occurs e s b m \<Longrightarrow> fin.guard_true e s m \<Longrightarrow> edge_of e = EdgeE i \<Longrightarrow>
       r' \<in> set (denotes_post_finite (e_post i) m (fin.env_of s)) \<Longrightarrow> denotes_post_infinite (e_post i) m (fin.env_of s) r'"

(* 状態変数の構成要素の事前条件と事後条件（DbC）。
   dict_view は、組み込み型 dict の値が表す、キーから要素への部分写像であり、dict の値でない値では None である。
   local_view は、Promotion の辞書の要素である、局所の状態 ID と局所の状態変数のレコードの組の、局所の状態 ID であり、ほかの値では None である。
   value_view は、状態変数の値と辞書のキーと要素をまとめた型 'w の値が表す値である。 *)
locale ir_model_vars =
  fixes state_view :: "'s \<Rightarrow> state_id \<times> 'v env"
    and dict_view  :: "'v \<Rightarrow> ('v \<Rightarrow> 'v option) option"
    and local_view :: "'v \<Rightarrow> state_id option"
    and value_view :: "'w \<Rightarrow> 'v"
begin

(* t2 は、状態 ID と状態変数の値の組 t1 の、状態変数 x の辞書の、キー k の要素だけを y に替えたものである。 *)
definition with_entry_view :: "var_name \<Rightarrow> 'v \<Rightarrow> 'v option \<Rightarrow> state_id \<times> 'v env \<Rightarrow> state_id \<times> 'v env \<Rightarrow> bool" where
  "with_entry_view x k y t1 t2 \<longleftrightarrow> (\<exists>d1 d2 f. snd t1 x = Some d1 \<and> dict_view d1 = Some f \<and> dict_view d2 = Some (f(k := y)) \<and> t2 = (fst t1, (snd t1)(x \<mapsto> d2)))"

(* 変数取得子 *)
definition pre_var_of :: "'s \<Rightarrow> var_name \<Rightarrow> bool" where "pre_var_of s x \<longleftrightarrow> True"
definition post_var_of :: "'s \<Rightarrow> var_name \<Rightarrow> 'w option \<Rightarrow> bool" where "post_var_of s x y \<longleftrightarrow> map_option value_view y = snd (state_view s) x"

(* 辞書取得子 *)
definition pre_dict_of :: "'w \<Rightarrow> bool" where "pre_dict_of d \<longleftrightarrow> True"
definition post_dict_of :: "'w \<Rightarrow> ('w \<Rightarrow> 'w option) option \<Rightarrow> bool" where
  "post_dict_of d y \<longleftrightarrow> (case dict_view (value_view d) of None \<Rightarrow> y = None
     | Some f \<Rightarrow> \<exists>g. y = Some g \<and> (\<forall>k. map_option value_view (g k) = f (value_view k)) \<and> dom f \<subseteq> range value_view)"

(* 局所状態 ID 子 *)
definition pre_local_id :: "'w \<Rightarrow> bool" where "pre_local_id v \<longleftrightarrow> True"
definition post_local_id :: "'w \<Rightarrow> state_id option \<Rightarrow> bool" where "post_local_id v y \<longleftrightarrow> y = local_view (value_view v)"

(* 変数列挙子 *)
definition pre_vars_finite :: "'s \<Rightarrow> bool" where "pre_vars_finite s \<longleftrightarrow> True"
definition post_vars_finite :: "'s \<Rightarrow> var_name list \<Rightarrow> bool" where "post_vars_finite s y \<longleftrightarrow> distinct y \<and> set y = dom (snd (state_view s))"

(* キー列挙子 *)
definition pre_keys_finite :: "'w \<Rightarrow> bool" where "pre_keys_finite d \<longleftrightarrow> dict_view (value_view d) \<noteq> None"
definition post_keys_finite :: "'w \<Rightarrow> 'w list \<Rightarrow> bool" where
  "post_keys_finite d y \<longleftrightarrow> distinct y \<and> (\<forall>f. dict_view (value_view d) = Some f \<longrightarrow> value_view ` set y = dom f)"

(* 要素設定子 *)
definition pre_put_entry_finite :: "var_name \<Rightarrow> 'w \<Rightarrow> 'w option \<Rightarrow> 's \<Rightarrow> bool" where "pre_put_entry_finite x k y s \<longleftrightarrow> True"
definition post_put_entry_finite :: "var_name \<Rightarrow> 'w \<Rightarrow> 'w option \<Rightarrow> 's \<Rightarrow> 's option \<Rightarrow> bool" where
  "post_put_entry_finite x k y s r \<longleftrightarrow>
     (\<forall>s'. r = Some s' \<longleftrightarrow> with_entry_view x (value_view k) (map_option value_view y) (state_view s) (state_view s'))"

end

(* 内部表現から生成したモデルの、状態変数の読み取り。 *)
locale model_vars_of_ir = ir_model_vars state_view dict_view local_view value_view
  for state_view :: "'s \<Rightarrow> state_id \<times> 'v env" and dict_view local_view and value_view :: "'w \<Rightarrow> 'v" +
  fixes var_of   :: "'s \<Rightarrow> var_name \<Rightarrow> 'w option"
    and dict_of  :: "'w \<Rightarrow> ('w \<Rightarrow> 'w option) option"
    and local_id :: "'w \<Rightarrow> state_id option"
  assumes view_ok:     "inj state_view" "inj value_view"
    and dict_view_ok:  "dict_view d1 = Some f \<Longrightarrow> dict_view d2 = Some f \<Longrightarrow> d1 = d2"
    and var_of_ok:     "pre_var_of s x \<Longrightarrow> post_var_of s x (var_of s x)"
    and dict_of_ok:    "pre_dict_of d \<Longrightarrow> post_dict_of d (dict_of d)"
    and local_id_ok:   "pre_local_id v \<Longrightarrow> post_local_id v (local_id v)"

(* 内部表現から生成した有限モードのモデルの、状態変数の列挙と置き換え。 *)
locale model_finite_vars_of_ir = model_vars_of_ir state_view dict_view local_view value_view var_of dict_of local_id
  for state_view :: "'s \<Rightarrow> state_id \<times> 'v env" and dict_view local_view and value_view :: "'w \<Rightarrow> 'v" and var_of dict_of local_id +
  fixes vars_finite      :: "'s \<Rightarrow> var_name list"
    and keys_finite      :: "'w \<Rightarrow> 'w list"
    and put_entry_finite :: "var_name \<Rightarrow> 'w \<Rightarrow> 'w option \<Rightarrow> 's \<Rightarrow> 's option"
  assumes vars_ok:      "pre_vars_finite s \<Longrightarrow> post_vars_finite s (vars_finite s)"
    and keys_ok:      "pre_keys_finite d \<Longrightarrow> post_keys_finite d (keys_finite d)"
    and put_entry_ok: "pre_put_entry_finite x k y s \<Longrightarrow> post_put_entry_finite x k y s (put_entry_finite x k y s)"

end
