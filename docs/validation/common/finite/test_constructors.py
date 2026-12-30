"""The constructor of the destination state (BUILTIN_ja.md#状態の構成子): a finite-mode post writes a post-state by it, a
composition keeps its value by writing the constructor that names no state, and a post-state without a value for each
state variable is an error of the model."""
import unittest
from dataclasses import replace

import load  # noqa: F401  (the import path)
import ir
from glue import interpret, lts, parse, render_python
from ir import C, State
from ir_examples import TRUE, edge, end, model, nat, receipts_py, start


def post(text, dst, pre=(), prm=()):
    return parse(text, pre=pre, prm=prm, dst=dst)


def counter(step="[idle(n=n + 1, log=log)]", first="[idle(n=0, log='')]"):
    """A diagram of one state idle, whose edge inc has the post step."""
    vs = [("n", nat()), ("log", nat())]
    return model([("idle", State("idle", None, vs))], [], start("idle", post(first, "idle")),
                 [edge([], "idle", "idle", "inc", C("EvName", "inc"), C("Opaque", [C("Sub", C("PreVar", "n")), C("Text", " < 2")]),
                       post(step, "idle", pre=["n", "log"]))], [])


def states(m):
    """The states reachable in the model m."""
    init, steps = lts(m)
    return init | {t for _, _, t in steps if t is not None}


class ParseTest(unittest.TestCase):
    def test_parse_reads_the_id_of_the_destination_as_its_constructor_and_the_argument_names_as_text(self):
        self.assertEqual(post("[idle(n=n + 1)]", "idle", pre=["n"]),
                         C("Opaque", [C("Text", "["), C("Constructor", "idle"), C("Text", "(n="), C("Sub", C("PreVar", "n")), C("Text", " + 1)]")]))

    def test_parse_reads_poststate_as_the_constructor_that_names_no_state(self):
        self.assertIn(C("Constructor", None), post("[poststate(n=1)]", "idle")[1])

    def test_an_id_that_a_readable_variable_has_is_the_variable(self):
        self.assertIn(C("Sub", C("PreVar", "idle")), post("[poststate(idle=idle)]", "idle", pre=["idle"])[1])
        self.assertIn(C("Sub", C("RecvVar", "idle")), post("[poststate(n=idle)]", "idle", prm=["idle"])[1])

    def test_the_id_of_another_state_and_an_id_out_of_a_post_are_constants(self):
        self.assertIn(C("ConstText", "done", "done"), post("[done(n=1)]", "idle")[1])
        self.assertIn(C("ConstText", "idle", "idle"), parse("idle < 3")[1])

    def test_a_render_of_a_parse_is_the_text_parsed(self):
        for text in ("[idle(n=n + 1)]", "[poststate(n=n) for n in range(3)]", "[idle(n = n), idle(n=(n == 1))]"):
            with self.subTest(text):
                self.assertEqual(render_python(post(text, "idle", pre=["n"])), text)

    def test_the_name_of_a_constructor_is_a_constant_for_the_capture_of_names(self):
        self.assertIn(("NConst", "poststate", False), ir.names_in_ist(post("[poststate(n=1)]", "idle")))


class ModelTest(unittest.TestCase):
    def test_the_constructor_gives_the_post_state(self):
        m = interpret(counter(), {})
        self.assertEqual(states(m), {("idle", n, "") for n in range(3)})

    def test_a_post_state_without_a_value_or_with_a_value_of_another_variable_is_an_error(self):
        for step in ("[idle(n=n + 1)]", "[idle(n=n + 1, log=log, k=0)]", "[done(n=n + 1, log=log)]"):
            with self.subTest(step):
                m = interpret(counter(step), {})
                with self.assertRaises((TypeError, NameError)):
                    states(m)

    def test_an_initial_state_without_a_value_is_an_error(self):
        with self.assertRaises(TypeError):
            interpret(counter(first="[idle(n=0)]"), {}).init()

    def test_a_post_of_no_post_state_is_no_error(self):
        self.assertEqual(states(interpret(counter("[]"), {})), {("idle", 0, "")})


class CompositionTest(unittest.TestCase):
    def test_two_diagrams_with_a_state_of_one_id_compose(self):
        p = ir.csdfirparallel([], [counter(), counter()])[1]
        self.assertEqual({s[1:] for s in states(interpret(p, {}))}, {(a, "", b, "") for a in range(3) for b in range(3)})

    def test_the_composed_post_names_no_state(self):
        p = ir.csdfirparallel([], [counter(), counter()])[1]
        for e in p.ir_edges:
            self.assertIn("poststate(n=", render_python(e.e_post))
            self.assertNotIn("idle", render_python(e.e_post))

    def test_a_variable_left_unbound_in_an_operand_is_an_error_of_the_composition(self):
        m = interpret(ir.csdfirparallel([], [counter("[idle(n=n + 1)]"), counter()])[1], {})
        with self.assertRaisesRegex(TypeError, "log_1"):
            states(m)

    def test_counterexample_a_composition_that_keeps_the_name_of_the_state_has_no_constructor_of_it(self):
        m = interpret(ir.parallel([], counter(), counter())[1], {})
        with self.assertRaises(NameError):
            m.init()

    def test_a_promotion_unnames_the_constructors_of_the_local_diagram_alone(self):
        m = receipts_py()
        i, p = m.ir_promotes[0]
        L = p.p_ir
        named = replace(m, ir_start=replace(m.ir_start, s_post=post("[G(rs=fdict())]", "G")), ir_promotes=[(i, replace(p, p_ir=replace(
            L, l_starts=[replace(s, ls_post=post("[pending(n=v)]", "pending", prm=["v"])) for s in L.l_starts],
            l_edges=[replace(e, e_post=post("[accepted(n=n)]", "accepted", pre=["n"])) for e in L.l_edges])))])
        out, inputs = ir.csdfirpromote(named)[1], {"arrive": [("k", 1)], "accept": [("k", 1)], "rs": ["k"]}
        self.assertEqual(render_python(out.ir_start.s_post), "[G(rs=fdict())]")
        self.assertEqual(lts(interpret(out, inputs)), lts(interpret(ir.promote_all(m)[1], inputs)))


if __name__ == "__main__":
    unittest.main()
