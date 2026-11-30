"""csdfbmc.checks_requests answers what a walk asks of the checks module,
besides the glue's atoms, as the walk itself computes it."""
import io
import json
import unittest

from csdfbmc.checks import Checks
from csdfbmc.checks_requests import checks_handler
from csdfbmc.protocol import serve
from csdfbmc.python_glue import evaluator
from csdfbmc.values import on_demand_record, record, sample

HELLO = {"op": "hello", "protocol": 3}


def greeted(checks: Checks):
    handle = checks_handler(evaluator([]), checks)
    handle(HELLO)
    return handle


class HelloTest(unittest.TestCase):
    def test_hello_adds_the_requests_of_the_checks_to_those_of_the_glue(self):
        # Setup
        handle = checks_handler(evaluator([]), Checks(types={}))

        # Execute
        answer = handle(HELLO)

        # Assert
        self.assertEqual({"language": "python", "protocol": 3,
                          "supports": ["symmetric", "lint", "checks", "decide", "apply", "ghosts", "invariants"]}, answer)


class ChecksTest(unittest.TestCase):
    def test_a_request_before_hello_is_refused(self):
        # Setup
        handle = checks_handler(evaluator([]), Checks(types={}))

        # Execute
        answer = handle({"op": "checks"})

        # Assert
        self.assertIn("hello", answer["error"])

    def test_a_listed_type_gives_its_values_and_a_sample_the_values_beyond_it(self):
        # Setup
        handle = greeted(Checks(types={"T": [1, 2], "S": sample(["a"], beyond=["b"])}))

        # Execute
        answer = handle({"op": "checks"})

        # Assert
        self.assertEqual({"T": {"domain": {"values": [1, 2]}},
                          "S": {"domain": {"values": ["a"], "beyond": ["b"]}, "wider": {"values": ["a", "b"]}}},
                         answer["types"])

    def test_a_record_gives_its_parts_and_an_on_demand_record_no_values(self):
        # Setup
        handle = greeted(Checks(types={"R": record(k=[1]), "O": on_demand_record(k=sample([1], beyond=[2]))}))

        # Execute
        answer = handle({"op": "checks"})

        # Assert
        self.assertEqual({"R": {"domain": {"values": [{"k": 1}], "record": {"k": {"values": [1]}}}},
                          "O": {"domain": {"on_demand_record": {"k": {"values": [1], "beyond": [2]}}},
                                "wider": {"on_demand_record": {"k": {"values": [1, 2]}}}}},
                         answer["types"])

    def test_the_symmetric_types_are_listed(self):
        # Setup
        handle = greeted(Checks(types={"ID": ["a", "b"]}, symmetric=("ID",)))

        # Execute
        answer = handle({"op": "checks"})

        # Assert
        self.assertEqual(["ID"], answer["symmetric"])

    def test_the_ghosts_give_their_initial_values_and_what_each_update_reads(self):
        # Setup
        handle = greeted(Checks(types={}, ghosts={"total": ([], {"add": lambda total, n: total + [n]}), "count": (0, {})}))

        # Execute
        answer = handle({"op": "checks"})

        # Assert
        self.assertEqual([{"name": "total", "initial": (), "updates": {"add": ["n", "total"]}},
                          {"name": "count", "initial": 0, "updates": {}}], answer["ghosts"])

    def test_the_invariants_give_what_they_read_or_null_for_any_keyword(self):
        # Setup
        handle = greeted(Checks(types={}, invariants={"low": lambda x, total: x < total, "any": lambda **kw: True}))

        # Execute
        answer = handle({"op": "checks"})

        # Assert
        self.assertEqual([{"name": "low", "reads": ["total", "x"]}, {"name": "any", "reads": None}], answer["invariants"])

    def test_the_environment_gives_each_function_as_a_truth_value_a_function_or_null(self):
        # Setup
        handle = greeted(Checks(types={}, environment={"$_0 holds": True, "$_0 fits": lambda x: x > 0, "$_0 waits": None}))

        # Execute
        answer = handle({"op": "checks"})

        # Assert
        self.assertEqual({"$_0 holds": True, "$_0 fits": "function", "$_0 waits": None}, answer["environment"])


class EnvironmentTest(unittest.TestCase):
    def test_decide_gives_the_value_of_a_function_per_list_of_values_and_null_where_it_is_left_to_env(self):
        # Setup
        handle = greeted(Checks(types={}, environment={"$_0 fits": lambda x: x > 0, "$_0 waits": None}))

        # Execute
        fits = handle({"op": "decide", "function": "$_0 fits", "values": [[1], [0]]})
        waits = handle({"op": "decide", "function": "$_0 waits", "values": [[1]]})

        # Assert
        self.assertEqual(({"results": [True, False]}, {"results": [None]}), (fits, waits))

    def test_decide_refuses_a_function_that_gives_no_truth_value(self):
        # Setup
        handle = greeted(Checks(types={}, environment={"$_0 fits": lambda x: x}))

        # Execute
        answer = handle({"op": "decide", "function": "$_0 fits", "values": [[1]]})

        # Assert
        self.assertIn("gives True or False", answer["error"])

    def test_apply_gives_the_value_of_a_function_a_term_applies_frozen(self):
        # Setup
        handle = greeted(Checks(types={}, environment={"pair": lambda x: [x, x]}))

        # Execute
        answer = handle({"op": "apply", "function": "pair", "values": [[1], [2]]})

        # Assert
        self.assertEqual({"results": [(1, 1), (2, 2)]}, answer)


class GhostsTest(unittest.TestCase):
    def test_ghosts_gives_the_ghosts_after_an_event_per_binding(self):
        # Setup
        handle = greeted(Checks(types={}, ghosts={"total": (0, {"add": lambda total, n: total + n}), "count": (0, {})}))

        # Execute
        answer = handle({"op": "ghosts", "event": "add", "envs": [{"total": 1, "count": 3, "n": 2}, {"total": 0, "count": 0, "n": 5}]})

        # Assert
        self.assertEqual({"results": [[3, 3], [5, 0]]}, answer)


class InvariantsTest(unittest.TestCase):
    def test_invariants_gives_the_broken_invariants_per_binding_skipping_those_it_does_not_bind(self):
        # Setup
        handle = greeted(Checks(types={}, invariants={"low": lambda x: x < 2, "pos": lambda y: y > 0}))

        # Execute
        answer = handle({"op": "invariants", "envs": [{"x": 1}, {"x": 3, "y": 0}]})

        # Assert
        self.assertEqual({"results": [[], ["low", "pos"]]}, answer)


def over_lines(checks: Checks, requests: list[dict]) -> list[dict]:
    stdin = io.StringIO("".join(json.dumps(r) + "\n" for r in [HELLO] + requests))
    stdout = io.StringIO()
    serve(checks_handler(evaluator([]), checks), stdin, stdout)
    return [json.loads(line) for line in stdout.getvalue().splitlines()][1:]


class WireTest(unittest.TestCase):
    def test_the_values_of_checks_cross_in_the_tagged_encoding(self):
        # Setup
        checks = Checks(types={"P": sample([(1, 2)], beyond=[(2, 1)]), "R": record(k=[1])}, ghosts={"seen": (set(), {})})

        # Execute
        answer, = over_lines(checks, [{"op": "checks"}])

        # Assert
        self.assertEqual(({"domain": {"values": [{"tuple": [1, 2]}], "beyond": [{"tuple": [2, 1]}]},
                           "wider": {"values": [{"tuple": [1, 2]}, {"tuple": [2, 1]}]}},
                          {"domain": {"values": [{"map": [["k", 1]]}], "record": {"k": {"values": [1]}}}},
                          {"set": []}),
                         (answer["types"]["P"], answer["types"]["R"], answer["ghosts"][0]["initial"]))

    def test_the_bindings_and_the_values_of_ghosts_and_apply_cross_in_the_tagged_encoding(self):
        # Setup
        checks = Checks(types={}, environment={"pair": lambda x: (x, x)},
                        ghosts={"seen": (set(), {"add": lambda seen, n: seen | {n}})}, invariants={"few": lambda seen: len(seen) < 2})

        # Execute
        applied, ghosts, broken = over_lines(checks, [
            {"op": "apply", "function": "pair", "values": [[{"tuple": [1]}]]},
            {"op": "ghosts", "event": "add", "envs": [{"seen": {"set": [1]}, "n": {"tuple": [2]}}]},
            {"op": "invariants", "envs": [{"seen": {"set": [1, 2]}}]},
        ])

        # Assert
        self.assertEqual(({"results": [{"tuple": [{"tuple": [1]}, {"tuple": [1]}]}]},
                          {"results": [[{"set": [1, {"tuple": [2]}]}]]},
                          {"results": [["few"]]}),
                         (applied, ghosts, broken))


if __name__ == "__main__":
    unittest.main()
