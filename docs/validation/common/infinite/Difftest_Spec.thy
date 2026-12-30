(* 差分テストドライバーの図（docs/DIFFTEST_JSON_ja.md）の式が使う型と関数。 *)
theory Difftest_Spec imports Model_Spec begin

datatype mode = Finite | Infinite

(* モデルの識別：モードと、内部表現の正規形と、表現の番号。 *)
type_synonym model_identity = "mode \<times> string \<times> nat"

(* リクエストの値の型。順に、辺の名前と事前状態の組、それにイベントを加えた組、さらに事後状態を加えた組である。 *)
type_synonym 's edge_at = "edge_name \<times> 's"
type_synonym ('s, 'a) event_at = "edge_name \<times> 's \<times> 'a event"
type_synonym ('s, 'a) step_at = "edge_name \<times> 's \<times> 'a event \<times> 's"

(* 有限モードのドライバーへのリクエスト（DIFFTEST_JSON_ja.md の型 Request）。構成子は method に対応する。 *)
datatype ('s, 'a) finite_request =
    Model_Request
  | Init_Request
  | Edges_Request
  | Events_Request "'s edge_at"
  | Is_Event_Request "('s, 'a) event_at"
  | Guard_Request "('s, 'a) event_at"
  | Leaves_Request "('s, 'a) event_at"
  | Trans_Request "('s, 'a) event_at"

(* 無限モードのドライバーへのリクエスト。 *)
datatype ('s, 'a) infinite_request =
    Infinite_Model_Request
  | Infinite_Init_Request 's
  | Infinite_Edges_Request
  | Infinite_Is_Event_Request "('s, 'a) event_at"
  | Infinite_Guard_Request "('s, 'a) event_at"
  | Infinite_Trans_Request "('s, 'a) step_at"

context model_structure begin

(* 辺列挙子のリストの辺の ID を、辺の名前に替えたリスト。 *)
definition named_edges :: "(state_id \<times> edge_name \<times> state_id option) list" where
  "named_edges = map (\<lambda>(p, e, q). (p, edge_name e, q)) edges"

(* 辺列挙子の辺の名前の集合。 *)
definition edge_names :: "edge_name set" where
  "edge_names = (\<lambda>(_, n, _). n) ` set named_edges"

(* 名前が n である辺列挙子の辺。n が edge_names の要素でないとき、値は定めない。 *)
definition edge_named :: "edge_name \<Rightarrow> 'edge_id" where
  "edge_named n = (THE e. \<exists>p q. (p, e, q) \<in> set edges \<and> edge_name e = n)"

(* 有限モードのドライバーがエラーを返す行のとき真。引数 l は、行が有限モードの Request の形でないとき None、
   それ以外のとき行が表すリクエストである。 *)
definition finite_rejected_line :: "('s, 'a) finite_request option \<Rightarrow> bool" where
  "finite_rejected_line l \<longleftrightarrow> (case l of
     None \<Rightarrow> True
   | Some (Events_Request r) \<Rightarrow> fst r \<notin> edge_names
   | Some (Is_Event_Request r) \<Rightarrow> fst r \<notin> edge_names
   | Some (Guard_Request r) \<Rightarrow> fst r \<notin> edge_names
   | Some (Leaves_Request r) \<Rightarrow> fst r \<notin> edge_names
   | Some (Trans_Request r) \<Rightarrow> fst r \<notin> edge_names
   | _ \<Rightarrow> False)"

(* 無限モードのドライバーがエラーを返す行のとき真。引数 l は、行が無限モードの Request の形でないとき None、
   それ以外のとき行が表すリクエストである。 *)
definition infinite_rejected_line :: "('s, 'a) infinite_request option \<Rightarrow> bool" where
  "infinite_rejected_line l \<longleftrightarrow> (case l of
     None \<Rightarrow> True
   | Some (Infinite_Is_Event_Request r) \<Rightarrow> fst r \<notin> edge_names
   | Some (Infinite_Guard_Request r) \<Rightarrow> fst r \<notin> edge_names
   | Some (Infinite_Trans_Request r) \<Rightarrow> fst r \<notin> edge_names
   | _ \<Rightarrow> False)"

end

(* 有限モードのドライバー。embedded_ir はモデルに埋め込んだ内部表現の正規形、embedded_lang_index はモデルに埋め込んだ表現の番号である。 *)
locale difftest_finite = model_finite_steps state_id edges start_edge edge_name is_event states
    guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and states :: "'s set"
    and guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite +
  fixes embedded_ir :: string and embedded_lang_index :: nat

(* 無限モードのドライバー。追加の定数は difftest_finite と同じである。 *)
locale difftest_infinite = model_infinite_steps state_id edges start_edge edge_name is_event init_infinite guard_infinite trans_infinite
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"
    and init_infinite guard_infinite trans_infinite +
  fixes embedded_ir :: string and embedded_lang_index :: nat

end
