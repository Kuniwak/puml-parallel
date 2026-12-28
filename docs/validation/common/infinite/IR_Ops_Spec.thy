theory IR_Ops_Spec imports IR_Spec begin

(* 演算の仕様は関数そのものである。
   事前条件は真であり、事後条件は「出力はこの関数の値に等しい」である。
   関数の値の辺は、辺の一時的な ID の代わりに辺の名前をもつ。 *)

section \<open>IST の書き換え\<close>

(* IST の識別子（受信変数と事前・事後の状態変数）のそれぞれを、f が返す IST に置き換える。
   定数と束縛変数、および事後条件の組み込み関数がもつ状態変数の名前は、この識別子でないので変えない。 *)
fun map_ident :: "(ist \<Rightarrow> ist) \<Rightarrow> ist \<Rightarrow> ist" and map_ident_part :: "(ist \<Rightarrow> ist) \<Rightarrow> part \<Rightarrow> part" where
  "map_ident f (Opaque ps) = Opaque (map (map_ident_part f) ps)"
| "map_ident f (Conj gs) = Conj (map (map_ident f) gs)"
| "map_ident f (RecvVar n) = f (RecvVar n)"
| "map_ident f (PreVar n) = f (PreVar n)"
| "map_ident f (PostVar n) = f (PostVar n)"
| "map_ident f (Member e m) = Member (map_ident f e) m"
| "map_ident f (Subscript e i) = Subscript (map_ident f e) (map_ident f i)"
| "map_ident f (Fst e) = Fst (map_ident f e)"
| "map_ident f (Snd e) = Snd (map_ident f e)"
| "map_ident f (Tuple a b) = Tuple (map_ident f a) (map_ident f b)"
| "map_ident f (Typed e t) = Typed (map_ident f e) t"
| "map_ident f (AtLocal d k s) = AtLocal (map_ident f d) (map_ident f k) s"
| "map_ident f (Equal a b) = Equal (map_ident f a) (map_ident f b)"
| "map_ident f (Implies a b) = Implies (map_ident f a) (map_ident f b)"
| "map_ident f (Absent d k) = Absent (map_ident f d) (map_ident f k)"
| "map_ident f (Conjoin ps) = Conjoin (map (map_ident f) ps)"
| "map_ident f (RenameVars p m) = RenameVars (map_ident f p) m"
| "map_ident f (KeepVars v a b) = KeepVars v (map_ident f a) (map_ident f b)"
| "map_ident f (PutVars d a b k s p) = PutVars d (map_ident f a) (map_ident f b) (map_ident f k) s (map_ident f p)"
| "map_ident f (RemoveVars d a b k) = RemoveVars d (map_ident f a) (map_ident f b) (map_ident f k)"
| "map_ident_part f (Text s) = Text s"
| "map_ident_part f (ConstText t n) = ConstText t n"
| "map_ident_part f (BoundText t n) = BoundText t n"
| "map_ident_part f (Sub e) = Sub (map_ident f e)"

(* イベントパターンの中の式を ex で、受信する識別子を bd で置き換える。 *)
fun map_pattern :: "(ist \<Rightarrow> ist) \<Rightarrow> (string \<Rightarrow> string) \<Rightarrow> event_pattern \<Rightarrow> event_pattern" where
  "map_pattern ex bd (Tau (Some e)) = Tau (Some (map_pattern ex bd e))"
| "map_pattern ex bd (Chan c l) = Chan c (ex l)"
| "map_pattern ex bd (Recv c x) = Recv c (bd x)"
| "map_pattern ex bd (Send c v) = Send c (ex v)"
| "map_pattern ex bd e = e"

(* 状態変数と受信変数の名前に接尾辞を付ける。並行合成は2つの図の識別子をこれで分ける。 *)
definition add_suffix :: "string \<Rightarrow> ist \<Rightarrow> ist" where
  "add_suffix x = map_ident (\<lambda>i. case i of RecvVar n \<Rightarrow> RecvVar (n @ x)
                                      | PreVar n \<Rightarrow> PreVar (n @ x) | PostVar n \<Rightarrow> PostVar (n @ x))"

(* 受信変数の名前に接尾辞を付ける。状態変数は変えない。sync は組み合わせる辺の識別子をこれで分ける。 *)
definition add_suffix_to_recv_vars :: "string \<Rightarrow> ist \<Rightarrow> ist" where
  "add_suffix_to_recv_vars x = map_ident (\<lambda>i. case i of RecvVar n \<Rightarrow> RecvVar (n @ x) | _ \<Rightarrow> i)"

(* 受信変数を、σ がその名前に与える IST に同時に置き換える。 *)
definition substs :: "(string \<times> ist) list \<Rightarrow> ist \<Rightarrow> ist" where
  "substs \<sigma> = map_ident (\<lambda>i. case i of RecvVar m \<Rightarrow> (case map_of \<sigma> m of Some t \<Rightarrow> t | None \<Rightarrow> i) | _ \<Rightarrow> i)"

(* 置き換え σ の後に置き換え τ を施す置き換え。 *)
definition then_substs :: "(string \<times> ist) list \<Rightarrow> (string \<times> ist) list \<Rightarrow> (string \<times> ist) list" where
  "then_substs \<sigma> \<tau> = map (\<lambda>(n, t). (n, substs \<tau> t)) \<sigma> @ \<tau>"

(* イベントパターンの中の式の受信変数を置き換える。受信する識別子は変えない。 *)
definition substs_pattern :: "(string \<times> ist) list \<Rightarrow> event_pattern \<Rightarrow> event_pattern" where
  "substs_pattern \<sigma> = map_pattern (substs \<sigma>) id"

definition add_suffix_to_pattern :: "string \<Rightarrow> event_pattern \<Rightarrow> event_pattern" where
  "add_suffix_to_pattern x = map_pattern (add_suffix x) (\<lambda>n. n @ x)"

definition add_suffix_to_pattern_recv_vars :: "string \<Rightarrow> event_pattern \<Rightarrow> event_pattern" where
  "add_suffix_to_pattern_recv_vars x = map_pattern (add_suffix_to_recv_vars x) (\<lambda>n. n @ x)"

(* イベントパターンの受信変数：受信する識別子。 *)
fun recv_vars_of :: "event_pattern \<Rightarrow> string list" where
  "recv_vars_of (Tau (Some e)) = recv_vars_of e"
| "recv_vars_of (Recv c x) = [x]"
| "recv_vars_of e = []"

(* 自然数の10進の表記。 *)
fun digits :: "nat \<Rightarrow> string" where
  "digits n = (if n < 10 then [char_of (48 + n)] else digits (n div 10) @ [char_of (48 + n mod 10)])"

(* 状態変数 v が事前の値を保つ事後条件。 *)
definition keep_var :: "var_name \<Rightarrow> ist" where
  "keep_var v = KeepVars v (PostVar v) (PreVar v)"

(* 状態 ID の状態の状態変数の名前。 *)
definition state_vars :: "(state_id \<times> state) list \<Rightarrow> state_id \<Rightarrow> var_name list" where
  "state_vars sts i = (case map_of sts i of Some st \<Rightarrow> map fst (st_vars st) | None \<Rightarrow> [])"

definition conj :: "ist list \<Rightarrow> ist" where
  "conj gs = Conj gs"

section \<open>並行合成\<close>

(* イベントパターンの名前：同期の判定に使う。tau と ✓ は名前をもたない。 *)
fun pattern_name :: "event_pattern \<Rightarrow> chan_name option" where
  "pattern_name (EvName n) = Some n"
| "pattern_name (Chan c _) = Some c"
| "pattern_name (Recv c _) = Some c"
| "pattern_name (Send c _) = Some c"
| "pattern_name _ = None"

(* イベントパターンのフィールドの IST：リテラル、送る値の式、または値を受信する受信変数。 *)
fun pattern_field :: "event_pattern \<Rightarrow> ist option" where
  "pattern_field (Chan c l) = Some l"
| "pattern_field (Send c v) = Some v"
| "pattern_field (Recv c x) = Some (RecvVar x)"
| "pattern_field _ = None"

(* 同期する2つのイベントパターンの単一化。結果は、イベントパターン、加えるガード、左右の受信変数の置き換えである。
   2つのイベントパターンが束縛する識別子は互いに異なるとする（呼び出す側が接尾辞で分ける）。 *)
fun unify :: "event_pattern \<Rightarrow> event_pattern \<Rightarrow> (event_pattern \<times> ist list \<times> (string \<times> ist) list \<times> (string \<times> ist) list) option" where
  "unify (EvName a) (EvName b) = (if a = b then Some (EvName a, [], [], []) else None)"
| "unify (Chan c l) (Chan d m) = (if c = d then Some (Chan c l, [Equal l m], [], []) else None)"
| "unify (Chan c l) (Send d v) = (if c = d then Some (Chan c l, [Equal l v], [], []) else None)"
| "unify (Send c v) (Chan d l) = (if c = d then Some (Chan d l, [Equal v l], [], []) else None)"
| "unify (Send c v) (Send d w) = (if c = d then Some (Send c v, [Equal v w], [], []) else None)"
| "unify (Recv c x) (Chan d l) = (if c = d then Some (Chan d l, [], [(x, l)], []) else None)"
| "unify (Chan c l) (Recv d y) = (if c = d then Some (Chan c l, [], [], [(y, l)])  else None)"
| "unify (Recv c x) (Send d v) = (if c = d then Some (Send d v, [], [(x, v)], []) else None)"
| "unify (Send c v) (Recv d y) = (if c = d then Some (Send c v, [], [], [(y, v)]) else None)"
| "unify (Recv c x) (Recv d y) = (if c = d then Some (Recv c x, [], [], [(y, RecvVar x)]) else None)"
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

definition add_suffix_to_hint :: "string \<Rightarrow> var_name list \<Rightarrow> var_name list" where
  "add_suffix_to_hint x h = map (\<lambda>v. v @ x) h"

(* 並行合成の一方の図の事後条件：識別子に接尾辞 x を付け、事後状態の状態変数 vs を積の状態の状態変数に改名する。 *)
definition side :: "string \<Rightarrow> var_name list \<Rightarrow> ist \<Rightarrow> ist" where
  "side x vs p = RenameVars (add_suffix x p) [(v, v @ x). v \<leftarrow> vs]"

(* 同期する2本の辺から1本の辺を作る。sl と sr は左右の図の状態である。 *)
definition parallel_sync_edge :: "(state_id \<times> state) list \<Rightarrow> (state_id \<times> state) list \<Rightarrow> edge \<Rightarrow> edge \<Rightarrow> edge option" where
  "parallel_sync_edge sl sr a b = (case unify (add_suffix_to_pattern ''_1'' (e_pattern a)) (add_suffix_to_pattern ''_2'' (e_pattern b)) of
     None \<Rightarrow> None
   | Some (ev, extra, \<sigma>a, \<sigma>b) \<Rightarrow> Some \<lparr>e_name = GeneralisedParallelSync (e_name a) (e_name b),
       e_src = pair_id (e_src a) (e_src b), e_dst = pair_id (e_dst a) (e_dst b), e_pattern = ev,
       e_guard = conj ([substs \<sigma>a (add_suffix ''_1'' (e_guard a)), substs \<sigma>b (add_suffix ''_2'' (e_guard b))] @ extra),
       e_post = Conjoin [substs \<sigma>a (side ''_1'' (state_vars sl (e_dst a)) (e_post a)),
                         substs \<sigma>b (side ''_2'' (state_vars sr (e_dst b)) (e_post b))],
       e_reads = add_suffix_to_hint ''_1'' (e_reads a) @ add_suffix_to_hint ''_2'' (e_reads b),
       e_writes = add_suffix_to_hint ''_1'' (e_writes a) @ add_suffix_to_hint ''_2'' (e_writes b)\<rparr>)"

(* 同期しない左の辺：右の各状態で動き、右の状態変数は変えない。 *)
definition parallel_left_edge :: "(state_id \<times> state) list \<Rightarrow> edge \<Rightarrow> state_id \<times> state \<Rightarrow> edge" where
  "parallel_left_edge sl a r = \<lparr>e_name = GeneralisedParallelLeft (e_name a) (fst r),
       e_src = pair_id (e_src a) (fst r), e_dst = pair_id (e_dst a) (fst r),
       e_pattern = add_suffix_to_pattern ''_1'' (e_pattern a),
       e_guard = add_suffix ''_1'' (e_guard a),
       e_post = Conjoin (side ''_1'' (state_vars sl (e_dst a)) (e_post a) # map (\<lambda>(v, _). keep_var (v @ ''_2'')) (st_vars (snd r))),
       e_reads = add_suffix_to_hint ''_1'' (e_reads a), e_writes = add_suffix_to_hint ''_1'' (e_writes a)\<rparr>"

definition parallel_right_edge :: "(state_id \<times> state) list \<Rightarrow> state_id \<times> state \<Rightarrow> edge \<Rightarrow> edge" where
  "parallel_right_edge sr l b = \<lparr>e_name = GeneralisedParallelRight (fst l) (e_name b),
       e_src = pair_id (fst l) (e_src b), e_dst = pair_id (fst l) (e_dst b),
       e_pattern = add_suffix_to_pattern ''_2'' (e_pattern b),
       e_guard = add_suffix ''_2'' (e_guard b),
       e_post = Conjoin (map (\<lambda>(v, _). keep_var (v @ ''_1'')) (st_vars (snd l)) @ [side ''_2'' (state_vars sr (e_dst b)) (e_post b)]),
       e_reads = add_suffix_to_hint ''_2'' (e_reads b), e_writes = add_suffix_to_hint ''_2'' (e_writes b)\<rparr>"

definition synced :: "chan_name list \<Rightarrow> edge \<Rightarrow> bool" where
  "synced S e \<longleftrightarrow> (case pattern_name (e_pattern e) of Some n \<Rightarrow> n \<in> set S | None \<Rightarrow> False)"

(* 同じ名前のチャネルの型が等しいとき真：並行合成と Promotion は、偽のとき Err を返す。 *)
definition channels_agree :: "(chan_name \<times> ty) list \<Rightarrow> (chan_name \<times> ty) list \<Rightarrow> bool" where
  "channels_agree cs ds \<longleftrightarrow> (\<forall>(c, t) \<in> set cs. \<forall>(d, u) \<in> set ds. c = d \<longrightarrow> t = u)"

definition merge_channels :: "(chan_name \<times> ty) list \<Rightarrow> (chan_name \<times> ty) list \<Rightarrow> (chan_name \<times> ty) list" where
  "merge_channels cs ds = cs @ filter (\<lambda>(d, _). d \<notin> fst ` set cs) ds"

(* イベントパターンのうち、フィールドをもたないイベントパターンの名前。 *)
definition names_of :: "event_pattern list \<Rightarrow> chan_name list" where
  "names_of evs = concat (map (\<lambda>ev. case ev of EvName n \<Rightarrow> [n] | _ \<Rightarrow> []) evs)"

(* 図の辺のイベントパターンのうち、フィールドをもたないイベントパターンの名前。 *)
definition plain_names :: "ir \<Rightarrow> chan_name list" where
  "plain_names m = names_of (map e_pattern (ir_edges m))"

(* tau の元のイベントパターンをたどった、イベントパターンの中身。 *)
fun inner_pattern :: "event_pattern \<Rightarrow> event_pattern" where
  "inner_pattern (Tau (Some e)) = inner_pattern e"
| "inner_pattern e = e"

(* 図の辺のイベントパターンとその元のイベントパターンのうち、フィールドをもたないイベントパターンの名前。 *)
definition event_names :: "ir \<Rightarrow> chan_name list" where
  "event_names m = names_of (map (inner_pattern \<circ> e_pattern) (ir_edges m))"

(* 同期集合と隠蔽集合の名前を照合する、図の名前：フィールドをもたないイベントパターンの名前と、チャネルの名前。 *)
definition known_names :: "ir \<Rightarrow> chan_name list" where
  "known_names m = plain_names m @ map fst (ir_channels m)"

(* 一方の図のフィールドをもたないイベントパターン（元のイベントパターンを含む）と、他方の図のチャネルとが、名前を共有するとき真。
   同期するか否かによらない。合成した図で、1つの名前がイベントパターンとチャネルの両方を指すからである。 *)
definition names_clash :: "ir \<Rightarrow> ir \<Rightarrow> bool" where
  "names_clash L R \<longleftrightarrow> (\<exists>n \<in> set (event_names L). n \<in> fst ` set (ir_channels R)) \<or>
                         (\<exists>n \<in> set (event_names R). n \<in> fst ` set (ir_channels L))"

section \<open>名前の捕獲\<close>

(* IST に現れる名前の種類：受信変数、事前の状態変数、事後の状態変数、定数、束縛変数。 *)
datatype name_kind = NRecv | NPre | NPost | NConst | NBound

(* IST に現れる名前の、種類と、名前と、それを囲む式が同じ名前の束縛変数をもつか否か。
   3つ目が真の名前を render が書くと、書いた名前は、囲む式の束縛変数を指しうる。 *)
fun names :: "ist \<Rightarrow> (name_kind \<times> string \<times> bool) list"
  and part_names :: "string list \<Rightarrow> part \<Rightarrow> (name_kind \<times> string \<times> bool) list" where
  "names (Opaque ps) = concat (map (part_names (concat (map (\<lambda>p. case p of BoundText t n \<Rightarrow> [n] | _ \<Rightarrow> []) ps))) ps)"
| "names (Conj gs) = concat (map names gs)"
| "names (RecvVar n) = [(NRecv, n, False)]"
| "names (PreVar n) = [(NPre, n, False)]"
| "names (PostVar n) = [(NPost, n, False)]"
| "names (Member e m) = names e"
| "names (Subscript e i) = names e @ names i"
| "names (Fst e) = names e"
| "names (Snd e) = names e"
| "names (Tuple a b) = names a @ names b"
| "names (Typed e t) = names e"
| "names (AtLocal d k s) = names d @ names k"
| "names (Equal a b) = names a @ names b"
| "names (Implies a b) = names a @ names b"
| "names (Absent d k) = names d @ names k"
| "names (Conjoin ps) = concat (map names ps)"
| "names (RenameVars p m) = names p"
| "names (KeepVars v a b) = names a @ names b"
| "names (PutVars d a b k s p) = names a @ names b @ names k @ names p"
| "names (RemoveVars d a b k) = names a @ names b @ names k"
| "part_names B (Text s) = []"
| "part_names B (ConstText t n) = [(NConst, n, False)]"
| "part_names B (BoundText t n) = [(NBound, n, False)]"
| "part_names B (Sub e) = map (\<lambda>(k, n, c). (k, n, c \<or> n \<in> set B)) (names e)"

(* 組み込み関数の名前。 *)
definition builtin_names :: "string list" where
  "builtin_names = [''fst'', ''snd'', ''tuple'', ''atlocal'', ''eq'', ''implies'', ''absent'',
                    ''conjoin'', ''renamevars'', ''keepvars'', ''putvars'', ''removevars'']"

(* 状態変数 vs を読める場所の式に現れる名前 us に、改名できない名前どうしの捕獲があるとき真：
   状態変数か定数が束縛変数に捕獲されるか、定数か組み込み関数が状態変数に捕獲される。 *)
definition captured :: "var_name list \<Rightarrow> (name_kind \<times> string \<times> bool) list \<Rightarrow> bool" where
  "captured vs us \<longleftrightarrow> list_ex (\<lambda>(k, n, c). k \<noteq> NRecv \<and> c \<or> k = NConst \<and> n \<in> set vs) us \<or> list_ex (\<lambda>v. v \<in> set builtin_names) vs"

(* 辺の式に現れる名前と、辺の式が読める状態変数。 *)
definition edge_names :: "edge \<Rightarrow> (name_kind \<times> string \<times> bool) list" where
  "edge_names e = names (e_guard e) @ names (e_post e) @ (case pattern_field (inner_pattern (e_pattern e)) of Some v \<Rightarrow> names v | None \<Rightarrow> [])"

definition edge_state_vars :: "(state_id \<times> state) list \<Rightarrow> edge \<Rightarrow> var_name list" where
  "edge_state_vars sts e = state_vars sts (e_src e) @ state_vars sts (e_dst e)"

(* used にない名前：x_1, x_2, … のうち最初のもの。候補は used の長さより1つ多いので、必ず見つかる。 *)
definition fresh :: "string list \<Rightarrow> string \<Rightarrow> string" where
  "fresh used x = hd (filter (\<lambda>y. y \<notin> set used) (map (\<lambda>i. x @ ''_'' @ digits i) [1..<length used + 2]))"

(* 辺の受信変数が、定数か組み込み関数か事前の状態変数を捕獲するか、束縛変数に捕獲されるとき、受信変数を、辺で使われていない名前に改める。 *)
definition avoid_capture :: "(state_id \<times> state) list \<Rightarrow> edge \<Rightarrow> edge" where
  "avoid_capture sts e = (case recv_vars_of (e_pattern e) of [] \<Rightarrow> e | x # _ \<Rightarrow>
     let us = edge_names e in
     if x \<notin> set builtin_names \<and> \<not> list_ex (\<lambda>(k, n, c). n = x \<and> (k = NConst \<or> k = NPre \<or> c)) us then e
     else let y = fresh (builtin_names @ map (\<lambda>(k, n, c). n) us @ edge_state_vars sts e) x;
              s = substs [(x, RecvVar y)] in
       e\<lparr>e_pattern := map_pattern s (\<lambda>_. y) (e_pattern e), e_guard := s (e_guard e), e_post := s (e_post e)\<rparr>)"

section \<open>並行合成した図\<close>

(* parallel の本体：parallel の検査をせず、名前の捕獲も避けずに作る、2つの図の並行合成。
   parallel が Err を返す2つの図に対しても図を返すが、その図は並行合成として正しいとは限らない。
   例えば、同期するイベントパターンの組を単一化できないとき、その組の辺を除いた図を返す。 *)
definition parallel_unsafe :: "chan_name list \<Rightarrow> ir \<Rightarrow> ir \<Rightarrow> ir" where
  "parallel_unsafe S L R = \<lparr>ir_states = [(pair_id (fst a) (fst b), pair_state (snd a) (snd b)). a \<leftarrow> ir_states L, b \<leftarrow> ir_states R],
    ir_channels = merge_channels (ir_channels L) (ir_channels R),
    ir_start = \<lparr>s_name = GeneralisedParallelSync (s_name (ir_start L)) (s_name (ir_start R)),
      s_dst = pair_id (s_dst (ir_start L)) (s_dst (ir_start R)),
      s_post = Conjoin [side ''_1'' (state_vars (ir_states L) (s_dst (ir_start L))) (s_post (ir_start L)),
                        side ''_2'' (state_vars (ir_states R) (s_dst (ir_start R))) (s_post (ir_start R))]\<rparr>,
    ir_edges = [e. a \<leftarrow> ir_edges L, b \<leftarrow> ir_edges R, synced S a, synced S b, e \<leftarrow> (case parallel_sync_edge (ir_states L) (ir_states R) a b of Some e \<Rightarrow> [e] | None \<Rightarrow> [])]
      @ [parallel_left_edge (ir_states L) a r. a \<leftarrow> ir_edges L, \<not> synced S a, r \<leftarrow> ir_states R]
      @ [parallel_right_edge (ir_states R) l b. l \<leftarrow> ir_states L, b \<leftarrow> ir_edges R, \<not> synced S b],
    ir_ends = [\<lparr>t_name = GeneralisedParallelSync (t_name a) (t_name b), t_src = pair_id (t_src a) (t_src b)\<rparr>. a \<leftarrow> ir_ends L, b \<leftarrow> ir_ends R],
    ir_promotes = [],
    ir_syncs = ir_syncs L @ ir_syncs R\<rparr>"

definition parallel :: "chan_name list \<Rightarrow> ir \<Rightarrow> ir \<Rightarrow> ir result" where
  "parallel S L R = (
     let P = parallel_unsafe S L R in
     if ir_promotes L \<noteq> [] \<or> ir_promotes R \<noteq> [] then Err ''Promotion before parallel composition''
     else if \<not> channels_agree (ir_channels L) (ir_channels R) then Err ''channel type mismatch''
     else if names_clash L R then Err ''an event and a channel share a name''
     else if (\<exists>a \<in> set (ir_edges L). \<exists>b \<in> set (ir_edges R). synced S a \<and> synced S b \<and>
                pattern_name (e_pattern a) = pattern_name (e_pattern b) \<and> unify (e_pattern a) (e_pattern b) = None)
       then Err ''an event and a channel share a name''
     else if captured (state_vars (ir_states P) (s_dst (ir_start P))) (names (s_post (ir_start P))) \<or>
             list_ex (\<lambda>e. captured (edge_state_vars (ir_states P) e) (edge_names e)) (ir_edges P)
       then Err ''a name is captured''
     else Ok (P\<lparr>ir_edges := map (avoid_capture (ir_states P)) (ir_edges P)\<rparr>))"

(* 1つ以上の図の並行合成：同じ同期集合で左から順に畳み込む。
   parallels は、同期集合のどれかの名前が、どの図の known_names にもないとき、Err を返す。畳み込む途中の2つの図が名前をもたなくてもよい。 *)
fun parallel_fold :: "chan_name list \<Rightarrow> ir \<Rightarrow> ir list \<Rightarrow> ir result" where
  "parallel_fold S m [] = Ok m"
| "parallel_fold S m (r # rs) = (case parallel S m r of Ok m' \<Rightarrow> parallel_fold S m' rs | Err e \<Rightarrow> Err e)"

definition parallels :: "chan_name list \<Rightarrow> ir \<Rightarrow> ir list \<Rightarrow> ir result" where
  "parallels S m rs = (if list_ex (\<lambda>n. \<not> list_ex (\<lambda>x. n \<in> set (known_names x)) (m # rs)) S
     then Err ''a synced name is neither an event nor a channel'' else parallel_fold S m rs)"

section \<open>隠蔽\<close>

definition hide_pattern :: "chan_name list \<Rightarrow> event_pattern \<Rightarrow> event_pattern" where
  "hide_pattern H e = (case pattern_name e of Some n \<Rightarrow> if n \<in> set H then Tau (Some e) else e | None \<Rightarrow> e)"

definition hide :: "chan_name list \<Rightarrow> ir \<Rightarrow> ir result" where
  "hide H m = (if ir_promotes m \<noteq> [] then Err ''Promotion before hiding''
     else if \<not> list_all (\<lambda>n. n \<in> set (known_names m)) H then Err ''a hidden name is neither an event nor a channel''
     else Ok (m\<lparr>ir_edges := map (\<lambda>e. e\<lparr>e_pattern := hide_pattern H (e_pattern e)\<rparr>) (ir_edges m)\<rparr>))"

section \<open>改名\<close>

(* 図の構文の name であり、tau でない文字列。 *)
definition is_name :: "string \<Rightarrow> bool" where
  "is_name n \<longleftrightarrow> (let letters = ''abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ_'' in
     n \<noteq> [] \<and> hd n \<in> set letters \<and> set n \<subseteq> set (letters @ ''0123456789'') \<and> n \<noteq> ''tau'')"

(* 古い名前と新しい名前の組のリスト R による、名前 n の新しい名前。R が古い名前としてもたない名前は変わらない。 *)
definition new_name :: "(chan_name \<times> chan_name) list \<Rightarrow> chan_name \<Rightarrow> chan_name" where
  "new_name R n = (case map_of R n of Some n' \<Rightarrow> n' | None \<Rightarrow> n)"

fun rename_event :: "(chan_name \<times> chan_name) list \<Rightarrow> event_pattern \<Rightarrow> event_pattern" where
  "rename_event R (EvName n) = EvName (new_name R n)"
| "rename_event R (Chan c l) = Chan (new_name R c) l"
| "rename_event R (Recv c x) = Recv (new_name R c) x"
| "rename_event R (Send c v) = Send (new_name R c) v"
| "rename_event R (Tau (Some e)) = Tau (Some (rename_event R e))"
| "rename_event R e = e"

(* イベントとチャネルの名前を、R の組のとおりに一斉に変える。 *)
definition rename_events :: "(chan_name \<times> chan_name) list \<Rightarrow> ir \<Rightarrow> ir result" where
  "rename_events R m = (
     let chs = remdups (map (\<lambda>(c, t). (new_name R c, t)) (ir_channels m));
         m' = m\<lparr>ir_channels := chs, ir_edges := map (\<lambda>e. e\<lparr>e_pattern := rename_event R (e_pattern e)\<rparr>) (ir_edges m)\<rparr> in
     if ir_promotes m \<noteq> [] then Err ''Promotion before renaming''
     else if \<not> distinct (map fst R) then Err ''a name is renamed twice''
     else if \<not> list_all (\<lambda>(a, b). a \<in> set (event_names m) \<union> fst ` set (ir_channels m)) R
       then Err ''a renamed name is neither an event nor a channel''
     else if \<not> list_all (\<lambda>(a, b). is_name b) R then Err ''a new name is not a name''
     else if \<not> channels_agree chs chs then Err ''channel type mismatch''
     else if list_ex (\<lambda>n. n \<in> fst ` set chs) (event_names m') then Err ''an event and a channel share a name''
     else Ok m')"

section \<open>Promotion\<close>

(* 局所の図の式の状態変数 x を、辞書 d をキーの式 k で引いた値の2つ目の値（インスタンスの状態変数のレコード）のメンバー x に置き換える。
   置き換えた式を、局所の図の式のインスタンスの式という。 *)
definition localize :: "var_name \<Rightarrow> ist \<Rightarrow> ist \<Rightarrow> ist" where
  "localize d k = map_ident (\<lambda>i. case i of PreVar n \<Rightarrow> Member (Snd (Subscript (PreVar d) k)) n
                                         | PostVar n \<Rightarrow> Member (Snd (Subscript (PostVar d) k)) n | _ \<Rightarrow> i)"

(* 局所の図のイベントパターンの式を、辞書 d のキー k のインスタンスの式にする。 *)
definition localize_pattern :: "var_name \<Rightarrow> ist \<Rightarrow> event_pattern \<Rightarrow> event_pattern" where
  "localize_pattern d k = map_pattern (localize d k) id"

(* 辞書 d のキー k のインスタンスを、局所の状態 s と、局所の事後条件 p の事後状態にする事後条件。 *)
definition put_inst :: "var_name \<Rightarrow> ist \<Rightarrow> state_id \<Rightarrow> ist \<Rightarrow> ist" where
  "put_inst d k s p = PutVars d (PostVar d) (PreVar d) k s (localize d k p)"

(* 辞書 d のキー k のインスタンスを消す事後条件。 *)
definition remove_inst :: "var_name \<Rightarrow> ist \<Rightarrow> ist" where
  "remove_inst d k = RemoveVars d (PostVar d) (PreVar d) k"

(* 局所の図のイベントパターンを、辞書 d の大局の図のイベントパターンにする。持ち上げたイベントパターンは、識別子 k に大局の値を受信する。
   チャネルは、局所の図のイベントパターンの名前であり、元のイベントパターンをもたない tau では辞書の名前である。
   局所で隠蔽したイベントパターンは、元のイベントパターンを持ち上げたものを元のイベントパターンにもつ tau になる。
   局所の図は ✓ をもたない（promote_one_level がエラーにする）。 *)
fun lift_pattern :: "dict_name \<Rightarrow> string \<Rightarrow> event_pattern \<Rightarrow> event_pattern" where
  "lift_pattern d k (Tau None) = Tau (Some (Recv d k))"
| "lift_pattern d k (Tau (Some e)) = Tau (Some (lift_pattern d k e))"
| "lift_pattern d k e = (case pattern_name e of Some c \<Rightarrow> Recv c k | None \<Rightarrow> e)"

(* 大局の値 w からキーを読む式。局所の図のイベントパターン e が値をもつとき、大局の値はキーと局所の値の組であり、もたないとき、大局の値はキーである。 *)
definition lift_key :: "ist \<Rightarrow> event_pattern \<Rightarrow> ist" where
  "lift_key w e = (if pattern_field (inner_pattern e) = None then w else Fst w)"

(* 大局の値 w の第2要素から局所の値を読む、局所の受信変数の置き換えと加えるガード。
   局所の受信変数は第2要素に置き換わり、送る値とリテラルは第2要素に等しいというガードになる。loc は局所の式をインスタンスの式にする。 *)
fun lift_value :: "(ist \<Rightarrow> ist) \<Rightarrow> ist \<Rightarrow> event_pattern \<Rightarrow> (string \<times> ist) list \<times> ist list" where
  "lift_value loc w (Tau (Some e)) = lift_value loc w e"
| "lift_value loc w (Recv c x) = ([(x, Snd w)], [])"
| "lift_value loc w (Send c v) = ([], [Equal (Snd w) (loc v)])"
| "lift_value loc w (Chan c l) = ([], [Equal (Snd w) (loc l)])"
| "lift_value loc w e = ([], [])"

(* constrain の照合：局所の図のイベントパターン e に constrain (f, g) が掛かるとき、持ち上げた辺に加えるガードを返す。
   照合はイベントだけで決まる。同じイベントを表す辺には、受信・送信・リテラルのどの形のイベントパターンをもつかによらず、同じ条件を課す。
   CBind はチャネルで照合し、識別子を、辺のイベントパターンの値（受信した値・送る値・リテラル）に置き換える。
   CLit はチャネルで照合し、辺の値がリテラルに等しいときに限り g を課す。loc は局所の式をインスタンスの式にする。
   値をもたないイベントパターンの名前はその名前のイベントパターンに、tau は内部イベントに照合する。
   \<kappa> は、ガードが読める promote の ID の引数名を、それぞれの辞書のキーの式に置き換える。
   CBind の識別子の置き換えと同時に施すので、識別子が ID の引数名に等しいとき、ガードのその名前は識別子を指す。 *)
fun constrain_guard :: "(ist \<Rightarrow> ist) \<Rightarrow> (string \<times> ist) list \<Rightarrow> constrain_form \<Rightarrow> ist \<Rightarrow> event_pattern \<Rightarrow> ist option" where
  "constrain_guard loc \<kappa> (CBind c q) g e = (case (pattern_name e, pattern_field e) of
     (Some d, Some w) \<Rightarrow> if c = d then Some (substs ((q, loc w) # \<kappa>) g) else None | _ \<Rightarrow> None)"
| "constrain_guard loc \<kappa> (CLit c l) g e = (case (pattern_name e, pattern_field e) of
     (Some d, Some w) \<Rightarrow> if c = d then Some (Implies (Equal (loc w) l) (substs \<kappa> g)) else None | _ \<Rightarrow> None)"
| "constrain_guard loc \<kappa> (CEvent c) g (EvName d) = (if c = d then Some (substs \<kappa> g) else None)"
| "constrain_guard loc \<kappa> CTau g (Tau t) = Some (substs \<kappa> g)"
| "constrain_guard loc \<kappa> f g e = None"

(* constrain の形 f が照合するイベントの名前と、f が値に付ける識別子。tau は、名前をもたない。 *)
fun form_name :: "constrain_form \<Rightarrow> chan_name option" where
  "form_name (CBind c q) = Some c"
| "form_name (CLit c l) = Some c"
| "form_name (CEvent c) = Some c"
| "form_name CTau = None"

fun form_arg :: "constrain_form \<Rightarrow> string list" where
  "form_arg (CBind c q) = [q]"
| "form_arg f = []"

(* 辞書ごとの ID の引数名 xs を、辞書ごとのキー ks に対応させる。ks にキーが含まれない辞書の引数名は除く。 *)
definition key_names :: "(dict_name \<times> string) list \<Rightarrow> (dict_name \<times> 'k) list \<Rightarrow> (string \<times> 'k) list" where
  "key_names xs ks = concat [(case map_of ks d of Some k \<Rightarrow> [(x, k)] | None \<Rightarrow> []). (d, x) \<leftarrow> xs]"

(* Promotion で生成する辺の、持ち上げる前の形。 *)
record gen_edge =
  g_local :: event_pattern  (* 局所の図のイベントパターン *)
  g_key :: string           (* 大局の値を受信する識別子：promote の ID の引数名 *)
  g_dict :: var_name        (* 書き換える辞書の状態変数 *)
  g_src :: state_id         (* 親の状態 *)
  g_at :: "(dict_name \<times> ist) list \<Rightarrow> ist \<Rightarrow> (string \<times> ist) list \<Rightarrow> ist list \<Rightarrow> edge"
    (* 同時に動かす辞書ごとのキーの式、この辺のキーの式、局所の受信変数の置き換え、加えるガードから辺を作る関数。
       辺のイベントパターンは局所の図のイベントパターンであり、辺はフレーム（変えない状態変数）を加える前の形である *)

(* 局所の図の辺の1本を、持ち上げる前の形にする。cons は dict_constrains が返す辞書の constrain である。
   pre はキーの式を受けて局所の状態についての条件を、post はキーの式と局所の受信変数の置き換えを受けて事後条件を返す。
   g_at は、局所の式の受信変数を置き換えてから、局所の式をインスタンスの式にする。
   keeps は、局所の辺がインスタンスの局所の状態も局所の状態変数も変えないとき真である。
   ヒント：持ち上げた辺は、辞書 d と、掛かる constrain のガードに現れる事前の状態変数を読み、keeps でないとき辞書 d を書く。 *)
definition lift_one :: "state_id \<Rightarrow> promote \<Rightarrow> (string \<times> (dict_name \<times> string) list \<times> constrain_form \<times> ist) list \<Rightarrow> edge_name \<Rightarrow> event_pattern \<Rightarrow> ist
    \<Rightarrow> (ist \<Rightarrow> ist) \<Rightarrow> (ist \<Rightarrow> (string \<times> ist) list \<Rightarrow> ist) \<Rightarrow> bool \<Rightarrow> gen_edge" where
  "lift_one j p cons n ev g pre post keeps = (
     let d = p_dict p;
         at = (\<lambda>ks \<kappa> \<sigma> gs.
           let loc = (\<lambda>t. localize d \<kappa> (substs \<sigma> t));
               cs = concat [(case constrain_guard loc ((a, \<kappa>) # key_names xs ks) f c ev of Some c' \<Rightarrow> [c'] | None \<Rightarrow> []). (a, xs, f, c) \<leftarrow> cons] in
           \<lparr>e_name = PromotionLifted j n, e_src = p_parent p, e_dst = p_parent p, e_pattern = ev,
            e_guard = conj ([pre \<kappa>, loc g] @ gs @ cs),
            e_post = post \<kappa> \<sigma>,
            e_reads = d # [v. c \<leftarrow> cs, (k, v, _) \<leftarrow> names c, k = NPre], e_writes = (if keeps then [] else [d])\<rparr>) in
     \<lparr>g_local = ev, g_key = p_id_param p, g_dict = d, g_src = p_parent p, g_at = at\<rparr>)"

(* sync で組み合わせない辺を持ち上げる。持ち上げた辺は識別子 g_key に大局の値を受信し、キーと局所の値をそこから読む。 *)
definition lift_plain :: "gen_edge \<Rightarrow> edge" where
  "lift_plain g = (
     let w = RecvVar (g_key g); e = g_local g; \<kappa> = lift_key w e in
     (case lift_value (localize (g_dict g) \<kappa>) w e of
       (\<sigma>, gs) \<Rightarrow> (g_at g [] \<kappa> \<sigma> gs)\<lparr>e_pattern := lift_pattern (g_dict g) (g_key g) e\<rparr>))"

(* promote の状態 j の辞書に、局所の図 L の辺を持ち上げる前の形にする。cons は辞書の constrain である。 *)
definition lift_local :: "state_id \<Rightarrow> promote \<Rightarrow> (string \<times> (dict_name \<times> string) list \<times> constrain_form \<times> ist) list \<Rightarrow> local_ir \<Rightarrow> gen_edge list" where
  "lift_local j p cons L = (let d = p_dict p in
     [lift_one j p cons (ls_name s) (ls_pattern s) (ls_guard s)
        (\<lambda>k. Absent (PreVar d) k) (\<lambda>k \<sigma>. put_inst d k (ls_dst s) (substs \<sigma> (ls_post s))) False. s \<leftarrow> l_starts L]
   @ [lift_one j p cons (e_name e) (e_pattern e) (e_guard e)
        (\<lambda>k. AtLocal (PreVar d) k (e_src e)) (\<lambda>k \<sigma>. put_inst d k (e_dst e) (substs \<sigma> (e_post e)))
        (e_src e = e_dst e \<and> e_writes e = []). e \<leftarrow> l_edges L]
   @ [lift_one j p cons (le_name e) (le_pattern e) (le_guard e)
        (\<lambda>k. AtLocal (PreVar d) k (le_src e)) (\<lambda>k \<sigma>. remove_inst d k) False. e \<leftarrow> l_ends L])"

(* 局所の図の辺のイベントパターン。 *)
definition local_patterns :: "local_ir \<Rightarrow> event_pattern list" where
  "local_patterns L = map ls_pattern (l_starts L) @ map e_pattern (l_edges L) @ map le_pattern (l_ends L)"

(* sync：局所の図のイベントパターンを右から順に単一化する。結果は、イベントパターン、加えるガード、イベントパターンごとの受信変数の置き換えである。 *)
fun unify_all :: "event_pattern list \<Rightarrow> (event_pattern \<times> ist list \<times> (string \<times> ist) list list) option" where
  "unify_all [] = None"
| "unify_all [e] = Some (e, [], [[]])"
| "unify_all (e # es) = (case unify_all es of
     None \<Rightarrow> None
   | Some (u, gs, \<sigma>s) \<Rightarrow> (case unify e u of
       None \<Rightarrow> None
     | Some (u', gs', \<sigma>a, \<sigma>b) \<Rightarrow> Some (u', gs' @ map (substs \<sigma>b) gs, \<sigma>a # map (\<lambda>\<sigma>. then_substs \<sigma> \<sigma>b) \<sigma>s)))"

(* 値 w に Snd を i 回施した式。 *)
fun snds :: "nat \<Rightarrow> ist \<Rightarrow> ist" where
  "snds 0 w = w"
| "snds (Suc i) w = snds i (Snd w)"

(* sync (c, ds) に書いた順に辞書ごとに1本ずつ選んだ辺を、1本の辺にする。
   組み合わせた辺は、最初の辺の識別子 g_key、すなわち sync に書いた最初の辞書の promote の ID の引数名に大局の値を受信する。
   大局の値は、sync に書いた順のキーを外側から並べ、局所の値を最も内側に置いた入れ子の組 (k₁, (k₂, v)) であり、局所の値がなければ (k₁, k₂) である。
   i 番目の辺の局所の受信変数には、g_key の名前と i からなる接尾辞 _k_i（k は g_key の名前）を付け、辺どうしの識別子を分ける。
   接尾辞を付けた名前は k より長いので、k に等しくならない。
   局所の図のイベントパターンを単一化した結果の受信変数は、大局の値の最も内側の値に置き換わる。
   結果は、書き換える辞書と辺である。 *)
definition combine :: "sync \<Rightarrow> gen_edge list \<Rightarrow> (var_name list \<times> edge) option" where
  "combine s gs = (case s of (c, ds) \<Rightarrow>
     let n = length gs; q = g_key (hd gs); w = RecvVar q;
         xs = map (\<lambda>i. ''_'' @ q @ ''_'' @ digits i) [1..<Suc n];
         keys = [(if Suc i < n then Fst (snds i w) else lift_key (snds i w) (g_local g)). (i, g) \<leftarrow> zip [0..<n] gs];
         ks = zip (map g_dict gs) keys;
         es = [g_at g ks \<kappa> [(y, RecvVar (y @ x)). y \<leftarrow> recv_vars_of (g_local g)] []. (g, \<kappa>, x) \<leftarrow> zip gs (zip keys xs)] in
     (case unify_all [localize_pattern (g_dict g) \<kappa> (add_suffix_to_pattern_recv_vars x (g_local g)). (g, \<kappa>, x) \<leftarrow> zip gs (zip keys xs)] of
       None \<Rightarrow> None
     | Some (u, extra, \<sigma>s) \<Rightarrow> (case lift_value id (snds (n - 1) w) u of
       (\<tau>, lgs) \<Rightarrow> Some (map g_dict gs, \<lparr>e_name = PromotionSync (map e_name es), e_src = e_src (hd es), e_dst = e_dst (hd es),
         e_pattern = Recv c q,
         e_guard = conj ([substs (then_substs \<sigma> \<tau>) (e_guard e). (\<sigma>, e) \<leftarrow> zip \<sigma>s es] @ extra @ lgs),
         e_post = Conjoin [substs (then_substs \<sigma> \<tau>) (e_post e). (\<sigma>, e) \<leftarrow> zip \<sigma>s es],
         e_reads = concat (map e_reads es), e_writes = concat (map e_writes es)\<rparr>))))"

fun choices :: "'a list list \<Rightarrow> 'a list list" where
  "choices [] = [[]]"
| "choices (xs # xss) = [x # ys. x \<leftarrow> xs, ys \<leftarrow> choices xss]"

(* 組み合わせるのは、同じ親の状態の辺どうしである。 *)
definition apply_sync :: "(dict_name \<times> gen_edge list) list \<Rightarrow> sync \<Rightarrow> (var_name list \<times> edge) list" where
  "apply_sync gens s = (case s of (c, ds) \<Rightarrow>
     let per = [filter (\<lambda>g. pattern_name (g_local g) = Some c) (case map_of gens d of Some gs \<Rightarrow> gs | None \<Rightarrow> []). d \<leftarrow> ds] in
     concat [(case combine s gs of Some r \<Rightarrow> [r] | None \<Rightarrow> []).
               gs \<leftarrow> choices per, list_all (\<lambda>g. g_src g = g_src (hd gs)) gs])"

(* 親の状態の状態変数のうち、書き換える辞書でないものは変えない。 *)
definition finish :: "(state_id \<times> state) list \<Rightarrow> var_name list \<times> edge \<Rightarrow> edge" where
  "finish sts r = (case r of (ds, e) \<Rightarrow>
     let ks = map keep_var (filter (\<lambda>v. v \<notin> set ds) (state_vars sts (e_src e))) in
     e\<lparr>e_post := (case e_post e of Conjoin fs \<Rightarrow> Conjoin (fs @ ks) | f \<Rightarrow> Conjoin (f # ks))\<rparr>)"

(* 辞書の局所の図：その辞書の promote の状態のうち、局所の図をもつただ1つのものの、局所の内部表現。 *)
definition dict_ir :: "(state_id \<times> promote) list \<Rightarrow> dict_name \<Rightarrow> local_ir option" where
  "dict_ir ps d = (case concat [(case p_ir p of Some L \<Rightarrow> [L] | None \<Rightarrow> []). (i, p) \<leftarrow> ps, p_dict p = d] of
     [L] \<Rightarrow> Some L | ls \<Rightarrow> None)"

(* promote p と同じ親の状態で動くほかの辞書と、それを動かす promote の ID の引数名。 *)
definition other_keys :: "(state_id \<times> promote) list \<Rightarrow> promote \<Rightarrow> (dict_name \<times> string) list" where
  "other_keys ps p = [(p_dict q, p_id_param q). (j, q) \<leftarrow> ps, p_parent q = p_parent p, p_dict q \<noteq> p_dict p]"

(* 辞書の constrain：その辞書のすべての promote の状態に付けた constrain と、その promote の ID の引数名、ほかの辞書の ID の引数名。
   constrain は、注記を付けた promote の状態でなく辞書に掛かる。 *)
definition dict_constrains :: "(state_id \<times> promote) list \<Rightarrow> dict_name \<Rightarrow> (string \<times> (dict_name \<times> string) list \<times> constrain_form \<times> ist) list" where
  "dict_constrains ps d = concat [map (\<lambda>(f, g). (p_id_param p, other_keys ps p, f, g)) (p_constrains p). (i, p) \<leftarrow> ps, p_dict p = d]"

(* 辞書 d の constrain のガード g が、同時に動くほかの2つの辞書に共通の ID の引数名を参照する。その名前からは、どちらの辞書のキーを指すかが定まらない。
   d の ID の引数名 a は、ほかの辞書の引数名と同じでも、d のキーを指す。 *)
definition key_unclear :: "sync list \<Rightarrow> dict_name \<Rightarrow> string \<times> (dict_name \<times> string) list \<times> constrain_form \<times> ist \<Rightarrow> bool" where
  "key_unclear syncs d h = (case h of (a, xs, f, g) \<Rightarrow>
     let ys = concat [[x. (d', x) \<leftarrow> xs, d' \<in> set ds]. (c, ds) \<leftarrow> syncs, form_name f = Some c \<and> d \<in> set ds] in
     list_ex (\<lambda>(k, x, _). k = NRecv \<and> x \<notin> set (a # form_arg f) \<and> 1 < length (filter ((=) x) ys)) (names g))"

(* 辞書のキーの型：その辞書の promote の状態の ID の型。 *)
definition dict_key_ty :: "(state_id \<times> promote) list \<Rightarrow> dict_name \<Rightarrow> ty" where
  "dict_key_ty ps d = (case [p_id_type p. (i, p) \<leftarrow> ps, p_dict p = d] of t # ts \<Rightarrow> t | [] \<Rightarrow> TyName [])"

(* 局所の図のイベントパターン e を辞書 d に持ち上げたイベントパターンのチャネルと、その型（大局の値の型）。t はキーの型、cs は局所の図のチャネルである。
   局所のフィールドの型が V のとき、大局の値の型は tuple t V であり、局所のフィールドがないとき、大局の値の型は t である。 *)
fun lift_channel :: "dict_name \<Rightarrow> ty \<Rightarrow> (chan_name \<times> ty) list \<Rightarrow> event_pattern \<Rightarrow> (chan_name \<times> ty) list" where
  "lift_channel d t cs (Tau None) = [(d, t)]"
| "lift_channel d t cs (Tau (Some e)) = lift_channel d t cs e"
| "lift_channel d t cs e = (case pattern_name e of None \<Rightarrow> []
     | Some n \<Rightarrow> [(n, case map_of cs n of Some v \<Rightarrow> TyTuple t v | None \<Rightarrow> t)])"

(* 辞書 d の局所の図から持ち上げる辺のチャネル。in_sync が真を返す名前のイベントパターンは sync で組み合わせるので、ここに含めない。 *)
definition dict_channels :: "(state_id \<times> promote) list \<Rightarrow> (chan_name \<Rightarrow> bool) \<Rightarrow> dict_name \<Rightarrow> (chan_name \<times> ty) list" where
  "dict_channels ps in_sync d = (case dict_ir ps d of None \<Rightarrow> [] | Some L \<Rightarrow>
     remdups (concat [lift_channel d (dict_key_ty ps d) (l_channels L) ev.
                        ev \<leftarrow> local_patterns L, case pattern_name ev of Some c \<Rightarrow> \<not> in_sync c | None \<Rightarrow> True]))"

(* sync したイベントパターンのチャネル：sync に書いた順に、外側からキーの型と組にする。 *)
definition sync_channel :: "(state_id \<times> promote) list \<Rightarrow> sync \<Rightarrow> chan_name \<times> ty" where
  "sync_channel ps s = (case s of (c, ds) \<Rightarrow>
     let ks = map (dict_key_ty ps) ds;
         v = (case ds of d # _ \<Rightarrow> (case dict_ir ps d of Some L \<Rightarrow> map_of (l_channels L) c | None \<Rightarrow> None) | [] \<Rightarrow> None) in
     (c, case v of Some t \<Rightarrow> foldr TyTuple ks t | None \<Rightarrow> foldr TyTuple (butlast ks) (last ks)))"

(* sync が組み合わせる辺がないか、組み合わせた辺が意味をもたないときの理由。promote_one_level はそれを Err で返す。 *)
definition sync_error :: "(state_id \<times> promote) list \<Rightarrow> sync list \<Rightarrow> string option" where
  "sync_error ps syncs = (
     let dicts = remdups (map (p_dict \<circ> snd) ps);
         has = (\<lambda>d c. case dict_ir ps d of Some L \<Rightarrow> c \<in> set (concat (map (\<lambda>ev. case pattern_name ev of Some n \<Rightarrow> [n] | None \<Rightarrow> []) (local_patterns L))) | None \<Rightarrow> False);
         local_ty = (\<lambda>d c. case dict_ir ps d of Some L \<Rightarrow> map_of (l_channels L) c | None \<Rightarrow> None);
         parents = (\<lambda>d. [p_parent p. (i, p) \<leftarrow> ps, p_dict p = d]) in
     if list_ex (\<lambda>(c, ds). c = ''tau'') syncs then Some ''tau cannot be synced''
     else if list_ex (\<lambda>(c, ds). ds = []) syncs then Some ''a sync needs a dictionary''
     else if \<not> distinct (map fst syncs) then Some ''two syncs of one event''
     else if list_ex (\<lambda>(c, ds). \<not> distinct ds) syncs then Some ''a sync names one dictionary twice''
     else if list_ex (\<lambda>(c, ds). list_ex (\<lambda>d. d \<notin> set dicts) ds) syncs then Some ''a sync names an unknown dictionary''
     else if list_ex (\<lambda>(c, ds). list_ex (\<lambda>d. \<not> has d c) ds) syncs then Some ''a sync names an event a local diagram lacks''
     else if list_ex (\<lambda>(c, ds). \<not> (\<forall>d \<in> set ds. \<forall>d' \<in> set ds. local_ty d c = local_ty d' c)) syncs
       then Some ''channel type clash in a sync''
     else if list_ex (\<lambda>(c, ds). \<not> list_ex (\<lambda>j. \<forall>d \<in> set ds. j \<in> set (parents d)) (parents (hd ds))) syncs
       then Some ''the dictionaries of a sync never move in one state''
     else None)"

(* 入れ子の1段分の Promotion。promote は最も外側の段に、flatten は内側の段に、この関数を用いる。
   状態、チャネル、フィールドをもたないイベントパターン（元のイベントパターンを含む）の名前 pl、promote、sync を受けて、promote の状態を除いた状態、チャネル、生成した辺を返す。 *)
definition promote_one_level :: "(state_id \<times> state) list \<Rightarrow> (chan_name \<times> ty) list \<Rightarrow> chan_name list \<Rightarrow> (state_id \<times> promote) list \<Rightarrow> sync list
    \<Rightarrow> ((state_id \<times> state) list \<times> (chan_name \<times> ty) list \<times> edge list) result" where
  "promote_one_level sts chs pl ps syncs = (
     let dicts = remdups (map (p_dict \<circ> snd) ps);
         synced_by = (\<lambda>d c. \<exists>(c', ds) \<in> set syncs. c' = c \<and> d \<in> set ds);
         local_names = (\<lambda>L. map fst (l_channels L) @ concat (map (\<lambda>ev. case pattern_name (inner_pattern ev) of Some n \<Rightarrow> [n] | None \<Rightarrow> []) (local_patterns L))) in
     if list_ex (\<lambda>d. dict_ir ps d = None) dicts then Err ''a dictionary needs exactly one local diagram''
     else if list_ex (\<lambda>(i, p). list_ex (\<lambda>(j, q). p_dict q = p_dict p \<and> p_id_type q \<noteq> p_id_type p) ps) ps
       then Err ''the blocks of a dictionary disagree on the key type''
     else if list_ex (\<lambda>(i, p). list_ex (\<lambda>(j, q). p_dict q = p_dict p \<and> p_item_type q \<noteq> p_item_type p) ps) ps
       then Err ''the blocks of a dictionary disagree on the item type''
     else if list_ex (\<lambda>d. case dict_ir ps d of Some L \<Rightarrow> Tick \<in> set (local_patterns L) | None \<Rightarrow> False) dicts
       then Err ''a local diagram has no tick''
     else if list_ex (\<lambda>d. d \<in> fst ` set chs \<or> list_ex (\<lambda>d'. case dict_ir ps d' of Some L \<Rightarrow> d \<in> set (local_names L) | None \<Rightarrow> False) dicts) dicts
       then Err ''a dictionary and a channel share a name''
     else (case sync_error ps syncs of Some e \<Rightarrow> Err e | None \<Rightarrow>
     let chans = concat [dict_channels ps (synced_by d) d. d \<leftarrow> dicts] @ map (sync_channel ps) syncs in
     if list_ex (\<lambda>d. list_ex (\<lambda>(a, xs, f, g). \<not> list_ex (\<lambda>ev. constrain_guard id [] f g ev \<noteq> None)
                    (case dict_ir ps d of Some L \<Rightarrow> local_patterns L | None \<Rightarrow> [])) (dict_constrains ps d)) dicts
       then Err ''a constrain matches no edge''
     else if list_ex (\<lambda>d. list_ex (key_unclear syncs d) (dict_constrains ps d)) dicts
       then Err ''a constrain reads a key that two other dictionaries name alike''
     else if \<not> (\<forall>(c, t) \<in> set chans. \<forall>(c', t') \<in> set chans. c = c' \<longrightarrow> t = t')
       then Err ''channel type clash between promotions''
     else if \<not> channels_agree chs chans then Err ''channel type clash with the enclosing diagram''
     else if list_ex (\<lambda>n. n \<in> fst ` set chans) pl then Err ''an event and a channel share a name''
     else let
         gens = map (\<lambda>d. (d, concat [lift_local i p (dict_constrains ps d) L. (i, p) \<leftarrow> ps, p_dict p = d,
                                         L \<leftarrow> (case dict_ir ps d of Some L \<Rightarrow> [L] | None \<Rightarrow> [])])) dicts;
         plain = [([g_dict g], lift_plain g). (d, gs) \<leftarrow> gens, g \<leftarrow> gs,
                    case pattern_name (g_local g) of Some c \<Rightarrow> \<not> synced_by d c | None \<Rightarrow> True];
         combined = concat (map (apply_sync gens) syncs);
         es = map (finish sts) (plain @ combined) in
       if list_ex (\<lambda>e. captured (edge_state_vars sts e) (edge_names e)) es then Err ''a name is captured''
       else Ok (filter (\<lambda>(i, s). i \<notin> fst ` set ps) sts, merge_channels chs (remdups chans),
         map (avoid_capture sts) es)))"

definition with_ir :: "promote \<Rightarrow> local_ir option \<Rightarrow> promote" where
  "with_ir p L = Promote (p_parent p) (p_dict p) (p_id_param p) (p_id_type p) (p_item_type p) L (p_constrains p)"

lemma inner_smaller:
  "(i, p) \<in> set ps \<Longrightarrow> p_ir p = Some L \<Longrightarrow> size L < Suc (n + size_list (size_prod (\<lambda>x. 0) size) ps)"
proof -
  assume m: "(i, p) \<in> set ps" and l: "p_ir p = Some L"
  from l have "size L < size p" by (cases p) auto
  also have "size p \<le> size_prod (\<lambda>x. 0) size (i, p)" by simp
  also from m have "\<dots> \<le> size_list (size_prod (\<lambda>x. 0) size) ps" by (rule size_list_estimation') simp
  finally show ?thesis by simp
qed

(* 入れ子の Promotion：内側の局所の図から順に持ち上げ、promote と sync をもたない局所の図にする。
   内側の Promotion が Err を返すとき、最初の Err を返す。 *)
function (sequential) flatten :: "local_ir \<Rightarrow> local_ir result" where
  "flatten (Local sts chs ss es ts ps sy) = (
     let inner = map (\<lambda>(i, p). (i, p, map_option flatten (p_ir p))) ps in
     (case [e. (i, p, Some (Err e)) \<leftarrow> inner] of e # _ \<Rightarrow> Err e | [] \<Rightarrow>
     let ps' = map (\<lambda>(i, p, r). (i, with_ir p (case r of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None))) inner in
     (case promote_one_level sts chs (names_of (map inner_pattern (local_patterns (Local sts chs ss es ts ps sy)))) ps' sy of
       Err e \<Rightarrow> Err e
     | Ok (sts', chs', es') \<Rightarrow> Ok (Local sts' chs' ss (es @ es') ts [] []))))"
  by pat_completeness auto
termination
  by (relation "measure size") (auto intro: inner_smaller)

(* 1つの図の中で同じ名前の辞書は、複数の状態で動かす1つの辞書である。 *)
definition promote :: "ir \<Rightarrow> ir result" where
  "promote m = (
     let ps = ir_promotes m;
         inner = map (\<lambda>(i, p). (i, p, map_option flatten (p_ir p))) ps in
     (case [e. (i, p, Some (Err e)) \<leftarrow> inner] of e # _ \<Rightarrow> Err e | [] \<Rightarrow>
     let ps' = map (\<lambda>(i, p, r). (i, with_ir p (case r of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None))) inner in
     (case promote_one_level (ir_states m) (ir_channels m) (event_names m) ps' (ir_syncs m) of
       Err e \<Rightarrow> Err e
     | Ok (sts, chs, es) \<Rightarrow> Ok (m\<lparr>ir_states := sts, ir_channels := chs, ir_edges := ir_edges m @ es,
                                   ir_promotes := [], ir_syncs := []\<rparr>))))"

section \<open>値の型\<close>

(* イベントパターンのリテラルと送る値の式 v を、f が、そのチャネルの型（chs にチャネルがないとき None）と v から作る式に置き換える。 *)
fun map_values :: "(ty option \<Rightarrow> 't \<Rightarrow> 't) \<Rightarrow> (chan_name \<times> ty) list \<Rightarrow> 't event_pattern_t \<Rightarrow> 't event_pattern_t" where
  "map_values f chs (Tau (Some e)) = Tau (Some (map_values f chs e))"
| "map_values f chs (Chan c l) = Chan c (f (map_of chs c) l)"
| "map_values f chs (Send c v) = Send c (f (map_of chs c) v)"
| "map_values f chs e = e"

function map_local_values :: "(ty option \<Rightarrow> ist \<Rightarrow> ist) \<Rightarrow> local_ir \<Rightarrow> local_ir" where
  "map_local_values f (Local sts chs ss es ts ps sy) = Local sts chs
     (map (\<lambda>s. s\<lparr>ls_pattern := map_values f chs (ls_pattern s)\<rparr>) ss) (map (\<lambda>e. e\<lparr>e_pattern := map_values f chs (e_pattern e)\<rparr>) es)
     (map (\<lambda>t. t\<lparr>le_pattern := map_values f chs (le_pattern t)\<rparr>) ts)
     (map (\<lambda>(i, p). (i, with_ir p (map_option (map_local_values f) (p_ir p)))) ps) sy"
  by pat_completeness auto
termination
  by (relation "measure (size \<circ> snd)") (auto intro: inner_smaller)

definition map_ir_values :: "(ty option \<Rightarrow> ist \<Rightarrow> ist) \<Rightarrow> ir \<Rightarrow> ir" where
  "map_ir_values f M = M\<lparr>ir_edges := map (\<lambda>e. e\<lparr>e_pattern := map_values f (ir_channels M) (e_pattern e)\<rparr>) (ir_edges M),
     ir_promotes := map (\<lambda>(i, p). (i, with_ir p (map_option (map_local_values f) (p_ir p)))) (ir_promotes M)\<rparr>"

(* 辺のイベントパターンのリテラルと送る値の式に、チャネルの型を添えた内部表現。 *)
definition typed_values :: "ir \<Rightarrow> ir" where
  "typed_values = map_ir_values (\<lambda>T v. case T of Some t \<Rightarrow> Typed v t | None \<Rightarrow> v)"

(* 辺のイベントパターンのリテラルと送る値の式から、最も外側の型を除いた内部表現。 *)
definition bare_values :: "ir \<Rightarrow> ir" where
  "bare_values = map_ir_values (\<lambda>_ v. case v of Typed e t \<Rightarrow> e | _ \<Rightarrow> v)"

(* 演算のコマンドが、parse の返した内部表現 ms から、render に渡す内部表現を作る関数。
   f は、リテラルと送る値の式にチャネルの型を添えた内部表現を受ける。
   したがって、f が受信変数をほかの辺の値の式に置き換えたガードと事後条件は、その値の型をもつ。
   出力のイベントパターンの型を除くのは、次の演算のコマンドがもう一度型を添えるからである。 *)
definition typed_command :: "(ir list \<Rightarrow> ir result) \<Rightarrow> ir list \<Rightarrow> ir result" where
  "typed_command f ms = (case f (map typed_values ms) of Ok m \<Rightarrow> Ok (bare_values m) | Err e \<Rightarrow> Err e)"

end
