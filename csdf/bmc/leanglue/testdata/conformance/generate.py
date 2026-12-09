"""Writes lean.jsonl, the requests of one session of the Lean proof glue
that the conformance test asks of both csdfglue-lean-noprover, the reference
glue (csdf/bmc/proverglue), and the Lean glue (csdf/bmc/leanglue), each
started with CsdfDefs.lean as its DEFS:
the shared forms rendered; literals of every kind; define, defs and
prelude, no request now; and malformed requests. The atoms they render
are lifted back by the lift test (testdata/lift).

    python3 csdf/bmc/leanglue/testdata/conformance/generate.py

It leaves out lint, which only the Lean glue answers (testdata/lint), and
requests whose answer is a message of Python's that its versions word
differently, such as an unhashable op. It runs from the repository root;
the answers are the test's.
"""
import json
import os

HERE = os.path.dirname(os.path.abspath(__file__))
FORMS = os.path.join("csdfbmc", "tests", "marker_forms.json")


def atom(text, holes, primed):
    return {"text": text, "holes": holes, "primed": primed}


def literals():
    return [0, -1, 7, 10 ** 30, -(10 ** 30), 1.0, -0.0, 0.5, -0.25, 1e16, 1e-5, 123456.789, 1.5e300, 5e-324, 2.2250738585072014e-308,
            0.1, 1 / 3, 9007199254740993.0, "a", "", "it's", 'say "hi"', "back\\slash", "tab\tnew\nline", "\u0001", "\u007f",
            "日本語", "\u2028", True, False, None]


def main():
    with open(FORMS, encoding="utf-8") as f:
        forms = json.load(f)
    lines = [
        {"op": "render", "form": {"eq": [{"arg": 0}, {"arg": 1}]}, "role": "guard", "primed": [False, False]},
        {"op": "hello", "protocol": 2},
        {"op": "hello"},
        {"op": "hello", "protocol": 3.0},
        {"op": "hello", "protocol": 3},
        {"op": "defs"},
        {"op": "prelude"},
        {"op": "define", "target": "lean", "atom": atom(["", " > ", ""], [0, 1], [False, True]), "params": ["x", "y'"]},
        {"op": "define", "atom": atom(["Full ", ""], [0], [True]), "params": ["stock'"]},
        {"op": "define", "atom": atom(["true"], [], []), "params": []},
        {"op": "define", "target": "isabelle", "atom": atom(["x"], [], []), "params": []},
        {"op": "define", "target": 3, "atom": atom(["x"], [], []), "params": []},
        {"op": "define", "function": "Plus", "params": ["m'", "m", "k", "n"]},
        {"op": "define", "function": "F", "params": []},
        {"op": "define", "type": "Stock", "params": []},
        {"op": "define", "atom": atom(["x"], [], [])},
        {"op": "define", "params": []},
        {"op": "define", "atom": atom(["", ""], [2], [False]), "params": ["x"]},
        {"op": "define", "atom": atom(["", ""], [0], [False]), "params": {"a": "x"}},
        {"op": "define", "atom": {"holes": []}, "params": []},
        {"op": "guard", "atom": atom(["x"], [], []), "values": [[1]]},
        {"op": "symmetric", "atom": atom(["x"], [], [])},
    ]
    for case in forms:
        lines.append({"op": "render", "form": case["form"], "role": "guard", "primed": case["primed"]})
    for v in literals():
        for form in ({"eq": [{"arg": 0}, {"value": v}]}, {"at": [{"value": v}, "S"]}, {"at": [{"arg": 0}, v]}):
            lines.append({"op": "render", "form": form, "role": "guard", "primed": [False]})
    tagged = [{"tuple": [1, 2]}, {"tuple": [1]}, {"tuple": []}, {"set": [1, 1, 2]}, {"set": []}, {"map": [["a", 1], ["a", 2]]},
              {"map": [["b", 1], ["a", {"tuple": [1.5]}]]}, {"map": [[1, 1]]}, {"map": []},
              {"instance": {"fields": [["x", 1]], "at": ["V", "U", "V"], "views": ["U", "V"]}}, {"other": 1}, [1], {"tuple": 1}]
    for v in tagged:
        lines.append({"op": "render", "form": {"eq": [{"arg": 0}, {"value": v}]}, "role": "guard", "primed": [False]})
    lines += [
        {"op": "render", "role": "guard", "primed": []},
        {"op": "render", "form": {"eq": [{"arg": 0}, {"arg": 1}]}, "role": "guard"},
        {"op": "render", "form": {"eq": [{"arg": 0}]}, "role": "guard", "primed": [False]},
        {"op": "render", "form": {"eq": [{"arg": 0}, {"arg": 3}]}, "role": "guard", "primed": [False]},
        {"op": "render", "form": {"eq": [{"arg": -1}, {"arg": 0}]}, "role": "guard", "primed": [False]},
        {"op": "render", "form": {"eq": [{"arg": True}, {"arg": 0}]}, "role": "guard", "primed": [False]},
        {"op": "render", "form": {"eq": [{"arg": 1.5}, {"arg": 0}]}, "role": "guard", "primed": [False]},
        {"op": "render", "form": {"index": {"map": {"arg": 0}, "key": {"arg": 0}}}, "role": "guard", "primed": [False]},
        {"op": "render", "form": {"nothing": []}, "role": "guard", "primed": []},
        {"op": "render", "form": {"eq": 1}, "role": "guard", "primed": []},
        {"op": "render", "form": {"eq": [], "ne": []}, "role": "guard", "primed": []},
        {"op": "render", "form": [], "role": "guard", "primed": []},
        {"op": "render", "form": {"exists": {"type": "T"}}, "role": "guard", "primed": []},
        {"op": "render", "form": {"exists": [1]}, "role": "guard", "primed": []},
        {"op": "render", "form": {"exists": {"type": 1, "bound": 0, "body": {"atom": atom(["x"], [], [])}}}, "role": "guard", "primed": [False]},
        {"op": "render", "form": {"exists": {"type": "T\"", "bound": 0, "body": {"atom": atom(["x"], [], [])}}}, "role": "guard", "primed": [False]},
        {"op": "render", "form": {"eq": [{"arg": 0}, {"term": atom(["f ", ""], [0], [False])}]}, "role": "guard", "primed": [False]},
        {"op": "render", "form": {"eq": [{"arg": 0}, {"what": 1}]}, "role": "guard", "primed": [False]},
        {"op": "render", "form": {"eq": [{"arg": 0}, {"arg": 0, "value": 1}]}, "role": "guard", "primed": [False]},
        {"op": "render", "form": {"at": [{"arg": 0}]}, "role": "guard", "primed": [False]},
        {"op": "render", "form": {"at": [{"arg": 0}, 5]}, "role": "guard", "primed": [False]},
        {"op": "render", "form": {"at": {"arg": 0}}, "role": "guard", "primed": [False]},
        {"op": "render", "form": {"and": [{"and": [{"empty": [{"arg": 0}]}]}]}, "role": "guard", "primed": [False]},
        {"op": "render", "form": {"and": []}, "role": "guard", "primed": []},
        {"op": "render", "form": {"and": {"empty": [{"arg": 0}]}}, "role": "guard", "primed": [False]},
        {"op": "render", "form": {"and": [{"index": {"map": {"arg": 0}, "key": {"arg": 0}}}]}, "role": "guard", "primed": [False]},
        {"op": "render", "form": {"atom": atom(["x ∧ y"], [], [])}, "role": "guard", "primed": []},
        {"op": "render", "form": {"atom": atom(["a", "b"], [], [])}, "role": "guard", "primed": []},
        {"op": "render", "form": {"atom": {"text": ["a"], "primed": []}}, "role": "guard", "primed": []},
        {"op": "render", "form": {"atom": [1]}, "role": "guard", "primed": []},
        {"op": "render", "form": {"atom": "text"}, "role": "guard", "primed": []},
        {"op": "render", "form": {"atom": 1}, "role": "guard", "primed": []},
        {"op": "render", "form": {"empty": [{"arg": 0}]}, "role": "guard", "primed": 5},
        {"op": "render", "form": {"atom": atom(["p"], [], [])}, "role": "guard", "primed": 5},
        {"op": "render", "form": {"atom": atom(["p"], [], [])}, "role": "guard", "primed": "ab"},
        {"op": "render", "form": {"empty": [{"arg": 0}]}, "role": "guard", "primed": [1, None]},
        {"op": "render", "form": {"empty": [{"arg": 0}]}, "role": "guard", "primed": [False], "values": [[{"bad": 1}]]},
        {"op": "render", "form": {"inputs": {"function": "f", "in": 0, "fields": [1]}}, "role": "guard", "primed": [False, False]},
        {"op": "render", "form": {"let": {"body": {"atom": atom(["x"], [], [])}, "bindings": [{"hole": 0}]}}, "role": "post", "primed": [False]},
        {"op": "lift", "atom": atom(["csdf_empty ", ""], [0], [False]), "role": "guard", "markers": "3"},
        {"op": "lift", "atom": atom(["csdf_empty ", ""], [0], [False])},
        {"op": "lift", "atom": {"text": ["csdf_empty ", ""], "holes": [0]}, "role": "guard"},
        {"op": "lift", "atom": {"text": ["plain"], "holes": []}, "role": "guard"},
        {"op": "lift", "atom": {"text": ["csdf_empty ", ""], "holes": [0], "primed": [{"value": 1}]}, "role": "guard"},
        {"op": "lift", "atom": {"text": ["a", "b"], "holes": [], "primed": []}, "role": "guard"},
        {"op": "lift", "atom": {"text": ["a", "b"], "holes": [-1], "primed": []}, "role": "guard"},
        {"op": "lift", "atom": {"text": ["a", "b"], "holes": [True], "primed": []}, "role": "guard"},
        {"op": "lift", "atom": {"holes": [], "primed": []}, "role": "guard"},
        {"op": "lift", "atom": [], "role": "guard"},
        {"op": "lift", "role": "guard"},
        {"op": "guard", "values": [[{"tuple": "x"}]]},
        {"op": "ghosts", "envs": [{"a": {"set": [1]}}]},
        {"op": None},
        {"op": "hello", "protocol": 3},
        {},
        [1, 2],
        "text",
        3,
    ]
    with open(os.path.join(HERE, "lean.jsonl"), "w", encoding="utf-8") as f:
        for line in lines:
            f.write(json.dumps(line, ensure_ascii=False) + "\n")
        # Lines no JSON of Python writes.
        f.write('{"op": "lift", "atom": {"text": ["plain"], "holes": [], "primed": []}, "role": "guard", "dup": 1, "dup": 2}\n')
        f.write('{"op": "render", "form": {"eq": [{"arg": 0}, {"value": NaN}]}, "role": "guard", "primed": [false]}\n')
        f.write('{"op": "render", "form": {"eq": [{"arg": 0}, {"value": -Infinity}]}, "role": "guard", "primed": [false]}\n')
        f.write('{"op": "render", "form": {"eq": [{"arg": 0}, {"value": 1E+2}]}, "role": "guard", "primed": [false]}\n')
        f.write('{"op": "render", "form": {"eq": [{"arg": 0}, {"value": 1e400}]}, "role": "guard", "primed": [false]}\n')
        f.write('{"op": "render", "form": {"eq": [{"arg": 0}, {"value": 2.4703282292062328e-324}]}, "role": "guard", "primed": [false]}\n')
        f.write('{"op": "render", "form": {"eq": [{"arg": 0}, {"value": "\\ud83d\\ude00\\u00e9\\/"}]}, "role": "guard", "primed": [false]}\n')
        f.write('  \n')
        f.write('{"op": "defs"} {}\n')
        f.write('{"op": \n')


main()
