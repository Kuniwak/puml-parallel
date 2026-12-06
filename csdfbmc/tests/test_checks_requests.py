"""csdfbmc.checks_requests answers what a walk asks of the checks module,
besides the glue's atoms, as the walk itself computes it."""
import io
import json
import unittest

from csdfbmc.tests import fixture

from csdfbmc.checks import NO_CODE, Checks
from csdfbmc.checks_requests import checks_handle
from csdfbmc.protocol import combined, serve
from csdfbmc.python_glue import evaluator
from csdfbmc.values import on_demand_record, record, sample

HELLO = {"op": "hello", "protocol": 3}


def greeted(checks: Checks):
    handle = checks_handle(checks)
    handle(HELLO)
    return handle


class HelloTest(unittest.TestCase):
    def test_hello_of_the_checks_alone_lists_their_requests_and_names_no_language(self):
        # Setup
        handle = checks_handle(Checks(code=NO_CODE, types={}))

        # Execute
        answer = handle(HELLO)

        # Assert
        self.assertEqual({"protocol": 3, "supports": ["checks", "decide", "apply", "ghosts", "invariants", "module_symmetric"]}, answer)

    def test_hello_of_a_glue_combined_with_the_checks_names_the_glue_and_lists_both(self):
        # Setup
        handle = combined(evaluator([]), checks_handle(Checks(code=NO_CODE, types={})))

        # Execute
        answer = handle(HELLO)

        # Assert
        self.assertEqual({"language": "python", "protocol": 3, "provides": ["evaluation", "rendering"], "markers": "2", "reads": ["1", "2"],
                          "supports": ["symmetric", "lint", "lint_function", "boundaries", "inputs", "lift", "checks", "decide", "apply", "ghosts", "invariants", "module_symmetric"]}, answer)

    def test_a_combined_handle_routes_each_request_to_the_handle_that_answers_it(self):
        # Setup
        handle = combined(evaluator([]), checks_handle(Checks(code=NO_CODE, types={"T": [1]})))
        handle(HELLO)

        # Execute
        guard = handle({"op": "guard", "atom": {"text": ["", " > 0"], "holes": [0], "primed": [False]}, "values": [[1]]})
        checks = handle({"op": "checks"})

        # Assert
        self.assertEqual(({"results": [True]}, {"T": {"domain": {"values": [1]}}}), (guard, checks["types"]))

    def test_a_combined_handle_refuses_requests_when_a_hello_failed(self):
        # Setup
        def refusing(request: dict) -> dict:
            return {"error": "no hello"} if request.get("op") == "hello" else {"results": []}
        handle = combined(evaluator([]), refusing)
        handle(HELLO)

        # Execute
        answer = handle({"op": "guard", "atom": {"text": ["", " > 0"], "holes": [0], "primed": [False]}, "values": [[1]]})

        # Assert
        self.assertIn("hello", answer["error"])

    def test_a_request_before_hello_is_refused(self):
        # Setup
        handle = checks_handle(Checks(code=NO_CODE, types={}))

        # Execute
        answer = handle({"op": "checks"})

        # Assert
        self.assertIn("hello", answer["error"])


class ChecksTest(unittest.TestCase):
    def test_checks_describes_the_module(self):
        tests = {
            "a listed type gives its values and a sample the values beyond it": (
                Checks(code=NO_CODE, types={"T": [1, 2], "S": sample(["a"], beyond=["b"])}), "types",
                {"T": {"domain": {"values": [1, 2]}},
                 "S": {"domain": {"values": ["a"], "beyond": ["b"]}, "wider": {"values": ["a", "b"]}}}),
            "a record gives its parts and an on_demand_record no values": (
                Checks(code=NO_CODE, types={"R": record(k=[1]), "O": on_demand_record(k=sample([1], beyond=[2]))}), "types",
                {"R": {"domain": {"values": [{"k": 1}], "record": {"k": {"values": [1]}}}},
                 "O": {"domain": {"on_demand_record": {"k": {"values": [1], "beyond": [2]}}},
                       "wider": {"on_demand_record": {"k": {"values": [1, 2]}}}}}),
            "the symmetric types are listed": (
                Checks(code=NO_CODE, types={"ID": ["a", "b"]}, symmetric=("ID",)), "symmetric", ["ID"]),
            "the ghosts give their initial values and what each update reads": (
                fixture.local_checks(types={}, ghosts={"total": ([], {"add": lambda total, n: total + [n]}), "count": (0, {})}), "ghosts",
                [{"name": "total", "initial": (), "updates": {"add": ["n", "total"]}},
                 {"name": "count", "initial": 0, "updates": {}}]),
            "the invariants give what they read or null for any keyword": (
                fixture.local_checks(types={}, invariants={"low": lambda x, total: x < total, "any": lambda **kw: True}), "invariants",
                [{"name": "low", "reads": ["total", "x"]}, {"name": "any", "reads": None}]),
            "the environment gives each function as a truth value, a function or null": (
                Checks(code=NO_CODE, types={}, environment={"$_0 holds": True, "$_0 fits": lambda x: x > 0, "$_0 waits": None}), "environment",
                {"$_0 holds": True, "$_0 fits": "function", "$_0 waits": None}),
        }
        for name, (checks, key, expected) in tests.items():
            with self.subTest(name):
                # Setup
                handle = greeted(checks)

                # Execute
                answer = handle({"op": "checks"})

                # Assert
                self.assertEqual(expected, answer[key])


class RequestsTest(unittest.TestCase):
    def test_a_request_is_answered_as_the_walk_computes_it(self):
        tests = {
            "decide gives the value of a function per list of values": (
                Checks(code=NO_CODE, types={}, environment={"$_0 fits": lambda x: x > 0}),
                {"op": "decide", "function": "$_0 fits", "values": [[1], [0]]}, [True, False]),
            "decide gives null for a function left to --env": (
                Checks(code=NO_CODE, types={}, environment={"$_0 waits": None}),
                {"op": "decide", "function": "$_0 waits", "values": [[1]]}, [None]),
            "apply gives the value of a function a term applies, frozen": (
                Checks(code=NO_CODE, types={}, environment={"pair": lambda x: [x, x]}),
                {"op": "apply", "function": "pair", "values": [[1], [2]]}, [(1, 1), (2, 2)]),
            "ghosts gives the ghosts after an event per binding": (
                fixture.local_checks(types={}, ghosts={"total": (0, {"add": lambda total, n: total + n}), "count": (0, {})}),
                {"op": "ghosts", "event": "add", "envs": [{"total": 1, "count": 3, "n": 2}, {"total": 0, "count": 0, "n": 5}]},
                [[3, 3], [5, 0]]),
            "invariants gives the broken invariants per binding, skipping those it does not bind": (
                fixture.local_checks(types={}, invariants={"low": lambda x: x < 2, "pos": lambda y: y > 0}),
                {"op": "invariants", "envs": [{"x": 1}, {"x": 3, "y": 0}]}, [[], ["low", "pos"]]),
        }
        for name, (checks, request, expected) in tests.items():
            with self.subTest(name):
                # Setup
                handle = greeted(checks)

                # Execute
                answer = handle(request)

                # Assert
                self.assertEqual({"results": expected}, answer)

    def test_a_request_the_checks_module_cannot_answer_is_refused(self):
        tests = {
            "decide of a function that gives no truth value": (
                Checks(code=NO_CODE, types={}, environment={"$_0 fits": lambda x: x}),
                {"op": "decide", "function": "$_0 fits", "values": [[1]]}, "gives True or False"),
            "decide of a function ENVIRONMENT does not declare": (
                Checks(code=NO_CODE, types={}, environment={}),
                {"op": "decide", "function": "$_0 fits", "values": [[1]]}, "does not declare"),
            "a request without a field its op needs": (
                Checks(code=NO_CODE, types={}), {"op": "ghosts", "envs": [{}]}, "malformed request: a request 'ghosts' carries 'event'"),
            "ghosts of a binding without a name an update reads": (
                fixture.local_checks(types={}, ghosts={"total": (0, {"add": lambda total, n: total + n})}),
                {"op": "ghosts", "event": "add", "envs": [{"total": 0}]}, "malformed request: binding 0 of ghosts binds no 'n'"),
            "ghosts of a binding without a ghost an event keeps": (
                fixture.local_checks(types={}, ghosts={"count": (0, {})}),
                {"op": "ghosts", "event": "add", "envs": [{}]}, "malformed request: binding 0 of ghosts binds no 'count'"),
        }
        for name, (checks, request, said) in tests.items():
            with self.subTest(name):
                # Setup
                handle = greeted(checks)

                # Execute
                answer = handle(request)

                # Assert
                self.assertIn(said, answer["error"])


def over_lines(checks: Checks, requests: list[dict]) -> list[dict]:
    stdin = io.StringIO("".join(json.dumps(r) + "\n" for r in [HELLO] + requests))
    stdout = io.StringIO()
    serve(combined(evaluator([]), checks_handle(checks)), stdin, stdout)
    return [json.loads(line) for line in stdout.getvalue().splitlines()][1:]


class ModuleSymmetricTest(unittest.TestCase):
    def test_a_module_that_tells_no_ids_apart_is_symmetric(self):
        # Setup
        handle = greeted(fixture.local_checks(types={"ID": ["a", "b"]}, sources=[("m.py", "INVARIANTS = {'few': lambda ids: len(ids) < 2}")],
                                              invariants={"few": lambda ids: len(ids) < 2}))

        # Execute
        answer = handle({"op": "module_symmetric", "names": ["ids"], "maps": [], "groups": [["a", "b"]], "scalars": []})

        # Assert
        self.assertEqual({"symmetric": True}, answer)

    def test_a_module_that_orders_an_id_says_where_and_how(self):
        # Setup
        handle = greeted(fixture.local_checks(types={"ID": ["a", "b"]}, sources=[("m.py", "\nINVARIANTS = {'low': lambda i: i < 'c'}")],
                                              invariants={"low": lambda i: i < "c"}))

        # Execute
        answer = handle({"op": "module_symmetric", "names": ["i"], "maps": [], "groups": [["a", "b"]]})

        # Assert
        self.assertEqual({"symmetric": False, "why": "m.py:2: i is ordered by i < 'c'; i may be an ID, as nothing says not, so the IDs are not interchangeable"}, answer)

    def test_code_given_no_source_is_refused(self):
        # Setup
        handle = greeted(fixture.local_checks({"ID": ["a", "b"]}, invariants={"few": lambda ids: len(ids) < 2}))

        # Execute
        answer = handle({"op": "module_symmetric", "names": [], "maps": [], "groups": [["a", "b"]]})

        # Assert
        self.assertIn("source", answer["error"])

    def test_checks_without_code_tell_no_ids_apart(self):
        # Setup
        handle = greeted(Checks(code=NO_CODE, types={"ID": ["a", "b"]}))

        # Execute
        answer = handle({"op": "module_symmetric", "names": ["i"], "maps": [], "groups": [["a", "b"]]})

        # Assert
        self.assertEqual({"symmetric": True}, answer)


class WireTest(unittest.TestCase):
    def test_the_values_of_checks_cross_in_the_tagged_encoding(self):
        # Setup
        checks = fixture.local_checks(types={"P": sample([(1, 2)], beyond=[(2, 1)]), "R": record(k=[1])}, ghosts={"seen": (set(), {})})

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
        checks = fixture.local_checks({}, environment={"pair": lambda x: (x, x)},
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
