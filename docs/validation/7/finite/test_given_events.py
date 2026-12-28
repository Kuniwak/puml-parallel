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


def drive(specification, implementation):
    return drivers.test_driver(specification, DEFS, drivers.ModelAdapter(implementation, DEFS, ALPHABET), STEPS, ALPHABET)


class GivenEventsTest(unittest.TestCase):
    def test_the_trace_validation_driver_tells_the_traces_and_the_failures_of_the_diagram(self):
        for name, query, expected in (
                ("a trace of a value left out", {"events": [C2, VEND]}, True),
                ("a trace whose guard is false", {"events": [C2, C2]}, False),
                ("the refusal of a value left out where the diagram receives it", {"events": [], "refusals": [C2]}, False),
                ("the refusal of a value left out where the guard is false", {"events": [C2], "refusals": [C2]}, True)):
            with self.subTest(name):
                self.assertEqual(member(**query), expected)

    def test_the_refusal_driver_leaves_a_value_the_input_enumerator_leaves_out_unrefused(self):
        self.assertEqual(drivers.refusals(NARROW, DEFS, [[]], ALPHABET), [([], [VEND, {"type": "TICK"}])])

    def test_the_implementation_driver_takes_an_offered_value_the_input_enumerator_leaves_out(self):
        lines = [json.dumps(C2), json.dumps(VEND)]
        self.assertEqual(drivers.impl(NARROW, DEFS, lines), (0, [*lines, json.dumps({"type": "TICK"})]))

    def test_the_test_driver_finds_no_violation_between_the_two_models_of_one_diagram(self):
        for name, specification, implementation in (("the specification leaves the value out", NARROW, COIN_BOX),
                                                    ("the implementation leaves the value out", COIN_BOX, NARROW)):
            with self.subTest(name):
                self.assertEqual(drive(specification, implementation), (drivers.YES, []))

    def test_the_test_driver_still_finds_the_implementation_that_takes_any_coin(self):
        self.assertIn(("safety", [C2, C2]), drive(NARROW, LAX_COIN_BOX)[1])

    def test_counterexample_a_driver_that_asks_the_event_enumerator_reports_a_violation(self):
        with mock.patch.object(drivers, "takes", enumerated):
            self.assertFalse(member(events=[C2, VEND]))
            self.assertIn(("safety", [C2]), drive(NARROW, COIN_BOX)[1])


if __name__ == "__main__":
    unittest.main()
