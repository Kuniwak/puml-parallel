theory Glue_Spec imports IR_Ops_Spec Model_Of_IR_Spec begin

(* IST の意味関数 denotes と、その条件。
   denotes は、受信変数の値 m、事前の状態変数の値 r、事後の状態変数の値 r' を受けて、式の値を返す。
   ガードと事後条件は、is_true が真とする値をもつとき、またそのときに限り成り立つ。
   denotes_type は型の値の集合を与える。
   pair a b は a と b の組、state_value i は状態 ID i の値、field u n はレコード u のメンバー n の値、
   lookup d k は辞書 d がキー k にもつ値である（d が k をもたないとき None）。
   型 'v の = は、言語グルーが定める値の等しさを表す。すなわち、'v の1つの要素は、互いに等しい値の集合（同値類）を表す。 *)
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
    (* 型を添えた式の値は、式の値がその型の値であるとき、もとの式の値に等しい。
       式の値がその型の値でないとき（例：型を添えると値が変わる Isabelle の 1 - 2）の値は定めない。 *)
    and typed:      "denotes e m r r' \<in> denotes_type t \<Longrightarrow> denotes (Typed e t) m r r' = denotes e m r r'"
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

(* 式 e は、事後の状態変数を読まない。 *)
definition post_free :: "ist \<Rightarrow> bool" where
  "post_free e \<longleftrightarrow> (\<forall>n c. (NPost, n, c) \<notin> set (names e))"

(* 式 p は、変数だけの式を事後条件としてもたない。変数を式に置き換えても、どの組み込み関数が事後条件を組み立てているかは変わらない。 *)
fun post_shaped :: "ist \<Rightarrow> bool" where
  "post_shaped (Conjoin ps) \<longleftrightarrow> (\<forall>p \<in> set ps. post_shaped p)"
| "post_shaped (RenameVars p vs) \<longleftrightarrow> post_shaped p"
| "post_shaped (PutVars d a b k i p) \<longleftrightarrow> post_shaped p"
| "post_shaped (RecvVar n) \<longleftrightarrow> False"
| "post_shaped (PreVar n) \<longleftrightarrow> False"
| "post_shaped (PostVar n) \<longleftrightarrow> False"
| "post_shaped p \<longleftrightarrow> True"

(* 有限モードの事後条件の IST の意味関数 posts。
   posts p m r は、受信変数の値が m、事前の状態変数の値が r のときの、事後条件 p の事後状態のリストである。
   事後状態は、p が値を与える状態変数だけに値をもつ部分写像である。
   組み込み関数の意味は、BUILTIN_ja.md が定めるものである。upd D j w は、辞書 D のキー j の値を w にした辞書、del D j は、D からキー j を除いた辞書、
   pack q は、部分写像 q の値を同名のメンバーにもつレコードである。
   posts は、事後状態の順序と重複を含めて定めるので、集合でなくリストを返す。
   posts は事後の状態変数の値を受け取らないので、組み込み関数に渡す値の式が事後の状態変数を読まないときに限り、組み込み関数の意味を定める。
   識別子の置き換え f についての条件 posts_replace も、事後条件が変数だけの式でなく（post_shaped）、
   f の前後で、事後の状態変数を読む式と読まない式が入れ替わらないときに限る。 *)
locale ist_denotation_finite = ist_denotation denotes is_true denotes_type pair state_value field lookup
  for denotes :: "ist \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v" and is_true denotes_type pair state_value field lookup +
  fixes posts :: "ist \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env list"
    and upd   :: "'v \<Rightarrow> 'v \<Rightarrow> 'v \<Rightarrow> 'v"
    and del   :: "'v \<Rightarrow> 'v \<Rightarrow> 'v"
    and pack  :: "'v env \<Rightarrow> 'v"
  assumes posts_replace: "post_shaped p \<Longrightarrow> (\<And>n c. (NRecv, n, c) \<in> set (names p) \<Longrightarrow> denotes (f (RecvVar n)) m r Map.empty = the (s n)) \<Longrightarrow>
                   (\<And>n c. (NPre, n, c) \<in> set (names p) \<Longrightarrow> denotes (f (PreVar n)) m r Map.empty = the (q n)) \<Longrightarrow>
                   (\<And>n. post_free (f (RecvVar n)) \<and> post_free (f (PreVar n)) \<and> \<not> post_free (f (PostVar n))) \<Longrightarrow>
                   posts (map_ident f p) m r = posts p s q"
    and posts_conjoin:    "list_all2 (\<lambda>p A. \<forall>q \<in> set (posts p m r). dom q = A) ps As \<Longrightarrow> sorted_wrt (\<lambda>A B. A \<inter> B = {}) As \<Longrightarrow>
                   posts (Conjoin ps) m r = map (\<lambda>qs. foldr (++) qs Map.empty) (product_lists (map (\<lambda>p. posts p m r) ps))"
    and posts_renamevars: "distinct (map fst vs) \<Longrightarrow> distinct (map snd vs) \<Longrightarrow> \<forall>q \<in> set (posts p m r). dom q \<subseteq> set (map fst vs) \<Longrightarrow>
                   posts (RenameVars p vs) m r = map (\<lambda>q n. Option.bind (map_of (map prod.swap vs) n) q) (posts p m r)"
    and posts_keepvars:   "post_free b \<Longrightarrow> posts (KeepVars v a b) m r = [[v \<mapsto> denotes b m r Map.empty]]"
    and posts_putvars:    "post_free b \<Longrightarrow> post_free k \<Longrightarrow> posts (PutVars d a b k i p) m r = map (\<lambda>q. [d \<mapsto>
                   upd (denotes b m r Map.empty) (denotes k m r Map.empty) (pair (state_value i) (pack q))]) (posts p m r)"
    and posts_removevars: "post_free b \<Longrightarrow> post_free k \<Longrightarrow> posts (RemoveVars d a b k) m r = [[d \<mapsto> del (denotes b m r Map.empty) (denotes k m r Map.empty)]]"
    and lookup_upd: "lookup (upd D j w) = (lookup D)(j \<mapsto> w)"
    and lookup_del: "lookup (del D j) = (lookup D)(j := None)"
    and field_pack: "q x = Some w \<Longrightarrow> field (pack q) x = w"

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

(* 文字列 n が図の名前（SYNTAX_ja.md の文法規則 name）であるとき真。 *)
definition name_char :: "char \<Rightarrow> bool" where
  "name_char c \<longleftrightarrow> (let k = of_char c :: nat in 48 \<le> k \<and> k \<le> 57 \<or> 65 \<le> k \<and> k \<le> 90 \<or> 97 \<le> k \<and> k \<le> 122 \<or> k = 95)"

definition is_name :: "string \<Rightarrow> bool" where
  "is_name n \<longleftrightarrow> n \<noteq> [] \<and> 57 < (of_char (hd n) :: nat) \<and> (\<forall>c \<in> set n. name_char c)"

(* 式 e の Opaque ごとの部品の並びの集合。識別子などの式の部品の位置は、空の連言で埋めて区別しない。
   図の合成は、Opaque の式の部品だけを置き換えるので、合成した図の式の並びは、元の図の式の並びのどれかである。 *)
fun hole :: "part \<Rightarrow> part" where
  "hole (Sub e) = Sub (Conj [])"
| "hole p = p"

fun shapes :: "ist \<Rightarrow> part list set" and part_shapes :: "part \<Rightarrow> part list set" where
  "shapes (Opaque ps) = insert (map hole ps) (\<Union>p \<in> set ps. part_shapes p)"
| "shapes (Conj gs) = (\<Union>g \<in> set gs. shapes g)"
| "shapes (RecvVar n) = {}"
| "shapes (PreVar n) = {}"
| "shapes (PostVar n) = {}"
| "shapes (Member e n) = shapes e"
| "shapes (Subscript a b) = shapes a \<union> shapes b"
| "shapes (Fst e) = shapes e"
| "shapes (Snd e) = shapes e"
| "shapes (Tuple a b) = shapes a \<union> shapes b"
| "shapes (Typed e t) = shapes e"
| "shapes (AtLocal a b i) = shapes a \<union> shapes b"
| "shapes (Equal a b) = shapes a \<union> shapes b"
| "shapes (Implies a b) = shapes a \<union> shapes b"
| "shapes (Absent a b) = shapes a \<union> shapes b"
| "shapes (Conjoin ps) = (\<Union>p \<in> set ps. shapes p)"
| "shapes (RenameVars p vs) = shapes p"
| "shapes (KeepVars x a b) = shapes a \<union> shapes b"
| "shapes (PutVars x a b k i p) = shapes a \<union> shapes b \<union> shapes k \<union> shapes p"
| "shapes (RemoveVars x a b k) = shapes a \<union> shapes b \<union> shapes k"
| "part_shapes (Sub e) = shapes e"
| "part_shapes (Text s) = {}"
| "part_shapes (ConstText s n) = {}"
| "part_shapes (BoundText s n) = {}"

(* 式 e は、受信変数 xs・事前の状態変数 vs・事後の状態変数 ws を読める場所にあり、emit が render する式である。
   parsed は、値が変数の名前によらない式について parse が返す、IST の Opaque の部品の並びの集合である。
   e は parsed の並びだけからなり、どの変数の名前も図の名前であり、e は読める変数だけを読み、e に名前の捕獲がない。 *)
definition legible :: "part list set \<Rightarrow> string list \<Rightarrow> var_name list \<Rightarrow> var_name list \<Rightarrow> ist \<Rightarrow> bool" where
  "legible parsed xs vs ws e \<longleftrightarrow> shapes e \<subseteq> parsed \<and> (\<forall>n \<in> set (xs @ vs @ ws). is_name n) \<and> scoped xs vs ws e \<and> capture_free xs (vs @ ws) e"

(* 言語グルーの条件：emit がモデルに書く式の意味関数（text_ で始まる引数）は、emit が render した式に、IST の意味を与える。
   'exp は言語の式の型である。値の式とガードは、事後の状態変数を読まない。 *)
locale glue_meaning = ist_denotation denotes is_true denotes_type pair state_value field lookup
  for denotes :: "ist \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v" and is_true denotes_type pair state_value field lookup +
  fixes render     :: "ist \<Rightarrow> 'exp"
    and text_value :: "'exp \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v"
    and text_guard :: "'exp \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> bool"
    and text_post  :: "'exp \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> bool"
    and parsed     :: "part list set"
  assumes render_value: "legible parsed xs vs [] e \<Longrightarrow> dom m = set xs \<Longrightarrow> dom r = set vs \<Longrightarrow> text_value (render e) m r = denotes e m r Map.empty"
    and render_guard: "legible parsed xs vs [] g \<Longrightarrow> dom m = set xs \<Longrightarrow> dom r = set vs \<Longrightarrow> text_guard (render g) m r = is_true (denotes g m r Map.empty)"
    and render_post:  "legible parsed xs vs ws p \<Longrightarrow> dom m = set xs \<Longrightarrow> dom r = set vs \<Longrightarrow> dom r' = set ws \<Longrightarrow>
                       text_post (render p) m r r' = is_true (denotes p m r r')"

(* 有限モードを与える言語グルーの条件：emit がモデルに書く事後条件は、IST の有限モードの意味と同じ事後状態のリストを返す。
   値の式とガードの意味は、モードによらない。 *)
locale glue_meaning_finite = glue_meaning denotes is_true denotes_type pair state_value field lookup render text_value text_guard text_post parsed +
  ist_denotation_finite denotes is_true denotes_type pair state_value field lookup posts upd del pack
  for denotes :: "ist \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v" and is_true denotes_type pair state_value field lookup
    and render :: "ist \<Rightarrow> 'exp" and text_value text_guard text_post parsed posts upd del pack +
  fixes text_posts :: "'exp \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env list"
  assumes render_posts: "legible parsed xs vs ws p \<Longrightarrow> dom m = set xs \<Longrightarrow> dom r = set vs \<Longrightarrow> text_posts (render p) m r = posts p m r"

end
