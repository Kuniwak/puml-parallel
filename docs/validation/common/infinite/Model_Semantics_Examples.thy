(* The meaning of the coin box of Model_Examples, and a counterexample: a transition function of the finite mode
   breaking trans_sound reaches a state the infinite mode does not. *)
theory Model_Semantics_Examples imports Model_Examples begin

(* The coin box never holds more than 3. *)
lemma coin_box_bounded: "coin_box.reach s \<Longrightarrow> snd s \<le> 3"
proof (erule coin_box.invariant[where I = "\<lambda>s. snd s \<le> 3", rotated 2])
  fix s assume "cb_init_infinite s" then show "snd s \<le> 3" by (simp add: cb_init_infinite_def)
next
  fix s b s' assume i: "snd s \<le> (3::nat)" and st: "coin_box.step s b s'"
  then obtain e t where o: "(cb_state_id s, e, Some t) \<in> set cb_edges"
    and g: "cb_guard e s b" and tr: "cb_trans_infinite e s b s'"
    by (auto simp: coin_box.step_def)
  from o have "e = ECoin \<or> e = EVend \<or> e = ERefund" by (auto simp: cb_out)
  then show "snd s' \<le> 3"
    using i g tr by (auto split: event.splits ev.splits)
qed

lemma coin_vend: "coin_box.step (Idle, 0) (Visible (coin 2)) (Idle, 2)" "coin_box.step (Idle, 2) (Visible vend) (Done, 0)"
  by (auto simp: coin_box.step_def cb_out)

lemma "[Visible (coin 2), Visible vend, Tick] \<in> coin_box.traces"
proof -
  from coin_vend have a: "coin_box.after (Idle, 0) [Visible (coin 2), Visible vend] (Done, 0)"
    by (blast intro: coin_box.after.vis coin_box.after.nil)
  have "coin_box.terminates (Done, 0)"
    by (simp add: coin_box.terminates_def cb_out)
  with a show ?thesis
    unfolding coin_box.traces_def by (auto simp: cb_init_infinite_def)
qed

(* The finite mode tries coin.2, so it finds the same trace. *)
lemma "[Visible (coin 2), Visible vend, Tick] \<in> coin_box.traces_finite"
proof -
  have "coin_box.step_finite (Idle, 0) (Visible (coin 2)) (Idle, 2)" "coin_box.step_finite (Idle, 2) (Visible vend) (Done, 0)"
    by (auto simp: coin_box.step_finite_def cb_out)
  then have a: "coin_box.after_finite (Idle, 0) [Visible (coin 2), Visible vend] (Done, 0)"
    by (blast intro: coin_box.after_finite.vis coin_box.after_finite.nil)
  have "coin_box.terminates_finite (Done, 0)"
    by (simp add: coin_box.terminates_finite_def cb_out)
  with a show ?thesis
    unfolding coin_box.traces_finite_def by (auto simp: cb_init_finite_def)
qed

(* 反例：coin の辺で n' = n + x + 2 の状態を返す有限モードの遷移子は、trans_sound を破る。
   この遷移子は model_finite を満たし、有限モードで (Idle, 4) に到達するが、無限モードでは (Idle, 4) に到達しない。 *)
primrec bad_trans :: "edge \<Rightarrow> state \<Rightarrow> ev event \<Rightarrow> state list" where
  "bad_trans ECoin = (\<lambda>s b. case b of Visible (coin x) \<Rightarrow> [(Idle, snd s + x + 2)] | _ \<Rightarrow> [])"
| "bad_trans EVend = cb_trans_finite EVend"
| "bad_trans ERefund = cb_trans_finite ERefund"
| "bad_trans EEnd = cb_trans_finite EEnd"
| "bad_trans EStart = cb_trans_finite EStart"

interpretation cb_bad: model_finite
  cb_state_id cb_edges EStart cb_name cb_is_event cb_tree cb_reads cb_writes
  cb_init_finite cb_events cb_guard cb_leaves bad_trans
  by unfold_locales
     (unfold cb_out, auto simp: cb_edges_def cb_state_id_def cb_init_finite_def split: event.splits ev.splits)

lemma "cb_bad.reach_finite (Idle, 4) \<and> \<not> coin_box.reach (Idle, 4)"
proof
  have "cb_bad.step_finite (Idle, 0) (Visible (coin 2)) (Idle, 4)"
    by (auto simp: cb_bad.step_finite_def cb_out)
  moreover have "cb_bad.reach_finite (Idle, 0)" by (rule cb_bad.reach_finite.start) (simp add: cb_init_finite_def)
  ultimately show "cb_bad.reach_finite (Idle, 4)" by (blast intro: cb_bad.reach_finite.succ)
  show "\<not> coin_box.reach (Idle, 4)"
    using coin_box_bounded by fastforce
qed

end
