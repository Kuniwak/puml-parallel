(* animcmd がコマンドラインから作るリクエストの例。 *)
theory Animcmd_Examples imports Animcmd_Spec begin

(* 1文字の文字列だけを VisibleEvent の JSON とみなす例。 *)
global_interpretation example: animcmd "\<lambda>j. length j = 1" "\<lambda>_. None"
  defines example_request = example.request_of_args and example_operation = example.request_of_operation .

lemma "example_request [''new''] = Some New_Request" by eval
lemma "example_request [''-connect'', ''a.sock'', ''choose-event'', ''-session'', ''1'', ''12''] = Some (Choose_Event_Request (Some ''1'') 12)" by eval
lemma "example_request [''--connect=a.sock'', ''enter-event'', ''-event-json=e'', ''0''] = Some (Enter_Event_Request None ''e'' 0)" by eval
lemma "example_request [''show'', ''-session'', ''1'', ''-session'', ''2''] = Some (Show_Request (Some ''2''))" by eval
lemma "example_request [''show'', ''-session'', ''-1''] = Some (Show_Request (Some ''-1''))" by eval

(* 引数の誤り。 *)
lemma "example_request [] = None" by eval
lemma "example_request [''fly''] = None" by eval                                      (* 操作でない名前 *)
lemma "example_request [''show'', ''-session''] = None" by eval                       (* 値のない引数 *)
lemma "example_request [''new'', ''-session'', ''1''] = None" by eval                 (* 操作がとらない引数 *)
lemma "example_request [''choose-event''] = None" by eval                             (* 番号がない *)
lemma "example_request [''choose-event'', ''x''] = None" by eval                      (* 自然数でない番号 *)
lemma "example_request [''choose-event'', ''0'', ''1''] = None" by eval               (* 余分な番号 *)
lemma "example_request [''enter-event'', ''0''] = None" by eval                       (* event-json がない *)
lemma "example_request [''enter-event'', ''-event-json'', ''bad'', ''0''] = None" by eval  (* VisibleEvent の JSON でない *)

end
