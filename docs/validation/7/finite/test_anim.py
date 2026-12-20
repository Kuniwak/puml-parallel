"""The operations of animcmd on the animation driver (DRIVER_ja.md, animcmd) of the coin box.

Counterexample: a session left out that stood for the newest of several would walk another session than the one meant."""
import json
import unittest

import load  # noqa: F401  (the import path)
import drivers
from anim import Animation, AnimError
from typed import Defs
from typed_examples import COIN_BOX, LINKED

C2 = {"channel": "coin", "value": 2}


class AnimTest(unittest.TestCase):
    def setUp(self):
        self.a = Animation(COIN_BOX, Defs(LINKED))

    def walk(self, *events):
        """The view after the initial state and the first choice of each event."""
        v = self.a.choose(0, self.a.new()["session"])
        for ev in events:
            v = self.a.choose([c["event"] for c in v["choices"]].index(ev), v["session"])
        return v

    def test_a_new_session_offers_the_initial_states(self):
        v = self.a.new()
        self.assertEqual((v["state"], v["events"]), (None, []))
        self.assertEqual([c["event"] for c in v["choices"]], [None] * len(COIN_BOX.model.init()))

    def test_choosing_goes_to_the_state_of_the_choice_and_adds_its_event(self):
        before = self.walk()
        v = self.walk(C2)
        self.assertEqual(v["events"], [C2])
        self.assertEqual(v["state"], next(c["state"] for c in before["choices"] if c["event"] == C2))

    def test_the_events_of_a_view_are_a_trace_of_the_model(self):
        v = self.walk(C2, {"event": "vend"})
        line = json.dumps({"version": 1, "events": v["events"]})
        self.assertEqual(drivers.trace_validation_lines(COIN_BOX, Defs(LINKED), [line])[0], 0)

    def test_an_event_by_hand_offers_the_values_the_input_enumerator_leaves_out(self):
        by_hand = {"channel": "coin", "value": 3}
        v = self.walk()
        self.assertNotIn(by_hand, [c["event"] for c in v["choices"]])
        offered = self.a.show(v["session"], by_hand)["choices"]
        self.assertEqual([c["event"] for c in offered], [by_hand])
        self.assertEqual(self.a.choose(0, v["session"], by_hand)["events"], [by_hand])

    def test_an_event_by_hand_whose_guard_is_false_offers_nothing(self):
        self.assertEqual(self.a.show(self.walk()["session"], {"channel": "coin", "value": 4})["choices"], [])

    def test_back_undoes_the_last_choice(self):
        before = self.walk()
        s = before["session"]
        self.a.choose([c["event"] for c in before["choices"]].index(C2), s)
        self.assertEqual(self.a.back(s), before)

    def test_an_operation_that_cannot_be_is_an_error_and_changes_nothing(self):
        v = self.a.new()
        for op in (lambda: self.a.back(v["session"]), lambda: self.a.choose(99, v["session"]),
                   lambda: self.a.choose(-1, v["session"]), lambda: self.a.show("none")):
            with self.assertRaises(AnimError):
                op()
        self.assertEqual(self.a.show(v["session"]), v)

    def test_the_session_may_be_left_out_only_when_there_is_one(self):
        v = self.a.new()
        self.assertEqual(self.a.show(), v)
        w = self.a.new()
        with self.assertRaises(AnimError):
            self.a.show()
        self.assertEqual(self.a.list(), [v["session"], w["session"]])
        self.a.close(v["session"])
        self.assertEqual(self.a.show(), w)


if __name__ == "__main__":
    unittest.main()
