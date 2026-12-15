(* 1. The transition relation assembled from the parts (infinite mode).
   The driver finds the edges leaving s by the graph API, binds the label's pattern,
   evaluates the guard and calls trans only on the edges whose guard holds. *)
theory Step imports "../../common/infinite/Model" begin

context model begin

definition step :: "'s \<Rightarrow> ('h \<times> 'v option) ev \<Rightarrow> 's \<Rightarrow> bool" where
  "step s b s' \<longleftrightarrow> b \<noteq> Tick \<and> (\<exists>e t. (state_id s, e, t) \<in> set edges
     \<and> binds (snd (label e)) b \<and> guard e s b \<and> trans e s b s')"

(* ✓ has no post-state, so it is a property of the pre-state. *)
definition terminates :: "'s \<Rightarrow> bool" where
  "terminates s \<longleftrightarrow> (\<exists>e. (state_id s, e, None) \<in> set edges \<and> snd (label e) = PTick \<and> guard e s Tick)"

end

(* Soundness of a finite-mode step against the infinite one (the rule in MODEL_ja.md). *)
locale finite_model = model init states decl state_id edges label guard trans
  for init :: "'s \<Rightarrow> bool" and states :: "'sid list" and decl and state_id :: "'s \<Rightarrow> 'sid"
  and edges :: "('sid \<times> 'e \<times> 'sid option) list" and label :: "'e \<Rightarrow> string list \<times> ('h, 'v) pat"
  and guard and trans +
  fixes step_finite :: "'s \<Rightarrow> (('h \<times> 'v option) ev \<times> 's) list"
  assumes sound: "(b, s') \<in> set (step_finite s) \<Longrightarrow> step s b s'"

end
