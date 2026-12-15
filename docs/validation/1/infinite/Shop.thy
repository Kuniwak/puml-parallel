(* 1. The composition of the coin box and the customer (../finite/test_step.py):
   coin!3 meets coin?x and binds x := 3, with no sampling. *)
theory Shop imports "../../common/infinite/Compose" "../../common/infinite/Coin_Box" begin

interpretation shop: two_models
  cb_init "[Idle, Done]" "\<lambda>_. [(''n'', ''nat'')]" fst cb_edges cb_label cb_guard cb_trans
  "\<lambda>s. s = C0" "[C0, C1, C2]" "\<lambda>_. []" id cu_edges cu_label "\<lambda>_ _ _. True" cu_trans
  "{Coin, Vend}" .

lemma "shop.comp_step ((Idle, 0), C0) (Vis (Coin, Some 3)) ((Idle, 3), C1)"
proof -
  have "(Idle, ECoin, Some Idle) \<in> set cb_edges" "(C0, KCoin, Some C1) \<in> set cu_edges"
    by (simp_all add: cb_edges_def cu_edges_def)
  moreover have "unify (snd (cb_label ECoin)) (snd (cu_label KCoin)) = Some (PSend Coin 3)" by simp
  ultimately show ?thesis
    unfolding two_models.comp_step_def two_models.synced_def by fastforce
qed

end
