(* 3. Guard evaluation: the guard analyser's leaves, combined by the guard's tree,
   agree with the guard evaluator. In both modes the guard is a function to bool,
   so this file states the rule once; ../finite checks it on the example. *)
theory Guard imports "../../common/infinite/Model" begin

fun evaluate :: "gtree \<Rightarrow> bool list \<Rightarrow> bool" where
  "evaluate (Leaf i) ls = (i < length ls \<and> ls ! i)"
| "evaluate (Op f ts) ls = f (map (\<lambda>t. evaluate t ls) ts)"

fun leaf_ids :: "gtree \<Rightarrow> nat list" where
  "leaf_ids (Leaf i) = [i]"
| "leaf_ids (Op f ts) = concat (map leaf_ids ts)"

(* A tree whose leaves are all Leaf 0 is not numbered once it has two leaves. *)
lemma "leaf_ids (Op (list_all id) [Leaf 0, Leaf 0]) \<noteq> [0..<2]"
  by (simp add: upt_rec)

locale analysed_model = model init state_id edges name pattern guard trans
  for init :: "'s \<Rightarrow> bool" and state_id :: "'s \<Rightarrow> 'sid"
  and edges :: "('sid \<times> 'e \<times> 'sid option) list" and name :: "'e \<Rightarrow> string" and pattern :: "'e \<Rightarrow> ('h, 'v) pat"
  and guard and trans +
  fixes tree   :: "'e \<Rightarrow> gtree"
    and leaves :: "'e \<Rightarrow> 's \<Rightarrow> ('h \<times> 'v option) ev \<Rightarrow> bool list"
  assumes numbered: "leaf_ids (tree e) = [0..<length (leaves e s b)]"
    and consistent: "guard e s b = evaluate (tree e) (leaves e s b)"

end
