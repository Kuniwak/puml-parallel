"""Writes render.jsonl, the requests of one session of the Isabelle glue
(csdf/bmc/isabelleglue) that its render test asks of it, and the reference
glue, csdfglue-isabelle-noprover (csdf/bmc/proverglue), answers: the shared
forms (csdfbmc/tests/marker_forms.json), literals of every kind, the tagged
values of the wire, and malformed forms.

    python3 csdf/bmc/isabelleglue/testdata/render/generate.py

It runs from the repository root; the answers are the test's.
"""
import json
import os

HERE = os.path.dirname(os.path.abspath(__file__))
FORMS = os.path.join("csdfbmc", "tests", "marker_forms.json")


def atom(text, holes, primed):
    return {"text": text, "holes": holes, "primed": primed}


def literals():
    return [0, -1, 7, 10 ** 30, -(10 ** 30), 1.0, -0.0, 0.5, -0.25, 1e16, 1e-5, 123456.789, 1.5e300, 5e-324,
            2.2250738585072014e-308, 0.1, 1 / 3, "a", "", "it's", 'say "hi"', "back\\slash", "tab\tnew\nline",
            "\u0001", "\u007f", "日本語", "~", True, False, [], [1, "a"], {}, {"b": 1, "a": [True]}]


def main():
    with open(FORMS, encoding="utf-8") as f:
        forms = json.load(f)
    lines = [{"op": "hello", "protocol": 3}]
    for case in forms:
        lines.append({"op": "render", "form": case["form"], "role": "guard", "primed": case["primed"]})
    for v in literals():
        for form in ({"eq": [{"arg": 0}, {"value": v}]}, {"at": [{"value": v}, "S"]}):
            lines.append({"op": "render", "form": form, "role": "guard", "primed": [False]})
    for v in ({"tuple": [1, 2]}, {"tuple": []}, {"set": [1, 2]}, {"map": [["b", 1], ["a", 2]]}, {"map": [[1, 1]]}):
        lines.append({"op": "render", "form": {"eq": [{"arg": 0}, {"value": v}]}, "role": "guard", "primed": [False]})
    lines += [
        {"op": "render", "form": {"eq": [{"arg": 0}, {"arg": 1}]}, "role": "guard"},
        {"op": "render", "form": {"eq": [{"arg": 0}]}, "role": "guard", "primed": [False]},
        {"op": "render", "form": {"eq": [{"arg": -1}, {"arg": 0}]}, "role": "guard", "primed": [False]},
        {"op": "render", "form": {"nothing": []}, "role": "guard", "primed": []},
        {"op": "render", "form": {"eq": [], "ne": []}, "role": "guard", "primed": []},
        {"op": "render", "form": {"index": {"map": {"arg": 0}, "key": {"arg": 0}}}, "role": "guard", "primed": [False]},
        {"op": "render", "form": {"exists": {"type": 1, "bound": 0, "body": {"atom": atom(["x"], [], [])}}}, "role": "guard", "primed": [False]},
        {"op": "render", "form": {"at": [{"arg": 0}]}, "role": "guard", "primed": [False]},
        {"op": "render", "form": {"atom": atom(["a", "b"], [], [])}, "role": "guard", "primed": []},
        {"op": "render", "form": {"and": []}, "role": "guard", "primed": []},
    ]
    with open(os.path.join(HERE, "render.jsonl"), "w", encoding="utf-8") as f:
        for line in lines:
            f.write(json.dumps(line, ensure_ascii=False) + "\n")
        f.write('{"op": "render", "form": {"eq": [{"arg": 0}, {"value": NaN}]}, "role": "guard", "primed": [false]}\n')


main()
