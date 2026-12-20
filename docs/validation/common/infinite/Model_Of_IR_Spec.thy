theory Model_Of_IR_Spec imports IR_Spec Model_Spec begin

(* 変数の名前からその値への部分写像。'v は、型の違う値をまとめて指す、理論のための型である。 *)
type_synonym 'v env = "string \<Rightarrow> 'v option"

(* 内部表現の1本の辺：開始の辺、開始の辺でも終端の辺でもない辺、終端の辺のどれか。 *)
datatype 't ir_edge = StartE "'t start_edge_t" | EdgeE "'t edge_t" | EndE end_edge

(* 辺の、遷移元の状態 ID、遷移先の状態 ID、名前、イベントパターン、ヒント。 *)
primrec src_of :: "'t ir_edge \<Rightarrow> state_id option" where
  "src_of (StartE i) = None" | "src_of (EdgeE i) = Some (e_src i)" | "src_of (EndE i) = Some (t_src i)"
primrec dst_of :: "'t ir_edge \<Rightarrow> state_id option" where
  "dst_of (StartE i) = Some (s_dst i)" | "dst_of (EdgeE i) = Some (e_dst i)" | "dst_of (EndE i) = None"
primrec ir_name_of :: "'t ir_edge \<Rightarrow> IR_Spec.edge_name" where
  "ir_name_of (StartE i) = s_name i" | "ir_name_of (EdgeE i) = e_name i" | "ir_name_of (EndE i) = t_name i"
primrec pattern_of :: "'t ir_edge \<Rightarrow> 't event_pattern_t" where
  "pattern_of (StartE i) = event_pattern_t.Tau None" | "pattern_of (EdgeE i) = e_pattern i" | "pattern_of (EndE i) = event_pattern_t.Tick"
primrec reads_of :: "'t ir_edge \<Rightarrow> var_name list option" where
  "reads_of (StartE i) = None" | "reads_of (EdgeE i) = e_reads i" | "reads_of (EndE i) = None"
primrec writes_of :: "'t ir_edge \<Rightarrow> var_name list option" where
  "writes_of (StartE i) = None" | "writes_of (EdgeE i) = e_writes i" | "writes_of (EndE i) = None"

(* イベントパターンとその元のイベントパターンのうち、フィールドをもたないものの名前の集合。 *)
fun plain_of :: "'t event_pattern_t \<Rightarrow> chan_name set" where
  "plain_of (EvName c) = {c}"
| "plain_of (event_pattern_t.Tau (Some p)) = plain_of p"
| "plain_of _ = {}"

(* イベントパターンかその元のイベントパターンが受信フィールドをもつとき、そのチャネルと受信変数。 *)
fun recv_of :: "'t event_pattern_t \<Rightarrow> (chan_name \<times> string) option" where
  "recv_of (Recv c x) = Some (c, x)"
| "recv_of (event_pattern_t.Tau (Some p)) = recv_of p"
| "recv_of _ = None"

(* 2つの構文木の、葉を除いた形が等しい。 *)
definition same_shape :: "'a tree \<Rightarrow> 'b tree \<Rightarrow> bool" where
  "same_shape T U \<longleftrightarrow> map_tree (\<lambda>_. ()) T = map_tree (\<lambda>_. ()) U"

(* 内部表現の1つの表現 M と、M の言語と、言語グルーが選ぶデータの表し方。
   vals・expr・cond・parts は M の言語の意味であり、state_view・event_view・edge_of は言語グルーが選ぶ。 *)
locale ir_model_base =
  fixes M          :: "'t model_t"                     (* 内部表現の1つの表現 *)
    and vals       :: "ty \<Rightarrow> 'v set"                    (* 型の値の集合 *)
    and expr       :: "'t \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v"      (* 受信変数の値と事前の状態変数の値についての、リテラルか送る式の値 *)
    and cond       :: "'t \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> bool"    (* 同じく、ガードの構文木の葉の式の値 *)
    and parts      :: "'t \<Rightarrow> 't tree"                   (* ガードの文字列の、葉の式を葉とする構文木 *)
    and name_text  :: "IR_Spec.edge_name \<Rightarrow> edge_name"  (* 辺の名前の文字列 *)
    and state_view :: "'s \<Rightarrow> state_id \<times> 'v env"         (* 状態が表す、状態 ID と状態変数の値 *)
    and event_view :: "'a \<Rightarrow> chan_name \<times> 'v option"     (* 可視イベントが表す、名前とフィールドの値 *)
    and edge_of    :: "'edge_id \<Rightarrow> 't ir_edge"          (* 辺の一時的な ID が指す辺 *)
begin

(* 状態 s の、状態変数の値。 *)
abbreviation vars :: "'s \<Rightarrow> 'v env" where "vars s \<equiv> snd (state_view s)"

(* 状態空間：M の状態宣言ごとの、状態 ID と、宣言した状態変数のすべてに宣言した型の値を与える写像の組。 *)
definition StateSpace :: "(state_id \<times> 'v env) set" where
  "StateSpace = {(q, r). \<exists>st. (q, st) \<in> set (m_states M) \<and> dom r = fst ` set (st_vars st) \<and>
                         (\<forall>(x, t) \<in> set (st_vars st). \<exists>v \<in> vals t. r x = Some v)}"

(* M の可視イベントの全体（CSPm の Events）：フィールドをもたないイベントの名前と、チャネルの名前とフィールドの型の値の組。 *)
definition Events :: "(chan_name \<times> 'v option) set" where
  "Events = {(c, None) |c. \<exists>i \<in> set (m_edges M). c \<in> plain_of (e_pattern i)} \<union>
            {(c, Some v) |c v. \<exists>t. (c, t) \<in> set (m_channels M) \<and> v \<in> vals t}"

(* 開始の辺でない辺の集合。 *)
definition Edges :: "'t ir_edge set" where "Edges = EdgeE ` set (m_edges M) \<union> EndE ` set (m_ends M)"

(* denotes p r b m：イベントパターン p は、事前の状態変数の値 r について、イベント b を表し、そのとき受信変数の値は m である。 *)
fun denotes :: "'t event_pattern_t \<Rightarrow> 'v env \<Rightarrow> 'a event \<Rightarrow> 'v env \<Rightarrow> bool" where
  "denotes (EvName c) r b m \<longleftrightarrow> m = Map.empty \<and> (\<exists>a. b = Visible a \<and> event_view a = (c, None))"
| "denotes (Chan c l) r b m \<longleftrightarrow> m = Map.empty \<and> (\<exists>a. b = Visible a \<and> event_view a = (c, Some (expr l Map.empty Map.empty)))"
| "denotes (Send c x) r b m \<longleftrightarrow> m = Map.empty \<and> (\<exists>a. b = Visible a \<and> event_view a = (c, Some (expr x Map.empty r)))"
| "denotes (Recv c x) r b m \<longleftrightarrow> (\<exists>a t v. (c, t) \<in> set (m_channels M) \<and> v \<in> vals t \<and>
     b = Visible a \<and> event_view a = (c, Some v) \<and> m = [x \<mapsto> v])"
| "denotes (event_pattern_t.Tau None) r b m \<longleftrightarrow> m = Map.empty \<and> b = event.Tau None"
| "denotes (event_pattern_t.Tau (Some p)) r b m \<longleftrightarrow> (\<exists>a. b = event.Tau (Some a) \<and> denotes p r (Visible a) m)"
| "denotes event_pattern_t.Tick r b m \<longleftrightarrow> m = Map.empty \<and> b = event.Tick"

(* e は状態 s から出る辺である。 *)
definition outgoing :: "'edge_id \<Rightarrow> 's \<Rightarrow> bool" where
  "outgoing e s \<longleftrightarrow> edge_of e \<in> Edges \<and> src_of (edge_of e) = Some (fst (state_view s))"
(* b は e の s でのイベントであり、そのとき受信変数の値は m である。 *)
definition occurs :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 'v env \<Rightarrow> bool" where
  "occurs e s b m \<longleftrightarrow> denotes (pattern_of (edge_of e)) (vars s) b m"
(* 辺のガードの、葉の式を葉とする構文木。終端の辺のガードは空である。 *)
definition guard_of :: "'edge_id \<Rightarrow> 't tree" where
  "guard_of e = (case edge_of e of EdgeE i \<Rightarrow> parts (e_guard i) | _ \<Rightarrow> Op (list_all id) [])"
(* 受信変数の値が m であるときの、e の s でのガードの真偽値。 *)
definition holds :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'v env \<Rightarrow> bool" where
  "holds e s m \<longleftrightarrow> evaluate (\<lambda>l. cond l m (vars s)) (guard_of e)"

(* 状態 ID 子 *)
definition pre_state_id :: "'s \<Rightarrow> bool" where "pre_state_id s \<longleftrightarrow> True"
definition post_state_id :: "'s \<Rightarrow> state_id \<Rightarrow> bool" where "post_state_id s y \<longleftrightarrow> y = fst (state_view s)"

(* 辺列挙子 *)
definition post_edges :: "(state_id \<times> 'edge_id \<times> state_id option) list \<Rightarrow> bool" where
  "post_edges y \<longleftrightarrow> distinct (map (\<lambda>(_, e, _). edge_of e) y) \<and>
                   (\<lambda>(p, e, q). (Some p, edge_of e, q)) ` set y = (\<lambda>i. (src_of i, i, dst_of i)) ` Edges"

(* 開始の辺 *)
definition post_start_edge :: "'edge_id \<Rightarrow> bool" where "post_start_edge y \<longleftrightarrow> edge_of y = StartE (m_start M)"

(* 命名子 *)
definition pre_name :: "'edge_id \<Rightarrow> bool" where "pre_name e \<longleftrightarrow> edge_of e \<in> insert (StartE (m_start M)) Edges"
definition post_name :: "'edge_id \<Rightarrow> edge_name \<Rightarrow> bool" where "post_name e y \<longleftrightarrow> y = name_text (ir_name_of (edge_of e))"

(* イベント判定子 *)
definition pre_is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" where "pre_is_event e s b \<longleftrightarrow> outgoing e s"
definition post_is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool \<Rightarrow> bool" where "post_is_event e s b y \<longleftrightarrow> y = (\<exists>m. occurs e s b m)"

(* ガード構造子 *)
definition pre_guard_tree :: "'edge_id \<Rightarrow> bool" where "pre_guard_tree e \<longleftrightarrow> edge_of e \<in> Edges"
definition post_guard_tree :: "'edge_id \<Rightarrow> gtree \<Rightarrow> bool" where "post_guard_tree e y \<longleftrightarrow> same_shape y (guard_of e)"
(* 有限モードを与えるモデルのガード構造子は、さらに次を満たす。 *)
definition post_guard_tree_finite :: "'edge_id \<Rightarrow> gtree \<Rightarrow> bool" where
  "post_guard_tree_finite e y \<longleftrightarrow> leaves_of y = [0..<length (leaves_of (guard_of e))]"

(* 辺のヒント *)
definition pre_hints :: "'edge_id \<Rightarrow> bool" where "pre_hints e \<longleftrightarrow> edge_of e \<in> Edges"
definition post_reads :: "'edge_id \<Rightarrow> var_name list option \<Rightarrow> bool" where "post_reads e y \<longleftrightarrow> y = reads_of (edge_of e)"
definition post_writes :: "'edge_id \<Rightarrow> var_name list option \<Rightarrow> bool" where "post_writes e y \<longleftrightarrow> y = writes_of (edge_of e)"

(* ガード評価子：両モードに共通である。 *)
definition pre_guard :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" where "pre_guard e s b \<longleftrightarrow> outgoing e s \<and> (\<exists>m. occurs e s b m)"
definition post_guard :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool \<Rightarrow> bool" where
  "post_guard e s b y \<longleftrightarrow> (\<forall>m. occurs e s b m \<longrightarrow> y = holds e s m)"

(* 遷移子の事前条件：両モードに共通である。 *)
definition pre_trans :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" where
  "pre_trans e s b \<longleftrightarrow> outgoing e s \<and> dst_of (edge_of e) \<noteq> None \<and> (\<exists>m. occurs e s b m \<and> holds e s m)"

end

(* 有限モードの構成要素の事前条件と事後条件（DbC）。 *)
locale ir_model_finite = ir_model_base M vals expr cond parts name_text state_view event_view edge_of
  for M :: "'t model_t" and vals :: "ty \<Rightarrow> 'v set" and expr cond parts name_text
    and state_view :: "'s \<Rightarrow> state_id \<times> 'v env" and event_view :: "'a \<Rightarrow> chan_name \<times> 'v option" and edge_of :: "'edge_id \<Rightarrow> 't ir_edge" +
  fixes posts      :: "'t \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env list"  (* 受信変数の値と事前の状態変数の値についての、有限モードの事後条件の値：事後の状態変数の値のリスト *)
    and input      :: "chan_name \<Rightarrow> 'v list"                 (* DEFS の入力子 *)
begin

(* 初期化子 *)
definition post_init_finite :: "'s list \<Rightarrow> bool" where
  "post_init_finite y \<longleftrightarrow> map state_view y = map (Pair (s_dst (m_start M))) (posts (s_post (m_start M)) Map.empty Map.empty)"

(* イベント列挙子 *)
definition pre_events_finite :: "'edge_id \<Rightarrow> 's \<Rightarrow> bool" where "pre_events_finite e s \<longleftrightarrow> outgoing e s"
definition post_events_finite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event list \<Rightarrow> bool" where
  "post_events_finite e s y \<longleftrightarrow> (case recv_of (pattern_of (edge_of e)) of
       Some (c, x) \<Rightarrow> list_all2 (\<lambda>v b. occurs e s b [x \<mapsto> v]) (input c) y
     | None \<Rightarrow> (\<exists>b. y = [b] \<and> occurs e s b Map.empty))"

(* ガード解析子：事前条件はガード評価子と同じである。 *)
definition post_leaves_finite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool list \<Rightarrow> bool" where
  "post_leaves_finite e s b y \<longleftrightarrow> (\<forall>m. occurs e s b m \<longrightarrow> y = map (\<lambda>l. cond l m (vars s)) (leaves_of (guard_of e)))"

(* 遷移子 *)
definition post_trans_finite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's list \<Rightarrow> bool" where
  "post_trans_finite e s b y \<longleftrightarrow> (\<forall>i m. edge_of e = EdgeE i \<longrightarrow> occurs e s b m \<longrightarrow>
     map state_view y = map (Pair (e_dst i)) (posts (e_post i) m (vars s)))"

end

(* 無限モードの構成要素の事前条件と事後条件（DbC）。 *)
locale ir_model_infinite = ir_model_base M vals expr cond parts name_text state_view event_view edge_of
  for M :: "'t model_t" and vals :: "ty \<Rightarrow> 'v set" and expr cond parts name_text
    and state_view :: "'s \<Rightarrow> state_id \<times> 'v env" and event_view :: "'a \<Rightarrow> chan_name \<times> 'v option" and edge_of :: "'edge_id \<Rightarrow> 't ir_edge" +
  fixes post       :: "'t \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> bool"   (* 受信変数の値・事前の状態変数の値・事後の状態変数の値についての、無限モードの事後条件の値 *)
begin

(* 初期化子 *)
definition pre_init_infinite :: "'s \<Rightarrow> bool" where "pre_init_infinite s \<longleftrightarrow> True"
definition post_init_infinite :: "'s \<Rightarrow> bool \<Rightarrow> bool" where
  "post_init_infinite s y \<longleftrightarrow> y = (fst (state_view s) = s_dst (m_start M) \<and> post (s_post (m_start M)) Map.empty Map.empty (vars s))"

(* 遷移子 *)
definition post_trans_infinite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's \<Rightarrow> bool \<Rightarrow> bool" where
  "post_trans_infinite e s b s' y \<longleftrightarrow> (\<forall>i m. edge_of e = EdgeE i \<longrightarrow> occurs e s b m \<longrightarrow>
     y = (fst (state_view s') = e_dst i \<and> post (e_post i) m (vars s) (vars s')))"

end

(* 内部表現 M から生成したモデルの、モードによらない構成要素。 *)
locale model_base_of_ir = ir_model_base M vals expr cond parts name_text state_view event_view edge_of
  for M :: "'t model_t" and vals :: "ty \<Rightarrow> 'v set" and expr cond parts name_text
    and state_view :: "'s \<Rightarrow> state_id \<times> 'v env" and event_view :: "'a \<Rightarrow> chan_name \<times> 'v option" and edge_of :: "'edge_id \<Rightarrow> 't ir_edge" +
  fixes state_id   :: "'s \<Rightarrow> state_id"
    and edges      :: "(state_id \<times> 'edge_id \<times> state_id option) list"
    and start_edge :: "'edge_id"
    and name       :: "'edge_id \<Rightarrow> edge_name"
    and is_event   :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"
    and guard_tree :: "'edge_id \<Rightarrow> gtree"
    and reads      :: "'edge_id \<Rightarrow> var_name list option"
    and writes     :: "'edge_id \<Rightarrow> var_name list option"
  assumes ir_names:   "distinct (map name_text (s_name (m_start M) # map e_name (m_edges M) @ map t_name (m_ends M)))"
    and ir_no_tick:   "i \<in> set (m_edges M) \<Longrightarrow> e_pattern i \<noteq> event_pattern_t.Tick"
    and state_view_ok:   "inj state_view" "StateSpace \<subseteq> range state_view"
    and event_view_ok:   "inj event_view" "Events \<subseteq> range event_view"
    and state_id_ok:  "pre_state_id s \<Longrightarrow> post_state_id s (state_id s)"
    and edges_ok:     "post_edges edges"
    and start_ok:     "post_start_edge start_edge"
    and name_ok:      "pre_name e \<Longrightarrow> post_name e (name e)"
    and is_event_ok:  "pre_is_event e s b \<Longrightarrow> post_is_event e s b (is_event e s b)"
    and tree_ok:      "pre_guard_tree e \<Longrightarrow> post_guard_tree e (guard_tree e)"
    and reads_ok:     "pre_hints e \<Longrightarrow> post_reads e (reads e)"
    and writes_ok:    "pre_hints e \<Longrightarrow> post_writes e (writes e)"

(* 内部表現 M から生成した有限モードのモデル。 *)
locale model_finite_of_ir = model_base_of_ir M vals expr cond parts name_text state_view event_view edge_of
    state_id edges start_edge name is_event guard_tree reads writes + ir_model_finite M vals expr cond parts name_text state_view event_view edge_of posts input
  for M :: "'t model_t" and vals :: "ty \<Rightarrow> 'v set" and expr cond parts name_text
    and state_view :: "'s \<Rightarrow> state_id \<times> 'v env" and event_view :: "'a \<Rightarrow> chan_name \<times> 'v option" and edge_of :: "'edge_id \<Rightarrow> 't ir_edge"
    and state_id edges start_edge name is_event guard_tree reads writes posts input +
  fixes init_finite   :: "'s list"
    and events_finite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event list"
    and guard_finite  :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"
    and leaves_finite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool list"
    and trans_finite  :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's list"
  assumes numbers_ok: "pre_guard_tree e \<Longrightarrow> post_guard_tree_finite e (guard_tree e)"
    and init_ok:    "post_init_finite init_finite"
    and events_ok:  "pre_events_finite e s \<Longrightarrow> post_events_finite e s (events_finite e s)"
    and guard_ok:   "pre_guard e s b \<Longrightarrow> post_guard e s b (guard_finite e s b)"
    and leaves_ok:  "pre_guard e s b \<Longrightarrow> post_leaves_finite e s b (leaves_finite e s b)"
    and trans_ok:   "pre_trans e s b \<Longrightarrow> post_trans_finite e s b (trans_finite e s b)"

(* 内部表現 M から生成した無限モードのモデル。 *)
locale model_infinite_of_ir = model_base_of_ir M vals expr cond parts name_text state_view event_view edge_of
    state_id edges start_edge name is_event guard_tree reads writes + ir_model_infinite M vals expr cond parts name_text state_view event_view edge_of post
  for M :: "'t model_t" and vals :: "ty \<Rightarrow> 'v set" and expr cond parts name_text
    and state_view :: "'s \<Rightarrow> state_id \<times> 'v env" and event_view :: "'a \<Rightarrow> chan_name \<times> 'v option" and edge_of :: "'edge_id \<Rightarrow> 't ir_edge"
    and state_id edges start_edge name is_event guard_tree reads writes post +
  fixes init_infinite  :: "'s \<Rightarrow> bool"
    and guard_infinite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"
    and trans_infinite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's \<Rightarrow> bool"
  assumes state_view_onto: "range state_view = StateSpace"
    and init_ok:    "pre_init_infinite s \<Longrightarrow> post_init_infinite s (init_infinite s)"
    and guard_ok:   "pre_guard e s b \<Longrightarrow> post_guard e s b (guard_infinite e s b)"
    and trans_ok:   "pre_trans e s b \<Longrightarrow> post_trans_infinite e s b s' (trans_infinite e s b s')"

end
