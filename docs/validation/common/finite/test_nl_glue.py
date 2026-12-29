"""The brackets of the natural-language glue (NATURAL_LANGUAGE_ja.md): render encloses each operand of the top-level
conjunction in [| |] and nothing else, parse reads a conjunction only of texts in [| |], and a render of a parse gives
back the text parsed."""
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
    """The receive variable x that parse reads spelled $x."""
    return C("RecvVar", x)


def pre(x):
    """The pre-state variable x that parse reads spelled $x."""
    return C("PreVar", x)


def access(d, k, x):
    """The localized variable x of the instance of the key k in the dictionary d, as Promotion writes it: Promotion
    generates the identifiers of d and k."""
    return C("Member", C("Snd", C("Subscript", C("PreVar", d), C("RecvVar", k))), x)


def operations_ists():
    """The guards and the posts of the models the operations give in the examples."""
    for d, op, run, call, args, operands in cases():
        m = ir.with_field_types(run, operands)[1]
        yield m.ir_start.s_post
        for e in m.ir_edges:
            yield e.e_guard
            yield e.e_post


class RoundTripTest(unittest.TestCase):
    TEXTS = ["$n は 0 より大きい", "$n は 0 より大きい かつ $m は 1", "[|$n は 0 より大きい|] かつ [|$n' は $n より 1 大きい|]",
             "[|$n は 0 より大きい|]", "$x は $y に等しい かつ [|$n は 1|]", "[|a [|b|] c|] かつ [|d|]"]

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

    def test_parse_reads_a_text_with_an_operand_out_of_atom_brackets_as_one_opaque(self):
        self.assertEqual(parse("a かつ [|b|]"), text("a かつ [|b|]"))

    def test_parse_reads_a_bare_conjunction_word_as_one_opaque(self):
        self.assertEqual(parse("a かつ b"), text("a かつ b"))


class ScopeTest(unittest.TestCase):
    """parse makes Idents of exactly the occurrences $x and $x' of the names it is given, each of the kind of its
    position; a name written otherwise refers to no name."""

    def test_parse_leaves_an_identifier_out_of_the_scope_as_text(self):
        self.assertEqual(parse("$m は 1 より大きい", pre=["n"], post=["n"]), C("Opaque", [C("ConstText", "$m", "m"), C("Text", " は 1 より大きい")]))

    def test_parse_gives_a_name_in_a_pre_and_in_a_post_position_the_kind_of_its_position(self):
        self.assertEqual(parse("$n' は $n より 1 大きい", pre=["n"], post=["n"]),
                         C("Opaque", [C("Sub", C("PostVar", "n")), C("Text", " は "), C("Sub", pre("n")),
                                      C("Text", " より 1 大きい")]))

    def test_a_name_ends_before_the_first_character_no_name_has(self):
        self.assertEqual(parse("$nは0より大きい", pre=["n"]), C("Opaque", [C("Sub", pre("n")), C("Text", "は0より大きい")]))
        self.assertEqual(parse("$n_1は0", pre=["n"]), C("Opaque", [C("ConstText", "$n_1", "n_1"), C("Text", "は0")]))

    def test_counterexample_a_name_in_a_post_position_not_in_the_post_state_variables_stays_text(self):
        self.assertEqual(parse("$n' は $n", pre=["n"]), C("Opaque", [C("ConstText", "$n'", "n"), C("Text", " は "), C("Sub", pre("n"))]))

    def test_parse_reads_a_name_both_a_receive_variable_and_a_pre_state_variable_as_the_receive_variable(self):
        self.assertEqual(parse("$n は 3 より小さい", pre=["n"], prm=["n"]),
                         C("Opaque", [C("Sub", cp("n")), C("Text", " は 3 より小さい")]))

    def test_parse_leaves_a_name_written_without_the_dollar_as_text(self):
        for s in ["nを変えない", "n は 0"]:
            with self.subTest(text=s):
                self.assertEqual(parse(s, pre=["n"], post=["n"], prm=["n"]), text(s))


class SpellingTest(unittest.TestCase):
    """parse reads $x and $x' as identifiers of their kinds and their names; render writes every identifier, read or
    renamed or generated, as $ and its name, with ' after a post-state variable."""

    def test_parse_reads_an_identifier_spelled_with_the_dollar_as_its_kind_and_its_name(self):
        self.assertEqual(parse("$n' は $x", pre=["n"], post=["n"], prm=["x"]),
                         C("Opaque", [C("Sub", C("PostVar", "n")), C("Text", " は "), C("Sub", cp("x"))]))

    def test_render_writes_a_renamed_identifier_as_the_dollar_and_its_name(self):
        renamed = ir.add_suffix("_1", parse("$n' は $n より $x 大きい", pre=["n"], post=["n"], prm=["x"]))
        self.assertEqual(render(renamed), "$n_1' は $n_1 より $x_1 大きい")


class RenderTest(unittest.TestCase):
    def test_render_writes_a_generated_node_alone_without_brackets(self):
        self.assertEqual(render(C("Equal", cp("l"), cp("v"))), "$l は $v に等しい")

    def test_render_encloses_each_operand_of_the_top_level_conjunction_in_atom_brackets_generated_or_not(self):
        self.assertEqual(render(C("Conj", [text("a"), C("Equal", cp("l"), cp("v"))])), "[|a|] かつ [|$l は $v に等しい|]")

    def test_render_writes_within_a_generated_node_without_brackets(self):
        self.assertEqual(render(C("Implies", text("a"), C("Conj", [text("b"), text("c")]))), "a ならば b かつ c")
        self.assertEqual(render(C("AtLocal", pre("rs"), cp("k"), "Busy")), "$rs の $k 番目はBusyの状態にある")

    def test_render_writes_an_opaque_alone_as_its_text(self):
        self.assertEqual(render(text("a かつ b")), "a かつ b")


class ConjunctionReadBackTest(unittest.TestCase):
    """parse reads a top-level conjunction that render writes back as a conjunction of as many operands, each the
    opaque of its operand's rendering."""

    def test_parse_reads_back_a_conjunction_of_opaques_render_writes(self):
        e = C("Conj", [C("Opaque", [C("Sub", pre("n")), C("Text", " は 0 より大きい")]), text("b")])
        self.assertEqual(parse(render(e), pre=["n"]), e)

    def test_parse_reads_back_a_conjunction_with_a_generated_operand_as_a_conjunction(self):
        e = C("Conj", [text("a"), C("Equal", cp("l"), cp("v"))])
        self.assertEqual(parse(render(e), prm=["l", "v"]),
                         C("Conj", [text("a"), C("Opaque", [C("Sub", cp("l")), C("Text", " は "), C("Sub", cp("v")),
                                                             C("Text", " に等しい")])]))

    def test_the_operations_conjunctions_are_read_back_with_as_many_operands(self):
        for e in operations_ists():
            if e.tag == "Conj" and len(e[1]) >= 2:
                with self.subTest(ist=e):
                    self.assertEqual(len(parse(render(e))[1]), len(e[1]))

    def test_counterexample_enclosing_only_the_authors_operands_reads_a_generated_operand_as_no_conjunction(self):
        with mock.patch.object(nl_glue, "atom", lambda g: g.tag == "Opaque"):
            self.assertEqual(parse(render(C("Conj", [text("a"), C("Equal", cp("l"), cp("v"))]))).tag, "Opaque")


if __name__ == "__main__":
    unittest.main()
