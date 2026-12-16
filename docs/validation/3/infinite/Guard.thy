(* 3. Guard evaluation: the guard analyser's leaves, combined by the connective tree,
   agree with the guard evaluator. In both modes the guard is a function to bool,
   so this file states the rule once; ../finite checks it on the example. *)
theory Guard imports "../../common/infinite/Model" begin

fun evaluate :: "gtree \<Rightarrow> bool list \<Rightarrow> bool" where
  "evaluate (Leaf i) ls = (i < length ls \<and> ls ! i)"
| "evaluate (And ts) ls = (\<forall>t \<in> set ts. evaluate t ls)"
| "evaluate (Or ts) ls = (\<exists>t \<in> set ts. evaluate t ls)"
| "evaluate (Not t) ls = (\<not> evaluate t ls)"

fun leaf_ids :: "gtree \<Rightarrow> nat list" where
  "leaf_ids (Leaf i) = [i]"
| "leaf_ids (And ts) = concat (map leaf_ids ts)"
| "leaf_ids (Or ts) = concat (map leaf_ids ts)"
| "leaf_ids (Not t) = leaf_ids t"

(* A tree whose leaves are all Leaf 0 is not numbered once it has two leaves. *)
lemma "leaf_ids (And [Leaf 0, Leaf 0]) \<noteq> [0..<2]"
  by (simp add: upt_rec)

locale analysed_model = model init states decl state_id edges label guard trans
  for init :: "'s \<Rightarrow> bool" and states :: "'sid list" and decl and state_id :: "'s \<Rightarrow> 'sid"
  and edges :: "('sid \<times> 'e \<times> 'sid option) list" and label :: "'e \<Rightarrow> string \<times> ('h, 'v) pat"
  and guard and trans +
  fixes tree   :: "'e \<Rightarrow> gtree"
    and leaves :: "'e \<Rightarrow> 's \<Rightarrow> ('h \<times> 'v option) ev \<Rightarrow> bool list"
  assumes numbered: "leaf_ids (tree e) = [0..<length (leaves e s b)]"
    and consistent: "guard e s b = evaluate (tree e) (leaves e s b)"

end
