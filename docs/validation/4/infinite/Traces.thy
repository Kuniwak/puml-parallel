(* 4. The traces of a model, defined operationally from the transition relation. *)
theory Traces imports "../../1/infinite/Step" "../../common/infinite/Coin_Box" begin

context model begin

(* after s t s': from s, the visible events t lead to s' (τ steps absorbed). *)
inductive after :: "'s \<Rightarrow> 'c ev list \<Rightarrow> 's \<Rightarrow> bool" where
  nil: "after s [] s"
| tau: "step s Tau s' \<Longrightarrow> after s' t s'' \<Longrightarrow> after s t s''"
| vis: "step s (Vis a) s' \<Longrightarrow> after s' t s'' \<Longrightarrow> after s (Vis a # t) s''"

definition traces :: "'c ev list set" where
  "traces = {t. \<exists>s0 s. init s0 \<and> after s0 t s}
          \<union> {t @ [Tick] | t. \<exists>s0 s. init s0 \<and> after s0 t s \<and> terminates s}"

lemma empty_trace: "init s \<Longrightarrow> [] \<in> traces"
  by (auto simp: traces_def intro: after.nil)

end

interpretation coin_box: model cb_init cb_events cb_bind cb_guard cb_trans .

lemma "[Vis (Coin 2), Vis Vend, Tick] \<in> coin_box.traces"
proof -
  have a: "coin_box.after (Idle, 0) [Vis (Coin 2), Vis Vend] (Done, 0)"
    by (rule coin_box.after.vis[where s' = "(Idle, 2)"], simp add: coin_box.step_def,
        (rule exI[of _ ECoin], rule exI[of _ UCoin]), simp)
       (rule coin_box.after.vis[where s' = "(Done, 0)"], simp add: coin_box.step_def,
        (rule exI[of _ EVend], rule exI[of _ UVend]), simp, rule coin_box.after.nil)
  have "coin_box.terminates (Done, 0)"
    by (simp add: coin_box.terminates_def, rule exI[of _ EEnd], rule exI[of _ UTick], simp)
  with a show ?thesis
    unfolding coin_box.traces_def by (auto simp: cb_init_def)
qed

end
