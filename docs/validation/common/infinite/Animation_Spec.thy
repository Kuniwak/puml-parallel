(* アニメーションドライバーと animcmd の図（docs/DRIVER_ja.md・docs/ANIMATION_JSON_ja.md）の式が使う型と関数。 *)
theory Animation_Spec imports Model_Spec begin

type_synonym session_id = string

(* 辺と、その辺のイベントの組。 *)
type_synonym ('edge_id, 'a) edge_event = "'edge_id \<times> 'a event"

(* 辺付きの実行：初期状態と、それに続く遷移のリストの組。遷移は、辺とイベントの組と、事後状態の組である。 *)
type_synonym ('s, 'edge_id, 'a) edge_run = "'s \<times> (('edge_id, 'a) edge_event \<times> 's) list"

(* 実行の最後の状態。 *)
definition last_state :: "('s, 'edge_id, 'a) edge_run \<Rightarrow> 's" where
  "last_state r = (if snd r = [] then fst r else snd (last (snd r)))"

(* 実行 r の末尾に、辺とイベントの組 c と、事後状態 s を加えた実行。 *)
definition append_transition :: "('s, 'edge_id, 'a) edge_run \<Rightarrow> ('edge_id, 'a) edge_event \<Rightarrow> 's \<Rightarrow> ('s, 'edge_id, 'a) edge_run" where
  "append_transition r c s = (fst r, snd r @ [(c, s)])"

(* 遷移をもつ実行 r から、最後の遷移を除いた実行。 *)
definition undo_transition :: "('s, 'edge_id, 'a) edge_run \<Rightarrow> ('s, 'edge_id, 'a) edge_run" where
  "undo_transition r = (fst r, butlast (snd r))"

(* 遷移をもつ実行 r の、最後の遷移の辺とイベントの組。 *)
definition last_edge_event :: "('s, 'edge_id, 'a) edge_run \<Rightarrow> ('edge_id, 'a) edge_event" where
  "last_edge_event r = fst (last (snd r))"

(* 実行のトレース：イベントの列から内部イベントを除いたリスト。 *)
definition trace_of_run :: "('s, 'edge_id, 'a) edge_run \<Rightarrow> 'a event list" where
  "trace_of_run r = filter (\<lambda>b. \<nexists>x. b = Tau x) (map (snd \<circ> fst) (snd r))"

(* アニメーションドライバーへのリクエスト（ANIMATION_JSON_ja.md の型 Request）。構成子は method に対応し、
   session_id option は session、nat は choice、'b は event の値である。None は session がないことを表す。
   'b は、animcmd では JSON の文字列であり、ドライバーではそれを deserialize したイベントである。 *)
datatype 'b request =
    New_Request
  | List_Request
  | Show_Request "session_id option"
  | Show_Event_Request "session_id option" 'b
  | Choose_Initial_State_Request "session_id option" nat
  | Choose_Event_Request "session_id option" nat
  | Enter_Event_Request "session_id option" 'b nat
  | Choose_Post_State_Request "session_id option" nat
  | Back_Request "session_id option"
  | Close_Request "session_id option"

(* セッションの状態変数。その状態がもたない状態変数の値は定めない。 *)
record ('s, 'edge_id, 'a) session =
  run    :: "('s, 'edge_id, 'a) edge_run"      (* これまでの辺付きの実行 *)
  chosen :: "('edge_id, 'a) edge_event"        (* ユーザーが選んだ、辺とイベントの組。事後状態はまだ選んでいない *)

(* セッションの状態変数に、ドライバーが返す候補のリストを加えたもの。 *)
record ('s, 'edge_id, 'a) answered_session = "('s, 'edge_id, 'a) session" +
  cs :: "('edge_id, 'a) edge_event list"

(* 図の状態変数の名前を、レコードのフィールドの名前と区別する。フィールドは session.run のように書く。 *)
hide_const (open) run chosen cs

type_synonym ('s, 'edge_id, 'a) answered_sessions = "session_id \<rightharpoonup> state_id \<times> ('s, 'edge_id, 'a) answered_session"

(* レスポンスを待つ状態の状態 ID。 *)
definition answering_state_ids :: "state_id set" where
  "answering_state_ids = {''answering_initial_state'', ''answering_event'', ''answering_post_state'', ''answering_ended'', ''answering_closed''}"

(* レスポンスを待つセッションがないとき真。 *)
definition none_answering :: "('s, 'edge_id, 'a) answered_sessions \<Rightarrow> bool" where
  "none_answering ss \<longleftrightarrow> (\<forall>k i v. ss k = Some (i, v) \<longrightarrow> i \<notin> answering_state_ids)"

(* リクエストの session が指すセッションの ID。session がないとき、セッションが1つだけあればそれを指す。
   session の ID のセッションがないとき、または session がなくセッションの数が1でないとき None。 *)
definition target_session :: "('s, 'edge_id, 'a) answered_sessions \<Rightarrow> session_id option \<Rightarrow> session_id option" where
  "target_session ss k = (case k of
     Some i \<Rightarrow> if i \<in> dom ss then Some i else None
   | None \<Rightarrow> if card (dom ss) = 1 then Some (the_elem (dom ss)) else None)"

(* 有限モードのモデルを歩くアニメーションドライバー。 *)
locale animation = model_finite_steps state_id edges start_edge edge_name is_event states
    guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and states :: "'s set"
    and guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite
begin

(* 状態 s から出る辺のリスト。辺列挙子の順に並べる。 *)
definition edges_from :: "'s \<Rightarrow> 'edge_id list" where
  "edges_from s = [e. (p, e, q) \<leftarrow> edges, p = state_id s]"

(* イベントの候補：実行 r の最後の状態から出る辺と、イベント列挙子が返すその辺のイベントの組のうち、ガードが真であるもの。
   辺の順に並べ、辺が同じ組どうしはイベント列挙子の順に並べる。 *)
definition event_choices :: "('s, 'edge_id, 'a) edge_run \<Rightarrow> ('edge_id, 'a) edge_event list" where
  "event_choices r = [(e, b). e \<leftarrow> edges_from (last_state r), b \<leftarrow> events_finite e (last_state r), guard_finite e (last_state r) b]"

(* 手で入力したイベント b の候補：実行 r の最後の状態から出る辺と b の組のうち、b がその辺のイベントであり、ガードが真であるもの。
   辺の順に並べる。イベント列挙子が b を返すか否かは問わない。 *)
definition entered_event_choices :: "('s, 'edge_id, 'a) edge_run \<Rightarrow> 'a event \<Rightarrow> ('edge_id, 'a) edge_event list" where
  "entered_event_choices r b = [(e, b). e \<leftarrow> edges_from (last_state r), is_event e (last_state r) b \<and> guard_finite e (last_state r) b]"

(* 事後状態の候補：実行 r の最後の状態と、辺とイベントの組 c について遷移子が返すリスト。 *)
definition post_state_choices :: "('s, 'edge_id, 'a) edge_run \<Rightarrow> ('edge_id, 'a) edge_event \<Rightarrow> 's list" where
  "post_state_choices r c = trans_finite (fst c) (last_state r) (snd c)"

(* 状態 ID が i で状態変数の値が v のセッションが受け付けるリクエスト。候補の番号は候補のリストの添字である。 *)
fun session_accepts :: "state_id \<Rightarrow> ('s, 'edge_id, 'a) answered_session \<Rightarrow> 'a event request \<Rightarrow> bool" where
  "session_accepts i v (Show_Request _) \<longleftrightarrow> True"
| "session_accepts i v (Close_Request _) \<longleftrightarrow> True"
| "session_accepts i v (Back_Request _) \<longleftrightarrow> i \<noteq> ''selecting_initial_state''"
| "session_accepts i v (Show_Event_Request _ b) \<longleftrightarrow> i = ''selecting_event''"
| "session_accepts i v (Choose_Initial_State_Request _ n) \<longleftrightarrow> i = ''selecting_initial_state'' \<and> n < length init_finite"
| "session_accepts i v (Choose_Event_Request _ n) \<longleftrightarrow> i = ''selecting_event'' \<and> n < length (event_choices (session.run v))"
| "session_accepts i v (Enter_Event_Request _ b n) \<longleftrightarrow> i = ''selecting_event'' \<and> n < length (entered_event_choices (session.run v) b)"
| "session_accepts i v (Choose_Post_State_Request _ n) \<longleftrightarrow>
     i = ''selecting_post_state'' \<and> n < length (post_state_choices (session.run v) (session.chosen v))"
| "session_accepts i v _ \<longleftrightarrow> False"

(* リクエストの session の値。session をもたないリクエストについては定めない。 *)
fun session_of_request :: "'b request \<Rightarrow> session_id option" where
  "session_of_request (Show_Request k) = k"
| "session_of_request (Show_Event_Request k _) = k"
| "session_of_request (Choose_Initial_State_Request k _) = k"
| "session_of_request (Choose_Event_Request k _) = k"
| "session_of_request (Enter_Event_Request k _ _) = k"
| "session_of_request (Choose_Post_State_Request k _) = k"
| "session_of_request (Back_Request k) = k"
| "session_of_request (Close_Request k) = k"

(* ドライバーがエラーを返す行のとき真。引数 l は、行が Request の形でないとき None、それ以外のとき行が表すリクエストである。 *)
definition rejected_line :: "('s, 'edge_id, 'a) answered_sessions \<Rightarrow> 'a event request option \<Rightarrow> bool" where
  "rejected_line ss l \<longleftrightarrow> (case l of
     None \<Rightarrow> True
   | Some New_Request \<Rightarrow> False
   | Some List_Request \<Rightarrow> False
   | Some q \<Rightarrow> (case target_session ss (session_of_request q) of
         None \<Rightarrow> True
       | Some k \<Rightarrow> \<not> session_accepts (fst (the (ss k))) (snd (the (ss k))) q))"

end

end
