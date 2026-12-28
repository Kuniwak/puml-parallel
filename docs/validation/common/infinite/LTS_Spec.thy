(* ラベル付き遷移システム（LTS）：状態の型 's と、初期状態の条件 init、遷移 step、\<checkmark> を起こす状態の条件 term からなる。
   この理論は、LTS の到達可能な状態・トレース・安定失敗を定める。 *)
theory LTS_Spec imports Main begin

(* イベント（FDR の Event）。'a は可視イベントの型であり、図のイベントとチャネルごとに1つの構成子をもち、
   チャネルの構成子の引数は、図が宣言したそのチャネルのフィールドの型の値である。 *)
datatype 'a event =
    Visible 'a       (* 可視イベント *)
  | Tau "'a option"  (* 内部イベント：Some に元のイベント（隠す前の可視イベント）をもつ *)
  | Tick             (* \<checkmark> *)

(* 遷移の型：step s b s' は、状態 s からイベント b により状態 s' に遷移することを表す。 *)
type_synonym ('s, 'a) step = "'s \<Rightarrow> 'a event \<Rightarrow> 's \<Rightarrow> bool"

(* 到達可能な状態：init を満たす状態から、step による0回以上の遷移で到達できる状態。 *)
inductive lts_reach :: "('s \<Rightarrow> bool) \<Rightarrow> ('s, 'a) step \<Rightarrow> 's \<Rightarrow> bool" for init step where
  start: "init s \<Longrightarrow> lts_reach init step s"
| succ:  "lts_reach init step s \<Longrightarrow> step s b s' \<Longrightarrow> lts_reach init step s'"

(* 可視イベントの列による遷移：lts_after step s t s' は、状態 s から、可視イベントの列 t を起こして状態 s' に至ることを表す。
   内部イベントは、列に現れない。 *)
inductive lts_after :: "('s, 'a) step \<Rightarrow> 's \<Rightarrow> 'a event list \<Rightarrow> 's \<Rightarrow> bool" for step where
  nil: "lts_after step s [] s"
| tau: "step s (Tau x) s' \<Longrightarrow> lts_after step s' t s'' \<Longrightarrow> lts_after step s t s''"
| vis: "step s (Visible a) s' \<Longrightarrow> lts_after step s' t s'' \<Longrightarrow> lts_after step s (Visible a # t) s''"

(* トレース：初期状態から起こせる可視イベントの列。その列を経て至る状態が \<checkmark> を起こす場合は、列の末尾に \<checkmark> を加えた列もトレースである。 *)
definition lts_traces :: "('s \<Rightarrow> bool) \<Rightarrow> ('s, 'a) step \<Rightarrow> ('s \<Rightarrow> bool) \<Rightarrow> 'a event list set" where
  "lts_traces init step term = {t. \<exists>s0 s. init s0 \<and> lts_after step s0 t s}
     \<union> {t @ [Tick] | t. \<exists>s0 s. init s0 \<and> lts_after step s0 t s \<and> term s}"

(* 安定な状態：内部イベントの遷移をもたない状態。 *)
definition lts_stable :: "('s, 'a) step \<Rightarrow> 's \<Rightarrow> bool" where
  "lts_stable step s \<longleftrightarrow> (\<nexists>x s'. step s (Tau x) s')"

(* 状態が拒否する集合：安定な状態 s は、s が起こさないイベントだけからなる集合 X を拒否する。X は内部イベントを含まない。 *)
definition lts_refuses :: "('s, 'a) step \<Rightarrow> ('s \<Rightarrow> bool) \<Rightarrow> 's \<Rightarrow> 'a event set \<Rightarrow> bool" where
  "lts_refuses step term s X \<longleftrightarrow> lts_stable step s \<and> (\<forall>x. Tau x \<notin> X)
     \<and> (Tick \<in> X \<longrightarrow> \<not> term s)
     \<and> (\<forall>a. Visible a \<in> X \<longrightarrow> (\<nexists>s'. step s (Visible a) s'))"

(* 安定失敗：トレースと、内部イベントを含まない集合 X の組。次の3種類がある。
   1. トレースと、そのトレースを経て至る安定な状態が拒否する X の組。
   2. トレースと、\<checkmark> を含まない X の組。ただし、そのトレースを経て至る状態が \<checkmark> を起こす場合に限る。
   3. \<checkmark> で終わるトレースと、任意の X の組。 *)
definition lts_failures :: "('s \<Rightarrow> bool) \<Rightarrow> ('s, 'a) step \<Rightarrow> ('s \<Rightarrow> bool) \<Rightarrow> ('a event list \<times> 'a event set) set" where
  "lts_failures init step term =
     {(t, X). \<exists>s0 s. init s0 \<and> lts_after step s0 t s \<and> lts_refuses step term s X}
   \<union> {(t, X). \<exists>s0 s. init s0 \<and> lts_after step s0 t s \<and> term s \<and> Tick \<notin> X \<and> (\<forall>x. Tau x \<notin> X)}
   \<union> {(t @ [Tick], X) | t X. \<exists>s0 s. init s0 \<and> lts_after step s0 t s \<and> term s \<and> (\<forall>x. Tau x \<notin> X)}"

end
