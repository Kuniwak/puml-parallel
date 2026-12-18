"""csdfcspmparse of CSPM_ja.md: the grammar of the fragment, and the binding strengths of its operators, which the table
draws from FDR's. Each case is checked with the tree it gives and, as a counterexample, the tree the other binding
would give."""
import os
import re
import unittest

import load  # noqa: F401  (the import path)
from cspm import CspmError, parse


def shape(e):
    """The expression e as nested tuples, without positions: a name or a number alone, else its type and operands."""
    t = e["type"]
    if t == "NAME":
        return e["name"]
    if t in ("INT", "BOOL"):
        return e["value"]
    if t == "PAREN":
        return shape(e["expr"])
    if t == "PREFIX":
        return ("->", e["event"]["name"], shape(e["proc"]))
    if t == "APPLY":
        return (e["name"]["name"],) + tuple(shape(a) for a in e["args"])
    if t == "GUARD":
        return ("&", shape(e["cond"]), shape(e["proc"]))
    if t == "IF":
        return ("if", shape(e["cond"]), shape(e["then"]), shape(e["else"]))
    if t in ("NEG", "NOT"):
        return (t, shape(e["expr"]))
    if t == "GEN_PARALLEL":
        return ("[||]", shape(e["left"]), shape(e["sync"]), shape(e["right"]))
    if t == "HIDE":
        return ("\\", shape(e["proc"]), shape(e["set"]))
    if t == "SET":
        return ("SET",) + tuple(x["name"] for x in e["events"])
    if t in ("STOP", "SKIP"):
        return t
    if t == "RENAME":
        return ("RENAME", shape(e["proc"])) + tuple((p["from"]["name"], p["to"]["name"]) for p in e["pairs"])
    return (t, shape(e["left"]), shape(e["right"]))


def expr(text):
    """The shape of the body of the definition X = text."""
    return shape(parse("X = " + text)["decls"][0]["body"])


class BindingTest(unittest.TestCase):
    CASES = [
        ("a -> P [] b -> Q", ("EXTERNAL_CHOICE", ("->", "a", "P"), ("->", "b", "Q")), ("->", "a", ("EXTERNAL_CHOICE", "P", ("->", "b", "Q")))),
        ("x + y * z", ("ADD", "x", ("MUL", "y", "z")), ("MUL", ("ADD", "x", "y"), "z")),
        ("b & a -> P", ("&", "b", ("->", "a", "P")), None),
        ("x - y - z", ("SUB", ("SUB", "x", "y"), "z"), ("SUB", "x", ("SUB", "y", "z"))),
        ("-x * y", ("MUL", ("NEG", "x"), "y"), ("NEG", ("MUL", "x", "y"))),
        ("not a and b", ("AND", ("NOT", "a"), "b"), ("NOT", ("AND", "a", "b"))),
        ("a or b and c", ("OR", "a", ("AND", "b", "c")), ("AND", ("OR", "a", "b"), "c")),
        ("x + 1 < y", ("LT", ("ADD", "x", 1), "y"), None),
        ("x < y and b", ("AND", ("LT", "x", "y"), "b"), None),
        ("x > 0 & a -> P", ("&", ("GT", "x", 0), ("->", "a", "P")), None),
        ("a -> b -> P", ("->", "a", ("->", "b", "P")), None),
        ("P ; Q [] R", ("EXTERNAL_CHOICE", ("SEQUENTIAL", "P", "Q"), "R"), ("SEQUENTIAL", "P", ("EXTERNAL_CHOICE", "Q", "R"))),
        ("P [] Q |~| R", ("INTERNAL_CHOICE", ("EXTERNAL_CHOICE", "P", "Q"), "R"), ("EXTERNAL_CHOICE", "P", ("INTERNAL_CHOICE", "Q", "R"))),
        ("P |~| Q [| X |] R", ("[||]", ("INTERNAL_CHOICE", "P", "Q"), "X", "R"), None),
        ("P ||| Q \\ X", ("\\", ("INTERLEAVE", "P", "Q"), "X"), ("INTERLEAVE", "P", ("\\", "Q", "X"))),
        ("a -> P [[a <- b]]", ("->", "a", ("RENAME", "P", ("a", "b"))), ("RENAME", ("->", "a", "P"), ("a", "b"))),
        ("if b then P else Q [] R", ("if", "b", "P", ("EXTERNAL_CHOICE", "Q", "R")), ("EXTERNAL_CHOICE", ("if", "b", "P", "Q"), "R")),
        ("a -> if b then P else Q", ("->", "a", ("if", "b", "P", "Q")), None),
        ("P(n - 1, true)", ("P", ("SUB", "n", 1), True), None),
        ("7 / 2 % 3", ("MOD", ("DIV", 7, 2), 3), ("DIV", 7, ("MOD", 2, 3))),
    ]

    def test_each_expression_binds_as_the_table_says(self):
        for text, tree, other in self.CASES:
            with self.subTest(text=text):
                self.assertEqual(expr(text), tree)
                self.assertNotEqual(expr(text), other)

    def test_counterexample_two_non_associative_operators_in_a_row_are_a_syntax_error(self):
        for text in ["a < b < c", "x == y != z", "P [| X |] Q [| Y |] R", "P [X || Y] Q [| Z |] R"]:
            with self.subTest(text=text):
                with self.assertRaises(CspmError) as c:
                    parse("X = " + text)
                self.assertEqual(c.exception.condition, 1)

    def test_parentheses_make_two_non_associative_operators_one_expression(self):
        self.assertEqual(expr("(P [| X |] Q) [| Y |] R"), ("[||]", ("[||]", "P", "X", "Q"), "Y", "R"))


class GrammarTest(unittest.TestCase):
    def test_a_definition_has_its_parameters_in_the_order_written(self):
        d = parse("COUNT(n, b) = STOP")["decls"][0]
        self.assertEqual([p["name"] for p in d["params"]], ["n", "b"])

    def test_a_definition_without_parentheses_has_no_parameters(self):
        self.assertEqual(parse("P = STOP")["decls"][0]["params"], [])

    def test_positions_count_lines_and_code_points_from_1(self):
        d = parse("channel a\n\nP = a -> STOP")["decls"][1]
        self.assertEqual((d["line"], d["col"], d["body"]["proc"]["col"]), (3, 1, 10))

    def test_comments_are_separators(self):
        self.assertEqual(expr("a {- x -} -> -- y\n P"), ("->", "a", "P"))

    def test_counterexample_what_the_fragment_has_no_rule_for_is_a_syntax_error(self):
        for text in ["channel c : Bool", "P = c.1 -> STOP", "P = c?x!y -> STOP", "P = c!x + 1 -> STOP",
                     "P = c!-1 -> STOP", "P = c!{a} -> STOP", "P = c?1 -> STOP", "P = c!1", "P = c!1 [] STOP",
                     "S = {c.1}", "P = let x = 1 within STOP", "P(0) = STOP",
                     "P = <1, 2>", "P = \\ x @ x", "P = if b then STOP"]:
            with self.subTest(text=text):
                with self.assertRaises(CspmError):
                    parse(text)

    def test_a_channel_with_a_type_has_the_range_of_integers(self):
        d = parse("channel c, d : {0..N - 1}")["decls"][0]
        self.assertEqual(([n["name"] for n in d["names"]], d["range"]["low"]["value"], d["range"]["high"]["type"]),
                         (["c", "d"], 0, "SUB"))
        self.assertIsNone(parse("channel a")["decls"][0]["range"])

    def test_a_prefix_has_at_most_one_field(self):
        fields = [parse("P = " + t)["decls"][0]["body"]["field"] for t in
                  ["a -> STOP", "c!(x + 1) -> STOP", "c!f(x) -> STOP", "c?x -> STOP", "c$x -> STOP"]]
        self.assertEqual([f and (f["type"], f.get("expr", f.get("name"))["type" if "expr" in f else "name"])
                          for f in fields],
                         [None, ("SEND", "PAREN"), ("SEND", "APPLY"), ("RECEIVE", "x"), ("NONDET_RECEIVE", "x")])

    def test_a_prefix_with_a_field_binds_as_one_without(self):
        self.assertEqual(expr("c?x -> P [] d!1 -> Q"), ("EXTERNAL_CHOICE", ("->", "c", "P"), ("->", "d", "Q")))

    def test_counterexample_a_keyword_is_no_name(self):
        for text in ["if = STOP", "P(then) = STOP", "channel true"]:
            with self.subTest(text=text):
                with self.assertRaises(CspmError):
                    parse(text)


class TreeTypeTest(unittest.TestCase):
    """The syntax tree has the node types and the fields CSPM_ja.md's Script type gives them."""
    SCRIPT = """channel a, b
channel c, d : {0..N - 1}
N = 2
B = c?x -> d!(x + 1) -> c$y -> B
S = {a}
P(n, f) = if not f and n > -1 then a -> P(n - 1 + 2 * 3 / 4 % 5, f or n == 0 or n != 1) else
    n <= 0 & (SKIP ; STOP) [] (b -> STOP |~| P(n, true)) [| {| a |} |] (STOP [S || {b}] STOP) ||| STOP [[a <- b]] \\ S
assert P(1, false) [T= STOP
"""

    def doc(self):
        with open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "..", "CSPM_ja.md"),
                  encoding="utf-8") as f:
            text = f.read()
        return text[text.index("type Script"):text.index("```", text.index("type Script"))]

    def nodes(self, j):
        if isinstance(j, dict):
            if "type" in j:
                yield j
            for v in j.values():
                yield from self.nodes(v)
        elif isinstance(j, list):
            for v in j:
                yield from self.nodes(v)

    def test_each_node_type_and_field_is_in_the_script_type(self):
        doc = self.doc()
        for n in self.nodes(parse(self.SCRIPT)):
            with self.subTest(type=n["type"]):
                self.assertIn('"%s"' % n["type"], doc)
                for k in n:
                    self.assertRegex(doc, r'"%s"\??:' % k)


if __name__ == "__main__":
    unittest.main()
