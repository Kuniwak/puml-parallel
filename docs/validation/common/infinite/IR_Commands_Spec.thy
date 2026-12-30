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

(* 演算のコマンド。parse l は、言語 l の言語グルーの parse を、文字列の内部表現の各文字列に、
   文字列が指しうる名前（IR_ja.md）を与えて施し、状態の構成子を IR_COMMANDS_ja.md が定めるとおりに置き換えた内部表現を返し、
   どれかの文字列に {"ok": false} を返すとき None を返す。
   状態の構成子の出現は、render が書く名前の定数の出現 ConstText として表す。
   render l は、言語 l の言語グルーの render を、内部表現の各 IST に施した文字列の内部表現を返す。 *)
locale ir_commands =
  fixes parse  :: "string \<Rightarrow> text_ir \<Rightarrow> ir option"
    and render :: "string \<Rightarrow> ir \<Rightarrow> text_ir"
begin

(* 1つの表現の出力：各入力のその表現の文字列の内部表現 ts を言語 l で parse し、関数 f を with_field_types で施し、言語 l で render する。
   どれかの文字列を parse できないときと、f が Err を返すときは、None を返す。 *)
definition run_on_repr :: "(ir list \<Rightarrow> ir result) \<Rightarrow> string \<Rightarrow> text_ir list \<Rightarrow> text_ir option" where
  "run_on_repr f l ts = (case those (map (parse l) ts) of
     None \<Rightarrow> None
   | Some ms \<Rightarrow> (case with_field_types f ms of Ok m \<Rightarrow> Some (render l m) | Err e \<Rightarrow> None))"

(* 入力の内部表現 Ms に、関数 f を表現ごとに施した内部表現。表現 i の出力は、各入力の表現 i から run_on_repr が作る。
   入力がないとき、入力の言語名のリストが互いに異なるとき、または、どれかの表現の出力がないとき、Err を返す。 *)
definition run_on_all_reprs :: "(ir list \<Rightarrow> ir result) \<Rightarrow> json_ir list \<Rightarrow> json_ir result" where
  "run_on_all_reprs f Ms = (case Ms of [] \<Rightarrow> Err ''no IR''
   | M # _ \<Rightarrow> if \<exists>N \<in> set Ms. json_langs N \<noteq> json_langs M then Err ''the IRs disagree on the langs''
     else (case those (map (\<lambda>(i, l). run_on_repr f l (map (\<lambda>N. json_reprs N ! i) Ms)) (zip [0..<length (json_langs M)] (json_langs M))) of
       Some rs \<Rightarrow> Ok \<lparr>json_langs = json_langs M, json_reprs = rs\<rparr>
     | None \<Rightarrow> Err ''a representation fails to parse, to compose or to render''))"

(* csdfirpromote：内部表現 M の Promotion。 *)
definition csdfirpromote :: "json_ir \<Rightarrow> json_ir result" where
  "csdfirpromote M = run_on_all_reprs (\<lambda>ms. promote_all (hd ms)) [M]"

(* csdfirhide：内部表現 M の、名前が H にあるイベントの隠蔽。 *)
definition csdfirhide :: "chan_name list \<Rightarrow> json_ir \<Rightarrow> json_ir result" where
  "csdfirhide H M = run_on_all_reprs (\<lambda>ms. hide H (hd ms)) [M]"

(* csdfirrename：内部表現 M の、古い名前と新しい名前の組のリスト R による改名。 *)
definition csdfirrename :: "(chan_name \<times> chan_name) list \<Rightarrow> json_ir \<Rightarrow> json_ir result" where
  "csdfirrename R M = run_on_all_reprs (\<lambda>ms. rename R (hd ms)) [M]"

(* csdfirparallel：1つ以上の内部表現 Ms の、同期集合 S による並行合成。 *)
definition csdfirparallel :: "chan_name list \<Rightarrow> json_ir list \<Rightarrow> json_ir result" where
  "csdfirparallel S Ms = run_on_all_reprs (\<lambda>ms. parallel_all S (hd ms) (tl ms)) Ms"

end

end
