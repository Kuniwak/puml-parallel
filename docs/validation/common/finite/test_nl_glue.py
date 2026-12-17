"""The brackets of the natural-language glue (NATURAL_LANGUAGE_ja.md): render encloses each node the tools generate
and each opaque and conjunction it places within another node, parse reads a conjunction only of texts in [| |], and
a render of a parse gives back the text parsed."""
import re
import unittest
from unittest import mock

import load  # noqa: F401  (the import path)
import ir
import nl_glue
from ir import C
from ir_examples import cases
from nl_glue import parse, render

def text(s):
    return C("Opaque", [C("Text", s)])


def cp(x):
    """The channel parameter x that parse reads spelled $x."""
    return C("ChanParam", x, C("Some", "$" + x))


def pre(x):
    """The pre-state variable x that parse reads spelled $x."""
    return C("PreVar", x, C("Some", "$" + x))


def access(d, k, x):
    """The localized variable x of the instance of the key k in the dictionary d, as Promotion writes it: Promotion
    generates the identifiers of d and k, so they have no notation."""
    return C("Member", C("Snd", C("Subscript", C("PreVar", d, C("None")), C("ChanParam", k, C("None")))), x)


def without(*kinds):
    """The brackets of nl_glue but that the nodes of kinds are enclosed in none."""
    table = nl_glue.brackets
    return lambda kind, within: None if kind in kinds else table(kind, within)


def strip_markers(s):
    """s with every {| |} and what it holds left out."""
    out, depth, i = [], 0, 0
    while i < len(s):
        if s.startswith("{|", i):
            depth, i = depth + 1, i + 2
        elif s.startswith("|}", i) and depth > 0:
            depth, i = depth - 1, i + 2
        else:
            if depth == 0:
                out.append(s[i])
            i += 1
    return "".join(out)


def authors(e):
    """The text of the opaques of e that no node the tools generate holds, each identifier as render spells it."""
    if e.tag == "Opaque":
        return "".join(p[1] if p.tag == "Text" else authors(p[1]) for p in e[1])
    if e.tag == "Conj":
        return "".join(authors(g) for g in e[1])
    if e.tag in ("ChanParam", "PreVar", "PostVar"):
        return render(e)
    return ""


def outside_markers(s):
    """The text of the rendering s out of {| |}, without the other brackets and the conjunction words."""
    return re.sub(r"\[\||\|\]|\(\||\|\)| かつ ", "", strip_markers(s))


def operations_ists():
    """The guards and the posts of the models the operations give in the examples."""
    for d, op, run, call, args, operands in cases():
        m = run()[1]
        yield m.m_start.s_post
        for e in m.m_edges:
            yield e.e_guard
            yield e.e_post


class RoundTripTest(unittest.TestCase):
    TEXTS = ["$n は 0 より大きい", "$n は 0 より大きい かつ $m は 1", "[|$n は 0 より大きい|] かつ [|$n' は $n より 1 大きい|]",
             "[|$n は 0 より大きい|]", "{|$x は $y に等しい|} かつ [|$n は 1|]", "[|a [|b|] c|] かつ [|d|]"]

    def test_a_render_of_a_parse_is_the_text_parsed(self):
        for s in self.TEXTS:
            with self.subTest(text=s):
                self.assertEqual(render(parse(s, pre=["n", "m"], post=["n"], prm=["x", "y"])), s)

    def test_counterexample_a_parse_that_splits_a_bare_conjunction_word_breaks_the_round_trip(self):
        def splitting(s):
            return C("Conj", [nl_glue.opaque(x, (), (), ()) for x in s.split(" かつ ")])
        self.assertNotEqual(render(splitting("$n は 0 より大きい かつ $m は 1")), "$n は 0 より大きい かつ $m は 1")


class ParseTest(unittest.TestCase):
    def test_parse_reads_a_conjunction_of_texts_in_atom_brackets(self):
        self.assertEqual(parse("[|$n は 0|] かつ [|b|]", pre=["n"]),
                         C("Conj", [C("Opaque", [C("Sub", pre("n")), C("Text", " は 0")]), text("b")]))

    def test_parse_reads_a_text_holding_a_marker_as_one_opaque(self):
        self.assertEqual(parse("{|a|} かつ [|b|]"), text("{|a|} かつ [|b|]"))

    def test_parse_reads_a_bare_conjunction_word_as_one_opaque(self):
        self.assertEqual(parse("a かつ b"), text("a かつ b"))


class ScopeTest(unittest.TestCase):
    """parse makes Idents of exactly the occurrences $x and $x' of the names it is given, each of the kind of its
    position; a name written otherwise, as render writes a name in <| |>, refers to no name."""

    def test_parse_leaves_an_identifier_out_of_the_scope_as_text(self):
        self.assertEqual(parse("$m は 1 より大きい", pre=["n"], post=["n"]), text("$m は 1 より大きい"))

    def test_parse_gives_a_name_in_a_pre_and_in_a_post_position_the_kind_of_its_position(self):
        self.assertEqual(parse("$n' は $n より 1 大きい", pre=["n"], post=["n"]),
                         C("Opaque", [C("Sub", C("PostVar", "n", C("Some", "$n'"))), C("Text", " は "), C("Sub", pre("n")),
                                      C("Text", " より 1 大きい")]))

    def test_counterexample_a_name_in_a_post_position_not_in_the_post_state_variables_stays_text(self):
        self.assertEqual(parse("$n' は $n", pre=["n"]), C("Opaque", [C("Text", "$n' は "), C("Sub", pre("n"))]))

    def test_parse_reads_a_name_both_a_channel_parameter_and_a_pre_state_variable_as_the_channel_parameter(self):
        self.assertEqual(parse("$n は 3 より小さい", pre=["n"], prm=["n"]),
                         C("Opaque", [C("Sub", cp("n")), C("Text", " は 3 より小さい")]))

    def test_parse_leaves_a_name_written_without_the_dollar_as_text(self):
        for s in ["<|n|>を変えない", "n は 0"]:
            with self.subTest(text=s):
                self.assertEqual(parse(s, pre=["n"], post=["n"], prm=["n"]), text(s))


class NotationTest(unittest.TestCase):
    """parse gives an identifier its spelling $x or $x' as its notation; render writes an identifier without one, as a
    tool renames or generates it, as $ and its name, with ' after a post-state variable."""

    def test_parse_gives_an_identifier_its_spelling_with_the_dollar_as_its_notation(self):
        self.assertEqual(parse("$n' は $x", pre=["n"], post=["n"], prm=["x"]),
                         C("Opaque", [C("Sub", C("PostVar", "n", C("Some", "$n'"))), C("Text", " は "), C("Sub", cp("x"))]))

    def test_render_writes_an_identifier_without_notation_as_the_dollar_and_its_name(self):
        renamed = ir.rename("_1", parse("$n' は $n より $x 大きい", pre=["n"], post=["n"], prm=["x"]))
        self.assertEqual(render(renamed), "$n_1' は $n_1 より $x_1 大きい")


class RenderTest(unittest.TestCase):
    def test_render_encloses_a_predicate_node_in_marker_brackets(self):
        self.assertEqual(render(C("Equal", cp("l"), cp("v"))), "{|$l は $v に等しい|}")

    def test_render_encloses_a_value_node_in_an_opaque_in_marker_brackets_once(self):
        self.assertEqual(render(C("Opaque", [C("Sub", access("rs", "k", "x")), C("Text", " は 0 より大きい")])),
                         "{|$rs の $k 番目 の2つ目 の<|x|>|} は 0 より大きい")

    def test_render_encloses_an_opaque_operand_of_a_conjunction_in_atom_brackets(self):
        self.assertEqual(render(C("Conj", [text("a"), C("Equal", cp("l"), cp("v"))])), "[|a|] かつ {|$l は $v に等しい|}")

    def test_render_encloses_an_opaque_and_a_conjunction_within_a_marker_in_atom_and_group_brackets(self):
        self.assertEqual(render(C("Implies", text("a"), C("Conj", [text("b"), text("c")]))),
                         "{|[|a|] ならば (|[|b|] かつ [|c|]|)|}")

    def test_render_encloses_a_name_in_name_brackets(self):
        self.assertEqual(render(C("AtLocal", pre("rs"), cp("k"), "Busy")), "{|$rs の $k 番目は<|Busy|>の状態にある|}")

    def test_render_writes_an_opaque_alone_as_its_text(self):
        self.assertEqual(render(text("a かつ b")), "a かつ b")


class ConjunctionReadBackTest(unittest.TestCase):
    E = C("Conj", [C("Opaque", [C("Sub", pre("n")), C("Text", " は 0 より大きい")]), text("b")])

    def test_parse_reads_back_a_conjunction_of_opaques_render_writes(self):
        self.assertEqual(parse(render(self.E), pre=["n"]), self.E)

    def test_counterexample_without_the_atom_brackets_parse_reads_one_opaque(self):
        with mock.patch.object(nl_glue, "brackets", without("Opaque")):
            self.assertNotEqual(parse(render(self.E), pre=["n"]), self.E)


class SeparationTest(unittest.TestCase):
    """Out of the marker brackets, a rendering holds only what the author wrote."""

    def test_out_of_the_markers_is_the_authors_text_in_the_operations_examples(self):
        for e in operations_ists():
            with self.subTest(ist=e):
                self.assertEqual(outside_markers(render(e)), authors(e))

    def test_counterexample_a_value_node_left_out_of_the_markers_is_taken_for_the_authors(self):
        with mock.patch.object(nl_glue, "brackets", without(*nl_glue.VALUES)):
            self.assertTrue(any(outside_markers(render(e)) != authors(e) for e in operations_ists()))


if __name__ == "__main__":
    unittest.main()
