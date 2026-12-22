(* LTS の条件の反例。 *)
theory LTS_Examples imports LTS_Proofs begin

(* 反例：SKIP □ b → STOP（状態 True が、終了しうるとともに b の遷移をもつ）は、条件 ends_alone を満たさない。 *)
lemma "\<not> ends_alone (\<lambda>s e s'. s \<and> e = Visible ''b'' \<and> \<not> s') (\<lambda>s. s)"
  unfolding ends_alone_def by blast

end
