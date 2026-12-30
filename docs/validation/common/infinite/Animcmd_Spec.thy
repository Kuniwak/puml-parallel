(* animcmd の図（docs/DRIVER_ja.md）の式が使う型と関数。 *)
theory Animcmd_Spec imports Animation_Spec begin

(* 名前の集合 F の引数をもつコマンドが、コマンドラインの語のリストを読んだ結果（COMMAND_LINE_ja.md#引数の読み方）：
   引数の名前から値への部分写像と、ファイルの引数のリストの組。F にない名前の引数か、値のない引数があるとき None。
   語 - はファイルの引数であり、語 -- はその後ろがすべてファイルの引数であることを表す。
   引数は -x v・-x=v・--x v・--x=v のどれかの形であり、同じ引数が2つ以上あるときは最後の値を使う。 *)
fun read_flags :: "string set \<Rightarrow> string list \<Rightarrow> ((string \<rightharpoonup> string) \<times> string list) option" where
  "read_flags F [] = Some (Map.empty, [])"
| "read_flags F (w # ws) =
     (if w = ''-'' \<or> take 1 w \<noteq> ''-'' then Some (Map.empty, w # ws)
      else if w = ''--'' then Some (Map.empty, ws)
      else let body = drop (if take 2 w = ''--'' then 2 else 1) w;
               name = takeWhile (\<lambda>c. c \<noteq> CHR ''='') body
           in if name \<notin> F then None
              else if name \<noteq> body
              then map_option (\<lambda>(m, ps). ([name \<mapsto> drop (Suc (length name)) body] ++ m, ps)) (read_flags F ws)
              else (case ws of
                      [] \<Rightarrow> None
                    | v # ws' \<Rightarrow> map_option (\<lambda>(m, ps). ([name \<mapsto> v] ++ m, ps)) (read_flags F ws')))"

(* 十進数の数字だけからなる空でない語が表す自然数。それ以外の語では None。 *)
definition nat_of_decimal :: "string \<Rightarrow> nat option" where
  "nat_of_decimal w = (if w \<noteq> [] \<and> set w \<subseteq> set ''0123456789'' then Some (fold (\<lambda>c n. 10 * n + (of_char c - 48)) w 0) else None)"

(* 操作の名前ごとの、引数の名前の集合。操作でない名前では None。 *)
definition flags_of_operation :: "string \<Rightarrow> string set option" where
  "flags_of_operation op =
     (if op \<in> {''new'', ''list''} then Some {}
      else if op \<in> {''show'', ''choose-initial-state'', ''choose-event'', ''choose-post-state'', ''back'', ''close''} then Some {''session''}
      else if op \<in> {''show-event'', ''enter-event''} then Some {''session'', ''event-json''}
      else None)"

(* event_json j：文字列 j が ANIMATION_JSON_ja.md の型 VisibleEvent の JSON であるとき真。
   response_error l：レスポンスの行 l が型 ErrorResponse の JSON であるとき、その error の値を Some で包んだもの。それ以外のとき None。 *)
locale animcmd =
  fixes event_json     :: "string \<Rightarrow> bool"
    and response_error :: "string \<Rightarrow> string option"
begin

(* 操作 op のリクエスト。m は引数の名前から値への部分写像、ps はファイルの引数のリストである。
   ps の数が op のとる候補の番号の数と違うとき、番号が自然数でないとき None。
   event-json をとる操作で、event-json がないか VisibleEvent の JSON でないときも None。 *)
definition request_of_operation :: "string \<Rightarrow> (string \<rightharpoonup> string) \<Rightarrow> string list \<Rightarrow> string request option" where
  "request_of_operation op m ps =
     (let k = m ''session'';
          event = (case m ''event-json'' of Some j \<Rightarrow> if event_json j then Some j else None | None \<Rightarrow> None);
          choice = (case ps of [w] \<Rightarrow> nat_of_decimal w | _ \<Rightarrow> None)
      in if ps = [] then
           (if op = ''new'' then Some New_Request
            else if op = ''list'' then Some List_Request
            else if op = ''show'' then Some (Show_Request k)
            else if op = ''show-event'' then map_option (Show_Event_Request k) event
            else if op = ''back'' then Some (Back_Request k)
            else if op = ''close'' then Some (Close_Request k)
            else None)
         else
           (if op = ''choose-initial-state'' then map_option (Choose_Initial_State_Request k) choice
            else if op = ''choose-event'' then map_option (Choose_Event_Request k) choice
            else if op = ''choose-post-state'' then map_option (Choose_Post_State_Request k) choice
            else if op = ''enter-event'' then Option.bind event (\<lambda>j. map_option (Enter_Event_Request k j) choice)
            else None))"

(* コマンドラインの語のリスト args が表すリクエスト。None は、args に引数の誤りがあることを表す。 *)
definition request_of_args :: "string list \<Rightarrow> string request option" where
  "request_of_args args = (case read_flags {''connect''} args of
     Some (_, op # ws) \<Rightarrow> Option.bind (flags_of_operation op) (\<lambda>F.
       Option.bind (read_flags F ws) (\<lambda>(m, ps). request_of_operation op m ps))
   | _ \<Rightarrow> None)"

end

end
