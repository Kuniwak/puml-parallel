"""The event components of a finite-mode model (MODEL_ja.md): the event judge is_event and the event enumerator events.

The enumerator gives events the judge takes (events_sound of Model_Spec), a receive those of the input enumerator in
its order, and any other pattern its only event. The judge takes also the events the enumerator does not try.

Counterexamples: a judge that takes the enumerated events alone refuses an event a user gives by hand; a judge that
looks at the channel alone takes a value the model does not send; and an enumerator that tries the values of the input
enumerator for a send gives events the judge refuses."""
import unittest
from dataclasses import replace

import load  # noqa: F401  (the import path)
import examples
from glue import lts
from model import TAU, TICK, Hidden, Model, components, out_edges, trying, no_leaf_texts


def one_edge(pattern, inputs=None, send=None):
    """A model of the one edge e of the event pattern pattern, whose other components are not used."""
    return Model(init=None, state_id=None, edges=[], name=None, pattern=lambda e: pattern, inputs=inputs or {},
                 guard=None, leaves=None, leaf_texts=no_leaf_texts, guard_tree=None, trans=None, send=send)


def reachable(m):
    init, steps = lts(m)
    return init | {t for _, _, t in steps if t is not None}


def unsound(m):
    """The (edge, state, event) the enumerator gives and the judge refuses, over the reachable states of m."""
    return [(e, s, b) for s in reachable(m) for e in out_edges(m, s) for b in m.events(e, s) if not m.is_event(e, s, b)]


class EventsTest(unittest.TestCase):
    def test_the_event_enumerator_is_sound_for_the_event_judge(self):
        for name in ("coin_box", "customer", "receipts", "shop"):
            with self.subTest(model=name):
                self.assertEqual(unsound(getattr(examples, name)), [])

    def test_a_receive_tries_the_values_of_the_input_enumerator_in_its_order(self):
        self.assertEqual(one_edge(("c", "?"), {"c": [2, 1]}).events("e", "s"), [("c", 2), ("c", 1)])
        self.assertEqual(one_edge(Hidden(("c", "?")), {"c": [2, 1]}).events("e", "s"),
                         [Hidden(("c", 2)), Hidden(("c", 1))])

    def test_any_other_pattern_stands_for_one_event(self):
        for u, b in [(("a",), ("a",)), (("c", "!", 3), ("c", 3)), (("c", "!"), ("c", "s")), (TAU, TAU),
                     (Hidden(("a",)), Hidden(("a",))), (Hidden(("c", "!")), Hidden(("c", "s"))), (TICK, TICK)]:
            with self.subTest(pattern=u):
                m = one_edge(u, {"c": [7]}, send=lambda e, s: s)
                self.assertEqual(m.events("e", "s"), [b])
                self.assertEqual([x for x in [("a",), ("c", 3), ("c", "s"), TAU, TICK, Hidden(("a",)), Hidden(("c", "s")),
                                              ("d", 3), ("d",)] if m.is_event("e", "s", x)], [b])

    def test_a_receive_stands_for_every_value_of_its_channel(self):
        m = one_edge(("c", "?"), {"c": [1]})
        self.assertTrue(m.is_event("e", "s", ("c", 9)))
        self.assertFalse(m.is_event("e", "s", ("d", 1)))
        self.assertFalse(m.is_event("e", "s", Hidden(("c", 1))))

    def test_a_model_trying_given_events_gives_those_the_judge_takes_after_the_enumerated_ones(self):
        m = one_edge(("c", "?"), {"c": [1]})
        for name, given, expected in (("no event", [], [("c", 1)]),
                                      ("an enumerated event", [("c", 1)], [("c", 1)]),
                                      ("an event not enumerated, twice", [("c", 9), ("c", 9)], [("c", 1), ("c", 9)]),
                                      ("an event of another channel", [("d", 9)], [("c", 1)])):
            with self.subTest(name):
                self.assertEqual(trying(m, given).events("e", "s"), expected)
                self.assertEqual(m.events("e", "s"), [("c", 1)])

    def test_counterexample_a_judge_of_the_enumerated_events_alone_refuses_an_event_given_by_hand(self):
        m = one_edge(("c", "?"), {"c": [1]})
        self.assertNotEqual(("c", 9) in m.events("e", "s"), m.is_event("e", "s", ("c", 9)))

    def test_counterexample_a_judge_of_the_channel_alone_takes_a_value_not_sent(self):
        m = one_edge(("c", "!", 3))
        by_channel = lambda b: b[0] == m.pattern("e")[0]
        self.assertTrue(by_channel(("c", 4)))
        self.assertFalse(m.is_event("e", "s", ("c", 4)))

    def test_counterexample_a_send_tried_with_the_input_values_is_unsound(self):
        m = one_edge(("c", "!", 3), {"c": [1, 2]})
        from_inputs = [("c", v) for v in m.inputs["c"]]
        self.assertTrue([b for b in from_inputs if not m.is_event("e", "s", b)])


class ComponentsTest(unittest.TestCase):
    def test_a_driver_gets_no_event_pattern_no_input_enumerator_and_no_send_expression(self):
        c = components(examples.coin_box)
        for name in ("pattern", "inputs", "send"):
            self.assertFalse(hasattr(c, name))
        self.assertEqual(lts(c), lts(examples.coin_box))

    def test_the_components_are_those_of_the_model_replaced(self):
        c = components(replace(examples.coin_box, inputs={"coin": [5]}))
        self.assertEqual(c.events("e_coin", ("Idle", 0)), [("coin", 5)])


if __name__ == "__main__":
    unittest.main()
