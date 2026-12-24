theory Model_Spec imports LTS_Spec begin

(* 状態 ID：図で状態に付けた別名（state "Running" as running の running）。表示の名前ではない。 *)
type_synonym state_id = string
(* 状態変数の名前。 *)
type_synonym var_name = string
(* 辺の名前（INTERNAL_REPRESENTATION_ja.md#辺の名前）。ビルドをまたいで1本の辺を指す。 *)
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

(* 葉 l の真偽値を v l とするときの、構文木の真偽値。 *)
fun evaluate :: "('l \<Rightarrow> bool) \<Rightarrow> 'l tree \<Rightarrow> bool" where
  "evaluate v (Leaf l) = v l"
| "evaluate v (Op f ts) = f (map (evaluate v) ts)"

(* モードによらない構成要素：図の構造。's は図の状態の型（glue が与える）、
   'edge_id は辺の一時的な ID（EdgeEphemeralID）の型で、1回のビルドの中で1本の辺を指す。
   開始の辺 start_edge は辺列挙子の辺でない。この理論は、辺命名子を除く構成要素に、辺列挙子の辺についてだけ条件を課す。
   (state_id s, e, q) \<in> set edges は、e が状態 s から出る辺であることを表す。
   辺と状態を受ける構成要素が、s から出ない辺 e と s について返す値は定めない。 *)
locale model_base =
  fixes state_id   :: "'s \<Rightarrow> state_id"                                 (* 状態 ID 子 *)
    and edges      :: "(state_id \<times> 'edge_id \<times> state_id option) list"  (* 辺列挙子 *)
    and start_edge :: "'edge_id"                                      (* 開始の辺 *)
    and edge_name  :: "'edge_id \<Rightarrow> edge_name"                          (* 辺命名子 *)
    and is_event   :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"               (* イベント判定子 *)
  assumes edges_distinct: "distinct (map (\<lambda>(_, e, _). e) edges)"
    and start_not_edge:   "(p, start_edge, q) \<notin> set edges"
    and names_distinct:   "distinct (edge_name start_edge # map (\<lambda>(_, e, _). edge_name e) edges)"
    and end_event:        "(state_id s, e, None) \<in> set edges \<Longrightarrow> is_event e s b \<longleftrightarrow> b = Tick"
    and edge_event:       "(state_id s, e, Some t) \<in> set edges \<Longrightarrow> \<not> is_event e s Tick"

(* 有限モードの構成要素。 *)
locale model_finite = model_base state_id edges start_edge edge_name is_event
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" +
  fixes guard_tree_finite :: "'edge_id \<Rightarrow> gtree"                      (* ガード構造子 *)
    and reads_finite      :: "'edge_id \<Rightarrow> var_name list"              (* 辺のヒント *)
    and writes_finite     :: "'edge_id \<Rightarrow> var_name list"              (* 辺のヒント *)
    and init_finite       :: "'s list"                               (* 初期化子 *)
    and events_finite     :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event list"         (* イベント列挙子 *)
    and guard_finite      :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"       (* ガード評価子 *)
    and leaves_finite     :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool list"  (* ガード解析子 *)
    and trans_finite      :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's list"    (* 遷移子 *)
  assumes events_sound:   "(state_id s, e, q) \<in> set edges \<Longrightarrow> b \<in> set (events_finite e s) \<Longrightarrow> is_event e s b"
    and leaves_numbered:  "(state_id s, e, q) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> leaves_of (guard_tree_finite e) = [0..<length (leaves_finite e s b)]"
    and leaves_sound:     "(state_id s, e, q) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_finite e s b = evaluate ((!) (leaves_finite e s b)) (guard_tree_finite e)"
    and trans_finite_lands:
      "(state_id s, e, Some t) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_finite e s b \<Longrightarrow> s' \<in> set (trans_finite e s b) \<Longrightarrow> state_id s' = t"

(* 無限モードの構成要素が定める遷移：状態 s から、s から出て遷移先をもつ辺のイベント b により、状態 s' に遷移する。 *)
definition step_of :: "('s \<Rightarrow> state_id) \<Rightarrow> (state_id \<times> 'edge_id \<times> state_id option) list \<Rightarrow> ('edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool) \<Rightarrow>
    ('edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool) \<Rightarrow> ('edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's \<Rightarrow> bool) \<Rightarrow> ('s, 'a) step" where
  "step_of state_id edges is_event guard tr s b s' \<longleftrightarrow>
     (\<exists>e t. (state_id s, e, Some t) \<in> set edges \<and> is_event e s b \<and> guard e s b \<and> tr e s b s')"

context model_finite begin

(* 有限モードの遷移：イベント列挙子のイベントだけを試す。 *)
definition step_finite :: "('s, 'a) step" where
  "step_finite s b s' \<longleftrightarrow> (\<exists>e t. (state_id s, e, Some t) \<in> set edges \<and> b \<in> set (events_finite e s)
     \<and> guard_finite e s b \<and> s' \<in> set (trans_finite e s b))"

abbreviation reach_finite :: "'s \<Rightarrow> bool" where "reach_finite \<equiv> lts_reach (\<lambda>s. s \<in> set init_finite) step_finite"

end

(* 無限モードの構成要素。無限モードで試すイベントは、イベント判定子が真を返すすべてのイベントである。 *)
locale model_infinite = model_base state_id edges start_edge edge_name is_event
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" +
  fixes init_infinite  :: "'s \<Rightarrow> bool"                             (* 初期化子 *)
    and guard_infinite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool"       (* ガード評価子 *)
    and trans_infinite :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> 's \<Rightarrow> bool"  (* 遷移子 *)
  assumes trans_infinite_lands:
      "(state_id s, e, Some t) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_infinite e s b \<Longrightarrow> trans_infinite e s b s' \<Longrightarrow> state_id s' = t"

context model_infinite begin

abbreviation step :: "('s, 'a) step" where "step \<equiv> step_of state_id edges is_event guard_infinite trans_infinite"
abbreviation reach :: "'s \<Rightarrow> bool" where "reach \<equiv> lts_reach init_infinite step"

end

(* 両モードを与えるモデル：有限モードは無限モードの標本である。
   この理論は、ガードと遷移の条件を、無限モードで到達可能な状態に対してのみ課す。 *)
locale model_both =
  model_finite state_id edges start_edge edge_name is_event guard_tree_finite reads_finite writes_finite
    init_finite events_finite guard_finite leaves_finite trans_finite +
  model_infinite state_id edges start_edge edge_name is_event
    init_infinite guard_infinite trans_infinite
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and guard_tree_finite reads_finite writes_finite
    init_finite events_finite guard_finite leaves_finite trans_finite
    init_infinite guard_infinite trans_infinite +
  assumes init_sound:  "s \<in> set init_finite \<Longrightarrow> init_infinite s"
    and guard_sound:   "reach s \<Longrightarrow> (state_id s, e, q) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_finite e s b = guard_infinite e s b"
    and trans_sound:   "reach s \<Longrightarrow> (state_id s, e, Some t) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_finite e s b \<Longrightarrow>
       s' \<in> set (trans_finite e s b) \<Longrightarrow> trans_infinite e s b s'"

(* 辺のヒントの意味：有限モードのモデルが辺のヒントについて満たす条件。開始の辺には何も課さない。
   same x s1 s2 は、2つの状態の状態変数 x の値が等しい（どちらの状態も x をもたないときを含む）ことを表す。
   状態変数ごとに型が違うので、値を返す関数でなく、値の等しさの述語で述べる。
   2つの状態は、状態 ID とすべての状態変数の値が等しいとき等しい（same_determines）。
   writes_finite：遷移で writes_finite にない状態変数の値は変わらない。
   reads_finite：reads_finite の状態変数の値が等しい、同じ状態の2つの事前状態では、その辺のイベント、ガードの値、ガードの葉の真偽値が等しく、
   一方の事後状態ごとに、writes_finite の状態変数の値が等しい事後状態が他方にある。 *)
locale model_hints = model_finite state_id edges start_edge edge_name is_event guard_tree_finite reads_finite writes_finite
    init_finite events_finite guard_finite leaves_finite trans_finite
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and guard_tree_finite reads_finite writes_finite
    init_finite events_finite guard_finite leaves_finite trans_finite +
  fixes same :: "var_name \<Rightarrow> 's \<Rightarrow> 's \<Rightarrow> bool"
  assumes same_equiv: "equivp (same x)"
    and same_determines: "state_id s1 = state_id s2 \<Longrightarrow> (\<And>x. same x s1 s2) \<Longrightarrow> s1 = s2"
    and writes_sound:
      "(state_id s, e, Some t) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_finite e s b \<Longrightarrow>
       s' \<in> set (trans_finite e s b) \<Longrightarrow> x \<notin> set (writes_finite e) \<Longrightarrow> same x s s'"
    and reads_events:
      "(state_id s1, e, q) \<in> set edges \<Longrightarrow> state_id s1 = state_id s2 \<Longrightarrow> (\<And>x. x \<in> set (reads_finite e) \<Longrightarrow> same x s1 s2) \<Longrightarrow>
       is_event e s1 = is_event e s2 \<and> set (events_finite e s1) = set (events_finite e s2)"
    and reads_guard:
      "(state_id s1, e, q) \<in> set edges \<Longrightarrow> state_id s1 = state_id s2 \<Longrightarrow> (\<And>x. x \<in> set (reads_finite e) \<Longrightarrow> same x s1 s2) \<Longrightarrow>
       is_event e s1 b \<Longrightarrow> guard_finite e s1 b = guard_finite e s2 b"
    and reads_leaves:
      "(state_id s1, e, q) \<in> set edges \<Longrightarrow> state_id s1 = state_id s2 \<Longrightarrow> (\<And>x. x \<in> set (reads_finite e) \<Longrightarrow> same x s1 s2) \<Longrightarrow>
       is_event e s1 b \<Longrightarrow> leaves_finite e s1 b = leaves_finite e s2 b"
    and reads_trans:
      "(state_id s1, e, Some t) \<in> set edges \<Longrightarrow> state_id s1 = state_id s2 \<Longrightarrow> (\<And>x. x \<in> set (reads_finite e) \<Longrightarrow> same x s1 s2) \<Longrightarrow>
       is_event e s1 b \<Longrightarrow> guard_finite e s1 b \<Longrightarrow> s1' \<in> set (trans_finite e s1 b) \<Longrightarrow>
       \<exists>s2' \<in> set (trans_finite e s2 b). \<forall>x \<in> set (writes_finite e). same x s1' s2'"

(* 対称性：有限モードのモデルが、対称変換の集合 syms について満たす条件。
   対称変換は、状態の写像 f と可視イベントの写像 g の組 (f, g) であり、イベントには map_event g を施す。
   状態変数とフィールドの型が違っても、対称変換は状態と可視イベントの型だけで表せる。
   どの対称変換も、状態 ID・初期状態・試すイベント・ガード・遷移を保つ。
   置換子 perms_finite は、状態を移すのに使ってよい対称変換のリストを返す。 *)
locale model_symmetry = model_finite state_id edges start_edge edge_name is_event guard_tree_finite reads_finite writes_finite
    init_finite events_finite guard_finite leaves_finite trans_finite
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and guard_tree_finite reads_finite writes_finite
    init_finite events_finite guard_finite leaves_finite trans_finite +
  fixes syms         :: "(('s \<Rightarrow> 's) \<times> ('a \<Rightarrow> 'a)) set"
    and perms_finite :: "'s \<Rightarrow> (('s \<Rightarrow> 's) \<times> ('a \<Rightarrow> 'a)) list"         (* 置換子 *)
  assumes syms_id:     "(id, id) \<in> syms"
    and syms_comp:     "(f, g) \<in> syms \<Longrightarrow> (f', g') \<in> syms \<Longrightarrow> (f \<circ> f', g \<circ> g') \<in> syms"
    and syms_inv:      "(f, g) \<in> syms \<Longrightarrow> \<exists>(f', g') \<in> syms. f' \<circ> f = id \<and> f \<circ> f' = id \<and> g' \<circ> g = id \<and> g \<circ> g' = id"
    and perms_sound:   "set (perms_finite s) \<subseteq> syms"
    and state_id_perm: "(f, g) \<in> syms \<Longrightarrow> state_id (f s) = state_id s"
    and init_perm:     "(f, g) \<in> syms \<Longrightarrow> f ` set init_finite = set init_finite"
    and events_perm:   "(f, g) \<in> syms \<Longrightarrow> (state_id s, e, q) \<in> set edges \<Longrightarrow>
       set (events_finite e (f s)) = map_event g ` set (events_finite e s)"
    and guard_perm:    "(f, g) \<in> syms \<Longrightarrow> (state_id s, e, q) \<in> set edges \<Longrightarrow> b \<in> set (events_finite e s) \<Longrightarrow>
       guard_finite e (f s) (map_event g b) = guard_finite e s b"
    and trans_perm:    "(f, g) \<in> syms \<Longrightarrow> (state_id s, e, Some t) \<in> set edges \<Longrightarrow> b \<in> set (events_finite e s) \<Longrightarrow> guard_finite e s b \<Longrightarrow>
       set (trans_finite e (f s) (map_event g b)) = f ` set (trans_finite e s b)"

(* インスタンスの場所：インスタンスを保持する辞書の名前とキーの組を、外側の辞書から順に並べたもの。
   'key は、辞書のキーをまとめた型である（glue が与える）。 *)
type_synonym 'key inst_path = "(var_name \<times> 'key) list"

(* インスタンスの操作：Promotion で作った図の有限モードのモデルが満たす条件。
   インスタンスは、局所の状態の ID と、局所の状態変数の値の組である。
   'local は、局所の状態変数の値をまとめた型である（glue が与える）。
   can_put p y s は、状態 s の場所 p のインスタンスを y に替えた状態がある（y = None では、p のインスタンスを除いた状態がある）ことを表す。
   can_put は、この理論が条件を述べるためだけに固定する。
   moves_src・moves_dst：辺が動かすインスタンスの局所の状態は、遷移の前と後で、移動列挙子が返すとおりである。
   moves_can_put：辺が動かしたインスタンスは、同じ辞書の中に現れうるどのインスタンスにも替えられる。 *)
locale model_instances = model_hints state_id edges start_edge edge_name is_event guard_tree_finite reads_finite writes_finite
    init_finite events_finite guard_finite leaves_finite trans_finite same
  for state_id :: "'s \<Rightarrow> state_id" and edges :: "(state_id \<times> 'edge_id \<times> state_id option) list" and start_edge edge_name
    and is_event :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> bool" and guard_tree_finite reads_finite writes_finite
    init_finite events_finite guard_finite leaves_finite trans_finite same +
  fixes instances_finite    :: "'s \<Rightarrow> ('key inst_path \<times> state_id \<times> 'local) list"                                   (* インスタンス列挙子 *)
    and put_instance_finite :: "'key inst_path \<Rightarrow> (state_id \<times> 'local) option \<Rightarrow> 's \<Rightarrow> 's"                            (* インスタンス設定子 *)
    and moves_finite        :: "'edge_id \<Rightarrow> 's \<Rightarrow> 'a event \<Rightarrow> ('key inst_path \<times> state_id option \<times> state_id option) list"  (* 移動列挙子 *)
    and can_put             :: "'key inst_path \<Rightarrow> (state_id \<times> 'local) option \<Rightarrow> 's \<Rightarrow> bool"
  assumes instances_distinct: "distinct (map fst (instances_finite s))"
    and put_state_id: "can_put p y s \<Longrightarrow> state_id (put_instance_finite p y s) = state_id s"
    and put_here:     "can_put p y s \<Longrightarrow> map_of (instances_finite (put_instance_finite p y s)) p = y"
    and put_apart:    "can_put p y s \<Longrightarrow> take (length p) p' \<noteq> p \<Longrightarrow> take (length p') p \<noteq> p' \<Longrightarrow>
       map_of (instances_finite (put_instance_finite p y s)) p' = map_of (instances_finite s) p'"
    and put_vars:     "can_put p y s \<Longrightarrow> x \<noteq> fst (hd p) \<Longrightarrow> same x s (put_instance_finite p y s)"
    and moves_src:
      "reach_finite s \<Longrightarrow> (state_id s, e, Some t) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_finite e s b \<Longrightarrow>
       (p, q, q') \<in> set (moves_finite e s b) \<Longrightarrow> map_option fst (map_of (instances_finite s) p) = q"
    and moves_dst:
      "reach_finite s \<Longrightarrow> (state_id s, e, Some t) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_finite e s b \<Longrightarrow> s' \<in> set (trans_finite e s b) \<Longrightarrow>
       (p, q, q') \<in> set (moves_finite e s b) \<Longrightarrow> map_option fst (map_of (instances_finite s') p) = q'"
    and moves_can_put:
      "reach_finite s \<Longrightarrow> (state_id s, e, Some t) \<in> set edges \<Longrightarrow> is_event e s b \<Longrightarrow> guard_finite e s b \<Longrightarrow> s' \<in> set (trans_finite e s b) \<Longrightarrow>
       (p, q, q') \<in> set (moves_finite e s b) \<Longrightarrow> butlast p = [] \<or> map_of (instances_finite s') (butlast p) \<noteq> None \<Longrightarrow>
       y = None \<or> (\<exists>p' s''. reach_finite s'' \<and> map fst p' = map fst p \<and> map_of (instances_finite s'') p' = y) \<Longrightarrow> can_put p y s'"

end
