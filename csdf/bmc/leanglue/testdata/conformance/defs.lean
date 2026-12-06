-- DEFS the conformance session is started with: prelude answers it
-- verbatim, "ü", a tab	and a quote " included.
def Val.num : Val → Int
  | .ValInt i => i
  | _ => 0
