"""The diagrams of the requests and the responses in ANIMATION_JSON_ja.md and DIFFTEST_JSON_ja.md against the prototypes:
the event req_<method> of a diagram is followed by the event res_<field> that names the field of the response.

Counterexample: a diagram that answers CLOSE by a view passes for one read without the prototype."""
import json
import os
import re
import unittest

import load  # noqa: F401  (the import path)
import csdf_text
import drivers
from anim import FIELDS, Animation
from typed import Defs
from typed_examples import COIN_BOX, LINKED

DOCS = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "..")
M = COIN_BOX.model
IDLE0, C2 = {"state_id": "Idle", "vars": {"n": 0}}, {"type": "CHANNEL", "name": "coin", "value": 2}
KINDS = {"ir": "model", "phase": "view"}  # the response whose name is none of its fields: by a field that it alone has


def document(name):
    with open(os.path.join(DOCS, name), encoding="utf-8") as f:
        return f.read()


def diagrams(name):
    """{name: the IR JSON} of the diagrams of the document."""
    texts = re.findall(r"^```plantuml\n(@startuml.*?@enduml)\n```$", document(name), re.S | re.M)
    return {m["name"]: m for m in map(csdf_text.read, texts)}


def edges(b):
    """The edges with an event pattern: the start edge of a diagram that is no local one has none."""
    return b.get("start_edges", []) + b["edges"] + b["end_edges"]


def answers(b):
    """{method: the responses that may come right after its request} of a diagram without its promoted ones."""
    named = [(e.get("src"), e["pattern"]["name"], e.get("dst")) for e in edges(b) if e.get("pattern", {}).get("name")]
    return {n[4:].upper(): {r[4:] for s, r, _ in named if s == dst} for _, n, dst in named if n.startswith("req_")}


def kind(response):
    [k] = [KINDS.get(f, f) for f in response if f in {*KINDS, "states", "sessions", "closed", "edges", "events", "holds", "leaves", "error"}
           and not (f == "events" and "phase" in response)]
    return {k}


def methods(name, mode=""):
    """The methods of the type Request of the document, those of another mode left out."""
    t = document(name)
    t = t[t.index("type Request"):t.index("type Response")]
    return {m for line in t.split("\n") for m in re.findall(r'"method": "(\w+)"', line) if "のみ" not in line or mode + "モードのみ" in line}


class AnimationProtocolTest(unittest.TestCase):
    def setUp(self):
        [m] = diagrams("ANIMATION_JSON_ja.md").values()
        [p] = m["promotes"].values()
        self.drawn = {**answers(m), **answers(csdf_text.local_of(p))}

    def test_every_method_is_drawn(self):
        self.assertEqual(set(self.drawn), methods("ANIMATION_JSON_ja.md") | {"REJECTED"})
        self.assertEqual(set(self.drawn), set(FIELDS) | {"REJECTED"})

    def test_the_prototype_answers_as_drawn(self):
        a = Animation(COIN_BOX, Defs(LINKED))
        for method, fields in (("NEW", {}), ("SHOW", {}), ("CHOOSE", {"choice": 0}), ("BACK", {}), ("LIST", {}), ("CLOSE", {})):
            with self.subTest(method):
                self.assertEqual(kind(a.handle({"version": 1, "method": method, **fields})), self.drawn[method])
        self.assertEqual(kind(a.handle({"version": 1, "method": "SHOW"})), self.drawn["REJECTED"])


class DifftestProtocolTest(unittest.TestCase):
    def test_every_method_of_a_mode_is_drawn(self):
        ds = diagrams("DIFFTEST_JSON_ja.md")
        for name, mode in (("difftest_finite", "有限"), ("difftest_infinite", "無限")):
            with self.subTest(name):
                self.assertEqual(set(answers(ds[name])), methods("DIFFTEST_JSON_ja.md", mode) | {"REJECTED"})

    def test_the_prototype_of_the_finite_mode_answers_as_drawn(self):
        drawn = answers(diagrams("DIFFTEST_JSON_ja.md")["difftest_finite"])
        at = {"edge": next(M.name(e) for s, e, _ in M.edges if s == "Idle"), "state": IDLE0}
        for method, fields in drivers.DIFFTEST_FIELDS.items():
            with self.subTest(method):
                req = {"version": 1, "method": method, **{k: v for k, v in {**at, "event": C2}.items() if k in fields}}
                [line] = drivers.difftest_lines(COIN_BOX, Defs(LINKED), [json.dumps(req)])
                self.assertEqual(kind(json.loads(line)), drawn[method])
        [line] = drivers.difftest_lines(COIN_BOX, Defs(LINKED), ['{"version": 1, "method": "FLY"}'])
        self.assertEqual(kind(json.loads(line)), drawn["REJECTED"])


if __name__ == "__main__":
    unittest.main()
