"""Writes lean.jsonl, the requests of one session of the Lean proof glue
that the conformance test asks of both csdfglue-lean-noprover, the reference
glue (csdf/bmc/proverglue), and the Lean glue (csdf/bmc/leanglue), each
started with CsdfDefs.lean as its DEFS:
the shared forms rendered and their renderings lifted; those renderings
mutated, to reach the errors and the near misses; literals of every kind;
define, defs and prelude, no request now; and malformed requests.

    python3 csdf/bmc/leanglue/testdata/conformance/generate.py

It leaves out lint, which only the Lean glue answers (testdata/lint), and
requests whose answer is a message of Python's that its versions word
differently, such as an unhashable op. It runs from the repository root,
asking csdfglue-lean-noprover (go run) only to know the texts to lift; the
answers are the test's.
"""
import json
import os
import random
import subprocess

HERE = os.path.dirname(os.path.abspath(__file__))
FORMS = os.path.join("csdfbmc", "tests", "marker_forms.json")


class Markers:
    """The renderings of csdfglue-lean-noprover, one session of it."""

    def __init__(self):
        self.glue = subprocess.Popen(["go", "run", "./tools/csdfglue-lean-noprover"], stdin=subprocess.PIPE,
                                     stdout=subprocess.PIPE, text=True, encoding="utf-8")
        self.ask({"op": "hello", "protocol": 3})

    def ask(self, request):
        self.glue.stdin.write(json.dumps(request, ensure_ascii=False) + "\n")
        self.glue.stdin.flush()
        return json.loads(self.glue.stdout.readline())

    def render(self, form, primed):
        """The atom form renders as, raising ValueError when it renders as none."""
        answer = self.ask({"op": "render", "form": form, "role": "guard", "primed": primed})
        if "atom" not in answer:
            raise ValueError(answer.get("error"))
        return answer["atom"]


def atom(text, holes, primed):
    return {"text": text, "holes": holes, "primed": primed}


def source_atom(text, primed):
    """The atom of text, each $N a hole reading the argument N."""
    pieces = text.split("$")
    holes = [int(p[0]) for p in pieces[1:]]
    return atom([pieces[0]] + [p[1:] for p in pieces[1:]], holes, primed)


def shown(a):
    return a["text"][0] + "".join(f"${h}{t}" for h, t in zip(a["holes"], a["text"][1:]))


def literals():
    return [0, -1, 7, 10 ** 30, -(10 ** 30), 1.0, -0.0, 0.5, -0.25, 1e16, 1e-5, 123456.789, 1.5e300, 5e-324, 2.2250738585072014e-308,
            0.1, 1 / 3, 9007199254740993.0, "a", "", "it's", 'say "hi"', "back\\slash", "tab\tnew\nline", "\u0001", "\u007f",
            "日本語", "\u2028", True, False, None]


def main():
    with open(FORMS, encoding="utf-8") as f:
        forms = json.load(f)
    rng = random.Random(20261206)
    markers = Markers()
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
    texts = []
    for case in forms:
        form, primed = case["form"], case["primed"]
        lines.append({"op": "render", "form": form, "role": "guard", "primed": primed})
        try:
            texts.append((markers.render(form, primed), primed))
        except Exception:
            pass
    for rendered, primed in texts:
        lines.append({"op": "lift", "atom": rendered, "role": "guard"})
        text = shown(rendered)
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
    for v in literals():
        for form in ({"eq": [{"arg": 0}, {"value": v}]}, {"at": [{"value": v}, "S"]}, {"at": [{"arg": 0}, v]}):
            lines.append({"op": "render", "form": form, "role": "guard", "primed": [False]})
            try:
                lines.append({"op": "lift", "atom": markers.render(form, [False]), "role": "guard"})
            except Exception:
                pass
    for text in ("csdf_eq $0 (Val.ValInt 01)", "csdf_eq $0 (Val.ValInt (-0))", "csdf_eq $0 (Val.ValInt (-12))", "csdf_eq $0 (Val.ValInt ²)",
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
                 "a ∧ (b", "a ∧ b)", "\"s ∧ t\" ∧ u", "\"open ∧ u", "\\<and> x"):
        lines.append({"op": "lift", "atom": source_atom(text, [False, True, False]), "role": "guard"})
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
