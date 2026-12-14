(* 1. The transition relation assembled from the parts (infinite mode).
   The driver evaluates the guard and calls trans only on the edges whose guard holds. *)
theory Step imports "../../common/infinite/Model" begin

context model begin

definition step :: "'s \<Rightarrow> 'c ev \<Rightarrow> 's \<Rightarrow> bool" where
  "step s b s' \<longleftrightarrow> b \<noteq> Tick \<and> (\<exists>e u. events s e u \<and> bind s u b \<and> guard e s b \<and> trans e s b s')"

(* ✓ has no post-state, so it is a property of the pre-state. *)
definition terminates :: "'s \<Rightarrow> bool" where
  "terminates s \<longleftrightarrow> (\<exists>e u. events s e u \<and> bind s u Tick \<and> guard e s Tick)"

end

(* Soundness of a finite-mode step against the infinite one (the rule in MODEL_ja.md). *)
locale finite_model = model init events bind guard trans
  for init :: "'s \<Rightarrow> bool" and events :: "'s \<Rightarrow> 'e \<Rightarrow> 'u \<Rightarrow> bool"
  and bind :: "'s \<Rightarrow> 'u \<Rightarrow> 'c ev \<Rightarrow> bool" and guard and trans +
  fixes step_finite :: "'s \<Rightarrow> ('c ev \<times> 's) list"
  assumes sound: "(b, s') \<in> set (step_finite s) \<Longrightarrow> step s b s'"

end
