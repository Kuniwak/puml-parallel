"""Writes LANGUAGE.jsonl, the requests of one session of the
natural-language glue of each language that the conformance test asks of
both csdfbmc.nl_glue and the Go glue (csdf/bmc/nlglue): the shared forms
rendered and their renderings lifted, in marker versions 2 and 1; those
renderings mutated, to reach the errors and the near misses; literals of
every kind; lint; and malformed requests.

    python3 csdf/bmc/nlglue/testdata/conformance/generate.py

It leaves out requests whose answer is a message of Python's that its
versions word differently, such as an unhashable op. It runs from the
repository root, reading csdfbmc.nl_glue only to know the
texts to lift; the answers are the test's.
"""
import json
import os
import random
import sys

sys.path.insert(0, os.getcwd())
from csdfbmc import nl_glue  # noqa: E402

HERE = os.path.dirname(os.path.abspath(__file__))
FORMS = os.path.join("csdfbmc", "tests", "marker_forms.json")
HOLE = nl_glue._HOLE


def atom_of(text, primed):
    pieces = HOLE.split(text)
    return {"text": pieces[0::2], "holes": [int(h) for h in pieces[1::2]], "primed": primed}


def literals():
    return [0, -1, 7, 10 ** 30, 1.0, -0.0, 0.5, 1e16, 1e-5, 123456.789, 1.5e300, "a", "", "it's", 'say "hi"', "back\\slash",
            "tab\tnew\nline", "\u0001", "日本語", "\u2028", True, False, None]


def main():
    with open(FORMS, encoding="utf-8") as f:
        forms = json.load(f)
    rng = random.Random(20261206)
    for language in ("ja", "en"):
        glue = nl_glue.Glue(language)
        v1 = glue.spellings["1"]
        lines = [
            {"op": "render", "form": {"eq": [{"arg": 0}, {"arg": 1}]}, "role": "guard", "primed": [False, False]},
            {"op": "hello", "protocol": 2},
            {"op": "hello"},
            {"op": "hello", "protocol": 3.0},
            {"op": "hello", "protocol": 3},
        ]
        texts = []
        for case in forms:
            form, primed = case["form"], case["primed"]
            lines.append({"op": "render", "form": form, "role": "guard", "primed": primed})
            try:
                texts.append((glue.spelling.text(form), primed))
            except Exception:
                pass
            try:
                texts.append((v1.text(form), primed, "1"))
            except Exception:
                pass
        for t in list(texts):
            text, primed = t[0], t[1]
            markers = t[2] if len(t) > 2 else None
            request = {"op": "lift", "atom": atom_of(text, primed), "role": "guard"}
            if markers:
                request["markers"] = markers
            lines.append(request)
            for _ in range(4):
                chars = list(text)
                k = rng.randrange(len(chars) + 1)
                kind = rng.randrange(5)
                if kind == 0 and chars:
                    del chars[min(k, len(chars) - 1)]
                elif kind == 1:
                    chars.insert(k, rng.choice(["{|", "|}", "[|", "|]", "(|", "|)", "<|", "|>", "\\[|", " and ", " かつ ", "、", ", "]))
                elif kind == 2 and len(chars) > 1:
                    i = rng.randrange(len(chars) - 1)
                    chars[i], chars[i + 1] = chars[i + 1], chars[i]
                elif kind == 3:
                    chars.insert(k, rng.choice(["x", " ", "0", "\"", "1.5", "-", "〔", "〕", "⟦", "⟧"]))
                else:
                    chars = chars[:k]
                mutated = "".join(chars)
                if HOLE.sub("", mutated).count("\ue000") or HOLE.sub("", mutated).count("\ue001"):
                    continue
                lines.append({"op": "lift", "atom": atom_of(mutated, primed), "role": "post", "markers": markers or "2"})
        for v in literals():
            for form in ({"eq": [{"arg": 0}, {"value": v}]}, {"at": [{"value": v}, "S"]}):
                lines.append({"op": "render", "form": form, "role": "guard", "primed": [False]})
                try:
                    lines.append({"op": "lift", "atom": atom_of(glue.spelling.text(form), [False]), "role": "guard"})
                except Exception:
                    pass
        for text in ("{|$0 equals 1e5|}", "{|$0は1e5に等しい|}", "{|$0 equals NaN|}", "{|$0は-Infinityに等しい|}", "{|$0 equals 1e400|}",
                     "{|$0 equals 01|}", "{|$0 equals \"\\u00e9\"|}", "{|$0 equals [1]|}", "{|$0 equals -0.0|}", "{|$0は-0.0に等しい|}",
                     "{|$0 equals entry $1 of $2|}", "{|$0は$2 の $1 番目に等しい|}", "{|$0 equals ‘x’|}", "〔$0は1に等しい〕", "⟦$0 equals 1⟧",
                     "[|a|] and [|b|]", "[|a|] かつ [|b|]", "[|a [|b|] c|]", "plain text", "a \\{| escaped", "{|", "|}", "{|nothing like it|}",
                     "{|$0 is in the state <|A|> or <|B|> or <|C|>|}", "{|$0は<|A|>か<|B|>のいずれかの状態にある|}",
                     "{|{|$0 is empty|}, where $1 is 1, $1 is 2|}", "{|{|$0は空である|}、ただし $1 は 1、$1 は 2|}",
                     "{|$0 is empty|} and {|$0 is empty|}", "{|$0は空である|} かつ {|$0は空である|}", "{|$0 equals $1|} and (|[|a|] and [|b|]|)"):
            pieces = text.split("$")
            source = pieces[0] + "".join(f"\ue000{p[0]}\ue001{p[1:]}" for p in pieces[1:])
            for markers in ("2", "1"):
                lines.append({"op": "lift", "atom": atom_of(source, [False, True, False]), "role": "guard", "markers": markers})
        tagged = [{"tuple": [1, 2]}, {"tuple": [1]}, {"tuple": []}, {"set": [1, 1, 2]}, {"set": []}, {"map": [["a", 1], ["a", 2]]},
                  {"instance": {"fields": [["x", 1]], "at": ["V", "U", "V"], "views": ["U", "V"]}}, {"other": 1}, [1], {"tuple": 1}]
        for v in tagged:
            lines.append({"op": "render", "form": {"eq": [{"arg": 0}, {"value": v}]}, "role": "guard", "primed": [False]})
        for text, role in (("$0 is positive", "guard"), ("$0 is [| odd |]", "guard"), ("$0 is [| odd", "guard"), ("$0 is odd |]", "post"),
                           ("$0 ends \\", "guard"), ("$0 is \\[| odd", "guard"), ("x", "other"), ("x", None), ("{|x|}", "guard")):
            pieces = text.split("$")
            source = pieces[0] + "".join(f"\ue000{p[0]}\ue001{p[1:]}" for p in pieces[1:])
            lines.append({"op": "lint", "atom": atom_of(source, [False]), "role": role})
        for text, role in (("the states one more than $0", "post"), ("[| the next of $0", "post"), ("x", "guard"), ("x", None)):
            pieces = text.split("$")
            source = pieces[0] + "".join(f"\ue000{p[0]}\ue001{p[1:]}" for p in pieces[1:])
            lines.append({"op": "lint_function", "atom": atom_of(source, [False]), "role": role})
        lines.append({"op": "lint_function", "atom": atom_of("the next of \ue0000\ue001", [True]), "role": "post"})
        lines.append({"op": "lint_function", "atom": atom_of("[| the next of \ue0000\ue001", [True]), "role": "post"})
        lines.append({"op": "lint_function", "atom": {"text": ["x"], "holes": []}, "role": "post"})
        lines += [
            {"op": "lint_function", "atom": [], "role": "post"},
            {"op": "lint", "atom": {"text": ["a\ue000"], "holes": [], "primed": []}, "role": "guard"},
            {"op": "lint", "atom": {"text": ["a", "b"], "holes": [], "primed": []}, "role": "guard"},
            {"op": "lint", "atom": {"text": ["a", "b"], "holes": [True], "primed": [False]}, "role": "guard"},
            {"op": "lint", "atom": {"text": ["a", "b"], "holes": [-1], "primed": [False]}, "role": "guard"},
            {"op": "lint", "atom": {"text": ["a"], "primed": []}, "role": "guard"},
            {"op": "lint", "atom": [], "role": "guard"},
            {"op": "lint", "role": "guard"},
            {"op": "lint", "atom": {"text": ["a"], "holes": [], "primed": []}},
            {"op": "render", "role": "guard", "primed": []},
            {"op": "render", "form": {"eq": [{"arg": 0}]}, "role": "guard", "primed": [False]},
            {"op": "render", "form": {"eq": [{"arg": 0}, {"arg": 3}]}, "role": "guard", "primed": [False]},
            {"op": "render", "form": {"index": {"map": {"arg": 0}, "key": {"arg": 0}}}, "role": "guard", "primed": [False]},
            {"op": "render", "form": {"nothing": []}, "role": "guard", "primed": []},
            {"op": "render", "form": {"eq": 1}, "role": "guard", "primed": []},
            {"op": "render", "form": {"exists": {"type": "T"}}, "role": "guard", "primed": []},
            {"op": "render", "form": {"exists": {"type": "T|>", "bound": 0, "body": {"atom": {"text": ["x"], "holes": [], "primed": []}}}}, "role": "guard", "primed": [False]},
            {"op": "render", "form": {"eq": [{"arg": 0}, {"term": {"text": ["f(", ")"], "holes": [0], "primed": [False]}}]}, "role": "guard", "primed": [False]},
            {"op": "render", "form": {"eq": [{"arg": 0}, {"what": 1}]}, "role": "guard", "primed": [False]},
            {"op": "render", "form": {"at": [{"arg": 0}, 5]}, "role": "guard", "primed": [False]},
            {"op": "render", "form": {"and": [{"and": [{"empty": [{"arg": 0}]}]}]}, "role": "guard", "primed": [False]},
            {"op": "render", "form": {"atom": {"text": ["x [| y"], "holes": [], "primed": []}}, "role": "guard", "primed": []},
            {"op": "render", "form": {"atom": {"text": ["plain"], "holes": [], "primed": []}}, "role": "guard", "primed": []},
            {"op": "render", "form": {"empty": [{"arg": 0}]}, "role": "guard", "primed": 5},
            {"op": "render", "form": {"atom": {"text": ["p"], "holes": [], "primed": []}}, "role": "guard", "primed": 5},
            {"op": "render", "form": {"empty": [{"arg": 0}]}, "role": "guard", "primed": [False], "values": [[{"bad": 1}]]},
            {"op": "lift", "atom": {"text": ["{|x|}"], "holes": [], "primed": []}, "role": "guard", "markers": "3"},
            {"op": "lift", "atom": {"text": ["{|x|}"], "holes": [], "primed": []}, "role": "guard", "markers": 2},
            {"op": "lift", "atom": {"text": ["{|x|}"], "holes": [], "primed": []}, "role": "guard", "markers": None},
            {"op": "lift", "atom": {"text": ["{|x|}"], "holes": []}, "role": "guard"},
            {"op": "lift", "atom": {"text": ["plain"], "holes": []}, "role": "guard"},
            {"op": "lift", "atom": {"text": ["{|", " is empty|}"], "holes": [0], "primed": [{"value": 1}]}, "role": "guard"},
            {"op": "guard", "atom": {"text": ["x"], "holes": [], "primed": []}, "values": [[1]]},
            {"op": "guard", "values": [[{"tuple": "x"}]]},
            {"op": "ghosts", "envs": [{"a": {"set": [1]}}]},
            {"op": "ghosts", "envs": [[1]]},
            {"op": None},
            {},
            [1, 2],
            "text",
        ]
        with open(os.path.join(HERE, language + ".jsonl"), "w", encoding="utf-8") as f:
            for line in lines:
                f.write(json.dumps(line, ensure_ascii=False) + "\n")
            # Lines no JSON of Python writes.
            f.write('{"op": "lift", "atom": {"text": ["{|$ equals NaN|}"], "holes": [], "primed": []}, "role": "guard", "dup": 1, "dup": 2}\n')
            f.write('{"op": "render", "form": {"eq": [{"arg": 0}, {"value": NaN}]}, "role": "guard", "primed": [false]}\n')
            f.write('{"op": "render", "form": {"eq": [{"arg": 0}, {"value": 1E+2}]}, "role": "guard", "primed": [false]}\n')
            f.write('{"op": "render", "form": {"eq": [{"arg": 0}, {"value": "\\ud83d\\ude00\\u00e9"}]}, "role": "guard", "primed": [false]}\n')


main()
