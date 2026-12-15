(* 2. The transitive transition relation, and the invariant rule for safety proofs. *)
theory Reach imports "../../1/infinite/Step" "../../common/infinite/Coin_Box" begin

context model begin

inductive reach :: "'s \<Rightarrow> bool" where
  start: "init s \<Longrightarrow> reach s"
| succ:  "reach s \<Longrightarrow> step s b s' \<Longrightarrow> reach s'"

theorem invariant:
  assumes base: "\<And>s. init s \<Longrightarrow> I s"
      and pres: "\<And>s b s'. I s \<Longrightarrow> step s b s' \<Longrightarrow> I s'"
      and r: "reach s"
  shows "I s"
  using r by induction (auto intro: base pres)

end

interpretation coin_box: model cb_init "[Idle, Done]" "\<lambda>_. [(''n'', ''nat'')]" fst cb_edges cb_label cb_guard cb_trans .


(* The coin box never holds more than 3. *)
lemma coin_box_bounded: "coin_box.reach s \<Longrightarrow> snd s \<le> 3"
proof (erule coin_box.invariant[where I = "\<lambda>s. snd s \<le> 3", rotated 2])
  fix s assume "cb_init s" then show "snd s \<le> 3" by (simp add: cb_init_def)
next
  fix s b s' assume i: "snd s \<le> (3::nat)" and st: "coin_box.step s b s'"
  then obtain e where g: "cb_guard e s b" and t: "cb_trans e s b s'"
    by (auto simp: model.step_def)
  obtain l n where s: "s = (l, n)" by (cases s)
  show "snd s' \<le> 3"
    using i g t s by (cases e; cases b; auto elim: cb_trans.elims cb_guard.elims)
qed

end
