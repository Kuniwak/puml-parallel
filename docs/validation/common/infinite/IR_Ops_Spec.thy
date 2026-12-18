theory IR_Ops_Spec imports IR_Spec begin

(* 演算の仕様は関数そのものである。
   事前条件は真であり、事後条件は「出力はこの関数の値に等しい」である。
   関数の値の辺は、辺の一時的な ID の代わりに辺の名前をもつ。 *)

section \<open>IST の書き換え\<close>

(* IST の識別子（チャネルパラメータと事前・事後の状態変数）のそれぞれを、f が返す IST に置き換える。
   事後条件の組み込み関数がもつ状態変数の名前は識別子でないので変えない。 *)
fun map_ident :: "(ist \<Rightarrow> ist) \<Rightarrow> ist \<Rightarrow> ist" and map_ident_part :: "(ist \<Rightarrow> ist) \<Rightarrow> part \<Rightarrow> part" where
  "map_ident f (Opaque ps) = Opaque (map (map_ident_part f) ps)"
| "map_ident f (Conj gs) = Conj (map (map_ident f) gs)"
| "map_ident f (ChanParam n t) = f (ChanParam n t)"
| "map_ident f (PreVar n t) = f (PreVar n t)"
| "map_ident f (PostVar n t) = f (PostVar n t)"
| "map_ident f (Member e m) = Member (map_ident f e) m"
| "map_ident f (Subscript e i) = Subscript (map_ident f e) (map_ident f i)"
| "map_ident f (Fst e) = Fst (map_ident f e)"
| "map_ident f (Snd e) = Snd (map_ident f e)"
| "map_ident f (Tuple a b) = Tuple (map_ident f a) (map_ident f b)"
| "map_ident f (AtLocal d k s) = AtLocal (map_ident f d) (map_ident f k) s"
| "map_ident f (Equal a b) = Equal (map_ident f a) (map_ident f b)"
| "map_ident f (Implies a b) = Implies (map_ident f a) (map_ident f b)"
| "map_ident f (Absent d k) = Absent (map_ident f d) (map_ident f k)"
| "map_ident f (Conjoin ps) = Conjoin (map (map_ident f) ps)"
| "map_ident f (RenameVars p m) = RenameVars (map_ident f p) m"
| "map_ident f (Keep v a b) = Keep v (map_ident f a) (map_ident f b)"
| "map_ident f (Put d a b k s p) = Put d (map_ident f a) (map_ident f b) (map_ident f k) s (map_ident f p)"
| "map_ident f (Remove d a b k) = Remove d (map_ident f a) (map_ident f b) (map_ident f k)"
| "map_ident_part f (Text s) = Text s"
| "map_ident_part f (Sub e) = Sub (map_ident f e)"

(* イベントの中の式を ex で、受信する識別子とキーの識別子を bd で置き換える。辞書の名前は変えない。 *)
fun map_event :: "(ist \<Rightarrow> ist) \<Rightarrow> (string \<Rightarrow> string) \<Rightarrow> event \<Rightarrow> event" where
  "map_event ex bd (Tau (Some e)) = Tau (Some (map_event ex bd e))"
| "map_event ex bd (Chan c l) = Chan c (ex l)"
| "map_event ex bd (Recv c x) = Recv c (bd x)"
| "map_event ex bd (Send c v) = Send c (ex v)"
| "map_event ex bd (Inst d k e) = Inst d (bd k) (map_event ex bd e)"
| "map_event ex bd e = e"

(* 状態変数とチャネルパラメータの名前に接尾辞を付け、表記を除く。並行合成は2つの図の識別子をこれで分ける。
   表記は parse が元の名前について読んだ綴りであり、付けた名前の綴りでないからである
   （例：事後の状態変数 n の表記 n' に接尾辞 _1 を付けた n'_1 は、事後の状態変数 n_1 の綴りでない）。 *)
definition rename :: "string \<Rightarrow> ist \<Rightarrow> ist" where
  "rename x = map_ident (\<lambda>i. case i of ChanParam n t \<Rightarrow> ChanParam (n @ x) None
                                      | PreVar n t \<Rightarrow> PreVar (n @ x) None | PostVar n t \<Rightarrow> PostVar (n @ x) None)"

(* チャネルパラメータの名前に接尾辞を付け、表記を除く。状態変数は変えない。sync は組み合わせる辺の識別子をこれで分ける。 *)
definition rename_params :: "string \<Rightarrow> ist \<Rightarrow> ist" where
  "rename_params x = map_ident (\<lambda>i. case i of ChanParam n t \<Rightarrow> ChanParam (n @ x) None | _ \<Rightarrow> i)"

(* チャネルパラメータを、σ がその名前に与える IST に同時に置き換える。 *)
definition substs :: "(string \<times> ist) list \<Rightarrow> ist \<Rightarrow> ist" where
  "substs \<sigma> = map_ident (\<lambda>i. case i of ChanParam m u \<Rightarrow> (case map_of \<sigma> m of Some t \<Rightarrow> t | None \<Rightarrow> i) | _ \<Rightarrow> i)"

(* 置き換え σ の後に置き換え τ を施す置き換え。 *)
definition then_substs :: "(string \<times> ist) list \<Rightarrow> (string \<times> ist) list \<Rightarrow> (string \<times> ist) list" where
  "then_substs \<sigma> \<tau> = map (\<lambda>(n, t). (n, substs \<tau> t)) \<sigma> @ \<tau>"

(* イベントの中の式のチャネルパラメータを置き換える。受信する識別子は変えない。 *)
definition substs_event :: "(string \<times> ist) list \<Rightarrow> event \<Rightarrow> event" where
  "substs_event \<sigma> = map_event (substs \<sigma>) id"

definition rename_event :: "string \<Rightarrow> event \<Rightarrow> event" where
  "rename_event x = map_event (rename x) (\<lambda>n. n @ x)"

definition rename_params_event :: "string \<Rightarrow> event \<Rightarrow> event" where
  "rename_params_event x = map_event (rename_params x) (\<lambda>n. n @ x)"

(* イベントが束縛する識別子：受信する識別子とキーの識別子。 *)
fun binders :: "event \<Rightarrow> string list" where
  "binders (Tau (Some e)) = binders e"
| "binders (Recv c x) = [x]"
| "binders (Inst d k e) = k # binders e"
| "binders e = []"

(* 自然数の10進の表記。 *)
fun digits :: "nat \<Rightarrow> string" where
  "digits n = (if n < 10 then [char_of (48 + n)] else digits (n div 10) @ [char_of (48 + n mod 10)])"

(* 状態変数 v が事前の値を保つ事後条件。演算が生成する識別子は表記をもたない。 *)
definition keep :: "var_name \<Rightarrow> ist" where
  "keep v = Keep v (PostVar v None) (PreVar v None)"

(* 状態 ID の状態の状態変数の名前。 *)
definition state_vars :: "(state_id \<times> state) list \<Rightarrow> state_id \<Rightarrow> var_name list" where
  "state_vars sts i = (case map_of sts i of Some st \<Rightarrow> map fst (st_vars st) | None \<Rightarrow> [])"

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
| "ev_value (Recv c x) = Some (ChanParam x None)"
| "ev_value (Inst d k e) = Some (case ev_value e of Some v \<Rightarrow> Tuple (ChanParam k None) v | None \<Rightarrow> ChanParam k None)"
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
   2つのイベントが束縛する識別子は互いに異なるとする（呼び出す側が接尾辞で分ける）。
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
| "unify (Recv c x) (Recv d y) = (if c = d then Some (Recv c x, [], [], [(y, ChanParam x None)]) else None)"
| "unify (Inst d k e) (Inst d' k' e') = (case unify e e' of
     Some (u, gs, \<sigma>a, \<sigma>b) \<Rightarrow> let \<kappa> = [(k', ChanParam k None)]; ren = map (\<lambda>(n, t). (n, substs \<kappa> t)) in
       Some (Inst d k (substs_event \<kappa> u), map (substs \<kappa>) gs, ren \<sigma>a, \<kappa> @ ren \<sigma>b)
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

(* 辺が書く状態変数：writes の宣言、宣言がなければ遷移先の状態のすべての状態変数（MODEL_ja.md の model_hints）。
   並行合成は、生成した辺の writes をこれで導く。宣言のない writes をそのまま写すと、reads が比べる状態変数に、
   keep が事前の値に保つ他方の図の状態変数が加わり、宣言が model_hints を満たさなくなるからである。 *)
definition writes_of :: "(state_id \<times> state) list \<Rightarrow> edge \<Rightarrow> var_name list" where
  "writes_of sts e = (case e_writes e of Some ws \<Rightarrow> ws | None \<Rightarrow> state_vars sts (e_dst e))"

(* 並行合成の一方の図の事後条件：識別子に接尾辞 x を付け、事後状態の状態変数 vs を積の状態の状態変数に改名する。 *)
definition side :: "string \<Rightarrow> var_name list \<Rightarrow> ist \<Rightarrow> ist" where
  "side x vs p = RenameVars (rename x p) [(v, v @ x). v \<leftarrow> vs]"

(* 同期する2本の辺から1本の辺を作る。sl と sr は左右の図の状態である。 *)
definition sync_edge :: "(state_id \<times> state) list \<Rightarrow> (state_id \<times> state) list \<Rightarrow> edge \<Rightarrow> edge \<Rightarrow> edge option" where
  "sync_edge sl sr a b = (case unify (rename_event ''_1'' (e_event a)) (rename_event ''_2'' (e_event b)) of
     None \<Rightarrow> None
   | Some (ev, extra, \<sigma>a, \<sigma>b) \<Rightarrow> Some \<lparr>e_name = InterfaceParallelSync (e_name a) (e_name b),
       e_src = pair_id (e_src a) (e_src b), e_dst = pair_id (e_dst a) (e_dst b), e_event = ev,
       e_guard = conj ([substs \<sigma>a (rename ''_1'' (e_guard a)), substs \<sigma>b (rename ''_2'' (e_guard b))] @ extra),
       e_post = Conjoin [substs \<sigma>a (side ''_1'' (state_vars sl (e_dst a)) (e_post a)),
                         substs \<sigma>b (side ''_2'' (state_vars sr (e_dst b)) (e_post b))],
       e_reads = hints_join (rn_hint ''_1'' (e_reads a)) (rn_hint ''_2'' (e_reads b)),
       e_writes = Some (map (\<lambda>v. v @ ''_1'') (writes_of sl a) @ map (\<lambda>v. v @ ''_2'') (writes_of sr b))\<rparr>)"

(* 同期しない左の辺：右の各状態で動き、右の状態変数は変えない。 *)
definition left_edge :: "(state_id \<times> state) list \<Rightarrow> edge \<Rightarrow> state_id \<times> state \<Rightarrow> edge" where
  "left_edge sl a r = \<lparr>e_name = OnRight (e_name a) (fst r),
       e_src = pair_id (e_src a) (fst r), e_dst = pair_id (e_dst a) (fst r),
       e_event = rename_event ''_1'' (e_event a),
       e_guard = rename ''_1'' (e_guard a),
       e_post = Conjoin (side ''_1'' (state_vars sl (e_dst a)) (e_post a) # map (\<lambda>(v, _). keep (v @ ''_2'')) (st_vars (snd r))),
       e_reads = rn_hint ''_1'' (e_reads a), e_writes = Some (map (\<lambda>v. v @ ''_1'') (writes_of sl a))\<rparr>"

definition right_edge :: "(state_id \<times> state) list \<Rightarrow> state_id \<times> state \<Rightarrow> edge \<Rightarrow> edge" where
  "right_edge sr l b = \<lparr>e_name = OnLeft (fst l) (e_name b),
       e_src = pair_id (fst l) (e_src b), e_dst = pair_id (fst l) (e_dst b),
       e_event = rename_event ''_2'' (e_event b),
       e_guard = rename ''_2'' (e_guard b),
       e_post = Conjoin (map (\<lambda>(v, _). keep (v @ ''_1'')) (st_vars (snd l)) @ [side ''_2'' (state_vars sr (e_dst b)) (e_post b)]),
       e_reads = rn_hint ''_2'' (e_reads b), e_writes = Some (map (\<lambda>v. v @ ''_2'') (writes_of sr b))\<rparr>"

definition synced :: "chan_name list \<Rightarrow> edge \<Rightarrow> bool" where
  "synced S e \<longleftrightarrow> (case ev_name (e_event e) of Some n \<Rightarrow> n \<in> set S | None \<Rightarrow> False)"

(* 同じ名前のチャネルの型が等しいとき真：並行合成と Promotion は、偽のとき Err を返す。 *)
definition channels_agree :: "(chan_name \<times> ty) list \<Rightarrow> (chan_name \<times> ty) list \<Rightarrow> bool" where
  "channels_agree cs ds \<longleftrightarrow> (\<forall>(c, t) \<in> set cs. \<forall>(d, u) \<in> set ds. c = d \<longrightarrow> t = u)"

definition merge_channels :: "(chan_name \<times> ty) list \<Rightarrow> (chan_name \<times> ty) list \<Rightarrow> (chan_name \<times> ty) list" where
  "merge_channels cs ds = cs @ filter (\<lambda>(d, _). d \<notin> fst ` set cs) ds"

(* 図の辺のイベントのうち、チャネルパラメータをもたないイベントの名前。 *)
definition plain_names :: "model \<Rightarrow> chan_name list" where
  "plain_names m = concat [(case e_event e of EvName n \<Rightarrow> [n] | _ \<Rightarrow> []). e \<leftarrow> m_edges m]"

(* 同期集合と隠蔽集合の名前を照合する、図の名前：チャネルパラメータをもたないイベントの名前と、チャネルの名前。 *)
definition known_names :: "model \<Rightarrow> chan_name list" where
  "known_names m = plain_names m @ map fst (m_channels m)"

(* 一方の図のチャネルパラメータをもたないイベントと、他方の図のチャネルとが、名前を共有するとき真。
   同期するか否かによらない。合成した図で、1つの名前がイベントとチャネルの両方を指すからである。 *)
definition names_clash :: "model \<Rightarrow> model \<Rightarrow> bool" where
  "names_clash L R \<longleftrightarrow> (\<exists>n \<in> set (plain_names L). n \<in> fst ` set (m_channels R)) \<or>
                         (\<exists>n \<in> set (plain_names R). n \<in> fst ` set (m_channels L))"

(* 同じ名前の辞書のキーの型が食い違うとき真：同じ名前の辞書はキー列挙子を共有するからである。 *)
definition key_clash :: "(dict_name \<times> ty) list \<Rightarrow> bool" where
  "key_clash ks \<longleftrightarrow> (\<exists>(d, t) \<in> set ks. \<exists>(d', t') \<in> set ks. d = d' \<and> t \<noteq> t')"

(* インスタンスのイベントの辞書の名前とキーの型：t はイベントのチャネルの型（キーと局所の図のイベントの値の組の型）である。 *)
fun inst_keys :: "ty \<Rightarrow> event \<Rightarrow> (dict_name \<times> ty) list" where
  "inst_keys t (Inst d k e) = (if ev_value e = None then [(d, t)]
     else (case t of TyTuple a b \<Rightarrow> (d, a) # inst_keys b e | _ \<Rightarrow> []))"
| "inst_keys t e = []"

(* Promotion した図の辞書の名前とキーの型：インスタンスのイベントとそのチャネルの型から読む。 *)
definition model_keys :: "model \<Rightarrow> (dict_name \<times> ty) list" where
  "model_keys m = concat [(case ev_name (e_event e) of
       Some c \<Rightarrow> (case map_of (m_channels m) c of Some t \<Rightarrow> inst_keys t (e_event e) | None \<Rightarrow> []) | None \<Rightarrow> []). e \<leftarrow> m_edges m]"

definition parallel :: "chan_name list \<Rightarrow> model \<Rightarrow> model \<Rightarrow> model result" where
  "parallel S L R = (
     let sts = [(pair_id (fst a) (fst b), pair_state (snd a) (snd b)). a \<leftarrow> m_states L, b \<leftarrow> m_states R] in
     if m_promotes L \<noteq> [] \<or> m_promotes R \<noteq> [] then Err ''Promotion before parallel composition''
     else if \<not> channels_agree (m_channels L) (m_channels R) then Err ''channel type mismatch''
     else if names_clash L R then Err ''an event and a channel share a name''
     else if key_clash (model_keys L @ model_keys R) then Err ''dictionaries of the same name disagree on the key type''
     else if (\<exists>a \<in> set (m_edges L). \<exists>b \<in> set (m_edges R). synced S a \<and> synced S b \<and>
                ev_name (e_event a) = ev_name (e_event b) \<and> unify (e_event a) (e_event b) = None)
       then Err ''an event and a channel share a name''
     else Ok \<lparr>m_states = sts,
       m_channels = merge_channels (m_channels L) (m_channels R),
       m_start = \<lparr>s_name = InterfaceParallelSync (s_name (m_start L)) (s_name (m_start R)),
         s_dst = pair_id (s_dst (m_start L)) (s_dst (m_start R)),
         s_post = Conjoin [side ''_1'' (state_vars (m_states L) (s_dst (m_start L))) (s_post (m_start L)),
                           side ''_2'' (state_vars (m_states R) (s_dst (m_start R))) (s_post (m_start R))]\<rparr>,
       m_edges = [e. a \<leftarrow> m_edges L, b \<leftarrow> m_edges R, synced S a, synced S b, e \<leftarrow> (case sync_edge (m_states L) (m_states R) a b of Some e \<Rightarrow> [e] | None \<Rightarrow> [])]
         @ [left_edge (m_states L) a r. a \<leftarrow> m_edges L, \<not> synced S a, r \<leftarrow> m_states R]
         @ [right_edge (m_states R) l b. l \<leftarrow> m_states L, b \<leftarrow> m_edges R, \<not> synced S b],
       m_ends = [\<lparr>t_name = InterfaceParallelSync (t_name a) (t_name b), t_src = pair_id (t_src a) (t_src b)\<rparr>. a \<leftarrow> m_ends L, b \<leftarrow> m_ends R],
       m_promotes = [],
       m_syncs = m_syncs L @ m_syncs R\<rparr>)"

(* 1つ以上の図の並行合成：同じ同期集合で左から順に畳み込む。
   parallels は、同期集合のどれかの名前が、どの図の known_names にもないとき、Err を返す。畳み込む途中の2つの図が名前をもたなくてもよい。 *)
fun parallel_fold :: "chan_name list \<Rightarrow> model \<Rightarrow> model list \<Rightarrow> model result" where
  "parallel_fold S m [] = Ok m"
| "parallel_fold S m (r # rs) = (case parallel S m r of Ok m' \<Rightarrow> parallel_fold S m' rs | Err e \<Rightarrow> Err e)"

definition parallels :: "chan_name list \<Rightarrow> model \<Rightarrow> model list \<Rightarrow> model result" where
  "parallels S m rs = (if list_ex (\<lambda>n. \<not> list_ex (\<lambda>x. n \<in> set (known_names x)) (m # rs)) S
     then Err ''a synced name is neither an event nor a channel'' else parallel_fold S m rs)"

section \<open>隠蔽\<close>

definition hide_event :: "chan_name list \<Rightarrow> event \<Rightarrow> event" where
  "hide_event H e = (case ev_name e of Some n \<Rightarrow> if n \<in> set H then Tau (Some e) else e | None \<Rightarrow> e)"

definition hide :: "chan_name list \<Rightarrow> model \<Rightarrow> model result" where
  "hide H m = (if m_promotes m \<noteq> [] then Err ''Promotion before hiding''
     else if \<not> list_all (\<lambda>n. n \<in> set (known_names m)) H then Err ''a hidden name is neither an event nor a channel''
     else Ok (m\<lparr>m_edges := map (\<lambda>e. e\<lparr>e_event := hide_event H (e_event e)\<rparr>) (m_edges m)\<rparr>))"

section \<open>Promotion\<close>

(* 局所の状態変数を、辞書 d のキー k のインスタンスの状態変数に置き換える。 *)
definition localize :: "var_name \<Rightarrow> ist \<Rightarrow> ist \<Rightarrow> ist" where
  "localize d k = map_ident (\<lambda>i. case i of PreVar n t \<Rightarrow> Member (Snd (Subscript (PreVar d None) k)) n
                                         | PostVar n t \<Rightarrow> Member (Snd (Subscript (PostVar d None) k)) n | _ \<Rightarrow> i)"

(* 局所の図のイベントの式を、辞書 d のキー k のインスタンスの式にする。 *)
definition localize_event :: "var_name \<Rightarrow> ist \<Rightarrow> event \<Rightarrow> event" where
  "localize_event d k = map_event (localize d k) id"

(* 辞書 d のキー k のインスタンスを、局所の状態 s と、局所の事後条件 p の事後状態にする事後条件。 *)
definition put_inst :: "var_name \<Rightarrow> ist \<Rightarrow> state_id \<Rightarrow> ist \<Rightarrow> ist" where
  "put_inst d k s p = Put d (PostVar d None) (PreVar d None) k s (localize d k p)"

(* 辞書 d のキー k のインスタンスを消す事後条件。 *)
definition remove_inst :: "var_name \<Rightarrow> ist \<Rightarrow> ist" where
  "remove_inst d k = Remove d (PostVar d None) (PreVar d None) k"

(* 局所の図のイベントを、辞書 d のキーの識別子 k のインスタンスのイベントにする。
   局所の tau と局所で隠蔽したイベントは内部イベントのままであり、インスタンスのイベントを元のイベントにもつ。
   局所の図は ✓ をもたない（promote_core がエラーにする）。 *)
fun lift_event :: "dict_name \<Rightarrow> string \<Rightarrow> event \<Rightarrow> event" where
  "lift_event d k (Tau t) = Tau (Some (Inst d k (localize_event d (ChanParam k None) (Tau t))))"
| "lift_event d k e = Inst d k (localize_event d (ChanParam k None) e)"

(* constrain の照合：局所の図のイベント e に constrain (f, g) が掛かるとき、持ち上げた辺に加えるガードを返す。
   ? と ! はチャネルと向きで照合し、識別子を受信した値または送る値に置き換える。
   リテラルはチャネルで照合し、辺の値がリテラルに等しいときに限り g を課す。loc は局所の式をインスタンスの式にする。
   値をもたないイベントの名前はその名前のイベントに、tau は内部イベントに照合する。
   \<kappa> は、constrain を付けた promote の ID の引数名を持ち上げた辺のキーに置き換える。
   ? と ! の識別子の置き換えと同時に施すので、識別子が ID の引数名に等しいとき、ガードのその名前は識別子を指す。 *)
fun constrain_guard :: "(ist \<Rightarrow> ist) \<Rightarrow> (string \<times> ist) list \<Rightarrow> constrain_form \<Rightarrow> ist \<Rightarrow> event \<Rightarrow> ist option" where
  "constrain_guard loc \<kappa> (CRecv c q) g (Recv d x) = (if c = d then Some (substs ((q, ChanParam x None) # \<kappa>) g) else None)"
| "constrain_guard loc \<kappa> (CSend c q) g (Send d v) = (if c = d then Some (substs ((q, loc v) # \<kappa>) g) else None)"
| "constrain_guard loc \<kappa> (CLit c l) g e = (case (ev_name e, ev_value e) of
     (Some d, Some w) \<Rightarrow> if c = d then Some (Implies (Equal (loc w) l) (substs \<kappa> g)) else None | _ \<Rightarrow> None)"
| "constrain_guard loc \<kappa> (CEvent c) g (EvName d) = (if c = d then Some (substs \<kappa> g) else None)"
| "constrain_guard loc \<kappa> CTau g (Tau t) = Some (substs \<kappa> g)"
| "constrain_guard loc \<kappa> f g e = None"

(* Promotion で生成した辺。フレーム（変えない状態変数）を加える前の形である。 *)
record gen_edge =
  g_local :: event               (* 局所の図のイベントの式をインスタンスの式にしたもの *)
  g_key :: string                (* キーの識別子 *)
  g_dict :: var_name             (* 書き換える辞書の状態変数 *)
  g_edge :: edge

(* 局所の図の辺の1本を、辞書の辺に持ち上げる。cons は辞書の constrain と、それを付けた promote の ID の引数名である。
   pre はキーを受けて局所の状態についての条件を、post はキーを受けて事後条件を返す。
   keeps は、局所の辺がインスタンスの局所の状態も局所の状態変数も変えないとき真である。
   ヒント：持ち上げた辺のガードと事後条件は辞書 d だけを読み、辞書 d は keeps のときに限り変わらない。
   constrain のガードはほかの状態変数も読みうるので、constrain が掛かる辺の reads は宣言をもたない。 *)
definition lift_one :: "state_id \<Rightarrow> promote \<Rightarrow> (string \<times> constrain_form \<times> ist) list \<Rightarrow> edge_name \<Rightarrow> event \<Rightarrow> ist \<Rightarrow> (ist \<Rightarrow> ist) \<Rightarrow> (ist \<Rightarrow> ist) \<Rightarrow> bool \<Rightarrow> gen_edge" where
  "lift_one j p cons n ev g pre post keeps = (
     let d = p_dict p; k = p_id_param p; key = ChanParam k None; loc = localize d key;
         cs = concat [(case constrain_guard loc [(a, key)] f c ev of Some c' \<Rightarrow> [c'] | None \<Rightarrow> []). (a, f, c) \<leftarrow> cons] in
     \<lparr>g_local = localize_event d key ev, g_key = k, g_dict = d,
      g_edge = \<lparr>e_name = Lifted j n, e_src = p_parent p, e_dst = p_parent p, e_event = lift_event d k ev,
        e_guard = conj ([pre key, loc g] @ cs),
        e_post = post key,
        e_reads = (if cs = [] then Some [d] else None), e_writes = Some (if keeps then [] else [d])\<rparr>\<rparr>)"

(* promote の状態 j の辞書に、局所の図 L の辺を持ち上げる。cons は辞書の constrain である。 *)
definition lift_local :: "state_id \<Rightarrow> promote \<Rightarrow> (string \<times> constrain_form \<times> ist) list \<Rightarrow> local_model \<Rightarrow> gen_edge list" where
  "lift_local j p cons L = (let d = p_dict p in
     [lift_one j p cons (ls_name s) (ls_event s) (ls_guard s)
        (\<lambda>k. Absent (PreVar d None) k) (\<lambda>k. put_inst d k (ls_dst s) (ls_post s)) False. s \<leftarrow> l_starts L]
   @ [lift_one j p cons (e_name e) (e_event e) (e_guard e)
        (\<lambda>k. AtLocal (PreVar d None) k (e_src e)) (\<lambda>k. put_inst d k (e_dst e) (e_post e))
        (e_src e = e_dst e \<and> e_writes e = Some []). e \<leftarrow> l_edges L]
   @ [lift_one j p cons (le_name e) (le_event e) (le_guard e)
        (\<lambda>k. AtLocal (PreVar d None) k (le_src e)) (\<lambda>k. remove_inst d k) False. e \<leftarrow> l_ends L])"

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

(* sync (c, args) に書いた順に辞書ごとに1本ずつ選んだ辺を、1本の辺にする。
   i 番目の辺のチャネルパラメータには接尾辞 _i を付け、辺どうしの識別子を分ける。キーの識別子は sync に書いた識別子にする。
   イベントは、局所の図のイベントを単一化したものを、sync に書いた順に外側からインスタンスのイベントで包んだものである。
   結果は、書き換える辞書と辺である。 *)
definition combine :: "sync \<Rightarrow> gen_edge list \<Rightarrow> (var_name list \<times> edge) option" where
  "combine s gs = (case s of (c, args) \<Rightarrow>
     let xs = map (\<lambda>i. ''_'' @ digits i) [1..<Suc (length gs)];
         keys = [(g_key g @ x, ChanParam q None). (g, (d, q), x) \<leftarrow> zip gs (zip args xs)];
         es = map g_edge gs;
         gps = [(rename_params x (e_guard e), rename_params x (e_post e)). (e, x) \<leftarrow> zip es xs] in
     (case unify_all [substs_event [\<kappa>] (rename_params_event x (g_local g)). (g, \<kappa>, x) \<leftarrow> zip gs (zip keys xs)] of
       None \<Rightarrow> None
     | Some (u, extra, \<sigma>s) \<Rightarrow> let \<sigma>s' = [\<kappa> # \<sigma>. (\<kappa>, \<sigma>) \<leftarrow> zip keys \<sigma>s] in
       Some (map g_dict gs, \<lparr>e_name = PromotionSync (map e_name es), e_src = e_src (hd es), e_dst = e_dst (hd es),
         e_event = foldr (\<lambda>(d, q) e. Inst d q e) args u,
         e_guard = conj ([substs \<sigma> g. (\<sigma>, g, p) \<leftarrow> zip \<sigma>s' gps] @ extra),
         e_post = Conjoin [substs \<sigma> p. (\<sigma>, g, p) \<leftarrow> zip \<sigma>s' gps],
         e_reads = foldr hints_join (map e_reads es) (Some []),
         e_writes = foldr hints_join (map e_writes es) (Some [])\<rparr>)))"

fun choices :: "'a list list \<Rightarrow> 'a list list" where
  "choices [] = [[]]"
| "choices (xs # xss) = [x # ys. x \<leftarrow> xs, ys \<leftarrow> choices xss]"

(* 組み合わせるのは、同じ親の状態の辺どうしである。 *)
definition apply_sync :: "(dict_name \<times> gen_edge list) list \<Rightarrow> sync \<Rightarrow> (var_name list \<times> edge) list" where
  "apply_sync gens s = (case s of (c, args) \<Rightarrow>
     let per = [filter (\<lambda>g. ev_name (g_local g) = Some c) (case map_of gens d of Some gs \<Rightarrow> gs | None \<Rightarrow> []). (d, q) \<leftarrow> args] in
     concat [(case combine s gs of Some r \<Rightarrow> [r] | None \<Rightarrow> []).
               gs \<leftarrow> choices per, list_all (\<lambda>g. e_src (g_edge g) = e_src (g_edge (hd gs))) gs])"

(* 親の状態の状態変数のうち、書き換える辞書でないものは変えない。 *)
definition finish :: "(state_id \<times> state) list \<Rightarrow> var_name list \<times> edge \<Rightarrow> edge" where
  "finish sts r = (case r of (ds, e) \<Rightarrow>
     let ks = map keep (filter (\<lambda>v. v \<notin> set ds) (state_vars sts (e_src e))) in
     e\<lparr>e_post := (case e_post e of Conjoin fs \<Rightarrow> Conjoin (fs @ ks) | f \<Rightarrow> Conjoin (f # ks))\<rparr>)"

(* 辞書の局所の図：その辞書の promote の状態のうち、局所の図をもつただ1つのもののモデル。 *)
definition dict_model :: "(state_id \<times> promote) list \<Rightarrow> dict_name \<Rightarrow> local_model option" where
  "dict_model ps d = (case concat [(case p_model p of Some L \<Rightarrow> [L] | None \<Rightarrow> []). (i, p) \<leftarrow> ps, p_dict p = d] of
     [L] \<Rightarrow> Some L | ls \<Rightarrow> None)"

(* 辞書の constrain：その辞書のすべての promote の状態に付けた constrain と、その promote の ID の引数名。
   constrain は、注記を付けた promote の状態でなく辞書に掛かる。 *)
definition dict_constrains :: "(state_id \<times> promote) list \<Rightarrow> dict_name \<Rightarrow> (string \<times> constrain_form \<times> ist) list" where
  "dict_constrains ps d = concat [map (\<lambda>(f, g). (p_id_param p, f, g)) (p_constrains p). (i, p) \<leftarrow> ps, p_dict p = d]"

(* 辞書のキーの型：その辞書の promote の状態の ID の型。 *)
definition dict_key_ty :: "(state_id \<times> promote) list \<Rightarrow> dict_name \<Rightarrow> ty" where
  "dict_key_ty ps d = (case [p_id_type p. (i, p) \<leftarrow> ps, p_dict p = d] of t # ts \<Rightarrow> t | [] \<Rightarrow> TyName [])"

(* 生成する辺のチャネル：インスタンスのイベントの値の型である。局所のチャネルパラメータの型が V なら tuple K V、
   もたなければ K である。局所の図のイベントがインスタンスのイベント（入れ子の Promotion）なら、V はその値の型である。 *)
definition dict_channels :: "(state_id \<times> promote) list \<Rightarrow> dict_name \<Rightarrow> (chan_name \<times> ty) list" where
  "dict_channels ps d = (case dict_model ps d of None \<Rightarrow> [] | Some L \<Rightarrow>
     [(n, case map_of (l_channels L) n of Some v \<Rightarrow> TyTuple (dict_key_ty ps d) v | None \<Rightarrow> dict_key_ty ps d).
        n \<leftarrow> remdups (concat (map (\<lambda>ev. case ev_name ev of Some n \<Rightarrow> [n] | None \<Rightarrow> []) (local_events L)))])"

(* sync したイベントのチャネル：sync に書いた順に、外側からキーの型と組にする。 *)
definition sync_channel :: "(state_id \<times> promote) list \<Rightarrow> sync \<Rightarrow> chan_name \<times> ty" where
  "sync_channel ps s = (case s of (c, args) \<Rightarrow>
     let ks = map (\<lambda>(d, q). dict_key_ty ps d) args;
         v = (case args of (d, q) # _ \<Rightarrow> (case dict_model ps d of Some L \<Rightarrow> map_of (l_channels L) c | None \<Rightarrow> None) | [] \<Rightarrow> None) in
     (c, case v of Some t \<Rightarrow> foldr TyTuple ks t | None \<Rightarrow> foldr TyTuple (butlast ks) (last ks)))"

(* sync が組み合わせる辺がないか、組み合わせた辺が意味をもたないときの理由。promote_core はそれを Err で返す。 *)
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
     else if list_ex (\<lambda>(i, p). list_ex (\<lambda>(j, q). p_dict q = p_dict p \<and> p_item_type q \<noteq> p_item_type p) ps) ps
       then Err ''the blocks of a dictionary disagree on the item type''
     else if list_ex (\<lambda>d. case dict_model ps d of Some L \<Rightarrow> Tick \<in> set (local_events L) | None \<Rightarrow> False) dicts
       then Err ''a local diagram has no tick''
     else (case sync_error ps syncs of Some e \<Rightarrow> Err e | None \<Rightarrow>
     let chans = concat [filter (\<lambda>(c, t). \<not> synced_by d c) (dict_channels ps d). d \<leftarrow> dicts] @ map (sync_channel ps) syncs in
     if list_ex (\<lambda>d. list_ex (\<lambda>(a, f, g). \<not> list_ex (\<lambda>ev. constrain_guard id [] f g ev \<noteq> None)
                    (case dict_model ps d of Some L \<Rightarrow> local_events L | None \<Rightarrow> [])) (dict_constrains ps d)) dicts
       then Err ''a constrain matches no edge''
     else if \<not> (\<forall>(c, t) \<in> set chans. \<forall>(c', t') \<in> set chans. c = c' \<longrightarrow> t = t')
       then Err ''channel type clash between promotions''
     else if \<not> channels_agree chs chans then Err ''channel type clash with the enclosing diagram''
     else let
         gens = map (\<lambda>d. (d, concat [lift_local i p (dict_constrains ps d) L. (i, p) \<leftarrow> ps, p_dict p = d,
                                         L \<leftarrow> (case dict_model ps d of Some L \<Rightarrow> [L] | None \<Rightarrow> [])])) dicts;
         plain = [([g_dict g], g_edge g). (d, gs) \<leftarrow> gens, g \<leftarrow> gs,
                    case ev_name (g_local g) of Some c \<Rightarrow> \<not> synced_by d c | None \<Rightarrow> True];
         combined = concat (map (apply_sync gens) syncs) in
       if list_ex (\<lambda>(ds, e). \<not> distinct (binders (e_event e))) (plain @ combined) then Err ''an event binds one identifier twice''
       else Ok (filter (\<lambda>(i, s). i \<notin> fst ` set ps) sts, merge_channels chs (remdups chans),
           map (finish sts) (plain @ combined))))"

definition with_model :: "promote \<Rightarrow> local_model option \<Rightarrow> promote" where
  "with_model p L = Promote (p_parent p) (p_dict p) (p_id_param p) (p_id_type p) (p_item_type p) L (p_constrains p)"

lemma inner_smaller:
  "(i, p) \<in> set ps \<Longrightarrow> p_model p = Some L \<Longrightarrow> size L < Suc (n + size_list (size_prod (\<lambda>x. 0) size) ps)"
proof -
  assume m: "(i, p) \<in> set ps" and l: "p_model p = Some L"
  from l have "size L < size p" by (cases p) auto
  also have "size p \<le> size_prod (\<lambda>x. 0) size (i, p)" by simp
  also from m have "\<dots> \<le> size_list (size_prod (\<lambda>x. 0) size) ps" by (rule size_list_estimation') simp
  finally show ?thesis by simp
qed

(* 入れ子の Promotion：内側の局所の図から順に持ち上げ、promote と sync をもたない局所の図にする。
   内側の Promotion が Err を返すとき、最初の Err を返す。 *)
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

(* promote の辞書の名前とキーの型：局所の図の promote と、その入れ子の局所の図の promote のもの。 *)
function (sequential) local_dict_keys :: "local_model \<Rightarrow> (dict_name \<times> ty) list" where
  "local_dict_keys (Local sts chs ss es ts ps sy) =
     map (\<lambda>(i, p). (p_dict p, p_id_type p)) ps @ concat (map (\<lambda>(i, p). case map_option local_dict_keys (p_model p) of Some s \<Rightarrow> s | None \<Rightarrow> []) ps)"
  by pat_completeness auto
termination
  by (relation "measure size") (auto intro: inner_smaller)

(* キー列挙子は辞書の名前で決まるので、同じ名前の辞書は、図によらずキー列挙子を共有する。
   1つの図の中で同じ名前の辞書は、複数の状態で動かす1つの辞書である。 *)
definition promote :: "model \<Rightarrow> model result" where
  "promote m = (
     let ps = m_promotes m;
         keys = map (\<lambda>(i, p). (p_dict p, p_id_type p)) ps @ concat (map (\<lambda>(i, p). case map_option local_dict_keys (p_model p) of Some s \<Rightarrow> s | None \<Rightarrow> []) ps);
         inner = map (\<lambda>(i, p). (i, p, map_option flatten (p_model p))) ps in
     if key_clash keys then Err ''dictionaries of the same name disagree on the key type''
     else (case [e. (i, p, Some (Err e)) \<leftarrow> inner] of e # _ \<Rightarrow> Err e | [] \<Rightarrow>
     let ps' = map (\<lambda>(i, p, r). (i, with_model p (case r of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None))) inner in
     (case promote_core (m_states m) (m_channels m) ps' (m_syncs m) of
       Err e \<Rightarrow> Err e
     | Ok (sts, chs, es) \<Rightarrow> Ok (m\<lparr>m_states := sts, m_channels := chs, m_edges := m_edges m @ es,
                                   m_promotes := [], m_syncs := []\<rparr>))))"

end
