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
| "substs \<sigma> (Absent d k) = Absent (substs \<sigma> d) (substs \<sigma> k)"
| "substs \<sigma> (Others d d0 k) = Others (substs \<sigma> d) (substs \<sigma> d0) (substs \<sigma> k)"
| "substs_part \<sigma> (Text s) = Text s"
| "substs_part \<sigma> (Sub e) = Sub (substs \<sigma> e)"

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

(* 同期する2つのイベントの単一化。結果は、イベント、加えるガード、左右のチャネルパラメータの置き換えである。 *)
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
     Some (u, gs, \<sigma>a, \<sigma>b) \<Rightarrow> Some (Inst d k u, gs, \<sigma>a, (k', ChanParam k k) # \<sigma>b) | None \<Rightarrow> None)"
| "unify (Inst d k e) (Recv c y) = (case (ev_name e, ev_value (Inst d k e)) of
     (Some c', Some w) \<Rightarrow> if c = c' then Some (Inst d k e, [], [], [(y, w)]) else None | _ \<Rightarrow> None)"
| "unify (Recv c x) (Inst d k e) = (case (ev_name e, ev_value (Inst d k e)) of
     (Some c', Some w) \<Rightarrow> if c = c' then Some (Inst d k e, [], [(x, w)], []) else None | _ \<Rightarrow> None)"
| "unify (Inst d k e) (Send c v) = (if ev_name e = Some c then
     (case match_value (Inst d k e) v of (gs, \<sigma>) \<Rightarrow> Some (Send c v, gs, \<sigma>, [])) else None)"
| "unify (Send c v) (Inst d k e) = (if ev_name e = Some c then
     (case match_value (Inst d k e) v of (gs, \<sigma>) \<Rightarrow> Some (Send c v, gs, [], \<sigma>)) else None)"
| "unify (Inst d k e) (Chan c l) = (if ev_name e = Some c then
     (case match_value (Inst d k e) l of (gs, \<sigma>) \<Rightarrow> Some (Chan c l, gs, \<sigma>, [])) else None)"
| "unify (Chan c l) (Inst d k e) = (if ev_name e = Some c then
     (case match_value (Inst d k e) l of (gs, \<sigma>) \<Rightarrow> Some (Chan c l, gs, [], \<sigma>)) else None)"
| "unify _ _ = None"

(* 2つの状態 ID から、積の状態の状態 ID を作る。 *)
definition pair_id :: "string \<Rightarrow> string \<Rightarrow> string" where
  "pair_id a b = a @ ''__'' @ b"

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
     else if \<not> distinct (map fst sts) then Err ''state ID collision''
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
| "localize d k (Absent e i) = Absent (localize d k e) (localize d k i)"
| "localize d k (Others e e0 i) = Others (localize d k e) (localize d k e0) (localize d k i)"
| "localize_part d k (Text s) = Text s"
| "localize_part d k (Sub e) = Sub (localize d k e)"

(* 局所の図のイベントを大局の図のイベントにする。k は ID の引数名である。
   結果は、イベント、チャネルパラメータを束縛する識別子、キーの IST、加えるガード、局所のチャネルパラメータの置き換えである。 *)
fun lift_event :: "string \<Rightarrow> event \<Rightarrow> event \<times> string \<times> ist \<times> ist list \<times> (string \<times> ist) list" where
  "lift_event k (EvName n) = (Recv n k, k, ChanParam k k, [], [])"
| "lift_event k (Recv c x) = (Recv c x, x, Fst (ChanParam x x), [], [(x, Snd (ChanParam x x))])"
| "lift_event k (Chan c l) = (Recv c k, k, Fst (ChanParam k k), [Equal (Snd (ChanParam k k)) l], [])"
| "lift_event k (Send c v) = (Recv c k, k, Fst (ChanParam k k), [Equal (Snd (ChanParam k k)) v], [])"
| "lift_event k (Tau None) = (Tau (Some (Recv ''tau'' k)), k, ChanParam k k, [], [])"
| "lift_event k (Tau (Some e)) = (case lift_event k e of (e', r) \<Rightarrow> (Tau (Some e'), r))"
| "lift_event k Tick = (Tick, k, ChanParam k k, [], [])"

(* constrain の書かれた形と局所の図のイベントの照合。一致すれば constrain の識別子を返す。 *)
fun constrain_matches :: "constrain_form \<Rightarrow> event \<Rightarrow> string option" where
  "constrain_matches (CRecv c q) (Recv d x) = (if c = d then Some q else None)"
| "constrain_matches (CSend c q) (Send d v) = (if c = d then Some q else None)"
| "constrain_matches (CLit c l) (Chan d m) = (if c = d \<and> l = m then Some [] else None)"
| "constrain_matches f e = None"

(* Promotion で生成した辺。フレーム（変えない状態変数）を加える前の形である。 *)
record gen_edge =
  g_chan :: "chan_name option"   (* 局所の図のイベントの名前。tau では None *)
  g_param :: string              (* チャネルパラメータを束縛する識別子 *)
  g_dicts :: "var_name list"     (* 書き換える辞書 *)
  g_edge :: edge

(* 局所の図の辺の1本を、辞書の辺に持ち上げる。pre と post は、キーを受けて局所の状態についての条件を返す。
   keeps は、局所の辺がインスタンスの局所の状態も局所の状態変数も変えないとき真である。
   ヒント：持ち上げた辺のガードと事後条件は辞書 d だけを読み、辞書 d は keeps のときに限り変わらない。
   constrain のガードはほかの状態変数も読みうるので、constrain が掛かる辺の reads は宣言をもたない。 *)
definition lift_one :: "state_id \<Rightarrow> promote \<Rightarrow> edge_name \<Rightarrow> event \<Rightarrow> ist \<Rightarrow> ist \<Rightarrow> (ist \<Rightarrow> ist) \<Rightarrow> (ist \<Rightarrow> ist) \<Rightarrow> bool \<Rightarrow> gen_edge" where
  "lift_one j p n ev g pst pre post keeps = (case lift_event (p_id_param p) ev of (ev', q, key, extra, \<sigma>) \<Rightarrow>
     let d = p_dict p; loc = (\<lambda>x. localize d key (substs \<sigma> x));
         cs = [substs [(q', ChanParam q q)] c. (form, c) \<leftarrow> p_constrains p,
                 q' \<leftarrow> (case constrain_matches form ev of Some q' \<Rightarrow> [q'] | None \<Rightarrow> [])] in
     \<lparr>g_chan = ev_name ev, g_param = q, g_dicts = [d],
      g_edge = \<lparr>e_name = Lifted j n, e_src = p_parent p, e_dst = p_parent p, e_event = ev',
        e_guard = conj ([pre key, loc g] @ map loc extra @ cs),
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

(* sync：右に入れ子にした n 個の組の i 番目の射影。 *)
fun proj :: "nat \<Rightarrow> nat \<Rightarrow> ist \<Rightarrow> ist" where
  "proj 0 n p = (if n \<le> 1 then p else Fst p)"
| "proj (Suc i) n p = proj i (n - 1) (Snd p)"

(* sync：右に入れ子にした組の型。sync は辞書を1つ以上もつ。 *)
fun nest_ty :: "ty list \<Rightarrow> ty" where
  "nest_ty [t] = t"
| "nest_ty (t # ts) = TyTuple t (nest_ty ts)"

(* sync に書いた順に辞書ごとに1本ずつ選んだ辺を、1本の辺にする。 *)
definition combine :: "chan_name \<Rightarrow> gen_edge list \<Rightarrow> gen_edge" where
  "combine c gs = (let n = length gs; p = ChanParam c c;
     sub = (\<lambda>i g x. substs [(g_param g, proj i n p)] x); es = map g_edge gs in
     \<lparr>g_chan = Some c, g_param = c, g_dicts = concat (map g_dicts gs),
      g_edge = \<lparr>e_name = Combined (map e_name es), e_src = e_src (hd es), e_dst = e_dst (hd es),
        e_event = Recv c c,
        e_guard = conj [sub i g (e_guard (g_edge g)). (i, g) \<leftarrow> zip [0..<n] gs],
        e_post = conj [sub i g (e_post (g_edge g)). (i, g) \<leftarrow> zip [0..<n] gs],
        e_reads = foldr hints_join (map e_reads es) (Some []),
        e_writes = foldr hints_join (map e_writes es) (Some [])\<rparr>\<rparr>)"

fun choices :: "'a list list \<Rightarrow> 'a list list" where
  "choices [] = [[]]"
| "choices (xs # xss) = [x # ys. x \<leftarrow> xs, ys \<leftarrow> choices xss]"

(* 組み合わせるのは、同じ親の状態の辺どうしである。 *)
definition apply_sync :: "(var_name \<times> gen_edge list) list \<Rightarrow> sync \<Rightarrow> gen_edge list" where
  "apply_sync gens s = (case s of (c, args) \<Rightarrow>
     let per = [filter (\<lambda>g. g_chan g = Some c) (case map_of gens d of Some gs \<Rightarrow> gs | None \<Rightarrow> []). (d, q) \<leftarrow> args] in
     [combine c gs. gs \<leftarrow> choices per, list_all (\<lambda>g. e_src (g_edge g) = e_src (g_edge (hd gs))) gs])"

(* 親の状態の状態変数のうち、書き換える辞書でないものは変えない。 *)
definition finish :: "(state_id \<times> state) list \<Rightarrow> gen_edge \<Rightarrow> edge" where
  "finish sts g = (let e = g_edge g;
     vs = (case map_of sts (e_src e) of Some st \<Rightarrow> map fst (st_vars st) | None \<Rightarrow> []) in
     e\<lparr>e_post := conj [e_post e, conj (map unchanged (filter (\<lambda>v. v \<notin> set (g_dicts g)) vs))]\<rparr>)"

(* 辞書の局所の図：その辞書の promote の状態のうち、局所の図をもつただ1つのもののモデル。 *)
definition dict_model :: "(state_id \<times> promote) list \<Rightarrow> var_name \<Rightarrow> local_model option" where
  "dict_model ps d = (case concat [(case p_model p of Some L \<Rightarrow> [L] | None \<Rightarrow> []). (i, p) \<leftarrow> ps, p_dict p = d] of
     [L] \<Rightarrow> Some L | ls \<Rightarrow> None)"

(* 生成する辺のチャネル：局所のチャネルパラメータの型が V なら tuple K V、もたなければ K である。 *)
definition gen_channels :: "promote \<Rightarrow> local_model \<Rightarrow> (chan_name \<times> ty) list" where
  "gen_channels p L = (let k = p_id_type p;
     evs = map ls_event (l_starts L) @ map e_event (l_edges L) @ map le_event (l_ends L);
     names = remdups (concat (map (\<lambda>ev. case ev of Tau x \<Rightarrow> [''tau''] | _ \<Rightarrow> (case ev_name ev of Some n \<Rightarrow> [n] | None \<Rightarrow> [])) evs)) in
     [(n, case map_of (l_channels L) n of Some v \<Rightarrow> TyTuple k v | None \<Rightarrow> k). n \<leftarrow> names])"

definition dict_channels :: "(state_id \<times> promote) list \<Rightarrow> var_name \<Rightarrow> (chan_name \<times> ty) list" where
  "dict_channels ps d = (case [p. (i, p) \<leftarrow> ps, p_dict p = d] of [] \<Rightarrow> [] | p # rest \<Rightarrow>
     (case dict_model ps d of Some L \<Rightarrow> gen_channels p L | None \<Rightarrow> []))"

(* Promotion の本体：状態、チャネル、promote、sync を受けて、promote の状態を除いた状態、チャネル、生成した辺を返す。 *)
definition promote_core :: "(state_id \<times> state) list \<Rightarrow> (chan_name \<times> ty) list \<Rightarrow> (state_id \<times> promote) list \<Rightarrow> sync list
    \<Rightarrow> ((state_id \<times> state) list \<times> (chan_name \<times> ty) list \<times> edge list) result" where
  "promote_core sts chs ps syncs = (
     let synced_c = map fst syncs;
         dicts = remdups (map (p_dict \<circ> snd) ps);
         chans = concat (map (dict_channels ps) dicts) in
     if list_ex (\<lambda>d. dict_model ps d = None) dicts then Err ''a dictionary needs exactly one local diagram''
     else if list_ex (\<lambda>(c, args). c = ''tau'') syncs then Err ''tau cannot be synced''
     else if list_ex (\<lambda>(c, args). args = []) syncs then Err ''a sync needs a dictionary''
     else if \<not> (\<forall>(c, t) \<in> set chans. \<forall>(c', t') \<in> set chans. c = c' \<and> c \<notin> set synced_c \<and> c \<noteq> ''tau'' \<longrightarrow> t = t')
       then Err ''channel type clash between promotions''
     else let
         gens = map (\<lambda>d. (d, concat [lift_local i p (the (dict_model ps d)). (i, p) \<leftarrow> ps, p_dict p = d])) dicts;
         plain = [g. (d, gs) \<leftarrow> gens, g \<leftarrow> gs, case g_chan g of Some c \<Rightarrow> c \<notin> set synced_c | None \<Rightarrow> True];
         combined = concat (map (apply_sync gens) syncs);
         sync_ch = [(c, nest_ty [the (map_of (dict_channels ps d) c). (d, q) \<leftarrow> args]). (c, args) \<leftarrow> syncs];
         new_ch = remdups (filter (\<lambda>(c, t). c \<notin> set synced_c) chans) @ sync_ch in
       if \<not> channels_agree chs (filter (\<lambda>(c, t). c \<noteq> ''tau'') new_ch) then Err ''channel type clash with the enclosing diagram''
       else Ok (filter (\<lambda>(i, s). i \<notin> fst ` set ps) sts, merge_channels chs new_ch,
                map (finish sts) (plain @ combined)))"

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

(* 入れ子の Promotion：内側の局所の図から順に持ち上げ、promote と sync をもたない局所の図にする。 *)
function (sequential) flatten :: "local_model \<Rightarrow> local_model result" where
  "flatten (Local sts chs ss es ts ps sy) = (
     let inner = map (\<lambda>(i, p). (i, p, map_option flatten (p_model p))) ps in
     if list_ex (\<lambda>(i, p, r). case r of Some (Err e) \<Rightarrow> True | _ \<Rightarrow> False) inner then Err ''error in an inner Promotion''
     else let ps' = map (\<lambda>(i, p, r). (i, with_model p (case r of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None))) inner in
     (case promote_core sts chs ps' sy of
       Err e \<Rightarrow> Err e
     | Ok (sts', chs', es') \<Rightarrow> Ok (Local sts' chs' ss (es @ es') ts [] [])))"
  by pat_completeness auto
termination
  by (relation "measure size") (auto intro: inner_smaller)

definition promote :: "model \<Rightarrow> model result" where
  "promote m = (
     let ps = m_promotes m;
         inner = map (\<lambda>(i, p). (i, p, map_option flatten (p_model p))) ps in
     if list_ex (\<lambda>(i, p, r). case r of Some (Err e) \<Rightarrow> True | _ \<Rightarrow> False) inner then Err ''error in an inner Promotion''
     else let ps' = map (\<lambda>(i, p, r). (i, with_model p (case r of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None))) inner in
     (case promote_core (m_states m) (m_channels m) ps' (m_syncs m) of
       Err e \<Rightarrow> Err e
     | Ok (sts, chs, es) \<Rightarrow> Ok (m\<lparr>m_states := sts, m_channels := chs, m_edges := m_edges m @ es,
                                   m_promotes := [], m_syncs := []\<rparr>)))"

end
