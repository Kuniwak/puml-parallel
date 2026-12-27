(* 内部表現の上の演算の、表示的意味による正しさ。

   演算の対象の内部表現のトレースと安定失敗に、CSP の文献の関数（CSP_Denotation_Proofs）を施したものが、
   演算の結果の内部表現のトレースと安定失敗に等しい。
   演算の正しさの定理（IR_Ops_Proofs）は、結果の遷移系が、遷移系の上の演算子を施したものと強双模倣であることを述べる。
   この理論の定理は、その演算子の定義によらずに、演算の結果を外から観測したときの意味を定める。 *)
theory IR_Denotation_Proofs imports IR_Operand_Proofs CSP_Denotation_Proofs begin

context ist_builtin begin

(* 内部表現のトレースと安定失敗。 *)
definition denotes_traces :: "ir \<Rightarrow> _ event list set" where
  "denotes_traces M = lts_traces (denotes_init M) (denotes_step M) (denotes_term M)"

definition denotes_failures :: "ir \<Rightarrow> (_ event list \<times> _ event set) set" where
  "denotes_failures M = lts_failures (denotes_init M) (denotes_step M) (denotes_term M)"

(* 並行合成。安定失敗は、終端の辺が出る状態からほかの辺が出ないという不変条件（ends_apart）を使う。 *)
theorem parallel_denotation:
  assumes o: "operand L" "operand R" and ok: "parallel S L R = Ok Q"
  shows "denotes_traces Q = par_traces (named S) (denotes_traces L) (denotes_traces R)"
    and "ends_apart L \<Longrightarrow> ends_apart R \<Longrightarrow> denotes_failures Q = par_failures (named S) (denotes_failures L) (denotes_failures R)"
proof -
  note b = ist_parallel.parallel_correct[OF operand_parallel[OF o ok]]
  show "denotes_traces Q = par_traces (named S) (denotes_traces L) (denotes_traces R)"
    unfolding denotes_traces_def bisimilar_traces[OF b] by (rule par_traces_denotation)
  assume e: "ends_apart L" "ends_apart R"
  show "denotes_failures Q = par_failures (named S) (denotes_failures L) (denotes_failures R)"
    unfolding denotes_failures_def bisimilar_failures[OF b] by (rule par_failures_denotation[OF ir_ends_alone[OF e(1)] ir_ends_alone[OF e(2)]])
qed

(* 隠蔽。 *)
theorem hide_denotation:
  assumes "hide H M = Ok M'"
  shows "denotes_traces M' = hide_traces (named H) (denotes_traces M)"
    and "denotes_failures M' = hide_failures (named H) (denotes_failures M)"
  unfolding denotes_traces_def denotes_failures_def hide_correct[OF assms] by (rule hide_traces_denotation hide_failures_denotation)+

(* 改名。 *)
theorem rename_denotation:
  assumes "rename_events R M = Ok M'" "receives_declared M"
  shows "denotes_traces M' = rename_traces (new_event R) (denotes_traces M)"
    and "denotes_failures M' = rename_failures (new_event R) (denotes_failures M)"
  unfolding denotes_traces_def denotes_failures_def rename_correct[OF assms] by (rule rename_traces_denotation rename_failures_denotation)+

end

end
