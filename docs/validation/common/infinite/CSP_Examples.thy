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

end
