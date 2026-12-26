(* CSP の演算子の例と反例。 *)
theory CSP_Examples imports CSP_Proofs begin

(* 反例：SKIP □ b → STOP は条件 ends_alone を満たさず、a → SKIP との並行合成の安定失敗は、FDR の並行合成と異なる。
   状態は、どちらも True から始まり、1つのイベントで False に遷移する。
   SKIP □ b → STOP は True で終了でき、a → SKIP は False で終了できる。 *)
definition skip_or_b :: "(bool, string) step" where "skip_or_b s e s' \<longleftrightarrow> s \<and> e = Visible ''b'' \<and> \<not> s'"
definition a_skip :: "(bool, string) step" where "a_skip s e s' \<longleftrightarrow> s \<and> e = Visible ''a'' \<and> \<not> s'"

lemma "\<not> ends_alone skip_or_b (\<lambda>s. s)"
  unfolding ends_alone_def skip_or_b_def by blast

(* FDR では、左側が Ω に遷移した後の状態が b を拒否する。 *)
lemma "([], {Visible ''b''}) \<in> lts_failures (fdr_init (\<lambda>s. s) (\<lambda>s. s)) (fdr_par {} skip_or_b (\<lambda>s. s) a_skip Not) fdr_term"
proof -
  let ?st = "fdr_par {} skip_or_b (\<lambda>s. s) a_skip Not"
  have a: "lts_after ?st (Some True, Some True) [] (None, Some True)"
    by (rule after_tau[of ?st, OF fdr_par.end_left]) simp
  have n: "\<not> ?st (None, Some True) b c" if "b \<noteq> Visible ''a''" for b c
    using that by (auto simp: a_skip_def fdr_par.simps)
  have "lts_refuses ?st fdr_term (None, Some True) {Visible ''b''}"
    unfolding lts_refuses_def lts_stable_def using n by simp
  then show ?thesis by (intro failuresI[OF _ a]) (auto simp: fdr_init_def)
qed

(* この理論の並行合成では、b は起こせるままである。 *)
lemma "([], {Visible ''b''}) \<notin> lts_failures (lts_both (\<lambda>s. s) (\<lambda>s. s)) (lts_par {} skip_or_b a_skip) (lts_both (\<lambda>s. s) Not)"
proof -
  let ?st = "lts_par {} skip_or_b a_skip"
  have n: "s = (True, True)" if "lts_after ?st (True, True) [] s" for s
    using that by (cases rule: lts_after.cases) (auto simp: lts_par_def skip_or_b_def a_skip_def)
  have "?st (True, True) (Visible ''b'') (False, True)" by (simp add: lts_par_def skip_or_b_def)
  then have "\<not> lts_refuses ?st (lts_both (\<lambda>s. s) Not) (True, True) {Visible ''b''}" unfolding lts_refuses_def by blast
  with n show ?thesis unfolding lts_failures_def by (auto simp: lts_both_def)
qed

(* 反例：SKIP ||| STOP は終了しないので、STOP は、終了しうる P に対しては単位元でない。 *)
lemma "[Tick] \<in> lts_traces (\<lambda>_::unit. True) no_step (\<lambda>_. True)
     \<and> [Tick] \<notin> lts_traces (lts_both (\<lambda>_::unit. True) (\<lambda>_::unit. True)) (lts_par {} no_step no_step) (lts_both (\<lambda>_. True) (\<lambda>_. False))"
proof
  show "[Tick] \<in> lts_traces (\<lambda>_::unit. True) no_step (\<lambda>_. True)"
    unfolding lts_traces_def using lts_after.nil[of no_step "()"] by auto
  have "\<not> lts_after st s [Tick] s'" for st :: "('x, 'y) step" and s s'
  proof
    assume "lts_after st s [Tick] s'"
    then show False by (induction s "[Tick] :: 'y event list" s' rule: lts_after.induct) simp_all
  qed
  then show "[Tick] \<notin> lts_traces (lts_both (\<lambda>_::unit. True) (\<lambda>_::unit. True)) (lts_par {} no_step no_step) (lts_both (\<lambda>_. True) (\<lambda>_. False))"
    unfolding lts_traces_def by (simp add: lts_both_def)
qed

(* 1つのイベント e を起こして止まる遷移系と、2つの状態のどちらでも何も起こさない遷移系。状態は True から始まる。 *)
definition once :: "'a \<Rightarrow> (bool, 'a) step" where "once e s b s' \<longleftrightarrow> s \<and> b = Visible e \<and> \<not> s'"

(* 反例：内部イベントは同期しないので、内部イベントをもつ P と STOP の並行合成は、すべてのイベントで同期しても遷移をもつ。 *)
lemma "lts_par UNIV (lts_hide {''a''} (once ''a'')) no_step (True, ()) (Tau (Some ''a'')) (False, ())"
  by (auto simp: lts_par_def lts_relabel_def once_def intro: exI[of _ "Visible ''a''"])

(* 反例：同期するイベント a を隠蔽すると、並行合成に分配しない。
   先に合成すると、a を起こさない相手がいるので何も起こらない。先に隠蔽すると、内部イベントが一方だけで起こる。 *)
lemma "\<not> lts_hide {''a''} (lts_par {''a''} (once ''a'') no_step) (True, ()) (Tau (Some ''a'')) (False, ())
     \<and> lts_par {''a''} (lts_hide {''a''} (once ''a'')) (lts_hide {''a''} no_step) (True, ()) (Tau (Some ''a'')) (False, ())"
proof
  have "\<not> lts_par {''a''} (once ''a'') (no_step :: (unit, string) step) s b s'" for s b s'
    by (auto simp: lts_par_def once_def no_step_def)
  thus "\<not> lts_hide {''a''} (lts_par {''a''} (once ''a'') no_step) (True, ()) (Tau (Some ''a'')) (False, ())"
    by (simp add: lts_relabel_def)
  show "lts_par {''a''} (lts_hide {''a''} (once ''a'')) (lts_hide {''a''} no_step) (True, ()) (Tau (Some ''a'')) (False, ())"
    by (auto simp: lts_par_def lts_relabel_def once_def intro: exI[of _ "Visible ''a''"])
qed

(* 反例：2つのイベント a と b を同じ名前 c にする改名は、並行合成に分配しない。
   a と b は同期しないが、改名した後の c は同期する。 *)
lemma "\<not> lts_rename (\<lambda>_. ''c'') (lts_par {''a'', ''b''} (once ''a'') (once ''b'')) (True, True) (Visible ''c'') (False, False)
     \<and> lts_par {''c''} (lts_rename (\<lambda>_. ''c'') (once ''a'')) (lts_rename (\<lambda>_. ''c'') (once ''b'')) (True, True) (Visible ''c'') (False, False)"
proof
  have "\<not> lts_par {''a'', ''b''} (once ''a'') (once ''b'') s b s'" for s b s'
    by (auto simp: lts_par_def once_def)
  thus "\<not> lts_rename (\<lambda>_. ''c'') (lts_par {''a'', ''b''} (once ''a'') (once ''b'')) (True, True) (Visible ''c'') (False, False)"
    by (simp add: lts_relabel_def)
  have r: "lts_rename (\<lambda>_. ''c'') (once e) True (Visible ''c'') False" for e :: string
    unfolding lts_relabel_def once_def by (rule exI[of _ "Visible e"]) simp
  show "lts_par {''c''} (lts_rename (\<lambda>_. ''c'') (once ''a'')) (lts_rename (\<lambda>_. ''c'') (once ''b'')) (True, True) (Visible ''c'') (False, False)"
    by (simp add: lts_par_def r)
qed

end
