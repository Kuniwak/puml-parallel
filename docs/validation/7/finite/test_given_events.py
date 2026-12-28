"""The drivers that are given an event (DRIVER_ja.md: トレースバリデーションドライバー, 拒否集合ドライバー, 実装ドライバー,
テストドライバー) ask the event judge whether an edge has it, so that a value the input enumerator leaves out is no
reason to say that the model does not have the event. NARROW is the coin box whose DEFS try the coin 1 alone; its
traces are those of the coin box all the same.

Counterexample: a driver that looks a given event up among those the event enumerator gives reports a violation for a
coin 2, which the diagram receives."""
import json
import unittest
from dataclasses import replace
from unittest import mock

import load  # noqa: F401  (the import path)
import drivers
from step import step
from typed import Defs
from typed_examples import COIN_BOX, LAX_COIN_BOX, LINKED, ALPHABET

NARROW = replace(COIN_BOX, model=replace(COIN_BOX.model, inputs={"coin": [1]}))
DEFS = Defs(LINKED)
C2, VEND = {"type": "CHANNEL", "name": "coin", "value": 2}, {"type": "EVENT", "name": "vend"}
STEPS = [json.dumps({"version": 1, "steps": [drivers.perform(C2), drivers.perform(VEND)]})]


def member(**query):
    return drivers.trace_validation(NARROW, DEFS, {"version": 1, **query})["member"]


def enumerated(m, s, b):
    """The transitions by b among those of the events the event enumerator gives."""
    return [(e, s2) for e, b2, s2 in step(m, s) if b2 == b]


class GivenEventsTest(unittest.TestCase):
    def test_a_trace_of_a_value_the_input_enumerator_leaves_out_is_a_trace(self):
        self.assertTrue(member(events=[C2, VEND]))

    def test_a_trace_whose_guard_is_false_is_no_trace(self):
        self.assertFalse(member(events=[C2, C2]))

    def test_the_refusal_of_a_value_the_input_enumerator_leaves_out_is_no_failure(self):
        self.assertFalse(member(events=[], refusals=[C2]))
        self.assertTrue(member(events=[C2], refusals=[C2]))

    def test_the_refusal_driver_leaves_a_value_the_input_enumerator_leaves_out_unrefused(self):
        self.assertEqual(drivers.refusals(NARROW, DEFS, [[]], ALPHABET), [([], [VEND, {"type": "TICK"}])])

    def test_the_implementation_driver_takes_an_offered_value_the_input_enumerator_leaves_out(self):
        lines = [json.dumps(C2), json.dumps(VEND)]
        self.assertEqual(drivers.impl(NARROW, DEFS, lines), (0, [*lines, json.dumps({"type": "TICK"})]))

    def test_the_test_driver_finds_no_violation_in_the_coin_box(self):
        self.assertEqual(self.drive(COIN_BOX), (drivers.YES, []))

    def test_the_test_driver_still_finds_the_implementation_that_takes_any_coin(self):
        self.assertIn(("safety", [C2, C2]), self.drive(LAX_COIN_BOX)[1])

    def drive(self, implementation):
        return drivers.test_driver(NARROW, DEFS, drivers.ModelAdapter(implementation, ALPHABET), STEPS, ALPHABET)

    def test_counterexample_a_driver_that_asks_the_event_enumerator_reports_a_violation(self):
        with mock.patch.object(drivers, "takes", enumerated):
            self.assertFalse(member(events=[C2, VEND]))
            self.assertIn(("safety", [C2]), self.drive(COIN_BOX)[1])


if __name__ == "__main__":
    unittest.main()
