import CsdfValue

-- DEFS the conformance session is started with: defs answers it
-- verbatim, "ü", a tab	and a quote " included.
def Val.num : Val → Int
  | .ValInt i => i
  | _ => 0
