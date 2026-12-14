(* Design A: each side binds by its own sampled inputs; equal bound events synchronise. *)
theory Join imports "../../common/infinite/Pattern" begin

fun bind_fin :: "('h \<Rightarrow> 'v list) \<Rightarrow> ('h, 'v) pat \<Rightarrow> ('h \<times> 'v) ev list" where
  "bind_fin inp PTau = [Tau]"
| "bind_fin inp PTick = [Tick]"
| "bind_fin inp (PRecv h) = map (\<lambda>v. Vis (h, v)) (inp h)"
| "bind_fin inp (PSend h v) = [Vis (h, v)]"

definition join_fin :: "('h \<Rightarrow> 'v list) \<Rightarrow> ('h \<Rightarrow> 'v list) \<Rightarrow> ('h, 'v) pat \<Rightarrow> ('h, 'v) pat \<Rightarrow> ('h \<times> 'v) ev list" where
  "join_fin inp1 inp2 p q = [b \<leftarrow> bind_fin inp1 p. b \<in> set (bind_fin inp2 q)]"

lemma join_fin_sound: "b \<in> set (join_fin inp1 inp2 p q) \<Longrightarrow> binds p b \<and> binds q b"
  unfolding join_fin_def by (cases p; cases q; auto split: if_splits)

(* The coin box samples [1, 2]; the customer sends coin!3. A loses the pair. *)
lemma join_fin_false_deadlock:
  "join_fin (\<lambda>_. []) (\<lambda>_. [1, 2 :: nat]) (PSend ''coin'' 3) (PRecv ''coin'') = []"
  by (simp add: join_fin_def)

end
