"""Input functions (docs/NEXT_STATE_FUNCTIONS.md, Input functions): a
received field an input function gives takes the valuations the function
returns of the state before the step, which the guard still filters,
instead of ranging over its type."""
import json
import os
import tempfile
import unittest

from csdfbmc.tests import fixture
from csdfbmc.tests.fixture import atom, diagram, edge, eq, exists, inputs

# n counts up through the jobs a start receives, one more than n each.
CHECKS = 'TYPES = {"N": [0, 1, 2, 3], "Job": list(range(1000)), "Prio": [0, 1]}\n'


def counter(*guard, event="start?job"):
    return diagram({"a": ["n"]}, "a", init_post=[atom("$n' == 0")], edges=[
        edge("a", "a", event, guard=[atom("$job == $n + 1 and $job <= 3"), *guard], post=[atom("$n' == $job")], drawn=[("d.puml", 7)]),
    ], types={"n": "N"}, channels={"start": ["Job", "Prio"][:event.count("?") + event.count("!")]})


def walk(test, d, defs, *args, checks=CHECKS):
    """csdfirbmc --stats --json on d and checks, the glue reading the
    definitions defs."""
    from csdfbmc.__main__ import main
    tmp = tempfile.TemporaryDirectory()
    test.addCleanup(tmp.cleanup)
    path = os.path.join(tmp.name, "defs.py")
    with open(path, "w", encoding="utf-8") as f:
        f.write(defs)
    return fixture.run_main(test, main, d, "--evaluator-module", f"csdfbmc.python_glue {path}", *args, checks=checks)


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

    def test_an_input_function_enumerates_a_type_of_the_checks_data_by_type_values(self):
        # Setup: the checks data names the function of the definitions
        # giving Prio, which an input function enumerates.
        defs = ('def N():\n    return (0, 1, 2, 3)\n\ndef Job():\n    return tuple(range(1000))\n\ndef Prio():\n    return (0, 1)\n\n'
                'def Jobs(n):\n    return [(n + 1, p) for p in type_values("Prio")] if n < 3 else []\n')
        data = json.dumps({"csdf-checks": 2, "types": {"N": "N", "Job": "Job", "Prio": "Prio"}})

        # Execute
        code, out, err = walk(self, counter(inputs("Jobs", ["n"], ["job", "prio"]), event="start?job?prio"), defs, "--stats", "--json",
                              checks=data)

        # Assert
        self.assertEqual(1, code, err)
        result = json.loads(out)
        self.assertEqual(4, result["states"])
        self.assertEqual((6, 6), (result["stats"][0]["tried"], result["stats"][0]["guard_held"]))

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

    def test_two_input_functions_giving_one_field_are_joined_on_it(self):
        # Setup: as two sides of a sync give them. Some gives the next job
        # and the one after; Odd gives the odd jobs up to 3, each of one
        # priority; they agree on the next job when it is odd.
        defs = NEXT_JOB + ("def Some(n):\n    return [(n + 1,), (n + 2,)]\n"
                           "def Odd(n):\n    return [(0, 1), (1, 1), (1, 3)]\n")
        tests = {
            "on all the fields both give": (counter(inputs("Jobs", ["n"], ["job"]), inputs("Some", ["n"], ["job"])), 4, (3, 3)),
            "on the fields both give of more": (counter(inputs("Jobs", ["n"], ["job"]), inputs("Odd", ["n"], ["prio", "job"]), event="start?job?prio"),
                                                2, (2, 2)),
        }
        for name, (d, states, tried) in tests.items():
            with self.subTest(name):
                # Execute
                code, out, err = walk(self, d, defs, "--stats", "--json")

                # Assert
                self.assertEqual(1, code, err)
                result = json.loads(out)
                self.assertEqual(states, result["states"], err)
                self.assertEqual(tried, (result["stats"][0]["tried"], result["stats"][0]["guard_held"]))

    def test_a_hidden_field_it_gives_is_a_value_the_tau_takes_among_its_valuations(self):
        # Setup: as csdfhide prints start?job hidden, job bound by ∃ in the
        # guard and in the post.
        job = {"kind": "bound", "index": 0}
        hidden = inputs("Jobs", ["n"], [job])
        d = diagram({"a": ["n"]}, "a", init_post=[atom("$n' == 0")], edges=[
            edge("a", "a", "tau", guard=[exists("Job", hidden)], post=[exists("Job", hidden, eq("n'", job))], drawn=[("d.puml", 7)]),
        ], types={"n": "N"}, channels={})

        # Execute
        code, out, err = walk(self, d, NEXT_JOB, "--json")

        # Assert
        self.assertEqual(1, code, err)
        result = json.loads(out)
        self.assertEqual(4, result["states"], err)
        self.assertEqual(["tau", "tau", "tau"], result["deadlocks"][0]["trace"])

    def test_a_promoted_input_function_is_asked_of_the_instance_its_id_names(self):
        # Setup: csdf/bmc/explore/testdata/inputs, as csdfpromote prints it: the inputs
        # of Jobs read counters[k].n, so it is asked per value of ?k.
        from csdfbmc.__main__ import main
        d, checks_path, checks = fixture.testdata_files("inputs/inputs.json", "inputs/checks.py")

        # Execute
        code, out, err = fixture.run_main(self, main, d, "--evaluator-module", f"csdfbmc.python_glue {checks_path}",
                                          "--stats", "--json", checks=checks)

        # Assert
        self.assertEqual(1, code, err)
        result = json.loads(out)
        self.assertEqual(25, result["states"], err)
        start = next(s for s in result["stats"] if "start" in s["edge"])
        self.assertEqual((30, 30), (start["tried"], start["guard_held"]))

    def test_a_global_input_function_gives_the_ids_of_a_sync_from_the_maps(self):
        # Setup: csdf/bmc/explore/testdata/candidates, as csdfpromote prints it: Pairs
        # gives b and i of put, one pair per empty box and item made.
        from csdfbmc.__main__ import main
        d, checks_path, checks = fixture.testdata_files("candidates/candidates.json", "candidates/checks.py")

        # Execute
        code, out, err = fixture.run_main(self, main, d, "--evaluator-module", f"csdfbmc.python_glue {checks_path}",
                                          "--stats", "--json", checks=checks)

        # Assert: the states of the walk ranging b and i over their types.
        result = json.loads(out)
        self.assertEqual(816, result["states"], err)
        put = next(s for s in result["stats"] if "put" in s["edge"])
        self.assertEqual((1125, 1125), (put["tried"], put["guard_held"]))

    def test_a_state_it_returns_nothing_of_is_stuck_with_no_value_to_try(self):
        # Execute
        code, out, err = walk(self, counter(inputs("Jobs", ["n"], ["job"])), NEXT_JOB)

        # Assert
        self.assertEqual(1, code, err)
        self.assertIn("stuck: a --> a : start?job (d.puml:L7): no value of ?job to try\n", out)

    def test_what_an_input_function_raises_starts_with_the_edge_it_answered_for(self):
        # Execute
        code, _, err = walk(self, counter(inputs("Jobs", ["n"], ["job"])), "def Jobs(n):\n    return [(n // 0,)]\n")

        # Assert
        self.assertEqual(2, code, err)
        self.assertTrue(err.startswith("csdfirbmc: a --> a : start?job (d.puml:L7): the python glue answered inputs of the function Jobs: "), err)

    def test_a_breach_or_a_field_it_may_not_give_stops_with_exit_2_naming_what(self):
        # A field the edge sends: a composition made it another side's value.
        tests = {
            "a value outside its field's type": (counter(inputs("Jobs", ["n"], ["job"])), "def Jobs(n):\n    return [(1000,)]\n",
                                                 "a --> a : start?job (d.puml:L7): the input function Jobs returned the value 1000 of the field job, "
                                                 "which is no value of its type Job; an input function returns values of its fields' types"),
            "a field the edge sends": (counter(inputs("Jobs", ["n"], ["job"]), event="start!job"), NEXT_JOB,
                                       "a --> a : start!job (d.puml:L7): the input function Jobs gives the field job of the channel start, "
                                       "which another process sends"),
        }
        for name, (d, defs, said) in tests.items():
            with self.subTest(name):
                # Execute
                code, _, err = walk(self, d, defs)

                # Assert
                self.assertEqual(2, code)
                self.assertIn(said, err)

if __name__ == "__main__":
    unittest.main()
