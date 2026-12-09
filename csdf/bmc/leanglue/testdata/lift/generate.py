"""Writes lift.jsonl, the requests of one session of the Lean glue
(csdf/bmc/leanglue) that its lift test asks of it, and the reference glue,
csdfglue-lean-noprover (csdf/bmc/proverglue), answers: every atom the
conformance test's answers hold, lifted back, and mutated, to reach the
errors and the near misses; and atoms written by hand, markers and not,
well formed and not.

    python3 csdf/bmc/leanglue/testdata/lift/generate.py

It runs from the repository root, after the conformance test's answers are
written; the answers are the test's.
"""
import json
import os
import random

HERE = os.path.dirname(os.path.abspath(__file__))
RENDERED = os.path.join(HERE, "..", "conformance", "lean.answers")


def source_atom(text, primed):
    """The atom of text, each $N a hole reading the argument N."""
    pieces = text.split("$")
    return {"text": [pieces[0]] + [p[1:] for p in pieces[1:]], "holes": [int(p[0]) for p in pieces[1:]], "primed": primed}


def shown(a):
    return a["text"][0] + "".join(f"${h}{t}" for h, t in zip(a["holes"], a["text"][1:]))


HAND = [
    "csdf_eq $0 (Val.ValInt 01)", "csdf_eq $0 (Val.ValInt (-0))", "csdf_eq $0 (Val.ValInt (-12))", "csdf_eq $0 (Val.ValInt ²)",
    "csdf_eq $0 (Val.ValInt ١٢)", "csdf_eq $0 (Val.ValInt (-²))", "csdf_eq $0 (Val.ValFloat false 3 (-1))",
    "csdf_eq $0 (Val.ValFloat true 1 1100)", "csdf_eq $0 (Val.ValFloat false 1 (-1100))", "csdf_eq $0 (Val.ValFloat true 1 (-1100))",
    "csdf_eq $0 (Val.ValFloat false 2 0)", "csdf_eq $0 (Val.ValFloat true 0 0)", "csdf_eq $0 (Val.ValFloat false 0 0)",
    "csdf_eq $0 (Val.ValFloat false 9007199254740993 0)", "csdf_eq $0 (Val.ValFloat false 1 (-1074))",
    "csdf_eq $0 (Val.ValFloat false 3 (-1075))", "csdf_eq $0 (Val.ValFloat false 1 1023)", "csdf_eq $0 (Val.ValFloat false 3 1023)",
    "csdf_eq $0 (Val.ValFloat false " + str(2 ** 1100 + 1) + " 0)",
    "csdf_eq $0 (Val.ValDict [(\"b\", Val.ValInt 1), (\"a\", Val.ValInt 2)])", "csdf_eq $0 (Val.ValDict [(\"a\", Val.ValInt 1), (\"a\", Val.ValInt 2)])",
    "csdf_eq $0 (Val.ValDict [])", "csdf_eq $0 (Val.ValArray [Val.ValBool true, Val.ValString \"\\x01\"])",
    "csdf_eq $0 (Val.ValString \"\\x41\")", "csdf_eq $0 (Val.ValString \"\\n\")", "csdf_eq $0 (Val.ValString \"a\tb\")",
    "csdf_eq $0 (Val.ValString \"a$1\")", "csdf_eq $0 (Val.ValString \"open)", "csdf_eq $0 (f \\<and> x)", "csdf_eq $0 (f \\<and$1 x)",
    "csdf_at $0 []", "csdf_at $0 [\"A\",]", "csdf_at $0 [\"A\" \"B\"]", "csdf_at $0 (\"A\")", "csdf_at $0 [\"A\"]]", "csdf_at $0 [\"A\"",
    "csdf_empty $0 ∧ csdf_empty $1", "csdf_empty $0 ∧ ($1 > 0)", "$0 > 0 ∧ $1 < 3", "$0 > 0 ∨ $1 < 3", "$0 > 0 ∧ ∧ $1 < 3",
    "($0 > 0 ∧ $1 < 3)", "(csdf_empty $0 ∧ csdf_empty $1)", "csdf_empty $0 ∧", "∀ x, csdf_empty $0 ∧ x", "fun x => csdf_empty $0",
    "csdf_empty $0 ∨ csdf_empty $1", "f (csdf_empty $0)", "csdf_index $0 $1", "csdf_index $0 $1 ∧ csdf_empty $0", "csdf_nothing $0",
    "csdf_eq $0", "csdf_eq $0 $1 $2", "csdf_hide (csdf_empty $0 ∧ ($1 > 0)) $1", "csdf_hide () $1",
    "csdf_let ($0 > 0) [($0, (csdf_index $1 $2)), ($0, ($1))]", "csdf_let ($0 > 0) []", "csdf_let ($0 > 0) [($0, ($1)), ($2, ($1))]",
    "csdf_exists \"T\" $1 (csdf_empty $0 ∧ ($1 > 0))", "csdf_apply \"f\" [$0] [$1] [] [($0, $1)]", "csdf_apply \"f\" [$0] [$1] [] [($0, $1, $2)]",
    "csdf_eq  $0   (Val.ValInt 0)", "x = \"csdf_eq\"", "x = csdf_eq", "csdf_eq $0 (csdf_field $1 \"a\")", "csdf_eq $0 (csdf_empty $1)",
    "plain text", "", "  ", "a ∧ b", "(a) ∧ (b ∧ c)", "a ∧ (b ∨ c)", "if a then b else c ∧ d", "x := 1 ∧ y", "a ∧ [b, (c ∧ d)]",
    "a ∧ (b", "a ∧ b)", "\"s ∧ t\" ∧ u", "\"open ∧ u", "\\<and> x"
]


def main():
    rng = random.Random(20261206)
    lines = [{"op": "hello", "protocol": 3}]
    with open(RENDERED, encoding="utf-8") as f:
        rendered = [answer["atom"] for answer in map(json.loads, f) if "atom" in answer]
    for atom in rendered:
        lines.append({"op": "lift", "atom": atom, "role": "guard"})
    for atom in rendered:
        primed = atom["primed"]
        text = shown(atom)
        for _ in range(6):
            chars = list(text)
            k = rng.randrange(len(chars) + 1)
            kind = rng.randrange(5)
            if kind == 0 and chars:
                del chars[min(k, len(chars) - 1)]
            elif kind == 1:
                chars.insert(k, rng.choice(["(", ")", "[", "]", ",", " ∧ ", " ∨ ", "csdf_", "csdf_eq ", "\"", "\\", "Val.ValInt 1"]))
            elif kind == 2 and len(chars) > 1:
                i = rng.randrange(len(chars) - 1)
                chars[i], chars[i + 1] = chars[i + 1], chars[i]
            elif kind == 3:
                chars.insert(k, rng.choice(["x", " ", "0", "-", "(-1)", "fun", "→", "²", "١"]))
            else:
                chars = chars[:k]
            mutated = "".join(chars)
            if any(p[:1] not in list("0123456789") for p in mutated.split("$")[1:]):
                continue
            lines.append({"op": "lift", "atom": source_atom(mutated, primed), "role": "post", "markers": "1"})
    for text in HAND:
        lines.append({"op": "lift", "atom": source_atom(text, [False, True, False]), "role": "guard"})
    with open(os.path.join(HERE, "lift.jsonl"), "w", encoding="utf-8") as f:
        for line in lines:
            f.write(json.dumps(line, ensure_ascii=False) + "\n")


main()
