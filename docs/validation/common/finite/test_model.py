"""The built-in binding of model.py (Model_Spec's pattern_events_finite): a receive is bound to each value of the
input enumerator of its channel, and a send to the value the send expression evaluator gives."""
import unittest

import load  # noqa: F401  (the import path)
from model import Model, Hidden, pattern_events_finite


def with_inputs(inputs):
    """A model whose input enumerators are inputs; pattern_events_finite uses no other part."""
    return Model(init=None, state_id=None, edges=[], name=None, pattern=None, inputs=inputs, guard=None,
                 leaves=None, guard_tree=None, trans=None)


class BindTest(unittest.TestCase):
    def test_a_receive_is_bound_to_each_value_of_the_input_of_its_channel(self):
        self.assertEqual(pattern_events_finite(with_inputs({"c": [(1, 5), (2, 5)]}), ("c", "?"), None),
                         [("c", (1, 5)), ("c", (2, 5))])

    def test_a_hidden_receive_is_bound_as_its_original(self):
        self.assertEqual(pattern_events_finite(with_inputs({"rs": [1, 2]}), Hidden(("rs", "?")), None),
                         [Hidden(("rs", 1)), Hidden(("rs", 2))])

    def test_a_send_is_bound_to_the_value_of_the_send_expression_evaluator_alone(self):
        self.assertEqual(pattern_events_finite(with_inputs({"c": [7]}), ("c", "!"), lambda: 3), [("c", 3)])

    def test_counterexample_a_send_bound_from_the_input_takes_values_the_model_does_not_send(self):
        self.assertNotEqual(pattern_events_finite(with_inputs({"c": [7]}), ("c", "?"), lambda: 3), [("c", 3)])


if __name__ == '__main__':
    unittest.main()
