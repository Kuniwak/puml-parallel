"""The built-in binding of model.py (Model_Spec's bind_finite): a send is bound to the value the send-value function gives from the
keys bound so far, the outer instance's key first."""
import unittest

import load  # noqa: F401  (the import path)
from model import Model, Inst, BInst, bind_finite


def keyed(inputs):
    """A model whose dictionary rs has the keys 1 and 2 and whose dictionary xs has the key 7; bind_finite uses no other part."""
    return Model(init=None, state_id=None, edges=[], label=None, inputs=inputs, guard=None,
                 leaves=None, guard_tree=None, trans=None, keys={"rs": [1, 2], "xs": [7]})


def send(ks):
    """A send-value function whose value tells the order of the keys: 10 times the first key plus the second."""
    return 10 * ks[0] + ks[1]


NESTED_SEND = Inst("rs", Inst("xs", ("c", "!")))


class BindTest(unittest.TestCase):
    def test_a_nested_send_is_bound_to_the_value_of_the_keys_outermost_first(self):
        self.assertEqual(bind_finite(keyed({}), NESTED_SEND, send),
                         [BInst(1, BInst(7, ("c", 17))), BInst(2, BInst(7, ("c", 27)))])

    def test_a_nested_receive_is_bound_to_the_input_under_each_key(self):
        self.assertEqual(bind_finite(keyed({"c": [5]}), Inst("rs", Inst("xs", ("c", "?"))), send),
                         [BInst(1, BInst(7, ("c", 5))), BInst(2, BInst(7, ("c", 5)))])

    def test_counterexample_a_binding_that_passes_the_keys_innermost_first_sends_other_values(self):
        def innermost_first(m, u, f, ks=()):
            if isinstance(u, Inst):
                return [BInst(k, b) for k in m.keys[u.dict] for b in innermost_first(m, u.event, f, (k,) + ks)]
            return bind_finite(m, u, f, ks)

        self.assertEqual(innermost_first(keyed({}), NESTED_SEND, send),
                         [BInst(1, BInst(7, ("c", 71))), BInst(2, BInst(7, ("c", 72)))])


if __name__ == '__main__':
    unittest.main()
