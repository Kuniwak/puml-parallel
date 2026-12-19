(* 5. The stable failures of a model, defined operationally. *)
theory Failures imports "../../4/infinite/Traces" begin

context model begin

definition stable :: "'s \<Rightarrow> bool" where
  "stable s \<longleftrightarrow> \<not> (\<exists>s'. step s ETau s')"

(* A stable state refuses X when it can take no event of X. *)
definition refuses :: "'s \<Rightarrow> ('h \<times> 'v option) ev set \<Rightarrow> bool" where
  "refuses s X \<longleftrightarrow> stable s \<and> ETau \<notin> X
     \<and> (ETick \<in> X \<longrightarrow> \<not> terminates s)
     \<and> (\<forall>a. EVis a \<in> X \<longrightarrow> \<not> (\<exists>s'. step s (EVis a) s'))"

definition failures :: "(('h \<times> 'v option) ev list \<times> ('h \<times> 'v option) ev set) set" where
  "failures =
     {(t, X). \<exists>s0 s. init s0 \<and> after s0 t s \<and> refuses s X}
   \<union> {(t, X). \<exists>s0 s. init s0 \<and> after s0 t s \<and> terminates s \<and> ETick \<notin> X \<and> ETau \<notin> X}
   \<union> {(t @ [ETick], X) | t X. \<exists>s0 s. init s0 \<and> after s0 t s \<and> terminates s}"

(* Every trace of a failure is a trace of the model. *)
theorem failures_traces: "(t, X) \<in> failures \<Longrightarrow> t \<in> traces"
  unfolding failures_def traces_def by blast

end

end
