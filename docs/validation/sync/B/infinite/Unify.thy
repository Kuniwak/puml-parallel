(* Design B: synchronise by unifying the two sides' patterns. *)
theory Unify imports "../../common/infinite/Pattern" begin

(* In the infinite mode, unifying two patterns is the meet of what they stand for. *)
context two_models begin

definition unify_step :: "'s1 \<times> 's2 \<Rightarrow> ('h \<times> 'v) ev \<Rightarrow> 's1 \<times> 's2 \<Rightarrow> bool" where
  "unify_step s b t \<longleftrightarrow>
     (synced b \<and> (\<exists>e1 p e2 q. events1 (fst s) e1 p \<and> events2 (snd s) e2 q
        \<and> binds p b \<and> binds q b
        \<and> guard1 e1 (fst s) b \<and> trans1 e1 (fst s) b (fst t)
        \<and> guard2 e2 (snd s) b \<and> trans2 e2 (snd s) b (snd t)))
   \<or> (\<not> synced b \<and> m1.step (fst s) b (fst t) \<and> snd t = snd s)
   \<or> (\<not> synced b \<and> m2.step (snd s) b (snd t) \<and> fst t = fst s)"

theorem unify_step_is_par: "unify_step s b t \<longleftrightarrow> par s b t"
  unfolding unify_step_def par_def m1.step_def m2.step_def synced_def by fastforce

end

(* The finite-mode unifier: only a receive met by a receive is sampled,
   by the one input the parallel composition's DEFS defines for the channel. *)
fun unify_fin :: "('h \<Rightarrow> 'v list) \<Rightarrow> ('h, 'v) pat \<Rightarrow> ('h, 'v) pat \<Rightarrow> ('h \<times> 'v) ev list" where
  "unify_fin inp (PSend h v) (PSend h' v') = (if h = h' \<and> v = v' then [Vis (h, v)] else [])"
| "unify_fin inp (PSend h v) (PRecv h') = (if h = h' then [Vis (h, v)] else [])"
| "unify_fin inp (PRecv h) (PSend h' v) = (if h = h' then [Vis (h', v)] else [])"
| "unify_fin inp (PRecv h) (PRecv h') = (if h = h' then map (\<lambda>v. Vis (h, v)) (inp h) else [])"
| "unify_fin inp _ _ = []"

lemma unify_fin_sound: "b \<in> set (unify_fin inp p q) \<Longrightarrow> binds p b \<and> binds q b"
  by (induction inp p q rule: unify_fin.induct) (auto split: if_splits)

(* Whenever a side sends, nothing is lost: no false deadlock from sampling. *)
lemma unify_fin_complete_send:
  "binds (PSend h v) b \<Longrightarrow> binds q b \<Longrightarrow> b \<in> set (unify_fin inp (PSend h v) q)"
  "binds q b \<Longrightarrow> binds (PSend h v) b \<Longrightarrow> b \<in> set (unify_fin inp q (PSend h v))"
  by (cases q; auto)+

(* Swapping the sides gives the same events: the finite mode keeps P || Q = Q || P. *)
lemma unify_fin_comm: "set (unify_fin inp p q) = set (unify_fin inp q p)"
  by (induction inp p q rule: unify_fin.induct) auto

lemma unify_fin_no_false_deadlock:
  "unify_fin (\<lambda>_. [1, 2 :: nat]) (PRecv ''coin'') (PSend ''coin'' (3 :: nat)) = [Vis (''coin'', 3)]"
  by simp

end
