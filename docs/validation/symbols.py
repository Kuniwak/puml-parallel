"""The symbols of Isabelle's theory files written as the characters Isabelle shows for them (etc/symbols of Isabelle), as
the documents write the theories."""
import re

CHARACTERS = {"inter": "∩", 
    "And": "⋀", "Longrightarrow": "⟹", "Rightarrow": "⇒", "and": "∧", "circ": "∘", "close": "›", "dots": "…", "equiv": "≡",
    "exists": "∃", "forall": "∀", "in": "∈", "kappa": "κ", "lambda": "λ", "le": "≤", "leftarrow": "←",
    "longleftrightarrow": "⟷", "longrightarrow": "⟶", "lparr": "⦇", "mapsto": "↦", "not": "¬", "noteq": "≠", "notin": "∉",
    "open": "‹", "or": "∨", "rparr": "⦈", "sigma": "σ", "subseteq": "⊆", "tau": "τ", "times": "×", "union": "∪", "Union": "⋃",
}


def rendered(theory):
    """The theory text with every symbol as its character; a KeyError for a symbol CHARACTERS lacks."""
    return re.sub(r"\\<(\^?\w+)>", lambda m: CHARACTERS[m[1]], theory)
