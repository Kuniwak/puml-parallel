"""The isabelle glue of glue.py: parse splits the conjunction at the top level and leaves the rest opaque
(INNER_SYNTAX_TREE_ja.md), and a render of a parse gives back the text parsed."""
import os
import re
import sys
import unittest
from unittest import mock

import load  # noqa: F401  (the import path)
import glue
import ir
import ir_examples
from ir import C
from glue import parse, render_isabelle, render_python

sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "3", "finite"))
from guard import denotes_guard_tree  # noqa: E402


def text(s):
    """The opaque of s, in which no name is in scope."""
    return glue._opaque(s, (), (), ())


def const(x):
    return C("ConstText", x, x)


def read(tag, name):
    """The part of the identifier of the kind tag and the name that parse reads."""
    return C("Sub", C(tag, name))


def cp(x):
    return read("RecvVar", x)


def pre(x):
    return read("PreVar", x)


def post(x):
    return read("PostVar", x)


def opaques(e):
    return e[1] if e.tag == "Conj" else [e]


class ParseTest(unittest.TestCase):
    def test_parse_reads_the_empty_post_as_keeping_each_variable_of_both_states(self):
        self.assertEqual(parse("", pre=["n", "m"], post=["n", "k"]), C("Conjoin", [ir.keep_var("n")]))

    def test_parse_reads_the_empty_guard_as_true(self):
        self.assertEqual(parse("", pre=["n"]), C("Conj", []))

    def test_the_kept_variable_survives_parallel_composition_where_an_opaque_true_would_not(self):
        # The left side's empty post, wrapped by the parallel's side, still keeps n_1: the composed post says so.
        def composed(post):
            return ir.parallel_operand_post("_1", ["n"], post)
        self.assertIn("C('PostVar', 'n_1'", repr(composed(parse("", pre=["n"], post=["n"]))))
        self.assertNotIn("KeepVars", repr(composed(C("Conj", []))))

    def test_parse_splits_the_conjunction_at_the_top_level(self):
        self.assertEqual(parse("a \\<and> b < c \\<and> d"), C("Conj", [text("a"), text("b < c"), text("d")]))

    def test_parse_leaves_a_conjunction_spelled_otherwise_than_render_spells_it_in_the_opaque(self):
        self.assertEqual(parse("a & b \u2227 c"), text("a & b \u2227 c"))

    def test_parse_cuts_the_identifiers_of_each_conjunct(self):
        self.assertEqual(parse("0 < x \\<and> n' = n + x", pre=["n"], post=["n"], prm=["x"]),
                         C("Conj", [C("Opaque", [C("Text", "0 < "), cp("x")]),
                                    C("Opaque", [post("n"), C("Text", " = "), pre("n"), C("Text", " + "), cp("x")])]))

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
    occurrence in a string literal refers to no name; and a finite-mode post, which returns the post-states, refers to
    no post-state variable (INTERNAL_REPRESENTATION_ja.md#文字列が指しうる名前)."""

    def test_parse_leaves_an_identifier_out_of_the_scope_as_text(self):
        self.assertEqual(parse("n' = m + 1", pre=["n"], post=["n"]), C("Opaque", [post("n"), C("Text", " = "), const("m"), C("Text", " + 1")]))

    def test_parse_gives_a_name_in_a_pre_and_in_a_post_position_the_kind_of_its_position(self):
        self.assertEqual(parse("n' = n + 1", pre=["n"], post=["n"]),
                         C("Opaque", [post("n"), C("Text", " = "), pre("n"), C("Text", " + 1")]))

    def test_counterexample_a_name_in_a_post_position_not_in_the_post_state_variables_stays_text(self):
        self.assertEqual(parse("n' = n", pre=["n"]), C("Opaque", [C("ConstText", "n'", "n"), C("Text", " = "), pre("n")]))

    def test_parse_reads_a_name_both_a_receive_variable_and_a_pre_state_variable_as_the_receive_variable(self):
        self.assertEqual(parse("n < 3", pre=["n"], prm=["n"]), C("Opaque", [cp("n"), C("Text", " < 3")]))

    def test_parse_leaves_a_name_in_a_string_literal_as_text(self):
        for s in ["x = ''n''", "x = ''n'' \\<and> ''n'' = x", 'x = "n"']:
            with self.subTest(text=s):
                self.assertEqual(render_isabelle(parse(s, pre=["n"], post=["n"])), s)
                self.assertFalse(any(p.tag == "Sub" and p[1][1] == "n" for o in opaques(parse(s, pre=["n"], post=["n"]))
                                     for p in o[1]))

    def post_kinds(self, m):
        """The kinds of the identifiers in the posts of the IR m and of its local IRs."""
        found = []
        ir.map_ident(lambda i: found.append(i.tag) or i, C("Conj", [m.ir_start.s_post] + [e.e_post for e in m.ir_edges] +
                                                            [s.ls_post for _, p in m.ir_promotes if p.p_ir
                                                             for s in p.p_ir.l_starts]))
        return set(found)

    def test_a_finite_mode_post_refers_to_no_post_state_variable(self):
        for f in (ir_examples.coin_box_py, ir_examples.receipts_py, ir_examples.listener_py, ir_examples.auditor_py):
            with self.subTest(example=f.__name__):
                self.assertNotIn("PostVar", self.post_kinds(f()))

    def test_counterexample_an_infinite_mode_post_refers_to_the_post_state_variables(self):
        for f in (ir_examples.coin_box_py, ir_examples.receipts_py):
            with self.subTest(example=f.__name__):
                self.assertIn("PostVar", self.post_kinds(f(pred=True)))

    def test_counterexample_a_parse_skipping_only_double_quoted_strings_takes_a_name_in_an_isabelle_string(self):
        with mock.patch.object(glue, "_STRING", r'"[^"]*"'):
            self.assertIn(post("n"), parse("x = ''n''", pre=["n"], post=["n"])[1])


class VariableNameTest(unittest.TestCase):
    """The composition renames the identifiers of a variable alone, so the value of an expression must not depend on the
    names of the variables it reads (DRIVER_ja.md, the preconditions of a driver)."""
    def values(self, text):
        """The value of text at n = 1, and that of text with n renamed to n_1 at n_1 = 1."""
        renamed = render_python(ir.add_suffix("_1", parse(text, pre=["n"])))
        return eval(text, {}, {"n": 1}), eval(renamed, {}, {"n_1": 1})

    def test_a_renamed_variable_keeps_the_value_of_an_expression_that_refers_to_it_by_an_identifier(self):
        self.assertEqual(self.values("n + 1"), (2, 2))

    def test_counterexample_an_expression_that_refers_to_a_variable_by_a_string_has_no_value_once_it_is_renamed(self):
        with self.assertRaises(KeyError):
            self.values('locals()["n"]')


class BuiltinTest(unittest.TestCase):
    def test_conjoin_lists_the_choices_in_the_lexicographic_order_of_the_operands_the_first_one_first(self):
        a1, a2, b1, b2 = {"a": 1}, {"a": 2}, {"b": 1}, {"b": 2}
        self.assertEqual(glue.conjoin([[a1, a2], [b1, b2]]), [{**a1, **b1}, {**a1, **b2}, {**a2, **b1}, {**a2, **b2}])

    def test_conjoin_of_one_post_state_each_returns_their_least_upper_bound(self):
        self.assertEqual(glue.conjoin([[{"var1": 1}], [{"var2": True}]]), [{"var1": 1, "var2": True}])

    def test_conjoin_of_no_post_returns_the_empty_partial_map_alone(self):
        self.assertEqual(glue.conjoin([]), [{}])

    def test_conjoin_with_a_post_of_no_post_state_returns_none(self):
        self.assertEqual(glue.conjoin([[{"a": 1}], []]), [])

    def test_counterexample_a_conjoin_that_starts_from_no_choice_returns_none_for_every_ps(self):
        def from_none(ps):
            out = []
            for p in ps:
                out = [{**a, **b} for a in out for b in p]
            return out
        self.assertEqual(from_none([[{"var1": 1}], [{"var2": True}]]), [])
        self.assertNotEqual(from_none([]), glue.conjoin([]))


class LocalStateTest(unittest.TestCase):
    """A guard of the global diagram reads the local state an instance is in with the builtin function atlocal
    (BUILTIN_ja.md), written in its text: parse gives no IST AtLocal, a node the tools generate and render alone takes."""

    GUARD = parse("atlocal(receipts, 1, 'pending')", pre=["receipts"])

    def test_a_guard_reads_the_local_state_of_an_instance_with_the_builtin_at(self):
        record = glue.fdict({"amount": 3})
        self.assertTrue(glue.evaluate(self.GUARD, {"receipts": glue.fdict({1: ("pending", record)})}))
        self.assertFalse(glue.evaluate(self.GUARD, {"receipts": glue.fdict({1: ("accepted", record)})}))

    def test_counterexample_parse_gives_no_at_node(self):
        self.assertEqual(self.GUARD, C("Opaque", [const("atlocal"), C("Text", "("), pre("receipts"), C("Text", ", 1, 'pending')")]))

class SpellingTest(unittest.TestCase):
    """An identifier is its kind and its name alone, whether parse read it or a tool renamed or generated it, and
    render spells every identifier from its name and its kind (INNER_SYNTAX_TREE_ja.md, GLUE_ja.md#render)."""

    PARSED = parse("n' = n + x", pre=["n"], post=["n"], prm=["x"])

    def test_parse_gives_each_identifier_its_kind_and_its_name(self):
        self.assertEqual(self.PARSED, C("Opaque", [post("n"), C("Text", " = "), pre("n"), C("Text", " + "), cp("x")]))

    def test_an_identifier_parse_reads_equals_the_one_a_tool_generates(self):
        generated_post, generated_pre = ir.keep_var("n")[2:]
        self.assertEqual(parse("n' = n", pre=["n"], post=["n"]),
                         C("Opaque", [C("Sub", generated_post), C("Text", " = "), C("Sub", generated_pre)]))

    def test_render_spells_a_renamed_identifier_from_its_name_and_its_kind(self):
        self.assertEqual(render_isabelle(ir.add_suffix("_1", self.PARSED)), "n_1' = n_1 + x_1")

    def test_render_writes_the_frame_keep_generates_as_the_post_variable_equal_to_the_pre_variable(self):
        self.assertEqual(render_isabelle(ir.keep_var("n_1")), "n_1' = n_1")

    def test_counterexample_a_render_that_spells_an_identifier_by_its_name_alone_writes_a_tautology(self):
        by_name = lambda e: e[1] if e.tag in ("PreVar", "PostVar") else render_isabelle(e)
        p, q = ir.keep_var("n_1")[2:]
        self.assertEqual(by_name(p) + " = " + by_name(q), "n_1 = n_1")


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



class PythonGuardTreeTest(unittest.TestCase):
    def test_the_tree_has_the_operators_on_booleans_and_the_leaves_the_rest(self):
        a, b = text("n > 0"), text("m == 1")
        for name, guard, leaves, values in (
                ("an empty guard", C("Conj", []), [], {(): True}),
                ("one expression", a, ["n > 0"], {(True,): True, (False,): False}),
                ("a conjunction of conjuncts", C("Conj", [a, C("Conj", [b, C("Conj", [])])]), ["n > 0", "m == 1"],
                 {(True, True): True, (True, False): False}),
                ("an implication", C("Implies", a, b), ["n > 0", "m == 1"], {(True, False): False, (False, False): True}),
                ("operators in one text", text("not (n > 0 or f(n and m))"), ["n > 0", "f(n and m)"],
                 {(False, False): True, (False, True): False}),
                ("a chain of comparisons", text("0 < n < 3"), ["0 < n < 3"], {(True,): True}),
                ("a constant", text("True"), ["True"], {(True,): True})):
            with self.subTest(name):
                found = glue.PythonGuard(guard)
                self.assertEqual((found.texts, {v: denotes_guard_tree(found.tree, v) for v in values}), (leaves, values))

    def test_a_leaf_python_does_not_evaluate_is_not_known(self):
        there, one = text("k in d"), text("d[k] == 1")
        for name, guard, env, leaves in (
                ("a conjunction", C("Conj", [there, one]), {"k": 2, "d": {1: 1}}, [False, None]),
                ("a conjunction whose operands are all evaluated", C("Conj", [there, one]), {"k": 1, "d": {1: 1}}, [True, True]),
                ("an implication", C("Implies", there, one), {"k": 2, "d": {1: 1}}, [False, None]),
                ("a disjunction in a text", text("k not in d or not d[k] == 1"), {"k": 2, "d": {1: 1}}, [True, None]),
                ("a leaf after one not evaluated", C("Conj", [C("Implies", there, one), text("k > 0")]), {"k": 2, "d": {}}, [False, None, True]),
                ("a value that is no bool", text("d and k"), {"k": 2, "d": {}}, [False, None])):
            with self.subTest(name):
                self.assertEqual(glue.PythonGuard(guard).evaluate(env), leaves)

    def test_an_error_of_a_leaf_that_python_evaluates_is_raised(self):
        with self.assertRaises(KeyError):
            glue.PythonGuard(C("Conj", [text("d[k] == 1"), text("k in d")])).evaluate({"k": 2, "d": {}})


def first_column(doc):
    """The names in backquotes, without the arguments after them, that begin the rows of the tables of the document doc
    of the docs."""
    with open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "..", doc), encoding="utf-8") as f:
        return re.findall(r"^\|\s*`(\w+)[^`]*`\s*\|", f.read(), re.M)


class BuiltinNameTest(unittest.TestCase):
    """The python glue names the builtin functions as BUILTIN_ja.md does, and INNER_SYNTAX_TREE_ja.md names the kind of
    the IST of the application of a builtin function by the function."""

    def test_the_python_glue_defines_the_builtin_functions_by_their_names(self):
        self.assertLessEqual(set(glue.BUILTINS) - {"fdict", "others_eq"}, set(first_column("BUILTIN_ja.md")))

    def test_the_python_glue_renders_the_application_of_a_builtin_function_by_its_name(self):
        rendered = [render_python(C("AtLocal", C("PreVar", "rs"), C("RecvVar", "k"), "busy")), render_python(C("Conjoin", [text("True")])),
                    render_python(C("RenameVars", text("True"), [("n", "n_1")]))]
        names = set(first_column("BUILTIN_ja.md"))
        for r in rendered:
            with self.subTest(text=r):
                self.assertIn(r.split("(")[0], names)

    def test_the_kind_of_the_ist_of_a_builtin_function_is_its_name(self):
        with open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "..", "INNER_SYNTAX_TREE_ja.md"),
                  encoding="utf-8") as f:
            rows = re.findall(r"^\|\s*`(\w+)`\s*\|[^\n]*組み込み関数\]?\(?[^`\n]*`(\w+)` の適用", f.read(), re.M)
        self.assertEqual(len(rows), 12)
        for kind, function in rows:
            with self.subTest(kind=kind):
                self.assertEqual(kind, function)
                self.assertIn(function, first_column("BUILTIN_ja.md"))

    def test_counterexample_the_names_the_builtin_functions_no_longer_have(self):
        names = set(first_column("BUILTIN_ja.md")) | set(glue.BUILTINS) | set(first_column("INNER_SYNTAX_TREE_ja.md"))
        self.assertEqual(names & {"at", "product", "relabel"}, set())


def table_rows(doc, caption):
    """The cells of the body rows of the table that follows the line caption in the document doc of the docs."""
    with open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "..", doc), encoding="utf-8") as f:
        lines = f.read().split("\n")
    rows = []
    for line in lines[lines.index(caption) + 1:]:
        if line.startswith("|"):
            rows.append([c.strip() for c in line.strip("|").split("|")])
        elif rows:
            break
    return rows[2:]


def type_agrees(ty, postcondition, mode):
    """Whether the type of a row of the table of mode says the value its postcondition returns: in infinite mode a
    post is a truth value, of the type bool, and no type says post; in finite mode a post is a list of partial maps, of
    the type post. A pair type is the builtin tuple."""
    result = ty.strip("`").split("=>")[-1].strip()
    if mode == "infinite":
        returned = "真を" in postcondition or re.fullmatch(r"`(\w+)` を返す。", postcondition)
        return "*" not in ty and "post" not in ty and result == "bool" and bool(returned)
    return "*" not in ty and result == "post" and "リストを返す" in postcondition


class ModeTypeTest(unittest.TestCase):
    """The builtin functions that build the post of a combined edge (BUILTIN_ja.md) return in infinite mode the truth
    value an infinite-mode post is, and in finite mode the list of partial maps a finite-mode post is; each row of the
    two tables writes the type of the value its postcondition returns."""

    TABLES = {"infinite": table_rows("BUILTIN_ja.md", "次の表は、無限モードの組み込み関数を定める。"),
              "finite": table_rows("BUILTIN_ja.md", "次の表は、有限モードの組み込み関数を定める。")}

    def test_each_row_writes_the_type_of_the_value_its_postcondition_returns(self):
        for mode, rows in self.TABLES.items():
            for name, ty, _, postcondition in rows:
                with self.subTest(mode=mode, name=name):
                    self.assertTrue(type_agrees(ty, postcondition, mode))

    def test_the_predicate_rendering_of_an_infinite_mode_post_is_a_bool(self):
        post = C("Conjoin", [ir.keep_var("n"), C("RenameVars", ir.keep_var("m"), [("m", "m")])])
        self.assertIs(glue.evaluate(post, {"n": 1, "m": 2, "_post": {"n": 1, "m": 2}}, predicate=True), True)

    def test_counterexample_a_row_typed_post_whose_postcondition_returns_true_or_false(self):
        self.assertFalse(type_agrees("`post list => post`", "`ps` のすべての要素が真であるとき真を、それ以外のとき偽を返す。",
                                     "infinite"))

    def test_counterexample_a_pair_type_written_otherwise_than_with_tuple(self):
        self.assertFalse(type_agrees("`post => (var_name * var_name) list => post`", "`p` の部分写像のリストを返す。",
                                     "finite"))


if __name__ == "__main__":
    unittest.main()
