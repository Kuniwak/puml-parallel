(* 3. Guard evaluation: the guard analyser's leaves, combined by the connective tree,
   agree with the guard evaluator. In both modes the guard is a function to bool,
   so this file states the rule once; ../finite checks it on the example. *)
theory Guard imports "../../common/infinite/Model" begin

fun evaluate :: "gtree \<Rightarrow> bool list \<Rightarrow> bool" where
  "evaluate (Leaf i) ls = (i < length ls \<and> ls ! i)"
| "evaluate (And ts) ls = (\<forall>t \<in> set ts. evaluate t ls)"
| "evaluate (Or ts) ls = (\<exists>t \<in> set ts. evaluate t ls)"
| "evaluate (Not t) ls = (\<not> evaluate t ls)"

locale analysed_model = model init events bind guard trans
  for init :: "'s \<Rightarrow> bool" and events :: "'s \<Rightarrow> 'e \<Rightarrow> 'u \<Rightarrow> bool"
  and bind :: "'s \<Rightarrow> 'u \<Rightarrow> 'c ev \<Rightarrow> bool" and guard and trans +
  fixes tree   :: "'e \<Rightarrow> gtree"
    and leaves :: "'e \<Rightarrow> 's \<Rightarrow> 'c ev \<Rightarrow> bool list"
  assumes consistent: "guard e s b = evaluate (tree e) (leaves e s b)"

end
