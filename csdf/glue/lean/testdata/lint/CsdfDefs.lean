import CsdfValue

-- DEFS declaring syntax, which atoms of lint.jsonl use: lint parses an atom
-- under the syntax its syntax-declaring commands declare, running none of
-- its code (the bodies of macro and elab, def and attributes are skipped).
def csdf_plus (a b : Val) : Val := a
infixl:65 " ⊕ " => csdf_plus
notation "‖" x "‖" => csdf_norm x
syntax "within " term " of " term : term
macro_rules | `(within $a of $b) => `(csdf_in $a $b)
macro "⊞" x:term:max : term => `($x + $x)
elab "⊟" x:term:max : term => Lean.Elab.Term.elabTerm x none
namespace Csdf
scoped prefix:max "♯" => csdf_count
end Csdf
open Csdf
-- Out of the scope it is declared in: atoms using it do not parse.
section Scoped
namespace Hidden
scoped notation "♮" => 0
end Hidden
end Scoped
open Nat in infix:50 " ≈≈ " => csdf_eq
-- Not taken: an attribute may run code when added, and a parser defined by
-- def is not defined, so atoms using these do not parse.
@[inherit_doc] notation "⊠" x => x
def viaDefParser : Lean.Parser.Parser := Lean.Parser.ident
syntax "⊡" viaDefParser : term
