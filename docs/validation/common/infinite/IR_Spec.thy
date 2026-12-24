theory IR_Spec imports Main begin

(* 内部表現の型。1つの表現（Repr の1つの添字）について書く。演算は表現ごとに同じ関数で行う。
   型の引数 't は、ガード・事後条件・リテラル・送る値の式・constrain の値の位置の型である。
   演算は 't を IST（ist）にした内部表現の上で定め、表現の文字列の内部表現は 't を string にしたものである。 *)
type_synonym state_id = string
type_synonym var_name = string
type_synonym chan_name = string
(* 辞書の名前：<<promote>> の複合状態のタイトルに書いた名前。
   Promotion の時点では、辞書の名前は、親の状態がインスタンスを保持する状態変数の名前でもある。 *)
type_synonym dict_name = string

(* フィールドの型と状態変数の型。TyTuple は組み込み型 tuple、TyDict は組み込み型 dict である。 *)
datatype ty = TyName string | TyTuple ty ty | TyDict ty ty

(* 内部構文木（INNER_SYNTAX_TREE_ja.md）。Ident は識別子の種類と名前である。 *)
datatype ist =
    Opaque "part list"
  | Conj "ist list"
  | RecvVar string
  | PreVar string
  | PostVar string
  | Member ist string
  | Subscript ist ist
  | Fst ist                                      (* 組み込み関数 fst の適用 *)
  | Snd ist                                      (* 組み込み関数 snd の適用 *)
  | Tuple ist ist                                (* 組み込み関数 tuple の適用：2つの値の組 *)
  | AtLocal ist ist state_id                     (* 組み込み関数 atlocal の適用：辞書、キー、局所の状態 *)
  | Equal ist ist                                (* 組み込み関数 eq の適用 *)
  | Implies ist ist                              (* 組み込み関数 implies の適用：含意 *)
  | Absent ist ist                               (* 組み込み関数 absent の適用：辞書、キー *)
  | Conjoin "ist list"                           (* 組み込み関数 conjoin の適用：事後条件の連言 *)
  | RenameVars ist "(var_name \<times> var_name) list"  (* 組み込み関数 renamevars の適用：事後条件、状態変数の改名 *)
  | KeepVars var_name ist ist                    (* 組み込み関数 keepvars の適用：状態変数の名前、事後の値、事前の値 *)
  | PutVars var_name ist ist ist state_id ist    (* 組み込み関数 putvars の適用：辞書の名前、事後の辞書、事前の辞書、キー、局所の状態、局所の事後条件 *)
  | RemoveVars var_name ist ist ist              (* 組み込み関数 removevars の適用：辞書の名前、事後の辞書、事前の辞書、キー *)
and part =
    Text string
  | ConstText string string                      (* 定数の出現：表現の文字列、同じ綴りの変数の名前 *)
  | BoundText string string                      (* 束縛変数の出現：表現の文字列、同じ綴りの変数の名前 *)
  | Sub ist

datatype 't event_pattern_t =
    EvName chan_name                 (* EVENT *)
  | Tau "'t event_pattern_t option"  (* TAU：original *)
  | Tick
  | Chan chan_name 't      (* CHAN：リテラル *)
  | Recv chan_name string  (* RECV：束縛する識別子 *)
  | Send chan_name 't      (* SEND：送る値の式 *)
type_synonym event_pattern = "ist event_pattern_t"

record state =
  st_name :: string
  st_parent :: "state_id option"
  st_vars :: "(var_name \<times> ty) list"

(* 辺の名前（EdgeName）。 *)
datatype edge_name =
    Written "state_id list" string "string list" string  (* WRITTEN：scope、src、labels、dst *)
  | GeneralisedParallelSync edge_name edge_name          (* GENERALISED_PARALLEL_SYNC：left、right *)
  | GeneralisedParallelLeft edge_name state_id           (* GENERALISED_PARALLEL_LEFT：left、right_state *)
  | GeneralisedParallelRight state_id edge_name          (* GENERALISED_PARALLEL_RIGHT：left_state、right *)
  | PromotionLifted state_id edge_name                   (* PROMOTION_LIFTED：promote、local *)
  | PromotionSync "edge_name list"                       (* PROMOTION_SYNC：edges *)

(* 辺が動かすインスタンス1つ。mv_path は、インスタンスを保持する辞書とキーの式の組を、外側の辞書から順に並べたものである。
   mv_src と mv_dst は、辺の遷移の前と後のインスタンスの局所の状態であり、インスタンスがないとき None である。 *)
record 't move_t =
  mv_path :: "(dict_name \<times> 't) list"
  mv_src :: "state_id option"
  mv_dst :: "state_id option"
type_synonym move = "ist move_t"

record 't edge_t =
  e_name :: edge_name
  e_src :: state_id
  e_dst :: state_id
  e_pattern :: "'t event_pattern_t"
  e_guard :: 't
  e_post :: 't
  e_reads :: "var_name list"   (* この表現のヒントの reads *)
  e_writes :: "var_name list"  (* この表現のヒントの writes *)
  e_moves :: "'t move_t list"  (* 動かすインスタンス。Promotion が生成した辺でないとき空 *)
type_synonym edge = "ist edge_t"

record 't start_edge_t =
  s_name :: edge_name
  s_dst :: state_id
  s_post :: 't
type_synonym start_edge = "ist start_edge_t"

record end_edge =
  t_name :: edge_name
  t_src :: state_id

record 't local_start_edge_t =
  ls_name :: edge_name
  ls_dst :: state_id
  ls_pattern :: "'t event_pattern_t"
  ls_guard :: 't
  ls_post :: 't
type_synonym local_start_edge = "ist local_start_edge_t"

record 't local_end_edge_t =
  le_name :: edge_name
  le_src :: state_id
  le_pattern :: "'t event_pattern_t"
  le_guard :: 't
type_synonym local_end_edge = "ist local_end_edge_t"

(* sync：チャネル名と、組み合わせる辞書の名前を書かれた順に並べたもの。 *)
type_synonym sync = "chan_name \<times> dict_name list"

(* constrain の対象：書かれた形ごとに、局所の図の辺のイベントパターンと照合する。 *)
datatype 't constrain_form_t = CRecv chan_name string | CSend chan_name string | CLit chan_name 't | CEvent chan_name | CTau
type_synonym constrain_form = "ist constrain_form_t"

datatype 't local_model_t = Local
  (l_states: "(state_id \<times> state) list")
  (l_channels: "(chan_name \<times> ty) list")
  (l_starts: "'t local_start_edge_t list")
  (l_edges: "'t edge_t list")
  (l_ends: "'t local_end_edge_t list")
  (l_promotes: "(state_id \<times> 't promote_t) list")
  (l_syncs: "sync list")
and 't promote_t = Promote
  (p_parent: state_id)
  (p_dict: dict_name)
  (p_id_param: string)
  (p_id_type: ty)
  (p_item_type: ty)
  (p_model: "'t local_model_t option")
  (p_constrains: "('t constrain_form_t \<times> 't) list")
type_synonym local_model = "ist local_model_t"
type_synonym promote = "ist promote_t"

record 't model_t =
  m_states :: "(state_id \<times> state) list"
  m_channels :: "(chan_name \<times> ty) list"
  m_start :: "'t start_edge_t"
  m_edges :: "'t edge_t list"
  m_ends :: "end_edge list"
  m_promotes :: "(state_id \<times> 't promote_t) list"
  m_syncs :: "sync list"
type_synonym model = "ist model_t"

(* 演算の結果：合成したモデルか、エラーの理由。 *)
datatype 'a result = Ok 'a | Err string

end
