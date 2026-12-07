import CsdfValue

-- DEFS declaring notation, which the atoms of lint.jsonl use: lint parses
-- an atom under it.
def csdf_plus (a b : Val) : Val := a
infixl:65 " ⊕ " => csdf_plus
notation "‖" x "‖" => csdf_norm x
syntax "within " term " of " term : term
macro_rules | `(within $a of $b) => `(csdf_in $a $b)
