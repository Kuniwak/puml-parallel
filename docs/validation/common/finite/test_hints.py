"""hints.py keeps what GLUE_ja.md asks of HINTS and IR_COMMANDS_ja.md of csdfirhints: the hints are right of the edge."""
import itertools
import unittest

import load  # noqa: F401  (the import path)
from csdf_text import read
from hints import csdfirhints, every, override, python_hints

VALUES = (0, 1, 2)
ENV = {"s": lambda **vs: vs, "poststate": lambda **vs: vs, "choices": lambda n: [n, 0], "inc": lambda n: n + 1, "gone": lambda n: {}, "add_one": lambda n, m: [{"n": n + 1, "m": m}]}


def an_edge(guard="", post="", send="", recv=(), src=("n", "m"), dst=("n", "m")):
    return {"recv_vars": list(recv), "src_vars": list(src), "dst_vars": list(dst), "dst_state": "s", "guard": guard, "send": send, "post": post}


def steps(e):
    """What the edge e does at each pre-state and each received value: the values sent and of the guard, and the post-states."""
    out = {}
    for vs in itertools.product(VALUES, repeat=len(e["src_vars"])):
        s = dict(zip(e["src_vars"], vs))
        for xs in itertools.product(VALUES, repeat=len(e["recv_vars"])):
            env = {**ENV, **s, **dict(zip(e["recv_vars"], xs))}
            out[vs, xs] = (s, eval(e["send"] or "0", {**ENV, **s}), bool(eval(e["guard"] or "True", env)),
                           eval(e["post"], env) if e["post"] else [{v: s[v] for v in e["dst_vars"]}])
    return out


def right(e, hints):
    """Whether the pair hints has the meaning of ANNOTATION_ja.md in the edge e."""
    reads, writes = hints
    ss = steps(e)
    for (_, xs), (s, send, g, ts) in ss.items():
        if g and any(t.get(v) != s.get(v) for t in ts for v in set(e["src_vars"] + e["dst_vars"]) - set(writes)):
            return False
        for (_, ys), (s2, send2, g2, ts2) in ss.items():
            if xs == ys and all(s[v] == s2[v] for v in reads):
                seen = [{tuple(t.get(v) for v in writes) for t in us} for us in (ts, ts2)]
                if send != send2 or g != g2 or g and seen[0] != seen[1]:
                    return False
    return True


EDGES = [(an_edge("n < m", '[{"n": n + 1, "m": m}]'), (["n", "m"], ["n"])),
         (an_edge("", '[{"n": n, "m": m}]'), ([], [])),
         (an_edge("n > 0", '[{"n": x, "m": m} for x in choices(n)]'), (["n"], ["n"])),
         (an_edge("", '[{"n": n, "m": m} for n in choices(m)]'), (["n", "m"], ["n"])),
         (an_edge("", '[{"n": n, "m": m}]', recv=["n"]), ([], ["n"])),
         (an_edge("", '[{"n": 0, "m": m}, {"n": n, "m": m}]'), (["n"], ["n"])),
         (an_edge("", '[{"n": n, "n": 0, "m": m}]'), ([], ["n"])),
         (an_edge("", "add_one(n, m)"), (["n", "m"], ["n", "m"])),
         (an_edge("", '[{**{"m": m}, "n": 0}]'), (["n", "m"], ["n", "m"])),
         (an_edge("n > 0", ""), (["n"], [])),
         (an_edge("", '[{"n": n, "m": m}]', send="m"), (["m"], [])),
         (an_edge("", "[{}]", dst=[]), ([], ["n", "m"])),
         (an_edge("", '[{"n": n, "k": inc(m)}]', dst=["n", "k"]), (["m"], ["k", "m"])),
         (an_edge("n < m", "[s(n=n + 1, m=m)]"), (["n", "m"], ["n"])),
         (an_edge("", "[poststate(n=x, m=m) for x in choices(n)]"), (["n"], ["n"])),
         (an_edge("", "[s(n=0, m=m), s(n=n, m=m)]"), (["n"], ["n"])),
         (an_edge("", '[s(**{"n": 0, "m": m})]'), (["n", "m"], ["n", "m"])),
         (an_edge("", "add_one(n=n, m=m)"), (["n", "m"], ["n", "m"])),
         (an_edge("", "[gone(n=n)]", src=["n"], dst=[]), (["n"], ["n"]))]


class PythonHintsTest(unittest.TestCase):
    def test_the_hints_of_the_edges(self):
        for e, expected in EDGES:
            with self.subTest(e["post"]):
                self.assertEqual(python_hints(e), expected)

    def test_the_hints_are_right(self):
        for e, _ in EDGES:
            with self.subTest(e["post"]):
                self.assertTrue(right(e, python_hints(e)))
                self.assertTrue(right(e, every(e["src_vars"], e["dst_vars"])))

    def test_a_text_out_of_the_syntax_reads_and_writes_every_variable(self):
        self.assertEqual(python_hints(an_edge("n <", "")), (["n", "m"], ["n", "m"]))

    def test_counterexample_the_occurring_names_as_the_reads_and_fewer_writes_are_not_right(self):
        e = an_edge("", '[{"n": 0, "m": n}]')
        self.assertFalse(right(e, ([], ["n", "m"])))
        self.assertFalse(right(e, (["n"], ["n"])))


def subsets(vs):
    return [list(c) for k in range(len(vs) + 1) for c in itertools.combinations(vs, k)]


class OverrideTest(unittest.TestCase):
    """A declaration right by ANNOTATION_ja.md, whose undeclared writes stand for every variable, and any right answer of
    the glue make right hints."""

    def declarations(self, e):
        vs = every(e["src_vars"], e["dst_vars"])[1]
        for w in subsets(vs) + [None]:
            for r in subsets(e["src_vars"]) + [None]:
                if right(e, (e["src_vars"] if r is None else r, vs if w is None else w)):
                    yield r, w

    def answers(self, e):
        return [(r, w) for r in subsets(e["src_vars"]) for w in subsets(every(e["src_vars"], e["dst_vars"])[1]) if right(e, (r, w))]

    def test_a_right_declaration_and_a_right_answer_make_right_hints(self):
        for e, _ in EDGES:
            for d in self.declarations(e):
                for h in self.answers(e):
                    self.assertTrue(right(e, override(d, h)), (e, d, h))

    def test_counterexample_declared_writes_wider_than_the_answer_taken_as_they_are_break_its_reads(self):
        e = an_edge("", '[{"n": 0, "m": m}]')
        answer, declared = python_hints(e), (None, ["n", "m"])
        self.assertTrue(right(e, (["n", "m"], declared[1])))
        self.assertFalse(right(e, (answer[0], declared[1])))
        self.assertEqual(override(declared, answer), ([], ["n"]))


TEXT = """@startuml
' CSDF-LANG python isabelle
state "S" as s
s : python: n ; int
s : isabelle: n ; int
s : python: m ; int
s : isabelle: m ; int
[*] --> s : python: tau ;  ; [s(n=0, m=0)]
[*] --> s : isabelle: tau ;  ; n' = 0 \\<and> m' = 0
%ss --> s : python: inc ;  ; [s(n=n + 1, m=m)]
s --> s : isabelle: inc ;  ; n' = n + 1 \\<and> m' = m
@enduml
"""


class CommandTest(unittest.TestCase):
    def hints(self, declaration="", methods=(python_hints, None)):
        e = csdfirhints(read(TEXT % declaration), methods)["edges"][0]
        return [(h["reads"], h["writes"]) for h in e["hints"]], e["declared_hints"]

    def test_the_answer_of_the_glue_becomes_the_hints_of_its_representation(self):
        self.assertEqual(self.hints()[0], [(["n"], ["n"]), (["n", "m"], ["n", "m"])])

    def test_the_hints_of_a_diagram_read_are_those_its_declaration_makes_of_every_variable(self):
        self.assertEqual(self.hints("' CSDF-HINT-WRITES n\n", (None, None)),
                         ([(["n", "m"], ["n"])] * 2, {"reads": None, "writes": ["n"]}))

    def warned(self, declaration, methods=(python_hints, None)):
        out = []
        csdfirhints(read(TEXT % declaration), methods, lambda *w: out.append(w))
        return out

    def test_a_declared_write_the_answer_lacks_is_ignored_with_a_warning(self):
        self.assertEqual(self.hints("' CSDF-HINT-WRITES n m\n")[0][0], (["n"], ["n"]))
        [(edge, lang, names)] = self.warned("' CSDF-HINT-WRITES n m\n")
        self.assertEqual((edge["name"]["type"], lang, names), ("WRITTEN", "python", ["m"]))

    def test_no_warning_without_an_ignored_declaration(self):
        for d in ("", "' CSDF-HINT-WRITES n\n", "' CSDF-HINT-WRITES\n", "' CSDF-HINT-READS n m\n"):
            with self.subTest(d):
                self.assertEqual(self.warned(d), [])
        self.assertEqual(self.warned("' CSDF-HINT-WRITES n m\n", (None, None)), [])

    def test_a_declaration_overrides_the_answer_and_stays(self):
        self.assertEqual(self.hints("' CSDF-HINT-READS n m\n"),
                         ([(["n", "m"], ["n"]), (["n", "m"], ["n", "m"])], {"reads": ["n", "m"], "writes": None}))


if __name__ == "__main__":
    unittest.main()
