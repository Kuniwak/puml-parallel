"""cspmcsdf of CSPM_ja.md: the exploration evaluates the arguments, the arithmetic, the guards and if while it expands
a name, as FDR does, so that the states are terms with values (COUNT(2)); the errors of CSPM_ja.md#出力-1 by their
numbers; and the output is an IR whose edge names are those csdfir gives the diagram written from it."""
import unittest

import load  # noqa: F401  (the import path)
from cspm import CspmError
from cspmcsdf import cspmcsdf
from invariants import violations

COUNTER = """
channel down, up
COUNT(n) = n > 0 & down -> COUNT(n - 1)
UP(n) = up -> UP(n + 1)
"""


def names(m):
    """The names of the states of the IR m, by state ID."""
    return [m["states"][s]["name"] for s in sorted(m["states"], key=lambda s: int(s[1:]))]


def transitions(m):
    """The edges of m as (src name, event, dst name)."""
    n = {s: v["name"] for s, v in m["states"].items()}
    return sorted((n[e["src"]], e["event"].get("name", e["event"]["type"]), n[e["dst"]]) for e in m["edges"])


def run(script, process, max_states=10000):
    return cspmcsdf(script, process, ["isabelle"], max_states)


class ArgumentTest(unittest.TestCase):
    def test_the_process_of_an_application_is_explored_with_its_arguments_evaluated(self):
        m = run(COUNTER, "COUNT(3)")
        self.assertEqual(names(m), ["COUNT(3)", "COUNT(2)", "COUNT(1)", "COUNT(0)"])
        self.assertEqual(transitions(m), [("COUNT(1)", "down", "COUNT(0)"), ("COUNT(2)", "down", "COUNT(1)"),
                                          ("COUNT(3)", "down", "COUNT(2)")])

    def test_the_argument_of_process_is_an_expression_without_names(self):
        self.assertEqual(names(run(COUNTER, "COUNT(1 + 1)"))[0], "COUNT(2)")

    def test_counterexample_an_argument_of_process_with_a_name_is_an_error(self):
        with self.assertRaises(CspmError) as c:
            run(COUNTER + "N = 3\n", "COUNT(N)")
        self.assertEqual(c.exception.condition, 2)

    def test_a_false_guard_is_stop(self):
        self.assertEqual(run(COUNTER, "COUNT(0)")["edges"], [])

    def test_if_takes_the_branch_its_condition_chooses_and_leaves_the_other_unevaluated(self):
        m = run("channel a\nP(n) = if n == 0 then STOP else a -> P(10 / n - 10)\n", "P(1)")
        self.assertEqual(names(m), ["P(1)", "P(0)"])

    def test_a_boolean_argument_is_written_true_or_false(self):
        m = run("channel a\nT(b) = a -> T(not b)\n", "T(true)")
        self.assertEqual(names(m), ["T(true)", "T(false)"])

    def test_a_value_definition_is_its_value(self):
        self.assertEqual(names(run(COUNTER + "N = 2 * 1\nS = COUNT(N)\n", "S")), ["S", "COUNT(1)", "COUNT(0)"])

    def test_a_parameter_hides_a_channel_of_its_name(self):
        with self.assertRaises(CspmError) as c:
            run("channel n\nP(n) = n -> STOP\n", "P(1)")
        self.assertEqual(c.exception.condition, 9)

    def test_the_quotient_rounds_down_and_the_remainder_follows_it(self):
        script = "channel a\nP(n) = a -> STOP\n"
        for process, name in [("P(-7 / 2)", "P(-4)"), ("P(-7 % 2)", "P(1)"), ("P(7 % -2)", "P(-1)"), ("P(7 / 2)", "P(3)")]:
            with self.subTest(process=process):
                self.assertEqual(names(run(script, process))[0], name)

    def test_counterexample_a_quotient_rounded_toward_zero_differs(self):
        self.assertNotEqual(int(-7 / 2), -7 // 2)


class ErrorTest(unittest.TestCase):
    CASES = [
        ("too many arguments", COUNTER, "COUNT(1, 2)", 8),
        ("too few arguments", COUNTER + "S = down -> COUNT\n", "S", 8),
        ("arguments to a definition without parameters", "P = STOP\n", "P(1)", 8),
        ("a guard of an integer", "channel a\nP(n) = n & a -> STOP\n", "P(1)", 9),
        ("a condition of an integer", "P(n) = if n then STOP else SKIP\n", "P(1)", 9),
        ("arithmetic on a boolean", "channel a\nP(b) = a -> P(b + 1)\n", "P(true)", 9),
        ("a comparison of an integer with a boolean", "channel a\nP(n) = n == true & a -> STOP\n", "P(1)", 9),
        ("not of an integer", "channel a\nP(n) = not n & a -> STOP\n", "P(1)", 9),
        ("a process as an argument", "P(x) = STOP\nQ = P(STOP)\n", "Q", 9),
        ("an integer as a process", "P(n) = n\n", "P(1)", 9),
        ("a division by zero", "channel a\nP(n) = a -> P(n / 0)\n", "P(1)", 10),
        ("a remainder by zero", "channel a\nP(n) = a -> P(n % 0)\n", "P(1)", 10),
        ("an undefined name", "P = Q\n", "P", 3),
        ("a set as a process", "S = {}\nP = S\n", "P", 3),
        ("unguarded recursion", "channel a\nP = P [] a -> STOP\n", "P", 4),
        ("unguarded recursion through arguments", "C(n) = C(n + 1)\n", "C(0)", 4),
        ("an undefined process", "P = STOP\n", "Q", 2),
    ]

    def test_each_error_has_its_condition(self):
        for why, script, process, condition in self.CASES:
            with self.subTest(why):
                with self.assertRaises(CspmError) as c:
                    run(script, process, max_states=50)
                self.assertEqual(c.exception.condition, condition)


class IntRangeTest(unittest.TestCase):
    """FDR's Int: from -2^31+1 to 2^31-1, inclusive."""
    SCRIPT = "channel a\nP(n) = a -> STOP\nQ(n) = a -> Q(n + 1)\nR(n) = a -> R(n - 1)\n"

    def test_the_bounds_are_integers(self):
        for process in ["P(2147483647)", "P(-2147483647)", "P(2147483646 + 1)", "P(-2147483646 - 1)"]:
            with self.subTest(process=process):
                self.assertTrue(names(run(self.SCRIPT, process))[0].startswith("P("))

    def test_counterexample_one_past_each_bound_is_an_error(self):
        for process in ["P(2147483648)", "P(-2147483648)", "P(-2147483647 - 1)", "Q(2147483647)",
                        "R(-2147483647)", "P(2147483647 + 1 - 1)"]:
            with self.subTest(process=process):
                with self.assertRaises(CspmError) as c:
                    run(self.SCRIPT, process)
                self.assertEqual(c.exception.condition, 11)


class MaxStatesTest(unittest.TestCase):
    def test_a_process_of_as_many_states_as_the_limit_is_explored(self):
        self.assertEqual(len(run(COUNTER, "COUNT(3)", max_states=4)["states"]), 4)

    def test_counterexample_a_process_of_one_state_more_is_an_error(self):
        with self.assertRaises(CspmError) as c:
            run(COUNTER, "COUNT(3)", max_states=3)
        self.assertEqual(c.exception.condition, 6)

    def test_an_unbounded_argument_is_stopped_by_the_limit(self):
        with self.assertRaises(CspmError) as c:
            run(COUNTER, "UP(0)", max_states=100)
        self.assertEqual(c.exception.condition, 6)


class OutputTest(unittest.TestCase):
    def test_the_output_is_an_ir_that_meets_the_invariants(self):
        for script, process in [(COUNTER, "COUNT(3)"), ("channel a, b\nP = a -> SKIP [] b -> STOP\n", "P"),
                                ("channel a\nP = (a -> SKIP) ||| (a -> SKIP)\n", "P")]:
            with self.subTest(process=process):
                self.assertEqual(violations(run(script, process)), [])

    def test_several_languages_give_one_edge_per_transition_with_a_string_each(self):
        m = cspmcsdf(COUNTER, "COUNT(1)", ["isabelle", "ja"], 100)
        self.assertEqual(len(m["edges"]), 1)
        self.assertEqual(m["edges"][0]["guard"], ["", ""])


if __name__ == "__main__":
    unittest.main()
