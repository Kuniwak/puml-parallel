"""compose.py keeps Model_Spec's guard_json_finite_sound: on every reachable step, the guard read from the JSON of the
state and of the channel parameters (ser_state @ ser_param) is the guard. An instance event synchronised with a plain
one is the case where the two sides see the parameters differently."""
import unittest
from dataclasses import replace
from unittest import mock

import load  # noqa: F401  (the import path)
import compose as composition
import examples
from model import Model, TAU, TICK, Hidden, BInst, Leaf, bind

ARRIVE = {"arrive": [10, 20]}


def json_of(v):
    return [json_of(x) for x in v] if isinstance(v, tuple) else v


def ser_param(b):
    """Model_Spec's ser_param: one JSON value per channel parameter, the outer instance's key first; a hidden event's
    are its original event's (ser_param_hidden)."""
    if isinstance(b, Hidden):
        return ser_param(b.event)
    if isinstance(b, BInst):
        return [json_of(b.key)] + ser_param(b.event)
    return [] if b in (TAU, TICK) or len(b) == 1 else [json_of(b[1])]


def ser_pair(s):
    """ser_state of a state of a composition: the left's state variables, then the right's."""
    return [json_of(x) for x in s[0][1:]] + [json_of(x) for x in s[1][1:]]


def mismatches(m, ser_state):
    """The reachable steps (state, edge, bound event) on which guard_json disagrees with guard."""
    out, seen, todo = [], set(m.init()), list(m.init())
    while todo:
        s = todo.pop()
        for src, e, dst in m.edges:
            if src != m.state_id(s):
                continue
            for b in bind(m, m.label(e)[1], lambda ks, e=e, s=s: m.send(e, s, ks)):
                g = m.guard(e, s, b)
                try:
                    j = m.guard_json(e, ser_state(s) + ser_param(b))
                except (TypeError, IndexError, KeyError) as x:
                    j = x
                if j != g:
                    out.append((s, e, b))
                for t in (m.trans(e, s, b) if g and dst is not None else []):
                    if t not in seen:
                        seen.add(t)
                        todo.append(t)
    return out


def listener(guard_json=lambda e, js: js[0][0] == 1):
    """A plain receive on accept of what an instance of examples.receipts sends: the key and the value as one value.
    Its guard takes the key 1 only; guard_json reads the value as its one parameter."""
    return Model(init=lambda: [("L",)], states=["L"], decl=lambda sid: [], state_id=lambda s: s[0],
                 edges=[("L", "l_accept", "L")], label=lambda e: ("L --> L : accept?w ; fst w = 1", ("accept", "?")),
                 inputs={"accept": [(1, 10), (2, 10)]}, guard=lambda e, s, b: b[1][0] == 1,
                 leaves=lambda e, s, b: [b[1][0] == 1], guard_tree=lambda e: Leaf(0), guard_json=guard_json,
                 trans=lambda e, s, b: [("L",)])


# A plain send on arrive of the key 1 and the value 10, which an instance of examples.receipts receives.
feeder = Model(init=lambda: [("F0",)], states=["F0", "F1"], decl=lambda sid: [], state_id=lambda s: s[0],
               edges=[("F0", "f_arrive", "F1")], label=lambda e: ("F0 --> F1 : arrive!(1, 10)", ("arrive", "!", (1, 10))),
               inputs={}, guard=lambda e, s, b: True, leaves=lambda e, s, b: [], guard_tree=lambda e: Leaf(0),
               guard_json=lambda e, js: True, trans=lambda e, s, b: [("F1",)])


def hidden(m, names):
    """m with its events on the channels names hidden, as csdfhide hides them: each such edge's event is Hidden of it,
    and its guard and its transitions read the bound event that the hidden one holds. guard_json stays m's."""
    def original(b):
        return b.event if isinstance(b, Hidden) else b

    def label(e):
        name, u = m.label(e)
        return name, (Hidden(u) if composition.channel(u) in names else u)

    return replace(m, label=label, guard=lambda e, s, b: m.guard(e, s, original(b)),
                   leaves=lambda e, s, b: m.leaves(e, s, original(b)), trans=lambda e, s, b: m.trans(e, s, original(b)))


def ser_coin_box(s):
    """ser_state of the coin box: its one state variable n."""
    return [json_of(x) for x in s[1:]]


class HiddenTest(unittest.TestCase):
    """The guard of a hidden edge reads the channel parameters its original event bound, so the guard read from the
    JSON needs them: ser_param of a hidden event is ser_param of its original (Model_Spec's ser_param_hidden)."""

    def test_the_guard_of_a_hidden_receive_reads_the_received_value_from_the_json(self):
        self.assertEqual(mismatches(hidden(examples.coin_box, {"coin"}), ser_coin_box), [])

    def test_counterexample_a_ser_param_that_gives_a_hidden_event_no_parameters_disagrees(self):
        kept = ser_param
        with mock.patch(__name__ + ".ser_param", lambda b: [] if isinstance(b, Hidden) else kept(b)):
            self.assertNotEqual(mismatches(hidden(examples.coin_box, {"coin"}), ser_coin_box), [])


class GuardJsonTest(unittest.TestCase):
    def test_the_sides_are_sound_alone(self):
        self.assertEqual(mismatches(listener(), lambda s: []), [])
        self.assertEqual(mismatches(examples.receipts, lambda s: [json_of(x) for x in s[1:]]), [])

    def test_an_instance_send_with_a_plain_receive_hands_the_receiver_the_key_and_the_value_as_one_parameter(self):
        self.assertEqual(mismatches(composition.compose(examples.receipts, listener(), {"accept"}, ARRIVE), ser_pair), [])

    def test_an_instance_receive_with_a_plain_send_hands_the_instance_the_key_and_the_value_apart(self):
        self.assertEqual(mismatches(composition.compose(examples.receipts, feeder, {"arrive"}, ARRIVE), ser_pair), [])

    def test_counterexample_a_composition_that_hands_each_side_the_parameters_as_they_are_disagrees(self):
        with mock.patch.object(composition, "side_params", lambda side, u, ps: ps):
            self.assertNotEqual(mismatches(composition.compose(examples.receipts, listener(), {"accept"}, ARRIVE), ser_pair), [])
            self.assertNotEqual(mismatches(composition.compose(examples.receipts, feeder, {"arrive"}, ARRIVE), ser_pair), [])

    def test_counterexample_a_receiver_that_reads_the_key_as_its_parameter_disagrees(self):
        wrong = listener(lambda e, js: js[0] == 1)
        self.assertNotEqual(mismatches(composition.compose(examples.receipts, wrong, {"accept"}, ARRIVE), ser_pair), [])


if __name__ == "__main__":
    unittest.main()
