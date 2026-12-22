theory Glue_Spec imports IR_Ops_Spec Model_Of_IR_Spec begin

(* IST の意味関数と、その条件。
   denotes_value は値の式の、denotes_guard はガードの意味関数であり、受信変数の値 m と事前の状態変数の値 r を受ける。
   denotes_post は事後条件の意味関数であり、さらに事後の状態変数の値 r' を受ける。 *)
locale ist_denotation =
  fixes denotes_value :: "ist \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v"
    and denotes_guard :: "ist \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> bool"
    and denotes_post  :: "ist \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> bool"
  (* 受信変数の値は、m が与える値である。 *)
  assumes recv_value: "m x = Some u \<Longrightarrow> denotes_value (RecvVar x) m r = u"
    (* 連言と組み込み関数の値は、BUILTIN_ja.md が定める値である。 *)
    and guard_conj:   "denotes_guard (Conj gs) m r \<longleftrightarrow> (\<forall>g \<in> set gs. denotes_guard g m r)"
    and guard_equal:  "denotes_guard (Equal e f) m r \<longleftrightarrow> denotes_value e m r = denotes_value f m r"
    and post_conjoin: "denotes_post (Conjoin ps) m r r' \<longleftrightarrow> (\<forall>p \<in> set ps. denotes_post p m r r')"
    and post_renamevars: "denotes_post (RenameVars p vs) m r r' \<longleftrightarrow> denotes_post p m r r'"
    and post_keep:    "v \<in> dom r \<Longrightarrow> v \<in> dom r' \<Longrightarrow> denotes_post (keep_var v) m r r' \<longleftrightarrow> r' v = r v"
    (* 識別子の名前に接尾辞 x を付けた式の値は、もとの名前にもとの値を与えたときの、もとの式の値である。 *)
    and value_rename: "(\<And>n. m' (n @ x) = m n) \<Longrightarrow> (\<And>n. r' (n @ x) = r n) \<Longrightarrow> denotes_value (rename x e) m' r' = denotes_value e m r"
    and guard_rename: "(\<And>n. m' (n @ x) = m n) \<Longrightarrow> (\<And>n. r' (n @ x) = r n) \<Longrightarrow> denotes_guard (rename x g) m' r' = denotes_guard g m r"
    and post_rename:  "(\<And>n. m' (n @ x) = m n) \<Longrightarrow> (\<And>n. r' (n @ x) = r n) \<Longrightarrow> (\<And>n. s' (n @ x) = s n) \<Longrightarrow>
                       denotes_post (rename x p) m' r' s' = denotes_post p m r s"
    (* 受信変数を式に置き換えた式の値は、受信変数の値を、置き換える式の値にしたときの、もとの式の値である。
       事後条件の受信変数を置き換える式は、事後の状態変数を読まない。 *)
    and guard_substs: "denotes_guard (substs \<sigma> g) m r =
      denotes_guard g (\<lambda>n. case map_of \<sigma> n of Some t \<Rightarrow> Some (denotes_value t m r) | None \<Rightarrow> m n) r"
    and post_substs:  "(\<And>y t n c. (y, t) \<in> set \<sigma> \<Longrightarrow> (NPost, n, c) \<notin> set (names t)) \<Longrightarrow> denotes_post (substs \<sigma> p) m r r' =
      denotes_post p (\<lambda>n. case map_of \<sigma> n of Some t \<Rightarrow> Some (denotes_value t m r) | None \<Rightarrow> m n) r r'"
    (* 式の値は、式に現れない受信変数の値によらない。 *)
    and guard_frame: "(\<And>n c. (NRecv, n, c) \<in> set (names g) \<Longrightarrow> m n = m' n) \<Longrightarrow> denotes_guard g m r = denotes_guard g m' r"
    and post_frame:  "(\<And>n c. (NRecv, n, c) \<in> set (names p) \<Longrightarrow> m n = m' n) \<Longrightarrow> denotes_post p m r r' = denotes_post p m' r r'"

(* 受信変数 xs と状態変数 vs を読める場所の式 e に、名前の捕獲がないとき真。
   どの名前も束縛変数に捕獲されず、どの変数も定数と組み込み関数を捕獲せず、どの受信変数も事前の状態変数を捕獲しない。 *)
definition capture_free :: "string list \<Rightarrow> var_name list \<Rightarrow> ist \<Rightarrow> bool" where
  "capture_free xs vs e \<longleftrightarrow> set (xs @ vs) \<inter> set builtin_names = {} \<and>
     (\<forall>(k, n, c) \<in> set (names e). \<not> c \<and> (k = NConst \<longrightarrow> n \<notin> set (xs @ vs)) \<and> (k = NPre \<longrightarrow> n \<notin> set xs))"

(* 言語グルーの条件：emit がモデルに書く式の意味関数（text_ で始まる引数）は、捕獲のない IST を render した式に、IST の意味を与える。
   'exp は言語の式の型である。 *)
locale glue_meaning = ist_denotation denotes_value denotes_guard denotes_post
  for denotes_value :: "ist \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v" and denotes_guard denotes_post +
  fixes render     :: "ist \<Rightarrow> 'exp"
    and text_value :: "'exp \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v"
    and text_guard :: "'exp \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> bool"
    and text_post  :: "'exp \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> 'v env \<Rightarrow> bool"
  assumes render_value: "capture_free xs vs e \<Longrightarrow> dom m \<subseteq> set xs \<Longrightarrow> dom r \<subseteq> set vs \<Longrightarrow> text_value (render e) m r = denotes_value e m r"
    and render_guard: "capture_free xs vs g \<Longrightarrow> dom m \<subseteq> set xs \<Longrightarrow> dom r \<subseteq> set vs \<Longrightarrow> text_guard (render g) m r = denotes_guard g m r"
    and render_post:  "capture_free xs vs p \<Longrightarrow> dom m \<subseteq> set xs \<Longrightarrow> dom r \<subseteq> set vs \<Longrightarrow> dom r' \<subseteq> set vs \<Longrightarrow>
                       text_post (render p) m r r' = denotes_post p m r r'"

end
