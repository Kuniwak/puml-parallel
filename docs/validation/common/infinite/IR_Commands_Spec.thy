theory IR_Commands_Spec imports IR_Ops_Spec begin

(* 表現の文字列の内部表現：ガード・事後条件・リテラル・送る値の式・constrain の値の位置に、その表現の文字列をもつ。 *)
type_synonym text_ir = "string ir_t"

(* 内部表現の JSON（型 IR）：言語名のリスト langs と、表現ごとの文字列の内部表現のリスト。
   表現 i の文字列の内部表現は、JSON の各 Repr の i 番目の要素からなる。
   JSON の version・name・辺の一時的な ID・declared_hints・raw は、ここに現れない。 *)
record json_ir =
  json_langs :: "string list"
  json_reprs :: "text_ir list"

(* csdfirswitch：番号 i の表現だけをもつ内部表現。言語グルーを使わない。 *)
definition csdfirswitch :: "nat \<Rightarrow> json_ir \<Rightarrow> json_ir result" where
  "csdfirswitch i M = (if i < length (json_langs M) then Ok \<lparr>json_langs = [json_langs M ! i], json_reprs = [json_reprs M ! i]\<rparr>
     else Err ''the index is out of the representations'')"

(* 演算のコマンド。parse l は、言語 l のグルーの parse を、文字列の内部表現の各文字列に、
   文字列が指しうる名前（INTERNAL_REPRESENTATION_ja.md）を与えて施した内部表現を返し、
   どれかの文字列に {"ok": false} を返すとき None を返す。
   render l は、言語 l のグルーの render を、内部表現の各 IST に施した文字列の内部表現を返す。 *)
locale ir_commands =
  fixes parse  :: "string \<Rightarrow> text_ir \<Rightarrow> ir option"
    and render :: "string \<Rightarrow> ir \<Rightarrow> text_ir"
begin

(* 表現 i ごとに、各内部表現の表現 i の文字列の内部表現を言語 l で parse し、関数 f を typed_command で施し、言語 l で render する。
   出力は、その値を表現の順に並べたものである。 *)
definition each_repr :: "(ir list \<Rightarrow> ir result) \<Rightarrow> string \<Rightarrow> text_ir list \<Rightarrow> text_ir option" where
  "each_repr f l ts = (case those (map (parse l) ts) of
     None \<Rightarrow> None
   | Some ms \<Rightarrow> (case typed_command f ms of Ok m \<Rightarrow> Some (render l m) | Err e \<Rightarrow> None))"

definition run :: "(ir list \<Rightarrow> ir result) \<Rightarrow> json_ir list \<Rightarrow> json_ir result" where
  "run f Ms = (case Ms of [] \<Rightarrow> Err ''no IR''
   | M # _ \<Rightarrow> if \<exists>N \<in> set Ms. json_langs N \<noteq> json_langs M then Err ''the IRs disagree on the langs''
     else (case those (map (\<lambda>(i, l). each_repr f l (map (\<lambda>N. json_reprs N ! i) Ms)) (zip [0..<length (json_langs M)] (json_langs M))) of
       Some rs \<Rightarrow> Ok \<lparr>json_langs = json_langs M, json_reprs = rs\<rparr>
     | None \<Rightarrow> Err ''a representation fails to parse, to compose or to render''))"

definition csdfirpromote :: "json_ir \<Rightarrow> json_ir result" where
  "csdfirpromote M = run (\<lambda>ms. promote (hd ms)) [M]"

definition csdfirhide :: "chan_name list \<Rightarrow> json_ir \<Rightarrow> json_ir result" where
  "csdfirhide H M = run (\<lambda>ms. hide H (hd ms)) [M]"

definition csdfirrename :: "(chan_name \<times> chan_name) list \<Rightarrow> json_ir \<Rightarrow> json_ir result" where
  "csdfirrename R M = run (\<lambda>ms. rename_events R (hd ms)) [M]"

definition csdfirparallel :: "chan_name list \<Rightarrow> json_ir list \<Rightarrow> json_ir result" where
  "csdfirparallel S Ms = run (\<lambda>ms. parallels S (hd ms) (tl ms)) Ms"

end

end
