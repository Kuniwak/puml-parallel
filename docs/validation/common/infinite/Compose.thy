(* Parallel composition as an operation on the internal representation.
   A synchronised pair of edges becomes one edge whose pattern is the two patterns unified;
   unification needs no state, since an event carries no state variable. *)
theory Compose imports "../../1/infinite/Step" begin

fun unify :: "('h, 'v) pat \<Rightarrow> ('h, 'v) pat \<Rightarrow> ('h, 'v) pat option" where
  "unify PTick PTick = Some PTick"
| "unify (PSig h) (PSig h') = (if h = h' then Some (PSig h) else None)"
| "unify (PRecv h) (PRecv h') = (if h = h' then Some (PRecv h) else None)"
| "unify (PRecv h) (PSend h' v) = (if h = h' then Some (PSend h' v) else None)"
| "unify (PSend h v) (PRecv h') = (if h = h' then Some (PSend h v) else None)"
| "unify (PSend h v) (PSend h' v') = (if h = h' \<and> v = v' then Some (PSend h v) else None)"
| "unify _ _ = None"

(* The unified pattern stands for exactly the bound events both stand for. *)
lemma unify_sound: "unify p q = Some r \<Longrightarrow> binds r b \<longleftrightarrow> binds p b \<and> binds q b"
  by (induction p q rule: unify.induct) (auto split: if_splits)

lemma unify_complete: "binds p b \<Longrightarrow> binds q b \<Longrightarrow> b \<noteq> Tau \<Longrightarrow> \<exists>r. unify p q = Some r"
  by (cases p; cases q; auto)

(* Swapping the sides gives a pattern standing for the same events: P || Q = Q || P. *)
lemma unify_comm: "unify p q = Some r \<Longrightarrow> \<exists>r'. unify q p = Some r' \<and> binds r' = binds r"
  by (cases p; cases q; auto split: if_splits simp: fun_eq_iff)

(* A send met by a receive is the send: the finite mode samples nothing, so no false deadlock. *)
lemma "unify (PRecv ''coin'') (PSend ''coin'' (3 :: nat)) = Some (PSend ''coin'' 3)"
  by simp

(* In the finite mode, only a receive met by a receive is bound by an input:
   the composition's own input for the channel. *)

locale two_models =
  m1: model init1 states1 decl1 sid1 edges1 label1 guard1 trans1 +
  m2: model init2 states2 decl2 sid2 edges2 label2 guard2 trans2
  for init1 :: "'s1 \<Rightarrow> bool" and states1 :: "'i1 list" and decl1 and sid1 :: "'s1 \<Rightarrow> 'i1"
  and edges1 :: "('i1 \<times> 'e1 \<times> 'i1 option) list" and label1 :: "'e1 \<Rightarrow> string list \<times> ('h, 'v) pat"
  and guard1 trans1
  and init2 :: "'s2 \<Rightarrow> bool" and states2 :: "'i2 list" and decl2 and sid2 :: "'s2 \<Rightarrow> 'i2"
  and edges2 :: "('i2 \<times> 'e2 \<times> 'i2 option) list" and label2 :: "'e2 \<Rightarrow> string list \<times> ('h, 'v) pat"
  and guard2 trans2 +
  fixes S :: "'h set"
begin

definition synced :: "('h \<times> 'v option) ev \<Rightarrow> bool" where
  "synced b \<longleftrightarrow> (\<exists>h v. b = Vis (h, v) \<and> h \<in> S)"

(* CSP generalised parallel on the two transition relations: the meaning to reach. *)
definition par :: "'s1 \<times> 's2 \<Rightarrow> ('h \<times> 'v option) ev \<Rightarrow> 's1 \<times> 's2 \<Rightarrow> bool" where
  "par s b t \<longleftrightarrow>
     (synced b \<and> m1.step (fst s) b (fst t) \<and> m2.step (snd s) b (snd t))
   \<or> (\<not> synced b \<and> m1.step (fst s) b (fst t) \<and> snd t = snd s)
   \<or> (\<not> synced b \<and> m2.step (snd s) b (snd t) \<and> fst t = fst s)"

(* The step of the composed model: a synchronised edge binds the unified pattern. *)
definition comp_step :: "'s1 \<times> 's2 \<Rightarrow> ('h \<times> 'v option) ev \<Rightarrow> 's1 \<times> 's2 \<Rightarrow> bool" where
  "comp_step s b t \<longleftrightarrow>
     (synced b \<and> (\<exists>e1 t1 e2 t2 r. (sid1 (fst s), e1, t1) \<in> set edges1 \<and> (sid2 (snd s), e2, t2) \<in> set edges2
        \<and> unify (snd (label1 e1)) (snd (label2 e2)) = Some r \<and> binds r b
        \<and> guard1 e1 (fst s) b \<and> trans1 e1 (fst s) b (fst t)
        \<and> guard2 e2 (snd s) b \<and> trans2 e2 (snd s) b (snd t)))
   \<or> (\<not> synced b \<and> m1.step (fst s) b (fst t) \<and> snd t = snd s)
   \<or> (\<not> synced b \<and> m2.step (snd s) b (snd t) \<and> fst t = fst s)"

lemma synced_pair:
  assumes sy: "synced b"
  shows "(\<exists>e1 t1 e2 t2 r. (sid1 (fst s), e1, t1) \<in> set edges1 \<and> (sid2 (snd s), e2, t2) \<in> set edges2
        \<and> unify (snd (label1 e1)) (snd (label2 e2)) = Some r \<and> binds r b
        \<and> guard1 e1 (fst s) b \<and> trans1 e1 (fst s) b (fst t)
        \<and> guard2 e2 (snd s) b \<and> trans2 e2 (snd s) b (snd t))
     \<longleftrightarrow> m1.step (fst s) b (fst t) \<and> m2.step (snd s) b (snd t)"
    (is "?l \<longleftrightarrow> ?r")
proof
  from sy have nt: "b \<noteq> Tau" "b \<noteq> Tick" by (auto simp: synced_def)
  { assume ?l
    then obtain e1 t1 e2 t2 r where m: "(sid1 (fst s), e1, t1) \<in> set edges1" "(sid2 (snd s), e2, t2) \<in> set edges2"
      and u: "unify (snd (label1 e1)) (snd (label2 e2)) = Some r" and br: "binds r b"
      and g: "guard1 e1 (fst s) b" "trans1 e1 (fst s) b (fst t)" "guard2 e2 (snd s) b" "trans2 e2 (snd s) b (snd t)"
      by blast
    from unify_sound[OF u] br have "binds (snd (label1 e1)) b" "binds (snd (label2 e2)) b" by auto
    with m g nt show ?r unfolding m1.step_def m2.step_def by blast }
  { assume ?r
    then obtain e1 t1 e2 t2 where m: "(sid1 (fst s), e1, t1) \<in> set edges1" "(sid2 (snd s), e2, t2) \<in> set edges2"
      and b1: "binds (snd (label1 e1)) b" and b2: "binds (snd (label2 e2)) b"
      and g: "guard1 e1 (fst s) b" "trans1 e1 (fst s) b (fst t)" "guard2 e2 (snd s) b" "trans2 e2 (snd s) b (snd t)"
      unfolding m1.step_def m2.step_def by blast
    from unify_complete[OF b1 b2 nt(1)] obtain r where u: "unify (snd (label1 e1)) (snd (label2 e2)) = Some r" by blast
    with unify_sound[OF u] b1 b2 have "binds r b" by simp
    with m u g show ?l by blast }
qed

theorem comp_step_is_par: "comp_step s b t \<longleftrightarrow> par s b t"
  unfolding comp_step_def par_def using synced_pair by blast

end

end
