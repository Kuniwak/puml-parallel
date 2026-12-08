theory CsdfDefs
  imports Csdf_Value
begin

(* DEFS the handshake session is started with: defs answers it verbatim,
   "ü", a tab	and a quote " included. *)
fun num :: "val \<Rightarrow> int" where
  "num (ValInt i) = i" | "num _ = 0"

end
