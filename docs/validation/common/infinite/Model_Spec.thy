theory Model_Spec imports LTS_Spec begin

(* 状態 ID：図で状態に付けた別名（state "Running" as running の running）。表示の名前ではない。 *)
type_synonym state_id = string
(* 状態変数の名前。 *)
type_synonym var_name = string
(* 辺の名前（IR_ja.md#辺の名前）。ビルドをまたいで1本の辺を指す。 *)
type_synonym edge_name = string

(* 葉の型を 'l とする構文木。節 Op f ts は、オペランドの構文木のリスト ts をもつ論理結合子の適用であり、
   f はオペランドの真偽値のリストから論理結合子の値を返す。 *)
datatype 'l tree = Leaf 'l | Op "bool list \<Rightarrow> bool" "'l tree list"

(* ガードの構文木。葉 Leaf i は、ガード解析子が返すリストの i 番目を指す。 *)
type_synonym gtree = "nat tree"

(* 構文木の葉を、左から順に並べたリスト。 *)
fun leaves_of :: "'l tree \<Rightarrow> 'l list" where
  "leaves_of (Leaf l) = [l]"
| "leaves_of (Op f ts) = concat (map leaves_of ts)"

(* ガードの構文木の意味関数：葉 l の真偽値を v l とするときの、構文木の真偽値。 *)
fun denotes_guard_tree :: "'l tree \<Rightarrow> ('l \<Rightarrow> bool) \<Rightarrow> bool" where
  "denotes_guard_tree (Leaf l) v = v l"
| "denotes_guard_tree (Op f ts) v = f (map (\<lambda>t. denotes_guard_tree t v) ts)"

(* ガード解析子が返すリスト。i 番目の要素は葉 Leaf i の真偽値であり、不明な葉（MODEL_ja.md#不明な葉）の要素は None である。 *)
type_synonym leaves = "bool option list"

(* ガード解析子が返すリスト y のもとで葉がとりうる、葉の番号から真偽値への写像の集合。
   不明でない葉 Leaf i の真偽値は y の i 番目の要素であり、不明な葉の真偽値は真でも偽でもよい。 *)
definition possible_leaf_values :: "leaves \<Rightarrow> (nat \<Rightarrow> bool) set" where
  "possible_leaf_values y = {v. \<forall>i < length y. \<forall>x. y ! i = Some x \<longrightarrow> v i = x}"

(* 図の構造：モードによらない構成要素のうち、辺とイベントについてのもの。's は図の状態の型（言語グルーが与える）、
   'edge_id は辺の一時的な ID（EdgeEphemeralID）の型で、1回のビルドの中で1本の辺を指す。
   開始の辺 start_edge は辺列挙子の辺でない。この理論は、辺命名子を除く構成要素に、辺列挙子の辺についてだけ条件を課す。
   (state_id s, e, q) \<in> set edges は、e が状態 s から出る辺であることを表す。
   辺と状態を受ける構成要素が、s から出ない辺 e と s について返す値は定めない。
   states は、すべての状態変数が、その状態変数に宣言した型の値をもつ状態の集合であり、この理論が条件を述べるためだけに固定する。
   状態変数の値から式の値を求める構成要素（is_event など）が、states の要素でない状態（例：宣言した型の値でない値を状態変数にもつ状態）について返す値は定めない。 *)
locale model_structure =
  fixes state_id   :: "'s \<Rightarrow> state_id"                                 (* 状態 ID 子 *)
    and edges      :: "(state_id \<times> 'edge_id \<times> state_id option) list"  (* 辺列挙子 *)
    and start_edge :: "'edge_id"                                      (* 開始の辺 *)
    and edge_name  :: "'edge_id \<Rightarrow> edge_name"                          (* 辺命名子 *)
    and is_event   :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"               (* イベント判定子 *)
    and states     :: "'s set"
  assumes edges_distinct: "distinct (map (\<lambda>(_, e, _). e) edges)"
    and start_not_edge:   "(p, start_edge, q) \<notin> set edges"
    and names_distinct:   "distinct (edge_name start_edge # map (\<lambda>(_, e, _). edge_name e) edges)"
    and end_event:        "s \<in> states \<Longrightarrow> (state_id s, e, None) \<in> set edges \<Longrightarrow> is_event e s b \<longleftrightarrow> b = Tick"
    and edge_event:       "s \<in> states \<Longrightarrow> (state_id s, e, Some t) \<in> set edges \<Longrightarrow> \<not> is_event e s Tick"

(* 状態変数の読み取り：モードによらない構成要素のうち、状態変数の値についてのもの。
   'v は、状態変数の値と、辞書のキーと、辞書の要素をまとめた型である（言語グルーが与える）。
   状態は、状態 ID と状態変数の値で決まり、辞書は、キーから要素への部分写像で決まる。 *)
locale model_vars =
  fixes state_id :: "'s \<Rightarrow> state_id"
    and var_of   :: "'s \<Rightarrow> var_name \<Rightarrow> 'v option"      (* 変数取得子 *)
    and dict_of  :: "'v \<Rightarrow> ('v \<Rightarrow> 'v option) option"   (* 辞書取得子 *)
    and local_id :: "'v \<Rightarrow> state_id option"           (* 局所状態 ID 子 *)
  assumes vars_determine: "state_id s1 = state_id s2 \<Longrightarrow> var_of s1 = var_of s2 \<Longrightarrow> s1 = s2"
    and dicts_determine:  "dict_of d1 = Some f \<Longrightarrow> dict_of d2 = Some f \<Longrightarrow> d1 = d2"
begin

(* 状態 s2 は、状態 s1 の状態変数 x の辞書の、キー k の要素だけを y に替えた状態である。y が None のとき、キー k の要素を除いた状態である。 *)
definition with_entry :: "var_name \<Rightarrow> 'v \<Rightarrow> 'v option \<Rightarrow> 's \<Rightarrow> 's \<Rightarrow> bool" where
  "with_entry x k y s1 s2 \<longleftrightarrow> state_id s2 = state_id s1 \<and> (\<forall>x'. x' \<noteq> x \<longrightarrow> var_of s2 x' = var_of s1 x') \<and>
     (\<exists>d1 d2 f. var_of s1 x = Some d1 \<and> dict_of d1 = Some f \<and> var_of s2 x = Some d2 \<and> dict_of d2 = Some (f(k := y)))"

end

(* モードによらない構成要素。 *)
locale model_base = model_structure state_id edges start_edge edge_name is_event states + model_vars state_id var_of dict_of local_id
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and states :: "'s set"
    and var_of :: "'s \<Rightarrow> var_name \<Rightarrow> 'v option" and dict_of local_id

(* 有限モードの遷移。
   leaves_sound：ガードの値は、不明な葉の真偽値を真と偽のどちらとみなしても同じである。 *)
locale model_finite_steps = model_structure state_id edges start_edge edge_name is_event states
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and states :: "'s set" +
  fixes guard_tree_finite :: "'edge_id \<Rightarrow> gtree"                      (* ガード構造子 *)
    and init_finite       :: "'s list"                               (* 初期化子 *)
    and events_finite     :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event list"         (* イベント列挙子 *)
    and guard_finite      :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"       (* ガード評価子 *)
    and leaves_finite     :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> leaves"     (* ガード解析子 *)
    and trans_finite      :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's list"    (* 遷移子 *)
  assumes events_sound:   "s \<in> states \<Longrightarrow> (state_id s, e, q) \<in> set edges \<Longrightarrow> b \<in> set (events_finite e s) \<Longrightarrow> is_event e s b"
    and leaves_numbered:  "s \<in> states \<Longrightarrow> (state_id s, e, q) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> leaves_of (guard_tree_finite e) = [0..<length (leaves_finite e s b)]"
    and leaves_sound:     "s \<in> states \<Longrightarrow> (state_id s, e, q) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> v \<in> possible_leaf_values (leaves_finite e s b) \<Longrightarrow> guard_finite e s b = denotes_guard_tree (guard_tree_finite e) v"
    and trans_finite_lands:
      "s \<in> states \<Longrightarrow> (state_id s, e, Some t) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_finite e s b \<Longrightarrow> s' \<in> set (trans_finite e s b) \<Longrightarrow> state_id s' = t"

(* 有限モードの状態変数の列挙と置き換え。 *)
locale model_finite_vars = model_vars state_id var_of dict_of local_id
  for state_id :: "'s \<Rightarrow> state_id" and var_of :: "'s \<Rightarrow> var_name \<Rightarrow> 'v option" and dict_of local_id +
  fixes vars_finite      :: "'s \<Rightarrow> var_name list"                          (* 変数列挙子 *)
    and keys_finite      :: "'v \<Rightarrow> 'v list"                                (* キー列挙子 *)
    and put_entry_finite :: "var_name \<Rightarrow> 'v \<Rightarrow> 'v option \<Rightarrow> 's \<Rightarrow> 's option"  (* 要素設定子 *)
  assumes vars_all:    "distinct (vars_finite s) \<and> set (vars_finite s) = dom (var_of s)"
    and keys_all:      "dict_of d = Some f \<Longrightarrow> distinct (keys_finite d) \<and> set (keys_finite d) = dom f"
    and put_entry_iff: "put_entry_finite x k y s = Some s' \<longleftrightarrow> with_entry x k y s s'"

(* 辺のヒント。開始の辺には何も課さない。
   writes_finite：遷移で writes_finite にない状態変数の値は変わらない。
   reads_finite：reads_finite の状態変数の値が等しい、同じ状態の2つの事前状態では、その辺のイベント、ガードの値、ガードの葉の真偽値が等しく、
   事後状態のリストに現れる、writes_finite の状態変数の値の並びの集合が等しい。 *)
locale model_finite_hints = model_finite_steps state_id edges start_edge edge_name is_event states
    guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and states :: "'s set"
    and guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite +
  fixes var_of        :: "'s \<Rightarrow> var_name \<Rightarrow> 'v option"
    and reads_finite  :: "'edge_id \<Rightarrow> var_name list"
    and writes_finite :: "'edge_id \<Rightarrow> var_name list"
  assumes writes_sound:
      "s \<in> states \<Longrightarrow> (state_id s, e, Some t) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_finite e s b \<Longrightarrow>
       s' \<in> set (trans_finite e s b) \<Longrightarrow> x \<notin> set (writes_finite e) \<Longrightarrow> var_of s x = var_of s' x"
    and reads_events:
      "s1 \<in> states \<Longrightarrow> s2 \<in> states \<Longrightarrow> (state_id s1, e, q) \<in> set edges \<Longrightarrow> state_id s1 = state_id s2 \<Longrightarrow> (\<And>x. x \<in> set (reads_finite e) \<Longrightarrow> var_of s1 x = var_of s2 x) \<Longrightarrow>
       is_event e s1 = is_event e s2 \<and> set (events_finite e s1) = set (events_finite e s2)"
    and reads_guard:
      "s1 \<in> states \<Longrightarrow> s2 \<in> states \<Longrightarrow> (state_id s1, e, q) \<in> set edges \<Longrightarrow> state_id s1 = state_id s2 \<Longrightarrow> (\<And>x. x \<in> set (reads_finite e) \<Longrightarrow> var_of s1 x = var_of s2 x) \<Longrightarrow>
       is_event e s1 b \<Longrightarrow> guard_finite e s1 b = guard_finite e s2 b"
    and reads_leaves:
      "s1 \<in> states \<Longrightarrow> s2 \<in> states \<Longrightarrow> (state_id s1, e, q) \<in> set edges \<Longrightarrow> state_id s1 = state_id s2 \<Longrightarrow> (\<And>x. x \<in> set (reads_finite e) \<Longrightarrow> var_of s1 x = var_of s2 x) \<Longrightarrow>
       is_event e s1 b \<Longrightarrow> leaves_finite e s1 b = leaves_finite e s2 b"
    and reads_trans:
      "s1 \<in> states \<Longrightarrow> s2 \<in> states \<Longrightarrow> (state_id s1, e, Some t) \<in> set edges \<Longrightarrow> state_id s1 = state_id s2 \<Longrightarrow> (\<And>x. x \<in> set (reads_finite e) \<Longrightarrow> var_of s1 x = var_of s2 x) \<Longrightarrow>
       is_event e s1 b \<Longrightarrow> guard_finite e s1 b \<Longrightarrow>
       (\<lambda>s'. map (var_of s') (writes_finite e)) ` set (trans_finite e s1 b) = (\<lambda>s'. map (var_of s') (writes_finite e)) ` set (trans_finite e s2 b)"

(* 対称性：対称変換の集合 syms についての条件。
   対称変換は、状態の写像 f と可視イベントの写像 g の組 (f, g) であり、イベントには map_event g を施す。
   状態変数とフィールドの型が違っても、対称変換は状態と可視イベントの型だけで表せる。
   どの対称変換も、状態 ID・初期状態・試すイベント・ガード・遷移を保つ。
   置換子 perms_finite は、状態を移すのに使ってよい対称変換のリストを返す。
   syms は、この理論が条件を述べるためだけに固定する。 *)
locale model_finite_symmetry = model_finite_steps state_id edges start_edge edge_name is_event states
    guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and states :: "'s set"
    and guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite +
  fixes syms         :: "(('s \<Rightarrow> 's) \<times> ('a \<Rightarrow> 'a)) set"
    and perms_finite :: "'s \<Rightarrow> (('s \<Rightarrow> 's) \<times> ('a \<Rightarrow> 'a)) list"         (* 置換子 *)
  assumes syms_id:     "(id, id) \<in> syms"
    and syms_comp:     "(f, g) \<in> syms \<Longrightarrow> (f', g') \<in> syms \<Longrightarrow> (f \<circ> f', g \<circ> g') \<in> syms"
    and syms_inv:      "(f, g) \<in> syms \<Longrightarrow> bij f \<and> bij g \<and> (inv f, inv g) \<in> syms"
    and perms_sound:   "s \<in> states \<Longrightarrow> set (perms_finite s) \<subseteq> syms"
    and state_id_perm: "(f, g) \<in> syms \<Longrightarrow> s \<in> states \<Longrightarrow> f s \<in> states \<and> state_id (f s) = state_id s"
    and init_perm:     "(f, g) \<in> syms \<Longrightarrow> f ` set init_finite = set init_finite"
    and events_perm:   "(f, g) \<in> syms \<Longrightarrow> s \<in> states \<Longrightarrow> (state_id s, e, q) \<in> set edges \<Longrightarrow>
       set (events_finite e (f s)) = map_event g ` set (events_finite e s)"
    and guard_perm:    "(f, g) \<in> syms \<Longrightarrow> s \<in> states \<Longrightarrow> (state_id s, e, q) \<in> set edges \<Longrightarrow> b \<in> set (events_finite e s) \<Longrightarrow>
       guard_finite e (f s) (map_event g b) = guard_finite e s b"
    and trans_perm:    "(f, g) \<in> syms \<Longrightarrow> s \<in> states \<Longrightarrow> (state_id s, e, Some t) \<in> set edges \<Longrightarrow> b \<in> set (events_finite e s) \<Longrightarrow> guard_finite e s b \<Longrightarrow>
       set (trans_finite e (f s) (map_event g b)) = f ` set (trans_finite e s b)"

(* 有限モードのモデル。 *)
locale model_finite = model_base state_id edges start_edge edge_name is_event states var_of dict_of local_id +
  model_finite_hints state_id edges start_edge edge_name is_event states
    guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite var_of reads_finite writes_finite +
  model_finite_symmetry state_id edges start_edge edge_name is_event states
    guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite syms perms_finite +
  model_finite_vars state_id var_of dict_of local_id vars_finite keys_finite put_entry_finite
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and states :: "'s set" and var_of :: "'s \<Rightarrow> var_name \<Rightarrow> 'v option" and dict_of local_id
    and guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite
    and reads_finite writes_finite syms perms_finite vars_finite keys_finite put_entry_finite

(* 無限モードの構成要素が定める遷移：状態 s から、s から出て遷移先をもつ辺のイベント b により、状態 s' に遷移する。 *)
definition step_of :: "('s \<Rightarrow> state_id) \<Rightarrow> (state_id \<times> 'edge_id \<times> state_id option) list \<Rightarrow> ('edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool) \<Rightarrow>
    ('edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool) \<Rightarrow> ('edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's \<Rightarrow> bool) \<Rightarrow> ('s, 'a) step" where
  "step_of state_id edges is_event guard tr s b s' \<longleftrightarrow>
     (\<exists>e t. (state_id s, e, Some t) \<in> set edges \<and> is_event e s b \<and> guard e s b \<and> tr e s b s')"

(* 無限モードの遷移。無限モードをもつモデルでは、states は状態の型のすべての値の集合 UNIV である。無限モードで試すイベントは、イベント判定子が真を返すすべてのイベントである。 *)
locale model_infinite_steps = model_structure state_id edges start_edge edge_name is_event UNIV
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" +
  fixes init_infinite  :: "'s \<Rightarrow> bool"                             (* 初期化子 *)
    and guard_infinite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"       (* ガード評価子 *)
    and trans_infinite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's \<Rightarrow> bool"  (* 遷移子 *)
  assumes trans_infinite_lands:
      "(state_id s, e, Some t) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_infinite e s b \<Longrightarrow> trans_infinite e s b s' \<Longrightarrow> state_id s' = t"

context model_infinite_steps begin

abbreviation step :: "('s, 'a) step" where "step \<equiv> step_of state_id edges is_event guard_infinite trans_infinite"
abbreviation reach :: "'s \<Rightarrow> bool" where "reach \<equiv> lts_reach init_infinite step"

end

(* 無限モードのモデル。 *)
locale model_infinite = model_base state_id edges start_edge edge_name is_event UNIV var_of dict_of local_id +
  model_infinite_steps state_id edges start_edge edge_name is_event init_infinite guard_infinite trans_infinite
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and var_of :: "'s \<Rightarrow> var_name \<Rightarrow> 'v option" and dict_of local_id
    and init_infinite guard_infinite trans_infinite

(* 両モードの遷移：有限モードは無限モードの標本である。
   この理論は、ガードと遷移の条件を、無限モードで到達可能な状態に対してのみ課す。 *)
locale model_both_steps =
  model_finite_steps state_id edges start_edge edge_name is_event UNIV
    guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite +
  model_infinite_steps state_id edges start_edge edge_name is_event init_infinite guard_infinite trans_infinite
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"
    and guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite
    and init_infinite guard_infinite trans_infinite +
  assumes init_sound:  "s \<in> set init_finite \<Longrightarrow> init_infinite s"
    and guard_sound:   "reach s \<Longrightarrow> (state_id s, e, q) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_finite e s b = guard_infinite e s b"
    and trans_sound:   "reach s \<Longrightarrow> (state_id s, e, Some t) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_finite e s b \<Longrightarrow>
       s' \<in> set (trans_finite e s b) \<Longrightarrow> trans_infinite e s b s'"

(* 両モードを与えるモデル。 *)
locale model_both =
  model_finite state_id edges start_edge edge_name is_event UNIV var_of dict_of local_id
    guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite
    reads_finite writes_finite syms perms_finite vars_finite keys_finite put_entry_finite +
  model_infinite state_id edges start_edge edge_name is_event var_of dict_of local_id init_infinite guard_infinite trans_infinite +
  model_both_steps state_id edges start_edge edge_name is_event
    guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite init_infinite guard_infinite trans_infinite
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and var_of :: "'s \<Rightarrow> var_name \<Rightarrow> 'v option" and dict_of local_id
    and guard_tree_finite init_finite events_finite guard_finite leaves_finite trans_finite
    and reads_finite writes_finite syms perms_finite vars_finite keys_finite put_entry_finite
    and init_infinite guard_infinite trans_infinite

end
