"""csdfirbmc ranges the variable of an any_value over its type, and refuses an
any_value over a type it cannot enumerate (docs/NO_BUILTIN_SYNTAX.md, Posts)."""
import unittest

from csdfbmc.__main__ import main
from csdfbmc.tests import fixture
from csdfbmc.tests.fixture import diagram, edge, eq, lit

ANY_VALUE = {"kind": "any_value", "var": {"kind": "free", "name": "n", "primed": True}, "type": "N"}
D = diagram({"a": ["n"]}, "a", init_post=[eq("n'", lit(0))], edges=[edge("a", "a", "go", post=[ANY_VALUE])], types={"n": "N"})


def walk(test, checks):
    return fixture.run_main(test, main, D, "--evaluator-module", "csdfbmc.python_glue", checks=checks)


class AnyValueTest(unittest.TestCase):
    def test_the_variable_of_an_any_ranges_over_its_type(self):
        # Execute
        code, out, err = walk(self, "TYPES = {'N': range(3)}\n")

        # Assert
        self.assertEqual(0, code, err)
        self.assertIn("states: 3", out)

    def test_an_any_over_a_type_it_cannot_enumerate_is_refused_naming_the_edge(self):
        tests = {
            "a type TYPES has not": "TYPES = {}\n",
            "a sample of its type": "from csdfbmc.values import sample\nTYPES = {'N': sample([0, 1], beyond=[2])}\n",
            "a record of a sampled field": "from csdfbmc.values import record, sample\nTYPES = {'N': record(a=sample([0, 1], beyond=[2]))}\n",
            "a type never listed": "from csdfbmc.values import on_demand_record\nTYPES = {'N': on_demand_record(a=[0, 1])}\n",
        }
        for name, checks in tests.items():
            with self.subTest(name):
                # Execute
                code, _, err = walk(self, checks)

                # Assert
                self.assertEqual(2, code)
                self.assertIn("a --> a : go", err)
                self.assertIn("an any_value ranges n' over the type 'N', whose values the walk cannot enumerate", err)

    def test_an_any_over_the_type_any_is_refused_as_an_any(self):
        # Setup
        d = diagram({"a": ["n"]}, "a", init_post=[eq("n'", lit(0))], edges=[edge("a", "a", "go", post=[dict(ANY_VALUE, type="any")])], types={"n": "any"})

        # Execute
        code, _, err = fixture.run_main(self, main, d, "--evaluator-module", "csdfbmc.python_glue", checks="TYPES = {}\n")

        # Assert
        self.assertEqual(2, code)
        self.assertIn("an any_value ranges n' over the type 'any', whose values the walk cannot enumerate: the type any has no values", err)
