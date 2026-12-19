"""The built-in binding of model.py (Model_Spec's pattern_events_finite): a receive is bound to each value of the
input enumerator of its channel, and a send to the value the send expression evaluator gives."""
import unittest

import load  # noqa: F401  (the import path)
from dataclasses import replace

import examples
from glue import interpret
from ir_examples import coin_box_py
from model import Model, Hidden, pattern_events_finite, names_distinct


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


class NamesTest(unittest.TestCase):
    """names_distinct of Model_Spec: the name part names the start edge and the edges of the edge enumerator apart."""

    def test_the_examples_name_the_start_edge_and_the_edges_apart(self):
        for name in ("coin_box", "customer", "receipts", "shop"):
            with self.subTest(model=name):
                self.assertTrue(names_distinct(getattr(examples, name)))

    def test_the_model_of_an_ir_names_its_start_edge_by_the_name_of_the_ir_s_start_edge(self):
        ir_model = coin_box_py()
        m = interpret(ir_model, {"coin": [1, 2]})
        self.assertEqual(m.name(m.start_edge), repr(ir_model.m_start.s_name))
        self.assertNotIn(m.start_edge, [e for _, e, _ in m.edges])
        self.assertTrue(names_distinct(m))

    def test_counterexample_a_start_edge_named_as_an_edge_breaks_names_distinct(self):
        m = examples.coin_box
        twin = replace(m, name=lambda e: m.name("e_coin") if e == m.start_edge else m.name(e))
        self.assertFalse(names_distinct(twin))


if __name__ == '__main__':
    unittest.main()
