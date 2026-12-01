"""Input functions (docs/NEXT_STATE_FUNCTIONS.md, Input functions): a
received field an input function gives takes the valuations the function
returns of the state before the step, which the guard still filters,
instead of ranging over its type."""
import json
import os
import tempfile
import unittest

from csdfbmc.tests import fixture
from csdfbmc.tests.fixture import atom, diagram, edge, inputs

# n counts up through the jobs a start receives, one more than n each.
CHECKS = 'TYPES = {"N": [0, 1, 2, 3], "Job": list(range(1000)), "Prio": [0, 1]}\n'


def counter(*guard, event="start?job"):
    return diagram({"a": ["n"]}, "a", init_post=[atom("$n' == 0")], edges=[
        edge("a", "a", event, guard=[atom("$job == $n + 1 and $job <= 3"), *guard], post=[atom("$n' == $job")], line=7),
    ], types={"n": "N"}, channels={"start": ["Job", "Prio"][:event.count("?") + event.count("!")]})


def walk(test, d, defs, *args):
    """csdfbmc --stats --json on d, the glue reading the definitions defs."""
    from csdfbmc.__main__ import main
    tmp = tempfile.TemporaryDirectory()
    test.addCleanup(tmp.cleanup)
    path = os.path.join(tmp.name, "defs.py")
    with open(path, "w", encoding="utf-8") as f:
        f.write(defs)
    return fixture.run_main(test, main, d, "--evaluator-module", f"csdfbmc.python_glue {path}", *args, checks=CHECKS)


NEXT_JOB = "def Jobs(n):\n    return [(n + 1,)] if n < 3 else []\n"


class InputFunctionTest(unittest.TestCase):
    def test_a_field_an_input_function_gives_takes_its_valuations_instead_of_its_type(self):
        for name, d, tried in (("ranging over its type", counter(), 4000),
                               ("given by an input function", counter(inputs("Jobs", ["n"], ["job"])), 3)):
            with self.subTest(name):
                # Execute
                code, out, err = walk(self, d, NEXT_JOB, "--stats", "--json")

                # Assert
                self.assertEqual(1, code, err)
                result = json.loads(out)
                self.assertEqual(4, result["states"], err)
                self.assertEqual(tried, result["stats"][0]["tried"])

    def test_the_guard_still_filters_what_it_returns(self):
        # Setup: the function offers two jobs; the guard takes only the next.
        defs = "def Jobs(n):\n    return [(n + 1,), (n + 2,)]\n"

        # Execute
        code, out, err = walk(self, counter(inputs("Jobs", ["n"], ["job"])), defs, "--stats", "--json")

        # Assert
        self.assertEqual(1, code, err)
        result = json.loads(out)
        self.assertEqual(4, result["states"])
        self.assertEqual((8, 3), (result["stats"][0]["tried"], result["stats"][0]["guard_held"]))

    def test_a_field_no_input_function_gives_ranges_over_its_type_beside_it(self):
        # Execute
        code, out, err = walk(self, counter(inputs("Jobs", ["n"], ["job"]), event="start?job?prio"), NEXT_JOB, "--stats", "--json")

        # Assert
        self.assertEqual(1, code, err)
        result = json.loads(out)
        self.assertEqual(4, result["states"])
        self.assertEqual((6, 6), (result["stats"][0]["tried"], result["stats"][0]["guard_held"]))

    def test_a_state_it_returns_nothing_of_is_stuck_with_no_value_to_try(self):
        # Execute
        code, out, err = walk(self, counter(inputs("Jobs", ["n"], ["job"])), NEXT_JOB)

        # Assert
        self.assertEqual(1, code, err)
        self.assertIn("stuck: a --> a : start?job (line 7): no value of ?job to try\n", out)

    def test_a_value_outside_the_type_of_its_field_stops_the_walk_naming_the_edge_the_function_and_the_value(self):
        # Execute
        code, _, err = walk(self, counter(inputs("Jobs", ["n"], ["job"])), "def Jobs(n):\n    return [(1000,)]\n")

        # Assert
        self.assertEqual(2, code)
        self.assertIn("a --> a : start?job (line 7): the input function Jobs returned the value 1000 of the field job, "
                      "which is no value of its type Job; an input function returns values of its fields' types", err)

    def test_an_input_function_of_a_field_the_edge_sends_is_refused(self):
        # Setup: a composition made the field sent, another side's value.
        d = counter(inputs("Jobs", ["n"], ["job"]), event="start!job")

        # Execute
        code, _, err = walk(self, d, NEXT_JOB)

        # Assert
        self.assertEqual(2, code)
        self.assertIn("a --> a : start!job (line 7): the input function Jobs gives the field job of the channel start, "
                      "which another process sends", err)


if __name__ == "__main__":
    unittest.main()
