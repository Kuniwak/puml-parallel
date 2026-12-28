"""Unbound post-states (MODEL_ja.md#意味論, DRIVER_ja.md, E33): the BMC driver built with its check check-unbound and the test driver
stop at a transition to one, write (the test driver: record) one JSON line {"edges": [...], "unbound": [...]} of the
edge names to it and the state variables without a value (the test driver: with π as "events"), and exit with status 5.

Counterexample: a driver that does not check, here one that takes the unbound post-state as any other, ends with
another status and output on the same model. For a driver that does not check, a model that reaches an unbound
post-state breaks the driver's precondition (DRIVER_ja.md#ドライバーの事前条件)."""
import json
import unittest

import load  # noqa: F401  (the import path)
import drivers
from types import SimpleNamespace

from typed import Defs, Typed, unbound
from typed_examples import COIN_BOX, UNBOUND_COIN_BOX, UNBOUND_REFUND_COIN_BOX, LINKED, NEVER_LINKED, ALPHABET

COIN = "Idle --> Idle : coin?x ; x > 0 and n + x <= 3 ; n' = n + x"
VEND = "Idle --> Done : vend ; n >= 2 ; n' = n - 2"
REFUND = "Idle --> Idle : tau ; n == 3 ; n' = 0"
C1 = {"type": "CHANNEL", "name": "coin", "value": 1}
C2 = {"type": "CHANNEL", "name": "coin", "value": 2}
STEPS = [json.dumps({"version": 1, "steps": [drivers.perform(C2), drivers.perform({"type": "EVENT", "name": "vend"})]})]


class UnboundTest(unittest.TestCase):
    def test_the_unbound_variables_are_in_the_order_the_state_declares_them(self):
        t = Typed(model=None, channel_types={}, var_types={"S": {"z": "Count", "a": "Count", "m": "Count"}}, make_state=None)
        t.model = SimpleNamespace(state_id=lambda s: "S", var_of=lambda s: {"a": 0})
        self.assertEqual(unbound(t, ("S",)), ["z", "m"])


class BmcTest(unittest.TestCase):
    def test_built_with_the_check_the_bmc_writes_the_edge_names_and_the_unbound_variables_and_exits_with_5(self):
        self.assertEqual(drivers.bmc(UNBOUND_COIN_BOX, Defs(NEVER_LINKED), check_unbound=True),
                         (5, [json.dumps({"version": 1, "edges": [COIN, VEND], "unbound": ["n"]})]))

    def test_built_with_the_check_the_bmc_finds_nothing_on_a_model_without_an_unbound_post_state(self):
        self.assertEqual(drivers.bmc(COIN_BOX, Defs(NEVER_LINKED), check_unbound=True), (0, []))

    def test_counterexample_a_bmc_that_does_not_check_ends_with_another_status(self):
        self.assertEqual(drivers.bmc(UNBOUND_COIN_BOX, Defs(NEVER_LINKED), check_unbound=False), (0, []))


class TestDriverTest(unittest.TestCase):
    def run_driver(self, check_unbound=True):
        return drivers.test_driver(UNBOUND_COIN_BOX, Defs(LINKED), drivers.ModelAdapter(COIN_BOX, Defs(LINKED), ALPHABET), STEPS,
                                   ALPHABET, check_unbound)

    def test_the_test_driver_records_pi_the_edge_name_and_the_unbound_variables_and_exits_with_5(self):
        self.assertEqual(self.run_driver(), (5, [json.dumps({"version": 1, "events": [C2], "edges": [VEND], "unbound": ["n"]})]))

    def test_pi_leaves_out_the_event_of_the_fire_step_whose_transitions_gave_the_unbound_post_state(self):
        steps = [json.dumps({"version": 1, "steps": [drivers.perform(C1), drivers.perform(C2)]})]
        got = drivers.test_driver(UNBOUND_REFUND_COIN_BOX, Defs(LINKED), drivers.ModelAdapter(COIN_BOX, Defs(LINKED), ALPHABET), steps,
                                  ALPHABET)
        self.assertEqual(got, (5, [json.dumps({"version": 1, "events": [C1], "edges": [REFUND], "unbound": ["n"]})]))

    def test_the_test_driver_records_nothing_on_a_spec_without_an_unbound_post_state(self):
        self.assertEqual(drivers.test_driver(COIN_BOX, Defs(LINKED), drivers.ModelAdapter(COIN_BOX, Defs(LINKED), ALPHABET), STEPS,
                                             ALPHABET), (0, []))

    def test_counterexample_a_test_driver_that_does_not_check_ends_with_another_status_and_record(self):
        self.assertEqual(self.run_driver(check_unbound=False), (0, []))


if __name__ == "__main__":
    unittest.main()
