theory IR_Ops_Spec imports IR_Spec begin

(* 演算の仕様は関数そのものである。
   事前条件は真であり、事後条件は決定的で「出力はこの関数の値に等しい」である。
   関数の値の辺は、辺の一時的な ID の代わりに辺の名前をもつ。
   前提を満たさない引数をどう扱うかは、名前と型で区別する。
   result を返す関数は、前提を検査し、満たさないとき Err を返す。
   名前が _error で終わる関数は、検査だけをして、誤りの理由を返す。
   名前が _unsafe で終わる関数は、result を返す同名の関数から検査を除いたものである。
   ほかの関数が検査しない前提は、注釈に「前提：」として書く。 *)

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

(* 受信変数を、\<sigma> がその名前に与える IST に同時に置き換える。 *)
definition subst_recv_vars :: "(string \<times> ist) list \<Rightarrow> ist \<Rightarrow> ist" where
  "subst_recv_vars \<sigma> = map_ident (\<lambda>i. case i of RecvVar m \<Rightarrow> (case map_of \<sigma> m of Some t \<Rightarrow> t | None \<Rightarrow> i) | _ \<Rightarrow> i)"

(* 置き換え \<sigma> の後に置き換え \<tau> を施す置き換え。 *)
definition compose_substs :: "(string \<times> ist) list \<Rightarrow> (string \<times> ist) list \<Rightarrow> (string \<times> ist) list" where
  "compose_substs \<sigma> \<tau> = map (\<lambda>(n, t). (n, subst_recv_vars \<tau> t)) \<sigma> @ \<tau>"

(* イベントパターンの中の式の受信変数を置き換える。受信する識別子は変えない。 *)
definition subst_recv_vars_in_pattern :: "(string \<times> ist) list \<Rightarrow> event_pattern \<Rightarrow> event_pattern" where
  "subst_recv_vars_in_pattern \<sigma> = map_pattern (subst_recv_vars \<sigma>) id"

(* イベントパターンの中の式の状態変数と受信変数、および受信する識別子に接尾辞を付ける。 *)
definition add_suffix_to_pattern :: "string \<Rightarrow> event_pattern \<Rightarrow> event_pattern" where
  "add_suffix_to_pattern x = map_pattern (add_suffix x) (\<lambda>n. n @ x)"

(* イベントパターンの中の式の受信変数と、受信する識別子に接尾辞を付ける。式の状態変数は変えない。 *)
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

(* 状態の一覧 sts で、状態 ID i の状態がもつ状態変数の名前。sts に i がないとき、空のリストを返す。 *)
definition state_vars :: "(state_id \<times> state) list \<Rightarrow> state_id \<Rightarrow> var_name list" where
  "state_vars sts i = (case map_of sts i of Some st \<Rightarrow> map fst (st_vars st) | None \<Rightarrow> [])"

(* 辺のヒントの状態変数の名前に接尾辞を付ける。 *)
definition add_suffix_to_hint :: "string \<Rightarrow> var_name list \<Rightarrow> var_name list" where
  "add_suffix_to_hint x h = map (\<lambda>v. v @ x) h"

(* 値 w に Snd を i 回施した式。 *)
fun iterate_snd :: "nat \<Rightarrow> ist \<Rightarrow> ist" where
  "iterate_snd 0 w = w"
| "iterate_snd (Suc i) w = iterate_snd i (Snd w)"

section \<open>イベントパターン\<close>

(* イベントパターンの名前：同期の判定に使う。tau と \<checkmark> は名前をもたない。 *)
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

(* tau の元のイベントパターンをたどった、イベントパターンの中身。 *)
fun inner_pattern :: "event_pattern \<Rightarrow> event_pattern" where
  "inner_pattern (Tau (Some e)) = inner_pattern e"
| "inner_pattern e = e"

(* 同期する2つのイベントパターンの単一化。結果は、イベントパターン、加えるガード、左右の受信変数の置き換えである。
   2つのイベントパターンの名前が異なるとき、またはフィールドの有無が異なるとき、None を返す。
   前提：2つのイベントパターンが受信する識別子は互いに異なる（呼び出す側が接尾辞で分ける）。 *)
fun unify_patterns :: "event_pattern \<Rightarrow> event_pattern \<Rightarrow> (event_pattern \<times> ist list \<times> (string \<times> ist) list \<times> (string \<times> ist) list) option" where
  "unify_patterns (EvName a) (EvName b) = (if a = b then Some (EvName a, [], [], []) else None)"
| "unify_patterns (Chan c l) (Chan d m) = (if c = d then Some (Chan c l, [Equal l m], [], []) else None)"
| "unify_patterns (Chan c l) (Send d v) = (if c = d then Some (Chan c l, [Equal l v], [], []) else None)"
| "unify_patterns (Send c v) (Chan d l) = (if c = d then Some (Chan d l, [Equal v l], [], []) else None)"
| "unify_patterns (Send c v) (Send d w) = (if c = d then Some (Send c v, [Equal v w], [], []) else None)"
| "unify_patterns (Recv c x) (Chan d l) = (if c = d then Some (Chan d l, [], [(x, l)], []) else None)"
| "unify_patterns (Chan c l) (Recv d y) = (if c = d then Some (Chan c l, [], [], [(y, l)])  else None)"
| "unify_patterns (Recv c x) (Send d v) = (if c = d then Some (Send d v, [], [(x, v)], []) else None)"
| "unify_patterns (Send c v) (Recv d y) = (if c = d then Some (Send c v, [], [], [(y, v)]) else None)"
| "unify_patterns (Recv c x) (Recv d y) = (if c = d then Some (Recv c x, [], [], [(y, RecvVar x)]) else None)"
| "unify_patterns _ _ = None"

(* sync：局所の図のイベントパターンを右から順に単一化する。結果は、イベントパターン、加えるガード、イベントパターンごとの受信変数の置き換えである。
   リストが空のときと、どれかの単一化が None を返すときは、None を返す。
   前提：イベントパターンが受信する識別子は互いに異なる。 *)
fun unify_all_patterns :: "event_pattern list \<Rightarrow> (event_pattern \<times> ist list \<times> (string \<times> ist) list list) option" where
  "unify_all_patterns [] = None"
| "unify_all_patterns [e] = Some (e, [], [[]])"
| "unify_all_patterns (e # es) = (case unify_all_patterns es of
     None \<Rightarrow> None
   | Some (u, gs, \<sigma>s) \<Rightarrow> (case unify_patterns e u of
       None \<Rightarrow> None
     | Some (u', gs', \<sigma>a, \<sigma>b) \<Rightarrow> Some (u', gs' @ map (subst_recv_vars \<sigma>b) gs, \<sigma>a # map (\<lambda>\<sigma>. compose_substs \<sigma> \<sigma>b) \<sigma>s)))"

section \<open>図のチャネルとイベントの名前\<close>

(* 同じ名前のチャネルの型が等しいとき真：並行合成と Promotion は、偽のとき Err を返す。 *)
definition common_channels_have_same_type :: "(chan_name \<times> ty) list \<Rightarrow> (chan_name \<times> ty) list \<Rightarrow> bool" where
  "common_channels_have_same_type cs ds \<longleftrightarrow> (\<forall>(c, t) \<in> set cs. \<forall>(d, u) \<in> set ds. c = d \<longrightarrow> t = u)"

(* チャネルの一覧 cs に、ds のチャネルのうち cs にない名前のものを加えた一覧。
   前提：common_channels_have_same_type cs ds。前提を満たさないとき、同じ名前のチャネルの ds での型は失われる。 *)
definition merge_channels :: "(chan_name \<times> ty) list \<Rightarrow> (chan_name \<times> ty) list \<Rightarrow> (chan_name \<times> ty) list" where
  "merge_channels cs ds = cs @ filter (\<lambda>(d, _). d \<notin> fst ` set cs) ds"

(* イベントパターンのうち、フィールドをもたないイベントパターンの名前。 *)
definition fieldless_names :: "event_pattern list \<Rightarrow> chan_name list" where
  "fieldless_names evs = concat (map (\<lambda>ev. case ev of EvName n \<Rightarrow> [n] | _ \<Rightarrow> []) evs)"

(* 図の辺のイベントパターンのうち、フィールドをもたないイベントパターンの名前。隠蔽したイベントパターンの名前は含まない。 *)
definition unhidden_fieldless_names :: "ir \<Rightarrow> chan_name list" where
  "unhidden_fieldless_names m = fieldless_names (map e_pattern (ir_edges m))"

(* 図の辺のイベントパターンと、隠蔽したイベントパターンの元のイベントパターンのうち、フィールドをもたないイベントパターンの名前。 *)
definition original_fieldless_names :: "ir \<Rightarrow> chan_name list" where
  "original_fieldless_names m = fieldless_names (map (inner_pattern \<circ> e_pattern) (ir_edges m))"

(* 同期集合と隠蔽集合の名前を照合する、図の名前：フィールドをもたないイベントパターンの名前と、チャネルの名前。 *)
definition fieldless_and_channel_names :: "ir \<Rightarrow> chan_name list" where
  "fieldless_and_channel_names m = unhidden_fieldless_names m @ map fst (ir_channels m)"

section \<open>名前の捕獲\<close>

(* IST に現れる名前の種類：受信変数、事前の状態変数、事後の状態変数、定数、束縛変数。 *)
datatype name_kind = NRecv | NPre | NPost | NConst | NBound

(* IST に現れる名前の、種類と、名前と、それを囲む式が同じ名前の束縛変数をもつか否か。
   3つ目が真の名前を render が書くと、書いた名前は、囲む式の束縛変数を指しうる。 *)
fun names_in_ist :: "ist \<Rightarrow> (name_kind \<times> string \<times> bool) list"
  and names_in_part :: "string list \<Rightarrow> part \<Rightarrow> (name_kind \<times> string \<times> bool) list" where
  "names_in_ist (Opaque ps) = concat (map (names_in_part (concat (map (\<lambda>p. case p of BoundText t n \<Rightarrow> [n] | _ \<Rightarrow> []) ps))) ps)"
| "names_in_ist (Conj gs) = concat (map names_in_ist gs)"
| "names_in_ist (RecvVar n) = [(NRecv, n, False)]"
| "names_in_ist (PreVar n) = [(NPre, n, False)]"
| "names_in_ist (PostVar n) = [(NPost, n, False)]"
| "names_in_ist (Member e m) = names_in_ist e"
| "names_in_ist (Subscript e i) = names_in_ist e @ names_in_ist i"
| "names_in_ist (Fst e) = names_in_ist e"
| "names_in_ist (Snd e) = names_in_ist e"
| "names_in_ist (Tuple a b) = names_in_ist a @ names_in_ist b"
| "names_in_ist (Typed e t) = names_in_ist e"
| "names_in_ist (AtLocal d k s) = names_in_ist d @ names_in_ist k"
| "names_in_ist (Equal a b) = names_in_ist a @ names_in_ist b"
| "names_in_ist (Implies a b) = names_in_ist a @ names_in_ist b"
| "names_in_ist (Absent d k) = names_in_ist d @ names_in_ist k"
| "names_in_ist (Conjoin ps) = concat (map names_in_ist ps)"
| "names_in_ist (RenameVars p m) = names_in_ist p"
| "names_in_ist (KeepVars v a b) = names_in_ist a @ names_in_ist b"
| "names_in_ist (PutVars d a b k s p) = names_in_ist a @ names_in_ist b @ names_in_ist k @ names_in_ist p"
| "names_in_ist (RemoveVars d a b k) = names_in_ist a @ names_in_ist b @ names_in_ist k"
| "names_in_part B (Text s) = []"
| "names_in_part B (ConstText t n) = [(NConst, n, False)]"
| "names_in_part B (BoundText t n) = [(NBound, n, False)]"
| "names_in_part B (Sub e) = map (\<lambda>(k, n, c). (k, n, c \<or> n \<in> set B)) (names_in_ist e)"

(* 組み込み関数の名前。 *)
definition builtin_names :: "string list" where
  "builtin_names = [''fst'', ''snd'', ''tuple'', ''atlocal'', ''eq'', ''implies'', ''absent'',
                    ''conjoin'', ''renamevars'', ''keepvars'', ''putvars'', ''removevars'']"

(* 状態変数 vs を読める場所の式に現れる名前 us に、改名できない名前どうしの捕獲があるとき真：
   状態変数か定数が束縛変数に捕獲されるか、定数か組み込み関数が状態変数に捕獲される。 *)
definition unavoidable_capture :: "var_name list \<Rightarrow> (name_kind \<times> string \<times> bool) list \<Rightarrow> bool" where
  "unavoidable_capture vs us \<longleftrightarrow> list_ex (\<lambda>(k, n, c). k \<noteq> NRecv \<and> c \<or> k = NConst \<and> n \<in> set vs) us \<or> list_ex (\<lambda>v. v \<in> set builtin_names) vs"

(* 辺のガード・事後条件・イベントパターンのフィールドの式に現れる名前。 *)
definition names_in_edge :: "edge \<Rightarrow> (name_kind \<times> string \<times> bool) list" where
  "names_in_edge e = names_in_ist (e_guard e) @ names_in_ist (e_post e) @ (case pattern_field (inner_pattern (e_pattern e)) of Some v \<Rightarrow> names_in_ist v | None \<Rightarrow> [])"

(* 辺の式が読める状態変数の名前：辺の遷移元の状態の状態変数と、遷移先の状態の状態変数。受信変数は含まない。 *)
definition edge_state_vars :: "(state_id \<times> state) list \<Rightarrow> edge \<Rightarrow> var_name list" where
  "edge_state_vars sts e = state_vars sts (e_src e) @ state_vars sts (e_dst e)"

(* used にない名前：x_1, x_2, \<dots> のうち最初のもの。候補は used の長さより1つ多いので、必ず見つかる。 *)
definition fresh_name :: "string list \<Rightarrow> string \<Rightarrow> string" where
  "fresh_name used x = hd (filter (\<lambda>y. y \<notin> set used) (map (\<lambda>i. x @ ''_'' @ digits i) [1..<length used + 2]))"

(* 辺の受信変数が、定数か組み込み関数か事前の状態変数を捕獲するか、束縛変数に捕獲されるとき、受信変数を、辺で使われていない名前に改める。
   前提：unavoidable_capture (edge_state_vars sts e) (names_in_edge e) が偽である。前提を満たさないとき、結果の辺に名前の捕獲が残る。
   受信変数だけを改めるのは、受信変数の有効範囲が1本の辺に限られるからである。状態変数の名前はほかの辺の式も使い、定数の名前は DEFS が定めるので、
   それらだけが関わる捕獲（例：並行合成が状態変数 n に接尾辞を付けた n_1 と、定数 n_1）は、改めずに unavoidable_capture で見つけ、並行合成と Promotion が Err を返す。 *)
definition avoid_recv_var_capture :: "(state_id \<times> state) list \<Rightarrow> edge \<Rightarrow> edge" where
  "avoid_recv_var_capture sts e = (case recv_vars_of (e_pattern e) of [] \<Rightarrow> e | x # _ \<Rightarrow>
     let us = names_in_edge e in
     if x \<notin> set builtin_names \<and> \<not> list_ex (\<lambda>(k, n, c). n = x \<and> (k = NConst \<or> k = NPre \<or> c)) us then e
     else let y = fresh_name (builtin_names @ map (\<lambda>(k, n, c). n) us @ edge_state_vars sts e) x;
              s = subst_recv_vars [(x, RecvVar y)] in
       e\<lparr>e_pattern := map_pattern s (\<lambda>_. y) (e_pattern e), e_guard := s (e_guard e), e_post := s (e_post e)\<rparr>)"

section \<open>並行合成\<close>

(* 状態 ID の _ を _u に置き換える。結果は __ を含まない。 *)
fun parallel_escape_state_id :: "string \<Rightarrow> string" where
  "parallel_escape_state_id [] = []"
| "parallel_escape_state_id (c # s) = (if c = CHR ''_'' then CHR ''_'' # CHR ''u'' # parallel_escape_state_id s else c # parallel_escape_state_id s)"

(* 2つの状態 ID から、積の状態の状態 ID を作る。__ は2つの ID の区切りにだけ現れるので、異なる組からは異なる ID ができる。 *)
definition parallel_state_id :: "string \<Rightarrow> string \<Rightarrow> string" where
  "parallel_state_id a b = parallel_escape_state_id a @ ''__'' @ parallel_escape_state_id b"

(* 積の状態：左の状態の状態変数に接尾辞 _1 を、右の状態の状態変数に接尾辞 _2 を付けて並べた状態変数をもつ。 *)
definition parallel_state :: "state \<Rightarrow> state \<Rightarrow> state" where
  "parallel_state a b = \<lparr>st_name = ''('' @ st_name a @ '', '' @ st_name b @ '')'', st_parent = None,
     st_vars = map (\<lambda>(v, t). (v @ ''_1'', t)) (st_vars a) @ map (\<lambda>(v, t). (v @ ''_2'', t)) (st_vars b)\<rparr>"

(* 並行合成の一方の図の事後条件：識別子に接尾辞 x を付け、事後状態の状態変数 vs を積の状態の状態変数に改名する。 *)
definition parallel_operand_post :: "string \<Rightarrow> var_name list \<Rightarrow> ist \<Rightarrow> ist" where
  "parallel_operand_post x vs p = RenameVars (add_suffix x p) [(v, v @ x). v \<leftarrow> vs]"

(* 同期する左の辺 a と右の辺 b から作る、積の図の辺。sl と sr は左右の図の状態である。
   2本の辺のイベントパターンを単一化できないとき、None を返す。 *)
definition parallel_sync_edge :: "(state_id \<times> state) list \<Rightarrow> (state_id \<times> state) list \<Rightarrow> edge \<Rightarrow> edge \<Rightarrow> edge option" where
  "parallel_sync_edge sl sr a b = (case unify_patterns (add_suffix_to_pattern ''_1'' (e_pattern a)) (add_suffix_to_pattern ''_2'' (e_pattern b)) of
     None \<Rightarrow> None
   | Some (ev, extra, \<sigma>a, \<sigma>b) \<Rightarrow> Some \<lparr>e_name = GeneralisedParallelSync (e_name a) (e_name b),
       e_src = parallel_state_id (e_src a) (e_src b), e_dst = parallel_state_id (e_dst a) (e_dst b), e_pattern = ev,
       e_guard = Conj ([subst_recv_vars \<sigma>a (add_suffix ''_1'' (e_guard a)), subst_recv_vars \<sigma>b (add_suffix ''_2'' (e_guard b))] @ extra),
       e_post = Conjoin [subst_recv_vars \<sigma>a (parallel_operand_post ''_1'' (state_vars sl (e_dst a)) (e_post a)),
                         subst_recv_vars \<sigma>b (parallel_operand_post ''_2'' (state_vars sr (e_dst b)) (e_post b))],
       e_reads = add_suffix_to_hint ''_1'' (e_reads a) @ add_suffix_to_hint ''_2'' (e_reads b),
       e_writes = add_suffix_to_hint ''_1'' (e_writes a) @ add_suffix_to_hint ''_2'' (e_writes b)\<rparr>)"

(* 右の図が状態 r にあるときに、同期しない左の辺 a が動く、積の図の辺。右の図の状態と状態変数は変えない。sl は左の図の状態である。 *)
definition parallel_left_edge :: "(state_id \<times> state) list \<Rightarrow> edge \<Rightarrow> state_id \<times> state \<Rightarrow> edge" where
  "parallel_left_edge sl a r = \<lparr>e_name = GeneralisedParallelLeft (e_name a) (fst r),
       e_src = parallel_state_id (e_src a) (fst r), e_dst = parallel_state_id (e_dst a) (fst r),
       e_pattern = add_suffix_to_pattern ''_1'' (e_pattern a),
       e_guard = add_suffix ''_1'' (e_guard a),
       e_post = Conjoin (parallel_operand_post ''_1'' (state_vars sl (e_dst a)) (e_post a) # map (\<lambda>(v, _). keep_var (v @ ''_2'')) (st_vars (snd r))),
       e_reads = add_suffix_to_hint ''_1'' (e_reads a), e_writes = add_suffix_to_hint ''_1'' (e_writes a)\<rparr>"

(* 左の図が状態 l にあるときに、同期しない右の辺 b が動く、積の図の辺。左の図の状態と状態変数は変えない。sr は右の図の状態である。 *)
definition parallel_right_edge :: "(state_id \<times> state) list \<Rightarrow> state_id \<times> state \<Rightarrow> edge \<Rightarrow> edge" where
  "parallel_right_edge sr l b = \<lparr>e_name = GeneralisedParallelRight (fst l) (e_name b),
       e_src = parallel_state_id (fst l) (e_src b), e_dst = parallel_state_id (fst l) (e_dst b),
       e_pattern = add_suffix_to_pattern ''_2'' (e_pattern b),
       e_guard = add_suffix ''_2'' (e_guard b),
       e_post = Conjoin (map (\<lambda>(v, _). keep_var (v @ ''_1'')) (st_vars (snd l)) @ [parallel_operand_post ''_2'' (state_vars sr (e_dst b)) (e_post b)]),
       e_reads = add_suffix_to_hint ''_2'' (e_reads b), e_writes = add_suffix_to_hint ''_2'' (e_writes b)\<rparr>"

(* 辺 e のイベントパターンの名前が、同期集合 S にあるとき真。 *)
definition parallel_synced :: "chan_name list \<Rightarrow> edge \<Rightarrow> bool" where
  "parallel_synced S e \<longleftrightarrow> (case pattern_name (e_pattern e) of Some n \<Rightarrow> n \<in> set S | None \<Rightarrow> False)"

(* 一方の図のフィールドをもたないイベントパターン（元のイベントパターンを含む）と、他方の図のチャネルとが、名前を共有するとき真。
   同期するか否かによらない。合成した図で、1つの名前がイベントパターンとチャネルの両方を指すからである。 *)
definition parallel_names_clash :: "ir \<Rightarrow> ir \<Rightarrow> bool" where
  "parallel_names_clash L R \<longleftrightarrow> (\<exists>n \<in> set (original_fieldless_names L). n \<in> fst ` set (ir_channels R)) \<or>
                         (\<exists>n \<in> set (original_fieldless_names R). n \<in> fst ` set (ir_channels L))"

(* parallel の検査をせず、名前の捕獲も避けずに作る、2つの図の並行合成。
   前提：parallel S L R が Err を返さない。
   前提を満たさないときも図を返すが、その図は並行合成として正しいとは限らない。たとえば、同期するイベントパターンの組を単一化できないとき、その組の辺を除いた図を返す。 *)
definition parallel_unsafe :: "chan_name list \<Rightarrow> ir \<Rightarrow> ir \<Rightarrow> ir" where
  "parallel_unsafe S L R = \<lparr>ir_states = [(parallel_state_id (fst a) (fst b), parallel_state (snd a) (snd b)). a \<leftarrow> ir_states L, b \<leftarrow> ir_states R],
    ir_channels = merge_channels (ir_channels L) (ir_channels R),
    ir_start = \<lparr>s_name = GeneralisedParallelSync (s_name (ir_start L)) (s_name (ir_start R)),
      s_dst = parallel_state_id (s_dst (ir_start L)) (s_dst (ir_start R)),
      s_post = Conjoin [parallel_operand_post ''_1'' (state_vars (ir_states L) (s_dst (ir_start L))) (s_post (ir_start L)),
                        parallel_operand_post ''_2'' (state_vars (ir_states R) (s_dst (ir_start R))) (s_post (ir_start R))]\<rparr>,
    ir_edges = [e. a \<leftarrow> ir_edges L, b \<leftarrow> ir_edges R, parallel_synced S a, parallel_synced S b, e \<leftarrow> (case parallel_sync_edge (ir_states L) (ir_states R) a b of Some e \<Rightarrow> [e] | None \<Rightarrow> [])]
      @ [parallel_left_edge (ir_states L) a r. a \<leftarrow> ir_edges L, \<not> parallel_synced S a, r \<leftarrow> ir_states R]
      @ [parallel_right_edge (ir_states R) l b. l \<leftarrow> ir_states L, b \<leftarrow> ir_edges R, \<not> parallel_synced S b],
    ir_ends = [\<lparr>t_name = GeneralisedParallelSync (t_name a) (t_name b), t_src = parallel_state_id (t_src a) (t_src b)\<rparr>. a \<leftarrow> ir_ends L, b \<leftarrow> ir_ends R],
    ir_promotes = [],
    ir_syncs = ir_syncs L @ ir_syncs R\<rparr>"

(* 2つの図の並行合成。S は同期集合である。合成できない2つの図には、その理由を Err で返す。 *)
definition parallel :: "chan_name list \<Rightarrow> ir \<Rightarrow> ir \<Rightarrow> ir result" where
  "parallel S L R = (
     let P = parallel_unsafe S L R in
     if ir_promotes L \<noteq> [] \<or> ir_promotes R \<noteq> [] then Err ''Promotion before parallel composition''
     else if \<not> common_channels_have_same_type (ir_channels L) (ir_channels R) then Err ''channel type mismatch''
     else if parallel_names_clash L R then Err ''an event and a channel share a name''
     else if (\<exists>a \<in> set (ir_edges L). \<exists>b \<in> set (ir_edges R). parallel_synced S a \<and> parallel_synced S b \<and>
                pattern_name (e_pattern a) = pattern_name (e_pattern b) \<and> unify_patterns (e_pattern a) (e_pattern b) = None)
       then Err ''an event and a channel share a name''
     else if unavoidable_capture (state_vars (ir_states P) (s_dst (ir_start P))) (names_in_ist (s_post (ir_start P))) \<or>
             list_ex (\<lambda>e. unavoidable_capture (edge_state_vars (ir_states P) e) (names_in_edge e)) (ir_edges P)
       then Err ''a name is captured''
     else Ok (P\<lparr>ir_edges := map (avoid_recv_var_capture (ir_states P)) (ir_edges P)\<rparr>))"

(* 図 m に、リスト rs の図を左から順に、同じ同期集合 S で並行合成する。途中の並行合成が Err を返すとき、最初の Err を返す。
   同期集合の名前がどの図にもないことは検査しない（parallel_all が検査する）。 *)
fun parallel_fold :: "chan_name list \<Rightarrow> ir \<Rightarrow> ir list \<Rightarrow> ir result" where
  "parallel_fold S m [] = Ok m"
| "parallel_fold S m (r # rs) = (case parallel S m r of Ok m' \<Rightarrow> parallel_fold S m' rs | Err e \<Rightarrow> Err e)"

(* 1つ以上の図の並行合成。
   同期集合のどれかの名前が、どの図の fieldless_and_channel_names にもないとき、Err を返す。並行合成の途中の2つの図が、その名前をもたなくてもよい。 *)
definition parallel_all :: "chan_name list \<Rightarrow> ir \<Rightarrow> ir list \<Rightarrow> ir result" where
  "parallel_all S m rs = (if list_ex (\<lambda>n. \<not> list_ex (\<lambda>x. n \<in> set (fieldless_and_channel_names x)) (m # rs)) S
     then Err ''a synced name is neither an event nor a channel'' else parallel_fold S m rs)"

section \<open>隠蔽\<close>

(* 名前が隠蔽集合 H にあるイベントパターンを、それを元のイベントパターンにもつ tau に替える。ほかのイベントパターンは変えない。 *)
definition hide_pattern :: "chan_name list \<Rightarrow> event_pattern \<Rightarrow> event_pattern" where
  "hide_pattern H e = (case pattern_name e of Some n \<Rightarrow> if n \<in> set H then Tau (Some e) else e | None \<Rightarrow> e)"

(* 図の隠蔽：名前が H にある辺のイベントパターンを隠す。隠蔽できないときは、その理由を Err で返す。 *)
definition hide :: "chan_name list \<Rightarrow> ir \<Rightarrow> ir result" where
  "hide H m = (if ir_promotes m \<noteq> [] then Err ''Promotion before hiding''
     else if \<not> list_all (\<lambda>n. n \<in> set (fieldless_and_channel_names m)) H then Err ''a hidden name is neither an event nor a channel''
     else Ok (m\<lparr>ir_edges := map (\<lambda>e. e\<lparr>e_pattern := hide_pattern H (e_pattern e)\<rparr>) (ir_edges m)\<rparr>))"

section \<open>改名\<close>

(* 改名の新しい名前にできる文字列：図の構文の name であり、予約した名前 tau と tick でないもの。 *)
definition rename_valid_name :: "string \<Rightarrow> bool" where
  "rename_valid_name n \<longleftrightarrow> (let letters = ''abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ_'' in
     n \<noteq> [] \<and> hd n \<in> set letters \<and> set n \<subseteq> set (letters @ ''0123456789'') \<and> n \<notin> set [''tau'', ''tick''])"

(* 古い名前と新しい名前の組のリスト R による、名前 n の新しい名前。R が古い名前としてもたない名前は変わらない。 *)
definition rename_name :: "(chan_name \<times> chan_name) list \<Rightarrow> chan_name \<Rightarrow> chan_name" where
  "rename_name R n = (case map_of R n of Some n' \<Rightarrow> n' | None \<Rightarrow> n)"

(* イベントパターンの名前を、R の組のとおりに変える。隠蔽したイベントパターンの元のイベントパターンの名前も変える。 *)
fun rename_pattern :: "(chan_name \<times> chan_name) list \<Rightarrow> event_pattern \<Rightarrow> event_pattern" where
  "rename_pattern R (EvName n) = EvName (rename_name R n)"
| "rename_pattern R (Chan c l) = Chan (rename_name R c) l"
| "rename_pattern R (Recv c x) = Recv (rename_name R c) x"
| "rename_pattern R (Send c v) = Send (rename_name R c) v"
| "rename_pattern R (Tau (Some e)) = Tau (Some (rename_pattern R e))"
| "rename_pattern R e = e"

(* 図の改名（CSP の改名）：イベントとチャネルの名前を、R の組のとおりに一斉に変える。改名できないときは、その理由を Err で返す。 *)
definition rename :: "(chan_name \<times> chan_name) list \<Rightarrow> ir \<Rightarrow> ir result" where
  "rename R m = (
     let chs = remdups (map (\<lambda>(c, t). (rename_name R c, t)) (ir_channels m));
         m' = m\<lparr>ir_channels := chs, ir_edges := map (\<lambda>e. e\<lparr>e_pattern := rename_pattern R (e_pattern e)\<rparr>) (ir_edges m)\<rparr> in
     if ir_promotes m \<noteq> [] then Err ''Promotion before renaming''
     else if \<not> distinct (map fst R) then Err ''a name is renamed twice''
     else if \<not> list_all (\<lambda>(a, b). a \<in> set (original_fieldless_names m) \<union> fst ` set (ir_channels m)) R
       then Err ''a renamed name is neither an event nor a channel''
     else if \<not> list_all (\<lambda>(a, b). rename_valid_name b) R then Err ''a new name is not a name''
     else if \<not> common_channels_have_same_type chs chs then Err ''channel type mismatch''
     else if list_ex (\<lambda>n. n \<in> fst ` set chs) (original_fieldless_names m') then Err ''an event and a channel share a name''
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

(* 持ち上げとは、局所の図の1本の辺から、辞書の1つのインスタンスだけがその辺の遷移をする、大局の図の辺を作ることである。
   lift_pattern は、局所の図のイベントパターンを、辞書 d の大局の図のイベントパターンにする。この結果を、持ち上げたイベントパターンという。持ち上げたイベントパターンは、識別子 k に大局の値を受信する。
   チャネルは、局所の図のイベントパターンの名前であり、元のイベントパターンをもたない tau では辞書の名前である。
   局所で隠蔽したイベントパターンは、元のイベントパターンを持ち上げたものを元のイベントパターンにもつ tau になる。
   局所の図は \<checkmark> をもたない（promote がエラーにする）。 *)
fun lift_pattern :: "dict_name \<Rightarrow> string \<Rightarrow> event_pattern \<Rightarrow> event_pattern" where
  "lift_pattern d k (Tau None) = Tau (Some (Recv d k))"
| "lift_pattern d k (Tau (Some e)) = Tau (Some (lift_pattern d k e))"
| "lift_pattern d k e = (case pattern_name e of Some c \<Rightarrow> Recv c k | None \<Rightarrow> e)"

(* 大局の値 w からキーを読む式。局所の図のイベントパターン e がフィールドをもつとき、大局の値はキーと局所の値の組であり、もたないとき、大局の値はキーである。 *)
definition lift_key :: "ist \<Rightarrow> event_pattern \<Rightarrow> ist" where
  "lift_key w e = (if pattern_field (inner_pattern e) = None then w else Fst w)"

(* 大局の値 w の第2要素から局所の値を読む、局所の受信変数の置き換えと加えるガード。
   局所の受信変数は第2要素に置き換わり、送る値とリテラルは第2要素に等しいというガードになる。loc は局所の式をインスタンスの式にする。 *)
fun lift_field :: "(ist \<Rightarrow> ist) \<Rightarrow> ist \<Rightarrow> event_pattern \<Rightarrow> (string \<times> ist) list \<times> ist list" where
  "lift_field loc w (Tau (Some e)) = lift_field loc w e"
| "lift_field loc w (Recv c x) = ([(x, Snd w)], [])"
| "lift_field loc w (Send c v) = ([], [Equal (Snd w) (loc v)])"
| "lift_field loc w (Chan c l) = ([], [Equal (Snd w) (loc l)])"
| "lift_field loc w e = ([], [])"

(* constrain の照合：局所の図のイベントパターン e に constrain (f, g) が掛かるとき、持ち上げた辺に加えるガードを返す。
   照合はイベントだけで決まる。同じイベントを表す辺には、受信・送信・リテラルのどの形のイベントパターンをもつかによらず、同じ条件を課す。
   CBind はチャネルで照合し、識別子を、辺のイベントパターンのフィールド（受信変数・送る値の式・リテラル）に置き換える。
   CLit はチャネルで照合し、辺のイベントパターンのフィールドの値がリテラルに等しいときに限り g を課す。loc は局所の式をインスタンスの式にする。
   CEvent はその名前のフィールドをもたないイベントパターンに、CTau は tau のイベントパターンに照合する。照合しないとき、None を返す。
   \<kappa> は、ガードが読める promote の ID の引数名を、それぞれの辞書のキーの式に置き換える。
   CBind の識別子の置き換えと同時に施すので、識別子が ID の引数名に等しいとき、ガードのその名前は識別子を指す。 *)
fun constrain_guard :: "(ist \<Rightarrow> ist) \<Rightarrow> (string \<times> ist) list \<Rightarrow> constrain_form \<Rightarrow> ist \<Rightarrow> event_pattern \<Rightarrow> ist option" where
  "constrain_guard loc \<kappa> (CBind c q) g e = (case (pattern_name e, pattern_field e) of
     (Some d, Some w) \<Rightarrow> if c = d then Some (subst_recv_vars ((q, loc w) # \<kappa>) g) else None | _ \<Rightarrow> None)"
| "constrain_guard loc \<kappa> (CLit c l) g e = (case (pattern_name e, pattern_field e) of
     (Some d, Some w) \<Rightarrow> if c = d then Some (Implies (Equal (loc w) l) (subst_recv_vars \<kappa> g)) else None | _ \<Rightarrow> None)"
| "constrain_guard loc \<kappa> (CEvent c) g (EvName d) = (if c = d then Some (subst_recv_vars \<kappa> g) else None)"
| "constrain_guard loc \<kappa> CTau g (Tau t) = Some (subst_recv_vars \<kappa> g)"
| "constrain_guard loc \<kappa> f g e = None"

(* constrain の形 f が照合するイベントの名前。CTau は名前をもたない。 *)
fun constrain_name :: "constrain_form \<Rightarrow> chan_name option" where
  "constrain_name (CBind c q) = Some c"
| "constrain_name (CLit c l) = Some c"
| "constrain_name (CEvent c) = Some c"
| "constrain_name CTau = None"

(* constrain の形 f が、照合したイベントの値を指す識別子のリスト。CBind は1つもち、ほかの形はもたない。 *)
fun constrain_arg :: "constrain_form \<Rightarrow> string list" where
  "constrain_arg (CBind c q) = [q]"
| "constrain_arg f = []"

(* 辞書と ID の引数名の組のリスト xs と、辞書とキーの組のリスト ks から作る、ID の引数名とキーの組のリスト。ks にない辞書の引数名は除く。 *)
definition dict_keys_by_id_param :: "(dict_name \<times> string) list \<Rightarrow> (dict_name \<times> 'k) list \<Rightarrow> (string \<times> 'k) list" where
  "dict_keys_by_id_param xs ks = concat [(case map_of ks d of Some k \<Rightarrow> [(x, k)] | None \<Rightarrow> []). (d, x) \<leftarrow> xs]"

(* 持ち上げる前の辺：局所の図の辺から、Promotion が大局の図の辺を作るために要る値の組。 *)
record liftable_edge =
  g_pattern :: event_pattern  (* 局所の図のイベントパターン *)
  g_id_param :: string           (* 大局の値を受信する識別子：promote の ID の引数名 *)
  g_dict :: var_name        (* 書き換える辞書の状態変数 *)
  g_parent :: state_id         (* 親の状態 *)
  g_make_edge :: "(dict_name \<times> ist) list \<Rightarrow> ist \<Rightarrow> (string \<times> ist) list \<Rightarrow> ist list \<Rightarrow> edge"
    (* 同時に動かす辞書ごとのキーの式、この辺のキーの式、局所の受信変数の置き換え、加えるガードから辺を作る関数。
       辺のイベントパターンは局所の図のイベントパターンであり、辺はフレーム（変えない状態変数）を加える前の形である *)

(* 局所の図の1本の辺の、名前 n・イベントパターン ev・ガード g などから作る、持ち上げる前の辺。cons は dict_constrains が返す辞書の constrain である。
   pre はキーの式を受けて局所の状態についての条件を、post はキーの式と局所の受信変数の置き換えを受けて事後条件を返す。
   g_make_edge は、局所の式の受信変数を置き換えてから、局所の式をインスタンスの式にする。
   keeps は、局所の辺がインスタンスの局所の状態も局所の状態変数も変えないとき真である。
   ヒント：持ち上げた辺は、辞書 d と、掛かる constrain のガードに現れる事前の状態変数を読み、keeps でないとき辞書 d を書く。 *)
definition make_liftable_edge :: "state_id \<Rightarrow> promote \<Rightarrow> (string \<times> (dict_name \<times> string) list \<times> constrain_form \<times> ist) list \<Rightarrow> edge_name \<Rightarrow> event_pattern \<Rightarrow> ist
    \<Rightarrow> (ist \<Rightarrow> ist) \<Rightarrow> (ist \<Rightarrow> (string \<times> ist) list \<Rightarrow> ist) \<Rightarrow> bool \<Rightarrow> liftable_edge" where
  "make_liftable_edge j p cons n ev g pre post keeps = (
     let d = p_dict p;
         at = (\<lambda>ks \<kappa> \<sigma> gs.
           let loc = (\<lambda>t. localize d \<kappa> (subst_recv_vars \<sigma> t));
               cs = concat [(case constrain_guard loc ((a, \<kappa>) # dict_keys_by_id_param xs ks) f c ev of Some c' \<Rightarrow> [c'] | None \<Rightarrow> []). (a, xs, f, c) \<leftarrow> cons] in
           \<lparr>e_name = PromotionLifted j n, e_src = p_parent p, e_dst = p_parent p, e_pattern = ev,
            e_guard = Conj ([pre \<kappa>, loc g] @ gs @ cs),
            e_post = post \<kappa> \<sigma>,
            e_reads = d # [v. c \<leftarrow> cs, (k, v, _) \<leftarrow> names_in_ist c, k = NPre], e_writes = (if keeps then [] else [d])\<rparr>) in
     \<lparr>g_pattern = ev, g_id_param = p_id_param p, g_dict = d, g_parent = p_parent p, g_make_edge = at\<rparr>)"

(* sync で組み合わせない辺を持ち上げる。持ち上げた辺は識別子 g_id_param に大局の値を受信し、キーと局所の値をそこから読む。 *)
definition lift_unsynced_edge :: "liftable_edge \<Rightarrow> edge" where
  "lift_unsynced_edge g = (
     let w = RecvVar (g_id_param g); e = g_pattern g; \<kappa> = lift_key w e in
     (case lift_field (localize (g_dict g) \<kappa>) w e of
       (\<sigma>, gs) \<Rightarrow> (g_make_edge g [] \<kappa> \<sigma> gs)\<lparr>e_pattern := lift_pattern (g_dict g) (g_id_param g) e\<rparr>))"

(* promote p の辞書に持ち上げる、局所の図 L のすべての辺の、持ち上げる前の辺。j は p の状態 ID であり、cons は辞書の constrain である。 *)
definition liftable_edges :: "state_id \<Rightarrow> promote \<Rightarrow> (string \<times> (dict_name \<times> string) list \<times> constrain_form \<times> ist) list \<Rightarrow> local_ir \<Rightarrow> liftable_edge list" where
  "liftable_edges j p cons L = (let d = p_dict p in
     [make_liftable_edge j p cons (ls_name s) (ls_pattern s) (ls_guard s)
        (\<lambda>k. Absent (PreVar d) k) (\<lambda>k \<sigma>. put_inst d k (ls_dst s) (subst_recv_vars \<sigma> (ls_post s))) False. s \<leftarrow> l_starts L]
   @ [make_liftable_edge j p cons (e_name e) (e_pattern e) (e_guard e)
        (\<lambda>k. AtLocal (PreVar d) k (e_src e)) (\<lambda>k \<sigma>. put_inst d k (e_dst e) (subst_recv_vars \<sigma> (e_post e)))
        (e_src e = e_dst e \<and> e_writes e = []). e \<leftarrow> l_edges L]
   @ [make_liftable_edge j p cons (le_name e) (le_pattern e) (le_guard e)
        (\<lambda>k. AtLocal (PreVar d) k (le_src e)) (\<lambda>k \<sigma>. remove_inst d k) False. e \<leftarrow> l_ends L])"

(* 局所の図の辺のイベントパターン。 *)
definition local_patterns :: "local_ir \<Rightarrow> event_pattern list" where
  "local_patterns L = map ls_pattern (l_starts L) @ map e_pattern (l_edges L) @ map le_pattern (l_ends L)"

(* sync (c, ds) に書いた順に辞書ごとに1本ずつ選んだ辺を、1本の辺にする。
   組み合わせた辺は、最初の辺の識別子 g_id_param、すなわち sync に書いた最初の辞書の promote の ID の引数名に大局の値を受信する。
   大局の値は、sync に書いた順のキーを外側から並べ、局所の値を最も内側に置いた入れ子の組 (k₁, (k₂, v)) であり、局所の値がなければ (k₁, k₂) である。
   i 番目の辺の局所の受信変数には、g_id_param の名前と i からなる接尾辞 _k_i（k は g_id_param の名前）を付け、辺どうしの識別子を分ける。
   接尾辞を付けた名前は k より長いので、k に等しくならない。
   局所の図のイベントパターンを単一化した結果の受信変数は、大局の値の最も内側の値に置き換わる。
   結果は、書き換える辞書と辺である。イベントパターンを単一化できないとき、None を返す。
   前提：gs は空でなく、gs の要素の順は ds の順であり、gs の親の状態はすべて等しい（lift_all_synced_edges が、この前提を満たす gs を渡す）。 *)
definition lift_synced_edges :: "sync \<Rightarrow> liftable_edge list \<Rightarrow> (var_name list \<times> edge) option" where
  "lift_synced_edges s gs = (case s of (c, ds) \<Rightarrow>
     let n = length gs; q = g_id_param (hd gs); w = RecvVar q;
         xs = map (\<lambda>i. ''_'' @ q @ ''_'' @ digits i) [1..<Suc n];
         keys = [(if Suc i < n then Fst (iterate_snd i w) else lift_key (iterate_snd i w) (g_pattern g)). (i, g) \<leftarrow> zip [0..<n] gs];
         ks = zip (map g_dict gs) keys;
         es = [g_make_edge g ks \<kappa> [(y, RecvVar (y @ x)). y \<leftarrow> recv_vars_of (g_pattern g)] []. (g, \<kappa>, x) \<leftarrow> zip gs (zip keys xs)] in
     (case unify_all_patterns [localize_pattern (g_dict g) \<kappa> (add_suffix_to_pattern_recv_vars x (g_pattern g)). (g, \<kappa>, x) \<leftarrow> zip gs (zip keys xs)] of
       None \<Rightarrow> None
     | Some (u, extra, \<sigma>s) \<Rightarrow> (case lift_field id (iterate_snd (n - 1) w) u of
       (\<tau>, lgs) \<Rightarrow> Some (map g_dict gs, \<lparr>e_name = PromotionSync (map e_name es), e_src = e_src (hd es), e_dst = e_dst (hd es),
         e_pattern = Recv c q,
         e_guard = Conj ([subst_recv_vars (compose_substs \<sigma> \<tau>) (e_guard e). (\<sigma>, e) \<leftarrow> zip \<sigma>s es] @ extra @ lgs),
         e_post = Conjoin [subst_recv_vars (compose_substs \<sigma> \<tau>) (e_post e). (\<sigma>, e) \<leftarrow> zip \<sigma>s es],
         e_reads = concat (map e_reads es), e_writes = concat (map e_writes es)\<rparr>))))"

(* sync s が作るすべての辺：辞書ごとに、s の名前をもつ辺を1本ずつ選ぶすべての選び方のうち、親の状態がすべて等しいものを、lift_synced_edges で組み合わせる。
   product_lists は、リストのリストから、各リストの要素を1つずつ選ぶすべての選び方を返す、Isabelle の標準の関数である。 *)
definition lift_all_synced_edges :: "(dict_name \<times> liftable_edge list) list \<Rightarrow> sync \<Rightarrow> (var_name list \<times> edge) list" where
  "lift_all_synced_edges gens s = (case s of (c, ds) \<Rightarrow>
     let per = [filter (\<lambda>g. pattern_name (g_pattern g) = Some c) (case map_of gens d of Some gs \<Rightarrow> gs | None \<Rightarrow> []). d \<leftarrow> ds] in
     concat [(case lift_synced_edges s gs of Some r \<Rightarrow> [r] | None \<Rightarrow> []).
               gs \<leftarrow> product_lists per, list_all (\<lambda>g. g_parent g = g_parent (hd gs)) gs])"

(* 書き換える辞書 ds と辺 e の組 r から作る、辺 e の事後条件に、親の状態の状態変数のうち ds にないものを変えないという条件を加えた辺。 *)
definition keep_vars_except_dicts :: "(state_id \<times> state) list \<Rightarrow> var_name list \<times> edge \<Rightarrow> edge" where
  "keep_vars_except_dicts sts r = (case r of (ds, e) \<Rightarrow>
     let ks = map keep_var (filter (\<lambda>v. v \<notin> set ds) (state_vars sts (e_src e))) in
     e\<lparr>e_post := (case e_post e of Conjoin fs \<Rightarrow> Conjoin (fs @ ks) | f \<Rightarrow> Conjoin (f # ks))\<rparr>)"

(* 辞書 d の局所の図の内部表現：d の promote の状態のうち、局所の図をもつものがただ1つのとき、その局所の図。ほかのとき、None を返す。 *)
definition dict_local_ir :: "(state_id \<times> promote) list \<Rightarrow> dict_name \<Rightarrow> local_ir option" where
  "dict_local_ir ps d = (case concat [(case p_ir p of Some L \<Rightarrow> [L] | None \<Rightarrow> []). (i, p) \<leftarrow> ps, p_dict p = d] of
     [L] \<Rightarrow> Some L | ls \<Rightarrow> None)"

(* promote p と同じ親の状態で動くほかの辞書と、それを動かす promote の ID の引数名。 *)
definition other_dict_id_params :: "(state_id \<times> promote) list \<Rightarrow> promote \<Rightarrow> (dict_name \<times> string) list" where
  "other_dict_id_params ps p = [(p_dict q, p_id_param q). (j, q) \<leftarrow> ps, p_parent q = p_parent p, p_dict q \<noteq> p_dict p]"

(* 辞書の constrain：その辞書のすべての promote の状態に付けた constrain と、その promote の ID の引数名、ほかの辞書の ID の引数名。
   constrain は、注記を付けた promote の状態でなく辞書に掛かる。 *)
definition dict_constrains :: "(state_id \<times> promote) list \<Rightarrow> dict_name \<Rightarrow> (string \<times> (dict_name \<times> string) list \<times> constrain_form \<times> ist) list" where
  "dict_constrains ps d = concat [map (\<lambda>(f, g). (p_id_param p, other_dict_id_params ps p, f, g)) (p_constrains p). (i, p) \<leftarrow> ps, p_dict p = d]"

(* 辞書 d の constrain のガード g が、同時に動くほかの2つの辞書に共通の ID の引数名を参照する。その名前からは、どちらの辞書のキーを指すかが定まらない。
   d の ID の引数名 a は、ほかの辞書の引数名と同じでも、d のキーを指す。 *)
definition constrain_key_unclear :: "sync list \<Rightarrow> dict_name \<Rightarrow> string \<times> (dict_name \<times> string) list \<times> constrain_form \<times> ist \<Rightarrow> bool" where
  "constrain_key_unclear syncs d h = (case h of (a, xs, f, g) \<Rightarrow>
     let ys = concat [[x. (d', x) \<leftarrow> xs, d' \<in> set ds]. (c, ds) \<leftarrow> syncs, constrain_name f = Some c \<and> d \<in> set ds] in
     list_ex (\<lambda>(k, x, _). k = NRecv \<and> x \<notin> set (a # constrain_arg f) \<and> 1 < length (filter ((=) x) ys)) (names_in_ist g))"

(* 辞書 d のキーの型：d の promote の状態の ID の型。
   前提：d の promote の状態が1つ以上あり、その ID の型はすべて等しい（promote が、型の等しさを検査する）。 *)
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
definition dict_unsynced_channels :: "(state_id \<times> promote) list \<Rightarrow> (chan_name \<Rightarrow> bool) \<Rightarrow> dict_name \<Rightarrow> (chan_name \<times> ty) list" where
  "dict_unsynced_channels ps in_sync d = (case dict_local_ir ps d of None \<Rightarrow> [] | Some L \<Rightarrow>
     remdups (concat [lift_channel d (dict_key_ty ps d) (l_channels L) ev.
                        ev \<leftarrow> local_patterns L, case pattern_name ev of Some c \<Rightarrow> \<not> in_sync c | None \<Rightarrow> True]))"

(* sync したイベントパターンのチャネル：sync に書いた順に、外側からキーの型と組にする。
   前提：sync_error が None を返す。 *)
definition sync_channel :: "(state_id \<times> promote) list \<Rightarrow> sync \<Rightarrow> chan_name \<times> ty" where
  "sync_channel ps s = (case s of (c, ds) \<Rightarrow>
     let ks = map (dict_key_ty ps) ds;
         v = (case ds of d # _ \<Rightarrow> (case dict_local_ir ps d of Some L \<Rightarrow> map_of (l_channels L) c | None \<Rightarrow> None) | [] \<Rightarrow> None) in
     (c, case v of Some t \<Rightarrow> foldr TyTuple ks t | None \<Rightarrow> foldr TyTuple (butlast ks) (last ks)))"

(* sync の誤りの理由：sync が組み合わせる辺がないか、sync の書き方が条件を満たさないときに返す。誤りがないとき、None を返す。promote は、この理由を Err で返す。 *)
definition sync_error :: "(state_id \<times> promote) list \<Rightarrow> sync list \<Rightarrow> string option" where
  "sync_error ps syncs = (
     let dicts = remdups (map (p_dict \<circ> snd) ps);
         has = (\<lambda>d c. case dict_local_ir ps d of Some L \<Rightarrow> c \<in> set (concat (map (\<lambda>ev. case pattern_name ev of Some n \<Rightarrow> [n] | None \<Rightarrow> []) (local_patterns L))) | None \<Rightarrow> False);
         local_ty = (\<lambda>d c. case dict_local_ir ps d of Some L \<Rightarrow> map_of (l_channels L) c | None \<Rightarrow> None);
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

(* 入れ子の1段分の Promotion。局所の図は、promote の状態をもたないとする（promote_all と promote_all_local が、内側の段から順にこの関数を用いる）。
   Promotion ができないときは、その理由を Err で返す。
   状態、チャネル、フィールドをもたないイベントパターン（元のイベントパターンを含む）の名前 pl、promote、sync を受けて、promote の状態を除いた状態、チャネル、生成した辺を返す。 *)
definition promote :: "(state_id \<times> state) list \<Rightarrow> (chan_name \<times> ty) list \<Rightarrow> chan_name list \<Rightarrow> (state_id \<times> promote) list \<Rightarrow> sync list
    \<Rightarrow> ((state_id \<times> state) list \<times> (chan_name \<times> ty) list \<times> edge list) result" where
  "promote sts chs pl ps syncs = (
     let dicts = remdups (map (p_dict \<circ> snd) ps);
         synced_by = (\<lambda>d c. \<exists>(c', ds) \<in> set syncs. c' = c \<and> d \<in> set ds);
         local_names = (\<lambda>L. map fst (l_channels L) @ concat (map (\<lambda>ev. case pattern_name (inner_pattern ev) of Some n \<Rightarrow> [n] | None \<Rightarrow> []) (local_patterns L))) in
     if list_ex (\<lambda>d. dict_local_ir ps d = None) dicts then Err ''a dictionary needs exactly one local diagram''
     else if list_ex (\<lambda>(i, p). list_ex (\<lambda>(j, q). p_dict q = p_dict p \<and> p_id_type q \<noteq> p_id_type p) ps) ps
       then Err ''the blocks of a dictionary disagree on the key type''
     else if list_ex (\<lambda>(i, p). list_ex (\<lambda>(j, q). p_dict q = p_dict p \<and> p_item_type q \<noteq> p_item_type p) ps) ps
       then Err ''the blocks of a dictionary disagree on the item type''
     else if list_ex (\<lambda>d. case dict_local_ir ps d of Some L \<Rightarrow> Tick \<in> set (local_patterns L) | None \<Rightarrow> False) dicts
       then Err ''a local diagram has no tick''
     else if list_ex (\<lambda>d. d \<in> fst ` set chs \<or> list_ex (\<lambda>d'. case dict_local_ir ps d' of Some L \<Rightarrow> d \<in> set (local_names L) | None \<Rightarrow> False) dicts) dicts
       then Err ''a dictionary and a channel share a name''
     else (case sync_error ps syncs of Some e \<Rightarrow> Err e | None \<Rightarrow>
     let chans = concat [dict_unsynced_channels ps (synced_by d) d. d \<leftarrow> dicts] @ map (sync_channel ps) syncs in
     if list_ex (\<lambda>d. list_ex (\<lambda>(a, xs, f, g). \<not> list_ex (\<lambda>ev. constrain_guard id [] f g ev \<noteq> None)
                    (case dict_local_ir ps d of Some L \<Rightarrow> local_patterns L | None \<Rightarrow> [])) (dict_constrains ps d)) dicts
       then Err ''a constrain matches no edge''
     else if list_ex (\<lambda>d. list_ex (constrain_key_unclear syncs d) (dict_constrains ps d)) dicts
       then Err ''a constrain reads a key that two other dictionaries name alike''
     else if \<not> (\<forall>(c, t) \<in> set chans. \<forall>(c', t') \<in> set chans. c = c' \<longrightarrow> t = t')
       then Err ''channel type clash between promotions''
     else if \<not> common_channels_have_same_type chs chans then Err ''channel type clash with the enclosing diagram''
     else if list_ex (\<lambda>n. n \<in> fst ` set chans) pl then Err ''an event and a channel share a name''
     else let
         gens = map (\<lambda>d. (d, concat [liftable_edges i p (dict_constrains ps d) L. (i, p) \<leftarrow> ps, p_dict p = d,
                                         L \<leftarrow> (case dict_local_ir ps d of Some L \<Rightarrow> [L] | None \<Rightarrow> [])])) dicts;
         plain = [([g_dict g], lift_unsynced_edge g). (d, gs) \<leftarrow> gens, g \<leftarrow> gs,
                    case pattern_name (g_pattern g) of Some c \<Rightarrow> \<not> synced_by d c | None \<Rightarrow> True];
         combined = concat (map (lift_all_synced_edges gens) syncs);
         es = map (keep_vars_except_dicts sts) (plain @ combined) in
       if list_ex (\<lambda>e. unavoidable_capture (edge_state_vars sts e) (names_in_edge e)) es then Err ''a name is captured''
       else Ok (filter (\<lambda>(i, s). i \<notin> fst ` set ps) sts, merge_channels chs (remdups chans),
         map (avoid_recv_var_capture sts) es)))"

(* promote p の局所の図を L に替えたもの。 *)
definition promote_with_local_ir :: "promote \<Rightarrow> local_ir option \<Rightarrow> promote" where
  "promote_with_local_ir p L = Promote (p_parent p) (p_dict p) (p_id_param p) (p_id_type p) (p_item_type p) L (p_constrains p)"

lemma inner_smaller:
  "(i, p) \<in> set ps \<Longrightarrow> p_ir p = Some L \<Longrightarrow> size L < Suc (n + size_list (size_prod (\<lambda>x. 0) size) ps)"
proof -
  assume m: "(i, p) \<in> set ps" and l: "p_ir p = Some L"
  from l have "size L < size p" by (cases p) auto
  also have "size p \<le> size_prod (\<lambda>x. 0) size (i, p)" by simp
  also from m have "\<dots> \<le> size_list (size_prod (\<lambda>x. 0) size) ps" by (rule size_list_estimation') simp
  finally show ?thesis by simp
qed

(* 局所の図の中のすべての段の Promotion：内側の局所の図から順に持ち上げ、promote と sync をもたない局所の図にする。
   内側の Promotion が Err を返すとき、最初の Err を返す。 *)
function (sequential) promote_all_local :: "local_ir \<Rightarrow> local_ir result" where
  "promote_all_local (Local sts chs ss es ts ps sy) = (
     let inner = map (\<lambda>(i, p). (i, p, map_option promote_all_local (p_ir p))) ps in
     (case [e. (i, p, Some (Err e)) \<leftarrow> inner] of e # _ \<Rightarrow> Err e | [] \<Rightarrow>
     let ps' = map (\<lambda>(i, p, r). (i, promote_with_local_ir p (case r of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None))) inner in
     (case promote sts chs (fieldless_names (map inner_pattern (local_patterns (Local sts chs ss es ts ps sy)))) ps' sy of
       Err e \<Rightarrow> Err e
     | Ok (sts', chs', es') \<Rightarrow> Ok (Local sts' chs' ss (es @ es') ts [] []))))"
  by pat_completeness auto
termination
  by (relation "measure size") (auto intro: inner_smaller)

(* 図のすべての段の Promotion：内側の局所の図から順に持ち上げ、promote と sync をもたない図にする。Promotion ができないときは、最初の理由を Err で返す。
   1つの図の中で同じ名前の辞書は、複数の状態で動かす1つの辞書である。 *)
definition promote_all :: "ir \<Rightarrow> ir result" where
  "promote_all m = (
     let ps = ir_promotes m;
         inner = map (\<lambda>(i, p). (i, p, map_option promote_all_local (p_ir p))) ps in
     (case [e. (i, p, Some (Err e)) \<leftarrow> inner] of e # _ \<Rightarrow> Err e | [] \<Rightarrow>
     let ps' = map (\<lambda>(i, p, r). (i, promote_with_local_ir p (case r of Some (Ok L) \<Rightarrow> Some L | _ \<Rightarrow> None))) inner in
     (case promote (ir_states m) (ir_channels m) (original_fieldless_names m) ps' (ir_syncs m) of
       Err e \<Rightarrow> Err e
     | Ok (sts, chs, es) \<Rightarrow> Ok (m\<lparr>ir_states := sts, ir_channels := chs, ir_edges := ir_edges m @ es,
                                   ir_promotes := [], ir_syncs := []\<rparr>))))"

section \<open>値の型\<close>

(* イベントパターンのリテラルと送る値の式 v を、f が、そのチャネルの型（chs にチャネルがないとき None）と v から作る式に置き換える。 *)
fun map_typed_fields :: "(ty option \<Rightarrow> 't \<Rightarrow> 't) \<Rightarrow> (chan_name \<times> ty) list \<Rightarrow> 't event_pattern_t \<Rightarrow> 't event_pattern_t" where
  "map_typed_fields f chs (Tau (Some e)) = Tau (Some (map_typed_fields f chs e))"
| "map_typed_fields f chs (Chan c l) = Chan c (f (map_of chs c) l)"
| "map_typed_fields f chs (Send c v) = Send c (f (map_of chs c) v)"
| "map_typed_fields f chs e = e"

(* 局所の図と、その中の入れ子の局所の図の、すべての辺のイベントパターンに map_typed_fields を施す。 *)
function map_typed_fields_in_local_ir :: "(ty option \<Rightarrow> ist \<Rightarrow> ist) \<Rightarrow> local_ir \<Rightarrow> local_ir" where
  "map_typed_fields_in_local_ir f (Local sts chs ss es ts ps sy) = Local sts chs
     (map (\<lambda>s. s\<lparr>ls_pattern := map_typed_fields f chs (ls_pattern s)\<rparr>) ss) (map (\<lambda>e. e\<lparr>e_pattern := map_typed_fields f chs (e_pattern e)\<rparr>) es)
     (map (\<lambda>t. t\<lparr>le_pattern := map_typed_fields f chs (le_pattern t)\<rparr>) ts)
     (map (\<lambda>(i, p). (i, promote_with_local_ir p (map_option (map_typed_fields_in_local_ir f) (p_ir p)))) ps) sy"
  by pat_completeness auto
termination
  by (relation "measure (size \<circ> snd)") (auto intro: inner_smaller)

(* 図と、その中の局所の図の、すべての辺のイベントパターンに map_typed_fields を施す。 *)
definition map_typed_fields_in_ir :: "(ty option \<Rightarrow> ist \<Rightarrow> ist) \<Rightarrow> ir \<Rightarrow> ir" where
  "map_typed_fields_in_ir f M = M\<lparr>ir_edges := map (\<lambda>e. e\<lparr>e_pattern := map_typed_fields f (ir_channels M) (e_pattern e)\<rparr>) (ir_edges M),
     ir_promotes := map (\<lambda>(i, p). (i, promote_with_local_ir p (map_option (map_typed_fields_in_local_ir f) (p_ir p)))) (ir_promotes M)\<rparr>"

(* 辺のイベントパターンのリテラルと送る値の式に、チャネルの型を添えた内部表現。 *)
definition add_field_types :: "ir \<Rightarrow> ir" where
  "add_field_types = map_typed_fields_in_ir (\<lambda>T v. case T of Some t \<Rightarrow> Typed v t | None \<Rightarrow> v)"

(* 辺のイベントパターンのリテラルと送る値の式から、最も外側の型を除いた内部表現。 *)
definition remove_field_types :: "ir \<Rightarrow> ir" where
  "remove_field_types = map_typed_fields_in_ir (\<lambda>_ v. case v of Typed e t \<Rightarrow> e | _ \<Rightarrow> v)"

(* 演算のコマンドが、parse の返した内部表現 ms から、render に渡す内部表現を作る関数。
   f は、リテラルと送る値の式にチャネルの型を添えた内部表現を受ける。
   したがって、f が受信変数をほかの辺の値の式に置き換えたガードと事後条件は、その値の型をもつ。
   出力のイベントパターンの型を除くのは、次の演算のコマンドがもう一度型を添えるからである。 *)
definition with_field_types :: "(ir list \<Rightarrow> ir result) \<Rightarrow> ir list \<Rightarrow> ir result" where
  "with_field_types f ms = (case f (map add_field_types ms) of Ok m \<Rightarrow> Ok (remove_field_types m) | Err e \<Rightarrow> Err e)"

end
