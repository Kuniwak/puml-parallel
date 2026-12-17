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


def opaques(e):
    return e[1] if e.tag == "Conj" else [e]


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


class ScopeTest(unittest.TestCase):
    """parse makes Idents of exactly the occurrences of the names it is given, each of the kind of its position; an
    occurrence in a string literal refers to no name."""

    def test_parse_leaves_an_identifier_out_of_the_scope_as_text(self):
        self.assertEqual(parse("n' = m + 1", pre=["n"], post=["n"]),
                         C("Opaque", [C("Sub", C("PostVar", "n", "n")), C("Text", " = m + 1")]))

    def test_parse_gives_a_name_in_a_pre_and_in_a_post_position_the_kind_of_its_position(self):
        self.assertEqual(parse("n' = n + 1", pre=["n"], post=["n"]),
                         C("Opaque", [C("Sub", C("PostVar", "n", "n")), C("Text", " = "),
                                      C("Sub", C("PreVar", "n", "n")), C("Text", " + 1")]))

    def test_counterexample_a_name_in_a_post_position_not_in_the_post_state_variables_stays_text(self):
        self.assertEqual(parse("n' = n", pre=["n"]), C("Opaque", [C("Text", "n' = "), C("Sub", C("PreVar", "n", "n"))]))

    def test_parse_reads_a_name_both_a_channel_parameter_and_a_pre_state_variable_as_the_channel_parameter(self):
        self.assertEqual(parse("n < 3", pre=["n"], prm=["n"]), C("Opaque", [cp("n"), C("Text", " < 3")]))

    def test_parse_leaves_a_name_in_a_string_literal_as_text(self):
        for s in ["x = ''n''", "x = ''n'' \\<and> ''n'' = x", 'x = "n"']:
            with self.subTest(text=s):
                self.assertEqual(render_isabelle(parse(s, pre=["n"], post=["n"])), s)
                self.assertFalse(any(p.tag == "Sub" and p[1][1] == "n" for o in opaques(parse(s, pre=["n"], post=["n"]))
                                     for p in o[1]))

    def test_counterexample_a_parse_skipping_only_double_quoted_strings_takes_a_name_in_an_isabelle_string(self):
        with mock.patch.object(glue, "_STRING", r'"[^"]*"'):
            self.assertIn(C("Sub", C("PostVar", "n", "n")), parse("x = ''n''", pre=["n"], post=["n"])[1])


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
