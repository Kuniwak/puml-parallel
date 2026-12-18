theory IR_Spec imports Main begin

(* 内部表現の型。1つの表現（Repr の1つの添字）について書く。演算は表現ごとに同じ形で施す。
   型の引数 't は、ガード・事後条件・リテラル・送る値の式・constrain の値の位置の型である。
   演算は 't を IST（ist）にした内部表現の上で定め、表現の文字列の内部表現は 't を string にしたものである。 *)
type_synonym state_id = string
type_synonym var_name = string
type_synonym chan_name = string
(* 辞書の名前：<<promote>> の複合状態のタイトルに書いた名前。キー列挙子とインスタンスのイベントは、辞書をこの名前で指す。
   Promotion の時点では、辞書の名前は、親の状態がインスタンスを保持する状態変数の名前でもある。
   並行合成は状態変数の名前に接尾辞を付けるが、辞書の名前を変えない。 *)
type_synonym dict_name = string

(* チャネルパラメータの型と状態変数の型。TyTuple は組み込み型 tuple、TyDict は組み込み型 dict である。 *)
datatype ty = TyName string | TyTuple ty ty | TyDict ty ty

(* 内部構文木（INNER_SYNTAX_TREE_ja.md）。Ident は名前と表記をもつ。
   表記は parse が読んだ綴りであり、演算が名前を変えた Ident と演算が生成した Ident は表記をもたない。 *)
datatype ist =
    Opaque "part list"
  | Conj "ist list"
  | ChanParam string "string option"  (* 名前、表記 *)
  | PreVar string "string option"
  | PostVar string "string option"
  | Member ist string
  | Subscript ist ist
  | Fst ist                         (* 組み込み関数 fst の適用 *)
  | Snd ist                         (* 組み込み関数 snd の適用 *)
  | Tuple ist ist                   (* 組み込み関数 tuple の適用：2つの値の組 *)
  | AtLocal ist ist state_id        (* 組み込み関数 atlocal の適用：辞書、キー、局所の状態 *)
  | Equal ist ist                   (* 組み込み関数 eq の適用 *)
  | Implies ist ist                 (* 組み込み関数 implies の適用：含意 *)
  | Absent ist ist                  (* 組み込み関数 absent の適用：辞書、キー *)
  | Conjoin "ist list"              (* 組み込み関数 conjoin の適用：事後条件の連言 *)
  | RenameVars ist "(var_name \<times> var_name) list"  (* 組み込み関数 renamevars の適用：事後条件、状態変数の改名 *)
  | Keep var_name ist ist           (* 組み込み関数 keep の適用：状態変数の名前、事後の値、事前の値 *)
  | Put var_name ist ist ist state_id ist  (* 組み込み関数 put の適用：辞書の名前、事後の辞書、事前の辞書、キー、局所の状態、局所の事後条件 *)
  | Remove var_name ist ist ist     (* 組み込み関数 remove の適用：辞書の名前、事後の辞書、事前の辞書、キー *)
and part = Text string | Sub ist

datatype 't event_t =
    EvName chan_name                 (* EVENT *)
  | Tau "'t event_t option"          (* TAU：original *)
  | Tick
  | Chan chan_name 't                (* CHAN：リテラル *)
  | Recv chan_name string            (* RECV：束縛する識別子 *)
  | Send chan_name 't                (* SEND：送る値の式 *)
  | Inst dict_name string "'t event_t"  (* INST：辞書の名前、キーの識別子、局所の図のイベント *)
type_synonym event = "ist event_t"

record state =
  st_name :: string
  st_parent :: "state_id option"
  st_vars :: "(var_name \<times> ty) list"

(* 辺の名前（EdgeName）。 *)
datatype edge_name =
    Drawn "state_id list" string "string list" string  (* DRAWN：scope、src、labels、dst *)
  | InterfaceParallelSync edge_name edge_name          (* INTERFACE_PARALLEL_SYNC：left、right *)
  | OnRight edge_name state_id                         (* ON_RIGHT：left、right_state *)
  | OnLeft state_id edge_name                          (* ON_LEFT：left_state、right *)
  | Lifted state_id edge_name                          (* LIFTED：promote、local *)
  | PromotionSync "edge_name list"                     (* PROMOTION_SYNC：edges *)

record 't edge_t =
  e_name :: edge_name
  e_src :: state_id
  e_dst :: state_id
  e_event :: "'t event_t"
  e_guard :: 't
  e_post :: 't
  e_reads :: "var_name list option"
  e_writes :: "var_name list option"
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
  ls_event :: "'t event_t"
  ls_guard :: 't
  ls_post :: 't
type_synonym local_start_edge = "ist local_start_edge_t"

record 't local_end_edge_t =
  le_name :: edge_name
  le_src :: state_id
  le_event :: "'t event_t"
  le_guard :: 't
type_synonym local_end_edge = "ist local_end_edge_t"

(* sync：チャネル名と、組み合わせる辞書の名前とその ID の引数名を書かれた順に並べたもの。 *)
type_synonym sync = "chan_name \<times> (dict_name \<times> string) list"

(* constrain の対象：書かれた形ごとに、局所の図の辺のイベントと照合する。 *)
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
