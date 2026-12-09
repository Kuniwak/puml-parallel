"""Writes lint.jsonl, the requests of one session of the Lean glue
(csdf/bmc/leanglue) that its lint test asks, started with CsdfDefs.lean as its
DEFS, with broken.lean and without DEFS: atoms that parse as terms of Lean,
those that do not, those that parse only under the syntax CsdfDefs.lean
declares, or would but for a command lint skips, and malformed requests.
Only the Lean glue answers lint, so the answers, defs.answers,
broken.answers and nodefs.answers, are its own, written by the test with
-update and read by a person.

    python3 csdf/bmc/leanglue/testdata/lint/generate.py
"""
import json
import os
import re

HERE = os.path.dirname(os.path.abspath(__file__))
HOLE = re.compile(r"\$(\d+)")


def atom(text, primed):
    pieces = HOLE.split(text)
    return {"text": pieces[0::2], "holes": [int(h) for h in pieces[1::2]], "primed": primed}


GOOD = ["$0 > 0", "csdf_eq $0 (Val.ValInt 0)", "csdf_at $0 [\"Busy\", \"Done\"]", "csdf_eq $0 $1 ∧ (csdf_empty $0 ∧ ($1 > 0))",
        "Full $0 ∧ $1 = $2", "¬Full $0", "$1 = .ValInt ($0.num + $2.num)", "Count $0 yen50 + $1.num ≤ MAX_COINS",
        "Plus $0 $1 (KEY $2) 1 ∧ $3 = $3", "∀ x, x ∈ $0 → x > 0", "fun x => x + $0", "if $0 then $1 else $2", "\"鍵\" = $0",
        "$10 = $11", "$0 = 1\n  ∧ $1 = 2"]
UNDER_DEFS = ["$0 ⊕ $1 = ‖$2‖", "within $0 of $1 ∧ $2 = $3", "⊞$0 = ⊟$1", "♯$0 ≈≈ $1", "⊠$0", "⊡$0", "♮ = $0"]
BROKEN = ["$0 >", "($0 > 0", "$0 > 0)", "∧ $0", "$0 ⊕", "‖$0", "within $0", "$0 $1 =", "let x := in x", "\"open", "", "  ",
          "fun => $0", "$0 = 1 2 )", "$0 >\n0 +", "(鍵 ∧ $0", "$0 = 1 ∧ ∧ $1 = 2"]
FUNCTIONS = ["Next $0", "{s | s.n = $0 + 1}", "[{n := $0 + 1}]"]


def main():
    primed = [False] * 12
    lines = [{"op": "lint", "atom": atom("$0 > 0", primed), "role": "guard"}, {"op": "hello", "protocol": 3}]
    lines += [{"op": "lint", "atom": atom(t, primed), "role": "guard"} for t in GOOD + UNDER_DEFS + BROKEN]
    lines += [
        {"op": "lint", "atom": atom("$0 = $1", [False, True]), "role": "post"},
        {"op": "lint", "atom": atom("$0 > 0", [False]), "role": "other"},
        {"op": "lint", "atom": atom("$0 > 0", [False])},
        {"op": "lint", "role": "guard"},
        {"op": "lint", "atom": {"text": ["a", "b"], "holes": [], "primed": []}, "role": "guard"},
        {"op": "lint", "atom": {"text": ["a"], "primed": []}, "role": "guard"},
        {"op": "lint", "atom": [], "role": "guard"},
    ]
    lines += [{"op": "lint_function", "atom": atom(t, primed), "role": "post"} for t in FUNCTIONS + ["$0 ⊕"]]
    lines += [
        {"op": "lint_function", "atom": atom("Next $0", [True]), "role": "post"},
        {"op": "lint_function", "atom": atom("$0 ⊕", [True]), "role": "post"},
        {"op": "lint_function", "atom": {"text": ["Next"], "holes": []}, "role": "post"},
        {"op": "lint_function", "atom": atom("Next $0", [False]), "role": "guard"},
        {"op": "lint_function", "atom": atom("Next $0", [False])},
        {"op": "lint_function", "atom": [], "role": "post"},
    ]
    with open(os.path.join(HERE, "lint.jsonl"), "w", encoding="utf-8") as f:
        for line in lines:
            f.write(json.dumps(line, ensure_ascii=False) + "\n")


main()
