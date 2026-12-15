(* 4. The traces of a model, defined operationally from the transition relation. *)
theory Traces imports "../../1/infinite/Step" "../../common/infinite/Coin_Box" begin

context model begin

(* after s t s': from s, the visible events t lead to s' (τ steps absorbed). *)
inductive after :: "'s \<Rightarrow> ('h \<times> 'v option) ev list \<Rightarrow> 's \<Rightarrow> bool" where
  nil: "after s [] s"
| tau: "step s Tau s' \<Longrightarrow> after s' t s'' \<Longrightarrow> after s t s''"
| vis: "step s (Vis a) s' \<Longrightarrow> after s' t s'' \<Longrightarrow> after s (Vis a # t) s''"

definition traces :: "('h \<times> 'v option) ev list set" where
  "traces = {t. \<exists>s0 s. init s0 \<and> after s0 t s}
          \<union> {t @ [Tick] | t. \<exists>s0 s. init s0 \<and> after s0 t s \<and> terminates s}"

lemma empty_trace: "init s \<Longrightarrow> [] \<in> traces"
  by (auto simp: traces_def intro: after.nil)

end

interpretation coin_box: model cb_init "[Idle, Done]" "\<lambda>_. [(''n'', ''nat'')]" fst cb_edges cb_label cb_guard cb_trans .


lemma "[Vis (Coin, Some 2), Vis (Vend, None), Tick] \<in> coin_box.traces"
proof -
  have "coin_box.step (Idle, 0) (Vis (Coin, Some 2)) (Idle, 2)"
    by (auto simp: model.step_def cb_edges_def)
  moreover have "coin_box.step (Idle, 2) (Vis (Vend, None)) (Done, 0)"
    by (auto simp: model.step_def cb_edges_def)
  ultimately have a: "coin_box.after (Idle, 0) [Vis (Coin, Some 2), Vis (Vend, None)] (Done, 0)"
    by (blast intro: coin_box.after.vis coin_box.after.nil)
  have "coin_box.terminates (Done, 0)"
    by (simp add: model.terminates_def cb_edges_def)
  with a show ?thesis
    unfolding coin_box.traces_def by (auto simp: cb_init_def)
qed

end
