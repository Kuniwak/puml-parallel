(* Unbound events as patterns, and what bound events a pattern stands for.
   The value range of a receive is the channel's whole type; restrictions are guards. *)
theory Pattern imports "../../../1/infinite/Step" begin

datatype ('h, 'v) pat = PTau | PTick | PRecv 'h | PSend 'h 'v

fun binds :: "('h, 'v) pat \<Rightarrow> ('h \<times> 'v) ev \<Rightarrow> bool" where
  "binds PTau b \<longleftrightarrow> b = Tau"
| "binds PTick b \<longleftrightarrow> b = Tick"
| "binds (PRecv h) b \<longleftrightarrow> (\<exists>v. b = Vis (h, v))"
| "binds (PSend h v) b \<longleftrightarrow> b = Vis (h, v)"

(* Two models over patterns, synchronising on the channels in S. *)
locale two_models =
  m1: model init1 events1 "\<lambda>_. binds" guard1 trans1 +
  m2: model init2 events2 "\<lambda>_. binds" guard2 trans2
  for init1 :: "'s1 \<Rightarrow> bool" and events1 :: "'s1 \<Rightarrow> 'e1 \<Rightarrow> ('h, 'v) pat \<Rightarrow> bool" and guard1 trans1
  and init2 :: "'s2 \<Rightarrow> bool" and events2 :: "'s2 \<Rightarrow> 'e2 \<Rightarrow> ('h, 'v) pat \<Rightarrow> bool" and guard2 trans2 +
  fixes S :: "'h set"
begin

definition synced :: "('h \<times> 'v) ev \<Rightarrow> bool" where
  "synced b \<longleftrightarrow> (\<exists>h v. b = Vis (h, v) \<and> h \<in> S)"

(* CSP generalised parallel on the two transition relations: the meaning to reach. *)
definition par :: "'s1 \<times> 's2 \<Rightarrow> ('h \<times> 'v) ev \<Rightarrow> 's1 \<times> 's2 \<Rightarrow> bool" where
  "par s b t \<longleftrightarrow>
     (synced b \<and> m1.step (fst s) b (fst t) \<and> m2.step (snd s) b (snd t))
   \<or> (\<not> synced b \<and> m1.step (fst s) b (fst t) \<and> snd t = snd s)
   \<or> (\<not> synced b \<and> m2.step (snd s) b (snd t) \<and> fst t = fst s)"

end

end
