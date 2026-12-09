"""Writes lift.jsonl, the requests of one session of the Isabelle glue
(csdf/bmc/isabelleglue) that its lift test asks of it, and the reference
glue, csdfglue-isabelle-noprover (csdf/bmc/proverglue), answers: every atom
the render test's answers hold, lifted back, and atoms written by hand,
markers and not, well formed and not.

    python3 csdf/bmc/isabelleglue/testdata/lift/generate.py

It runs from the repository root, after the render test's answers are
written; the answers are the test's.
"""
import json
import os

HERE = os.path.dirname(os.path.abspath(__file__))
RENDERED = os.path.join(HERE, "..", "render", "render.answers")


def source_atom(text, primed):
    """The atom of text, each $N a hole reading the argument N."""
    pieces = text.split("$")
    return {"text": [pieces[0]] + [p[1:] for p in pieces[1:]], "holes": [int(p[0]) for p in pieces[1:]], "primed": primed}


AND = "\\<and>"
HAND = [
    # markers
    "csdf_eq $0 (ValInt 0)", "csdf_eq $0 (ValInt (-12))", "csdf_at $0 [''Busy'', ''Done'']",
    "csdf_eq $0 (ValString [CHR 0xE6, CHR 0x97, CHR 0xA5])", "csdf_eq $0 (ValBool True)",
    "csdf_eq $0 (ValFloat False 3 (-1))", "csdf_eq $0 (ValFloat False 0 0)",
    "csdf_eq $0 (ValArray [ValBool True, ValString ''a''])", "csdf_eq $0 (ValDict [(''a'', ValInt 1), (''b'', ValInt 2)])",
    "csdf_eq $0 (csdf_field $1 ''a'')", "csdf_eq $0 (csdf_index $1 $2)",
    f"csdf_empty $0 {AND} csdf_empty $1", f"csdf_empty $0 {AND} ($1 > 0)", f"$0 > 0 {AND} $1 < 3",
    f"(csdf_empty $0 {AND} csdf_empty $1)", f"csdf_hide (csdf_empty $0 {AND} ($1 > 0)) $1",
    "csdf_let ($0 > 0) [($0, (csdf_index $1 $2))]", f"csdf_exists ''T'' $1 (csdf_empty $0 {AND} ($1 > 0))",
    "csdf_eq  $0   (ValInt 0)", "csdf_eq $0 (f $1)",
    # opaque atoms
    "plain text", "x = csdf_eq_not", f"$0 > 0 \\<or> $1 < 3", f"csdf_empty $0 \\<or> csdf_empty $1", "f (csdf_empty $0)",
    f"\\<forall>x. csdf_empty $0 {AND} x", "%x. csdf_empty $0", f"a {AND} (b \\<or> c)",
    # errors
    "csdf_nothing $0", "csdf_eq $0", "csdf_eq $0 $1 $2", "csdf_index $0 $1", f"csdf_index $0 $1 {AND} csdf_empty $0",
    "csdf_at $0 []", "csdf_at $0 (''A'')", "csdf_eq $0 (ValInt 0", "csdf_eq $0 (ValInt 0))", f"csdf_empty $0 {AND}",
    f"csdf_empty $0 {AND} {AND} csdf_empty $1", "csdf_hide () $1", "csdf_let ($0 > 0) []",
    "csdf_let ($0 > 0) [($0, ($1)), ($0, ($2))]", "csdf_eq $0 (ValString ''open)",
]


def main():
    lines = [{"op": "hello", "protocol": 3}]
    with open(RENDERED, encoding="utf-8") as f:
        for answer in map(json.loads, f):
            if "atom" in answer:
                lines.append({"op": "lift", "atom": answer["atom"], "role": "guard"})
    for text in HAND:
        lines.append({"op": "lift", "atom": source_atom(text, [False, True, False]), "role": "guard"})
    with open(os.path.join(HERE, "lift.jsonl"), "w", encoding="utf-8") as f:
        for line in lines:
            f.write(json.dumps(line, ensure_ascii=False) + "\n")


main()
