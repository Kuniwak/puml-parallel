theory Glue_Spec imports IR_Ops_Spec Model_Of_IR_Spec begin

(* IST の意味関数 denotes と、その条件。
   denotes は、受信変数の値 m、事前の状態変数の値 r、事後の状態変数の値 r' を受けて、式の値を返す。
   ガードと事後条件は、is_true が真とする値をもつとき、またそのときに限り成り立つ。
   denotes_type は型の値の集合を与える。
   pair a b は a と b の組、state_value i は状態 ID i の値、field u n はレコード u のメンバー n の値、
   lookup d k は辞書 d がキー k にもつ値である（d が k をもたないとき None）。 *)
locale ist_denotation =
  fixes denotes      :: "ist \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v"
    and is_true      :: "'v \<Rightarrow> bool"
    and denotes_type :: "ty \<Rightarrow> 'v set"
    and pair         :: "'v \<Rightarrow> 'v \<Rightarrow> 'v"
    and state_value  :: "state_id \<Rightarrow> 'v"
    and field        :: "'v \<Rightarrow> string \<Rightarrow> 'v"
    and lookup       :: "'v \<Rightarrow> 'v \<Rightarrow> 'v option"
  (* 識別子の値は、m・r・r' がその名前に与える値である。 *)
  assumes recv_var: "denotes (RecvVar n) m r r' = the (m n)"
    and pre_var:  "denotes (PreVar n) m r r' = the (r n)"
    and post_var: "denotes (PostVar n) m r r' = the (r' n)"
    (* 式の識別子を置き換えた式の値は、識別子の値を、置き換える式の値にしたときの、もとの式の値である。
       式に現れない識別子の値は、式の値に影響しない。 *)
    and replace:  "(\<And>n c. (NRecv, n, c) \<in> set (names e) \<Longrightarrow> denotes (f (RecvVar n)) m r r' = the (s n)) \<Longrightarrow>
                   (\<And>n c. (NPre, n, c) \<in> set (names e) \<Longrightarrow> denotes (f (PreVar n)) m r r' = the (q n)) \<Longrightarrow>
                   (\<And>n c. (NPost, n, c) \<in> set (names e) \<Longrightarrow> denotes (f (PostVar n)) m r r' = the (q' n)) \<Longrightarrow>
                   denotes (map_ident f e) m r r' = denotes e s q q'"
    (* 組み込み型と組み込み関数の意味は、BUILTIN_ja.md が定めるものである。 *)
    and tuple_type: "denotes_type (TyTuple t1 t2) = {pair u v |u v. u \<in> denotes_type t1 \<and> v \<in> denotes_type t2}"
    and dict_type:  "lookup ` denotes_type (TyDict t1 t2) = {D. finite (dom D) \<and> dom D \<subseteq> denotes_type t1 \<and> ran D \<subseteq> denotes_type t2}"
    and state_value: "inj state_value"
    and member:     "denotes (Member e n) m r r' = field (denotes e m r r') n"
    and subscript:  "lookup (denotes d m r r') (denotes k m r r') = Some v \<Longrightarrow> denotes (Subscript d k) m r r' = v"
    and fst:        "denotes e m r r' = pair u v \<Longrightarrow> denotes (Fst e) m r r' = u"
    and snd:        "denotes e m r r' = pair u v \<Longrightarrow> denotes (Snd e) m r r' = v"
    and tuple:      "denotes (Tuple a b) m r r' = pair (denotes a m r r') (denotes b m r r')"
    and conj:       "is_true (denotes (Conj gs) m r r') \<longleftrightarrow> (\<forall>g \<in> set gs. is_true (denotes g m r r'))"
    and equal:      "is_true (denotes (Equal a b) m r r') \<longleftrightarrow> denotes a m r r' = denotes b m r r'"
    and implies:    "is_true (denotes (Implies a b) m r r') \<longleftrightarrow> (is_true (denotes a m r r') \<longrightarrow> is_true (denotes b m r r'))"
    and at_local:   "is_true (denotes (AtLocal d k i) m r r') \<longleftrightarrow> (\<exists>v. lookup (denotes d m r r') (denotes k m r r') = Some (pair (state_value i) v))"
    and absent:     "is_true (denotes (Absent d k) m r r') \<longleftrightarrow> lookup (denotes d m r r') (denotes k m r r') = None"
    and conjoin:    "is_true (denotes (Conjoin ps) m r r') \<longleftrightarrow> (\<forall>p \<in> set ps. is_true (denotes p m r r'))"
    and renamevars: "is_true (denotes (RenameVars p vs) m r r') \<longleftrightarrow> is_true (denotes p m r r')"
    and keepvars:   "is_true (denotes (KeepVars x a b) m r r') \<longleftrightarrow> denotes a m r r' = denotes b m r r'"
    and putvars:    "is_true (denotes (PutVars x a b k i p) m r r') \<longleftrightarrow>
                       (\<exists>u. lookup (denotes a m r r') (denotes k m r r') = Some (pair (state_value i) u)) \<and>
                       (\<forall>j. j \<noteq> denotes k m r r' \<longrightarrow> lookup (denotes a m r r') j = lookup (denotes b m r r') j) \<and> is_true (denotes p m r r')"
    and removevars: "is_true (denotes (RemoveVars x a b k) m r r') \<longleftrightarrow> lookup (denotes a m r r') (denotes k m r r') = None \<and>
                       (\<forall>j. j \<noteq> denotes k m r r' \<longrightarrow> lookup (denotes a m r r') j = lookup (denotes b m r r') j)"

(* 受信変数 xs と状態変数 vs を読める場所の式 e に、名前の捕獲がないとき真。
   どの名前も束縛変数に捕獲されず、どの変数も定数と組み込み関数を捕獲せず、どの受信変数も事前の状態変数を捕獲しない。 *)
definition capture_free :: "string list \<Rightarrow> var_name list \<Rightarrow> ist \<Rightarrow> bool" where
  "capture_free xs vs e \<longleftrightarrow> set (xs @ vs) \<inter> set builtin_names = {} \<and>
     (\<forall>(k, n, c) \<in> set (names e). \<not> c \<and> (k = NConst \<longrightarrow> n \<notin> set (xs @ vs)) \<and> (k = NPre \<longrightarrow> n \<notin> set xs))"

(* 式 e が指す受信変数・事前の状態変数・事後の状態変数は、それぞれ xs・vs・ws のどれかである
   （INTERNAL_REPRESENTATION_ja.md の、文字列が指しうる名前）。 *)
definition scoped :: "string list \<Rightarrow> var_name list \<Rightarrow> var_name list \<Rightarrow> ist \<Rightarrow> bool" where
  "scoped xs vs ws e \<longleftrightarrow> (\<forall>n c. ((NRecv, n, c) \<in> set (names e) \<longrightarrow> n \<in> set xs) \<and> ((NPre, n, c) \<in> set (names e) \<longrightarrow> n \<in> set vs) \<and>
                               ((NPost, n, c) \<in> set (names e) \<longrightarrow> n \<in> set ws))"

(* 言語グルーの条件：emit がモデルに書く式の意味関数（text_ で始まる引数）は、捕獲のない IST を render した式に、IST の意味を与える。
   'exp は言語の式の型である。値の式とガードは、事後の状態変数を読まない。 *)
locale glue_meaning = ist_denotation denotes is_true denotes_type pair state_value field lookup
  for denotes :: "ist \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v" and is_true denotes_type pair state_value field lookup +
  fixes render     :: "ist \<Rightarrow> 'exp"
    and text_value :: "'exp \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v"
    and text_guard :: "'exp \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> bool"
    and text_post  :: "'exp \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> bool"
  assumes render_value: "capture_free xs vs e \<Longrightarrow> dom m \<subseteq> set xs \<Longrightarrow> dom r \<subseteq> set vs \<Longrightarrow> text_value (render e) m r = denotes e m r Map.empty"
    and render_guard: "capture_free xs vs g \<Longrightarrow> dom m \<subseteq> set xs \<Longrightarrow> dom r \<subseteq> set vs \<Longrightarrow> text_guard (render g) m r = is_true (denotes g m r Map.empty)"
    and render_post:  "capture_free xs vs p \<Longrightarrow> dom m \<subseteq> set xs \<Longrightarrow> dom r \<subseteq> set vs \<Longrightarrow> dom r' \<subseteq> set vs \<Longrightarrow>
                       text_post (render p) m r r' = is_true (denotes p m r r')"

end
