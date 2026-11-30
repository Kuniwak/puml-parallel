"""csdfbmc.checks_requests answers what a walk asks of the checks module,
besides the glue's atoms, as the walk itself computes it."""
import unittest

from csdfbmc.checks import Checks
from csdfbmc.checks_requests import checks_handler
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


if __name__ == "__main__":
    unittest.main()
