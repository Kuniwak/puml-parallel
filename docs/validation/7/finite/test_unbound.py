"""Unbound post-states (MODEL_ja.md#意味論, DRIVER_ja.md, E33): the BMC driver given its option and the test driver
stop at a transition to one, write the edge names to it (the test driver: π and the edge name) and the state variables
without a value, and exit with status 2.

Counterexample: a driver that does not check treats the unbound post-state as any other and ends with another
status and output on the same model."""
import json
import unittest

import load  # noqa: F401  (the import path)
import drivers
from typed import Defs
from typed_examples import COIN_BOX, UNBOUND_COIN_BOX, DEFS, ALPHABET

COIN = "Idle --> Idle : coin?x ; x > 0 and n + x <= 3 ; n' = n + x"
VEND = "Idle --> Done : vend ; n >= 2 ; n' = n - 2"
C2 = {"channel": "coin", "value": 2}
STEPS = [json.dumps(C2), json.dumps({"event": "vend"})]


class BmcTest(unittest.TestCase):
    def test_given_the_option_the_bmc_writes_the_edge_names_and_the_unbound_variables_and_exits_with_2(self):
        self.assertEqual(drivers.bmc(UNBOUND_COIN_BOX, Defs(DEFS), "never", check_unbound=True),
                         (2, [json.dumps([COIN, VEND]), json.dumps(["n"])]))

    def test_given_the_option_the_bmc_finds_nothing_on_a_model_without_an_unbound_post_state(self):
        self.assertEqual(drivers.bmc(COIN_BOX, Defs(DEFS), "never", check_unbound=True), (0, []))

    def test_counterexample_a_bmc_that_does_not_check_ends_with_another_status(self):
        self.assertEqual(drivers.bmc(UNBOUND_COIN_BOX, Defs(DEFS), "never", check_unbound=False), (0, []))


class TestDriverTest(unittest.TestCase):
    def run_driver(self, check_unbound=True):
        return drivers.test_driver(UNBOUND_COIN_BOX, Defs(DEFS), drivers.ModelAdapter(COIN_BOX, ALPHABET), STEPS,
                                   ALPHABET, check_unbound)

    def test_the_test_driver_records_pi_the_edge_name_and_the_unbound_variables_and_exits_with_2(self):
        self.assertEqual(self.run_driver(), (2, [("unbound", [C2], VEND, ["n"])]))

    def test_the_test_driver_records_nothing_on_a_spec_without_an_unbound_post_state(self):
        self.assertEqual(drivers.test_driver(COIN_BOX, Defs(DEFS), drivers.ModelAdapter(COIN_BOX, ALPHABET), STEPS,
                                             ALPHABET), (0, []))

    def test_counterexample_a_test_driver_that_does_not_check_ends_with_another_status_and_record(self):
        self.assertEqual(self.run_driver(check_unbound=False), (0, []))


if __name__ == "__main__":
    unittest.main()
