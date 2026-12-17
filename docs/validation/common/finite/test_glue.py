"""The isabelle glue of glue.py: parse splits the conjunction at the top level and leaves the rest opaque
(INNER_SYNTAX_TREE_ja.md), and a render of a parse gives back the text parsed."""
import unittest
from unittest import mock

import load  # noqa: F401  (the import path)
import glue
from ir import C
from glue import parse, render_isabelle


def text(s):
    return C("Opaque", [C("Text", s)])


def cp(x):
    return C("Sub", C("ChanParam", x, x))


class ParseTest(unittest.TestCase):
    def test_parse_splits_the_conjunction_at_the_top_level(self):
        self.assertEqual(parse("a \\<and> b < c \\<and> d"), C("Conj", [text("a"), text("b < c"), text("d")]))

    def test_parse_leaves_a_conjunction_spelled_otherwise_than_render_spells_it_in_the_opaque(self):
        self.assertEqual(parse("a & b \u2227 c"), text("a & b \u2227 c"))

    def test_parse_cuts_the_identifiers_of_each_conjunct(self):
        self.assertEqual(parse("0 < x \\<and> n' = n + x", pre=["n"], post=["n"], prm=["x"]),
                         C("Conj", [C("Opaque", [C("Text", "0 < "), cp("x")]),
                                    C("Opaque", [C("Sub", C("PostVar", "n", "n")), C("Text", " = "),
                                                 C("Sub", C("PreVar", "n", "n")), C("Text", " + "), cp("x")])]))

    def test_parse_splits_before_a_binder_and_leaves_the_binder_whole(self):
        self.assertEqual(parse("a \\<and> \\<forall>x. p x \\<and> q x"),
                         C("Conj", [text("a"), text("\\<forall>x. p x \\<and> q x")]))

    def test_counterexample_a_disjunction_at_the_top_level_is_not_split(self):
        self.assertEqual(parse("a \\<and> b \\<or> c"), text("a \\<and> b \\<or> c"))

    def test_counterexample_a_conjunction_in_parentheses_is_not_split(self):
        self.assertEqual(parse("(a \\<and> b) \\<or> c"), text("(a \\<and> b) \\<or> c"))

    def test_counterexample_a_conjunction_in_a_binder_is_not_split(self):
        self.assertEqual(parse("\\<forall>x. p x \\<and> q x"), text("\\<forall>x. p x \\<and> q x"))

    def test_counterexample_a_conjunction_in_if_is_not_split(self):
        self.assertEqual(parse("if a then b else c & d"), text("if a then b else c & d"))

    def test_counterexample_a_conjunction_in_a_string_is_not_split(self):
        self.assertEqual(parse("s = ''a & b''"), text("s = ''a & b''"))


class RoundTripTest(unittest.TestCase):
    def test_a_render_of_a_parse_is_the_text_parsed(self):
        for s in ["0 < x \\<and> n + x <= 3", "(a \\<or> b) \\<and> c", "a \\<and> (\\<forall>x. p x)", "n' = n + 1",
                  "a \\<and> \\<forall>x. p x \\<and> q x", "a & b \\<and> c"]:
            with self.subTest(text=s):
                self.assertEqual(render_isabelle(parse(s, pre=["n"], post=["n"], prm=["x"])), s)

    def test_counterexample_a_parse_splitting_the_ascii_conjunction_breaks_the_round_trip(self):
        with mock.patch.object(glue, "_CONJ", glue._CONJ | {"&"}):
            self.assertNotEqual(render_isabelle(parse("a & b")), "a & b")

    def test_counterexample_render_keeps_the_parentheses_a_looser_conjunct_needs(self):
        self.assertEqual(render_isabelle(C("Conj", [text("a \\<or> b"), text("c")])), "(a \\<or> b) \\<and> c")

    def test_counterexample_render_keeps_the_parentheses_a_binder_needs(self):
        self.assertEqual(render_isabelle(C("Conj", [text("\\<forall>x. p x"), text("c")])), "(\\<forall>x. p x) \\<and> c")


if __name__ == "__main__":
    unittest.main()
