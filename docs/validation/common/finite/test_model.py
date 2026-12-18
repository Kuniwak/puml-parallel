"""The built-in binding of model.py (Model_Spec's pattern_events_finite): a send is bound to the value the send-value function gives from the
keys bound so far, the outer instance's key first."""
import unittest

import load  # noqa: F401  (the import path)
from model import Model, PInst, Inst, pattern_events_finite


def keyed(inputs):
    """A model whose dictionary rs has the keys 1 and 2 and whose dictionary xs has the key 7; pattern_events_finite uses no other part."""
    return Model(init=None, state_id=None, edges=[], label=None, inputs=inputs, guard=None,
                 leaves=None, guard_tree=None, trans=None, keys={"rs": [1, 2], "xs": [7]})


def send(ks):
    """A send-value function whose value tells the order of the keys: 10 times the first key plus the second."""
    return 10 * ks[0] + ks[1]


NESTED_SEND = PInst("rs", PInst("xs", ("c", "!")))


class BindTest(unittest.TestCase):
    def test_a_nested_send_is_bound_to_the_value_of_the_keys_outermost_first(self):
        self.assertEqual(pattern_events_finite(keyed({}), NESTED_SEND, send),
                         [Inst(1, Inst(7, ("c", 17))), Inst(2, Inst(7, ("c", 27)))])

    def test_a_nested_receive_is_bound_to_the_input_under_each_key(self):
        self.assertEqual(pattern_events_finite(keyed({"c": [5]}), PInst("rs", PInst("xs", ("c", "?"))), send),
                         [Inst(1, Inst(7, ("c", 5))), Inst(2, Inst(7, ("c", 5)))])

    def test_counterexample_a_binding_that_passes_the_keys_innermost_first_sends_other_values(self):
        def innermost_first(m, u, f, ks=()):
            if isinstance(u, PInst):
                return [Inst(k, b) for k in m.keys[u.dict] for b in innermost_first(m, u.event, f, (k,) + ks)]
            return pattern_events_finite(m, u, f, ks)

        self.assertEqual(innermost_first(keyed({}), NESTED_SEND, send),
                         [Inst(1, Inst(7, ("c", 71))), Inst(2, Inst(7, ("c", 72)))])


class InstanceTest(unittest.TestCase):
    """Why an instance event pattern is no receive of the pair of the key and the value: a lifted send binds the key and
    sends the value its instance computes, and a receive of the pair draws both from the input enumerator."""

    def test_a_lifted_send_stands_for_the_value_each_instance_sends(self):
        self.assertEqual(pattern_events_finite(keyed({}), PInst("rs", ("c", "!")), lambda ks: 10 * ks[0]),
                         [Inst(1, ("c", 10)), Inst(2, ("c", 20))])

    def test_counterexample_a_receive_of_the_pair_under_a_guard_loses_the_sent_values(self):
        pairs = {"c": [(k, v) for k in [1, 2] for v in [0]]}  # the keys by the local inputs: a send has none of its own
        received = pattern_events_finite(keyed(pairs), ("c", "?"), None)
        self.assertEqual([b for b in received if b[1][1] == 10 * b[1][0]], [])


if __name__ == '__main__':
    unittest.main()
