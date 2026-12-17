theory IR_Ops_Spec imports IR_Spec begin

(* 演算の仕様は関数そのものである。
   事前条件は真であり、事後条件は「出力はこの関数の値に等しい」である。
   関数の値の辺は、辺の一時的な ID の代わりに辺の名前をもつ。 *)

section \<open>IST の書き換え\<close>

(* 状態変数の名前と表記に接尾辞を付ける。チャネルパラメータは変えない。 *)
fun rename :: "string \<Rightarrow> ist \<Rightarrow> ist" and rename_part :: "string \<Rightarrow> part \<Rightarrow> part" where
  "rename x (Opaque ps) = Opaque (map (rename_part x) ps)"
| "rename x (Conj gs) = Conj (map (rename x) gs)"
| "rename x (ChanParam n t) = ChanParam n t"
| "rename x (PreVar n t) = PreVar (n @ x) (t @ x)"
| "rename x (PostVar n t) = PostVar (n @ x) (t @ x)"
| "rename x (Member e m) = Member (rename x e) m"
| "rename x (Subscript e i) = Subscript (rename x e) (rename x i)"
| "rename x (Fst e) = Fst (rename x e)"
| "rename x (Snd e) = Snd (rename x e)"
| "rename x (Tuple a b) = Tuple (rename x a) (rename x b)"
| "rename x (At d k s) = At (rename x d) (rename x k) s"
| "rename x (Equal a b) = Equal (rename x a) (rename x b)"
| "rename x (Implies a b) = Implies (rename x a) (rename x b)"
| "rename x (Absent d k) = Absent (rename x d) (rename x k)"
| "rename x (Others d d0 k) = Others (rename x d) (rename x d0) (rename x k)"
| "rename_part x (Text s) = Text s"
| "rename_part x (Sub e) = Sub (rename x e)"

(* チャネルパラメータを、σ がその名前に与える IST に同時に置き換える。 *)
fun substs :: "(string \<times> ist) list \<Rightarrow> ist \<Rightarrow> ist" and substs_part :: "(string \<times> ist) list \<Rightarrow> part \<Rightarrow> part" where
  "substs \<sigma> (Opaque ps) = Opaque (map (substs_part \<sigma>) ps)"
| "substs \<sigma> (Conj gs) = Conj (map (substs \<sigma>) gs)"
| "substs \<sigma> (ChanParam m u) = (case map_of \<sigma> m of Some t \<Rightarrow> t | None \<Rightarrow> ChanParam m u)"
| "substs \<sigma> (PreVar m u) = PreVar m u"
| "substs \<sigma> (PostVar m u) = PostVar m u"
| "substs \<sigma> (Member e m) = Member (substs \<sigma> e) m"
| "substs \<sigma> (Subscript e i) = Subscript (substs \<sigma> e) (substs \<sigma> i)"
| "substs \<sigma> (Fst e) = Fst (substs \<sigma> e)"
| "substs \<sigma> (Snd e) = Snd (substs \<sigma> e)"
| "substs \<sigma> (Tuple a b) = Tuple (substs \<sigma> a) (substs \<sigma> b)"
| "substs \<sigma> (At d k s) = At (substs \<sigma> d) (substs \<sigma> k) s"
| "substs \<sigma> (Equal a b) = Equal (substs \<sigma> a) (substs \<sigma> b)"
| "substs \<sigma> (Implies a b) = Implies (substs \<sigma> a) (substs \<sigma> b)"
| "substs \<sigma> (Absent d k) = Absent (substs \<sigma> d) (substs \<sigma> k)"
| "substs \<sigma> (Others d d0 k) = Others (substs \<sigma> d) (substs \<sigma> d0) (substs \<sigma> k)"
| "substs_part \<sigma> (Text s) = Text s"
| "substs_part \<sigma> (Sub e) = Sub (substs \<sigma> e)"

(* 置き換え σ の後に置き換え τ を施す置き換え。 *)
definition then_substs :: "(string \<times> ist) list \<Rightarrow> (string \<times> ist) list \<Rightarrow> (string \<times> ist) list" where
  "then_substs \<sigma> \<tau> = map (\<lambda>(n, t). (n, substs \<tau> t)) \<sigma> @ \<tau>"

(* イベントの中の式のチャネルパラメータを置き換える。受信する識別子は変えない。 *)
fun substs_event :: "(string \<times> ist) list \<Rightarrow> event \<Rightarrow> event" where
  "substs_event \<sigma> (Tau (Some e)) = Tau (Some (substs_event \<sigma> e))"
| "substs_event \<sigma> (Chan c l) = Chan c (substs \<sigma> l)"
| "substs_event \<sigma> (Send c v) = Send c (substs \<sigma> v)"
| "substs_event \<sigma> (Inst d k e) = Inst d k (substs_event \<sigma> e)"
| "substs_event \<sigma> e = e"

fun rename_event :: "string \<Rightarrow> event \<Rightarrow> event" where
  "rename_event x (Tau (Some e)) = Tau (Some (rename_event x e))"
| "rename_event x (Chan c l) = Chan c (rename x l)"
| "rename_event x (Send c v) = Send c (rename x v)"
| "rename_event x (Inst d k e) = Inst d k (rename_event x e)"
| "rename_event x e = e"

(* 事後の状態変数 v が事前の値と等しい、という条件。 *)
definition unchanged :: "var_name \<Rightarrow> ist" where
  "unchanged v = Equal (PostVar v v) (PreVar v v)"

definition conj :: "ist list \<Rightarrow> ist" where
  "conj gs = Conj gs"

section \<open>並行合成\<close>

(* イベントの名前：同期の判定に使う。tau と ✓ は名前をもたない。インスタンスのイベントの名前は局所の図のイベントの名前である。 *)
fun ev_name :: "event \<Rightarrow> chan_name option" where
  "ev_name (EvName n) = Some n"
| "ev_name (Chan c _) = Some c"
| "ev_name (Recv c _) = Some c"
| "ev_name (Send c _) = Some c"
| "ev_name (Inst d k e) = ev_name e"
| "ev_name _ = None"

(* イベントの値（チャネルパラメータ）の IST。インスタンスのイベントの値は、キーと局所の図のイベントの値の組であり、
   局所の図のイベントが値をもたなければキーである。 *)
fun ev_value :: "event \<Rightarrow> ist option" where
  "ev_value (Chan c l) = Some l"
| "ev_value (Send c v) = Some v"
| "ev_value (Recv c x) = Some (ChanParam x x)"
| "ev_value (Inst d k e) = Some (case ev_value e of Some v \<Rightarrow> Tuple (ChanParam k k) v | None \<Rightarrow> ChanParam k k)"
| "ev_value _ = None"

(* インスタンスのイベントを、他方が送る値 w に合わせる。受信する部分（キーと局所の受信）は w の対応する部分に置き換え、
   値の決まった部分（局所の送信とリテラル）は w の対応する部分に等しいというガードにする。 *)
fun match_value :: "event \<Rightarrow> ist \<Rightarrow> ist list \<times> (string \<times> ist) list" where
  "match_value (Recv c x) w = ([], [(x, w)])"
| "match_value (Send c v) w = ([Equal v w], [])"
| "match_value (Chan c l) w = ([Equal l w], [])"
| "match_value (Inst d k e) w = (case ev_value e of
     None \<Rightarrow> ([], [(k, w)])
   | Some _ \<Rightarrow> (case match_value e (Snd w) of (gs, \<sigma>) \<Rightarrow> (gs, (k, Fst w) # \<sigma>)))"
| "match_value e w = ([], [])"

(* 同期する2つのイベントの単一化。結果は、イベント、加えるガード、左右のチャネルパラメータの置き換えである。
   2つのインスタンスのイベントは、局所の図のイベントを単一化し、右のキーを左のキーに置き換える。 *)
fun unify :: "event \<Rightarrow> event \<Rightarrow> (event \<times> ist list \<times> (string \<times> ist) list \<times> (string \<times> ist) list) option" where
  "unify (EvName a) (EvName b) = (if a = b then Some (EvName a, [], [], []) else None)"
| "unify (Chan c l) (Chan d m) = (if c = d then Some (Chan c l, [Equal l m], [], []) else None)"
| "unify (Chan c l) (Send d v) = (if c = d then Some (Chan c l, [Equal l v], [], []) else None)"
| "unify (Send c v) (Chan d l) = (if c = d then Some (Chan d l, [Equal v l], [], []) else None)"
| "unify (Send c v) (Send d w) = (if c = d then Some (Send c v, [Equal v w], [], []) else None)"
| "unify (Recv c x) (Chan d l) = (if c = d then Some (Chan d l, [], [(x, l)], []) else None)"
| "unify (Chan c l) (Recv d y) = (if c = d then Some (Chan c l, [], [], [(y, l)])  else None)"
| "unify (Recv c x) (Send d v) = (if c = d then Some (Send d v, [], [(x, v)], []) else None)"
| "unify (Send c v) (Recv d y) = (if c = d then Some (Send c v, [], [], [(y, v)]) else None)"
| "unify (Recv c x) (Recv d y) = (if c = d then Some (Recv c x, [], [], [(y, ChanParam x x)]) else None)"
| "unify (Inst d k e) (Inst d' k' e') = (case unify e e' of
     Some (u, gs, \<sigma>a, \<sigma>b) \<Rightarrow> Some (Inst d k (substs_event [(k', ChanParam k k)] u), map (substs [(k', ChanParam k k)]) gs,
                                \<sigma>a, (k', ChanParam k k) # \<sigma>b)
   | None \<Rightarrow> None)"
| "unify (Inst d k e) (Recv c y) = (case (ev_name e, ev_value (Inst d k e)) of
     (Some c', Some w) \<Rightarrow> if c = c' then Some (Inst d k e, [], [], [(y, w)]) else None | _ \<Rightarrow> None)"
| "unify (Recv c x) (Inst d k e) = (case (ev_name e, ev_value (Inst d k e)) of
     (Some c', Some w) \<Rightarrow> if c = c' then Some (Inst d k e, [], [(x, w)], []) else None | _ \<Rightarrow> None)"
| "unify (Inst d k e) (Send c v) = (if ev_name e = Some c then
     (case match_value (Inst d k e) v of (gs, \<sigma>) \<Rightarrow> Some (Send c v, map (substs \<sigma>) gs, \<sigma>, [])) else None)"
| "unify (Send c v) (Inst d k e) = (if ev_name e = Some c then
     (case match_value (Inst d k e) v of (gs, \<sigma>) \<Rightarrow> Some (Send c v, map (substs \<sigma>) gs, [], \<sigma>)) else None)"
| "unify (Inst d k e) (Chan c l) = (if ev_name e = Some c then
     (case match_value (Inst d k e) l of (gs, \<sigma>) \<Rightarrow> Some (Chan c l, map (substs \<sigma>) gs, \<sigma>, [])) else None)"
| "unify (Chan c l) (Inst d k e) = (if ev_name e = Some c then
     (case match_value (Inst d k e) l of (gs, \<sigma>) \<Rightarrow> Some (Chan c l, map (substs \<sigma>) gs, [], \<sigma>)) else None)"
| "unify _ _ = None"

(* 状態 ID の _ を _u に置き換える。結果は __ を含まない。 *)
fun esc :: "string \<Rightarrow> string" where
  "esc [] = []"
| "esc (c # s) = (if c = CHR ''_'' then CHR ''_'' # CHR ''u'' # esc s else c # esc s)"

(* 2つの状態 ID から、積の状態の状態 ID を作る。__ は2つの ID の区切りにだけ現れるので、異なる組からは異なる ID ができる。 *)
definition pair_id :: "string \<Rightarrow> string \<Rightarrow> string" where
  "pair_id a b = esc a @ ''__'' @ esc b"

definition pair_state :: "state \<Rightarrow> state \<Rightarrow> state" where
  "pair_state a b = \<lparr>st_name = ''('' @ st_name a @ '', '' @ st_name b @ '')'', st_parent = None,
     st_vars = map (\<lambda>(v, t). (v @ ''_1'', t)) (st_vars a) @ map (\<lambda>(v, t). (v @ ''_2'', t)) (st_vars b)\<rparr>"

(* 2つのヒントの和。どちらかが宣言をもたなければ、和も宣言をもたない。 *)
definition hints_join :: "'a list option \<Rightarrow> 'a list option \<Rightarrow> 'a list option" where
  "hints_join a b = (case (a, b) of (Some x, Some y) \<Rightarrow> Some (x @ y) | _ \<Rightarrow> None)"

definition rn_hint :: "string \<Rightarrow> var_name list option \<Rightarrow> var_name list option" where
  "rn_hint x h = map_option (map (\<lambda>v. v @ x)) h"

(* 同期する2本の辺から1本の辺を作る。 *)
definition sync_edge :: "edge \<Rightarrow> edge \<Rightarrow> edge option" where
  "sync_edge a b = (case unify (rename_event ''_1'' (e_event a)) (rename_event ''_2'' (e_event b)) of
     None \<Rightarrow> None
   | Some (ev, extra, \<sigma>a, \<sigma>b) \<Rightarrow> Some \<lparr>e_name = Synced (e_name a) (e_name b),
       e_src = pair_id (e_src a) (e_src b), e_dst = pair_id (e_dst a) (e_dst b), e_event = ev,
       e_guard = conj ([substs \<sigma>a (rename ''_1'' (e_guard a)), substs \<sigma>b (rename ''_2'' (e_guard b))] @ extra),
       e_post = conj [substs \<sigma>a (rename ''_1'' (e_post a)), substs \<sigma>b (rename ''_2'' (e_post b))],
       e_reads = hints_join (rn_hint ''_1'' (e_reads a)) (rn_hint ''_2'' (e_reads b)),
       e_writes = hints_join (rn_hint ''_1'' (e_writes a)) (rn_hint ''_2'' (e_writes b))\<rparr>)"

(* 同期しない左の辺：右の各状態で動き、右の状態変数は変えない。 *)
definition left_edge :: "edge \<Rightarrow> state_id \<times> state \<Rightarrow> edge" where
  "left_edge a r = \<lparr>e_name = OnRight (e_name a) (fst r),
       e_src = pair_id (e_src a) (fst r), e_dst = pair_id (e_dst a) (fst r),
       e_event = rename_event ''_1'' (e_event a),
       e_guard = rename ''_1'' (e_guard a),
       e_post = conj (rename ''_1'' (e_post a) # map (\<lambda>(v, _). unchanged (v @ ''_2'')) (st_vars (snd r))),
       e_reads = rn_hint ''_1'' (e_reads a), e_writes = rn_hint ''_1'' (e_writes a)\<rparr>"

definition right_edge :: "state_id \<times> state \<Rightarrow> edge \<Rightarrow> edge" where
  "right_edge l b = \<lparr>e_name = OnLeft (fst l) (e_name b),
       e_src = pair_id (fst l) (e_src b), e_dst = pair_id (fst l) (e_dst b),
       e_event = rename_event ''_2'' (e_event b),
       e_guard = rename ''_2'' (e_guard b),
       e_post = conj (rename ''_2'' (e_post b) # map (\<lambda>(v, _). unchanged (v @ ''_1'')) (st_vars (snd l))),
       e_reads = rn_hint ''_2'' (e_reads b), e_writes = rn_hint ''_2'' (e_writes b)\<rparr>"

definition synced :: "chan_name list \<Rightarrow> edge \<Rightarrow> bool" where
  "synced S e \<longleftrightarrow> (case ev_name (e_event e) of Some n \<Rightarrow> n \<in> set S | None \<Rightarrow> False)"

(* 同じ名前のチャネルの型は同じでなければならない。 *)
definition channels_agree :: "(chan_name \<times> ty) list \<Rightarrow> (chan_name \<times> ty) list \<Rightarrow> bool" where
  "channels_agree cs ds \<longleftrightarrow> (\<forall>(c, t) \<in> set cs. \<forall>(d, u) \<in> set ds. c = d \<longrightarrow> t = u)"

definition merge_channels :: "(chan_name \<times> ty) list \<Rightarrow> (chan_name \<times> ty) list \<Rightarrow> (chan_name \<times> ty) list" where
  "merge_channels cs ds = cs @ filter (\<lambda>(d, _). d \<notin> fst ` set cs) ds"

definition parallel :: "chan_name list \<Rightarrow> model \<Rightarrow> model \<Rightarrow> model result" where
  "parallel S L R = (
     let sts = [(pair_id (fst a) (fst b), pair_state (snd a) (snd b)). a \<leftarrow> m_states L, b \<leftarrow> m_states R] in
     if m_promotes L \<noteq> [] \<or> m_promotes R \<noteq> [] then Err ''Promotion before parallel composition''
     else if \<not> channels_agree (m_channels L) (m_channels R) then Err ''channel type mismatch''
     else if (\<exists>a \<in> set (m_edges L). \<exists>b \<in> set (m_edges R). synced S a \<and> synced S b \<and>
                ev_name (e_event a) = ev_name (e_event b) \<and> unify (e_event a) (e_event b) = None)
       then Err ''an event and a channel share a name''
     else Ok \<lparr>m_states = sts,
       m_channels = merge_channels (m_channels L) (m_channels R),
       m_start = \<lparr>s_name = Synced (s_name (m_start L)) (s_name (m_start R)),
         s_dst = pair_id (s_dst (m_start L)) (s_dst (m_start R)),
         s_post = conj [rename ''_1'' (s_post (m_start L)), rename ''_2'' (s_post (m_start R))]\<rparr>,
       m_edges = [e. a \<leftarrow> m_edges L, b \<leftarrow> m_edges R, synced S a, synced S b, e \<leftarrow> (case sync_edge a b of Some e \<Rightarrow> [e] | None \<Rightarrow> [])]
         @ [left_edge a r. a \<leftarrow> m_edges L, \<not> synced S a, r \<leftarrow> m_states R]
         @ [right_edge l b. l \<leftarrow> m_states L, b \<leftarrow> m_edges R, \<not> synced S b],
       m_ends = [\<lparr>t_name = Synced (t_name a) (t_name b), t_src = pair_id (t_src a) (t_src b)\<rparr>. a \<leftarrow> m_ends L, b \<leftarrow> m_ends R],
       m_promotes = [],
       m_syncs = m_syncs L @ m_syncs R\<rparr>)"

section \<open>隠蔽\<close>

definition hide_event :: "chan_name list \<Rightarrow> event \<Rightarrow> event" where
  "hide_event H e = (case ev_name e of Some n \<Rightarrow> if n \<in> set H then Tau (Some e) else e | None \<Rightarrow> e)"

definition hide :: "chan_name list \<Rightarrow> model \<Rightarrow> model result" where
  "hide H m = (if m_promotes m \<noteq> [] then Err ''Promotion before hiding''
     else Ok (m\<lparr>m_edges := map (\<lambda>e. e\<lparr>e_event := hide_event H (e_event e)\<rparr>) (m_edges m)\<rparr>))"

section \<open>Promotion\<close>

(* 局所の状態変数を、辞書 d のキー k のインスタンスの状態変数に置き換える。 *)
fun localize :: "var_name \<Rightarrow> ist \<Rightarrow> ist \<Rightarrow> ist" and localize_part :: "var_name \<Rightarrow> ist \<Rightarrow> part \<Rightarrow> part" where
  "localize d k (Opaque ps) = Opaque (map (localize_part d k) ps)"
| "localize d k (Conj gs) = Conj (map (localize d k) gs)"
| "localize d k (ChanParam n t) = ChanParam n t"
| "localize d k (PreVar n t) = Member (Snd (Subscript (PreVar d d) k)) n"
| "localize d k (PostVar n t) = Member (Snd (Subscript (PostVar d d) k)) n"
| "localize d k (Member e m) = Member (localize d k e) m"
| "localize d k (Subscript e i) = Subscript (localize d k e) (localize d k i)"
| "localize d k (Fst e) = Fst (localize d k e)"
| "localize d k (Snd e) = Snd (localize d k e)"
| "localize d k (Tuple a b) = Tuple (localize d k a) (localize d k b)"
| "localize d k (At e i s) = At (localize d k e) (localize d k i) s"
| "localize d k (Equal a b) = Equal (localize d k a) (localize d k b)"
| "localize d k (Implies a b) = Implies (localize d k a) (localize d k b)"
| "localize d k (Absent e i) = Absent (localize d k e) (localize d k i)"
| "localize d k (Others e e0 i) = Others (localize d k e) (localize d k e0) (localize d k i)"
| "localize_part d k (Text s) = Text s"
| "localize_part d k (Sub e) = Sub (localize d k e)"

(* 局所の図のイベントの式を、辞書 d のキー k のインスタンスの式にする。 *)
fun localize_event :: "var_name \<Rightarrow> ist \<Rightarrow> event \<Rightarrow> event" where
  "localize_event d k (Tau (Some e)) = Tau (Some (localize_event d k e))"
| "localize_event d k (Chan c l) = Chan c (localize d k l)"
| "localize_event d k (Send c v) = Send c (localize d k v)"
| "localize_event d k (Inst d' k' e) = Inst d' k' (localize_event d k e)"
| "localize_event d k e = e"

(* 局所の図のイベントを、辞書 d のキーの識別子 k のインスタンスのイベントにする。
   局所の tau と局所で隠蔽したイベントは内部イベントのままであり、インスタンスのイベントを元のイベントにもつ。
   局所の図は ✓ をもたない（promote_core がエラーにする）。 *)
fun lift_event :: "var_name \<Rightarrow> string \<Rightarrow> event \<Rightarrow> event" where
  "lift_event d k (Tau t) = Tau (Some (Inst d k (localize_event d (ChanParam k k) (Tau t))))"
| "lift_event d k e = Inst d k (localize_event d (ChanParam k k) e)"

(* constrain の照合：局所の図のイベント e に constrain (f, g) が掛かるとき、持ち上げた辺に加えるガードを返す。
   ? と ! はチャネルと向きで照合し、識別子を受信した値または送る値に置き換える。
   リテラルはチャネルで照合し、辺の値がリテラルに等しいときに限り g を課す。loc は局所の式をインスタンスの式にする。 *)
fun constrain_guard :: "(ist \<Rightarrow> ist) \<Rightarrow> constrain_form \<Rightarrow> ist \<Rightarrow> event \<Rightarrow> ist option" where
  "constrain_guard loc (CRecv c q) g (Recv d x) = (if c = d then Some (substs [(q, ChanParam x x)] g) else None)"
| "constrain_guard loc (CSend c q) g (Send d v) = (if c = d then Some (substs [(q, loc v)] g) else None)"
| "constrain_guard loc (CLit c l) g e = (case (ev_name e, ev_value e) of
     (Some d, Some w) \<Rightarrow> if c = d then Some (Implies (Equal (loc w) l) g) else None | _ \<Rightarrow> None)"
| "constrain_guard loc f g e = None"

(* Promotion で生成した辺。フレーム（変えない状態変数）を加える前の形である。 *)
record gen_edge =
  g_local :: event               (* 局所の図のイベントの式をインスタンスの式にしたもの *)
  g_key :: string                (* キーの識別子 *)
  g_dict :: var_name             (* 書き換える辞書 *)
  g_edge :: edge

(* 局所の図の辺の1本を、辞書の辺に持ち上げる。pre と post は、キーを受けて局所の状態についての条件を返す。
   keeps は、局所の辺がインスタンスの局所の状態も局所の状態変数も変えないとき真である。
   ヒント：持ち上げた辺のガードと事後条件は辞書 d だけを読み、辞書 d は keeps のときに限り変わらない。
   constrain のガードはほかの状態変数も読みうるので、constrain が掛かる辺の reads は宣言をもたない。 *)
definition lift_one :: "state_id \<Rightarrow> promote \<Rightarrow> edge_name \<Rightarrow> event \<Rightarrow> ist \<Rightarrow> ist \<Rightarrow> (ist \<Rightarrow> ist) \<Rightarrow> (ist \<Rightarrow> ist) \<Rightarrow> bool \<Rightarrow> gen_edge" where
  "lift_one j p n ev g pst pre post keeps = (
     let d = p_dict p; k = p_id_param p; key = ChanParam k k; loc = localize d key;
         cs = concat [(case constrain_guard loc f c ev of Some c' \<Rightarrow> [c'] | None \<Rightarrow> []). (f, c) \<leftarrow> p_constrains p] in
     \<lparr>g_local = localize_event d key ev, g_key = k, g_dict = d,
      g_edge = \<lparr>e_name = Lifted j n, e_src = p_parent p, e_dst = p_parent p, e_event = lift_event d k ev,
        e_guard = conj ([pre key, loc g] @ cs),
        e_post = conj [post key, loc pst, Others (PostVar d d) (PreVar d d) key],
        e_reads = (if cs = [] then Some [d] else None), e_writes = Some (if keeps then [] else [d])\<rparr>\<rparr>)"

(* promote の状態 j の辞書に、局所の図 L の辺を持ち上げる。 *)
definition lift_local :: "state_id \<Rightarrow> promote \<Rightarrow> local_model \<Rightarrow> gen_edge list" where
  "lift_local j p L = (let d = p_dict p in
     [lift_one j p (ls_name s) (ls_event s) (ls_guard s) (ls_post s)
        (\<lambda>k. Absent (PreVar d d) k) (\<lambda>k. At (PostVar d d) k (ls_dst s)) False. s \<leftarrow> l_starts L]
   @ [lift_one j p (e_name e) (e_event e) (e_guard e) (e_post e)
        (\<lambda>k. At (PreVar d d) k (e_src e)) (\<lambda>k. At (PostVar d d) k (e_dst e))
        (e_src e = e_dst e \<and> e_writes e = Some []). e \<leftarrow> l_edges L]
   @ [lift_one j p (le_name e) (le_event e) (le_guard e) (Conj [])
        (\<lambda>k. At (PreVar d d) k (le_src e)) (\<lambda>k. Absent (PostVar d d) k) False. e \<leftarrow> l_ends L])"

(* 局所の図の辺のイベント。 *)
definition local_events :: "local_model \<Rightarrow> event list" where
  "local_events L = map ls_event (l_starts L) @ map e_event (l_edges L) @ map le_event (l_ends L)"

(* sync：局所の図のイベントを右から順に単一化する。結果は、イベント、加えるガード、イベントごとのチャネルパラメータの置き換えである。 *)
fun unify_all :: "event list \<Rightarrow> (event \<times> ist list \<times> (string \<times> ist) list list) option" where
  "unify_all [] = None"
| "unify_all [e] = Some (e, [], [[]])"
| "unify_all (e # es) = (case unify_all es of
     None \<Rightarrow> None
   | Some (u, gs, \<sigma>s) \<Rightarrow> (case unify e u of
       None \<Rightarrow> None
     | Some (u', gs', \<sigma>a, \<sigma>b) \<Rightarrow> Some (u', gs' @ map (substs \<sigma>b) gs, \<sigma>a # map (\<lambda>\<sigma>. then_substs \<sigma> \<sigma>b) \<sigma>s)))"

(* sync (c, args) に書いた順に辞書ごとに1本ずつ選んだ辺を、1本の辺にする。キーの識別子は sync に書いた識別子にする。
   イベントは、局所の図のイベントを単一化したものを、sync に書いた順に外側からインスタンスのイベントで包んだものである。
   結果は、書き換える辞書と辺である。 *)
definition combine :: "sync \<Rightarrow> gen_edge list \<Rightarrow> (var_name list \<times> edge) option" where
  "combine s gs = (case s of (c, args) \<Rightarrow>
     let keys = [(g_key g, ChanParam q q). (g, (d, q)) \<leftarrow> zip gs args]; es = map g_edge gs in
     (case unify_all [substs_event [\<kappa>] (g_local g). (g, \<kappa>) \<leftarrow> zip gs keys] of
       None \<Rightarrow> None
     | Some (u, extra, \<sigma>s) \<Rightarrow> let \<sigma>s' = [\<kappa> # \<sigma>. (\<kappa>, \<sigma>) \<leftarrow> zip keys \<sigma>s] in
       Some (map g_dict gs, \<lparr>e_name = Combined (map e_name es), e_src = e_src (hd es), e_dst = e_dst (hd es),
         e_event = foldr (\<lambda>(d, q) e. Inst d q e) args u,
         e_guard = conj ([substs \<sigma> (e_guard e). (\<sigma>, e) \<leftarrow> zip \<sigma>s' es] @ extra),
         e_post = conj [substs \<sigma> (e_post e). (\<sigma>, e) \<leftarrow> zip \<sigma>s' es],
         e_reads = foldr hints_join (map e_reads es) (Some []),
         e_writes = foldr hints_join (map e_writes es) (Some [])\<rparr>)))"

fun choices :: "'a list list \<Rightarrow> 'a list list" where
  "choices [] = [[]]"
| "choices (xs # xss) = [x # ys. x \<leftarrow> xs, ys \<leftarrow> choices xss]"

(* 組み合わせるのは、同じ親の状態の辺どうしである。 *)
definition apply_sync :: "(var_name \<times> gen_edge list) list \<Rightarrow> sync \<Rightarrow> (var_name list \<times> edge) list" where
  "apply_sync gens s = (case s of (c, args) \<Rightarrow>
     let per = [filter (\<lambda>g. ev_name (g_local g) = Some c) (case map_of gens d of Some gs \<Rightarrow> gs | None \<Rightarrow> []). (d, q) \<leftarrow> args] in
     concat [(case combine s gs of Some r \<Rightarrow> [r] | None \<Rightarrow> []).
               gs \<leftarrow> choices per, list_all (\<lambda>g. e_src (g_edge g) = e_src (g_edge (hd gs))) gs])"

(* 親の状態の状態変数のうち、書き換える辞書でないものは変えない。 *)
definition finish :: "(state_id \<times> state) list \<Rightarrow> var_name list \<times> edge \<Rightarrow> edge" where
  "finish sts r = (case r of (ds, e) \<Rightarrow>
     let vs = (case map_of sts (e_src e) of Some st \<Rightarrow> map fst (st_vars st) | None \<Rightarrow> []) in
     e\<lparr>e_post := conj [e_post e, conj (map unchanged (filter (\<lambda>v. v \<notin> set ds) vs))]\<rparr>)"

(* 辞書の局所の図：その辞書の promote の状態のうち、局所の図をもつただ1つのもののモデル。 *)
definition dict_model :: "(state_id \<times> promote) list \<Rightarrow> var_name \<Rightarrow> local_model option" where
  "dict_model ps d = (case concat [(case p_model p of Some L \<Rightarrow> [L] | None \<Rightarrow> []). (i, p) \<leftarrow> ps, p_dict p = d] of
     [L] \<Rightarrow> Some L | ls \<Rightarrow> None)"

(* 辞書のキーの型：その辞書の promote の状態の ID の型。 *)
definition dict_key_ty :: "(state_id \<times> promote) list \<Rightarrow> var_name \<Rightarrow> ty" where
  "dict_key_ty ps d = (case [p_id_type p. (i, p) \<leftarrow> ps, p_dict p = d] of t # ts \<Rightarrow> t | [] \<Rightarrow> TyName [])"

(* 生成する辺のチャネル：インスタンスのイベントの値の型である。局所のチャネルパラメータの型が V なら tuple K V、
   もたなければ K である。局所の図のイベントがインスタンスのイベント（入れ子の Promotion）なら、V はその値の型である。 *)
definition dict_channels :: "(state_id \<times> promote) list \<Rightarrow> var_name \<Rightarrow> (chan_name \<times> ty) list" where
  "dict_channels ps d = (case dict_model ps d of None \<Rightarrow> [] | Some L \<Rightarrow>
     [(n, case map_of (l_channels L) n of Some v \<Rightarrow> TyTuple (dict_key_ty ps d) v | None \<Rightarrow> dict_key_ty ps d).
        n \<leftarrow> remdups (concat (map (\<lambda>ev. case ev_name ev of Some n \<Rightarrow> [n] | None \<Rightarrow> []) (local_events L)))])"

(* sync したイベントのチャネル：sync に書いた順に、外側からキーの型と組にする。 *)
definition sync_channel :: "(state_id \<times> promote) list \<Rightarrow> sync \<Rightarrow> chan_name \<times> ty" where
  "sync_channel ps s = (case s of (c, args) \<Rightarrow>
     let ks = map (\<lambda>(d, q). dict_key_ty ps d) args;
         v = (case args of (d, q) # _ \<Rightarrow> (case dict_model ps d of Some L \<Rightarrow> map_of (l_channels L) c | None \<Rightarrow> None) | [] \<Rightarrow> None) in
     (c, case v of Some t \<Rightarrow> foldr TyTuple ks t | None \<Rightarrow> foldr TyTuple (butlast ks) (last ks)))"

(* sync の誤り：sync が組み合わせる辺がないか、組み合わせた辺が意味をもたない。 *)
definition sync_error :: "(state_id \<times> promote) list \<Rightarrow> sync list \<Rightarrow> string option" where
  "sync_error ps syncs = (
     let dicts = remdups (map (p_dict \<circ> snd) ps);
         has = (\<lambda>d c. case dict_model ps d of Some L \<Rightarrow> c \<in> set (concat (map (\<lambda>ev. case ev_name ev of Some n \<Rightarrow> [n] | None \<Rightarrow> []) (local_events L))) | None \<Rightarrow> False);
         local_ty = (\<lambda>d c. case dict_model ps d of Some L \<Rightarrow> map_of (l_channels L) c | None \<Rightarrow> None);
         parents = (\<lambda>d. [p_parent p. (i, p) \<leftarrow> ps, p_dict p = d]) in
     if list_ex (\<lambda>(c, args). c = ''tau'') syncs then Some ''tau cannot be synced''
     else if list_ex (\<lambda>(c, args). args = []) syncs then Some ''a sync needs a dictionary''
     else if \<not> distinct (map fst syncs) then Some ''two syncs of one event''
     else if list_ex (\<lambda>(c, args). \<not> distinct (map fst args)) syncs then Some ''a sync names one dictionary twice''
     else if list_ex (\<lambda>(c, args). list_ex (\<lambda>(d, q). d \<notin> set dicts) args) syncs then Some ''a sync names an unknown dictionary''
     else if list_ex (\<lambda>(c, args). list_ex (\<lambda>(d, q). \<not> has d c) args) syncs then Some ''a sync names an event a local diagram lacks''
     else if list_ex (\<lambda>(c, args). \<not> (\<forall>(d, q) \<in> set args. \<forall>(d', q') \<in> set args. local_ty d c = local_ty d' c)) syncs
       then Some ''channel type clash in a sync''
     else if list_ex (\<lambda>(c, args). \<not> list_ex (\<lambda>j. \<forall>(d, q) \<in> set args. j \<in> set (parents d)) (parents (fst (hd args)))) syncs
       then Some ''the dictionaries of a sync never move in one state''
     else None)"

(* Promotion の本体：状態、チャネル、promote、sync を受けて、promote の状態を除いた状態、チャネル、生成した辺を返す。 *)
definition promote_core :: "(state_id \<times> state) list \<Rightarrow> (chan_name \<times> ty) list \<Rightarrow> (state_id \<times> promote) list \<Rightarrow> sync list
    \<Rightarrow> ((state_id \<times> state) list \<times> (chan_name \<times> ty) list \<times> edge list) result" where
  "promote_core sts chs ps syncs = (
     let dicts = remdups (map (p_dict \<circ> snd) ps);
         synced_by = (\<lambda>d c. \<exists>(c', args) \<in> set syncs. c' = c \<and> d \<in> fst ` set args) in
     if list_ex (\<lambda>d. dict_model ps d = None) dicts then Err ''a dictionary needs exactly one local diagram''
     else if list_ex (\<lambda>(i, p). p_id_type p \<noteq> dict_key_ty ps (p_dict p)) ps then Err ''the blocks of a dictionary disagree on the key type''
     else if list_ex (\<lambda>d. case dict_model ps d of Some L \<Rightarrow> Tick \<in> set (local_events L) | None \<Rightarrow> False) dicts
       then Err ''a local diagram has no tick''
     else (case sync_error ps syncs of Some e \<Rightarrow> Err e | None \<Rightarrow>
     let chans = concat [filter (\<lambda>(c, t). \<not> synced_by d c) (dict_channels ps d). d \<leftarrow> dicts] @ map (sync_channel ps) syncs in
     if list_ex (\<lambda>(i, p). list_ex (\<lambda>(f, g). \<not> list_ex (\<lambda>ev. constrain_guard id f g ev \<noteq> None)
                    (case dict_model ps (p_dict p) of Some L \<Rightarrow> local_events L | None \<Rightarrow> [])) (p_constrains p)) ps
       then Err ''a constrain matches no edge''
     else if \<not> (\<forall>(c, t) \<in> set chans. \<forall>(c', t') \<in> set chans. c = c' \<longrightarrow> t = t')
       then Err ''channel type clash between promotions''
     else if \<not> channels_agree chs chans then Err ''channel type clash with the enclosing diagram''
     else let
         gens = map (\<lambda>d. (d, concat [lift_local i p L. (i, p) \<leftarrow> ps, p_dict p = d, L \<leftarrow> (case dict_model ps d of Some L \<Rightarrow> [L] | None \<Rightarrow> [])])) dicts;
         plain = [([g_dict g], g_edge g). (d, gs) \<leftarrow> gens, g \<leftarrow> gs,
                    case ev_name (g_local g) of Some c \<Rightarrow> \<not> synced_by d c | None \<Rightarrow> True];
         combined = concat (map (apply_sync gens) syncs) in
       Ok (filter (\<lambda>(i, s). i \<notin> fst ` set ps) sts, merge_channels chs (remdups chans),
           map (finish sts) (plain @ combined))))"

definition with_model :: "promote \<Rightarrow> local_model option \<Rightarrow> promote" where
  "with_model p L = Promote (p_parent p) (p_dict p) (p_id_param p) (p_id_type p) L (p_constrains p)"

lemma inner_smaller:
  "(i, p) \<in> set ps \<Longrightarrow> p_model p = Some L \<Longrightarrow> size L < Suc (size_list (size_prod (\<lambda>x. 0) size) ps)"
proof -
  assume m: "(i, p) \<in> set ps" and l: "p_model p = Some L"
  from l have "size L < size p" by (cases p) auto
  also have "size p \<le> size_prod (\<lambda>x. 0) size (i, p)" by simp
  also from m have "\<dots> \<le> size_list (size_prod (\<lambda>x. 0) size) ps" by (rule size_list_estimation') simp
  finally show ?thesis by simp
qed

(* 入れ子の Promotion：内側の局所の図から順に持ち上げ、promote と sync をもたない局所の図にする。
   内側の Promotion の誤りは、最初のものを返す。 *)
function (sequential) flatten :: "local_model \<Rightarrow> local_model result" where
  "flatten (Local sts chs ss es ts ps sy) = (
     let inner = map (\<lambda>(i, p). (i, p, map_option flatten (p_model p))) ps in
     (case [e. (i, p, Some (Err e)) \<leftarrow> inner] of e # _ \<Rightarrow> Err e | [] \<Rightarrow>
     let ps' = map (\<lambda>(i, p, r). (i, with_model p (case r of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None))) inner in
     (case promote_core sts chs ps' sy of
       Err e \<Rightarrow> Err e
     | Ok (sts', chs', es') \<Rightarrow> Ok (Local sts' chs' ss (es @ es') ts [] []))))"
  by pat_completeness auto
termination
  by (relation "measure size") (auto intro: inner_smaller)

(* 図ごとの辞書の名前：局所の図の辞書の名前と、その入れ子の局所の図の図ごとの辞書の名前。 *)
function (sequential) dict_scopes :: "local_model \<Rightarrow> var_name list list" where
  "dict_scopes (Local sts chs ss es ts ps sy) =
     remdups (map (p_dict \<circ> snd) ps) # concat (map (\<lambda>(i, p). case map_option dict_scopes (p_model p) of Some s \<Rightarrow> s | None \<Rightarrow> []) ps)"
  by pat_completeness auto
termination
  by (relation "measure size") (auto intro: inner_smaller)

(* キー列挙子は辞書の名前で決まるので、異なる図の辞書の名前は異なる。1つの図の中で同じ名前の辞書は、複数の状態で動かす1つの辞書である。 *)
definition promote :: "model \<Rightarrow> model result" where
  "promote m = (
     let ps = m_promotes m;
         scopes = remdups (map (p_dict \<circ> snd) ps) # concat (map (\<lambda>(i, p). case map_option dict_scopes (p_model p) of Some s \<Rightarrow> s | None \<Rightarrow> []) ps);
         inner = map (\<lambda>(i, p). (i, p, map_option flatten (p_model p))) ps in
     if \<not> distinct (concat scopes) then Err ''two diagrams have dictionaries with the same name''
     else (case [e. (i, p, Some (Err e)) \<leftarrow> inner] of e # _ \<Rightarrow> Err e | [] \<Rightarrow>
     let ps' = map (\<lambda>(i, p, r). (i, with_model p (case r of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None))) inner in
     (case promote_core (m_states m) (m_channels m) ps' (m_syncs m) of
       Err e \<Rightarrow> Err e
     | Ok (sts, chs, es) \<Rightarrow> Ok (m\<lparr>m_states := sts, m_channels := chs, m_edges := m_edges m @ es,
                                   m_promotes := [], m_syncs := []\<rparr>))))"

end
