(* Checks of the model the reference glue emits of the counter
   (csdf/bmc/isabelleglue/testdata/emit): it starts at 3, counts down by
   tau, stops only at zero, and ends from b. *)
theory Csdf_Diagram_Check
  imports Csdf_Diagram
begin

context csdf_diagram
begin

abbreviation at :: "string \<Rightarrow> int \<Rightarrow> csdf_state" where
  "at c i \<equiv> \<lparr>csdf_control = c, csdf_vars = [ValInt i], csdf_ghosts = []\<rparr>"

lemma csdf_init_at_three: "at ''a'' 3 \<in> csdf_init"
  by (simp add: csdf_init_def CountValues_def)

lemma csdf_counts_down: "(at ''a'' 3, Csdf_Tau, at ''a'' 2) \<in> csdf_trans"
  by (simp add: csdf_trans_def CountValues_def Pos_def Dec_def)

lemma csdf_stops_only_at_zero: "(at ''a'' 3, Csdf_Event ''stop'' [], at ''b'' 3) \<notin> csdf_trans"
  by (simp add: csdf_trans_def AtZero_def)

lemma csdf_reaches_two: "csdf_reach csdf_init csdf_trans (at ''a'' 2)"
  using csdf_reach.intros csdf_init_at_three csdf_counts_down by meson

lemma csdf_ends_at_b: "at ''b'' 0 \<in> csdf_ends"
  by (simp add: csdf_ends_def)

end

end
