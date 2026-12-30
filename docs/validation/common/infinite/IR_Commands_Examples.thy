(* The commands of IR_Commands_Spec on a toy glue, with counterexamples. The toy reads a model without edges or
   promotes, its start edge's post an opaque text; it refuses the language bad; its render prefixes the post with the
   language's name, so that the output shows which language rendered each representation. *)
theory IR_Commands_Examples imports IR_Commands_Spec begin

definition toy_states :: "(state_id \<times> state) list" where
  "toy_states = [(''s'', \<lparr>st_name = ''S'', st_parent = None, st_vars = []\<rparr>)]"

definition toy_text :: "string \<Rightarrow> text_ir" where
  "toy_text p = \<lparr>ir_states = toy_states, ir_channels = [],
     ir_start = \<lparr>s_name = Written [] ''[*]'' [] ''s'', s_dst = ''s'', s_post = p\<rparr>,
     ir_edges = [], ir_ends = [], ir_promotes = [], ir_syncs = []\<rparr>"

definition toy_parse :: "string \<Rightarrow> text_ir \<Rightarrow> ir option" where
  "toy_parse l T = (if l = ''bad'' then None else Some \<lparr>ir_states = ir_states T, ir_channels = ir_channels T,
     ir_start = \<lparr>s_name = s_name (ir_start T), s_dst = s_dst (ir_start T), s_post = Opaque [Text (s_post (ir_start T))]\<rparr>,
     ir_edges = [], ir_ends = ir_ends T, ir_promotes = [], ir_syncs = ir_syncs T\<rparr>)"

definition toy_render :: "string \<Rightarrow> ir \<Rightarrow> text_ir" where
  "toy_render l m = toy_text (l @ '':'' @ (case s_post (ir_start m) of Opaque [Text t] \<Rightarrow> t | _ \<Rightarrow> ''''))"

global_interpretation toy: ir_commands toy_parse toy_render
  defines toy_each = toy.run_on_repr and toy_run = toy.run_on_all_reprs and toy_hide = toy.csdfirhide
    and toy_parallel = toy.csdfirparallel .

definition two :: "string list \<Rightarrow> json_ir" where
  "two ls = \<lparr>json_langs = ls, json_reprs = [toy_text ''x'', toy_text ''y'']\<rparr>"

(* The output's representation i is the i-th input representation, parsed, composed and rendered in the i-th language. *)
lemma "toy_hide [] (two [''a'', ''b'']) = Ok \<lparr>json_langs = [''a'', ''b''], json_reprs = [toy_text ''a:x'', toy_text ''b:y'']\<rparr>"
  by eval

(* Counterexample: rendering each representation in the language of the other is not the output. *)
lemma "toy_hide [] (two [''a'', ''b'']) \<noteq> Ok \<lparr>json_langs = [''a'', ''b''], json_reprs = [toy_text ''b:x'', toy_text ''a:y'']\<rparr>"
  by eval

(* Counterexample: a representation that fails to parse fails the command, though the other one composes;
   csdfirswitch, which uses no glue, still takes either representation. *)
lemma "toy_hide [] (two [''a'', ''bad'']) = Err ''a representation fails to parse, to compose or to render''"
  by eval

lemma "csdfirswitch 1 (two [''a'', ''bad'']) = Ok \<lparr>json_langs = [''bad''], json_reprs = [toy_text ''y'']\<rparr>"
  by eval

(* Counterexample: an operation's error in one representation fails the command: hiding a name the model lacks. *)
lemma "toy_hide [''c''] (two [''a'', ''b'']) = Err ''a representation fails to parse, to compose or to render''"
  by eval

(* Counterexample: csdfirparallel refuses IRs whose langs differ. *)
lemma "toy_parallel [] [two [''a'', ''b''], two [''b'', ''a'']] = Err ''the IRs disagree on the langs''"
  by eval

lemma "csdfirswitch 2 (two [''a'', ''b'']) = Err ''the index is out of the representations''"
  by eval

end
