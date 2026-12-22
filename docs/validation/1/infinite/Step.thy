(* 1. The transition relation assembled from the parts (infinite mode).
   The driver finds the edges leaving s by state_id and edges, binds the edge's pattern,
   evaluates the guard and calls trans only on the edges whose guard holds. *)
theory Step imports "../../common/infinite/Model" begin

context model begin

definition step :: "'s \<Rightarrow> ('h \<times> 'v option) ev \<Rightarrow> 's \<Rightarrow> bool" where
  "step s b s' \<longleftrightarrow> b \<noteq> ETick \<and> (\<exists>e t. (state_id s, e, t) \<in> set edges
     \<and> binds (pattern e) b \<and> guard e s b \<and> trans e s b s')"

(* ✓ has no post-state, so it is a property of the pre-state. *)
definition terminates :: "'s \<Rightarrow> bool" where
  "terminates s \<longleftrightarrow> (\<exists>e. (state_id s, e, None) \<in> set edges \<and> pattern e = PTick \<and> guard e s ETick)"

end

end
