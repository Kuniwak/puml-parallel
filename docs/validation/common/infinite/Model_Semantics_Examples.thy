(* The meaning of the coin box of Model_Examples, and a counterexample: a transition function of the finite mode
   breaking trans_sound reaches a state the infinite mode does not. *)
theory Model_Semantics_Examples imports Model_Examples begin

(* The coin box never holds more than 3. *)
lemma coin_box_bounded: "coin_box.reach s \<Longrightarrow> snd s \<le> 3"
proof (erule lts_invariant[where I = "\<lambda>s. snd s \<le> 3", rotated 2])
  fix s assume "cb_init_infinite s" then show "snd s \<le> 3" by (simp add: cb_init_infinite_def)
next
  fix s b s' assume i: "snd s \<le> (3::nat)" and st: "coin_box.step s b s'"
  then obtain e t where o: "(cb_state_id s, e, Some t) \<in> set cb_edges"
    and g: "cb_guard e s b" and tr: "cb_trans_infinite e s b s'"
    by (auto simp: step_of_def)
  from o have "e = ECoin \<or> e = EVend \<or> e = ERefund" by (auto simp: cb_out)
  then show "snd s' \<le> 3"
    using i g tr by (auto split: event.splits ev.splits)
qed

lemma coin_vend: "coin_box.step (Idle, 0) (Visible (coin 2)) (Idle, 2)" "coin_box.step (Idle, 2) (Visible vend) (Done, 0)"
  unfolding step_of_def
  by (rule exI[of _ ECoin], rule exI[of _ "''idle''"], simp add: cb_out)
     (rule exI[of _ EVend], rule exI[of _ "''done''"], simp add: cb_out)

lemma "[Visible (coin 2), Visible vend, Tick] \<in> coin_box.traces"
proof -
  from coin_vend have a: "lts_after coin_box.step (Idle, 0) [Visible (coin 2), Visible vend] (Done, 0)"
    by (blast intro: lts_after.vis lts_after.nil)
  have "coin_box.terminates (Done, 0)"
    by (simp add: coin_box.terminates_def cb_out)
  with a show ?thesis
    unfolding lts_traces_def by (auto simp: cb_init_infinite_def)
qed

(* The finite mode tries coin.2, so it finds the same trace. *)
lemma "[Visible (coin 2), Visible vend, Tick] \<in> coin_box.traces_finite"
proof -
  have "coin_box.step_finite (Idle, 0) (Visible (coin 2)) (Idle, 2)" "coin_box.step_finite (Idle, 2) (Visible vend) (Done, 0)"
    unfolding coin_box.step_finite_def
    by (rule exI[of _ ECoin], rule exI[of _ "''idle''"], simp add: cb_out)
       (rule exI[of _ EVend], rule exI[of _ "''done''"], simp add: cb_out)
  then have a: "lts_after coin_box.step_finite (Idle, 0) [Visible (coin 2), Visible vend] (Done, 0)"
    by (blast intro: lts_after.vis lts_after.nil)
  have "coin_box.terminates_finite (Done, 0)"
    by (simp add: coin_box.terminates_finite_def cb_out)
  with a show ?thesis
    unfolding lts_traces_def by (auto simp: cb_init_finite_def)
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
    unfolding cb_bad.step_finite_def by (rule exI[of _ ECoin], rule exI[of _ "''idle''"], simp add: cb_out)
  moreover have "cb_bad.reach_finite (Idle, 0)" by (rule lts_reach.start) (simp add: cb_init_finite_def)
  ultimately show "cb_bad.reach_finite (Idle, 4)" by (blast intro: lts_reach.succ)
  show "\<not> coin_box.reach (Idle, 4)"
    using coin_box_bounded by fastforce
qed

(* 到達しない状態だけの違いは許す：vend の辺で、n が3を超える状態からだけ n' = 0 とする有限モードの遷移子は、無限モードの遷移子と
   (Idle, 5) で食い違う。コインボックスは n が3を超える状態に到達しないので、この2つは両モードを与えるモデルである。 *)
definition far_trans :: "edge \<Rightarrow> state \<Rightarrow> ev event \<Rightarrow> state list" where
  "far_trans e s b = (if e = EVend \<and> 3 < snd s then [(Done, 0)] else cb_trans_finite e s b)"

lemma "(Done, 0) \<in> set (far_trans EVend (Idle, 5) (Visible vend)) \<and> \<not> cb_trans_infinite EVend (Idle, 5) (Visible vend) (Done, 0)"
  by (simp add: far_trans_def)

interpretation coin_box_far: model_both
  cb_state_id cb_edges EStart cb_name cb_is_event cb_tree cb_reads cb_writes
  cb_init_finite cb_events cb_guard cb_leaves far_trans
  cb_init_infinite cb_guard cb_trans_infinite
proof unfold_locales
  fix s e t b s'
  assume o: "(cb_state_id s, e, Some t) \<in> set cb_edges" and i: "cb_is_event e s b" and g: "cb_guard e s b" and s': "s' \<in> set (far_trans e s b)"
  show "cb_state_id s' = t" using o i g s' unfolding cb_out far_trans_def by (auto simp: cb_state_id_def split: if_splits)
  assume r: "coin_box.reach s"
  have "s' \<in> set (cb_trans_finite e s b)" using s' coin_box_bounded[OF r] by (simp add: far_trans_def split: if_splits)
  thus "cb_trans_infinite e s b s'" by (rule coin_box.trans_sound[OF r o i g])
qed (rule coin_box.events_sound coin_box.leaves_numbered coin_box.leaves_sound coin_box.init_sound refl; assumption)+

end
