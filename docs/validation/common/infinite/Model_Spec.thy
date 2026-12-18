theory Model_Spec imports Main begin

(* 状態 ID：図で状態に付けた別名（state "Running" as running の running）。表示の名前ではない。 *)
type_synonym state_id = string
(* 状態変数の名前。 *)
type_synonym var_name = string
(* 辺の名前（INTERNAL_REPRESENTATION_ja.md#辺の名前）。ビルドをまたいで1本の辺を指す。 *)
type_synonym edge_name = string

(* イベントパターン（辺のラベルに書く形）。'n は名前（イベント・チャネル・辞書の名前）の型、'v は値（フィールドの値・キー・状態変数の値）の型である。 *)
datatype ('n, 'v) event_pattern =
    PTau "('n, 'v) event_pattern option"  (* tau：Some に元のイベントパターン（original）をもつ *)
  | PTick                                 (* ✓ *)
  | PSig 'n                               (* フィールドをもたない c *)
  | PLit 'n 'v                            (* c.リテラル：'v はリテラルの値 *)
  | PSend 'n                              (* c!式：送信フィールドの値は送信値子が与える *)
  | PRecv 'n                              (* c?識別子：受信フィールド *)
  | PInst 'n "('n, 'v) event_pattern"     (* 辞書 d のインスタンスのイベントパターン：d は辞書の名前、2つ目は局所の図のイベントパターンである *)

(* イベント（FDR の Event）：イベントパターンのフィールドとキーに値を与えたもの。 *)
datatype ('n, 'v) event =
    Tau "('n, 'v) event option"  (* tau：Some に元のイベントをもつ *)
  | Tick                         (* ✓ *)
  | Sig 'n                       (* フィールドをもたない c *)
  | Val 'n 'v                    (* c.v *)
  | Inst 'v "('n, 'v) event"     (* キー k のインスタンスの、局所の図のイベント。
                                    そのフィールドの値は、局所の図のイベントが値 v をもつとき組 (k, v)、もたないとき k である *)

(* 内部イベント：最も外側の構成子が Tau のイベントは、中身によらず内部イベントである。 *)
fun internal :: "('n, 'v) event \<Rightarrow> bool" where
  "internal (Tau _) = True"
| "internal _ = False"

(* イベントパターンが c!式 をもつか：送信値子の値を束縛に使うのは、このイベントパターンの辺だけである。 *)
fun has_send :: "('n, 'v) event_pattern \<Rightarrow> bool" where
  "has_send (PSend c) = True"
| "has_send (PTau (Some e)) = has_send e"
| "has_send (PInst d e) = has_send e"
| "has_send _ = False"

(* 有限モードのイベントパターンのイベント：送信値の関数 send、キー列挙子 keys、入力子 inp、それまでに束縛したキーのリスト ks
   （外側のインスタンスのキーが先）から、イベントパターンが表すイベントのうち有限モードで試すもののリストを返す。
   c!式 は、send が ks から返す値に束縛する。
   インスタンスのイベントパターンは、キーを辞書のキー列挙子の値 k に束縛し、局所の図のイベントパターンを ks @ [k] で束縛する。 *)
fun pattern_events_finite :: "('v list \<Rightarrow> 'v) \<Rightarrow> ('n \<Rightarrow> 'v list) \<Rightarrow> ('n \<Rightarrow> 'v list) \<Rightarrow> 'v list \<Rightarrow> ('n, 'v) event_pattern \<Rightarrow> ('n, 'v) event list" where
  "pattern_events_finite send keys inp ks (PTau None) = [Tau None]"
| "pattern_events_finite send keys inp ks (PTau (Some e)) = map (\<lambda>b. Tau (Some b)) (pattern_events_finite send keys inp ks e)"
| "pattern_events_finite send keys inp ks PTick = [Tick]"
| "pattern_events_finite send keys inp ks (PSig c) = [Sig c]"
| "pattern_events_finite send keys inp ks (PLit c x) = [Val c x]"
| "pattern_events_finite send keys inp ks (PSend c) = [Val c (send ks)]"
| "pattern_events_finite send keys inp ks (PRecv c) = map (Val c) (inp c)"
| "pattern_events_finite send keys inp ks (PInst d e) = concat (map (\<lambda>k. map (Inst k) (pattern_events_finite send keys inp (ks @ [k]) e)) (keys d))"

(* 無限モードのイベントパターンのイベント：b がイベントパターンの表すイベントのどれかであるとき真を返す。
   受信の値とキーは、その型のすべての値である。 *)
fun pattern_events_infinite :: "('v list \<Rightarrow> 'v) \<Rightarrow> 'v list \<Rightarrow> ('n, 'v) event_pattern \<Rightarrow> ('n, 'v) event \<Rightarrow> bool" where
  "pattern_events_infinite send ks (PTau None) b \<longleftrightarrow> b = Tau None"
| "pattern_events_infinite send ks (PTau (Some e)) b \<longleftrightarrow> (\<exists>b'. b = Tau (Some b') \<and> pattern_events_infinite send ks e b')"
| "pattern_events_infinite send ks PTick b \<longleftrightarrow> b = Tick"
| "pattern_events_infinite send ks (PSig c) b \<longleftrightarrow> b = Sig c"
| "pattern_events_infinite send ks (PLit c x) b \<longleftrightarrow> b = Val c x"
| "pattern_events_infinite send ks (PSend c) b \<longleftrightarrow> b = Val c (send ks)"
| "pattern_events_infinite send ks (PRecv c) b \<longleftrightarrow> (\<exists>x. b = Val c x)"
| "pattern_events_infinite send ks (PInst d e) b \<longleftrightarrow> (\<exists>k b'. b = Inst k b' \<and> pattern_events_infinite send (ks @ [k]) e b')"

(* ガードの論理結合子の構文木。葉 Leaf i は、ガード解析子が返すリストの i 番目を指す。 *)
datatype gtree = Leaf nat | And "gtree list" | Or "gtree list" | Not gtree

(* 構文木の葉の番号を、左から順に並べたリスト。 *)
fun leaf_ids :: "gtree \<Rightarrow> nat list" where
  "leaf_ids (Leaf i) = [i]"
| "leaf_ids (And ts) = concat (map leaf_ids ts)"
| "leaf_ids (Or ts) = concat (map leaf_ids ts)"
| "leaf_ids (Not t) = leaf_ids t"

(* 葉の真偽値のリストを、構文木に従って結合した真偽値。 *)
fun evaluate :: "gtree \<Rightarrow> bool list \<Rightarrow> bool" where
  "evaluate (Leaf i) ls = ls ! i"
| "evaluate (And ts) ls = (\<forall>t \<in> set ts. evaluate t ls)"
| "evaluate (Or ts) ls = (\<exists>t \<in> set ts. evaluate t ls)"
| "evaluate (Not t) ls = (\<not> evaluate t ls)"

(* モードによらない構成要素：図の構造。's は図の状態の型（glue が与える）、
   'e は辺の一時的な ID（EdgeEphemeralID）の型で、1回のビルドの中で1本の辺を指す。 *)
locale model_struct =
  fixes state_id   :: "'s \<Rightarrow> state_id"                                    (* 状態 ID 子 *)
    and edges      :: "(state_id \<times> 'e \<times> state_id option) list"           (* 辺列挙子 *)
    and label      :: "'e \<Rightarrow> edge_name \<times> ('n, 'v) event_pattern"                (* ラベル子 *)
    and guard_tree :: "'e \<Rightarrow> gtree"                                       (* ガード構造子 *)
    and reads      :: "'e \<Rightarrow> var_name list option"                        (* 辺のヒント *)
    and writes     :: "'e \<Rightarrow> var_name list option"                        (* 辺のヒント *)
  assumes edges_distinct: "distinct (map (\<lambda>(_, e, _). e) edges)"
    and names_distinct:   "distinct (map (\<lambda>(_, e, _). fst (label e)) edges)"
    and end_is_tick:      "(p, e, q) \<in> set edges \<Longrightarrow> (q = None) = (snd (label e) = PTick)"

(* 有限モードの構成要素。 *)
locale model_finite = model_struct +
  fixes init_finite       :: "'s list"                                          (* 初期化子 *)
    and send_finite       :: "'e \<Rightarrow> 's \<Rightarrow> 'v list \<Rightarrow> 'v"                         (* 送信値子 *)
    and keys_finite       :: "'n \<Rightarrow> 'v list"                                  (* キー列挙子 *)
    and input_finite      :: "'n \<Rightarrow> 'v list"                                  (* 入力子 *)
    and guard_finite      :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) event \<Rightarrow> bool"         (* ガード評価子 *)
    and leaves_finite     :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) event \<Rightarrow> bool list"    (* ガード解析子 *)
    and trans_finite      :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) event \<Rightarrow> 's list"      (* 遷移子 *)
  assumes leaves_numbered:  "leaf_ids (guard_tree e) = [0..<length (leaves_finite e s b)]"
    and leaves_sound:     "guard_finite e s b = evaluate (guard_tree e) (leaves_finite e s b)"
    and trans_finite_lands:
      "(p, e, Some q) \<in> set edges \<Longrightarrow> state_id s = p \<Longrightarrow> s' \<in> set (trans_finite e s b) \<Longrightarrow> state_id s' = q"

(* 無限モードの構成要素。無限モードの入力子とキー列挙子はその型のすべての値を受け付ける述語なので、ここには現れない。 *)
locale model_infinite = model_struct +
  fixes init_infinite       :: "'s \<Rightarrow> bool"                                     (* 初期化子 *)
    and send_infinite       :: "'e \<Rightarrow> 's \<Rightarrow> 'v list \<Rightarrow> 'v"                       (* 送信値子 *)
    and guard_infinite      :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) event \<Rightarrow> bool"       (* ガード評価子 *)
    and trans_infinite      :: "'e \<Rightarrow> 's \<Rightarrow> ('n, 'v) event \<Rightarrow> 's \<Rightarrow> bool"  (* 遷移子 *)
  assumes trans_infinite_lands:
      "(p, e, Some q) \<in> set edges \<Longrightarrow> state_id s = p \<Longrightarrow> trans_infinite e s b s' \<Longrightarrow> state_id s' = q"

(* 両モードを与えるモデル：有限モードは無限モードの標本である。 *)
locale model =
  model_finite state_id edges label guard_tree reads writes
    init_finite send_finite keys_finite input_finite guard_finite leaves_finite trans_finite +
  model_infinite state_id edges label guard_tree reads writes
    init_infinite send_infinite guard_infinite trans_infinite
  for state_id edges label guard_tree reads writes
    init_finite send_finite keys_finite input_finite guard_finite leaves_finite trans_finite
    init_infinite send_infinite guard_infinite trans_infinite +
  assumes init_sound:  "s \<in> set init_finite \<Longrightarrow> init_infinite s"
    and send_sound:    "(p, e, q) \<in> set edges \<Longrightarrow> has_send (snd (label e)) \<Longrightarrow> send_finite e s ks = send_infinite e s ks"
    and guard_sound:   "guard_finite e s b = guard_infinite e s b"
    and trans_sound:   "s' \<in> set (trans_finite e s b) \<Longrightarrow> trans_infinite e s b s'"

(* 辺のヒントの意味：有限モードのモデルが辺のヒントについて満たす条件。宣言のない辺には何も課さない。
   var は、状態と状態変数の名前から、その状態変数の値を返し、状態変数でない名前には None を返す。
   2つの状態は、状態 ID とすべての状態変数の値が等しいとき等しい（var_determines）。
   writes：遷移で writes にない状態変数の値は変わらない。
   reads：reads の状態変数の値が等しい、同じ状態の2つの事前状態では、同じイベントについて、
   ガードの値、送る値、事後状態の書き換える状態変数（writes の宣言がなければすべての状態変数）の値の組の集合が等しい。 *)
locale model_hints = model_finite +
  fixes var :: "'s \<Rightarrow> var_name \<Rightarrow> 'v option"
  assumes var_determines: "state_id s1 = state_id s2 \<Longrightarrow> var s1 = var s2 \<Longrightarrow> s1 = s2"
    and writes_sound:
      "writes e = Some ws \<Longrightarrow> s' \<in> set (trans_finite e s b) \<Longrightarrow> x \<notin> set ws \<Longrightarrow> var s' x = var s x"
    and reads_sound:
      "reads e = Some rs \<Longrightarrow> state_id s1 = state_id s2 \<Longrightarrow> (\<forall>x \<in> set rs. var s1 x = var s2 x) \<Longrightarrow>
       guard_finite e s1 b = guard_finite e s2 b \<and> send_finite e s1 ks = send_finite e s2 ks \<and>
       (\<lambda>s' x. if (case writes e of Some ws \<Rightarrow> x \<in> set ws | None \<Rightarrow> True) then var s' x else None)
         ` set (trans_finite e s1 b) =
       (\<lambda>s' x. if (case writes e of Some ws \<Rightarrow> x \<in> set ws | None \<Rightarrow> True) then var s' x else None)
         ` set (trans_finite e s2 b)"

(* イベントのフィールドの値とキーに、値の置換 \<pi> を施す。 *)
fun perm_event :: "('v \<Rightarrow> 'v) \<Rightarrow> ('n, 'v) event \<Rightarrow> ('n, 'v) event" where
  "perm_event \<pi> (Tau None) = Tau None"
| "perm_event \<pi> (Tau (Some b)) = Tau (Some (perm_event \<pi> b))"
| "perm_event \<pi> Tick = Tick"
| "perm_event \<pi> (Sig c) = Sig c"
| "perm_event \<pi> (Val c v) = Val c (\<pi> v)"
| "perm_event \<pi> (Inst k b) = Inst (\<pi> k) (perm_event \<pi> b)"

(* 値の上の関係 is_sym が許す置換：値の全単射であって、各値を is_sym が真を返す値に移すもの。 *)
definition admissible :: "('v \<Rightarrow> 'v \<Rightarrow> bool) \<Rightarrow> ('v \<Rightarrow> 'v) \<Rightarrow> bool" where
  "admissible is_sym \<pi> \<longleftrightarrow> bij \<pi> \<and> (\<forall>v. is_sym v (\<pi> v))"

(* 対称性：有限モードのモデルが、値の上の同値関係 is_sym と、状態の値に置換を施す perm について満たす条件。
   is_sym が許すどの置換も、初期状態・入力子・キー列挙子・送る値・ガード・遷移を保つ。 *)
locale model_symmetry = model_finite +
  fixes is_sym :: "'v \<Rightarrow> 'v \<Rightarrow> bool"
    and perm :: "('v \<Rightarrow> 'v) \<Rightarrow> 's \<Rightarrow> 's"
  assumes sym_equiv: "equivp is_sym"
    and perm_id: "perm id s = s"
    and perm_comp: "perm (\<pi> \<circ> \<sigma>) s = perm \<pi> (perm \<sigma> s)"
    and perm_state_id: "admissible is_sym \<pi> \<Longrightarrow> state_id (perm \<pi> s) = state_id s"
    and init_perm: "admissible is_sym \<pi> \<Longrightarrow> s \<in> set init_finite \<longleftrightarrow> perm \<pi> s \<in> set init_finite"
    and input_perm: "admissible is_sym \<pi> \<Longrightarrow> v \<in> set (input_finite c) \<longleftrightarrow> \<pi> v \<in> set (input_finite c)"
    and keys_perm: "admissible is_sym \<pi> \<Longrightarrow> k \<in> set (keys_finite d) \<longleftrightarrow> \<pi> k \<in> set (keys_finite d)"
    and send_perm: "admissible is_sym \<pi> \<Longrightarrow> (p, e, q) \<in> set edges \<Longrightarrow> has_send (snd (label e)) \<Longrightarrow>
       send_finite e (perm \<pi> s) (map \<pi> ks) = \<pi> (send_finite e s ks)"
    and guard_perm: "admissible is_sym \<pi> \<Longrightarrow> guard_finite e (perm \<pi> s) (perm_event \<pi> b) = guard_finite e s b"
    and trans_perm: "admissible is_sym \<pi> \<Longrightarrow>
       s' \<in> set (trans_finite e s b) \<longleftrightarrow> perm \<pi> s' \<in> set (trans_finite e (perm \<pi> s) (perm_event \<pi> b))"

(* 有限モードで試すイベントは、イベントパターンが表すイベントである。 *)
lemma pattern_events_finite_infinite: "b \<in> set (pattern_events_finite send keys inp ks e) \<Longrightarrow> pattern_events_infinite send ks e b"
  by (induct send keys inp ks e arbitrary: b rule: pattern_events_finite.induct) auto

end
